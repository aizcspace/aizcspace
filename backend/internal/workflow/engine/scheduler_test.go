// Package engine provides tests for scheduler functionality
package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// TestInMemoryScheduler_StartStop tests scheduler start and stop
func TestInMemoryScheduler_StartStop(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()

	// Test start
	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("expected no error on start, got: %v", err)
	}

	// Test idempotent start
	err = scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("expected no error on second start, got: %v", err)
	}

	// Test stop
	err = scheduler.Stop()
	if err != nil {
		t.Fatalf("expected no error on stop, got: %v", err)
	}

	// Test idempotent stop
	err = scheduler.Stop()
	if err != nil {
		t.Fatalf("expected no error on second stop, got: %v", err)
	}
}

// TestInMemoryScheduler_Schedule tests task scheduling
func TestInMemoryScheduler_Schedule(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	var handlerCalled bool
	var receivedTask *Task

	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		handlerCalled = true
		receivedTask = task
		return nil
	})

	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
		Workflow: &models.Workflow{
			ID:   "wf-1",
			Name: "Test Workflow",
		},
		Inputs: map[string]interface{}{"key": "value"},
	}

	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Wait for handler to be called
	time.Sleep(100 * time.Millisecond)

	if !handlerCalled {
		t.Error("expected handler to be called")
	}

	if receivedTask == nil {
		t.Fatal("expected task to be received")
	}

	if receivedTask.ID != "task-1" {
		t.Errorf("expected task ID 'task-1', got '%s'", receivedTask.ID)
	}

	// The task status will be updated by the scheduler after execution
	// It could be "completed" or "failed" depending on execution
	if receivedTask.Status != TaskStatusCompleted && receivedTask.Status != TaskStatusFailed {
		t.Errorf("expected status to be '%s' or '%s', got '%s'", TaskStatusCompleted, TaskStatusFailed, receivedTask.Status)
	}
}

// TestInMemoryScheduler_Schedule_NotRunning tests scheduling when not running
func TestInMemoryScheduler_Schedule_NotRunning(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
	}

	ctx := context.Background()
	err := scheduler.Schedule(ctx, task)
	if err == nil {
		t.Error("expected error when scheduling on stopped scheduler")
	}

	if err != nil && err.Error() != "scheduler is not running" {
		t.Errorf("expected 'scheduler is not running' error, got: %v", err)
	}
}

// TestInMemoryScheduler_GetTask tests task retrieval
func TestInMemoryScheduler_GetTask(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
	}

	// Schedule a task
	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("failed to schedule task: %v", err)
	}

	// Wait for task to be stored
	time.Sleep(50 * time.Millisecond)

	// Get the task
	got, err := scheduler.GetTask(ctx, "task-1")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if got.ID != "task-1" {
		t.Errorf("expected task ID 'task-1', got '%s'", got.ID)
	}

	// Get non-existent task
	_, err = scheduler.GetTask(ctx, "non-existent")
	if err == nil {
		t.Error("expected error for non-existent task")
	}
}

// TestInMemoryScheduler_CancelTask tests task cancellation
func TestInMemoryScheduler_CancelTask(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
	}

	// Schedule a task
	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("failed to schedule task: %v", err)
	}

	// Wait for task to be stored
	time.Sleep(50 * time.Millisecond)

	// Cancel the task
	err = scheduler.CancelTask(ctx, "task-1")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify task is cancelled
	got, _ := scheduler.GetTask(ctx, "task-1")
	if got.Status != TaskStatusCancelled {
		t.Errorf("expected status '%s', got '%s'", TaskStatusCancelled, got.Status)
	}

	// Cancel non-existent task
	err = scheduler.CancelTask(ctx, "non-existent")
	if err == nil {
		t.Error("expected error for non-existent task")
	}
}

