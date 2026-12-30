package retail_group

import (
	"time"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/core"
	"retail-insight-service-core-workspace/lib/sales_region"
	"retail-insight-service-core-workspace/lib/member_account"
	"retail-insight-service-core-workspace/lib/product_category"
	"retail-insight-service-core-workspace/lib/sales_channel"
	"retail-insight-service-core-workspace/lib/order_status"
	"retail-insight-service-core-workspace/lib/refund_status"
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

type RetailGroupExpression struct {
	value *RetailGroup
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func NewRetailGroupExpression(value *RetailGroup) *RetailGroupExpression {
	return &RetailGroupExpression{value: value, root: "RetailGroup",
		path:runtime.NewExpressionPath("E.RetailGroup(<root>)", runtime.JsonFieldNamingProfile("camelCase"))}
}

// WithExpressionPath is the cross-package generated traversal carrier, not an I/O API.
func (e *RetailGroupExpression) WithExpressionPath(path runtime.ExpressionPath, err *runtime.NotLoadedError) *RetailGroupExpression {
	next := *e
	next.path, next.err = path, err
	return &next
}

func (e *RetailGroupExpression) Id() *ValueExpression[uint64] {
	path := e.path.Member("id", "Id")
	if e.err != nil { return notLoadedExpression[uint64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[uint64]() }
	if !e.value.IsLoaded("id") { return notLoadedExpression[uint64](runtime.NewNotLoadedError(path.MarkMissing(), "id")) }
	return valueExpression(e.value.Id())
}

func (e *RetailGroupExpression) Name() *ValueExpression[string] {
	path := e.path.Member("name", "Name")
	if e.err != nil { return notLoadedExpression[string](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[string]() }
	if !e.value.IsLoaded("name") { return notLoadedExpression[string](runtime.NewNotLoadedError(path.MarkMissing(), "name")) }
	raw, ok := e.value.Base().GetDynamic("name")
		if !ok || raw.IsNull() { return missingExpression[string]() }
	return valueExpression(e.value.Name())
}

func (e *RetailGroupExpression) CreateTime() *ValueExpression[time.Time] {
	path := e.path.Member("create_time", "CreateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("create_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "create_time")) }
	raw, ok := e.value.Base().GetDynamic("create_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.CreateTime())
}

func (e *RetailGroupExpression) UpdateTime() *ValueExpression[time.Time] {
	path := e.path.Member("update_time", "UpdateTime")
	if e.err != nil { return notLoadedExpression[time.Time](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[time.Time]() }
	if !e.value.IsLoaded("update_time") { return notLoadedExpression[time.Time](runtime.NewNotLoadedError(path.MarkMissing(), "update_time")) }
	raw, ok := e.value.Base().GetDynamic("update_time")
		if !ok || raw.IsNull() { return missingExpression[time.Time]() }
	return valueExpression(e.value.UpdateTime())
}

func (e *RetailGroupExpression) Version() *ValueExpression[int64] {
	path := e.path.Member("version", "Version")
	if e.err != nil { return notLoadedExpression[int64](e.err.WithPath(path)) }
	if e.value == nil { return missingExpression[int64]() }
	if !e.value.IsLoaded("version") { return notLoadedExpression[int64](runtime.NewNotLoadedError(path.MarkMissing(), "version")) }
	return valueExpression(e.value.Version())
}
type SalesRegionListExpression struct {
	value *SalesRegionList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesRegionListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *SalesRegionListExpression) First() *sales_region.SalesRegionExpression {
	return e.item(0, true)
}

func (e *SalesRegionListExpression) Get(index int) *sales_region.SalesRegionExpression {
	return e.item(index, false)
}

func (e *SalesRegionListExpression) item(index int, first bool) *sales_region.SalesRegionExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *sales_region.SalesRegion
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return sales_region.NewSalesRegionExpression(value).WithExpressionPath(path, failure)
}

func (e *RetailGroupExpression) SalesRegionList() *SalesRegionListExpression {
	path := e.path.Member("sales_region_list", "SalesRegionList")
	if e.err != nil { return &SalesRegionListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &SalesRegionListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("salesRegionList") { return &SalesRegionListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "sales_region_list"), root:e.root, path:path} }
	return &SalesRegionListExpression{value: e.value.SalesRegionList(), root: e.root, path:path}
}

type MemberAccountListExpression struct {
	value *MemberAccountList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *MemberAccountListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *MemberAccountListExpression) First() *member_account.MemberAccountExpression {
	return e.item(0, true)
}

func (e *MemberAccountListExpression) Get(index int) *member_account.MemberAccountExpression {
	return e.item(index, false)
}

func (e *MemberAccountListExpression) item(index int, first bool) *member_account.MemberAccountExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *member_account.MemberAccount
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return member_account.NewMemberAccountExpression(value).WithExpressionPath(path, failure)
}

func (e *RetailGroupExpression) MemberAccountList() *MemberAccountListExpression {
	path := e.path.Member("member_account_list", "MemberAccountList")
	if e.err != nil { return &MemberAccountListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &MemberAccountListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("memberAccountList") { return &MemberAccountListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "member_account_list"), root:e.root, path:path} }
	return &MemberAccountListExpression{value: e.value.MemberAccountList(), root: e.root, path:path}
}

