

package sales_order

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedsearch"
	"retail-insight-service-core-workspace/lib/sales_line"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
)

type SalesOrderRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableSalesOrderRequest struct {
	request *SalesOrderRequest
}

func NewSalesOrderRequest() *SalesOrderRequest {
	r := &SalesOrderRequest{
		Query: core.NewSelectQuery("Sales Order"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewSalesOrderMinimalRequest() *SalesOrderRequest {
	r := NewSalesOrderRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *SalesOrderRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *SalesOrderRequest) FilterByJson(source []byte) (*SalesOrderRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *SalesOrderRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *SalesOrderRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *SalesOrderRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedSalesOrder().EntityDescriptor()
}

func (r *SalesOrderRequest) NewRelationEntity() core.Entity {
	return newLoadedSalesOrder()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *SalesOrderRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *SalesOrderRequest) teaqlHydrateQueryRecord(rec core.Record) (*SalesOrder, error) {
	entity := newLoadedSalesOrder()
	if err := entity.FromRecord(rec); err != nil { return nil, err }
	if relationValue, selected := rec["retailStoreEntity"]; selected {
		entity.markRelationLoaded("retailStoreEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["retailStoreEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("retailStoreEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["memberAccountEntity"]; selected {
		entity.markRelationLoaded("memberAccountEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["memberAccountEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("memberAccountEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["salesChannelEntity"]; selected {
		entity.markRelationLoaded("salesChannelEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["salesChannelEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("salesChannelEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["orderStatusEntity"]; selected {
		entity.markRelationLoaded("orderStatusEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["orderStatusEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("orderStatusEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["salesLineList"]; selected {
		entity.markRelationLoaded("salesLineList")
		factory := r.relationFactories["salesLineList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation salesLineList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation salesLineList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*sales_line.SalesLine)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation salesLineList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.SalesLineList().Add(childEntity)
			}}
	return entity, nil
}

func (r *SalesOrderRequest) Comment(comment string) *SalesOrderRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *SalesOrderRequest) Purpose(purpose string) *ExecutableSalesOrderRequest {
	r.purposeText = purpose
	return &ExecutableSalesOrderRequest{request: r}
}

func (r *ExecutableSalesOrderRequest) Comment(comment string) *ExecutableSalesOrderRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *SalesOrderRequest) Limit(limit uint64) *SalesOrderRequest {
	r.Query.Limit(limit)
	return r
}

func (r *SalesOrderRequest) Offset(offset uint64) *SalesOrderRequest {
	r.Query.Offset(offset)
	return r
}

func (r *SalesOrderRequest) OptimizeForContinuousPageFetch() *SalesOrderRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *SalesOrderRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *SalesOrderRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *SalesOrderRequest) OptimizePaginationWithIDSet() *SalesOrderRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *SalesOrderRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *SalesOrderRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *SalesOrderRequest) TopNProbeParentThreshold(threshold uint64) *SalesOrderRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeSalesOrderVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeSalesOrderVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *SalesOrderRequest) WithDeletedRows() *SalesOrderRequest {
	r.Query.Filter = removeSalesOrderVersionFilter(r.Query.Filter)
	return r
}

func (r *SalesOrderRequest) DeletedRowsOnly() *SalesOrderRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *SalesOrderRequest) SelectId() *SalesOrderRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *SalesOrderRequest) WithIdIs(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithIdIsNot(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithIdIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithIdNotIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithIdGreaterThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithIdGreaterThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithIdLessThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithIdLessThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithIdBetween(lower uint64, upper uint64) *SalesOrderRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithIdIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesOrderRequest) WithIdIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesOrderRequest) OrderByIdAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByIdDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectRetailStore() *SalesOrderRequest {
	r.Query.Project(teaqlRetailStoreStorageKey)
	return r
}

func (r *SalesOrderRequest) WithRetailStoreIs(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRetailStoreStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreIsNot(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRetailStoreStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRetailStoreStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreNotIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRetailStoreStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreGreaterThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRetailStoreStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreGreaterThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRetailStoreStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreLessThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRetailStoreStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreLessThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRetailStoreStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreBetween(lower uint64, upper uint64) *SalesOrderRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRetailStoreStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRetailStoreStorageKey))
	return r
}
func (r *SalesOrderRequest) WithRetailStoreIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRetailStoreStorageKey))
	return r
}
func (r *SalesOrderRequest) FacetByRetailStoreAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesOrderRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRetailStoreStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRetailStoreAs", Alias: &name, Relation: "retailStore"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesOrderRequest) OrderByRetailStoreAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlRetailStoreStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByRetailStoreDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlRetailStoreStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectMemberAccount() *SalesOrderRequest {
	r.Query.Project(teaqlMemberAccountStorageKey)
	return r
}

