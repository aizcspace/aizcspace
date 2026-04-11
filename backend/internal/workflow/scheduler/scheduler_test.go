package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestNewTask(t *testing.T) {
	task := NewTask(TaskTypeWorkflow, map[string]interface{}{"key": "value"})

	if task.ID == "" {
		t.Error("Expected task ID to be generated")
	}

	if task.Type != TaskTypeWorkflow {
		t.Errorf("Expected type %s, got %s", TaskTypeWorkflow, task.Type)
	}

	if task.Status != TaskStatusPending {
		t.Errorf("Expected status %s, got %s", TaskStatusPending, task.Status)
	}

	if task.Priority != 5 {
		t.Errorf("Expected priority 5, got %d", task.Priority)
	}
}

func TestTask_ShouldRetry(t *testing.T) {
	task := NewTask(TaskTypeWorkflow, nil)
	task.MaxRetries = 3
	task.RetryCount = 0
	task.Status = TaskStatusFailed

	if !task.ShouldRetry() {
		t.Error("Expected task to be retryable")
	}

	task.RetryCount = 3
	if task.ShouldRetry() {
		t.Error("Expected task not to be retryable after max retries")
	}

	task.Status = TaskStatusCompleted
	if task.ShouldRetry() {
		t.Error("Expected completed task not to be retryable")
	}
}

func TestTask_CalculateNextRetryDelay(t *testing.T) {
	task := NewTask(TaskTypeWorkflow, nil)
	task.RetryDelay = time.Second

	// First retry
	task.RetryCount = 1
	delay := task.CalculateNextRetryDelay()
	if delay != time.Second {
		t.Errorf("Expected delay %v, got %v", time.Second, delay)
	}

	// Second retry (with exponential backoff)
	task.RetryCount = 2
	delay = task.CalculateNextRetryDelay()
	if delay != 2*time.Second {
		t.Errorf("Expected delay %v, got %v", 2*time.Second, delay)
	}

	// Third retry
	task.RetryCount = 3
	delay = task.CalculateNextRetryDelay()
	if delay != 4*time.Second {
		t.Errorf("Expected delay %v, got %v", 4*time.Second, delay)
	}
}

func TestMemoryScheduler_StartStop(t *testing.T) {
	scheduler := NewMemoryScheduler(100, nil)

	ctx := context.Background()
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}

	if err := scheduler.Stop(); err != nil {
		t.Fatalf("Failed to stop scheduler: %v", err)
	}
}

func TestMemoryScheduler_Schedule(t *testing.T) {
	scheduler := NewMemoryScheduler(100, nil)
	ctx := context.Background()

	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	task := NewTask(TaskTypeWorkflow, map[string]interface{}{"test": "data"})

	if err := scheduler.Schedule(ctx, task); err != nil {
		t.Fatalf("Failed to schedule task: %v", err)
	}

	if task.Status != TaskStatusScheduled {
		t.Errorf("Expected status %s, got %s", TaskStatusScheduled, task.Status)
	}
}

func TestMemoryScheduler_ScheduleDelayed(t *testing.T) {
	scheduler := NewMemoryScheduler(100, nil)
	ctx := context.Background()

	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	task := NewTask(TaskTypeWorkflow, map[string]interface{}{"test": "data"})

	start := time.Now()
	if err := scheduler.ScheduleDelayed(ctx, task, 100*time.Millisecond); err != nil {
		t.Fatalf("Failed to schedule delayed task: %v", err)
	}

	// Wait for task to be scheduled
	queue := scheduler.GetQueue()
	select {
	case <-queue:
		elapsed := time.Since(start)
		if elapsed < 100*time.Millisecond {
			t.Errorf("Task scheduled too early: %v", elapsed)
		}
	case <-time.After(time.Second):
		t.Error("Timeout waiting for delayed task")
	}
}

func TestMemoryScheduler_Cancel(t *testing.T) {
	scheduler := NewMemoryScheduler(100, nil)
	ctx := context.Background()

	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	task := NewTask(TaskTypeWorkflow, nil)
	scheduler.Schedule(ctx, task)

	if err := scheduler.Cancel(ctx, task.ID); err != nil {
		t.Fatalf("Failed to cancel task: %v", err)
	}

	if task.Status != TaskStatusCancelled {
		t.Errorf("Expected status %s, got %s", TaskStatusCancelled, task.Status)
	}
}

func TestMemoryScheduler_GetTask(t *testing.T) {
	scheduler := NewMemoryScheduler(100, nil)
	ctx := context.Background()

	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	task := NewTask(TaskTypeWorkflow, map[string]interface{}{"key": "value"})
	scheduler.Schedule(ctx, task)

	retrieved, err := scheduler.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("Failed to get task: %v", err)
	}

	if retrieved.ID != task.ID {
		t.Errorf("Expected task ID %s, got %s", task.ID, retrieved.ID)
	}
}

func TestMemoryScheduler_ListTasks(t *testing.T) {
	scheduler := NewMemoryScheduler(100, nil)
	ctx := context.Background()

	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	// Create tasks
	for i := 0; i < 5; i++ {
		task := NewTask(TaskTypeWorkflow, nil)
		scheduler.Schedule(ctx, task)
	}

	tasks, err := scheduler.ListTasks(ctx, TaskFilters{Limit: 3})
	if err != nil {
		t.Fatalf("Failed to list tasks: %v", err)
	}

	if len(tasks) != 3 {
		t.Errorf("Expected 3 tasks, got %d", len(tasks))
	}
}

func TestTaskFilters(t *testing.T) {
	scheduler := NewMemoryScheduler(100, nil)
	ctx := context.Background()

	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	defer scheduler.Stop()

	// Create tasks with different types
	workflowTask := NewTask(TaskTypeWorkflow, nil)
	nodeTask := NewTask(TaskTypeNode, nil)

	scheduler.Schedule(ctx, workflowTask)
	scheduler.Schedule(ctx, nodeTask)

	// Filter by type
	tasks, err := scheduler.ListTasks(ctx, TaskFilters{Type: TaskTypeWorkflow})
	if err != nil {
		t.Fatalf("Failed to list tasks: %v", err)
	}

	if len(tasks) != 1 {
		t.Errorf("Expected 1 workflow task, got %d", len(tasks))
	}
}
