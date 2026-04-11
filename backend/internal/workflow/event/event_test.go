package event

import (
	"context"
	"testing"
	"time"
)

func TestNewEvent(t *testing.T) {
	event := NewEvent(EventExecutionStarted, "test_source")

	if event.ID == "" {
		t.Error("Expected event ID to be generated")
	}

	if event.Type != EventExecutionStarted {
		t.Errorf("Expected type %s, got %s", EventExecutionStarted, event.Type)
	}

	if event.Source != "test_source" {
		t.Errorf("Expected source test_source, got %s", event.Source)
	}

	if event.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}
}

func TestEvent_WithWorkflow(t *testing.T) {
	event := NewEvent(EventExecutionStarted, "test").
		WithWorkflow("wf-123")

	if event.WorkflowID != "wf-123" {
		t.Errorf("Expected workflow ID wf-123, got %s", event.WorkflowID)
	}
}

func TestEvent_WithExecution(t *testing.T) {
	event := NewEvent(EventExecutionStarted, "test").
		WithExecution("exec-123")

	if event.ExecutionID != "exec-123" {
		t.Errorf("Expected execution ID exec-123, got %s", event.ExecutionID)
	}
}

func TestEvent_WithNode(t *testing.T) {
	event := NewEvent(EventNodeStarted, "test").
		WithNode("node-123")

	if event.NodeID != "node-123" {
		t.Errorf("Expected node ID node-123, got %s", event.NodeID)
	}
}

func TestEvent_WithTask(t *testing.T) {
	event := NewEvent(EventTaskStarted, "test").
		WithTask("task-123")

	if event.TaskID != "task-123" {
		t.Errorf("Expected task ID task-123, got %s", event.TaskID)
	}
}

func TestEvent_WithWorker(t *testing.T) {
	event := NewEvent(EventWorkerRegistered, "test").
		WithWorker("worker-123")

	if event.WorkerID != "worker-123" {
		t.Errorf("Expected worker ID worker-123, got %s", event.WorkerID)
	}
}

func TestEvent_WithData(t *testing.T) {
	event := NewEvent(EventExecutionCompleted, "test").
		WithData("status", "success").
		WithData("duration_ms", 100)

	if event.Data["status"] != "success" {
		t.Errorf("Expected data status=success, got %v", event.Data["status"])
	}

	if event.Data["duration_ms"] != 100 {
		t.Errorf("Expected data duration_ms=100, got %v", event.Data["duration_ms"])
	}
}

func TestEvent_WithCorrelation(t *testing.T) {
	event := NewEvent(EventExecutionStarted, "test").
		WithCorrelation("corr-123")

	if event.CorrelationID != "corr-123" {
		t.Errorf("Expected correlation ID corr-123, got %s", event.CorrelationID)
	}
}

func TestEvent_WithParent(t *testing.T) {
	parentEvent := NewEvent(EventExecutionStarted, "test")
	childEvent := NewEvent(EventNodeStarted, "test").
		WithParent(parentEvent.ID)

	if childEvent.ParentID != parentEvent.ID {
		t.Errorf("Expected parent ID %s, got %s", parentEvent.ID, childEvent.ParentID)
	}
}

func TestMemoryEventBus_StartStop(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	ctx := context.Background()

	if err := bus.Start(ctx); err != nil {
		t.Fatalf("Failed to start event bus: %v", err)
	}

	if err := bus.Stop(); err != nil {
		t.Fatalf("Failed to stop event bus: %v", err)
	}
}

func TestMemoryEventBus_Publish(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	ctx := context.Background()

	if err := bus.Start(ctx); err != nil {
		t.Fatalf("Failed to start event bus: %v", err)
	}
	defer bus.Stop()

	event := NewEvent(EventExecutionStarted, "test").
		WithWorkflow("wf-123").
		WithData("test", "value")

	if err := bus.Publish(ctx, event); err != nil {
		t.Fatalf("Failed to publish event: %v", err)
	}

	// Verify event was stored
	retrieved, err := bus.GetEvent(ctx, event.ID)
	if err != nil {
		t.Fatalf("Failed to get event: %v", err)
	}

	if retrieved.ID != event.ID {
		t.Errorf("Expected event ID %s, got %s", event.ID, retrieved.ID)
	}
}

func TestMemoryEventBus_Subscribe(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	ctx := context.Background()

	if err := bus.Start(ctx); err != nil {
		t.Fatalf("Failed to start event bus: %v", err)
	}
	defer bus.Stop()

	received := make(chan *Event, 1)
	handler := func(ctx context.Context, event *Event) error {
		received <- event
		return nil
	}

	filters := EventFilters{
		Types: []EventType{EventExecutionStarted},
	}

	sub, err := bus.Subscribe(ctx, filters, handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}
	defer sub.Unsubscribe()

	// Publish matching event
	event := NewEvent(EventExecutionStarted, "test")
	if err := bus.Publish(ctx, event); err != nil {
		t.Fatalf("Failed to publish event: %v", err)
	}

	// Wait for event
	select {
	case evt := <-received:
		if evt.ID != event.ID {
			t.Errorf("Expected event ID %s, got %s", event.ID, evt.ID)
		}
	case <-time.After(time.Second):
		t.Error("Timeout waiting for event")
	}
}

