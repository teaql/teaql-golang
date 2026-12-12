// Command order-quantity changes a loaded order line through its protected JSON contract.
package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/objectreference"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/runtime/entityjson"
)

type orderItem struct {
	id       uint64
	version  int64
	quantity int64
}

func (orderItem) EntityName() string { return "OrderItem" }

func (item orderItem) LoadedJSONFields() core.Record {
	return core.Record{
		"id":       core.ValU64(item.id),
		"version":  core.ValI64(item.version),
		"quantity": core.ValI64(item.quantity),
	}
}

func hydrateOrderItem(fields core.Record) (*orderItem, error) {
	id, hasID := fields["id"].TryU64()
	version, hasVersion := fields["version"].TryI64()
	quantity, hasQuantity := fields["quantity"].TryI64()
	if !hasID || !hasVersion || !hasQuantity || quantity < 1 {
		return nil, errors.New("an existing order line and a positive quantity are required")
	}
	return &orderItem{id: id, version: version, quantity: quantity}, nil
}

func orderItemJSON() (objectreference.TypedJSON[*orderItem], error) {
	schema := entityjson.Schema{EntityType: "OrderItem", Fields: []entityjson.Field{
		{CanonicalName: "id", Kind: entityjson.ID},
		{CanonicalName: "version", Kind: entityjson.Version},
		{CanonicalName: "quantity", Kind: entityjson.Integer},
	}}
	model, err := entityjson.NewModel([]entityjson.Schema{schema}, runtime.JsonFieldCamelCase, entityjson.Limits{})
	return objectreference.TypedJSON[*orderItem]{Model: model, EntityName: schema.EntityType, Hydrate: hydrateOrderItem}, err
}

func demoContext() (*runtime.UserContext, error) {
	const name = "TEAQL_SECURE_DOC_REF_KEY"
	if _, provided := os.LookupEnv(name); !provided {
		var key [32]byte
		if _, err := rand.Read(key[:]); err != nil {
			return nil, err
		}
		if err := os.Setenv(name, base64.StdEncoding.EncodeToString(key[:])); err != nil {
			return nil, err
		}
		defer os.Unsetenv(name)
	}
	app, err := (objectreference.Builder{}).EnableDefault().Build()
	if err != nil {
		return nil, err
	}
	ctx, err := runtime.NewUserContextWithLogging(runtime.RuntimeLoggingOptions{
		Environment: map[string]string{"TEAQL_LOG_ENDPOINT": "stderr"},
	})
	if err != nil {
		return nil, err
	}
	return app.Bind(ctx), nil
}

func changeQuantity(args []string) error {
	quantity := uint64(5)
	if len(args) != 0 {
		var err error
		quantity, err = strconv.ParseUint(args[0], 10, 31)
		if len(args) != 1 || err != nil || quantity < 1 {
			return errors.New("usage: order-quantity [quantity from 1 to 2147483647]")
		}
	}
	ctx, err := demoContext()
	if err != nil {
		return err
	}
	codec, err := orderItemJSON()
	if err != nil {
		return err
	}
	stored := orderItem{id: 8172, version: 3, quantity: 2}
	loaded, err := codec.Write(ctx, &stored)
	if err != nil {
		return err
	}
	fmt.Printf("Loaded: %s\n", loaded)

	// The client edits the quantity in the response it received.
	var form struct {
		Reference string `json:"_secureDocRef"`
		Quantity  uint64 `json:"quantity"`
	}
	if err := json.Unmarshal(loaded, &form); err != nil {
		return err
	}
	form.Quantity = quantity
	submitted, err := json.Marshal(form)
	if err != nil {
		return err
	}
	fmt.Printf("Submitted: %s\n", submitted)

	// The server restores the submitted identity before checking the current revision.
	edited, err := codec.Read(ctx, submitted, nil)
	if err != nil {
		return err
	}
	if edited.id != stored.id || edited.version != stored.version {
		return errors.New("the order line is missing or its version has changed")
	}
	stored.quantity = edited.quantity
	stored.version++
	saved, err := codec.Write(ctx, &stored)
	if err != nil {
		return err
	}
	fmt.Printf("Saved: %s\n", saved)
	return nil
}

func main() {
	if err := changeQuantity(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
