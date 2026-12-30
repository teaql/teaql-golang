

package sales_line

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedsearch"
	"retail-insight-service-core-workspace/lib/return_credit"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
)

type SalesLineRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableSalesLineRequest struct {
	request *SalesLineRequest
}

func NewSalesLineRequest() *SalesLineRequest {
	r := &SalesLineRequest{
		Query: core.NewSelectQuery("Sales Line"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewSalesLineMinimalRequest() *SalesLineRequest {
	r := NewSalesLineRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *SalesLineRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *SalesLineRequest) FilterByJson(source []byte) (*SalesLineRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *SalesLineRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *SalesLineRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *SalesLineRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedSalesLine().EntityDescriptor()
}

func (r *SalesLineRequest) NewRelationEntity() core.Entity {
	return newLoadedSalesLine()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *SalesLineRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *SalesLineRequest) teaqlHydrateQueryRecord(rec core.Record) (*SalesLine, error) {
	entity := newLoadedSalesLine()
	if err := entity.FromRecord(rec); err != nil { return nil, err }
	if relationValue, selected := rec["salesOrderEntity"]; selected {
		entity.markRelationLoaded("salesOrderEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["salesOrderEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("salesOrderEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["stockItemEntity"]; selected {
		entity.markRelationLoaded("stockItemEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["stockItemEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("stockItemEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["returnCreditList"]; selected {
		entity.markRelationLoaded("returnCreditList")
		factory := r.relationFactories["returnCreditList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation returnCreditList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation returnCreditList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*return_credit.ReturnCredit)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation returnCreditList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.ReturnCreditList().Add(childEntity)
			}}
	return entity, nil
}

func (r *SalesLineRequest) Comment(comment string) *SalesLineRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *SalesLineRequest) Purpose(purpose string) *ExecutableSalesLineRequest {
	r.purposeText = purpose
	return &ExecutableSalesLineRequest{request: r}
}

func (r *ExecutableSalesLineRequest) Comment(comment string) *ExecutableSalesLineRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *SalesLineRequest) Limit(limit uint64) *SalesLineRequest {
	r.Query.Limit(limit)
	return r
}

func (r *SalesLineRequest) Offset(offset uint64) *SalesLineRequest {
	r.Query.Offset(offset)
	return r
}

func (r *SalesLineRequest) OptimizeForContinuousPageFetch() *SalesLineRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *SalesLineRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *SalesLineRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *SalesLineRequest) OptimizePaginationWithIDSet() *SalesLineRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *SalesLineRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *SalesLineRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *SalesLineRequest) TopNProbeParentThreshold(threshold uint64) *SalesLineRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeSalesLineVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeSalesLineVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *SalesLineRequest) WithDeletedRows() *SalesLineRequest {
	r.Query.Filter = removeSalesLineVersionFilter(r.Query.Filter)
	return r
}

func (r *SalesLineRequest) DeletedRowsOnly() *SalesLineRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *SalesLineRequest) SelectId() *SalesLineRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *SalesLineRequest) WithIdIs(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithIdIsNot(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithIdIn(values []uint64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithIdNotIn(values []uint64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithIdGreaterThan(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithIdGreaterThanOrEqualTo(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithIdLessThan(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithIdLessThanOrEqualTo(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithIdBetween(lower uint64, upper uint64) *SalesLineRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithIdIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesLineRequest) WithIdIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByIdAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByIdDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *SalesLineRequest) SelectSalesOrder() *SalesLineRequest {
	r.Query.Project(teaqlSalesOrderStorageKey)
	return r
}

func (r *SalesLineRequest) WithSalesOrderIs(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlSalesOrderStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithSalesOrderIsNot(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlSalesOrderStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithSalesOrderIn(values []uint64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlSalesOrderStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithSalesOrderNotIn(values []uint64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlSalesOrderStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithSalesOrderGreaterThan(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlSalesOrderStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithSalesOrderGreaterThanOrEqualTo(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlSalesOrderStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithSalesOrderLessThan(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlSalesOrderStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithSalesOrderLessThanOrEqualTo(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlSalesOrderStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithSalesOrderBetween(lower uint64, upper uint64) *SalesLineRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlSalesOrderStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithSalesOrderIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlSalesOrderStorageKey))
	return r
}
func (r *SalesLineRequest) WithSalesOrderIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlSalesOrderStorageKey))
	return r
}
func (r *SalesLineRequest) FacetBySalesOrderAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesLineRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlSalesOrderStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetBySalesOrderAs", Alias: &name, Relation: "salesOrder"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesLineRequest) OrderBySalesOrderAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlSalesOrderStorageKey)
	return r
}
func (r *SalesLineRequest) OrderBySalesOrderDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlSalesOrderStorageKey)
	return r
}
func (r *SalesLineRequest) SelectStockItem() *SalesLineRequest {
	r.Query.Project(teaqlStockItemStorageKey)
	return r
}

func (r *SalesLineRequest) WithStockItemIs(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlStockItemStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithStockItemIsNot(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlStockItemStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithStockItemIn(values []uint64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlStockItemStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithStockItemNotIn(values []uint64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlStockItemStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithStockItemGreaterThan(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlStockItemStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithStockItemGreaterThanOrEqualTo(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlStockItemStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithStockItemLessThan(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlStockItemStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithStockItemLessThanOrEqualTo(value uint64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlStockItemStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesLineRequest) WithStockItemBetween(lower uint64, upper uint64) *SalesLineRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlStockItemStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithStockItemIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlStockItemStorageKey))
	return r
}
func (r *SalesLineRequest) WithStockItemIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlStockItemStorageKey))
	return r
}
func (r *SalesLineRequest) FacetByStockItemAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesLineRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlStockItemStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByStockItemAs", Alias: &name, Relation: "stockItem"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesLineRequest) OrderByStockItemAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlStockItemStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByStockItemDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlStockItemStorageKey)
	return r
}
func (r *SalesLineRequest) SelectQuantity() *SalesLineRequest {
	r.Query.Project(teaqlQuantityStorageKey)
	return r
}

func (r *SalesLineRequest) WithQuantityIs(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlQuantityStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithQuantityIsNot(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlQuantityStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithQuantityIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlQuantityStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithQuantityNotIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlQuantityStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithQuantityGreaterThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlQuantityStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithQuantityGreaterThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlQuantityStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithQuantityLessThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlQuantityStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithQuantityLessThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlQuantityStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithQuantityBetween(lower int64, upper int64) *SalesLineRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlQuantityStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithQuantityIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlQuantityStorageKey))
	return r
}
func (r *SalesLineRequest) WithQuantityIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlQuantityStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByQuantityAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlQuantityStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByQuantityDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlQuantityStorageKey)
	return r
}
func (r *SalesLineRequest) SelectUnitPriceMinor() *SalesLineRequest {
	r.Query.Project(teaqlUnitPriceMinorStorageKey)
	return r
}

func (r *SalesLineRequest) WithUnitPriceMinorIs(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUnitPriceMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorIsNot(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUnitPriceMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUnitPriceMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorNotIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUnitPriceMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorGreaterThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUnitPriceMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorGreaterThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUnitPriceMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorLessThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUnitPriceMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorLessThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUnitPriceMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorBetween(lower int64, upper int64) *SalesLineRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUnitPriceMinorStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUnitPriceMinorStorageKey))
	return r
}
func (r *SalesLineRequest) WithUnitPriceMinorIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUnitPriceMinorStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByUnitPriceMinorAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlUnitPriceMinorStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByUnitPriceMinorDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlUnitPriceMinorStorageKey)
	return r
}
func (r *SalesLineRequest) SelectDiscountMinor() *SalesLineRequest {
	r.Query.Project(teaqlDiscountMinorStorageKey)
	return r
}

