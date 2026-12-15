package runtime

import (
	stdcontext "context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/teaql/teaql-golang/core"
	"github.com/teaql/teaql-golang/data_service"
	"github.com/teaql/teaql-golang/internal/mutationaudit"
)

type ContinuousPageCursor struct {
	CursorID   string
	QueryKey   string
	Entity     string
	Direction  core.SortDirection
	Boundary   core.Value
	PageSize   uint64
	NextOffset uint64
	ExpiresAt  time.Time
}

type ContinuousPageCursorStore interface {
	GetContinuousPageCursor(context stdcontext.Context, queryKey string, targetOffset uint64) (*ContinuousPageCursor, error)
	PutContinuousPageCursor(context stdcontext.Context, cursor *ContinuousPageCursor) error
	InvalidateContinuousPageCursor(context stdcontext.Context, queryKey string) error
}

type InMemoryContinuousPageCursorStore struct {
	mu         sync.Mutex
	cursors    map[string]*ContinuousPageCursor
	maxEntries int
}

type RetainedIDSet struct {
	QueryKey  string
	IDs       []uint64
	ExpiresAt time.Time
}

type IDSetStore interface {
	GetIDSet(context stdcontext.Context, queryKey string) (*RetainedIDSet, error)
	PutIDSet(context stdcontext.Context, retained *RetainedIDSet) error
	InvalidateIDSet(context stdcontext.Context, queryKey string) error
}

type InMemoryIDSetStore struct {
	mu         sync.Mutex
	sets       map[string]*RetainedIDSet
	maxEntries int
	maxBytes   uint64
}

var defaultIDSetStore IDSetStore = NewInMemoryIDSetStore()

func NewInMemoryIDSetStore() *InMemoryIDSetStore {
	return &InMemoryIDSetStore{sets: make(map[string]*RetainedIDSet), maxEntries: 64, maxBytes: 256 << 20}
}

func (s *InMemoryIDSetStore) GetIDSet(_ stdcontext.Context, queryKey string) (*RetainedIDSet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	retained := s.sets[queryKey]
	if retained == nil {
		return nil, nil
	}
	if !retained.ExpiresAt.After(time.Now()) {
		delete(s.sets, queryKey)
		return nil, nil
	}
	copySet := *retained
	copySet.IDs = append([]uint64(nil), retained.IDs...)
	return &copySet, nil
}

func (s *InMemoryIDSetStore) PutIDSet(_ stdcontext.Context, retained *RetainedIDSet) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copySet := *retained
	copySet.IDs = append([]uint64(nil), retained.IDs...)
	if uint64(len(copySet.IDs))*8 > s.maxBytes {
		return fmt.Errorf("retained ID set exceeds store memory ceiling")
	}
	for len(s.sets) >= s.maxEntries || retainedIDSetBytes(s.sets)+uint64(len(copySet.IDs))*8 > s.maxBytes {
		var oldestKey string
		var oldest time.Time
		for key, value := range s.sets {
			if oldestKey == "" || value.ExpiresAt.Before(oldest) {
				oldestKey, oldest = key, value.ExpiresAt
			}
		}
		if oldestKey == "" {
			break
		}
		delete(s.sets, oldestKey)
	}
	s.sets[copySet.QueryKey] = &copySet
	return nil
}

func retainedIDSetBytes(sets map[string]*RetainedIDSet) uint64 {
	var total uint64
	for _, retained := range sets {
		total += uint64(len(retained.IDs)) * 8
	}
	return total
}

func (s *InMemoryIDSetStore) InvalidateIDSet(_ stdcontext.Context, queryKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sets, queryKey)
	return nil
}

func NewInMemoryContinuousPageCursorStore() *InMemoryContinuousPageCursorStore {
	return &InMemoryContinuousPageCursorStore{cursors: make(map[string]*ContinuousPageCursor), maxEntries: 4096}
}

func continuousPageCheckpointKey(queryKey string, offset uint64) string {
	return fmt.Sprintf("%s:%d", queryKey, offset)
}

func (s *InMemoryContinuousPageCursorStore) GetContinuousPageCursor(_ stdcontext.Context, queryKey string, targetOffset uint64) (*ContinuousPageCursor, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := continuousPageCheckpointKey(queryKey, targetOffset)
	cursor := s.cursors[key]
	if cursor != nil && !cursor.ExpiresAt.After(time.Now()) {
		delete(s.cursors, key)
		return nil, nil
	}
	return cursor, nil
}

func (s *InMemoryContinuousPageCursorStore) PutContinuousPageCursor(_ stdcontext.Context, cursor *ContinuousPageCursor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cursors) >= s.maxEntries {
		var oldestKey string
		var oldest time.Time
		for key, value := range s.cursors {
			if oldestKey == "" || value.ExpiresAt.Before(oldest) {
				oldestKey, oldest = key, value.ExpiresAt
			}
		}
		delete(s.cursors, oldestKey)
	}
	s.cursors[continuousPageCheckpointKey(cursor.QueryKey, cursor.NextOffset)] = cursor
	return nil
}

func (s *InMemoryContinuousPageCursorStore) InvalidateContinuousPageCursor(_ stdcontext.Context, queryKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	prefix := queryKey + ":"
	for key := range s.cursors {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(s.cursors, key)
		}
	}
	return nil
}

type localCacheEntry struct {
	value     any
	expiresAt time.Time
}

var processLocalCache sync.Map

type localLockEntry struct {
	owner     *UserContext
	expiresAt time.Time
}

var processLocalLocks = struct {
	sync.Mutex
	entries map[string]localLockEntry
}{entries: make(map[string]localLockEntry)}

type DataStore interface {
	Get(context stdcontext.Context, key string) (core.Value, bool)
	Put(context stdcontext.Context, key string, value core.Value, timeoutSeconds *uint64)
	Remove(context stdcontext.Context, key string)
}

type GraphNode struct {
	Entity       string
	Values       core.Record
	RelationsMap map[string][]*GraphNode
	IsDeleted    bool
	CommentText  string
}

func (n *GraphNode) Child(rel string) *GraphNode {
	if n.RelationsMap == nil {
		n.RelationsMap = make(map[string][]*GraphNode)
	}
	child := &GraphNode{Entity: rel, Values: make(core.Record)}
	n.RelationsMap[rel] = append(n.RelationsMap[rel], child)
	return child
}

func (n *GraphNode) Relation(rel string) *GraphNode {
	return n.Child(rel)
}

func (n *GraphNode) Relations() map[string][]*GraphNode {
	return n.RelationsMap
}

func (n *GraphNode) Remove(rel string) {
	if n.RelationsMap != nil {
		delete(n.RelationsMap, rel)
	}
}

func (n *GraphNode) Value(field string) any {
	if n.Values != nil {
		if v, ok := n.Values[field]; ok {
			return v.V
		}
	}
	return nil
}

func (n *GraphNode) Comment(text string) *GraphNode {
	n.CommentText = text
	return n
}

func (n *GraphNode) SetComment(text string) {
	n.CommentText = text
}

func (n *GraphNode) Id() any {
	return n.Value("id")
}

func (n *GraphNode) Operation() core.EntityGraphOperation {
	if n.IsDeleted {
		return core.EntityGraphOpDelete
	}
	return core.EntityGraphOpSave
}

func (n *GraphNode) Reference(rel string, refId any) *GraphNode {
	child := n.Child(rel)
	child.Values["id"] = core.Value{V: refId}
	return child
}

type UserContext struct {
	stdcontext.Context
	Metadata       MetadataStore
	EntityRegistry EntityRegistry
	Behaviors      EntityDataServiceBehaviorRegistry

	initialGraphs                     []*GraphNode
	rootGraphs                        []*GraphNode
	resources                         map[string]interface{}
	standardAuditSink                 RawAuditEventSink
	appAuditSink                      AppAuditEventSink
	runtimeTelemetrySink              RuntimeTelemetrySink
	diagnosticSQLLogSink              DiagnosticSQLLogSink
	sensitiveSQLLogSink               DiagnosticSQLLogSink
	querySQLLogEnabled                bool
	mutationSQLLogEnabled             bool
	runtimeTelemetry                  RuntimeTelemetry
	runtimeLogger                     *RuntimeLogger
	continuousPageCursorStore         ContinuousPageCursorStore
	idSetStore                        IDSetStore
	idSetMu                           sync.Mutex
	idSetPlan                         string
	idSetCount                        uint64
	idSetCountAccuracy                string
	continuousPageMu                  sync.Mutex
	continuousPagePlan                string
	continuousPageCursorID            string
	userIdentifier                    string
	requestPolicy                     RequestPolicy
	checkerRegistry                   CheckerRegistry
	checkerMessageMu                  sync.RWMutex
	checkerPresentationModel          *CheckerPresentationModel
	checkerMessageCatalog             *CheckerMessageCatalog
	checkerMessageRenderer            CheckerMessageRenderer
	checkerMessageWarning             func(CheckerMessageWarning)
	mutationPolicyRegistry            MutationPolicyRegistry
	mutationPolicyApprovalProvider    MutationPolicyApprovalProvider
	mutationGovernanceSink            MutationGovernanceSink
	mutationGovernanceMu              sync.Mutex
	emittedMutationGovernanceWarnings map[string]struct{}
	activeMutationGovernance          *MutationGovernanceSnapshot
	graphSaveGate                     cancellableGraphSaveGate
	graphSaveMu                       sync.Mutex
	graphSaveActive                   bool
	graphCommitActions                []func() error
	graphReadbackActions              []func()
	graphRollbackActions              []func()
	graphFixTime                      time.Time
	preparedGraphSnapshot             *preparedGraphSnapshot
	businessClockMu                   sync.RWMutex
	businessClock                     BusinessClock
	currentFixEvidence                []FixEvidence
	lastFixEvidence                   []FixEvidence
	entityReferenceCodec              EntityReferenceCodec
	objectReferenceCodec              ObjectReferenceCodec
	businessIDProfileFactory          BusinessIDProfileFactory
	businessIDKeyProvider             BusinessIDKeyProvider
	businessIDService                 BusinessIDService
	schemaExecutor                    SchemaExecutor
	internalIDGenerator               InternalIdGenerator
	contextTransaction                *contextTransaction
}

