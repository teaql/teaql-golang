package runtime

import (
	stdcontext "context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/internal/logprivacy"
)

type continuousPageExecution struct {
	queryKey       string
	entity         string
	direction      core.SortDirection
	pageSize       uint64
	originalOffset uint64
	ttlSeconds     uint64
	optimized      bool
	seekCursorID   string
}

type idSetBuildLockEntry struct {
	lock *sync.Mutex
	refs int
}

var idSetBuildLocks = struct {
	sync.Mutex
	entries map[string]*idSetBuildLockEntry
}{entries: make(map[string]*idSetBuildLockEntry)}

func acquireIDSetBuildLock(queryKey string) (*sync.Mutex, func()) {
	idSetBuildLocks.Lock()
	entry := idSetBuildLocks.entries[queryKey]
	if entry == nil {
		entry = &idSetBuildLockEntry{lock: &sync.Mutex{}}
		idSetBuildLocks.entries[queryKey] = entry
	}
	entry.refs++
	idSetBuildLocks.Unlock()
	return entry.lock, func() {
		idSetBuildLocks.Lock()
		entry.refs--
		if entry.refs == 0 {
			delete(idSetBuildLocks.entries, queryKey)
		}
		idSetBuildLocks.Unlock()
	}
}

type RuntimeDataService struct {
	metadata MetadataStore
	executor data_service.DataServiceExecutor
}

// Explicit context-local ownership of one query invocation. Root identity and
// service identity both matter; unrelated nested/concurrent queries never reuse
// this operation merely because a parent span happens to be active.
type listOperationKey struct{}
type listOperationOwner struct {
	service *RuntimeDataService
	root    *core.QueryRequestScope
}

func (s *RuntimeDataService) ownsListOperation(ctx stdcontext.Context, root *core.QueryRequestScope) bool {
	owner, ok := ctx.Value(listOperationKey{}).(listOperationOwner)
	return ok && owner.service == s && owner.root == root
}

func (s *RuntimeDataService) startListOperation(ctx stdcontext.Context, query *core.SelectQuery, root *core.QueryRequestScope) (stdcontext.Context, RuntimeTelemetryScope) {
	telemetry := RuntimeTelemetry(NoopRuntimeTelemetry{})
	if user, ok := UserContextFrom(ctx); ok {
		telemetry = user.RuntimeTelemetry()
	}
	child, scope := StartRuntimeOperation(ctx, telemetry, NewRuntimeOperation("query", query.Entity+".list", map[string]RuntimeAttributeValue{
		"teaql.entity.type": query.Entity,
	}))
	return stdcontext.WithValue(child, listOperationKey{}, listOperationOwner{service: s, root: root}), scope
}

func NewRuntimeDataService(metadata MetadataStore, executor data_service.DataServiceExecutor) *RuntimeDataService {
	return &RuntimeDataService{
		metadata: metadata,
		executor: executor,
	}
}

func (s *RuntimeDataService) FetchAll(context stdcontext.Context, query *core.SelectQuery) (rows []core.Record, err error) {
	return s.fetchAllWithIntent(context, query, nil)
}

// FetchAllWithFacetPlan consumes the same invocation plan captured before policy.
func (s *RuntimeDataService) FetchAllWithFacetPlan(context stdcontext.Context, query *core.SelectQuery, plan *FacetPlan) ([]core.Record, error) {
	return s.fetchAllWithIntent(context, query, nil, plan)
}