func (r *SalesLineRequest) WithDiscountMinorIs(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlDiscountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorIsNot(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlDiscountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlDiscountMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorNotIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlDiscountMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorGreaterThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlDiscountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorGreaterThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlDiscountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorLessThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlDiscountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorLessThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlDiscountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorBetween(lower int64, upper int64) *SalesLineRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlDiscountMinorStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlDiscountMinorStorageKey))
	return r
}
func (r *SalesLineRequest) WithDiscountMinorIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlDiscountMinorStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByDiscountMinorAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlDiscountMinorStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByDiscountMinorDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlDiscountMinorStorageKey)
	return r
}
func (r *SalesLineRequest) SelectLineAmountMinor() *SalesLineRequest {
	r.Query.Project(teaqlLineAmountMinorStorageKey)
	return r
}

func (r *SalesLineRequest) WithLineAmountMinorIs(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlLineAmountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorIsNot(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlLineAmountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlLineAmountMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorNotIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlLineAmountMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorGreaterThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlLineAmountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorGreaterThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlLineAmountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorLessThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlLineAmountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorLessThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlLineAmountMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorBetween(lower int64, upper int64) *SalesLineRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlLineAmountMinorStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlLineAmountMinorStorageKey))
	return r
}
func (r *SalesLineRequest) WithLineAmountMinorIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlLineAmountMinorStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByLineAmountMinorAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlLineAmountMinorStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByLineAmountMinorDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlLineAmountMinorStorageKey)
	return r
}
func (r *SalesLineRequest) SelectUnitCostMinor() *SalesLineRequest {
	r.Query.Project(teaqlUnitCostMinorStorageKey)
	return r
}

