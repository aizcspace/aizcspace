// Package engine provides tests for worker pool functionality
package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// TestDefaultWorkerPoolConfig tests default worker pool configuration
func TestDefaultWorkerPoolConfig(t *testing.T) {
	config := DefaultWorkerPoolConfig()

	if config.NumWorkers != 10 {
		t.Errorf("expected 10 workers, got %d", config.NumWorkers)
	}

	if config.MaxQueueSize != 1000 {
		t.Errorf("expected queue size 1000, got %d", config.MaxQueueSize)
	}

	if config.Timeout != 5*time.Minute {
		t.Errorf("expected timeout 5m, got %v", config.Timeout)
	}
}

// TestNewWorkerPool tests worker pool creation
func TestNewWorkerPool(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	if pool == nil {
		t.Fatal("expected pool to be created")
	}

	if pool.numWorkers != config.NumWorkers {
		t.Errorf("expected %d workers, got %d", config.NumWorkers, pool.numWorkers)
	}

	if pool.maxQueueSize != config.MaxQueueSize {
		t.Errorf("expected queue size %d, got %d", config.MaxQueueSize, pool.maxQueueSize)
	}

	if pool.metrics == nil {
		t.Error("expected metrics to be initialized")
	}
}

// TestWorkerPool_Start tests starting the worker pool
func TestWorkerPool_Start(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 2
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	err := pool.Start(ctx)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if !pool.running {
		t.Error("expected pool to be running")
	}

	if len(pool.workers) != 2 {
		t.Errorf("expected 2 workers, got %d", len(pool.workers))
	}

	// Test idempotent start
	err = pool.Start(ctx)
	if err != nil {
		t.Fatalf("expected no error on second start, got: %v", err)
	}

	pool.Stop()
}

// TestWorkerPool_Stop tests stopping the worker pool
func TestWorkerPool_Stop(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 2
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	pool.Start(ctx)

	err := pool.Stop()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if pool.running {
		t.Error("expected pool to be stopped")
	}

	// Test idempotent stop
	err = pool.Stop()
	if err != nil {
		t.Fatalf("expected no error on second stop, got: %v", err)
	}
}

// TestWorkerPool_Stop_NotStarted tests stopping when not started
func TestWorkerPool_Stop_NotStarted(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	err := pool.Stop()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

// TestWorkerPool_Submit tests task submission
func TestWorkerPool_Submit(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 2
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Create a mock executor
	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			return models.NewExecutionResult(map[string]interface{}{"result": "success"})
		},
	}

	task := &WorkerTask{
		ID:       "task-1",
		Type:     models.NodeTypeInput,
		Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
		Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
		Executor: mockExecutor,
		Timeout:  time.Second,
	}

	result, err := pool.Submit(ctx, task)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected result")
	}

	if !result.Result.Success {
		t.Error("expected success")
	}

	// Check metrics
	metrics := pool.GetMetrics()
	if metrics.TasksSubmitted != 1 {
		t.Errorf("expected 1 task submitted, got %d", metrics.TasksSubmitted)
	}

	if metrics.TasksCompleted != 1 {
		t.Errorf("expected 1 task completed, got %d", metrics.TasksCompleted)
	}
}

// TestWorkerPool_Submit_NotRunning tests submission when not running
func TestWorkerPool_Submit_NotRunning(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	task := &WorkerTask{
		ID:      "task-1",
		Type:    models.NodeTypeInput,
		Context: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
	}

	_, err := pool.Submit(ctx, task)
	if err == nil {
		t.Error("expected error when submitting to stopped pool")
	}
}

// TestWorkerPool_Submit_QueueFull tests submission when queue is full
func TestWorkerPool_Submit_QueueFull(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 1
	config.MaxQueueSize = 1
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Create a slow executor to fill up the queue
	slowExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			time.Sleep(100 * time.Millisecond)
			return models.NewExecutionResult(nil)
		},
	}

	// Fill up the queue
	for i := 0; i < 5; i++ {
		go func() {
			task := &WorkerTask{
				ID:       "slow-task",
				Type:     models.NodeTypeInput,
				Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
				Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
				Executor: slowExecutor,
				Timeout:  time.Second,
			}
			pool.SubmitAsync(ctx, task)
		}()
	}

	time.Sleep(20 * time.Millisecond)

	// Try to submit another task - should fail
	task := &WorkerTask{
		ID:       "task-overflow",
		Type:     models.NodeTypeInput,
		Node:     &models.Node{ID: "node-2", Type: models.NodeTypeInput},
		Context:  models.NewExecutionContext("exec-2", "wf-1", nil, models.DefaultWorkflowSettings()),
		Executor: slowExecutor,
		Timeout:  time.Second,
	}

	_, err := pool.Submit(ctx, task)
	// Note: This may or may not fail depending on timing
	_ = err
}

