package retail_group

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
	"retail-insight-service-core-workspace/lib/sales_region"
	"retail-insight-service-core-workspace/lib/member_account"
	"retail-insight-service-core-workspace/lib/product_category"
	"retail-insight-service-core-workspace/lib/sales_channel"
	"retail-insight-service-core-workspace/lib/order_status"
	"retail-insight-service-core-workspace/lib/refund_status"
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
    teaqlNameStorageKey = "name"
    teaqlNameModelKey = "name"
    teaqlCreateTimeStorageKey = "create_time"
    teaqlCreateTimeModelKey = "create_time"
    teaqlUpdateTimeStorageKey = "update_time"
    teaqlUpdateTimeModelKey = "update_time"
    teaqlVersionStorageKey = "version"
    teaqlVersionModelKey = "version"
)


type RetailGroup struct {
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
	salesRegionList *SalesRegionList
	memberAccountList *MemberAccountList
	productCategoryList *ProductCategoryList
	salesChannelList *SalesChannelList
	orderStatusList *OrderStatusList
	refundStatusList *RefundStatusList
}

type SalesRegionList struct {
	items *core.SmartList[*sales_region.SalesRegion]
}

func newSalesRegionList() *SalesRegionList {
	return &SalesRegionList{items: core.NewSmartList([]*sales_region.SalesRegion{})}
}

func (l *SalesRegionList) teaqlRows() *core.SmartList[*sales_region.SalesRegion] {
	if l.items == nil { l.items = core.NewSmartList([]*sales_region.SalesRegion{}) }
	return l.items
}

func (l *SalesRegionList) Add(entity *sales_region.SalesRegion) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *SalesRegionList) Set(index int, entity *sales_region.SalesRegion) {
	l.teaqlRows().Set(index, entity)
}

func (l *SalesRegionList) Items() []*sales_region.SalesRegion {
	return l.teaqlRows().IntoVec()
}

func (l *SalesRegionList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *SalesRegionList) SmartList() *core.SmartList[*sales_region.SalesRegion] {
	return core.MapSmartList(l.teaqlRows(), func(entity *sales_region.SalesRegion) *sales_region.SalesRegion { return entity })
}

type MemberAccountList struct {
	items *core.SmartList[*member_account.MemberAccount]
}

func newMemberAccountList() *MemberAccountList {
	return &MemberAccountList{items: core.NewSmartList([]*member_account.MemberAccount{})}
}

func (l *MemberAccountList) teaqlRows() *core.SmartList[*member_account.MemberAccount] {
	if l.items == nil { l.items = core.NewSmartList([]*member_account.MemberAccount{}) }
	return l.items
}

func (l *MemberAccountList) Add(entity *member_account.MemberAccount) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *MemberAccountList) Set(index int, entity *member_account.MemberAccount) {
	l.teaqlRows().Set(index, entity)
}

func (l *MemberAccountList) Items() []*member_account.MemberAccount {
	return l.teaqlRows().IntoVec()
}

func (l *MemberAccountList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *MemberAccountList) SmartList() *core.SmartList[*member_account.MemberAccount] {
	return core.MapSmartList(l.teaqlRows(), func(entity *member_account.MemberAccount) *member_account.MemberAccount { return entity })
}

type ProductCategoryList struct {
	items *core.SmartList[*product_category.ProductCategory]
}

func newProductCategoryList() *ProductCategoryList {
	return &ProductCategoryList{items: core.NewSmartList([]*product_category.ProductCategory{})}
}

func (l *ProductCategoryList) teaqlRows() *core.SmartList[*product_category.ProductCategory] {
	if l.items == nil { l.items = core.NewSmartList([]*product_category.ProductCategory{}) }
	return l.items
}

func (l *ProductCategoryList) Add(entity *product_category.ProductCategory) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *ProductCategoryList) Set(index int, entity *product_category.ProductCategory) {
	l.teaqlRows().Set(index, entity)
}

func (l *ProductCategoryList) Items() []*product_category.ProductCategory {
	return l.teaqlRows().IntoVec()
}

func (l *ProductCategoryList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *ProductCategoryList) SmartList() *core.SmartList[*product_category.ProductCategory] {
	return core.MapSmartList(l.teaqlRows(), func(entity *product_category.ProductCategory) *product_category.ProductCategory { return entity })
}

type SalesChannelList struct {
	items *core.SmartList[*sales_channel.SalesChannel]
}

func newSalesChannelList() *SalesChannelList {
	return &SalesChannelList{items: core.NewSmartList([]*sales_channel.SalesChannel{})}
}

func (l *SalesChannelList) teaqlRows() *core.SmartList[*sales_channel.SalesChannel] {
	if l.items == nil { l.items = core.NewSmartList([]*sales_channel.SalesChannel{}) }
	return l.items
}

func (l *SalesChannelList) Add(entity *sales_channel.SalesChannel) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *SalesChannelList) Set(index int, entity *sales_channel.SalesChannel) {
	l.teaqlRows().Set(index, entity)
}