// Derived runtime work can retain its parent's diagnostic source without
// installing it on Context or exposing it as a query option.
func (s *RuntimeDataService) fetchAllWithIntent(context stdcontext.Context, query *core.SelectQuery, inherited *logprivacy.IntentSource, plans ...*FacetPlan) (rows []core.Record, err error) {
	var plan *FacetPlan
	if len(plans) > 0 {
		plan = plans[0]
	}
	if query != nil {
		if _, err := core.NewQueryIntent(query.CommentText, query.PurposeText); err != nil {
			return nil, err
		}
		if plan == nil {
			query, plan, err = CaptureQueryPlan(query, nil)
			if err != nil {
				return nil, err
			}
		}
		query = plan.WithQueryDiagnostics(query)
	}
	request, err := data_service.NewQueryRequest(query)
	if err != nil {
		return nil, err
	}
	query = request.Query
	if !s.ownsListOperation(context, request.Scope().Root()) {
		var scope RuntimeTelemetryScope
		context, scope = s.startListOperation(context, query, request.Scope().Root())
		defer func() {
			if err != nil {
				FailRuntimeOperation(scope, err)
			} else {
				scope.Success(map[string]RuntimeAttributeValue{"teaql.result.cardinality": len(rows)})
			}
		}()
	}
	prepared := cloneSelectQuery(query, query.Entity)
	if s.metadata != nil {
		if descriptor := s.metadata.Entity(query.Entity); descriptor != nil {
			if err := s.validateStatsFrom(prepared, descriptor); err != nil {
				return nil, err
			}
			protectForwardRelationProjection(prepared, descriptor)
		}
	}
	if request.Scope().Parent() == nil {
		if err = prepared.PrepareForList(); err != nil {
			return nil, err
		}
	}
	prepared, idSetOrder, idSetEmpty := s.prepareIDSetPage(context, prepared)
	if idSetEmpty {
		return []core.Record{}, nil
	}
	executionQuery, continuous := s.prepareContinuousPage(context, prepared)
	var intent logprivacy.IntentSource
	if inherited != nil {
		intent = *inherited
	}
	if inherited != nil || len(executionQuery.Relations) > 0 || len(executionQuery.RelationAggregates) > 0 {
		rows, err = s.fetchRows(context, executionQuery, &intent)
	} else {
		rows, err = s.fetchRows(context, executionQuery)
	}
	if err != nil {
		return nil, err
	}
	if err := s.enhanceQueryRows(context, rows, executionQuery, plan, intent); err != nil {
		return nil, err
	}
	if len(idSetOrder) > 0 {
		rows = restoreIDSetOrder(rows, idSetOrder)
	}
	s.registerContinuousPage(context, continuous, rows)
	if inherited != nil {
		*inherited = intent
	}
	return rows, nil
}

func (s *RuntimeDataService) prepareIDSetPage(context stdcontext.Context, query *core.SelectQuery) (*core.SelectQuery, []uint64, bool) {
	userCtx, ok := UserContextFrom(context)
	if !ok || query.IDSetPagination == nil {
		if ok {
			userCtx.ObserveIDSet("ID_SET_DISABLED", "UNKNOWN", 0)
		}
		return query, nil, false
	}
	options := query.IDSetPagination
	if query.Slice == nil || query.Slice.Limit == nil || *query.Slice.Limit == 0 ||
		query.PartitionBy != nil || len(query.Aggregates) > 0 || len(query.GroupBy) > 0 || query.RawSql != nil {
		userCtx.ObserveIDSet("ID_SET_FALLBACK_UNSUPPORTED_SHAPE", "UNKNOWN", 0)
		return query, nil, false
	}
	for _, order := range query.OrderBy {
		if order.Expr != nil || order.Field == "" {
			userCtx.ObserveIDSet("ID_SET_FALLBACK_NON_DETERMINISTIC_ORDER", "UNKNOWN", 0)
			return query, nil, false
		}
	}
	stable := query.Clone()
	hasIDOrder := false
	for _, order := range stable.OrderBy {
		if order.Field == "id" {
			hasIDOrder = true
			break
		}
	}
	if !hasIDOrder {
		stable.OrderAsc("id")
	}
	queryKey := idSetQueryKey(userCtx, stable, options.Namespace)
	retained, err := userCtx.IDSetStore().GetIDSet(context, queryKey)
	if err != nil {
		userCtx.ObserveIDSet("ID_SET_FALLBACK_STORE_UNAVAILABLE", "UNKNOWN", 0)
		return query, nil, false
	}
	plan := "ID_SET_HIT"
	if retained == nil {
		lock, release := acquireIDSetBuildLock(queryKey)
		defer release()
		lock.Lock()
		defer lock.Unlock()
		retained, err = userCtx.IDSetStore().GetIDSet(context, queryKey)
		if err != nil {
			userCtx.ObserveIDSet("ID_SET_FALLBACK_STORE_UNAVAILABLE", "UNKNOWN", 0)
			return query, nil, false
		}
		if retained == nil {
			idQuery := stable.Clone()
			idQuery.Projection = []string{"id"}
			idQuery.ExprProjection = nil
			idQuery.Relations = nil
			idQuery.RelationAggregates = nil
			idQuery.ChildEnhancements = nil
			idQuery.Slice = nil
			idQuery.Limit(options.MaxIDs + 1)
			idQuery.IDSetPagination = nil
			helper, scopeErr := query.QueryRequestScope().Helper(query.Entity, "collect "+query.Entity+" IDs for pagination")
			if scopeErr != nil {
				userCtx.ObserveIDSet("ID_SET_FALLBACK_UNSUPPORTED_SHAPE", "UNKNOWN", 0)
				return query, nil, false
			}
			idQuery, scopeErr = idQuery.WithQueryRequestScope(helper)
			if scopeErr != nil {
				userCtx.ObserveIDSet("ID_SET_FALLBACK_UNSUPPORTED_SHAPE", "UNKNOWN", 0)
				return query, nil, false
			}
			idRows, fetchErr := s.fetchRows(context, idQuery)
			if fetchErr != nil {
				userCtx.ObserveIDSet("ID_SET_FALLBACK_STORE_UNAVAILABLE", "UNKNOWN", 0)
				return query, nil, false
			}
			ids := make([]uint64, 0, len(idRows))
			for _, row := range idRows {
				id, present := row["id"]
				parsed, valid := id.TryU64()
				if !present || !valid {
					userCtx.ObserveIDSet("ID_SET_FALLBACK_UNSUPPORTED_SHAPE", "UNKNOWN", 0)
					return query, nil, false
				}
				ids = append(ids, parsed)
			}
			if uint64(len(ids)) > options.MaxIDs {
				userCtx.ObserveIDSet("ID_SET_FALLBACK_LIMIT_EXCEEDED", "LOWER_BOUND", uint64(len(ids)))
				return query, nil, false
			}
			retained = &RetainedIDSet{QueryKey: queryKey, IDs: ids, ExpiresAt: time.Now().Add(time.Duration(options.TTLSeconds) * time.Second)}
			if err = userCtx.IDSetStore().PutIDSet(context, retained); err != nil {
				userCtx.ObserveIDSet("ID_SET_FALLBACK_STORE_UNAVAILABLE", "UNKNOWN", 0)
				return query, nil, false
			}
			plan = "ID_SET_BUILD"
		}
	}
	userCtx.ObserveIDSet(plan, "EXACT", uint64(len(retained.IDs)))
	start := query.Slice.Offset
	if start >= uint64(len(retained.IDs)) {
		return query, nil, true
	}
	end := start + *query.Slice.Limit
	if end > uint64(len(retained.IDs)) {
		end = uint64(len(retained.IDs))
	}
	pageIDs := append([]uint64(nil), retained.IDs[start:end]...)
	values := make([]core.Value, len(pageIDs))
	for i, id := range pageIDs {
		values[i] = core.ValU64(id)
	}
	page := query.Clone()
	page.Slice = nil
	page.IDSetPagination = nil
	page.AndFilter(core.ExprInList("id", values))
	return page, pageIDs, false
}