type FixEvidenceSource string

const (
	FixEvidenceClock   FixEvidenceSource = "clock"
	FixEvidenceContext FixEvidenceSource = "context"
)

type FixEvidence struct {
	EntityType  string
	ModelPath   string
	Source      FixEvidenceSource
	SourceLabel string
}

// CheckAndFixInput is the provider-independent mutation state seen by model checkers.
// Values may be amended by declared fixes before SQL compilation.
type CheckAndFixInput struct {
	Entity             string
	Operation          core.MutationKind
	Values             core.Record
	OldValues          core.Record
	Now                time.Time
	changedFields      map[string]bool
	contextFixEligible bool
}

// ContextFixAllowed is frozen by Context before the first Fix assignment.
// A changed clock, IP or actor is not independent business mutation intent.
func (input *CheckAndFixInput) ContextFixAllowed() bool { return input.contextFixEligible }

// FieldChanged distinguishes an explicitly mutated field from the complete
// loaded record supplied for graph validation. Standalone requests retain the
// rule that a supplied field is an attempted mutation.
func (input *CheckAndFixInput) FieldChanged(field string) bool {
	if input.changedFields != nil {
		return input.changedFields[field]
	}
	_, present := input.Values[field]
	return present
}

// EntityReference is trusted context-owned identity, never a raw magic number.
type EntityReference struct {
	Entity string
	ID     uint64
}

type ContextRootError struct {
	Reason       string
	ExpectedType string
	ActiveRoot   *EntityReference
}

func (e *ContextRootError) Error() string {
	return fmt.Sprintf("context root %s: expected %s", e.Reason, e.ExpectedType)
}

type CheckerRegistry interface {
	CheckAndFix(context *UserContext, input *CheckAndFixInput) []CheckResult
}

type userContextKey struct{}

// UserContextFrom preserves access to TeaQL services when an instrumentation
// adapter derives a child context for trace propagation.
func UserContextFrom(context stdcontext.Context) (*UserContext, bool) {
	if value, ok := context.(*UserContext); ok {
		return value, true
	}
	value, ok := context.Value(userContextKey{}).(*UserContext)
	return value, ok
}

// Preserve service access before deriving a native operation context. In
// particular, replacing UserContext.Context with a deadline must not detach
// ordinary SQL logging, statement observation or committed audit delivery.
// These keys carry services only: invocation scopes and mutation ledgers remain
// owned by each request/graph. Explicit service overrides are left intact.
func preserveRuntimeContextServices(context stdcontext.Context) stdcontext.Context {
	user, ok := UserContextFrom(context)
	if !ok {
		return context
	}
	// A provider may keep reading this context after its synchronous call returns
	// (database/sql Rows has a cancellation watcher). Pin the native parent now;
	// do not let that watcher delegate back through the reusable UserContext.
	// Services still refer to the original owner, not a copied UserContext/ledger.
	if direct, ok := context.(*UserContext); ok {
		context = direct.Context
	}
	if context.Value(userContextKey{}) == nil {
		context = stdcontext.WithValue(context, userContextKey{}, user)
	}
	if context.Value(mutationaudit.ContextKey{}) == nil {
		context = stdcontext.WithValue(context, mutationaudit.ContextKey{}, user)
	}
	if context.Value(data_service.SQLStatementObserverKey{}) == nil {
		context = stdcontext.WithValue(context, data_service.SQLStatementObserverKey{}, user)
	}
	return context
}

type RuntimeTelemetrySink interface {
	RecordExecutionMetadata(data_service.ExecutionMetadata)
}

// DiagnosticSQLLogSink receives SQL execution metadata. Ordinary sinks receive
// a redacted copy: parameter values and copy-paste SQL are available only to an
// explicitly configured sensitive sink.
type DiagnosticSQLLogSink interface {
	WriteSQLLog(data_service.ExecutionMetadata)
}

type TextDiagnosticSQLLogSink struct {
	mu     sync.Mutex
	writer io.Writer
}

func sqlLogText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func NewTextDiagnosticSQLLogSink(writer io.Writer) *TextDiagnosticSQLLogSink {
	return &TextDiagnosticSQLLogSink{writer: writer}
}

func (s *TextDiagnosticSQLLogSink) WriteSQLLog(metadata data_service.ExecutionMetadata) {
	metadata = projectedSQLMetadata(metadata, false)
	if s == nil || s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	duration := metadata.EndedAt.Sub(metadata.StartedAt).Microseconds()
	summary := sqlRowSummary(metadata)
	fmt.Fprintf(s.writer, "[TeaQL SQL][%s][%dus] %s outcome=%s comment=%q purpose=%q auditReason=%q traceChain=%v tracePath=%v mutationLineage=%v\nSQL omission reason: %s\nDebug SQL: %s\n",
		strings.ToLower(string(metadata.Operation)), duration, summary, metadata.ExecutionOutcome,
		sqlLogText(metadata.Comment), sqlLogText(metadata.Purpose), sqlLogText(metadata.AuditReason), metadata.RequestTraceChain, metadata.TraceChain,
		metadata.MutationLineage,
		metadata.OmissionReason, sqlLogText(metadata.DebugQuery))
}

// SensitiveDiagnosticSQLLogSink emits parameter values and copy-paste SQL.
// It is never installed by default and must only target a restricted operator
// destination because values may contain credentials or personal data.
type SensitiveDiagnosticSQLLogSink struct{ *TextDiagnosticSQLLogSink }

func NewSensitiveDiagnosticSQLLogSink(writer io.Writer) *SensitiveDiagnosticSQLLogSink {
	return &SensitiveDiagnosticSQLLogSink{TextDiagnosticSQLLogSink: NewTextDiagnosticSQLLogSink(writer)}
}

func (s *SensitiveDiagnosticSQLLogSink) WriteSQLLog(metadata data_service.ExecutionMetadata) {
	if s == nil || s.TextDiagnosticSQLLogSink == nil || s.writer == nil {
		return
	}
	if !plaintextLogsEnabled() {
		s.TextDiagnosticSQLLogSink.WriteSQLLog(metadata)
		return
	}
	metadata = projectedSQLMetadata(metadata, true)
	s.mu.Lock()
	defer s.mu.Unlock()
	duration := metadata.EndedAt.Sub(metadata.StartedAt).Microseconds()
	summary := sqlRowSummary(metadata)
	fmt.Fprintf(s.writer, "[TeaQL SENSITIVE SQL][%s][%dus] %s outcome=%s comment=%q purpose=%q auditReason=%q traceChain=%v tracePath=%v mutationLineage=%v\nSQL omission reason: %s\nDebug SQL: %s\n",
		strings.ToLower(string(metadata.Operation)), duration, summary, metadata.ExecutionOutcome,
		sqlLogText(metadata.Comment), sqlLogText(metadata.Purpose), sqlLogText(metadata.AuditReason), metadata.RequestTraceChain, metadata.TraceChain,
		metadata.MutationLineage,
		metadata.OmissionReason, sqlLogText(metadata.DebugQuery))
}

type SQLExecutionEvidenceMode int

const (
	SQLExecutionEvidenceAll SQLExecutionEvidenceMode = iota
	SQLExecutionEvidenceQuery
	SQLExecutionEvidenceMutation
	SQLExecutionEvidenceDisabled
)

type SQLExecutionEvidenceStore struct {
	mu      sync.Mutex
	mode    SQLExecutionEvidenceMode
	entries []data_service.ExecutionMetadata
}

func NewSQLExecutionEvidenceStore() *SQLExecutionEvidenceStore {
	return &SQLExecutionEvidenceStore{mode: SQLExecutionEvidenceAll}
}

func (s *SQLExecutionEvidenceStore) RecordExecutionMetadata(metadata data_service.ExecutionMetadata) {
	s.recordProjected(projectedSQLMetadata(metadata, false))
}