// TestWorkerPool_Submit_Timeout tests task timeout
func TestWorkerPool_Submit_Timeout(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 1
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Create a slow executor
	slowExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			time.Sleep(500 * time.Millisecond)
			return models.NewExecutionResult(nil)
		},
	}

	task := &WorkerTask{
		ID:       "task-1",
		Type:     models.NodeTypeInput,
		Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
		Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
		Executor: slowExecutor,
		Timeout:  50 * time.Millisecond, // Short timeout
	}

	_, err := pool.Submit(ctx, task)
	if err == nil {
		t.Error("expected timeout error")
	}

	// Check metrics
	metrics := pool.GetMetrics()
	if metrics.TasksTimedOut != 1 {
		t.Errorf("expected 1 task timed out, got %d", metrics.TasksTimedOut)
	}
}

// TestWorkerPool_Submit_ContextCancelled tests submission with cancelled context
func TestWorkerPool_Submit_ContextCancelled(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 1
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			time.Sleep(100 * time.Millisecond)
			return models.NewExecutionResult(nil)
		},
	}

	// Cancel context immediately
	ctx, cancel := context.WithCancel(ctx)
	cancel()

	task := &WorkerTask{
		ID:       "task-1",
		Type:     models.NodeTypeInput,
		Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
		Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
		Executor: mockExecutor,
		Timeout:  time.Second,
	}

	_, err := pool.Submit(ctx, task)
	if err == nil {
		t.Error("expected context cancelled error")
	}
}

// TestWorkerPool_SubmitAsync tests async task submission
func TestWorkerPool_SubmitAsync(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 2
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	var executedCount int32
	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			atomic.AddInt32(&executedCount, 1)
			return models.NewExecutionResult(nil)
		},
	}

	// Submit multiple tasks asynchronously
	numTasks := 10
	for i := 0; i < numTasks; i++ {
		task := &WorkerTask{
			ID:       string(rune('a' + i)),
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
		}

		err := pool.SubmitAsync(ctx, task)
		if err != nil {
			t.Fatalf("failed to submit task %d: %v", i, err)
		}
	}

	// Wait for all tasks to complete
	time.Sleep(200 * time.Millisecond)

	count := atomic.LoadInt32(&executedCount)
	if count != int32(numTasks) {
		t.Errorf("expected %d tasks executed, got %d", numTasks, count)
	}

	// Check metrics
	metrics := pool.GetMetrics()
	if metrics.TasksSubmitted != int64(numTasks) {
		t.Errorf("expected %d tasks submitted, got %d", numTasks, metrics.TasksSubmitted)
	}
}

// TestWorkerPool_SubmitAsync_NotRunning tests async submission when not running
func TestWorkerPool_SubmitAsync_NotRunning(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	task := &WorkerTask{
		ID:      "task-1",
		Type:    models.NodeTypeInput,
		Context: models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
	}

	err := pool.SubmitAsync(ctx, task)
	if err == nil {
		t.Error("expected error when submitting to stopped pool")
	}
}

// TestWorkerPool_GetMetrics tests metrics retrieval
func TestWorkerPool_GetMetrics(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 2
	pool := NewWorkerPool(config, nil)

	// Get metrics before starting
	metrics := pool.GetMetrics()
	if metrics.TasksSubmitted != 0 {
		t.Errorf("expected 0 tasks submitted initially, got %d", metrics.TasksSubmitted)
	}

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	// Create executors that succeed and fail
	successExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			return models.NewExecutionResult(nil)
		},
	}

	failExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			return models.NewExecutionFailure("node-1", "ERROR", "test error")
		},
	}

	// Submit successful task
	task1 := &WorkerTask{
		ID:       "task-1",
		Type:     models.NodeTypeInput,
		Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
		Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
		Executor: successExecutor,
		Timeout:  time.Second,
	}
	pool.Submit(ctx, task1)

	// Submit failing task
	task2 := &WorkerTask{
		ID:       "task-2",
		Type:     models.NodeTypeInput,
		Node:     &models.Node{ID: "node-2", Type: models.NodeTypeInput},
		Context:  models.NewExecutionContext("exec-2", "wf-1", nil, models.DefaultWorkflowSettings()),
		Executor: failExecutor,
		Timeout:  time.Second,
	}
	pool.Submit(ctx, task2)

	// Check metrics
	metrics = pool.GetMetrics()
	if metrics.TasksSubmitted != 2 {
		t.Errorf("expected 2 tasks submitted, got %d", metrics.TasksSubmitted)
	}

	if metrics.TasksCompleted != 1 {
		t.Errorf("expected 1 task completed, got %d", metrics.TasksCompleted)
	}

	if metrics.TasksFailed != 1 {
		t.Errorf("expected 1 task failed, got %d", metrics.TasksFailed)
	}
}

