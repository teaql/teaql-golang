package sales_order

import (
	"time"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/core"
	"retail-insight-service-core-workspace/lib/internal/expressiongraph"
	"retail-insight-service-core-workspace/lib/sales_line"
)

var _ = time.Time{}
var _ = decimal.Decimal{}
var _ = core.ValNull

type TeaQLNotLoadedError = runtime.NotLoadedError

type ValueExpression[T any] struct {
	value T
	present bool
	err error
}

func valueExpression[T any](value T) *ValueExpression[T] { return &ValueExpression[T]{value: value, present: true} }
func missingExpression[T any]() *ValueExpression[T] { return &ValueExpression[T]{} }
func notLoadedExpression[T any](err *runtime.NotLoadedError) *ValueExpression[T] { return &ValueExpression[T]{err: err} }
func invalidExpression[T any](err error) *ValueExpression[T] { return &ValueExpression[T]{err: err} }

func expressionTerminal(err error, terminal string) error {
	if missing, ok := err.(*runtime.NotLoadedError); ok { return missing.Terminal(terminal) }
	return err
}

func (e *ValueExpression[T]) Eval() (T, bool) {
	if e.err != nil { panic(expressionTerminal(e.err, "Eval()")) }
	return e.value, e.present
}

func (e *ValueExpression[T]) TryEval() (T, bool, error) {
	if e.err != nil { return e.value, false, expressionTerminal(e.err, "TryEval()") }
	return e.value, e.present, nil
}

func (e *ValueExpression[T]) OrElse(fallback T) T {
	if e.err != nil { panic(expressionTerminal(e.err, "OrElse(<fallback>)")) }
	value, present := e.Eval()
	if !present { return fallback }
	return value
}

type SalesOrderExpression struct {
	value *SalesOrder
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func NewSalesOrderExpression(value *SalesOrder) *SalesOrderExpression {
	return &SalesOrderExpression{value: value, root: "SalesOrder",
		path:runtime.NewExpressionPath("E.SalesOrder(<root>)", runtime.JsonFieldNamingProfile("camelCase"))}
}

// WithExpressionPath is the cross-package generated traversal carrier, not an I/O API.
func (e *SalesOrderExpression) WithExpressionPath(path runtime.ExpressionPath, err *runtime.NotLoadedError) *SalesOrderExpression {
	next := *e
	next.path, next.err = path, err
	return &next
}

func (e *SalesOrderExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	return valueExpression(e.value.Id())
}

func (e *SalesOrderExpression) OrderNumber() *ValueExpression[string] {
	path := e.path.Member("order_number", "OrderNumber")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("order_number") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "order_number")) }
	raw, ok := e.value.Base().GetDynamic("order_number")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.OrderNumber())
}

func (e *SalesOrderExpression) BusinessDate() *ValueExpression[time.Time] {
	path := e.path.Member("business_date", "BusinessDate")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("business_date") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "business_date")) }
	raw, ok := e.value.Base().GetDynamic("business_date")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.BusinessDate())
}

func (e *SalesOrderExpression) CurrencyCode() *ValueExpression[string] {
	path := e.path.Member("currency_code", "CurrencyCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("currency_code") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "currency_code")) }
	raw, ok := e.value.Base().GetDynamic("currency_code")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.CurrencyCode())
}

func (e *SalesOrderExpression) TotalMinor() *ValueExpression[int64] {
	path := e.path.Member("total_minor", "TotalMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("total_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "total_minor")) }
	raw, ok := e.value.Base().GetDynamic("total_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Order", "total_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.TotalMinor())
}

func (e *SalesOrderExpression) CostMinor() *ValueExpression[int64] {
	path := e.path.Member("cost_minor", "CostMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("cost_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "cost_minor")) }
	raw, ok := e.value.Base().GetDynamic("cost_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Order", "cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.CostMinor())
}

func (e *SalesOrderExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("create_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	raw, ok := e.value.Base().GetDynamic("create_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.CreateTime())
}

func (e *SalesOrderExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("update_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	raw, ok := e.value.Base().GetDynamic("update_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.UpdateTime())
}

