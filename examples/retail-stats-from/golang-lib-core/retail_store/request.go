

package retail_store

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

type RetailStoreRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableRetailStoreRequest struct {
	request *RetailStoreRequest
}

func NewRetailStoreRequest() *RetailStoreRequest {
	r := &RetailStoreRequest{
		Query: core.NewSelectQuery("Retail Store"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewRetailStoreMinimalRequest() *RetailStoreRequest {
	r := NewRetailStoreRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *RetailStoreRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *RetailStoreRequest) FilterByJson(source []byte) (*RetailStoreRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *RetailStoreRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *RetailStoreRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *RetailStoreRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedRetailStore().EntityDescriptor()
}

func (r *RetailStoreRequest) NewRelationEntity() core.Entity {
	return newLoadedRetailStore()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *RetailStoreRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *RetailStoreRequest) teaqlHydrateQueryRecord(rec core.Record) (*RetailStore, error) {
	entity := newLoadedRetailStore()
	if err := entity.FromRecord(rec); err != nil { return nil, err }
	if relationValue, selected := rec["salesRegionEntity"]; selected {
		entity.markRelationLoaded("salesRegionEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["salesRegionEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("salesRegionEntity", childEntity)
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

func (r *RetailStoreRequest) Comment(comment string) *RetailStoreRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *RetailStoreRequest) Purpose(purpose string) *ExecutableRetailStoreRequest {
	r.purposeText = purpose
	return &ExecutableRetailStoreRequest{request: r}
}

func (r *ExecutableRetailStoreRequest) Comment(comment string) *ExecutableRetailStoreRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *RetailStoreRequest) Limit(limit uint64) *RetailStoreRequest {
	r.Query.Limit(limit)
	return r
}

func (r *RetailStoreRequest) Offset(offset uint64) *RetailStoreRequest {
	r.Query.Offset(offset)
	return r
}

func (r *RetailStoreRequest) OptimizeForContinuousPageFetch() *RetailStoreRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *RetailStoreRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *RetailStoreRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *RetailStoreRequest) OptimizePaginationWithIDSet() *RetailStoreRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *RetailStoreRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *RetailStoreRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *RetailStoreRequest) TopNProbeParentThreshold(threshold uint64) *RetailStoreRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeRetailStoreVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeRetailStoreVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *RetailStoreRequest) WithDeletedRows() *RetailStoreRequest {
	r.Query.Filter = removeRetailStoreVersionFilter(r.Query.Filter)
	return r
}

func (r *RetailStoreRequest) DeletedRowsOnly() *RetailStoreRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *RetailStoreRequest) SelectId() *RetailStoreRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *RetailStoreRequest) WithIdIs(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithIdIsNot(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithIdIn(values []uint64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithIdNotIn(values []uint64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithIdGreaterThan(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithIdGreaterThanOrEqualTo(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithIdLessThan(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithIdLessThanOrEqualTo(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithIdBetween(lower uint64, upper uint64) *RetailStoreRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithIdIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *RetailStoreRequest) WithIdIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *RetailStoreRequest) OrderByIdAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderByIdDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *RetailStoreRequest) SelectSalesRegion() *RetailStoreRequest {
	r.Query.Project(teaqlSalesRegionStorageKey)
	return r
}

func (r *RetailStoreRequest) WithSalesRegionIs(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlSalesRegionStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionIsNot(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlSalesRegionStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionIn(values []uint64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlSalesRegionStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionNotIn(values []uint64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlSalesRegionStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionGreaterThan(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlSalesRegionStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionGreaterThanOrEqualTo(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlSalesRegionStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionLessThan(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlSalesRegionStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionLessThanOrEqualTo(value uint64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlSalesRegionStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionBetween(lower uint64, upper uint64) *RetailStoreRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlSalesRegionStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlSalesRegionStorageKey))
	return r
}
func (r *RetailStoreRequest) WithSalesRegionIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlSalesRegionStorageKey))
	return r
}
func (r *RetailStoreRequest) FacetBySalesRegionAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *RetailStoreRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlSalesRegionStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetBySalesRegionAs", Alias: &name, Relation: "salesRegion"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *RetailStoreRequest) OrderBySalesRegionAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlSalesRegionStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderBySalesRegionDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlSalesRegionStorageKey)
	return r
}
func (r *RetailStoreRequest) SelectStoreCode() *RetailStoreRequest {
	r.Query.Project(teaqlStoreCodeStorageKey)
	return r
}

func (r *RetailStoreRequest) WithStoreCodeIs(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlStoreCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeIsNot(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlStoreCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeIn(values []string) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlStoreCodeStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeNotIn(values []string) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlStoreCodeStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeGreaterThan(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlStoreCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeGreaterThanOrEqualTo(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlStoreCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeLessThan(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlStoreCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeLessThanOrEqualTo(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlStoreCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeBetween(lower string, upper string) *RetailStoreRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlStoreCodeStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlStoreCodeStorageKey))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlStoreCodeStorageKey))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeContaining(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprContain(teaqlStoreCodeStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeNotContaining(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlStoreCodeStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeStartingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlStoreCodeStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeNotStartingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlStoreCodeStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeEndingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlStoreCodeStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeNotEndingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlStoreCodeStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithStoreCodeSoundingLike(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlStoreCodeStorageKey, core.ValText(term)))
	return r
}
func (r *RetailStoreRequest) OrderByStoreCodeAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlStoreCodeStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderByStoreCodeDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlStoreCodeStorageKey)
	return r
}
func (r *RetailStoreRequest) SelectName() *RetailStoreRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *RetailStoreRequest) WithNameIs(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithNameIsNot(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithNameIn(values []string) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithNameNotIn(values []string) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithNameGreaterThan(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithNameGreaterThanOrEqualTo(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithNameLessThan(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithNameLessThanOrEqualTo(value string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailStoreRequest) WithNameBetween(lower string, upper string) *RetailStoreRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithNameIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *RetailStoreRequest) WithNameIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *RetailStoreRequest) WithNameContaining(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithNameNotContaining(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithNameStartingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithNameNotStartingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithNameEndingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithNameNotEndingWith(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailStoreRequest) WithNameSoundingLike(term string) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *RetailStoreRequest) OrderByNameAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderByNameDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *RetailStoreRequest) SelectFloorSqm() *RetailStoreRequest {
	r.Query.Project(teaqlFloorSqmStorageKey)
	return r
}

func (r *RetailStoreRequest) WithFloorSqmIs(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlFloorSqmStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmIsNot(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlFloorSqmStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmIn(values []int64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlFloorSqmStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmNotIn(values []int64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlFloorSqmStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmGreaterThan(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlFloorSqmStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmGreaterThanOrEqualTo(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlFloorSqmStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmLessThan(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlFloorSqmStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmLessThanOrEqualTo(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlFloorSqmStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmBetween(lower int64, upper int64) *RetailStoreRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlFloorSqmStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlFloorSqmStorageKey))
	return r
}
func (r *RetailStoreRequest) WithFloorSqmIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlFloorSqmStorageKey))
	return r
}
func (r *RetailStoreRequest) OrderByFloorSqmAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlFloorSqmStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderByFloorSqmDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlFloorSqmStorageKey)
	return r
}
func (r *RetailStoreRequest) SelectCreateTime() *RetailStoreRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *RetailStoreRequest) WithCreateTimeIs(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeIsNot(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeIn(values []time.Time) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeNotIn(values []time.Time) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeGreaterThan(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeLessThan(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *RetailStoreRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *RetailStoreRequest) WithCreateTimeIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *RetailStoreRequest) OrderByCreateTimeAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderByCreateTimeDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *RetailStoreRequest) SelectUpdateTime() *RetailStoreRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *RetailStoreRequest) WithUpdateTimeIs(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeIsNot(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeIn(values []time.Time) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeNotIn(values []time.Time) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeGreaterThan(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeLessThan(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *RetailStoreRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *RetailStoreRequest) WithUpdateTimeIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *RetailStoreRequest) OrderByUpdateTimeAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderByUpdateTimeDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *RetailStoreRequest) SelectVersion() *RetailStoreRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *RetailStoreRequest) WithVersionIs(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithVersionIsNot(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithVersionIn(values []int64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithVersionNotIn(values []int64) *RetailStoreRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *RetailStoreRequest) WithVersionGreaterThan(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithVersionGreaterThanOrEqualTo(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithVersionLessThan(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithVersionLessThanOrEqualTo(value int64) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailStoreRequest) WithVersionBetween(lower int64, upper int64) *RetailStoreRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *RetailStoreRequest) WithVersionIsKnown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *RetailStoreRequest) WithVersionIsUnknown() *RetailStoreRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *RetailStoreRequest) OrderByVersionAsc() *RetailStoreRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *RetailStoreRequest) OrderByVersionDesc() *RetailStoreRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *RetailStoreRequest) SelectSalesRegionWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *RetailStoreRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlSalesRegionStorageKey)
	r.Query.RelationQuerySelection("salesRegionEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesRegionWith", Relation: "salesRegionEntity"}
	r.relationFactories["salesRegionEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}

func (r *RetailStoreRequest) WithSalesRegionMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlSalesRegionStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *RetailStoreRequest) WithoutSalesRegionMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlSalesRegionStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *RetailStoreRequest) CountSalesOrders() *RetailStoreRequest {
	return r.CountSalesOrdersAs("countSalesOrders")

}
func (r *RetailStoreRequest) CountSalesOrdersAs(alias string) *RetailStoreRequest {
	r.CountSalesOrdersWith(alias, sales_order.NewSalesOrderRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	return r
}
func (r *RetailStoreRequest) CountSalesOrdersWith(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersWith", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RetailStoreRequest) MinBusinessDateOfSalesOrders() *RetailStoreRequest {
	return r.MinBusinessDateOfSalesOrdersAs("minBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MinBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MaxBusinessDateOfSalesOrders() *RetailStoreRequest {
	return r.MaxBusinessDateOfSalesOrdersAs("maxBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MaxBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SumTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.SumTotalMinorOfSalesOrdersAs("sumTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SumTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MinTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.MinTotalMinorOfSalesOrdersAs("minTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MinTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MaxTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.MaxTotalMinorOfSalesOrdersAs("maxTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MaxTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) AvgTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.AvgTotalMinorOfSalesOrdersAs("avgTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) AvgTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) StandardDeviationTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.StandardDeviationTotalMinorOfSalesOrdersAs("standardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) StandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SampleVarianceTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.SampleVarianceTotalMinorOfSalesOrdersAs("sampleVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SampleVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SamplePopulationVarianceTotalMinorOfSalesOrders() *RetailStoreRequest {
	return r.SamplePopulationVarianceTotalMinorOfSalesOrdersAs("samplePopulationVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SamplePopulationVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SumCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.SumCostMinorOfSalesOrdersAs("sumCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SumCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MinCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.MinCostMinorOfSalesOrdersAs("minCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MinCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MaxCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.MaxCostMinorOfSalesOrdersAs("maxCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MaxCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) AvgCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.AvgCostMinorOfSalesOrdersAs("avgCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) AvgCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) StandardDeviationCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.StandardDeviationCostMinorOfSalesOrdersAs("standardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) StandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SampleVarianceCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.SampleVarianceCostMinorOfSalesOrdersAs("sampleVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SampleVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) SamplePopulationVarianceCostMinorOfSalesOrders() *RetailStoreRequest {
	return r.SamplePopulationVarianceCostMinorOfSalesOrdersAs("samplePopulationVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) SamplePopulationVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MinCreateTimeOfSalesOrders() *RetailStoreRequest {
	return r.MinCreateTimeOfSalesOrdersAs("minCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MinCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MaxCreateTimeOfSalesOrders() *RetailStoreRequest {
	return r.MaxCreateTimeOfSalesOrdersAs("maxCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MaxCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MinUpdateTimeOfSalesOrders() *RetailStoreRequest {
	return r.MinUpdateTimeOfSalesOrdersAs("minUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MinUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) MaxUpdateTimeOfSalesOrders() *RetailStoreRequest {
	return r.MaxUpdateTimeOfSalesOrdersAs("maxUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *RetailStoreRequest) MaxUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailStoreRequest) StatsFromSalesOrders(child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	return r.StatsFromSalesOrdersAs("refinements", child)
}

func (r *RetailStoreRequest) StatsFromSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest, singleResult ...bool) *RetailStoreRequest {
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

func (r *RetailStoreRequest) SelectSalesOrderList() *RetailStoreRequest {
	return r.SelectSalesOrderListWith(sales_order.NewSalesOrderRequest())
}

func (r *RetailStoreRequest) SelectSalesOrderListWith(child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	r.Query.RelationQuerySelection("salesOrderList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesOrderListWith", Relation: "salesOrderList"}
	r.relationFactories["salesOrderList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *RetailStoreRequest) HaveSalesOrders() *RetailStoreRequest {
	return r.WithSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *RetailStoreRequest) HaveNoSalesOrders() *RetailStoreRequest {
	return r.WithoutSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *RetailStoreRequest) WithSalesOrderListMatching(child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_store_id"))
	return r
}

func (r *RetailStoreRequest) WithoutSalesOrderListMatching(child *sales_order.SalesOrderRequest) *RetailStoreRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_store_id"))
	return r
}

func (e *ExecutableRetailStoreRequest) NewEntity(context *runtime.UserContext) (*RetailStore, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewRetailStore(context)
}

func (e *ExecutableRetailStoreRequest) ExecuteForOne(context *runtime.UserContext) (*RetailStore, error) {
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

func (e *ExecutableRetailStoreRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*RetailStore], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*RetailStore, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableRetailStoreRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*RetailStore) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*RetailStore, error) {
		entity := newLoadedRetailStore()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableRetailStoreRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableRetailStoreRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableRetailStoreRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *RetailStoreRequest) Count() *RetailStoreRequest {
	return r.CountAs("count")
}

func (r *RetailStoreRequest) CountAs(alias string) *RetailStoreRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}

func (r *RetailStoreRequest) MinFloorSqm() *RetailStoreRequest {
	return r.MinFloorSqmAs("minOfFloorSqm")
}

func (r *RetailStoreRequest) MinFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.Min(teaqlFloorSqmStorageKey, alias)
	return r
}
func (r *RetailStoreRequest) MaxFloorSqm() *RetailStoreRequest {
	return r.MaxFloorSqmAs("maxOfFloorSqm")
}

func (r *RetailStoreRequest) MaxFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.Max(teaqlFloorSqmStorageKey, alias)
	return r
}
func (r *RetailStoreRequest) SumFloorSqm() *RetailStoreRequest {
	return r.SumFloorSqmAs("sumOfFloorSqm")
}

func (r *RetailStoreRequest) SumFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.Sum(teaqlFloorSqmStorageKey, alias)
	return r
}
func (r *RetailStoreRequest) AvgFloorSqm() *RetailStoreRequest {
	return r.AvgFloorSqmAs("avgOfFloorSqm")
}

func (r *RetailStoreRequest) AvgFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.Avg(teaqlFloorSqmStorageKey, alias)
	return r
}
func (r *RetailStoreRequest) StddevFloorSqm() *RetailStoreRequest {
	return r.StddevFloorSqmAs("standardDeviationOfFloorSqm")
}

func (r *RetailStoreRequest) StddevFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.Stddev(teaqlFloorSqmStorageKey, alias)
	return r
}
func (r *RetailStoreRequest) StddevPopFloorSqm() *RetailStoreRequest {
	return r.StddevPopFloorSqmAs("squareRootOfPopulationStandardDeviationOfFloorSqm")
}

func (r *RetailStoreRequest) StddevPopFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.StddevPop(teaqlFloorSqmStorageKey, alias)
	return r
}
func (r *RetailStoreRequest) VarSampFloorSqm() *RetailStoreRequest {
	return r.VarSampFloorSqmAs("sampleVarianceOfFloorSqm")
}

func (r *RetailStoreRequest) VarSampFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.VarSamp(teaqlFloorSqmStorageKey, alias)
	return r
}
func (r *RetailStoreRequest) VarPopFloorSqm() *RetailStoreRequest {
	return r.VarPopFloorSqmAs("samplePopulationVarianceOfFloorSqm")
}

func (r *RetailStoreRequest) VarPopFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.VarPop(teaqlFloorSqmStorageKey, alias)
	return r
}

func (r *RetailStoreRequest) GroupById() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupByIdAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *RetailStoreRequest) GroupBySalesRegion() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlSalesRegionStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupBySalesRegionAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlSalesRegionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlSalesRegionStorageKey))
	return r
}
func (r *RetailStoreRequest) GroupByStoreCode() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlStoreCodeStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupByStoreCodeAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlStoreCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlStoreCodeStorageKey))
	return r
}
func (r *RetailStoreRequest) GroupByName() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupByNameAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *RetailStoreRequest) GroupByFloorSqm() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlFloorSqmStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupByFloorSqmAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlFloorSqmStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlFloorSqmStorageKey))
	return r
}
func (r *RetailStoreRequest) GroupByCreateTime() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupByCreateTimeAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *RetailStoreRequest) GroupByUpdateTime() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupByUpdateTimeAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *RetailStoreRequest) GroupByVersion() *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *RetailStoreRequest) GroupByVersionAs(alias string) *RetailStoreRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