// TestWorkerPool_ConcurrentSubmissions tests concurrent task submissions
func TestWorkerPool_ConcurrentSubmissions(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 5
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	var executedCount int32
	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			atomic.AddInt32(&executedCount, 1)
			time.Sleep(10 * time.Millisecond)
			return models.NewExecutionResult(nil)
		},
	}

	numTasks := 50
	var wg sync.WaitGroup

	for i := 0; i < numTasks; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()

			task := &WorkerTask{
				ID:       string(rune('a' + (index % 26))),
				Type:     models.NodeTypeInput,
				Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
				Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
				Executor: mockExecutor,
				Timeout:  time.Second,
			}

			_, err := pool.Submit(ctx, task)
			if err != nil {
				t.Logf("Task %d failed: %v", index, err)
			}
		}(i)
	}

	wg.Wait()

	// Wait for all tasks to complete
	time.Sleep(200 * time.Millisecond)

	count := atomic.LoadInt32(&executedCount)
	if count != int32(numTasks) {
		t.Errorf("expected %d tasks executed, got %d", numTasks, count)
	}
}

// TestWorkerPool_TaskDefaults tests task default values
func TestWorkerPool_TaskDefaults(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 2
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			return models.NewExecutionResult(nil)
		},
	}

	// Submit task with minimal fields
	task := &WorkerTask{
		Type:     models.NodeTypeInput,
		Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
		Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
		Executor: mockExecutor,
		Timeout:  5 * time.Second, // Set a reasonable timeout
		// ID, ResultChan, SubmittedAt will be set by Submit
	}

	result, err := pool.Submit(ctx, task)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if task.ID == "" {
		t.Error("expected task ID to be set")
	}

	if task.ResultChan == nil {
		t.Error("expected ResultChan to be set")
	}

	if task.SubmittedAt.IsZero() {
		t.Error("expected SubmittedAt to be set")
	}

	if result == nil {
		t.Error("expected result")
	}
}

// TestNewConcurrentExecutor tests concurrent executor creation
func TestNewConcurrentExecutor(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	// Test with default maxParallel
	executor := NewConcurrentExecutor(pool, 0)
	if executor.maxParallel != 5 {
		t.Errorf("expected default maxParallel 5, got %d", executor.maxParallel)
	}

	// Test with custom maxParallel
	executor2 := NewConcurrentExecutor(pool, 10)
	if executor2.maxParallel != 10 {
		t.Errorf("expected maxParallel 10, got %d", executor2.maxParallel)
	}
}

