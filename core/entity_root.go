package core

import (
	"errors"
	"fmt"
	"sync"
)

// EntityKey is the stable identity used by a shared mutation ledger.
type EntityKey struct {
	Entity string
	ID     Value
	key    string
}

func NewEntityKey(entity string, id Value) EntityKey {
	return EntityKey{Entity: entity, ID: id, key: fmt.Sprintf("%T:%v", id.V, id.V)}
}

func (k EntityKey) mapKey() string { return k.Entity + "\x00" + k.key }

type EntityChange struct {
	Key    EntityKey
	Values Record
}

// EntityRoot is the pending mutation ledger shared by a generated object graph.
type EntityRoot struct {
	mu                        sync.RWMutex
	changes                   map[string]EntityChange
	originalVersions          map[string]int64
	originalKeys              map[string]EntityKey
	newKeys                   map[string]EntityKey
	deletedKeys               map[string]EntityKey
	traceChains               map[string][]*TraceNode
	traceKeys                 map[string]EntityKey
	compositionError          *LedgerVersionConflict
	transactionOutcomeUnknown bool
}

// ErrTransactionOutcomeUnknown indicates that this entity graph must be reloaded.
var ErrTransactionOutcomeUnknown = errors.New("TRANSACTION_OUTCOME_UNKNOWN: reload the affected records before retrying")

func (r *EntityRoot) TransactionOutcomeUnknown() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.transactionOutcomeUnknown
}

func (r *EntityRoot) FenceTransactionOutcome() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.transactionOutcomeUnknown = true
}

func NewEntityRoot() *EntityRoot {
	return &EntityRoot{
		changes:          make(map[string]EntityChange),
		originalVersions: make(map[string]int64),
		originalKeys:     make(map[string]EntityKey),
		newKeys:          make(map[string]EntityKey),
		deletedKeys:      make(map[string]EntityKey),
		traceChains:      make(map[string][]*TraceNode),
		traceKeys:        make(map[string]EntityKey),
	}
}

func (r *EntityRoot) Set(key EntityKey, field string, value Value) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry := r.changes[key.mapKey()]
	entry.Key = key
	if entry.Values == nil {
		entry.Values = make(Record)
	}
	entry.Values[field] = value
	r.changes[key.mapKey()] = entry
}

func (r *EntityRoot) Changes() []EntityChange {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]EntityChange, 0, len(r.changes))
	for _, change := range r.changes {
		values := make(Record, len(change.Values))
		for field, value := range change.Values {
			values[field] = value
		}
		result = append(result, EntityChange{Key: change.Key, Values: values})
	}
	return result
}

func (r *EntityRoot) Change(key EntityKey) Record {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entry, ok := r.changes[key.mapKey()]
	if !ok {
		return make(Record)
	}
	result := make(Record, len(entry.Values))
	for field, value := range entry.Values {
		result[field] = value
	}
	return result
}

// CaptureTransactionKey preserves a pre-save baseline when a generated entity
// advances to its authoritative version inside an enclosing transaction.
func (r *EntityRoot) CaptureTransactionKey(key EntityKey) func(Record, bool) {
	id := key.mapKey()
	r.mu.RLock()
	before := make(Record, len(r.changes[id].Values))
	for field, value := range r.changes[id].Values {
		before[field] = value
	}
	version, hadVersion := r.originalVersions[id]
	_, wasNew := r.newKeys[id]
	_, wasDeleted := r.deletedKeys[id]
	trace, hadTrace := r.traceChains[id]
	r.mu.RUnlock()
	return func(later Record, deleted bool) {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.changes, id)
		delete(r.originalKeys, id)
		delete(r.originalVersions, id)
		delete(r.newKeys, id)
		delete(r.deletedKeys, id)
		delete(r.traceKeys, id)
		delete(r.traceChains, id)
		if hadVersion {
			r.originalVersions[id], r.originalKeys[id] = version, key
		}
		if wasNew {
			r.newKeys[id] = key
		}
		if hadTrace {
			r.traceChains[id], r.traceKeys[id] = trace, key
		}
		if wasDeleted || deleted {
			r.deletedKeys[id] = key
			return
		}
		for field, value := range later {
			before[field] = value
		}
		if len(before) != 0 {
			r.changes[id] = EntityChange{Key: key, Values: before}
		}
	}
}

