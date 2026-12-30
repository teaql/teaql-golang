package sales_order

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
	"retail-insight-service-core-workspace/lib/sales_line"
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
    teaqlRetailStoreStorageKey = "retail_store_id"
    teaqlRetailStoreModelKey = "retail_store"
    teaqlMemberAccountStorageKey = "member_account_id"
    teaqlMemberAccountModelKey = "member_account"
    teaqlSalesChannelStorageKey = "sales_channel_id"
    teaqlSalesChannelModelKey = "sales_channel"
    teaqlOrderStatusStorageKey = "order_status_id"
    teaqlOrderStatusModelKey = "order_status"
    teaqlOrderNumberStorageKey = "order_number"
    teaqlOrderNumberModelKey = "order_number"
    teaqlBusinessDateStorageKey = "business_date"
    teaqlBusinessDateModelKey = "business_date"
    teaqlCurrencyCodeStorageKey = "currency_code"
    teaqlCurrencyCodeModelKey = "currency_code"
    teaqlTotalMinorStorageKey = "total_minor"
    teaqlTotalMinorModelKey = "total_minor"
    teaqlCostMinorStorageKey = "cost_minor"
    teaqlCostMinorModelKey = "cost_minor"
    teaqlCreateTimeStorageKey = "create_time"
    teaqlCreateTimeModelKey = "create_time"
    teaqlUpdateTimeStorageKey = "update_time"
    teaqlUpdateTimeModelKey = "update_time"
    teaqlVersionStorageKey = "version"
    teaqlVersionModelKey = "version"
)


type SalesOrder struct {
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
	salesLineList *SalesLineList
}

type SalesLineList struct {
	items *core.SmartList[*sales_line.SalesLine]
}

func newSalesLineList() *SalesLineList {
	return &SalesLineList{items: core.NewSmartList([]*sales_line.SalesLine{})}
}

func (l *SalesLineList) teaqlRows() *core.SmartList[*sales_line.SalesLine] {
	if l.items == nil { l.items = core.NewSmartList([]*sales_line.SalesLine{}) }
	return l.items
}

func (l *SalesLineList) Add(entity *sales_line.SalesLine) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *SalesLineList) Set(index int, entity *sales_line.SalesLine) {
	l.teaqlRows().Set(index, entity)
}

func (l *SalesLineList) Items() []*sales_line.SalesLine {
	return l.teaqlRows().IntoVec()
}

func (l *SalesLineList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *SalesLineList) SmartList() *core.SmartList[*sales_line.SalesLine] {
	return core.MapSmartList(l.teaqlRows(), func(entity *sales_line.SalesLine) *sales_line.SalesLine { return entity })
}
// RetailStoreFacet reads metadata of the selected relation; it never queries the database.
func (e *SalesOrder) RetailStoreFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("retailStoreEntity", name)
}

// MemberAccountFacet reads metadata of the selected relation; it never queries the database.
func (e *SalesOrder) MemberAccountFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("memberAccountEntity", name)
}

// SalesChannelFacet reads metadata of the selected relation; it never queries the database.
func (e *SalesOrder) SalesChannelFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("salesChannelEntity", name)
}

// OrderStatusFacet reads metadata of the selected relation; it never queries the database.
func (e *SalesOrder) OrderStatusFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("orderStatusEntity", name)
}
// SalesLineListFacet reads this parent's collection facet, not a global count.
func (e *SalesOrder) SalesLineListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("salesLineList", name)
}

// newUninitialized allocates only local carriers; it does not grant insert intent.
func newUninitializedSalesOrder() *SalesOrder {
	entity := &SalesOrder{
		base:        core.NewBaseEntityData(),
		dirtyFields: make(map[string]bool),
		loadState:   make(map[string]bool),
		root:        core.NewEntityRoot(),
		ledgerID:    core.ValU64(0),
		relations:   make(map[string]core.Entity),
		loadedRelations: make(map[string]bool),
		salesLineList: newSalesLineList(),
	}
	return entity
}