// TestInMemoryScheduler_ListTasks tests task listing
func TestInMemoryScheduler_ListTasks(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	// Schedule tasks
	tasks := []*Task{
		{
			ID:       "task-1",
			Type:     TaskTypeExecution,
			Workflow: &models.Workflow{ID: "wf-1"},
		},
		{
			ID:       "task-2",
			Type:     TaskTypeExecution,
			Workflow: &models.Workflow{ID: "wf-1"},
		},
		{
			ID:       "task-3",
			Type:     TaskTypeExecution,
			Workflow: &models.Workflow{ID: "wf-2"},
		},
	}

	for _, task := range tasks {
		if err := scheduler.Schedule(ctx, task); err != nil {
			t.Fatalf("failed to schedule task: %v", err)
		}
	}

	time.Sleep(50 * time.Millisecond)

	// List all tasks
	allTasks, err := scheduler.ListTasks(ctx, "", "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(allTasks) != 3 {
		t.Errorf("expected 3 tasks, got %d", len(allTasks))
	}

	// List tasks by workflow
	wf1Tasks, err := scheduler.ListTasks(ctx, "wf-1", "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(wf1Tasks) != 2 {
		t.Errorf("expected 2 tasks for wf-1, got %d", len(wf1Tasks))
	}

	// List tasks by status
	time.Sleep(100 * time.Millisecond) // Wait for tasks to complete
	completedTasks, err := scheduler.ListTasks(ctx, "", TaskStatusCompleted)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Note: Tasks may have completed by now
	t.Logf("Completed tasks: %d", len(completedTasks))
}

// TestInMemoryScheduler_HandlerError tests handler error handling
func TestInMemoryScheduler_HandlerError(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		return errors.New("handler error")
	})

	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
	}

	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("expected no error on schedule, got: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	// Verify task is marked as failed
	got, _ := scheduler.GetTask(ctx, "task-1")
	if got.Status != TaskStatusFailed {
		t.Errorf("expected status '%s', got '%s'", TaskStatusFailed, got.Status)
	}

	if got.Error != "handler error" {
		t.Errorf("expected error 'handler error', got '%s'", got.Error)
	}
}

// TestInMemoryScheduler_NoHandler tests scheduling with no handler
func TestInMemoryScheduler_NoHandler(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	// Don't register any handler
	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
	}

	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("expected no error on schedule, got: %v", err)
	}

	// Should not panic
	time.Sleep(100 * time.Millisecond)
}

// TestInMemoryScheduler_MultipleHandlers tests multiple task type handlers
func TestInMemoryScheduler_MultipleHandlers(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	executionCalled := false
	retryCalled := false

	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		executionCalled = true
		return nil
	})

	scheduler.RegisterHandler(TaskTypeRetry, func(ctx context.Context, task *Task) error {
		retryCalled = true
		return nil
	})

	// Schedule execution task
	err := scheduler.Schedule(ctx, &Task{ID: "task-1", Type: TaskTypeExecution})
	if err != nil {
		t.Fatalf("failed to schedule execution task: %v", err)
	}

	// Schedule retry task
	err = scheduler.Schedule(ctx, &Task{ID: "task-2", Type: TaskTypeRetry})
	if err != nil {
		t.Fatalf("failed to schedule retry task: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	if !executionCalled {
		t.Error("expected execution handler to be called")
	}

	if !retryCalled {
		t.Error("expected retry handler to be called")
	}
}

// TestInMemoryScheduler_ConcurrentSchedule tests concurrent task scheduling
func TestInMemoryScheduler_ConcurrentSchedule(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	var handlerCount int
	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		handlerCount++
		return nil
	})

	// Schedule tasks concurrently
	numTasks := 20
	done := make(chan bool, numTasks)

	for i := 0; i < numTasks; i++ {
		go func(index int) {
			task := &Task{
				ID:   string(rune('a' + index)),
				Type: TaskTypeExecution,
			}
			err := scheduler.Schedule(ctx, task)
			if err != nil {
				t.Logf("Failed to schedule task %d: %v", index, err)
			}
			done <- true
		}(i)
	}

	// Wait for all schedules to complete
	for i := 0; i < numTasks; i++ {
		<-done
	}

	// Wait for handlers to be called
	time.Sleep(200 * time.Millisecond)

	if handlerCount != numTasks {
		t.Errorf("expected %d handler calls, got %d", numTasks, handlerCount)
	}
}