func TestMemoryEventBus_ListEvents(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	ctx := context.Background()

	if err := bus.Start(ctx); err != nil {
		t.Fatalf("Failed to start event bus: %v", err)
	}
	defer bus.Stop()

	// Publish events
	for i := 0; i < 5; i++ {
		event := NewEvent(EventExecutionStarted, "test").
			WithWorkflow("wf-123")
		bus.Publish(ctx, event)
	}

	for i := 0; i < 3; i++ {
		event := NewEvent(EventExecutionCompleted, "test").
			WithWorkflow("wf-456")
		bus.Publish(ctx, event)
	}

	// List all events
	events, err := bus.ListEvents(ctx, EventFilters{})
	if err != nil {
		t.Fatalf("Failed to list events: %v", err)
	}

	if len(events) != 8 {
		t.Errorf("Expected 8 events, got %d", len(events))
	}

	// Filter by type
	events, err = bus.ListEvents(ctx, EventFilters{
		Types: []EventType{EventExecutionStarted},
	})
	if err != nil {
		t.Fatalf("Failed to list events: %v", err)
	}

	if len(events) != 5 {
		t.Errorf("Expected 5 started events, got %d", len(events))
	}

	// Filter by workflow ID
	events, err = bus.ListEvents(ctx, EventFilters{
		WorkflowID: "wf-123",
	})
	if err != nil {
		t.Fatalf("Failed to list events: %v", err)
	}

	if len(events) != 5 {
		t.Errorf("Expected 5 events for workflow wf-123, got %d", len(events))
	}
}

func TestEventFilters(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	ctx := context.Background()

	if err := bus.Start(ctx); err != nil {
		t.Fatalf("Failed to start event bus: %v", err)
	}
	defer bus.Stop()

	// Publish events at different times
	now := time.Now()

	event1 := NewEvent(EventExecutionStarted, "test")
	event1.Timestamp = now.Add(-time.Hour)
	bus.Publish(ctx, event1)

	event2 := NewEvent(EventExecutionCompleted, "test")
	event2.Timestamp = now
	bus.Publish(ctx, event2)

	// Filter by start time
	startTime := now.Add(-30 * time.Minute)
	events, err := bus.ListEvents(ctx, EventFilters{
		StartTime: &startTime,
	})
	if err != nil {
		t.Fatalf("Failed to list events: %v", err)
	}

	if len(events) != 1 {
		t.Errorf("Expected 1 event after start time, got %d", len(events))
	}

	// Filter by end time
	endTime := now.Add(-30 * time.Minute)
	events, err = bus.ListEvents(ctx, EventFilters{
		EndTime: &endTime,
	})
	if err != nil {
		t.Fatalf("Failed to list events: %v", err)
	}

	if len(events) != 1 {
		t.Errorf("Expected 1 event before end time, got %d", len(events))
	}

	// Filter with limit
	events, err = bus.ListEvents(ctx, EventFilters{
		Limit: 1,
	})
	if err != nil {
		t.Fatalf("Failed to list events: %v", err)
	}

	if len(events) != 1 {
		t.Errorf("Expected 1 event with limit, got %d", len(events))
	}
}

func TestAuditLogger_LogWorkflowChange(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	logger := NewAuditLogger(bus, nil)
	ctx := context.Background()

	bus.Start(ctx)
	defer bus.Stop()

	changes := map[string]interface{}{
		"name": map[string]string{"old": "Old Name", "new": "New Name"},
	}

	if err := logger.LogWorkflowChange(ctx, "update", "wf-123", "user-456", changes); err != nil {
		t.Fatalf("Failed to log workflow change: %v", err)
	}

	// Verify event was published
	events, _ := bus.ListEvents(ctx, EventFilters{
		Types: []EventType{EventWorkflowUpdated},
	})

	if len(events) != 1 {
		t.Errorf("Expected 1 workflow updated event, got %d", len(events))
	}
}

func TestAuditLogger_LogExecution(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	logger := NewAuditLogger(bus, nil)
	ctx := context.Background()

	bus.Start(ctx)
	defer bus.Stop()

	if err := logger.LogExecution(ctx, "exec-123", "wf-456", "completed", time.Second); err != nil {
		t.Fatalf("Failed to log execution: %v", err)
	}

	events, _ := bus.ListEvents(ctx, EventFilters{
		Types: []EventType{EventExecutionCompleted},
	})

	if len(events) != 1 {
		t.Errorf("Expected 1 execution completed event, got %d", len(events))
	}
}

func TestAuditLogger_LogSecurityEvent(t *testing.T) {
	bus := NewMemoryEventBus(nil)
	logger := NewAuditLogger(bus, nil)
	ctx := context.Background()

	bus.Start(ctx)
	defer bus.Stop()

	details := map[string]interface{}{
		"ip":        "192.168.1.1",
		"user_agent": "test-agent",
	}

	if err := logger.LogSecurityEvent(ctx, "unauthorized_access", "user-123", details); err != nil {
		t.Fatalf("Failed to log security event: %v", err)
	}

	events, _ := bus.ListEvents(ctx, EventFilters{})

	if len(events) != 1 {
		t.Errorf("Expected 1 security event, got %d", len(events))
	}
}
