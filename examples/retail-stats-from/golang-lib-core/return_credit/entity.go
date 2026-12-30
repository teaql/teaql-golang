package return_credit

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
)

var (
	_ = time.Time{}
	_ = decimal.Decimal{}
	_ = fmt.Sprint
	_ = strings.Join
	_ = errors.As
)

const (
    teaqlIdStorageKey = "id"
    teaqlIdModelKey = "id"
    teaqlSalesLineStorageKey = "sales_line_id"
    teaqlSalesLineModelKey = "sales_line"
    teaqlRefundStatusStorageKey = "refund_status_id"
    teaqlRefundStatusModelKey = "refund_status"
    teaqlCreditNumberStorageKey = "credit_number"
    teaqlCreditNumberModelKey = "credit_number"
    teaqlCreditDateStorageKey = "credit_date"
    teaqlCreditDateModelKey = "credit_date"
    teaqlReturnedUnitsStorageKey = "returned_units"
    teaqlReturnedUnitsModelKey = "returned_units"
    teaqlRefundMinorStorageKey = "refund_minor"
    teaqlRefundMinorModelKey = "refund_minor"
    teaqlRecoveredCostMinorStorageKey = "recovered_cost_minor"
    teaqlRecoveredCostMinorModelKey = "recovered_cost_minor"
    teaqlCreateTimeStorageKey = "create_time"
    teaqlCreateTimeModelKey = "create_time"
    teaqlUpdateTimeStorageKey = "update_time"
    teaqlUpdateTimeModelKey = "update_time"
    teaqlVersionStorageKey = "version"
    teaqlVersionModelKey = "version"
)


type ReturnCredit struct {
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
}

// SalesLineFacet reads metadata of the selected relation; it never queries the database.
func (e *ReturnCredit) SalesLineFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("salesLineEntity", name)
}

// RefundStatusFacet reads metadata of the selected relation; it never queries the database.
func (e *ReturnCredit) RefundStatusFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("refundStatusEntity", name)
}

// newUninitialized allocates only local carriers; it does not grant insert intent.
func newUninitializedReturnCredit() *ReturnCredit {
	entity := &ReturnCredit{
		base:        core.NewBaseEntityData(),
		dirtyFields: make(map[string]bool),
		loadState:   make(map[string]bool),
		root:        core.NewEntityRoot(),
		ledgerID:    core.ValU64(0),
		relations:   make(map[string]core.Entity),
		loadedRelations: make(map[string]bool),
	}
	return entity
}

// New reserves through Context before constructing mutation state or defaults.
func NewReturnCredit(context *runtime.UserContext) (*ReturnCredit, error) {
	if context == nil { return nil, &core.EntityCreationError{Entity: "Return Credit"} }
	id, err := context.GenerateInternalId("Return Credit")
	if err != nil { return nil, err }
	entity := newUninitializedReturnCredit()
	entity.UpdateId(id)
	if err := entity.creationState.Reserve(entity.EntityName(), id); err != nil { return nil, err }
	entity.isNew = true
	entity.root.MarkAsNew(entity.EntityKey())
	initialized := context.InitializeEntity("ReturnCredit", entity)
	typed, ok := initialized.(*ReturnCredit)
	if !ok || typed == nil { return nil, fmt.Errorf("entity initializer changed ReturnCredit to an incompatible type") }
	typed.teaqlEnsureState()
	if err := typed.creationState.Reserve(typed.EntityName(), id); err != nil { return nil, err }
	typed.UpdateId(id)
	if err := typed.base.RecordAllocatedID(id); err != nil { return nil, err }
	typed.isNew = true
	typed.root.MarkAsNew(typed.EntityKey())
	return typed, nil
}

// A hydrated read view is independent and never starts an insert ledger.
func newLoadedReturnCredit() *ReturnCredit {
	entity := newUninitializedReturnCredit()
	entity.creationState.Hydrated()
	return entity
}