func (l *SalesChannelList) Items() []*sales_channel.SalesChannel {
	return l.teaqlRows().IntoVec()
}

func (l *SalesChannelList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *SalesChannelList) SmartList() *core.SmartList[*sales_channel.SalesChannel] {
	return core.MapSmartList(l.teaqlRows(), func(entity *sales_channel.SalesChannel) *sales_channel.SalesChannel { return entity })
}

type OrderStatusList struct {
	items *core.SmartList[*order_status.OrderStatus]
}

func newOrderStatusList() *OrderStatusList {
	return &OrderStatusList{items: core.NewSmartList([]*order_status.OrderStatus{})}
}

func (l *OrderStatusList) teaqlRows() *core.SmartList[*order_status.OrderStatus] {
	if l.items == nil { l.items = core.NewSmartList([]*order_status.OrderStatus{}) }
	return l.items
}

func (l *OrderStatusList) Add(entity *order_status.OrderStatus) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *OrderStatusList) Set(index int, entity *order_status.OrderStatus) {
	l.teaqlRows().Set(index, entity)
}

func (l *OrderStatusList) Items() []*order_status.OrderStatus {
	return l.teaqlRows().IntoVec()
}

func (l *OrderStatusList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *OrderStatusList) SmartList() *core.SmartList[*order_status.OrderStatus] {
	return core.MapSmartList(l.teaqlRows(), func(entity *order_status.OrderStatus) *order_status.OrderStatus { return entity })
}

type RefundStatusList struct {
	items *core.SmartList[*refund_status.RefundStatus]
}

func newRefundStatusList() *RefundStatusList {
	return &RefundStatusList{items: core.NewSmartList([]*refund_status.RefundStatus{})}
}

func (l *RefundStatusList) teaqlRows() *core.SmartList[*refund_status.RefundStatus] {
	if l.items == nil { l.items = core.NewSmartList([]*refund_status.RefundStatus{}) }
	return l.items
}

func (l *RefundStatusList) Add(entity *refund_status.RefundStatus) {
	l.teaqlRows().Push(entity)
}

// Set replaces one local relation member without changing its query metadata.
func (l *RefundStatusList) Set(index int, entity *refund_status.RefundStatus) {
	l.teaqlRows().Set(index, entity)
}

func (l *RefundStatusList) Items() []*refund_status.RefundStatus {
	return l.teaqlRows().IntoVec()
}

func (l *RefundStatusList) IsLoaded() bool { return l.teaqlRows().IsLoaded }

// SmartList returns a detached query snapshot; writing it cannot change the owner's load state.
func (l *RefundStatusList) SmartList() *core.SmartList[*refund_status.RefundStatus] {
	return core.MapSmartList(l.teaqlRows(), func(entity *refund_status.RefundStatus) *refund_status.RefundStatus { return entity })
}
// SalesRegionListFacet reads this parent's collection facet, not a global count.
func (e *RetailGroup) SalesRegionListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("salesRegionList", name)
}

// MemberAccountListFacet reads this parent's collection facet, not a global count.
func (e *RetailGroup) MemberAccountListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("memberAccountList", name)
}

// ProductCategoryListFacet reads this parent's collection facet, not a global count.
func (e *RetailGroup) ProductCategoryListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("productCategoryList", name)
}

// SalesChannelListFacet reads this parent's collection facet, not a global count.
func (e *RetailGroup) SalesChannelListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("salesChannelList", name)
}

// OrderStatusListFacet reads this parent's collection facet, not a global count.
func (e *RetailGroup) OrderStatusListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("orderStatusList", name)
}

// RefundStatusListFacet reads this parent's collection facet, not a global count.
func (e *RetailGroup) RefundStatusListFacet(name string) (*core.SmartList[core.Record], bool) {
	return e.base.RelationFacet("refundStatusList", name)
}

// newUninitialized allocates only local carriers; it does not grant insert intent.
func newUninitializedRetailGroup() *RetailGroup {
	entity := &RetailGroup{
		base:        core.NewBaseEntityData(),
		dirtyFields: make(map[string]bool),
		loadState:   make(map[string]bool),
		root:        core.NewEntityRoot(),
		ledgerID:    core.ValU64(0),
		relations:   make(map[string]core.Entity),
		loadedRelations: make(map[string]bool),
		salesRegionList: newSalesRegionList(),
		memberAccountList: newMemberAccountList(),
		productCategoryList: newProductCategoryList(),
		salesChannelList: newSalesChannelList(),
		orderStatusList: newOrderStatusList(),
		refundStatusList: newRefundStatusList(),
	}
	return entity
}