// New reserves through Context before constructing mutation state or defaults.
func NewSalesOrder(context *runtime.UserContext) (*SalesOrder, error) {
	if context == nil { return nil, &core.EntityCreationError{Entity: "Sales Order"} }
	id, err := context.GenerateInternalId("Sales Order")
	if err != nil { return nil, err }
	entity := newUninitializedSalesOrder()
	entity.UpdateId(id)
	if err := entity.creationState.Reserve(entity.EntityName(), id); err != nil { return nil, err }
	entity.isNew = true
	entity.root.MarkAsNew(entity.EntityKey())
	initialized := context.InitializeEntity("SalesOrder", entity)
	typed, ok := initialized.(*SalesOrder)
	if !ok || typed == nil { return nil, fmt.Errorf("entity initializer changed SalesOrder to an incompatible type") }
	typed.teaqlEnsureState()
	if err := typed.creationState.Reserve(typed.EntityName(), id); err != nil { return nil, err }
	typed.UpdateId(id)
	if err := typed.base.RecordAllocatedID(id); err != nil { return nil, err }
	typed.isNew = true
	typed.root.MarkAsNew(typed.EntityKey())
	return typed, nil
}

// A hydrated read view is independent and never starts an insert ledger.
func newLoadedSalesOrder() *SalesOrder {
	entity := newUninitializedSalesOrder()
	entity.creationState.Hydrated()
	entity.salesLineList.teaqlRows().IsLoaded = false
	return entity
}

func (e *SalesOrder) teaqlEnsureState() {
	if e.base == nil { e.base = core.NewBaseEntityData() }
	if e.root == nil { e.root = core.NewEntityRoot() }
	if e.dirtyFields == nil { e.dirtyFields = make(map[string]bool) }
	if e.loadState == nil { e.loadState = make(map[string]bool) }
	if e.relations == nil { e.relations = make(map[string]core.Entity) }
	if e.loadedRelations == nil { e.loadedRelations = make(map[string]bool) }
}

func (e *SalesOrder) EntityKey() core.EntityKey {
	e.teaqlEnsureState()
	if e.base.Id != 0 { return core.NewEntityKey(e.EntityName(), core.ValU64(e.base.Id)) }
	return core.NewEntityKey(e.EntityName(), e.ledgerID)
}

func (e *SalesOrder) EntityRoot() *core.EntityRoot { return e.root }

func (e *SalesOrder) AttachEntityRoot(root *core.EntityRoot) {
	if root == nil || root == e.root { return }
	root.MergeFrom(e.root)
	if root.CompositionError() != nil { return }
	e.root = root
		for _, child := range e.salesLineList.Items() { child.AttachEntityRoot(root) }
}

func (e *SalesOrder) RelationEntity(name string) (core.Entity, bool) {
	value, ok := e.relations[name]
	return value, ok
}

func (e *SalesOrder) setRelationEntity(name string, value core.Entity) {
	e.relations[name] = value
}

func (e *SalesOrder) markRelationLoaded(name string) {
	e.loadedRelations[name] = true
	if name == "salesLineList" || name == "sales_line_list" { e.salesLineList.teaqlRows().IsLoaded = true }
}

func (e *SalesOrder) isRelationLoaded(name string) bool {
	return e.loadedRelations[name]
}

func (e *SalesOrder) MarkLoadedOnly(fields ...string) *SalesOrder {
	e.restrictLoadState = true
	e.loadState = make(map[string]bool, len(fields))
	for _, field := range fields { e.loadState[field] = true }
	return e
}

func (e *SalesOrder) IsLoaded(field string) bool {
	if e.isNew && !e.restrictLoadState { return true }
	return e.loadState[field]
}

func (e *SalesOrder) EntityName() string {
	return "Sales Order"
}

func (e *SalesOrder) EntityDescriptor() *core.EntityDescriptor {
	return nil // Handled by runtime context in Go
}

func (e *SalesOrder) Base() *core.BaseEntityData {
	return e.base
}

func (e *SalesOrder) IdValue() core.Value {
	return core.ValU64(e.base.Id)
}



// FromRecord replaces this entity's loaded snapshot and its obsolete pending
// intent only after validation. Other entities in the ledger are unaffected.
func (e *SalesOrder) FromRecord(record core.Record) error {
	return e.teaqlFromRecord(record, true)
}