func (e *ReturnCredit) teaqlEnsureState() {
	if e.base == nil { e.base = core.NewBaseEntityData() }
	if e.root == nil { e.root = core.NewEntityRoot() }
	if e.dirtyFields == nil { e.dirtyFields = make(map[string]bool) }
	if e.loadState == nil { e.loadState = make(map[string]bool) }
	if e.relations == nil { e.relations = make(map[string]core.Entity) }
	if e.loadedRelations == nil { e.loadedRelations = make(map[string]bool) }
}

func (e *ReturnCredit) EntityKey() core.EntityKey {
	e.teaqlEnsureState()
	if e.base.Id != 0 { return core.NewEntityKey(e.EntityName(), core.ValU64(e.base.Id)) }
	return core.NewEntityKey(e.EntityName(), e.ledgerID)
}

func (e *ReturnCredit) EntityRoot() *core.EntityRoot { return e.root }

func (e *ReturnCredit) AttachEntityRoot(root *core.EntityRoot) {
	if root == nil || root == e.root { return }
	root.MergeFrom(e.root)
	if root.CompositionError() != nil { return }
	e.root = root
}

func (e *ReturnCredit) RelationEntity(name string) (core.Entity, bool) {
	value, ok := e.relations[name]
	return value, ok
}

func (e *ReturnCredit) setRelationEntity(name string, value core.Entity) {
	e.relations[name] = value
}

func (e *ReturnCredit) markRelationLoaded(name string) {
	e.loadedRelations[name] = true
}

func (e *ReturnCredit) isRelationLoaded(name string) bool {
	return e.loadedRelations[name]
}

func (e *ReturnCredit) MarkLoadedOnly(fields ...string) *ReturnCredit {
	e.restrictLoadState = true
	e.loadState = make(map[string]bool, len(fields))
	for _, field := range fields { e.loadState[field] = true }
	return e
}

func (e *ReturnCredit) IsLoaded(field string) bool {
	if e.isNew && !e.restrictLoadState { return true }
	return e.loadState[field]
}

func (e *ReturnCredit) EntityName() string {
	return "Return Credit"
}

func (e *ReturnCredit) EntityDescriptor() *core.EntityDescriptor {
	return nil // Handled by runtime context in Go
}

func (e *ReturnCredit) Base() *core.BaseEntityData {
	return e.base
}

func (e *ReturnCredit) IdValue() core.Value {
	return core.ValU64(e.base.Id)
}



// FromRecord replaces this entity's loaded snapshot and its obsolete pending
// intent only after validation. Other entities in the ledger are unaffected.
func (e *ReturnCredit) FromRecord(record core.Record) error {
	return e.teaqlFromRecord(record, true)
}

func (e *ReturnCredit) teaqlFromRecord(record core.Record, captureLoaded bool) error {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	base, err := core.BaseEntityDataFromRecord(record)
	if err != nil {
		return err
	}
	if value, present := base.Dynamic[teaqlReturnedUnitsStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Return Credit", teaqlReturnedUnitsModelKey, value); err != nil { return err }
	}

	if value, present := base.Dynamic[teaqlRefundMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Return Credit", teaqlRefundMinorModelKey, value); err != nil { return err }
	}

	if value, present := base.Dynamic[teaqlRecoveredCostMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Return Credit", teaqlRecoveredCostMinorModelKey, value); err != nil { return err }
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

func (e *ReturnCredit) teaqlScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewLoadedScalarSnapshot(record, teaqlIdStorageKey, teaqlSalesLineStorageKey, teaqlRefundStatusStorageKey, teaqlCreditNumberStorageKey, teaqlCreditDateStorageKey, teaqlReturnedUnitsStorageKey, teaqlRefundMinorStorageKey, teaqlRecoveredCostMinorStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *ReturnCredit) teaqlLoadedScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewOwnedLoadedScalarSnapshot(e.EntityKey(), e.base.Version, record, teaqlIdStorageKey, teaqlSalesLineStorageKey, teaqlRefundStatusStorageKey, teaqlCreditNumberStorageKey, teaqlCreditDateStorageKey, teaqlReturnedUnitsStorageKey, teaqlRefundMinorStorageKey, teaqlRecoveredCostMinorStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *ReturnCredit) teaqlAcceptPersisted(context *runtime.UserContext, record core.Record) error {
	if err := e.teaqlFromRecord(record, false); err != nil { return err }
	committed := e.teaqlLoadedScalarSnapshot(record)
	context.AcceptGraphReadback(func() { e.loadedSnapshot = committed; e.creationState.Hydrated() })
	return nil
}

// Capture only the explicitly composed owned graph; no shared Context state.
func (e *ReturnCredit) TeaqlPrivacyEntries() []data_service.MutationPrivacyEntry {
	entries := []data_service.MutationPrivacyEntry{
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.loadedSnapshot.Values()),
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.teaqlScalarSnapshot(e.IntoRecord()).Values()),
	}
	return entries
}

