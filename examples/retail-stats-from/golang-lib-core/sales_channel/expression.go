package sales_channel

import (
	"time"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/core"
	"retail-insight-service-core-workspace/lib/internal/expressiongraph"
	"retail-insight-service-core-workspace/lib/sales_order"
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

type SalesChannelExpression struct {
	value *SalesChannel
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func NewSalesChannelExpression(value *SalesChannel) *SalesChannelExpression {
	return &SalesChannelExpression{value: value, root: "SalesChannel",
		path:runtime.NewExpressionPath("E.SalesChannel(<root>)", runtime.JsonFieldNamingProfile("camelCase"))}
}

// WithExpressionPath is the cross-package generated traversal carrier, not an I/O API.
func (e *SalesChannelExpression) WithExpressionPath(path runtime.ExpressionPath, err *runtime.NotLoadedError) *SalesChannelExpression {
	next := *e
	next.path, next.err = path, err
	return &next
}

func (e *SalesChannelExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	return valueExpression(e.value.Id())
}

func (e *SalesChannelExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("name") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	raw, ok := e.value.Base().GetDynamic("name")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.Name())
}

func (e *SalesChannelExpression) Code() *ValueExpression[string] {
	path := e.path.Member("code", "Code")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("code") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "code")) }
	raw, ok := e.value.Base().GetDynamic("code")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.Code())
}

func (e *SalesChannelExpression) Color() *ValueExpression[string] {
	path := e.path.Member("color", "Color")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("color") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "color")) }
	raw, ok := e.value.Base().GetDynamic("color")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.Color())
}

func (e *SalesChannelExpression) DisplayOrder() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("display_order", "DisplayOrder")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	if !e.value.IsLoaded("display_order") { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "display_order")) }
	raw, ok := e.value.Base().GetDynamic("display_order")
		if !ok || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	return valueExpression(e.value.DisplayOrder())
}

func (e *SalesChannelExpression) Progress() *ValueExpression[decimal.Decimal] {
	path := e.path.Member("progress", "Progress")
	if e.err != nil { return notLoadedExpression[decimal.Decimal](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[decimal.Decimal]() }
	if !e.value.IsLoaded("progress") { return notLoadedExpression[decimal.Decimal](runtime.NewNotLoadedError(path.MarkMissing(), "progress")) }
	raw, ok := e.value.Base().GetDynamic("progress")
		if !ok || raw.IsNull() { return missingExpression[decimal.Decimal]() }
	return valueExpression(e.value.Progress())
}

func (e *SalesChannelExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("version") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	return valueExpression(e.value.Version())
}
type RetailGroupRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *RetailGroupRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *RetailGroupRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *RetailGroupRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *RetailGroupRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailGroupRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *RetailGroupRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *RetailGroupRelationExpression) SalesRegionList() *expressiongraph.RetailGroupSalesRegionListExpression {
	return expressiongraph.NewRetailGroupExpression(e.entity, e.path, e.err).SalesRegionList()
}

func (e *RetailGroupRelationExpression) MemberAccountList() *expressiongraph.RetailGroupMemberAccountListExpression {
	return expressiongraph.NewRetailGroupExpression(e.entity, e.path, e.err).MemberAccountList()
}

func (e *RetailGroupRelationExpression) ProductCategoryList() *expressiongraph.RetailGroupProductCategoryListExpression {
	return expressiongraph.NewRetailGroupExpression(e.entity, e.path, e.err).ProductCategoryList()
}

func (e *RetailGroupRelationExpression) SalesChannelList() *expressiongraph.RetailGroupSalesChannelListExpression {
	return expressiongraph.NewRetailGroupExpression(e.entity, e.path, e.err).SalesChannelList()
}

func (e *RetailGroupRelationExpression) OrderStatusList() *expressiongraph.RetailGroupOrderStatusListExpression {
	return expressiongraph.NewRetailGroupExpression(e.entity, e.path, e.err).OrderStatusList()
}

func (e *RetailGroupRelationExpression) RefundStatusList() *expressiongraph.RetailGroupRefundStatusListExpression {
	return expressiongraph.NewRetailGroupExpression(e.entity, e.path, e.err).RefundStatusList()
}

func (e *SalesChannelExpression) RetailGroupId() *ValueExpression[uint64] {
	path := e.path.Member("retail_group", "RetailGroupId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("retail_group_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "retail_group")) }
	raw, ok := e.value.Base().GetDynamic("retail_group_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.RetailGroupId())
}

func (e *SalesChannelExpression) RetailGroup() *RetailGroupRelationExpression {
	path := e.path.Member("retail_group", "RetailGroup")
	if e.err != nil { return &RetailGroupRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &RetailGroupRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("retailGroupEntity") { return &RetailGroupRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "retail_group")} }
	related, ok := e.value.RelationEntity("retailGroupEntity")
	if !ok || related == nil { return &RetailGroupRelationExpression{root:e.root,path:path} }
	return &RetailGroupRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
}
type SalesOrderListExpression struct {
	value *SalesOrderList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesOrderListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *SalesOrderListExpression) First() *sales_order.SalesOrderExpression {
	return e.item(0, true)
}

func (e *SalesOrderListExpression) Get(index int) *sales_order.SalesOrderExpression {
	return e.item(index, false)
}

func (e *SalesOrderListExpression) item(index int, first bool) *sales_order.SalesOrderExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *sales_order.SalesOrder
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return sales_order.NewSalesOrderExpression(value).WithExpressionPath(path, failure)
}

func (e *SalesChannelExpression) SalesOrderList() *SalesOrderListExpression {
	path := e.path.Member("sales_order_list", "SalesOrderList")
	if e.err != nil { return &SalesOrderListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &SalesOrderListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("salesOrderList") { return &SalesOrderListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "sales_order_list"), root:e.root, path:path} }
	return &SalesOrderListExpression{value: e.value.SalesOrderList(), root: e.root, path:path}
}

// Generated graph adapters expose loaded state only; no context or provider is available.
func (e *SalesChannel) TeaqlExpressionRelationLoaded(name string) bool {
	return e.isRelationLoaded(name)
}
func (e *SalesChannel) TeaqlExpressionListSize(name string) (int, bool) {
	switch name {
	case "salesOrderList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.SalesOrderList().Items()), true
	default: return 0, false
	}
}
func (e *SalesChannel) TeaqlExpressionListItem(name string, index int) core.Entity {
	switch name {
	case "salesOrderList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.SalesOrderList().Items()) { return nil }
		return e.SalesOrderList().Items()[index]
	default: return nil
	}
}
