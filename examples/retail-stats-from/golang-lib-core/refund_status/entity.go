package refund_status

import (
	stdcontext "context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"time"
	"github.com/shopspring/decimal"
	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/runtime"
	"retail-insight-service-core-workspace/lib/internal/generatedjson"
	"retail-insight-service-core-workspace/lib/return_credit"
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
	_ = fmt.Sprint
	_ = strings.Join
	_ = errors.As
)

const (
    teaqlRetailGroupStorageKey = "retail_group_id"
    teaqlRetailGroupModelKey = "retail_group"
    teaqlIdStorageKey = "id"
    teaqlIdModelKey = "id"
    teaqlNameStorageKey = "name"
    teaqlNameModelKey = "name"
    teaqlCodeStorageKey = "code"
    teaqlCodeModelKey = "code"
    teaqlColorStorageKey = "color"
    teaqlColorModelKey = "color"
    teaqlDisplayOrderStorageKey = "display_order"
    teaqlDisplayOrderModelKey = "display_order"
    teaqlProgressStorageKey = "progress"
    teaqlProgressModelKey = "progress"
    teaqlVersionStorageKey = "version"
    teaqlVersionModelKey = "version"
)


type RefundStatus struct {
	base        *core.BaseEntityData
	loadedSnapshot core.LoadedScalarSnapshot
	creationState core.EntityCreationState
	dirtyFields map[string]bool
	isNew       bool
	markedAsDelete bool
	comment     *string
	purpose     *string
	loadState   map[string]bool
	restrictLoadState bool
	root        *core.EntityRoot
	ledgerID    core.Value
	relations   map[string]core.Entity
	loadedRelations map[string]bool
	returnCreditList *ReturnCreditList
}

type ReturnCreditList struct {
	items *core.SmartList[*return_credit.ReturnCredit]
}

func newReturnCreditList() *ReturnCreditList {
	return &ReturnCreditList{items: core.NewSmartList([]*return_credit.ReturnCredit{})}
}

func (l *ReturnCreditList) teaqlRows() *core.SmartList[*return_credit.ReturnCredit] {
	if l.items == nil { l.items = core.NewSmartList([]*return_credit.ReturnCredit{}) }
	return l.items
}

func (l *ReturnCreditList) Add(entity *return_credit.ReturnCredit) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *ReturnCreditList) Set(index int, entity *return_credit.ReturnCredit) {
	l.teaqlRows().Set(index, entity)
}

func (l *ReturnCreditList) Items() []*return_credit.ReturnCredit {
	return l.teaqlRows().IntoVec()
}

func (l *ReturnCreditList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *ReturnCreditList) SmartList() *core.SmartList[*return_credit.ReturnCredit] {
	return core.MapSmartList(l.teaqlRows(), func(entity *return_credit.ReturnCredit) *return_credit.ReturnCredit { return entity })
}
// RetailGroupFacet reads metadata of the selected relation; it never queries the database.
func (e *RefundStatus) RetailGroupFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("retailGroupEntity", name)
}
// ReturnCreditListFacet reads this parent's collection facet, not a global count.
func (e *RefundStatus) ReturnCreditListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("returnCreditList", name)
}

// newUninitialized allocates only local carriers; it does not grant insert intent.
func newUninitializedRefundStatus() *RefundStatus {
	entity := &RefundStatus{
		base:        core.NewBaseEntityData(),
		dirtyFields: make(map[string]bool),
		loadState:   make(map[string]bool),
		root:        core.NewEntityRoot(),
		ledgerID:    core.ValU64(0),
		relations:   make(map[string]core.Entity),
		loadedRelations: make(map[string]bool),
		returnCreditList: newReturnCreditList(),
	}
	return entity
}

// New reserves through Context before constructing mutation state or defaults.
func NewRefundStatus(context *runtime.UserContext) (*RefundStatus, error) {
	if context == nil { return nil, &core.EntityCreationError{Entity: "Refund Status"} }
	id, err := context.GenerateInternalId("Refund Status")
	if err != nil { return nil, err }
	entity := newUninitializedRefundStatus()
	entity.UpdateId(id)
	if err := entity.creationState.Reserve(entity.EntityName(), id); err != nil { return nil, err }
	entity.isNew = true
	entity.root.MarkAsNew(entity.EntityKey())
	initialized := context.InitializeEntity("RefundStatus", entity)
	typed, ok := initialized.(*RefundStatus)
	if !ok || typed == nil { return nil, fmt.Errorf("entity initializer changed RefundStatus to an incompatible type") }
	typed.teaqlEnsureState()
	if err := typed.creationState.Reserve(typed.EntityName(), id); err != nil { return nil, err }
	typed.UpdateId(id)
	if err := typed.base.RecordAllocatedID(id); err != nil { return nil, err }
	typed.isNew = true
	typed.root.MarkAsNew(typed.EntityKey())
	return typed, nil
}

