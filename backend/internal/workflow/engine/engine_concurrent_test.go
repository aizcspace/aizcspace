// Package engine provides tests for concurrent workflow execution
package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// TestEngine_ConcurrentExecutions tests concurrent workflow executions
func TestEngine_ConcurrentExecutions(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = false
	engine := NewWorkflowEngine(config, nil)

	// Register executors
	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeDelay, NewDelayExecutor())

	workflow := &models.Workflow{
		ID:   "wf-concurrent",
		Name: "Concurrent Test Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
			{ID: "delay-1", Type: models.NodeTypeDelay, Config: map[string]interface{}{"ms": int64(50)}},
			{ID: "output-1", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "delay-1"},
			{ID: "e2", Source: "delay-1", Target: "output-1"},
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	numExecutions := 10
	var wg sync.WaitGroup
	errors := make(chan error, numExecutions)

	for i := 0; i < numExecutions; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			inputs := map[string]interface{}{"input": index}
			_, err := engine.ExecuteWorkflow(ctx, workflow, inputs)
			if err != nil {
				errors <- err
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	errorCount := 0
	for err := range errors {
		if err != nil {
			errorCount++
			t.Logf("Execution error: %v", err)
		}
	}

	if errorCount > 0 {
		t.Errorf("expected 0 errors, got %d", errorCount)
	}
}

// TestEngine_ConcurrentAsyncExecutions tests concurrent async executions
func TestEngine_ConcurrentAsyncExecutions(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Setup scheduler
	scheduler := NewInMemoryScheduler(nil)
	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	engine.SetScheduler(scheduler)

	// Track executions
	var executedCount int32
	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		atomic.AddInt32(&executedCount, 1)
		time.Sleep(10 * time.Millisecond)
		return nil
	})

	workflow := &models.Workflow{
		ID:     "wf-async-concurrent",
		Name:   "Async Concurrent Workflow",
		Nodes:  []models.Node{{ID: "node-1", Type: models.NodeTypeInput}},
		Edges:  []models.Edge{},
		Settings: models.DefaultWorkflowSettings(),
	}

	numExecutions := 20
	executionIDs := make([]string, numExecutions)

	// Start multiple async executions
	for i := 0; i < numExecutions; i++ {
		id, err := engine.ExecuteAsync(ctx, workflow, nil)
		if err != nil {
			t.Fatalf("failed to start execution %d: %v", i, err)
		}
		executionIDs[i] = id
	}

	// Wait for all executions to complete
	time.Sleep(500 * time.Millisecond)

	count := atomic.LoadInt32(&executedCount)
	if count != int32(numExecutions) {
		t.Errorf("expected %d executions, got %d", numExecutions, count)
	}
}

// TestEngine_MultipleEventHandlers tests multiple event handlers
func TestEngine_MultipleEventHandlers(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	var counter1, counter2 int32

	handler1 := func(event *WorkflowEvent) {
		atomic.AddInt32(&counter1, 1)
	}

	handler2 := func(event *WorkflowEvent) {
		atomic.AddInt32(&counter2, 1)
	}

	engine.RegisterEventHandler(handler1)
	engine.RegisterEventHandler(handler2)

	// Emit multiple events
	for i := 0; i < 5; i++ {
		event := &WorkflowEvent{
			Type:        EventExecutionStarted,
			ExecutionID: "test-exec",
			WorkflowID:  "test-wf",
		}
		engine.emitEvent(event)
	}

	time.Sleep(100 * time.Millisecond)

	c1 := atomic.LoadInt32(&counter1)
	c2 := atomic.LoadInt32(&counter2)

	if c1 != 5 {
		t.Errorf("expected handler1 to be called 5 times, got %d", c1)
	}

	if c2 != 5 {
		t.Errorf("expected handler2 to be called 5 times, got %d", c2)
	}
}

