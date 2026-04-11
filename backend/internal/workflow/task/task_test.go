package task

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewTask(t *testing.T) {
	spec := TaskSpec{
		Type:    "test_task",
		Payload: map[string]interface{}{"key": "value"},
	}

	task := NewTask(spec)

	if task.ID == "" {
		t.Error("Expected task ID to be generated")
	}

	if task.Spec.Type != "test_task" {
		t.Errorf("Expected type test_task, got %s", task.Spec.Type)
	}

	if task.State != TaskStatePending {
		t.Errorf("Expected state pending, got %s", task.State)
	}

	if task.Attempts != 0 {
		t.Errorf("Expected 0 attempts, got %d", task.Attempts)
	}
}

func TestTaskState_IsTerminal(t *testing.T) {
	terminalStates := []TaskState{
		TaskStateCompleted,
		TaskStateFailed,
		TaskStateCancelled,
		TaskStateTimeout,
	}

	for _, state := range terminalStates {
		if !state.IsTerminal() {
			t.Errorf("Expected %s to be terminal", state)
		}
	}

	nonTerminalStates := []TaskState{
		TaskStatePending,
		TaskStateScheduled,
		TaskStateRunning,
		TaskStateRetrying,
	}

	for _, state := range nonTerminalStates {
		if state.IsTerminal() {
			t.Errorf("Expected %s not to be terminal", state)
		}
	}
}

func TestTaskState_CanTransitionTo(t *testing.T) {
	// Test valid transitions
	validTransitions := map[TaskState][]TaskState{
		TaskStatePending:   {TaskStateScheduled, TaskStateCancelled},
		TaskStateScheduled: {TaskStateRunning, TaskStateCancelled},
		TaskStateRunning:   {TaskStateCompleted, TaskStateFailed, TaskStateRetrying, TaskStateTimeout},
		TaskStateRetrying:  {TaskStateScheduled, TaskStateCancelled},
		TaskStateFailed:    {TaskStateRetrying, TaskStateCancelled},
	}

	for from, toStates := range validTransitions {
		for _, to := range toStates {
			if !from.CanTransitionTo(to) {
				t.Errorf("Expected transition %s -> %s to be valid", from, to)
			}
		}
	}

	// Test invalid transitions
	invalidTransitions := []struct {
		from TaskState
		to   TaskState
	}{
		{TaskStatePending, TaskStateRunning},
		{TaskStateCompleted, TaskStateRunning},
		{TaskStateCancelled, TaskStateRunning},
		{TaskStateRunning, TaskStatePending},
	}

	for _, tc := range invalidTransitions {
		if tc.from.CanTransitionTo(tc.to) {
			t.Errorf("Expected transition %s -> %s to be invalid", tc.from, tc.to)
		}
	}
}

func TestTask_ShouldRetry(t *testing.T) {
	spec := TaskSpec{
		Type:        "test_task",
		RetryPolicy: DefaultRetryPolicy(),
	}

	task := NewTask(spec)
	task.MaxAttempts = 3

	// Not retryable when not failed
	task.State = TaskStateCompleted
	if task.ShouldRetry() {
		t.Error("Completed task should not be retryable")
	}

	// Retryable when failed
	task.State = TaskStateFailed
	task.Attempts = 0
	if !task.ShouldRetry() {
		t.Error("Failed task with 0 attempts should be retryable")
	}

	// Not retryable after max attempts
	task.Attempts = 3
	if task.ShouldRetry() {
		t.Error("Task should not be retryable after max attempts")
	}
}

func TestTask_CalculateNextRetryDelay(t *testing.T) {
	spec := TaskSpec{
		Type: "test_task",
		RetryPolicy: RetryPolicy{
			MaxAttempts:  3,
			InitialDelay: time.Second,
			MaxDelay:     time.Minute,
			Multiplier:   2.0,
		},
	}

	task := NewTask(spec)

	// First retry
	task.Attempts = 1
	delay := task.CalculateNextRetryDelay()
	if delay != time.Second {
		t.Errorf("Expected delay 1s, got %v", delay)
	}

	// Second retry
	task.Attempts = 2
	delay = task.CalculateNextRetryDelay()
	if delay != 2*time.Second {
		t.Errorf("Expected delay 2s, got %v", delay)
	}

	// Third retry
	task.Attempts = 3
	delay = task.CalculateNextRetryDelay()
	if delay != 4*time.Second {
		t.Errorf("Expected delay 4s, got %v", delay)
	}
}