func (e *SalesOrder) teaqlFromRecord(record core.Record, captureLoaded bool) error {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	base, err := core.BaseEntityDataFromRecord(record)
	if err != nil {
		return err
	}
	if value, present := base.Dynamic[teaqlTotalMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Sales Order", teaqlTotalMinorModelKey, value); err != nil { return err }
	}

	if value, present := base.Dynamic[teaqlCostMinorStorageKey]; present && !value.IsNull() {
		if err := core.ValidateInteger32("Sales Order", teaqlCostMinorModelKey, value); err != nil { return err }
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

func (e *SalesOrder) teaqlScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewLoadedScalarSnapshot(record, teaqlIdStorageKey, teaqlRetailStoreStorageKey, teaqlMemberAccountStorageKey, teaqlSalesChannelStorageKey, teaqlOrderStatusStorageKey, teaqlOrderNumberStorageKey, teaqlBusinessDateStorageKey, teaqlCurrencyCodeStorageKey, teaqlTotalMinorStorageKey, teaqlCostMinorStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *SalesOrder) teaqlLoadedScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewOwnedLoadedScalarSnapshot(e.EntityKey(), e.base.Version, record, teaqlIdStorageKey, teaqlRetailStoreStorageKey, teaqlMemberAccountStorageKey, teaqlSalesChannelStorageKey, teaqlOrderStatusStorageKey, teaqlOrderNumberStorageKey, teaqlBusinessDateStorageKey, teaqlCurrencyCodeStorageKey, teaqlTotalMinorStorageKey, teaqlCostMinorStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *SalesOrder) teaqlAcceptPersisted(context *runtime.UserContext, record core.Record) error {
	if err := e.teaqlFromRecord(record, false); err != nil { return err }
	committed := e.teaqlLoadedScalarSnapshot(record)
	context.AcceptGraphReadback(func() { e.loadedSnapshot = committed; e.creationState.Hydrated() })
	return nil
}

// Capture only the explicitly composed owned graph; no shared Context state.
func (e *SalesOrder) TeaqlPrivacyEntries() []data_service.MutationPrivacyEntry {
	entries := []data_service.MutationPrivacyEntry{
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.loadedSnapshot.Values()),
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.teaqlScalarSnapshot(e.IntoRecord()).Values()),
	}
	for _, child := range e.salesLineList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	return entries
}

func (e *SalesOrder) IntoRecord() core.Record {
	rec := e.base.ToRecord()
	if e.isNew && e.base.Id == 0 {
		delete(rec, "id")
	}
	return rec
}

func (e *SalesOrder) DirtyFields() []string {
	var fields []string
	for k, v := range e.dirtyFields {
		if v {
			fields = append(fields, k)
		}
	}
	return fields
}

func (e *SalesOrder) IsMarkedAsDelete() bool {
	return e.markedAsDelete
}

func (e *SalesOrder) MarkForDeletion() *SalesOrder {
	e.markedAsDelete = true
	e.root.MarkAsDeleted(e.EntityKey())
	return e
}

func (e *SalesOrder) IsNew() bool {
	return e.isNew
}

func (e *SalesOrder) MarkAsNew() {
	e.isNew = true
}

func (e *SalesOrder) GetComment() *string {
	return e.comment
}

func (e *SalesOrder) SetComment(comment string) {
	e.comment = &comment
}

func (e *SalesOrder) AuditAs(comment string) *SalesOrder {
	if _, err := core.NewMutationIntent(&comment); err != nil { panic(err) }
	e.comment = &comment
	return e
}

func (e *SalesOrder) Comment(comment string) *SalesOrder {
	e.comment = &comment
	return e
}

func (e *SalesOrder) Purpose(purpose string) *SalesOrder {
	e.purpose = &purpose
	return e
}

func (e *SalesOrder) OriginalValues() core.Record {
	return make(core.Record) // Basic implementation
}

func (e *SalesOrder) OnLoaded(context any) {
}

func (e *SalesOrder) IntoJson() any {
	return e // encoding/json dispatches MarshalJSON and preserves any error.
}

func (e *SalesOrder) ToJSON(profile ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	return generatedjson.Model.Serialize(e.EntityName(), e, profile...)
}

func (e *SalesOrder) MarshalJSON() ([]byte, error) { return e.ToJSON() }

// Only aliases captured from an executed query are public query properties.
// Never dump Base().Dynamic: it also contains modeled and private runtime data.
func (e *SalesOrder) JSONQueryProperties() core.Record { return e.base.QueryProperties() }

