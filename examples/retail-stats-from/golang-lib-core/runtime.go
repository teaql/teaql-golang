package lib

import (
	stdcontext "context"
	"database/sql"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/shopspring/decimal"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/runtime"
	teaql_sql "github.com/teaql/teaql-golang/sql"
	provider "github.com/teaql/teaql-golang/provider/sqlite"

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

var _ = time.Time{}
var _ = decimal.Decimal{}
var _ = reflect.DeepEqual
var _ = strings.Join

func generatedPtr[T any](value T) *T { return &value }

var generatedCheckerPresentation = func() *runtime.CheckerPresentationModel {
	model, err := runtime.ParseCheckerPresentationModel([]byte("{\"schema\":\"teaql.checker-model/v1\",\"revision\":\"sha256:e9ca793e78f503af7ec2cebb6a5184c295e57c606d7a68a15310a0e75a854bdf\",\"entities\":{\"member_account\":{\"labels\":{\"en\":\"Member Account\"},\"fields\":[{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"member_code\",\"labels\":{\"en\":\"member code\"},\"aliases\":[\"MemberCode\",\"memberCode\"]},{\"name\":\"retail_group\",\"targetType\":\"retail_group\",\"labels\":{\"en\":\"Retail Group\"},\"aliases\":[\"RetailGroup\",\"retailGroup\"]},{\"name\":\"sales_order_list\",\"targetType\":\"sales_order\",\"labels\":{\"en\":\"Sales Order\"},\"aliases\":[\"SalesOrderList\",\"salesOrderList\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"order_status\":{\"labels\":{\"en\":\"Order Status\"},\"fields\":[{\"name\":\"code\",\"labels\":{\"en\":\"code\"},\"aliases\":[\"Code\"]},{\"name\":\"color\",\"labels\":{\"en\":\"color\"},\"aliases\":[\"Color\"]},{\"name\":\"display_order\",\"labels\":{\"en\":\"display order\"},\"aliases\":[\"DisplayOrder\",\"displayOrder\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"progress\",\"labels\":{\"en\":\"progress\"},\"aliases\":[\"Progress\"]},{\"name\":\"retail_group\",\"targetType\":\"retail_group\",\"labels\":{\"en\":\"Retail Group\"},\"aliases\":[\"RetailGroup\",\"retailGroup\"]},{\"name\":\"sales_order_list\",\"targetType\":\"sales_order\",\"labels\":{\"en\":\"Sales Order\"},\"aliases\":[\"SalesOrderList\",\"salesOrderList\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"product_category\":{\"labels\":{\"en\":\"Product Category\"},\"fields\":[{\"name\":\"category_code\",\"labels\":{\"en\":\"category code\"},\"aliases\":[\"CategoryCode\",\"categoryCode\"]},{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"retail_group\",\"targetType\":\"retail_group\",\"labels\":{\"en\":\"Retail Group\"},\"aliases\":[\"RetailGroup\",\"retailGroup\"]},{\"name\":\"stock_item_list\",\"targetType\":\"stock_item\",\"labels\":{\"en\":\"Stock Item\"},\"aliases\":[\"StockItemList\",\"stockItemList\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"refund_status\":{\"labels\":{\"en\":\"Refund Status\"},\"fields\":[{\"name\":\"code\",\"labels\":{\"en\":\"code\"},\"aliases\":[\"Code\"]},{\"name\":\"color\",\"labels\":{\"en\":\"color\"},\"aliases\":[\"Color\"]},{\"name\":\"display_order\",\"labels\":{\"en\":\"display order\"},\"aliases\":[\"DisplayOrder\",\"displayOrder\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"progress\",\"labels\":{\"en\":\"progress\"},\"aliases\":[\"Progress\"]},{\"name\":\"retail_group\",\"targetType\":\"retail_group\",\"labels\":{\"en\":\"Retail Group\"},\"aliases\":[\"RetailGroup\",\"retailGroup\"]},{\"name\":\"return_credit_list\",\"targetType\":\"return_credit\",\"labels\":{\"en\":\"Return Credit\"},\"aliases\":[\"ReturnCreditList\",\"returnCreditList\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"retail_group\":{\"labels\":{\"en\":\"Retail Group\"},\"fields\":[{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"member_account_list\",\"targetType\":\"member_account\",\"labels\":{\"en\":\"Member Account\"},\"aliases\":[\"MemberAccountList\",\"memberAccountList\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"order_status_list\",\"targetType\":\"order_status\",\"labels\":{\"en\":\"Order Status\"},\"aliases\":[\"OrderStatusList\",\"orderStatusList\"]},{\"name\":\"product_category_list\",\"targetType\":\"product_category\",\"labels\":{\"en\":\"Product Category\"},\"aliases\":[\"ProductCategoryList\",\"productCategoryList\"]},{\"name\":\"refund_status_list\",\"targetType\":\"refund_status\",\"labels\":{\"en\":\"Refund Status\"},\"aliases\":[\"RefundStatusList\",\"refundStatusList\"]},{\"name\":\"sales_channel_list\",\"targetType\":\"sales_channel\",\"labels\":{\"en\":\"Sales Channel\"},\"aliases\":[\"SalesChannelList\",\"salesChannelList\"]},{\"name\":\"sales_region_list\",\"targetType\":\"sales_region\",\"labels\":{\"en\":\"Sales Region\"},\"aliases\":[\"SalesRegionList\",\"salesRegionList\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"retail_store\":{\"labels\":{\"en\":\"Retail Store\"},\"fields\":[{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"floor_sqm\",\"labels\":{\"en\":\"floor sqm\"},\"aliases\":[\"FloorSqm\",\"floorSqm\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"sales_order_list\",\"targetType\":\"sales_order\",\"labels\":{\"en\":\"Sales Order\"},\"aliases\":[\"SalesOrderList\",\"salesOrderList\"]},{\"name\":\"sales_region\",\"targetType\":\"sales_region\",\"labels\":{\"en\":\"Sales Region\"},\"aliases\":[\"SalesRegion\",\"salesRegion\"]},{\"name\":\"store_code\",\"labels\":{\"en\":\"store code\"},\"aliases\":[\"StoreCode\",\"storeCode\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"return_credit\":{\"labels\":{\"en\":\"Return Credit\"},\"fields\":[{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"credit_date\",\"labels\":{\"en\":\"credit date\"},\"aliases\":[\"CreditDate\",\"creditDate\"]},{\"name\":\"credit_number\",\"labels\":{\"en\":\"credit number\"},\"aliases\":[\"CreditNumber\",\"creditNumber\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"recovered_cost_minor\",\"labels\":{\"en\":\"recovered cost minor\"},\"aliases\":[\"RecoveredCostMinor\",\"recoveredCostMinor\"]},{\"name\":\"refund_minor\",\"labels\":{\"en\":\"refund minor\"},\"aliases\":[\"RefundMinor\",\"refundMinor\"]},{\"name\":\"refund_status\",\"targetType\":\"refund_status\",\"labels\":{\"en\":\"Refund Status\"},\"aliases\":[\"RefundStatus\",\"refundStatus\"]},{\"name\":\"returned_units\",\"labels\":{\"en\":\"returned units\"},\"aliases\":[\"ReturnedUnits\",\"returnedUnits\"]},{\"name\":\"sales_line\",\"targetType\":\"sales_line\",\"labels\":{\"en\":\"Sales Line\"},\"aliases\":[\"SalesLine\",\"salesLine\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"sales_channel\":{\"labels\":{\"en\":\"Sales Channel\"},\"fields\":[{\"name\":\"code\",\"labels\":{\"en\":\"code\"},\"aliases\":[\"Code\"]},{\"name\":\"color\",\"labels\":{\"en\":\"color\"},\"aliases\":[\"Color\"]},{\"name\":\"display_order\",\"labels\":{\"en\":\"display order\"},\"aliases\":[\"DisplayOrder\",\"displayOrder\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"progress\",\"labels\":{\"en\":\"progress\"},\"aliases\":[\"Progress\"]},{\"name\":\"retail_group\",\"targetType\":\"retail_group\",\"labels\":{\"en\":\"Retail Group\"},\"aliases\":[\"RetailGroup\",\"retailGroup\"]},{\"name\":\"sales_order_list\",\"targetType\":\"sales_order\",\"labels\":{\"en\":\"Sales Order\"},\"aliases\":[\"SalesOrderList\",\"salesOrderList\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"sales_line\":{\"labels\":{\"en\":\"Sales Line\"},\"fields\":[{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"discount_minor\",\"labels\":{\"en\":\"discount minor\"},\"aliases\":[\"DiscountMinor\",\"discountMinor\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"line_amount_minor\",\"labels\":{\"en\":\"line amount minor\"},\"aliases\":[\"LineAmountMinor\",\"lineAmountMinor\"]},{\"name\":\"quantity\",\"labels\":{\"en\":\"quantity\"},\"aliases\":[\"Quantity\"]},{\"name\":\"return_credit_list\",\"targetType\":\"return_credit\",\"labels\":{\"en\":\"Return Credit\"},\"aliases\":[\"ReturnCreditList\",\"returnCreditList\"]},{\"name\":\"sales_order\",\"targetType\":\"sales_order\",\"labels\":{\"en\":\"Sales Order\"},\"aliases\":[\"SalesOrder\",\"salesOrder\"]},{\"name\":\"stock_item\",\"targetType\":\"stock_item\",\"labels\":{\"en\":\"Stock Item\"},\"aliases\":[\"StockItem\",\"stockItem\"]},{\"name\":\"unit_cost_minor\",\"labels\":{\"en\":\"unit cost minor\"},\"aliases\":[\"UnitCostMinor\",\"unitCostMinor\"]},{\"name\":\"unit_price_minor\",\"labels\":{\"en\":\"unit price minor\"},\"aliases\":[\"UnitPriceMinor\",\"unitPriceMinor\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"sales_order\":{\"labels\":{\"en\":\"Sales Order\"},\"fields\":[{\"name\":\"business_date\",\"labels\":{\"en\":\"business date\"},\"aliases\":[\"BusinessDate\",\"businessDate\"]},{\"name\":\"cost_minor\",\"labels\":{\"en\":\"cost minor\"},\"aliases\":[\"CostMinor\",\"costMinor\"]},{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"currency_code\",\"labels\":{\"en\":\"currency code\"},\"aliases\":[\"CurrencyCode\",\"currencyCode\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"member_account\",\"targetType\":\"member_account\",\"labels\":{\"en\":\"Member Account\"},\"aliases\":[\"MemberAccount\",\"memberAccount\"]},{\"name\":\"order_number\",\"labels\":{\"en\":\"order number\"},\"aliases\":[\"OrderNumber\",\"orderNumber\"]},{\"name\":\"order_status\",\"targetType\":\"order_status\",\"labels\":{\"en\":\"Order Status\"},\"aliases\":[\"OrderStatus\",\"orderStatus\"]},{\"name\":\"retail_store\",\"targetType\":\"retail_store\",\"labels\":{\"en\":\"Retail Store\"},\"aliases\":[\"RetailStore\",\"retailStore\"]},{\"name\":\"sales_channel\",\"targetType\":\"sales_channel\",\"labels\":{\"en\":\"Sales Channel\"},\"aliases\":[\"SalesChannel\",\"salesChannel\"]},{\"name\":\"sales_line_list\",\"targetType\":\"sales_line\",\"labels\":{\"en\":\"Sales Line\"},\"aliases\":[\"SalesLineList\",\"salesLineList\"]},{\"name\":\"total_minor\",\"labels\":{\"en\":\"total minor\"},\"aliases\":[\"TotalMinor\",\"totalMinor\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"sales_region\":{\"labels\":{\"en\":\"Sales Region\"},\"fields\":[{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"region_code\",\"labels\":{\"en\":\"region code\"},\"aliases\":[\"RegionCode\",\"regionCode\"]},{\"name\":\"retail_group\",\"targetType\":\"retail_group\",\"labels\":{\"en\":\"Retail Group\"},\"aliases\":[\"RetailGroup\",\"retailGroup\"]},{\"name\":\"retail_store_list\",\"targetType\":\"retail_store\",\"labels\":{\"en\":\"Retail Store\"},\"aliases\":[\"RetailStoreList\",\"retailStoreList\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]},\"stock_item\":{\"labels\":{\"en\":\"Stock Item\"},\"fields\":[{\"name\":\"create_time\",\"labels\":{\"en\":\"create time\"},\"aliases\":[\"CreateTime\",\"createTime\"]},{\"name\":\"id\",\"labels\":{\"en\":\"id\"},\"aliases\":[\"Id\"]},{\"name\":\"name\",\"labels\":{\"en\":\"name\"},\"aliases\":[\"Name\"]},{\"name\":\"product_category\",\"targetType\":\"product_category\",\"labels\":{\"en\":\"Product Category\"},\"aliases\":[\"ProductCategory\",\"productCategory\"]},{\"name\":\"sales_line_list\",\"targetType\":\"sales_line\",\"labels\":{\"en\":\"Sales Line\"},\"aliases\":[\"SalesLineList\",\"salesLineList\"]},{\"name\":\"sku_code\",\"labels\":{\"en\":\"sku code\"},\"aliases\":[\"SkuCode\",\"skuCode\"]},{\"name\":\"update_time\",\"labels\":{\"en\":\"update time\"},\"aliases\":[\"UpdateTime\",\"updateTime\"]},{\"name\":\"version\",\"labels\":{\"en\":\"version\"},\"aliases\":[\"Version\"]}]}}}"))
	if err != nil { panic("Invalid generated Checker presentation metadata") }
	return model
}()

func ensureGeneratedBootstrapOnce(context *runtime.UserContext) error {
	previousActor := context.UserIdentifier()
	previousCategory := context.GetResource("bootstrapCategory")
	context.SetUserIdentifier("teaql-generated-bootstrap")
	context.InsertResource("bootstrapCategory", "runtime-bootstrap")
	defer func() { context.SetUserIdentifier(previousActor); context.InsertResource("bootstrapCategory", previousCategory) }()
	retail_group1, err := Q.RetailGroups().WithIdIs(uint64(1)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap RetailGroup(1): %w", err) }
	if retail_group1 == nil {
		retail_group1, err = Q.RetailGroups().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		retail_group1.UpdateId(uint64(1))
		retail_group1.UpdateName("Summit Retail")
		if _, err = retail_group1.AuditAs("create model root RetailGroup(1)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				retail_group1, err = Q.RetailGroups().WithIdIs(uint64(1)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && retail_group1 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if retail_group1 == nil { return fmt.Errorf("create bootstrap RetailGroup(1): %w", createErr) }
		}
	}
	context.WithActiveRoot(runtime.EntityReference{Entity: "RetailGroup", ID: 1})
	sales_channel1001, err := Q.SalesChannels().WithIdIs(uint64(1001)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap SalesChannel(1001): %w", err) }
	if sales_channel1001 == nil {
		sales_channel1001, err = Q.SalesChannels().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		sales_channel1001.UpdateId(uint64(1001))
		sales_channel1001.UpdateRetailGroupId(uint64(1))
		sales_channel1001.UpdateName("Online")
		sales_channel1001.UpdateCode("ONLINE")
		sales_channel1001.UpdateColor("#156A78")
		sales_channel1001.UpdateDisplayOrder(decimal.RequireFromString("1"))
		sales_channel1001.UpdateProgress(decimal.RequireFromString("0"))
		if _, err = sales_channel1001.AuditAs("create model constant SalesChannel(1001)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				sales_channel1001, err = Q.SalesChannels().WithIdIs(uint64(1001)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && sales_channel1001 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if sales_channel1001 == nil { return fmt.Errorf("create bootstrap SalesChannel(1001): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(sales_channel1001.RetailGroupId(), uint64(1)) {
			sales_channel1001.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(sales_channel1001.Name(), "Online") {
			sales_channel1001.UpdateName("Online"); changed = true
		}
		if !reflect.DeepEqual(sales_channel1001.Code(), "ONLINE") {
			sales_channel1001.UpdateCode("ONLINE"); changed = true
		}
		if !reflect.DeepEqual(sales_channel1001.Color(), "#156A78") {
			sales_channel1001.UpdateColor("#156A78"); changed = true
		}
		if !reflect.DeepEqual(sales_channel1001.DisplayOrder(), decimal.RequireFromString("1")) {
			sales_channel1001.UpdateDisplayOrder(decimal.RequireFromString("1")); changed = true
		}
		if !reflect.DeepEqual(sales_channel1001.Progress(), decimal.RequireFromString("0")) {
			sales_channel1001.UpdateProgress(decimal.RequireFromString("0")); changed = true
		}
		if changed { if _, err = sales_channel1001.AuditAs("reconcile model constant SalesChannel(1001)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap SalesChannel(1001): %w", err) } }
	}
	sales_channel1002, err := Q.SalesChannels().WithIdIs(uint64(1002)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap SalesChannel(1002): %w", err) }
	if sales_channel1002 == nil {
		sales_channel1002, err = Q.SalesChannels().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		sales_channel1002.UpdateId(uint64(1002))
		sales_channel1002.UpdateRetailGroupId(uint64(1))
		sales_channel1002.UpdateName("Counter")
		sales_channel1002.UpdateCode("COUNTER")
		sales_channel1002.UpdateColor("#B75F28")
		sales_channel1002.UpdateDisplayOrder(decimal.RequireFromString("2"))
		sales_channel1002.UpdateProgress(decimal.RequireFromString("0"))
		if _, err = sales_channel1002.AuditAs("create model constant SalesChannel(1002)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				sales_channel1002, err = Q.SalesChannels().WithIdIs(uint64(1002)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && sales_channel1002 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if sales_channel1002 == nil { return fmt.Errorf("create bootstrap SalesChannel(1002): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(sales_channel1002.RetailGroupId(), uint64(1)) {
			sales_channel1002.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(sales_channel1002.Name(), "Counter") {
			sales_channel1002.UpdateName("Counter"); changed = true
		}
		if !reflect.DeepEqual(sales_channel1002.Code(), "COUNTER") {
			sales_channel1002.UpdateCode("COUNTER"); changed = true
		}
		if !reflect.DeepEqual(sales_channel1002.Color(), "#B75F28") {
			sales_channel1002.UpdateColor("#B75F28"); changed = true
		}
		if !reflect.DeepEqual(sales_channel1002.DisplayOrder(), decimal.RequireFromString("2")) {
			sales_channel1002.UpdateDisplayOrder(decimal.RequireFromString("2")); changed = true
		}
		if !reflect.DeepEqual(sales_channel1002.Progress(), decimal.RequireFromString("0")) {
			sales_channel1002.UpdateProgress(decimal.RequireFromString("0")); changed = true
		}
		if changed { if _, err = sales_channel1002.AuditAs("reconcile model constant SalesChannel(1002)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap SalesChannel(1002): %w", err) } }
	}
	order_status1001, err := Q.OrderStatuses().WithIdIs(uint64(1001)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap OrderStatus(1001): %w", err) }
	if order_status1001 == nil {
		order_status1001, err = Q.OrderStatuses().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		order_status1001.UpdateId(uint64(1001))
		order_status1001.UpdateRetailGroupId(uint64(1))
		order_status1001.UpdateName("Draft")
		order_status1001.UpdateCode("DRAFT")
		order_status1001.UpdateColor("#687386")
		order_status1001.UpdateDisplayOrder(decimal.RequireFromString("1"))
		order_status1001.UpdateProgress(decimal.RequireFromString("0"))
		if _, err = order_status1001.AuditAs("create model constant OrderStatus(1001)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				order_status1001, err = Q.OrderStatuses().WithIdIs(uint64(1001)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && order_status1001 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if order_status1001 == nil { return fmt.Errorf("create bootstrap OrderStatus(1001): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(order_status1001.RetailGroupId(), uint64(1)) {
			order_status1001.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(order_status1001.Name(), "Draft") {
			order_status1001.UpdateName("Draft"); changed = true
		}
		if !reflect.DeepEqual(order_status1001.Code(), "DRAFT") {
			order_status1001.UpdateCode("DRAFT"); changed = true
		}
		if !reflect.DeepEqual(order_status1001.Color(), "#687386") {
			order_status1001.UpdateColor("#687386"); changed = true
		}
		if !reflect.DeepEqual(order_status1001.DisplayOrder(), decimal.RequireFromString("1")) {
			order_status1001.UpdateDisplayOrder(decimal.RequireFromString("1")); changed = true
		}
		if !reflect.DeepEqual(order_status1001.Progress(), decimal.RequireFromString("0")) {
			order_status1001.UpdateProgress(decimal.RequireFromString("0")); changed = true
		}
		if changed { if _, err = order_status1001.AuditAs("reconcile model constant OrderStatus(1001)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap OrderStatus(1001): %w", err) } }
	}
	order_status1002, err := Q.OrderStatuses().WithIdIs(uint64(1002)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap OrderStatus(1002): %w", err) }
	if order_status1002 == nil {
		order_status1002, err = Q.OrderStatuses().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		order_status1002.UpdateId(uint64(1002))
		order_status1002.UpdateRetailGroupId(uint64(1))
		order_status1002.UpdateName("Confirmed")
		order_status1002.UpdateCode("CONFIRMED")
		order_status1002.UpdateColor("#415DC5")
		order_status1002.UpdateDisplayOrder(decimal.RequireFromString("2"))
		order_status1002.UpdateProgress(decimal.RequireFromString("50"))
		if _, err = order_status1002.AuditAs("create model constant OrderStatus(1002)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				order_status1002, err = Q.OrderStatuses().WithIdIs(uint64(1002)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && order_status1002 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if order_status1002 == nil { return fmt.Errorf("create bootstrap OrderStatus(1002): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(order_status1002.RetailGroupId(), uint64(1)) {
			order_status1002.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(order_status1002.Name(), "Confirmed") {
			order_status1002.UpdateName("Confirmed"); changed = true
		}
		if !reflect.DeepEqual(order_status1002.Code(), "CONFIRMED") {
			order_status1002.UpdateCode("CONFIRMED"); changed = true
		}
		if !reflect.DeepEqual(order_status1002.Color(), "#415DC5") {
			order_status1002.UpdateColor("#415DC5"); changed = true
		}
		if !reflect.DeepEqual(order_status1002.DisplayOrder(), decimal.RequireFromString("2")) {
			order_status1002.UpdateDisplayOrder(decimal.RequireFromString("2")); changed = true
		}
		if !reflect.DeepEqual(order_status1002.Progress(), decimal.RequireFromString("50")) {
			order_status1002.UpdateProgress(decimal.RequireFromString("50")); changed = true
		}
		if changed { if _, err = order_status1002.AuditAs("reconcile model constant OrderStatus(1002)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap OrderStatus(1002): %w", err) } }
	}
	order_status1003, err := Q.OrderStatuses().WithIdIs(uint64(1003)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap OrderStatus(1003): %w", err) }
	if order_status1003 == nil {
		order_status1003, err = Q.OrderStatuses().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		order_status1003.UpdateId(uint64(1003))
		order_status1003.UpdateRetailGroupId(uint64(1))
		order_status1003.UpdateName("Paid")
		order_status1003.UpdateCode("PAID")
		order_status1003.UpdateColor("#11744E")
		order_status1003.UpdateDisplayOrder(decimal.RequireFromString("3"))
		order_status1003.UpdateProgress(decimal.RequireFromString("100"))
		if _, err = order_status1003.AuditAs("create model constant OrderStatus(1003)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				order_status1003, err = Q.OrderStatuses().WithIdIs(uint64(1003)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && order_status1003 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if order_status1003 == nil { return fmt.Errorf("create bootstrap OrderStatus(1003): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(order_status1003.RetailGroupId(), uint64(1)) {
			order_status1003.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(order_status1003.Name(), "Paid") {
			order_status1003.UpdateName("Paid"); changed = true
		}
		if !reflect.DeepEqual(order_status1003.Code(), "PAID") {
			order_status1003.UpdateCode("PAID"); changed = true
		}
		if !reflect.DeepEqual(order_status1003.Color(), "#11744E") {
			order_status1003.UpdateColor("#11744E"); changed = true
		}
		if !reflect.DeepEqual(order_status1003.DisplayOrder(), decimal.RequireFromString("3")) {
			order_status1003.UpdateDisplayOrder(decimal.RequireFromString("3")); changed = true
		}
		if !reflect.DeepEqual(order_status1003.Progress(), decimal.RequireFromString("100")) {
			order_status1003.UpdateProgress(decimal.RequireFromString("100")); changed = true
		}
		if changed { if _, err = order_status1003.AuditAs("reconcile model constant OrderStatus(1003)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap OrderStatus(1003): %w", err) } }
	}
	order_status1004, err := Q.OrderStatuses().WithIdIs(uint64(1004)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap OrderStatus(1004): %w", err) }
	if order_status1004 == nil {
		order_status1004, err = Q.OrderStatuses().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		order_status1004.UpdateId(uint64(1004))
		order_status1004.UpdateRetailGroupId(uint64(1))
		order_status1004.UpdateName("Cancelled")
		order_status1004.UpdateCode("CANCELLED")
		order_status1004.UpdateColor("#A04B36")
		order_status1004.UpdateDisplayOrder(decimal.RequireFromString("4"))
		order_status1004.UpdateProgress(decimal.RequireFromString("0"))
		if _, err = order_status1004.AuditAs("create model constant OrderStatus(1004)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				order_status1004, err = Q.OrderStatuses().WithIdIs(uint64(1004)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && order_status1004 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if order_status1004 == nil { return fmt.Errorf("create bootstrap OrderStatus(1004): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(order_status1004.RetailGroupId(), uint64(1)) {
			order_status1004.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(order_status1004.Name(), "Cancelled") {
			order_status1004.UpdateName("Cancelled"); changed = true
		}
		if !reflect.DeepEqual(order_status1004.Code(), "CANCELLED") {
			order_status1004.UpdateCode("CANCELLED"); changed = true
		}
		if !reflect.DeepEqual(order_status1004.Color(), "#A04B36") {
			order_status1004.UpdateColor("#A04B36"); changed = true
		}
		if !reflect.DeepEqual(order_status1004.DisplayOrder(), decimal.RequireFromString("4")) {
			order_status1004.UpdateDisplayOrder(decimal.RequireFromString("4")); changed = true
		}
		if !reflect.DeepEqual(order_status1004.Progress(), decimal.RequireFromString("0")) {
			order_status1004.UpdateProgress(decimal.RequireFromString("0")); changed = true
		}
		if changed { if _, err = order_status1004.AuditAs("reconcile model constant OrderStatus(1004)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap OrderStatus(1004): %w", err) } }
	}
	refund_status1001, err := Q.RefundStatuses().WithIdIs(uint64(1001)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap RefundStatus(1001): %w", err) }
	if refund_status1001 == nil {
		refund_status1001, err = Q.RefundStatuses().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		refund_status1001.UpdateId(uint64(1001))
		refund_status1001.UpdateRetailGroupId(uint64(1))
		refund_status1001.UpdateName("Requested")
		refund_status1001.UpdateCode("REQUESTED")
		refund_status1001.UpdateColor("#687386")
		refund_status1001.UpdateDisplayOrder(decimal.RequireFromString("1"))
		refund_status1001.UpdateProgress(decimal.RequireFromString("0"))
		if _, err = refund_status1001.AuditAs("create model constant RefundStatus(1001)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				refund_status1001, err = Q.RefundStatuses().WithIdIs(uint64(1001)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && refund_status1001 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if refund_status1001 == nil { return fmt.Errorf("create bootstrap RefundStatus(1001): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(refund_status1001.RetailGroupId(), uint64(1)) {
			refund_status1001.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(refund_status1001.Name(), "Requested") {
			refund_status1001.UpdateName("Requested"); changed = true
		}
		if !reflect.DeepEqual(refund_status1001.Code(), "REQUESTED") {
			refund_status1001.UpdateCode("REQUESTED"); changed = true
		}
		if !reflect.DeepEqual(refund_status1001.Color(), "#687386") {
			refund_status1001.UpdateColor("#687386"); changed = true
		}
		if !reflect.DeepEqual(refund_status1001.DisplayOrder(), decimal.RequireFromString("1")) {
			refund_status1001.UpdateDisplayOrder(decimal.RequireFromString("1")); changed = true
		}
		if !reflect.DeepEqual(refund_status1001.Progress(), decimal.RequireFromString("0")) {
			refund_status1001.UpdateProgress(decimal.RequireFromString("0")); changed = true
		}
		if changed { if _, err = refund_status1001.AuditAs("reconcile model constant RefundStatus(1001)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap RefundStatus(1001): %w", err) } }
	}
	refund_status1002, err := Q.RefundStatuses().WithIdIs(uint64(1002)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap RefundStatus(1002): %w", err) }
	if refund_status1002 == nil {
		refund_status1002, err = Q.RefundStatuses().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		refund_status1002.UpdateId(uint64(1002))
		refund_status1002.UpdateRetailGroupId(uint64(1))
		refund_status1002.UpdateName("Settled")
		refund_status1002.UpdateCode("SETTLED")
		refund_status1002.UpdateColor("#11744E")
		refund_status1002.UpdateDisplayOrder(decimal.RequireFromString("2"))
		refund_status1002.UpdateProgress(decimal.RequireFromString("100"))
		if _, err = refund_status1002.AuditAs("create model constant RefundStatus(1002)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				refund_status1002, err = Q.RefundStatuses().WithIdIs(uint64(1002)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && refund_status1002 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if refund_status1002 == nil { return fmt.Errorf("create bootstrap RefundStatus(1002): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(refund_status1002.RetailGroupId(), uint64(1)) {
			refund_status1002.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(refund_status1002.Name(), "Settled") {
			refund_status1002.UpdateName("Settled"); changed = true
		}
		if !reflect.DeepEqual(refund_status1002.Code(), "SETTLED") {
			refund_status1002.UpdateCode("SETTLED"); changed = true
		}
		if !reflect.DeepEqual(refund_status1002.Color(), "#11744E") {
			refund_status1002.UpdateColor("#11744E"); changed = true
		}
		if !reflect.DeepEqual(refund_status1002.DisplayOrder(), decimal.RequireFromString("2")) {
			refund_status1002.UpdateDisplayOrder(decimal.RequireFromString("2")); changed = true
		}
		if !reflect.DeepEqual(refund_status1002.Progress(), decimal.RequireFromString("100")) {
			refund_status1002.UpdateProgress(decimal.RequireFromString("100")); changed = true
		}
		if changed { if _, err = refund_status1002.AuditAs("reconcile model constant RefundStatus(1002)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap RefundStatus(1002): %w", err) } }
	}
	refund_status1003, err := Q.RefundStatuses().WithIdIs(uint64(1003)).Comment("what: locate generated bootstrap entity").Purpose("why: idempotent runtime bootstrap").ExecuteForOne(context)
	if err != nil { return fmt.Errorf("query bootstrap RefundStatus(1003): %w", err) }
	if refund_status1003 == nil {
		refund_status1003, err = Q.RefundStatuses().Comment("Create generated bootstrap entity").Purpose("Initialize runtime bootstrap").NewEntity(context)
		if err != nil { return err }
		refund_status1003.UpdateId(uint64(1003))
		refund_status1003.UpdateRetailGroupId(uint64(1))
		refund_status1003.UpdateName("Rejected")
		refund_status1003.UpdateCode("REJECTED")
		refund_status1003.UpdateColor("#A04B36")
		refund_status1003.UpdateDisplayOrder(decimal.RequireFromString("3"))
		refund_status1003.UpdateProgress(decimal.RequireFromString("0"))
		if _, err = refund_status1003.AuditAs("create model constant RefundStatus(1003)").Save(context); err != nil {
			createErr := err
			// A concurrent bootstrap may have inserted the same fixed identity.
			for attempt := 0; attempt < 5; attempt++ {
				refund_status1003, err = Q.RefundStatuses().WithIdIs(uint64(1003)).Comment("what: recover concurrent bootstrap").Purpose("why: make generated bootstrap idempotent").ExecuteForOne(context)
				if err == nil && refund_status1003 != nil { break }
				if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
			}
			if refund_status1003 == nil { return fmt.Errorf("create bootstrap RefundStatus(1003): %w", createErr) }
		}
	}
	{
		changed := false
		if !reflect.DeepEqual(refund_status1003.RetailGroupId(), uint64(1)) {
			refund_status1003.UpdateRetailGroupId(uint64(1)); changed = true
		}
		if !reflect.DeepEqual(refund_status1003.Name(), "Rejected") {
			refund_status1003.UpdateName("Rejected"); changed = true
		}
		if !reflect.DeepEqual(refund_status1003.Code(), "REJECTED") {
			refund_status1003.UpdateCode("REJECTED"); changed = true
		}
		if !reflect.DeepEqual(refund_status1003.Color(), "#A04B36") {
			refund_status1003.UpdateColor("#A04B36"); changed = true
		}
		if !reflect.DeepEqual(refund_status1003.DisplayOrder(), decimal.RequireFromString("3")) {
			refund_status1003.UpdateDisplayOrder(decimal.RequireFromString("3")); changed = true
		}
		if !reflect.DeepEqual(refund_status1003.Progress(), decimal.RequireFromString("0")) {
			refund_status1003.UpdateProgress(decimal.RequireFromString("0")); changed = true
		}
		if changed { if _, err = refund_status1003.AuditAs("reconcile model constant RefundStatus(1003)").Save(context); err != nil { return fmt.Errorf("reconcile bootstrap RefundStatus(1003): %w", err) } }
	}
	return nil
}

func ensureGeneratedBootstrap(context *runtime.UserContext) error {
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		if err = ensureGeneratedBootstrapOnce(context); err == nil { return nil }
		if attempt < 4 { time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond) }
	}
	return fmt.Errorf("generated bootstrap did not converge after bounded retry: %w", err)
}


func Module() *runtime.RuntimeModule {
	module := runtime.NewRuntimeModule().Checkers(&generatedCheckerRegistry{}).CheckerPresentation(generatedCheckerPresentation)
	{
		descriptor := core.NewEntityDescriptor("Retail Group").
			TableName("retail_group_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Relation(core.NewRelationDescriptor("salesRegionList", "Sales Region").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("memberAccountList", "Member Account").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("productCategoryList", "Product Category").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("salesChannelList", "Sales Channel").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("orderStatusList", "Order Status").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("refundStatusList", "Refund Status").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Region").
			TableName("sales_region_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("region_code", core.TypeText).ColumnName("region_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("retailStoreList", "Retail Store").LocalKey("id").ForeignKey("sales_region_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Retail Store").
			TableName("retail_store_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("store_code", core.TypeText).ColumnName("store_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("floor_sqm", core.TypeI64).ColumnName("floor_sqm").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("sales_region_id", core.TypeU64).ColumnName("sales_region").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("salesRegionEntity", "Sales Region").CanonicalKey("sales_region").LocalKey("sales_region_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("retail_store_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Member Account").
			TableName("member_account_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("member_code", core.TypeText).ColumnName("member_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("member_account_id").Many())
		descriptor.AuditMaskFields([]string{"member_code"})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Product Category").
			TableName("product_category_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("category_code", core.TypeText).ColumnName("category_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("stockItemList", "Stock Item").LocalKey("id").ForeignKey("product_category_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Stock Item").
			TableName("stock_item_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("sku_code", core.TypeText).ColumnName("sku_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("product_category_id", core.TypeU64).ColumnName("product_category").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("productCategoryEntity", "Product Category").CanonicalKey("product_category").LocalKey("product_category_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesLineList", "Sales Line").LocalKey("id").ForeignKey("stock_item_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Channel").
			TableName("sales_channel_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("code", core.TypeText).ColumnName("code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("color", core.TypeText).ColumnName("color").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("display_order", core.TypeDecimal).ColumnName("display_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("progress", core.TypeDecimal).ColumnName("progress").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("sales_channel_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Order Status").
			TableName("order_status_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("code", core.TypeText).ColumnName("code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("color", core.TypeText).ColumnName("color").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("display_order", core.TypeDecimal).ColumnName("display_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("progress", core.TypeDecimal).ColumnName("progress").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("order_status_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Order").
			TableName("sales_order_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("order_number", core.TypeText).ColumnName("order_number").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("business_date", core.TypeDate).ColumnName("business_date").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("currency_code", core.TypeText).ColumnName("currency_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("total_minor", core.TypeI64).ColumnName("total_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("cost_minor", core.TypeI64).ColumnName("cost_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_store_id", core.TypeU64).ColumnName("retail_store").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("member_account_id", core.TypeU64).ColumnName("member_account").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("sales_channel_id", core.TypeU64).ColumnName("sales_channel").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("order_status_id", core.TypeU64).ColumnName("order_status").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailStoreEntity", "Retail Store").CanonicalKey("retail_store").LocalKey("retail_store_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("memberAccountEntity", "Member Account").CanonicalKey("member_account").LocalKey("member_account_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesChannelEntity", "Sales Channel").CanonicalKey("sales_channel").LocalKey("sales_channel_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("orderStatusEntity", "Order Status").CanonicalKey("order_status").LocalKey("order_status_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesLineList", "Sales Line").LocalKey("id").ForeignKey("sales_order_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Line").
			TableName("sales_line_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("quantity", core.TypeI64).ColumnName("quantity").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("unit_price_minor", core.TypeI64).ColumnName("unit_price_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("discount_minor", core.TypeI64).ColumnName("discount_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("line_amount_minor", core.TypeI64).ColumnName("line_amount_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("unit_cost_minor", core.TypeI64).ColumnName("unit_cost_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("sales_order_id", core.TypeU64).ColumnName("sales_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("stock_item_id", core.TypeU64).ColumnName("stock_item").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("salesOrderEntity", "Sales Order").CanonicalKey("sales_order").LocalKey("sales_order_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("stockItemEntity", "Stock Item").CanonicalKey("stock_item").LocalKey("stock_item_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("returnCreditList", "Return Credit").LocalKey("id").ForeignKey("sales_line_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Refund Status").
			TableName("refund_status_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("code", core.TypeText).ColumnName("code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("color", core.TypeText).ColumnName("color").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("display_order", core.TypeDecimal).ColumnName("display_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("progress", core.TypeDecimal).ColumnName("progress").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("returnCreditList", "Return Credit").LocalKey("id").ForeignKey("refund_status_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	{
		descriptor := core.NewEntityDescriptor("Return Credit").
			TableName("return_credit_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("credit_number", core.TypeText).ColumnName("credit_number").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("credit_date", core.TypeDate).ColumnName("credit_date").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("returned_units", core.TypeI64).ColumnName("returned_units").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("refund_minor", core.TypeI64).ColumnName("refund_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("recovered_cost_minor", core.TypeI64).ColumnName("recovered_cost_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("sales_line_id", core.TypeU64).ColumnName("sales_line").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("refund_status_id", core.TypeU64).ColumnName("refund_status").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("salesLineEntity", "Sales Line").CanonicalKey("sales_line").LocalKey("sales_line_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("refundStatusEntity", "Refund Status").CanonicalKey("refund_status").LocalKey("refund_status_id").ForeignKey("id"))
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.Entity(descriptor)
	}
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("RetailGroup", []string{"id", "name", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("SalesRegion", []string{"id", "retail_group", "region_code", "name", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("RetailStore", []string{"id", "sales_region", "store_code", "name", "floor_sqm", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("MemberAccount", []string{"id", "retail_group", "member_code", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("ProductCategory", []string{"id", "retail_group", "name", "category_code", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("StockItem", []string{"id", "product_category", "sku_code", "name", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("SalesChannel", []string{"retail_group", "id", "name", "code", "color", "display_order", "progress", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("OrderStatus", []string{"retail_group", "id", "name", "code", "color", "display_order", "progress", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("SalesOrder", []string{"id", "retail_store", "member_account", "sales_channel", "order_status", "order_number", "business_date", "currency_code", "total_minor", "cost_minor", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("SalesLine", []string{"id", "sales_order", "stock_item", "quantity", "unit_price_minor", "discount_minor", "line_amount_minor", "unit_cost_minor", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("RefundStatus", []string{"retail_group", "id", "name", "code", "color", "display_order", "progress", "version"}, runtime.JsonFieldCamelCase))
	module.WireEntity(runtime.MustCreateWireEntityMetadataWithCanonicalAliases("ReturnCredit", []string{"id", "sales_line", "refund_status", "credit_number", "credit_date", "returned_units", "refund_minor", "recovered_cost_minor", "create_time", "update_time", "version"}, runtime.JsonFieldCamelCase))
	return module
}

type generatedCheckerRegistry struct{}

func (r *generatedCheckerRegistry) CheckAndFix(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	switch input.Entity {
	case "Retail Group":
		return checkRetailGroup(context, input)
	case "Sales Region":
		return checkSalesRegion(context, input)
	case "Retail Store":
		return checkRetailStore(context, input)
	case "Member Account":
		return checkMemberAccount(context, input)
	case "Product Category":
		return checkProductCategory(context, input)
	case "Stock Item":
		return checkStockItem(context, input)
	case "Sales Channel":
		return checkSalesChannel(context, input)
	case "Order Status":
		return checkOrderStatus(context, input)
	case "Sales Order":
		return checkSalesOrder(context, input)
	case "Sales Line":
		return checkSalesLine(context, input)
	case "Refund Status":
		return checkRefundStatus(context, input)
	case "Return Credit":
		return checkReturnCredit(context, input)
	default:
		return nil
	}
}


func checkRetailGroup(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "RetailGroup" } }
	return results
}

func checkSalesRegion(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["retail_group"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("retail_group")})
	}

	if value, exists := input.Values["region_code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("region_code")})
	}
	if value, exists := input.Values["region_code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("region_code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "SalesRegion" } }
	return results
}

func checkRetailStore(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["sales_region"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("sales_region")})
	}

	if value, exists := input.Values["store_code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("store_code")})
	}
	if value, exists := input.Values["store_code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("store_code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["floor_sqm"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("floor_sqm")})
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "RetailStore" } }
	return results
}

func checkMemberAccount(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["retail_group"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("retail_group")})
	}

	if value, exists := input.Values["member_code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("member_code")})
	}
	if value, exists := input.Values["member_code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("member_code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "MemberAccount" } }
	return results
}

func checkProductCategory(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["retail_group"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("retail_group")})
	}

	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["category_code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("category_code")})
	}
	if value, exists := input.Values["category_code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("category_code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "ProductCategory" } }
	return results
}

func checkStockItem(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["product_category"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("product_category")})
	}

	if value, exists := input.Values["sku_code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("sku_code")})
	}
	if value, exists := input.Values["sku_code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("sku_code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "StockItem" } }
	return results
}

func checkSalesChannel(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if value, exists := input.Values["retail_group"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("retail_group")})
	}


	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("code")})
	}
	if value, exists := input.Values["code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["color"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("color")})
	}
	if value, exists := input.Values["color"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("color"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["display_order"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("display_order")})
	}

	if value, exists := input.Values["progress"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("progress")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "SalesChannel" } }
	return results
}

func checkOrderStatus(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if value, exists := input.Values["retail_group"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("retail_group")})
	}


	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("code")})
	}
	if value, exists := input.Values["code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["color"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("color")})
	}
	if value, exists := input.Values["color"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("color"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["display_order"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("display_order")})
	}

	if value, exists := input.Values["progress"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("progress")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "OrderStatus" } }
	return results
}

func checkSalesOrder(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["retail_store"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("retail_store")})
	}

	if value, exists := input.Values["member_account"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("member_account")})
	}

	if value, exists := input.Values["sales_channel"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("sales_channel")})
	}

	if value, exists := input.Values["order_status"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("order_status")})
	}

	if value, exists := input.Values["order_number"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("order_number")})
	}
	if value, exists := input.Values["order_number"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("order_number"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["business_date"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("business_date")})
	}

	if value, exists := input.Values["currency_code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("currency_code")})
	}
	if value, exists := input.Values["currency_code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("currency_code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["total_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("total_minor")})
	}

	if value, exists := input.Values["cost_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("cost_minor")})
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "SalesOrder" } }
	return results
}

func checkSalesLine(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["sales_order"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("sales_order")})
	}

	if value, exists := input.Values["stock_item"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("stock_item")})
	}

	if value, exists := input.Values["quantity"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("quantity")})
	}

	if value, exists := input.Values["unit_price_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("unit_price_minor")})
	}

	if value, exists := input.Values["discount_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("discount_minor")})
	}

	if value, exists := input.Values["line_amount_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("line_amount_minor")})
	}

	if value, exists := input.Values["unit_cost_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("unit_cost_minor")})
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "SalesLine" } }
	return results
}

func checkRefundStatus(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if value, exists := input.Values["retail_group"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("retail_group")})
	}


	if value, exists := input.Values["name"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("name")})
	}
	if value, exists := input.Values["name"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("name"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["code"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("code")})
	}
	if value, exists := input.Values["code"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("code"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["color"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("color")})
	}
	if value, exists := input.Values["color"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("color"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["display_order"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("display_order")})
	}

	if value, exists := input.Values["progress"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("progress")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "RefundStatus" } }
	return results
}

func checkReturnCredit(context *runtime.UserContext, input *runtime.CheckAndFixInput) []runtime.CheckResult {
	results := make([]runtime.CheckResult, 0)
	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "create_time", "now"); failure != nil { results = append(results, *failure) }
	}

	if input.Operation == core.MutationInsert {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}
	if input.Operation == core.MutationUpdate {
		if failure := context.ApplyContextFix(input, "update_time", "now"); failure != nil { results = append(results, *failure) }
	}


	if value, exists := input.Values["sales_line"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("sales_line")})
	}

	if value, exists := input.Values["refund_status"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("refund_status")})
	}

	if value, exists := input.Values["credit_number"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("credit_number")})
	}
	if value, exists := input.Values["credit_number"]; exists {
		if text, ok := value.V.(string); ok && len([]rune(text)) > 100 { results = append(results, runtime.CheckResult{RuleID: "max_length", CanonicalLocation: runtime.Location().Property("credit_number"), InputValue: text, SystemValue: 100}) }
	}

	if value, exists := input.Values["credit_date"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("credit_date")})
	}

	if value, exists := input.Values["returned_units"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("returned_units")})
	}

	if value, exists := input.Values["refund_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("refund_minor")})
	}

	if value, exists := input.Values["recovered_cost_minor"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("recovered_cost_minor")})
	}

	if value, exists := input.Values["create_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("create_time")})
	}

	if value, exists := input.Values["update_time"]; (input.Operation == core.MutationInsert && !exists) || (exists && value.V == nil) {
		results = append(results, runtime.CheckResult{RuleID: "required", CanonicalLocation: runtime.Location().Property("update_time")})
	}


	// The internal registry uses KSML entity keys; diagnostics use the
	// explicitly generated wire type, never a runtime case-conversion guess.
	for i := range results { if results[i].EntityType == "" { results[i].EntityType = "ReturnCredit" } }
	return results
}

