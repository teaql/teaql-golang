

package product_category

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedsearch"
	"retail-insight-service-core-workspace/lib/stock_item"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
)

type ProductCategoryRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableProductCategoryRequest struct {
	request *ProductCategoryRequest
}

func NewProductCategoryRequest() *ProductCategoryRequest {
	r := &ProductCategoryRequest{
		Query: core.NewSelectQuery("Product Category"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewProductCategoryMinimalRequest() *ProductCategoryRequest {
	r := NewProductCategoryRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *ProductCategoryRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *ProductCategoryRequest) FilterByJson(source []byte) (*ProductCategoryRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *ProductCategoryRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *ProductCategoryRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *ProductCategoryRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedProductCategory().EntityDescriptor()
}

func (r *ProductCategoryRequest) NewRelationEntity() core.Entity {
	return newLoadedProductCategory()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *ProductCategoryRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *ProductCategoryRequest) teaqlHydrateQueryRecord(rec core.Record) (*ProductCategory, error) {
	entity := newLoadedProductCategory()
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
	if relationValue, selected := rec["stockItemList"]; selected {
		entity.markRelationLoaded("stockItemList")
		factory := r.relationFactories["stockItemList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation stockItemList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation stockItemList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*stock_item.StockItem)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation stockItemList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.StockItemList().Add(childEntity)
			}}
	return entity, nil
}

func (r *ProductCategoryRequest) Comment(comment string) *ProductCategoryRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *ProductCategoryRequest) Purpose(purpose string) *ExecutableProductCategoryRequest {
	r.purposeText = purpose
	return &ExecutableProductCategoryRequest{request: r}
}

func (r *ExecutableProductCategoryRequest) Comment(comment string) *ExecutableProductCategoryRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *ProductCategoryRequest) Limit(limit uint64) *ProductCategoryRequest {
	r.Query.Limit(limit)
	return r
}

func (r *ProductCategoryRequest) Offset(offset uint64) *ProductCategoryRequest {
	r.Query.Offset(offset)
	return r
}

func (r *ProductCategoryRequest) OptimizeForContinuousPageFetch() *ProductCategoryRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *ProductCategoryRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *ProductCategoryRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *ProductCategoryRequest) OptimizePaginationWithIDSet() *ProductCategoryRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *ProductCategoryRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *ProductCategoryRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *ProductCategoryRequest) TopNProbeParentThreshold(threshold uint64) *ProductCategoryRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeProductCategoryVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeProductCategoryVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *ProductCategoryRequest) WithDeletedRows() *ProductCategoryRequest {
	r.Query.Filter = removeProductCategoryVersionFilter(r.Query.Filter)
	return r
}