// Only shallow loaded values escape. Related documents are visited lazily by
// the runtime codec under its depth, byte and cycle guards.
func (e *SalesOrder) LoadedJSONFields() core.Record {
	all := e.IntoRecord()
	selected := make(core.Record)
	if e.IsLoaded(teaqlIdStorageKey) { if value, present := all[teaqlIdStorageKey]; present { selected[teaqlIdStorageKey] = value } }
	if e.IsLoaded(teaqlRetailStoreStorageKey) { if value, present := all[teaqlRetailStoreStorageKey]; present { selected[teaqlRetailStoreStorageKey] = value } }
	if e.IsLoaded(teaqlMemberAccountStorageKey) { if value, present := all[teaqlMemberAccountStorageKey]; present { selected[teaqlMemberAccountStorageKey] = value } }
	if e.IsLoaded(teaqlSalesChannelStorageKey) { if value, present := all[teaqlSalesChannelStorageKey]; present { selected[teaqlSalesChannelStorageKey] = value } }
	if e.IsLoaded(teaqlOrderStatusStorageKey) { if value, present := all[teaqlOrderStatusStorageKey]; present { selected[teaqlOrderStatusStorageKey] = value } }
	if e.IsLoaded(teaqlOrderNumberStorageKey) { if value, present := all[teaqlOrderNumberStorageKey]; present { selected[teaqlOrderNumberStorageKey] = value } }
	if e.IsLoaded(teaqlBusinessDateStorageKey) { if value, present := all[teaqlBusinessDateStorageKey]; present { selected[teaqlBusinessDateStorageKey] = value } }
	if e.IsLoaded(teaqlCurrencyCodeStorageKey) { if value, present := all[teaqlCurrencyCodeStorageKey]; present { selected[teaqlCurrencyCodeStorageKey] = value } }
	if e.IsLoaded(teaqlTotalMinorStorageKey) { if value, present := all[teaqlTotalMinorStorageKey]; present { selected[teaqlTotalMinorStorageKey] = value } }
	if e.IsLoaded(teaqlCostMinorStorageKey) { if value, present := all[teaqlCostMinorStorageKey]; present { selected[teaqlCostMinorStorageKey] = value } }
	if e.IsLoaded(teaqlCreateTimeStorageKey) { if value, present := all[teaqlCreateTimeStorageKey]; present { selected[teaqlCreateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlUpdateTimeStorageKey) { if value, present := all[teaqlUpdateTimeStorageKey]; present { selected[teaqlUpdateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlVersionStorageKey) { if value, present := all[teaqlVersionStorageKey]; present { selected[teaqlVersionStorageKey] = value } }
	if e.isRelationLoaded("retailStoreEntity") { if target, present := e.relations["retailStoreEntity"]; present && target != nil { selected["retailStoreEntity"] = core.Value{V: target} } }
	if e.isRelationLoaded("memberAccountEntity") { if target, present := e.relations["memberAccountEntity"]; present && target != nil { selected["memberAccountEntity"] = core.Value{V: target} } }
	if e.isRelationLoaded("salesChannelEntity") { if target, present := e.relations["salesChannelEntity"]; present && target != nil { selected["salesChannelEntity"] = core.Value{V: target} } }
	if e.isRelationLoaded("orderStatusEntity") { if target, present := e.relations["orderStatusEntity"]; present && target != nil { selected["orderStatusEntity"] = core.Value{V: target} } }
	includeSalesLineList := e.SalesLineList().IsLoaded()
	for _, child := range e.SalesLineList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeSalesLineList = true } }
	if includeSalesLineList {
		items := make([]core.Value, 0, len(e.SalesLineList().Items()))
		for _, child := range e.SalesLineList().Items() { items = append(items, core.Value{V: child}) }
		selected["salesLineList"] = core.ValList(items)
	}
	return selected
}

// Generated infrastructure used by the facade's typed factories. It never
// replaces an existing caller-owned entity or imports a parent entity package.
func TeaqlSalesOrderFromJSONRecord(record core.Record, factory func(string, core.Record) (core.Entity, error)) (*SalesOrder, error) {
	entity := newLoadedSalesOrder()
	if err := entity.FromRecord(record); err != nil { return nil, err }
	if value, selected := record["retailStoreEntity"]; selected {
		entity.markRelationLoaded("retailStoreEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Retail Store", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("retailStoreEntity", target)
		}
	}
	if value, selected := record["memberAccountEntity"]; selected {
		entity.markRelationLoaded("memberAccountEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Member Account", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("memberAccountEntity", target)
		}
	}
	if value, selected := record["salesChannelEntity"]; selected {
		entity.markRelationLoaded("salesChannelEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Sales Channel", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("salesChannelEntity", target)
		}
	}
	if value, selected := record["orderStatusEntity"]; selected {
		entity.markRelationLoaded("orderStatusEntity")
		if !value.IsNull() {
			targetRecord, ok := value.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON relation record") }
			target, err := factory("Order Status", targetRecord); if err != nil { return nil, err }
			entity.setRelationEntity("orderStatusEntity", target)
		}
	}
	if value, selected := record["salesLineList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Sales Line", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*sales_line.SalesLine); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.SalesLineList().Add(typed)
		}
	}
	return entity, nil
}

