

package refund_status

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

type RefundStatusRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableRefundStatusRequest struct {
	request *RefundStatusRequest
}

func NewRefundStatusRequest() *RefundStatusRequest {
	r := &RefundStatusRequest{
		Query: core.NewSelectQuery("Refund Status"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewRefundStatusMinimalRequest() *RefundStatusRequest {
	r := NewRefundStatusRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *RefundStatusRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *RefundStatusRequest) FilterByJson(source []byte) (*RefundStatusRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *RefundStatusRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *RefundStatusRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *RefundStatusRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedRefundStatus().EntityDescriptor()
}

func (r *RefundStatusRequest) NewRelationEntity() core.Entity {
	return newLoadedRefundStatus()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *RefundStatusRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *RefundStatusRequest) teaqlHydrateQueryRecord(rec core.Record) (*RefundStatus, error) {
	entity := newLoadedRefundStatus()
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

func (r *RefundStatusRequest) Comment(comment string) *RefundStatusRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *RefundStatusRequest) Purpose(purpose string) *ExecutableRefundStatusRequest {
	r.purposeText = purpose
	return &ExecutableRefundStatusRequest{request: r}
}

func (r *ExecutableRefundStatusRequest) Comment(comment string) *ExecutableRefundStatusRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *RefundStatusRequest) Limit(limit uint64) *RefundStatusRequest {
	r.Query.Limit(limit)
	return r
}

func (r *RefundStatusRequest) Offset(offset uint64) *RefundStatusRequest {
	r.Query.Offset(offset)
	return r
}

func (r *RefundStatusRequest) OptimizeForContinuousPageFetch() *RefundStatusRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *RefundStatusRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *RefundStatusRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *RefundStatusRequest) OptimizePaginationWithIDSet() *RefundStatusRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *RefundStatusRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *RefundStatusRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *RefundStatusRequest) TopNProbeParentThreshold(threshold uint64) *RefundStatusRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeRefundStatusVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeRefundStatusVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *RefundStatusRequest) WithDeletedRows() *RefundStatusRequest {
	r.Query.Filter = removeRefundStatusVersionFilter(r.Query.Filter)
	return r
}

func (r *RefundStatusRequest) DeletedRowsOnly() *RefundStatusRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *RefundStatusRequest) SelectRetailGroup() *RefundStatusRequest {
	r.Query.Project(teaqlRetailGroupStorageKey)
	return r
}