// TestEngine_ConcurrentCancel tests concurrent cancellations
func TestEngine_ConcurrentCancel(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Register delay executor
	delayExecutor := NewDelayExecutor()
	engine.RegisterNodeExecutor(models.NodeTypeDelay, delayExecutor)

	workflow := &models.Workflow{
		ID:   "wf-cancel-concurrent",
		Name: "Cancel Concurrent Workflow",
		Nodes: []models.Node{
			{ID: "delay-1", Type: models.NodeTypeDelay, Config: map[string]interface{}{"ms": int64(5000)}},
		},
		Edges: []models.Edge{},
		Settings: models.WorkflowSettings{
			DefaultTimeout: time.Hour,
		},
	}

	ctx := context.Background()
	numExecutions := 5
	executionIDs := make([]string, numExecutions)

	// Start multiple executions
	for i := 0; i < numExecutions; i++ {
		id, err := engine.ExecuteAsync(ctx, workflow, nil)
		if err != nil {
			t.Fatalf("failed to start execution %d: %v", i, err)
		}
		executionIDs[i] = id
	}

	time.Sleep(50 * time.Millisecond)

	// Cancel all concurrently
	var wg sync.WaitGroup
	for _, id := range executionIDs {
		wg.Add(1)
		go func(execID string) {
			defer wg.Done()
			engine.CancelExecution(execID)
		}(id)
	}

	wg.Wait()
}

// TestEngine_WorkerPoolIntegration tests worker pool integration
func TestEngine_WorkerPoolIntegration(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = false
	engine := NewWorkflowEngine(config, nil)

	// Create and start worker pool
	poolConfig := DefaultWorkerPoolConfig()
	poolConfig.NumWorkers = 5
	pool := NewWorkerPool(poolConfig, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start worker pool: %v", err)
	}
	defer pool.Stop()

	engine.SetWorkerPool(pool)

	// Register executors
	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())

	workflow := &models.Workflow{
		ID:   "wf-worker-pool",
		Name: "Worker Pool Test Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
			{ID: "output-1", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "output-1"},
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	result, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}
}

// TestEngine_StateManagerIntegration tests state manager integration
func TestEngine_StateManagerIntegration(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = true
	engine := NewWorkflowEngine(config, nil)

	// Create a mock state store
	mockStore := &mockStateStore{
		snapshots: make(map[string]*models.ExecutionSnapshot),
	}
	stateManager := models.NewStateManager(mockStore)
	engine.SetStateManager(stateManager)

	// Register executors
	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())

	workflow := &models.Workflow{
		ID:   "wf-state-test",
		Name: "State Test Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
			{ID: "output-1", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "output-1"},
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	ctx := context.Background()
	result, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}
}

// mockStateStore is a mock implementation of StateStore for testing
type mockStateStore struct {
	snapshots map[string]*models.ExecutionSnapshot
	mu        sync.RWMutex
}

func (m *mockStateStore) SaveSnapshot(ctx interface{}, snapshot *models.ExecutionSnapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.snapshots[snapshot.ExecutionID] = snapshot
	return nil
}

func (m *mockStateStore) LoadSnapshot(ctx interface{}, executionID string) (*models.ExecutionSnapshot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	snapshot, ok := m.snapshots[executionID]
	if !ok {
		return nil, nil
	}
	return snapshot, nil
}

func (m *mockStateStore) DeleteSnapshot(ctx interface{}, executionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.snapshots, executionID)
	return nil
}

func (m *mockStateStore) ListSnapshots(ctx interface{}, workflowID string) ([]*models.ExecutionSnapshot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []*models.ExecutionSnapshot
	for _, snapshot := range m.snapshots {
		if workflowID == "" || snapshot.WorkflowID == workflowID {
			result = append(result, snapshot)
		}
	}
	return result, nil
}

