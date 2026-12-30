package stock_item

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

type StockItemExpression struct {
	value *StockItem
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func NewStockItemExpression(value *StockItem) *StockItemExpression {
	return &StockItemExpression{value: value, root: "StockItem",
		path:runtime.NewExpressionPath("E.StockItem(<root>)", runtime.JsonFieldNamingProfile("camelCase"))}
}

// WithExpressionPath is the cross-package generated traversal carrier, not an I/O API.
func (e *StockItemExpression) WithExpressionPath(path runtime.ExpressionPath, err *runtime.NotLoadedError) *StockItemExpression {
	next := *e
	next.path, next.err = path, err
	return &next
}

func (e *StockItemExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	return valueExpression(e.value.Id())
}

func (e *StockItemExpression) SkuCode() *ValueExpression[string] {
	path := e.path.Member("sku_code", "SkuCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("sku_code") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "sku_code")) }
	raw, ok := e.value.Base().GetDynamic("sku_code")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.SkuCode())
}

func (e *StockItemExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("name") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	raw, ok := e.value.Base().GetDynamic("name")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.Name())
}

func (e *StockItemExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("create_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	raw, ok := e.value.Base().GetDynamic("create_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.CreateTime())
}

func (e *StockItemExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("update_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	raw, ok := e.value.Base().GetDynamic("update_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.UpdateTime())
}

func (e *StockItemExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("version") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	return valueExpression(e.value.Version())
}
type ProductCategoryRelationExpression struct {
	value core.Record
	entity core.Entity
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *ProductCategoryRelationExpression) Eval() (core.Record, bool) {
	if e.err != nil { panic(e.err.Terminal("Eval()")) }
	return e.value, e.value != nil
}

func (e *ProductCategoryRelationExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	raw, ok := e.value["id"]
	if !ok { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	if raw.IsNull() { return missingExpression[uint64]() }
	value, valid := raw.TryU64(); if !valid { return missingExpression[uint64]() }
		return valueExpression(value)
}

func (e *ProductCategoryRelationExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["name"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *ProductCategoryRelationExpression) CategoryCode() *ValueExpression[string] {
	path := e.path.Member("category_code", "CategoryCode")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	raw, ok := e.value["category_code"]
	if !ok { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "category_code")) }
	if raw.IsNull() { return missingExpression[string]() }
	value, valid := raw.TryText(); if !valid { return missingExpression[string]() }
		return valueExpression(value)
}

func (e *ProductCategoryRelationExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["create_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *ProductCategoryRelationExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	raw, ok := e.value["update_time"]
	if !ok { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	if raw.IsNull() { return missingExpression[time.Time]() }
	value, valid := raw.TryTime(); if !valid { return missingExpression[time.Time]() }
		return valueExpression(value)
}

func (e *ProductCategoryRelationExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	raw, ok := e.value["version"]
	if !ok { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	if raw.IsNull() { return missingExpression[int64]() }
	value, valid := raw.TryI64(); if !valid { return missingExpression[int64]() }
		return valueExpression(value)
}
func (e *ProductCategoryRelationExpression) RetailGroup() *expressiongraph.RetailGroupExpression {
	return expressiongraph.NewProductCategoryExpression(e.entity, e.path, e.err).RetailGroup()
}
func (e *ProductCategoryRelationExpression) RetailGroupId() *expressiongraph.ValueExpression[uint64] {
	return expressiongraph.NewProductCategoryExpression(e.entity, e.path, e.err).RetailGroupId()
}
func (e *ProductCategoryRelationExpression) StockItemList() *expressiongraph.ProductCategoryStockItemListExpression {
	return expressiongraph.NewProductCategoryExpression(e.entity, e.path, e.err).StockItemList()
}

func (e *StockItemExpression) ProductCategoryId() *ValueExpression[uint64] {
	path := e.path.Member("product_category", "ProductCategoryId")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("product_category_id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "product_category")) }
	raw, ok := e.value.Base().GetDynamic("product_category_id")
	if !ok || raw.IsNull() { return missingExpression[uint64]() }
	if values, list := raw.TryList(); list && len(values) != 0 {
		if record, object := values[0].TryObject(); object {
			if id, found := record["id"]; found { if value, valid := id.TryU64(); valid { return valueExpression(value) } }
		}
	}
	return valueExpression(e.value.ProductCategoryId())
}

func (e *StockItemExpression) ProductCategory() *ProductCategoryRelationExpression {
	path := e.path.Member("product_category", "ProductCategory")
	if e.err != nil { return &ProductCategoryRelationExpression{root:e.root,path:path,err:e.err.WithPath(path)} }
	if e.value == nil { return &ProductCategoryRelationExpression{root:e.root,path:path} }
	if !e.value.isRelationLoaded("productCategoryEntity") { return &ProductCategoryRelationExpression{root:e.root,path:path,err:runtime.NewNotLoadedError(path.MarkMissing(), "product_category")} }
	related, ok := e.value.RelationEntity("productCategoryEntity")
	if !ok || related == nil { return &ProductCategoryRelationExpression{root:e.root,path:path} }
	return &ProductCategoryRelationExpression{value:related.IntoRecord(),entity:related,root:e.root,path:path}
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

func (e *StockItemExpression) SalesLineList() *SalesLineListExpression {
	path := e.path.Member("sales_line_list", "SalesLineList")
	if e.err != nil { return &SalesLineListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &SalesLineListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("salesLineList") { return &SalesLineListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "sales_line_list"), root:e.root, path:path} }
	return &SalesLineListExpression{value: e.value.SalesLineList(), root: e.root, path:path}
}

// Generated graph adapters expose loaded state only; no context or provider is available.
func (e *StockItem) TeaqlExpressionRelationLoaded(name string) bool {
	return e.isRelationLoaded(name)
}
func (e *StockItem) TeaqlExpressionListSize(name string) (int, bool) {
	switch name {
	case "salesLineList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.SalesLineList().Items()), true
	default: return 0, false
	}
}
func (e *StockItem) TeaqlExpressionListItem(name string, index int) core.Entity {
	switch name {
	case "salesLineList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.SalesLineList().Items()) { return nil }
		return e.SalesLineList().Items()[index]
	default: return nil
	}
}
