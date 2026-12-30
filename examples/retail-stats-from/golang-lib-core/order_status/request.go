

package order_status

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

type OrderStatusRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableOrderStatusRequest struct {
	request *OrderStatusRequest
}

func NewOrderStatusRequest() *OrderStatusRequest {
	r := &OrderStatusRequest{
		Query: core.NewSelectQuery("Order Status"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewOrderStatusMinimalRequest() *OrderStatusRequest {
	r := NewOrderStatusRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *OrderStatusRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *OrderStatusRequest) FilterByJson(source []byte) (*OrderStatusRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *OrderStatusRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *OrderStatusRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *OrderStatusRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedOrderStatus().EntityDescriptor()
}

func (r *OrderStatusRequest) NewRelationEntity() core.Entity {
	return newLoadedOrderStatus()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *OrderStatusRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *OrderStatusRequest) teaqlHydrateQueryRecord(rec core.Record) (*OrderStatus, error) {
	entity := newLoadedOrderStatus()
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

func (r *OrderStatusRequest) Comment(comment string) *OrderStatusRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *OrderStatusRequest) Purpose(purpose string) *ExecutableOrderStatusRequest {
	r.purposeText = purpose
	return &ExecutableOrderStatusRequest{request: r}
}

func (r *ExecutableOrderStatusRequest) Comment(comment string) *ExecutableOrderStatusRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *OrderStatusRequest) Limit(limit uint64) *OrderStatusRequest {
	r.Query.Limit(limit)
	return r
}

func (r *OrderStatusRequest) Offset(offset uint64) *OrderStatusRequest {
	r.Query.Offset(offset)
	return r
}

func (r *OrderStatusRequest) OptimizeForContinuousPageFetch() *OrderStatusRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *OrderStatusRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *OrderStatusRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *OrderStatusRequest) OptimizePaginationWithIDSet() *OrderStatusRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *OrderStatusRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *OrderStatusRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *OrderStatusRequest) TopNProbeParentThreshold(threshold uint64) *OrderStatusRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeOrderStatusVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeOrderStatusVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *OrderStatusRequest) WithDeletedRows() *OrderStatusRequest {
	r.Query.Filter = removeOrderStatusVersionFilter(r.Query.Filter)
	return r
}

func (r *OrderStatusRequest) DeletedRowsOnly() *OrderStatusRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *OrderStatusRequest) SelectRetailGroup() *OrderStatusRequest {
	r.Query.Project(teaqlRetailGroupStorageKey)
	return r
}

