

package retail_group

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedsearch"
	"retail-insight-service-core-workspace/lib/sales_region"
	"retail-insight-service-core-workspace/lib/member_account"
	"retail-insight-service-core-workspace/lib/product_category"
	"retail-insight-service-core-workspace/lib/sales_channel"
	"retail-insight-service-core-workspace/lib/order_status"
	"retail-insight-service-core-workspace/lib/refund_status"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
)

type RetailGroupRequest struct {
	Query       *core.SelectQuery
	queryOptions *core.QueryOptions
	purposeText string
	commentText string
	relationFactories map[string]func(core.Record) (core.Entity, error)
	dynamicSearchWarnings []core.DynamicSearchWarning
	statsErr error
}

type ExecutableRetailGroupRequest struct {
	request *RetailGroupRequest
}

func NewRetailGroupRequest() *RetailGroupRequest {
	r := &RetailGroupRequest{
		Query: core.NewSelectQuery("Retail Group"),
		queryOptions: core.NewQueryOptions(),
		relationFactories: make(map[string]func(core.Record) (core.Entity, error)),
	}
	r.Query.AndFilter(core.ExprGte("version", core.ValI64(1)))
	return r
}

func NewRetailGroupMinimalRequest() *RetailGroupRequest {
	r := NewRetailGroupRequest()
	r.Query.Projects("id", "version")
	return r
}

func (r *RetailGroupRequest) GetQuery() *core.SelectQuery {
	return r.Query
}

// FilterByJson validates all clauses before changing this request.
func (r *RetailGroupRequest) FilterByJson(source []byte) (*RetailGroupRequest, error) {
	query, warnings, err := generatedsearch.Apply(r.Query, source, nil)
	if err != nil { return nil, err }
	r.Query = query
	r.dynamicSearchWarnings = append(r.dynamicSearchWarnings, warnings...)
	return r, nil
}

func (r *RetailGroupRequest) DynamicSearchWarnings() []core.DynamicSearchWarning {
	return append([]core.DynamicSearchWarning(nil), r.dynamicSearchWarnings...)
}

func (r *RetailGroupRequest) GetQuerySelection() *core.QuerySelection {
	selection := core.NewQuerySelection(r.Query)
	selection.QueryOptions = r.queryOptions
	return selection
}

func (r *RetailGroupRequest) GetEntityDescriptor() *core.EntityDescriptor {
	return newLoadedRetailGroup().EntityDescriptor()
}

func (r *RetailGroupRequest) NewRelationEntity() core.Entity {
	return newLoadedRetailGroup()
}

// Generated query infrastructure. Preserve this request's selected nested
// factories without importing parent packages or using a global registry.
func (r *RetailGroupRequest) TeaqlHydrateQueryRecord(rec core.Record) (core.Entity, error) {
	return r.teaqlHydrateQueryRecord(rec)
}

func (r *RetailGroupRequest) teaqlHydrateQueryRecord(rec core.Record) (*RetailGroup, error) {
	entity := newLoadedRetailGroup()
	if err := entity.FromRecord(rec); err != nil { return nil, err }
	if relationValue, selected := rec["salesRegionList"]; selected {
		entity.markRelationLoaded("salesRegionList")
		factory := r.relationFactories["salesRegionList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation salesRegionList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation salesRegionList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*sales_region.SalesRegion)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation salesRegionList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.SalesRegionList().Add(childEntity)
			}}
	if relationValue, selected := rec["memberAccountList"]; selected {
		entity.markRelationLoaded("memberAccountList")
		factory := r.relationFactories["memberAccountList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation memberAccountList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation memberAccountList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*member_account.MemberAccount)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation memberAccountList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.MemberAccountList().Add(childEntity)
			}}
	if relationValue, selected := rec["productCategoryList"]; selected {
		entity.markRelationLoaded("productCategoryList")
		factory := r.relationFactories["productCategoryList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation productCategoryList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation productCategoryList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*product_category.ProductCategory)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation productCategoryList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.ProductCategoryList().Add(childEntity)
			}}
	if relationValue, selected := rec["salesChannelList"]; selected {
		entity.markRelationLoaded("salesChannelList")
		factory := r.relationFactories["salesChannelList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation salesChannelList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation salesChannelList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*sales_channel.SalesChannel)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation salesChannelList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.SalesChannelList().Add(childEntity)
			}}
	if relationValue, selected := rec["orderStatusList"]; selected {
		entity.markRelationLoaded("orderStatusList")
		factory := r.relationFactories["orderStatusList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation orderStatusList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation orderStatusList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*order_status.OrderStatus)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation orderStatusList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.OrderStatusList().Add(childEntity)
			}}
	if relationValue, selected := rec["refundStatusList"]; selected {
		entity.markRelationLoaded("refundStatusList")
		factory := r.relationFactories["refundStatusList"]
		if factory == nil { return nil, fmt.Errorf("missing generated query hydrator for relation refundStatusList") }
		childRecords, ok := relationValue.V.([]core.Record)
			if !ok { return nil, fmt.Errorf("relation refundStatusList has unexpected runtime type %T", relationValue.V) }
			for _, childRecord := range childRecords {
				child, err := factory(childRecord)
				if err != nil { return nil, err }
				childEntity, ok := child.(*refund_status.RefundStatus)
				if !ok { return nil, fmt.Errorf("unexpected generated query child type for relation refundStatusList") }
				childEntity.AttachEntityRoot(entity.EntityRoot())
				entity.RefundStatusList().Add(childEntity)
			}}
	return entity, nil
}

func (r *RetailGroupRequest) Comment(comment string) *RetailGroupRequest {
	r.commentText = comment
	r.Query.Comment(comment)
	return r
}

func (r *RetailGroupRequest) Purpose(purpose string) *ExecutableRetailGroupRequest {
	r.purposeText = purpose
	return &ExecutableRetailGroupRequest{request: r}
}

func (r *ExecutableRetailGroupRequest) Comment(comment string) *ExecutableRetailGroupRequest {
	r.request.commentText = comment
	r.request.Query.Comment(comment)
	return r
}