func (e *SalesOrder) Save(context *runtime.UserContext) (*SalesOrder, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, context.RecordTransactionSaveFailure(&core.EntityCreationError{Entity: "Sales Order"}) }
	intent, _ := core.NewMutationIntent(e.comment)
	var saved *SalesOrder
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
func (e *SalesOrder) TeaqlPreflightGraph(context *runtime.UserContext, intent core.MutationIntent) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Sales Order"} }
	if err := intent.Validate(); err != nil { return err }
	if err := e.TeaqlPrepareMutationViews(context); err != nil { return err }
	if err := e.TeaqlNormalizeMutationGraph(context); err != nil { return err }
	if err := context.ValidateGraphMutationVersions(e.root); err != nil { return err }
	if err := e.TeaqlAdmitMutationGraph(context); err != nil { return err }
	return e.TeaqlPreflightWithinGraph(context, intent, nil)
}

// Preserve instance-local intent before automatic ledger attachment can merge
// aliases. Known-baseline equal assignments are not writable intent.
func (e *SalesOrder) TeaqlPrepareMutationViews(context *runtime.UserContext) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Sales Order"} }
	if e.isNew { if err := e.creationState.RequireNew(e.EntityName(), e.base.Id); err != nil { return err } }
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	for index, child := range e.salesLineList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_line_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from salesLineList: %w", err)
		}
	}
	return nil
}

// Cancel known-baseline equal assignments and attach the complete pending graph
// before the first Checker, Fix, business-ID allocation or version admission.
func (e *SalesOrder) TeaqlNormalizeMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	for index, child := range e.salesLineList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("sales_order_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_line_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from salesLineList: %w", err)
		}
	}
	return nil
}

// Admit all writable object instances before any Checker/Fix can rewrite a
// carrier. Explicit compatible ledger composition into one view stays legal.
func (e *SalesOrder) TeaqlAdmitMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "sales_line_list", func() []*sales_line.SalesLine {
		if e.salesLineList == nil { return nil }
		return e.salesLineList.Items()
	}); err != nil { return err }
	for index, child := range e.salesLineList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_line_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from salesLineList: %w", err)
		}
	}
	return nil
}

func (e *SalesOrder) TeaqlPreflightWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parent *core.EntityKey) error {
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
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlIdModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlRetailStoreStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlRetailStoreModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlMemberAccountStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlMemberAccountModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlSalesChannelStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlSalesChannelModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlOrderStatusStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlOrderStatusModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlOrderNumberStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlOrderNumberModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlBusinessDateStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlBusinessDateModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCurrencyCodeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlCurrencyCodeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlTotalMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlTotalMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCostMinorStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlCostMinorModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCreateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlCreateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlUpdateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlUpdateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlVersionStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "SalesOrder", CanonicalLocation: runtime.Location().Property(teaqlVersionModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
		}
		checkedValues := e.IntoRecord()
		valuesBeforeCheck := e.IntoRecord()
		context.CaptureContextFixUndo(e.EntityName(), func() *core.BaseEntityData { return e.base }, e.root, e.EntityKey())
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Sales Order", Operation: operation, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
	for index, child := range e.salesLineList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("sales_order_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_line_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from salesLineList: %w", err)
		}
	}
	return e.TeaqlNormalizeMutationGraph(context)
}