func (s *SQLExecutionEvidenceStore) recordProjected(metadata data_service.ExecutionMetadata) {
	s.mu.Lock()
	defer s.mu.Unlock()
	isQuery := metadata.Operation == data_service.OpQuery
	if s.mode == SQLExecutionEvidenceDisabled ||
		(s.mode == SQLExecutionEvidenceQuery && !isQuery) ||
		(s.mode == SQLExecutionEvidenceMutation && isQuery) {
		return
	}
	metadata.Parameters = append([]core.Value(nil), metadata.Parameters...)
	s.entries = append(s.entries, metadata)
}

// WriteSQLLog lets callers opt this value-bearing evidence store into the
// explicit sensitive diagnostic surface.
func (s *SQLExecutionEvidenceStore) WriteSQLLog(metadata data_service.ExecutionMetadata) {
	s.recordProjected(projectedSQLMetadata(metadata, plaintextLogsEnabled()))
}

func (s *SQLExecutionEvidenceStore) setMode(mode SQLExecutionEvidenceMode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.mode, s.entries = mode, nil
}

func (s *SQLExecutionEvidenceStore) EnableAll()      { s.setMode(SQLExecutionEvidenceAll) }
func (s *SQLExecutionEvidenceStore) EnableQuery()    { s.setMode(SQLExecutionEvidenceQuery) }
func (s *SQLExecutionEvidenceStore) EnableMutation() { s.setMode(SQLExecutionEvidenceMutation) }
func (s *SQLExecutionEvidenceStore) Disable()        { s.setMode(SQLExecutionEvidenceDisabled) }
func (s *SQLExecutionEvidenceStore) Snapshot() []data_service.ExecutionMetadata {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]data_service.ExecutionMetadata, len(s.entries))
	copy(result, s.entries)
	for i := range result {
		// Return a fresh deep projection, never mutable slices owned by the store.
		result[i] = projectedSQLMetadata(result[i], result[i].LogMode == "debug-plaintext" && plaintextLogsEnabled())
	}
	return result
}

func (c *UserContext) WithRuntimeTelemetrySink(sink RuntimeTelemetrySink) *UserContext {
	c.runtimeTelemetrySink = sink
	return c
}

func (c *UserContext) WithDiagnosticSQLLogSink(sink DiagnosticSQLLogSink) *UserContext {
	c.diagnosticSQLLogSink = sink
	return c
}

// WithSensitiveDiagnosticSQLLogSink opts into value-bearing SQL diagnostics.
// The caller owns access control, retention and redaction for this destination.
func (c *UserContext) WithSensitiveDiagnosticSQLLogSink(sink DiagnosticSQLLogSink) *UserContext {
	c.sensitiveSQLLogSink = sink
	return c
}

func redactedExecutionMetadata(metadata data_service.ExecutionMetadata) data_service.ExecutionMetadata {
	return projectedSQLMetadata(metadata, false)
}

func emitDiagnosticSafely(deliver func()) {
	// Diagnostics must not change a successful query or mutation into a failure.
	// Do not print the panic value: a custom sink may include raw SQL in it.
	defer func() { _ = recover() }()
	deliver()
}

func (c *UserContext) RecordExecutionMetadata(metadata data_service.ExecutionMetadata) {
	// Optional/custom telemetry is diagnostic and must remain fail-open, including capability checks.
	defer func() { _ = recover() }()
	isQuery := metadata.Operation == data_service.OpQuery
	logging := (isQuery && c.querySQLLogEnabled) || (!isQuery && c.mutationSQLLogEnabled)
	diagnostics, export := c.RuntimeTelemetry().(SQLRuntimeTelemetry)
	if export {
		export = diagnostics.RecordsSQLDiagnostics()
	}
	if !logging && !export {
		return
	}
	// Projection is also part of diagnostics, not the business operation.
	redacted := redactedExecutionMetadata(metadata)
	if export && metadata.SQLCorrelation != nil {
		emitDiagnosticSafely(func() { diagnostics.RecordDiagnostic(sqlDiagnosticEvent(redacted, *metadata.SQLCorrelation)) })
	}
	if !logging {
		return
	}
	if c.runtimeTelemetrySink != nil {
		emitDiagnosticSafely(func() { c.runtimeTelemetrySink.RecordExecutionMetadata(redacted) })
	}
	if c.diagnosticSQLLogSink != nil {
		emitDiagnosticSafely(func() { c.diagnosticSQLLogSink.WriteSQLLog(redacted) })
	}
	if c.sensitiveSQLLogSink != nil {
		emitDiagnosticSafely(func() {
			c.sensitiveSQLLogSink.WriteSQLLog(projectedSQLMetadata(metadata, plaintextLogsEnabled()))
		})
	}
}

func (c *UserContext) WithRuntimeTelemetry(telemetry RuntimeTelemetry) *UserContext {
	if telemetry == nil {
		telemetry = NoopRuntimeTelemetry{}
	}
	c.runtimeTelemetry = telemetry
	return c
}

func (c *UserContext) RuntimeTelemetry() RuntimeTelemetry {
	if c.runtimeTelemetry == nil {
		return NoopRuntimeTelemetry{}
	}
	return c.runtimeTelemetry
}

func NewUserContext() *UserContext {
	return newUserContext(defaultRuntimeLogger())
}

// NewUserContextWithLogging resolves application logging before creating a
// context. Share the returned context's logger with request-scoped contexts.
func NewUserContextWithLogging(options RuntimeLoggingOptions) (*UserContext, error) {
	logger, err := NewRuntimeLogger(options)
	if err != nil {
		return nil, err
	}
	return newUserContext(logger), nil
}

func NewUserContextWithLogger(logger *RuntimeLogger) *UserContext {
	if logger == nil {
		logger = defaultRuntimeLogger()
	}
	return newUserContext(logger)
}

func newUserContext(logger *RuntimeLogger) *UserContext {
	context := &UserContext{
		Context:                           stdcontext.Background(),
		resources:                         make(map[string]interface{}),
		continuousPageCursorStore:         NewInMemoryContinuousPageCursorStore(),
		idSetStore:                        defaultIDSetStore,
		idSetPlan:                         "ID_SET_DISABLED",
		idSetCountAccuracy:                "UNKNOWN",
		continuousPagePlan:                "DISABLED",
		userIdentifier:                    "main",
		runtimeTelemetry:                  defaultRuntimeTelemetry(),
		runtimeLogger:                     logger,
		diagnosticSQLLogSink:              runtimeSQLLogSink{logger: logger},
		querySQLLogEnabled:                true,
		mutationSQLLogEnabled:             true,
		emittedMutationGovernanceWarnings: make(map[string]struct{}),
		businessClock:                     SystemBusinessClock{},
	}
	context.Context = stdcontext.WithValue(context.Context, userContextKey{}, context)
	context.Context = stdcontext.WithValue(context.Context, mutationaudit.ContextKey{}, context)
	context.Context = stdcontext.WithValue(context.Context, data_service.SQLStatementObserverKey{}, context)
	return context
}

func (c *UserContext) SetIDSetStore(store IDSetStore) {
	if store == nil {
		panic("ID set store must not be nil")
	}
	c.idSetStore = store
}

func (c *UserContext) IDSetStore() IDSetStore { return c.idSetStore }

func (c *UserContext) ObserveIDSet(plan, accuracy string, count uint64) {
	c.idSetMu.Lock()
	defer c.idSetMu.Unlock()
	c.idSetPlan, c.idSetCountAccuracy, c.idSetCount = plan, accuracy, count
}

func (c *UserContext) IDSetPlan() string {
	c.idSetMu.Lock()
	defer c.idSetMu.Unlock()
	return c.idSetPlan
}

func (c *UserContext) IDSetCount() (uint64, string) {
	c.idSetMu.Lock()
	defer c.idSetMu.Unlock()
	return c.idSetCount, c.idSetCountAccuracy
}

func (c *UserContext) SetContinuousPageCursorStore(store ContinuousPageCursorStore) {
	if store == nil {
		panic("continuous page cursor store must not be nil")
	}
	c.continuousPageCursorStore = store
}

func (c *UserContext) ContinuousPageCursorStore() ContinuousPageCursorStore {
	return c.continuousPageCursorStore
}

func (c *UserContext) ObserveContinuousPage(plan, cursorID string) {
	c.continuousPageMu.Lock()
	defer c.continuousPageMu.Unlock()
	c.continuousPagePlan, c.continuousPageCursorID = plan, cursorID
}

func (c *UserContext) ContinuousPagePlan() string {
	c.continuousPageMu.Lock()
	defer c.continuousPageMu.Unlock()
	return c.continuousPagePlan
}

func (c *UserContext) ContinuousPageCursorID() string {
	c.continuousPageMu.Lock()
	defer c.continuousPageMu.Unlock()
	return c.continuousPageCursorID
}

func (c *UserContext) InitialGraphs() []*GraphNode {
	return c.initialGraphs
}

func (c *UserContext) RootGraphs() []*GraphNode { return c.rootGraphs }

func (c *UserContext) SetRootGraphs(graphs []*GraphNode) { c.rootGraphs = graphs }

func (c *UserContext) SetInitialGraphs(graphs []*GraphNode) {
	c.initialGraphs = graphs
}

func (c *UserContext) AllEntities() []*core.EntityDescriptor {
	if c.Metadata != nil {
		return c.Metadata.AllEntities()
	}
	return nil
}