func (r *RefundStatusRequest) WithRetailGroupIs(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupIsNot(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupIn(values []uint64) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupNotIn(values []uint64) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlRetailGroupStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupGreaterThan(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupGreaterThanOrEqualTo(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupLessThan(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupLessThanOrEqualTo(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlRetailGroupStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupBetween(lower uint64, upper uint64) *RefundStatusRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlRetailGroupStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *RefundStatusRequest) WithRetailGroupIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *RefundStatusRequest) FacetByRetailGroupAs(
	name string,
	nestedReq interface{ GetQuery() *core.SelectQuery },
	includeAllFacets ...bool,
) *RefundStatusRequest {
	includeAll := true
	if len(includeAllFacets) > 0 { includeAll = includeAllFacets[0] }
	facet := core.NewFacetRequest(name, teaqlRetailGroupStorageKey, core.QuerySelectionFor(nestedReq), includeAll)
	facet.Operation = &core.QueryOperation{Kind: "facet", Method: "FacetByRetailGroupAs", Alias: &name, Relation: "retailGroup"}
	r.queryOptions.Facets = append(r.queryOptions.Facets, facet)
	return r
}
func (r *RefundStatusRequest) OrderByRetailGroupAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlRetailGroupStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByRetailGroupDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlRetailGroupStorageKey)
	return r
}
func (r *RefundStatusRequest) SelectId() *RefundStatusRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *RefundStatusRequest) WithIdIs(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithIdIsNot(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithIdIn(values []uint64) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithIdNotIn(values []uint64) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithIdGreaterThan(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithIdGreaterThanOrEqualTo(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithIdLessThan(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithIdLessThanOrEqualTo(value uint64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RefundStatusRequest) WithIdBetween(lower uint64, upper uint64) *RefundStatusRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithIdIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *RefundStatusRequest) WithIdIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *RefundStatusRequest) OrderByIdAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByIdDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *RefundStatusRequest) SelectName() *RefundStatusRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *RefundStatusRequest) WithNameIs(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithNameIsNot(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithNameIn(values []string) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithNameNotIn(values []string) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithNameGreaterThan(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithNameGreaterThanOrEqualTo(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithNameLessThan(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithNameLessThanOrEqualTo(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithNameBetween(lower string, upper string) *RefundStatusRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithNameIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *RefundStatusRequest) WithNameIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *RefundStatusRequest) WithNameContaining(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithNameNotContaining(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithNameStartingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithNameNotStartingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithNameEndingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithNameNotEndingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithNameSoundingLike(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *RefundStatusRequest) OrderByNameAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByNameDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *RefundStatusRequest) SelectCode() *RefundStatusRequest {
	r.Query.Project(teaqlCodeStorageKey)
	return r
}

func (r *RefundStatusRequest) WithCodeIs(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithCodeIsNot(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithCodeIn(values []string) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCodeStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithCodeNotIn(values []string) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCodeStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithCodeGreaterThan(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithCodeGreaterThanOrEqualTo(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithCodeLessThan(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithCodeLessThanOrEqualTo(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCodeStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithCodeBetween(lower string, upper string) *RefundStatusRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCodeStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithCodeIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCodeStorageKey))
	return r
}
func (r *RefundStatusRequest) WithCodeIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCodeStorageKey))
	return r
}
func (r *RefundStatusRequest) WithCodeContaining(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprContain(teaqlCodeStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithCodeNotContaining(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlCodeStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithCodeStartingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlCodeStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithCodeNotStartingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlCodeStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithCodeEndingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlCodeStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithCodeNotEndingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlCodeStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithCodeSoundingLike(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlCodeStorageKey, core.ValText(term)))
	return r
}
func (r *RefundStatusRequest) OrderByCodeAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlCodeStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByCodeDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlCodeStorageKey)
	return r
}
func (r *RefundStatusRequest) SelectColor() *RefundStatusRequest {
	r.Query.Project(teaqlColorStorageKey)
	return r
}

func (r *RefundStatusRequest) WithColorIs(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithColorIsNot(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithColorIn(values []string) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlColorStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithColorNotIn(values []string) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlColorStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithColorGreaterThan(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithColorGreaterThanOrEqualTo(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithColorLessThan(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithColorLessThanOrEqualTo(value string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlColorStorageKey, core.ValText(value)))
	return r
}
func (r *RefundStatusRequest) WithColorBetween(lower string, upper string) *RefundStatusRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlColorStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithColorIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlColorStorageKey))
	return r
}
func (r *RefundStatusRequest) WithColorIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlColorStorageKey))
	return r
}
func (r *RefundStatusRequest) WithColorContaining(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprContain(teaqlColorStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithColorNotContaining(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlColorStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithColorStartingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlColorStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithColorNotStartingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlColorStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithColorEndingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlColorStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithColorNotEndingWith(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlColorStorageKey, term))
	return r
}
func (r *RefundStatusRequest) WithColorSoundingLike(term string) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlColorStorageKey, core.ValText(term)))
	return r
}
func (r *RefundStatusRequest) OrderByColorAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlColorStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByColorDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlColorStorageKey)
	return r
}
func (r *RefundStatusRequest) SelectDisplayOrder() *RefundStatusRequest {
	r.Query.Project(teaqlDisplayOrderStorageKey)
	return r
}