type teaqlSalesOrderSaveSnapshot struct {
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

func (e *SalesOrder) teaqlSaveSnapshot() teaqlSalesOrderSaveSnapshot {
	dirty := make(map[string]bool, len(e.dirtyFields))
	for field, value := range e.dirtyFields { dirty[field] = value }
	loaded := make(map[string]bool, len(e.loadState))
	for field, value := range e.loadState { loaded[field] = value }
	return teaqlSalesOrderSaveSnapshot{
		loadedSnapshot: e.loadedSnapshot,
		creationState: e.creationState,
		queryProperties: e.base.QueryProperties(),
		record: e.IntoRecord(), dirtyFields: dirty, isNew: e.isNew,
		markedAsDelete: e.markedAsDelete, loadState: loaded,
		restrictLoadState: e.restrictLoadState, ledgerID: e.ledgerID,
	}
}

func (e *SalesOrder) teaqlRegisterGraphOutcome(context *runtime.UserContext, snapshot teaqlSalesOrderSaveSnapshot) {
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
			if _, changed := later[teaqlRetailStoreModelKey]; changed {
				if value, loaded := current[teaqlRetailStoreStorageKey]; loaded {
					snapshot.record[teaqlRetailStoreStorageKey] = value
					snapshot.loadState[teaqlRetailStoreStorageKey] = true
					snapshot.dirtyFields[teaqlRetailStoreStorageKey] = true
				}
			}
			if _, changed := later[teaqlMemberAccountModelKey]; changed {
				if value, loaded := current[teaqlMemberAccountStorageKey]; loaded {
					snapshot.record[teaqlMemberAccountStorageKey] = value
					snapshot.loadState[teaqlMemberAccountStorageKey] = true
					snapshot.dirtyFields[teaqlMemberAccountStorageKey] = true
				}
			}
			if _, changed := later[teaqlSalesChannelModelKey]; changed {
				if value, loaded := current[teaqlSalesChannelStorageKey]; loaded {
					snapshot.record[teaqlSalesChannelStorageKey] = value
					snapshot.loadState[teaqlSalesChannelStorageKey] = true
					snapshot.dirtyFields[teaqlSalesChannelStorageKey] = true
				}
			}
			if _, changed := later[teaqlOrderStatusModelKey]; changed {
				if value, loaded := current[teaqlOrderStatusStorageKey]; loaded {
					snapshot.record[teaqlOrderStatusStorageKey] = value
					snapshot.loadState[teaqlOrderStatusStorageKey] = true
					snapshot.dirtyFields[teaqlOrderStatusStorageKey] = true
				}
			}
			if _, changed := later[teaqlOrderNumberModelKey]; changed {
				if value, loaded := current[teaqlOrderNumberStorageKey]; loaded {
					snapshot.record[teaqlOrderNumberStorageKey] = value
					snapshot.loadState[teaqlOrderNumberStorageKey] = true
					snapshot.dirtyFields[teaqlOrderNumberStorageKey] = true
				}
			}
			if _, changed := later[teaqlBusinessDateModelKey]; changed {
				if value, loaded := current[teaqlBusinessDateStorageKey]; loaded {
					snapshot.record[teaqlBusinessDateStorageKey] = value
					snapshot.loadState[teaqlBusinessDateStorageKey] = true
					snapshot.dirtyFields[teaqlBusinessDateStorageKey] = true
				}
			}
			if _, changed := later[teaqlCurrencyCodeModelKey]; changed {
				if value, loaded := current[teaqlCurrencyCodeStorageKey]; loaded {
					snapshot.record[teaqlCurrencyCodeStorageKey] = value
					snapshot.loadState[teaqlCurrencyCodeStorageKey] = true
					snapshot.dirtyFields[teaqlCurrencyCodeStorageKey] = true
				}
			}
			if _, changed := later[teaqlTotalMinorModelKey]; changed {
				if value, loaded := current[teaqlTotalMinorStorageKey]; loaded {
					snapshot.record[teaqlTotalMinorStorageKey] = value
					snapshot.loadState[teaqlTotalMinorStorageKey] = true
					snapshot.dirtyFields[teaqlTotalMinorStorageKey] = true
				}
			}
			if _, changed := later[teaqlCostMinorModelKey]; changed {
				if value, loaded := current[teaqlCostMinorStorageKey]; loaded {
					snapshot.record[teaqlCostMinorStorageKey] = value
					snapshot.loadState[teaqlCostMinorStorageKey] = true
					snapshot.dirtyFields[teaqlCostMinorStorageKey] = true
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
func (e *SalesOrder) TeaqlSaveWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parentScope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, visited ...map[any]struct{}) (*SalesOrder, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, &core.EntityCreationError{Entity: "Sales Order"} }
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Sales Order", Operation: core.MutationInsert, Values: checkedValues}, e.root, e.EntityKey())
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
		cmd := core.NewInsertCommand("Sales Order")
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
		cmd := core.NewDeleteCommand("Sales Order", core.ValU64(e.base.Id)).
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Sales Order", Operation: core.MutationUpdate, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
		cmd := core.NewUpdateCommand("Sales Order", core.ValU64(e.base.Id))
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

func (e *SalesOrder) saveCascade(context *runtime.UserContext, intent core.MutationIntent, scope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, seen map[any]struct{}) error {
	for index, child := range e.salesLineList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("sales_order_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_line_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from salesLineList: %w", err)
		}
	}
	return nil
}

func (e *SalesOrder) Id() uint64 {
	return e.base.Id
}

func (e *SalesOrder) UpdateId(value uint64) *SalesOrder {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	e.base.Id = value
	e.root.Rekey(oldKey, e.EntityKey())
	e.loadState[teaqlIdStorageKey] = true
	return e
}

func (e *SalesOrder) OrderNumber() string {
	val, _ := e.base.GetDynamic(teaqlOrderNumberStorageKey)
	res, _ := val.TryText()
	return res}

func (e *SalesOrder) UpdateOrderNumber(value string) *SalesOrder {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlOrderNumberStorageKey, core.ValText(value))
	e.dirtyFields[teaqlOrderNumberStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlOrderNumberModelKey, core.ValText(value))
	e.loadState[teaqlOrderNumberStorageKey] = true
	return e
}

