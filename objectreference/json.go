package objectreference

import (
	"errors"
	"log"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/runtime"
	"github.com/teaql/teaql-golang/runtime/entityjson"
)

type InputMode int

const (
	Existing InputMode = iota
	Create
	Either
)

type InputPolicy func(runtime.ObjectLocation) InputMode
type adapter struct {
	ctx    *runtime.UserContext
	policy InputPolicy
}

func (a adapter) Member() string { return "_secureDocRef" }

// BindJSON returns a scoped view. A nil policy requires existing identity at every position.
func BindJSON(model *entityjson.Model, ctx *runtime.UserContext, policy InputPolicy) (*entityjson.Model, error) {
	if ctx.ObjectReferenceCodec() == nil {
		return nil, failure("REFERENCE_UNAVAILABLE", runtime.Location(), "")
	}
	return model.WithIdentityMapping(adapter{ctx, policy})
}
func failure(code string, location runtime.ObjectLocation, path string) error {
	return &entityjson.Error{Code: code, Location: location, InstancePath: path, Message: "Object reference mapping failed"}
}
func mappedError(err error, loc runtime.ObjectLocation, path string) error {
	var code runtime.ObjectReferenceError
	if errors.As(err, &code) {
		return failure(string(code), loc, path)
	}
	return failure("REFERENCE_RESTORE_FAILED", loc, path)
}
func (a adapter) Write(name string, id, version core.Value, isNew bool, location runtime.ObjectLocation, path string) (string, error) {
	if isNew {
		return "", nil
	}
	if id.IsNull() || version.IsNull() {
		log.Printf("WARN incomplete object identity for %s at %q (missing id=%t, missing version=%t)", name, path, id.IsNull(), version.IsNull())
		return "", nil
	}
	objectID, idOK := id.TryI64()
	objectVersion, versionOK := version.V.(int64)
	if !idOK || objectID < 0 || !versionOK {
		return "", failure("REFERENCE_PROTECT_FAILED", location, path)
	}
	token, err := a.ctx.ProtectObjectReference(name, runtime.ObjectIdentity{ObjectID: objectID, ObjectVersion: objectVersion})
	if err != nil {
		return "", mappedError(err, location, path)
	}
	return token, nil
}
func (a adapter) Read(name, token string, present bool, location runtime.ObjectLocation, path string) (runtime.ObjectReferenceIdentity, error) {
	mode := Existing
	if a.policy != nil {
		mode = a.policy(location)
	}
	if mode != Existing && mode != Create && mode != Either {
		return nil, failure("REFERENCE_INPUT_MODE", location, path)
	}
	if !present {
		if mode == Existing {
			return nil, failure("REFERENCE_REQUIRED", location, path)
		}
		return nil, nil
	}
	if mode == Create {
		return nil, failure("REFERENCE_INPUT_MODE", location, path)
	}
	identity, err := a.ctx.RestoreObjectReference(token, name)
	if err != nil {
		return nil, mappedError(err, location, path)
	}
	return identity, nil
}

// TypedJSON binds generated metadata and its read-only hydration function once.
// Handlers supply only the request context, the typed entity or JSON and input policy.
type TypedJSON[T entityjson.Document] struct {
	Model      *entityjson.Model
	EntityName string
	Hydrate    func(core.Record) (T, error)
}

func (j TypedJSON[T]) Write(ctx *runtime.UserContext, value T, options ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	model, err := BindJSON(j.Model, ctx, nil)
	if err != nil {
		return nil, err
	}
	return model.Serialize(j.EntityName, value, options...)
}

func (j TypedJSON[T]) Read(ctx *runtime.UserContext, data []byte, policy InputPolicy, options ...runtime.JsonFieldNamingProfile) (T, error) {
	var zero T
	model, err := BindJSON(j.Model, ctx, policy)
	if err != nil {
		return zero, err
	}
	record, err := model.Parse(j.EntityName, data, options...)
	if err != nil {
		return zero, err
	}
	return j.Hydrate(record)
}