func (e *SalesOrderExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("version") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	return valueExpression(e.value.Version())
}
type RetailStoreRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *RetailStoreRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *RetailStoreRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *RetailStoreRelationExpression) StoreCode() *ValueExpression[string] {
	path := e.path.Member("store_code", "StoreCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["store_code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "store_code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RetailStoreRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RetailStoreRelationExpression) FloorSqm() *ValueExpression[int64] {
	path := e.path.Member("floor_sqm", "FloorSqm")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["floor_sqm"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "floor_sqm")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Retail Store", "floor_sqm", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *RetailStoreRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailStoreRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailStoreRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *RetailStoreRelationExpression) SalesRegion() *expressiongraph.SalesRegionExpression {
	return expressiongraph.NewRetailStoreExpression(e.entity, e.path, e.err).SalesRegion()
}
func (e *RetailStoreRelationExpression) SalesRegionId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewRetailStoreExpression(e.entity, e.path, e.err).SalesRegionId()
}
func (e *RetailStoreRelationExpression) SalesOrderList() *expressiongraph.RetailStoreSalesOrderListExpression {
	return expressiongraph.NewRetailStoreExpression(e.entity, e.path, e.err).SalesOrderList()
}

func (e *SalesOrderExpression) RetailStoreId() *ValueExpression[uint64] {
	path := e.path.Member("retail_store", "RetailStoreId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("retail_store_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "retail_store")) }
	raw, ok := e.value.Base().GetDynamic("retail_store_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.RetailStoreId())
}

func (e *SalesOrderExpression) RetailStore() *RetailStoreRelationExpression {
	path := e.path.Member("retail_store", "RetailStore")
	if e.err != nil { return &RetailStoreRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &RetailStoreRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("retailStoreEntity") { return &RetailStoreRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "retail_store")} }
	related, ok := e.value.RelationEntity("retailStoreEntity")
	if !ok || related == nil { return &RetailStoreRelationExpression{root:e.root,path:path} }
	return &RetailStoreRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}

type MemberAccountRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *MemberAccountRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *MemberAccountRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *MemberAccountRelationExpression) MemberCode() *ValueExpression[string] {
	path := e.path.Member("member_code", "MemberCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["member_code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "member_code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *MemberAccountRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *MemberAccountRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *MemberAccountRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *MemberAccountRelationExpression) RetailGroup() *expressiongraph.RetailGroupExpression {
	return expressiongraph.NewMemberAccountExpression(e.entity, e.path, e.err).RetailGroup()
}
func (e *MemberAccountRelationExpression) RetailGroupId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewMemberAccountExpression(e.entity, e.path, e.err).RetailGroupId()
}
func (e *MemberAccountRelationExpression) SalesOrderList() *expressiongraph.MemberAccountSalesOrderListExpression {
	return expressiongraph.NewMemberAccountExpression(e.entity, e.path, e.err).SalesOrderList()
}

func (e *SalesOrderExpression) MemberAccountId() *ValueExpression[uint64] {
	path := e.path.Member("member_account", "MemberAccountId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("member_account_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "member_account")) }
	raw, ok := e.value.Base().GetDynamic("member_account_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.MemberAccountId())
}

func (e *SalesOrderExpression) MemberAccount() *MemberAccountRelationExpression {
	path := e.path.Member("member_account", "MemberAccount")
	if e.err != nil { return &MemberAccountRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &MemberAccountRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("memberAccountEntity") { return &MemberAccountRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "member_account")} }
	related, ok := e.value.RelationEntity("memberAccountEntity")
	if !ok || related == nil { return &MemberAccountRelationExpression{root:e.root,path:path} }
	return &MemberAccountRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}

type SalesChannelRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesChannelRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *SalesChannelRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesChannelRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesChannelRelationExpression) Code() *ValueExpression[string] {
	path := e.path.Member("code", "Code")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesChannelRelationExpression) Color() *ValueExpression[string] {
	path := e.path.Member("color", "Color")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["color"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "color")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesChannelRelationExpression) DisplayOrder() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("display_order", "DisplayOrder")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	raw, ok := e.value["display_order"]
	if !ok { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "display_order")) }
	if raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *SalesChannelRelationExpression) Progress() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("progress", "Progress")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	raw, ok := e.value["progress"]
	if !ok { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "progress")) }
	if raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *SalesChannelRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesChannelRelationExpression) RetailGroup() *expressiongraph.RetailGroupExpression {
	return expressiongraph.NewSalesChannelExpression(e.entity, e.path, e.err).RetailGroup()
}
func (e *SalesChannelRelationExpression) RetailGroupId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesChannelExpression(e.entity, e.path, e.err).RetailGroupId()
}
func (e *SalesChannelRelationExpression) SalesOrderList() *expressiongraph.SalesChannelSalesOrderListExpression {
	return expressiongraph.NewSalesChannelExpression(e.entity, e.path, e.err).SalesOrderList()
}

