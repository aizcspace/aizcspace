// Package engine provides tests for workflow engine execution
package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// TestEngine_ExecuteWorkflow_Success tests successful workflow execution
func TestEngine_ExecuteWorkflow_Success(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = false
	engine := NewWorkflowEngine(config, nil)

	// Register a simple input executor that returns the input value
	inputExecutor := NewInputExecutor()
	engine.RegisterNodeExecutor(models.NodeTypeInput, inputExecutor)

	// Register output executor
	outputExecutor := NewOutputExecutor()
	engine.RegisterNodeExecutor(models.NodeTypeOutput, outputExecutor)

	// Register transform executor
	transformExecutor := NewTransformExecutor()
	engine.RegisterNodeExecutor(models.NodeTypeTransform, transformExecutor)

	// Create a simple workflow: input -> transform -> output
	workflow := &models.Workflow{
		ID:   "wf-test-1",
		Name: "Test Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput, Config: map[string]interface{}{"input_name": "test_input"}},
			{ID: "transform-1", Type: models.NodeTypeTransform, Config: map[string]interface{}{"expression": "{{input-1.value}}"}},
			{ID: "output-1", Type: models.NodeTypeOutput, Config: map[string]interface{}{"output_name": "result"}},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "transform-1"},
			{ID: "e2", Source: "transform-1", Target: "output-1"},
		},
		Settings: models.DefaultWorkflowSettings(),
	}

	// Execute with test input
	inputs := map[string]interface{}{"test_input": "hello world"}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := engine.ExecuteWorkflow(ctx, workflow, inputs)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected result, got nil")
	}

	if !result.Success {
		t.Errorf("expected success to be true")
	}
}

// TestEngine_ExecuteWorkflow_InvalidWorkflow tests execution with invalid workflow
func TestEngine_ExecuteWorkflow_InvalidWorkflow(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Create an invalid workflow (no nodes)
	workflow := &models.Workflow{
		ID:     "wf-invalid",
		Name:   "Invalid Workflow",
		Nodes:  []models.Node{},
		Edges:  []models.Edge{},
		Settings: models.DefaultWorkflowSettings(),
	}

	ctx := context.Background()
	_, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err == nil {
		t.Error("expected error for invalid workflow, got nil")
	}
}

// TestEngine_ExecuteWorkflow_MissingExecutor tests execution with missing executor
func TestEngine_ExecuteWorkflow_MissingExecutor(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Don't register any executors
	settings := models.WorkflowSettings{
		MaxConcurrentRuns: 100,
		DefaultTimeout:    time.Minute,
		RetryPolicy: models.RetryPolicy{
			MaxRetries:  0, // No retries for faster test
			BackoffType: models.BackoffFixed,
			BaseDelay:   0,
		},
		ErrorStrategy: models.ErrorStrategyStop,
		Environment:   make(map[string]string),
	}

	workflow := &models.Workflow{
		ID:   "wf-missing-exec",
		Name: "Missing Executor Workflow",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
			{ID: "output-1", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "input-1", Target: "output-1"},
		},
		Settings: settings,
	}

	ctx := context.Background()
	result, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err == nil {
		t.Error("expected error for missing executor")
	}
	if result != nil && result.Success {
		t.Error("expected failure result")
	}
}

// TestEngine_ExecuteWorkflow_WithTimeout tests workflow execution timeout
func TestEngine_ExecuteWorkflow_WithTimeout(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = false
	engine := NewWorkflowEngine(config, nil)

	// Register a delay executor
	delayExecutor := NewDelayExecutor()
	engine.RegisterNodeExecutor(models.NodeTypeDelay, delayExecutor)

	// Create workflow with delay node
	workflow := &models.Workflow{
		ID:   "wf-timeout",
		Name: "Timeout Workflow",
		Nodes: []models.Node{
			{ID: "delay-1", Type: models.NodeTypeDelay, Config: map[string]interface{}{"ms": int64(5000)}},
		},
		Edges: []models.Edge{},
		Settings: models.WorkflowSettings{
			DefaultTimeout: 100 * time.Millisecond,
			RetryPolicy:    models.RetryPolicy{MaxRetries: 0},
			ErrorStrategy:  models.ErrorStrategyStop,
		},
	}

	ctx := context.Background()
	_, err := engine.ExecuteWorkflow(ctx, workflow, nil)
	if err == nil {
		t.Error("expected timeout error")
	}
}