// New reserves through Context before constructing mutation state or defaults.
func NewRetailGroup(context *runtime.UserContext) (*RetailGroup, error) {
	if context == nil { return nil, &core.EntityCreationError{Entity: "Retail Group"} }
	id, err := context.GenerateInternalId("Retail Group")
	if err != nil { return nil, err }
	entity := newUninitializedRetailGroup()
	entity.UpdateId(id)
	if err := entity.creationState.Reserve(entity.EntityName(), id); err != nil { return nil, err }
	entity.isNew = true
	entity.root.MarkAsNew(entity.EntityKey())
	initialized := context.InitializeEntity("RetailGroup", entity)
	typed, ok := initialized.(*RetailGroup)
	if !ok || typed == nil { return nil, fmt.Errorf("entity initializer changed RetailGroup to an incompatible type") }
	typed.teaqlEnsureState()
	if err := typed.creationState.Reserve(typed.EntityName(), id); err != nil { return nil, err }
	typed.UpdateId(id)
	if err := typed.base.RecordAllocatedID(id); err != nil { return nil, err }
	typed.isNew = true
	typed.root.MarkAsNew(typed.EntityKey())
	return typed, nil
}

// A hydrated read view is independent and never starts an insert ledger.
func newLoadedRetailGroup() *RetailGroup {
	entity := newUninitializedRetailGroup()
	entity.creationState.Hydrated()
	entity.salesRegionList.teaqlRows().IsLoaded = false
	entity.memberAccountList.teaqlRows().IsLoaded = false
	entity.productCategoryList.teaqlRows().IsLoaded = false
	entity.salesChannelList.teaqlRows().IsLoaded = false
	entity.orderStatusList.teaqlRows().IsLoaded = false
	entity.refundStatusList.teaqlRows().IsLoaded = false
	return entity
}

func (e *RetailGroup) teaqlEnsureState() {
	if e.base == nil { e.base = core.NewBaseEntityData() }
	if e.root == nil { e.root = core.NewEntityRoot() }
	if e.dirtyFields == nil { e.dirtyFields = make(map[string]bool) }
	if e.loadState == nil { e.loadState = make(map[string]bool) }
	if e.relations == nil { e.relations = make(map[string]core.Entity) }
	if e.loadedRelations == nil { e.loadedRelations = make(map[string]bool) }
}

func (e *RetailGroup) EntityKey() core.EntityKey {
	e.teaqlEnsureState()
	if e.base.Id != 0 { return core.NewEntityKey(e.EntityName(), core.ValU64(e.base.Id)) }
	return core.NewEntityKey(e.EntityName(), e.ledgerID)
}

func (e *RetailGroup) EntityRoot() *core.EntityRoot { return e.root }

func (e *RetailGroup) AttachEntityRoot(root *core.EntityRoot) {
	if root == nil || root == e.root { return }
	root.MergeFrom(e.root)
	if root.CompositionError() != nil { return }
	e.root = root
		for _, child := range e.salesRegionList.Items() { child.AttachEntityRoot(root) }
		for _, child := range e.memberAccountList.Items() { child.AttachEntityRoot(root) }
		for _, child := range e.productCategoryList.Items() { child.AttachEntityRoot(root) }
		for _, child := range e.salesChannelList.Items() { child.AttachEntityRoot(root) }
		for _, child := range e.orderStatusList.Items() { child.AttachEntityRoot(root) }
		for _, child := range e.refundStatusList.Items() { child.AttachEntityRoot(root) }
}

func (e *RetailGroup) RelationEntity(name string) (core.Entity, bool) {
	value, ok := e.relations[name]
	return value, ok
}

func (e *RetailGroup) setRelationEntity(name string, value core.Entity) {
	e.relations[name] = value
}

func (e *RetailGroup) markRelationLoaded(name string) {
	e.loadedRelations[name] = true
	if name == "salesRegionList" || name == "sales_region_list" { e.salesRegionList.teaqlRows().IsLoaded = true }
	if name == "memberAccountList" || name == "member_account_list" { e.memberAccountList.teaqlRows().IsLoaded = true }
	if name == "productCategoryList" || name == "product_category_list" { e.productCategoryList.teaqlRows().IsLoaded = true }
	if name == "salesChannelList" || name == "sales_channel_list" { e.salesChannelList.teaqlRows().IsLoaded = true }
	if name == "orderStatusList" || name == "order_status_list" { e.orderStatusList.teaqlRows().IsLoaded = true }
	if name == "refundStatusList" || name == "refund_status_list" { e.refundStatusList.teaqlRows().IsLoaded = true }
}

func (e *RetailGroup) isRelationLoaded(name string) bool {
	return e.loadedRelations[name]
}

func (e *RetailGroup) MarkLoadedOnly(fields ...string) *RetailGroup {
	e.restrictLoadState = true
	e.loadState = make(map[string]bool, len(fields))
	for _, field := range fields { e.loadState[field] = true }
	return e
}

func (e *RetailGroup) IsLoaded(field string) bool {
	if e.isNew && !e.restrictLoadState { return true }
	return e.loadState[field]
}

func (e *RetailGroup) EntityName() string {
	return "Retail Group"
}