func idSetQueryKey(context *UserContext, query *core.SelectQuery, namespace string) string {
	normalized := query.Clone()
	normalized.Slice = nil
	normalized.Projection = nil
	normalized.ExprProjection = nil
	normalized.Relations = nil
	normalized.RelationAggregates = nil
	normalized.CommentText = nil
	normalized.PurposeText = nil
	normalized.TraceChain = nil
	normalized.IDSetPagination = nil
	payload, _ := json.Marshal(normalized)
	scope := fmt.Sprintf("%s|%s|%T:%v|%T:%v|%v|", namespace, context.userIdentifier,
		context.GetResource("db"), context.GetResource("db"), context.requestPolicy,
		context.requestPolicy, context.GetResource("activeRoot"))
	digest := sha256.Sum256(append([]byte(scope), payload...))
	return "teaql:id-set:v1:" + hex.EncodeToString(digest[:])
}

func restoreIDSetOrder(rows []core.Record, ids []uint64) []core.Record {
	byID := make(map[uint64]core.Record, len(rows))
	for _, row := range rows {
		if value, ok := row["id"]; ok {
			if id, valid := value.TryU64(); valid {
				byID[id] = row
			}
		}
	}
	ordered := make([]core.Record, 0, len(rows))
	for _, id := range ids {
		if row, ok := byID[id]; ok {
			ordered = append(ordered, row)
		}
	}
	return ordered
}