func (r *RetailGroupRequest) Limit(limit uint64) *RetailGroupRequest {
	r.Query.Limit(limit)
	return r
}

func (r *RetailGroupRequest) Offset(offset uint64) *RetailGroupRequest {
	r.Query.Offset(offset)
	return r
}

func (r *RetailGroupRequest) OptimizeForContinuousPageFetch() *RetailGroupRequest {
	r.Query.OptimizeForContinuousPageFetch()
	return r
}

func (r *RetailGroupRequest) OptimizeForContinuousPageFetchWith(namespace string, ttlSeconds uint64) *RetailGroupRequest {
	r.Query.OptimizeForContinuousPageFetchWith(namespace, ttlSeconds)
	return r
}

func (r *RetailGroupRequest) OptimizePaginationWithIDSet() *RetailGroupRequest {
	r.Query.OptimizePaginationWithIDSet()
	return r
}

func (r *RetailGroupRequest) OptimizePaginationWithIDSetConfig(namespace string, ttlSeconds, maxIDs uint64) *RetailGroupRequest {
	r.Query.OptimizePaginationWithIDSetConfig(namespace, ttlSeconds, maxIDs)
	return r
}

func (r *RetailGroupRequest) TopNProbeParentThreshold(threshold uint64) *RetailGroupRequest {
	r.Query.TopNProbeParentThreshold(threshold)
	return r
}

func removeRetailGroupVersionFilter(expr *core.Expr) *core.Expr {
	if expr == nil { return nil }
	if expr.Type == core.ExprTypeBinary && expr.Left != nil &&
		expr.Left.Type == core.ExprTypeColumn && expr.Left.Column == "version" {
		return nil
	}
	if expr.Type != core.ExprTypeAnd { return expr }
	parts := make([]*core.Expr, 0, len(expr.Parts))
	for _, part := range expr.Parts {
		if kept := removeRetailGroupVersionFilter(part); kept != nil {
			parts = append(parts, kept)
		}
	}
	if len(parts) == 0 { return nil }
	if len(parts) == 1 { return parts[0] }
	return core.ExprAndNode(parts...)
}

func (r *RetailGroupRequest) WithDeletedRows() *RetailGroupRequest {
	r.Query.Filter = removeRetailGroupVersionFilter(r.Query.Filter)
	return r
}

func (r *RetailGroupRequest) DeletedRowsOnly() *RetailGroupRequest {
	r.WithDeletedRows()
	r.Query.AndFilter(core.ExprLte("version", core.ValI64(-1)))
	return r
}

func (r *RetailGroupRequest) SelectId() *RetailGroupRequest {
	r.Query.Project(teaqlIdStorageKey)
	return r
}

func (r *RetailGroupRequest) WithIdIs(value uint64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprEq(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailGroupRequest) WithIdIsNot(value uint64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNe(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailGroupRequest) WithIdIn(values []uint64) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlIdStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithIdNotIn(values []uint64) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValU64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlIdStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithIdGreaterThan(value uint64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailGroupRequest) WithIdGreaterThanOrEqualTo(value uint64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailGroupRequest) WithIdLessThan(value uint64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLt(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailGroupRequest) WithIdLessThanOrEqualTo(value uint64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLte(teaqlIdStorageKey, core.ValU64(value)))
	return r
}
func (r *RetailGroupRequest) WithIdBetween(lower uint64, upper uint64) *RetailGroupRequest {
	value := lower
	from := core.ValU64(value)
	value = upper
	to := core.ValU64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlIdStorageKey, from, to))
	return r
}
func (r *RetailGroupRequest) WithIdIsKnown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlIdStorageKey))
	return r
}
func (r *RetailGroupRequest) WithIdIsUnknown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlIdStorageKey))
	return r
}
func (r *RetailGroupRequest) OrderByIdAsc() *RetailGroupRequest {
	r.Query.OrderAsc(teaqlIdStorageKey)
	return r
}
func (r *RetailGroupRequest) OrderByIdDesc() *RetailGroupRequest {
	r.Query.OrderDesc(teaqlIdStorageKey)
	return r
}
func (r *RetailGroupRequest) SelectName() *RetailGroupRequest {
	r.Query.Project(teaqlNameStorageKey)
	return r
}

func (r *RetailGroupRequest) WithNameIs(value string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprEq(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailGroupRequest) WithNameIsNot(value string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNe(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailGroupRequest) WithNameIn(values []string) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlNameStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithNameNotIn(values []string) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValText(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlNameStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithNameGreaterThan(value string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailGroupRequest) WithNameGreaterThanOrEqualTo(value string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailGroupRequest) WithNameLessThan(value string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLt(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailGroupRequest) WithNameLessThanOrEqualTo(value string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLte(teaqlNameStorageKey, core.ValText(value)))
	return r
}
func (r *RetailGroupRequest) WithNameBetween(lower string, upper string) *RetailGroupRequest {
	value := lower
	from := core.ValText(value)
	value = upper
	to := core.ValText(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlNameStorageKey, from, to))
	return r
}
func (r *RetailGroupRequest) WithNameIsKnown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlNameStorageKey))
	return r
}
func (r *RetailGroupRequest) WithNameIsUnknown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlNameStorageKey))
	return r
}
func (r *RetailGroupRequest) WithNameContaining(term string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprContain(teaqlNameStorageKey, term))
	return r
}
func (r *RetailGroupRequest) WithNameNotContaining(term string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotContain(teaqlNameStorageKey, term))
	return r
}
func (r *RetailGroupRequest) WithNameStartingWith(term string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailGroupRequest) WithNameNotStartingWith(term string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotBeginWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailGroupRequest) WithNameEndingWith(term string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailGroupRequest) WithNameNotEndingWith(term string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotEndWith(teaqlNameStorageKey, term))
	return r
}
func (r *RetailGroupRequest) WithNameSoundingLike(term string) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprSoundLike(teaqlNameStorageKey, core.ValText(term)))
	return r
}
func (r *RetailGroupRequest) OrderByNameAsc() *RetailGroupRequest {
	r.Query.OrderAsc(teaqlNameStorageKey)
	return r
}
func (r *RetailGroupRequest) OrderByNameDesc() *RetailGroupRequest {
	r.Query.OrderDesc(teaqlNameStorageKey)
	return r
}
func (r *RetailGroupRequest) SelectCreateTime() *RetailGroupRequest {
	r.Query.Project(teaqlCreateTimeStorageKey)
	return r
}

