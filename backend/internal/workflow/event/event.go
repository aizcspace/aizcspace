// Package event provides event system for workflow engine
// Supports event publishing, subscription, and audit logging
package event

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// EventBus defines the interface for event publishing and subscription
type EventBus interface {
	// Publish publishes an event
	Publish(ctx context.Context, event *Event) error
	// Subscribe subscribes to events with optional filters
	Subscribe(ctx context.Context, filters EventFilters, handler EventHandler) (Subscription, error)
	// GetEvent gets a specific event by ID
	GetEvent(ctx context.Context, eventID string) (*Event, error)
	// ListEvents lists events with filters
	ListEvents(ctx context.Context, filters EventFilters) ([]*Event, error)
	// Start starts the event bus
	Start(ctx context.Context) error
	// Stop stops the event bus
	Stop() error
}

// Event represents a workflow event
type Event struct {
	ID            string                 `json:"id"`
	Type          EventType              `json:"type"`
	Source        string                 `json:"source"`
	WorkflowID    string                 `json:"workflow_id,omitempty"`
	ExecutionID   string                 `json:"execution_id,omitempty"`
	NodeID        string                 `json:"node_id,omitempty"`
	TaskID        string                 `json:"task_id,omitempty"`
	WorkerID      string                 `json:"worker_id,omitempty"`
	Data          map[string]interface{} `json:"data,omitempty"`
	Timestamp     time.Time              `json:"timestamp"`
	CorrelationID string                 `json:"correlation_id,omitempty"`
	ParentID      string                 `json:"parent_id,omitempty"`
}

// EventType represents the type of event
type EventType string

// Workflow lifecycle events
const (
	EventWorkflowCreated     EventType = "workflow.created"
	EventWorkflowUpdated     EventType = "workflow.updated"
	EventWorkflowDeleted     EventType = "workflow.deleted"
	EventWorkflowTriggered   EventType = "workflow.triggered"
)

// Execution events
const (
	EventExecutionStarted   EventType = "execution.started"
	EventExecutionCompleted EventType = "execution.completed"
	EventExecutionFailed    EventType = "execution.failed"
	EventExecutionCancelled EventType = "execution.cancelled"
	EventExecutionPaused    EventType = "execution.paused"
	EventExecutionResumed   EventType = "execution.resumed"
)

// Node execution events
const (
	EventNodeStarted   EventType = "node.started"
	EventNodeCompleted EventType = "node.completed"
	EventNodeFailed    EventType = "node.failed"
	EventNodeRetrying  EventType = "node.retrying"
	EventNodeSkipped   EventType = "node.skipped"
)

// Task events
const (
	EventTaskScheduled  EventType = "task.scheduled"
	EventTaskStarted    EventType = "task.started"
	EventTaskCompleted  EventType = "task.completed"
	EventTaskFailed     EventType = "task.failed"
	EventTaskCancelled  EventType = "task.cancelled"
	EventTaskRetrying   EventType = "task.retrying"
)

// Worker events
const (
	EventWorkerRegistered   EventType = "worker.registered"
	EventWorkerUnregistered EventType = "worker.unregistered"
	EventWorkerHeartbeat    EventType = "worker.heartbeat"
	EventWorkerOffline      EventType = "worker.offline"
)

// System events
const (
	EventSystemError     EventType = "system.error"
	EventSystemWarning   EventType = "system.warning"
	EventSystemInfo      EventType = "system.info"
)

// EventHandler handles events
type EventHandler func(ctx context.Context, event *Event) error

// Subscription represents an event subscription
type Subscription interface {
	// Unsubscribe unsubscribes from events
	Unsubscribe() error
}

// EventFilters provides filtering options for event subscription
type EventFilters struct {
	Types       []EventType
	WorkflowID  string
	ExecutionID string
	NodeID      string
	WorkerID    string
	StartTime   *time.Time
	EndTime     *time.Time
	Limit       int
}

// NewEvent creates a new event
func NewEvent(eventType EventType, source string) *Event {
	return &Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Source:    source,
		Timestamp: time.Now(),
		Data:      make(map[string]interface{}),
	}
}

// WithWorkflow sets the workflow ID
func (e *Event) WithWorkflow(workflowID string) *Event {
	e.WorkflowID = workflowID
	return e
}

// WithExecution sets the execution ID
func (e *Event) WithExecution(executionID string) *Event {
	e.ExecutionID = executionID
	return e
}

// WithNode sets the node ID
func (e *Event) WithNode(nodeID string) *Event {
	e.NodeID = nodeID
	return e
}

// WithTask sets the task ID
func (e *Event) WithTask(taskID string) *Event {
	e.TaskID = taskID
	return e
}