func (e *ReturnCredit) IntoRecord() core.Record {
	rec := e.base.ToRecord()
	if e.isNew && e.base.Id == 0 {
		delete(rec, "id")
	}
	return rec
}

func (e *ReturnCredit) DirtyFields() []string {
	var fields []string
	for k, v := range e.dirtyFields {
		if v {
			fields = append(fields, k)
		}
	}
	return fields
}

func (e *ReturnCredit) IsMarkedAsDelete() bool {
	return e.markedAsDelete
}

func (e *ReturnCredit) MarkForDeletion() *ReturnCredit {
	e.markedAsDelete = true
	e.root.MarkAsDeleted(e.EntityKey())
	return e
}

func (e *ReturnCredit) IsNew() bool {
	return e.isNew
}

func (e *ReturnCredit) MarkAsNew() {
	e.isNew = true
}

func (e *ReturnCredit) GetComment() *string {
	return e.comment
}

func (e *ReturnCredit) SetComment(comment string) {
	e.comment = &comment
}

func (e *ReturnCredit) AuditAs(comment string) *ReturnCredit {
	if _, err := core.NewMutationIntent(&comment); err != nil { panic(err) }
	e.comment = &comment
	return e
}

func (e *ReturnCredit) Comment(comment string) *ReturnCredit {
	e.comment = &comment
	return e
}

func (e *ReturnCredit) Purpose(purpose string) *ReturnCredit {
	e.purpose = &purpose
	return e
}

func (e *ReturnCredit) OriginalValues() core.Record {
	return make(core.Record) // Basic implementation
}

func (e *ReturnCredit) OnLoaded(context any) {
}

func (e *ReturnCredit) IntoJson() any {
	return e // encoding/json dispatches MarshalJSON and preserves any error.
}

func (e *ReturnCredit) ToJSON(profile ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	return generatedjson.Model.Serialize(e.EntityName(), e, profile...)
}

func (e *ReturnCredit) MarshalJSON() ([]byte, error) { return e.ToJSON() }

// Only aliases captured from an executed query are public query properties.
// Never dump Base().Dynamic: it also contains modeled and private runtime data.
func (e *ReturnCredit) JSONQueryProperties() core.Record { return e.base.QueryProperties() }