func (e *RetailGroup) EntityDescriptor() *core.EntityDescriptor {
	return nil // Handled by runtime context in Go
}

func (e *RetailGroup) Base() *core.BaseEntityData {
	return e.base
}

func (e *RetailGroup) IdValue() core.Value {
	return core.ValU64(e.base.Id)
}



// FromRecord replaces this entity's loaded snapshot and its obsolete pending
// intent only after validation. Other entities in the ledger are unaffected.
func (e *RetailGroup) FromRecord(record core.Record) error {
	return e.teaqlFromRecord(record, true)
}

func (e *RetailGroup) teaqlFromRecord(record core.Record, captureLoaded bool) error {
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

func (e *RetailGroup) teaqlScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewLoadedScalarSnapshot(record, teaqlIdStorageKey, teaqlNameStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *RetailGroup) teaqlLoadedScalarSnapshot(record core.Record) core.LoadedScalarSnapshot {
	return core.NewOwnedLoadedScalarSnapshot(e.EntityKey(), e.base.Version, record, teaqlIdStorageKey, teaqlNameStorageKey, teaqlCreateTimeStorageKey, teaqlUpdateTimeStorageKey, teaqlVersionStorageKey)
}

func (e *RetailGroup) teaqlAcceptPersisted(context *runtime.UserContext, record core.Record) error {
	if err := e.teaqlFromRecord(record, false); err != nil { return err }
	committed := e.teaqlLoadedScalarSnapshot(record)
	context.AcceptGraphReadback(func() { e.loadedSnapshot = committed; e.creationState.Hydrated() })
	return nil
}

// Capture only the explicitly composed owned graph; no shared Context state.
func (e *RetailGroup) TeaqlPrivacyEntries() []data_service.MutationPrivacyEntry {
	entries := []data_service.MutationPrivacyEntry{
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.loadedSnapshot.Values()),
		data_service.NewMutationPrivacyEntry(e.EntityName(), e.teaqlScalarSnapshot(e.IntoRecord()).Values()),
	}
	for _, child := range e.salesRegionList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	for _, child := range e.memberAccountList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	for _, child := range e.productCategoryList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	for _, child := range e.salesChannelList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	for _, child := range e.orderStatusList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	for _, child := range e.refundStatusList.Items() {
		entries = append(entries, child.TeaqlPrivacyEntries()...)
	}
	return entries
}

func (e *RetailGroup) IntoRecord() core.Record {
	rec := e.base.ToRecord()
	if e.isNew && e.base.Id == 0 {
		delete(rec, "id")
	}
	return rec
}

func (e *RetailGroup) DirtyFields() []string {
	var fields []string
	for k, v := range e.dirtyFields {
		if v {
			fields = append(fields, k)
		}
	}
	return fields
}

func (e *RetailGroup) IsMarkedAsDelete() bool {
	return e.markedAsDelete
}

func (e *RetailGroup) MarkForDeletion() *RetailGroup {
	e.markedAsDelete = true
	e.root.MarkAsDeleted(e.EntityKey())
	return e
}

func (e *RetailGroup) IsNew() bool {
	return e.isNew
}

func (e *RetailGroup) MarkAsNew() {
	e.isNew = true
}

func (e *RetailGroup) GetComment() *string {
	return e.comment
}

func (e *RetailGroup) SetComment(comment string) {
	e.comment = &comment
}

func (e *RetailGroup) AuditAs(comment string) *RetailGroup {
	if _, err := core.NewMutationIntent(&comment); err != nil { panic(err) }
	e.comment = &comment
	return e
}

func (e *RetailGroup) Comment(comment string) *RetailGroup {
	e.comment = &comment
	return e
}

func (e *RetailGroup) Purpose(purpose string) *RetailGroup {
	e.purpose = &purpose
	return e
}

func (e *RetailGroup) OriginalValues() core.Record {
	return make(core.Record) // Basic implementation
}

func (e *RetailGroup) OnLoaded(context any) {
}

func (e *RetailGroup) IntoJson() any {
	return e // encoding/json dispatches MarshalJSON and preserves any error.
}

func (e *RetailGroup) ToJSON(profile ...runtime.JsonFieldNamingProfile) ([]byte, error) {
	return generatedjson.Model.Serialize(e.EntityName(), e, profile...)
}

func (e *RetailGroup) MarshalJSON() ([]byte, error) { return e.ToJSON() }

// Only aliases captured from an executed query are public query properties.
// Never dump Base().Dynamic: it also contains modeled and private runtime data.
func (e *RetailGroup) JSONQueryProperties() core.Record { return e.base.QueryProperties() }