func (e *SalesOrder) BusinessDate() time.Time {
	val, _ := e.base.GetDynamic(teaqlBusinessDateStorageKey)
	res, _ := val.TryDate()
	return res}

func (e *SalesOrder) UpdateBusinessDate(value time.Time) *SalesOrder {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlBusinessDateStorageKey, core.ValDate(value))
	e.dirtyFields[teaqlBusinessDateStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlBusinessDateModelKey, core.ValDate(value))
	e.loadState[teaqlBusinessDateStorageKey] = true
	return e
}

func (e *SalesOrder) CurrencyCode() string {
	val, _ := e.base.GetDynamic(teaqlCurrencyCodeStorageKey)
	res, _ := val.TryText()
	return res}

func (e *SalesOrder) UpdateCurrencyCode(value string) *SalesOrder {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCurrencyCodeStorageKey, core.ValText(value))
	e.dirtyFields[teaqlCurrencyCodeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCurrencyCodeModelKey, core.ValText(value))
	e.loadState[teaqlCurrencyCodeStorageKey] = true
	return e
}

func (e *SalesOrder) TotalMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlTotalMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *SalesOrder) UpdateTotalMinor(value int64) *SalesOrder {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlTotalMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlTotalMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlTotalMinorModelKey, core.ValI64(value))
	e.loadState[teaqlTotalMinorStorageKey] = true
	return e
}

func (e *SalesOrder) CostMinor() int64 {
	val, _ := e.base.GetDynamic(teaqlCostMinorStorageKey)
	res, _ := val.TryI64()
	return res}

func (e *SalesOrder) UpdateCostMinor(value int64) *SalesOrder {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCostMinorStorageKey, core.ValI64(value))
	e.dirtyFields[teaqlCostMinorStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCostMinorModelKey, core.ValI64(value))
	e.loadState[teaqlCostMinorStorageKey] = true
	return e
}

func (e *SalesOrder) CreateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlCreateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *SalesOrder) UpdateCreateTime(value time.Time) *SalesOrder {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlCreateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCreateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlCreateTimeStorageKey] = true
	return e
}

func (e *SalesOrder) UpdateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlUpdateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *SalesOrder) UpdateUpdateTime(value time.Time) *SalesOrder {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlUpdateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlUpdateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlUpdateTimeStorageKey] = true
	return e
}

func (e *SalesOrder) Version() int64 {
	return e.base.Version
}

func (e *SalesOrder) UpdateVersion(value int64) *SalesOrder {
	e.teaqlEnsureState()
	e.base.Version = value
	e.loadState[teaqlVersionStorageKey] = true
	return e
}
func (e *SalesOrder) RetailStoreId() uint64 {
	val, _ := e.base.GetDynamic(teaqlRetailStoreStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *SalesOrder) UpdateRetailStoreId(value uint64) *SalesOrder {
	previous, present := e.base.GetDynamic(teaqlRetailStoreStorageKey)
	e.base.PutDynamic(teaqlRetailStoreStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlRetailStoreStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlRetailStoreStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "retailStoreEntity")
		delete(e.loadedRelations, "retailStoreEntity")
	}
	e.root.Set(e.EntityKey(), teaqlRetailStoreModelKey, core.ValU64(value))
	e.loadState[teaqlRetailStoreStorageKey] = true
	return e
}
// DEBUG: constantObjectField is false


