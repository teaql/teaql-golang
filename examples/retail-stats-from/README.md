# Case 008 · Retail statistics with a typed query

From the repository root, use Go 1.18+ with CGO and a C compiler and run

```sh
bash examples/retail-stats-from/verify.sh
```

The script loads this checkout's runtime and the included [generated library](golang-lib-core/).
It creates a temporary SQLite database, runs [main.go](main.go), checks every store
against [expected.jsonl](expected.jsonl), and removes the database.

## What the query asks

[The report](main.go) calls `ExecuteForList` once. Four
`StatsFromSalesOrdersAs` calls on the same store request each accept a
generated `*sales_order.SalesOrderRequest`. SQLite groups matching orders by store and by
the requested dimension. Each child query computes its own count and sum across
all selected stores. The generated `MarshalJSON` method writes each store
with its four result lists. The application performs no further grouping.

| Output | Group | October 2026 CNY orders included |
| --- | --- | --- |
| `byStatus` | Order status | All |
| `byChannel` | Sales channel | Paid |
| `byMember` | Member account | Paid |
| `byDay` | Business date | Paid |

One typed request can execute several SQL statements. This example reads up
to ten stores and up to 100 groups per dimension **per store**. A child limit
applies independently to each store. The unaliased method
`StatsFromSalesOrders(child)` uses `refinements`. Pass `true` as the third argument
to the aliased method only for one ungrouped measure.

## Reading the output

Each group includes `orders` and `amount` in CNY minor units. In the
[fixture](seed.sql), E1 has a draft (1001) worth 10000 and a paid order
(1003) worth 20000. E2 has two paid orders totaling 120000, split across
online (1001) and counter (1002), two members (A = 1, B = 2) and two days.
E3 has four empty lists. The November order and the USD order are excluded.

The generated requests come from [model.xml](model.xml). With a generator
that includes this feature, inspect the relation and grouping APIs with

```sh
cd examples/retail-stats-from
cargo teaql golang-assist-query/retail_store.sales_order_list --input model.xml
cargo teaql golang-assist-query/sales_order.business_date --input model.xml
```

The checked-in sources allow the example to run without a generation service.
