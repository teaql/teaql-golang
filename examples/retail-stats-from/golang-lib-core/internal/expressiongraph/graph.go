// Generated model-specific traversal. No database, context, reflection or string expression interpreter.
package expressiongraph

import (
	"time"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/runtime"
)

var _ = time.Time{}
var _ = decimal.Decimal{}


// Implemented by generated entities; reads only their already-loaded graph.
type entityView interface {
	core.Entity
	Base() *core.BaseEntityData
	IsLoaded(string) bool
	RelationEntity(string) (core.Entity, bool)
	TeaqlExpressionRelationLoaded(string) bool
	TeaqlExpressionListSize(string) (int, bool)
	TeaqlExpressionListItem(string, int) core.Entity
}

type entityExpression struct {
	value entityView
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func newEntityExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) entityExpression {
	var view entityView
	if value != nil { view = value.(entityView) }
	return entityExpression{value:view, path:path, err:err}
}

func (e *entityExpression) scalar(storage, canonical, method string) (core.Value, bool, *runtime.NotLoadedError) {
	path := e.path.Member(canonical, method)
	if e.err != nil { return core.ValNull(), false, e.err.WithPath(path) }
	if e.value == nil { return core.ValNull(), false, nil }
	if !e.value.IsLoaded(storage) { return core.ValNull(), false, runtime.NewNotLoadedError(path.MarkMissing(), canonical) }
	if storage == "id" { return core.ValU64(e.value.Base().Id), true, nil }
	if storage == "version" { return core.ValI64(e.value.Base().Version), true, nil }
	value, present := e.value.Base().GetDynamic(storage)
	return value, present, nil
}

func (e *entityExpression) relation(storage, canonical, method string) (core.Entity, runtime.ExpressionPath, *runtime.NotLoadedError) {
	path := e.path.Member(canonical, method)
	if e.err != nil { return nil, path, e.err.WithPath(path) }
	if e.value == nil { return nil, path, nil }
	if !e.value.TeaqlExpressionRelationLoaded(storage) { return nil, path, runtime.NewNotLoadedError(path.MarkMissing(), canonical) }
	value, _ := e.value.RelationEntity(storage)
	return value, path, nil
}

type listExpression struct {
	owner entityView
	storage string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *entityExpression) list(storage, canonical, method string) listExpression {
	path := e.path.Member(canonical, method)
	if e.err != nil { return listExpression{path:path, err:e.err.WithPath(path)} }
	if e.value == nil { return listExpression{path:path} }
	if _, loaded := e.value.TeaqlExpressionListSize(storage); !loaded { return listExpression{path:path, err:runtime.NewNotLoadedError(path.MarkMissing(), canonical)} }
	return listExpression{owner:e.value, storage:storage, path:path}
}

func (e *listExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.owner == nil { return missingExpression[int]() }
	count, _ := e.owner.TeaqlExpressionListSize(e.storage)
	return valueExpression(count)
}

func (e *listExpression) item(index int, first bool) (core.Entity, runtime.ExpressionPath, *runtime.NotLoadedError) {
	path := e.path.At(index, first)
	if e.err != nil { return nil, path, e.err.WithPath(path) }
	if e.owner == nil { return nil, path, nil }
	return e.owner.TeaqlExpressionListItem(e.storage, index), path, nil
}

type ValueExpression[T any] struct { value T; present bool; err error }
func valueExpression[T any](value T) *ValueExpression[T] { return &ValueExpression[T]{value:value, present:true} }
func missingExpression[T any]() *ValueExpression[T] { return &ValueExpression[T]{} }
func notLoadedExpression[T any](err *runtime.NotLoadedError) *ValueExpression[T] { return &ValueExpression[T]{err:err} }
func invalidExpression[T any](err error) *ValueExpression[T] { return &ValueExpression[T]{err:err} }
func terminal(err error, call string) error {
	if missing, ok := err.(*runtime.NotLoadedError); ok { return missing.Terminal(call) }
	return err
}
func (e *ValueExpression[T]) Eval() (T, bool) {
	if e.err != nil { panic(terminal(e.err, "Eval()")) }
	return e.value, e.present
}
func (e *ValueExpression[T]) TryEval() (T, bool, error) {
	if e.err != nil { return e.value, false, terminal(e.err, "TryEval()") }
	return e.value, e.present, nil
}
func (e *ValueExpression[T]) OrElse(fallback T) T {
	if e.err != nil { panic(terminal(e.err, "OrElse(<fallback>)")) }
	if !e.present { return fallback }
	return e.value
}

