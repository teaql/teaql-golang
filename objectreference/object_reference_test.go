package objectreference

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/runtime/entityjson"
)

const testKey = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="
const vector = "tsr1.8PHy8_T19vf4-fr76QZDAHw60nTgCAhlcbWdSWjcDqGnUXUWqz3eO19VtUE"

func newContext(t *testing.T) *runtime.UserContext {
	t.Helper()
	t.Setenv("TEAQL_SECURE_DOC_REF_KEY", testKey)
	app, err := (Builder{}).EnableDefault().Build()
	if err != nil {
		t.Fatal(err)
	}
	return app.Bind(runtime.NewUserContext())
}
func TestCodecNativeVector(t *testing.T) {
	ctx := newContext(t)
	identity := runtime.ObjectIdentity{ObjectID: math.MinInt64, ObjectVersion: math.MaxInt64}
	got, err := ctx.RestoreObjectReference(vector, "order_item")
	if err != nil || got != identity {
		t.Fatal(got, err)
	}
	first, err := ctx.ProtectObjectReference("order_item", identity)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ctx.ProtectObjectReference("order_item", identity)
	if err != nil || first == second || len(first) != 64 {
		t.Fatal("nonce/profile", err)
	}
	other := newContext(t)
	for i := 0; i < 2; i++ {
		got, err = other.RestoreObjectReference(first, "order_item")
		if err != nil || got != identity {
			t.Fatal(got, err)
		}
	}
	for _, bad := range []string{"", "tqr1." + vector[5:], vector[:63], vector[:63] + "F", vector + "=", "tsr1.A" + vector[6:]} {
		if _, err := ctx.RestoreObjectReference(bad, "order_item"); err != runtime.ReferenceInvalid {
			t.Fatal(err)
		}
	}
	if _, err = ctx.RestoreObjectReference(first, "OrderItem"); err != runtime.ReferenceInvalid {
		t.Fatal(err)
	}
	t.Setenv("TEAQL_SECURE_DOC_REF_KEY", strings.Repeat("A", 43)+"=")
	app, err := (Builder{}).EnableDefault().Build()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = app.Bind(runtime.NewUserContext()).RestoreObjectReference(first, "order_item"); err != runtime.ReferenceInvalid {
		t.Fatal(err)
	}
	if got, err = ctx.RestoreObjectReference(first, "order_item"); err != nil || got != identity {
		t.Fatal(got, err)
	}
}

type extended struct {
	runtime.ObjectIdentity
	label string
}
type custom struct {
	seen runtime.ObjectReferenceIdentity
}

func (c *custom) Protect(ctx *runtime.UserContext, _ string, i runtime.ObjectReferenceIdentity) (string, error) {
	if ctx.ObjectReferenceCodec() != c {
		return "", errors.New("wrong context")
	}
	c.seen = i
	return "opaque", nil
}
func (c *custom) Restore(_ *runtime.UserContext, _, _ string) (runtime.ObjectReferenceIdentity, error) {
	return c.seen, nil
}

func TestBuilderCustomAndUnbound(t *testing.T) {
	for _, key := range []string{"", "password", testKey[:43], testKey[:42] + "9=", testKey + "\n"} {
		t.Setenv("TEAQL_SECURE_DOC_REF_KEY", key)
		if _, err := (Builder{}).EnableDefault().Build(); err != runtime.ReferenceConfiguration {
			t.Fatal(err)
		}
	}
	codec := &custom{}
	identity := &extended{runtime.ObjectIdentity{ObjectID: 4, ObjectVersion: -1}, "claim"}
	for _, builder := range []Builder{(Builder{}).EnableDefault().WithCodec(codec), (Builder{}).WithCodec(codec).EnableDefault()} {
		app, err := builder.Build()
		if err != nil {
			t.Fatal(err)
		}
		ctx := app.Bind(runtime.NewUserContext())
		token, err := ctx.ProtectObjectReference("order", identity)
		if err != nil || token != "opaque" || codec.seen != identity {
			t.Fatal(err)
		}
		verified, err := ctx.RestoreObjectReference(token, "order")
		if err != nil || verified != identity {
			t.Fatal(err)
		}
	}
	inactive, err := (Builder{}).Build()
	if err != nil {
		t.Fatal(err)
	}
	ctx := inactive.Bind(runtime.NewUserContext())
	if _, err = ctx.ProtectObjectReference("order", identity); err != runtime.ReferenceUnavailable {
		t.Fatal(err)
	}
	if _, err = BindJSON(testModel(t), ctx, nil); errorCode(err) != "REFERENCE_UNAVAILABLE" {
		t.Fatal(err)
	}
}