func (c *UserContext) Entity(name string) *core.EntityDescriptor {
	if c.Metadata != nil {
		return c.Metadata.Entity(name)
	}
	return nil
}

func (c *UserContext) InsertResource(name string, resource interface{}) {
	if name == "dataService" {
		c.graphSaveMu.Lock()
		defer c.graphSaveMu.Unlock()
		if c.contextTransaction != nil {
			panic("cannot replace the data service of a transaction UserContext")
		}
		c.resources[name] = resource
		return
	}
	if name == "idGenerator" {
		if resource != nil {
			if missingSPI(resource) {
				panic("idGenerator resource must not be a typed nil")
			}
			if _, ok := resource.(InternalIdGenerator); !ok {
				panic("idGenerator resource must implement InternalIdGenerator")
			}
		}
		c.graphSaveMu.Lock()
		c.resources[name] = resource
		c.graphSaveMu.Unlock()
		return
	}
	c.resources[name] = resource
}

func (c *UserContext) GetResource(name string) interface{} {
	if name == "dataService" {
		if c.contextTransaction != nil && !c.contextTransaction.isActive() {
			return nil
		}
		c.graphSaveMu.Lock()
		defer c.graphSaveMu.Unlock()
		return c.resources[name]
	}
	if name == "idGenerator" {
		c.graphSaveMu.Lock()
		defer c.graphSaveMu.Unlock()
		if c.internalIDGenerator != nil {
			return c.internalIDGenerator
		}
		return c.resources[name]
	}
	return c.resources[name]
}

// ExecuteGraphSave coordinates one generated object graph through one provider
// transaction. Generated descendants use their within-graph entry points;
// independent public/root saves remain isolated.
func (c *UserContext) ExecuteGraphSave(intent core.MutationIntent, work func() error) (err error) {
	if c.contextTransaction != nil {
		defer c.contextTransaction.recordSaveResult(&err)
		if err = c.contextTransaction.requireWritable(); err != nil {
			return err
		}
	}
	if err := intent.Validate(); err != nil {
		return err
	}
	// Generated child entities use their within-graph save entry point directly.
	// Every public/root save is serialized here, preventing an unrelated goroutine
	// from joining whichever transaction happens to be active on this context.
	parent := preserveRuntimeContextServices(c)
	if err := c.graphSaveGate.LockContext(parent); err != nil {
		return err
	}
	defer c.graphSaveGate.Unlock()
	return c.observeGraphSave(parent, func(ctx stdcontext.Context) error { return c.executeGraphSave(ctx, work, false) })
}

// ExecutePlannedGraphSave reviews the immutable, complete graph mutation plan
// before starting a provider transaction. Generated root Save methods should
// use this entry point once they can provide the full aggregate plan.
func (c *UserContext) ExecutePlannedGraphSave(plan *MutationPlan, work func() error) (err error) {
	if c.contextTransaction != nil {
		defer c.contextTransaction.recordSaveResult(&err)
		if err = c.contextTransaction.requireWritable(); err != nil {
			return err
		}
	}
	parent := preserveRuntimeContextServices(c)
	if err := c.graphSaveGate.LockContext(parent); err != nil {
		return err
	}
	defer c.graphSaveGate.Unlock()
	return c.observeGraphSave(parent, func(ctx stdcontext.Context) error { return c.executePlannedGraphSave(ctx, plan, work) })
}

func (c *UserContext) executePlannedGraphSave(ctx stdcontext.Context, plan *MutationPlan, work func() error) error {
	var reason *string
	if plan != nil {
		reason = &plan.AuditReason
	}
	intent, err := core.NewMutationIntent(reason)
	if err != nil {
		return err
	}
	return c.executePreparedGraphSave(ctx, intent, func() (*MutationPlan, error) { return plan, nil }, work)
}

// ExecutePreparedGraphSave gives generated root Save methods one governed
// lifecycle: capture a stable Fix time, run complete graph Checker/Fix and
// plan preparation, review the immutable plan, then begin the provider
// transaction. A denial therefore cannot begin a transaction or mutate a row.
func (c *UserContext) ExecutePreparedGraphSave(
	intent core.MutationIntent,
	prepare func() (*MutationPlan, error),
	work func() error,
) (err error) {
	if c.contextTransaction != nil {
		defer c.contextTransaction.recordSaveResult(&err)
		if err = c.contextTransaction.requireWritable(); err != nil {
			return err
		}
	}
	if err := intent.Validate(); err != nil {
		return err
	}
	if prepare == nil || work == nil {
		return fmt.Errorf("prepared graph save requires prepare and work callbacks")
	}
	parent := preserveRuntimeContextServices(c)
	if err := c.graphSaveGate.LockContext(parent); err != nil {
		return err
	}
	defer c.graphSaveGate.Unlock()
	return c.observeGraphSave(parent, func(ctx stdcontext.Context) error { return c.executePreparedGraphSave(ctx, intent, prepare, work) })
}

func (c *UserContext) executePreparedGraphSave(ctx stdcontext.Context, intent core.MutationIntent,
	prepare func() (*MutationPlan, error), work func() error) error {

	c.startGraphPreparation()
	transferred := false
	defer func() {
		if !transferred {
			c.finishGraphPreparation()
		}
	}()
	plan, err := prepare()
	if err != nil {
		c.graphSaveMu.Lock()
		state := c.preparedGraphSnapshot
		c.graphSaveMu.Unlock()
		rerenderGraphCheckerError(err, state)
		return err
	}
	if plan != nil {
		plan = cloneMutationPlan(plan)
		plan.AuditReason = intent.AuditReason()
		if err := validateLedgerComposition(plan.ledger); err != nil {
			return err
		}
		if c.contextTransaction != nil && plan.ledger != nil {
			c.contextTransaction.ledgers = append(c.contextTransaction.ledgers, plan.ledger)
		}
	}
	if err := c.sealPreparedPlan(plan); err != nil {
		return err
	}
	// A complete, explicit empty prepared plan is a no-op, not an UPDATE.
	// Keep the traversal callback behind a rejecting provider so a late child
	// mutation cannot silently escape the sealed empty plan.
	if plan != nil && len(plan.Operations) == 0 {
		if strings.TrimSpace(plan.RequestKey) == "" || strings.TrimSpace(plan.RootEntity) == "" {
			return &RuntimeError{Type: "MutationPolicy", Message: "mutation plan requires request key and root entity"}
		}
		return c.executeEmptyPreparedGraph(work)
	}
	snapshot, err := c.ReviewMutationPlan(plan)
	if err != nil {
		return err
	}
	if err := c.validatePreparedGraphViews(); err != nil {
		return err
	}
	c.graphSaveMu.Lock()
	c.activeMutationGovernance = snapshot
	c.graphSaveMu.Unlock()
	defer func() {
		c.graphSaveMu.Lock()
		c.activeMutationGovernance = nil
		c.graphSaveMu.Unlock()
	}()
	transferred = true
	return c.executeGraphSave(ctx, work, true)
}

func (c *UserContext) startGraphPreparation() {
	// BusinessClock is an application SPI. Do not call it while holding the
	// state mutex: it may panic or inspect Context diagnostics itself.
	now := c.BusinessTime()
	checkerMessages := c.captureCheckerMessages()
	c.graphSaveMu.Lock()
	c.graphFixTime = now
	c.currentFixEvidence = nil
	c.preparedGraphSnapshot = &preparedGraphSnapshot{assignments: make(map[string]core.EntityKey), metadata: clonePreparedMetadata(c), lineage: make(map[string]preparedGraphLineage)}
	c.preparedGraphSnapshot.checkerMessages = checkerMessages
	c.graphSaveMu.Unlock()
}

func (c *UserContext) finishGraphPreparation() {
	c.graphSaveMu.Lock()
	state := c.preparedGraphSnapshot
	c.graphFixTime = time.Time{}
	c.lastFixEvidence = append([]FixEvidence(nil), c.currentFixEvidence...)
	c.currentFixEvidence = nil
	c.preparedGraphSnapshot = nil
	c.graphSaveMu.Unlock()
	if state != nil && !state.contextFixCommitted {
		for index := len(state.contextFixUndo) - 1; index >= 0; index-- {
			state.contextFixUndo[index]()
		}
	}
}

func (c *UserContext) observeGraphSave(parent stdcontext.Context, work func(stdcontext.Context) error) (err error) {
	operationContext, operation := StartRuntimeOperation(parent, c.RuntimeTelemetry(), NewRuntimeOperation("mutation", "graph.save", nil))
	completed := false
	defer func() {
		switch {
		case err != nil:
			FailRuntimeOperation(operation, err)
		case !completed:
			operation.Failure("graph_interrupted")
		default:
			operation.Success(nil)
		}
	}()
	err = work(operationContext)
	completed = true
	return err
}

