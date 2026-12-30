

package member_account

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedsearch"
	"retail-insight-service-core-workspace/lib/sales_order"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
)

type MemberAccountRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableMemberAccountRequest struct {
	request *MemberAccountRequest
}

func NewMemberAccountRequest() *MemberAccountRequest {
	r := &MemberAccountRequest{
		Query: core.NewSelectQuery("Member Account"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewMemberAccountMinimalRequest() *MemberAccountRequest {
	r := NewMemberAccountRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *MemberAccountRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *MemberAccountRequest) FilterByJson(source []byte) (*MemberAccountRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *MemberAccountRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *MemberAccountRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *MemberAccountRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedMemberAccount().EntityDescriptor()
}

func (r *MemberAccountRequest) NewRelationEntity() core.Entity {
	return newLoadedMemberAccount()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *MemberAccountRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *MemberAccountRequest) teaqlHydrateQueryRecord(rec core.Record) (*MemberAccount, error) {
	entity := newLoadedMemberAccount()
	if err := entity.FromRecord(rec); err != nil { return nil, err }
	if relationValue, selected := rec["retailGroupEntity"]; selected {
		entity.markRelationLoaded("retailGroupEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["retailGroupEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("retailGroupEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["salesOrderList"]; selected {
		entity.markRelationLoaded("salesOrderList")
		factory := r.relationFactories["salesOrderList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation salesOrderList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation salesOrderList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*sales_order.SalesOrder)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation salesOrderList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.SalesOrderList().Add(childEntity)
			}}
	return entity, nil
}

func (r *MemberAccountRequest) Comment(comment string) *MemberAccountRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *MemberAccountRequest) Purpose(purpose string) *ExecutableMemberAccountRequest {
	r.purposeText = purpose
	return &ExecutableMemberAccountRequest{request: r}
}

func (r *ExecutableMemberAccountRequest) Comment(comment string) *ExecutableMemberAccountRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *MemberAccountRequest) Limit(limit uint64) *MemberAccountRequest {
	r.Query.Limit(limit)
	return r
}

func (r *MemberAccountRequest) Offset(offset uint64) *MemberAccountRequest {
	r.Query.Offset(offset)
	return r
}

func (r *MemberAccountRequest) OptimizeForContinuousPageFetch() *MemberAccountRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *MemberAccountRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *MemberAccountRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *MemberAccountRequest) OptimizePaginationWithIDSet() *MemberAccountRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *MemberAccountRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *MemberAccountRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *MemberAccountRequest) TopNProbeParentThreshold(threshold uint64) *MemberAccountRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeMemberAccountVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeMemberAccountVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *MemberAccountRequest) WithDeletedRows() *MemberAccountRequest {
	r.Query.Filter = removeMemberAccountVersionFilter(r.Query.Filter)
	return r
}

