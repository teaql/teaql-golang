// Command object-reference-peer exercises the native typed JSON and codec boundary.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/objectreference"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/runtime/entityjson"
)

type orderItem struct{ fields core.Record }

func (*orderItem) EntityName() string              { return "OrderItem" }
func (o *orderItem) LoadedJSONFields() core.Record { return o.fields }

func run(args []string) (string, error) {
	app, err := (objectreference.Builder{}).EnableDefault().Build()
	if err != nil {
		return "", err
	}
	ctx := app.Bind(runtime.NewUserContext())
	if len(args) == 4 && args[0] == "issue" {
		id, e := strconv.ParseInt(args[2], 10, 64)
		if e != nil {
			return "", e
		}
		version, e := strconv.ParseInt(args[3], 10, 64)
		if e != nil {
			return "", e
		}
		return ctx.ProtectObjectReference(args[1], runtime.ObjectIdentity{ObjectID: id, ObjectVersion: version})
	}
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	if len(args) == 2 && args[0] == "restore" {
		identity, err := ctx.RestoreObjectReference(strings.TrimRight(string(data), "\r\n"), args[1])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d %d", identity.ID(), identity.Version()), nil
	}
	model, err := entityjson.NewModel([]entityjson.Schema{{EntityType: "OrderItem", Fields: []entityjson.Field{{CanonicalName: "id", Kind: entityjson.ID}, {CanonicalName: "version", Kind: entityjson.Version}, {CanonicalName: "quantity", Kind: entityjson.Integer}}}}, runtime.JsonFieldCamelCase, entityjson.Limits{})
	if err != nil {
		return "", err
	}
	typed := objectreference.TypedJSON[*orderItem]{Model: model, EntityName: "OrderItem", Hydrate: func(record core.Record) (*orderItem, error) { return &orderItem{fields: record}, nil }}
	if len(args) != 1 {
		return "", errors.New("expected peer operation")
	}
	switch args[0] {
	case "write-json":
		record, err := model.Parse("OrderItem", data)
		if err != nil {
			return "", err
		}
		result, err := typed.Write(ctx, &orderItem{fields: record})
		return string(result), err
	case "read-json":
		value, err := typed.Read(ctx, data, nil)
		if err != nil {
			return "", err
		}
		result, err := model.Serialize("OrderItem", value)
		return string(result), err
	default:
		return "", errors.New("unknown peer operation")
	}
}
func main() {
	value, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Println(value)
}