// A hydrated read view is independent and never starts an insert ledger.
func newLoadedRefundStatus() *RefundStatus {
	entity := newUninitializedRefundStatus()
	entity.creationState.Hydrated()
	entity.returnCreditList.teaqlRows().IsLoaded = false
	return entity
}

func (e *RefundStatus) teaqlEnsureState() {
	if e.base == nil { e.base = core.NewBaseEntityData() }
	if e.root == nil { e.root = core.NewEntityRoot() }
	if e.dirtyFields == nil { e.dirtyFields = make(map[string]bool) }
	if e.loadState == nil { e.loadState = make(map[string]bool) }
	if e.relations == nil { e.relations = make(map[string]core.Entity) }
	if e.loadedRelations == nil { e.loadedRelations = make(map[string]bool) }
}

func (e *RefundStatus) EntityKey() core.EntityKey {
	e.teaqlEnsureState()
	if e.base.Id != 0 { return core.NewEntityKey(e.EntityName(), core.ValU64(e.base.Id)) }
	return core.NewEntityKey(e.EntityName(), e.ledgerID)
}

func (e *RefundStatus) EntityRoot() *core.EntityRoot { return e.root }

func (e *RefundStatus) AttachEntityRoot(root *core.EntityRoot) {
	if root == nil || root == e.root { return }
	root.MergeFrom(e.root)
	if root.CompositionError() != nil { return }
	e.root = root
		for _, child := range e.returnCreditList.Items() { child.AttachEntityRoot(root) }
}

func (e *RefundStatus) RelationEntity(name string) (core.Entity, bool) {
	value, ok := e.relations[name]
	return value, ok
}

func (e *RefundStatus) setRelationEntity(name string, value core.Entity) {
	e.relations[name] = value
}

func (e *RefundStatus) markRelationLoaded(name string) {
	e.loadedRelations[name] = true
	if name == "returnCreditList" || name == "return_credit_list" { e.returnCreditList.teaqlRows().IsLoaded = true }
}

func (e *RefundStatus) isRelationLoaded(name string) bool {
	return e.loadedRelations[name]
}

func (e *RefundStatus) MarkLoadedOnly(fields ...string) *RefundStatus {
	e.restrictLoadState = true
	e.loadState = make(map[string]bool, len(fields))
	for _, field := range fields { e.loadState[field] = true }
	return e
}

func (e *RefundStatus) IsLoaded(field string) bool {
	if e.isNew && !e.restrictLoadState { return true }
	return e.loadState[field]
}

func (e *RefundStatus) EntityName() string {
	return "Refund Status"
}

func (e *RefundStatus) EntityDescriptor() *core.EntityDescriptor {
	return nil // Handled by runtime context in Go
}

func (e *RefundStatus) Base() *core.BaseEntityData {
	return e.base
}

func (e *RefundStatus) IdValue() core.Value {
	return core.ValU64(e.base.Id)
}



// FromRecord replaces this entity's loaded snapshot and its obsolete pending
// intent only after validation. Other entities in the ledger are unaffected.
func (e *RefundStatus) FromRecord(record core.Record) error {
	return e.teaqlFromRecord(record, true)
}

func (e *RefundStatus) teaqlFromRecord(record core.Record, captureLoaded bool) error {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	base, err := core.BaseEntityDataFromRecord(record)
	if err != nil {
		return err
	}
	if captureLoaded {
		e.root.ClearEntity(oldKey)
		e.markedAsDelete = false
		e.creationState.Hydrated()
	} else {
		base.PreserveAllocatedIDFrom(e.base)
	}
	e.base = base
	e.root.Rekey(oldKey, e.EntityKey())
	e.root.SetOriginalVersion(e.EntityKey(), e.base.Version)
	e.isNew = false
	e.dirtyFields = make(map[string]bool)
	e.loadState = make(map[string]bool, len(record))
	e.restrictLoadState = true
	for field := range record { e.loadState[field] = true }
	if captureLoaded { e.loadedSnapshot = e.teaqlLoadedScalarSnapshot(e.IntoRecord()) }
	return nil
}

func (e *RefundStatus) teaqlScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewLoadedScalarSnapshot(record, teaqlRetailGroupStorageKey, teaqlIdStorageKey, teaqlNameStorageKey, teaqlCodeStorageKey, teaqlColorStorageKey, teaqlDisplayOrderStorageKey, teaqlProgressStorageKey, teaqlVersionStorageKey)
}

func (e *RefundStatus) teaqlLoadedScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewOwnedLoadedScalarSnapshot(e.EntityKey(), e.base.Version, record, teaqlRetailGroupStorageKey, teaqlIdStorageKey, teaqlNameStorageKey, teaqlCodeStorageKey, teaqlColorStorageKey, teaqlDisplayOrderStorageKey, teaqlProgressStorageKey, teaqlVersionStorageKey)
}

