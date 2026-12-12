//go:build teaql_object_reference_source

package lib

import (
	"encoding/json"
	"testing"

	"first-order-service-core-workspace/lib/internal/generatedjson"
	"first-order-service-core-workspace/lib/purchase_order"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/objectreference"
	"github.com/teaql/teaql-golang/runtime"
)

func TestGeneratedObjectReferenceJSON(t *testing.T) {
	t.Setenv("TEAQL_SECURE_DOC_REF_KEY", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	app, err := (objectreference.Builder{}).EnableDefault().Build()
	if err != nil {
		t.Fatal(err)
	}
	ctx := app.Bind(runtime.NewUserContext())
	adapter := objectreference.TypedJSON[*purchase_order.PurchaseOrder]{
		Model: generatedjson.Model, EntityName: "purchase_order",
		Hydrate: func(record core.Record) (*purchase_order.PurchaseOrder, error) {
			return purchase_order.TeaqlPurchaseOrderFromJSONRecord(record, teaqlEntityFromJSONRecord)
		},
	}
	source, err := PurchaseOrderFromJSON([]byte("{\"id\":\"7\",\"version\":\"-2\",\"description\":\"before\",\"platform\":{\"id\":\"5\",\"version\":\"3\",\"name\":\"HQ\"}}"))
	if err != nil {
		t.Fatal(err)
	}
	tokenized, err := adapter.Write(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	var edited map[string]any
	if err = json.Unmarshal(tokenized, &edited); err != nil {
		t.Fatal(err)
	}
	if _, raw := edited["id"]; raw {
		t.Fatal("unexpected raw id")
	}
	parent := edited["platform"].(map[string]any)
	if len(parent) != 2 || parent["_secureDocRef"] == nil {
		t.Fatal("unprotected relation")
	}
	edited["description"] = "changed"
	tokenized, err = json.Marshal(edited)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := adapter.Read(ctx, tokenized, nil)
	if err != nil {
		t.Fatal(err)
	}
	if restored.IsNew() {
		t.Fatal("restored identity must not be marked new")
	}
	ordinary, err := restored.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err = json.Unmarshal(ordinary, &got); err != nil {
		t.Fatal(err)
	}
	if got["id"] != "7" || got["version"] != "-2" || got["description"] != "changed" || got["platform"].(map[string]any)["id"] != "5" {
		t.Fatal("hydrated identity or business data changed")
	}
}