func (s *RuntimeDataService) prepareContinuousPage(context stdcontext.Context, query *core.SelectQuery) (*core.SelectQuery, *continuousPageExecution) {
	userCtx, ok := UserContextFrom(context)
	if !ok || query.ContinuousPageFetch == nil {
		if ok {
			userCtx.ObserveContinuousPage("DISABLED", "")
		}
		return query, nil
	}
	options := query.ContinuousPageFetch
	if query.Slice == nil || query.Slice.Limit == nil || *query.Slice.Limit == 0 {
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:INVALID_SLICE", "")
		return query, nil
	}
	if query.PartitionBy != nil || len(query.Aggregates) > 0 || len(query.GroupBy) > 0 {
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:UNSUPPORTED_QUERY_SHAPE", "")
		return query, nil
	}
	if len(query.OrderBy) != 1 || query.OrderBy[0].Field != "id" || query.OrderBy[0].Expr != nil {
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:ORDER_NOT_SEEKABLE_ID", "")
		return query, nil
	}
	queryKey := continuousPageQueryKey(userCtx, query, options.Namespace)
	execution := &continuousPageExecution{
		queryKey: queryKey, entity: query.Entity, direction: query.OrderBy[0].Direction,
		pageSize: *query.Slice.Limit, originalOffset: query.Slice.Offset,
		ttlSeconds: options.TTLSeconds,
	}
	if query.Slice.Offset == 0 {
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:FIRST_PAGE", "")
		return query, execution
	}
	cacheContext, cacheScope := StartRuntimeOperation(context, userCtx.RuntimeTelemetry(), NewRuntimeOperation("cache", "continuous-page.get", map[string]RuntimeAttributeValue{"teaql.cache.operation": "get"}))
	cursor, err := userCtx.ContinuousPageCursorStore().GetContinuousPageCursor(cacheContext, queryKey, query.Slice.Offset)
	if err != nil {
		FailRuntimeOperation(cacheScope, err)
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:STORE_UNAVAILABLE", "")
		return query, execution
	}
	if cursor == nil {
		cacheScope.Success(map[string]RuntimeAttributeValue{"teaql.cache.result": "miss"})
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:CACHE_MISS", "")
		return query, execution
	}
	cacheScope.Success(map[string]RuntimeAttributeValue{"teaql.cache.result": "hit"})
	if cursor.Entity != query.Entity || cursor.Direction != execution.direction ||
		cursor.PageSize != execution.pageSize || cursor.NextOffset != execution.originalOffset ||
		!cursor.ExpiresAt.After(time.Now()) {
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:CURSOR_INVALID", "")
		return query, execution
	}
	query.Slice.Offset = 0
	seek := core.ExprGt("id", cursor.Boundary)
	if execution.direction == core.SortDesc {
		seek = core.ExprLt("id", cursor.Boundary)
	}
	if query.Filter == nil {
		query.Filter = seek
	} else {
		query.Filter = core.ExprAndNode(query.Filter, seek)
	}
	execution.optimized, execution.seekCursorID = true, cursor.CursorID
	userCtx.ObserveContinuousPage("CURSOR_SEEK", cursor.CursorID)
	return query, execution
}

func (s *RuntimeDataService) registerContinuousPage(context stdcontext.Context, execution *continuousPageExecution, rows []core.Record) {
	userCtx, ok := UserContextFrom(context)
	if !ok || execution == nil || uint64(len(rows)) != execution.pageSize || len(rows) == 0 {
		return
	}
	boundary, ok := rows[len(rows)-1]["id"]
	if !ok {
		return
	}
	cursor := &ContinuousPageCursor{
		CursorID: fmt.Sprintf("cpg_%x", time.Now().UnixNano()), QueryKey: execution.queryKey,
		Entity: execution.entity, Direction: execution.direction, Boundary: boundary,
		PageSize: execution.pageSize, NextOffset: execution.originalOffset + uint64(len(rows)),
		ExpiresAt: time.Now().Add(time.Duration(execution.ttlSeconds) * time.Second),
	}
	cacheContext, cacheScope := StartRuntimeOperation(context, userCtx.RuntimeTelemetry(), NewRuntimeOperation("cache", "continuous-page.put", map[string]RuntimeAttributeValue{"teaql.cache.operation": "put"}))
	if err := userCtx.ContinuousPageCursorStore().PutContinuousPageCursor(cacheContext, cursor); err != nil {
		FailRuntimeOperation(cacheScope, err)
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:STORE_UNAVAILABLE", "")
	} else if execution.optimized {
		cacheScope.Success(map[string]RuntimeAttributeValue{"teaql.cache.result": "stored"})
		userCtx.ObserveContinuousPage("CURSOR_SEEK", execution.seekCursorID)
	} else if execution.originalOffset == 0 {
		cacheScope.Success(map[string]RuntimeAttributeValue{"teaql.cache.result": "stored"})
		userCtx.ObserveContinuousPage("OFFSET_FALLBACK:FIRST_PAGE", "")
	} else {
		cacheScope.Success(map[string]RuntimeAttributeValue{"teaql.cache.result": "stored"})
	}
}

func continuousPageQueryKey(context *UserContext, query *core.SelectQuery, namespace string) string {
	normalized := cloneSelectQuery(query, query.Entity)
	normalized.Slice.Offset = 0
	normalized.CommentText = nil
	normalized.PurposeText = nil
	normalized.TraceChain = nil
	payload, _ := json.Marshal(normalized)
	digest := sha256.Sum256(append([]byte(namespace+"|"+context.userIdentifier+"|"), payload...))
	return "teaql:continuous-page:v1:" + hex.EncodeToString(digest[:])
}