func (e *RefundStatus) teaqlAcceptPersisted(context *runtime.UserContext, record core.Record) error {
	if err := e.teaqlFromRecord(record, false); err != nil { return err }
	committed := e.teaqlLoadedScalarSnapshot(record)
	context.AcceptGraphReadback(func() { e.loadedSnapshot = committed; e.creationState.Hydrated() })
	return nil
}

// Capture only the explicitly composed owned graph; no shared Context state.
func (e *RefundStatus) TeaqlPrivacyEntries() []data_service.MutationPrivacyEntry {
	entries := []data_service.MutationPrivacyEntry{
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.loadedSnapshot.Values()),
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.teaqlScalarSnapshot(e.IntoRecord()).Values()),
	}
	for _, child := range e.returnCreditList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	return entries
}

func (e *RefundStatus) IntoRecord() core.Record {
	rec := e.base.ToRecord()
	if e.isNew && e.base.Id == 0 {
		delete(rec, "id")
	}
	return rec
}

func (e *RefundStatus) DirtyFields() []string {
	var fields []string
	for k, v := range e.dirtyFields {
		if v {
			fields = append(fields, k)
		}
	}
	return fields
}

func (e *RefundStatus) IsMarkedAsDelete() bool {
	return e.markedAsDelete
}

func (e *RefundStatus) MarkForDeletion() *RefundStatus {
	e.markedAsDelete = true
	e.root.MarkAsDeleted(e.EntityKey())
	return e
}

func (e *RefundStatus) IsNew() bool {
	return e.isNew
}

func (e *RefundStatus) MarkAsNew() {
	e.isNew = true
}

func (e *RefundStatus) GetComment() *string {
	return e.comment
}

func (e *RefundStatus) SetComment(comment string) {
	e.comment = &comment
}

func (e *RefundStatus) AuditAs(comment string) *RefundStatus {
	if _, err := core.NewMutationIntent(&comment); err != nil { panic(err) }
	e.comment = &comment
	return e
}

func (e *RefundStatus) Comment(comment string) *RefundStatus {
	e.comment = &comment
	return e
}

func (e *RefundStatus) Purpose(purpose string) *RefundStatus {
	e.purpose = &purpose
	return e
}

func (e *RefundStatus) OriginalValues() core.Record {
	return make(core.Record) // Basic implementation
}

func (e *RefundStatus) OnLoaded(context any) {
}

func (e *RefundStatus) IntoJson() any {
	return e // encoding/json dispatches MarshalJSON and preserves any error.
}

func (e *RefundStatus) ToJSON(profile ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	return generatedjson.Model.Serialize(e.EntityName(), e, profile...)
}

func (e *RefundStatus) MarshalJSON() ([]byte, error) { return e.ToJSON() }

// Only aliases captured from an executed query are public query properties.
// Never dump Base().Dynamic: it also contains modeled and private runtime data.
func (e *RefundStatus) JSONQueryProperties() core.Record { return e.base.QueryProperties() }

// Only shallow loaded values escape. Related documents are visited lazily by
// the runtime codec under its depth, byte and cycle guards.
func (e *RefundStatus) LoadedJSONFields() core.Record {
	all := e.IntoRecord()
	selected := make(core.Record)
	if e.IsLoaded(teaqlRetailGroupStorageKey) { if value, present := all[teaqlRetailGroupStorageKey]; present { selected[teaqlRetailGroupStorageKey] = value } }
	if e.IsLoaded(teaqlIdStorageKey) { if value, present := all[teaqlIdStorageKey]; present { selected[teaqlIdStorageKey] = value } }
	if e.IsLoaded(teaqlNameStorageKey) { if value, present := all[teaqlNameStorageKey]; present { selected[teaqlNameStorageKey] = value } }
	if e.IsLoaded(teaqlCodeStorageKey) { if value, present := all[teaqlCodeStorageKey]; present { selected[teaqlCodeStorageKey] = value } }
	if e.IsLoaded(teaqlColorStorageKey) { if value, present := all[teaqlColorStorageKey]; present { selected[teaqlColorStorageKey] = value } }
	if e.IsLoaded(teaqlDisplayOrderStorageKey) { if value, present := all[teaqlDisplayOrderStorageKey]; present { selected[teaqlDisplayOrderStorageKey] = value } }
	if e.IsLoaded(teaqlProgressStorageKey) { if value, present := all[teaqlProgressStorageKey]; present { selected[teaqlProgressStorageKey] = value } }
	if e.IsLoaded(teaqlVersionStorageKey) { if value, present := all[teaqlVersionStorageKey]; present { selected[teaqlVersionStorageKey] = value } }
	if e.isRelationLoaded("retailGroupEntity") { if target, present := e.relations["retailGroupEntity"]; present && target != nil { selected["retailGroupEntity"] = core.Value{V: target} } }
	includeReturnCreditList := e.ReturnCreditList().IsLoaded()
	for _, child := range e.ReturnCreditList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeReturnCreditList = true } }
	if includeReturnCreditList {
		items := make([]core.Value, 0, len(e.ReturnCreditList().Items()))
		for _, child := range e.ReturnCreditList().Items() { items = append(items, core.Value{V: child}) }
		selected["returnCreditList"] = core.ValList(items)
	}
	return selected
}

