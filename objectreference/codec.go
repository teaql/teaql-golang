// Package objectreference is the optional tsr1 object codec and typed JSON adapter.
package objectreference

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/teaql/teaql-golang/runtime"
)

type EnvironmentAESGCMCodec struct{ aead cipher.AEAD }

func NewEnvironmentAESGCMCodec() (*EnvironmentAESGCMCodec, error) {
	encoded := os.Getenv("TEAQL_SECURE_DOC_REF_KEY")
	key, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || len(key) != 32 || base64.StdEncoding.EncodeToString(key) != encoded {
		return nil, runtime.ReferenceConfiguration
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, runtime.ReferenceConfiguration
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, runtime.ReferenceConfiguration
	}
	return &EnvironmentAESGCMCodec{aead}, nil
}
func aad(name string) []byte {
	if name == "" || !utf8.ValidString(name) {
		return nil
	}
	return []byte("teaql.secure-doc-ref.tsr1\x00" + name)
}
func (c *EnvironmentAESGCMCodec) Protect(_ *runtime.UserContext, name string, identity runtime.ObjectReferenceIdentity) (string, error) {
	associated := aad(name)
	if associated == nil || identity == nil {
		return "", runtime.ReferenceProtectFailed
	}
	var plain [16]byte
	binary.BigEndian.PutUint64(plain[:8], uint64(identity.ID()))
	binary.BigEndian.PutUint64(plain[8:], uint64(identity.Version()))
	nonce := make([]byte, 12, 44)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", runtime.ReferenceProtectFailed
	}
	body := c.aead.Seal(nonce, nonce, plain[:], associated)
	return "tsr1." + base64.RawURLEncoding.EncodeToString(body), nil
}
func (c *EnvironmentAESGCMCodec) Restore(_ *runtime.UserContext, token, name string) (runtime.ObjectReferenceIdentity, error) {
	associated := aad(name)
	if associated == nil || len(token) != 64 || !strings.HasPrefix(token, "tsr1.") {
		return nil, runtime.ReferenceInvalid
	}
	body, err := base64.RawURLEncoding.Strict().DecodeString(token[5:])
	if err != nil || len(body) != 44 || base64.RawURLEncoding.EncodeToString(body) != token[5:] {
		return nil, runtime.ReferenceInvalid
	}
	plain, err := c.aead.Open(nil, body[:12], body[12:], associated)
	if err != nil {
		return nil, runtime.ReferenceInvalid
	}
	return runtime.ObjectIdentity{ObjectID: int64(binary.BigEndian.Uint64(plain[:8])), ObjectVersion: int64(binary.BigEndian.Uint64(plain[8:]))}, nil
}

type Builder struct {
	useDefault bool
	custom     runtime.ObjectReferenceCodec
}

func (b Builder) EnableDefault() Builder                               { b.useDefault = true; return b }
func (b Builder) WithCodec(codec runtime.ObjectReferenceCodec) Builder { b.custom = codec; return b }

type Runtime struct{ codec runtime.ObjectReferenceCodec }

func (b Builder) Build() (Runtime, error) {
	codec := b.custom
	if codec == nil && b.useDefault {
		defaultCodec, err := NewEnvironmentAESGCMCodec()
		if err != nil {
			return Runtime{}, err
		}
		codec = defaultCodec
	}
	return Runtime{codec}, nil
}
func (r Runtime) Bind(ctx *runtime.UserContext) *runtime.UserContext {
	return ctx.WithObjectReferenceCodec(r.codec)
}
