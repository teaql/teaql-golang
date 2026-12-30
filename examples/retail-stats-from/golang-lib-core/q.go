package lib

import (
	"retail-insight-service-core-workspace/lib/retail_group"
	"retail-insight-service-core-workspace/lib/sales_region"
	"retail-insight-service-core-workspace/lib/retail_store"
	"retail-insight-service-core-workspace/lib/member_account"
	"retail-insight-service-core-workspace/lib/product_category"
	"retail-insight-service-core-workspace/lib/stock_item"
	"retail-insight-service-core-workspace/lib/sales_channel"
	"retail-insight-service-core-workspace/lib/order_status"
	"retail-insight-service-core-workspace/lib/sales_order"
	"retail-insight-service-core-workspace/lib/sales_line"
	"retail-insight-service-core-workspace/lib/refund_status"
	"retail-insight-service-core-workspace/lib/return_credit"
)

type QType struct {}
var Q = &QType{}

func (q *QType) RetailGroups() *retail_group.RetailGroupRequest {
	return retail_group.NewRetailGroupRequest()
}

func (q *QType) RetailGroupsMinimal() *retail_group.RetailGroupRequest {
	return retail_group.NewRetailGroupMinimalRequest()
}

func (q *QType) SalesRegions() *sales_region.SalesRegionRequest {
	return sales_region.NewSalesRegionRequest()
}

func (q *QType) SalesRegionsMinimal() *sales_region.SalesRegionRequest {
	return sales_region.NewSalesRegionMinimalRequest()
}

func (q *QType) RetailStores() *retail_store.RetailStoreRequest {
	return retail_store.NewRetailStoreRequest()
}

func (q *QType) RetailStoresMinimal() *retail_store.RetailStoreRequest {
	return retail_store.NewRetailStoreMinimalRequest()
}

func (q *QType) MemberAccounts() *member_account.MemberAccountRequest {
	return member_account.NewMemberAccountRequest()
}

func (q *QType) MemberAccountsMinimal() *member_account.MemberAccountRequest {
	return member_account.NewMemberAccountMinimalRequest()
}

func (q *QType) ProductCategories() *product_category.ProductCategoryRequest {
	return product_category.NewProductCategoryRequest()
}

func (q *QType) ProductCategoriesMinimal() *product_category.ProductCategoryRequest {
	return product_category.NewProductCategoryMinimalRequest()
}

func (q *QType) StockItems() *stock_item.StockItemRequest {
	return stock_item.NewStockItemRequest()
}

func (q *QType) StockItemsMinimal() *stock_item.StockItemRequest {
	return stock_item.NewStockItemMinimalRequest()
}

func (q *QType) SalesChannels() *sales_channel.SalesChannelRequest {
	return sales_channel.NewSalesChannelRequest()
}

func (q *QType) SalesChannelsMinimal() *sales_channel.SalesChannelRequest {
	return sales_channel.NewSalesChannelMinimalRequest()
}

func (q *QType) OrderStatuses() *order_status.OrderStatusRequest {
	return order_status.NewOrderStatusRequest()
}

func (q *QType) OrderStatusesMinimal() *order_status.OrderStatusRequest {
	return order_status.NewOrderStatusMinimalRequest()
}

func (q *QType) SalesOrders() *sales_order.SalesOrderRequest {
	return sales_order.NewSalesOrderRequest()
}

func (q *QType) SalesOrdersMinimal() *sales_order.SalesOrderRequest {
	return sales_order.NewSalesOrderMinimalRequest()
}

func (q *QType) SalesLines() *sales_line.SalesLineRequest {
	return sales_line.NewSalesLineRequest()
}

func (q *QType) SalesLinesMinimal() *sales_line.SalesLineRequest {
	return sales_line.NewSalesLineMinimalRequest()
}

func (q *QType) RefundStatuses() *refund_status.RefundStatusRequest {
	return refund_status.NewRefundStatusRequest()
}

func (q *QType) RefundStatusesMinimal() *refund_status.RefundStatusRequest {
	return refund_status.NewRefundStatusMinimalRequest()
}

func (q *QType) ReturnCredits() *return_credit.ReturnCreditRequest {
	return return_credit.NewReturnCreditRequest()
}

func (q *QType) ReturnCreditsMinimal() *return_credit.ReturnCreditRequest {
	return return_credit.NewReturnCreditMinimalRequest()
}


func (q *QType) SalesRegionRetailGroup(entity *sales_region.SalesRegion) (*retail_group.RetailGroup, bool) {
	value, ok := entity.RelationEntity("retailGroupEntity")
	if !ok { return nil, false }
	typed, ok := value.(*retail_group.RetailGroup)
	return typed, ok
}