func (r *ProductCategoryRequest) DeletedRowsOnly() *ProductCategoryRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *ProductCategoryRequest) SelectId() *ProductCategoryRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *ProductCategoryRequest) WithIdIs(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithIdIsNot(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithIdIn(values []uint64) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithIdNotIn(values []uint64) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithIdGreaterThan(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithIdGreaterThanOrEqualTo(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithIdLessThan(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithIdLessThanOrEqualTo(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithIdBetween(lower uint64, upper uint64) *ProductCategoryRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *ProductCategoryRequest) WithIdIsKnown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithIdIsUnknown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *ProductCategoryRequest) OrderByIdAsc() *ProductCategoryRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *ProductCategoryRequest) OrderByIdDesc() *ProductCategoryRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *ProductCategoryRequest) SelectRetailGroup() *ProductCategoryRequest {
	r.Query.Project(teaqlRetailGroupStorageKey)
	return r
}

func (r *ProductCategoryRequest) WithRetailGroupIs(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupIsNot(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupIn(values []uint64) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupNotIn(values []uint64) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupGreaterThan(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupGreaterThanOrEqualTo(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupLessThan(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupLessThanOrEqualTo(value uint64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupBetween(lower uint64, upper uint64) *ProductCategoryRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRetailGroupStorageKey, from, to))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupIsKnown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithRetailGroupIsUnknown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *ProductCategoryRequest) FacetByRetailGroupAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *ProductCategoryRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRetailGroupStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRetailGroupAs", Alias: &name, Relation: "retailGroup"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *ProductCategoryRequest) OrderByRetailGroupAsc() *ProductCategoryRequest {
	r.Query.OrderAsc(teaqlRetailGroupStorageKey)
	return r
}
func (r *ProductCategoryRequest) OrderByRetailGroupDesc() *ProductCategoryRequest {
	r.Query.OrderDesc(teaqlRetailGroupStorageKey)
	return r
}
func (r *ProductCategoryRequest) SelectName() *ProductCategoryRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *ProductCategoryRequest) WithNameIs(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithNameIsNot(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithNameIn(values []string) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithNameNotIn(values []string) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithNameGreaterThan(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithNameGreaterThanOrEqualTo(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithNameLessThan(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithNameLessThanOrEqualTo(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithNameBetween(lower string, upper string) *ProductCategoryRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *ProductCategoryRequest) WithNameIsKnown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithNameIsUnknown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithNameContaining(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithNameNotContaining(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithNameStartingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithNameNotStartingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithNameEndingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithNameNotEndingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithNameSoundingLike(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *ProductCategoryRequest) OrderByNameAsc() *ProductCategoryRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *ProductCategoryRequest) OrderByNameDesc() *ProductCategoryRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *ProductCategoryRequest) SelectCategoryCode() *ProductCategoryRequest {
	r.Query.Project(teaqlCategoryCodeStorageKey)
	return r
}

func (r *ProductCategoryRequest) WithCategoryCodeIs(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCategoryCodeStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeIsNot(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCategoryCodeStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeIn(values []string) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCategoryCodeStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeNotIn(values []string) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCategoryCodeStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeGreaterThan(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCategoryCodeStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeGreaterThanOrEqualTo(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCategoryCodeStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeLessThan(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCategoryCodeStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeLessThanOrEqualTo(value string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCategoryCodeStorageKey, core.ValText(value)))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeBetween(lower string, upper string) *ProductCategoryRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCategoryCodeStorageKey, from, to))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeIsKnown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCategoryCodeStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeIsUnknown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCategoryCodeStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeContaining(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprContain(teaqlCategoryCodeStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeNotContaining(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlCategoryCodeStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeStartingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlCategoryCodeStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeNotStartingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlCategoryCodeStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeEndingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlCategoryCodeStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeNotEndingWith(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlCategoryCodeStorageKey, term))
	return r
}
func (r *ProductCategoryRequest) WithCategoryCodeSoundingLike(term string) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlCategoryCodeStorageKey, core.ValText(term)))
	return r
}
func (r *ProductCategoryRequest) OrderByCategoryCodeAsc() *ProductCategoryRequest {
	r.Query.OrderAsc(teaqlCategoryCodeStorageKey)
	return r
}
func (r *ProductCategoryRequest) OrderByCategoryCodeDesc() *ProductCategoryRequest {
	r.Query.OrderDesc(teaqlCategoryCodeStorageKey)
	return r
}
func (r *ProductCategoryRequest) SelectCreateTime() *ProductCategoryRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *ProductCategoryRequest) WithCreateTimeIs(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeIsNot(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeIn(values []time.Time) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeNotIn(values []time.Time) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeGreaterThan(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeLessThan(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *ProductCategoryRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeIsKnown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithCreateTimeIsUnknown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *ProductCategoryRequest) OrderByCreateTimeAsc() *ProductCategoryRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *ProductCategoryRequest) OrderByCreateTimeDesc() *ProductCategoryRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *ProductCategoryRequest) SelectUpdateTime() *ProductCategoryRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *ProductCategoryRequest) WithUpdateTimeIs(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeIsNot(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeIn(values []time.Time) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeNotIn(values []time.Time) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeGreaterThan(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeLessThan(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *ProductCategoryRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeIsKnown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithUpdateTimeIsUnknown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *ProductCategoryRequest) OrderByUpdateTimeAsc() *ProductCategoryRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *ProductCategoryRequest) OrderByUpdateTimeDesc() *ProductCategoryRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *ProductCategoryRequest) SelectVersion() *ProductCategoryRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *ProductCategoryRequest) WithVersionIs(value int64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ProductCategoryRequest) WithVersionIsNot(value int64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ProductCategoryRequest) WithVersionIn(values []int64) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithVersionNotIn(values []int64) *ProductCategoryRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *ProductCategoryRequest) WithVersionGreaterThan(value int64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ProductCategoryRequest) WithVersionGreaterThanOrEqualTo(value int64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ProductCategoryRequest) WithVersionLessThan(value int64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ProductCategoryRequest) WithVersionLessThanOrEqualTo(value int64) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ProductCategoryRequest) WithVersionBetween(lower int64, upper int64) *ProductCategoryRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *ProductCategoryRequest) WithVersionIsKnown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *ProductCategoryRequest) WithVersionIsUnknown() *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *ProductCategoryRequest) OrderByVersionAsc() *ProductCategoryRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *ProductCategoryRequest) OrderByVersionDesc() *ProductCategoryRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *ProductCategoryRequest) SelectRetailGroupWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *ProductCategoryRequest {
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

func (r *ProductCategoryRequest) WithRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *ProductCategoryRequest) WithoutRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *ProductCategoryRequest) CountStockItems() *ProductCategoryRequest {
	return r.CountStockItemsAs("countStockItems")

}
func (r *ProductCategoryRequest) CountStockItemsAs(alias string) *ProductCategoryRequest {
	r.CountStockItemsWith(alias, stock_item.NewStockItemRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountStockItemsAs", Alias: &alias, Relation: "stockItemList"}
	return r
}
func (r *ProductCategoryRequest) CountStockItemsWith(alias string, child *stock_item.StockItemRequest) *ProductCategoryRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("stockItemList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountStockItemsWith", Alias: &alias, Relation: "stockItemList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *ProductCategoryRequest) MinCreateTimeOfStockItems() *ProductCategoryRequest {
	return r.MinCreateTimeOfStockItemsAs("minCreateTimeOfStockItems", stock_item.NewStockItemRequest())
}
func (r *ProductCategoryRequest) MinCreateTimeOfStockItemsAs(alias string, child *stock_item.StockItemRequest) *ProductCategoryRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("stockItemList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfStockItemsAs", Alias: &alias, Relation: "stockItemList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *ProductCategoryRequest) MaxCreateTimeOfStockItems() *ProductCategoryRequest {
	return r.MaxCreateTimeOfStockItemsAs("maxCreateTimeOfStockItems", stock_item.NewStockItemRequest())
}
func (r *ProductCategoryRequest) MaxCreateTimeOfStockItemsAs(alias string, child *stock_item.StockItemRequest) *ProductCategoryRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("stockItemList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfStockItemsAs", Alias: &alias, Relation: "stockItemList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *ProductCategoryRequest) MinUpdateTimeOfStockItems() *ProductCategoryRequest {
	return r.MinUpdateTimeOfStockItemsAs("minUpdateTimeOfStockItems", stock_item.NewStockItemRequest())
}
func (r *ProductCategoryRequest) MinUpdateTimeOfStockItemsAs(alias string, child *stock_item.StockItemRequest) *ProductCategoryRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("stockItemList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfStockItemsAs", Alias: &alias, Relation: "stockItemList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *ProductCategoryRequest) MaxUpdateTimeOfStockItems() *ProductCategoryRequest {
	return r.MaxUpdateTimeOfStockItemsAs("maxUpdateTimeOfStockItems", stock_item.NewStockItemRequest())
}
func (r *ProductCategoryRequest) MaxUpdateTimeOfStockItemsAs(alias string, child *stock_item.StockItemRequest) *ProductCategoryRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("stockItemList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfStockItemsAs", Alias: &alias, Relation: "stockItemList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *ProductCategoryRequest) StatsFromStockItems(child *stock_item.StockItemRequest) *ProductCategoryRequest {
	return r.StatsFromStockItemsAs("refinements", child)
}

func (r *ProductCategoryRequest) StatsFromStockItemsAs(alias string, child *stock_item.StockItemRequest, singleResult ...bool) *ProductCategoryRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromStockItemsAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("stockItemList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromStockItemsAs", Alias: &alias, Relation: "stockItemList"})
	return r
}

