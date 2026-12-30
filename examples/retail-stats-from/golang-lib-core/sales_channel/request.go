

package sales_channel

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

type SalesChannelRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableSalesChannelRequest struct {
	request *SalesChannelRequest
}

func NewSalesChannelRequest() *SalesChannelRequest {
	r := &SalesChannelRequest{
		Query: core.NewSelectQuery("Sales Channel"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewSalesChannelMinimalRequest() *SalesChannelRequest {
	r := NewSalesChannelRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *SalesChannelRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *SalesChannelRequest) FilterByJson(source []byte) (*SalesChannelRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *SalesChannelRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *SalesChannelRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *SalesChannelRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedSalesChannel().EntityDescriptor()
}

func (r *SalesChannelRequest) NewRelationEntity() core.Entity {
	return newLoadedSalesChannel()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *SalesChannelRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *SalesChannelRequest) teaqlHydrateQueryRecord(rec core.Record) (*SalesChannel, error) {
	entity := newLoadedSalesChannel()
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

func (r *SalesChannelRequest) Comment(comment string) *SalesChannelRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *SalesChannelRequest) Purpose(purpose string) *ExecutableSalesChannelRequest {
	r.purposeText = purpose
	return &ExecutableSalesChannelRequest{request: r}
}

func (r *ExecutableSalesChannelRequest) Comment(comment string) *ExecutableSalesChannelRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *SalesChannelRequest) Limit(limit uint64) *SalesChannelRequest {
	r.Query.Limit(limit)
	return r
}

func (r *SalesChannelRequest) Offset(offset uint64) *SalesChannelRequest {
	r.Query.Offset(offset)
	return r
}

func (r *SalesChannelRequest) OptimizeForContinuousPageFetch() *SalesChannelRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *SalesChannelRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *SalesChannelRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *SalesChannelRequest) OptimizePaginationWithIDSet() *SalesChannelRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *SalesChannelRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *SalesChannelRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *SalesChannelRequest) TopNProbeParentThreshold(threshold uint64) *SalesChannelRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeSalesChannelVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeSalesChannelVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *SalesChannelRequest) WithDeletedRows() *SalesChannelRequest {
	r.Query.Filter = removeSalesChannelVersionFilter(r.Query.Filter)
	return r
}

func (r *SalesChannelRequest) DeletedRowsOnly() *SalesChannelRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *SalesChannelRequest) SelectRetailGroup() *SalesChannelRequest {
	r.Query.Project(teaqlRetailGroupStorageKey)
	return r
}