func (r *SalesOrderRequest) WithMemberAccountIs(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlMemberAccountStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountIsNot(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlMemberAccountStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlMemberAccountStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountNotIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlMemberAccountStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountGreaterThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlMemberAccountStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountGreaterThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlMemberAccountStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountLessThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlMemberAccountStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountLessThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlMemberAccountStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountBetween(lower uint64, upper uint64) *SalesOrderRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlMemberAccountStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlMemberAccountStorageKey))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlMemberAccountStorageKey))
	return r
}
func (r *SalesOrderRequest) FacetByMemberAccountAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesOrderRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlMemberAccountStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByMemberAccountAs", Alias: &name, Relation: "memberAccount"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesOrderRequest) OrderByMemberAccountAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlMemberAccountStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByMemberAccountDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlMemberAccountStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectSalesChannel() *SalesOrderRequest {
	r.Query.Project(teaqlSalesChannelStorageKey)
	return r
}

func (r *SalesOrderRequest) WithSalesChannelIs(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlSalesChannelStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelIsNot(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlSalesChannelStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlSalesChannelStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelNotIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlSalesChannelStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelGreaterThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlSalesChannelStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelGreaterThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlSalesChannelStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelLessThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlSalesChannelStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelLessThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlSalesChannelStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelBetween(lower uint64, upper uint64) *SalesOrderRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlSalesChannelStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlSalesChannelStorageKey))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlSalesChannelStorageKey))
	return r
}
func (r *SalesOrderRequest) FacetBySalesChannelAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesOrderRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlSalesChannelStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetBySalesChannelAs", Alias: &name, Relation: "salesChannel"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesOrderRequest) WithSalesChannelIsOnline() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlSalesChannelStorageKey, core.ValU64(1001)))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelIsCounter() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlSalesChannelStorageKey, core.ValU64(1002)))
	return r
}
func (r *SalesOrderRequest) OrderBySalesChannelAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlSalesChannelStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderBySalesChannelDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlSalesChannelStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectOrderStatus() *SalesOrderRequest {
	r.Query.Project(teaqlOrderStatusStorageKey)
	return r
}

func (r *SalesOrderRequest) WithOrderStatusIs(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlOrderStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIsNot(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlOrderStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlOrderStatusStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusNotIn(values []uint64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlOrderStatusStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusGreaterThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlOrderStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusGreaterThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlOrderStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusLessThan(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlOrderStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusLessThanOrEqualTo(value uint64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlOrderStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusBetween(lower uint64, upper uint64) *SalesOrderRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlOrderStatusStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlOrderStatusStorageKey))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlOrderStatusStorageKey))
	return r
}
func (r *SalesOrderRequest) FacetByOrderStatusAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesOrderRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlOrderStatusStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByOrderStatusAs", Alias: &name, Relation: "orderStatus"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIsDraft() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlOrderStatusStorageKey, core.ValU64(1001)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIsConfirmed() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlOrderStatusStorageKey, core.ValU64(1002)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIsPaid() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlOrderStatusStorageKey, core.ValU64(1003)))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusIsCancelled() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlOrderStatusStorageKey, core.ValU64(1004)))
	return r
}
func (r *SalesOrderRequest) OrderByOrderStatusAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlOrderStatusStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByOrderStatusDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlOrderStatusStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectOrderNumber() *SalesOrderRequest {
	r.Query.Project(teaqlOrderNumberStorageKey)
	return r
}