// Only shallow loaded values escape. Related documents are visited lazily by
// the runtime codec under its depth, byte and cycle guards.
func (e *RetailGroup) LoadedJSONFields() core.Record {
	all := e.IntoRecord()
	selected := make(core.Record)
	if e.IsLoaded(teaqlIdStorageKey) { if value, present := all[teaqlIdStorageKey]; present { selected[teaqlIdStorageKey] = value } }
	if e.IsLoaded(teaqlNameStorageKey) { if value, present := all[teaqlNameStorageKey]; present { selected[teaqlNameStorageKey] = value } }
	if e.IsLoaded(teaqlCreateTimeStorageKey) { if value, present := all[teaqlCreateTimeStorageKey]; present { selected[teaqlCreateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlUpdateTimeStorageKey) { if value, present := all[teaqlUpdateTimeStorageKey]; present { selected[teaqlUpdateTimeStorageKey] = value } }
	if e.IsLoaded(teaqlVersionStorageKey) { if value, present := all[teaqlVersionStorageKey]; present { selected[teaqlVersionStorageKey] = value } }
	includeSalesRegionList := e.SalesRegionList().IsLoaded()
	for _, child := range e.SalesRegionList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeSalesRegionList = true } }
	if includeSalesRegionList {
		items := make([]core.Value, 0, len(e.SalesRegionList().Items()))
		for _, child := range e.SalesRegionList().Items() { items = append(items, core.Value{V: child}) }
		selected["salesRegionList"] = core.ValList(items)
	}
	includeMemberAccountList := e.MemberAccountList().IsLoaded()
	for _, child := range e.MemberAccountList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeMemberAccountList = true } }
	if includeMemberAccountList {
		items := make([]core.Value, 0, len(e.MemberAccountList().Items()))
		for _, child := range e.MemberAccountList().Items() { items = append(items, core.Value{V: child}) }
		selected["memberAccountList"] = core.ValList(items)
	}
	includeProductCategoryList := e.ProductCategoryList().IsLoaded()
	for _, child := range e.ProductCategoryList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeProductCategoryList = true } }
	if includeProductCategoryList {
		items := make([]core.Value, 0, len(e.ProductCategoryList().Items()))
		for _, child := range e.ProductCategoryList().Items() { items = append(items, core.Value{V: child}) }
		selected["productCategoryList"] = core.ValList(items)
	}
	includeSalesChannelList := e.SalesChannelList().IsLoaded()
	for _, child := range e.SalesChannelList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeSalesChannelList = true } }
	if includeSalesChannelList {
		items := make([]core.Value, 0, len(e.SalesChannelList().Items()))
		for _, child := range e.SalesChannelList().Items() { items = append(items, core.Value{V: child}) }
		selected["salesChannelList"] = core.ValList(items)
	}
	includeOrderStatusList := e.OrderStatusList().IsLoaded()
	for _, child := range e.OrderStatusList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeOrderStatusList = true } }
	if includeOrderStatusList {
		items := make([]core.Value, 0, len(e.OrderStatusList().Items()))
		for _, child := range e.OrderStatusList().Items() { items = append(items, core.Value{V: child}) }
		selected["orderStatusList"] = core.ValList(items)
	}
	includeRefundStatusList := e.RefundStatusList().IsLoaded()
	for _, child := range e.RefundStatusList().Items() { if child.IsNew() || child.IsMarkedAsDelete() || len(child.EntityRoot().Change(child.EntityKey())) > 0 { includeRefundStatusList = true } }
	if includeRefundStatusList {
		items := make([]core.Value, 0, len(e.RefundStatusList().Items()))
		for _, child := range e.RefundStatusList().Items() { items = append(items, core.Value{V: child}) }
		selected["refundStatusList"] = core.ValList(items)
	}
	return selected
}

// Generated infrastructure used by the facade's typed factories. It never
// replaces an existing caller-owned entity or imports a parent entity package.
func TeaqlRetailGroupFromJSONRecord(record core.Record, factory func(string, core.Record) (core.Entity, error)) (*RetailGroup, error) {
	entity := newLoadedRetailGroup()
	if err := entity.FromRecord(record); err != nil { return nil, err }
	if value, selected := record["salesRegionList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Sales Region", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*sales_region.SalesRegion); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.SalesRegionList().Add(typed)
		}
	}
	if value, selected := record["memberAccountList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Member Account", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*member_account.MemberAccount); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.MemberAccountList().Add(typed)
		}
	}
	if value, selected := record["productCategoryList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Product Category", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*product_category.ProductCategory); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.ProductCategoryList().Add(typed)
		}
	}
	if value, selected := record["salesChannelList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Sales Channel", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*sales_channel.SalesChannel); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.SalesChannelList().Add(typed)
		}
	}
	if value, selected := record["orderStatusList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Order Status", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*order_status.OrderStatus); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.OrderStatusList().Add(typed)
		}
	}
	if value, selected := record["refundStatusList"]; selected {
		items, ok := value.TryList(); if !ok { return nil, fmt.Errorf("invalid generated JSON collection record") }
		for _, item := range items {
			childRecord, ok := item.TryObject(); if !ok { return nil, fmt.Errorf("invalid generated JSON child record") }
			child, err := factory("Refund Status", childRecord); if err != nil { return nil, err }
			typed, ok := child.(*refund_status.RefundStatus); if !ok { return nil, fmt.Errorf("unexpected generated JSON child type") }
			typed.AttachEntityRoot(entity.root)
			entity.RefundStatusList().Add(typed)
		}
	}
	return entity, nil
}