// Generated infrastructure used by the facade's typed factories. It never
// replaces an existing caller-owned entity or imports a parent entity package.
func TeaqlRefundStatusFromJSONRecord(record core.Record, factory func(string, core.Record) (core.Entity, error)) (*RefundStatus, error) {
	entity := newLoadedRefundStatus()
	if err := entity.FromRecord(record); err != nil { return nil, err }
	if value, selected := record["retailGroupEntity"]; selected {
		entity.markRelationLoaded("retailGroupEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Retail Group", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("retailGroupEntity", target)
		}
	}
	if value, selected := record["returnCreditList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Return Credit", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*return_credit.ReturnCredit); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.ReturnCreditList().Add(typed)
		}
	}
	return entity, nil
}

func (e *RefundStatus) Save(context *runtime.UserContext) (*RefundStatus, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, context.RecordTransactionSaveFailure(&core.EntityCreationError{Entity: "Refund Status"}) }
	intent, _ := core.NewMutationIntent(e.comment)
	var saved *RefundStatus
	var privacy *data_service.MutationPrivacy
	err := context.ExecutePreparedGraphSave(intent, func() (*runtime.MutationPlan, error) {
		if preflightErr := e.TeaqlPreflightGraph(context, intent); preflightErr != nil { return nil, preflightErr }
		privacy = data_service.NewMutationPrivacy(e.TeaqlPrivacyEntries()...)
		auditReason := intent.AuditReason()
		return runtime.MutationPlanFromEntityRoot(e.root, e.EntityName(), auditReason), nil
	}, func() error {
		var innerErr error
		saved, innerErr = e.TeaqlSaveWithinGraph(context, intent, nil, privacy)
		return innerErr
	})
	return saved, err
}

// TeaqlPreflightGraph runs Checker/Fix for the complete aggregate before the
// first provider mutation. It is generated infrastructure, not application API.
func (e *RefundStatus) TeaqlPreflightGraph(context *runtime.UserContext, intent core.MutationIntent) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Refund Status"} }
	if err := intent.Validate(); err != nil { return err }
	if err := e.TeaqlPrepareMutationViews(context); err != nil { return err }
	if err := e.TeaqlNormalizeMutationGraph(context); err != nil { return err }
	if err := context.ValidateGraphMutationVersions(e.root); err != nil { return err }
	if err := e.TeaqlAdmitMutationGraph(context); err != nil { return err }
	return e.TeaqlPreflightWithinGraph(context, intent, nil)
}

// Preserve instance-local intent before automatic ledger attachment can merge
// aliases. Known-baseline equal assignments are not writable intent.
func (e *RefundStatus) TeaqlPrepareMutationViews(context *runtime.UserContext) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Refund Status"} }
	if e.isNew { if err := e.creationState.RequireNew(e.EntityName(), e.base.Id); err != nil { return err } }
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	for index, child := range e.returnCreditList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("return_credit_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from returnCreditList: %w", err)
		}
	}
	return nil
}

// Cancel known-baseline equal assignments and attach the complete pending graph
// before the first Checker, Fix, business-ID allocation or version admission.
func (e *RefundStatus) TeaqlNormalizeMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	for index, child := range e.returnCreditList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("refund_status_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("return_credit_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from returnCreditList: %w", err)
		}
	}
	return nil
}

// Admit all writable object instances before any Checker/Fix can rewrite a
// carrier. Explicit compatible ledger composition into one view stays legal.
func (e *RefundStatus) TeaqlAdmitMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "return_credit_list", func() []*return_credit.ReturnCredit {
		if e.returnCreditList == nil { return nil }
		return e.returnCreditList.Items()
	}); err != nil { return err }
	for index, child := range e.returnCreditList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("return_credit_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from returnCreditList: %w", err)
		}
	}
	return nil
}