type ProductCategoryListExpression struct {
	value *ProductCategoryList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *ProductCategoryListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *ProductCategoryListExpression) First() *product_category.ProductCategoryExpression {
	return e.item(0, true)
}

func (e *ProductCategoryListExpression) Get(index int) *product_category.ProductCategoryExpression {
	return e.item(index, false)
}

func (e *ProductCategoryListExpression) item(index int, first bool) *product_category.ProductCategoryExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *product_category.ProductCategory
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return product_category.NewProductCategoryExpression(value).WithExpressionPath(path, failure)
}

func (e *RetailGroupExpression) ProductCategoryList() *ProductCategoryListExpression {
	path := e.path.Member("product_category_list", "ProductCategoryList")
	if e.err != nil { return &ProductCategoryListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &ProductCategoryListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("productCategoryList") { return &ProductCategoryListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "product_category_list"), root:e.root, path:path} }
	return &ProductCategoryListExpression{value: e.value.ProductCategoryList(), root: e.root, path:path}
}

type SalesChannelListExpression struct {
	value *SalesChannelList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *SalesChannelListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *SalesChannelListExpression) First() *sales_channel.SalesChannelExpression {
	return e.item(0, true)
}

func (e *SalesChannelListExpression) Get(index int) *sales_channel.SalesChannelExpression {
	return e.item(index, false)
}

func (e *SalesChannelListExpression) item(index int, first bool) *sales_channel.SalesChannelExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *sales_channel.SalesChannel
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return sales_channel.NewSalesChannelExpression(value).WithExpressionPath(path, failure)
}

func (e *RetailGroupExpression) SalesChannelList() *SalesChannelListExpression {
	path := e.path.Member("sales_channel_list", "SalesChannelList")
	if e.err != nil { return &SalesChannelListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &SalesChannelListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("salesChannelList") { return &SalesChannelListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "sales_channel_list"), root:e.root, path:path} }
	return &SalesChannelListExpression{value: e.value.SalesChannelList(), root: e.root, path:path}
}

type OrderStatusListExpression struct {
	value *OrderStatusList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *OrderStatusListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *OrderStatusListExpression) First() *order_status.OrderStatusExpression {
	return e.item(0, true)
}

func (e *OrderStatusListExpression) Get(index int) *order_status.OrderStatusExpression {
	return e.item(index, false)
}

func (e *OrderStatusListExpression) item(index int, first bool) *order_status.OrderStatusExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *order_status.OrderStatus
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return order_status.NewOrderStatusExpression(value).WithExpressionPath(path, failure)
}