// Only shallow loaded values escape. Related documents are visited lazily by
// the runtime codec under its depth, byte and cycle guards.
func (e *ReturnCredit) LoadedJSONFields() core.Record {
	all := e.IntoRecord()
	selected := make(core.Record)
	if e.IsLoaded(teaqlIdStorageKey) { if value, present := all[teaqlIdStorageKey]; present { selected[teaqlIdStorageKey] = value } }
	if e.IsLoaded(teaqlSalesLineStorageKey) { if value, present := all[teaqlSalesLineStorageKey]; present { selected[teaqlSalesLineStorageKey] = value } }
	if e.IsLoaded(teaqlRefundStatusStorageKey) { if value, present := all[teaqlRefundStatusStorageKey]; present { selected[teaqlRefundStatusStorageKey] = value } }
	if e.IsLoaded(teaqlCreditNumberStorageKey) { if value, present := all[teaqlCreditNumberStorageKey]; present { selected[teaqlCreditNumberStorageKey] = value } }
	if e.IsLoaded(teaqlCreditDateStorageKey) { if value, present := all[teaqlCreditDateStorageKey]; present { selected[teaqlCreditDateStorageKey] = value } }
	if e.IsLoaded(teaqlReturnedUnitsStorageKey) { if value, present := all[teaqlReturnedUnitsStorageKey]; present { selected[teaqlReturnedUnitsStorageKey] = value } }
	if e.IsLoaded(teaqlRefundMinorStorageKey) { if value, present := all[teaqlRefundMinorStorageKey]; present { selected[teaqlRefundMinorStorageKey] = value } }
	if e.IsLoaded(teaqlRecoveredCostMinorStorageKey) { if value, present := all[teaqlRecoveredCostMinorStorageKey]; present { selected[teaqlRecoveredCostMinorStorageKey] = value } }
	if e.IsLoaded(teaqlCreateTimeStorageKey) { if value, present := all[teaqlCreateTimeStorageKey]; present { selected[teaqlCreateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlUpdateTimeStorageKey) { if value, present := all[teaqlUpdateTimeStorageKey]; present { selected[teaqlUpdateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlVersionStorageKey) { if value, present := all[teaqlVersionStorageKey]; present { selected[teaqlVersionStorageKey] = value } }
	if e.isRelationLoaded("salesLineEntity") { if target, present := e.relations["salesLineEntity"]; present && target != nil { selected["salesLineEntity"] = core.Value{V: target} } }
	if e.isRelationLoaded("refundStatusEntity") { if target, present := e.relations["refundStatusEntity"]; present && target != nil { selected["refundStatusEntity"] = core.Value{V: target} } }
	return selected
}

// Generated infrastructure used by the facade's typed factories. It never
// replaces an existing caller-owned entity or imports a parent entity package.
func TeaqlReturnCreditFromJSONRecord(record core.Record, factory func(string, core.Record) (core.Entity, error)) (*ReturnCredit, error) {
	entity := newLoadedReturnCredit()
	if err := entity.FromRecord(record); err != nil { return nil, err }
	if value, selected := record["salesLineEntity"]; selected {
		entity.markRelationLoaded("salesLineEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Sales Line", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("salesLineEntity", target)
		}
	}
	if value, selected := record["refundStatusEntity"]; selected {
		entity.markRelationLoaded("refundStatusEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Refund Status", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("refundStatusEntity", target)
		}
	}
	return entity, nil
}

func (e *ReturnCredit) Save(context *runtime.UserContext) (*ReturnCredit, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, context.RecordTransactionSaveFailure(&core.EntityCreationError{Entity: "Return Credit"}) }
	intent, _ := core.NewMutationIntent(e.comment)
	var saved *ReturnCredit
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
func (e *ReturnCredit) TeaqlPreflightGraph(context *runtime.UserContext, intent core.MutationIntent) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Return Credit"} }
	if err := intent.Validate(); err != nil { return err }
	if err := e.TeaqlPrepareMutationViews(context); err != nil { return err }
	if err := e.TeaqlNormalizeMutationGraph(context); err != nil { return err }
	if err := context.ValidateGraphMutationVersions(e.root); err != nil { return err }
	if err := e.TeaqlAdmitMutationGraph(context); err != nil { return err }
	return e.TeaqlPreflightWithinGraph(context, intent, nil)
}

// Preserve instance-local intent before automatic ledger attachment can merge
// aliases. Known-baseline equal assignments are not writable intent.
func (e *ReturnCredit) TeaqlPrepareMutationViews(context *runtime.UserContext) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Return Credit"} }
	if e.isNew { if err := e.creationState.RequireNew(e.EntityName(), e.base.Id); err != nil { return err } }
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	return nil
}

// Cancel known-baseline equal assignments and attach the complete pending graph
// before the first Checker, Fix, business-ID allocation or version admission.
func (e *ReturnCredit) TeaqlNormalizeMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	return nil
}

// Admit all writable object instances before any Checker/Fix can rewrite a
// carrier. Explicit compatible ledger composition into one view stays legal.
func (e *ReturnCredit) TeaqlAdmitMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	return nil
}