// WithWorker sets the worker ID
func (e *Event) WithWorker(workerID string) *Event {
	e.WorkerID = workerID
	return e
}

// WithData adds data to the event
func (e *Event) WithData(key string, value interface{}) *Event {
	if e.Data == nil {
		e.Data = make(map[string]interface{})
	}
	e.Data[key] = value
	return e
}

// WithCorrelation sets the correlation ID
func (e *Event) WithCorrelation(correlationID string) *Event {
	e.CorrelationID = correlationID
	return e
}

// WithParent sets the parent event ID
func (e *Event) WithParent(parentID string) *Event {
	e.ParentID = parentID
	return e
}

// NATSEventBus implements EventBus using NATS JetStream
type NATSEventBus struct {
	nc           *nats.Conn
	js           jetstream.JetStream
	stream       jetstream.Stream
	subscribers  map[string]*nats.Subscription
	events       map[string]*Event
	mu           sync.RWMutex
	logger       *slog.Logger
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

// NATSEventBusConfig holds configuration for NATS event bus
type NATSEventBusConfig struct {
	NATSURL string
	Stream  string
}

// DefaultNATSEventBusConfig returns default configuration
func DefaultNATSEventBusConfig() NATSEventBusConfig {
	return NATSEventBusConfig{
		NATSURL: "nats://localhost:4222",
		Stream:  "WORKFLOW_EVENTS",
	}
}

// NewNATSEventBus creates a new NATS event bus
func NewNATSEventBus(config NATSEventBusConfig, logger *slog.Logger) *NATSEventBus {
	if logger == nil {
		logger = slog.Default()
	}

	return &NATSEventBus{
		subscribers: make(map[string]*nats.Subscription),
		events:      make(map[string]*Event),
		logger:      logger,
	}
}

// Connect establishes connection to NATS
func (b *NATSEventBus) Connect(ctx context.Context) error {
	config := DefaultNATSEventBusConfig()

	nc, err := nats.Connect(config.NATSURL)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	b.nc = nc

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return fmt.Errorf("failed to create JetStream: %w", err)
	}
	b.js = js

	// Create event stream
	stream, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name:      config.Stream,
		Subjects:  []string{"WORKFLOW.EVENT.*"},
		Retention: jetstream.InterestPolicy,
		MaxMsgs:   10000000,
		MaxAge:    time.Hour * 24 * 30, // 30 days
	})
	if err != nil {
		// Stream might already exist
		stream, err = js.Stream(ctx, config.Stream)
		if err != nil {
			return fmt.Errorf("failed to get/create stream: %w", err)
		}
	}
	b.stream = stream

	b.logger.Info("Event bus connected to NATS")
	return nil
}

// Start starts the event bus
func (b *NATSEventBus) Start(ctx context.Context) error {
	b.ctx, b.cancel = context.WithCancel(ctx)
	b.logger.Info("Event bus started")
	return nil
}

// Stop stops the event bus
func (b *NATSEventBus) Stop() error {
	if b.cancel != nil {
		b.cancel()
	}

	// Unsubscribe all subscribers
	b.mu.Lock()
	for _, sub := range b.subscribers {
		sub.Unsubscribe()
	}
	b.subscribers = make(map[string]*nats.Subscription)
	b.mu.Unlock()

	b.wg.Wait()

	if b.nc != nil {
		b.nc.Close()
	}

	b.logger.Info("Event bus stopped")
	return nil
}

// Publish publishes an event
func (b *NATSEventBus) Publish(ctx context.Context, event *Event) error {
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	// Serialize event
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Determine subject
	subject := fmt.Sprintf("WORKFLOW.EVENT.%s", event.Type)

	// Publish to NATS
	_, err = b.js.Publish(ctx, subject, data)
	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	// Store event locally for querying
	b.mu.Lock()
	b.events[event.ID] = event
	b.mu.Unlock()

	b.logger.Debug("Event published", "event_id", event.ID, "type", event.Type)
	return nil
}

// Subscribe subscribes to events with optional filters
func (b *NATSEventBus) Subscribe(ctx context.Context, filters EventFilters, handler EventHandler) (Subscription, error) {
	// Build subject filter
	subject := "WORKFLOW.EVENT.*"
	if len(filters.Types) == 1 {
		subject = fmt.Sprintf("WORKFLOW.EVENT.%s", filters.Types[0])
	}

	// Create subscription
	sub, err := b.nc.Subscribe(subject, func(msg *nats.Msg) {
		var event Event
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			b.logger.Error("Failed to unmarshal event", "error", err)
			return
		}

		// Apply filters
		if !b.matchesFilters(&event, filters) {
			return
		}

		// Call handler
		if err := handler(ctx, &event); err != nil {
			b.logger.Error("Event handler error", "error", err)
		}
	})

	if err != nil {
		return nil, fmt.Errorf("failed to subscribe: %w", err)
	}

	// Store subscription
	b.mu.Lock()
	b.subscribers[sub.Subject] = sub
	b.mu.Unlock()

	return &natsSubscription{sub: sub}, nil
}