// CaptureFields is a framework save-attempt undo, not a second ledger. Only
// the specified fields of this exact typed identity are restored on failure.
func (r *EntityRoot) CaptureFields(key EntityKey, fields []string) func(EntityKey) {
	r.mu.RLock()
	before := make(Record)
	for _, field := range fields {
		if value, present := r.changes[key.mapKey()].Values[field]; present {
			before[field] = CloneValue(value)
		}
	}
	r.mu.RUnlock()
	owned := append([]string(nil), fields...)
	return func(key EntityKey) {
		r.mu.Lock()
		defer r.mu.Unlock()
		entry := r.changes[key.mapKey()]
		entry.Key = key
		for _, field := range owned {
			if value, present := before[field]; present {
				if entry.Values == nil {
					entry.Values = make(Record)
				}
				entry.Values[field] = CloneValue(value)
				continue
			}
			delete(entry.Values, field)
		}
		r.storeChangeLocked(key.mapKey(), entry)
	}
}

// DiscardFields removes only the still-observed exact values. Other pending
// fields, typed entities, original versions, lifecycle and trace are untouched.
// It cannot erase a value replaced between baseline comparison and admission.
func (r *EntityRoot) DiscardFields(key EntityKey, observed Record) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.discardFieldsLocked(key, observed)
}

// DiscardFieldsAtVersion authorizes baseline cancellation and the final version
// check under the same lock. A version replaced after comparison cannot erase
// the pending edit, even if its value still equals the earlier observation.
func (r *EntityRoot) DiscardFieldsAtVersion(key EntityKey, version int64, observed Record) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.compositionError != nil {
		return nil, copyLedgerVersionConflict(r.compositionError)
	}
	current, known := r.originalVersions[key.mapKey()]
	if !known {
		return nil, nil
	}
	if current != version {
		return nil, &LedgerVersionConflict{Key: key, TargetVersion: current, SourceVersion: version}
	}
	return r.discardFieldsLocked(key, observed), nil
}

func (r *EntityRoot) discardFieldsLocked(key EntityKey, observed Record) []string {
	if r.compositionError != nil {
		return nil
	}
	id := key.mapKey()
	if _, fresh := r.newKeys[id]; fresh {
		return nil
	}
	if _, deleted := r.deletedKeys[id]; deleted {
		return nil
	}
	entry, present := r.changes[id]
	if !present {
		return nil
	}
	removed := make([]string, 0, len(observed))
	for field, value := range observed {
		if current, exists := entry.Values[field]; exists && ExactValueEqual(current, value) {
			delete(entry.Values, field)
			removed = append(removed, field)
		}
	}
	r.storeChangeLocked(id, entry)
	return removed
}

func (r *EntityRoot) MergeFrom(other *EntityRoot) {
	_ = r.mergeFrom(other, true)
}

func (r *EntityRoot) Keys() []EntityKey {
	r.mu.RLock()
	defer r.mu.RUnlock()
	keys := make(map[string]EntityKey)
	for id, entry := range r.changes {
		keys[id] = entry.Key
	}
	for id, key := range r.newKeys {
		keys[id] = key
	}
	for id, key := range r.deletedKeys {
		keys[id] = key
	}
	for id, key := range r.originalKeys {
		keys[id] = key
	}
	for id, key := range r.traceKeys {
		keys[id] = key
	}
	result := make([]EntityKey, 0, len(keys))
	for _, key := range keys {
		result = append(result, key)
	}
	return result
}