func (e *ReturnCredit) TeaqlPreflightWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parent *core.EntityKey) error {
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
			if !e.IsLoaded(teaqlIdStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlIdModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlSalesLineStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlSalesLineModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlRefundStatusStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlRefundStatusModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCreditNumberStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlCreditNumberModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCreditDateStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlCreditDateModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlReturnedUnitsStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlReturnedUnitsModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlRefundMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlRefundMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlRecoveredCostMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlRecoveredCostMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCreateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlCreateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlUpdateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlUpdateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlVersionStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "ReturnCredit", CanonicalLocation: runtime.Location().Property(teaqlVersionModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
		}
		checkedValues := e.IntoRecord()
		valuesBeforeCheck := e.IntoRecord()
		context.CaptureContextFixUndo(e.EntityName(), func() *core.BaseEntityData { return e.base }, e.root, e.EntityKey())
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Return Credit", Operation: operation, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
	return e.TeaqlNormalizeMutationGraph(context)
}

type teaqlReturnCreditSaveSnapshot struct {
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

func (e *ReturnCredit) teaqlSaveSnapshot() teaqlReturnCreditSaveSnapshot {
	dirty := make(map[string]bool, len(e.dirtyFields))
	for field, value := range e.dirtyFields { dirty[field] = value }
	loaded := make(map[string]bool, len(e.loadState))
	for field, value := range e.loadState { loaded[field] = value }
	return teaqlReturnCreditSaveSnapshot{
		loadedSnapshot: e.loadedSnapshot,
		creationState: e.creationState,
		queryProperties: e.base.QueryProperties(),
		record: e.IntoRecord(), dirtyFields: dirty, isNew: e.isNew,
		markedAsDelete: e.markedAsDelete, loadState: loaded,
		restrictLoadState: e.restrictLoadState, ledgerID: e.ledgerID,
	}
}

func (e *ReturnCredit) teaqlRegisterGraphOutcome(context *runtime.UserContext, snapshot teaqlReturnCreditSaveSnapshot) {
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
			if _, changed := later[teaqlSalesLineModelKey]; changed {
				if value, loaded := current[teaqlSalesLineStorageKey]; loaded {
					snapshot.record[teaqlSalesLineStorageKey] = value
					snapshot.loadState[teaqlSalesLineStorageKey] = true
					snapshot.dirtyFields[teaqlSalesLineStorageKey] = true
				}
			}
			if _, changed := later[teaqlRefundStatusModelKey]; changed {
				if value, loaded := current[teaqlRefundStatusStorageKey]; loaded {
					snapshot.record[teaqlRefundStatusStorageKey] = value
					snapshot.loadState[teaqlRefundStatusStorageKey] = true
					snapshot.dirtyFields[teaqlRefundStatusStorageKey] = true
				}
			}
			if _, changed := later[teaqlCreditNumberModelKey]; changed {
				if value, loaded := current[teaqlCreditNumberStorageKey]; loaded {
					snapshot.record[teaqlCreditNumberStorageKey] = value
					snapshot.loadState[teaqlCreditNumberStorageKey] = true
					snapshot.dirtyFields[teaqlCreditNumberStorageKey] = true
				}
			}
			if _, changed := later[teaqlCreditDateModelKey]; changed {
				if value, loaded := current[teaqlCreditDateStorageKey]; loaded {
					snapshot.record[teaqlCreditDateStorageKey] = value
					snapshot.loadState[teaqlCreditDateStorageKey] = true
					snapshot.dirtyFields[teaqlCreditDateStorageKey] = true
				}
			}
			if _, changed := later[teaqlReturnedUnitsModelKey]; changed {
				if value, loaded := current[teaqlReturnedUnitsStorageKey]; loaded {
					snapshot.record[teaqlReturnedUnitsStorageKey] = value
					snapshot.loadState[teaqlReturnedUnitsStorageKey] = true
					snapshot.dirtyFields[teaqlReturnedUnitsStorageKey] = true
				}
			}
			if _, changed := later[teaqlRefundMinorModelKey]; changed {
				if value, loaded := current[teaqlRefundMinorStorageKey]; loaded {
					snapshot.record[teaqlRefundMinorStorageKey] = value
					snapshot.loadState[teaqlRefundMinorStorageKey] = true
					snapshot.dirtyFields[teaqlRefundMinorStorageKey] = true
				}
			}
			if _, changed := later[teaqlRecoveredCostMinorModelKey]; changed {
				if value, loaded := current[teaqlRecoveredCostMinorStorageKey]; loaded {
					snapshot.record[teaqlRecoveredCostMinorStorageKey] = value
					snapshot.loadState[teaqlRecoveredCostMinorStorageKey] = true
					snapshot.dirtyFields[teaqlRecoveredCostMinorStorageKey] = true
				}
			}
			if _, changed := later[teaqlCreateTimeModelKey]; changed {
				if value, loaded := current[teaqlCreateTimeStorageKey]; loaded {
					snapshot.record[teaqlCreateTimeStorageKey] = value
					snapshot.loadState[teaqlCreateTimeStorageKey] = true
					snapshot.dirtyFields[teaqlCreateTimeStorageKey] = true
				}
			}
			if _, changed := later[teaqlUpdateTimeModelKey]; changed {
				if value, loaded := current[teaqlUpdateTimeStorageKey]; loaded {
					snapshot.record[teaqlUpdateTimeStorageKey] = value
					snapshot.loadState[teaqlUpdateTimeStorageKey] = true
					snapshot.dirtyFields[teaqlUpdateTimeStorageKey] = true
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
func (e *ReturnCredit) TeaqlSaveWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parentScope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, visited ...map[any]struct{}) (*ReturnCredit, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, &core.EntityCreationError{Entity: "Return Credit"} }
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Return Credit", Operation: core.MutationInsert, Values: checkedValues}, e.root, e.EntityKey())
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
		cmd := core.NewInsertCommand("Return Credit")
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
		cmd := core.NewDeleteCommand("Return Credit", core.ValU64(e.base.Id)).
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Return Credit", Operation: core.MutationUpdate, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
		cmd := core.NewUpdateCommand("Return Credit", core.ValU64(e.base.Id))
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

func (e *ReturnCredit) saveCascade(context *runtime.UserContext, intent core.MutationIntent, scope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, seen map[any]struct{}) error {
	return nil
}

func (e *ReturnCredit) Id() uint64 {
	return e.base.Id
}

func (e *ReturnCredit) UpdateId(value uint64) *ReturnCredit {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	e.base.Id = value
	e.root.Rekey(oldKey, e.EntityKey())
	e.loadState[teaqlIdStorageKey] = true
	return e
}

func (e *ReturnCredit) CreditNumber() string {
	val, _ := e.base.GetDynamic(teaqlCreditNumberStorageKey)
	res, _ := val.TryText()
	return res}

func (e *ReturnCredit) UpdateCreditNumber(value string) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCreditNumberStorageKey, core.ValText(value))
	e.dirtyFields[teaqlCreditNumberStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCreditNumberModelKey, core.ValText(value))
	e.loadState[teaqlCreditNumberStorageKey] = true
	return e
}

func (e *ReturnCredit) CreditDate() time.Time {
	val, _ := e.base.GetDynamic(teaqlCreditDateStorageKey)
	res, _ := val.TryDate()
	return res}

func (e *ReturnCredit) UpdateCreditDate(value time.Time) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCreditDateStorageKey, core.ValDate(value))
	e.dirtyFields[teaqlCreditDateStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCreditDateModelKey, core.ValDate(value))
	e.loadState[teaqlCreditDateStorageKey] = true
	return e
}