func (r *SalesOrderRequest) WithOrderNumberIs(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlOrderNumberStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberIsNot(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlOrderNumberStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberIn(values []string) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlOrderNumberStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberNotIn(values []string) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlOrderNumberStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberGreaterThan(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlOrderNumberStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberGreaterThanOrEqualTo(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlOrderNumberStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberLessThan(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlOrderNumberStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberLessThanOrEqualTo(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlOrderNumberStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberBetween(lower string, upper string) *SalesOrderRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlOrderNumberStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlOrderNumberStorageKey))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlOrderNumberStorageKey))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberContaining(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprContain(teaqlOrderNumberStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberNotContaining(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlOrderNumberStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberStartingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlOrderNumberStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberNotStartingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlOrderNumberStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberEndingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlOrderNumberStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberNotEndingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlOrderNumberStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithOrderNumberSoundingLike(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlOrderNumberStorageKey, core.ValText(term)))
	return r
}
func (r *SalesOrderRequest) OrderByOrderNumberAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlOrderNumberStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByOrderNumberDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlOrderNumberStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectBusinessDate() *SalesOrderRequest {
	r.Query.Project(teaqlBusinessDateStorageKey)
	return r
}

func (r *SalesOrderRequest) WithBusinessDateIs(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlBusinessDateStorageKey, core.ValDate(value)))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateIsNot(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlBusinessDateStorageKey, core.ValDate(value)))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateIn(values []time.Time) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDate(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlBusinessDateStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateNotIn(values []time.Time) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDate(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlBusinessDateStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateGreaterThan(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlBusinessDateStorageKey, core.ValDate(value)))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateGreaterThanOrEqualTo(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlBusinessDateStorageKey, core.ValDate(value)))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateLessThan(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlBusinessDateStorageKey, core.ValDate(value)))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateLessThanOrEqualTo(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlBusinessDateStorageKey, core.ValDate(value)))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateBetween(lower time.Time, upper time.Time) *SalesOrderRequest {
	value := lower
	from := core.ValDate(value)
	value = upper
	to := core.ValDate(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlBusinessDateStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlBusinessDateStorageKey))
	return r
}
func (r *SalesOrderRequest) WithBusinessDateIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlBusinessDateStorageKey))
	return r
}
func (r *SalesOrderRequest) OrderByBusinessDateAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlBusinessDateStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByBusinessDateDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlBusinessDateStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectCurrencyCode() *SalesOrderRequest {
	r.Query.Project(teaqlCurrencyCodeStorageKey)
	return r
}

func (r *SalesOrderRequest) WithCurrencyCodeIs(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCurrencyCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeIsNot(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCurrencyCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeIn(values []string) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCurrencyCodeStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeNotIn(values []string) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCurrencyCodeStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeGreaterThan(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCurrencyCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeGreaterThanOrEqualTo(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCurrencyCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeLessThan(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCurrencyCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeLessThanOrEqualTo(value string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCurrencyCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeBetween(lower string, upper string) *SalesOrderRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCurrencyCodeStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCurrencyCodeStorageKey))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCurrencyCodeStorageKey))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeContaining(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprContain(teaqlCurrencyCodeStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeNotContaining(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlCurrencyCodeStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeStartingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlCurrencyCodeStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeNotStartingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlCurrencyCodeStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeEndingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlCurrencyCodeStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeNotEndingWith(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlCurrencyCodeStorageKey, term))
	return r
}
func (r *SalesOrderRequest) WithCurrencyCodeSoundingLike(term string) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlCurrencyCodeStorageKey, core.ValText(term)))
	return r
}
func (r *SalesOrderRequest) OrderByCurrencyCodeAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlCurrencyCodeStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByCurrencyCodeDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlCurrencyCodeStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectTotalMinor() *SalesOrderRequest {
	r.Query.Project(teaqlTotalMinorStorageKey)
	return r
}

