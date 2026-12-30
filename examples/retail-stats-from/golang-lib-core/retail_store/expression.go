package retail_store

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

type RetailStoreExpression struct {
	value *RetailStore
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func NewRetailStoreExpression(value *RetailStore) *RetailStoreExpression {
	return &RetailStoreExpression{value: value, root: "RetailStore",
		path:runtime.NewExpressionPath("E.RetailStore(<root>)", runtime.JsonFieldNamingProfile("camelCase"))}
}

// WithExpressionPath is the cross-package generated traversal carrier, not an I/O API.
func (e *RetailStoreExpression) WithExpressionPath(path runtime.ExpressionPath, err *runtime.NotLoadedError) *RetailStoreExpression {
	next := *e
	next.path, next.err = path, err
	return &next
}

func (e *RetailStoreExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	return valueExpression(e.value.Id())
}

func (e *RetailStoreExpression) StoreCode() *ValueExpression[string] {
	path := e.path.Member("store_code", "StoreCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("store_code") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "store_code")) }
	raw, ok := e.value.Base().GetDynamic("store_code")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.StoreCode())
}

func (e *RetailStoreExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("name") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	raw, ok := e.value.Base().GetDynamic("name")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.Name())
}

func (e *RetailStoreExpression) FloorSqm() *ValueExpression[int64] {
	path := e.path.Member("floor_sqm", "FloorSqm")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("floor_sqm") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "floor_sqm")) }
	raw, ok := e.value.Base().GetDynamic("floor_sqm")
		if !ok || raw.IsNull() { return missingExpression[int64]() }
	if err := core.ValidateInteger32("Retail Store", "floor_sqm", raw); err != nil { return invalidExpression[int64](err) }
	return valueExpression(e.value.FloorSqm())
}

func (e *RetailStoreExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("create_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	raw, ok := e.value.Base().GetDynamic("create_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.CreateTime())
}

func (e *RetailStoreExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("update_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	raw, ok := e.value.Base().GetDynamic("update_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.UpdateTime())
}

func (e *RetailStoreExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("version") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	return valueExpression(e.value.Version())
}
type SalesRegionRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesRegionRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *SalesRegionRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *SalesRegionRelationExpression) RegionCode() *ValueExpression[string] {
	path := e.path.Member("region_code", "RegionCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["region_code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "region_code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesRegionRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *SalesRegionRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesRegionRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *SalesRegionRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *SalesRegionRelationExpression) RetailGroup() *expressiongraph.RetailGroupExpression {
	return expressiongraph.NewSalesRegionExpression(e.entity, e.path, e.err).RetailGroup()
}
func (e *SalesRegionRelationExpression) RetailGroupId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewSalesRegionExpression(e.entity, e.path, e.err).RetailGroupId()
}
func (e *SalesRegionRelationExpression) RetailStoreList() *expressiongraph.SalesRegionRetailStoreListExpression {
	return expressiongraph.NewSalesRegionExpression(e.entity, e.path, e.err).RetailStoreList()
}

func (e *RetailStoreExpression) SalesRegionId() *ValueExpression[uint64] {
	path := e.path.Member("sales_region", "SalesRegionId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("sales_region_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "sales_region")) }
	raw, ok := e.value.Base().GetDynamic("sales_region_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.SalesRegionId())
}

func (e *RetailStoreExpression) SalesRegion() *SalesRegionRelationExpression {
	path := e.path.Member("sales_region", "SalesRegion")
	if e.err != nil { return &SalesRegionRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &SalesRegionRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("salesRegionEntity") { return &SalesRegionRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "sales_region")} }
	related, ok := e.value.RelationEntity("salesRegionEntity")
	if !ok || related == nil { return &SalesRegionRelationExpression{root:e.root,path:path} }
	return &SalesRegionRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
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

func (e *RetailStoreExpression) SalesOrderList() *SalesOrderListExpression {
	path := e.path.Member("sales_order_list", "SalesOrderList")
	if e.err != nil { return &SalesOrderListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &SalesOrderListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("salesOrderList") { return &SalesOrderListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "sales_order_list"), root:e.root, path:path} }
	return &SalesOrderListExpression{value: e.value.SalesOrderList(), root: e.root, path:path}
}

// Generated graph adapters expose loaded state only; no context or provider is available.
func (e *RetailStore) TeaqlExpressionRelationLoaded(name string) bool {
	return e.isRelationLoaded(name)
}
func (e *RetailStore) TeaqlExpressionListSize(name string) (int, bool) {
	switch name {
	case "salesOrderList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.SalesOrderList().Items()), true
	default: return 0, false
	}
}
func (e *RetailStore) TeaqlExpressionListItem(name string, index int) core.Entity {
	switch name {
	case "salesOrderList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.SalesOrderList().Items()) { return nil }
		return e.SalesOrderList().Items()[index]
	default: return nil
	}
}