func (r *EntityRoot) Rekey(oldKey, newKey EntityKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	oldID, newID := oldKey.mapKey(), newKey.mapKey()
	if trace, ok := r.traceChains[oldID]; ok {
		delete(r.traceChains, oldID)
		delete(r.traceKeys, oldID)
		r.traceChains[newID] = trace
		r.traceKeys[newID] = newKey
	}
	if entry, ok := r.changes[oldID]; ok {
		delete(r.changes, oldID)
		entry.Key = newKey
		r.changes[newID] = entry
	}
	if version, ok := r.originalVersions[oldID]; ok {
		delete(r.originalVersions, oldID)
		delete(r.originalKeys, oldID)
		r.originalVersions[newID] = version
		r.originalKeys[newID] = newKey
	}
	if _, ok := r.newKeys[oldID]; ok {
		delete(r.newKeys, oldID)
		r.newKeys[newID] = newKey
	}
	if _, ok := r.deletedKeys[oldID]; ok {
		delete(r.deletedKeys, oldID)
		r.deletedKeys[newID] = newKey
	}
}

func (r *EntityRoot) ClearEntity(key EntityKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.changes, key.mapKey())
	delete(r.newKeys, key.mapKey())
	delete(r.deletedKeys, key.mapKey())
	delete(r.traceChains, key.mapKey())
	delete(r.traceKeys, key.mapKey())
}

func (r *EntityRoot) SetOriginalVersion(key EntityKey, version int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.originalVersions[key.mapKey()] = version
	r.originalKeys[key.mapKey()] = key
}

func (r *EntityRoot) OriginalVersion(key EntityKey) (int64, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	version, ok := r.originalVersions[key.mapKey()]
	return version, ok
}

func (r *EntityRoot) MarkAsNew(key EntityKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.newKeys[key.mapKey()] = key
}

func (r *EntityRoot) MarkAsDeleted(key EntityKey) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.changes, key.mapKey())
	r.deletedKeys[key.mapKey()] = key
}

func (r *EntityRoot) IsNew(key EntityKey) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.newKeys[key.mapKey()]
	return ok
}

// NewReferenceSnapshot checks a bounded set of prospective references under
// one lock. Only an owner belonging to this ledger may reference its new,
// non-deleted targets. The returned flags are independent of mutable ledger
// storage; no provider identity or context-wide state is allocated here.
func (r *EntityRoot) NewReferenceSnapshot(owner EntityKey, targets []EntityKey) []bool {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	ownerID := owner.mapKey()
	if _, deleted := r.deletedKeys[ownerID]; deleted {
		return nil
	}
	_, changed := r.changes[ownerID]
	_, loaded := r.originalKeys[ownerID]
	_, created := r.newKeys[ownerID]
	if !changed && !loaded && !created {
		return nil
	}
	flags := make([]bool, len(targets))
	for index, target := range targets {
		key := target.mapKey()
		_, fresh := r.newKeys[key]
		_, deleted := r.deletedKeys[key]
		flags[index] = fresh && !deleted
	}
	return flags
}

func (r *EntityRoot) IsDeleted(key EntityKey) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.deletedKeys[key.mapKey()]
	return ok
}

func (r *EntityRoot) ClearCommitted() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.changes = make(map[string]EntityChange)
	r.newKeys = make(map[string]EntityKey)
	r.deletedKeys = make(map[string]EntityKey)
	r.traceChains = make(map[string][]*TraceNode)
	r.traceKeys = make(map[string]EntityKey)
}

func (r *EntityRoot) SetTraceChain(key EntityKey, trace []*TraceNode) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(trace) == 0 {
		delete(r.traceChains, key.mapKey())
		delete(r.traceKeys, key.mapKey())
		return
	}
	r.traceChains[key.mapKey()] = CloneTraceNodes(trace)
	r.traceKeys[key.mapKey()] = key
}

func (r *EntityRoot) TraceChain(key EntityKey) []*TraceNode {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return CloneTraceNodes(r.traceChains[key.mapKey()])
}

func (r *EntityRoot) storeChangeLocked(id string, entry EntityChange) {
	if len(entry.Values) == 0 {
		delete(r.changes, id)
		return
	}
	r.changes[id] = entry
}
