package main

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/teaql/teaql-golang/runtime"
	lib "retail-insight-service-core-workspace/lib"
	"retail-insight-service-core-workspace/lib/sales_order"
)

//go:embed seed.sql
var seed string

func orders() *sales_order.SalesOrderRequest {
	return lib.Q.SalesOrdersMinimal().
		WithBusinessDateGreaterThanOrEqualTo(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)).
		WithBusinessDateLessThan(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)).
		WithCurrencyCodeIs("CNY").
		CountAs("orders").SumTotalMinorAs("amount").Limit(100)
}

func paidOrders() *sales_order.SalesOrderRequest {
	return orders().WithOrderStatusIsPaid()
}

func report(ctx *runtime.UserContext) error {
	stores, err := lib.Q.RetailStoresMinimal().SelectStoreCode().
		StatsFromSalesOrdersAs("byStatus", orders().GroupByOrderStatusAs("status")).
		StatsFromSalesOrdersAs("byChannel", paidOrders().GroupBySalesChannelAs("channel")).
		StatsFromSalesOrdersAs("byMember", paidOrders().GroupByMemberAccountAs("member")).
		StatsFromSalesOrdersAs("byDay", paidOrders().GroupByBusinessDateAs("day")).
		OrderByStoreCodeAsc().Limit(10).
		Comment("Load October CNY order groups for each store, including empty stores").
		Purpose("Compare the order pipeline with paid sales by channel, member and day").
		ExecuteForList(ctx)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(os.Stdout)
	for _, store := range stores.Data {
		if err := encoder.Encode(store); err != nil {
			return err
		}
	}
	return nil
}

func run() error {
	dir, err := os.MkdirTemp("", "retail-stats-from-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "retail.sqlite")
	if err := os.Setenv("RETAIL_INSIGHT_SERVICE_CORE_DATABASE_URL", path); err != nil {
		return err
	}
	ctx, err := lib.ServiceRuntimeFromEnv()
	if err != nil {
		return err
	}
	db := ctx.GetResource("db").(*sql.DB)
	defer db.Close()
	if err := lib.EnsureSchema(ctx); err != nil {
		return err
	}
	if _, err := db.Exec(seed); err != nil {
		return err
	}
	return report(ctx)
}

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}
