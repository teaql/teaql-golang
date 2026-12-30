

package return_credit

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedsearch"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
)

type ReturnCreditRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableReturnCreditRequest struct {
	request *ReturnCreditRequest
}

func NewReturnCreditRequest() *ReturnCreditRequest {
	r := &ReturnCreditRequest{
		Query: core.NewSelectQuery("Return Credit"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewReturnCreditMinimalRequest() *ReturnCreditRequest {
	r := NewReturnCreditRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *ReturnCreditRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *ReturnCreditRequest) FilterByJson(source []byte) (*ReturnCreditRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *ReturnCreditRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *ReturnCreditRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *ReturnCreditRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedReturnCredit().EntityDescriptor()
}

func (r *ReturnCreditRequest) NewRelationEntity() core.Entity {
	return newLoadedReturnCredit()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *ReturnCreditRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *ReturnCreditRequest) teaqlHydrateQueryRecord(rec core.Record) (*ReturnCredit, error) {
	entity := newLoadedReturnCredit()
	if err := entity.FromRecord(rec); err != nil { return nil, err }
	if relationValue, selected := rec["salesLineEntity"]; selected {
		entity.markRelationLoaded("salesLineEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["salesLineEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("salesLineEntity", childEntity)
			}
		}
	}
	if relationValue, selected := rec["refundStatusEntity"]; selected {
		entity.markRelationLoaded("refundStatusEntity")
		if childRecord, ok := relationValue.V.(core.Record); ok {
			if factory := r.relationFactories["refundStatusEntity"]; factory != nil {
				childEntity, err := factory(childRecord)
				if err != nil { return nil, err }
				entity.setRelationEntity("refundStatusEntity", childEntity)
			}
		}
	}
	return entity, nil
}

func (r *ReturnCreditRequest) Comment(comment string) *ReturnCreditRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *ReturnCreditRequest) Purpose(purpose string) *ExecutableReturnCreditRequest {
	r.purposeText = purpose
	return &ExecutableReturnCreditRequest{request: r}
}

func (r *ExecutableReturnCreditRequest) Comment(comment string) *ExecutableReturnCreditRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *ReturnCreditRequest) Limit(limit uint64) *ReturnCreditRequest {
	r.Query.Limit(limit)
	return r
}

func (r *ReturnCreditRequest) Offset(offset uint64) *ReturnCreditRequest {
	r.Query.Offset(offset)
	return r
}

func (r *ReturnCreditRequest) OptimizeForContinuousPageFetch() *ReturnCreditRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *ReturnCreditRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *ReturnCreditRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *ReturnCreditRequest) OptimizePaginationWithIDSet() *ReturnCreditRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *ReturnCreditRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *ReturnCreditRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *ReturnCreditRequest) TopNProbeParentThreshold(threshold uint64) *ReturnCreditRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeReturnCreditVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeReturnCreditVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *ReturnCreditRequest) WithDeletedRows() *ReturnCreditRequest {
	r.Query.Filter = removeReturnCreditVersionFilter(r.Query.Filter)
	return r
}