func (e *ReturnCredit) ReturnedUnits() int64 {
	val, _ := e.base.GetDynamic(teaqlReturnedUnitsStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *ReturnCredit) UpdateReturnedUnits(value int64) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlReturnedUnitsStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlReturnedUnitsStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlReturnedUnitsModelKey, core.ValI64(value))
	e.loadState[teaqlReturnedUnitsStorageKey] = true
	return e
}

func (e *ReturnCredit) RefundMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlRefundMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *ReturnCredit) UpdateRefundMinor(value int64) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlRefundMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlRefundMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlRefundMinorModelKey, core.ValI64(value))
	e.loadState[teaqlRefundMinorStorageKey] = true
	return e
}

func (e *ReturnCredit) RecoveredCostMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlRecoveredCostMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *ReturnCredit) UpdateRecoveredCostMinor(value int64) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlRecoveredCostMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlRecoveredCostMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlRecoveredCostMinorModelKey, core.ValI64(value))
	e.loadState[teaqlRecoveredCostMinorStorageKey] = true
	return e
}

func (e *ReturnCredit) CreateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlCreateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *ReturnCredit) UpdateCreateTime(value time.Time) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlCreateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCreateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlCreateTimeStorageKey] = true
	return e
}

func (e *ReturnCredit) UpdateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlUpdateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *ReturnCredit) UpdateUpdateTime(value time.Time) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlUpdateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlUpdateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlUpdateTimeStorageKey] = true
	return e
}