func (s *RuntimeDataService) fetchRows(context stdcontext.Context, query *core.SelectQuery, intent ...*logprivacy.IntentSource) (rows []core.Record, err error) {
	userCtx, _ := UserContextFrom(context)
	telemetry := RuntimeTelemetry(NoopRuntimeTelemetry{})
	if userCtx != nil {
		telemetry = userCtx.RuntimeTelemetry()
	}
	context, scope := StartRuntimeOperation(context, telemetry, NewRuntimeOperation("provider", "data-service.query", map[string]RuntimeAttributeValue{
		"teaql.entity.type": query.Entity,
	}))
	defer func() {
		if err != nil {
			FailRuntimeOperation(scope, err)
		} else {
			scope.Success(map[string]RuntimeAttributeValue{"teaql.result.cardinality": len(rows)})
		}
	}()
	qExec, ok := s.executor.(data_service.QueryExecutor)
	if !ok {
		return nil, fmt.Errorf("executor does not support Query")
	}

	req, err := data_service.NewQueryRequest(query)
	if err != nil {
		return nil, err
	}
	if len(intent) > 0 {
		req.InheritedIntent = *intent[0]
	}

	res, err := qExec.Query(context, req)
	if err != nil {
		return nil, &DataServiceError{Type: "Executor", ExecutorError: err}
	}

	rows = res.Rows
	if len(intent) > 0 {
		*intent[0] = inheritQueryIntent(res.Metadata, *intent[0])
	}
	return rows, nil
}

// Normalize each statement before flattening; no raw source is attached to an
// entity, shared UserContext, telemetry scope, or projected log record.
func inheritQueryIntent(metadata data_service.ExecutionMetadata, inherited logprivacy.IntentSource) logprivacy.IntentSource {
	var sources []data_service.ExecutionMetadata
	if previous, ok := logprivacy.ReadIntentSource(inherited).(data_service.ExecutionMetadata); ok {
		sources = append(sources, previous)
	}
	sources = append(sources, metadata)
	result := data_service.ExecutionMetadata{GeneratedSQL: true}
	for _, source := range sources {
		for i, value := range source.Parameters {
			result.Parameters = append(result.Parameters, cloneLogValue(value))
			result.ParameterLogPolicies = append(result.ParameterLogPolicies, bindingLogPolicy(source, i))
		}
	}
	// Keep the full root/descendant source, not only the immediate SELECT's
	// bindings. A sibling's secret may be quoted in every inherited comment.
	result.InheritedIntent = metadata.InheritedIntent
	return logprivacy.NewIntentSource(result)
}

// Assembly keys are invocation-local scalar snapshots, never record properties,
// Context state, or mutation data. Hydration (including a filtered null) and
// aggregate aliases may replace the source field without changing membership.
func captureRelationKeys(rows []core.Record, field string) []core.Value {
	keys := make([]core.Value, len(rows))
	for i, row := range rows {
		keys[i] = row[field]
	}
	return keys
}

func (s *RuntimeDataService) enhanceQueryRows(context stdcontext.Context, rows []core.Record, query *core.SelectQuery, plan *FacetPlan, intent logprivacy.IntentSource) error {
	if len(rows) == 0 || (len(query.Relations) == 0 && len(query.RelationAggregates) == 0) {
		return nil
	}
	descriptor := s.metadata.Entity(query.Entity)
	if descriptor == nil {
		return fmt.Errorf("unknown entity %s", query.Entity)
	}
	keys := make(map[string][]core.Value)
	capture := func(name string) error {
		relation := descriptor.RelationByName(name)
		if relation == nil {
			return fmt.Errorf("missing relation %s.%s", query.Entity, name)
		}
		if _, exists := keys[relation.LocKey]; !exists {
			keys[relation.LocKey] = captureRelationKeys(rows, relation.LocKey)
		}
		return nil
	}
	for _, relation := range query.Relations {
		if err := capture(relation.Name); err != nil {
			return err
		}
	}
	for _, aggregate := range query.RelationAggregates {
		if err := capture(aggregate.RelationName); err != nil {
			return err
		}
	}
	if err := s.enhanceRelations(context, rows, query, plan, keys, intent); err != nil {
		return err
	}
	return s.enhanceRelationAggregates(context, rows, query, keys, intent)
}