func (c *UserContext) executeGraphSave(operationContext stdcontext.Context, work func() error, preparationStarted bool) (err error) {
	transactionOwnsPreparation := false
	defer func() {
		// Begin may return an error or panic before the transaction cleanup is
		// installed. Preparation still belongs to this invocation in either case.
		if preparationStarted && !transactionOwnsPreparation {
			c.finishGraphPreparation()
		}
	}()
	c.graphSaveMu.Lock()
	provider := c.resources["dataService"]
	originalIDGenerator, hadIDGenerator := c.resources["idGenerator"]
	guard := newPreparedProviderGuard(c, c.preparedGraphSnapshot)
	c.graphSaveMu.Unlock()
	if guard != nil && !guard.metadataUnchanged() {
		return preparedMutationChanged(guard.state.plan.RootEntity, "metadata")
	}
	scope := c.contextTransaction
	transaction, err := graphTransaction(operationContext, scope, provider)
	if err != nil {
		return err
	}
	// The carrier follows the actual transaction instead of rewriting c.Context.
	transaction = bindGraphTelemetryTransaction(transaction, operationContext, guard)
	transactionFinished := false
	// Own the returned transaction before invoking another customer callback.
	// Clock capture can panic before any active-graph fields have been installed.
	transactionOwnsPreparation = true
	defer func() {
		if !transactionFinished {
			// A business/provider panic must roll back and release the shared save
			// gate without a cleanup panic replacing the original panic.
			func() {
				defer func() { _ = recover() }()
				if guard != nil {
					_ = guard.finishWork(operationContext, preparedIncomplete(guard.state.plan.RootEntity))
				}
				if scope != nil {
					scope.enlistGraph(c)
					return
				}
				_ = transaction.Rollback(operationContext)
				for index := len(c.graphRollbackActions) - 1; index >= 0; index-- {
					c.graphRollbackActions[index]()
				}
			}()
		}
		c.graphSaveMu.Lock()
		c.resources["dataService"] = provider
		c.restoreGraphResource("idGenerator", originalIDGenerator, hadIDGenerator)
		c.graphSaveActive = false
		c.graphCommitActions = nil
		c.graphReadbackActions = nil
		c.graphRollbackActions = nil
		c.graphSaveMu.Unlock()
		c.finishGraphPreparation()
	}()
	var now time.Time
	if !preparationStarted {
		now = c.BusinessTime()
	}
	c.graphSaveMu.Lock()
	c.graphSaveActive = true
	c.graphCommitActions = nil
	c.graphReadbackActions = nil
	c.graphRollbackActions = nil
	if !preparationStarted {
		c.graphFixTime = now
		c.currentFixEvidence = nil
	}
	c.resources["dataService"] = transaction
	if _, ok := transaction.(interface{ GenerateId(string) (uint64, error) }); ok {
		c.resources["idGenerator"] = transaction
	}
	c.graphSaveMu.Unlock()

	err = work()
	if guard != nil {
		err = guard.finishWork(operationContext, err)
	}
	if scope != nil {
		if err == nil {
			for _, accept := range c.graphReadbackActions {
				accept()
			}
		}
		scope.enlistGraph(c)
		transactionFinished = true
		return err
	}
	committed := false
	if err == nil {
		err = transaction.Commit(operationContext)
		var afterCommit *data_service.MutationCommittedError
		committed = err == nil || errors.As(err, &afterCommit)
	}
	if !committed {
		rollbackErr := transaction.Rollback(operationContext)
		transactionFinished = true
		for index := len(c.graphRollbackActions) - 1; index >= 0; index-- {
			c.graphRollbackActions[index]()
		}
		if rollbackErr != nil {
			err = fmt.Errorf("graph save failed: %w; rollback failed: %v", err, rollbackErr)
		}
		return err
	}
	transactionFinished = true
	c.graphSaveMu.Lock()
	if state := c.preparedGraphSnapshot; state != nil {
		state.contextFixCommitted = true
	}
	c.graphSaveMu.Unlock()
	for _, action := range c.graphCommitActions {
		if actionErr := action(); actionErr != nil && err == nil {
			err = &GraphCommittedError{Cause: actionErr}
		}
	}

	return err
}

func (c *UserContext) RecordFixEvidence(evidence FixEvidence) error {
	normalized := strings.ToLower(evidence.SourceLabel)
	if evidence.EntityType == "" || evidence.ModelPath == "" || evidence.SourceLabel == "" ||
		(evidence.Source != FixEvidenceClock && evidence.Source != FixEvidenceContext) ||
		strings.Contains(normalized, "authorization") || strings.Contains(normalized, "cookie") || strings.Contains(normalized, "token=") {
		return fmt.Errorf("fix evidence must contain only safe framework provenance labels")
	}
	c.graphSaveMu.Lock()
	c.currentFixEvidence = append(c.currentFixEvidence, evidence)
	c.graphSaveMu.Unlock()
	return nil
}

func (c *UserContext) LastFixEvidence() []FixEvidence {
	c.graphSaveMu.Lock()
	defer c.graphSaveMu.Unlock()
	return append([]FixEvidence(nil), c.lastFixEvidence...)
}

// FixTime is captured once for an active graph save and otherwise reflects the
// current standalone mutation time.
func (c *UserContext) FixTime() time.Time {
	c.graphSaveMu.Lock()
	if c.graphSaveActive || c.preparedGraphSnapshot != nil || !c.graphFixTime.IsZero() {
		now := c.graphFixTime
		c.graphSaveMu.Unlock()
		return now
	}
	c.graphSaveMu.Unlock()
	return c.BusinessTime()
}

// SetBusinessClock replaces the context-owned clock. The provider is scoped to
// this UserContext; TeaQL deliberately has no process-global mutable clock.
func (c *UserContext) SetBusinessClock(clock BusinessClock) {
	if clock == nil {
		panic("business clock must not be nil")
	}
	c.businessClockMu.Lock()
	c.businessClock = clock
	c.businessClockMu.Unlock()
}

// WithBusinessClock installs a context-owned clock and returns the context for
// fluent assembly.
func (c *UserContext) WithBusinessClock(clock BusinessClock) *UserContext {
	c.SetBusinessClock(clock)
	return c
}

// BusinessTime returns the instant used by business logic.
func (c *UserContext) BusinessTime() time.Time {
	c.businessClockMu.RLock()
	clock := c.businessClock
	c.businessClockMu.RUnlock()
	if clock == nil {
		panic("business clock is not configured")
	}
	return clock.Now()
}

// BusinessDate derives a date from the same context-owned clock. The returned
// value is midnight in the business clock value's location.
func (c *UserContext) BusinessDate() time.Time {
	now := c.BusinessTime()
	year, month, day := now.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, now.Location())
}

func (c *UserContext) SetBusinessIDProfileFactory(factory BusinessIDProfileFactory) {
	if factory == nil {
		panic("business ID profile factory must not be nil")
	}
	c.businessIDProfileFactory = factory
}

func (c *UserContext) WithBusinessIDProfileFactory(factory BusinessIDProfileFactory) *UserContext {
	c.SetBusinessIDProfileFactory(factory)
	return c
}

func (c *UserContext) BusinessIDProfileFactory() BusinessIDProfileFactory {
	return c.businessIDProfileFactory
}

func (c *UserContext) SetBusinessIDKeyProvider(provider BusinessIDKeyProvider) {
	if provider == nil {
		panic("business ID key provider must not be nil")
	}
	c.businessIDKeyProvider = provider
}

func (c *UserContext) WithBusinessIDKeyProvider(provider BusinessIDKeyProvider) *UserContext {
	c.SetBusinessIDKeyProvider(provider)
	return c
}

func (c *UserContext) BusinessIDKeyProvider() BusinessIDKeyProvider {
	return c.businessIDKeyProvider
}

func (c *UserContext) SetBusinessIDService(service BusinessIDService) {
	if service == nil {
		panic("business ID service must not be nil")
	}
	c.businessIDService = service
}

func (c *UserContext) WithBusinessIDService(service BusinessIDService) *UserContext {
	c.SetBusinessIDService(service)
	return c
}

func (c *UserContext) EnsureBusinessID(definition core.BusinessIDDefinition, domainRootKey, aggregateType string, slot core.BusinessIDSlot) (core.BusinessIDValue, error) {
	if c.businessIDService == nil {
		return core.BusinessIDValue{}, fmt.Errorf("business ID service is not configured")
	}
	return c.businessIDService.EnsureBusinessID(c, definition, domainRootKey, aggregateType, slot)
}

func (c *UserContext) AfterGraphCommit(action func()) {
	c.graphSaveMu.Lock()
	defer c.graphSaveMu.Unlock()
	if !c.graphSaveActive {
		panic("no graph save is active")
	}
	c.graphCommitActions = append(c.graphCommitActions, func() error { action(); return nil })
}

// AcceptGraphReadback is for generated saves. An explicit transaction can
// use the new baseline after each successful save, while audit waits for commit.
func (c *UserContext) AcceptGraphReadback(action func()) {
	if c.contextTransaction == nil {
		c.AfterGraphCommit(action)
		return
	}
	c.graphSaveMu.Lock()
	defer c.graphSaveMu.Unlock()
	if !c.graphSaveActive {
		panic("no graph save is active")
	}
	c.graphReadbackActions = append(c.graphReadbackActions, action)
}

// InUserContextTransaction indicates that generated readbacks need a
// rollback checkpoint for their provisional ledger.
func (c *UserContext) InUserContextTransaction() bool {
	return c.contextTransaction != nil
}