func (r *MemberAccountRequest) DeletedRowsOnly() *MemberAccountRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *MemberAccountRequest) SelectId() *MemberAccountRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *MemberAccountRequest) WithIdIs(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithIdIsNot(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithIdIn(values []uint64) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithIdNotIn(values []uint64) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithIdGreaterThan(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithIdGreaterThanOrEqualTo(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithIdLessThan(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithIdLessThanOrEqualTo(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithIdBetween(lower uint64, upper uint64) *MemberAccountRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *MemberAccountRequest) WithIdIsKnown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *MemberAccountRequest) WithIdIsUnknown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *MemberAccountRequest) OrderByIdAsc() *MemberAccountRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *MemberAccountRequest) OrderByIdDesc() *MemberAccountRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *MemberAccountRequest) SelectRetailGroup() *MemberAccountRequest {
	r.Query.Project(teaqlRetailGroupStorageKey)
	return r
}

func (r *MemberAccountRequest) WithRetailGroupIs(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupIsNot(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupIn(values []uint64) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupNotIn(values []uint64) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupGreaterThan(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupGreaterThanOrEqualTo(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupLessThan(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupLessThanOrEqualTo(value uint64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupBetween(lower uint64, upper uint64) *MemberAccountRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRetailGroupStorageKey, from, to))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupIsKnown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *MemberAccountRequest) WithRetailGroupIsUnknown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *MemberAccountRequest) FacetByRetailGroupAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *MemberAccountRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRetailGroupStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRetailGroupAs", Alias: &name, Relation: "retailGroup"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *MemberAccountRequest) OrderByRetailGroupAsc() *MemberAccountRequest {
	r.Query.OrderAsc(teaqlRetailGroupStorageKey)
	return r
}
func (r *MemberAccountRequest) OrderByRetailGroupDesc() *MemberAccountRequest {
	r.Query.OrderDesc(teaqlRetailGroupStorageKey)
	return r
}
func (r *MemberAccountRequest) SelectMemberCode() *MemberAccountRequest {
	r.Query.Project(teaqlMemberCodeStorageKey)
	return r
}

func (r *MemberAccountRequest) WithMemberCodeIs(value string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprEq(teaqlMemberCodeStorageKey, core.ValText(value)))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeIsNot(value string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNe(teaqlMemberCodeStorageKey, core.ValText(value)))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeIn(values []string) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlMemberCodeStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeNotIn(values []string) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlMemberCodeStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeGreaterThan(value string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGt(teaqlMemberCodeStorageKey, core.ValText(value)))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeGreaterThanOrEqualTo(value string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGte(teaqlMemberCodeStorageKey, core.ValText(value)))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeLessThan(value string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLt(teaqlMemberCodeStorageKey, core.ValText(value)))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeLessThanOrEqualTo(value string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLte(teaqlMemberCodeStorageKey, core.ValText(value)))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeBetween(lower string, upper string) *MemberAccountRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlMemberCodeStorageKey, from, to))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeIsKnown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlMemberCodeStorageKey))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeIsUnknown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlMemberCodeStorageKey))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeContaining(term string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprContain(teaqlMemberCodeStorageKey, term))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeNotContaining(term string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlMemberCodeStorageKey, term))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeStartingWith(term string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlMemberCodeStorageKey, term))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeNotStartingWith(term string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlMemberCodeStorageKey, term))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeEndingWith(term string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlMemberCodeStorageKey, term))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeNotEndingWith(term string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlMemberCodeStorageKey, term))
	return r
}
func (r *MemberAccountRequest) WithMemberCodeSoundingLike(term string) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlMemberCodeStorageKey, core.ValText(term)))
	return r
}
func (r *MemberAccountRequest) OrderByMemberCodeAsc() *MemberAccountRequest {
	r.Query.OrderAsc(teaqlMemberCodeStorageKey)
	return r
}
func (r *MemberAccountRequest) OrderByMemberCodeDesc() *MemberAccountRequest {
	r.Query.OrderDesc(teaqlMemberCodeStorageKey)
	return r
}
func (r *MemberAccountRequest) SelectCreateTime() *MemberAccountRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *MemberAccountRequest) WithCreateTimeIs(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeIsNot(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeIn(values []time.Time) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeNotIn(values []time.Time) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeGreaterThan(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeLessThan(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *MemberAccountRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeIsKnown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *MemberAccountRequest) WithCreateTimeIsUnknown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *MemberAccountRequest) OrderByCreateTimeAsc() *MemberAccountRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *MemberAccountRequest) OrderByCreateTimeDesc() *MemberAccountRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *MemberAccountRequest) SelectUpdateTime() *MemberAccountRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *MemberAccountRequest) WithUpdateTimeIs(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeIsNot(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeIn(values []time.Time) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeNotIn(values []time.Time) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeGreaterThan(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeLessThan(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *MemberAccountRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeIsKnown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *MemberAccountRequest) WithUpdateTimeIsUnknown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *MemberAccountRequest) OrderByUpdateTimeAsc() *MemberAccountRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *MemberAccountRequest) OrderByUpdateTimeDesc() *MemberAccountRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *MemberAccountRequest) SelectVersion() *MemberAccountRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *MemberAccountRequest) WithVersionIs(value int64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *MemberAccountRequest) WithVersionIsNot(value int64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *MemberAccountRequest) WithVersionIn(values []int64) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithVersionNotIn(values []int64) *MemberAccountRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *MemberAccountRequest) WithVersionGreaterThan(value int64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *MemberAccountRequest) WithVersionGreaterThanOrEqualTo(value int64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *MemberAccountRequest) WithVersionLessThan(value int64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *MemberAccountRequest) WithVersionLessThanOrEqualTo(value int64) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *MemberAccountRequest) WithVersionBetween(lower int64, upper int64) *MemberAccountRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *MemberAccountRequest) WithVersionIsKnown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *MemberAccountRequest) WithVersionIsUnknown() *MemberAccountRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *MemberAccountRequest) OrderByVersionAsc() *MemberAccountRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *MemberAccountRequest) OrderByVersionDesc() *MemberAccountRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *MemberAccountRequest) SelectRetailGroupWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *MemberAccountRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlRetailGroupStorageKey)
	r.Query.RelationQuerySelection("retailGroupEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectRetailGroupWith", Relation: "retailGroupEntity"}
	r.relationFactories["retailGroupEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}

func (r *MemberAccountRequest) WithRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *MemberAccountRequest) WithoutRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *MemberAccountRequest) CountSalesOrders() *MemberAccountRequest {
	return r.CountSalesOrdersAs("countSalesOrders")

}
func (r *MemberAccountRequest) CountSalesOrdersAs(alias string) *MemberAccountRequest {
	r.CountSalesOrdersWith(alias, sales_order.NewSalesOrderRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	return r
}
func (r *MemberAccountRequest) CountSalesOrdersWith(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersWith", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *MemberAccountRequest) MinBusinessDateOfSalesOrders() *MemberAccountRequest {
	return r.MinBusinessDateOfSalesOrdersAs("minBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MinBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MaxBusinessDateOfSalesOrders() *MemberAccountRequest {
	return r.MaxBusinessDateOfSalesOrdersAs("maxBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MaxBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SumTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.SumTotalMinorOfSalesOrdersAs("sumTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SumTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MinTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.MinTotalMinorOfSalesOrdersAs("minTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MinTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MaxTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.MaxTotalMinorOfSalesOrdersAs("maxTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MaxTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) AvgTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.AvgTotalMinorOfSalesOrdersAs("avgTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) AvgTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) StandardDeviationTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.StandardDeviationTotalMinorOfSalesOrdersAs("standardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) StandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SampleVarianceTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.SampleVarianceTotalMinorOfSalesOrdersAs("sampleVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SampleVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SamplePopulationVarianceTotalMinorOfSalesOrders() *MemberAccountRequest {
	return r.SamplePopulationVarianceTotalMinorOfSalesOrdersAs("samplePopulationVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SamplePopulationVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SumCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.SumCostMinorOfSalesOrdersAs("sumCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SumCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MinCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.MinCostMinorOfSalesOrdersAs("minCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MinCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MaxCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.MaxCostMinorOfSalesOrdersAs("maxCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MaxCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) AvgCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.AvgCostMinorOfSalesOrdersAs("avgCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) AvgCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) StandardDeviationCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.StandardDeviationCostMinorOfSalesOrdersAs("standardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) StandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SampleVarianceCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.SampleVarianceCostMinorOfSalesOrdersAs("sampleVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SampleVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) SamplePopulationVarianceCostMinorOfSalesOrders() *MemberAccountRequest {
	return r.SamplePopulationVarianceCostMinorOfSalesOrdersAs("samplePopulationVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) SamplePopulationVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MinCreateTimeOfSalesOrders() *MemberAccountRequest {
	return r.MinCreateTimeOfSalesOrdersAs("minCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MinCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MaxCreateTimeOfSalesOrders() *MemberAccountRequest {
	return r.MaxCreateTimeOfSalesOrdersAs("maxCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MaxCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MinUpdateTimeOfSalesOrders() *MemberAccountRequest {
	return r.MinUpdateTimeOfSalesOrdersAs("minUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MinUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) MaxUpdateTimeOfSalesOrders() *MemberAccountRequest {
	return r.MaxUpdateTimeOfSalesOrdersAs("maxUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *MemberAccountRequest) MaxUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *MemberAccountRequest) StatsFromSalesOrders(child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	return r.StatsFromSalesOrdersAs("refinements", child)
}

func (r *MemberAccountRequest) StatsFromSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest, singleResult ...bool) *MemberAccountRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromSalesOrdersAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("salesOrderList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"})
	return r
}

func (r *MemberAccountRequest) SelectSalesOrderList() *MemberAccountRequest {
	return r.SelectSalesOrderListWith(sales_order.NewSalesOrderRequest())
}

func (r *MemberAccountRequest) SelectSalesOrderListWith(child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	r.Query.RelationQuerySelection("salesOrderList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesOrderListWith", Relation: "salesOrderList"}
	r.relationFactories["salesOrderList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *MemberAccountRequest) HaveSalesOrders() *MemberAccountRequest {
	return r.WithSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *MemberAccountRequest) HaveNoSalesOrders() *MemberAccountRequest {
	return r.WithoutSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *MemberAccountRequest) WithSalesOrderListMatching(child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "member_account_id"))
	return r
}

func (r *MemberAccountRequest) WithoutSalesOrderListMatching(child *sales_order.SalesOrderRequest) *MemberAccountRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "member_account_id"))
	return r
}

func (e *ExecutableMemberAccountRequest) NewEntity(context *runtime.UserContext) (*MemberAccount, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewMemberAccount(context)
}

func (e *ExecutableMemberAccountRequest) ExecuteForOne(context *runtime.UserContext) (*MemberAccount, error) {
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

func (e *ExecutableMemberAccountRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*MemberAccount], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*MemberAccount, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableMemberAccountRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*MemberAccount) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*MemberAccount, error) {
		entity := newLoadedMemberAccount()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableMemberAccountRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableMemberAccountRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableMemberAccountRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *MemberAccountRequest) Count() *MemberAccountRequest {
	return r.CountAs("count")
}

func (r *MemberAccountRequest) CountAs(alias string) *MemberAccountRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}


func (r *MemberAccountRequest) GroupById() *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *MemberAccountRequest) GroupByIdAs(alias string) *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *MemberAccountRequest) GroupByRetailGroup() *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	return r
}

func (r *MemberAccountRequest) GroupByRetailGroupAs(alias string) *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *MemberAccountRequest) GroupByMemberCode() *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlMemberCodeStorageKey)
	return r
}

func (r *MemberAccountRequest) GroupByMemberCodeAs(alias string) *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlMemberCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlMemberCodeStorageKey))
	return r
}
func (r *MemberAccountRequest) GroupByCreateTime() *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *MemberAccountRequest) GroupByCreateTimeAs(alias string) *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *MemberAccountRequest) GroupByUpdateTime() *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *MemberAccountRequest) GroupByUpdateTimeAs(alias string) *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *MemberAccountRequest) GroupByVersion() *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *MemberAccountRequest) GroupByVersionAs(alias string) *MemberAccountRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