func (r *SalesOrderRequest) WithTotalMinorIs(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlTotalMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorIsNot(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlTotalMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorIn(values []int64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlTotalMinorStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorNotIn(values []int64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlTotalMinorStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorGreaterThan(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlTotalMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorGreaterThanOrEqualTo(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlTotalMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorLessThan(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlTotalMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorLessThanOrEqualTo(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlTotalMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorBetween(lower int64, upper int64) *SalesOrderRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlTotalMinorStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlTotalMinorStorageKey))
	return r
}
func (r *SalesOrderRequest) WithTotalMinorIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlTotalMinorStorageKey))
	return r
}
func (r *SalesOrderRequest) OrderByTotalMinorAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlTotalMinorStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByTotalMinorDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlTotalMinorStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectCostMinor() *SalesOrderRequest {
	r.Query.Project(teaqlCostMinorStorageKey)
	return r
}

func (r *SalesOrderRequest) WithCostMinorIs(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithCostMinorIsNot(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithCostMinorIn(values []int64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCostMinorStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithCostMinorNotIn(values []int64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCostMinorStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithCostMinorGreaterThan(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithCostMinorGreaterThanOrEqualTo(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithCostMinorLessThan(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithCostMinorLessThanOrEqualTo(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithCostMinorBetween(lower int64, upper int64) *SalesOrderRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCostMinorStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithCostMinorIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCostMinorStorageKey))
	return r
}
func (r *SalesOrderRequest) WithCostMinorIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCostMinorStorageKey))
	return r
}
func (r *SalesOrderRequest) OrderByCostMinorAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlCostMinorStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByCostMinorDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlCostMinorStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectCreateTime() *SalesOrderRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *SalesOrderRequest) WithCreateTimeIs(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeIsNot(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeIn(values []time.Time) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeNotIn(values []time.Time) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeGreaterThan(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeLessThan(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *SalesOrderRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesOrderRequest) WithCreateTimeIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesOrderRequest) OrderByCreateTimeAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByCreateTimeDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectUpdateTime() *SalesOrderRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *SalesOrderRequest) WithUpdateTimeIs(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeIsNot(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeIn(values []time.Time) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeNotIn(values []time.Time) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeGreaterThan(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeLessThan(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *SalesOrderRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesOrderRequest) WithUpdateTimeIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesOrderRequest) OrderByUpdateTimeAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByUpdateTimeDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *SalesOrderRequest) SelectVersion() *SalesOrderRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *SalesOrderRequest) WithVersionIs(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithVersionIsNot(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithVersionIn(values []int64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithVersionNotIn(values []int64) *SalesOrderRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesOrderRequest) WithVersionGreaterThan(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithVersionGreaterThanOrEqualTo(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithVersionLessThan(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithVersionLessThanOrEqualTo(value int64) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesOrderRequest) WithVersionBetween(lower int64, upper int64) *SalesOrderRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *SalesOrderRequest) WithVersionIsKnown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesOrderRequest) WithVersionIsUnknown() *SalesOrderRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesOrderRequest) OrderByVersionAsc() *SalesOrderRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *SalesOrderRequest) OrderByVersionDesc() *SalesOrderRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *SalesOrderRequest) SelectRetailStoreWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesOrderRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlRetailStoreStorageKey)
	r.Query.RelationQuerySelection("retailStoreEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectRetailStoreWith", Relation: "retailStoreEntity"}
	r.relationFactories["retailStoreEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}
func (r *SalesOrderRequest) SelectMemberAccountWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesOrderRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlMemberAccountStorageKey)
	r.Query.RelationQuerySelection("memberAccountEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectMemberAccountWith", Relation: "memberAccountEntity"}
	r.relationFactories["memberAccountEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}
func (r *SalesOrderRequest) SelectSalesChannelWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesOrderRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlSalesChannelStorageKey)
	r.Query.RelationQuerySelection("salesChannelEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesChannelWith", Relation: "salesChannelEntity"}
	r.relationFactories["salesChannelEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}
func (r *SalesOrderRequest) SelectOrderStatusWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesOrderRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlOrderStatusStorageKey)
	r.Query.RelationQuerySelection("orderStatusEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectOrderStatusWith", Relation: "orderStatusEntity"}
	r.relationFactories["orderStatusEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}

func (r *SalesOrderRequest) WithRetailStoreMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRetailStoreStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesOrderRequest) WithoutRetailStoreMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRetailStoreStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}
func (r *SalesOrderRequest) WithMemberAccountMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlMemberAccountStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesOrderRequest) WithoutMemberAccountMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlMemberAccountStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}
func (r *SalesOrderRequest) WithSalesChannelMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlSalesChannelStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesOrderRequest) WithoutSalesChannelMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlSalesChannelStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}
func (r *SalesOrderRequest) WithOrderStatusMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlOrderStatusStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesOrderRequest) WithoutOrderStatusMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlOrderStatusStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesOrderRequest) CountSalesLines() *SalesOrderRequest {
	return r.CountSalesLinesAs("countSalesLines")

}
func (r *SalesOrderRequest) CountSalesLinesAs(alias string) *SalesOrderRequest {
	r.CountSalesLinesWith(alias, sales_line.NewSalesLineRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	return r
}
func (r *SalesOrderRequest) CountSalesLinesWith(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesLinesWith", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *SalesOrderRequest) SumQuantityOfSalesLines() *SalesOrderRequest {
	return r.SumQuantityOfSalesLinesAs("sumQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SumQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MinQuantityOfSalesLines() *SalesOrderRequest {
	return r.MinQuantityOfSalesLinesAs("minQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MinQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MaxQuantityOfSalesLines() *SalesOrderRequest {
	return r.MaxQuantityOfSalesLinesAs("maxQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MaxQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) AvgQuantityOfSalesLines() *SalesOrderRequest {
	return r.AvgQuantityOfSalesLinesAs("avgQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) AvgQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) StandardDeviationQuantityOfSalesLines() *SalesOrderRequest {
	return r.StandardDeviationQuantityOfSalesLinesAs("standardDeviationQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) StandardDeviationQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationQuantityOfSalesLines() *SalesOrderRequest {
	return r.SquareRootOfPopulationStandardDeviationQuantityOfSalesLinesAs("squareRootOfPopulationStandardDeviationQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SampleVarianceQuantityOfSalesLines() *SalesOrderRequest {
	return r.SampleVarianceQuantityOfSalesLinesAs("sampleVarianceQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SampleVarianceQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SamplePopulationVarianceQuantityOfSalesLines() *SalesOrderRequest {
	return r.SamplePopulationVarianceQuantityOfSalesLinesAs("samplePopulationVarianceQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SamplePopulationVarianceQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SumUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.SumUnitPriceMinorOfSalesLinesAs("sumUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SumUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MinUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.MinUnitPriceMinorOfSalesLinesAs("minUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MinUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MaxUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.MaxUnitPriceMinorOfSalesLinesAs("maxUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MaxUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) AvgUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.AvgUnitPriceMinorOfSalesLinesAs("avgUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) AvgUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) StandardDeviationUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.StandardDeviationUnitPriceMinorOfSalesLinesAs("standardDeviationUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) StandardDeviationUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SampleVarianceUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.SampleVarianceUnitPriceMinorOfSalesLinesAs("sampleVarianceUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SampleVarianceUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SamplePopulationVarianceUnitPriceMinorOfSalesLines() *SalesOrderRequest {
	return r.SamplePopulationVarianceUnitPriceMinorOfSalesLinesAs("samplePopulationVarianceUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SamplePopulationVarianceUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SumDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.SumDiscountMinorOfSalesLinesAs("sumDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SumDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MinDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.MinDiscountMinorOfSalesLinesAs("minDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MinDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MaxDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.MaxDiscountMinorOfSalesLinesAs("maxDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MaxDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) AvgDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.AvgDiscountMinorOfSalesLinesAs("avgDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) AvgDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) StandardDeviationDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.StandardDeviationDiscountMinorOfSalesLinesAs("standardDeviationDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) StandardDeviationDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SampleVarianceDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.SampleVarianceDiscountMinorOfSalesLinesAs("sampleVarianceDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SampleVarianceDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SamplePopulationVarianceDiscountMinorOfSalesLines() *SalesOrderRequest {
	return r.SamplePopulationVarianceDiscountMinorOfSalesLinesAs("samplePopulationVarianceDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SamplePopulationVarianceDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SumLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.SumLineAmountMinorOfSalesLinesAs("sumLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SumLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MinLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.MinLineAmountMinorOfSalesLinesAs("minLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MinLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MaxLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.MaxLineAmountMinorOfSalesLinesAs("maxLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MaxLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) AvgLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.AvgLineAmountMinorOfSalesLinesAs("avgLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) AvgLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) StandardDeviationLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.StandardDeviationLineAmountMinorOfSalesLinesAs("standardDeviationLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) StandardDeviationLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SampleVarianceLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.SampleVarianceLineAmountMinorOfSalesLinesAs("sampleVarianceLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SampleVarianceLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SamplePopulationVarianceLineAmountMinorOfSalesLines() *SalesOrderRequest {
	return r.SamplePopulationVarianceLineAmountMinorOfSalesLinesAs("samplePopulationVarianceLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SamplePopulationVarianceLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SumUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.SumUnitCostMinorOfSalesLinesAs("sumUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SumUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MinUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.MinUnitCostMinorOfSalesLinesAs("minUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MinUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MaxUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.MaxUnitCostMinorOfSalesLinesAs("maxUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MaxUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) AvgUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.AvgUnitCostMinorOfSalesLinesAs("avgUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) AvgUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) StandardDeviationUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.StandardDeviationUnitCostMinorOfSalesLinesAs("standardDeviationUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) StandardDeviationUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SampleVarianceUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.SampleVarianceUnitCostMinorOfSalesLinesAs("sampleVarianceUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SampleVarianceUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) SamplePopulationVarianceUnitCostMinorOfSalesLines() *SalesOrderRequest {
	return r.SamplePopulationVarianceUnitCostMinorOfSalesLinesAs("samplePopulationVarianceUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) SamplePopulationVarianceUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MinCreateTimeOfSalesLines() *SalesOrderRequest {
	return r.MinCreateTimeOfSalesLinesAs("minCreateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MinCreateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MaxCreateTimeOfSalesLines() *SalesOrderRequest {
	return r.MaxCreateTimeOfSalesLinesAs("maxCreateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MaxCreateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MinUpdateTimeOfSalesLines() *SalesOrderRequest {
	return r.MinUpdateTimeOfSalesLinesAs("minUpdateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MinUpdateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) MaxUpdateTimeOfSalesLines() *SalesOrderRequest {
	return r.MaxUpdateTimeOfSalesLinesAs("maxUpdateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *SalesOrderRequest) MaxUpdateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *SalesOrderRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesOrderRequest) StatsFromSalesLines(child *sales_line.SalesLineRequest) *SalesOrderRequest {
	return r.StatsFromSalesLinesAs("refinements", child)
}

func (r *SalesOrderRequest) StatsFromSalesLinesAs(alias string, child *sales_line.SalesLineRequest, singleResult ...bool) *SalesOrderRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromSalesLinesAs requires a child and at most one scalar flag")
		return r
	}
	// Older runtimes can still run ordinary queries. Reject unsupported projections at execution.
	registrar, ok := any(r.Query).(interface {
		StatsFrom(string, string, *core.SelectQuery, bool, *core.QueryOperation) error
	})
	if !ok {
		r.statsErr = fmt.Errorf("grouped statistics require a runtime with SelectQuery.StatsFrom")
		return r
	}
	r.statsErr = registrar.StatsFrom("salesLineList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromSalesLinesAs", Alias: &alias, Relation: "salesLineList"})
	return r
}

func (r *SalesOrderRequest) SelectSalesLineList() *SalesOrderRequest {
	return r.SelectSalesLineListWith(sales_line.NewSalesLineRequest())
}

func (r *SalesOrderRequest) SelectSalesLineListWith(child *sales_line.SalesLineRequest) *SalesOrderRequest {
	r.Query.RelationQuerySelection("salesLineList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesLineListWith", Relation: "salesLineList"}
	r.relationFactories["salesLineList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *SalesOrderRequest) HaveSalesLines() *SalesOrderRequest {
	return r.WithSalesLineListMatching(sales_line.NewSalesLineRequest())
}

func (r *SalesOrderRequest) HaveNoSalesLines() *SalesOrderRequest {
	return r.WithoutSalesLineListMatching(sales_line.NewSalesLineRequest())
}

func (r *SalesOrderRequest) WithSalesLineListMatching(child *sales_line.SalesLineRequest) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_order_id"))
	return r
}

func (r *SalesOrderRequest) WithoutSalesLineListMatching(child *sales_line.SalesLineRequest) *SalesOrderRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_order_id"))
	return r
}

func (e *ExecutableSalesOrderRequest) NewEntity(context *runtime.UserContext) (*SalesOrder, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewSalesOrder(context)
}

func (e *ExecutableSalesOrderRequest) ExecuteForOne(context *runtime.UserContext) (*SalesOrder, error) {
	request := *e.request
	request.Query = e.request.Query.Clone()
	request.Query.Limit(1)
	executable := *e
	executable.request = &request
	list, err := executable.ExecuteForList(context)
	if err != nil {
		return nil, err
	}
	if len(list.Data) == 0 {
		return nil, nil // Or a specific Not Found error
	}
	return list.Data[0], nil
}

func (e *ExecutableSalesOrderRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*SalesOrder], error) {
	// Apply trusted policy once. The runtime owns the entire typed list lifecycle,
	// including optional exact count, facets and hydration failures.
	r := e.request
	if r.statsErr != nil { return nil, r.statsErr }
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { return nil, err }
	query := r.Query.Clone()
	query.Comment(r.commentText).Purpose(r.purposeText)
	query, plan, err := runtime.CaptureQueryPlan(query, r.queryOptions)
	if err != nil { return nil, err }
	query = plan.WithQueryDiagnostics(query)
	authorized, err := context.PrepareEntityQuery(query)
	if err != nil { return nil, err }
	dsRaw := context.GetResource("dataService")
	ds, ok := dsRaw.(data_service.QueryExecutor)
	if !ok { return nil, fmt.Errorf("dataService does not implement data_service.QueryExecutor") }
	service := runtime.NewRuntimeDataService(context.Metadata, ds)
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*SalesOrder, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableSalesOrderRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*SalesOrder) error) error {
	r := e.request
	if r.statsErr != nil { return r.statsErr }
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { return err }
	if yield == nil {
		return fmt.Errorf("stream consumer must not be nil")
	}
	query := r.Query.Clone()
	query.Comment(r.commentText).Purpose(r.purposeText)
	query, err := runtime.CaptureStreamQuery(query, r.queryOptions)
	if err != nil { return err }
	authorized, err := context.PrepareEntityQuery(query)
	if err != nil { return err }
	dsRaw := context.GetResource("dataService")
	ds, ok := dsRaw.(data_service.StreamQueryExecutor)
	if !ok {
		return fmt.Errorf("dataService does not implement data_service.StreamQueryExecutor")
	}
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*SalesOrder, error) {
		entity := newLoadedSalesOrder()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableSalesOrderRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableSalesOrderRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
	r := e.request
	if r.statsErr != nil { return nil, nil, nil, r.statsErr }
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { return nil, nil, nil, err }
	query := r.Query.Clone()
	query.Comment(r.commentText).Purpose(r.purposeText)
	query, plan, err := runtime.CaptureQueryPlan(query, r.queryOptions)
	if err != nil { return nil, nil, nil, err }
	query = plan.WithQueryDiagnostics(query)
	authorized, err := context.PrepareQuery(query)
	if err != nil { return nil, nil, nil, err }

	dsRaw := context.GetResource("dataService")
	if dsRaw == nil {
		return nil, nil, nil, fmt.Errorf("dataService not found in UserContext")
	}

	ds, ok := dsRaw.(data_service.QueryExecutor)
	if !ok {
		return nil, nil, nil, fmt.Errorf("dataService does not implement data_service.QueryExecutor")
	}

	rows, err := runtime.NewRuntimeDataService(context.Metadata, ds).FetchAllWithFacetPlan(context, authorized, plan)
	if err != nil {
		return nil, nil, nil, err
	}
	return rows, authorized, plan, nil
}

// ExecuteForRows preserves aggregate/group projections as records while keeping
// the cross-language SmartList result boundary.
func (e *ExecutableSalesOrderRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *SalesOrderRequest) Count() *SalesOrderRequest {
	return r.CountAs("count")
}

func (r *SalesOrderRequest) CountAs(alias string) *SalesOrderRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}

func (r *SalesOrderRequest) MinTotalMinor() *SalesOrderRequest {
	return r.MinTotalMinorAs("minOfTotalMinor")
}

func (r *SalesOrderRequest) MinTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.Min(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) MaxTotalMinor() *SalesOrderRequest {
	return r.MaxTotalMinorAs("maxOfTotalMinor")
}

func (r *SalesOrderRequest) MaxTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.Max(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) SumTotalMinor() *SalesOrderRequest {
	return r.SumTotalMinorAs("sumOfTotalMinor")
}

func (r *SalesOrderRequest) SumTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.Sum(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) AvgTotalMinor() *SalesOrderRequest {
	return r.AvgTotalMinorAs("avgOfTotalMinor")
}

func (r *SalesOrderRequest) AvgTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.Avg(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) StddevTotalMinor() *SalesOrderRequest {
	return r.StddevTotalMinorAs("standardDeviationOfTotalMinor")
}

func (r *SalesOrderRequest) StddevTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.Stddev(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) StddevPopTotalMinor() *SalesOrderRequest {
	return r.StddevPopTotalMinorAs("squareRootOfPopulationStandardDeviationOfTotalMinor")
}

func (r *SalesOrderRequest) StddevPopTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.StddevPop(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) VarSampTotalMinor() *SalesOrderRequest {
	return r.VarSampTotalMinorAs("sampleVarianceOfTotalMinor")
}

func (r *SalesOrderRequest) VarSampTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.VarSamp(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) VarPopTotalMinor() *SalesOrderRequest {
	return r.VarPopTotalMinorAs("samplePopulationVarianceOfTotalMinor")
}

func (r *SalesOrderRequest) VarPopTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.VarPop(teaqlTotalMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) MinCostMinor() *SalesOrderRequest {
	return r.MinCostMinorAs("minOfCostMinor")
}

func (r *SalesOrderRequest) MinCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.Min(teaqlCostMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) MaxCostMinor() *SalesOrderRequest {
	return r.MaxCostMinorAs("maxOfCostMinor")
}

func (r *SalesOrderRequest) MaxCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.Max(teaqlCostMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) SumCostMinor() *SalesOrderRequest {
	return r.SumCostMinorAs("sumOfCostMinor")
}

func (r *SalesOrderRequest) SumCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.Sum(teaqlCostMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) AvgCostMinor() *SalesOrderRequest {
	return r.AvgCostMinorAs("avgOfCostMinor")
}

func (r *SalesOrderRequest) AvgCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.Avg(teaqlCostMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) StddevCostMinor() *SalesOrderRequest {
	return r.StddevCostMinorAs("standardDeviationOfCostMinor")
}

func (r *SalesOrderRequest) StddevCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.Stddev(teaqlCostMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) StddevPopCostMinor() *SalesOrderRequest {
	return r.StddevPopCostMinorAs("squareRootOfPopulationStandardDeviationOfCostMinor")
}

func (r *SalesOrderRequest) StddevPopCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.StddevPop(teaqlCostMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) VarSampCostMinor() *SalesOrderRequest {
	return r.VarSampCostMinorAs("sampleVarianceOfCostMinor")
}

func (r *SalesOrderRequest) VarSampCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.VarSamp(teaqlCostMinorStorageKey, alias)
	return r
}
func (r *SalesOrderRequest) VarPopCostMinor() *SalesOrderRequest {
	return r.VarPopCostMinorAs("samplePopulationVarianceOfCostMinor")
}

func (r *SalesOrderRequest) VarPopCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.VarPop(teaqlCostMinorStorageKey, alias)
	return r
}

func (r *SalesOrderRequest) GroupById() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByIdAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByRetailStore() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlRetailStoreStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByRetailStoreAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlRetailStoreStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRetailStoreStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByMemberAccount() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlMemberAccountStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByMemberAccountAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlMemberAccountStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlMemberAccountStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupBySalesChannel() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlSalesChannelStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupBySalesChannelAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlSalesChannelStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlSalesChannelStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByOrderStatus() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlOrderStatusStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByOrderStatusAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlOrderStatusStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlOrderStatusStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByOrderNumber() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlOrderNumberStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByOrderNumberAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlOrderNumberStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlOrderNumberStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByBusinessDate() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlBusinessDateStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByBusinessDateAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlBusinessDateStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlBusinessDateStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByCurrencyCode() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlCurrencyCodeStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByCurrencyCodeAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlCurrencyCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCurrencyCodeStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByTotalMinor() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlTotalMinorStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByTotalMinorAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlTotalMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlTotalMinorStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByCostMinor() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlCostMinorStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByCostMinorAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlCostMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCostMinorStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByCreateTime() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByCreateTimeAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByUpdateTime() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByUpdateTimeAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesOrderRequest) GroupByVersion() *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *SalesOrderRequest) GroupByVersionAs(alias string) *SalesOrderRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