func (r *ReturnCreditRequest) DeletedRowsOnly() *ReturnCreditRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *ReturnCreditRequest) SelectId() *ReturnCreditRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithIdIs(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithIdIsNot(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithIdIn(values []uint64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithIdNotIn(values []uint64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithIdGreaterThan(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithIdGreaterThanOrEqualTo(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithIdLessThan(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithIdLessThanOrEqualTo(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithIdBetween(lower uint64, upper uint64) *ReturnCreditRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithIdIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithIdIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByIdAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByIdDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectSalesLine() *ReturnCreditRequest {
	r.Query.Project(teaqlSalesLineStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithSalesLineIs(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlSalesLineStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineIsNot(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlSalesLineStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineIn(values []uint64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlSalesLineStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineNotIn(values []uint64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlSalesLineStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineGreaterThan(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlSalesLineStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineGreaterThanOrEqualTo(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlSalesLineStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineLessThan(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlSalesLineStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineLessThanOrEqualTo(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlSalesLineStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineBetween(lower uint64, upper uint64) *ReturnCreditRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlSalesLineStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlSalesLineStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithSalesLineIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlSalesLineStorageKey))
	return r
}
func (r *ReturnCreditRequest) FacetBySalesLineAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *ReturnCreditRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlSalesLineStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetBySalesLineAs", Alias: &name, Relation: "salesLine"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *ReturnCreditRequest) OrderBySalesLineAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlSalesLineStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderBySalesLineDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlSalesLineStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectRefundStatus() *ReturnCreditRequest {
	r.Query.Project(teaqlRefundStatusStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithRefundStatusIs(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRefundStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusIsNot(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRefundStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusIn(values []uint64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRefundStatusStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusNotIn(values []uint64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRefundStatusStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusGreaterThan(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRefundStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusGreaterThanOrEqualTo(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRefundStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusLessThan(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRefundStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusLessThanOrEqualTo(value uint64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRefundStatusStorageKey, core.ValU64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusBetween(lower uint64, upper uint64) *ReturnCreditRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRefundStatusStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRefundStatusStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRefundStatusStorageKey))
	return r
}
func (r *ReturnCreditRequest) FacetByRefundStatusAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *ReturnCreditRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRefundStatusStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRefundStatusAs", Alias: &name, Relation: "refundStatus"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusIsRequested() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRefundStatusStorageKey, core.ValU64(1001)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusIsSettled() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRefundStatusStorageKey, core.ValU64(1002)))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusIsRejected() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRefundStatusStorageKey, core.ValU64(1003)))
	return r
}
func (r *ReturnCreditRequest) OrderByRefundStatusAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlRefundStatusStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByRefundStatusDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlRefundStatusStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectCreditNumber() *ReturnCreditRequest {
	r.Query.Project(teaqlCreditNumberStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithCreditNumberIs(value string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreditNumberStorageKey, core.ValText(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberIsNot(value string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreditNumberStorageKey, core.ValText(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberIn(values []string) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreditNumberStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberNotIn(values []string) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreditNumberStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberGreaterThan(value string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreditNumberStorageKey, core.ValText(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberGreaterThanOrEqualTo(value string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreditNumberStorageKey, core.ValText(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberLessThan(value string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreditNumberStorageKey, core.ValText(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberLessThanOrEqualTo(value string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreditNumberStorageKey, core.ValText(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberBetween(lower string, upper string) *ReturnCreditRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreditNumberStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreditNumberStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreditNumberStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberContaining(term string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprContain(teaqlCreditNumberStorageKey, term))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberNotContaining(term string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlCreditNumberStorageKey, term))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberStartingWith(term string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlCreditNumberStorageKey, term))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberNotStartingWith(term string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlCreditNumberStorageKey, term))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberEndingWith(term string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlCreditNumberStorageKey, term))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberNotEndingWith(term string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlCreditNumberStorageKey, term))
	return r
}
func (r *ReturnCreditRequest) WithCreditNumberSoundingLike(term string) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlCreditNumberStorageKey, core.ValText(term)))
	return r
}
func (r *ReturnCreditRequest) OrderByCreditNumberAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlCreditNumberStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByCreditNumberDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlCreditNumberStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectCreditDate() *ReturnCreditRequest {
	r.Query.Project(teaqlCreditDateStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithCreditDateIs(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreditDateStorageKey, core.ValDate(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateIsNot(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreditDateStorageKey, core.ValDate(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateIn(values []time.Time) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDate(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreditDateStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateNotIn(values []time.Time) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDate(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreditDateStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateGreaterThan(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreditDateStorageKey, core.ValDate(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateGreaterThanOrEqualTo(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreditDateStorageKey, core.ValDate(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateLessThan(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreditDateStorageKey, core.ValDate(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateLessThanOrEqualTo(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreditDateStorageKey, core.ValDate(value)))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateBetween(lower time.Time, upper time.Time) *ReturnCreditRequest {
	value := lower
	from := core.ValDate(value)
	value = upper
	to := core.ValDate(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreditDateStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreditDateStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithCreditDateIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreditDateStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByCreditDateAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlCreditDateStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByCreditDateDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlCreditDateStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectReturnedUnits() *ReturnCreditRequest {
	r.Query.Project(teaqlReturnedUnitsStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithReturnedUnitsIs(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlReturnedUnitsStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsIsNot(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlReturnedUnitsStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlReturnedUnitsStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsNotIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlReturnedUnitsStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsGreaterThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlReturnedUnitsStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsGreaterThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlReturnedUnitsStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsLessThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlReturnedUnitsStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsLessThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlReturnedUnitsStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsBetween(lower int64, upper int64) *ReturnCreditRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlReturnedUnitsStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlReturnedUnitsStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithReturnedUnitsIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlReturnedUnitsStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByReturnedUnitsAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlReturnedUnitsStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByReturnedUnitsDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlReturnedUnitsStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectRefundMinor() *ReturnCreditRequest {
	r.Query.Project(teaqlRefundMinorStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithRefundMinorIs(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRefundMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorIsNot(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRefundMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRefundMinorStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorNotIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRefundMinorStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorGreaterThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRefundMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorGreaterThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRefundMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorLessThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRefundMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorLessThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRefundMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorBetween(lower int64, upper int64) *ReturnCreditRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRefundMinorStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRefundMinorStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithRefundMinorIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRefundMinorStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByRefundMinorAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlRefundMinorStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByRefundMinorDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlRefundMinorStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectRecoveredCostMinor() *ReturnCreditRequest {
	r.Query.Project(teaqlRecoveredCostMinorStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithRecoveredCostMinorIs(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRecoveredCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorIsNot(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRecoveredCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRecoveredCostMinorStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorNotIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRecoveredCostMinorStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorGreaterThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRecoveredCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorGreaterThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRecoveredCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorLessThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRecoveredCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorLessThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRecoveredCostMinorStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorBetween(lower int64, upper int64) *ReturnCreditRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRecoveredCostMinorStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRecoveredCostMinorStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithRecoveredCostMinorIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRecoveredCostMinorStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByRecoveredCostMinorAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlRecoveredCostMinorStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByRecoveredCostMinorDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlRecoveredCostMinorStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectCreateTime() *ReturnCreditRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithCreateTimeIs(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeIsNot(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeIn(values []time.Time) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeNotIn(values []time.Time) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeGreaterThan(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeLessThan(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *ReturnCreditRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithCreateTimeIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByCreateTimeAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByCreateTimeDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectUpdateTime() *ReturnCreditRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithUpdateTimeIs(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeIsNot(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeIn(values []time.Time) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeNotIn(values []time.Time) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeGreaterThan(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeLessThan(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *ReturnCreditRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithUpdateTimeIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByUpdateTimeAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByUpdateTimeDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *ReturnCreditRequest) SelectVersion() *ReturnCreditRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *ReturnCreditRequest) WithVersionIs(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithVersionIsNot(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithVersionIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithVersionNotIn(values []int64) *ReturnCreditRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *ReturnCreditRequest) WithVersionGreaterThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithVersionGreaterThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithVersionLessThan(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithVersionLessThanOrEqualTo(value int64) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *ReturnCreditRequest) WithVersionBetween(lower int64, upper int64) *ReturnCreditRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *ReturnCreditRequest) WithVersionIsKnown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *ReturnCreditRequest) WithVersionIsUnknown() *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *ReturnCreditRequest) OrderByVersionAsc() *ReturnCreditRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *ReturnCreditRequest) OrderByVersionDesc() *ReturnCreditRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *ReturnCreditRequest) SelectSalesLineWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *ReturnCreditRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlSalesLineStorageKey)
	r.Query.RelationQuerySelection("salesLineEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesLineWith", Relation: "salesLineEntity"}
	r.relationFactories["salesLineEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}
func (r *ReturnCreditRequest) SelectRefundStatusWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *ReturnCreditRequest {
	runtime.EnsureRelationProjection(r.Query, teaqlRefundStatusStorageKey)
	r.Query.RelationQuerySelection("refundStatusEntity", core.QuerySelectionFor(child))
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectRefundStatusWith", Relation: "refundStatusEntity"}
	r.relationFactories["refundStatusEntity"] = func(record core.Record) (core.Entity, error) {
		if hydrator, ok := child.(interface { TeaqlHydrateQueryRecord(core.Record) (core.Entity, error) }); ok {
			return hydrator.TeaqlHydrateQueryRecord(record)
		}
		entity := child.NewRelationEntity()
		if err := entity.FromRecord(record); err != nil { return nil, err }
		return entity, nil
	}
	return r
}

func (r *ReturnCreditRequest) WithSalesLineMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlSalesLineStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *ReturnCreditRequest) WithoutSalesLineMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlSalesLineStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}
func (r *ReturnCreditRequest) WithRefundStatusMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRefundStatusStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *ReturnCreditRequest) WithoutRefundStatusMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *ReturnCreditRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRefundStatusStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}




func (e *ExecutableReturnCreditRequest) NewEntity(context *runtime.UserContext) (*ReturnCredit, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewReturnCredit(context)
}

func (e *ExecutableReturnCreditRequest) ExecuteForOne(context *runtime.UserContext) (*ReturnCredit, error) {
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

func (e *ExecutableReturnCreditRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*ReturnCredit], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*ReturnCredit, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableReturnCreditRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*ReturnCredit) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*ReturnCredit, error) {
		entity := newLoadedReturnCredit()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableReturnCreditRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableReturnCreditRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableReturnCreditRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *ReturnCreditRequest) Count() *ReturnCreditRequest {
	return r.CountAs("count")
}

func (r *ReturnCreditRequest) CountAs(alias string) *ReturnCreditRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}

func (r *ReturnCreditRequest) MinReturnedUnits() *ReturnCreditRequest {
	return r.MinReturnedUnitsAs("minOfReturnedUnits")
}

func (r *ReturnCreditRequest) MinReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.Min(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) MaxReturnedUnits() *ReturnCreditRequest {
	return r.MaxReturnedUnitsAs("maxOfReturnedUnits")
}

func (r *ReturnCreditRequest) MaxReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.Max(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) SumReturnedUnits() *ReturnCreditRequest {
	return r.SumReturnedUnitsAs("sumOfReturnedUnits")
}

func (r *ReturnCreditRequest) SumReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.Sum(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) AvgReturnedUnits() *ReturnCreditRequest {
	return r.AvgReturnedUnitsAs("avgOfReturnedUnits")
}

func (r *ReturnCreditRequest) AvgReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.Avg(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) StddevReturnedUnits() *ReturnCreditRequest {
	return r.StddevReturnedUnitsAs("standardDeviationOfReturnedUnits")
}

func (r *ReturnCreditRequest) StddevReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.Stddev(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) StddevPopReturnedUnits() *ReturnCreditRequest {
	return r.StddevPopReturnedUnitsAs("squareRootOfPopulationStandardDeviationOfReturnedUnits")
}

func (r *ReturnCreditRequest) StddevPopReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.StddevPop(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) VarSampReturnedUnits() *ReturnCreditRequest {
	return r.VarSampReturnedUnitsAs("sampleVarianceOfReturnedUnits")
}

func (r *ReturnCreditRequest) VarSampReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.VarSamp(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) VarPopReturnedUnits() *ReturnCreditRequest {
	return r.VarPopReturnedUnitsAs("samplePopulationVarianceOfReturnedUnits")
}

func (r *ReturnCreditRequest) VarPopReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.VarPop(teaqlReturnedUnitsStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) MinRefundMinor() *ReturnCreditRequest {
	return r.MinRefundMinorAs("minOfRefundMinor")
}

func (r *ReturnCreditRequest) MinRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Min(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) MaxRefundMinor() *ReturnCreditRequest {
	return r.MaxRefundMinorAs("maxOfRefundMinor")
}

func (r *ReturnCreditRequest) MaxRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Max(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) SumRefundMinor() *ReturnCreditRequest {
	return r.SumRefundMinorAs("sumOfRefundMinor")
}

func (r *ReturnCreditRequest) SumRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Sum(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) AvgRefundMinor() *ReturnCreditRequest {
	return r.AvgRefundMinorAs("avgOfRefundMinor")
}

func (r *ReturnCreditRequest) AvgRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Avg(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) StddevRefundMinor() *ReturnCreditRequest {
	return r.StddevRefundMinorAs("standardDeviationOfRefundMinor")
}

func (r *ReturnCreditRequest) StddevRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Stddev(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) StddevPopRefundMinor() *ReturnCreditRequest {
	return r.StddevPopRefundMinorAs("squareRootOfPopulationStandardDeviationOfRefundMinor")
}

func (r *ReturnCreditRequest) StddevPopRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.StddevPop(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) VarSampRefundMinor() *ReturnCreditRequest {
	return r.VarSampRefundMinorAs("sampleVarianceOfRefundMinor")
}

func (r *ReturnCreditRequest) VarSampRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.VarSamp(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) VarPopRefundMinor() *ReturnCreditRequest {
	return r.VarPopRefundMinorAs("samplePopulationVarianceOfRefundMinor")
}

func (r *ReturnCreditRequest) VarPopRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.VarPop(teaqlRefundMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) MinRecoveredCostMinor() *ReturnCreditRequest {
	return r.MinRecoveredCostMinorAs("minOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) MinRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Min(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) MaxRecoveredCostMinor() *ReturnCreditRequest {
	return r.MaxRecoveredCostMinorAs("maxOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) MaxRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Max(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) SumRecoveredCostMinor() *ReturnCreditRequest {
	return r.SumRecoveredCostMinorAs("sumOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) SumRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Sum(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) AvgRecoveredCostMinor() *ReturnCreditRequest {
	return r.AvgRecoveredCostMinorAs("avgOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) AvgRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Avg(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) StddevRecoveredCostMinor() *ReturnCreditRequest {
	return r.StddevRecoveredCostMinorAs("standardDeviationOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) StddevRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.Stddev(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) StddevPopRecoveredCostMinor() *ReturnCreditRequest {
	return r.StddevPopRecoveredCostMinorAs("squareRootOfPopulationStandardDeviationOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) StddevPopRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.StddevPop(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) VarSampRecoveredCostMinor() *ReturnCreditRequest {
	return r.VarSampRecoveredCostMinorAs("sampleVarianceOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) VarSampRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.VarSamp(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}
func (r *ReturnCreditRequest) VarPopRecoveredCostMinor() *ReturnCreditRequest {
	return r.VarPopRecoveredCostMinorAs("samplePopulationVarianceOfRecoveredCostMinor")
}

func (r *ReturnCreditRequest) VarPopRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.VarPop(teaqlRecoveredCostMinorStorageKey, alias)
	return r
}

func (r *ReturnCreditRequest) GroupById() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByIdAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupBySalesLine() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlSalesLineStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupBySalesLineAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlSalesLineStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlSalesLineStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByRefundStatus() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlRefundStatusStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByRefundStatusAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlRefundStatusStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRefundStatusStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByCreditNumber() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlCreditNumberStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByCreditNumberAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlCreditNumberStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreditNumberStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByCreditDate() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlCreditDateStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByCreditDateAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlCreditDateStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreditDateStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByReturnedUnits() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlReturnedUnitsStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByReturnedUnitsAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlReturnedUnitsStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlReturnedUnitsStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByRefundMinor() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlRefundMinorStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByRefundMinorAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlRefundMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRefundMinorStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByRecoveredCostMinor() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlRecoveredCostMinorStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByRecoveredCostMinorAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlRecoveredCostMinorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRecoveredCostMinorStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByCreateTime() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByCreateTimeAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByUpdateTime() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByUpdateTimeAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *ReturnCreditRequest) GroupByVersion() *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *ReturnCreditRequest) GroupByVersionAs(alias string) *ReturnCreditRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