// matchesFilters checks if an event matches the filters
func (b *NATSEventBus) matchesFilters(event *Event, filters EventFilters) bool {
	if filters.WorkflowID != "" && event.WorkflowID != filters.WorkflowID {
		return false
	}
	if filters.ExecutionID != "" && event.ExecutionID != filters.ExecutionID {
		return false
	}
	if filters.NodeID != "" && event.NodeID != filters.NodeID {
		return false
	}
	if filters.WorkerID != "" && event.WorkerID != filters.WorkerID {
		return false
	}
	if filters.StartTime != nil && event.Timestamp.Before(*filters.StartTime) {
		return false
	}
	if filters.EndTime != nil && event.Timestamp.After(*filters.EndTime) {
		return false
	}
	if len(filters.Types) > 0 {
		matched := false
		for _, t := range filters.Types {
			if event.Type == t {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// GetEvent gets a specific event by ID
func (b *NATSEventBus) GetEvent(ctx context.Context, eventID string) (*Event, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	event, ok := b.events[eventID]
	if !ok {
		return nil, fmt.Errorf("event not found: %s", eventID)
	}

	return event, nil
}

// ListEvents lists events with filters
func (b *NATSEventBus) ListEvents(ctx context.Context, filters EventFilters) ([]*Event, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	result := make([]*Event, 0)
	for _, event := range b.events {
		if b.matchesFilters(event, filters) {
			result = append(result, event)
		}
	}

	// Apply limit
	if filters.Limit > 0 && len(result) > filters.Limit {
		result = result[:filters.Limit]
	}

	return result, nil
}

// natsSubscription implements Subscription interface
type natsSubscription struct {
	sub *nats.Subscription
}

// Unsubscribe unsubscribes from events
func (s *natsSubscription) Unsubscribe() error {
	return s.sub.Unsubscribe()
}

// MemoryEventBus implements EventBus in memory (for testing/development)
type MemoryEventBus struct {
	subscribers map[string][]EventHandler
	events      map[string]*Event
	mu          sync.RWMutex
	logger      *slog.Logger
}

// NewMemoryEventBus creates a new in-memory event bus
func NewMemoryEventBus(logger *slog.Logger) *MemoryEventBus {
	if logger == nil {
		logger = slog.Default()
	}

	return &MemoryEventBus{
		subscribers: make(map[string][]EventHandler),
		events:      make(map[string]*Event),
		logger:      logger,
	}
}

// Start starts the memory event bus
func (b *MemoryEventBus) Start(ctx context.Context) error {
	b.logger.Info("Memory event bus started")
	return nil
}

// Stop stops the memory event bus
func (b *MemoryEventBus) Stop() error {
	b.logger.Info("Memory event bus stopped")
	return nil
}

// Publish publishes an event
func (b *MemoryEventBus) Publish(ctx context.Context, event *Event) error {
	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	// Store event
	b.mu.Lock()
	b.events[event.ID] = event
	b.mu.Unlock()

	// Notify subscribers
	b.mu.RLock()
	handlers := b.subscribers[string(event.Type)]
	b.mu.RUnlock()

	for _, handler := range handlers {
		go func(h EventHandler) {
			if err := h(ctx, event); err != nil {
				b.logger.Error("Event handler error", "error", err)
			}
		}(handler)
	}

	return nil
}

// Subscribe subscribes to events
func (b *MemoryEventBus) Subscribe(ctx context.Context, filters EventFilters, handler EventHandler) (Subscription, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Subscribe to all specified types
	for _, eventType := range filters.Types {
		b.subscribers[string(eventType)] = append(b.subscribers[string(eventType)], handler)
	}

	return &memorySubscription{}, nil
}

// GetEvent gets an event
func (b *MemoryEventBus) GetEvent(ctx context.Context, eventID string) (*Event, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	event, ok := b.events[eventID]
	if !ok {
		return nil, fmt.Errorf("event not found: %s", eventID)
	}

	return event, nil
}

// ListEvents lists events
func (b *MemoryEventBus) ListEvents(ctx context.Context, filters EventFilters) ([]*Event, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	result := make([]*Event, 0)
	for _, event := range b.events {
		if b.matchesFilters(event, filters) {
			result = append(result, event)
		}
	}

	// Apply limit
	if filters.Limit > 0 && len(result) > filters.Limit {
		result = result[:filters.Limit]
	}

	return result, nil
}

// matchesFilters checks if an event matches the filters
func (b *MemoryEventBus) matchesFilters(event *Event, filters EventFilters) bool {
	if filters.WorkflowID != "" && event.WorkflowID != filters.WorkflowID {
		return false
	}
	if filters.ExecutionID != "" && event.ExecutionID != filters.ExecutionID {
		return false
	}
	if filters.NodeID != "" && event.NodeID != filters.NodeID {
		return false
	}
	if filters.WorkerID != "" && event.WorkerID != filters.WorkerID {
		return false
	}
	if filters.StartTime != nil && event.Timestamp.Before(*filters.StartTime) {
		return false
	}
	if filters.EndTime != nil && event.Timestamp.After(*filters.EndTime) {
		return false
	}
	if len(filters.Types) > 0 {
		matched := false
		for _, t := range filters.Types {
			if event.Type == t {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// memorySubscription implements Subscription interface for memory bus
type memorySubscription struct{}

// Unsubscribe unsubscribes from events
func (s *memorySubscription) Unsubscribe() error {
	return nil
}

// AuditLogger provides audit logging capabilities
type AuditLogger struct {
	bus    EventBus
	logger *slog.Logger
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(bus EventBus, logger *slog.Logger) *AuditLogger {
	if logger == nil {
		logger = slog.Default()
	}

	return &AuditLogger{
		bus:    bus,
		logger: logger,
	}
}

// LogWorkflowChange logs a workflow change event
func (a *AuditLogger) LogWorkflowChange(ctx context.Context, action string, workflowID string, userID string, changes map[string]interface{}) error {
	event := NewEvent(EventWorkflowUpdated, "audit").
		WithWorkflow(workflowID).
		WithData("action", action).
		WithData("user_id", userID).
		WithData("changes", changes)

	return a.bus.Publish(ctx, event)
}

// LogExecution logs an execution event
func (a *AuditLogger) LogExecution(ctx context.Context, executionID string, workflowID string, status string, duration time.Duration) error {
	event := NewEvent(EventExecutionCompleted, "audit").
		WithExecution(executionID).
		WithWorkflow(workflowID).
		WithData("status", status).
		WithData("duration_ms", duration.Milliseconds())

	return a.bus.Publish(ctx, event)
}

// LogSecurityEvent logs a security-related event
func (a *AuditLogger) LogSecurityEvent(ctx context.Context, eventType string, userID string, details map[string]interface{}) error {
	event := NewEvent(EventType(eventType), "audit").
		WithData("user_id", userID).
		WithData("details", details)

	return a.bus.Publish(ctx, event)
}

// EventAggregator aggregates events for analytics
type EventAggregator struct {
	bus      EventBus
	metrics  map[string]interface{}
	mu       sync.RWMutex
	logger   *slog.Logger
}

// NewEventAggregator creates a new event aggregator
func NewEventAggregator(bus EventBus, logger *slog.Logger) *EventAggregator {
	if logger == nil {
		logger = slog.Default()
	}

	return &EventAggregator{
		bus:     bus,
		metrics: make(map[string]interface{}),
		logger:  logger,
	}
}

// Start starts the event aggregator
func (a *EventAggregator) Start(ctx context.Context) error {
	// Subscribe to all events
	filters := EventFilters{
		Types: []EventType{
			EventExecutionStarted,
			EventExecutionCompleted,
			EventExecutionFailed,
			EventTaskStarted,
			EventTaskCompleted,
			EventTaskFailed,
		},
	}

	_, err := a.bus.Subscribe(ctx, filters, a.handleEvent)
	if err != nil {
		return fmt.Errorf("failed to subscribe to events: %w", err)
	}

	return nil
}

// handleEvent processes events for aggregation
func (a *EventAggregator) handleEvent(ctx context.Context, event *Event) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	switch event.Type {
	case EventExecutionStarted:
		a.metrics["executions_started"] = a.metrics["executions_started"].(int) + 1
	case EventExecutionCompleted:
		a.metrics["executions_completed"] = a.metrics["executions_completed"].(int) + 1
	case EventExecutionFailed:
		a.metrics["executions_failed"] = a.metrics["executions_failed"].(int) + 1
	case EventTaskStarted:
		a.metrics["tasks_started"] = a.metrics["tasks_started"].(int) + 1
	case EventTaskCompleted:
		a.metrics["tasks_completed"] = a.metrics["tasks_completed"].(int) + 1
	case EventTaskFailed:
		a.metrics["tasks_failed"] = a.metrics["tasks_failed"].(int) + 1
	}

	return nil
}

// GetMetrics returns aggregated metrics
func (a *EventAggregator) GetMetrics() map[string]interface{} {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make(map[string]interface{})
	for k, v := range a.metrics {
		result[k] = v
	}
	return result
}
