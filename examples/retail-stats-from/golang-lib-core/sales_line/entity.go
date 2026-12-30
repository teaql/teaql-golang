package sales_line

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
    teaqlIdStorageKey = "id"
    teaqlIdModelKey = "id"
    teaqlSalesOrderStorageKey = "sales_order_id"
    teaqlSalesOrderModelKey = "sales_order"
    teaqlStockItemStorageKey = "stock_item_id"
    teaqlStockItemModelKey = "stock_item"
    teaqlQuantityStorageKey = "quantity"
    teaqlQuantityModelKey = "quantity"
    teaqlUnitPriceMinorStorageKey = "unit_price_minor"
    teaqlUnitPriceMinorModelKey = "unit_price_minor"
    teaqlDiscountMinorStorageKey = "discount_minor"
    teaqlDiscountMinorModelKey = "discount_minor"
    teaqlLineAmountMinorStorageKey = "line_amount_minor"
    teaqlLineAmountMinorModelKey = "line_amount_minor"
    teaqlUnitCostMinorStorageKey = "unit_cost_minor"
    teaqlUnitCostMinorModelKey = "unit_cost_minor"
    teaqlCreateTimeStorageKey = "create_time"
    teaqlCreateTimeModelKey = "create_time"
    teaqlUpdateTimeStorageKey = "update_time"
    teaqlUpdateTimeModelKey = "update_time"
    teaqlVersionStorageKey = "version"
    teaqlVersionModelKey = "version"
)


type SalesLine struct {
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
// SalesOrderFacet reads metadata of the selected relation; it never queries the database.
func (e *SalesLine) SalesOrderFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("salesOrderEntity", name)
}

// StockItemFacet reads metadata of the selected relation; it never queries the database.
func (e *SalesLine) StockItemFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("stockItemEntity", name)
}
// ReturnCreditListFacet reads this parent's collection facet, not a global count.
func (e *SalesLine) ReturnCreditListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("returnCreditList", name)
}