func (r *RetailGroupRequest) WithCreateTimeIs(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprEq(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeIsNot(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNe(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeIn(values []time.Time) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeNotIn(values []time.Time) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlCreateTimeStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeGreaterThan(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeGreaterThanOrEqualTo(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeLessThan(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLt(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeLessThanOrEqualTo(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLte(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeBetween(lower time.Time, upper time.Time) *RetailGroupRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlCreateTimeStorageKey, from, to))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeIsKnown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *RetailGroupRequest) WithCreateTimeIsUnknown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *RetailGroupRequest) OrderByCreateTimeAsc() *RetailGroupRequest {
	r.Query.OrderAsc(teaqlCreateTimeStorageKey)
	return r
}
func (r *RetailGroupRequest) OrderByCreateTimeDesc() *RetailGroupRequest {
	r.Query.OrderDesc(teaqlCreateTimeStorageKey)
	return r
}
func (r *RetailGroupRequest) SelectUpdateTime() *RetailGroupRequest {
	r.Query.Project(teaqlUpdateTimeStorageKey)
	return r
}

func (r *RetailGroupRequest) WithUpdateTimeIs(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprEq(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeIsNot(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNe(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeIn(values []time.Time) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeNotIn(values []time.Time) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValTimestamp(value.UnixMilli()))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlUpdateTimeStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeGreaterThan(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeGreaterThanOrEqualTo(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeLessThan(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLt(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeLessThanOrEqualTo(value time.Time) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLte(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli())))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeBetween(lower time.Time, upper time.Time) *RetailGroupRequest {
	value := lower
	from := core.ValTimestamp(value.UnixMilli())
	value = upper
	to := core.ValTimestamp(value.UnixMilli())
	r.Query.AndFilter(core.ExprBetweenNode(teaqlUpdateTimeStorageKey, from, to))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeIsKnown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *RetailGroupRequest) WithUpdateTimeIsUnknown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *RetailGroupRequest) OrderByUpdateTimeAsc() *RetailGroupRequest {
	r.Query.OrderAsc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *RetailGroupRequest) OrderByUpdateTimeDesc() *RetailGroupRequest {
	r.Query.OrderDesc(teaqlUpdateTimeStorageKey)
	return r
}
func (r *RetailGroupRequest) SelectVersion() *RetailGroupRequest {
	r.Query.Project(teaqlVersionStorageKey)
	return r
}

func (r *RetailGroupRequest) WithVersionIs(value int64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprEq(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailGroupRequest) WithVersionIsNot(value int64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNe(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailGroupRequest) WithVersionIn(values []int64) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithVersionNotIn(values []int64) *RetailGroupRequest {
	converted := make([]core.Value, 0, len(values))
	for _, value := range values {
		converted = append(converted, core.ValI64(value))
	}
	r.Query.AndFilter(core.ExprNotInList(teaqlVersionStorageKey, converted))
	return r
}
func (r *RetailGroupRequest) WithVersionGreaterThan(value int64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailGroupRequest) WithVersionGreaterThanOrEqualTo(value int64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprGte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailGroupRequest) WithVersionLessThan(value int64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLt(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailGroupRequest) WithVersionLessThanOrEqualTo(value int64) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprLte(teaqlVersionStorageKey, core.ValI64(value)))
	return r
}
func (r *RetailGroupRequest) WithVersionBetween(lower int64, upper int64) *RetailGroupRequest {
	value := lower
	from := core.ValI64(value)
	value = upper
	to := core.ValI64(value)
	r.Query.AndFilter(core.ExprBetweenNode(teaqlVersionStorageKey, from, to))
	return r
}
func (r *RetailGroupRequest) WithVersionIsKnown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNotNullNode(teaqlVersionStorageKey))
	return r
}
func (r *RetailGroupRequest) WithVersionIsUnknown() *RetailGroupRequest {
	r.Query.AndFilter(core.ExprIsNullNode(teaqlVersionStorageKey))
	return r
}
func (r *RetailGroupRequest) OrderByVersionAsc() *RetailGroupRequest {
	r.Query.OrderAsc(teaqlVersionStorageKey)
	return r
}
func (r *RetailGroupRequest) OrderByVersionDesc() *RetailGroupRequest {
	r.Query.OrderDesc(teaqlVersionStorageKey)
	return r
}



func (r *RetailGroupRequest) CountSalesRegions() *RetailGroupRequest {
	return r.CountSalesRegionsAs("countSalesRegions")

}
func (r *RetailGroupRequest) CountSalesRegionsAs(alias string) *RetailGroupRequest {
	r.CountSalesRegionsWith(alias, sales_region.NewSalesRegionRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesRegionsAs", Alias: &alias, Relation: "salesRegionList"}
	return r
}
func (r *RetailGroupRequest) CountSalesRegionsWith(alias string, child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesRegionList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesRegionsWith", Alias: &alias, Relation: "salesRegionList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RetailGroupRequest) MinCreateTimeOfSalesRegions() *RetailGroupRequest {
	return r.MinCreateTimeOfSalesRegionsAs("minCreateTimeOfSalesRegions", sales_region.NewSalesRegionRequest())
}
func (r *RetailGroupRequest) MinCreateTimeOfSalesRegionsAs(alias string, child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("salesRegionList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfSalesRegionsAs", Alias: &alias, Relation: "salesRegionList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxCreateTimeOfSalesRegions() *RetailGroupRequest {
	return r.MaxCreateTimeOfSalesRegionsAs("maxCreateTimeOfSalesRegions", sales_region.NewSalesRegionRequest())
}
func (r *RetailGroupRequest) MaxCreateTimeOfSalesRegionsAs(alias string, child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("salesRegionList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfSalesRegionsAs", Alias: &alias, Relation: "salesRegionList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinUpdateTimeOfSalesRegions() *RetailGroupRequest {
	return r.MinUpdateTimeOfSalesRegionsAs("minUpdateTimeOfSalesRegions", sales_region.NewSalesRegionRequest())
}
func (r *RetailGroupRequest) MinUpdateTimeOfSalesRegionsAs(alias string, child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("salesRegionList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfSalesRegionsAs", Alias: &alias, Relation: "salesRegionList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxUpdateTimeOfSalesRegions() *RetailGroupRequest {
	return r.MaxUpdateTimeOfSalesRegionsAs("maxUpdateTimeOfSalesRegions", sales_region.NewSalesRegionRequest())
}
func (r *RetailGroupRequest) MaxUpdateTimeOfSalesRegionsAs(alias string, child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("salesRegionList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfSalesRegionsAs", Alias: &alias, Relation: "salesRegionList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) CountMemberAccounts() *RetailGroupRequest {
	return r.CountMemberAccountsAs("countMemberAccounts")

}
func (r *RetailGroupRequest) CountMemberAccountsAs(alias string) *RetailGroupRequest {
	r.CountMemberAccountsWith(alias, member_account.NewMemberAccountRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountMemberAccountsAs", Alias: &alias, Relation: "memberAccountList"}
	return r
}
func (r *RetailGroupRequest) CountMemberAccountsWith(alias string, child *member_account.MemberAccountRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("memberAccountList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountMemberAccountsWith", Alias: &alias, Relation: "memberAccountList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RetailGroupRequest) MinCreateTimeOfMemberAccounts() *RetailGroupRequest {
	return r.MinCreateTimeOfMemberAccountsAs("minCreateTimeOfMemberAccounts", member_account.NewMemberAccountRequest())
}
func (r *RetailGroupRequest) MinCreateTimeOfMemberAccountsAs(alias string, child *member_account.MemberAccountRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("memberAccountList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfMemberAccountsAs", Alias: &alias, Relation: "memberAccountList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxCreateTimeOfMemberAccounts() *RetailGroupRequest {
	return r.MaxCreateTimeOfMemberAccountsAs("maxCreateTimeOfMemberAccounts", member_account.NewMemberAccountRequest())
}
func (r *RetailGroupRequest) MaxCreateTimeOfMemberAccountsAs(alias string, child *member_account.MemberAccountRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("memberAccountList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfMemberAccountsAs", Alias: &alias, Relation: "memberAccountList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinUpdateTimeOfMemberAccounts() *RetailGroupRequest {
	return r.MinUpdateTimeOfMemberAccountsAs("minUpdateTimeOfMemberAccounts", member_account.NewMemberAccountRequest())
}
func (r *RetailGroupRequest) MinUpdateTimeOfMemberAccountsAs(alias string, child *member_account.MemberAccountRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("memberAccountList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfMemberAccountsAs", Alias: &alias, Relation: "memberAccountList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxUpdateTimeOfMemberAccounts() *RetailGroupRequest {
	return r.MaxUpdateTimeOfMemberAccountsAs("maxUpdateTimeOfMemberAccounts", member_account.NewMemberAccountRequest())
}
func (r *RetailGroupRequest) MaxUpdateTimeOfMemberAccountsAs(alias string, child *member_account.MemberAccountRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("memberAccountList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfMemberAccountsAs", Alias: &alias, Relation: "memberAccountList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) CountProductCategories() *RetailGroupRequest {
	return r.CountProductCategoriesAs("countProductCategories")

}
func (r *RetailGroupRequest) CountProductCategoriesAs(alias string) *RetailGroupRequest {
	r.CountProductCategoriesWith(alias, product_category.NewProductCategoryRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountProductCategoriesAs", Alias: &alias, Relation: "productCategoryList"}
	return r
}
func (r *RetailGroupRequest) CountProductCategoriesWith(alias string, child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("productCategoryList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountProductCategoriesWith", Alias: &alias, Relation: "productCategoryList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RetailGroupRequest) MinCreateTimeOfProductCategories() *RetailGroupRequest {
	return r.MinCreateTimeOfProductCategoriesAs("minCreateTimeOfProductCategories", product_category.NewProductCategoryRequest())
}
func (r *RetailGroupRequest) MinCreateTimeOfProductCategoriesAs(alias string, child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("create_time", alias)
	aggregate := core.NewRelationAggregate("productCategoryList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinCreateTimeOfProductCategoriesAs", Alias: &alias, Relation: "productCategoryList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxCreateTimeOfProductCategories() *RetailGroupRequest {
	return r.MaxCreateTimeOfProductCategoriesAs("maxCreateTimeOfProductCategories", product_category.NewProductCategoryRequest())
}
func (r *RetailGroupRequest) MaxCreateTimeOfProductCategoriesAs(alias string, child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("create_time", alias)
	aggregate := core.NewRelationAggregate("productCategoryList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxCreateTimeOfProductCategoriesAs", Alias: &alias, Relation: "productCategoryList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinUpdateTimeOfProductCategories() *RetailGroupRequest {
	return r.MinUpdateTimeOfProductCategoriesAs("minUpdateTimeOfProductCategories", product_category.NewProductCategoryRequest())
}
func (r *RetailGroupRequest) MinUpdateTimeOfProductCategoriesAs(alias string, child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("update_time", alias)
	aggregate := core.NewRelationAggregate("productCategoryList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinUpdateTimeOfProductCategoriesAs", Alias: &alias, Relation: "productCategoryList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxUpdateTimeOfProductCategories() *RetailGroupRequest {
	return r.MaxUpdateTimeOfProductCategoriesAs("maxUpdateTimeOfProductCategories", product_category.NewProductCategoryRequest())
}
func (r *RetailGroupRequest) MaxUpdateTimeOfProductCategoriesAs(alias string, child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("update_time", alias)
	aggregate := core.NewRelationAggregate("productCategoryList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxUpdateTimeOfProductCategoriesAs", Alias: &alias, Relation: "productCategoryList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) CountSalesChannels() *RetailGroupRequest {
	return r.CountSalesChannelsAs("countSalesChannels")

}
func (r *RetailGroupRequest) CountSalesChannelsAs(alias string) *RetailGroupRequest {
	r.CountSalesChannelsWith(alias, sales_channel.NewSalesChannelRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	return r
}
func (r *RetailGroupRequest) CountSalesChannelsWith(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountSalesChannelsWith", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RetailGroupRequest) SumDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.SumDisplayOrderOfSalesChannelsAs("sumDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SumDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.MinDisplayOrderOfSalesChannelsAs("minDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) MinDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.MaxDisplayOrderOfSalesChannelsAs("maxDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) MaxDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) AvgDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.AvgDisplayOrderOfSalesChannelsAs("avgDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) AvgDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) StandardDeviationDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.StandardDeviationDisplayOrderOfSalesChannelsAs("standardDeviationDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) StandardDeviationDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.SquareRootOfPopulationStandardDeviationDisplayOrderOfSalesChannelsAs("squareRootOfPopulationStandardDeviationDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SampleVarianceDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.SampleVarianceDisplayOrderOfSalesChannelsAs("sampleVarianceDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SampleVarianceDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SamplePopulationVarianceDisplayOrderOfSalesChannels() *RetailGroupRequest {
	return r.SamplePopulationVarianceDisplayOrderOfSalesChannelsAs("samplePopulationVarianceDisplayOrderOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SamplePopulationVarianceDisplayOrderOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("display_order", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceDisplayOrderOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SumProgressOfSalesChannels() *RetailGroupRequest {
	return r.SumProgressOfSalesChannelsAs("sumProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SumProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinProgressOfSalesChannels() *RetailGroupRequest {
	return r.MinProgressOfSalesChannelsAs("minProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) MinProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxProgressOfSalesChannels() *RetailGroupRequest {
	return r.MaxProgressOfSalesChannelsAs("maxProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) MaxProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) AvgProgressOfSalesChannels() *RetailGroupRequest {
	return r.AvgProgressOfSalesChannelsAs("avgProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) AvgProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) StandardDeviationProgressOfSalesChannels() *RetailGroupRequest {
	return r.StandardDeviationProgressOfSalesChannelsAs("standardDeviationProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) StandardDeviationProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationProgressOfSalesChannels() *RetailGroupRequest {
	return r.SquareRootOfPopulationStandardDeviationProgressOfSalesChannelsAs("squareRootOfPopulationStandardDeviationProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SampleVarianceProgressOfSalesChannels() *RetailGroupRequest {
	return r.SampleVarianceProgressOfSalesChannelsAs("sampleVarianceProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SampleVarianceProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SamplePopulationVarianceProgressOfSalesChannels() *RetailGroupRequest {
	return r.SamplePopulationVarianceProgressOfSalesChannelsAs("samplePopulationVarianceProgressOfSalesChannels", sales_channel.NewSalesChannelRequest())
}
func (r *RetailGroupRequest) SamplePopulationVarianceProgressOfSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("progress", alias)
	aggregate := core.NewRelationAggregate("salesChannelList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceProgressOfSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) CountOrderStatuses() *RetailGroupRequest {
	return r.CountOrderStatusesAs("countOrderStatuses")

}
func (r *RetailGroupRequest) CountOrderStatusesAs(alias string) *RetailGroupRequest {
	r.CountOrderStatusesWith(alias, order_status.NewOrderStatusRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	return r
}
func (r *RetailGroupRequest) CountOrderStatusesWith(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountOrderStatusesWith", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RetailGroupRequest) SumDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.SumDisplayOrderOfOrderStatusesAs("sumDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SumDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.MinDisplayOrderOfOrderStatusesAs("minDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) MinDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.MaxDisplayOrderOfOrderStatusesAs("maxDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) MaxDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) AvgDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.AvgDisplayOrderOfOrderStatusesAs("avgDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) AvgDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) StandardDeviationDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.StandardDeviationDisplayOrderOfOrderStatusesAs("standardDeviationDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) StandardDeviationDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.SquareRootOfPopulationStandardDeviationDisplayOrderOfOrderStatusesAs("squareRootOfPopulationStandardDeviationDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SampleVarianceDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.SampleVarianceDisplayOrderOfOrderStatusesAs("sampleVarianceDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SampleVarianceDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SamplePopulationVarianceDisplayOrderOfOrderStatuses() *RetailGroupRequest {
	return r.SamplePopulationVarianceDisplayOrderOfOrderStatusesAs("samplePopulationVarianceDisplayOrderOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SamplePopulationVarianceDisplayOrderOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("display_order", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceDisplayOrderOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SumProgressOfOrderStatuses() *RetailGroupRequest {
	return r.SumProgressOfOrderStatusesAs("sumProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SumProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinProgressOfOrderStatuses() *RetailGroupRequest {
	return r.MinProgressOfOrderStatusesAs("minProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) MinProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxProgressOfOrderStatuses() *RetailGroupRequest {
	return r.MaxProgressOfOrderStatusesAs("maxProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) MaxProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) AvgProgressOfOrderStatuses() *RetailGroupRequest {
	return r.AvgProgressOfOrderStatusesAs("avgProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) AvgProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) StandardDeviationProgressOfOrderStatuses() *RetailGroupRequest {
	return r.StandardDeviationProgressOfOrderStatusesAs("standardDeviationProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) StandardDeviationProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationProgressOfOrderStatuses() *RetailGroupRequest {
	return r.SquareRootOfPopulationStandardDeviationProgressOfOrderStatusesAs("squareRootOfPopulationStandardDeviationProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SampleVarianceProgressOfOrderStatuses() *RetailGroupRequest {
	return r.SampleVarianceProgressOfOrderStatusesAs("sampleVarianceProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SampleVarianceProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SamplePopulationVarianceProgressOfOrderStatuses() *RetailGroupRequest {
	return r.SamplePopulationVarianceProgressOfOrderStatusesAs("samplePopulationVarianceProgressOfOrderStatuses", order_status.NewOrderStatusRequest())
}
func (r *RetailGroupRequest) SamplePopulationVarianceProgressOfOrderStatusesAs(alias string, child *order_status.OrderStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("progress", alias)
	aggregate := core.NewRelationAggregate("orderStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceProgressOfOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) CountRefundStatuses() *RetailGroupRequest {
	return r.CountRefundStatusesAs("countRefundStatuses")

}
func (r *RetailGroupRequest) CountRefundStatusesAs(alias string) *RetailGroupRequest {
	r.CountRefundStatusesWith(alias, refund_status.NewRefundStatusRequest())
	r.Query.RelationAggregates[len(r.Query.RelationAggregates)-1].Operation = &core.QueryOperation{Kind: "count", Method: "CountRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	return r
}
func (r *RetailGroupRequest) CountRefundStatusesWith(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Count(alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "count", Method: "CountRefundStatusesWith", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}

func (r *RetailGroupRequest) SumDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.SumDisplayOrderOfRefundStatusesAs("sumDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SumDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.MinDisplayOrderOfRefundStatusesAs("minDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) MinDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.MaxDisplayOrderOfRefundStatusesAs("maxDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) MaxDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) AvgDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.AvgDisplayOrderOfRefundStatusesAs("avgDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) AvgDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) StandardDeviationDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.StandardDeviationDisplayOrderOfRefundStatusesAs("standardDeviationDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) StandardDeviationDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.SquareRootOfPopulationStandardDeviationDisplayOrderOfRefundStatusesAs("squareRootOfPopulationStandardDeviationDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SampleVarianceDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.SampleVarianceDisplayOrderOfRefundStatusesAs("sampleVarianceDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SampleVarianceDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SamplePopulationVarianceDisplayOrderOfRefundStatuses() *RetailGroupRequest {
	return r.SamplePopulationVarianceDisplayOrderOfRefundStatusesAs("samplePopulationVarianceDisplayOrderOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SamplePopulationVarianceDisplayOrderOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("display_order", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceDisplayOrderOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SumProgressOfRefundStatuses() *RetailGroupRequest {
	return r.SumProgressOfRefundStatusesAs("sumProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SumProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Sum("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SumProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MinProgressOfRefundStatuses() *RetailGroupRequest {
	return r.MinProgressOfRefundStatusesAs("minProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) MinProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Min("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MinProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) MaxProgressOfRefundStatuses() *RetailGroupRequest {
	return r.MaxProgressOfRefundStatusesAs("maxProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) MaxProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Max("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "MaxProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) AvgProgressOfRefundStatuses() *RetailGroupRequest {
	return r.AvgProgressOfRefundStatusesAs("avgProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) AvgProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Avg("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "AvgProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) StandardDeviationProgressOfRefundStatuses() *RetailGroupRequest {
	return r.StandardDeviationProgressOfRefundStatusesAs("standardDeviationProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) StandardDeviationProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.Stddev("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "StandardDeviationProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationProgressOfRefundStatuses() *RetailGroupRequest {
	return r.SquareRootOfPopulationStandardDeviationProgressOfRefundStatusesAs("squareRootOfPopulationStandardDeviationProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SquareRootOfPopulationStandardDeviationProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.StddevPop("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SquareRootOfPopulationStandardDeviationProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SampleVarianceProgressOfRefundStatuses() *RetailGroupRequest {
	return r.SampleVarianceProgressOfRefundStatusesAs("sampleVarianceProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SampleVarianceProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarSamp("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SampleVarianceProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) SamplePopulationVarianceProgressOfRefundStatuses() *RetailGroupRequest {
	return r.SamplePopulationVarianceProgressOfRefundStatusesAs("samplePopulationVarianceProgressOfRefundStatuses", refund_status.NewRefundStatusRequest())
}
func (r *RetailGroupRequest) SamplePopulationVarianceProgressOfRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	query := child.GetQuery().Clone()
	query.Aggregates = nil
	query.VarPop("progress", alias)
	aggregate := core.NewRelationAggregate("refundStatusList", alias, query, true)
	aggregate.Operation = &core.QueryOperation{Kind: "aggregate", Method: "SamplePopulationVarianceProgressOfRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"}
	r.Query.RelationAggregates = append(r.Query.RelationAggregates, aggregate)
	return r
}
func (r *RetailGroupRequest) StatsFromSalesRegions(child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	return r.StatsFromSalesRegionsAs("refinements", child)
}

func (r *RetailGroupRequest) StatsFromSalesRegionsAs(alias string, child *sales_region.SalesRegionRequest, singleResult ...bool) *RetailGroupRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromSalesRegionsAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("salesRegionList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromSalesRegionsAs", Alias: &alias, Relation: "salesRegionList"})
	return r
}
func (r *RetailGroupRequest) StatsFromMemberAccounts(child *member_account.MemberAccountRequest) *RetailGroupRequest {
	return r.StatsFromMemberAccountsAs("refinements", child)
}

func (r *RetailGroupRequest) StatsFromMemberAccountsAs(alias string, child *member_account.MemberAccountRequest, singleResult ...bool) *RetailGroupRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromMemberAccountsAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("memberAccountList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromMemberAccountsAs", Alias: &alias, Relation: "memberAccountList"})
	return r
}
func (r *RetailGroupRequest) StatsFromProductCategories(child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	return r.StatsFromProductCategoriesAs("refinements", child)
}

func (r *RetailGroupRequest) StatsFromProductCategoriesAs(alias string, child *product_category.ProductCategoryRequest, singleResult ...bool) *RetailGroupRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromProductCategoriesAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("productCategoryList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromProductCategoriesAs", Alias: &alias, Relation: "productCategoryList"})
	return r
}
func (r *RetailGroupRequest) StatsFromSalesChannels(child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	return r.StatsFromSalesChannelsAs("refinements", child)
}

func (r *RetailGroupRequest) StatsFromSalesChannelsAs(alias string, child *sales_channel.SalesChannelRequest, singleResult ...bool) *RetailGroupRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromSalesChannelsAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("salesChannelList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromSalesChannelsAs", Alias: &alias, Relation: "salesChannelList"})
	return r
}
func (r *RetailGroupRequest) StatsFromOrderStatuses(child *order_status.OrderStatusRequest) *RetailGroupRequest {
	return r.StatsFromOrderStatusesAs("refinements", child)
}

func (r *RetailGroupRequest) StatsFromOrderStatusesAs(alias string, child *order_status.OrderStatusRequest, singleResult ...bool) *RetailGroupRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromOrderStatusesAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("orderStatusList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromOrderStatusesAs", Alias: &alias, Relation: "orderStatusList"})
	return r
}
func (r *RetailGroupRequest) StatsFromRefundStatuses(child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	return r.StatsFromRefundStatusesAs("refinements", child)
}

func (r *RetailGroupRequest) StatsFromRefundStatusesAs(alias string, child *refund_status.RefundStatusRequest, singleResult ...bool) *RetailGroupRequest {
	if r.statsErr != nil { return r }
	if child == nil || len(singleResult) > 1 {
		r.statsErr = fmt.Errorf("StatsFromRefundStatusesAs requires a child and at most one scalar flag")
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
	r.statsErr = registrar.StatsFrom("refundStatusList", alias, child.GetQuery(), len(singleResult) == 1 && singleResult[0],
		&core.QueryOperation{Kind: "aggregate", Method: "StatsFromRefundStatusesAs", Alias: &alias, Relation: "refundStatusList"})
	return r
}

func (r *RetailGroupRequest) SelectSalesRegionList() *RetailGroupRequest {
	return r.SelectSalesRegionListWith(sales_region.NewSalesRegionRequest())
}

func (r *RetailGroupRequest) SelectSalesRegionListWith(child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	r.Query.RelationQuerySelection("salesRegionList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesRegionListWith", Relation: "salesRegionList"}
	r.relationFactories["salesRegionList"] = child.TeaqlHydrateQueryRecord
	return r
}
func (r *RetailGroupRequest) SelectMemberAccountList() *RetailGroupRequest {
	return r.SelectMemberAccountListWith(member_account.NewMemberAccountRequest())
}

func (r *RetailGroupRequest) SelectMemberAccountListWith(child *member_account.MemberAccountRequest) *RetailGroupRequest {
	r.Query.RelationQuerySelection("memberAccountList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectMemberAccountListWith", Relation: "memberAccountList"}
	r.relationFactories["memberAccountList"] = child.TeaqlHydrateQueryRecord
	return r
}
func (r *RetailGroupRequest) SelectProductCategoryList() *RetailGroupRequest {
	return r.SelectProductCategoryListWith(product_category.NewProductCategoryRequest())
}

func (r *RetailGroupRequest) SelectProductCategoryListWith(child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	r.Query.RelationQuerySelection("productCategoryList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectProductCategoryListWith", Relation: "productCategoryList"}
	r.relationFactories["productCategoryList"] = child.TeaqlHydrateQueryRecord
	return r
}
func (r *RetailGroupRequest) SelectSalesChannelList() *RetailGroupRequest {
	return r.SelectSalesChannelListWith(sales_channel.NewSalesChannelRequest())
}

func (r *RetailGroupRequest) SelectSalesChannelListWith(child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	r.Query.RelationQuerySelection("salesChannelList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectSalesChannelListWith", Relation: "salesChannelList"}
	r.relationFactories["salesChannelList"] = child.TeaqlHydrateQueryRecord
	return r
}
func (r *RetailGroupRequest) SelectOrderStatusList() *RetailGroupRequest {
	return r.SelectOrderStatusListWith(order_status.NewOrderStatusRequest())
}

func (r *RetailGroupRequest) SelectOrderStatusListWith(child *order_status.OrderStatusRequest) *RetailGroupRequest {
	r.Query.RelationQuerySelection("orderStatusList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectOrderStatusListWith", Relation: "orderStatusList"}
	r.relationFactories["orderStatusList"] = child.TeaqlHydrateQueryRecord
	return r
}
func (r *RetailGroupRequest) SelectRefundStatusList() *RetailGroupRequest {
	return r.SelectRefundStatusListWith(refund_status.NewRefundStatusRequest())
}

func (r *RetailGroupRequest) SelectRefundStatusListWith(child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	r.Query.RelationQuerySelection("refundStatusList", child.GetQuerySelection())
	r.Query.Relations[len(r.Query.Relations)-1].Operation = &core.QueryOperation{Kind: "relation", Method: "SelectRefundStatusListWith", Relation: "refundStatusList"}
	r.relationFactories["refundStatusList"] = child.TeaqlHydrateQueryRecord
	return r
}

func (r *RetailGroupRequest) HaveSalesRegions() *RetailGroupRequest {
	return r.WithSalesRegionListMatching(sales_region.NewSalesRegionRequest())
}

func (r *RetailGroupRequest) HaveNoSalesRegions() *RetailGroupRequest {
	return r.WithoutSalesRegionListMatching(sales_region.NewSalesRegionRequest())
}

func (r *RetailGroupRequest) WithSalesRegionListMatching(child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}

func (r *RetailGroupRequest) WithoutSalesRegionListMatching(child *sales_region.SalesRegionRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}
func (r *RetailGroupRequest) HaveMemberAccounts() *RetailGroupRequest {
	return r.WithMemberAccountListMatching(member_account.NewMemberAccountRequest())
}

func (r *RetailGroupRequest) HaveNoMemberAccounts() *RetailGroupRequest {
	return r.WithoutMemberAccountListMatching(member_account.NewMemberAccountRequest())
}

func (r *RetailGroupRequest) WithMemberAccountListMatching(child *member_account.MemberAccountRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}

func (r *RetailGroupRequest) WithoutMemberAccountListMatching(child *member_account.MemberAccountRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}
func (r *RetailGroupRequest) HaveProductCategories() *RetailGroupRequest {
	return r.WithProductCategoryListMatching(product_category.NewProductCategoryRequest())
}

func (r *RetailGroupRequest) HaveNoProductCategories() *RetailGroupRequest {
	return r.WithoutProductCategoryListMatching(product_category.NewProductCategoryRequest())
}

func (r *RetailGroupRequest) WithProductCategoryListMatching(child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}

func (r *RetailGroupRequest) WithoutProductCategoryListMatching(child *product_category.ProductCategoryRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}
func (r *RetailGroupRequest) HaveSalesChannels() *RetailGroupRequest {
	return r.WithSalesChannelListMatching(sales_channel.NewSalesChannelRequest())
}

func (r *RetailGroupRequest) HaveNoSalesChannels() *RetailGroupRequest {
	return r.WithoutSalesChannelListMatching(sales_channel.NewSalesChannelRequest())
}

func (r *RetailGroupRequest) WithSalesChannelListMatching(child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}

func (r *RetailGroupRequest) WithoutSalesChannelListMatching(child *sales_channel.SalesChannelRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}
func (r *RetailGroupRequest) HaveOrderStatuses() *RetailGroupRequest {
	return r.WithOrderStatusListMatching(order_status.NewOrderStatusRequest())
}

func (r *RetailGroupRequest) HaveNoOrderStatuses() *RetailGroupRequest {
	return r.WithoutOrderStatusListMatching(order_status.NewOrderStatusRequest())
}

func (r *RetailGroupRequest) WithOrderStatusListMatching(child *order_status.OrderStatusRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}

func (r *RetailGroupRequest) WithoutOrderStatusListMatching(child *order_status.OrderStatusRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}
func (r *RetailGroupRequest) HaveRefundStatuses() *RetailGroupRequest {
	return r.WithRefundStatusListMatching(refund_status.NewRefundStatusRequest())
}

func (r *RetailGroupRequest) HaveNoRefundStatuses() *RetailGroupRequest {
	return r.WithoutRefundStatusListMatching(refund_status.NewRefundStatusRequest())
}

func (r *RetailGroupRequest) WithRefundStatusListMatching(child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}

func (r *RetailGroupRequest) WithoutRefundStatusListMatching(child *refund_status.RefundStatusRequest) *RetailGroupRequest {
	r.Query.AndFilter(core.ExprNotInSubQuery("id", child.GetEntityDescriptor(), child.GetQuery(), "retail_group_id"))
	return r
}

func (e *ExecutableRetailGroupRequest) NewEntity(context *runtime.UserContext) (*RetailGroup, error) {
	r := e.request
	if _, err := core.NewQueryIntent(&r.commentText, &r.purposeText); err != nil { panic(err) }
	return NewRetailGroup(context)
}

func (e *ExecutableRetailGroupRequest) ExecuteForOne(context *runtime.UserContext) (*RetailGroup, error) {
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

func (e *ExecutableRetailGroupRequest) ExecuteForList(context *runtime.UserContext) (*core.SmartList[*RetailGroup], error) {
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
	return runtime.ExecuteTypedList(context, service, authorized, plan, func(rec core.Record) (*RetailGroup, error) {
		entity, err := r.teaqlHydrateQueryRecord(rec)
		if err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	})
}

// ExecuteForStream consumes a provider cursor one chunk at a time. Returning
// an error from yield releases the database resources. runtime.ErrStopStream
// records an intentional early stop; other callback errors remain failures.
func (e *ExecutableRetailGroupRequest) ExecuteForStream(context *runtime.UserContext, chunkSize int, yield func(*RetailGroup) error) error {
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
	return runtime.ExecuteTypedStream(context, ds, authorized, chunkSize, func(rec core.Record) (*RetailGroup, error) {
		entity := newLoadedRetailGroup()
		if err := entity.FromRecord(rec); err != nil { return nil, err }
		if err := runtime.CaptureEntityQueryProperties(entity, authorized); err != nil { return nil, err }
		return entity, nil
	}, yield)
}

func (e *ExecutableRetailGroupRequest) ExecuteRecords(context *runtime.UserContext) ([]core.Record, error) {
	rows, _, _, err := e.executeRecords(context)
	return rows, err
}

// executeRecords returns the same authorized snapshot used for row execution
// so facets can derive their membership query without reapplying root policy.
func (e *ExecutableRetailGroupRequest) executeRecords(context *runtime.UserContext) ([]core.Record, *core.SelectQuery, *runtime.FacetPlan, error) {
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
func (e *ExecutableRetailGroupRequest) ExecuteForRows(context *runtime.UserContext) (*core.SmartList[core.Record], error) {
	rows, err := e.ExecuteRecords(context)
	if err != nil { return nil, err }
	return core.NewSmartList(rows), nil
}

func (r *RetailGroupRequest) Count() *RetailGroupRequest {
	return r.CountAs("count")
}

func (r *RetailGroupRequest) CountAs(alias string) *RetailGroupRequest {
	r.Query.CountField("id", alias)
	r.queryOptions.PageCountOperation = &core.QueryOperation{Kind: "count", Method: "CountAs", Alias: &alias}
	return r
}


func (r *RetailGroupRequest) GroupById() *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	return r
}

func (r *RetailGroupRequest) GroupByIdAs(alias string) *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlIdStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlIdStorageKey))
	return r
}
func (r *RetailGroupRequest) GroupByName() *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	return r
}

func (r *RetailGroupRequest) GroupByNameAs(alias string) *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlNameStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlNameStorageKey))
	return r
}
func (r *RetailGroupRequest) GroupByCreateTime() *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	return r
}

func (r *RetailGroupRequest) GroupByCreateTimeAs(alias string) *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlCreateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlCreateTimeStorageKey))
	return r
}
func (r *RetailGroupRequest) GroupByUpdateTime() *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	return r
}

func (r *RetailGroupRequest) GroupByUpdateTimeAs(alias string) *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlUpdateTimeStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlUpdateTimeStorageKey))
	return r
}
func (r *RetailGroupRequest) GroupByVersion() *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	return r
}

func (r *RetailGroupRequest) GroupByVersionAs(alias string) *RetailGroupRequest {
	r.Query.WithGroupBy(teaqlVersionStorageKey)
	r.Query.ProjectExpr(alias, core.ExprColumnNode(teaqlVersionStorageKey))
	return r
}
