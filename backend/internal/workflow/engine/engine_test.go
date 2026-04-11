// Package engine provides tests for the workflow engine
package engine

import (
	"context"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// TestWorkflowEngineCreation tests workflow engine creation
func TestWorkflowEngineCreation(t *testing.T) {
	config := DefaultEngineConfig()
	engine := NewWorkflowEngine(config, nil)

	if engine == nil {
		t.Fatal("expected engine to be created")
	}

	if engine.config.MaxConcurrentExecutions != config.MaxConcurrentExecutions {
		t.Errorf("expected MaxConcurrentExecutions to be %d, got %d",
			config.MaxConcurrentExecutions, engine.config.MaxConcurrentExecutions)
	}
}

// TestNodeExecutorRegistry tests node executor registration
func TestNodeExecutorRegistry(t *testing.T) {
	registry := models.NewNodeExecutorRegistry()

	// Create a test executor
	executor := NewInputExecutor()

	// Register executor
	err := registry.Register(models.NodeTypeInput, executor)
	if err != nil {
		t.Fatalf("failed to register executor: %v", err)
	}

	// Check if registered
	if !registry.Has(models.NodeTypeInput) {
		t.Error("expected executor to be registered")
	}

	// Get executor
	got, err := registry.Get(models.NodeTypeInput)
	if err != nil {
		t.Fatalf("failed to get executor: %v", err)
	}

	if got == nil {
		t.Error("expected executor to not be nil")
	}

	// Try to register duplicate
	err = registry.Register(models.NodeTypeInput, executor)
	if err == nil {
		t.Error("expected error when registering duplicate executor")
	}

	// Unregister
	registry.Unregister(models.NodeTypeInput)
	if registry.Has(models.NodeTypeInput) {
		t.Error("expected executor to be unregistered")
	}
}

// TestWorkflowValidation tests workflow validation
func TestWorkflowValidation(t *testing.T) {
	tests := []struct {
		name      string
		workflow  *models.Workflow
		wantError bool
	}{
		{
			name:      "empty workflow",
			workflow:  &models.Workflow{Name: "test"},
			wantError: true,
		},
		{
			name: "valid workflow",
			workflow: &models.Workflow{
				Name: "test",
				Nodes: []models.Node{
					{ID: "start", Type: models.NodeTypeInput},
					{ID: "end", Type: models.NodeTypeOutput},
				},
				Edges: []models.Edge{
					{ID: "e1", Source: "start", Target: "end"},
				},
			},
			wantError: false,
		},
		{
			name: "workflow with cycle",
			workflow: &models.Workflow{
				Name: "test",
				Nodes: []models.Node{
					{ID: "a", Type: models.NodeTypeInput},
					{ID: "b", Type: models.NodeTypeOutput},
				},
				Edges: []models.Edge{
					{ID: "e1", Source: "a", Target: "b"},
					{ID: "e2", Source: "b", Target: "a"},
				},
			},
			wantError: true,
		},
		{
			name: "workflow with duplicate node IDs",
			workflow: &models.Workflow{
				Name: "test",
				Nodes: []models.Node{
					{ID: "a", Type: models.NodeTypeInput},
					{ID: "a", Type: models.NodeTypeOutput},
				},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.workflow.Validate()
			if tt.wantError && err == nil {
				t.Error("expected error, got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

// TestTopologicalSort tests topological sorting
func TestTopologicalSort(t *testing.T) {
	workflow := &models.Workflow{
		Name: "test",
		Nodes: []models.Node{
			{ID: "a", Type: models.NodeTypeInput},
			{ID: "b", Type: models.NodeTypeCondition},
			{ID: "c", Type: models.NodeTypeOutput},
			{ID: "d", Type: models.NodeTypeTransform},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "a", Target: "b"},
			{ID: "e2", Source: "b", Target: "d"},
			{ID: "e3", Source: "d", Target: "c"},
		},
	}

	sorted, err := workflow.TopologicalSort()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(sorted) != 4 {
		t.Errorf("expected 4 nodes, got %d", len(sorted))
	}

	// Check order: a should come before b, d, c
	indices := make(map[string]int)
	for i, node := range sorted {
		indices[node.ID] = i
	}

	if indices["a"] >= indices["b"] {
		t.Error("expected a to come before b")
	}
	if indices["b"] >= indices["d"] {
		t.Error("expected b to come before d")
	}
	if indices["d"] >= indices["c"] {
		t.Error("expected d to come before c")
	}
}

// TestExecutionContext tests execution context
func TestExecutionContext(t *testing.T) {
	ctx := models.NewExecutionContext(
		"exec-1",
		"wf-1",
		map[string]interface{}{"input": "value"},
		models.DefaultWorkflowSettings(),
	)

	// Test variable operations
	ctx.SetVariable("test", "value")
	val, ok := ctx.GetVariable("test")
	if !ok || val != "value" {
		t.Error("expected to get variable value")
	}

	// Test node output operations
	ctx.SetNodeOutput("node-1", map[string]interface{}{"result": "output"})
	output, ok := ctx.GetNodeOutput("node-1")
	if !ok {
		t.Error("expected to get node output")
	}

	outputMap, ok := output.(map[string]interface{})
	if !ok || outputMap["result"] != "output" {
		t.Error("expected correct output value")
	}

	// Test string variable
	ctx.SetVariable("str", "hello")
	str, err := ctx.GetVariableString("str")
	if err != nil || str != "hello" {
		t.Error("expected to get string value")
	}

	// Test int variable
	ctx.SetVariable("num", int64(42))
	num, err := ctx.GetVariableInt("num")
	if err != nil || num != 42 {
		t.Error("expected to get int value")
	}

	// Test bool variable
	ctx.SetVariable("flag", true)
	flag, err := ctx.GetVariableBool("flag")
	if err != nil || !flag {
		t.Error("expected to get bool value")
	}
}

// TestWorkerPool tests worker pool functionality
func TestWorkerPool(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 2
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Test metrics
	metrics := pool.GetMetrics()
	if metrics.TasksSubmitted != 0 {
		t.Error("expected 0 tasks submitted initially")
	}
}

// TestInMemoryScheduler tests in-memory scheduler
func TestInMemoryScheduler(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	// Register a test handler
	var handlerCalled bool
	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		handlerCalled = true
		return nil
	})

	// Schedule a task
	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
	}

	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("failed to schedule task: %v", err)
	}

	// Wait for handler to be called
	time.Sleep(100 * time.Millisecond)

	if !handlerCalled {
		t.Error("expected handler to be called")
	}

	// Test task retrieval
	got, err := scheduler.GetTask(ctx, "task-1")
	if err != nil {
		t.Fatalf("failed to get task: %v", err)
	}
	if got.ID != "task-1" {
		t.Error("expected correct task ID")
	}
}

// TestContextManager tests context manager
func TestContextManager(t *testing.T) {
	config := DefaultContextManagerConfig()
	config.MaxContexts = 10
	manager := NewContextManager(config, nil)
	defer manager.Stop()

	// Create context
	execCtx, err := manager.CreateContext(
		"exec-1",
		"wf-1",
		map[string]interface{}{"input": "value"},
		models.DefaultWorkflowSettings(),
	)
	if err != nil {
		t.Fatalf("failed to create context: %v", err)
	}

	if execCtx.ExecutionID != "exec-1" {
		t.Error("expected correct execution ID")
	}

	// Get context
	got, ok := manager.GetContext("exec-1")
	if !ok {
		t.Error("expected to find context")
	}
	if got.ExecutionID != "exec-1" {
		t.Error("expected correct execution ID from get")
	}

	// List contexts
	ids := manager.ListContexts()
	if len(ids) != 1 || ids[0] != "exec-1" {
		t.Error("expected one context in list")
	}

	// Remove context
	manager.RemoveContext("exec-1")
	_, ok = manager.GetContext("exec-1")
	if ok {
		t.Error("expected context to be removed")
	}
}

// TestNodeExecutors tests node executors
func TestNodeExecutors(t *testing.T) {
	t.Run("InputExecutor", func(t *testing.T) {
		executor := NewInputExecutor()
		if executor == nil {
			t.Fatal("expected executor to be created")
		}

		// Test schema
		schema := executor.GetInputSchema()
		if schema == nil {
			t.Error("expected input schema")
		}
	})

	t.Run("OutputExecutor", func(t *testing.T) {
		executor := NewOutputExecutor()
		if executor == nil {
			t.Fatal("expected executor to be created")
		}
	})

	t.Run("ConditionExecutor", func(t *testing.T) {
		executor := NewConditionExecutor()
		if executor == nil {
			t.Fatal("expected executor to be created")
		}
	})

	t.Run("DelayExecutor", func(t *testing.T) {
		executor := NewDelayExecutor()
		if executor == nil {
			t.Fatal("expected executor to be created")
		}
	})

	t.Run("RetryExecutor", func(t *testing.T) {
		executor := NewRetryExecutor()
		if executor == nil {
			t.Fatal("expected executor to be created")
		}
	})

	t.Run("TransformExecutor", func(t *testing.T) {
		executor := NewTransformExecutor()
		if executor == nil {
			t.Fatal("expected executor to be created")
		}
	})
}

// TestExecutionResult tests execution result
func TestExecutionResult(t *testing.T) {
	// Test success result
	result := models.NewExecutionResult(map[string]interface{}{"key": "value"})
	if !result.Success {
		t.Error("expected success to be true")
	}
	if result.Output == nil {
		t.Error("expected output to not be nil")
	}

	// Test failure result
	failure := models.NewExecutionFailure("node-1", "ERROR", "something went wrong")
	if failure.Success {
		t.Error("expected success to be false")
	}
	if failure.Error == nil {
		t.Error("expected error to not be nil")
	}
	if failure.Error.NodeID != "node-1" {
		t.Error("expected correct node ID")
	}

	// Test with metadata
	result.WithMetadata("key", "value")
	if result.Metadata["key"] != "value" {
		t.Error("expected metadata to be set")
	}

	// Test with duration
	result.WithDuration(time.Second)
	if result.Duration != time.Second {
		t.Error("expected duration to be set")
	}
}

// TestExecutionError tests execution error
func TestExecutionError(t *testing.T) {
	err := models.NewExecutionError("node-1", "TEST_ERROR", "test message")

	if err.NodeID != "node-1" {
		t.Error("expected correct node ID")
	}
	if err.Code != "TEST_ERROR" {
		t.Error("expected correct error code")
	}
	if err.Message != "test message" {
		t.Error("expected correct error message")
	}

	// Test with details
	err.WithDetails("key", "value")
	if err.Details["key"] != "value" {
		t.Error("expected details to be set")
	}

	// Test error string
	errStr := err.Error()
	if errStr == "" {
		t.Error("expected error string to not be empty")
	}
}

// BenchmarkWorkflowValidation benchmarks workflow validation
func BenchmarkWorkflowValidation(b *testing.B) {
	workflow := &models.Workflow{
		Name: "benchmark",
		Nodes: []models.Node{
			{ID: "start", Type: models.NodeTypeInput},
			{ID: "process", Type: models.NodeTypeTransform},
			{ID: "end", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "start", Target: "process"},
			{ID: "e2", Source: "process", Target: "end"},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		workflow.Validate()
	}
}

// BenchmarkTopologicalSort benchmarks topological sort
func BenchmarkTopologicalSort(b *testing.B) {
	workflow := &models.Workflow{
		Name: "benchmark",
		Nodes: []models.Node{
			{ID: "a", Type: models.NodeTypeInput},
			{ID: "b", Type: models.NodeTypeCondition},
			{ID: "c", Type: models.NodeTypeTransform},
			{ID: "d", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "e1", Source: "a", Target: "b"},
			{ID: "e2", Source: "b", Target: "c"},
			{ID: "e3", Source: "c", Target: "d"},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		workflow.TopologicalSort()
	}
}