func TestStateMachine_Transition(t *testing.T) {
	sm := NewStateMachine()

	spec := TaskSpec{Type: "test_task"}
	task := NewTask(spec)
	sm.Add(task)

	// Valid transition
	if err := sm.Transition(task.ID, TaskStateScheduled); err != nil {
		t.Errorf("Expected transition to succeed, got error: %v", err)
	}

	retrieved, _ := sm.Get(task.ID)
	if retrieved.State != TaskStateScheduled {
		t.Errorf("Expected state scheduled, got %s", retrieved.State)
	}

	// Invalid transition
	if err := sm.Transition(task.ID, TaskStatePending); err == nil {
		t.Error("Expected transition to fail")
	}
}

func TestStateMachine_Transition_NonExistent(t *testing.T) {
	sm := NewStateMachine()

	if err := sm.Transition("non-existent", TaskStateScheduled); err == nil {
		t.Error("Expected error for non-existent task")
	}
}

func TestDefaultRetryPolicy(t *testing.T) {
	policy := DefaultRetryPolicy()

	if policy.MaxAttempts != 3 {
		t.Errorf("Expected max attempts 3, got %d", policy.MaxAttempts)
	}

	if policy.InitialDelay != time.Second {
		t.Errorf("Expected initial delay 1s, got %v", policy.InitialDelay)
	}

	if policy.Multiplier != 2.0 {
		t.Errorf("Expected multiplier 2.0, got %f", policy.Multiplier)
	}
}

func TestDefaultTaskManager_Create(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{
		Type:    "test_task",
		Payload: map[string]interface{}{"key": "value"},
	}

	task, err := manager.Create(ctx, spec)
	if err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}

	if task.ID == "" {
		t.Error("Expected task ID to be generated")
	}

	if task.State != TaskStatePending {
		t.Errorf("Expected state pending, got %s", task.State)
	}
}

func TestDefaultTaskManager_Start(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{Type: "test_task"}
	task, _ := manager.Create(ctx, spec)

	if err := manager.Start(ctx, task.ID); err != nil {
		t.Fatalf("Failed to start task: %v", err)
	}

	retrieved, _ := manager.Get(ctx, task.ID)
	if retrieved.State != TaskStateRunning {
		t.Errorf("Expected state running, got %s", retrieved.State)
	}

	if retrieved.Attempts != 1 {
		t.Errorf("Expected 1 attempt, got %d", retrieved.Attempts)
	}
}

func TestDefaultTaskManager_Complete(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{Type: "test_task"}
	task, _ := manager.Create(ctx, spec)
	manager.Start(ctx, task.ID)

	output := map[string]interface{}{"result": "success"}
	if err := manager.Complete(ctx, task.ID, output); err != nil {
		t.Fatalf("Failed to complete task: %v", err)
	}

	retrieved, _ := manager.Get(ctx, task.ID)
	if retrieved.State != TaskStateCompleted {
		t.Errorf("Expected state completed, got %s", retrieved.State)
	}

	if retrieved.Output == nil {
		t.Error("Expected output to be set")
	}
}

func TestDefaultTaskManager_Fail_WithRetry(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{
		Type:        "test_task",
		RetryPolicy: DefaultRetryPolicy(),
	}
	task, _ := manager.Create(ctx, spec)
	task.MaxAttempts = 3
	task.Attempts = 0
	manager.Update(ctx, task)
	manager.Start(ctx, task.ID)

	taskError := errors.New("execution failed")
	if err := manager.Fail(ctx, task.ID, taskError); err != nil {
		t.Fatalf("Failed to fail task: %v", err)
	}

	retrieved, _ := manager.Get(ctx, task.ID)
	// Should be retrying since we haven't exceeded max attempts
	if retrieved.State != TaskStateRetrying {
		t.Errorf("Expected state retrying, got %s", retrieved.State)
	}

	if retrieved.Error == nil {
		t.Error("Expected error to be set")
	}
}

