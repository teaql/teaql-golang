

package sales_region

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedsearch"
	"retail-insight-service-core-workspace/lib/retail_store"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
)

type SalesRegionRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableSalesRegionRequest struct {
	request *SalesRegionRequest
}

func NewSalesRegionRequest() *SalesRegionRequest {
	r := &SalesRegionRequest{
		Query: core.NewSelectQuery("Sales Region"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewSalesRegionMinimalRequest() *SalesRegionRequest {
	r := NewSalesRegionRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *SalesRegionRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *SalesRegionRequest) FilterByJson(source []byte) (*SalesRegionRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *SalesRegionRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *SalesRegionRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *SalesRegionRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedSalesRegion().EntityDescriptor()
}

func (r *SalesRegionRequest) NewRelationEntity() core.Entity {
	return newLoadedSalesRegion()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *SalesRegionRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *SalesRegionRequest) teaqlHydrateQueryRecord(rec core.Record) (*SalesRegion, error) {
	entity := newLoadedSalesRegion()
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
	if relationValue, selected := rec["retailStoreList"]; selected {
		entity.markRelationLoaded("retailStoreList")
		factory := r.relationFactories["retailStoreList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation retailStoreList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation retailStoreList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*retail_store.RetailStore)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation retailStoreList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.RetailStoreList().Add(childEntity)
			}}
	return entity, nil
}

func (r *SalesRegionRequest) Comment(comment string) *SalesRegionRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *SalesRegionRequest) Purpose(purpose string) *ExecutableSalesRegionRequest {
	r.purposeText = purpose
	return &ExecutableSalesRegionRequest{request: r}
}

func (r *ExecutableSalesRegionRequest) Comment(comment string) *ExecutableSalesRegionRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *SalesRegionRequest) Limit(limit uint64) *SalesRegionRequest {
	r.Query.Limit(limit)
	return r
}

func (r *SalesRegionRequest) Offset(offset uint64) *SalesRegionRequest {
	r.Query.Offset(offset)
	return r
}

func (r *SalesRegionRequest) OptimizeForContinuousPageFetch() *SalesRegionRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *SalesRegionRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *SalesRegionRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *SalesRegionRequest) OptimizePaginationWithIDSet() *SalesRegionRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *SalesRegionRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *SalesRegionRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *SalesRegionRequest) TopNProbeParentThreshold(threshold uint64) *SalesRegionRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeSalesRegionVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeSalesRegionVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *SalesRegionRequest) WithDeletedRows() *SalesRegionRequest {
	r.Query.Filter = removeSalesRegionVersionFilter(r.Query.Filter)
	return r
}