// TestEngine_ExecutionWithComplexWorkflow tests execution with a complex workflow
func TestEngine_ExecutionWithComplexWorkflow(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = false
	engine := NewWorkflowEngine(config, nil)

	// Register all needed executors
	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeTransform, NewTransformExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeCondition, NewConditionExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeLoop, NewLoopExecutor())

	// Create a complex workflow with multiple branches
	workflow := &models.Workflow{
		ID:   "wf-complex",
		Name: "Complex Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput, Config: map[string]interface{}{"input_name": "data"}},
			{ID: "transform-1", Type: models.NodeTypeTransform, Config: map[string]interface{}{"expression": "process"}},
			{ID: "condition-1", Type: models.NodeTypeCondition, Config: map[string]interface{}{"expression": "true"}},
			{ID: "loop-1", Type: models.NodeTypeLoop, Config: map[string]interface{}{"items": []interface{}{"a", "b", "c"}}},
			{ID: "output-1", Type: models.NodeTypeOutput, Config: map[string]interface{}{"output_name": "result"}},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "transform-1"},
			{ID: "e2", Source: "transform-1", Target: "condition-1"},
			{ID: "e3", Source: "condition-1", Target: "loop-1"},
			{ID: "e4", Source: "loop-1", Target: "output-1"},
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	ctx := context.Background()
	inputs := map[string]interface{}{"data": "test data"}

	result, err := engine.ExecuteWorkflow(ctx, workflow, inputs)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}

	if !result.Success {
		t.Error("expected success")
	}
}

// TestEngine_ExecutionWithCycleDetection tests workflow with cycle detection
func TestEngine_ExecutionWithCycleDetection(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Create a workflow with a cycle
	workflow := &models.Workflow{
		ID:   "wf-cycle",
		Name: "Cycle Workflow",
		Nodes: []models.Node{
			{ID: "node-a", Type: models.NodeTypeInput},
			{ID: "node-b", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "node-a", Target: "node-b"},
			{ID: "e2", Source: "node-b", Target: "node-a"}, // Creates cycle
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	ctx := context.Background()
	_, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err == nil {
		t.Error("expected error for workflow with cycle")
	}
}

// TestEngine_ExecutionWithDisconnectedNodes tests workflow with disconnected nodes
func TestEngine_ExecutionWithDisconnectedNodes(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = false
	engine := NewWorkflowEngine(config, nil)

	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())

	// Create a workflow with disconnected nodes
	workflow := &models.Workflow{
		ID:   "wf-disconnected",
		Name: "Disconnected Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
			{ID: "output-1", Type: models.NodeTypeOutput},
			{ID: "disconnected-1", Type: models.NodeTypeInput}, // Disconnected
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "output-1"},
			// disconnected-1 has no edges
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	ctx := context.Background()
	result, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}
}

// TestEngine_ExecutionWithEmptyWorkflow tests execution with empty workflow
func TestEngine_ExecutionWithEmptyWorkflow(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	workflow := &models.Workflow{
		ID:       "wf-empty",
		Name:     "Empty Workflow",
		Nodes:    []models.Node{},
		Edges:    []models.Edge{},
		Settings: models.DefaultWorkflowSettings(),
	}

	ctx := context.Background()
	_, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err == nil {
		t.Error("expected error for empty workflow")
	}
}

// TestEngine_ExecutionStressTest stress tests the engine
func TestEngine_ExecutionStressTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping stress test in short mode")
	}

	config := DefaultEngineConfig()
	config.EnablePersistence = false
	engine := NewWorkflowEngine(config, nil)

	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())

	workflow := &models.Workflow{
		ID:   "wf-stress",
		Name: "Stress Test Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
			{ID: "output-1", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "output-1"},
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	numExecutions := 100
	var wg sync.WaitGroup
	errorCount := int32(0)

	for i := 0; i < numExecutions; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			_, err := engine.ExecuteWorkflow(ctx, workflow, nil)
			if err != nil {
				atomic.AddInt32(&errorCount, 1)
			}
		}(i)
	}

	wg.Wait()

	if errorCount > 0 {
		t.Errorf("expected 0 errors in stress test, got %d", errorCount)
	}
}
