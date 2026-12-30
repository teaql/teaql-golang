package lib

import (
	"fmt"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedjson"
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

// Concrete factories belong to this facade, not the passive metadata package.
// Every parse creates independent clean mutation ownership; no Context or I/O.
func teaqlEntityFromJSONRecord(entityType string, record core.Record) (core.Entity, error) {
	switch entityType {
	case "Retail Group": return retail_group.TeaqlRetailGroupFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Sales Region": return sales_region.TeaqlSalesRegionFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Retail Store": return retail_store.TeaqlRetailStoreFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Member Account": return member_account.TeaqlMemberAccountFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Product Category": return product_category.TeaqlProductCategoryFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Stock Item": return stock_item.TeaqlStockItemFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Sales Channel": return sales_channel.TeaqlSalesChannelFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Order Status": return order_status.TeaqlOrderStatusFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Sales Order": return sales_order.TeaqlSalesOrderFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Sales Line": return sales_line.TeaqlSalesLineFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Refund Status": return refund_status.TeaqlRefundStatusFromJSONRecord(record, teaqlEntityFromJSONRecord)
	case "Return Credit": return return_credit.TeaqlReturnCreditFromJSONRecord(record, teaqlEntityFromJSONRecord)
	default: return nil, fmt.Errorf("unknown generated entity JSON type")
	}
}

// RetailGroupFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func RetailGroupFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*retail_group.RetailGroup, error) {
	record, err := generatedjson.Model.Parse("Retail Group", payload, profile...)
	if err != nil { return nil, err }
	return retail_group.TeaqlRetailGroupFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// SalesRegionFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func SalesRegionFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*sales_region.SalesRegion, error) {
	record, err := generatedjson.Model.Parse("Sales Region", payload, profile...)
	if err != nil { return nil, err }
	return sales_region.TeaqlSalesRegionFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// RetailStoreFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func RetailStoreFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*retail_store.RetailStore, error) {
	record, err := generatedjson.Model.Parse("Retail Store", payload, profile...)
	if err != nil { return nil, err }
	return retail_store.TeaqlRetailStoreFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// MemberAccountFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func MemberAccountFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*member_account.MemberAccount, error) {
	record, err := generatedjson.Model.Parse("Member Account", payload, profile...)
	if err != nil { return nil, err }
	return member_account.TeaqlMemberAccountFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// ProductCategoryFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func ProductCategoryFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*product_category.ProductCategory, error) {
	record, err := generatedjson.Model.Parse("Product Category", payload, profile...)
	if err != nil { return nil, err }
	return product_category.TeaqlProductCategoryFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// StockItemFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func StockItemFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*stock_item.StockItem, error) {
	record, err := generatedjson.Model.Parse("Stock Item", payload, profile...)
	if err != nil { return nil, err }
	return stock_item.TeaqlStockItemFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// SalesChannelFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func SalesChannelFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*sales_channel.SalesChannel, error) {
	record, err := generatedjson.Model.Parse("Sales Channel", payload, profile...)
	if err != nil { return nil, err }
	return sales_channel.TeaqlSalesChannelFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// OrderStatusFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func OrderStatusFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*order_status.OrderStatus, error) {
	record, err := generatedjson.Model.Parse("Order Status", payload, profile...)
	if err != nil { return nil, err }
	return order_status.TeaqlOrderStatusFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// SalesOrderFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func SalesOrderFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*sales_order.SalesOrder, error) {
	record, err := generatedjson.Model.Parse("Sales Order", payload, profile...)
	if err != nil { return nil, err }
	return sales_order.TeaqlSalesOrderFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// SalesLineFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func SalesLineFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*sales_line.SalesLine, error) {
	record, err := generatedjson.Model.Parse("Sales Line", payload, profile...)
	if err != nil { return nil, err }
	return sales_line.TeaqlSalesLineFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// RefundStatusFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func RefundStatusFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*refund_status.RefundStatus, error) {
	record, err := generatedjson.Model.Parse("Refund Status", payload, profile...)
	if err != nil { return nil, err }
	return refund_status.TeaqlRefundStatusFromJSONRecord(record, teaqlEntityFromJSONRecord)
}

// ReturnCreditFromJSON decodes a selected, loaded snapshot, not a
// create command or authorization decision. Save still requires audit/checker.
func ReturnCreditFromJSON(payload []byte, profile ...runtime.JsonFieldNamingProfile) (*return_credit.ReturnCredit, error) {
	record, err := generatedjson.Model.Parse("Return Credit", payload, profile...)
	if err != nil { return nil, err }
	return return_credit.TeaqlReturnCreditFromJSONRecord(record, teaqlEntityFromJSONRecord)
}