func (r *ProductCategoryRequest) SelectStockItemList() *ProductCategoryRequest {
	return r.SelectStockItemListWith(stock_item.NewStockItemRequest())
}

func (r *ProductCategoryRequest) SelectStockItemListWith(child *stock_item.StockItemRequest) *ProductCategoryRequest {
	r.Query.RelationQuerySelection("stockItemList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectStockItemListWith", Relation: "stockItemList"}
	r.relationFactories["stockItemList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *ProductCategoryRequest) HaveStockItems() *ProductCategoryRequest {
	return r.WithStockItemListMatching(stock_item.NewStockItemRequest())
}

func (r *ProductCategoryRequest) HaveNoStockItems() *ProductCategoryRequest {
	return r.WithoutStockItemListMatching(stock_item.NewStockItemRequest())
}

func (r *ProductCategoryRequest) WithStockItemListMatching(child *stock_item.StockItemRequest) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "product_category_id"))
	return r
}

func (r *ProductCategoryRequest) WithoutStockItemListMatching(child *stock_item.StockItemRequest) *ProductCategoryRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "product_category_id"))
	return r
}

func (e *ExecutableProductCategoryRequest) NewEntity(context *runtime.UserContext) (*ProductCategory, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewProductCategory(context)
}

func (e *ExecutableProductCategoryRequest) ExecuteForOne(context *runtime.UserContext) (*ProductCategory, error) {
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

func (e *ExecutableProductCategoryRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*ProductCategory], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*ProductCategory, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableProductCategoryRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*ProductCategory) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*ProductCategory, error) {
		entity := newLoadedProductCategory()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableProductCategoryRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableProductCategoryRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableProductCategoryRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *ProductCategoryRequest) Count() *ProductCategoryRequest {
	return r.CountAs("count")
}

func (r *ProductCategoryRequest) CountAs(alias string) *ProductCategoryRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}


func (r *ProductCategoryRequest) GroupById() *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *ProductCategoryRequest) GroupByIdAs(alias string) *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *ProductCategoryRequest) GroupByRetailGroup() *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	return r
}

func (r *ProductCategoryRequest) GroupByRetailGroupAs(alias string) *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *ProductCategoryRequest) GroupByName() *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *ProductCategoryRequest) GroupByNameAs(alias string) *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *ProductCategoryRequest) GroupByCategoryCode() *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlCategoryCodeStorageKey)
	return r
}

func (r *ProductCategoryRequest) GroupByCategoryCodeAs(alias string) *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlCategoryCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCategoryCodeStorageKey))
	return r
}
func (r *ProductCategoryRequest) GroupByCreateTime() *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *ProductCategoryRequest) GroupByCreateTimeAs(alias string) *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *ProductCategoryRequest) GroupByUpdateTime() *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *ProductCategoryRequest) GroupByUpdateTimeAs(alias string) *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *ProductCategoryRequest) GroupByVersion() *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *ProductCategoryRequest) GroupByVersionAs(alias string) *ProductCategoryRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