func (e *RefundStatus) TeaqlPreflightWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parent *core.EntityKey) error {
	if err := intent.Validate(); err != nil { return err }
	if e.isNew && e.markedAsDelete {
		if parent == nil { return fmt.Errorf("cancelled new root %s: create-then-delete has no persisted entity to return", e.EntityName()) }
		return nil
	}
	if err := context.PrepareGraphMutationLineage(e.root, e.EntityKey(), parent, intent, e.comment); err != nil { return err }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	if !e.markedAsDelete && (e.isNew || len(e.root.Change(e.EntityKey())) > 0) {
		if e.isNew {
		}
		operation := core.MutationUpdate
		if e.isNew { operation = core.MutationInsert }
		if operation == core.MutationUpdate {
			if !e.IsLoaded(teaqlRetailGroupStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlRetailGroupModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlIdStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlIdModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlNameStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlNameModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCodeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlCodeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlColorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlColorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlDisplayOrderStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlDisplayOrderModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlProgressStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlProgressModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlVersionStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RefundStatus", CanonicalLocation: runtime.Location().Property(teaqlVersionModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
		}
		checkedValues := e.IntoRecord()
		valuesBeforeCheck := e.IntoRecord()
		context.CaptureContextFixUndo(e.EntityName(), func() *core.BaseEntityData { return e.base }, e.root, e.EntityKey())
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Refund Status", Operation: operation, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
		for field, value := range checkedValues {
			if before, exists := valuesBeforeCheck[field]; !exists || !reflect.DeepEqual(before, value) {
				e.base.PutDynamic(field, value)
				canonical, mappingErr := context.CanonicalLedgerField(e.EntityName(), field)
				if mappingErr != nil { return mappingErr }
				e.root.Set(e.EntityKey(), canonical, value)
			}
		}
		if checkErr != nil { return checkErr }
	}
	for index, child := range e.returnCreditList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("refund_status_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("return_credit_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from returnCreditList: %w", err)
		}
	}
	return e.TeaqlNormalizeMutationGraph(context)
}

type teaqlRefundStatusSaveSnapshot struct {
	loadedSnapshot core.LoadedScalarSnapshot
	creationState core.EntityCreationState
	record core.Record
	queryProperties core.Record
	dirtyFields map[string]bool
	isNew bool
	markedAsDelete bool
	loadState map[string]bool
	restrictLoadState bool
	ledgerID core.Value
}

func (e *RefundStatus) teaqlSaveSnapshot() teaqlRefundStatusSaveSnapshot {
	dirty := make(map[string]bool, len(e.dirtyFields))
	for field, value := range e.dirtyFields { dirty[field] = value }
	loaded := make(map[string]bool, len(e.loadState))
	for field, value := range e.loadState { loaded[field] = value }
	return teaqlRefundStatusSaveSnapshot{
		loadedSnapshot: e.loadedSnapshot,
		creationState: e.creationState,
		queryProperties: e.base.QueryProperties(),
		record: e.IntoRecord(), dirtyFields: dirty, isNew: e.isNew,
		markedAsDelete: e.markedAsDelete, loadState: loaded,
		restrictLoadState: e.restrictLoadState, ledgerID: e.ledgerID,
	}
}

func (e *RefundStatus) teaqlRegisterGraphOutcome(context *runtime.UserContext, snapshot teaqlRefundStatusSaveSnapshot) {
	var restoreLedger func(core.Record, bool)
	if context.InUserContextTransaction() {
		restoreLedger = e.root.CaptureTransactionKey(e.EntityKey())
	}
	context.AfterGraphRollback(func() {
		var later core.Record
		var deleted bool
		if restoreLedger != nil {
			later = e.root.Change(e.EntityKey())
			deleted = e.root.IsDeleted(e.EntityKey())
			current := e.IntoRecord()
			if _, changed := later[teaqlRetailGroupModelKey]; changed {
				if value, loaded := current[teaqlRetailGroupStorageKey]; loaded {
					snapshot.record[teaqlRetailGroupStorageKey] = value
					snapshot.loadState[teaqlRetailGroupStorageKey] = true
					snapshot.dirtyFields[teaqlRetailGroupStorageKey] = true
				}
			}

			if _, changed := later[teaqlNameModelKey]; changed {
				if value, loaded := current[teaqlNameStorageKey]; loaded {
					snapshot.record[teaqlNameStorageKey] = value
					snapshot.loadState[teaqlNameStorageKey] = true
					snapshot.dirtyFields[teaqlNameStorageKey] = true
				}
			}
			if _, changed := later[teaqlCodeModelKey]; changed {
				if value, loaded := current[teaqlCodeStorageKey]; loaded {
					snapshot.record[teaqlCodeStorageKey] = value
					snapshot.loadState[teaqlCodeStorageKey] = true
					snapshot.dirtyFields[teaqlCodeStorageKey] = true
				}
			}
			if _, changed := later[teaqlColorModelKey]; changed {
				if value, loaded := current[teaqlColorStorageKey]; loaded {
					snapshot.record[teaqlColorStorageKey] = value
					snapshot.loadState[teaqlColorStorageKey] = true
					snapshot.dirtyFields[teaqlColorStorageKey] = true
				}
			}
			if _, changed := later[teaqlDisplayOrderModelKey]; changed {
				if value, loaded := current[teaqlDisplayOrderStorageKey]; loaded {
					snapshot.record[teaqlDisplayOrderStorageKey] = value
					snapshot.loadState[teaqlDisplayOrderStorageKey] = true
					snapshot.dirtyFields[teaqlDisplayOrderStorageKey] = true
				}
			}
			if _, changed := later[teaqlProgressModelKey]; changed {
				if value, loaded := current[teaqlProgressStorageKey]; loaded {
					snapshot.record[teaqlProgressStorageKey] = value
					snapshot.loadState[teaqlProgressStorageKey] = true
					snapshot.dirtyFields[teaqlProgressStorageKey] = true
				}
			}

		}
		if err := e.teaqlFromRecord(snapshot.record, false); err != nil { panic(err) }
		e.base.CaptureQueryProperties(snapshot.queryProperties)
		e.loadedSnapshot = snapshot.loadedSnapshot
		e.creationState = snapshot.creationState
		e.dirtyFields = snapshot.dirtyFields
		e.isNew = snapshot.isNew
		e.markedAsDelete = snapshot.markedAsDelete || deleted
		e.loadState = snapshot.loadState
		e.restrictLoadState = snapshot.restrictLoadState
		e.ledgerID = snapshot.ledgerID
		if restoreLedger != nil {
			restoreLedger(later, deleted)
		}
	})
	context.AcceptGraphReadback(func() { e.root.ClearEntity(e.EntityKey()) })
}