func (r *SalesRegionRequest) DeletedRowsOnly() *SalesRegionRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *SalesRegionRequest) SelectId() *SalesRegionRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *SalesRegionRequest) WithIdIs(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithIdIsNot(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithIdIn(values []uint64) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithIdNotIn(values []uint64) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithIdGreaterThan(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithIdGreaterThanOrEqualTo(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithIdLessThan(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithIdLessThanOrEqualTo(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithIdBetween(lower uint64, upper uint64) *SalesRegionRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *SalesRegionRequest) WithIdIsKnown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesRegionRequest) WithIdIsUnknown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesRegionRequest) OrderByIdAsc() *SalesRegionRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *SalesRegionRequest) OrderByIdDesc() *SalesRegionRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *SalesRegionRequest) SelectRetailGroup() *SalesRegionRequest {
	r.Query.Project(teaqlRetailGroupStorageKey)
	return r
}

func (r *SalesRegionRequest) WithRetailGroupIs(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupIsNot(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupIn(values []uint64) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupNotIn(values []uint64) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupGreaterThan(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupGreaterThanOrEqualTo(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupLessThan(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupLessThanOrEqualTo(value uint64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupBetween(lower uint64, upper uint64) *SalesRegionRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRetailGroupStorageKey, from, to))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupIsKnown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *SalesRegionRequest) WithRetailGroupIsUnknown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *SalesRegionRequest) FacetByRetailGroupAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesRegionRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRetailGroupStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRetailGroupAs", Alias: &name, Relation: "retailGroup"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesRegionRequest) OrderByRetailGroupAsc() *SalesRegionRequest {
	r.Query.OrderAsc(teaqlRetailGroupStorageKey)
	return r
}
func (r *SalesRegionRequest) OrderByRetailGroupDesc() *SalesRegionRequest {
	r.Query.OrderDesc(teaqlRetailGroupStorageKey)
	return r
}
func (r *SalesRegionRequest) SelectRegionCode() *SalesRegionRequest {
	r.Query.Project(teaqlRegionCodeStorageKey)
	return r
}

func (r *SalesRegionRequest) WithRegionCodeIs(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRegionCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeIsNot(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRegionCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeIn(values []string) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRegionCodeStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeNotIn(values []string) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRegionCodeStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeGreaterThan(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRegionCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeGreaterThanOrEqualTo(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRegionCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeLessThan(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRegionCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeLessThanOrEqualTo(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRegionCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeBetween(lower string, upper string) *SalesRegionRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRegionCodeStorageKey, from, to))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeIsKnown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRegionCodeStorageKey))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeIsUnknown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRegionCodeStorageKey))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeContaining(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprContain(teaqlRegionCodeStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeNotContaining(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlRegionCodeStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeStartingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlRegionCodeStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeNotStartingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlRegionCodeStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeEndingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlRegionCodeStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeNotEndingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlRegionCodeStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithRegionCodeSoundingLike(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlRegionCodeStorageKey, core.ValText(term)))
	return r
}
func (r *SalesRegionRequest) OrderByRegionCodeAsc() *SalesRegionRequest {
	r.Query.OrderAsc(teaqlRegionCodeStorageKey)
	return r
}
func (r *SalesRegionRequest) OrderByRegionCodeDesc() *SalesRegionRequest {
	r.Query.OrderDesc(teaqlRegionCodeStorageKey)
	return r
}
func (r *SalesRegionRequest) SelectName() *SalesRegionRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *SalesRegionRequest) WithNameIs(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithNameIsNot(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithNameIn(values []string) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithNameNotIn(values []string) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithNameGreaterThan(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithNameGreaterThanOrEqualTo(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithNameLessThan(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithNameLessThanOrEqualTo(value string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesRegionRequest) WithNameBetween(lower string, upper string) *SalesRegionRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *SalesRegionRequest) WithNameIsKnown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *SalesRegionRequest) WithNameIsUnknown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *SalesRegionRequest) WithNameContaining(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithNameNotContaining(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithNameStartingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithNameNotStartingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithNameEndingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithNameNotEndingWith(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesRegionRequest) WithNameSoundingLike(term string) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *SalesRegionRequest) OrderByNameAsc() *SalesRegionRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *SalesRegionRequest) OrderByNameDesc() *SalesRegionRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *SalesRegionRequest) SelectCreateTime() *SalesRegionRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *SalesRegionRequest) WithCreateTimeIs(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeIsNot(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeIn(values []time.Time) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeNotIn(values []time.Time) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeGreaterThan(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeLessThan(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *SalesRegionRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeIsKnown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesRegionRequest) WithCreateTimeIsUnknown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesRegionRequest) OrderByCreateTimeAsc() *SalesRegionRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *SalesRegionRequest) OrderByCreateTimeDesc() *SalesRegionRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *SalesRegionRequest) SelectUpdateTime() *SalesRegionRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *SalesRegionRequest) WithUpdateTimeIs(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeIsNot(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeIn(values []time.Time) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeNotIn(values []time.Time) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeGreaterThan(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeLessThan(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *SalesRegionRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeIsKnown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesRegionRequest) WithUpdateTimeIsUnknown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesRegionRequest) OrderByUpdateTimeAsc() *SalesRegionRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *SalesRegionRequest) OrderByUpdateTimeDesc() *SalesRegionRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *SalesRegionRequest) SelectVersion() *SalesRegionRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *SalesRegionRequest) WithVersionIs(value int64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesRegionRequest) WithVersionIsNot(value int64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesRegionRequest) WithVersionIn(values []int64) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithVersionNotIn(values []int64) *SalesRegionRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesRegionRequest) WithVersionGreaterThan(value int64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesRegionRequest) WithVersionGreaterThanOrEqualTo(value int64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesRegionRequest) WithVersionLessThan(value int64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesRegionRequest) WithVersionLessThanOrEqualTo(value int64) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesRegionRequest) WithVersionBetween(lower int64, upper int64) *SalesRegionRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *SalesRegionRequest) WithVersionIsKnown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesRegionRequest) WithVersionIsUnknown() *SalesRegionRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesRegionRequest) OrderByVersionAsc() *SalesRegionRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *SalesRegionRequest) OrderByVersionDesc() *SalesRegionRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *SalesRegionRequest) SelectRetailGroupWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesRegionRequest {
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

func (r *SalesRegionRequest) WithRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesRegionRequest) WithoutRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesRegionRequest) CountRetailStores() *SalesRegionRequest {
	return r.CountRetailStoresAs("countRetailStores")

}
func (r *SalesRegionRequest) CountRetailStoresAs(alias string) *SalesRegionRequest {
	r.CountRetailStoresWith(alias, retail_store.NewRetailStoreRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	return r
}
func (r *SalesRegionRequest) CountRetailStoresWith(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountRetailStoresWith", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *SalesRegionRequest) SumFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.SumFloorSqmOfRetailStoresAs("sumFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) SumFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) MinFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.MinFloorSqmOfRetailStoresAs("minFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) MinFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) MaxFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.MaxFloorSqmOfRetailStoresAs("maxFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) MaxFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) AvgFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.AvgFloorSqmOfRetailStoresAs("avgFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) AvgFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) StandardDeviationFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.StandardDeviationFloorSqmOfRetailStoresAs("standardDeviationFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) StandardDeviationFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) SquareRootOfPopulationStandardDeviationFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.SquareRootOfPopulationStandardDeviationFloorSqmOfRetailStoresAs("squareRootOfPopulationStandardDeviationFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) SquareRootOfPopulationStandardDeviationFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) SampleVarianceFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.SampleVarianceFloorSqmOfRetailStoresAs("sampleVarianceFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) SampleVarianceFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) SamplePopulationVarianceFloorSqmOfRetailStores() *SalesRegionRequest {
	return r.SamplePopulationVarianceFloorSqmOfRetailStoresAs("samplePopulationVarianceFloorSqmOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) SamplePopulationVarianceFloorSqmOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("floor_sqm", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceFloorSqmOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) MinCreateTimeOfRetailStores() *SalesRegionRequest {
	return r.MinCreateTimeOfRetailStoresAs("minCreateTimeOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) MinCreateTimeOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) MaxCreateTimeOfRetailStores() *SalesRegionRequest {
	return r.MaxCreateTimeOfRetailStoresAs("maxCreateTimeOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) MaxCreateTimeOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) MinUpdateTimeOfRetailStores() *SalesRegionRequest {
	return r.MinUpdateTimeOfRetailStoresAs("minUpdateTimeOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) MinUpdateTimeOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) MaxUpdateTimeOfRetailStores() *SalesRegionRequest {
	return r.MaxUpdateTimeOfRetailStoresAs("maxUpdateTimeOfRetailStores", retail_store.NewRetailStoreRequest())
}
func (r *SalesRegionRequest) MaxUpdateTimeOfRetailStoresAs(alias string, child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("retailStoreList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfRetailStoresAs", Alias: &alias, Relation: "retailStoreList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesRegionRequest) StatsFromRetailStores(child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	return r.StatsFromRetailStoresAs("refinements", child)
}

func (r *SalesRegionRequest) StatsFromRetailStoresAs(alias string, child *retail_store.RetailStoreRequest, singleResult ...bool) *SalesRegionRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromRetailStoresAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("retailStoreList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromRetailStoresAs", Alias: &alias, Relation: "retailStoreList"})
	return r
}

func (r *SalesRegionRequest) SelectRetailStoreList() *SalesRegionRequest {
	return r.SelectRetailStoreListWith(retail_store.NewRetailStoreRequest())
}

func (r *SalesRegionRequest) SelectRetailStoreListWith(child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	r.Query.RelationQuerySelection("retailStoreList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectRetailStoreListWith", Relation: "retailStoreList"}
	r.relationFactories["retailStoreList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *SalesRegionRequest) HaveRetailStores() *SalesRegionRequest {
	return r.WithRetailStoreListMatching(retail_store.NewRetailStoreRequest())
}

func (r *SalesRegionRequest) HaveNoRetailStores() *SalesRegionRequest {
	return r.WithoutRetailStoreListMatching(retail_store.NewRetailStoreRequest())
}

func (r *SalesRegionRequest) WithRetailStoreListMatching(child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_region_id"))
	return r
}

func (r *SalesRegionRequest) WithoutRetailStoreListMatching(child *retail_store.RetailStoreRequest) *SalesRegionRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_region_id"))
	return r
}

func (e *ExecutableSalesRegionRequest) NewEntity(context *runtime.UserContext) (*SalesRegion, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewSalesRegion(context)
}

func (e *ExecutableSalesRegionRequest) ExecuteForOne(context *runtime.UserContext) (*SalesRegion, error) {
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

func (e *ExecutableSalesRegionRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*SalesRegion], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*SalesRegion, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableSalesRegionRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*SalesRegion) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*SalesRegion, error) {
		entity := newLoadedSalesRegion()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableSalesRegionRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableSalesRegionRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableSalesRegionRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *SalesRegionRequest) Count() *SalesRegionRequest {
	return r.CountAs("count")
}

func (r *SalesRegionRequest) CountAs(alias string) *SalesRegionRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}


func (r *SalesRegionRequest) GroupById() *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *SalesRegionRequest) GroupByIdAs(alias string) *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *SalesRegionRequest) GroupByRetailGroup() *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	return r
}

func (r *SalesRegionRequest) GroupByRetailGroupAs(alias string) *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *SalesRegionRequest) GroupByRegionCode() *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlRegionCodeStorageKey)
	return r
}

func (r *SalesRegionRequest) GroupByRegionCodeAs(alias string) *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlRegionCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRegionCodeStorageKey))
	return r
}
func (r *SalesRegionRequest) GroupByName() *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *SalesRegionRequest) GroupByNameAs(alias string) *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *SalesRegionRequest) GroupByCreateTime() *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *SalesRegionRequest) GroupByCreateTimeAs(alias string) *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesRegionRequest) GroupByUpdateTime() *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *SalesRegionRequest) GroupByUpdateTimeAs(alias string) *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesRegionRequest) GroupByVersion() *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *SalesRegionRequest) GroupByVersionAs(alias string) *SalesRegionRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