type item struct {
	values core.Record
	isNew  bool
	extras core.Record
}

func (*item) EntityName() string                 { return "OrderItem" }
func (i *item) LoadedJSONFields() core.Record    { return i.values }
func (i *item) IsNew() bool                      { return i.isNew }
func (i *item) JSONQueryProperties() core.Record { return i.extras }
func testModel(t *testing.T) *entityjson.Model {
	t.Helper()
	model, err := entityjson.NewModel([]entityjson.Schema{{EntityType: "OrderItem", Fields: []entityjson.Field{
		{CanonicalName: "object_id", RecordName: "id", Kind: entityjson.ID}, {CanonicalName: "version", Kind: entityjson.Version},
		{CanonicalName: "quantity", Kind: entityjson.Integer}, {CanonicalName: "data", Kind: entityjson.JSON},
		{CanonicalName: "parent", RecordName: "parent_id", RelationName: "parentDetail", Kind: entityjson.Reference, Target: "OrderItem"},
		{CanonicalName: "children", Kind: entityjson.Many, Target: "OrderItem"},
	}}}, runtime.JsonFieldCamelCase, entityjson.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	return model
}
func errorCode(err error) string {
	var wire *entityjson.Error
	if errors.As(err, &wire) {
		return wire.Code
	}
	return ""
}
func TestGraphAndModes(t *testing.T) {
	ctx := newContext(t)
	base := testModel(t)
	protected, err := BindJSON(base, ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	doc := &item{values: core.Record{"id": core.ValU64(41), "version": core.ValI64(-2), "parent_id": core.ValU64(7),
		"data": core.ValJson(map[string]any{"_secureDocRef": "business", "id": 5}),
		"children": core.ValList([]core.Value{
			core.ValObject(core.Record{"id": core.ValU64(42), "quantity": core.ValI64(3)}),
			{V: &item{values: core.Record{"id": core.ValU64(43), "version": core.ValI64(2)}, isNew: true}},
			core.ValObject(core.Record{"id": core.ValU64(44), "version": core.ValI64(0), "parent_id": core.ValNull(), "children": core.ValList([]core.Value{})}),
		})}}
	payload, err := protected.SerializeMany("OrderItem", []entityjson.Document{doc})
	if err != nil {
		t.Fatal(err)
	}
	var items []map[string]any
	if err = json.Unmarshal(payload, &items); err != nil {
		t.Fatal(err)
	}
	obj := items[0]
	if _, ok := obj["objectId"]; ok {
		t.Fatal("raw id")
	}
	if len(obj["parent"].(map[string]any)) != 0 || obj["data"].(map[string]any)["_secureDocRef"] != "business" {
		t.Fatal("relation or ordinary JSON")
	}
	children := obj["children"].([]any)
	partial, err := protected.Serialize("OrderItem", &item{values: core.Record{"parentDetail": core.ValNull()}})
	if err != nil || string(partial) != "{\"parent\":null}" {
		t.Fatal("selected null relation", err, string(partial))
	}
	if len(children[0].(map[string]any)) != 1 || len(children[1].(map[string]any)) != 0 {
		t.Fatal("partial/new")
	}
	got, err := ctx.RestoreObjectReference(obj["_secureDocRef"].(string), "order_item")
	if err != nil || got.Version() != -2 {
		t.Fatal(err)
	}
	_, err = protected.ParseMany("OrderItem", payload)
	var missing *entityjson.Error
	if !errors.As(err, &missing) || missing.Code != "REFERENCE_REQUIRED" || missing.InstancePath != "/0/parent" {
		t.Fatal(err)
	}
	anyMode, err := BindJSON(base, ctx, func(runtime.ObjectLocation) InputMode { return Either })
	if err != nil {
		t.Fatal(err)
	}
	records, err := anyMode.ParseMany("OrderItem", payload)
	if err != nil || records[0]["version"].V != int64(-2) {
		t.Fatal(err)
	}
	if _, ok := records[0]["parent_id"]; ok {
		t.Fatal("fabricated relation id")
	}
	malformed := []byte("{\"_secureDocRef\":\"" + obj["_secureDocRef"].(string) + "\",\"parent\":\"5\"}")
	dto := runtime.Location().Property("envelope_item")
	if _, err = protected.ParseAt("OrderItem", malformed, dto); !errors.As(err, &missing) || missing.Code != "REFERENCE_RAW_IDENTITY" || missing.InstancePath != "/envelopeItem/parent" {
		t.Fatal(err)
	}
	if _, err = protected.ParseManyAt("OrderItem", payload, dto); !errors.As(err, &missing) || missing.Code != "REFERENCE_REQUIRED" || missing.InstancePath != "/envelopeItem/0/parent" {
		t.Fatal(err)
	}
	if _, err = protected.SerializeManyAt("OrderItem", []entityjson.Document{&item{values: core.Record{"id": core.ValU64(math.MaxUint64), "version": core.ValI64(0)}}}, dto); !errors.As(err, &missing) || missing.Code != "REFERENCE_PROTECT_FAILED" || missing.InstancePath != "/envelopeItem/0" {
		t.Fatal(err)
	}
	create, err := BindJSON(base, ctx, func(runtime.ObjectLocation) InputMode { return Create })
	if err != nil {
		t.Fatal(err)
	}
	if _, err = create.Parse("OrderItem", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err = create.Parse("OrderItem", malformed); errorCode(err) != "REFERENCE_INPUT_MODE" {
		t.Fatal(err)
	}
}

func TestIdentityInputAndCollisions(t *testing.T) {
	ctx := newContext(t)
	base := testModel(t)
	bound, err := BindJSON(base, ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ data, code string }{
		{"{\"objectId\":null}", "REFERENCE_RAW_IDENTITY"},
		{"{\"version\":null,\"_secureDocRef\":false}", "REFERENCE_RAW_IDENTITY"},
		{"{\"object_id\":null,\"objectId\":null}", "REFERENCE_DUPLICATE_MEMBER"},
		{"{\"_secureDocRef\":false,\"_secureDocRef\":false}", "REFERENCE_DUPLICATE_MEMBER"},
		{"{\"version\":1,\"version\":2}", "REFERENCE_DUPLICATE_MEMBER"},
		{"{\"_secureDocRef\":\"\"}", "REFERENCE_INVALID"}, {"{\"_secureDocRef\":null}", "REFERENCE_INVALID"},
		{"{\"_secureDocRef\":false}", "REFERENCE_INVALID"}, {"{\"isNew\":true}", "REFERENCE_REQUIRED"},
	} {
		if _, err := bound.Parse("OrderItem", []byte(tc.data)); errorCode(err) != tc.code {
			t.Errorf("%s: %v", tc.code, err)
		}
	}
	_, err = bound.Serialize("OrderItem", &item{values: core.Record{}, extras: core.Record{"_secureDocRef": core.ValText("x")}})
	if errorCode(err) != "REFERENCE_FIELD_COLLISION" {
		t.Fatal(err)
	}
	colliding, err := entityjson.NewModel([]entityjson.Schema{{EntityType: "Other", Fields: []entityjson.Field{{CanonicalName: "_secureDocRef", Kind: entityjson.Text}}}}, runtime.JsonFieldCamelCase, entityjson.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = BindJSON(colliding, ctx, nil); errorCode(err) != "REFERENCE_FIELD_COLLISION" {
		t.Fatal(err)
	}
	explicit, err := base.WithKSMLTypes(map[string]string{"OrderItem": "xml.Foreign"})
	if err != nil {
		t.Fatal(err)
	}
	protected, err := BindJSON(explicit, ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := protected.Serialize("OrderItem", &item{values: core.Record{"id": core.ValU64(3), "version": core.ValI64(0)}})
	if err != nil {
		t.Fatal(err)
	}
	var output map[string]string
	if err = json.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}
	if _, err = ctx.RestoreObjectReference(output["_secureDocRef"], "xml.Foreign"); err != nil {
		t.Fatal(err)
	}
}

func TestProtectedModelRequiresUniqueKSMLTypes(t *testing.T) {
	ctx := newContext(t)
	fields := []entityjson.Field{{CanonicalName: "id", Kind: entityjson.ID}, {CanonicalName: "version", Kind: entityjson.Version}}
	for _, tc := range []struct {
		name, other string
		overrides   map[string]string
	}{
		{"inferred names collide", "Order_Item", nil},
		{"override matches inferred name", "Invoice", map[string]string{"Invoice": "order_item"}},
		{"explicit names collide", "Invoice", map[string]string{"OrderItem": "source.Line", "Invoice": "source.Line"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkIdentity := func(model *entityjson.Model, native, canonical string) {
				t.Helper()
				token, err := ctx.ProtectObjectReference(canonical, runtime.ObjectIdentity{ObjectID: 3, ObjectVersion: 0})
				if err != nil {
					t.Fatal(err)
				}
				record, err := model.Parse(native, []byte(`{"_secureDocRef":"`+token+`"}`))
				if err != nil || record["id"].V != uint64(3) {
					t.Fatalf("%s identity: %v", native, err)
				}
			}
			base, err := entityjson.NewModel([]entityjson.Schema{
				{EntityType: "OrderItem", Fields: fields}, {EntityType: tc.other, Fields: fields},
			}, runtime.JsonFieldCamelCase, entityjson.Limits{})
			if err != nil {
				t.Fatal(err)
			}
			ambiguous := base
			if tc.overrides != nil {
				ambiguous, err = base.WithKSMLTypes(tc.overrides)
				if err != nil {
					t.Fatal(err)
				}
				bound, err := BindJSON(base, ctx, nil)
				if err != nil {
					t.Fatal(err)
				}
				if view, err := bound.WithKSMLTypes(tc.overrides); view != nil || errorCode(err) != string(runtime.ReferenceConfiguration) {
					t.Fatalf("remap of protected model returned %v, %v", view, err)
				}
				checkIdentity(bound, "OrderItem", "order_item")
				checkIdentity(bound, "Invoice", "invoice")
			}
			if _, err := ambiguous.Parse(tc.other, []byte(`{"id":"3"}`)); err != nil {
				t.Fatalf("ordinary JSON failed: %v", err)
			}
			resolved, err := ambiguous.WithKSMLTypes(map[string]string{"OrderItem": "source.Item", tc.other: "source.item"})
			if err != nil {
				t.Fatal(err)
			}
			if view, err := BindJSON(ambiguous, ctx, nil); view != nil || errorCode(err) != string(runtime.ReferenceConfiguration) {
				t.Fatalf("binding ambiguous model returned %v, %v", view, err)
			}
			bound, err := BindJSON(resolved, ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			// Swapping two exact spellings in one override leaves the final registry unique.
			swapped, err := bound.WithKSMLTypes(map[string]string{"OrderItem": "source.item", tc.other: "source.Item"})
			if err != nil {
				t.Fatal(err)
			}
			checkIdentity(swapped, "OrderItem", "source.item")
			checkIdentity(swapped, tc.other, "source.Item")
		})
	}
}