func (r *RefundStatusRequest) WithDisplayOrderIs(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderIsNot(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderIn(values []decimal.Decimal) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlDisplayOrderStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderNotIn(values []decimal.Decimal) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlDisplayOrderStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderGreaterThan(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderGreaterThanOrEqualTo(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderLessThan(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderLessThanOrEqualTo(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlDisplayOrderStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderBetween(lower decimal.Decimal, upper decimal.Decimal) *RefundStatusRequest {
	value := lower
	from := core.ValDecimal(value)
	value = upper
	to := core.ValDecimal(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlDisplayOrderStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *RefundStatusRequest) WithDisplayOrderIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *RefundStatusRequest) OrderByDisplayOrderAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlDisplayOrderStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByDisplayOrderDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlDisplayOrderStorageKey)
	return r
}
func (r *RefundStatusRequest) SelectProgress() *RefundStatusRequest {
	r.Query.Project(teaqlProgressStorageKey)
	return r
}

func (r *RefundStatusRequest) WithProgressIs(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithProgressIsNot(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithProgressIn(values []decimal.Decimal) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlProgressStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithProgressNotIn(values []decimal.Decimal) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValDecimal(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlProgressStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithProgressGreaterThan(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithProgressGreaterThanOrEqualTo(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithProgressLessThan(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithProgressLessThanOrEqualTo(value decimal.Decimal) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlProgressStorageKey, core.ValDecimal(value)))
	return r
}
func (r *RefundStatusRequest) WithProgressBetween(lower decimal.Decimal, upper decimal.Decimal) *RefundStatusRequest {
	value := lower
	from := core.ValDecimal(value)
	value = upper
	to := core.ValDecimal(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlProgressStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithProgressIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlProgressStorageKey))
	return r
}
func (r *RefundStatusRequest) WithProgressIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlProgressStorageKey))
	return r
}
func (r *RefundStatusRequest) OrderByProgressAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlProgressStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByProgressDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlProgressStorageKey)
	return r
}
func (r *RefundStatusRequest) SelectVersion() *RefundStatusRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *RefundStatusRequest) WithVersionIs(value int64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RefundStatusRequest) WithVersionIsNot(value int64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RefundStatusRequest) WithVersionIn(values []int64) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithVersionNotIn(values []int64) *RefundStatusRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *RefundStatusRequest) WithVersionGreaterThan(value int64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RefundStatusRequest) WithVersionGreaterThanOrEqualTo(value int64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RefundStatusRequest) WithVersionLessThan(value int64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RefundStatusRequest) WithVersionLessThanOrEqualTo(value int64) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RefundStatusRequest) WithVersionBetween(lower int64, upper int64) *RefundStatusRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *RefundStatusRequest) WithVersionIsKnown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *RefundStatusRequest) WithVersionIsUnknown() *RefundStatusRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *RefundStatusRequest) OrderByVersionAsc() *RefundStatusRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *RefundStatusRequest) OrderByVersionDesc() *RefundStatusRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}

func (r *RefundStatusRequest) SelectRetailGroupWith(child interface {
	GetQuery() *core.SelectQuery
	NewRelationEntity() core.Entity
}) *RefundStatusRequest {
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

func (r *RefundStatusRequest) WithRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *RefundStatusRequest) WithoutRetailGroupMatching(child interface {
	GetQuery() *core.SelectQuery
	GetEntityDescriptor() *core.EntityDescriptor
}) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery(teaqlRetailGroupStorageKey, child.GetEntityDescriptor(), child.GetQuery(), "id"))
	return r
}

