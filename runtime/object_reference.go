package runtime

import "errors"

// ObjectReferenceIdentity can carry application-specific verified claims.
type ObjectReferenceIdentity interface {
	ID() int64
	Version() int64
}

type ObjectIdentity struct{ ObjectID, ObjectVersion int64 }

func (i ObjectIdentity) ID() int64      { return i.ObjectID }
func (i ObjectIdentity) Version() int64 { return i.ObjectVersion }

type ObjectReferenceCodec interface {
	Protect(*UserContext, string, ObjectReferenceIdentity) (string, error)
	Restore(*UserContext, string, string) (ObjectReferenceIdentity, error)
}

type ObjectReferenceError string

func (err ObjectReferenceError) Error() string { return string(err) }

const (
	ReferenceConfiguration ObjectReferenceError = "REFERENCE_CONFIGURATION"
	ReferenceUnavailable   ObjectReferenceError = "REFERENCE_UNAVAILABLE"
	ReferenceProtectFailed ObjectReferenceError = "REFERENCE_PROTECT_FAILED"
	ReferenceRestoreFailed ObjectReferenceError = "REFERENCE_RESTORE_FAILED"
	ReferenceInvalid       ObjectReferenceError = "REFERENCE_INVALID"
)

func (c *UserContext) ObjectReferenceCodec() ObjectReferenceCodec {
	if c == nil {
		return nil
	}
	return c.objectReferenceCodec
}

// WithObjectReferenceCodec configures the dependency at context assembly.
func (c *UserContext) WithObjectReferenceCodec(codec ObjectReferenceCodec) *UserContext {
	c.objectReferenceCodec = codec
	return c
}
func (c *UserContext) ProtectObjectReference(objectType string, identity ObjectReferenceIdentity) (string, error) {
	if c == nil || c.objectReferenceCodec == nil {
		return "", ReferenceUnavailable
	}
	token, err := c.objectReferenceCodec.Protect(c, objectType, identity)
	if err != nil {
		var typed ObjectReferenceError
		if errors.As(err, &typed) {
			return "", typed
		}
		return "", ReferenceProtectFailed
	}
	if token == "" {
		return "", ReferenceProtectFailed
	}
	return token, nil
}
func (c *UserContext) RestoreObjectReference(token, objectType string) (ObjectReferenceIdentity, error) {
	if c == nil || c.objectReferenceCodec == nil {
		return nil, ReferenceUnavailable
	}
	identity, err := c.objectReferenceCodec.Restore(c, token, objectType)
	if err != nil {
		var typed ObjectReferenceError
		if errors.As(err, &typed) {
			return nil, typed
		}
		return nil, ReferenceRestoreFailed
	}
	if identity == nil {
		return nil, ReferenceRestoreFailed
	}
	return identity, nil
}
