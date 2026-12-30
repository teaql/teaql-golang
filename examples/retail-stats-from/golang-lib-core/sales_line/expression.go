package sales_line

import (
	"time"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/core"
	"retail-insight-service-core-workspace/lib/internal/expressiongraph"
	"retail-insight-service-core-workspace/lib/return_credit"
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

type SalesLineExpression struct {
	value *SalesLine
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func NewSalesLineExpression(value *SalesLine) *SalesLineExpression {
	return &SalesLineExpression{value: value, root: "SalesLine",
		path:runtime.NewExpressionPath("E.SalesLine(<root>)", runtime.JsonFieldNamingProfile("camelCase"))}
}

// WithExpressionPath is the cross-package generated traversal carrier, not an I/O API.
func (e *SalesLineExpression) WithExpressionPath(path runtime.ExpressionPath, err *runtime.NotLoadedError) *SalesLineExpression {
	next := *e
	next.path, next.err = path, err
	return &next
}

func (e *SalesLineExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	return valueExpression(e.value.Id())
}

func (e *SalesLineExpression) Quantity() *ValueExpression[int64] {
	path := e.path.Member("quantity", "Quantity")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("quantity") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "quantity")) }
	raw, ok := e.value.Base().GetDynamic("quantity")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "quantity", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.Quantity())
}

func (e *SalesLineExpression) UnitPriceMinor() *ValueExpression[int64] {
	path := e.path.Member("unit_price_minor", "UnitPriceMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("unit_price_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "unit_price_minor")) }
	raw, ok := e.value.Base().GetDynamic("unit_price_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "unit_price_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.UnitPriceMinor())
}

func (e *SalesLineExpression) DiscountMinor() *ValueExpression[int64] {
	path := e.path.Member("discount_minor", "DiscountMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("discount_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "discount_minor")) }
	raw, ok := e.value.Base().GetDynamic("discount_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "discount_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.DiscountMinor())
}

func (e *SalesLineExpression) LineAmountMinor() *ValueExpression[int64] {
	path := e.path.Member("line_amount_minor", "LineAmountMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("line_amount_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "line_amount_minor")) }
	raw, ok := e.value.Base().GetDynamic("line_amount_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "line_amount_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.LineAmountMinor())
}

func (e *SalesLineExpression) UnitCostMinor() *ValueExpression[int64] {
	path := e.path.Member("unit_cost_minor", "UnitCostMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("unit_cost_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "unit_cost_minor")) }
	raw, ok := e.value.Base().GetDynamic("unit_cost_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "unit_cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.UnitCostMinor())
}

func (e *SalesLineExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("create_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	raw, ok := e.value.Base().GetDynamic("create_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.CreateTime())
}

func (e *SalesLineExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("update_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	raw, ok := e.value.Base().GetDynamic("update_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.UpdateTime())
}

func (e *SalesLineExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("version") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	return valueExpression(e.value.Version())
}
type SalesOrderRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesOrderRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *SalesOrderRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) OrderNumber() *ValueExpression[string] {
	path := e.path.Member("order_number", "OrderNumber")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["order_number"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "order_number")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) BusinessDate() *ValueExpression[time.Time] {
	path := e.path.Member("business_date", "BusinessDate")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["business_date"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "business_date")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryDate(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) CurrencyCode() *ValueExpression[string] {
	path := e.path.Member("currency_code", "CurrencyCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["currency_code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "currency_code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) TotalMinor() *ValueExpression[int64] {
	path := e.path.Member("total_minor", "TotalMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["total_minor"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "total_minor")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Order", "total_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) CostMinor() *ValueExpression[int64] {
	path := e.path.Member("cost_minor", "CostMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["cost_minor"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "cost_minor")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Order", "cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesOrderRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesOrderRelationExpression) RetailStore() *expressiongraph.RetailStoreExpression {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).RetailStore()
}
func (e *SalesOrderRelationExpression) RetailStoreId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).RetailStoreId()
}

func (e *SalesOrderRelationExpression) MemberAccount() *expressiongraph.MemberAccountExpression {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).MemberAccount()
}
func (e *SalesOrderRelationExpression) MemberAccountId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).MemberAccountId()
}

func (e *SalesOrderRelationExpression) SalesChannel() *expressiongraph.SalesChannelExpression {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).SalesChannel()
}
func (e *SalesOrderRelationExpression) SalesChannelId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).SalesChannelId()
}