// TestEngine_ExecuteAsync tests async workflow execution
func TestEngine_ExecuteAsync(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Create scheduler
	scheduler := NewInMemoryScheduler(nil)
	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	engine.SetScheduler(scheduler)

	// Register handler
	executed := false
	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		executed = true
		return nil
	})

	// Create workflow
	workflow := &models.Workflow{
		ID:     "wf-async",
		Name:   "Async Workflow",
		Nodes:  []models.Node{{ID: "node-1", Type: models.NodeTypeInput}},
		Edges:  []models.Edge{},
		Settings: models.DefaultWorkflowSettings(),
	}

	// Execute async
	executionID, err := engine.ExecuteAsync(ctx, workflow, nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if executionID == "" {
		t.Error("expected execution ID")
	}

	// Wait for execution
	time.Sleep(200 * time.Millisecond)

	if !executed {
		t.Error("expected handler to be executed")
	}
}

// TestEngine_ExecuteAsync_WithoutScheduler tests async execution without scheduler
func TestEngine_ExecuteAsync_WithoutScheduler(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Register executors
	engine.RegisterNodeExecutor(models.NodeTypeInput, NewInputExecutor())
	engine.RegisterNodeExecutor(models.NodeTypeOutput, NewOutputExecutor())

	workflow := &models.Workflow{
		ID:   "wf-async-no-scheduler",
		Name: "Async Workflow No Scheduler",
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
	executionID, err := engine.ExecuteAsync(ctx, workflow, nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if executionID == "" {
		t.Error("expected execution ID")
	}

	// Give it time to execute
	time.Sleep(100 * time.Millisecond)
}

// TestEngine_CancelExecution tests execution cancellation
func TestEngine_CancelExecution(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Register delay executor
	delayExecutor := NewDelayExecutor()
	engine.RegisterNodeExecutor(models.NodeTypeDelay, delayExecutor)

	// Create workflow with delay
	workflow := &models.Workflow{
		ID:   "wf-cancel",
		Name: "Cancel Workflow",
		Nodes: []models.Node{
			{ID: "delay-1", Type: models.NodeTypeDelay, Config: map[string]interface{}{"ms": int64(5000)}},
		},
		Edges: []models.Edge{},
		Settings: models.WorkflowSettings{
			DefaultTimeout: time.Hour,
		},
	}

	// Start execution in background
	ctx := context.Background()
	executionID, err := engine.ExecuteAsync(ctx, workflow, nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Give it time to start
	time.Sleep(50 * time.Millisecond)

	// Cancel execution
	err = engine.CancelExecution(executionID)
	if err != nil {
		t.Errorf("expected no error on cancel, got: %v", err)
	}

	// Cancel non-existent execution
	err = engine.CancelExecution("non-existent-id")
	if err == nil {
		t.Error("expected error for non-existent execution")
	}
}

// TestEngine_GetExecutionStatus tests getting execution status
func TestEngine_GetExecutionStatus(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Test getting status of non-existent execution
	_, err := engine.GetExecutionStatus("non-existent")
	if err == nil {
		t.Error("expected error for non-existent execution")
	}
}

// TestEngine_RegisterEventHandler tests event handler registration
func TestEngine_RegisterEventHandler(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	var receivedEvent *WorkflowEvent
	handler := func(event *WorkflowEvent) {
		receivedEvent = event
	}

	engine.RegisterEventHandler(handler)

	// Emit an event
	event := &WorkflowEvent{
		Type:        EventExecutionStarted,
		ExecutionID: "test-exec-id",
		WorkflowID:  "test-wf-id",
	}

	engine.emitEvent(event)

	// Give handler time to be called
	time.Sleep(50 * time.Millisecond)

	if receivedEvent == nil {
		t.Error("expected event to be received")
	}

	if receivedEvent.ExecutionID != "test-exec-id" {
		t.Errorf("expected execution ID 'test-exec-id', got '%s'", receivedEvent.ExecutionID)
	}
}

// TestEngine_buildNodeConfig tests node config building
func TestEngine_buildNodeConfig(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
		"test_var": "test_value",
	}, models.DefaultWorkflowSettings())

	node := &models.Node{
		ID:   "node-1",
		Type: models.NodeTypeTransform,
		Config: map[string]interface{}{
			"expression": "{{test_var}}",
			"static":     "value",
		},
	}

	result := engine.buildNodeConfig(node, execCtx)

	if result["static"] != "value" {
		t.Errorf("expected static value 'value', got '%v'", result["static"])
	}
}

// TestEngine_shouldExecuteNode tests node execution condition check
func TestEngine_shouldExecuteNode(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	workflow := &models.Workflow{
		ID: "wf-1",
		Nodes: []models.Node{
			{ID: "node-1", Type: models.NodeTypeInput},
			{ID: "node-2", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "node-1", Target: "node-2"},
		},
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	execCtx.Workflow = workflow

	// Test node without predecessors
	node1 := &models.Node{ID: "node-1", Type: models.NodeTypeInput}
	if !engine.shouldExecuteNode(node1, execCtx) {
		t.Error("expected node-1 to be executable (no predecessors)")
	}

	// Test node with uncompleted predecessor
	node2 := &models.Node{ID: "node-2", Type: models.NodeTypeOutput}
	if engine.shouldExecuteNode(node2, execCtx) {
		t.Error("expected node-2 to not be executable (predecessor not completed)")
	}

	// Mark node-1 as completed
	execCtx.SetNodeState("node-1", &models.NodeState{
		NodeID: "node-1",
		Status: models.ExecutionStatusCompleted,
	})

	if !engine.shouldExecuteNode(node2, execCtx) {
		t.Error("expected node-2 to be executable (predecessor completed)")
	}
}

// TestEngine_calculateRetryDelay tests retry delay calculation
func TestEngine_calculateRetryDelay(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	tests := []struct {
		name     string
		policy   models.RetryPolicy
		attempt  int
		expected time.Duration
	}{
		{
			name:     "fixed backoff",
			policy:   models.RetryPolicy{BackoffType: models.BackoffFixed, BaseDelay: time.Second},
			attempt:  3,
			expected: time.Second,
		},
		{
			name:     "linear backoff",
			policy:   models.RetryPolicy{BackoffType: models.BackoffLinear, BaseDelay: time.Second},
			attempt:  3,
			expected: 3 * time.Second,
		},
		{
			name:     "exponential backoff",
			policy:   models.RetryPolicy{BackoffType: models.BackoffExponential, BaseDelay: time.Second},
			attempt:  3,
			expected: 4 * time.Second,
		},
		{
			name:     "default backoff",
			policy:   models.RetryPolicy{BackoffType: "unknown", BaseDelay: time.Second},
			attempt:  1,
			expected: time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.calculateRetryDelay(tt.policy, tt.attempt)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestEngine_handleNodeError tests node error handling
func TestEngine_handleNodeError(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	settings := models.WorkflowSettings{
		RetryPolicy: models.RetryPolicy{
			MaxRetries:  2,
			BackoffType: models.BackoffFixed,
			BaseDelay:   time.Millisecond,
		},
		ErrorStrategy: models.ErrorStrategyStop,
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, settings)

	// Test retry handling
	node := &models.Node{ID: "node-1", Type: models.NodeTypeTransform}
	execCtx.SetNodeState("node-1", &models.NodeState{
		NodeID:     "node-1",
		Status:     models.ExecutionStatusFailed,
		RetryCount: 0,
	})

	result := models.NewExecutionFailure("node-1", "TEST_ERROR", "test error")
	handled, shouldRetry := engine.handleNodeError(execCtx, node, result)

	if !handled || !shouldRetry {
		t.Error("expected error to be handled with retry")
	}

	// Test max retries exceeded
	execCtx.SetNodeState("node-1", &models.NodeState{
		NodeID:     "node-1",
		Status:     models.ExecutionStatusFailed,
		RetryCount: 3,
	})

	handled, shouldRetry = engine.handleNodeError(execCtx, node, result)
	if handled || shouldRetry {
		t.Error("expected error not to be handled (max retries exceeded)")
	}

	// Test continue on error strategy
	settings.ErrorStrategy = models.ErrorStrategyContinue
	execCtx2 := models.NewExecutionContext("exec-2", "wf-1", nil, settings)
	execCtx2.SetNodeState("node-1", &models.NodeState{
		NodeID:     "node-1",
		Status:     models.ExecutionStatusFailed,
		RetryCount: 5,
	})

	handled, shouldRetry = engine.handleNodeError(execCtx2, node, result)
	if !handled || shouldRetry {
		t.Error("expected error to be handled without retry (continue strategy)")
	}
}

// TestEngine_buildFinalOutput tests final output building
func TestEngine_buildFinalOutput(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	workflow := &models.Workflow{
		ID: "wf-1",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
			{ID: "output-1", Type: models.NodeTypeOutput, Config: map[string]interface{}{"output_name": "final_result"}},
		},
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	execCtx.Workflow = workflow
	execCtx.SetNodeOutput("output-1", map[string]interface{}{"value": "test output"})

	output := engine.buildFinalOutput(execCtx)

	if output == nil {
		t.Fatal("expected output, got nil")
	}

	// Test with no output nodes - should return all node outputs
	workflow2 := &models.Workflow{
		ID: "wf-2",
		Nodes: []models.Node{
			{ID: "input-1", Type: models.NodeTypeInput},
		},
	}

	execCtx2 := models.NewExecutionContext("exec-2", "wf-2", nil, models.DefaultWorkflowSettings())
	execCtx2.Workflow = workflow2
	execCtx2.SetNodeOutput("input-1", "test value")

	output2 := engine.buildFinalOutput(execCtx2)
	if output2["input-1"] != "test value" {
		t.Errorf("expected output to contain input-1 value")
	}

	// Test with nil workflow
	execCtx3 := models.NewExecutionContext("exec-3", "wf-3", nil, models.DefaultWorkflowSettings())
	execCtx3.SetNodeOutput("node-1", "value-1")
	output3 := engine.buildFinalOutput(execCtx3)
	if output3["node-1"] != "value-1" {
		t.Error("expected output without workflow")
	}
}

// TestEngine_handleExecutionError tests execution error handling
func TestEngine_handleExecutionError(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	execution := &models.Execution{
		ID:         "exec-1",
		WorkflowID: "wf-1",
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	testErr := errors.New("test execution error")

	_, err := engine.handleExecutionError(execution, execCtx, testErr)
	if err == nil {
		t.Error("expected error to be returned")
	}

	if execCtx.Status != models.ExecutionStatusFailed {
		t.Errorf("expected status to be failed, got %s", execCtx.Status)
	}
}

// TestEngine_handleExecutionFailed tests failed execution handling
func TestEngine_handleExecutionFailed(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	execution := &models.Execution{
		ID:         "exec-1",
		WorkflowID: "wf-1",
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	execErr := models.NewExecutionError("node-1", "TEST_ERROR", "test error")

	result, err := engine.handleExecutionFailed(execution, execCtx, execErr)
	if err == nil {
		t.Error("expected error to be returned")
	}

	if result == nil {
		t.Fatal("expected result")
	}

	if result.Success {
		t.Error("expected result to be failure")
	}

	if execCtx.Status != models.ExecutionStatusFailed {
		t.Errorf("expected status to be failed, got %s", execCtx.Status)
	}
}

// TestEngine_handleExecutionCancelled tests cancelled execution handling
func TestEngine_handleExecutionCancelled(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	execution := &models.Execution{
		ID:         "exec-1",
		WorkflowID: "wf-1",
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	cancelErr := context.Canceled

	_, err := engine.handleExecutionCancelled(execution, execCtx, cancelErr)
	if err == nil {
		t.Error("expected error to be returned")
	}

	if execCtx.Status != models.ExecutionStatusCancelled {
		t.Errorf("expected status to be cancelled, got %s", execCtx.Status)
	}
}

// TestEngine_handleExecutionCompleted tests completed execution handling
func TestEngine_handleExecutionCompleted(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	execution := &models.Execution{
		ID:         "exec-1",
		WorkflowID: "wf-1",
	}

	workflow := &models.Workflow{
		ID: "wf-1",
		Nodes: []models.Node{
			{ID: "output-1", Type: models.NodeTypeOutput, Config: map[string]interface{}{"output_name": "result"}},
		},
	}

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())
	execCtx.Workflow = workflow
	execCtx.SetNodeOutput("output-1", map[string]interface{}{"value": "test"})

	result, err := engine.handleExecutionCompleted(execution, execCtx)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}

	if !result.Success {
		t.Error("expected result to be success")
	}

	if execCtx.Status != models.ExecutionStatusCompleted {
		t.Errorf("expected status to be completed, got %s", execCtx.Status)
	}
}

// TestEngine_evaluateCondition tests condition evaluation
func TestEngine_evaluateCondition(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	// Currently always returns true (TODO: implement proper evaluation)
	result := engine.evaluateCondition("some condition", execCtx)
	if !result {
		t.Error("expected condition to evaluate to true (current implementation)")
	}
}

// TestEngine_saveSnapshot tests snapshot saving
func TestEngine_saveSnapshot(t *testing.T) {
	config := DefaultEngineConfig()
	config.EnablePersistence = true
	engine := NewWorkflowEngine(config, nil)

	execCtx := models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings())

	// Without state manager - should not panic
	engine.saveSnapshot(execCtx)

	// With persistence disabled
	config.EnablePersistence = false
	engine2 := NewWorkflowEngine(config, nil)
	engine2.saveSnapshot(execCtx) // Should not panic
}

// TestEngine_updateNodeStateCompleted tests node state update for completed node
func TestEngine_updateNodeStateCompleted(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	state := &models.NodeState{
		NodeID: "node-1",
		Status: models.ExecutionStatusRunning,
	}

	result := models.NewExecutionResult(map[string]interface{}{"key": "value"})
	engine.updateNodeStateCompleted(state, result)

	if state.Status != models.ExecutionStatusCompleted {
		t.Errorf("expected status to be completed, got %s", state.Status)
	}

	if state.CompletedAt == nil {
		t.Error("expected CompletedAt to be set")
	}
}

// TestEngine_updateNodeStateFailed tests node state update for failed node
func TestEngine_updateNodeStateFailed(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	state := &models.NodeState{
		NodeID: "node-1",
		Status: models.ExecutionStatusRunning,
	}

	result := models.NewExecutionFailure("node-1", "ERROR", "test error")
	engine.updateNodeStateFailed(state, result)

	if state.Status != models.ExecutionStatusFailed {
		t.Errorf("expected status to be failed, got %s", state.Status)
	}

	if state.CompletedAt == nil {
		t.Error("expected CompletedAt to be set")
	}

	if state.Error != "[node-1] ERROR: test error" {
		t.Errorf("expected error message '[node-1] ERROR: test error', got '%s'", state.Error)
	}
}

// TestEngine_GetExecutionStatus_NotFound tests GetExecutionStatus when execution is not found
func TestEngine_GetExecutionStatus_NotFound(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	// Test without state manager
	status, err := engine.GetExecutionStatus("non-existent")
	if err == nil {
		t.Error("expected error when execution not found without state manager")
	}
	if status != "" {
		t.Errorf("expected empty status when execution not found, got '%s'", status)
	}
}

// TestEngine_shouldExecuteNode_Conditions tests shouldExecuteNode with various conditions
// Note: evaluateCondition is not fully implemented and always returns true
func TestEngine_shouldExecuteNode_Conditions(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	execCtx := models.NewExecutionContext("exec-1", "wf-1", map[string]interface{}{
		"condition": true,
		"value":     10,
	}, models.DefaultWorkflowSettings())

	tests := []struct {
		name     string
		node     *models.Node
		expected bool
	}{
		{
			name: "node without condition",
			node: &models.Node{
				ID:     "node-1",
				Type:   models.NodeTypeInput,
				Config: map[string]interface{}{},
			},
			expected: true,
		},
		{
			name: "node with condition (always true due to implementation)",
			node: &models.Node{
				ID:   "node-2",
				Type: models.NodeTypeInput,
				Config: map[string]interface{}{
					"condition": "{{condition}}",
				},
			},
			expected: true, // evaluateCondition always returns true
		},
		{
			name: "condition node always executes",
			node: &models.Node{
				ID:   "node-3",
				Type: models.NodeTypeCondition,
				Config: map[string]interface{}{
					"condition": "false",
				},
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.shouldExecuteNode(tt.node, execCtx)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