func (e *RetailGroupExpression) OrderStatusList() *OrderStatusListExpression {
	path := e.path.Member("order_status_list", "OrderStatusList")
	if e.err != nil { return &OrderStatusListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &OrderStatusListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("orderStatusList") { return &OrderStatusListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "order_status_list"), root:e.root, path:path} }
	return &OrderStatusListExpression{value: e.value.OrderStatusList(), root: e.root, path:path}
}

type RefundStatusListExpression struct {
	value *RefundStatusList
	root string
	path runtime.ExpressionPath
	err *runtime.NotLoadedError
}

func (e *RefundStatusListExpression) Size() *ValueExpression[int] {
	if e.err != nil { return notLoadedExpression[int](e.err.WithPath(e.path.Operation("Size()"))) }
	if e.value == nil { return missingExpression[int]() }
	return valueExpression(len(e.value.Items()))
}

func (e *RefundStatusListExpression) First() *refund_status.RefundStatusExpression {
	return e.item(0, true)
}

func (e *RefundStatusListExpression) Get(index int) *refund_status.RefundStatusExpression {
	return e.item(index, false)
}

func (e *RefundStatusListExpression) item(index int, first bool) *refund_status.RefundStatusExpression {
	path := e.path.At(index, first)
	var failure *runtime.NotLoadedError
	if e.err != nil { failure = e.err.WithPath(path) }
	var value *refund_status.RefundStatus
	if failure == nil && e.value != nil && index >= 0 && index < len(e.value.Items()) { value = e.value.Items()[index] }
	return refund_status.NewRefundStatusExpression(value).WithExpressionPath(path, failure)
}

func (e *RetailGroupExpression) RefundStatusList() *RefundStatusListExpression {
	path := e.path.Member("refund_status_list", "RefundStatusList")
	if e.err != nil { return &RefundStatusListExpression{err: e.err.WithPath(path), root:e.root, path:path} }
	if e.value == nil { return &RefundStatusListExpression{root:e.root, path:path} }
	if !e.value.IsLoaded("refundStatusList") { return &RefundStatusListExpression{err: runtime.NewNotLoadedError(path.MarkMissing(), "refund_status_list"), root:e.root, path:path} }
	return &RefundStatusListExpression{value: e.value.RefundStatusList(), root: e.root, path:path}
}

// Generated graph adapters expose loaded state only; no context or provider is available.
func (e *RetailGroup) TeaqlExpressionRelationLoaded(name string) bool {
	return e.isRelationLoaded(name)
}
func (e *RetailGroup) TeaqlExpressionListSize(name string) (int, bool) {
	switch name {
	case "salesRegionList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.SalesRegionList().Items()), true
	case "memberAccountList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.MemberAccountList().Items()), true
	case "productCategoryList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.ProductCategoryList().Items()), true
	case "salesChannelList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.SalesChannelList().Items()), true
	case "orderStatusList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.OrderStatusList().Items()), true
	case "refundStatusList":
		if !e.IsLoaded(name) { return 0, false }
		return len(e.RefundStatusList().Items()), true
	default: return 0, false
	}
}
func (e *RetailGroup) TeaqlExpressionListItem(name string, index int) core.Entity {
	switch name {
	case "salesRegionList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.SalesRegionList().Items()) { return nil }
		return e.SalesRegionList().Items()[index]
	case "memberAccountList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.MemberAccountList().Items()) { return nil }
		return e.MemberAccountList().Items()[index]
	case "productCategoryList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.ProductCategoryList().Items()) { return nil }
		return e.ProductCategoryList().Items()[index]
	case "salesChannelList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.SalesChannelList().Items()) { return nil }
		return e.SalesChannelList().Items()[index]
	case "orderStatusList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.OrderStatusList().Items()) { return nil }
		return e.OrderStatusList().Items()[index]
	case "refundStatusList":
		if !e.IsLoaded(name) || index < 0 || index >= len(e.RefundStatusList().Items()) { return nil }
		return e.RefundStatusList().Items()[index]
	default: return nil
	}
}