// TeaqlSaveWithinGraph is generated infrastructure used by related entity
// packages after the public root Save has opened the graph transaction.
func (e *RefundStatus) TeaqlSaveWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parentScope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, visited ...map[any]struct{}) (*RefundStatus, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, &core.EntityCreationError{Entity: "Refund Status"} }
	if e.isNew { if err := e.creationState.RequireNew(e.EntityName(), e.base.Id); err != nil { return nil, err } }
	if err := intent.Validate(); err != nil { return nil, err }
	// This traversal owns its pointer-identity set. Never deduplicate distinct
	// views by entity ID, or keep a guard on Context/entities across saves.
	var seen map[any]struct{}
	if len(visited) > 0 { seen = visited[0] }
	if seen == nil { seen = make(map[any]struct{}) }
	if _, exists := seen[e]; exists { return e, nil }
	seen[e] = struct{}{}
	if e.isNew && e.markedAsDelete {
		if parentScope == nil { return nil, fmt.Errorf("cancelled new root %s: create-then-delete has no persisted entity to return", e.EntityName()) }
		return e, nil
	}
	// Reached but unchanged entities are ancestry, not writes. Their changed
	// descendants still participate without requiring a complete parent projection.
	if !e.isNew && !e.markedAsDelete && len(e.root.Change(e.EntityKey())) == 0 {
		scope, err := core.MutationScopeForEntity(parentScope, e.EntityKey(), intent, e.comment)
		if err != nil { return nil, err }
		if err := e.saveCascade(context, intent, scope, privacy, seen); err != nil { return nil, err }
		return e, nil
	}
	snapshot := e.teaqlSaveSnapshot()
	e.teaqlRegisterGraphOutcome(context, snapshot)
	dsRaw := context.GetResource("dataService")
	if dsRaw == nil {
		return nil, fmt.Errorf("dataService not found in UserContext")
	}
	// Dynamic assert
	type mutator interface {
		Mutate(stdcontext.Context, data_service.MutationRequest) (*data_service.MutationResult, error)
	}
	ds, ok := dsRaw.(mutator)
	if !ok {
		return nil, fmt.Errorf("dataService does not implement Mutator")
	}


	if e.isNew {
		checkedValues := e.IntoRecord()
		valuesBeforeCheck := e.IntoRecord()
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Refund Status", Operation: core.MutationInsert, Values: checkedValues}, e.root, e.EntityKey())
		for field, value := range checkedValues {
			if before, exists := valuesBeforeCheck[field]; !exists || !reflect.DeepEqual(before, value) {
				canonical, mappingErr := context.CanonicalLedgerField(e.EntityName(), field)
				if mappingErr != nil { return nil, mappingErr }
				e.root.Set(e.EntityKey(), canonical, value)
			}
		}
		if checkErr != nil { return nil, checkErr }
		if err := e.teaqlFromRecord(checkedValues, false); err != nil { return nil, err }
		if e.base.Id == 0 {
			return nil, &core.EntityCreationError{Entity: e.EntityName()}
		} else if !e.base.HasAllocatedID() {
			if err := context.EnsureInternalIdFloor(context.Context, e.EntityName(), e.base.Id); err != nil {
				return nil, fmt.Errorf("synchronize id floor for %s: %w", e.EntityName(), err)
			}
		}
		if e.base.Version == 0 {
			e.base.Version = 1
		}
		scope, err := core.MutationScopeForEntity(parentScope, e.EntityKey(), intent, e.comment)
		if err != nil { return nil, err }
		cmd := core.NewInsertCommand("Refund Status")
		cmd.Values = e.IntoRecord()
		cmd.TraceChain = core.MutationTraceForEntity(e.root, e.EntityKey(), scope)
		request, err := data_service.NewMutationRequest(&data_service.InsertMutation{Cmd: cmd}, intent.Comment())
		if err != nil { return nil, err }
		request, err = data_service.WithMutationPrivacy(request, privacy)
		if err != nil { return nil, err }
		res, err := ds.Mutate(context, request)
		if err == nil {
			e.isNew = false
			e.dirtyFields = make(map[string]bool)
			if res.GeneratedValues != nil {
				if idVal, ok := res.GeneratedValues["id"]; ok {
					if idU64, ok := idVal.TryU64(); ok {
						e.base.Id = idU64
					} else if idI64, ok := idVal.TryI64(); ok {
						e.base.Id = uint64(idI64)
					}
				}
			}
		}
		if err != nil {
			return nil, err
		}
		if res.PersistedRecord == nil {
			return nil, fmt.Errorf("mutation did not return the authoritative persisted record")
		}
		if err := e.teaqlAcceptPersisted(context, res.PersistedRecord); err != nil {
			return nil, err
		}
		if err := e.saveCascade(context, intent, scope, privacy, seen); err != nil { return nil, err }
		return e, nil
	} else if e.markedAsDelete {
		scope, err := core.MutationScopeForEntity(parentScope, e.EntityKey(), intent, e.comment)
		if err != nil { return nil, err }
		expectedVersion := e.base.Version
		cmd := core.NewDeleteCommand("Refund Status", core.ValU64(e.base.Id)).
			WithExpectedVersion(expectedVersion)
		cmd.TraceChain = core.MutationTraceForEntity(e.root, e.EntityKey(), scope)
		request, err := data_service.NewMutationRequest(&data_service.DeleteMutation{Cmd: cmd}, intent.Comment())
		if err != nil { return nil, err }
		request, err = data_service.WithMutationPrivacy(request, privacy)
		if err != nil { return nil, err }
		res, err := ds.Mutate(context, request)
		if err != nil { return nil, err }
		if res.AffectedRows == 0 {
			return nil, fmt.Errorf("optimistic lock failed for %s(%d) at version %d", e.EntityName(), e.base.Id, expectedVersion)
		}
		e.base.Version = -(expectedVersion + 1)
		e.markedAsDelete = false
		e.dirtyFields = make(map[string]bool)
		if res.PersistedRecord == nil {
			return nil, fmt.Errorf("mutation did not return the authoritative persisted record")
		}
		if err := e.teaqlAcceptPersisted(context, res.PersistedRecord); err != nil { return nil, err }
		return e, nil
	} else {
		checkedValues := e.IntoRecord()
		valuesBeforeCheck := e.IntoRecord()
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Refund Status", Operation: core.MutationUpdate, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
		for field, value := range checkedValues {
			if before, exists := valuesBeforeCheck[field]; !exists || !reflect.DeepEqual(before, value) {
				canonical, mappingErr := context.CanonicalLedgerField(e.EntityName(), field)
				if mappingErr != nil { return nil, mappingErr }
				e.root.Set(e.EntityKey(), canonical, value)
			}
		}
		if checkErr != nil { return nil, checkErr }
		if err := e.teaqlFromRecord(checkedValues, false); err != nil { return nil, err }
		scope, err := core.MutationScopeForEntity(parentScope, e.EntityKey(), intent, e.comment)
		if err != nil { return nil, err }
		cmd := core.NewUpdateCommand("Refund Status", core.ValU64(e.base.Id))
		cmd.Values, err = context.StorageLedgerRecord(e.EntityName(), e.root.Change(e.EntityKey()))
		if err != nil { return nil, err }
		// A clean parent still carries the scope for changed descendants, but
		// must not emit an empty UPDATE or bump its optimistic version.
		if len(cmd.Values) == 0 {
			if err := e.saveCascade(context, intent, scope, privacy, seen); err != nil { return nil, err }
			return e, nil
		}
		expectedVersion := e.base.Version
		cmd.ExpectedVersion = &expectedVersion
		cmd.TraceChain = core.MutationTraceForEntity(e.root, e.EntityKey(), scope)
		request, err := data_service.NewMutationRequest(&data_service.UpdateMutation{Cmd: cmd}, intent.Comment())
		if err != nil { return nil, err }
		request, err = data_service.WithMutationPrivacy(request, privacy)
		if err != nil { return nil, err }
		res, err := ds.Mutate(context, request)
		if err == nil {
			if res.AffectedRows == 0 {
				return nil, fmt.Errorf("optimistic lock failed for %s(%d) at version %d", e.EntityName(), e.base.Id, expectedVersion)
			}
			e.base.Version = expectedVersion + 1
			e.dirtyFields = make(map[string]bool)
		}
		if err != nil {
			return nil, err
		}
		if res.PersistedRecord == nil {
			return nil, fmt.Errorf("mutation did not return the authoritative persisted record")
		}
		if err := e.teaqlAcceptPersisted(context, res.PersistedRecord); err != nil { return nil, err }
		if err := e.saveCascade(context, intent, scope, privacy, seen); err != nil { return nil, err }
		return e, nil
	}
}