func (e *SalesOrder) MemberAccountId() uint64 {
	val, _ := e.base.GetDynamic(teaqlMemberAccountStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *SalesOrder) UpdateMemberAccountId(value uint64) *SalesOrder {
	previous, present := e.base.GetDynamic(teaqlMemberAccountStorageKey)
	e.base.PutDynamic(teaqlMemberAccountStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlMemberAccountStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlMemberAccountStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "memberAccountEntity")
		delete(e.loadedRelations, "memberAccountEntity")
	}
	e.root.Set(e.EntityKey(), teaqlMemberAccountModelKey, core.ValU64(value))
	e.loadState[teaqlMemberAccountStorageKey] = true
	return e
}
// DEBUG: constantObjectField is false


func (e *SalesOrder) SalesChannelId() uint64 {
	val, _ := e.base.GetDynamic(teaqlSalesChannelStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *SalesOrder) UpdateSalesChannelId(value uint64) *SalesOrder {
	previous, present := e.base.GetDynamic(teaqlSalesChannelStorageKey)
	e.base.PutDynamic(teaqlSalesChannelStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlSalesChannelStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlSalesChannelStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "salesChannelEntity")
		delete(e.loadedRelations, "salesChannelEntity")
	}
	e.root.Set(e.EntityKey(), teaqlSalesChannelModelKey, core.ValU64(value))
	e.loadState[teaqlSalesChannelStorageKey] = true
	return e
}
// DEBUG: constantObjectField is true

func (e *SalesOrder) UpdateSalesChannelToOnline() *SalesOrder {
	return e.UpdateSalesChannelId(1001)
}

func (e *SalesOrder) SalesChannelIsOnline() bool {
	return e.SalesChannelId() == 1001
}

func (e *SalesOrder) UpdateSalesChannelToCounter() *SalesOrder {
	return e.UpdateSalesChannelId(1002)
}

func (e *SalesOrder) SalesChannelIsCounter() bool {
	return e.SalesChannelId() == 1002
}


func (e *SalesOrder) OrderStatusId() uint64 {
	val, _ := e.base.GetDynamic(teaqlOrderStatusStorageKey)
	res, _ := val.TryU64()
	return res
}

func (e *SalesOrder) UpdateOrderStatusId(value uint64) *SalesOrder {
	previous, present := e.base.GetDynamic(teaqlOrderStatusStorageKey)
	e.base.PutDynamic(teaqlOrderStatusStorageKey, core.ValU64(value))
	e.dirtyFields[teaqlOrderStatusStorageKey] = true
	current, _ := e.base.GetDynamic(teaqlOrderStatusStorageKey)
	if !present || !reflect.DeepEqual(previous, current) {
		delete(e.relations, "orderStatusEntity")
		delete(e.loadedRelations, "orderStatusEntity")
	}
	e.root.Set(e.EntityKey(), teaqlOrderStatusModelKey, core.ValU64(value))
	e.loadState[teaqlOrderStatusStorageKey] = true
	return e
}
// DEBUG: constantObjectField is true

func (e *SalesOrder) UpdateOrderStatusToDraft() *SalesOrder {
	return e.UpdateOrderStatusId(1001)
}

func (e *SalesOrder) OrderStatusIsDraft() bool {
	return e.OrderStatusId() == 1001
}

func (e *SalesOrder) UpdateOrderStatusToConfirmed() *SalesOrder {
	return e.UpdateOrderStatusId(1002)
}

func (e *SalesOrder) OrderStatusIsConfirmed() bool {
	return e.OrderStatusId() == 1002
}

func (e *SalesOrder) UpdateOrderStatusToPaid() *SalesOrder {
	return e.UpdateOrderStatusId(1003)
}

func (e *SalesOrder) OrderStatusIsPaid() bool {
	return e.OrderStatusId() == 1003
}

func (e *SalesOrder) UpdateOrderStatusToCancelled() *SalesOrder {
	return e.UpdateOrderStatusId(1004)
}

func (e *SalesOrder) OrderStatusIsCancelled() bool {
	return e.OrderStatusId() == 1004
}

func (e *SalesOrder) SalesLineList() *SalesLineList {
	return e.salesLineList
}