func TestDefaultTaskManager_Fail_NoRetry(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{Type: "test_task"}
	task, _ := manager.Create(ctx, spec)
	task.MaxAttempts = 1
	task.Attempts = 1
	manager.Update(ctx, task)
	manager.Start(ctx, task.ID)

	taskError := errors.New("execution failed")
	if err := manager.Fail(ctx, task.ID, taskError); err != nil {
		t.Fatalf("Failed to fail task: %v", err)
	}

	retrieved, _ := manager.Get(ctx, task.ID)
	if retrieved.State != TaskStateFailed {
		t.Errorf("Expected state failed, got %s", retrieved.State)
	}
}

func TestDefaultTaskManager_Retry(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{Type: "test_task"}
	task, _ := manager.Create(ctx, spec)
	task.State = TaskStateFailed
	task.MaxAttempts = 3
	task.Attempts = 1
	manager.Update(ctx, task)

	if err := manager.Retry(ctx, task.ID); err != nil {
		t.Fatalf("Failed to retry task: %v", err)
	}

	retrieved, _ := manager.Get(ctx, task.ID)
	if retrieved.State != TaskStateScheduled {
		t.Errorf("Expected state scheduled, got %s", retrieved.State)
	}
}

func TestDefaultTaskManager_Cancel(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{Type: "test_task"}
	task, _ := manager.Create(ctx, spec)

	if err := manager.Cancel(ctx, task.ID); err != nil {
		t.Fatalf("Failed to cancel task: %v", err)
	}

	retrieved, _ := manager.Get(ctx, task.ID)
	if retrieved.State != TaskStateCancelled {
		t.Errorf("Expected state cancelled, got %s", retrieved.State)
	}
}

func TestDefaultTaskManager_Cancel_Terminal(t *testing.T) {
	store := NewInMemoryTaskStore()
	manager := NewDefaultTaskManager(store, nil)
	ctx := context.Background()

	spec := TaskSpec{Type: "test_task"}
	task, _ := manager.Create(ctx, spec)
	task.State = TaskStateCompleted
	manager.Update(ctx, task)

	if err := manager.Cancel(ctx, task.ID); err == nil {
		t.Error("Expected error when cancelling terminal task")
	}
}

func TestInMemoryTaskStore(t *testing.T) {
	store := NewInMemoryTaskStore()
	ctx := context.Background()

	// Test Save and Get
	task := &Task{
		ID:    "task-1",
		Spec:  TaskSpec{Type: "test"},
		State: TaskStatePending,
	}

	if err := store.Save(ctx, task); err != nil {
		t.Fatalf("Failed to save task: %v", err)
	}

	retrieved, err := store.Get(ctx, "task-1")
	if err != nil {
		t.Fatalf("Failed to get task: %v", err)
	}

	if retrieved.ID != "task-1" {
		t.Errorf("Expected task ID task-1, got %s", retrieved.ID)
	}

	// Test Delete
	if err := store.Delete(ctx, "task-1"); err != nil {
		t.Fatalf("Failed to delete task: %v", err)
	}

	_, err = store.Get(ctx, "task-1")
	if err == nil {
		t.Error("Expected error for deleted task")
	}

	// Test List
	task2 := &Task{ID: "task-2", Spec: TaskSpec{Type: "test"}, State: TaskStatePending}
	task3 := &Task{ID: "task-3", Spec: TaskSpec{Type: "other"}, State: TaskStateCompleted}
	store.Save(ctx, task2)
	store.Save(ctx, task3)

	tasks, err := store.List(ctx, TaskFilters{Type: "test"})
	if err != nil {
		t.Fatalf("Failed to list tasks: %v", err)
	}

	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}
}