func (r *SalesLineRequest) WithUnitCostMinorIs(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUnitCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorIsNot(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUnitCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUnitCostMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorNotIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUnitCostMinorStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorGreaterThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUnitCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorGreaterThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUnitCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorLessThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUnitCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorLessThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUnitCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorBetween(lower int64, upper int64) *SalesLineRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUnitCostMinorStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUnitCostMinorStorageKey))
	return r
}
func (r *SalesLineRequest) WithUnitCostMinorIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUnitCostMinorStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByUnitCostMinorAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlUnitCostMinorStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByUnitCostMinorDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlUnitCostMinorStorageKey)
	return r
}
func (r *SalesLineRequest) SelectCreateTime() *SalesLineRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *SalesLineRequest) WithCreateTimeIs(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithCreateTimeIsNot(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithCreateTimeIn(values []time.Time) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithCreateTimeNotIn(values []time.Time) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithCreateTimeGreaterThan(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithCreateTimeLessThan(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *SalesLineRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithCreateTimeIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesLineRequest) WithCreateTimeIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByCreateTimeAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByCreateTimeDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *SalesLineRequest) SelectUpdateTime() *SalesLineRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *SalesLineRequest) WithUpdateTimeIs(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeIsNot(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeIn(values []time.Time) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeNotIn(values []time.Time) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeGreaterThan(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeLessThan(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *SalesLineRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesLineRequest) WithUpdateTimeIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByUpdateTimeAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByUpdateTimeDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *SalesLineRequest) SelectVersion() *SalesLineRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *SalesLineRequest) WithVersionIs(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithVersionIsNot(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithVersionIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithVersionNotIn(values []int64) *SalesLineRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesLineRequest) WithVersionGreaterThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithVersionGreaterThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithVersionLessThan(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithVersionLessThanOrEqualTo(value int64) *SalesLineRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesLineRequest) WithVersionBetween(lower int64, upper int64) *SalesLineRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *SalesLineRequest) WithVersionIsKnown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesLineRequest) WithVersionIsUnknown() *SalesLineRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesLineRequest) OrderByVersionAsc() *SalesLineRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *SalesLineRequest) OrderByVersionDesc() *SalesLineRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *SalesLineRequest) SelectSalesOrderWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesLineRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlSalesOrderStorageKey)
	r.Query.RelationQuerySelection("salesOrderEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesOrderWith", Relation: "salesOrderEntity"}
	r.relationFactories["salesOrderEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}
func (r *SalesLineRequest) SelectStockItemWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesLineRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlStockItemStorageKey)
	r.Query.RelationQuerySelection("stockItemEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectStockItemWith", Relation: "stockItemEntity"}
	r.relationFactories["stockItemEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}

func (r *SalesLineRequest) WithSalesOrderMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesLineRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlSalesOrderStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesLineRequest) WithoutSalesOrderMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlSalesOrderStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}
func (r *SalesLineRequest) WithStockItemMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesLineRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlStockItemStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesLineRequest) WithoutStockItemMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlStockItemStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesLineRequest) CountReturnCredits() *SalesLineRequest {
	return r.CountReturnCreditsAs("countReturnCredits")

}
func (r *SalesLineRequest) CountReturnCreditsAs(alias string) *SalesLineRequest {
	r.CountReturnCreditsWith(alias, return_credit.NewReturnCreditRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	return r
}
func (r *SalesLineRequest) CountReturnCreditsWith(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountReturnCreditsWith", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *SalesLineRequest) MinCreditDateOfReturnCredits() *SalesLineRequest {
	return r.MinCreditDateOfReturnCreditsAs("minCreditDateOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MinCreditDateOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("credit_date", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreditDateOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MaxCreditDateOfReturnCredits() *SalesLineRequest {
	return r.MaxCreditDateOfReturnCreditsAs("maxCreditDateOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MaxCreditDateOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("credit_date", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreditDateOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SumReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.SumReturnedUnitsOfReturnCreditsAs("sumReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SumReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MinReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.MinReturnedUnitsOfReturnCreditsAs("minReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MinReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MaxReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.MaxReturnedUnitsOfReturnCreditsAs("maxReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MaxReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) AvgReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.AvgReturnedUnitsOfReturnCreditsAs("avgReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) AvgReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) StandardDeviationReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.StandardDeviationReturnedUnitsOfReturnCreditsAs("standardDeviationReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) StandardDeviationReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCreditsAs("squareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SampleVarianceReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.SampleVarianceReturnedUnitsOfReturnCreditsAs("sampleVarianceReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SampleVarianceReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SamplePopulationVarianceReturnedUnitsOfReturnCredits() *SalesLineRequest {
	return r.SamplePopulationVarianceReturnedUnitsOfReturnCreditsAs("samplePopulationVarianceReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SamplePopulationVarianceReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SumRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.SumRefundMinorOfReturnCreditsAs("sumRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SumRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MinRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.MinRefundMinorOfReturnCreditsAs("minRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MinRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MaxRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.MaxRefundMinorOfReturnCreditsAs("maxRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MaxRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) AvgRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.AvgRefundMinorOfReturnCreditsAs("avgRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) AvgRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) StandardDeviationRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.StandardDeviationRefundMinorOfReturnCreditsAs("standardDeviationRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) StandardDeviationRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCreditsAs("squareRootOfPopulationStandardDeviationRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SampleVarianceRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.SampleVarianceRefundMinorOfReturnCreditsAs("sampleVarianceRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SampleVarianceRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SamplePopulationVarianceRefundMinorOfReturnCredits() *SalesLineRequest {
	return r.SamplePopulationVarianceRefundMinorOfReturnCreditsAs("samplePopulationVarianceRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SamplePopulationVarianceRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SumRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.SumRecoveredCostMinorOfReturnCreditsAs("sumRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SumRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MinRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.MinRecoveredCostMinorOfReturnCreditsAs("minRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MinRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MaxRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.MaxRecoveredCostMinorOfReturnCreditsAs("maxRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MaxRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) AvgRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.AvgRecoveredCostMinorOfReturnCreditsAs("avgRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) AvgRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) StandardDeviationRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.StandardDeviationRecoveredCostMinorOfReturnCreditsAs("standardDeviationRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) StandardDeviationRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCreditsAs("squareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SampleVarianceRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.SampleVarianceRecoveredCostMinorOfReturnCreditsAs("sampleVarianceRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SampleVarianceRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) SamplePopulationVarianceRecoveredCostMinorOfReturnCredits() *SalesLineRequest {
	return r.SamplePopulationVarianceRecoveredCostMinorOfReturnCreditsAs("samplePopulationVarianceRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) SamplePopulationVarianceRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MinCreateTimeOfReturnCredits() *SalesLineRequest {
	return r.MinCreateTimeOfReturnCreditsAs("minCreateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MinCreateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MaxCreateTimeOfReturnCredits() *SalesLineRequest {
	return r.MaxCreateTimeOfReturnCreditsAs("maxCreateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MaxCreateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MinUpdateTimeOfReturnCredits() *SalesLineRequest {
	return r.MinUpdateTimeOfReturnCreditsAs("minUpdateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MinUpdateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) MaxUpdateTimeOfReturnCredits() *SalesLineRequest {
	return r.MaxUpdateTimeOfReturnCreditsAs("maxUpdateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *SalesLineRequest) MaxUpdateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesLineRequest) StatsFromReturnCredits(child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	return r.StatsFromReturnCreditsAs("refinements", child)
}

func (r *SalesLineRequest) StatsFromReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest, singleResult ...bool) *SalesLineRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromReturnCreditsAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("returnCreditList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"})
	return r
}

func (r *SalesLineRequest) SelectReturnCreditList() *SalesLineRequest {
	return r.SelectReturnCreditListWith(return_credit.NewReturnCreditRequest())
}

func (r *SalesLineRequest) SelectReturnCreditListWith(child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	r.Query.RelationQuerySelection("returnCreditList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectReturnCreditListWith", Relation: "returnCreditList"}
	r.relationFactories["returnCreditList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *SalesLineRequest) HaveReturnCredits() *SalesLineRequest {
	return r.WithReturnCreditListMatching(return_credit.NewReturnCreditRequest())
}

func (r *SalesLineRequest) HaveNoReturnCredits() *SalesLineRequest {
	return r.WithoutReturnCreditListMatching(return_credit.NewReturnCreditRequest())
}

func (r *SalesLineRequest) WithReturnCreditListMatching(child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_line_id"))
	return r
}

func (r *SalesLineRequest) WithoutReturnCreditListMatching(child *return_credit.ReturnCreditRequest) *SalesLineRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_line_id"))
	return r
}

func (e *ExecutableSalesLineRequest) NewEntity(context *runtime.UserContext) (*SalesLine, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewSalesLine(context)
}

func (e *ExecutableSalesLineRequest) ExecuteForOne(context *runtime.UserContext) (*SalesLine, error) {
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

func (e *ExecutableSalesLineRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*SalesLine], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*SalesLine, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableSalesLineRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*SalesLine) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*SalesLine, error) {
		entity := newLoadedSalesLine()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableSalesLineRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableSalesLineRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableSalesLineRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *SalesLineRequest) Count() *SalesLineRequest {
	return r.CountAs("count")
}

func (r *SalesLineRequest) CountAs(alias string) *SalesLineRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}

func (r *SalesLineRequest) MinQuantity() *SalesLineRequest {
	return r.MinQuantityAs("minOfQuantity")
}

func (r *SalesLineRequest) MinQuantityAs(alias string) *SalesLineRequest {
	r.Query.Min(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MaxQuantity() *SalesLineRequest {
	return r.MaxQuantityAs("maxOfQuantity")
}

func (r *SalesLineRequest) MaxQuantityAs(alias string) *SalesLineRequest {
	r.Query.Max(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) SumQuantity() *SalesLineRequest {
	return r.SumQuantityAs("sumOfQuantity")
}

func (r *SalesLineRequest) SumQuantityAs(alias string) *SalesLineRequest {
	r.Query.Sum(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) AvgQuantity() *SalesLineRequest {
	return r.AvgQuantityAs("avgOfQuantity")
}

func (r *SalesLineRequest) AvgQuantityAs(alias string) *SalesLineRequest {
	r.Query.Avg(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevQuantity() *SalesLineRequest {
	return r.StddevQuantityAs("standardDeviationOfQuantity")
}

func (r *SalesLineRequest) StddevQuantityAs(alias string) *SalesLineRequest {
	r.Query.Stddev(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevPopQuantity() *SalesLineRequest {
	return r.StddevPopQuantityAs("squareRootOfPopulationStandardDeviationOfQuantity")
}

func (r *SalesLineRequest) StddevPopQuantityAs(alias string) *SalesLineRequest {
	r.Query.StddevPop(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarSampQuantity() *SalesLineRequest {
	return r.VarSampQuantityAs("sampleVarianceOfQuantity")
}

func (r *SalesLineRequest) VarSampQuantityAs(alias string) *SalesLineRequest {
	r.Query.VarSamp(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarPopQuantity() *SalesLineRequest {
	return r.VarPopQuantityAs("samplePopulationVarianceOfQuantity")
}

func (r *SalesLineRequest) VarPopQuantityAs(alias string) *SalesLineRequest {
	r.Query.VarPop(teaqlQuantityStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MinUnitPriceMinor() *SalesLineRequest {
	return r.MinUnitPriceMinorAs("minOfUnitPriceMinor")
}

func (r *SalesLineRequest) MinUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.Min(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MaxUnitPriceMinor() *SalesLineRequest {
	return r.MaxUnitPriceMinorAs("maxOfUnitPriceMinor")
}

func (r *SalesLineRequest) MaxUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.Max(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) SumUnitPriceMinor() *SalesLineRequest {
	return r.SumUnitPriceMinorAs("sumOfUnitPriceMinor")
}

func (r *SalesLineRequest) SumUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.Sum(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) AvgUnitPriceMinor() *SalesLineRequest {
	return r.AvgUnitPriceMinorAs("avgOfUnitPriceMinor")
}

func (r *SalesLineRequest) AvgUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.Avg(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevUnitPriceMinor() *SalesLineRequest {
	return r.StddevUnitPriceMinorAs("standardDeviationOfUnitPriceMinor")
}

func (r *SalesLineRequest) StddevUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.Stddev(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevPopUnitPriceMinor() *SalesLineRequest {
	return r.StddevPopUnitPriceMinorAs("squareRootOfPopulationStandardDeviationOfUnitPriceMinor")
}

func (r *SalesLineRequest) StddevPopUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.StddevPop(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarSampUnitPriceMinor() *SalesLineRequest {
	return r.VarSampUnitPriceMinorAs("sampleVarianceOfUnitPriceMinor")
}

func (r *SalesLineRequest) VarSampUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.VarSamp(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarPopUnitPriceMinor() *SalesLineRequest {
	return r.VarPopUnitPriceMinorAs("samplePopulationVarianceOfUnitPriceMinor")
}

func (r *SalesLineRequest) VarPopUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.VarPop(teaqlUnitPriceMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MinDiscountMinor() *SalesLineRequest {
	return r.MinDiscountMinorAs("minOfDiscountMinor")
}

func (r *SalesLineRequest) MinDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.Min(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MaxDiscountMinor() *SalesLineRequest {
	return r.MaxDiscountMinorAs("maxOfDiscountMinor")
}

func (r *SalesLineRequest) MaxDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.Max(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) SumDiscountMinor() *SalesLineRequest {
	return r.SumDiscountMinorAs("sumOfDiscountMinor")
}

func (r *SalesLineRequest) SumDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.Sum(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) AvgDiscountMinor() *SalesLineRequest {
	return r.AvgDiscountMinorAs("avgOfDiscountMinor")
}

func (r *SalesLineRequest) AvgDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.Avg(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevDiscountMinor() *SalesLineRequest {
	return r.StddevDiscountMinorAs("standardDeviationOfDiscountMinor")
}

func (r *SalesLineRequest) StddevDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.Stddev(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevPopDiscountMinor() *SalesLineRequest {
	return r.StddevPopDiscountMinorAs("squareRootOfPopulationStandardDeviationOfDiscountMinor")
}

func (r *SalesLineRequest) StddevPopDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.StddevPop(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarSampDiscountMinor() *SalesLineRequest {
	return r.VarSampDiscountMinorAs("sampleVarianceOfDiscountMinor")
}

func (r *SalesLineRequest) VarSampDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.VarSamp(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarPopDiscountMinor() *SalesLineRequest {
	return r.VarPopDiscountMinorAs("samplePopulationVarianceOfDiscountMinor")
}

func (r *SalesLineRequest) VarPopDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.VarPop(teaqlDiscountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MinLineAmountMinor() *SalesLineRequest {
	return r.MinLineAmountMinorAs("minOfLineAmountMinor")
}

func (r *SalesLineRequest) MinLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.Min(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MaxLineAmountMinor() *SalesLineRequest {
	return r.MaxLineAmountMinorAs("maxOfLineAmountMinor")
}

func (r *SalesLineRequest) MaxLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.Max(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) SumLineAmountMinor() *SalesLineRequest {
	return r.SumLineAmountMinorAs("sumOfLineAmountMinor")
}

func (r *SalesLineRequest) SumLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.Sum(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) AvgLineAmountMinor() *SalesLineRequest {
	return r.AvgLineAmountMinorAs("avgOfLineAmountMinor")
}

func (r *SalesLineRequest) AvgLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.Avg(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevLineAmountMinor() *SalesLineRequest {
	return r.StddevLineAmountMinorAs("standardDeviationOfLineAmountMinor")
}

func (r *SalesLineRequest) StddevLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.Stddev(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevPopLineAmountMinor() *SalesLineRequest {
	return r.StddevPopLineAmountMinorAs("squareRootOfPopulationStandardDeviationOfLineAmountMinor")
}

func (r *SalesLineRequest) StddevPopLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.StddevPop(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarSampLineAmountMinor() *SalesLineRequest {
	return r.VarSampLineAmountMinorAs("sampleVarianceOfLineAmountMinor")
}

func (r *SalesLineRequest) VarSampLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.VarSamp(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarPopLineAmountMinor() *SalesLineRequest {
	return r.VarPopLineAmountMinorAs("samplePopulationVarianceOfLineAmountMinor")
}

func (r *SalesLineRequest) VarPopLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.VarPop(teaqlLineAmountMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MinUnitCostMinor() *SalesLineRequest {
	return r.MinUnitCostMinorAs("minOfUnitCostMinor")
}

func (r *SalesLineRequest) MinUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.Min(teaqlUnitCostMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) MaxUnitCostMinor() *SalesLineRequest {
	return r.MaxUnitCostMinorAs("maxOfUnitCostMinor")
}

func (r *SalesLineRequest) MaxUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.Max(teaqlUnitCostMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) SumUnitCostMinor() *SalesLineRequest {
	return r.SumUnitCostMinorAs("sumOfUnitCostMinor")
}

func (r *SalesLineRequest) SumUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.Sum(teaqlUnitCostMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) AvgUnitCostMinor() *SalesLineRequest {
	return r.AvgUnitCostMinorAs("avgOfUnitCostMinor")
}

func (r *SalesLineRequest) AvgUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.Avg(teaqlUnitCostMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevUnitCostMinor() *SalesLineRequest {
	return r.StddevUnitCostMinorAs("standardDeviationOfUnitCostMinor")
}

func (r *SalesLineRequest) StddevUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.Stddev(teaqlUnitCostMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) StddevPopUnitCostMinor() *SalesLineRequest {
	return r.StddevPopUnitCostMinorAs("squareRootOfPopulationStandardDeviationOfUnitCostMinor")
}

func (r *SalesLineRequest) StddevPopUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.StddevPop(teaqlUnitCostMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarSampUnitCostMinor() *SalesLineRequest {
	return r.VarSampUnitCostMinorAs("sampleVarianceOfUnitCostMinor")
}

func (r *SalesLineRequest) VarSampUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.VarSamp(teaqlUnitCostMinorStorageKey, alias)
	return r
}
func (r *SalesLineRequest) VarPopUnitCostMinor() *SalesLineRequest {
	return r.VarPopUnitCostMinorAs("samplePopulationVarianceOfUnitCostMinor")
}

func (r *SalesLineRequest) VarPopUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.VarPop(teaqlUnitCostMinorStorageKey, alias)
	return r
}

func (r *SalesLineRequest) GroupById() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByIdAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *SalesLineRequest) GroupBySalesOrder() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlSalesOrderStorageKey)
	return r
}

func (r *SalesLineRequest) GroupBySalesOrderAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlSalesOrderStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlSalesOrderStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByStockItem() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlStockItemStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByStockItemAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlStockItemStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlStockItemStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByQuantity() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlQuantityStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByQuantityAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlQuantityStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlQuantityStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByUnitPriceMinor() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlUnitPriceMinorStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByUnitPriceMinorAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlUnitPriceMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUnitPriceMinorStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByDiscountMinor() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlDiscountMinorStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByDiscountMinorAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlDiscountMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlDiscountMinorStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByLineAmountMinor() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlLineAmountMinorStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByLineAmountMinorAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlLineAmountMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlLineAmountMinorStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByUnitCostMinor() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlUnitCostMinorStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByUnitCostMinorAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlUnitCostMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUnitCostMinorStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByCreateTime() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByCreateTimeAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByUpdateTime() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByUpdateTimeAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *SalesLineRequest) GroupByVersion() *SalesLineRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *SalesLineRequest) GroupByVersionAs(alias string) *SalesLineRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