func (r *OrderStatusRequest) WithRetailGroupIs(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupIsNot(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupIn(values []uint64) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupNotIn(values []uint64) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupGreaterThan(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupGreaterThanOrEqualTo(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupLessThan(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupLessThanOrEqualTo(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupBetween(lower uint64, upper uint64) *OrderStatusRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRetailGroupStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *OrderStatusRequest) WithRetailGroupIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *OrderStatusRequest) FacetByRetailGroupAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *OrderStatusRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRetailGroupStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRetailGroupAs", Alias: &name, Relation: "retailGroup"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *OrderStatusRequest) OrderByRetailGroupAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlRetailGroupStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByRetailGroupDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlRetailGroupStorageKey)
	return r
}
func (r *OrderStatusRequest) SelectId() *OrderStatusRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *OrderStatusRequest) WithIdIs(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithIdIsNot(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithIdIn(values []uint64) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithIdNotIn(values []uint64) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithIdGreaterThan(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithIdGreaterThanOrEqualTo(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithIdLessThan(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithIdLessThanOrEqualTo(value uint64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *OrderStatusRequest) WithIdBetween(lower uint64, upper uint64) *OrderStatusRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithIdIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *OrderStatusRequest) WithIdIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *OrderStatusRequest) OrderByIdAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByIdDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *OrderStatusRequest) SelectName() *OrderStatusRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *OrderStatusRequest) WithNameIs(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithNameIsNot(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithNameIn(values []string) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithNameNotIn(values []string) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithNameGreaterThan(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithNameGreaterThanOrEqualTo(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithNameLessThan(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithNameLessThanOrEqualTo(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithNameBetween(lower string, upper string) *OrderStatusRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithNameIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *OrderStatusRequest) WithNameIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *OrderStatusRequest) WithNameContaining(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithNameNotContaining(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithNameStartingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithNameNotStartingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithNameEndingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithNameNotEndingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithNameSoundingLike(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *OrderStatusRequest) OrderByNameAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByNameDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *OrderStatusRequest) SelectCode() *OrderStatusRequest {
	r.Query.Project(teaqlCodeStorageKey)
	return r
}

func (r *OrderStatusRequest) WithCodeIs(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithCodeIsNot(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithCodeIn(values []string) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCodeStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithCodeNotIn(values []string) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCodeStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithCodeGreaterThan(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithCodeGreaterThanOrEqualTo(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithCodeLessThan(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithCodeLessThanOrEqualTo(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithCodeBetween(lower string, upper string) *OrderStatusRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCodeStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithCodeIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCodeStorageKey))
	return r
}
func (r *OrderStatusRequest) WithCodeIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCodeStorageKey))
	return r
}
func (r *OrderStatusRequest) WithCodeContaining(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprContain(teaqlCodeStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithCodeNotContaining(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlCodeStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithCodeStartingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlCodeStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithCodeNotStartingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlCodeStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithCodeEndingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlCodeStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithCodeNotEndingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlCodeStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithCodeSoundingLike(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlCodeStorageKey, core.ValText(term)))
	return r
}
func (r *OrderStatusRequest) OrderByCodeAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlCodeStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByCodeDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlCodeStorageKey)
	return r
}
func (r *OrderStatusRequest) SelectColor() *OrderStatusRequest {
	r.Query.Project(teaqlColorStorageKey)
	return r
}

func (r *OrderStatusRequest) WithColorIs(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithColorIsNot(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithColorIn(values []string) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlColorStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithColorNotIn(values []string) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlColorStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithColorGreaterThan(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithColorGreaterThanOrEqualTo(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithColorLessThan(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithColorLessThanOrEqualTo(value string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *OrderStatusRequest) WithColorBetween(lower string, upper string) *OrderStatusRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlColorStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithColorIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlColorStorageKey))
	return r
}
func (r *OrderStatusRequest) WithColorIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlColorStorageKey))
	return r
}
func (r *OrderStatusRequest) WithColorContaining(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprContain(teaqlColorStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithColorNotContaining(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlColorStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithColorStartingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlColorStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithColorNotStartingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlColorStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithColorEndingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlColorStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithColorNotEndingWith(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlColorStorageKey, term))
	return r
}
func (r *OrderStatusRequest) WithColorSoundingLike(term string) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlColorStorageKey, core.ValText(term)))
	return r
}
func (r *OrderStatusRequest) OrderByColorAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlColorStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByColorDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlColorStorageKey)
	return r
}
func (r *OrderStatusRequest) SelectDisplayOrder() *OrderStatusRequest {
	r.Query.Project(teaqlDisplayOrderStorageKey)
	return r
}

func (r *OrderStatusRequest) WithDisplayOrderIs(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderIsNot(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderIn(values []decimal.Decimal) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlDisplayOrderStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderNotIn(values []decimal.Decimal) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlDisplayOrderStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderGreaterThan(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderGreaterThanOrEqualTo(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderLessThan(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderLessThanOrEqualTo(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderBetween(lower decimal.Decimal, upper decimal.Decimal) *OrderStatusRequest {
	value := lower
	from := core.ValDecimal(value)
	value = upper
	to := core.ValDecimal(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlDisplayOrderStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *OrderStatusRequest) WithDisplayOrderIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *OrderStatusRequest) OrderByDisplayOrderAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlDisplayOrderStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByDisplayOrderDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlDisplayOrderStorageKey)
	return r
}
func (r *OrderStatusRequest) SelectProgress() *OrderStatusRequest {
	r.Query.Project(teaqlProgressStorageKey)
	return r
}

func (r *OrderStatusRequest) WithProgressIs(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithProgressIsNot(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithProgressIn(values []decimal.Decimal) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlProgressStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithProgressNotIn(values []decimal.Decimal) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlProgressStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithProgressGreaterThan(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithProgressGreaterThanOrEqualTo(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithProgressLessThan(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithProgressLessThanOrEqualTo(value decimal.Decimal) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *OrderStatusRequest) WithProgressBetween(lower decimal.Decimal, upper decimal.Decimal) *OrderStatusRequest {
	value := lower
	from := core.ValDecimal(value)
	value = upper
	to := core.ValDecimal(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlProgressStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithProgressIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlProgressStorageKey))
	return r
}
func (r *OrderStatusRequest) WithProgressIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlProgressStorageKey))
	return r
}
func (r *OrderStatusRequest) OrderByProgressAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlProgressStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByProgressDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlProgressStorageKey)
	return r
}
func (r *OrderStatusRequest) SelectVersion() *OrderStatusRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *OrderStatusRequest) WithVersionIs(value int64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *OrderStatusRequest) WithVersionIsNot(value int64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *OrderStatusRequest) WithVersionIn(values []int64) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithVersionNotIn(values []int64) *OrderStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *OrderStatusRequest) WithVersionGreaterThan(value int64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *OrderStatusRequest) WithVersionGreaterThanOrEqualTo(value int64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *OrderStatusRequest) WithVersionLessThan(value int64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *OrderStatusRequest) WithVersionLessThanOrEqualTo(value int64) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *OrderStatusRequest) WithVersionBetween(lower int64, upper int64) *OrderStatusRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *OrderStatusRequest) WithVersionIsKnown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *OrderStatusRequest) WithVersionIsUnknown() *OrderStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *OrderStatusRequest) OrderByVersionAsc() *OrderStatusRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *OrderStatusRequest) OrderByVersionDesc() *OrderStatusRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *OrderStatusRequest) SelectRetailGroupWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *OrderStatusRequest {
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

func (r *OrderStatusRequest) WithRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *OrderStatusRequest) WithoutRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *OrderStatusRequest) CountSalesOrders() *OrderStatusRequest {
	return r.CountSalesOrdersAs("countSalesOrders")

}
func (r *OrderStatusRequest) CountSalesOrdersAs(alias string) *OrderStatusRequest {
	r.CountSalesOrdersWith(alias, sales_order.NewSalesOrderRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	return r
}
func (r *OrderStatusRequest) CountSalesOrdersWith(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersWith", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *OrderStatusRequest) MinBusinessDateOfSalesOrders() *OrderStatusRequest {
	return r.MinBusinessDateOfSalesOrdersAs("minBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MinBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MaxBusinessDateOfSalesOrders() *OrderStatusRequest {
	return r.MaxBusinessDateOfSalesOrdersAs("maxBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MaxBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SumTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.SumTotalMinorOfSalesOrdersAs("sumTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SumTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MinTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.MinTotalMinorOfSalesOrdersAs("minTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MinTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MaxTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.MaxTotalMinorOfSalesOrdersAs("maxTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MaxTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) AvgTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.AvgTotalMinorOfSalesOrdersAs("avgTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) AvgTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) StandardDeviationTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.StandardDeviationTotalMinorOfSalesOrdersAs("standardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) StandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SampleVarianceTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.SampleVarianceTotalMinorOfSalesOrdersAs("sampleVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SampleVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SamplePopulationVarianceTotalMinorOfSalesOrders() *OrderStatusRequest {
	return r.SamplePopulationVarianceTotalMinorOfSalesOrdersAs("samplePopulationVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SamplePopulationVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SumCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.SumCostMinorOfSalesOrdersAs("sumCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SumCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MinCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.MinCostMinorOfSalesOrdersAs("minCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MinCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MaxCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.MaxCostMinorOfSalesOrdersAs("maxCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MaxCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) AvgCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.AvgCostMinorOfSalesOrdersAs("avgCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) AvgCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) StandardDeviationCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.StandardDeviationCostMinorOfSalesOrdersAs("standardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) StandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SampleVarianceCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.SampleVarianceCostMinorOfSalesOrdersAs("sampleVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SampleVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) SamplePopulationVarianceCostMinorOfSalesOrders() *OrderStatusRequest {
	return r.SamplePopulationVarianceCostMinorOfSalesOrdersAs("samplePopulationVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) SamplePopulationVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MinCreateTimeOfSalesOrders() *OrderStatusRequest {
	return r.MinCreateTimeOfSalesOrdersAs("minCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MinCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MaxCreateTimeOfSalesOrders() *OrderStatusRequest {
	return r.MaxCreateTimeOfSalesOrdersAs("maxCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MaxCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MinUpdateTimeOfSalesOrders() *OrderStatusRequest {
	return r.MinUpdateTimeOfSalesOrdersAs("minUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MinUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) MaxUpdateTimeOfSalesOrders() *OrderStatusRequest {
	return r.MaxUpdateTimeOfSalesOrdersAs("maxUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *OrderStatusRequest) MaxUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *OrderStatusRequest) StatsFromSalesOrders(child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	return r.StatsFromSalesOrdersAs("refinements", child)
}

func (r *OrderStatusRequest) StatsFromSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest, singleResult ...bool) *OrderStatusRequest {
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

func (r *OrderStatusRequest) SelectSalesOrderList() *OrderStatusRequest {
	return r.SelectSalesOrderListWith(sales_order.NewSalesOrderRequest())
}

func (r *OrderStatusRequest) SelectSalesOrderListWith(child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	r.Query.RelationQuerySelection("salesOrderList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesOrderListWith", Relation: "salesOrderList"}
	r.relationFactories["salesOrderList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *OrderStatusRequest) HaveSalesOrders() *OrderStatusRequest {
	return r.WithSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *OrderStatusRequest) HaveNoSalesOrders() *OrderStatusRequest {
	return r.WithoutSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *OrderStatusRequest) WithSalesOrderListMatching(child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "order_status_id"))
	return r
}

func (r *OrderStatusRequest) WithoutSalesOrderListMatching(child *sales_order.SalesOrderRequest) *OrderStatusRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "order_status_id"))
	return r
}

func (e *ExecutableOrderStatusRequest) NewEntity(context *runtime.UserContext) (*OrderStatus, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewOrderStatus(context)
}

func (e *ExecutableOrderStatusRequest) ExecuteForOne(context *runtime.UserContext) (*OrderStatus, error) {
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

func (e *ExecutableOrderStatusRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*OrderStatus], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*OrderStatus, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableOrderStatusRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*OrderStatus) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*OrderStatus, error) {
		entity := newLoadedOrderStatus()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableOrderStatusRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableOrderStatusRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableOrderStatusRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *OrderStatusRequest) Count() *OrderStatusRequest {
	return r.CountAs("count")
}

func (r *OrderStatusRequest) CountAs(alias string) *OrderStatusRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}

func (r *OrderStatusRequest) MinDisplayOrder() *OrderStatusRequest {
	return r.MinDisplayOrderAs("minOfDisplayOrder")
}

func (r *OrderStatusRequest) MinDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.Min(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) MaxDisplayOrder() *OrderStatusRequest {
	return r.MaxDisplayOrderAs("maxOfDisplayOrder")
}

func (r *OrderStatusRequest) MaxDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.Max(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) SumDisplayOrder() *OrderStatusRequest {
	return r.SumDisplayOrderAs("sumOfDisplayOrder")
}

func (r *OrderStatusRequest) SumDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.Sum(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) AvgDisplayOrder() *OrderStatusRequest {
	return r.AvgDisplayOrderAs("avgOfDisplayOrder")
}

func (r *OrderStatusRequest) AvgDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.Avg(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) StddevDisplayOrder() *OrderStatusRequest {
	return r.StddevDisplayOrderAs("standardDeviationOfDisplayOrder")
}

func (r *OrderStatusRequest) StddevDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.Stddev(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) StddevPopDisplayOrder() *OrderStatusRequest {
	return r.StddevPopDisplayOrderAs("squareRootOfPopulationStandardDeviationOfDisplayOrder")
}

func (r *OrderStatusRequest) StddevPopDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.StddevPop(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) VarSampDisplayOrder() *OrderStatusRequest {
	return r.VarSampDisplayOrderAs("sampleVarianceOfDisplayOrder")
}

func (r *OrderStatusRequest) VarSampDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.VarSamp(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) VarPopDisplayOrder() *OrderStatusRequest {
	return r.VarPopDisplayOrderAs("samplePopulationVarianceOfDisplayOrder")
}

func (r *OrderStatusRequest) VarPopDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.VarPop(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) MinProgress() *OrderStatusRequest {
	return r.MinProgressAs("minOfProgress")
}

func (r *OrderStatusRequest) MinProgressAs(alias string) *OrderStatusRequest {
	r.Query.Min(teaqlProgressStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) MaxProgress() *OrderStatusRequest {
	return r.MaxProgressAs("maxOfProgress")
}

func (r *OrderStatusRequest) MaxProgressAs(alias string) *OrderStatusRequest {
	r.Query.Max(teaqlProgressStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) SumProgress() *OrderStatusRequest {
	return r.SumProgressAs("sumOfProgress")
}

func (r *OrderStatusRequest) SumProgressAs(alias string) *OrderStatusRequest {
	r.Query.Sum(teaqlProgressStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) AvgProgress() *OrderStatusRequest {
	return r.AvgProgressAs("avgOfProgress")
}

func (r *OrderStatusRequest) AvgProgressAs(alias string) *OrderStatusRequest {
	r.Query.Avg(teaqlProgressStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) StddevProgress() *OrderStatusRequest {
	return r.StddevProgressAs("standardDeviationOfProgress")
}

func (r *OrderStatusRequest) StddevProgressAs(alias string) *OrderStatusRequest {
	r.Query.Stddev(teaqlProgressStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) StddevPopProgress() *OrderStatusRequest {
	return r.StddevPopProgressAs("squareRootOfPopulationStandardDeviationOfProgress")
}

func (r *OrderStatusRequest) StddevPopProgressAs(alias string) *OrderStatusRequest {
	r.Query.StddevPop(teaqlProgressStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) VarSampProgress() *OrderStatusRequest {
	return r.VarSampProgressAs("sampleVarianceOfProgress")
}

func (r *OrderStatusRequest) VarSampProgressAs(alias string) *OrderStatusRequest {
	r.Query.VarSamp(teaqlProgressStorageKey, alias)
	return r
}
func (r *OrderStatusRequest) VarPopProgress() *OrderStatusRequest {
	return r.VarPopProgressAs("samplePopulationVarianceOfProgress")
}

func (r *OrderStatusRequest) VarPopProgressAs(alias string) *OrderStatusRequest {
	r.Query.VarPop(teaqlProgressStorageKey, alias)
	return r
}

func (r *OrderStatusRequest) GroupByRetailGroup() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByRetailGroupAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *OrderStatusRequest) GroupById() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByIdAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *OrderStatusRequest) GroupByName() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByNameAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *OrderStatusRequest) GroupByCode() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlCodeStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByCodeAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCodeStorageKey))
	return r
}
func (r *OrderStatusRequest) GroupByColor() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlColorStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByColorAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlColorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlColorStorageKey))
	return r
}
func (r *OrderStatusRequest) GroupByDisplayOrder() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlDisplayOrderStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByDisplayOrderAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlDisplayOrderStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *OrderStatusRequest) GroupByProgress() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlProgressStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByProgressAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlProgressStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlProgressStorageKey))
	return r
}
func (r *OrderStatusRequest) GroupByVersion() *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *OrderStatusRequest) GroupByVersionAs(alias string) *OrderStatusRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
