package return_credit

import (
	"time"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/core"
	"retail-insight-service-core-workspace/lib/internal/expressiongraph"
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

type ReturnCreditExpression struct {
	value *ReturnCredit
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func NewReturnCreditExpression(value *ReturnCredit) *ReturnCreditExpression {
	return &ReturnCreditExpression{value: value, root: "ReturnCredit",
		path:runtime.NewExpressionPath("E.ReturnCredit(<root>)", runtime.JsonFieldNamingProfile("camelCase"))}
}

// WithExpressionPath is the cross-package generated traversal carrier, not an I/O API.
func (e *ReturnCreditExpression) WithExpressionPath(path runtime.ExpressionPath, err *runtime.NotLoadedError) *ReturnCreditExpression {
	next := *e
	next.path, next.err = path, err
	return &next
}

func (e *ReturnCreditExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	return valueExpression(e.value.Id())
}

func (e *ReturnCreditExpression) CreditNumber() *ValueExpression[string] {
	path := e.path.Member("credit_number", "CreditNumber")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("credit_number") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "credit_number")) }
	raw, ok := e.value.Base().GetDynamic("credit_number")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.CreditNumber())
}

func (e *ReturnCreditExpression) CreditDate() *ValueExpression[time.Time] {
	path := e.path.Member("credit_date", "CreditDate")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("credit_date") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "credit_date")) }
	raw, ok := e.value.Base().GetDynamic("credit_date")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.CreditDate())
}

func (e *ReturnCreditExpression) ReturnedUnits() *ValueExpression[int64] {
	path := e.path.Member("returned_units", "ReturnedUnits")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("returned_units") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "returned_units")) }
	raw, ok := e.value.Base().GetDynamic("returned_units")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Return Credit", "returned_units", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.ReturnedUnits())
}

func (e *ReturnCreditExpression) RefundMinor() *ValueExpression[int64] {
	path := e.path.Member("refund_minor", "RefundMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("refund_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "refund_minor")) }
	raw, ok := e.value.Base().GetDynamic("refund_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Return Credit", "refund_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.RefundMinor())
}

func (e *ReturnCreditExpression) RecoveredCostMinor() *ValueExpression[int64] {
	path := e.path.Member("recovered_cost_minor", "RecoveredCostMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("recovered_cost_minor") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "recovered_cost_minor")) }
	raw, ok := e.value.Base().GetDynamic("recovered_cost_minor")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Return Credit", "recovered_cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.RecoveredCostMinor())
}

func (e *ReturnCreditExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("create_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	raw, ok := e.value.Base().GetDynamic("create_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.CreateTime())
}

func (e *ReturnCreditExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("update_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	raw, ok := e.value.Base().GetDynamic("update_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.UpdateTime())
}

func (e *ReturnCreditExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("version") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	return valueExpression(e.value.Version())
}
type SalesLineRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesLineRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *SalesLineRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) Quantity() *ValueExpression[int64] {
	path := e.path.Member("quantity", "Quantity")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["quantity"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "quantity")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "quantity", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) UnitPriceMinor() *ValueExpression[int64] {
	path := e.path.Member("unit_price_minor", "UnitPriceMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["unit_price_minor"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "unit_price_minor")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "unit_price_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) DiscountMinor() *ValueExpression[int64] {
	path := e.path.Member("discount_minor", "DiscountMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["discount_minor"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "discount_minor")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "discount_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) LineAmountMinor() *ValueExpression[int64] {
	path := e.path.Member("line_amount_minor", "LineAmountMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["line_amount_minor"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "line_amount_minor")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "line_amount_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) UnitCostMinor() *ValueExpression[int64] {
	path := e.path.Member("unit_cost_minor", "UnitCostMinor")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["unit_cost_minor"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "unit_cost_minor")) }
	if raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Sales Line", "unit_cost_minor", raw); err != nil { return invalidExpression[int64](err) }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesLineRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesLineRelationExpression) SalesOrder() *expressiongraph.SalesOrderExpression {
	return expressiongraph.NewSalesLineExpression(e.entity, e.path, e.err).SalesOrder()
}
func (e *SalesLineRelationExpression) SalesOrderId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesLineExpression(e.entity, e.path, e.err).SalesOrderId()
}