func (s *RuntimeDataService) enhanceRelations(context stdcontext.Context, parents []core.Record, query *core.SelectQuery, plan *FacetPlan, keys map[string][]core.Value, intent ...logprivacy.IntentSource) error {
	if len(parents) == 0 || len(query.Relations) == 0 {
		return nil
	}
	parentDescriptor := s.metadata.Entity(query.Entity)
	if parentDescriptor == nil {
		return fmt.Errorf("unknown entity %s", query.Entity)
	}
	for _, load := range query.Relations {
		var childPlan *FacetPlan
		if plan != nil {
			childPlan = plan.relations[load.Name]
		}
		userCtx, _ := UserContextFrom(context)
		telemetry := RuntimeTelemetry(NoopRuntimeTelemetry{})
		if userCtx != nil {
			telemetry = userCtx.RuntimeTelemetry()
		}
		relation := parentDescriptor.RelationByName(load.Name)
		if relation == nil {
			return fmt.Errorf("missing relation %s.%s", query.Entity, load.Name)
		}
		ids := make([]core.Value, 0, len(parents))
		parentKeys := keys[relation.LocKey]
		for _, id := range parentKeys {
			if id.V != nil {
				ids = append(ids, id)
			}
		}
		childQuery := cloneSelectQuery(load.Query, relation.TargetEntity)
		operation := load.Operation
		if operation == nil {
			operation = &core.QueryOperation{Kind: "relation", Relation: load.Name, RuntimeComment: "select relation " + load.Name}
		}
		childRequest, bindErr := (&data_service.QueryRequest{Query: query}).Derive(childQuery, operation)
		if bindErr != nil {
			return bindErr
		}
		childQuery = childRequest.Query
		childQuery.TraceChain = append(core.QueryTraceSource(query.Entity, query.TraceChain, *query.CommentText, *query.PurposeText),
			core.NewTypedTraceNode("relation", load.Name, query.Entity+"."+load.Name))
		EnsureRelationProjection(childQuery, relation.ForKey)
		bounded := relation.IsMany && childQuery.Slice != nil && childQuery.Slice.Limit != nil
		useProbes := false
		if bounded {
			if childQuery.TopNProbeThreshold != nil {
				useProbes = *childQuery.TopNProbeThreshold > 0 && uint64(len(ids)) <= *childQuery.TopNProbeThreshold
			} else if provider, ok := s.executor.(interface{ TopNRelationPlanPolicy() string }); ok {
				useProbes = provider.TopNRelationPlanPolicy() == "always_probe"
			}
			ensureStableIDOrder(childQuery)
		}
		// A relation is a query of its target entity, not an authorization
		// extension of the parent. Apply that entity's policy once, then derive
		// bounded probes or the shared IN predicate from the authorized snapshot.
		if userCtx != nil {
			authorizedChild, policyErr := userCtx.PrepareQuery(childQuery)
			if policyErr != nil {
				return policyErr
			}
			childQuery = authorizedChild
		}
		childDescriptor := s.metadata.Entity(relation.TargetEntity)
		if childDescriptor == nil {
			return &RuntimeError{Type: "MissingEntity", MissingEntityName: relation.TargetEntity}
		}
		// RuntimeDataService owns its metadata even when its native caller uses
		// a Context with another registry. Never invent a second metadata source.
		protectEntityProjection(childQuery, childDescriptor)
		// Policy may narrow the child shape; retain its attachment key without
		// widening a default select-all query or sharing the caller's builder.
		EnsureRelationProjection(childQuery, relation.ForKey)
		limit := uint64(0)
		if bounded {
			limit = *childQuery.Slice.Limit
		}
		threshold := "provider-default"
		if childQuery.TopNProbeThreshold != nil {
			threshold = fmt.Sprint(*childQuery.TopNProbeThreshold)
		}
		plan := "window"
		probeCount := 0
		if useProbes {
			plan = "bounded_probes"
			probeCount = len(ids)
		}
		relationContext, relationScope := StartRuntimeOperation(context, telemetry, NewRuntimeOperation("relation_load", query.Entity+"."+load.Name, map[string]RuntimeAttributeValue{
			"teaql.entity.type": query.Entity, "teaql.relation.name": load.Name,
			"teaql.relation.parent_count": len(ids), "teaql.relation.per_parent_limit": limit,
			"teaql.relation.configured_probe_threshold": threshold,
			"teaql.relation.selected_plan":              plan, "teaql.relation.probe_count": probeCount,
		}))
		var children []core.Record
		var err error
		var childIntent logprivacy.IntentSource
		if len(intent) > 0 {
			childIntent = intent[0]
		}
		if useProbes {
			children = make([]core.Record, 0)
			for _, id := range ids {
				probe := cloneSelectQuery(childQuery, relation.TargetEntity)
				probe.PartitionBy = nil
				probe.AndFilter(core.ExprEq(relation.ForKey, id))
				var rows []core.Record
				rows, err = s.fetchRows(relationContext, probe, &childIntent)
				if err != nil {
					break
				}
				children = append(children, rows...)
			}
		} else {
			childQuery.AndFilter(core.ExprInList(relation.ForKey, ids))
			if bounded {
				childQuery.PartitionByField(relation.ForKey)
			}
			children, err = s.fetchRows(relationContext, childQuery, &childIntent)
		}
		if err != nil {
			FailRuntimeOperation(relationScope, err)
			return err
		}
		for _, child := range children {
			delete(child, "__teaql_partition_rank")
		}
		childKeys := captureRelationKeys(children, relation.ForKey)
		if err := s.enhanceQueryRows(relationContext, children, childQuery, childPlan, childIntent); err != nil {
			FailRuntimeOperation(relationScope, err)
			return err
		}
		attachRelationRows(parents, children, load.Name, relation, parentKeys, childKeys)
		if childPlan.HasFacets() {
			for i, parent := range parents {
				key := parentKeys[i]
				if key.V == nil {
					continue
				}
				perParent := childQuery.Clone()
				perParent.PartitionBy = nil
				perParent.AndFilter(core.ExprEq(relation.ForKey, key))
				facets, err := executeCapturedFacets(relationContext, s, perParent, childPlan.facets, childIntent)
				if err != nil {
					FailRuntimeOperation(relationScope, err)
					return err
				}
				core.AttachRecordRelationFacets(parent, load.Name, facets)
			}
		}
		relationScope.Success(map[string]RuntimeAttributeValue{"teaql.result.cardinality": len(children)})
	}
	return nil
}