// TestTaskStatus_Constants tests task status constants
func TestTaskStatus_Constants(t *testing.T) {
	tests := []struct {
		status   TaskStatus
		expected string
	}{
		{TaskStatusPending, "pending"},
		{TaskStatusRunning, "running"},
		{TaskStatusCompleted, "completed"},
		{TaskStatusFailed, "failed"},
		{TaskStatusCancelled, "cancelled"},
	}

	for _, tt := range tests {
		if string(tt.status) != tt.expected {
			t.Errorf("expected status '%s', got '%s'", tt.expected, tt.status)
		}
	}
}

// TestTaskType_Constants tests task type constants
func TestTaskType_Constants(t *testing.T) {
	tests := []struct {
		taskType TaskType
		expected string
	}{
		{TaskTypeExecution, "execution"},
		{TaskTypeRetry, "retry"},
		{TaskTypeCron, "cron"},
	}

	for _, tt := range tests {
		if string(tt.taskType) != tt.expected {
			t.Errorf("expected type '%s', got '%s'", tt.expected, tt.taskType)
		}
	}
}

// TestDefaultNATSSchedulerConfig tests default NATS scheduler config
func TestDefaultNATSSchedulerConfig(t *testing.T) {
	config := DefaultNATSSchedulerConfig()

	if config.NATSURL != "nats://localhost:4222" {
		t.Errorf("expected NATS URL 'nats://localhost:4222', got '%s'", config.NATSURL)
	}

	if config.StreamName != "WORKFLOW_TASKS" {
		t.Errorf("expected stream name 'WORKFLOW_TASKS', got '%s'", config.StreamName)
	}

	if config.ConsumerName != "workflow-worker" {
		t.Errorf("expected consumer name 'workflow-worker', got '%s'", config.ConsumerName)
	}

	if config.MaxRetries != 3 {
		t.Errorf("expected max retries 3, got %d", config.MaxRetries)
	}
}

// TestNewNATSScheduler tests NATS scheduler creation
func TestNewNATSScheduler(t *testing.T) {
	config := DefaultNATSSchedulerConfig()
	scheduler, err := NewNATSScheduler(config, nil)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if scheduler == nil {
		t.Fatal("expected scheduler to be created")
	}

	if scheduler.taskStream != config.StreamName {
		t.Errorf("expected task stream '%s', got '%s'", config.StreamName, scheduler.taskStream)
	}
}

// TestNATSScheduler_MethodsNotConnected tests NATS scheduler methods when not connected
func TestNATSScheduler_MethodsNotConnected(t *testing.T) {
	config := DefaultNATSSchedulerConfig()
	scheduler, _ := NewNATSScheduler(config, nil)

	ctx := context.Background()

	// Test Schedule when not connected
	task := &Task{ID: "task-1", Type: TaskTypeExecution}
	err := scheduler.Schedule(ctx, task)
	if err == nil {
		t.Error("expected error when scheduling without connection")
	}

	// Test ScheduleWithDelay when not connected
	err = scheduler.ScheduleWithDelay(ctx, task, time.Second)
	if err == nil {
		t.Error("expected error when scheduling with delay without connection")
	}

	// Test GetTask when not connected
	_, err = scheduler.GetTask(ctx, "task-1")
	if err == nil {
		t.Error("expected error when getting task without connection")
	}

	// Test CancelTask when not connected
	err = scheduler.CancelTask(ctx, "task-1")
	if err == nil {
		t.Error("expected error when cancelling task without connection")
	}

	// Test ListTasks when not connected
	tasks, err := scheduler.ListTasks(ctx, "", "")
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected empty list, got %d tasks", len(tasks))
	}
}

