package entityjson

import (
	"strings"
	"unicode"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/runtime"
)

// IdentityMapping is an optional, context-scoped transformation at typed object boundaries.
type IdentityMapping interface {
	Member() string
	Write(objectType string, id, version core.Value, isNew bool, location runtime.ObjectLocation, path string) (string, error)
	Read(objectType string, token string, present bool, location runtime.ObjectLocation, path string) (runtime.ObjectReferenceIdentity, error)
}

func ksmlType(name string) string {
	var out strings.Builder
	var previous rune
	for _, r := range name {
		if previous != 0 && previous != '_' && unicode.IsUpper(r) {
			out.WriteByte('_')
		}
		out.WriteRune(unicode.ToLower(r))
		previous = r
	}
	return out.String()
}

// Protected references bind identity to the exact KSML spelling of the type.
func hasDuplicateKSMLTypes(schemas map[string]*schema) bool {
	seen := make(map[string]bool, len(schemas))
	for _, s := range schemas {
		if seen[s.ksmlType] {
			return true
		}
		seen[s.ksmlType] = true
	}
	return false
}

// WithKSMLTypes supplies original source spellings for host type names whose
// mapping cannot be inferred. The registry for other callers stays immutable.
func (m *Model) WithKSMLTypes(overrides map[string]string) (*Model, error) {
	view := *m
	view.schemas = make(map[string]*schema, len(m.schemas))
	for name, s := range m.schemas {
		view.schemas[name] = s
	}
	for name, canonical := range overrides {
		s := m.schemas[name]
		if s == nil || strings.TrimSpace(canonical) == "" {
			return nil, failure("WIRE_UNKNOWN_ENTITY", runtime.Location(), "")
		}
		copySchema := *s
		copySchema.ksmlType = canonical
		view.schemas[name] = &copySchema
	}
	view.duplicateKSMLTypes = hasDuplicateKSMLTypes(view.schemas)
	if view.mapping != nil && view.duplicateKSMLTypes {
		return nil, failure(string(runtime.ReferenceConfiguration), runtime.Location(), "")
	}
	return &view, nil
}

func (m *Model) WithIdentityMapping(mapping IdentityMapping) (*Model, error) {
	if mapping == nil || mapping.Member() == "" || m.declared[mapping.Member()] {
		return nil, failure("REFERENCE_FIELD_COLLISION", runtime.Location(), "")
	}
	if m.duplicateKSMLTypes {
		return nil, failure(string(runtime.ReferenceConfiguration), runtime.Location(), "")
	}
	view := *m
	view.mapping = mapping
	return &view, nil
}

func (m *Model) readIdentity(s *schema, members object, profile runtime.JsonFieldNamingProfile, location runtime.ObjectLocation, path string, record core.Record) error {
	var tokenRaw any
	var tokenSeen, idSeen, versionSeen bool
	for _, p := range members {
		var seen *bool
		switch {
		case p.name == m.mapping.Member():
			seen = &tokenSeen
			tokenRaw = p.value.value
		case s.names[profile][p.name].Kind == ID:
			seen = &idSeen
		case s.names[profile][p.name].Kind == Version:
			seen = &versionSeen
		default:
			continue
		}
		if *seen {
			return failure("REFERENCE_DUPLICATE_MEMBER", location, path)
		}
		*seen = true
	}
	if idSeen || versionSeen {
		return failure("REFERENCE_RAW_IDENTITY", location, path)
	}
	token, _ := tokenRaw.(string)
	if tokenSeen && token == "" {
		return failure("REFERENCE_INVALID", location, path)
	}
	identity, err := m.mapping.Read(s.ksmlType, token, tokenSeen, location, path)
	if err != nil {
		return err
	}
	if identity != nil {
		if s.idKey == "" || s.versionKey == "" || identity.ID() < 0 {
			return failure("REFERENCE_INVALID", location, path)
		}
		record[s.idKey] = core.ValU64(uint64(identity.ID()))
		record[s.versionKey] = core.ValI64(identity.Version())
	}
	return nil
}

func (m *Model) ParseMany(entityType string, payload []byte, options ...runtime.JsonFieldNamingProfile) ([]core.Record, error) {
	return m.ParseManyAt(entityType, payload, runtime.Location(), options...)
}

func (m *Model) ParseManyAt(entityType string, payload []byte, root runtime.ObjectLocation, options ...runtime.JsonFieldNamingProfile) ([]core.Record, error) {
	profile, err := m.checkedProfile(options)
	if err != nil {
		return nil, err
	}
	if m.schemas[entityType] == nil {
		return nil, failure("WIRE_UNKNOWN_ENTITY", root, root.InstancePathWith(profile))
	}
	value, err := m.parseRoot(payload)
	if err != nil {
		return nil, err
	}
	items, ok := value.value.(array)
	if !ok {
		return nil, failure("WIRE_INVALID_TYPE", root, root.InstancePathWith(profile))
	}
	records := make([]core.Record, len(items))
	for i, item := range items {
		location := root.At(i)
		records[i], err = m.readEntity(entityType, item, profile, location, location.InstancePathWith(profile))
		if err != nil {
			return nil, err
		}
	}
	return records, nil
}

func (m *Model) SerializeMany(entityType string, items []Document, options ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	return m.SerializeManyAt(entityType, items, runtime.Location(), options...)
}

func (m *Model) SerializeManyAt(entityType string, items []Document, root runtime.ObjectLocation, options ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	profile, err := m.checkedProfile(options)
	if err != nil {
		return nil, err
	}
	if m.schemas[entityType] == nil {
		return nil, failure("WIRE_UNKNOWN_ENTITY", root, root.InstancePathWith(profile))
	}
	path := root.InstancePathWith(profile)
	w := &writer{max: m.limits.MaxBytes}
	if err = w.add("[", root, path); err != nil {
		return nil, err
	}
	active := make(map[uintptr]bool)
	for i, item := range items {
		loc := root.At(i)
		path := loc.InstancePathWith(profile)
		if i > 0 {
			if err = w.add(",", loc, path); err != nil {
				return nil, err
			}
		}
		if err = m.writeEntity(w, entityType, item, profile, loc, path, 1, active); err != nil {
			return nil, err
		}
	}
	if err = w.add("]", root, path); err != nil {
		return nil, err
	}
	return w.Bytes(), nil
}
