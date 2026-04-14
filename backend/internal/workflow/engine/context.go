// Package engine provides context management for workflow execution
package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// ContextManager manages execution contexts
type ContextManager struct {
	contexts      map[string]*models.ExecutionContext
	mu            sync.RWMutex
	maxContexts   int
	ttl           time.Duration
	cleanupTicker *time.Ticker
	stopChan      chan struct{}
	logger        *slog.Logger
}

// ContextManagerConfig holds context manager configuration
type ContextManagerConfig struct {
	MaxContexts     int
	TTL             time.Duration
	CleanupInterval time.Duration
}

// DefaultContextManagerConfig returns default configuration
func DefaultContextManagerConfig() ContextManagerConfig {
	return ContextManagerConfig{
		MaxContexts:     1000,
		TTL:             time.Hour * 24,
		CleanupInterval: time.Minute * 10,
	}
}

// NewContextManager creates a new context manager
func NewContextManager(config ContextManagerConfig, logger *slog.Logger) *ContextManager {
	if logger == nil {
		logger = slog.Default()
	}

	cm := &ContextManager{
		contexts:      make(map[string]*models.ExecutionContext),
		maxContexts:   config.MaxContexts,
		ttl:           config.TTL,
		cleanupTicker: time.NewTicker(config.CleanupInterval),
		stopChan:      make(chan struct{}),
		logger:        logger,
	}

	go cm.cleanupLoop()
	return cm
}

// Stop stops the context manager
func (cm *ContextManager) Stop() {
	close(cm.stopChan)
	cm.cleanupTicker.Stop()
}

// CreateContext creates a new execution context
func (cm *ContextManager) CreateContext(executionID, workflowID string, inputs map[string]interface{}, settings models.WorkflowSettings) (*models.ExecutionContext, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Check if we've reached max contexts
	if len(cm.contexts) >= cm.maxContexts {
		return nil, fmt.Errorf("maximum number of contexts reached")
	}

	ctx := models.NewExecutionContext(executionID, workflowID, inputs, settings)
	cm.contexts[executionID] = ctx

	cm.logger.Debug("Created execution context", "execution_id", executionID)
	return ctx, nil
}

// GetContext gets an execution context by ID
func (cm *ContextManager) GetContext(executionID string) (*models.ExecutionContext, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	ctx, ok := cm.contexts[executionID]
	return ctx, ok
}

// UpdateContext updates an execution context
func (cm *ContextManager) UpdateContext(executionID string, updater func(*models.ExecutionContext) error) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	ctx, ok := cm.contexts[executionID]
	if !ok {
		return fmt.Errorf("context not found: %s", executionID)
	}

	return updater(ctx)
}

// RemoveContext removes an execution context
func (cm *ContextManager) RemoveContext(executionID string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	delete(cm.contexts, executionID)
	cm.logger.Debug("Removed execution context", "execution_id", executionID)
}

// ListContexts lists all active contexts
func (cm *ContextManager) ListContexts() []string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	ids := make([]string, 0, len(cm.contexts))
	for id := range cm.contexts {
		ids = append(ids, id)
	}
	return ids
}

// cleanupLoop periodically cleans up expired contexts
func (cm *ContextManager) cleanupLoop() {
	for {
		select {
		case <-cm.cleanupTicker.C:
			cm.cleanup()
		case <-cm.stopChan:
			return
		}
	}
}

// cleanup removes expired contexts
func (cm *ContextManager) cleanup() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	now := time.Now()
	expired := make([]string, 0)

	for id, ctx := range cm.contexts {
		// Check if context has been running too long
		if now.Sub(ctx.StartedAt) > cm.ttl {
			expired = append(expired, id)
		}
	}

	for _, id := range expired {
		delete(cm.contexts, id)
		cm.logger.Debug("Cleaned up expired context", "execution_id", id)
	}

	if len(expired) > 0 {
		cm.logger.Info("Context cleanup completed", "removed", len(expired))
	}
}

// ContextStore persists execution contexts
type ContextStore interface {
	Save(ctx context.Context, snapshot *models.ExecutionSnapshot) error
	Load(ctx context.Context, executionID string) (*models.ExecutionSnapshot, error)
	Delete(ctx context.Context, executionID string) error
	List(ctx context.Context, workflowID string) ([]*models.ExecutionSnapshot, error)
}