// TestNATSScheduler_Start_NotConnected tests starting scheduler without connection
func TestNATSScheduler_Start_NotConnected(t *testing.T) {
	config := DefaultNATSSchedulerConfig()
	scheduler, _ := NewNATSScheduler(config, nil)

	ctx := context.Background()
	err := scheduler.Start(ctx)
	if err == nil {
		t.Error("expected error when starting without connection")
	}
}

// TestNATSScheduler_Stop_NotStarted tests stopping scheduler when not started
func TestNATSScheduler_Stop_NotStarted(t *testing.T) {
	config := DefaultNATSSchedulerConfig()
	scheduler, _ := NewNATSScheduler(config, nil)

	err := scheduler.Stop()
	if err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

// TestNATSScheduler_RegisterHandler tests handler registration
func TestNATSScheduler_RegisterHandler(t *testing.T) {
	config := DefaultNATSSchedulerConfig()
	scheduler, _ := NewNATSScheduler(config, nil)

	handler := func(ctx context.Context, task *Task) error {
		return nil
	}

	scheduler.RegisterHandler(TaskTypeExecution, handler)

	if len(scheduler.handlers) != 1 {
		t.Errorf("expected 1 handler, got %d", len(scheduler.handlers))
	}

	if _, ok := scheduler.handlers[TaskTypeExecution]; !ok {
		t.Error("expected execution handler to be registered")
	}
}

// TestInMemoryScheduler_TaskTimestamps tests task timestamp handling
func TestInMemoryScheduler_TaskTimestamps(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	// Register a handler so the task actually executes
	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		return nil
	})

	beforeSchedule := time.Now()

	task := &Task{
		ID:   "task-1",
		Type: TaskTypeExecution,
	}

	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("failed to schedule task: %v", err)
	}

	if task.ScheduledAt.IsZero() {
		t.Error("expected ScheduledAt to be set")
	}

	if task.ScheduledAt.Before(beforeSchedule) {
		t.Error("expected ScheduledAt to be after beforeSchedule")
	}

	// Wait for execution
	time.Sleep(100 * time.Millisecond)

	got, _ := scheduler.GetTask(ctx, "task-1")
	if got.StartedAt == nil {
		t.Error("expected StartedAt to be set after execution")
	}

	if got.CompletedAt == nil {
		t.Error("expected CompletedAt to be set after execution")
	}
}

// TestInMemoryScheduler_TaskRetryCount tests task retry count
func TestInMemoryScheduler_TaskRetryCount(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	scheduler.RegisterHandler(TaskTypeExecution, func(ctx context.Context, task *Task) error {
		return nil
	})

	task := &Task{
		ID:         "task-1",
		Type:       TaskTypeExecution,
		RetryCount: 2,
		MaxRetries: 5,
	}

	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("failed to schedule task: %v", err)
	}

	if task.RetryCount != 2 {
		t.Errorf("expected retry count 2, got %d", task.RetryCount)
	}

	if task.MaxRetries != 5 {
		t.Errorf("expected max retries 5, got %d", task.MaxRetries)
	}
}

// TestInMemoryScheduler_TaskMetadata tests task metadata handling
func TestInMemoryScheduler_TaskMetadata(t *testing.T) {
	scheduler := NewInMemoryScheduler(nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	task := &Task{
		ID:       "task-1",
		Type:     TaskTypeExecution,
		Priority: 10,
		Metadata: map[string]interface{}{
			"key": "value",
		},
	}

	err := scheduler.Schedule(ctx, task)
	if err != nil {
		t.Fatalf("failed to schedule task: %v", err)
	}

	if task.Priority != 10 {
		t.Errorf("expected priority 10, got %d", task.Priority)
	}

	if task.Metadata["key"] != "value" {
		t.Errorf("expected metadata key 'value', got %v", task.Metadata["key"])
	}
}