func (e *RetailGroup) Save(context *runtime.UserContext) (*RetailGroup, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, context.RecordTransactionSaveFailure(&core.EntityCreationError{Entity: "Retail Group"}) }
	intent, _ := core.NewMutationIntent(e.comment)
	var saved *RetailGroup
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
func (e *RetailGroup) TeaqlPreflightGraph(context *runtime.UserContext, intent core.MutationIntent) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Retail Group"} }
	if err := intent.Validate(); err != nil { return err }
	if err := e.TeaqlPrepareMutationViews(context); err != nil { return err }
	if err := e.TeaqlNormalizeMutationGraph(context); err != nil { return err }
	if err := context.ValidateGraphMutationVersions(e.root); err != nil { return err }
	if err := e.TeaqlAdmitMutationGraph(context); err != nil { return err }
	return e.TeaqlPreflightWithinGraph(context, intent, nil)
}

// Preserve instance-local intent before automatic ledger attachment can merge
// aliases. Known-baseline equal assignments are not writable intent.
func (e *RetailGroup) TeaqlPrepareMutationViews(context *runtime.UserContext) error {
	if e == nil || e.base == nil || e.root == nil { return &core.EntityCreationError{Entity: "Retail Group"} }
	if e.isNew { if err := e.creationState.RequireNew(e.EntityName(), e.base.Id); err != nil { return err } }
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	for index, child := range e.salesRegionList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_region_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from salesRegionList: %w", err)
		}
	}
	for index, child := range e.memberAccountList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("member_account_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from memberAccountList: %w", err)
		}
	}
	for index, child := range e.productCategoryList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("product_category_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from productCategoryList: %w", err)
		}
	}
	for index, child := range e.salesChannelList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_channel_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from salesChannelList: %w", err)
		}
	}
	for index, child := range e.orderStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("order_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from orderStatusList: %w", err)
		}
	}
	for index, child := range e.refundStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlPrepareMutationViews(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("refund_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("prepare views from refundStatusList: %w", err)
		}
	}
	return nil
}

// Cancel known-baseline equal assignments and attach the complete pending graph
// before the first Checker, Fix, business-ID allocation or version admission.
func (e *RetailGroup) TeaqlNormalizeMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	restoredFields, err := context.DiscardRestoredScalarChanges(e.root, e.EntityKey(), e.loadedSnapshot)
	if err != nil { return err }
	for _, field := range restoredFields { delete(e.dirtyFields, field) }
	for index, child := range e.salesRegionList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_region_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from salesRegionList: %w", err)
		}
	}
	for index, child := range e.memberAccountList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("member_account_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from memberAccountList: %w", err)
		}
	}
	for index, child := range e.productCategoryList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("product_category_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from productCategoryList: %w", err)
		}
	}
	for index, child := range e.salesChannelList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_channel_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from salesChannelList: %w", err)
		}
	}
	for index, child := range e.orderStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("order_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from orderStatusList: %w", err)
		}
	}
	for index, child := range e.refundStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		if err := child.TeaqlNormalizeMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("refund_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("normalize child from refundStatusList: %w", err)
		}
	}
	return nil
}

// Admit all writable object instances before any Checker/Fix can rewrite a
// carrier. Explicit compatible ledger composition into one view stays legal.
func (e *RetailGroup) TeaqlAdmitMutationGraph(context *runtime.UserContext) error {
	if e.isNew && e.markedAsDelete { return nil }
	if e.isNew || e.markedAsDelete || len(e.root.Change(e.EntityKey())) > 0 {
		if err := context.AdmitPreparedGraphEntityView(e.EntityKey(), e); err != nil { return err }
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "sales_region_list", func() []*sales_region.SalesRegion {
		if e.salesRegionList == nil { return nil }
		return e.salesRegionList.Items()
	}); err != nil { return err }
	for index, child := range e.salesRegionList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_region_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from salesRegionList: %w", err)
		}
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "member_account_list", func() []*member_account.MemberAccount {
		if e.memberAccountList == nil { return nil }
		return e.memberAccountList.Items()
	}); err != nil { return err }
	for index, child := range e.memberAccountList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("member_account_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from memberAccountList: %w", err)
		}
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "product_category_list", func() []*product_category.ProductCategory {
		if e.productCategoryList == nil { return nil }
		return e.productCategoryList.Items()
	}); err != nil { return err }
	for index, child := range e.productCategoryList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("product_category_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from productCategoryList: %w", err)
		}
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "sales_channel_list", func() []*sales_channel.SalesChannel {
		if e.salesChannelList == nil { return nil }
		return e.salesChannelList.Items()
	}); err != nil { return err }
	for index, child := range e.salesChannelList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_channel_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from salesChannelList: %w", err)
		}
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "order_status_list", func() []*order_status.OrderStatus {
		if e.orderStatusList == nil { return nil }
		return e.orderStatusList.Items()
	}); err != nil { return err }
	for index, child := range e.orderStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("order_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from orderStatusList: %w", err)
		}
	}
	if err := runtime.RememberPreparedGraphRelation(context, e.EntityKey(), "refund_status_list", func() []*refund_status.RefundStatus {
		if e.refundStatusList == nil { return nil }
		return e.refundStatusList.Items()
	}); err != nil { return err }
	for index, child := range e.refundStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		if err := child.TeaqlAdmitMutationGraph(context); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("refund_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("admit child from refundStatusList: %w", err)
		}
	}
	return nil
}