func (e *SalesOrderExpression) SalesChannelId() *ValueExpression[uint64] {
	path := e.path.Member("sales_channel", "SalesChannelId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("sales_channel_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "sales_channel")) }
	raw, ok := e.value.Base().GetDynamic("sales_channel_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.SalesChannelId())
}

func (e *SalesOrderExpression) SalesChannel() *SalesChannelRelationExpression {
	path := e.path.Member("sales_channel", "SalesChannel")
	if e.err != nil { return &SalesChannelRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &SalesChannelRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("salesChannelEntity") { return &SalesChannelRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "sales_channel")} }
	related, ok := e.value.RelationEntity("salesChannelEntity")
	if !ok || related == nil { return &SalesChannelRelationExpression{root:e.root,path:path} }
	return &SalesChannelRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}

type OrderStatusRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *OrderStatusRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *OrderStatusRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *OrderStatusRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *OrderStatusRelationExpression) Code() *ValueExpression[string] {
	path := e.path.Member("code", "Code")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *OrderStatusRelationExpression) Color() *ValueExpression[string] {
	path := e.path.Member("color", "Color")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["color"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "color")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *OrderStatusRelationExpression) DisplayOrder() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("display_order", "DisplayOrder")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	raw, ok := e.value["display_order"]
	if !ok { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "display_order")) }
	if raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *OrderStatusRelationExpression) Progress() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("progress", "Progress")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	raw, ok := e.value["progress"]
	if !ok { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "progress")) }
	if raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *OrderStatusRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *OrderStatusRelationExpression) RetailGroup() *expressiongraph.RetailGroupExpression {
	return expressiongraph.NewOrderStatusExpression(e.entity, e.path, e.err).RetailGroup()
}
func (e *OrderStatusRelationExpression) RetailGroupId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewOrderStatusExpression(e.entity, e.path, e.err).RetailGroupId()
}
func (e *OrderStatusRelationExpression) SalesOrderList() *expressiongraph.OrderStatusSalesOrderListExpression {
	return expressiongraph.NewOrderStatusExpression(e.entity, e.path, e.err).SalesOrderList()
}

func (e *SalesOrderExpression) OrderStatusId() *ValueExpression[uint64] {
	path := e.path.Member("order_status", "OrderStatusId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("order_status_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "order_status")) }
	raw, ok := e.value.Base().GetDynamic("order_status_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.OrderStatusId())
}

func (e *SalesOrderExpression) OrderStatus() *OrderStatusRelationExpression {
	path := e.path.Member("order_status", "OrderStatus")
	if e.err != nil { return &OrderStatusRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &OrderStatusRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("orderStatusEntity") { return &OrderStatusRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "order_status")} }
	related, ok := e.value.RelationEntity("orderStatusEntity")
	if !ok || related == nil { return &OrderStatusRelationExpression{root:e.root,path:path} }
	return &OrderStatusRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}
type SalesLineListExpression struct {
	value *SalesLineList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesLineListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *SalesLineListExpression) First() *sales_line.SalesLineExpression {
	return e.item(0, true)
}

func (e *SalesLineListExpression) Get(index int) *sales_line.SalesLineExpression {
	return e.item(index, false)
}

func (e *SalesLineListExpression) item(index int, first bool) *sales_line.SalesLineExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *sales_line.SalesLine
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return sales_line.NewSalesLineExpression(value).WithExpressionPath(path, failure)
}

func (e *SalesOrderExpression) SalesLineList() *SalesLineListExpression {
	path := e.path.Member("sales_line_list", "SalesLineList")
	if e.err != nil { return &SalesLineListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &SalesLineListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("salesLineList") { return &SalesLineListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "sales_line_list"), root:e.root, path:path} }
	return &SalesLineListExpression{value: e.value.SalesLineList(), root: e.root, path:path}
}

// Generated graph adapters expose loaded state only; no context or provider is available.
func (e *SalesOrder) TeaqlExpressionRelationLoaded(name string) bool {
	return e.isRelationLoaded(name)
}
func (e *SalesOrder) TeaqlExpressionListSize(name string) (int, bool) {
	switch name {
	case "salesLineList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.SalesLineList().Items()), true
	default: return 0, false
	}
}
func (e *SalesOrder) TeaqlExpressionListItem(name string, index int) core.Entity {
	switch name {
	case "salesLineList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.SalesLineList().Items()) { return nil }
		return e.SalesLineList().Items()[index]
	default: return nil
	}
}