func ModuleWithBehaviors() *runtime.RuntimeModule {
	module := runtime.NewRuntimeModule().Checkers(&generatedCheckerRegistry{}).CheckerPresentation(generatedCheckerPresentation)
	{
		descriptor := core.NewEntityDescriptor("Retail Group").
			TableName("retail_group_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Relation(core.NewRelationDescriptor("salesRegionList", "Sales Region").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("memberAccountList", "Member Account").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("productCategoryList", "Product Category").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("salesChannelList", "Sales Channel").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("orderStatusList", "Order Status").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.Relation(core.NewRelationDescriptor("refundStatusList", "Refund Status").LocalKey("id").ForeignKey("retail_group_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&retail_group.RetailGroupBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Region").
			TableName("sales_region_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("region_code", core.TypeText).ColumnName("region_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("retailStoreList", "Retail Store").LocalKey("id").ForeignKey("sales_region_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&sales_region.SalesRegionBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Retail Store").
			TableName("retail_store_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("store_code", core.TypeText).ColumnName("store_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("floor_sqm", core.TypeI64).ColumnName("floor_sqm").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("sales_region_id", core.TypeU64).ColumnName("sales_region").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("salesRegionEntity", "Sales Region").CanonicalKey("sales_region").LocalKey("sales_region_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("retail_store_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&retail_store.RetailStoreBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Member Account").
			TableName("member_account_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("member_code", core.TypeText).ColumnName("member_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("member_account_id").Many())
		descriptor.AuditMaskFields([]string{"member_code"})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&member_account.MemberAccountBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Product Category").
			TableName("product_category_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("category_code", core.TypeText).ColumnName("category_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("stockItemList", "Stock Item").LocalKey("id").ForeignKey("product_category_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&product_category.ProductCategoryBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Stock Item").
			TableName("stock_item_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("sku_code", core.TypeText).ColumnName("sku_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("product_category_id", core.TypeU64).ColumnName("product_category").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("productCategoryEntity", "Product Category").CanonicalKey("product_category").LocalKey("product_category_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesLineList", "Sales Line").LocalKey("id").ForeignKey("stock_item_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&stock_item.StockItemBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Channel").
			TableName("sales_channel_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("code", core.TypeText).ColumnName("code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("color", core.TypeText).ColumnName("color").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("display_order", core.TypeDecimal).ColumnName("display_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("progress", core.TypeDecimal).ColumnName("progress").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("sales_channel_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&sales_channel.SalesChannelBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Order Status").
			TableName("order_status_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("code", core.TypeText).ColumnName("code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("color", core.TypeText).ColumnName("color").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("display_order", core.TypeDecimal).ColumnName("display_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("progress", core.TypeDecimal).ColumnName("progress").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesOrderList", "Sales Order").LocalKey("id").ForeignKey("order_status_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&order_status.OrderStatusBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Order").
			TableName("sales_order_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("order_number", core.TypeText).ColumnName("order_number").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("business_date", core.TypeDate).ColumnName("business_date").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("currency_code", core.TypeText).ColumnName("currency_code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("total_minor", core.TypeI64).ColumnName("total_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("cost_minor", core.TypeI64).ColumnName("cost_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_store_id", core.TypeU64).ColumnName("retail_store").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("member_account_id", core.TypeU64).ColumnName("member_account").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("sales_channel_id", core.TypeU64).ColumnName("sales_channel").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("order_status_id", core.TypeU64).ColumnName("order_status").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailStoreEntity", "Retail Store").CanonicalKey("retail_store").LocalKey("retail_store_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("memberAccountEntity", "Member Account").CanonicalKey("member_account").LocalKey("member_account_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesChannelEntity", "Sales Channel").CanonicalKey("sales_channel").LocalKey("sales_channel_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("orderStatusEntity", "Order Status").CanonicalKey("order_status").LocalKey("order_status_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("salesLineList", "Sales Line").LocalKey("id").ForeignKey("sales_order_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&sales_order.SalesOrderBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Sales Line").
			TableName("sales_line_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("quantity", core.TypeI64).ColumnName("quantity").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("unit_price_minor", core.TypeI64).ColumnName("unit_price_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("discount_minor", core.TypeI64).ColumnName("discount_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("line_amount_minor", core.TypeI64).ColumnName("line_amount_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("unit_cost_minor", core.TypeI64).ColumnName("unit_cost_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("sales_order_id", core.TypeU64).ColumnName("sales_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("stock_item_id", core.TypeU64).ColumnName("stock_item").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("salesOrderEntity", "Sales Order").CanonicalKey("sales_order").LocalKey("sales_order_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("stockItemEntity", "Stock Item").CanonicalKey("stock_item").LocalKey("stock_item_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("returnCreditList", "Return Credit").LocalKey("id").ForeignKey("sales_line_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&sales_line.SalesLineBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Refund Status").
			TableName("refund_status_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("name", core.TypeText).ColumnName("name").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("code", core.TypeText).ColumnName("code").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("color", core.TypeText).ColumnName("color").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("display_order", core.TypeDecimal).ColumnName("display_order").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("progress", core.TypeDecimal).ColumnName("progress").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("retail_group_id", core.TypeU64).ColumnName("retail_group").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("retailGroupEntity", "Retail Group").CanonicalKey("retail_group").LocalKey("retail_group_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("returnCreditList", "Return Credit").LocalKey("id").ForeignKey("refund_status_id").Many())
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&refund_status.RefundStatusBehavior{},
		)
	}
	{
		descriptor := core.NewEntityDescriptor("Return Credit").
			TableName("return_credit_data")
		descriptor.Property(core.NewPropertyDescriptor("id", core.TypeU64).ColumnName("id").NotNull().Id())
		descriptor.Property(core.NewPropertyDescriptor("credit_number", core.TypeText).ColumnName("credit_number").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("credit_date", core.TypeDate).ColumnName("credit_date").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("returned_units", core.TypeI64).ColumnName("returned_units").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("refund_minor", core.TypeI64).ColumnName("refund_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("recovered_cost_minor", core.TypeI64).ColumnName("recovered_cost_minor").Int32().NotNull())
		descriptor.Property(core.NewPropertyDescriptor("create_time", core.TypeTimestamp).ColumnName("create_time").OnCreateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("update_time", core.TypeTimestamp).ColumnName("update_time").OnCreateFromContext("now").OnUpdateFromContext("now").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("version", core.TypeI64).ColumnName("version").NotNull().Version())
		descriptor.Property(core.NewPropertyDescriptor("sales_line_id", core.TypeU64).ColumnName("sales_line").NotNull())
		descriptor.Property(core.NewPropertyDescriptor("refund_status_id", core.TypeU64).ColumnName("refund_status").NotNull())
		descriptor.Relation(core.NewRelationDescriptor("salesLineEntity", "Sales Line").CanonicalKey("sales_line").LocalKey("sales_line_id").ForeignKey("id"))
		descriptor.Relation(core.NewRelationDescriptor("refundStatusEntity", "Refund Status").CanonicalKey("refund_status").LocalKey("refund_status_id").ForeignKey("id"))
		descriptor.AuditMaskFields([]string{})
		for _, property := range descriptor.Properties { property.LogPolicy = "plain" }
		module.EntityWithBehavior(
			descriptor,
			&return_credit.ReturnCreditBehavior{},
		)
	}
	return module
}

type schemaProviderAdapter struct {
	metadata runtime.MetadataStore
}

func (a *schemaProviderAdapter) GetEntity(name string) *core.EntityDescriptor {
	return a.metadata.Entity(name)
}

func ServiceRuntimeFromEnv() (*runtime.UserContext, error) {
	dbUrl := os.Getenv("RETAIL_INSIGHT_SERVICE_CORE_DATABASE_URL")
	if dbUrl == "" {
		return nil, fmt.Errorf("missing environment variable RETAIL_INSIGHT_SERVICE_CORE_DATABASE_URL")
	}

	db, err := provider.OpenDatabase(dbUrl)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	module := ModuleWithBehaviors()
	context := module.IntoContext()

	dialect := &provider.SqliteDialect{}
	transport := provider.NewSqliteMutationExecutor(db)
	executor := teaql_sql.NewSqlDataServiceExecutor(dialect, transport, &schemaProviderAdapter{module.Metadata})

	context.InsertResource("dataService", executor)
	context.InsertResource("db", db)
	context.InstallDefaultInternalIdGenerator(transport)
	return context, nil
}

// EnsureSchema explicitly reconciles the generated module with the configured database.
// Installing Module() or starting ServiceRuntimeFromEnv never changes database schema.
func EnsureSchema(context *runtime.UserContext) error {
	if err := context.ExecuteSchema(runtime.SchemaExecutorFunc(func(schemaContext stdcontext.Context, metadata runtime.MetadataStore) error {
	db, ok := context.GetResource("db").(*sql.DB)
	if !ok || db == nil { return fmt.Errorf("db not found in UserContext") }
	if err := provider.EnsureSoundex(db); err != nil { return fmt.Errorf("register SQLite functions: %w", err) }
dialect := teaql_sql.SqlDialect(&provider.SqliteDialect{})
	for _, statement := range dialect.SchemaSetupSqls() {
		if _, err := db.ExecContext(schemaContext, statement); err != nil {
			return fmt.Errorf("initialize SQL dialect: %w", err)
		}
	}
	defaultDialect := &teaql_sql.DefaultSqlDialect{Dialect: dialect}
	for _, entity := range metadata.AllEntities() {
		statement, err := defaultDialect.CompileCreateTable(entity)
		if err != nil {
			return fmt.Errorf("compile schema for %s: %w", entity.Name, err)
		}
		if _, err := db.ExecContext(schemaContext, statement); err != nil {
			return fmt.Errorf("create table for %s: %w", entity.Name, err)
		}
		if err := provider.VerifyExactDecimalSchema(db, entity); err != nil {
					return fmt.Errorf("verify SQLite schema for %s: %w", entity.Name, err)
				}
		indexes, err := defaultDialect.SchemaIndexesSqls(entity)
		if err != nil {
			return fmt.Errorf("compile indexes for %s: %w", entity.Name, err)
		}
		for _, indexStatement := range indexes {
		if _, err := db.ExecContext(schemaContext, indexStatement); err != nil {
			return fmt.Errorf("create index for %s: %w", entity.Name, err)
		}
		}
	}
	return nil
	})); err != nil { return err }
	if err := ensureGeneratedBootstrap(context); err != nil { return err }
	return nil
}