func (r *SalesChannelRequest) WithRetailGroupIs(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupIsNot(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupIn(values []uint64) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupNotIn(values []uint64) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupGreaterThan(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupGreaterThanOrEqualTo(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupLessThan(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupLessThanOrEqualTo(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupBetween(lower uint64, upper uint64) *SalesChannelRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRetailGroupStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *SalesChannelRequest) WithRetailGroupIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *SalesChannelRequest) FacetByRetailGroupAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *SalesChannelRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRetailGroupStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRetailGroupAs", Alias: &name, Relation: "retailGroup"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *SalesChannelRequest) OrderByRetailGroupAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlRetailGroupStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByRetailGroupDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlRetailGroupStorageKey)
	return r
}
func (r *SalesChannelRequest) SelectId() *SalesChannelRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *SalesChannelRequest) WithIdIs(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithIdIsNot(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithIdIn(values []uint64) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithIdNotIn(values []uint64) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithIdGreaterThan(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithIdGreaterThanOrEqualTo(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithIdLessThan(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithIdLessThanOrEqualTo(value uint64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *SalesChannelRequest) WithIdBetween(lower uint64, upper uint64) *SalesChannelRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithIdIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesChannelRequest) WithIdIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *SalesChannelRequest) OrderByIdAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByIdDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *SalesChannelRequest) SelectName() *SalesChannelRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *SalesChannelRequest) WithNameIs(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithNameIsNot(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithNameIn(values []string) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithNameNotIn(values []string) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithNameGreaterThan(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithNameGreaterThanOrEqualTo(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithNameLessThan(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithNameLessThanOrEqualTo(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithNameBetween(lower string, upper string) *SalesChannelRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithNameIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *SalesChannelRequest) WithNameIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *SalesChannelRequest) WithNameContaining(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithNameNotContaining(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithNameStartingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithNameNotStartingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithNameEndingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithNameNotEndingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithNameSoundingLike(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *SalesChannelRequest) OrderByNameAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByNameDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *SalesChannelRequest) SelectCode() *SalesChannelRequest {
	r.Query.Project(teaqlCodeStorageKey)
	return r
}

func (r *SalesChannelRequest) WithCodeIs(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithCodeIsNot(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithCodeIn(values []string) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCodeStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithCodeNotIn(values []string) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCodeStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithCodeGreaterThan(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithCodeGreaterThanOrEqualTo(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithCodeLessThan(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithCodeLessThanOrEqualTo(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithCodeBetween(lower string, upper string) *SalesChannelRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCodeStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithCodeIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCodeStorageKey))
	return r
}
func (r *SalesChannelRequest) WithCodeIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCodeStorageKey))
	return r
}
func (r *SalesChannelRequest) WithCodeContaining(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprContain(teaqlCodeStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithCodeNotContaining(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlCodeStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithCodeStartingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlCodeStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithCodeNotStartingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlCodeStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithCodeEndingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlCodeStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithCodeNotEndingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlCodeStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithCodeSoundingLike(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlCodeStorageKey, core.ValText(term)))
	return r
}
func (r *SalesChannelRequest) OrderByCodeAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlCodeStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByCodeDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlCodeStorageKey)
	return r
}
func (r *SalesChannelRequest) SelectColor() *SalesChannelRequest {
	r.Query.Project(teaqlColorStorageKey)
	return r
}

func (r *SalesChannelRequest) WithColorIs(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithColorIsNot(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithColorIn(values []string) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlColorStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithColorNotIn(values []string) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlColorStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithColorGreaterThan(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithColorGreaterThanOrEqualTo(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithColorLessThan(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithColorLessThanOrEqualTo(value string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *SalesChannelRequest) WithColorBetween(lower string, upper string) *SalesChannelRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlColorStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithColorIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlColorStorageKey))
	return r
}
func (r *SalesChannelRequest) WithColorIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlColorStorageKey))
	return r
}
func (r *SalesChannelRequest) WithColorContaining(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprContain(teaqlColorStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithColorNotContaining(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlColorStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithColorStartingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlColorStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithColorNotStartingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlColorStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithColorEndingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlColorStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithColorNotEndingWith(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlColorStorageKey, term))
	return r
}
func (r *SalesChannelRequest) WithColorSoundingLike(term string) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlColorStorageKey, core.ValText(term)))
	return r
}
func (r *SalesChannelRequest) OrderByColorAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlColorStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByColorDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlColorStorageKey)
	return r
}
func (r *SalesChannelRequest) SelectDisplayOrder() *SalesChannelRequest {
	r.Query.Project(teaqlDisplayOrderStorageKey)
	return r
}

func (r *SalesChannelRequest) WithDisplayOrderIs(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderIsNot(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderIn(values []decimal.Decimal) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlDisplayOrderStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderNotIn(values []decimal.Decimal) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlDisplayOrderStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderGreaterThan(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderGreaterThanOrEqualTo(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderLessThan(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderLessThanOrEqualTo(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderBetween(lower decimal.Decimal, upper decimal.Decimal) *SalesChannelRequest {
	value := lower
	from := core.ValDecimal(value)
	value = upper
	to := core.ValDecimal(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlDisplayOrderStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *SalesChannelRequest) WithDisplayOrderIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *SalesChannelRequest) OrderByDisplayOrderAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlDisplayOrderStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByDisplayOrderDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlDisplayOrderStorageKey)
	return r
}
func (r *SalesChannelRequest) SelectProgress() *SalesChannelRequest {
	r.Query.Project(teaqlProgressStorageKey)
	return r
}

func (r *SalesChannelRequest) WithProgressIs(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithProgressIsNot(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithProgressIn(values []decimal.Decimal) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlProgressStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithProgressNotIn(values []decimal.Decimal) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlProgressStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithProgressGreaterThan(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithProgressGreaterThanOrEqualTo(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithProgressLessThan(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithProgressLessThanOrEqualTo(value decimal.Decimal) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *SalesChannelRequest) WithProgressBetween(lower decimal.Decimal, upper decimal.Decimal) *SalesChannelRequest {
	value := lower
	from := core.ValDecimal(value)
	value = upper
	to := core.ValDecimal(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlProgressStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithProgressIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlProgressStorageKey))
	return r
}
func (r *SalesChannelRequest) WithProgressIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlProgressStorageKey))
	return r
}
func (r *SalesChannelRequest) OrderByProgressAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlProgressStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByProgressDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlProgressStorageKey)
	return r
}
func (r *SalesChannelRequest) SelectVersion() *SalesChannelRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *SalesChannelRequest) WithVersionIs(value int64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesChannelRequest) WithVersionIsNot(value int64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesChannelRequest) WithVersionIn(values []int64) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithVersionNotIn(values []int64) *SalesChannelRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *SalesChannelRequest) WithVersionGreaterThan(value int64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesChannelRequest) WithVersionGreaterThanOrEqualTo(value int64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesChannelRequest) WithVersionLessThan(value int64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesChannelRequest) WithVersionLessThanOrEqualTo(value int64) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *SalesChannelRequest) WithVersionBetween(lower int64, upper int64) *SalesChannelRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *SalesChannelRequest) WithVersionIsKnown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesChannelRequest) WithVersionIsUnknown() *SalesChannelRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *SalesChannelRequest) OrderByVersionAsc() *SalesChannelRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *SalesChannelRequest) OrderByVersionDesc() *SalesChannelRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *SalesChannelRequest) SelectRetailGroupWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *SalesChannelRequest {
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

func (r *SalesChannelRequest) WithRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesChannelRequest) WithoutRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *SalesChannelRequest) CountSalesOrders() *SalesChannelRequest {
	return r.CountSalesOrdersAs("countSalesOrders")

}
func (r *SalesChannelRequest) CountSalesOrdersAs(alias string) *SalesChannelRequest {
	r.CountSalesOrdersWith(alias, sales_order.NewSalesOrderRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	return r
}
func (r *SalesChannelRequest) CountSalesOrdersWith(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesOrdersWith", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *SalesChannelRequest) MinBusinessDateOfSalesOrders() *SalesChannelRequest {
	return r.MinBusinessDateOfSalesOrdersAs("minBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MinBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MaxBusinessDateOfSalesOrders() *SalesChannelRequest {
	return r.MaxBusinessDateOfSalesOrdersAs("maxBusinessDateOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MaxBusinessDateOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("business_date", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxBusinessDateOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SumTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.SumTotalMinorOfSalesOrdersAs("sumTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SumTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MinTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.MinTotalMinorOfSalesOrdersAs("minTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MinTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MaxTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.MaxTotalMinorOfSalesOrdersAs("maxTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MaxTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) AvgTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.AvgTotalMinorOfSalesOrdersAs("avgTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) AvgTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) StandardDeviationTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.StandardDeviationTotalMinorOfSalesOrdersAs("standardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) StandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SampleVarianceTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.SampleVarianceTotalMinorOfSalesOrdersAs("sampleVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SampleVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SamplePopulationVarianceTotalMinorOfSalesOrders() *SalesChannelRequest {
	return r.SamplePopulationVarianceTotalMinorOfSalesOrdersAs("samplePopulationVarianceTotalMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SamplePopulationVarianceTotalMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("total_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceTotalMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SumCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.SumCostMinorOfSalesOrdersAs("sumCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SumCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MinCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.MinCostMinorOfSalesOrdersAs("minCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MinCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MaxCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.MaxCostMinorOfSalesOrdersAs("maxCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MaxCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) AvgCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.AvgCostMinorOfSalesOrdersAs("avgCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) AvgCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) StandardDeviationCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.StandardDeviationCostMinorOfSalesOrdersAs("standardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) StandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs("squareRootOfPopulationStandardDeviationCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SampleVarianceCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.SampleVarianceCostMinorOfSalesOrdersAs("sampleVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SampleVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) SamplePopulationVarianceCostMinorOfSalesOrders() *SalesChannelRequest {
	return r.SamplePopulationVarianceCostMinorOfSalesOrdersAs("samplePopulationVarianceCostMinorOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) SamplePopulationVarianceCostMinorOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("cost_minor", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceCostMinorOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MinCreateTimeOfSalesOrders() *SalesChannelRequest {
	return r.MinCreateTimeOfSalesOrdersAs("minCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MinCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MaxCreateTimeOfSalesOrders() *SalesChannelRequest {
	return r.MaxCreateTimeOfSalesOrdersAs("maxCreateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MaxCreateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MinUpdateTimeOfSalesOrders() *SalesChannelRequest {
	return r.MinUpdateTimeOfSalesOrdersAs("minUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MinUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) MaxUpdateTimeOfSalesOrders() *SalesChannelRequest {
	return r.MaxUpdateTimeOfSalesOrdersAs("maxUpdateTimeOfSalesOrders", sales_order.NewSalesOrderRequest())
}
func (r *SalesChannelRequest) MaxUpdateTimeOfSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("salesOrderList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfSalesOrdersAs", Alias: &alias, Relation: "salesOrderList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *SalesChannelRequest) StatsFromSalesOrders(child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	return r.StatsFromSalesOrdersAs("refinements", child)
}

func (r *SalesChannelRequest) StatsFromSalesOrdersAs(alias string, child *sales_order.SalesOrderRequest, singleResult ...bool) *SalesChannelRequest {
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

func (r *SalesChannelRequest) SelectSalesOrderList() *SalesChannelRequest {
	return r.SelectSalesOrderListWith(sales_order.NewSalesOrderRequest())
}

func (r *SalesChannelRequest) SelectSalesOrderListWith(child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	r.Query.RelationQuerySelection("salesOrderList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesOrderListWith", Relation: "salesOrderList"}
	r.relationFactories["salesOrderList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *SalesChannelRequest) HaveSalesOrders() *SalesChannelRequest {
	return r.WithSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *SalesChannelRequest) HaveNoSalesOrders() *SalesChannelRequest {
	return r.WithoutSalesOrderListMatching(sales_order.NewSalesOrderRequest())
}

func (r *SalesChannelRequest) WithSalesOrderListMatching(child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_channel_id"))
	return r
}

func (r *SalesChannelRequest) WithoutSalesOrderListMatching(child *sales_order.SalesOrderRequest) *SalesChannelRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "sales_channel_id"))
	return r
}

func (e *ExecutableSalesChannelRequest) NewEntity(context *runtime.UserContext) (*SalesChannel, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewSalesChannel(context)
}

func (e *ExecutableSalesChannelRequest) ExecuteForOne(context *runtime.UserContext) (*SalesChannel, error) {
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

func (e *ExecutableSalesChannelRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*SalesChannel], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*SalesChannel, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableSalesChannelRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*SalesChannel) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*SalesChannel, error) {
		entity := newLoadedSalesChannel()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableSalesChannelRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableSalesChannelRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableSalesChannelRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *SalesChannelRequest) Count() *SalesChannelRequest {
	return r.CountAs("count")
}

func (r *SalesChannelRequest) CountAs(alias string) *SalesChannelRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}

func (r *SalesChannelRequest) MinDisplayOrder() *SalesChannelRequest {
	return r.MinDisplayOrderAs("minOfDisplayOrder")
}

func (r *SalesChannelRequest) MinDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.Min(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) MaxDisplayOrder() *SalesChannelRequest {
	return r.MaxDisplayOrderAs("maxOfDisplayOrder")
}

func (r *SalesChannelRequest) MaxDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.Max(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) SumDisplayOrder() *SalesChannelRequest {
	return r.SumDisplayOrderAs("sumOfDisplayOrder")
}

func (r *SalesChannelRequest) SumDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.Sum(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) AvgDisplayOrder() *SalesChannelRequest {
	return r.AvgDisplayOrderAs("avgOfDisplayOrder")
}

func (r *SalesChannelRequest) AvgDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.Avg(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) StddevDisplayOrder() *SalesChannelRequest {
	return r.StddevDisplayOrderAs("standardDeviationOfDisplayOrder")
}

func (r *SalesChannelRequest) StddevDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.Stddev(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) StddevPopDisplayOrder() *SalesChannelRequest {
	return r.StddevPopDisplayOrderAs("squareRootOfPopulationStandardDeviationOfDisplayOrder")
}

func (r *SalesChannelRequest) StddevPopDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.StddevPop(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) VarSampDisplayOrder() *SalesChannelRequest {
	return r.VarSampDisplayOrderAs("sampleVarianceOfDisplayOrder")
}

func (r *SalesChannelRequest) VarSampDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.VarSamp(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) VarPopDisplayOrder() *SalesChannelRequest {
	return r.VarPopDisplayOrderAs("samplePopulationVarianceOfDisplayOrder")
}

func (r *SalesChannelRequest) VarPopDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.VarPop(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) MinProgress() *SalesChannelRequest {
	return r.MinProgressAs("minOfProgress")
}

func (r *SalesChannelRequest) MinProgressAs(alias string) *SalesChannelRequest {
	r.Query.Min(teaqlProgressStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) MaxProgress() *SalesChannelRequest {
	return r.MaxProgressAs("maxOfProgress")
}

func (r *SalesChannelRequest) MaxProgressAs(alias string) *SalesChannelRequest {
	r.Query.Max(teaqlProgressStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) SumProgress() *SalesChannelRequest {
	return r.SumProgressAs("sumOfProgress")
}

func (r *SalesChannelRequest) SumProgressAs(alias string) *SalesChannelRequest {
	r.Query.Sum(teaqlProgressStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) AvgProgress() *SalesChannelRequest {
	return r.AvgProgressAs("avgOfProgress")
}

func (r *SalesChannelRequest) AvgProgressAs(alias string) *SalesChannelRequest {
	r.Query.Avg(teaqlProgressStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) StddevProgress() *SalesChannelRequest {
	return r.StddevProgressAs("standardDeviationOfProgress")
}

func (r *SalesChannelRequest) StddevProgressAs(alias string) *SalesChannelRequest {
	r.Query.Stddev(teaqlProgressStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) StddevPopProgress() *SalesChannelRequest {
	return r.StddevPopProgressAs("squareRootOfPopulationStandardDeviationOfProgress")
}

func (r *SalesChannelRequest) StddevPopProgressAs(alias string) *SalesChannelRequest {
	r.Query.StddevPop(teaqlProgressStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) VarSampProgress() *SalesChannelRequest {
	return r.VarSampProgressAs("sampleVarianceOfProgress")
}

func (r *SalesChannelRequest) VarSampProgressAs(alias string) *SalesChannelRequest {
	r.Query.VarSamp(teaqlProgressStorageKey, alias)
	return r
}
func (r *SalesChannelRequest) VarPopProgress() *SalesChannelRequest {
	return r.VarPopProgressAs("samplePopulationVarianceOfProgress")
}

func (r *SalesChannelRequest) VarPopProgressAs(alias string) *SalesChannelRequest {
	r.Query.VarPop(teaqlProgressStorageKey, alias)
	return r
}

func (r *SalesChannelRequest) GroupByRetailGroup() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByRetailGroupAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *SalesChannelRequest) GroupById() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByIdAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *SalesChannelRequest) GroupByName() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByNameAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *SalesChannelRequest) GroupByCode() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlCodeStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByCodeAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCodeStorageKey))
	return r
}
func (r *SalesChannelRequest) GroupByColor() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlColorStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByColorAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlColorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlColorStorageKey))
	return r
}
func (r *SalesChannelRequest) GroupByDisplayOrder() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlDisplayOrderStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByDisplayOrderAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlDisplayOrderStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *SalesChannelRequest) GroupByProgress() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlProgressStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByProgressAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlProgressStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlProgressStorageKey))
	return r
}
func (r *SalesChannelRequest) GroupByVersion() *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *SalesChannelRequest) GroupByVersionAs(alias string) *SalesChannelRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