func (e *RetailGroup) TeaqlPreflightWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parent *core.EntityKey) error {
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
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RetailGroup", CanonicalLocation: runtime.Location().Property(teaqlIdModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlNameStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RetailGroup", CanonicalLocation: runtime.Location().Property(teaqlNameModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlCreateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RetailGroup", CanonicalLocation: runtime.Location().Property(teaqlCreateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlUpdateTimeStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RetailGroup", CanonicalLocation: runtime.Location().Property(teaqlUpdateTimeModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
			if !e.IsLoaded(teaqlVersionStorageKey) {
				result := runtime.CheckResult{RuleID: "invalid_type", EntityType: "RetailGroup", CanonicalLocation: runtime.Location().Property(teaqlVersionModelKey), Message: "Mutation requires a fully loaded entity"}
				return &runtime.RuntimeError{Type: "Check", CheckResults: []runtime.CheckResult{result}}
			}
		}
		checkedValues := e.IntoRecord()
		valuesBeforeCheck := e.IntoRecord()
		context.CaptureContextFixUndo(e.EntityName(), func() *core.BaseEntityData { return e.base }, e.root, e.EntityKey())
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Retail Group", Operation: operation, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
	for index, child := range e.salesRegionList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_region_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from salesRegionList: %w", err)
		}
	}
	for index, child := range e.memberAccountList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("member_account_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from memberAccountList: %w", err)
		}
	}
	for index, child := range e.productCategoryList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("product_category_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from productCategoryList: %w", err)
		}
	}
	for index, child := range e.salesChannelList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_channel_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from salesChannelList: %w", err)
		}
	}
	for index, child := range e.orderStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("order_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from orderStatusList: %w", err)
		}
	}
	for index, child := range e.refundStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		parentID := core.ValU64(e.base.Id)
		if e.base.Id == 0 { parentID = e.ledgerID }
		child.Base().PutDynamic("retail_group_id", parentID)
		parentKey := e.EntityKey()
		if err := child.TeaqlPreflightWithinGraph(context, intent, &parentKey); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("refund_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("preflight child from refundStatusList: %w", err)
		}
	}
	return e.TeaqlNormalizeMutationGraph(context)
}

