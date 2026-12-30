

package stock_item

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

type StockItemRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableStockItemRequest struct {
	request *StockItemRequest
}

func NewStockItemRequest() *StockItemRequest {
	r := &StockItemRequest{
		Query: core.NewSelectQuery("Stock Item"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewStockItemMinimalRequest() *StockItemRequest {
	r := NewStockItemRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *StockItemRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *StockItemRequest) FilterByJson(source []byte) (*StockItemRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *StockItemRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *StockItemRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *StockItemRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedStockItem().EntityDescriptor()
}

func (r *StockItemRequest) NewRelationEntity() core.Entity {
	return newLoadedStockItem()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *StockItemRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *StockItemRequest) teaqlHydrateQueryRecord(rec core.Record) (*StockItem, error) {
	entity := newLoadedStockItem()
	if err := entity.FromRecord(rec); err != nil { return nil, err }
	if relationValue, selected := rec["productCategoryEntity"]; selected {
		entity.markRelationLoaded("productCategoryEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["productCategoryEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("productCategoryEntity", childEntity)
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

func (r *StockItemRequest) Comment(comment string) *StockItemRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *StockItemRequest) Purpose(purpose string) *ExecutableStockItemRequest {
	r.purposeText = purpose
	return &ExecutableStockItemRequest{request: r}
}

func (r *ExecutableStockItemRequest) Comment(comment string) *ExecutableStockItemRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *StockItemRequest) Limit(limit uint64) *StockItemRequest {
	r.Query.Limit(limit)
	return r
}

func (r *StockItemRequest) Offset(offset uint64) *StockItemRequest {
	r.Query.Offset(offset)
	return r
}

func (r *StockItemRequest) OptimizeForContinuousPageFetch() *StockItemRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *StockItemRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *StockItemRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *StockItemRequest) OptimizePaginationWithIDSet() *StockItemRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *StockItemRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *StockItemRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *StockItemRequest) TopNProbeParentThreshold(threshold uint64) *StockItemRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeStockItemVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeStockItemVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *StockItemRequest) WithDeletedRows() *StockItemRequest {
	r.Query.Filter = removeStockItemVersionFilter(r.Query.Filter)
	return r
}

func (r *StockItemRequest) DeletedRowsOnly() *StockItemRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *StockItemRequest) SelectId() *StockItemRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *StockItemRequest) WithIdIs(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithIdIsNot(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithIdIn(values []uint64) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithIdNotIn(values []uint64) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithIdGreaterThan(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithIdGreaterThanOrEqualTo(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithIdLessThan(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithIdLessThanOrEqualTo(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithIdBetween(lower uint64, upper uint64) *StockItemRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *StockItemRequest) WithIdIsKnown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *StockItemRequest) WithIdIsUnknown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *StockItemRequest) OrderByIdAsc() *StockItemRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *StockItemRequest) OrderByIdDesc() *StockItemRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *StockItemRequest) SelectProductCategory() *StockItemRequest {
	r.Query.Project(teaqlProductCategoryStorageKey)
	return r
}

func (r *StockItemRequest) WithProductCategoryIs(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprEq(teaqlProductCategoryStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithProductCategoryIsNot(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprNe(teaqlProductCategoryStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithProductCategoryIn(values []uint64) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlProductCategoryStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithProductCategoryNotIn(values []uint64) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlProductCategoryStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithProductCategoryGreaterThan(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprGt(teaqlProductCategoryStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithProductCategoryGreaterThanOrEqualTo(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprGte(teaqlProductCategoryStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithProductCategoryLessThan(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprLt(teaqlProductCategoryStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithProductCategoryLessThanOrEqualTo(value uint64) *StockItemRequest {
	r.Query.AndFilter(core.ExprLte(teaqlProductCategoryStorageKey, core.ValU64(value)))
	return r
}
func (r *StockItemRequest) WithProductCategoryBetween(lower uint64, upper uint64) *StockItemRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlProductCategoryStorageKey, from, to))
	return r
}
func (r *StockItemRequest) WithProductCategoryIsKnown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlProductCategoryStorageKey))
	return r
}
func (r *StockItemRequest) WithProductCategoryIsUnknown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlProductCategoryStorageKey))
	return r
}
func (r *StockItemRequest) FacetByProductCategoryAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *StockItemRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlProductCategoryStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByProductCategoryAs", Alias: &name, Relation: "productCategory"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *StockItemRequest) OrderByProductCategoryAsc() *StockItemRequest {
	r.Query.OrderAsc(teaqlProductCategoryStorageKey)
	return r
}
func (r *StockItemRequest) OrderByProductCategoryDesc() *StockItemRequest {
	r.Query.OrderDesc(teaqlProductCategoryStorageKey)
	return r
}
func (r *StockItemRequest) SelectSkuCode() *StockItemRequest {
	r.Query.Project(teaqlSkuCodeStorageKey)
	return r
}

func (r *StockItemRequest) WithSkuCodeIs(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprEq(teaqlSkuCodeStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithSkuCodeIsNot(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNe(teaqlSkuCodeStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithSkuCodeIn(values []string) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlSkuCodeStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithSkuCodeNotIn(values []string) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlSkuCodeStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithSkuCodeGreaterThan(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprGt(teaqlSkuCodeStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithSkuCodeGreaterThanOrEqualTo(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprGte(teaqlSkuCodeStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithSkuCodeLessThan(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprLt(teaqlSkuCodeStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithSkuCodeLessThanOrEqualTo(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprLte(teaqlSkuCodeStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithSkuCodeBetween(lower string, upper string) *StockItemRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlSkuCodeStorageKey, from, to))
	return r
}
func (r *StockItemRequest) WithSkuCodeIsKnown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlSkuCodeStorageKey))
	return r
}
func (r *StockItemRequest) WithSkuCodeIsUnknown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlSkuCodeStorageKey))
	return r
}
func (r *StockItemRequest) WithSkuCodeContaining(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprContain(teaqlSkuCodeStorageKey, term))
	return r
}
func (r *StockItemRequest) WithSkuCodeNotContaining(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlSkuCodeStorageKey, term))
	return r
}
func (r *StockItemRequest) WithSkuCodeStartingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlSkuCodeStorageKey, term))
	return r
}
func (r *StockItemRequest) WithSkuCodeNotStartingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlSkuCodeStorageKey, term))
	return r
}
func (r *StockItemRequest) WithSkuCodeEndingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlSkuCodeStorageKey, term))
	return r
}
func (r *StockItemRequest) WithSkuCodeNotEndingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlSkuCodeStorageKey, term))
	return r
}
func (r *StockItemRequest) WithSkuCodeSoundingLike(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlSkuCodeStorageKey, core.ValText(term)))
	return r
}
func (r *StockItemRequest) OrderBySkuCodeAsc() *StockItemRequest {
	r.Query.OrderAsc(teaqlSkuCodeStorageKey)
	return r
}
func (r *StockItemRequest) OrderBySkuCodeDesc() *StockItemRequest {
	r.Query.OrderDesc(teaqlSkuCodeStorageKey)
	return r
}
func (r *StockItemRequest) SelectName() *StockItemRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *StockItemRequest) WithNameIs(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithNameIsNot(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithNameIn(values []string) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithNameNotIn(values []string) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithNameGreaterThan(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithNameGreaterThanOrEqualTo(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithNameLessThan(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithNameLessThanOrEqualTo(value string) *StockItemRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *StockItemRequest) WithNameBetween(lower string, upper string) *StockItemRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *StockItemRequest) WithNameIsKnown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *StockItemRequest) WithNameIsUnknown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *StockItemRequest) WithNameContaining(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *StockItemRequest) WithNameNotContaining(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *StockItemRequest) WithNameStartingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *StockItemRequest) WithNameNotStartingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *StockItemRequest) WithNameEndingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *StockItemRequest) WithNameNotEndingWith(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *StockItemRequest) WithNameSoundingLike(term string) *StockItemRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *StockItemRequest) OrderByNameAsc() *StockItemRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *StockItemRequest) OrderByNameDesc() *StockItemRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *StockItemRequest) SelectCreateTime() *StockItemRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *StockItemRequest) WithCreateTimeIs(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithCreateTimeIsNot(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithCreateTimeIn(values []time.Time) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithCreateTimeNotIn(values []time.Time) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithCreateTimeGreaterThan(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithCreateTimeLessThan(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *StockItemRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *StockItemRequest) WithCreateTimeIsKnown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *StockItemRequest) WithCreateTimeIsUnknown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *StockItemRequest) OrderByCreateTimeAsc() *StockItemRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *StockItemRequest) OrderByCreateTimeDesc() *StockItemRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *StockItemRequest) SelectUpdateTime() *StockItemRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *StockItemRequest) WithUpdateTimeIs(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithUpdateTimeIsNot(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithUpdateTimeIn(values []time.Time) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithUpdateTimeNotIn(values []time.Time) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithUpdateTimeGreaterThan(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithUpdateTimeLessThan(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *StockItemRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *StockItemRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *StockItemRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *StockItemRequest) WithUpdateTimeIsKnown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *StockItemRequest) WithUpdateTimeIsUnknown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *StockItemRequest) OrderByUpdateTimeAsc() *StockItemRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *StockItemRequest) OrderByUpdateTimeDesc() *StockItemRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *StockItemRequest) SelectVersion() *StockItemRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *StockItemRequest) WithVersionIs(value int64) *StockItemRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *StockItemRequest) WithVersionIsNot(value int64) *StockItemRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *StockItemRequest) WithVersionIn(values []int64) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithVersionNotIn(values []int64) *StockItemRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *StockItemRequest) WithVersionGreaterThan(value int64) *StockItemRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *StockItemRequest) WithVersionGreaterThanOrEqualTo(value int64) *StockItemRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *StockItemRequest) WithVersionLessThan(value int64) *StockItemRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *StockItemRequest) WithVersionLessThanOrEqualTo(value int64) *StockItemRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *StockItemRequest) WithVersionBetween(lower int64, upper int64) *StockItemRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *StockItemRequest) WithVersionIsKnown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *StockItemRequest) WithVersionIsUnknown() *StockItemRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *StockItemRequest) OrderByVersionAsc() *StockItemRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *StockItemRequest) OrderByVersionDesc() *StockItemRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *StockItemRequest) SelectProductCategoryWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *StockItemRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlProductCategoryStorageKey)
	r.Query.RelationQuerySelection("productCategoryEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectProductCategoryWith", Relation: "productCategoryEntity"}
	r.relationFactories["productCategoryEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}

func (r *StockItemRequest) WithProductCategoryMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *StockItemRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlProductCategoryStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *StockItemRequest) WithoutProductCategoryMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlProductCategoryStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *StockItemRequest) CountSalesLines() *StockItemRequest {
	return r.CountSalesLinesAs("countSalesLines")

}
func (r *StockItemRequest) CountSalesLinesAs(alias string) *StockItemRequest {
	r.CountSalesLinesWith(alias, sales_line.NewSalesLineRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	return r
}
func (r *StockItemRequest) CountSalesLinesWith(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesLinesWith", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *StockItemRequest) SumQuantityOfSalesLines() *StockItemRequest {
	return r.SumQuantityOfSalesLinesAs("sumQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SumQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MinQuantityOfSalesLines() *StockItemRequest {
	return r.MinQuantityOfSalesLinesAs("minQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MinQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MaxQuantityOfSalesLines() *StockItemRequest {
	return r.MaxQuantityOfSalesLinesAs("maxQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MaxQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) AvgQuantityOfSalesLines() *StockItemRequest {
	return r.AvgQuantityOfSalesLinesAs("avgQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) AvgQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) StandardDeviationQuantityOfSalesLines() *StockItemRequest {
	return r.StandardDeviationQuantityOfSalesLinesAs("standardDeviationQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) StandardDeviationQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationQuantityOfSalesLines() *StockItemRequest {
	return r.SquareRootOfPopulationStandardDeviationQuantityOfSalesLinesAs("squareRootOfPopulationStandardDeviationQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SampleVarianceQuantityOfSalesLines() *StockItemRequest {
	return r.SampleVarianceQuantityOfSalesLinesAs("sampleVarianceQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SampleVarianceQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SamplePopulationVarianceQuantityOfSalesLines() *StockItemRequest {
	return r.SamplePopulationVarianceQuantityOfSalesLinesAs("samplePopulationVarianceQuantityOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SamplePopulationVarianceQuantityOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("quantity", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceQuantityOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SumUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.SumUnitPriceMinorOfSalesLinesAs("sumUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SumUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MinUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.MinUnitPriceMinorOfSalesLinesAs("minUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MinUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MaxUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.MaxUnitPriceMinorOfSalesLinesAs("maxUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MaxUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) AvgUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.AvgUnitPriceMinorOfSalesLinesAs("avgUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) AvgUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) StandardDeviationUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.StandardDeviationUnitPriceMinorOfSalesLinesAs("standardDeviationUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) StandardDeviationUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SampleVarianceUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.SampleVarianceUnitPriceMinorOfSalesLinesAs("sampleVarianceUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SampleVarianceUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SamplePopulationVarianceUnitPriceMinorOfSalesLines() *StockItemRequest {
	return r.SamplePopulationVarianceUnitPriceMinorOfSalesLinesAs("samplePopulationVarianceUnitPriceMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SamplePopulationVarianceUnitPriceMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("unit_price_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceUnitPriceMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SumDiscountMinorOfSalesLines() *StockItemRequest {
	return r.SumDiscountMinorOfSalesLinesAs("sumDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SumDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MinDiscountMinorOfSalesLines() *StockItemRequest {
	return r.MinDiscountMinorOfSalesLinesAs("minDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MinDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MaxDiscountMinorOfSalesLines() *StockItemRequest {
	return r.MaxDiscountMinorOfSalesLinesAs("maxDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MaxDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) AvgDiscountMinorOfSalesLines() *StockItemRequest {
	return r.AvgDiscountMinorOfSalesLinesAs("avgDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) AvgDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) StandardDeviationDiscountMinorOfSalesLines() *StockItemRequest {
	return r.StandardDeviationDiscountMinorOfSalesLinesAs("standardDeviationDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) StandardDeviationDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLines() *StockItemRequest {
	return r.SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SampleVarianceDiscountMinorOfSalesLines() *StockItemRequest {
	return r.SampleVarianceDiscountMinorOfSalesLinesAs("sampleVarianceDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SampleVarianceDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SamplePopulationVarianceDiscountMinorOfSalesLines() *StockItemRequest {
	return r.SamplePopulationVarianceDiscountMinorOfSalesLinesAs("samplePopulationVarianceDiscountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SamplePopulationVarianceDiscountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("discount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceDiscountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SumLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.SumLineAmountMinorOfSalesLinesAs("sumLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SumLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MinLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.MinLineAmountMinorOfSalesLinesAs("minLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MinLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MaxLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.MaxLineAmountMinorOfSalesLinesAs("maxLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MaxLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) AvgLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.AvgLineAmountMinorOfSalesLinesAs("avgLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) AvgLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) StandardDeviationLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.StandardDeviationLineAmountMinorOfSalesLinesAs("standardDeviationLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) StandardDeviationLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SampleVarianceLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.SampleVarianceLineAmountMinorOfSalesLinesAs("sampleVarianceLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SampleVarianceLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SamplePopulationVarianceLineAmountMinorOfSalesLines() *StockItemRequest {
	return r.SamplePopulationVarianceLineAmountMinorOfSalesLinesAs("samplePopulationVarianceLineAmountMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SamplePopulationVarianceLineAmountMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("line_amount_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceLineAmountMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SumUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.SumUnitCostMinorOfSalesLinesAs("sumUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SumUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MinUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.MinUnitCostMinorOfSalesLinesAs("minUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MinUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MaxUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.MaxUnitCostMinorOfSalesLinesAs("maxUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MaxUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) AvgUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.AvgUnitCostMinorOfSalesLinesAs("avgUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) AvgUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) StandardDeviationUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.StandardDeviationUnitCostMinorOfSalesLinesAs("standardDeviationUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) StandardDeviationUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLinesAs("squareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SampleVarianceUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.SampleVarianceUnitCostMinorOfSalesLinesAs("sampleVarianceUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SampleVarianceUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) SamplePopulationVarianceUnitCostMinorOfSalesLines() *StockItemRequest {
	return r.SamplePopulationVarianceUnitCostMinorOfSalesLinesAs("samplePopulationVarianceUnitCostMinorOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) SamplePopulationVarianceUnitCostMinorOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("unit_cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceUnitCostMinorOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MinCreateTimeOfSalesLines() *StockItemRequest {
	return r.MinCreateTimeOfSalesLinesAs("minCreateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MinCreateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MaxCreateTimeOfSalesLines() *StockItemRequest {
	return r.MaxCreateTimeOfSalesLinesAs("maxCreateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MaxCreateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MinUpdateTimeOfSalesLines() *StockItemRequest {
	return r.MinUpdateTimeOfSalesLinesAs("minUpdateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MinUpdateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) MaxUpdateTimeOfSalesLines() *StockItemRequest {
	return r.MaxUpdateTimeOfSalesLinesAs("maxUpdateTimeOfSalesLines", sales_line.NewSalesLineRequest())
}
func (r *StockItemRequest) MaxUpdateTimeOfSalesLinesAs(alias string, child *sales_line.SalesLineRequest) *StockItemRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("salesLineList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfSalesLinesAs", Alias: &alias, Relation: "salesLineList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *StockItemRequest) StatsFromSalesLines(child *sales_line.SalesLineRequest) *StockItemRequest {
	return r.StatsFromSalesLinesAs("refinements", child)
}

func (r *StockItemRequest) StatsFromSalesLinesAs(alias string, child *sales_line.SalesLineRequest, singleResult ...bool) *StockItemRequest {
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

func (r *StockItemRequest) SelectSalesLineList() *StockItemRequest {
	return r.SelectSalesLineListWith(sales_line.NewSalesLineRequest())
}

func (r *StockItemRequest) SelectSalesLineListWith(child *sales_line.SalesLineRequest) *StockItemRequest {
	r.Query.RelationQuerySelection("salesLineList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesLineListWith", Relation: "salesLineList"}
	r.relationFactories["salesLineList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *StockItemRequest) HaveSalesLines() *StockItemRequest {
	return r.WithSalesLineListMatching(sales_line.NewSalesLineRequest())
}

func (r *StockItemRequest) HaveNoSalesLines() *StockItemRequest {
	return r.WithoutSalesLineListMatching(sales_line.NewSalesLineRequest())
}

func (r *StockItemRequest) WithSalesLineListMatching(child *sales_line.SalesLineRequest) *StockItemRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "stock_item_id"))
	return r
}

func (r *StockItemRequest) WithoutSalesLineListMatching(child *sales_line.SalesLineRequest) *StockItemRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "stock_item_id"))
	return r
}

func (e *ExecutableStockItemRequest) NewEntity(context *runtime.UserContext) (*StockItem, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewStockItem(context)
}

func (e *ExecutableStockItemRequest) ExecuteForOne(context *runtime.UserContext) (*StockItem, error) {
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

func (e *ExecutableStockItemRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*StockItem], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*StockItem, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableStockItemRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*StockItem) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*StockItem, error) {
		entity := newLoadedStockItem()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableStockItemRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableStockItemRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableStockItemRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *StockItemRequest) Count() *StockItemRequest {
	return r.CountAs("count")
}

func (r *StockItemRequest) CountAs(alias string) *StockItemRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}


func (r *StockItemRequest) GroupById() *StockItemRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *StockItemRequest) GroupByIdAs(alias string) *StockItemRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *StockItemRequest) GroupByProductCategory() *StockItemRequest {
	r.Query.WithGroupBy(teaqlProductCategoryStorageKey)
	return r
}

func (r *StockItemRequest) GroupByProductCategoryAs(alias string) *StockItemRequest {
	r.Query.WithGroupBy(teaqlProductCategoryStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlProductCategoryStorageKey))
	return r
}
func (r *StockItemRequest) GroupBySkuCode() *StockItemRequest {
	r.Query.WithGroupBy(teaqlSkuCodeStorageKey)
	return r
}

func (r *StockItemRequest) GroupBySkuCodeAs(alias string) *StockItemRequest {
	r.Query.WithGroupBy(teaqlSkuCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlSkuCodeStorageKey))
	return r
}
func (r *StockItemRequest) GroupByName() *StockItemRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *StockItemRequest) GroupByNameAs(alias string) *StockItemRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *StockItemRequest) GroupByCreateTime() *StockItemRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *StockItemRequest) GroupByCreateTimeAs(alias string) *StockItemRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *StockItemRequest) GroupByUpdateTime() *StockItemRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *StockItemRequest) GroupByUpdateTimeAs(alias string) *StockItemRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *StockItemRequest) GroupByVersion() *StockItemRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *StockItemRequest) GroupByVersionAs(alias string) *StockItemRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
