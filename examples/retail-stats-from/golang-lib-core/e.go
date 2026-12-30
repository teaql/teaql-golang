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

type expressionFacade struct{}

var E expressionFacade

func (expressionFacade) RetailGroup(value *retail_group.RetailGroup) *retail_group.RetailGroupExpression {
	return retail_group.NewRetailGroupExpression(value)
}

func (expressionFacade) SalesRegion(value *sales_region.SalesRegion) *sales_region.SalesRegionExpression {
	return sales_region.NewSalesRegionExpression(value)
}

func (expressionFacade) RetailStore(value *retail_store.RetailStore) *retail_store.RetailStoreExpression {
	return retail_store.NewRetailStoreExpression(value)
}

func (expressionFacade) MemberAccount(value *member_account.MemberAccount) *member_account.MemberAccountExpression {
	return member_account.NewMemberAccountExpression(value)
}

func (expressionFacade) ProductCategory(value *product_category.ProductCategory) *product_category.ProductCategoryExpression {
	return product_category.NewProductCategoryExpression(value)
}

func (expressionFacade) StockItem(value *stock_item.StockItem) *stock_item.StockItemExpression {
	return stock_item.NewStockItemExpression(value)
}

func (expressionFacade) SalesChannel(value *sales_channel.SalesChannel) *sales_channel.SalesChannelExpression {
	return sales_channel.NewSalesChannelExpression(value)
}

func (expressionFacade) OrderStatus(value *order_status.OrderStatus) *order_status.OrderStatusExpression {
	return order_status.NewOrderStatusExpression(value)
}

func (expressionFacade) SalesOrder(value *sales_order.SalesOrder) *sales_order.SalesOrderExpression {
	return sales_order.NewSalesOrderExpression(value)
}

func (expressionFacade) SalesLine(value *sales_line.SalesLine) *sales_line.SalesLineExpression {
	return sales_line.NewSalesLineExpression(value)
}

func (expressionFacade) RefundStatus(value *refund_status.RefundStatus) *refund_status.RefundStatusExpression {
	return refund_status.NewRefundStatusExpression(value)
}

func (expressionFacade) ReturnCredit(value *return_credit.ReturnCredit) *return_credit.ReturnCreditExpression {
	return return_credit.NewReturnCreditExpression(value)
}