type teaqlRetailGroupSaveSnapshot struct {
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

func (e *RetailGroup) teaqlSaveSnapshot() teaqlRetailGroupSaveSnapshot {
	dirty := make(map[string]bool, len(e.dirtyFields))
	for field, value := range e.dirtyFields { dirty[field] = value }
	loaded := make(map[string]bool, len(e.loadState))
	for field, value := range e.loadState { loaded[field] = value }
	return teaqlRetailGroupSaveSnapshot{
		loadedSnapshot: e.loadedSnapshot,
		creationState: e.creationState,
		queryProperties: e.base.QueryProperties(),
		record: e.IntoRecord(), dirtyFields: dirty, isNew: e.isNew,
		markedAsDelete: e.markedAsDelete, loadState: loaded,
		restrictLoadState: e.restrictLoadState, ledgerID: e.ledgerID,
	}
}

func (e *RetailGroup) teaqlRegisterGraphOutcome(context *runtime.UserContext, snapshot teaqlRetailGroupSaveSnapshot) {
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
			if _, changed := later[teaqlNameModelKey]; changed {
				if value, loaded := current[teaqlNameStorageKey]; loaded {
					snapshot.record[teaqlNameStorageKey] = value
					snapshot.loadState[teaqlNameStorageKey] = true
					snapshot.dirtyFields[teaqlNameStorageKey] = true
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
func (e *RetailGroup) TeaqlSaveWithinGraph(context *runtime.UserContext, intent core.MutationIntent, parentScope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, visited ...map[any]struct{}) (*RetailGroup, error) {
	if e == nil || e.base == nil || e.root == nil { return nil, &core.EntityCreationError{Entity: "Retail Group"} }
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Retail Group", Operation: core.MutationInsert, Values: checkedValues}, e.root, e.EntityKey())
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
		cmd := core.NewInsertCommand("Retail Group")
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
		cmd := core.NewDeleteCommand("Retail Group", core.ValU64(e.base.Id)).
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
		checkErr := runtime.CheckAndFixGraphEntity(context, &runtime.CheckAndFixInput{Entity: "Retail Group", Operation: core.MutationUpdate, Values: checkedValues, OldValues: e.loadedSnapshot.ValuesFor(e.EntityKey(), e.base.Version)}, e.root, e.EntityKey())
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
		cmd := core.NewUpdateCommand("Retail Group", core.ValU64(e.base.Id))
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

func (e *RetailGroup) saveCascade(context *runtime.UserContext, intent core.MutationIntent, scope *core.MutationTraceScope, privacy *data_service.MutationPrivacy, seen map[any]struct{}) error {
	for index, child := range e.salesRegionList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("retail_group_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_region_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from salesRegionList: %w", err)
		}
	}
	for index, child := range e.memberAccountList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("retail_group_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("member_account_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from memberAccountList: %w", err)
		}
	}
	for index, child := range e.productCategoryList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("retail_group_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("product_category_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from productCategoryList: %w", err)
		}
	}
	for index, child := range e.salesChannelList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("retail_group_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("sales_channel_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from salesChannelList: %w", err)
		}
	}
	for index, child := range e.orderStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("retail_group_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("order_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from orderStatusList: %w", err)
		}
	}
	for index, child := range e.refundStatusList.Items() {
		if child.IsNew() && child.IsMarkedAsDelete() { continue }
		child.AttachEntityRoot(e.root)
		child.Base().PutDynamic("retail_group_id", core.ValU64(e.base.Id))
		if _, err := child.TeaqlSaveWithinGraph(context, intent, scope, privacy, seen); err != nil {
			var checkError *runtime.RuntimeError
			if errors.As(err, &checkError) && checkError.Type == "Check" {
				prefix := runtime.Location().Property("refund_status_list").At(index)
				prefixed := make([]runtime.CheckResult, len(checkError.CheckResults))
				for resultIndex, result := range checkError.CheckResults { prefixed[resultIndex] = result.PrefixedBy(prefix) }
				context.TranslateCheckResults(prefixed)
				return &runtime.RuntimeError{Type: "Check", CheckResults: prefixed}
			}
			return fmt.Errorf("save child from refundStatusList: %w", err)
		}
	}
	return nil
}

func (e *RetailGroup) Id() uint64 {
	return e.base.Id
}

func (e *RetailGroup) UpdateId(value uint64) *RetailGroup {
	e.teaqlEnsureState()
	oldKey := e.EntityKey()
	e.base.Id = value
	e.root.Rekey(oldKey, e.EntityKey())
	e.loadState[teaqlIdStorageKey] = true
	return e
}

func (e *RetailGroup) Name() string {
	val, _ := e.base.GetDynamic(teaqlNameStorageKey)
	res, _ := val.TryText()
	return res}

func (e *RetailGroup) UpdateName(value string) *RetailGroup {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlNameStorageKey, core.ValText(value))
	e.dirtyFields[teaqlNameStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlNameModelKey, core.ValText(value))
	e.loadState[teaqlNameStorageKey] = true
	return e
}

func (e *RetailGroup) CreateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlCreateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *RetailGroup) UpdateCreateTime(value time.Time) *RetailGroup {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlCreateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlCreateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlCreateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlCreateTimeStorageKey] = true
	return e
}

func (e *RetailGroup) UpdateTime() time.Time {
	val, _ := e.base.GetDynamic(teaqlUpdateTimeStorageKey)
	res, _ := val.TryTime()
	return res}

func (e *RetailGroup) UpdateUpdateTime(value time.Time) *RetailGroup {
	e.teaqlEnsureState()
	e.base.PutDynamic(teaqlUpdateTimeStorageKey, core.ValTimestamp(value.UnixMilli()))
	e.dirtyFields[teaqlUpdateTimeStorageKey] = true
	e.root.Set(e.EntityKey(), teaqlUpdateTimeModelKey, core.ValTimestamp(value.UnixMilli()))
	e.loadState[teaqlUpdateTimeStorageKey] = true
	return e
}

func (e *RetailGroup) Version() int64 {
	return e.base.Version
}

func (e *RetailGroup) UpdateVersion(value int64) *RetailGroup {
	e.teaqlEnsureState()
	e.base.Version = value
	e.loadState[teaqlVersionStorageKey] = true
	return e
}
func (e *RetailGroup) SalesRegionList() *SalesRegionList {
	return e.salesRegionList
}

func (e *RetailGroup) MemberAccountList() *MemberAccountList {
	return e.memberAccountList
}

func (e *RetailGroup) ProductCategoryList() *ProductCategoryList {
	return e.productCategoryList
}

func (e *RetailGroup) SalesChannelList() *SalesChannelList {
	return e.salesChannelList
}

func (e *RetailGroup) OrderStatusList() *OrderStatusList {
	return e.orderStatusList
}

func (e *RetailGroup) RefundStatusList() *RefundStatusList {
	return e.refundStatusList
}