// PersistentContextManager extends ContextManager with persistence
type PersistentContextManager struct {
	*ContextManager
	store ContextStore
	mu    sync.RWMutex
}

// NewPersistentContextManager creates a new persistent context manager
func NewPersistentContextManager(config ContextManagerConfig, store ContextStore, logger *slog.Logger) *PersistentContextManager {
	return &PersistentContextManager{
		ContextManager: NewContextManager(config, logger),
		store:          store,
	}
}

// SaveContext saves a context to persistent storage
func (pcm *PersistentContextManager) SaveContext(ctx context.Context, executionID string) error {
	execCtx, ok := pcm.GetContext(executionID)
	if !ok {
		return fmt.Errorf("context not found: %s", executionID)
	}

	snapshot := execCtx.ToSnapshot()
	return pcm.store.Save(ctx, snapshot)
}

// RestoreContext restores a context from persistent storage
func (pcm *PersistentContextManager) RestoreContext(ctx context.Context, executionID string) (*models.ExecutionContext, error) {
	// Check if already in memory
	if execCtx, ok := pcm.GetContext(executionID); ok {
		return execCtx, nil
	}

	// Load from storage
	snapshot, err := pcm.store.Load(ctx, executionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load context: %w", err)
	}

	// Create new context from snapshot
	execCtx := models.NewExecutionContext(snapshot.ExecutionID, snapshot.WorkflowID, snapshot.Variables, models.WorkflowSettings{})
	if err := execCtx.FromSnapshot(snapshot); err != nil {
		return nil, fmt.Errorf("failed to restore context: %w", err)
	}

	// Store in memory
	pcm.mu.Lock()
	pcm.contexts[executionID] = execCtx
	pcm.mu.Unlock()

	return execCtx, nil
}

// ContextPropagator propagates context across execution boundaries
type ContextPropagator struct {
	carriers []ContextCarrier
	mu       sync.RWMutex
}

// ContextCarrier carries context across boundaries
type ContextCarrier interface {
	Get(key string) (string, bool)
	Set(key string, value string)
}

// NewContextPropagator creates a new context propagator
func NewContextPropagator() *ContextPropagator {
	return &ContextPropagator{
		carriers: make([]ContextCarrier, 0),
	}
}

// AddCarrier adds a carrier
func (cp *ContextPropagator) AddCarrier(carrier ContextCarrier) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	cp.carriers = append(cp.carriers, carrier)
}

// Propagate propagates context values
func (cp *ContextPropagator) Propagate(ctx context.Context) context.Context {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	// Extract values from carriers
	for _, carrier := range cp.carriers {
		if traceID, ok := carrier.Get("trace_id"); ok {
			ctx = context.WithValue(ctx, "trace_id", traceID)
		}
		if spanID, ok := carrier.Get("span_id"); ok {
			ctx = context.WithValue(ctx, "span_id", spanID)
		}
	}

	return ctx
}

// Inject injects context values into carriers
func (cp *ContextPropagator) Inject(ctx context.Context) {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	for _, carrier := range cp.carriers {
		if traceID, ok := ctx.Value("trace_id").(string); ok {
			carrier.Set("trace_id", traceID)
		}
		if spanID, ok := ctx.Value("span_id").(string); ok {
			carrier.Set("span_id", spanID)
		}
	}
}

// VariableResolver resolves variables in templates
type VariableResolver struct {
	context *models.ExecutionContext
}

// NewVariableResolver creates a new variable resolver
func NewVariableResolver(ctx *models.ExecutionContext) *VariableResolver {
	return &VariableResolver{context: ctx}
}

// Resolve resolves a variable reference
func (vr *VariableResolver) Resolve(ref string) (interface{}, error) {
	return vr.context.ResolveValue(ref)
}

var templateVarRegex = regexp.MustCompile(`\{\{\s*([^}]+)\s*\}\}`)