func (c *UserContext) AfterGraphRollback(action func()) {
	c.graphSaveMu.Lock()
	defer c.graphSaveMu.Unlock()
	if !c.graphSaveActive {
		panic("no graph save is active")
	}
	c.graphRollbackActions = append(c.graphRollbackActions, action)
}

func (c *UserContext) SendEvent(event *RawAuditEvent) error {
	return c.sendEvent(c, event)
}

func (c *UserContext) sendEvent(context stdcontext.Context, event *RawAuditEvent) (err error) {
	if !event.governanceCaptured {
		event.MutationGovernance = c.CurrentMutationGovernance()
	}
	context, scope := StartRuntimeOperation(context, c.RuntimeTelemetry(), NewRuntimeOperation("audit", event.Entity+".event", map[string]RuntimeAttributeValue{
		"teaql.entity.type": event.Entity,
	}))
	_ = context
	defer func() {
		if err != nil {
			FailRuntimeOperation(scope, err)
			return
		}
		emitDiagnosticSafely(func() { c.logAuditEvent(event) })
		scope.Success(nil)
	}()
	if c.standardAuditSink != nil {
		if err = c.standardAuditSink.OnEvent(c, event); err != nil {
			return err
		}
	}
	if c.appAuditSink != nil {
		descriptor := c.Entity(event.Entity)
		var maskFields []string
		var maxLen *int
		if descriptor != nil {
			maskFields = make([]string, 0, len(descriptor.AuditMaskFlds))
			for _, field := range descriptor.AuditMaskFlds {
				canonical, mapErr := core.CanonicalLedgerField(descriptor, field)
				if mapErr != nil {
					return mapErr
				}
				maskFields = append(maskFields, canonical)
			}
			maxLen = descriptor.AuditValueMaxL
		}
		return c.appAuditSink.OnSafeEvent(c, event.BuildSafeEvent(maskFields, maxLen))
	}
	return nil
}

// EmitMutationAudit is deliberately discovered by mutation executors through a
// narrow interface. It keeps the standard sink owned by the initialized server
// context while still allowing an independent application sink.
func (c *UserContext) EmitMutationAudit(request data_service.MutationRequest, result *data_service.MutationResult) error {
	return c.emitMutationAudit(c, request, result)
}

func (c *UserContext) emitMutationAudit(context stdcontext.Context, request data_service.MutationRequest, result *data_service.MutationResult) error {
	event, err := c.captureMutationAudit(request, result)
	if err != nil || event == nil {
		return err
	}
	c.graphSaveMu.Lock()
	if c.graphSaveActive {
		c.graphCommitActions = append(c.graphCommitActions, func() error { return c.sendEvent(context, event) })
		c.graphSaveMu.Unlock()
		return nil
	}
	c.graphSaveMu.Unlock()
	if c.contextTransaction != nil && c.contextTransaction.isActive() {
		c.contextTransaction.deferAudit(func() error { return c.sendEvent(context, event) })
		return nil
	}
	return c.sendEvent(context, event)
}

// CaptureRuntimeMutationAudit is an internal provider SPI: its ticket type
// cannot be imported by a workspace. Capture actor and evidence now; the owning
// transaction, not shared Context state, schedules delivery after commit.
func (c *UserContext) CaptureRuntimeMutationAudit(capture *mutationaudit.Capture) error {
	if capture == nil {
		return fmt.Errorf("runtime mutation audit capture is required")
	}
	request, result := capture.Input()
	event, err := c.captureMutationAudit(request, result)
	if err != nil || event == nil {
		return err
	}
	capture.SetDelivery(func() error { return c.sendEvent(capture.Context(), event) })
	return nil
}

func (c *UserContext) captureMutationAudit(request data_service.MutationRequest, result *data_service.MutationResult) (*RawAuditEvent, error) {
	if result == nil || result.AffectedRows == 0 {
		return nil, nil
	}
	captured, captureErr := data_service.CaptureMutationRequest(request)
	if captureErr != nil {
		return nil, captureErr
	}
	request = captured
	var event *RawAuditEvent
	switch req := request.(type) {
	case *data_service.InsertMutation:
		values := make(core.Record, len(req.Cmd.Values)+len(result.GeneratedValues))
		for k, v := range req.Cmd.Values {
			values[k] = v
		}
		for k, v := range result.GeneratedValues {
			values[k] = v
		}
		event = Created(req.Cmd.Entity, values)
	case *data_service.UpdateMutation:
		fields := make([]string, 0, len(req.Cmd.Values))
		for k := range req.Cmd.Values {
			fields = append(fields, k)
		}
		oldValues := cloneRecord(req.Cmd.OldValues)
		values := cloneRecord(req.Cmd.Values)
		event = UpdatedWithOldValues(req.Cmd.Entity, values, &oldValues, values, fields)
		targetID := req.Cmd.Id
		event.TargetID = &targetID
	case *data_service.DeleteMutation:
		event = Deleted(req.Cmd.Entity, req.Cmd.Id, req.Cmd.ExpectedVersion)
	case *data_service.RecoverMutation:
		event = Recovered(req.Cmd.Entity, req.Cmd.Id, req.Cmd.ExpectedVersion)
	default:
		return nil, nil
	}
	event.TraceChain = core.CloneTraceNodes(request.TraceChain())
	event.AuditReason = request.Comment()
	event.inheritedIntent = result.Metadata.InheritedIntent
	event.Actor = c.userIdentifier
	event.MutationGovernance = c.CurrentMutationGovernance()
	event.governanceCaptured = true
	if category, ok := c.GetResource("bootstrapCategory").(string); ok {
		event.Category = category
	}
	if err := c.canonicalizeAuditFields(event); err != nil {
		return nil, err
	}
	return event, nil
}

// GraphCommittedError means the database committed but an audit consumer failed.
// It must not be retried as an uncommitted mutation or cause a false rollback.
type GraphCommittedError = data_service.MutationCommittedError

func (c *UserContext) SetAppAuditEventSink(sink AppAuditEventSink) { c.appAuditSink = sink }
func (c *UserContext) WithAppAuditEventSink(sink AppAuditEventSink) *UserContext {
	c.SetAppAuditEventSink(sink)
	return c
}

func (c *UserContext) setStandardAuditEventSink(sink RawAuditEventSink) { c.standardAuditSink = sink }

// --- Autogenerated Parity Methods ---
func (c *UserContext) CheckAndFixRecord(args ...any) {
	if len(args) == 1 {
		if input, ok := args[0].(*CheckAndFixInput); ok {
			_ = c.checkAndFix(input)
		}
	}
}

func (c *UserContext) CheckAndFixRecordAt(args ...any) {
	// TODO: invoke checker registry
}

func (c *UserContext) ClearInStore(args ...any) any {
	return nil
}

func (c *UserContext) ClearRequestPolicy(args ...any) any {
	c.requestPolicy = nil
	return c
}

func (c *UserContext) ClearSqlLogs(args ...any) any {
	return nil
}

func (c *UserContext) DataServiceInternal(args ...any) any {
	return nil
}

func (c *UserContext) DisableSqlLog(args ...any) any {
	c.querySQLLogEnabled = false
	c.mutationSQLLogEnabled = false
	return nil
}

func (c *UserContext) DisableSelectSqlLog(args ...any) any {
	c.querySQLLogEnabled = false
	return c
}

func (c *UserContext) DisableMutationSqlLog(args ...any) any {
	c.mutationSQLLogEnabled = false
	return c
}

func (c *UserContext) QuerySqlLogEnabled() bool { return c.querySQLLogEnabled }

func (c *UserContext) MutationSqlLogEnabled() bool { return c.mutationSQLLogEnabled }

func (c *UserContext) EnableAllSqlLog(args ...any) any {
	c.querySQLLogEnabled = true
	c.mutationSQLLogEnabled = true
	return nil
}

func (c *UserContext) EnableMutationSqlLog(args ...any) any {
	c.mutationSQLLogEnabled = true
	return nil
}

func (c *UserContext) EnableSelectSqlLog(args ...any) any {
	c.querySQLLogEnabled = true
	return nil
}

func (c *UserContext) EntityDataService(args ...any) any {
	return nil
}

func (c *UserContext) EntityDataServiceBehavior(args ...any) any {
	return nil
}

func (c *UserContext) GetInStore(val any) any {
	return c.resources["get_in_store"]
}

func (c *UserContext) GetNamedResource(val any) any {
	return c.resources["get_named_resource"]
}

func (c *UserContext) HasChecker(args ...any) bool {
	return c.checkerRegistry != nil
}

func (c *UserContext) HasEntityDataService(args ...any) bool {
	return false
}

func (c *UserContext) InsertNamedResource(args ...any) any {
	return nil
}

func (c *UserContext) Language(args ...any) any {
	if value, ok := c.resources["locale"].(Locale); ok {
		return value
	}
	return LocaleEnglish
}

func (c *UserContext) Local(args ...any) any {
	return nil
}

func (c *UserContext) NextId(args ...any) any {
	return nil
}

func (c *UserContext) PutInStore(args ...any) any {
	return nil
}

func (c *UserContext) PutLocal(args ...any) any {
	return nil
}