func (e *RefundStatus) saveCascade(context *runtime.UserContext, intent core.MutationIntent, scope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, seen map[any]struct{}) error {
	for index, child := range e.returnCreditList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("refund_status_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("return_credit_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from returnCreditList: %w", err)
		}
	}
	return nil
}

func (e *RefundStatus) Id() uint64 {
	return e.base.Id
}

func (e *RefundStatus) UpdateId(value uint64) *RefundStatus {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	e.base.Id = value
	e.root.Rekey(oldKey, e.EntityKey())
	e.loadState[teaqlIdStorageKey] = true
	return e
}

func (e *RefundStatus) Name() string {
	val, _ := e.base.GetDynamic(teaqlNameStorageKey)
	res, _ := val.TryText()
	return res}

func (e *RefundStatus) UpdateName(value string) *RefundStatus {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlNameStorageKey, core.ValText(value))
	e.dirtyFields[teaqlNameStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlNameModelKey, core.ValText(value))
	e.loadState[teaqlNameStorageKey] = true
	return e
}

func (e *RefundStatus) Code() string {
	val, _ := e.base.GetDynamic(teaqlCodeStorageKey)
	res, _ := val.TryText()
	return res}

func (e *RefundStatus) UpdateCode(value string) *RefundStatus {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCodeStorageKey, core.ValText(value))
	e.dirtyFields[teaqlCodeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCodeModelKey, core.ValText(value))
	e.loadState[teaqlCodeStorageKey] = true
	return e
}