// ResolveTemplate resolves all variable references in a template
func (vr *VariableResolver) ResolveTemplate(template string) (string, error) {
	matches := templateVarRegex.FindAllStringSubmatchIndex(template, -1)
	if len(matches) == 0 {
		return template, nil
	}

	var result strings.Builder
	lastEnd := 0
	for _, match := range matches {
		fullStart, fullEnd := match[0], match[1]
		varStart, varEnd := match[2], match[3]

		result.WriteString(template[lastEnd:fullStart])
		ref := strings.TrimSpace(template[varStart:varEnd])
		resolved, err := vr.context.ResolveValue(ref)
		if err != nil {
			return "", fmt.Errorf("failed to resolve %q: %w", ref, err)
		}
		result.WriteString(fmt.Sprintf("%v", resolved))
		lastEnd = fullEnd
	}
	result.WriteString(template[lastEnd:])
	return result.String(), nil
}

// ResolveMap resolves variables in a map
func (vr *VariableResolver) ResolveMap(m map[string]interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{}, len(m))
	for k, v := range m {
		if str, ok := v.(string); ok {
			resolved, err := vr.Resolve(str)
			if err == nil {
				result[k] = resolved
			} else {
				result[k] = v
			}
		} else {
			result[k] = v
		}
	}
	return result, nil
}

// ExecutionTracer traces workflow execution
type ExecutionTracer struct {
	spans  []*TraceSpan
	mu     sync.RWMutex
	logger *slog.Logger
}

// TraceSpan represents a single trace span
type TraceSpan struct {
	ID        string
	ParentID  string
	Name      string
	StartTime time.Time
	EndTime   *time.Time
	Tags      map[string]string
	Logs      []TraceLog
}

// TraceLog represents a log entry in a trace
type TraceLog struct {
	Timestamp time.Time
	Fields    map[string]interface{}
}

// NewExecutionTracer creates a new execution tracer
func NewExecutionTracer(logger *slog.Logger) *ExecutionTracer {
	if logger == nil {
		logger = slog.Default()
	}
	return &ExecutionTracer{
		spans:  make([]*TraceSpan, 0),
		logger: logger,
	}
}

// StartSpan starts a new trace span
func (t *ExecutionTracer) StartSpan(name, parentID string) *TraceSpan {
	span := &TraceSpan{
		ID:        generateSpanID(),
		ParentID:  parentID,
		Name:      name,
		StartTime: time.Now(),
		Tags:      make(map[string]string),
		Logs:      make([]TraceLog, 0),
	}

	t.mu.Lock()
	t.spans = append(t.spans, span)
	t.mu.Unlock()

	return span
}

// FinishSpan finishes a trace span
func (t *ExecutionTracer) FinishSpan(span *TraceSpan) {
	now := time.Now()
	span.EndTime = &now
}

// AddTag adds a tag to a span
func (t *ExecutionTracer) AddTag(span *TraceSpan, key, value string) {
	span.Tags[key] = value
}

// Log adds a log entry to a span
func (t *ExecutionTracer) Log(span *TraceSpan, fields map[string]interface{}) {
	span.Logs = append(span.Logs, TraceLog{
		Timestamp: time.Now(),
		Fields:    fields,
	})
}

// GetSpans returns all spans (deep copy)
func (t *ExecutionTracer) GetSpans() []*TraceSpan {
	t.mu.RLock()
	defer t.mu.RUnlock()

	result := make([]*TraceSpan, len(t.spans))
	for i, span := range t.spans {
		// Deep copy the span
		newSpan := &TraceSpan{
			ID:        span.ID,
			ParentID:  span.ParentID,
			Name:      span.Name,
			StartTime: span.StartTime,
			Tags:      make(map[string]string, len(span.Tags)),
			Logs:      make([]TraceLog, len(span.Logs)),
		}
		if span.EndTime != nil {
			endTime := *span.EndTime
			newSpan.EndTime = &endTime
		}
		for k, v := range span.Tags {
			newSpan.Tags[k] = v
		}
		copy(newSpan.Logs, span.Logs)
		result[i] = newSpan
	}
	return result
}

// ToJSON exports traces to JSON
func (t *ExecutionTracer) ToJSON() ([]byte, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return json.Marshal(t.spans)
}

// generateSpanID generates a unique span ID
func generateSpanID() string {
	return fmt.Sprintf("span-%d", time.Now().UnixNano())
}