func (c *UserContext) RecordMetadataLog(args ...any) {
	// TODO: forward to log buffer
}

func (c *UserContext) RecordSqlLog(args ...any) {
	// TODO: forward to log buffer
}

func (c *UserContext) RegisterExecutor(args ...any) any {
	return nil
}

func (c *UserContext) RemoveLocal(args ...any) any {
	return nil
}

func (c *UserContext) RequireEntity(args ...any) any {
	return nil
}

func (c *UserContext) RequireNamedResource(args ...any) any {
	return nil
}

func (c *UserContext) RequireResource(args ...any) any {
	return nil
}

func (c *UserContext) SetCheckerRegistry(val any) {
	if val == nil {
		c.checkerRegistry = nil
		return
	}
	registry, ok := val.(CheckerRegistry)
	if !ok {
		panic("checker registry must implement runtime.CheckerRegistry")
	}
	c.checkerRegistry = registry
}

func (c *UserContext) SetCustomEventSink(val any) {
	if sink, ok := val.(AppAuditEventSink); ok {
		c.SetAppAuditEventSink(sink)
	}
}

func (c *UserContext) SetEntityDataServiceBehaviorRegistry(val any) {
	c.resources["set_entity_data_service_behavior_registry"] = val
}

func (c *UserContext) SetEntityRegistry(val any) {
	c.resources["set_entity_registry"] = val
}

func (c *UserContext) SetEventSink(val any) {
	if sink, ok := val.(AppAuditEventSink); ok {
		c.SetAppAuditEventSink(sink)
	}
}

func (c *UserContext) SetLanguage(val any) {
	if code, ok := val.(string); ok {
		if err := c.SetLocaleCode(code); err != nil {
			panic(err)
		}
	}
}

func (c *UserContext) SetLanguageCode(val any) {
	if code, ok := val.(string); ok {
		if err := c.SetLocaleCode(code); err != nil {
			panic(err)
		}
	}
}

func (c *UserContext) SetLocaleCode(code string) error {
	locale, err := ParseLocale(code)
	if err != nil {
		return err
	}
	c.resources["locale"] = locale
	return nil
}
func (c *UserContext) InstallI18nCatalog(catalog *I18nCatalog) error {
	if catalog == nil {
		return fmt.Errorf("catalog is required")
	}
	c.resources["i18n_catalog"] = catalog
	return nil
}
func (c *UserContext) I18nCatalog() *I18nCatalog {
	if catalog, ok := c.resources["i18n_catalog"].(*I18nCatalog); ok {
		return catalog
	}
	return BuiltinI18nCatalog()
}

func (c *UserContext) SetMetadata(val any) {
	c.resources["set_metadata"] = val
}

func (c *UserContext) SetRequestPolicy(val any) {
	if val == nil {
		c.requestPolicy = nil
		return
	}
	policy, ok := val.(RequestPolicy)
	if !ok {
		panic("request policy must implement runtime.RequestPolicy")
	}
	c.requestPolicy = policy
}

func (c *UserContext) SetSqlLogOptions(val any) {
	c.resources["set_sql_log_options"] = val
}

func (c *UserContext) SetTimezone(val any) {
	c.resources["set_timezone"] = val
}

func (c *UserContext) SetTraceId(val any) {
	c.resources["set_trace_id"] = val
	c.resources["trace_id"] = val
}

func (c *UserContext) SetUserIdentifier(val any) {
	c.resources["set_user_identifier"] = val
	if value, ok := val.(string); ok {
		c.userIdentifier = value
		return
	}
	if val == nil {
		c.userIdentifier = ""
	}
}

func (c *UserContext) SetUserIdentifierOption(val any) {
	c.resources["set_user_identifier_option"] = val
}

func (c *UserContext) SqlLogOptions(args ...any) any {
	return nil
}

func (c *UserContext) SqlLogs(args ...any) any {
	return nil
}

func (c *UserContext) Timezone(args ...any) any {
	return nil
}

func (c *UserContext) TraceId(args ...any) any {
	return c.resources["trace_id"]
}

func (c *UserContext) TranslateCheckResults(args ...any) {
	if len(args) == 0 {
		return
	}
	results, ok := args[0].([]CheckResult)
	if !ok {
		return
	}
	c.translateCheckerResults(results, "", nil, plaintextLogsEnabled())
}

func (c *UserContext) UserIdentifier(args ...any) any {
	return c.userIdentifier
}

func (c *UserContext) WithCheckerRegistry(val any) *UserContext {
	c.SetCheckerRegistry(val)
	return c
}

func (c *UserContext) WithActiveRoot(root EntityReference) *UserContext {
	c.InsertResource("activeRoot", root)
	return c
}

func (c *UserContext) RequireActiveRoot(expectedType string) (EntityReference, error) {
	value := c.GetResource("activeRoot")
	root, ok := value.(EntityReference)
	if !ok {
		if pointer, pointerOK := value.(*EntityReference); pointerOK && pointer != nil {
			root, ok = *pointer, true
		}
	}
	if !ok {
		return EntityReference{}, &ContextRootError{Reason: "missing", ExpectedType: expectedType}
	}
	if root.Entity != expectedType {
		return EntityReference{}, &ContextRootError{Reason: "type_mismatch", ExpectedType: expectedType, ActiveRoot: &root}
	}
	// Zero is the unset identity sentinel, never an active persisted root.
	// Keep the full positive uint64 domain; provider-specific ranges are separate.
	if root.ID == 0 {
		return EntityReference{}, &ContextRootError{Reason: "invalid_id", ExpectedType: expectedType, ActiveRoot: &root}
	}
	return root, nil
}

// CheckAndFix runs the installed model checker against provider-independent
// mutation state. Generated save code calls this before ID allocation or I/O.
func (c *UserContext) CheckAndFix(input *CheckAndFixInput) error {
	if input == nil {
		return nil
	}
	// Only automatic Context assignments are staged here. Preserve the existing
	// public contract for application-owned business repairs on a rejected check.
	undo := c.captureInputContextFix(input)
	succeeded := false
	defer func() {
		if !succeeded {
			undo()
		}
	}()
	if err := c.checkAndFix(input); err != nil {
		return err
	}
	succeeded = true
	return nil
}

func (c *UserContext) checkAndFix(input *CheckAndFixInput) error {
	return c.checkAndFixWithReferences(input, nil)
}

func (c *UserContext) checkAndFixWithReferences(input *CheckAndFixInput, references *deferredReferenceState) error {
	var results []CheckResult
	checkerMessages := c.captureCheckerMessages()
	entity, operation := input.Entity, input.Operation
	if err := c.mapCheckerInput(input, true); err != nil {
		return checkerMappingError(entity, err)
	}
	input.contextFixEligible = c.contextFixEligible(input)
	undoContext := c.captureInputContextFix(input)
	beforeFix := core.CloneRecord(input.Values)
	allow := plaintextLogsEnabled()
	known := c.checkerKnownValues(entity, allow, input.Values, input.OldValues)
	if c.checkerRegistry != nil {
		if input.Now.IsZero() {
			input.Now = c.FixTime()
		}
		results = c.checkerRegistry.CheckAndFix(c, input)
	}
	// A configured Fix may repair inputs. Validate its final values, even when
	// the application intentionally supplies no model checker.
	validateFixedInput := func() error {
		if input.Entity != entity || input.Operation != operation {
			results = append(results, CheckResult{RuleID: "invalid_type", EntityType: entity,
				CanonicalLocation: Location(), Message: "Fix cannot change mutation identity or operation"})
			return nil
		}
		if err := c.mapCheckerInput(input, true); err != nil {
			return checkerMappingError(entity, err)
		}
		references.revalidate()
		results = append(results, c.checkFiniteFloatingValues(input)...)
		results = append(results, c.checkIntegralValues(input, references)...)
		results = append(results, c.checkBooleanValues(input, results)...)
		return nil
	}
	if err := validateFixedInput(); err != nil {
		return err
	}
	if len(results) != 0 {
		// A customer registry may reuse its result slice. Bind identity and
		// localize only our private error copy, never shared Checker state.
		results = append([]CheckResult(nil), results...)
		for i := range results {
			if strings.TrimSpace(results[i].EntityType) == "" {
				results[i].EntityType = entity
			}
		}
	}
	if len(results) != 0 {
		known = append(known, c.checkerKnownValues(entity, allow, input.Values, input.OldValues)...)
		bindNaturalCheckerOrigin(results, checkerMessages.model, entity)
		c.translateCheckerResults(results, entity, known, allow, checkerMessages)
	}
	if len(results) != 0 {
		return &RuntimeError{Type: "Check", CheckResults: results}
	}
	// A custom business repair may remove the last effective change. Recheck
	// without re-running Fix, including newly repaired business fields, and
	// discard only automatic Context assignments when no real intent remains.
	final := *input
	if input.changedFields != nil {
		final.changedFields = make(map[string]bool, len(input.changedFields))
		for field, changed := range input.changedFields {
			final.changedFields[field] = changed
		}
		for field, value := range input.Values {
			if before, known := beforeFix[field]; !known || !core.ExactValueEqual(before, value) {
				final.changedFields[field] = true
			}
		}
	}
	if !c.contextFixEligible(&final) {
		undoContext()
	}
	return nil
}