func ensureStableIDOrder(query *core.SelectQuery) {
	fields := []string{"id"}
	if len(query.GroupBy) > 0 {
		// Grouped rows have group identities, not individual entity IDs.
		fields = query.GroupBy
	}
	for _, field := range fields {
		found := false
		for _, order := range query.OrderBy {
			if order.Field == field {
				found = true
				break
			}
		}
		if !found {
			query.OrderAsc(field)
		}
	}
}

func cloneSelectQuery(source *core.SelectQuery, entity string) *core.SelectQuery {
	if source == nil {
		return core.NewSelectQuery(entity)
	}
	clone := *source
	clone.Entity = entity
	clone.Projection = append([]string(nil), source.Projection...)
	clone.OrderBy = append([]*core.OrderBy(nil), source.OrderBy...)
	clone.Relations = append([]*core.RelationLoad(nil), source.Relations...)
	clone.RelationAggregates = append([]*core.RelationAggregate(nil), source.RelationAggregates...)
	clone.Aggregates = append([]*core.Aggregate(nil), source.Aggregates...)
	clone.GroupBy = append([]string(nil), source.GroupBy...)
	if source.Slice != nil {
		slice := *source.Slice
		clone.Slice = &slice
	}
	return &clone
}

func (s *RuntimeDataService) enhanceRelationAggregates(context stdcontext.Context, parents []core.Record, query *core.SelectQuery, keys map[string][]core.Value, intent ...logprivacy.IntentSource) error {
	if len(parents) == 0 || len(query.RelationAggregates) == 0 {
		return nil
	}
	parentDescriptor := s.metadata.Entity(query.Entity)
	if parentDescriptor == nil {
		return fmt.Errorf("unknown entity %s", query.Entity)
	}
	for _, aggregate := range query.RelationAggregates {
		relation := parentDescriptor.RelationByName(aggregate.RelationName)
		if relation == nil {
			return fmt.Errorf("missing relation %s.%s", query.Entity, aggregate.RelationName)
		}
		ids := make([]core.Value, 0, len(parents))
		parentKeys := keys[relation.LocKey]
		for _, id := range parentKeys {
			if id.V != nil {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			attachEmptyRelationAggregate(parents, aggregate, aggregate.Query)
			continue
		}
		childQuery := cloneSelectQuery(aggregate.Query, relation.TargetEntity)
		operation := aggregate.Operation
		if operation == nil {
			operation = &core.QueryOperation{Kind: "aggregate", Relation: aggregate.RelationName,
				RuntimeComment: "aggregate " + aggregate.RelationName + " as " + aggregate.Alias}
		}
		childRequest, bindErr := (&data_service.QueryRequest{Query: query}).DeriveAggregate(childQuery, operation)
		if bindErr != nil {
			return bindErr
		}
		childQuery = childRequest.Query
		childQuery.TraceChain = append(core.QueryTraceSource(query.Entity, query.TraceChain, *query.CommentText, *query.PurposeText),
			core.NewTypedTraceNode("relation", aggregate.RelationName, query.Entity+"."+aggregate.RelationName))
		childQuery.Projection = nil
		childQuery.ExprProjection = nil
		if !aggregate.StatsFrom {
			childQuery.OrderBy = nil
			childQuery.Slice = nil
		}
		childQuery.Relations = nil
		childQuery.RelationAggregates = nil
		if len(childQuery.Aggregates) == 0 {
			childQuery.Aggregates = []*core.Aggregate{core.AggCountAlias(aggregate.Alias)}
		}
		if !containsField(childQuery.GroupBy, relation.ForKey) {
			childQuery.GroupBy = append(childQuery.GroupBy, relation.ForKey)
		}
		if aggregate.StatsFrom {
			ensureStableIDOrder(childQuery)
			if childQuery.Slice != nil {
				childQuery.PartitionByField(relation.ForKey)
			}
		}
		childQuery.AndFilter(core.ExprInList(relation.ForKey, ids))
		if userCtx, ok := UserContextFrom(context); ok {
			var err error
			childQuery, err = userCtx.PrepareQuery(childQuery)
			if err != nil {
				return err
			}
		}
		var childIntent logprivacy.IntentSource
		if len(intent) > 0 {
			childIntent = intent[0]
		}
		rows, err := s.fetchRows(context, childQuery, &childIntent)
		if err != nil {
			return err
		}
		if childDescriptor := s.metadata.Entity(relation.TargetEntity); childDescriptor != nil {
			if property := childDescriptor.PropertyByName(relation.ForKey); property != nil && property.ColName != relation.ForKey {
				for _, row := range rows {
					if value, exists := row[property.ColName]; exists {
						row[relation.ForKey] = value
					}
				}
			}
		}
		if aggregate.StatsFrom && !aggregate.SingleResult {
			if err := attachStatsRows(parents, rows, relation, aggregate, parentKeys, s.metadata.Entity(relation.TargetEntity)); err != nil {
				return err
			}
			continue
		}
		attachRelationAggregateRows(parents, rows, relation, aggregate, childQuery, parentKeys)
	}
	return nil
}

func containsField(fields []string, field string) bool {
	for _, candidate := range fields {
		if candidate == field {
			return true
		}
	}
	return false
}

func attachEmptyRelationAggregate(parents []core.Record, aggregate *core.RelationAggregate, query *core.SelectQuery) {
	for _, parent := range parents {
		if aggregate.SingleResult {
			parent[aggregate.Alias] = emptyAggregateValue(query)
		} else if aggregate.StatsFrom {
			parent[aggregate.Alias] = core.ValList([]core.Value{})
		} else {
			parent[aggregate.Alias] = core.Value{V: core.Record{}}
		}
	}
}

func emptyAggregateValue(query *core.SelectQuery) core.Value {
	if query == nil || len(query.Aggregates) == 0 || query.Aggregates[0].Function == core.AggCount {
		return core.ValI64(0)
	}
	return core.ValNull()
}

func attachRelationAggregateRows(parents, rows []core.Record, relation *core.RelationDescriptor, aggregate *core.RelationAggregate, query *core.SelectQuery, parentKeys []core.Value) {
	buckets := make(map[string]core.Record, len(rows))
	for _, row := range rows {
		if foreignKey, ok := row[relation.ForKey]; ok {
			buckets[relationKey(foreignKey)] = row
		}
	}
	for i, parent := range parents {
		localKey := parentKeys[i]
		row, found := buckets[relationKey(localKey)]
		if !found {
			if aggregate.SingleResult {
				parent[aggregate.Alias] = emptyAggregateValue(query)
			} else {
				parent[aggregate.Alias] = core.Value{V: core.Record{}}
			}
			continue
		}
		if aggregate.SingleResult {
			alias := aggregate.Alias
			if len(query.Aggregates) > 0 {
				alias = query.Aggregates[0].Alias
			}
			parent[aggregate.Alias] = row[alias]
		} else {
			values := make(core.Record, len(row))
			for key, value := range row {
				if key != relation.ForKey {
					values[key] = value
				}
			}
			parent[aggregate.Alias] = core.Value{V: values}
		}
	}
}

func relationKey(value core.Value) string {
	return fmt.Sprintf("%T:%v", value.V, value.V)
}

func attachRelationRows(parents, children []core.Record, name string, relation *core.RelationDescriptor, parentKeys, childKeys []core.Value) {
	buckets := make(map[string][]core.Record)
	for i, child := range children {
		if foreignKey := childKeys[i]; foreignKey.V != nil {
			key := relationKey(foreignKey)
			buckets[key] = append(buckets[key], child)
		}
	}
	for i, parent := range parents {
		localKey := parentKeys[i]
		related := buckets[relationKey(localKey)]
		if relation.IsMany {
			parent[name] = core.Value{V: related}
		} else if len(related) > 0 {
			parent[name] = core.Value{V: related[0]}
		} else if localKey.V != nil {
			// Keep the real reference key. Absent target fields are NotLoaded,
			// and an alternate-key relation must not invent a target ID.
			parent[name] = core.Value{V: core.Record{relation.ForKey: core.CloneValue(localKey)}}
		} else {
			parent[name] = core.ValNull()
		}
	}
}

// TODO: fetch entities etc