// newUninitialized allocates only local carriers; it does not grant insert intent.
func newUninitializedSalesLine() *SalesLine {
	entity := &SalesLine{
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
func NewSalesLine(context *runtime.UserContext) (*SalesLine, error) {
	if context == nil { return nil, &core.EntityCreationError{Entity: "Sales Line"} }
	id, err := context.GenerateInternalId("Sales Line")
	if err != nil { return nil, err }
	entity := newUninitializedSalesLine()
	entity.UpdateId(id)
	if err := entity.creationState.Reserve(entity.EntityName(), id); err != nil { return nil, err }
	entity.isNew = true
	entity.root.MarkAsNew(entity.EntityKey())
	initialized := context.InitializeEntity("SalesLine", entity)
	typed, ok := initialized.(*SalesLine)
	if !ok || typed == nil { return nil, fmt.Errorf("entity initializer changed SalesLine to an incompatible type") }
	typed.teaqlEnsureState()
	if err := typed.creationState.Reserve(typed.EntityName(), id); err != nil { return nil, err }
	typed.UpdateId(id)
	if err := typed.base.RecordAllocatedID(id); err != nil { return nil, err }
	typed.isNew = true
	typed.root.MarkAsNew(typed.EntityKey())
	return typed, nil
}

// A hydrated read view is independent and never starts an insert ledger.
func newLoadedSalesLine() *SalesLine {
	entity := newUninitializedSalesLine()
	entity.creationState.Hydrated()
	entity.returnCreditList.teaqlRows().IsLoaded = false
	return entity
}

func (e *SalesLine) teaqlEnsureState() {
	if e.base == nil { e.base = core.NewBaseEntityData() }
	if e.root == nil { e.root = core.NewEntityRoot() }
	if e.dirtyFields == nil { e.dirtyFields = make(map[string]bool) }
	if e.loadState == nil { e.loadState = make(map[string]bool) }
	if e.relations == nil { e.relations = make(map[string]core.Entity) }
	if e.loadedRelations == nil { e.loadedRelations = make(map[string]bool) }
}

func (e *SalesLine) EntityKey() core.EntityKey {
	e.teaqlEnsureState()
	if e.base.Id != 0 { return core.NewEntityKey(e.EntityName(), core.ValU64(e.base.Id)) }
	return core.NewEntityKey(e.EntityName(), e.ledgerID)
}

func (e *SalesLine) EntityRoot() *core.EntityRoot { return e.root }

func (e *SalesLine) AttachEntityRoot(root *core.EntityRoot) {
	if root == nil || root == e.root { return }
	root.MergeFrom(e.root)
	if root.CompositionError() != nil { return }
	e.root = root
		for _, child := range e.returnCreditList.Items() { child.AttachEntityRoot(root) }
}

func (e *SalesLine) RelationEntity(name string) (core.Entity, bool) {
	value, ok := e.relations[name]
	return value, ok
}

func (e *SalesLine) setRelationEntity(name string, value core.Entity) {
	e.relations[name] = value
}

func (e *SalesLine) markRelationLoaded(name string) {
	e.loadedRelations[name] = true
	if name == "returnCreditList" || name == "return_credit_list" { e.returnCreditList.teaqlRows().IsLoaded = true }
}

func (e *SalesLine) isRelationLoaded(name string) bool {
	return e.loadedRelations[name]
}

func (e *SalesLine) MarkLoadedOnly(fields ...string) *SalesLine {
	e.restrictLoadState = true
	e.loadState = make(map[string]bool, len(fields))
	for _, field := range fields { e.loadState[field] = true }
	return e
}

func (e *SalesLine) IsLoaded(field string) bool {
	if e.isNew && !e.restrictLoadState { return true }
	return e.loadState[field]
}

func (e *SalesLine) EntityName() string {
	return "Sales Line"
}

func (e *SalesLine) EntityDescriptor() *core.EntityDescriptor {
	return nil // Handled by runtime context in Go
}

func (e *SalesLine) Base() *core.BaseEntityData {
	return e.base
}

func (e *SalesLine) IdValue() core.Value {
	return core.ValU64(e.base.Id)
}



// FromRecord replaces this entity's loaded snapshot and its obsolete pending
// intent only after validation. Other entities in the ledger are unaffected.
func (e *SalesLine) FromRecord(record core.Record) error {
	return e.teaqlFromRecord(record, true)
}

func (e *SalesLine) teaqlFromRecord(record core.Record, captureLoaded bool) error {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	base, err := core.BaseEntityDataFromRecord(record)
	if err != nil {
		return err
	}
	if value, present := base.Dynamic[teaqlQuantityStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Sales Line", teaqlQuantityModelKey, value); err != nil { return err }
	}

	if value, present := base.Dynamic[teaqlUnitPriceMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Sales Line", teaqlUnitPriceMinorModelKey, value); err != nil { return err }
	}

	if value, present := base.Dynamic[teaqlDiscountMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Sales Line", teaqlDiscountMinorModelKey, value); err != nil { return err }
	}

	if value, present := base.Dynamic[teaqlLineAmountMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Sales Line", teaqlLineAmountMinorModelKey, value); err != nil { return err }
	}

	if value, present := base.Dynamic[teaqlUnitCostMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Sales Line", teaqlUnitCostMinorModelKey, value); err != nil { return err }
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

func (e *SalesLine) teaqlScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewLoadedScalarSnapshot(record, teaqlIdStorageKey, teaqlSalesOrderStorageKey, teaqlStockItemStorageKey, teaqlQuantityStorageKey, teaqlUnitPriceMinorStorageKey, teaqlDiscountMinorStorageKey, teaqlLineAmountMinorStorageKey, teaqlUnitCostMinorStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *SalesLine) teaqlLoadedScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewOwnedLoadedScalarSnapshot(e.EntityKey(), e.base.Version, record, teaqlIdStorageKey, teaqlSalesOrderStorageKey, teaqlStockItemStorageKey, teaqlQuantityStorageKey, teaqlUnitPriceMinorStorageKey, teaqlDiscountMinorStorageKey, teaqlLineAmountMinorStorageKey, teaqlUnitCostMinorStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *SalesLine) teaqlAcceptPersisted(context *runtime.UserContext, record core.Record) error {
	if err := e.teaqlFromRecord(record, false); err != nil { return err }
	committed := e.teaqlLoadedScalarSnapshot(record)
	context.AcceptGraphReadback(func() { e.loadedSnapshot = committed; e.creationState.Hydrated() })
	return nil
}

// Capture only the explicitly composed owned graph; no shared Context state.
func (e *SalesLine) TeaqlPrivacyEntries() []data_service.MutationPrivacyEntry {
	entries := []data_service.MutationPrivacyEntry{
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.loadedSnapshot.Values()),
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.teaqlScalarSnapshot(e.IntoRecord()).Values()),
	}
	for _, child := range e.returnCreditList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	return entries
}

func (e *SalesLine) IntoRecord() core.Record {
	rec := e.base.ToRecord()
	if e.isNew && e.base.Id == 0 {
		delete(rec, "id")
	}
	return rec
}

func (e *SalesLine) DirtyFields() []string {
	var fields []string
	for k, v := range e.dirtyFields {
		if v {
			fields = append(fields, k)
		}
	}
	return fields
}

func (e *SalesLine) IsMarkedAsDelete() bool {
	return e.markedAsDelete
}

func (e *SalesLine) MarkForDeletion() *SalesLine {
	e.markedAsDelete = true
	e.root.MarkAsDeleted(e.EntityKey())
	return e
}

func (e *SalesLine) IsNew() bool {
	return e.isNew
}

func (e *SalesLine) MarkAsNew() {
	e.isNew = true
}

func (e *SalesLine) GetComment() *string {
	return e.comment
}

func (e *SalesLine) SetComment(comment string) {
	e.comment = &comment
}

func (e *SalesLine) AuditAs(comment string) *SalesLine {
	if _, err := core.NewMutationIntent(&comment); err != nil { panic(err) }
	e.comment = &comment
	return e
}

func (e *SalesLine) Comment(comment string) *SalesLine {
	e.comment = &comment
	return e
}

func (e *SalesLine) Purpose(purpose string) *SalesLine {
	e.purpose = &purpose
	return e
}

func (e *SalesLine) OriginalValues() core.Record {
	return make(core.Record) // Basic implementation
}

func (e *SalesLine) OnLoaded(context any) {
}

func (e *SalesLine) IntoJson() any {
	return e // encoding/json dispatches MarshalJSON and preserves any error.
}

func (e *SalesLine) ToJSON(profile ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	return generatedjson.Model.Serialize(e.EntityName(), e, profile...)
}

func (e *SalesLine) MarshalJSON() ([]byte, error) { return e.ToJSON() }

// Only aliases captured from an executed query are public query properties.
// Never dump Base().Dynamic: it also contains modeled and private runtime data.
func (e *SalesLine) JSONQueryProperties() core.Record { return e.base.QueryProperties() }

// Only shallow loaded values escape. Related documents are visited lazily by
// the runtime codec under its depth, byte and cycle guards.
func (e *SalesLine) LoadedJSONFields() core.Record {
	all := e.IntoRecord()
	selected := make(core.Record)
	if e.IsLoaded(teaqlIdStorageKey) { if value, present := all[teaqlIdStorageKey]; present { selected[teaqlIdStorageKey] = value } }
	if e.IsLoaded(teaqlSalesOrderStorageKey) { if value, present := all[teaqlSalesOrderStorageKey]; present { selected[teaqlSalesOrderStorageKey] = value } }
	if e.IsLoaded(teaqlStockItemStorageKey) { if value, present := all[teaqlStockItemStorageKey]; present { selected[teaqlStockItemStorageKey] = value } }
	if e.IsLoaded(teaqlQuantityStorageKey) { if value, present := all[teaqlQuantityStorageKey]; present { selected[teaqlQuantityStorageKey] = value } }
	if e.IsLoaded(teaqlUnitPriceMinorStorageKey) { if value, present := all[teaqlUnitPriceMinorStorageKey]; present { selected[teaqlUnitPriceMinorStorageKey] = value } }
	if e.IsLoaded(teaqlDiscountMinorStorageKey) { if value, present := all[teaqlDiscountMinorStorageKey]; present { selected[teaqlDiscountMinorStorageKey] = value } }
	if e.IsLoaded(teaqlLineAmountMinorStorageKey) { if value, present := all[teaqlLineAmountMinorStorageKey]; present { selected[teaqlLineAmountMinorStorageKey] = value } }
	if e.IsLoaded(teaqlUnitCostMinorStorageKey) { if value, present := all[teaqlUnitCostMinorStorageKey]; present { selected[teaqlUnitCostMinorStorageKey] = value } }
	if e.IsLoaded(teaqlCreateTimeStorageKey) { if value, present := all[teaqlCreateTimeStorageKey]; present { selected[teaqlCreateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlUpdateTimeStorageKey) { if value, present := all[teaqlUpdateTimeStorageKey]; present { selected[teaqlUpdateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlVersionStorageKey) { if value, present := all[teaqlVersionStorageKey]; present { selected[teaqlVersionStorageKey] = value } }
	if e.isRelationLoaded("salesOrderEntity") { if target, present := e.relations["salesOrderEntity"]; present && target != nil { selected["salesOrderEntity"] = core.Value{V: target} } }
	if e.isRelationLoaded("stockItemEntity") { if target, present := e.relations["stockItemEntity"]; present && target != nil { selected["stockItemEntity"] = core.Value{V: target} } }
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
func TeaqlSalesLineFromJSONRecord(record core.Record, factory func(string, core.Record) (core.Entity, error)) (*SalesLine, error) {
	entity := newLoadedSalesLine()
	if err := entity.FromRecord(record); err != nil { return nil, err }
	if value, selected := record["salesOrderEntity"]; selected {
		entity.markRelationLoaded("salesOrderEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Sales Order", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("salesOrderEntity", target)
		}
	}
	if value, selected := record["stockItemEntity"]; selected {
		entity.markRelationLoaded("stockItemEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Stock Item", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("stockItemEntity", target)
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

func (e *SalesLine) Save(context *runtime.UserContext) (*SalesLine, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, context.RecordTransactionSaveFailure(&core.EntityCreationError{Entity: "Sales Line"}) }
	intent, _ := core.NewMutationIntent(e.comment)
	var saved *SalesLine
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
func (e *SalesLine) TeaqlPreflightGraph(context *runtime.UserContext, intent core.MutationIntent) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Sales Line"} }
	if err := intent.Validate(); err != nil { return err }
	if err := e.TeaqlPrepareMutationViews(context); err != nil { return err }
	if err := e.TeaqlNormalizeMutationGraph(context); err != nil { return err }
	if err := context.ValidateGraphMutationVersions(e.root); err != nil { return err }
	if err := e.TeaqlAdmitMutationGraph(context); err != nil { return err }
	return e.TeaqlPreflightWithinGraph(context, intent, nil)
}

// Preserve instance-local intent before automatic ledger attachment can merge
// aliases. Known-baseline equal assignments are not writable intent.
func (e *SalesLine) TeaqlPrepareMutationViews(context *runtime.UserContext) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Sales Line"} }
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
func (e *SalesLine) TeaqlNormalizeMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	for index, child := range e.returnCreditList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("sales_line_id", parentID)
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
func (e *SalesLine) TeaqlAdmitMutationGraph(context *runtime.UserContext) error {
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

func (e *SalesLine) TeaqlPreflightWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parent *core.EntityKey) error {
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
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlIdModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlSalesOrderStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlSalesOrderModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlStockItemStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlStockItemModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlQuantityStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlQuantityModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlUnitPriceMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlUnitPriceMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlDiscountMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlDiscountMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlLineAmountMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlLineAmountMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlUnitCostMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlUnitCostMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCreateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlCreateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlUpdateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlUpdateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlVersionStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesLine", CanonicalLocation: runtime.Location().Property(teaqlVersionModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
		}
		checkedValues := e.IntoRecord()
		valuesBeforeCheck := e.IntoRecord()
		context.CaptureContextFixUndo(e.EntityName(), func() *core.BaseEntityData { return e.base }, e.root, e.EntityKey())
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Sales Line", Operation: operation, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
		child.Base().PutDynamic("sales_line_id", parentID)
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

type teaqlSalesLineSaveSnapshot struct {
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

func (e *SalesLine) teaqlSaveSnapshot() teaqlSalesLineSaveSnapshot {
	dirty := make(map[string]bool, len(e.dirtyFields))
	for field, value := range e.dirtyFields { dirty[field] = value }
	loaded := make(map[string]bool, len(e.loadState))
	for field, value := range e.loadState { loaded[field] = value }
	return teaqlSalesLineSaveSnapshot{
		loadedSnapshot: e.loadedSnapshot,
		creationState: e.creationState,
		queryProperties: e.base.QueryProperties(),
		record: e.IntoRecord(), dirtyFields: dirty, isNew: e.isNew,
		markedAsDelete: e.markedAsDelete, loadState: loaded,
		restrictLoadState: e.restrictLoadState, ledgerID: e.ledgerID,
	}
}

func (e *SalesLine) teaqlRegisterGraphOutcome(context *runtime.UserContext, snapshot teaqlSalesLineSaveSnapshot) {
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
			if _, changed := later[teaqlSalesOrderModelKey]; changed {
				if value, loaded := current[teaqlSalesOrderStorageKey]; loaded {
					snapshot.record[teaqlSalesOrderStorageKey] = value
					snapshot.loadState[teaqlSalesOrderStorageKey] = true
					snapshot.dirtyFields[teaqlSalesOrderStorageKey] = true
				}
			}
			if _, changed := later[teaqlStockItemModelKey]; changed {
				if value, loaded := current[teaqlStockItemStorageKey]; loaded {
					snapshot.record[teaqlStockItemStorageKey] = value
					snapshot.loadState[teaqlStockItemStorageKey] = true
					snapshot.dirtyFields[teaqlStockItemStorageKey] = true
				}
			}
			if _, changed := later[teaqlQuantityModelKey]; changed {
				if value, loaded := current[teaqlQuantityStorageKey]; loaded {
					snapshot.record[teaqlQuantityStorageKey] = value
					snapshot.loadState[teaqlQuantityStorageKey] = true
					snapshot.dirtyFields[teaqlQuantityStorageKey] = true
				}
			}
			if _, changed := later[teaqlUnitPriceMinorModelKey]; changed {
				if value, loaded := current[teaqlUnitPriceMinorStorageKey]; loaded {
					snapshot.record[teaqlUnitPriceMinorStorageKey] = value
					snapshot.loadState[teaqlUnitPriceMinorStorageKey] = true
					snapshot.dirtyFields[teaqlUnitPriceMinorStorageKey] = true
				}
			}
			if _, changed := later[teaqlDiscountMinorModelKey]; changed {
				if value, loaded := current[teaqlDiscountMinorStorageKey]; loaded {
					snapshot.record[teaqlDiscountMinorStorageKey] = value
					snapshot.loadState[teaqlDiscountMinorStorageKey] = true
					snapshot.dirtyFields[teaqlDiscountMinorStorageKey] = true
				}
			}
			if _, changed := later[teaqlLineAmountMinorModelKey]; changed {
				if value, loaded := current[teaqlLineAmountMinorStorageKey]; loaded {
					snapshot.record[teaqlLineAmountMinorStorageKey] = value
					snapshot.loadState[teaqlLineAmountMinorStorageKey] = true
					snapshot.dirtyFields[teaqlLineAmountMinorStorageKey] = true
				}
			}
			if _, changed := later[teaqlUnitCostMinorModelKey]; changed {
				if value, loaded := current[teaqlUnitCostMinorStorageKey]; loaded {
					snapshot.record[teaqlUnitCostMinorStorageKey] = value
					snapshot.loadState[teaqlUnitCostMinorStorageKey] = true
					snapshot.dirtyFields[teaqlUnitCostMinorStorageKey] = true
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
func (e *SalesLine) TeaqlSaveWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parentScope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, visited ...map[any]struct{}) (*SalesLine, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, &core.EntityCreationError{Entity: "Sales Line"} }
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Sales Line", Operation: core.MutationInsert, Values: checkedValues}, e.root, e.EntityKey())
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
		cmd := core.NewInsertCommand("Sales Line")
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
		cmd := core.NewDeleteCommand("Sales Line", core.ValU64(e.base.Id)).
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Sales Line", Operation: core.MutationUpdate, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
		cmd := core.NewUpdateCommand("Sales Line", core.ValU64(e.base.Id))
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

func (e *SalesLine) saveCascade(context *runtime.UserContext, intent core.MutationIntent, scope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, seen map[any]struct{}) error {
	for index, child := range e.returnCreditList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("sales_line_id", core.ValU64(e.base.Id))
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

func (e *SalesLine) Id() uint64 {
	return e.base.Id
}

func (e *SalesLine) UpdateId(value uint64) *SalesLine {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	e.base.Id = value
	e.root.Rekey(oldKey, e.EntityKey())
	e.loadState[teaqlIdStorageKey] = true
	return e
}

func (e *SalesLine) Quantity() int64 {
	val, _ := e.base.GetDynamic(teaqlQuantityStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *SalesLine) UpdateQuantity(value int64) *SalesLine {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlQuantityStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlQuantityStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlQuantityModelKey, core.ValI64(value))
	e.loadState[teaqlQuantityStorageKey] = true
	return e
}

func (e *SalesLine) UnitPriceMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlUnitPriceMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *SalesLine) UpdateUnitPriceMinor(value int64) *SalesLine {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlUnitPriceMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlUnitPriceMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlUnitPriceMinorModelKey, core.ValI64(value))
	e.loadState[teaqlUnitPriceMinorStorageKey] = true
	return e
}

func (e *SalesLine) DiscountMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlDiscountMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *SalesLine) UpdateDiscountMinor(value int64) *SalesLine {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlDiscountMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlDiscountMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlDiscountMinorModelKey, core.ValI64(value))
	e.loadState[teaqlDiscountMinorStorageKey] = true
	return e
}

func (e *SalesLine) LineAmountMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlLineAmountMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *SalesLine) UpdateLineAmountMinor(value int64) *SalesLine {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlLineAmountMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlLineAmountMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlLineAmountMinorModelKey, core.ValI64(value))
	e.loadState[teaqlLineAmountMinorStorageKey] = true
	return e
}

func (e *SalesLine) UnitCostMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlUnitCostMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *SalesLine) UpdateUnitCostMinor(value int64) *SalesLine {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlUnitCostMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlUnitCostMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlUnitCostMinorModelKey, core.ValI64(value))
	e.loadState[teaqlUnitCostMinorStorageKey] = true
	return e
}

func (e *SalesLine) CreateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlCreateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *SalesLine) UpdateCreateTime(value time.Time) *SalesLine {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlCreateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCreateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlCreateTimeStorageKey] = true
	return e
}

func (e *SalesLine) UpdateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlUpdateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *SalesLine) UpdateUpdateTime(value time.Time) *SalesLine {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlUpdateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlUpdateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlUpdateTimeStorageKey] = true
	return e
}

func (e *SalesLine) Version() int64 {
	return e.base.Version
}

func (e *SalesLine) UpdateVersion(value int64) *SalesLine {
	e.teaqlEnsureState()
	e.base.Version = value
	e.loadState[teaqlVersionStorageKey] = true
	return e
}
func (e *SalesLine) SalesOrderId() uint64 {
	val, _ := e.base.GetDynamic(teaqlSalesOrderStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *SalesLine) UpdateSalesOrderId(value uint64) *SalesLine {
	previous, present := e.base.GetDynamic(teaqlSalesOrderStorageKey)
	e.base.PutDynamic(teaqlSalesOrderStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlSalesOrderStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlSalesOrderStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "salesOrderEntity")
		delete(e.loadedRelations, "salesOrderEntity")
	}
	e.root.Set(e.EntityKey(), teaqlSalesOrderModelKey, core.ValU64(value))
	e.loadState[teaqlSalesOrderStorageKey] = true
	return e
}
// DEBUG: constantObjectField is false


func (e *SalesLine) StockItemId() uint64 {
	val, _ := e.base.GetDynamic(teaqlStockItemStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *SalesLine) UpdateStockItemId(value uint64) *SalesLine {
	previous, present := e.base.GetDynamic(teaqlStockItemStorageKey)
	e.base.PutDynamic(teaqlStockItemStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlStockItemStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlStockItemStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "stockItemEntity")
		delete(e.loadedRelations, "stockItemEntity")
	}
	e.root.Set(e.EntityKey(), teaqlStockItemModelKey, core.ValU64(value))
	e.loadState[teaqlStockItemStorageKey] = true
	return e
}
// DEBUG: constantObjectField is false

func (e *SalesLine) ReturnCreditList() *ReturnCreditList {
	return e.returnCreditList
}