func (e *SalesLineRelationExpression) StockItem() *expressiongraph.StockItemExpression {
	return expressiongraph.NewSalesLineExpression(e.entity, e.path, e.err).StockItem()
}
func (e *SalesLineRelationExpression) StockItemId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesLineExpression(e.entity, e.path, e.err).StockItemId()
}
func (e *SalesLineRelationExpression) ReturnCreditList() *expressiongraph.SalesLineReturnCreditListExpression {
	return expressiongraph.NewSalesLineExpression(e.entity, e.path, e.err).ReturnCreditList()
}

func (e *ReturnCreditExpression) SalesLineId() *ValueExpression[uint64] {
	path := e.path.Member("sales_line", "SalesLineId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("sales_line_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "sales_line")) }
	raw, ok := e.value.Base().GetDynamic("sales_line_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.SalesLineId())
}

func (e *ReturnCreditExpression) SalesLine() *SalesLineRelationExpression {
	path := e.path.Member("sales_line", "SalesLine")
	if e.err != nil { return &SalesLineRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &SalesLineRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("salesLineEntity") { return &SalesLineRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "sales_line")} }
	related, ok := e.value.RelationEntity("salesLineEntity")
	if !ok || related == nil { return &SalesLineRelationExpression{root:e.root,path:path} }
	return &SalesLineRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}

type RefundStatusRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *RefundStatusRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *RefundStatusRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *RefundStatusRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RefundStatusRelationExpression) Code() *ValueExpression[string] {
	path := e.path.Member("code", "Code")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RefundStatusRelationExpression) Color() *ValueExpression[string] {
	path := e.path.Member("color", "Color")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["color"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "color")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RefundStatusRelationExpression) DisplayOrder() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("display_order", "DisplayOrder")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	raw, ok := e.value["display_order"]
	if !ok { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "display_order")) }
	if raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *RefundStatusRelationExpression) Progress() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("progress", "Progress")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	raw, ok := e.value["progress"]
	if !ok { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "progress")) }
	if raw.IsNull() { return missingExpression[decimal.Decimal]() }
	value, valid := raw.TryDecimal(); if !valid { return missingExpression[decimal.Decimal]() }
		return valueExpression(value)
}

func (e *RefundStatusRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *RefundStatusRelationExpression) RetailGroup() *expressiongraph.RetailGroupExpression {
	return expressiongraph.NewRefundStatusExpression(e.entity, e.path, e.err).RetailGroup()
}
func (e *RefundStatusRelationExpression) RetailGroupId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewRefundStatusExpression(e.entity, e.path, e.err).RetailGroupId()
}
func (e *RefundStatusRelationExpression) ReturnCreditList() *expressiongraph.RefundStatusReturnCreditListExpression {
	return expressiongraph.NewRefundStatusExpression(e.entity, e.path, e.err).ReturnCreditList()
}

func (e *ReturnCreditExpression) RefundStatusId() *ValueExpression[uint64] {
	path := e.path.Member("refund_status", "RefundStatusId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("refund_status_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "refund_status")) }
	raw, ok := e.value.Base().GetDynamic("refund_status_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.RefundStatusId())
}

func (e *ReturnCreditExpression) RefundStatus() *RefundStatusRelationExpression {
	path := e.path.Member("refund_status", "RefundStatus")
	if e.err != nil { return &RefundStatusRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &RefundStatusRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("refundStatusEntity") { return &RefundStatusRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "refund_status")} }
	related, ok := e.value.RelationEntity("refundStatusEntity")
	if !ok || related == nil { return &RefundStatusRelationExpression{root:e.root,path:path} }
	return &RefundStatusRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}

// Generated graph adapters expose loaded state only; no context or provider is available.
func (e *ReturnCredit) TeaqlExpressionRelationLoaded(name string) bool {
	return e.isRelationLoaded(name)
}
func (e *ReturnCredit) TeaqlExpressionListSize(name string) (int, bool) {
	switch name {
	default: return 0, false
	}
}
func (e *ReturnCredit) TeaqlExpressionListItem(name string, index int) core.Entity {
	switch name {
	default: return nil
	}
}