func (c *UserContext) WithCustomEventSink(val any) *UserContext {
	c.SetCustomEventSink(val)
	return c
}

func (c *UserContext) WithEntityDataServiceBehaviorRegistry(val any) *UserContext {
	c.resources["with_entity_data_service_behavior_registry"] = val
	return c
}

func (c *UserContext) WithEntityRegistry(val any) *UserContext {
	c.resources["with_entity_registry"] = val
	return c
}

func (c *UserContext) WithEventSink(val any) *UserContext {
	c.SetEventSink(val)
	return c
}

func (c *UserContext) WithLanguage(val any) *UserContext {
	c.SetLanguage(val)
	return c
}

func (c *UserContext) WithMetadata(val any) *UserContext {
	c.resources["with_metadata"] = val
	return c
}

func (c *UserContext) WithModule(val any) *UserContext {
	c.resources["with_module"] = val
	return c
}

func (c *UserContext) WithRequestPolicy(val any) *UserContext {
	c.SetRequestPolicy(val)
	return c
}

// WithTrustedTenant installs application-owned tenancy outside generated and
// federated request payloads.
func (c *UserContext) WithTrustedTenant(tenant string) *UserContext {
	if strings.TrimSpace(tenant) == "" {
		panic("trusted tenant is required")
	}
	c.InsertResource("trustedTenant", tenant)
	return c
}

func (c *UserContext) TrustedTenant() (string, error) {
	tenant, ok := c.GetResource("trustedTenant").(string)
	if !ok || strings.TrimSpace(tenant) == "" {
		return "", fmt.Errorf("trusted tenant is required")
	}
	return tenant, nil
}

// RuntimeReadiness verifies the same provider installed by generated startup.
// Generated startup owns schema creation; readiness then performs a real ping
// when the provider exposes PingContext.
func (c *UserContext) RuntimeReadiness() error {
	if c.Metadata == nil {
		return fmt.Errorf("metadata is required")
	}
	if c.requestPolicy == nil {
		return fmt.Errorf("request policy is required")
	}
	if _, err := c.TrustedTenant(); err != nil {
		return err
	}
	if c.GetResource("dataService") == nil {
		return fmt.Errorf("dataService is required")
	}
	if provider, ok := c.GetResource("db").(interface {
		PingContext(stdcontext.Context) error
	}); ok {
		if err := provider.PingContext(c); err != nil {
			return fmt.Errorf("provider readiness: %w", err)
		}
	}
	return nil
}

// PrepareQuery snapshots a request and applies trusted authorization exactly
// once before callers derive row and aggregate executions from it.
func (c *UserContext) PrepareQuery(query *core.SelectQuery) (*core.SelectQuery, error) {
	request, err := data_service.NewQueryRequest(query)
	if err != nil {
		return nil, err
	}
	prepared := request.Query
	if c.requestPolicy != nil {
		if err := c.requestPolicy.EnforceSelect(c, prepared); err != nil {
			return nil, err
		}
	}
	// Policies constrain data access, not the caller's captured business intent.
	intent, _ := request.Intent()
	comment, purpose := intent.Comment(), intent.Purpose()
	prepared.CommentText, prepared.PurposeText = &comment, &purpose
	return prepared, nil
}

func (c *UserContext) WithSqlLogOptions(val any) *UserContext {
	c.resources["with_sql_log_options"] = val
	return c
}

func (c *UserContext) WithTimezone(val any) *UserContext {
	c.resources["with_timezone"] = val
	return c
}

func (c *UserContext) WithTraceId(val any) *UserContext {
	c.resources["with_trace_id"] = val
	c.SetTraceId(val)
	return c
}

func (c *UserContext) WithUserIdentifier(val any) *UserContext {
	c.SetUserIdentifier(val)
	return c
}

func (c *UserContext) WithUserIdentifierOption(val any) *UserContext {
	c.resources["with_user_identifier_option"] = val
	return c
}

// ==========================================
// Context Attribute
// ==========================================
func (c *UserContext) PutAttribute(key string, value any) {
}

func (c *UserContext) GetAttribute(key string) any {
	return nil
}

// ==========================================
// Local Cache
// ==========================================
func (c *UserContext) PutToLocalCache(key string, value any, timeToLiveInSeconds ...int) {
	entry := localCacheEntry{value: value}
	if len(timeToLiveInSeconds) > 0 && timeToLiveInSeconds[0] > 0 {
		entry.expiresAt = time.Now().Add(time.Duration(timeToLiveInSeconds[0]) * time.Second)
	}
	processLocalCache.Store(key, entry)
}

func (c *UserContext) GetFromLocalCache(key string) any {
	value, ok := processLocalCache.Load(key)
	if !ok {
		return nil
	}
	entry := value.(localCacheEntry)
	if !entry.expiresAt.IsZero() && !time.Now().Before(entry.expiresAt) {
		processLocalCache.Delete(key)
		return nil
	}
	return entry.value
}

func (c *UserContext) RemoveFromLocalCache(key string) {
	processLocalCache.Delete(key)
}

// ==========================================
// Remote Cache
// ==========================================

type RemoteCacheProvider interface {
	PutToRemoteCache(context stdcontext.Context, key string, value any, timeToLiveInSeconds ...int)
	GetFromRemoteCache(context stdcontext.Context, key string) any
	RemoveFromRemoteCache(context stdcontext.Context, key string)
}

func (c *UserContext) PutToRemoteCache(key string, value any, timeToLiveInSeconds ...int) {
	if provider, ok := c.GetResource("RemoteCacheProvider").(RemoteCacheProvider); ok {
		provider.PutToRemoteCache(c.Context, key, value, timeToLiveInSeconds...)
	}
}

func (c *UserContext) GetFromRemoteCache(key string) any {
	if provider, ok := c.GetResource("RemoteCacheProvider").(RemoteCacheProvider); ok {
		return provider.GetFromRemoteCache(c.Context, key)
	}
	return nil
}

func (c *UserContext) RemoveFromRemoteCache(key string) {
	if provider, ok := c.GetResource("RemoteCacheProvider").(RemoteCacheProvider); ok {
		provider.RemoveFromRemoteCache(c.Context, key)
	}
}

// ==========================================
// Local Lock
// ==========================================
func (c *UserContext) TryLocalLock(key string, timeoutMillis int64, expireMillis int64) bool {
	if timeoutMillis < 0 {
		timeoutMillis = 0
	}
	deadline := time.Now().Add(time.Duration(timeoutMillis) * time.Millisecond)
	for {
		now := time.Now()
		processLocalLocks.Lock()
		entry, exists := processLocalLocks.entries[key]
		if !exists || (!entry.expiresAt.IsZero() && !now.Before(entry.expiresAt)) || entry.owner == c {
			expiresAt := time.Time{}
			if expireMillis > 0 {
				expiresAt = now.Add(time.Duration(expireMillis) * time.Millisecond)
			}
			processLocalLocks.entries[key] = localLockEntry{owner: c, expiresAt: expiresAt}
			processLocalLocks.Unlock()
			return true
		}
		processLocalLocks.Unlock()
		if timeoutMillis <= 0 || !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
}

func (c *UserContext) UnlockLocal(key string) {
	processLocalLocks.Lock()
	if entry, exists := processLocalLocks.entries[key]; exists && entry.owner == c {
		delete(processLocalLocks.entries, key)
	}
	processLocalLocks.Unlock()
}

// ==========================================
// Remote Lock
// ==========================================

type RemoteLockProvider interface {
	TryRemoteLock(context stdcontext.Context, key string, timeoutMillis int64, expireMillis int64) bool
	UnlockRemote(context stdcontext.Context, key string)
}

func (c *UserContext) TryRemoteLock(key string, timeoutMillis int64, expireMillis int64) bool {
	if provider, ok := c.GetResource("RemoteLockProvider").(RemoteLockProvider); ok {
		return provider.TryRemoteLock(c.Context, key, timeoutMillis, expireMillis)
	}
	return true
}

func (c *UserContext) UnlockRemote(key string) {
	if provider, ok := c.GetResource("RemoteLockProvider").(RemoteLockProvider); ok {
		provider.UnlockRemote(c.Context, key)
	}
}

func sqlRowSummary(metadata data_service.ExecutionMetadata) string {
	if metadata.ResultCount != nil {
		return fmt.Sprintf("%d rows returned", *metadata.ResultCount)
	}
	if metadata.AffectedRows != nil {
		return fmt.Sprintf("%d rows affected", *metadata.AffectedRows)
	}
	return ""
}

func graphTransaction(ctx stdcontext.Context, scope *contextTransaction, provider any) (data_service.Transaction, error) {
	if scope != nil {
		if err := scope.requireWritable(); err != nil {
			return nil, err
		}
		return scope.bound, nil
	}
	executor, ok := provider.(data_service.TransactionExecutor)
	if !ok {
		return nil, fmt.Errorf("configured dataService does not support graph transactions")
	}
	return executor.Begin(ctx)
}

func (c *UserContext) restoreGraphResource(name string, value any, present bool) {
	if present {
		c.resources[name] = value
		return
	}
	delete(c.resources, name)
}