func (e *ReturnCredit) Version() int64 {
	return e.base.Version
}

func (e *ReturnCredit) UpdateVersion(value int64) *ReturnCredit {
	e.teaqlEnsureState()
	e.base.Version = value
	e.loadState[teaqlVersionStorageKey] = true
	return e
}
func (e *ReturnCredit) SalesLineId() uint64 {
	val, _ := e.base.GetDynamic(teaqlSalesLineStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *ReturnCredit) UpdateSalesLineId(value uint64) *ReturnCredit {
	previous, present := e.base.GetDynamic(teaqlSalesLineStorageKey)
	e.base.PutDynamic(teaqlSalesLineStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlSalesLineStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlSalesLineStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "salesLineEntity")
		delete(e.loadedRelations, "salesLineEntity")
	}
	e.root.Set(e.EntityKey(), teaqlSalesLineModelKey, core.ValU64(value))
	e.loadState[teaqlSalesLineStorageKey] = true
	return e
}
// DEBUG: constantObjectField is false


func (e *ReturnCredit) RefundStatusId() uint64 {
	val, _ := e.base.GetDynamic(teaqlRefundStatusStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *ReturnCredit) UpdateRefundStatusId(value uint64) *ReturnCredit {
	previous, present := e.base.GetDynamic(teaqlRefundStatusStorageKey)
	e.base.PutDynamic(teaqlRefundStatusStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlRefundStatusStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlRefundStatusStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "refundStatusEntity")
		delete(e.loadedRelations, "refundStatusEntity")
	}
	e.root.Set(e.EntityKey(), teaqlRefundStatusModelKey, core.ValU64(value))
	e.loadState[teaqlRefundStatusStorageKey] = true
	return e
}
// DEBUG: constantObjectField is true

func (e *ReturnCredit) UpdateRefundStatusToRequested() *ReturnCredit {
	return e.UpdateRefundStatusId(1001)
}

func (e *ReturnCredit) RefundStatusIsRequested() bool {
	return e.RefundStatusId() == 1001
}

func (e *ReturnCredit) UpdateRefundStatusToSettled() *ReturnCredit {
	return e.UpdateRefundStatusId(1002)
}

func (e *ReturnCredit) RefundStatusIsSettled() bool {
	return e.RefundStatusId() == 1002
}

func (e *ReturnCredit) UpdateRefundStatusToRejected() *ReturnCredit {
	return e.UpdateRefundStatusId(1003)
}

func (e *ReturnCredit) RefundStatusIsRejected() bool {
	return e.RefundStatusId() == 1003
}