func (r *RefundStatusRequest) CountReturnCredits() *RefundStatusRequest {
	return r.CountReturnCreditsAs("countReturnCredits")

}
func (r *RefundStatusRequest) CountReturnCreditsAs(alias string) *RefundStatusRequest {
	r.CountReturnCreditsWith(alias, return_credit.NewReturnCreditRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	return r
}
func (r *RefundStatusRequest) CountReturnCreditsWith(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountReturnCreditsWith", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RefundStatusRequest) MinCreditDateOfReturnCredits() *RefundStatusRequest {
	return r.MinCreditDateOfReturnCreditsAs("minCreditDateOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MinCreditDateOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("credit_date", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreditDateOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MaxCreditDateOfReturnCredits() *RefundStatusRequest {
	return r.MaxCreditDateOfReturnCreditsAs("maxCreditDateOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MaxCreditDateOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("credit_date", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreditDateOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SumReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.SumReturnedUnitsOfReturnCreditsAs("sumReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SumReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MinReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.MinReturnedUnitsOfReturnCreditsAs("minReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MinReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MaxReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.MaxReturnedUnitsOfReturnCreditsAs("maxReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MaxReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) AvgReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.AvgReturnedUnitsOfReturnCreditsAs("avgReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) AvgReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) StandardDeviationReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.StandardDeviationReturnedUnitsOfReturnCreditsAs("standardDeviationReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) StandardDeviationReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCreditsAs("squareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SampleVarianceReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.SampleVarianceReturnedUnitsOfReturnCreditsAs("sampleVarianceReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SampleVarianceReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SamplePopulationVarianceReturnedUnitsOfReturnCredits() *RefundStatusRequest {
	return r.SamplePopulationVarianceReturnedUnitsOfReturnCreditsAs("samplePopulationVarianceReturnedUnitsOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SamplePopulationVarianceReturnedUnitsOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("returned_units", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceReturnedUnitsOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SumRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.SumRefundMinorOfReturnCreditsAs("sumRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SumRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MinRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.MinRefundMinorOfReturnCreditsAs("minRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MinRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MaxRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.MaxRefundMinorOfReturnCreditsAs("maxRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MaxRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) AvgRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.AvgRefundMinorOfReturnCreditsAs("avgRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) AvgRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) StandardDeviationRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.StandardDeviationRefundMinorOfReturnCreditsAs("standardDeviationRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) StandardDeviationRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCreditsAs("squareRootOfPopulationStandardDeviationRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SampleVarianceRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.SampleVarianceRefundMinorOfReturnCreditsAs("sampleVarianceRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SampleVarianceRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SamplePopulationVarianceRefundMinorOfReturnCredits() *RefundStatusRequest {
	return r.SamplePopulationVarianceRefundMinorOfReturnCreditsAs("samplePopulationVarianceRefundMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SamplePopulationVarianceRefundMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("refund_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceRefundMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SumRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.SumRecoveredCostMinorOfReturnCreditsAs("sumRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SumRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MinRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.MinRecoveredCostMinorOfReturnCreditsAs("minRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MinRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MaxRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.MaxRecoveredCostMinorOfReturnCreditsAs("maxRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MaxRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) AvgRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.AvgRecoveredCostMinorOfReturnCreditsAs("avgRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) AvgRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) StandardDeviationRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.StandardDeviationRecoveredCostMinorOfReturnCreditsAs("standardDeviationRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) StandardDeviationRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCreditsAs("squareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SampleVarianceRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.SampleVarianceRecoveredCostMinorOfReturnCreditsAs("sampleVarianceRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SampleVarianceRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) SamplePopulationVarianceRecoveredCostMinorOfReturnCredits() *RefundStatusRequest {
	return r.SamplePopulationVarianceRecoveredCostMinorOfReturnCreditsAs("samplePopulationVarianceRecoveredCostMinorOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) SamplePopulationVarianceRecoveredCostMinorOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("recovered_cost_minor", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceRecoveredCostMinorOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MinCreateTimeOfReturnCredits() *RefundStatusRequest {
	return r.MinCreateTimeOfReturnCreditsAs("minCreateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MinCreateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MaxCreateTimeOfReturnCredits() *RefundStatusRequest {
	return r.MaxCreateTimeOfReturnCreditsAs("maxCreateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MaxCreateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MinUpdateTimeOfReturnCredits() *RefundStatusRequest {
	return r.MinUpdateTimeOfReturnCreditsAs("minUpdateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MinUpdateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) MaxUpdateTimeOfReturnCredits() *RefundStatusRequest {
	return r.MaxUpdateTimeOfReturnCreditsAs("maxUpdateTimeOfReturnCredits", return_credit.NewReturnCreditRequest())
}
func (r *RefundStatusRequest) MaxUpdateTimeOfReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("returnCreditList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfReturnCreditsAs", Alias: &alias, Relation: "returnCreditList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RefundStatusRequest) StatsFromReturnCredits(child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	return r.StatsFromReturnCreditsAs("refinements", child)
}

func (r *RefundStatusRequest) StatsFromReturnCreditsAs(alias string, child *return_credit.ReturnCreditRequest, singleResult ...bool) *RefundStatusRequest {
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

func (r *RefundStatusRequest) SelectReturnCreditList() *RefundStatusRequest {
	return r.SelectReturnCreditListWith(return_credit.NewReturnCreditRequest())
}

func (r *RefundStatusRequest) SelectReturnCreditListWith(child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	r.Query.RelationQuerySelection("returnCreditList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectReturnCreditListWith", Relation: "returnCreditList"}
	r.relationFactories["returnCreditList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *RefundStatusRequest) HaveReturnCredits() *RefundStatusRequest {
	return r.WithReturnCreditListMatching(return_credit.NewReturnCreditRequest())
}

func (r *RefundStatusRequest) HaveNoReturnCredits() *RefundStatusRequest {
	return r.WithoutReturnCreditListMatching(return_credit.NewReturnCreditRequest())
}

func (r *RefundStatusRequest) WithReturnCreditListMatching(child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "refund_status_id"))
	return r
}

func (r *RefundStatusRequest) WithoutReturnCreditListMatching(child *return_credit.ReturnCreditRequest) *RefundStatusRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "refund_status_id"))
	return r
}

func (e *ExecutableRefundStatusRequest) NewEntity(context *runtime.UserContext) (*RefundStatus, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewRefundStatus(context)
}

func (e *ExecutableRefundStatusRequest) ExecuteForOne(context *runtime.UserContext) (*RefundStatus, error) {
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

func (e *ExecutableRefundStatusRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*RefundStatus], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*RefundStatus, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableRefundStatusRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*RefundStatus) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*RefundStatus, error) {
		entity := newLoadedRefundStatus()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableRefundStatusRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableRefundStatusRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableRefundStatusRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *RefundStatusRequest) Count() *RefundStatusRequest {
	return r.CountAs("count")
}

func (r *RefundStatusRequest) CountAs(alias string) *RefundStatusRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}

func (r *RefundStatusRequest) MinDisplayOrder() *RefundStatusRequest {
	return r.MinDisplayOrderAs("minOfDisplayOrder")
}

func (r *RefundStatusRequest) MinDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.Min(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) MaxDisplayOrder() *RefundStatusRequest {
	return r.MaxDisplayOrderAs("maxOfDisplayOrder")
}

func (r *RefundStatusRequest) MaxDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.Max(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) SumDisplayOrder() *RefundStatusRequest {
	return r.SumDisplayOrderAs("sumOfDisplayOrder")
}

func (r *RefundStatusRequest) SumDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.Sum(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) AvgDisplayOrder() *RefundStatusRequest {
	return r.AvgDisplayOrderAs("avgOfDisplayOrder")
}

func (r *RefundStatusRequest) AvgDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.Avg(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) StddevDisplayOrder() *RefundStatusRequest {
	return r.StddevDisplayOrderAs("standardDeviationOfDisplayOrder")
}

func (r *RefundStatusRequest) StddevDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.Stddev(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) StddevPopDisplayOrder() *RefundStatusRequest {
	return r.StddevPopDisplayOrderAs("squareRootOfPopulationStandardDeviationOfDisplayOrder")
}

func (r *RefundStatusRequest) StddevPopDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.StddevPop(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) VarSampDisplayOrder() *RefundStatusRequest {
	return r.VarSampDisplayOrderAs("sampleVarianceOfDisplayOrder")
}

func (r *RefundStatusRequest) VarSampDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.VarSamp(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) VarPopDisplayOrder() *RefundStatusRequest {
	return r.VarPopDisplayOrderAs("samplePopulationVarianceOfDisplayOrder")
}

func (r *RefundStatusRequest) VarPopDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.VarPop(teaqlDisplayOrderStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) MinProgress() *RefundStatusRequest {
	return r.MinProgressAs("minOfProgress")
}

func (r *RefundStatusRequest) MinProgressAs(alias string) *RefundStatusRequest {
	r.Query.Min(teaqlProgressStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) MaxProgress() *RefundStatusRequest {
	return r.MaxProgressAs("maxOfProgress")
}

func (r *RefundStatusRequest) MaxProgressAs(alias string) *RefundStatusRequest {
	r.Query.Max(teaqlProgressStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) SumProgress() *RefundStatusRequest {
	return r.SumProgressAs("sumOfProgress")
}

func (r *RefundStatusRequest) SumProgressAs(alias string) *RefundStatusRequest {
	r.Query.Sum(teaqlProgressStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) AvgProgress() *RefundStatusRequest {
	return r.AvgProgressAs("avgOfProgress")
}

func (r *RefundStatusRequest) AvgProgressAs(alias string) *RefundStatusRequest {
	r.Query.Avg(teaqlProgressStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) StddevProgress() *RefundStatusRequest {
	return r.StddevProgressAs("standardDeviationOfProgress")
}

func (r *RefundStatusRequest) StddevProgressAs(alias string) *RefundStatusRequest {
	r.Query.Stddev(teaqlProgressStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) StddevPopProgress() *RefundStatusRequest {
	return r.StddevPopProgressAs("squareRootOfPopulationStandardDeviationOfProgress")
}

func (r *RefundStatusRequest) StddevPopProgressAs(alias string) *RefundStatusRequest {
	r.Query.StddevPop(teaqlProgressStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) VarSampProgress() *RefundStatusRequest {
	return r.VarSampProgressAs("sampleVarianceOfProgress")
}

func (r *RefundStatusRequest) VarSampProgressAs(alias string) *RefundStatusRequest {
	r.Query.VarSamp(teaqlProgressStorageKey, alias)
	return r
}
func (r *RefundStatusRequest) VarPopProgress() *RefundStatusRequest {
	return r.VarPopProgressAs("samplePopulationVarianceOfProgress")
}

func (r *RefundStatusRequest) VarPopProgressAs(alias string) *RefundStatusRequest {
	r.Query.VarPop(teaqlProgressStorageKey, alias)
	return r
}

func (r *RefundStatusRequest) GroupByRetailGroup() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByRetailGroupAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlRetailGroupStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlRetailGroupStorageKey))
	return r
}
func (r *RefundStatusRequest) GroupById() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByIdAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *RefundStatusRequest) GroupByName() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByNameAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *RefundStatusRequest) GroupByCode() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlCodeStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByCodeAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlCodeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCodeStorageKey))
	return r
}
func (r *RefundStatusRequest) GroupByColor() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlColorStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByColorAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlColorStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlColorStorageKey))
	return r
}
func (r *RefundStatusRequest) GroupByDisplayOrder() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlDisplayOrderStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByDisplayOrderAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlDisplayOrderStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlDisplayOrderStorageKey))
	return r
}
func (r *RefundStatusRequest) GroupByProgress() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlProgressStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByProgressAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlProgressStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlProgressStorageKey))
	return r
}
func (r *RefundStatusRequest) GroupByVersion() *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *RefundStatusRequest) GroupByVersionAs(alias string) *RefundStatusRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