type RetailGroupExpression struct { entityExpression }
func NewRetailGroupExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *RetailGroupExpression {
	return &RetailGroupExpression{newEntityExpression(value, path, err)}
}
func (e *RetailGroupExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *RetailGroupExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *RetailGroupExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RetailGroupExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailGroupExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailGroupExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
type RetailGroupSalesRegionListExpression struct { listExpression }
func (e *RetailGroupExpression) SalesRegionList() *RetailGroupSalesRegionListExpression {
	return &RetailGroupSalesRegionListExpression{e.list("salesRegionList", "sales_region_list", "SalesRegionList")}
}
func (e *RetailGroupSalesRegionListExpression) First() *SalesRegionExpression {
	value, path, failure := e.item(0, true)
	return NewSalesRegionExpression(value, path, failure)
}
func (e *RetailGroupSalesRegionListExpression) Get(index int) *SalesRegionExpression {
	value, path, failure := e.item(index, false)
	return NewSalesRegionExpression(value, path, failure)
}

type RetailGroupMemberAccountListExpression struct { listExpression }
func (e *RetailGroupExpression) MemberAccountList() *RetailGroupMemberAccountListExpression {
	return &RetailGroupMemberAccountListExpression{e.list("memberAccountList", "member_account_list", "MemberAccountList")}
}
func (e *RetailGroupMemberAccountListExpression) First() *MemberAccountExpression {
	value, path, failure := e.item(0, true)
	return NewMemberAccountExpression(value, path, failure)
}
func (e *RetailGroupMemberAccountListExpression) Get(index int) *MemberAccountExpression {
	value, path, failure := e.item(index, false)
	return NewMemberAccountExpression(value, path, failure)
}

type RetailGroupProductCategoryListExpression struct { listExpression }
func (e *RetailGroupExpression) ProductCategoryList() *RetailGroupProductCategoryListExpression {
	return &RetailGroupProductCategoryListExpression{e.list("productCategoryList", "product_category_list", "ProductCategoryList")}
}
func (e *RetailGroupProductCategoryListExpression) First() *ProductCategoryExpression {
	value, path, failure := e.item(0, true)
	return NewProductCategoryExpression(value, path, failure)
}
func (e *RetailGroupProductCategoryListExpression) Get(index int) *ProductCategoryExpression {
	value, path, failure := e.item(index, false)
	return NewProductCategoryExpression(value, path, failure)
}

type RetailGroupSalesChannelListExpression struct { listExpression }
func (e *RetailGroupExpression) SalesChannelList() *RetailGroupSalesChannelListExpression {
	return &RetailGroupSalesChannelListExpression{e.list("salesChannelList", "sales_channel_list", "SalesChannelList")}
}
func (e *RetailGroupSalesChannelListExpression) First() *SalesChannelExpression {
	value, path, failure := e.item(0, true)
	return NewSalesChannelExpression(value, path, failure)
}
func (e *RetailGroupSalesChannelListExpression) Get(index int) *SalesChannelExpression {
	value, path, failure := e.item(index, false)
	return NewSalesChannelExpression(value, path, failure)
}

type RetailGroupOrderStatusListExpression struct { listExpression }
func (e *RetailGroupExpression) OrderStatusList() *RetailGroupOrderStatusListExpression {
	return &RetailGroupOrderStatusListExpression{e.list("orderStatusList", "order_status_list", "OrderStatusList")}
}
func (e *RetailGroupOrderStatusListExpression) First() *OrderStatusExpression {
	value, path, failure := e.item(0, true)
	return NewOrderStatusExpression(value, path, failure)
}
func (e *RetailGroupOrderStatusListExpression) Get(index int) *OrderStatusExpression {
	value, path, failure := e.item(index, false)
	return NewOrderStatusExpression(value, path, failure)
}

type RetailGroupRefundStatusListExpression struct { listExpression }
func (e *RetailGroupExpression) RefundStatusList() *RetailGroupRefundStatusListExpression {
	return &RetailGroupRefundStatusListExpression{e.list("refundStatusList", "refund_status_list", "RefundStatusList")}
}
func (e *RetailGroupRefundStatusListExpression) First() *RefundStatusExpression {
	value, path, failure := e.item(0, true)
	return NewRefundStatusExpression(value, path, failure)
}
func (e *RetailGroupRefundStatusListExpression) Get(index int) *RefundStatusExpression {
	value, path, failure := e.item(index, false)
	return NewRefundStatusExpression(value, path, failure)
}

type SalesRegionExpression struct { entityExpression }
func NewSalesRegionExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *SalesRegionExpression {
	return &SalesRegionExpression{newEntityExpression(value, path, err)}
}
func (e *SalesRegionExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *SalesRegionExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesRegionExpression) RegionCode() *ValueExpression[string] {
	raw, present, failure := e.scalar("region_code", "region_code", "RegionCode")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesRegionExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesRegionExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesRegionExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesRegionExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesRegionExpression) RetailGroup() *RetailGroupExpression {
	value, path, failure := e.relation("retailGroupEntity", "retail_group", "RetailGroup")
	return NewRetailGroupExpression(value, path, failure)
}
func (e *SalesRegionExpression) RetailGroupId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("retail_group_id", "retail_group", "RetailGroupId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type SalesRegionRetailStoreListExpression struct { listExpression }
func (e *SalesRegionExpression) RetailStoreList() *SalesRegionRetailStoreListExpression {
	return &SalesRegionRetailStoreListExpression{e.list("retailStoreList", "retail_store_list", "RetailStoreList")}
}
func (e *SalesRegionRetailStoreListExpression) First() *RetailStoreExpression {
	value, path, failure := e.item(0, true)
	return NewRetailStoreExpression(value, path, failure)
}
func (e *SalesRegionRetailStoreListExpression) Get(index int) *RetailStoreExpression {
	value, path, failure := e.item(index, false)
	return NewRetailStoreExpression(value, path, failure)
}

type RetailStoreExpression struct { entityExpression }
func NewRetailStoreExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *RetailStoreExpression {
	return &RetailStoreExpression{newEntityExpression(value, path, err)}
}
func (e *RetailStoreExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *RetailStoreExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *RetailStoreExpression) StoreCode() *ValueExpression[string] {
	raw, present, failure := e.scalar("store_code", "store_code", "StoreCode")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RetailStoreExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RetailStoreExpression) FloorSqm() *ValueExpression[int64] {
	raw, present, failure := e.scalar("floor_sqm", "floor_sqm", "FloorSqm")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Retail Store", "floor_sqm", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *RetailStoreExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailStoreExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailStoreExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *RetailStoreExpression) SalesRegion() *SalesRegionExpression {
	value, path, failure := e.relation("salesRegionEntity", "sales_region", "SalesRegion")
	return NewSalesRegionExpression(value, path, failure)
}
func (e *RetailStoreExpression) SalesRegionId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("sales_region_id", "sales_region", "SalesRegionId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type RetailStoreSalesOrderListExpression struct { listExpression }
func (e *RetailStoreExpression) SalesOrderList() *RetailStoreSalesOrderListExpression {
	return &RetailStoreSalesOrderListExpression{e.list("salesOrderList", "sales_order_list", "SalesOrderList")}
}
func (e *RetailStoreSalesOrderListExpression) First() *SalesOrderExpression {
	value, path, failure := e.item(0, true)
	return NewSalesOrderExpression(value, path, failure)
}
func (e *RetailStoreSalesOrderListExpression) Get(index int) *SalesOrderExpression {
	value, path, failure := e.item(index, false)
	return NewSalesOrderExpression(value, path, failure)
}

type MemberAccountExpression struct { entityExpression }
func NewMemberAccountExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *MemberAccountExpression {
	return &MemberAccountExpression{newEntityExpression(value, path, err)}
}
func (e *MemberAccountExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *MemberAccountExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *MemberAccountExpression) MemberCode() *ValueExpression[string] {
	raw, present, failure := e.scalar("member_code", "member_code", "MemberCode")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *MemberAccountExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *MemberAccountExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *MemberAccountExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *MemberAccountExpression) RetailGroup() *RetailGroupExpression {
	value, path, failure := e.relation("retailGroupEntity", "retail_group", "RetailGroup")
	return NewRetailGroupExpression(value, path, failure)
}
func (e *MemberAccountExpression) RetailGroupId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("retail_group_id", "retail_group", "RetailGroupId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type MemberAccountSalesOrderListExpression struct { listExpression }
func (e *MemberAccountExpression) SalesOrderList() *MemberAccountSalesOrderListExpression {
	return &MemberAccountSalesOrderListExpression{e.list("salesOrderList", "sales_order_list", "SalesOrderList")}
}
func (e *MemberAccountSalesOrderListExpression) First() *SalesOrderExpression {
	value, path, failure := e.item(0, true)
	return NewSalesOrderExpression(value, path, failure)
}
func (e *MemberAccountSalesOrderListExpression) Get(index int) *SalesOrderExpression {
	value, path, failure := e.item(index, false)
	return NewSalesOrderExpression(value, path, failure)
}

type ProductCategoryExpression struct { entityExpression }
func NewProductCategoryExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *ProductCategoryExpression {
	return &ProductCategoryExpression{newEntityExpression(value, path, err)}
}
func (e *ProductCategoryExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *ProductCategoryExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *ProductCategoryExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *ProductCategoryExpression) CategoryCode() *ValueExpression[string] {
	raw, present, failure := e.scalar("category_code", "category_code", "CategoryCode")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *ProductCategoryExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *ProductCategoryExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *ProductCategoryExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *ProductCategoryExpression) RetailGroup() *RetailGroupExpression {
	value, path, failure := e.relation("retailGroupEntity", "retail_group", "RetailGroup")
	return NewRetailGroupExpression(value, path, failure)
}
func (e *ProductCategoryExpression) RetailGroupId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("retail_group_id", "retail_group", "RetailGroupId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type ProductCategoryStockItemListExpression struct { listExpression }
func (e *ProductCategoryExpression) StockItemList() *ProductCategoryStockItemListExpression {
	return &ProductCategoryStockItemListExpression{e.list("stockItemList", "stock_item_list", "StockItemList")}
}
func (e *ProductCategoryStockItemListExpression) First() *StockItemExpression {
	value, path, failure := e.item(0, true)
	return NewStockItemExpression(value, path, failure)
}
func (e *ProductCategoryStockItemListExpression) Get(index int) *StockItemExpression {
	value, path, failure := e.item(index, false)
	return NewStockItemExpression(value, path, failure)
}

type StockItemExpression struct { entityExpression }
func NewStockItemExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *StockItemExpression {
	return &StockItemExpression{newEntityExpression(value, path, err)}
}
func (e *StockItemExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *StockItemExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *StockItemExpression) SkuCode() *ValueExpression[string] {
	raw, present, failure := e.scalar("sku_code", "sku_code", "SkuCode")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *StockItemExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *StockItemExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *StockItemExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *StockItemExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *StockItemExpression) ProductCategory() *ProductCategoryExpression {
	value, path, failure := e.relation("productCategoryEntity", "product_category", "ProductCategory")
	return NewProductCategoryExpression(value, path, failure)
}
func (e *StockItemExpression) ProductCategoryId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("product_category_id", "product_category", "ProductCategoryId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type StockItemSalesLineListExpression struct { listExpression }
func (e *StockItemExpression) SalesLineList() *StockItemSalesLineListExpression {
	return &StockItemSalesLineListExpression{e.list("salesLineList", "sales_line_list", "SalesLineList")}
}
func (e *StockItemSalesLineListExpression) First() *SalesLineExpression {
	value, path, failure := e.item(0, true)
	return NewSalesLineExpression(value, path, failure)
}
func (e *StockItemSalesLineListExpression) Get(index int) *SalesLineExpression {
	value, path, failure := e.item(index, false)
	return NewSalesLineExpression(value, path, failure)
}

type SalesChannelExpression struct { entityExpression }
func NewSalesChannelExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *SalesChannelExpression {
	return &SalesChannelExpression{newEntityExpression(value, path, err)}
}
func (e *SalesChannelExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *SalesChannelExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesChannelExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesChannelExpression) Code() *ValueExpression[string] {
	raw, present, failure := e.scalar("code", "code", "Code")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesChannelExpression) Color() *ValueExpression[string] {
	raw, present, failure := e.scalar("color", "color", "Color")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesChannelExpression) DisplayOrder() *ValueExpression[decimal.Decimal] {
	raw, present, failure := e.scalar("display_order", "display_order", "DisplayOrder")
	if failure != nil { return notLoadedExpression[decimal.Decimal](failure) }
	if !present || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *SalesChannelExpression) Progress() *ValueExpression[decimal.Decimal] {
	raw, present, failure := e.scalar("progress", "progress", "Progress")
	if failure != nil { return notLoadedExpression[decimal.Decimal](failure) }
	if !present || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *SalesChannelExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesChannelExpression) RetailGroup() *RetailGroupExpression {
	value, path, failure := e.relation("retailGroupEntity", "retail_group", "RetailGroup")
	return NewRetailGroupExpression(value, path, failure)
}
func (e *SalesChannelExpression) RetailGroupId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("retail_group_id", "retail_group", "RetailGroupId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type SalesChannelSalesOrderListExpression struct { listExpression }
func (e *SalesChannelExpression) SalesOrderList() *SalesChannelSalesOrderListExpression {
	return &SalesChannelSalesOrderListExpression{e.list("salesOrderList", "sales_order_list", "SalesOrderList")}
}
func (e *SalesChannelSalesOrderListExpression) First() *SalesOrderExpression {
	value, path, failure := e.item(0, true)
	return NewSalesOrderExpression(value, path, failure)
}
func (e *SalesChannelSalesOrderListExpression) Get(index int) *SalesOrderExpression {
	value, path, failure := e.item(index, false)
	return NewSalesOrderExpression(value, path, failure)
}

type OrderStatusExpression struct { entityExpression }
func NewOrderStatusExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *OrderStatusExpression {
	return &OrderStatusExpression{newEntityExpression(value, path, err)}
}
func (e *OrderStatusExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *OrderStatusExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *OrderStatusExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *OrderStatusExpression) Code() *ValueExpression[string] {
	raw, present, failure := e.scalar("code", "code", "Code")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *OrderStatusExpression) Color() *ValueExpression[string] {
	raw, present, failure := e.scalar("color", "color", "Color")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *OrderStatusExpression) DisplayOrder() *ValueExpression[decimal.Decimal] {
	raw, present, failure := e.scalar("display_order", "display_order", "DisplayOrder")
	if failure != nil { return notLoadedExpression[decimal.Decimal](failure) }
	if !present || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *OrderStatusExpression) Progress() *ValueExpression[decimal.Decimal] {
	raw, present, failure := e.scalar("progress", "progress", "Progress")
	if failure != nil { return notLoadedExpression[decimal.Decimal](failure) }
	if !present || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *OrderStatusExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *OrderStatusExpression) RetailGroup() *RetailGroupExpression {
	value, path, failure := e.relation("retailGroupEntity", "retail_group", "RetailGroup")
	return NewRetailGroupExpression(value, path, failure)
}
func (e *OrderStatusExpression) RetailGroupId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("retail_group_id", "retail_group", "RetailGroupId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type OrderStatusSalesOrderListExpression struct { listExpression }
func (e *OrderStatusExpression) SalesOrderList() *OrderStatusSalesOrderListExpression {
	return &OrderStatusSalesOrderListExpression{e.list("salesOrderList", "sales_order_list", "SalesOrderList")}
}
func (e *OrderStatusSalesOrderListExpression) First() *SalesOrderExpression {
	value, path, failure := e.item(0, true)
	return NewSalesOrderExpression(value, path, failure)
}
func (e *OrderStatusSalesOrderListExpression) Get(index int) *SalesOrderExpression {
	value, path, failure := e.item(index, false)
	return NewSalesOrderExpression(value, path, failure)
}

type SalesOrderExpression struct { entityExpression }
func NewSalesOrderExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *SalesOrderExpression {
	return &SalesOrderExpression{newEntityExpression(value, path, err)}
}
func (e *SalesOrderExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *SalesOrderExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) OrderNumber() *ValueExpression[string] {
	raw, present, failure := e.scalar("order_number", "order_number", "OrderNumber")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) BusinessDate() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("business_date", "business_date", "BusinessDate")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryDate(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) CurrencyCode() *ValueExpression[string] {
	raw, present, failure := e.scalar("currency_code", "currency_code", "CurrencyCode")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) TotalMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("total_minor", "total_minor", "TotalMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Order", "total_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) CostMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("cost_minor", "cost_minor", "CostMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Order", "cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesOrderExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesOrderExpression) RetailStore() *RetailStoreExpression {
	value, path, failure := e.relation("retailStoreEntity", "retail_store", "RetailStore")
	return NewRetailStoreExpression(value, path, failure)
}
func (e *SalesOrderExpression) RetailStoreId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("retail_store_id", "retail_store", "RetailStoreId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}

func (e *SalesOrderExpression) MemberAccount() *MemberAccountExpression {
	value, path, failure := e.relation("memberAccountEntity", "member_account", "MemberAccount")
	return NewMemberAccountExpression(value, path, failure)
}
func (e *SalesOrderExpression) MemberAccountId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("member_account_id", "member_account", "MemberAccountId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}

func (e *SalesOrderExpression) SalesChannel() *SalesChannelExpression {
	value, path, failure := e.relation("salesChannelEntity", "sales_channel", "SalesChannel")
	return NewSalesChannelExpression(value, path, failure)
}
func (e *SalesOrderExpression) SalesChannelId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("sales_channel_id", "sales_channel", "SalesChannelId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}

func (e *SalesOrderExpression) OrderStatus() *OrderStatusExpression {
	value, path, failure := e.relation("orderStatusEntity", "order_status", "OrderStatus")
	return NewOrderStatusExpression(value, path, failure)
}
func (e *SalesOrderExpression) OrderStatusId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("order_status_id", "order_status", "OrderStatusId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type SalesOrderSalesLineListExpression struct { listExpression }
func (e *SalesOrderExpression) SalesLineList() *SalesOrderSalesLineListExpression {
	return &SalesOrderSalesLineListExpression{e.list("salesLineList", "sales_line_list", "SalesLineList")}
}
func (e *SalesOrderSalesLineListExpression) First() *SalesLineExpression {
	value, path, failure := e.item(0, true)
	return NewSalesLineExpression(value, path, failure)
}
func (e *SalesOrderSalesLineListExpression) Get(index int) *SalesLineExpression {
	value, path, failure := e.item(index, false)
	return NewSalesLineExpression(value, path, failure)
}

type SalesLineExpression struct { entityExpression }
func NewSalesLineExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *SalesLineExpression {
	return &SalesLineExpression{newEntityExpression(value, path, err)}
}
func (e *SalesLineExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *SalesLineExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) Quantity() *ValueExpression[int64] {
	raw, present, failure := e.scalar("quantity", "quantity", "Quantity")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "quantity", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) UnitPriceMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("unit_price_minor", "unit_price_minor", "UnitPriceMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "unit_price_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) DiscountMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("discount_minor", "discount_minor", "DiscountMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "discount_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) LineAmountMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("line_amount_minor", "line_amount_minor", "LineAmountMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "line_amount_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) UnitCostMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("unit_cost_minor", "unit_cost_minor", "UnitCostMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "unit_cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesLineExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesLineExpression) SalesOrder() *SalesOrderExpression {
	value, path, failure := e.relation("salesOrderEntity", "sales_order", "SalesOrder")
	return NewSalesOrderExpression(value, path, failure)
}
func (e *SalesLineExpression) SalesOrderId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("sales_order_id", "sales_order", "SalesOrderId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}

func (e *SalesLineExpression) StockItem() *StockItemExpression {
	value, path, failure := e.relation("stockItemEntity", "stock_item", "StockItem")
	return NewStockItemExpression(value, path, failure)
}
func (e *SalesLineExpression) StockItemId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("stock_item_id", "stock_item", "StockItemId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type SalesLineReturnCreditListExpression struct { listExpression }
func (e *SalesLineExpression) ReturnCreditList() *SalesLineReturnCreditListExpression {
	return &SalesLineReturnCreditListExpression{e.list("returnCreditList", "return_credit_list", "ReturnCreditList")}
}
func (e *SalesLineReturnCreditListExpression) First() *ReturnCreditExpression {
	value, path, failure := e.item(0, true)
	return NewReturnCreditExpression(value, path, failure)
}
func (e *SalesLineReturnCreditListExpression) Get(index int) *ReturnCreditExpression {
	value, path, failure := e.item(index, false)
	return NewReturnCreditExpression(value, path, failure)
}

type RefundStatusExpression struct { entityExpression }
func NewRefundStatusExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *RefundStatusExpression {
	return &RefundStatusExpression{newEntityExpression(value, path, err)}
}
func (e *RefundStatusExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *RefundStatusExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *RefundStatusExpression) Name() *ValueExpression[string] {
	raw, present, failure := e.scalar("name", "name", "Name")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RefundStatusExpression) Code() *ValueExpression[string] {
	raw, present, failure := e.scalar("code", "code", "Code")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RefundStatusExpression) Color() *ValueExpression[string] {
	raw, present, failure := e.scalar("color", "color", "Color")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RefundStatusExpression) DisplayOrder() *ValueExpression[decimal.Decimal] {
	raw, present, failure := e.scalar("display_order", "display_order", "DisplayOrder")
	if failure != nil { return notLoadedExpression[decimal.Decimal](failure) }
	if !present || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *RefundStatusExpression) Progress() *ValueExpression[decimal.Decimal] {
	raw, present, failure := e.scalar("progress", "progress", "Progress")
	if failure != nil { return notLoadedExpression[decimal.Decimal](failure) }
	if !present || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *RefundStatusExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *RefundStatusExpression) RetailGroup() *RetailGroupExpression {
	value, path, failure := e.relation("retailGroupEntity", "retail_group", "RetailGroup")
	return NewRetailGroupExpression(value, path, failure)
}
func (e *RefundStatusExpression) RetailGroupId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("retail_group_id", "retail_group", "RetailGroupId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
type RefundStatusReturnCreditListExpression struct { listExpression }
func (e *RefundStatusExpression) ReturnCreditList() *RefundStatusReturnCreditListExpression {
	return &RefundStatusReturnCreditListExpression{e.list("returnCreditList", "return_credit_list", "ReturnCreditList")}
}
func (e *RefundStatusReturnCreditListExpression) First() *ReturnCreditExpression {
	value, path, failure := e.item(0, true)
	return NewReturnCreditExpression(value, path, failure)
}
func (e *RefundStatusReturnCreditListExpression) Get(index int) *ReturnCreditExpression {
	value, path, failure := e.item(index, false)
	return NewReturnCreditExpression(value, path, failure)
}

type ReturnCreditExpression struct { entityExpression }
func NewReturnCreditExpression(value core.Entity, path runtime.ExpressionPath, err *runtime.NotLoadedError) *ReturnCreditExpression {
	return &ReturnCreditExpression{newEntityExpression(value, path, err)}
}
func (e *ReturnCreditExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	if e.value == nil { return nil, false }
	return e.value.IntoRecord(), true
}
func (e *ReturnCreditExpression) Id() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("id", "id", "Id")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) CreditNumber() *ValueExpression[string] {
	raw, present, failure := e.scalar("credit_number", "credit_number", "CreditNumber")
	if failure != nil { return notLoadedExpression[string](failure) }
	if !present || raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) CreditDate() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("credit_date", "credit_date", "CreditDate")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryDate(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) ReturnedUnits() *ValueExpression[int64] {
	raw, present, failure := e.scalar("returned_units", "returned_units", "ReturnedUnits")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Return Credit", "returned_units", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) RefundMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("refund_minor", "refund_minor", "RefundMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Return Credit", "refund_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) RecoveredCostMinor() *ValueExpression[int64] {
	raw, present, failure := e.scalar("recovered_cost_minor", "recovered_cost_minor", "RecoveredCostMinor")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Return Credit", "recovered_cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) CreateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("create_time", "create_time", "CreateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) UpdateTime() *ValueExpression[time.Time] {
	raw, present, failure := e.scalar("update_time", "update_time", "UpdateTime")
	if failure != nil { return notLoadedExpression[time.Time](failure) }
	if !present || raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *ReturnCreditExpression) Version() *ValueExpression[int64] {
	raw, present, failure := e.scalar("version", "version", "Version")
	if failure != nil { return notLoadedExpression[int64](failure) }
	if !present || raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *ReturnCreditExpression) SalesLine() *SalesLineExpression {
	value, path, failure := e.relation("salesLineEntity", "sales_line", "SalesLine")
	return NewSalesLineExpression(value, path, failure)
}
func (e *ReturnCreditExpression) SalesLineId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("sales_line_id", "sales_line", "SalesLineId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}

func (e *ReturnCreditExpression) RefundStatus() *RefundStatusExpression {
	value, path, failure := e.relation("refundStatusEntity", "refund_status", "RefundStatus")
	return NewRefundStatusExpression(value, path, failure)
}
func (e *ReturnCreditExpression) RefundStatusId() *ValueExpression[uint64] {
	raw, present, failure := e.scalar("refund_status_id", "refund_status", "RefundStatusId")
	if failure != nil { return notLoadedExpression[uint64](failure) }
	if !present || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object { if id, found := record["id"]; found { raw = id } }
	}
	value, valid := raw.TryU64()
	if !valid { return missingExpression[uint64]() }
	return valueExpression(value)
}