func (e *SalesOrderRelationExpression) OrderStatus() *expressiongraph.OrderStatusExpression {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).OrderStatus()
}
func (e *SalesOrderRelationExpression) OrderStatusId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).OrderStatusId()
}
func (e *SalesOrderRelationExpression) SalesLineList() *expressiongraph.SalesOrderSalesLineListExpression {
	return expressiongraph.NewSalesOrderExpression(e.entity, e.path, e.err).SalesLineList()
}

func (e *SalesLineExpression) SalesOrderId() *ValueExpression[uint64] {
	path := e.path.Member("sales_order", "SalesOrderId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("sales_order_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "sales_order")) }
	raw, ok := e.value.Base().GetDynamic("sales_order_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.SalesOrderId())
}

func (e *SalesLineExpression) SalesOrder() *SalesOrderRelationExpression {
	path := e.path.Member("sales_order", "SalesOrder")
	if e.err != nil { return &SalesOrderRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &SalesOrderRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("salesOrderEntity") { return &SalesOrderRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "sales_order")} }
	related, ok := e.value.RelationEntity("salesOrderEntity")
	if !ok || related == nil { return &SalesOrderRelationExpression{root:e.root,path:path} }
	return &SalesOrderRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}

type StockItemRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *StockItemRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *StockItemRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *StockItemRelationExpression) SkuCode() *ValueExpression[string] {
	path := e.path.Member("sku_code", "SkuCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["sku_code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "sku_code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *StockItemRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *StockItemRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *StockItemRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *StockItemRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *StockItemRelationExpression) ProductCategory() *expressiongraph.ProductCategoryExpression {
	return expressiongraph.NewStockItemExpression(e.entity, e.path, e.err).ProductCategory()
}
func (e *StockItemRelationExpression) ProductCategoryId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewStockItemExpression(e.entity, e.path, e.err).ProductCategoryId()
}
func (e *StockItemRelationExpression) SalesLineList() *expressiongraph.StockItemSalesLineListExpression {
	return expressiongraph.NewStockItemExpression(e.entity, e.path, e.err).SalesLineList()
}

func (e *SalesLineExpression) StockItemId() *ValueExpression[uint64] {
	path := e.path.Member("stock_item", "StockItemId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("stock_item_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "stock_item")) }
	raw, ok := e.value.Base().GetDynamic("stock_item_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.StockItemId())
}

func (e *SalesLineExpression) StockItem() *StockItemRelationExpression {
	path := e.path.Member("stock_item", "StockItem")
	if e.err != nil { return &StockItemRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &StockItemRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("stockItemEntity") { return &StockItemRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "stock_item")} }
	related, ok := e.value.RelationEntity("stockItemEntity")
	if !ok || related == nil { return &StockItemRelationExpression{root:e.root,path:path} }
	return &StockItemRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}
type ReturnCreditListExpression struct {
	value *ReturnCreditList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *ReturnCreditListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *ReturnCreditListExpression) First() *return_credit.ReturnCreditExpression {
	return e.item(0, true)
}

func (e *ReturnCreditListExpression) Get(index int) *return_credit.ReturnCreditExpression {
	return e.item(index, false)
}

func (e *ReturnCreditListExpression) item(index int, first bool) *return_credit.ReturnCreditExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *return_credit.ReturnCredit
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return return_credit.NewReturnCreditExpression(value).WithExpressionPath(path, failure)
}

func (e *SalesLineExpression) ReturnCreditList() *ReturnCreditListExpression {
	path := e.path.Member("return_credit_list", "ReturnCreditList")
	if e.err != nil { return &ReturnCreditListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &ReturnCreditListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("returnCreditList") { return &ReturnCreditListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "return_credit_list"), root:e.root, path:path} }
	return &ReturnCreditListExpression{value: e.value.ReturnCreditList(), root: e.root, path:path}
}

// Generated graph adapters expose loaded state only; no context or provider is available.
func (e *SalesLine) TeaqlExpressionRelationLoaded(name string) bool {
	return e.isRelationLoaded(name)
}
func (e *SalesLine) TeaqlExpressionListSize(name string) (int, bool) {
	switch name {
	case "returnCreditList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.ReturnCreditList().Items()), true
	default: return 0, false
	}
}
func (e *SalesLine) TeaqlExpressionListItem(name string, index int) core.Entity {
	switch name {
	case "returnCreditList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.ReturnCreditList().Items()) { return nil }
		return e.ReturnCreditList().Items()[index]
	default: return nil
	}
}