func (e *RefundStatus) Color() string {
	val, _ := e.base.GetDynamic(teaqlColorStorageKey)
	res, _ := val.TryText()
	return res}

func (e *RefundStatus) UpdateColor(value string) *RefundStatus {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlColorStorageKey, core.ValText(value))
	e.dirtyFields[teaqlColorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlColorModelKey, core.ValText(value))
	e.loadState[teaqlColorStorageKey] = true
	return e
}

func (e *RefundStatus) DisplayOrder() decimal.Decimal {
	val, _ := e.base.GetDynamic(teaqlDisplayOrderStorageKey)
	res, _ := val.TryDecimal()
	return res}

func (e *RefundStatus) UpdateDisplayOrder(value decimal.Decimal) *RefundStatus {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlDisplayOrderStorageKey, core.ValDecimal(value))
	e.dirtyFields[teaqlDisplayOrderStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlDisplayOrderModelKey, core.ValDecimal(value))
	e.loadState[teaqlDisplayOrderStorageKey] = true
	return e
}

func (e *RefundStatus) Progress() decimal.Decimal {
	val, _ := e.base.GetDynamic(teaqlProgressStorageKey)
	res, _ := val.TryDecimal()
	return res}

func (e *RefundStatus) UpdateProgress(value decimal.Decimal) *RefundStatus {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlProgressStorageKey, core.ValDecimal(value))
	e.dirtyFields[teaqlProgressStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlProgressModelKey, core.ValDecimal(value))
	e.loadState[teaqlProgressStorageKey] = true
	return e
}

func (e *RefundStatus) Version() int64 {
	return e.base.Version
}

func (e *RefundStatus) UpdateVersion(value int64) *RefundStatus {
	e.teaqlEnsureState()
	e.base.Version = value
	e.loadState[teaqlVersionStorageKey] = true
	return e
}
func (e *RefundStatus) RetailGroupId() uint64 {
	val, _ := e.base.GetDynamic(teaqlRetailGroupStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *RefundStatus) UpdateRetailGroupId(value uint64) *RefundStatus {
	previous, present := e.base.GetDynamic(teaqlRetailGroupStorageKey)
	e.base.PutDynamic(teaqlRetailGroupStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlRetailGroupStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlRetailGroupStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "retailGroupEntity")
		delete(e.loadedRelations, "retailGroupEntity")
	}
	e.root.Set(e.EntityKey(), teaqlRetailGroupModelKey, core.ValU64(value))
	e.loadState[teaqlRetailGroupStorageKey] = true
	return e
}
// DEBUG: constantObjectField is false

func (e *RefundStatus) ReturnCreditList() *ReturnCreditList {
	return e.returnCreditList
}