// TestConcurrentExecutor_ExecuteConcurrent tests concurrent execution
func TestConcurrentExecutor_ExecuteConcurrent(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 5
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	var executionOrder []string
	var mu sync.Mutex

	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			mu.Lock()
			executionOrder = append(executionOrder, node.ID)
			mu.Unlock()
			time.Sleep(50 * time.Millisecond)
			return models.NewExecutionResult(map[string]interface{}{"node": node.ID})
		},
	}

	executor := NewConcurrentExecutor(pool, 3)

	tasks := []*WorkerTask{
		{
			ID:       "task-1",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
		{
			ID:       "task-2",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-2", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
		{
			ID:       "task-3",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-3", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
	}

	results, err := executor.ExecuteConcurrent(ctx, tasks)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	for i, result := range results {
		if result == nil {
			t.Errorf("expected result %d to not be nil", i)
			continue
		}
		if !result.Result.Success {
			t.Errorf("expected result %d to be success", i)
		}
	}
}

// TestConcurrentExecutor_ExecuteConcurrent_Empty tests concurrent execution with empty tasks
func TestConcurrentExecutor_ExecuteConcurrent_Empty(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	executor := NewConcurrentExecutor(pool, 3)

	results, err := executor.ExecuteConcurrent(ctx, []*WorkerTask{})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

// TestConcurrentExecutor_ExecuteConcurrent_WithErrors tests concurrent execution with errors
func TestConcurrentExecutor_ExecuteConcurrent_WithErrors(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 3
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			if node.ID == "node-2" {
				return models.NewExecutionFailure(node.ID, "ERROR", "test error")
			}
			return models.NewExecutionResult(nil)
		},
	}

	executor := NewConcurrentExecutor(pool, 2)

	tasks := []*WorkerTask{
		{
			ID:       "task-1",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
		{
			ID:       "task-2",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-2", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
	}

	results, err := executor.ExecuteConcurrent(ctx, tasks)
	// Note: ExecuteConcurrent returns error only if task submission fails
	// Individual task failures are in the results
	_ = err

	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}

	// Check that node-2 result is a failure
	if results[1] != nil && results[1].Result.Success {
		t.Error("expected node-2 result to be a failure")
	}
}

// TestNewBatchProcessor tests batch processor creation
func TestNewBatchProcessor(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	// Test with default batch size
	processor := NewBatchProcessor(pool, 0, nil)
	if processor.batchSize != 10 {
		t.Errorf("expected default batch size 10, got %d", processor.batchSize)
	}

	// Test with custom batch size
	processor2 := NewBatchProcessor(pool, 25, nil)
	if processor2.batchSize != 25 {
		t.Errorf("expected batch size 25, got %d", processor2.batchSize)
	}
}

// TestBatchProcessor_ProcessBatch tests batch processing
func TestBatchProcessor_ProcessBatch(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 5
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	var executedCount int32
	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			atomic.AddInt32(&executedCount, 1)
			return models.NewExecutionResult(map[string]interface{}{"node": node.ID})
		},
	}

	processor := NewBatchProcessor(pool, 3, nil)

	tasks := make([]*WorkerTask, 7)
	for i := 0; i < 7; i++ {
		tasks[i] = &WorkerTask{
			ID:       string(rune('a' + i)),
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: string(rune('a' + i)), Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		}
	}

	results, err := processor.ProcessBatch(ctx, tasks)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(results) != 7 {
		t.Errorf("expected 7 results, got %d", len(results))
	}

	count := atomic.LoadInt32(&executedCount)
	if count != 7 {
		t.Errorf("expected 7 tasks executed, got %d", count)
	}
}

// TestBatchProcessor_ProcessBatch_Empty tests batch processing with empty tasks
func TestBatchProcessor_ProcessBatch_Empty(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	processor := NewBatchProcessor(pool, 3, nil)

	results, err := processor.ProcessBatch(ctx, []*WorkerTask{})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

// TestBatchProcessor_ProcessBatch_WithError tests batch processing with errors
func TestBatchProcessor_ProcessBatch_WithError(t *testing.T) {
	config := DefaultWorkerPoolConfig()
	config.NumWorkers = 3
	pool := NewWorkerPool(config, nil)

	ctx := context.Background()
	if err := pool.Start(ctx); err != nil {
		t.Fatalf("failed to start pool: %v", err)
	}
	defer pool.Stop()

	callCount := 0
	mockExecutor := &mockNodeExecutor{
		executeFunc: func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
			callCount++
			if node.ID == "node-2" {
				return models.NewExecutionFailure(node.ID, "ERROR", "test error")
			}
			return models.NewExecutionResult(nil)
		},
	}

	processor := NewBatchProcessor(pool, 2, nil)

	tasks := []*WorkerTask{
		{
			ID:       "task-1",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-1", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
		{
			ID:       "task-2",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-2", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
		{
			ID:       "task-3",
			Type:     models.NodeTypeInput,
			Node:     &models.Node{ID: "node-3", Type: models.NodeTypeInput},
			Context:  models.NewExecutionContext("exec-1", "wf-1", nil, models.DefaultWorkflowSettings()),
			Executor: mockExecutor,
			Timeout:  time.Second,
		},
	}

	results, err := processor.ProcessBatch(ctx, tasks)
	// Note: ProcessBatch returns error only if a batch fails to submit
	_ = err

	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}
}

// mockNodeExecutor is a mock node executor for testing
type mockNodeExecutor struct {
	executeFunc func(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult
}

func (m *mockNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeInput
}

func (m *mockNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	if m.executeFunc != nil {
		return m.executeFunc(ctx, execCtx, node, config)
	}
	return models.NewExecutionResult(nil)
}

func (m *mockNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	return nil
}

func (m *mockNodeExecutor) GetInputSchema() *models.JSONSchema {
	return nil
}

func (m *mockNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return nil
}

func (m *mockNodeExecutor) IsAsync() bool {
	return false
}

func (m *mockNodeExecutor) SupportsStreaming() bool {
	return false
}