func (q *QType) RetailStoreSalesRegion(entity *retail_store.RetailStore) (*sales_region.SalesRegion, bool) {
	value, ok := entity.RelationEntity("salesRegionEntity")
	if !ok { return nil, false }
	typed, ok := value.(*sales_region.SalesRegion)
	return typed, ok
}

func (q *QType) MemberAccountRetailGroup(entity *member_account.MemberAccount) (*retail_group.RetailGroup, bool) {
	value, ok := entity.RelationEntity("retailGroupEntity")
	if !ok { return nil, false }
	typed, ok := value.(*retail_group.RetailGroup)
	return typed, ok
}

func (q *QType) ProductCategoryRetailGroup(entity *product_category.ProductCategory) (*retail_group.RetailGroup, bool) {
	value, ok := entity.RelationEntity("retailGroupEntity")
	if !ok { return nil, false }
	typed, ok := value.(*retail_group.RetailGroup)
	return typed, ok
}

func (q *QType) StockItemProductCategory(entity *stock_item.StockItem) (*product_category.ProductCategory, bool) {
	value, ok := entity.RelationEntity("productCategoryEntity")
	if !ok { return nil, false }
	typed, ok := value.(*product_category.ProductCategory)
	return typed, ok
}

func (q *QType) SalesChannelRetailGroup(entity *sales_channel.SalesChannel) (*retail_group.RetailGroup, bool) {
	value, ok := entity.RelationEntity("retailGroupEntity")
	if !ok { return nil, false }
	typed, ok := value.(*retail_group.RetailGroup)
	return typed, ok
}

func (q *QType) OrderStatusRetailGroup(entity *order_status.OrderStatus) (*retail_group.RetailGroup, bool) {
	value, ok := entity.RelationEntity("retailGroupEntity")
	if !ok { return nil, false }
	typed, ok := value.(*retail_group.RetailGroup)
	return typed, ok
}

func (q *QType) SalesOrderRetailStore(entity *sales_order.SalesOrder) (*retail_store.RetailStore, bool) {
	value, ok := entity.RelationEntity("retailStoreEntity")
	if !ok { return nil, false }
	typed, ok := value.(*retail_store.RetailStore)
	return typed, ok
}

func (q *QType) SalesOrderMemberAccount(entity *sales_order.SalesOrder) (*member_account.MemberAccount, bool) {
	value, ok := entity.RelationEntity("memberAccountEntity")
	if !ok { return nil, false }
	typed, ok := value.(*member_account.MemberAccount)
	return typed, ok
}

func (q *QType) SalesOrderSalesChannel(entity *sales_order.SalesOrder) (*sales_channel.SalesChannel, bool) {
	value, ok := entity.RelationEntity("salesChannelEntity")
	if !ok { return nil, false }
	typed, ok := value.(*sales_channel.SalesChannel)
	return typed, ok
}

func (q *QType) SalesOrderOrderStatus(entity *sales_order.SalesOrder) (*order_status.OrderStatus, bool) {
	value, ok := entity.RelationEntity("orderStatusEntity")
	if !ok { return nil, false }
	typed, ok := value.(*order_status.OrderStatus)
	return typed, ok
}

func (q *QType) SalesLineSalesOrder(entity *sales_line.SalesLine) (*sales_order.SalesOrder, bool) {
	value, ok := entity.RelationEntity("salesOrderEntity")
	if !ok { return nil, false }
	typed, ok := value.(*sales_order.SalesOrder)
	return typed, ok
}

func (q *QType) SalesLineStockItem(entity *sales_line.SalesLine) (*stock_item.StockItem, bool) {
	value, ok := entity.RelationEntity("stockItemEntity")
	if !ok { return nil, false }
	typed, ok := value.(*stock_item.StockItem)
	return typed, ok
}

func (q *QType) RefundStatusRetailGroup(entity *refund_status.RefundStatus) (*retail_group.RetailGroup, bool) {
	value, ok := entity.RelationEntity("retailGroupEntity")
	if !ok { return nil, false }
	typed, ok := value.(*retail_group.RetailGroup)
	return typed, ok
}

func (q *QType) ReturnCreditSalesLine(entity *return_credit.ReturnCredit) (*sales_line.SalesLine, bool) {
	value, ok := entity.RelationEntity("salesLineEntity")
	if !ok { return nil, false }
	typed, ok := value.(*sales_line.SalesLine)
	return typed, ok
}

func (q *QType) ReturnCreditRefundStatus(entity *return_credit.ReturnCredit) (*refund_status.RefundStatus, bool) {
	value, ok := entity.RelationEntity("refundStatusEntity")
	if !ok { return nil, false }
	typed, ok := value.(*refund_status.RefundStatus)
	return typed, ok
}