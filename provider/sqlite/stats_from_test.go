package sqlite

import (
	"database/sql"
	"reflect"
	"testing"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/runtime"
	teaqlsql "github.com/teaql/teaql-golang/sql"
)

func TestStatsFromIndependentGroupsAndScalar(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
        CREATE TABLE store (id INTEGER PRIMARY KEY, version INTEGER);
        CREATE TABLE sale (id INTEGER PRIMARY KEY, version INTEGER, owner_id INTEGER, category_id INTEGER, amount INTEGER);
        INSERT INTO store VALUES(1,1),(2,1),(3,1);
        INSERT INTO sale VALUES(1,1,1,1,7),(2,1,1,2,12),(3,1,1,1,13),(4,1,2,1,30),(5,1,2,3,21);`)
	if err != nil {
		t.Fatal(err)
	}
	metadata := runtime.NewInMemoryMetadataStore()
	metadata.Register(core.NewEntityDescriptor("Store").TableName("store").
		Property(core.NewPropertyDescriptor("id", core.TypeI64).Id()).
		Property(core.NewPropertyDescriptor("version", core.TypeI64).Version()).
		Relation(core.NewRelationDescriptor("sales", "Sale").ForeignKey("owner").Many()))
	metadata.Register(core.NewEntityDescriptor("Sale").TableName("sale").
		Property(core.NewPropertyDescriptor("id", core.TypeI64).Id()).
		Property(core.NewPropertyDescriptor("version", core.TypeI64).Version()).
		Property(core.NewPropertyDescriptor("owner", core.TypeI64).ColumnName("owner_id")).
		Property(core.NewPropertyDescriptor("category", core.TypeI64).ColumnName("category_id")).
		Property(core.NewPropertyDescriptor("amount", core.TypeI64)))
	service := runtime.NewRuntimeDataService(metadata,
		teaqlsql.NewSqlDataServiceExecutor(&SqliteDialect{}, NewSqliteMutationExecutor(db), metadata))
	ctx := runtime.NewUserContext()
	ctx.DisableSqlLog()
	parent := func() *core.SelectQuery {
		return core.NewSelectQuery("Store").OrderAsc("id").Limit(10).
			Comment("Read grouped sales").Purpose("Check per-store statistics")
	}
	orders := func() *core.SelectQuery { return core.NewSelectQuery("Sale").Limit(10) }
	query := parent()
	attach := func(alias string, child *core.SelectQuery, scalar bool) {
		t.Helper()
		if err := query.StatsFrom("sales", alias, child, scalar, nil); err != nil {
			t.Fatal(err)
		}
	}
	grouped := orders().WithGroupBy("category").ProjectExpr("kind", core.ExprColumnNode("category")).
		Count("orders").Sum("amount", "total")
	attach("all", grouped, false)
	attach("last", grouped.OrderDesc("category").Limit(1), false)
	attach("selected", grouped.WithFilter(core.ExprEq("category", core.ValI64(1))), false)
	attach("total", orders().Sum("amount", "sum"), true)
	attach("count", orders(), true)
	group := func(kind, count, total int64) core.Value {
		return core.ValObject(core.Record{"kind": core.ValI64(kind), "orders": core.ValI64(count), "total": core.ValI64(total)})
	}
	expected := [][]core.Value{{group(1, 2, 20), group(2, 1, 12)}, {group(1, 1, 30), group(3, 1, 21)}, {}}
	for repeat := 0; repeat < 2; repeat++ {
		rows, err := service.FetchAll(ctx, query)
		if err != nil || len(rows) != 3 {
			t.Fatalf("read: %v %v", err, rows)
		}
		for i, groups := range expected {
			first, last := []core.Value{}, []core.Value{}
			if len(groups) > 0 {
				first, last = groups[:1], groups[1:]
			}
			for name, want := range map[string]any{
				"all": groups, "last": last, "selected": first,
				"total": []any{int64(32), int64(51), nil}[i],
				"count": []int64{3, 2, 0}[i],
			} {
				got, ok := rows[i][name]
				if !ok || !reflect.DeepEqual(got.V, want) {
					t.Fatalf("store %d %s: got %#v want %#v", i+1, name, got.V, want)
				}
			}
		}
	}
	if query.StatsFrom("sales", "all", orders(), false, nil) == nil {
		t.Fatal("duplicate parent alias accepted")
	}
	if parent().StatsFrom("sales", "mixed", grouped, true, nil) == nil {
		t.Fatal("grouped scalar accepted")
	}
	if parent().StatsFrom("sales", "mixed", orders().Count("n").Sum("amount", "a"), true, nil) == nil {
		t.Fatal("multiple scalar measures accepted")
	}
	if parent().StatsFrom("sales", "mixed", orders().WithGroupBy("category").Count("category"), false, nil) == nil {
		t.Fatal("overlapping group and measure aliases accepted")
	}
	for alias, child := range map[string]*core.SelectQuery{
		"id": orders(), "wrong": core.NewSelectQuery("Store"), "ownerKey": orders().Count("owner_id"),
	} {
		invalid := parent()
		if err := invalid.StatsFrom("sales", alias, child, false, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := service.FetchAll(ctx, invalid); err == nil {
			t.Fatalf("invalid statsFrom %q accepted", alias)
		}
	}
}
