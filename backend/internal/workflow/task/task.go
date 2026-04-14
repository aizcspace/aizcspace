// Package task provides task management functionality for workflow engine
// Includes task state machine, retry mechanism, and persistence
package task

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

// TaskManager manages task lifecycle including state transitions and retries
type TaskManager interface {
	// Create creates a new task
	Create(ctx context.Context, spec TaskSpec) (*Task, error)
	// Get gets a task by ID
	Get(ctx context.Context, taskID string) (*Task, error)
	// Update updates a task
	Update(ctx context.Context, task *Task) error
	// Delete deletes a task
	Delete(ctx context.Context, taskID string) error
	// List lists tasks with filters
	List(ctx context.Context, filters TaskFilters) ([]*Task, error)
	// Start starts a task execution
	Start(ctx context.Context, taskID string) error
	// Complete completes a task execution
	Complete(ctx context.Context, taskID string, output interface{}) error
	// Fail fails a task execution
	Fail(ctx context.Context, taskID string, err error) error
	// Retry retries a failed task
	Retry(ctx context.Context, taskID string) error
	// Cancel cancels a task
	Cancel(ctx context.Context, taskID string) error
	// GetState gets the current state of a task
	GetState(ctx context.Context, taskID string) (TaskState, error)
}

// Task represents a task with its lifecycle state
type Task struct {
	ID             string                 `json:"id"`
	UserID         string                 `json:"user_id"`
	Type           string                 `json:"type"`
	State          TaskState              `json:"state"`
	PreviousState  TaskState              `json:"previous_state"`
	Spec           TaskSpec               `json:"spec"`
	Output         interface{}            `json:"output,omitempty"`
	Error          *TaskError             `json:"error,omitempty"`
	Attempts       int                    `json:"attempts"`
	MaxAttempts    int                    `json:"max_attempts"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
	ScheduledAt    *time.Time             `json:"scheduled_at,omitempty"`
	StartedAt      *time.Time             `json:"started_at,omitempty"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
	LastAttemptAt  *time.Time             `json:"last_attempt_at,omitempty"`
	NextAttemptAt  *time.Time             `json:"next_attempt_at,omitempty"`
	WorkerID       string                 `json:"worker_id,omitempty"`
	ExecutionID    string                 `json:"execution_id,omitempty"`
	NodeID         string                 `json:"node_id,omitempty"`
	WorkflowID     string                 `json:"workflow_id,omitempty"`
	Metadata       map[string]string      `json:"metadata,omitempty"`
}

// TaskState represents the state of a task
type TaskState string

const (
	TaskStatePending    TaskState = "pending"
	TaskStateScheduled  TaskState = "scheduled"
	TaskStateRunning    TaskState = "running"
	TaskStateCompleted  TaskState = "completed"
	TaskStateFailed     TaskState = "failed"
	TaskStateRetrying   TaskState = "retrying"
	TaskStateCancelled  TaskState = "cancelled"
	TaskStateTimeout    TaskState = "timeout"
)

// IsTerminal returns true if the state is terminal
func (s TaskState) IsTerminal() bool {
	return s == TaskStateCompleted || s == TaskStateFailed || 
		   s == TaskStateCancelled || s == TaskStateTimeout
}

// CanTransitionTo checks if transition to target state is valid
func (s TaskState) CanTransitionTo(target TaskState) bool {
	transitions := map[TaskState][]TaskState{
		TaskStatePending:   {TaskStateScheduled, TaskStateCancelled},
		TaskStateScheduled: {TaskStateRunning, TaskStateCancelled},
		TaskStateRunning:   {TaskStateCompleted, TaskStateFailed, TaskStateRetrying, TaskStateTimeout},
		TaskStateRetrying:  {TaskStateScheduled, TaskStateCancelled},
		TaskStateFailed:    {TaskStateRetrying, TaskStateScheduled, TaskStateCancelled},
		TaskStateCompleted: {},
		TaskStateCancelled: {},
		TaskStateTimeout:   {TaskStateRetrying, TaskStateCancelled},
	}

	valid, ok := transitions[s]
	if !ok {
		return false
	}

	for _, state := range valid {
		if state == target {
			return true
		}
	}
	return false
}

// TaskSpec defines the specification of a task
type TaskSpec struct {
	Type           string                 `json:"type"`
	UserID         string                 `json:"user_id"`
	Payload        map[string]interface{} `json:"payload"`
	Timeout        time.Duration          `json:"timeout"`
	RetryPolicy    RetryPolicy            `json:"retry_policy"`
	RequiredLabels map[string]string      `json:"required_labels,omitempty"`
	Priority       int                    `json:"priority"`
}

// RetryPolicy defines the retry policy for a task
type RetryPolicy struct {
	MaxAttempts  int           `json:"max_attempts"`
	InitialDelay time.Duration `json:"initial_delay"`
	MaxDelay     time.Duration `json:"max_delay"`
	Multiplier   float64       `json:"multiplier"`
	RetryableErrors []string   `json:"retryable_errors,omitempty"`
}

// DefaultRetryPolicy returns the default retry policy
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts:  3,
		InitialDelay: time.Second,
		MaxDelay:     time.Minute * 5,
		Multiplier:   2.0,
	}
}

// TaskError represents a task execution error
type TaskError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *TaskError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Details)
}

// TaskFilters provides filtering options for task listing
type TaskFilters struct {
	State       TaskState
	Type        string
	UserID      string
	WorkflowID  string
	ExecutionID string
	WorkerID    string
	Limit       int
	Offset      int
}

// NewTask creates a new task
func NewTask(spec TaskSpec) *Task {
	now := time.Now()
	return &Task{
		ID:          uuid.New().String(),
		UserID:      spec.UserID,
		State:       TaskStatePending,
		Spec:        spec,
		Attempts:    0,
		MaxAttempts: spec.RetryPolicy.MaxAttempts,
		CreatedAt:   now,
		UpdatedAt:   now,
		Metadata:    make(map[string]string),
	}
}

// ShouldRetry checks if the task should be retried
func (t *Task) ShouldRetry() bool {
	if t.State != TaskStateFailed && t.State != TaskStateTimeout {
		return false
	}
	return t.Attempts < t.MaxAttempts
}

// CalculateNextRetryDelay calculates the delay before the next retry
func (t *Task) CalculateNextRetryDelay() time.Duration {
	delay := t.Spec.RetryPolicy.InitialDelay
	for i := 0; i < t.Attempts-1; i++ {
		delay = time.Duration(float64(delay) * t.Spec.RetryPolicy.Multiplier)
		if delay > t.Spec.RetryPolicy.MaxDelay {
			delay = t.Spec.RetryPolicy.MaxDelay
			break
		}
	}
	return delay
}

// StateMachine manages task state transitions
type StateMachine struct {
	mu    sync.RWMutex
	tasks map[string]*Task
}

// NewStateMachine creates a new state machine
func NewStateMachine() *StateMachine {
	return &StateMachine{
		tasks: make(map[string]*Task),
	}
}

// Transition transitions a task to a new state
func (sm *StateMachine) Transition(taskID string, toState TaskState) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	task, ok := sm.tasks[taskID]
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}

	if !task.State.CanTransitionTo(toState) {
		return fmt.Errorf("invalid state transition from %s to %s", task.State, toState)
	}

	task.PreviousState = task.State
	task.State = toState
	task.UpdatedAt = time.Now()

	switch toState {
	case TaskStateRunning:
		now := time.Now()
		task.StartedAt = &now
		task.LastAttemptAt = &now
		task.Attempts++
	case TaskStateCompleted, TaskStateFailed, TaskStateCancelled, TaskStateTimeout:
		now := time.Now()
		task.CompletedAt = &now
	case TaskStateRetrying:
		delay := task.CalculateNextRetryDelay()
		nextAttempt := time.Now().Add(delay)
		task.NextAttemptAt = &nextAttempt
	}

	return nil
}

// Add adds a task to the state machine
func (sm *StateMachine) Add(task *Task) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.tasks[task.ID] = task
}

// Get gets a task from the state machine
func (sm *StateMachine) Get(taskID string) (*Task, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	task, ok := sm.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	return task, nil
}

// DefaultTaskManager implements TaskManager
type DefaultTaskManager struct {
	stateMachine *StateMachine
	store        TaskStore
	logger       *slog.Logger
	mu           sync.RWMutex
}

// TaskStore defines the interface for task persistence
type TaskStore interface {
	// Save saves a task
	Save(ctx context.Context, task *Task) error
	// Get gets a task by ID
	Get(ctx context.Context, taskID string) (*Task, error)
	// Delete deletes a task
	Delete(ctx context.Context, taskID string) error
	// List lists tasks with filters
	List(ctx context.Context, filters TaskFilters) ([]*Task, error)
	// UpdateState updates task state
	UpdateState(ctx context.Context, taskID string, state TaskState) error
}

// NewDefaultTaskManager creates a new default task manager
func NewDefaultTaskManager(store TaskStore, logger *slog.Logger) *DefaultTaskManager {
	if logger == nil {
		logger = slog.Default()
	}

	return &DefaultTaskManager{
		stateMachine: NewStateMachine(),
		store:        store,
		logger:       logger,
	}
}

// Create creates a new task
func (m *DefaultTaskManager) Create(ctx context.Context, spec TaskSpec) (*Task, error) {
	// Set default retry policy if not specified
	if spec.RetryPolicy.MaxAttempts == 0 {
		spec.RetryPolicy = DefaultRetryPolicy()
	}

	task := NewTask(spec)

	// Save to store
	if m.store != nil {
		if err := m.store.Save(ctx, task); err != nil {
			return nil, fmt.Errorf("failed to save task: %w", err)
		}
	}

	// Add to state machine
	m.stateMachine.Add(task)

	m.logger.Debug("Task created", "task_id", task.ID, "type", task.Spec.Type)
	return task, nil
}

// Get gets a task by ID
func (m *DefaultTaskManager) Get(ctx context.Context, taskID string) (*Task, error) {
	// Try state machine first
	task, err := m.stateMachine.Get(taskID)
	if err == nil {
		return task, nil
	}

	// Try store
	if m.store != nil {
		task, err = m.store.Get(ctx, taskID)
		if err == nil {
			m.stateMachine.Add(task)
			return task, nil
		}
	}

	return nil, fmt.Errorf("task not found: %s", taskID)
}

// Update updates a task
func (m *DefaultTaskManager) Update(ctx context.Context, task *Task) error {
	task.UpdatedAt = time.Now()

	if m.store != nil {
		if err := m.store.Save(ctx, task); err != nil {
			return fmt.Errorf("failed to save task: %w", err)
		}
	}

	m.stateMachine.Add(task)
	return nil
}

// Delete deletes a task
func (m *DefaultTaskManager) Delete(ctx context.Context, taskID string) error {
	if m.store != nil {
		if err := m.store.Delete(ctx, taskID); err != nil {
			return fmt.Errorf("failed to delete task: %w", err)
		}
	}

	// Note: We don't remove from state machine to maintain state history
	return nil
}

// List lists tasks with filters
func (m *DefaultTaskManager) List(ctx context.Context, filters TaskFilters) ([]*Task, error) {
	if m.store != nil {
		return m.store.List(ctx, filters)
	}

	// Fallback to in-memory listing
	tasks := make([]*Task, 0)
	// Note: This is a simplified version. In production, iterate through state machine
	return tasks, nil
}

// Start starts a task execution
func (m *DefaultTaskManager) Start(ctx context.Context, taskID string) error {
	task, err := m.stateMachine.Get(taskID)
	if err != nil {
		return err
	}

	// If task is pending, transition through scheduled first
	if task.State == TaskStatePending {
		if err := m.stateMachine.Transition(taskID, TaskStateScheduled); err != nil {
			return err
		}
	}

	if err := m.stateMachine.Transition(taskID, TaskStateRunning); err != nil {
		return err
	}

	if m.store != nil {
		if err := m.store.UpdateState(ctx, taskID, TaskStateRunning); err != nil {
			return fmt.Errorf("failed to update task state: %w", err)
		}
	}

	m.logger.Debug("Task started", "task_id", taskID)
	return nil
}

// Complete completes a task execution
func (m *DefaultTaskManager) Complete(ctx context.Context, taskID string, output interface{}) error {
	task, err := m.stateMachine.Get(taskID)
	if err != nil {
		return err
	}

	task.Output = output

	if err := m.stateMachine.Transition(taskID, TaskStateCompleted); err != nil {
		return err
	}

	if m.store != nil {
		if err := m.store.Save(ctx, task); err != nil {
			return fmt.Errorf("failed to save task: %w", err)
		}
	}

	m.logger.Debug("Task completed", "task_id", taskID)
	return nil
}

// Fail fails a task execution
func (m *DefaultTaskManager) Fail(ctx context.Context, taskID string, execErr error) error {
	task, err := m.stateMachine.Get(taskID)
	if err != nil {
		return err
	}

	task.Error = &TaskError{
		Code:    "EXECUTION_ERROR",
		Message: execErr.Error(),
	}

	// Check if should retry (running tasks can be retried if attempts remain)
	if task.Attempts < task.MaxAttempts {
		if err := m.stateMachine.Transition(taskID, TaskStateRetrying); err != nil {
			return err
		}
	} else {
		if err := m.stateMachine.Transition(taskID, TaskStateFailed); err != nil {
			return err
		}
	}

	if m.store != nil {
		if err := m.store.Save(ctx, task); err != nil {
			return fmt.Errorf("failed to save task: %w", err)
		}
	}

	m.logger.Debug("Task failed", "task_id", taskID, "retry", task.ShouldRetry())
	return nil
}

// Retry retries a failed task
func (m *DefaultTaskManager) Retry(ctx context.Context, taskID string) error {
	task, err := m.stateMachine.Get(taskID)
	if err != nil {
		return err
	}

	if !task.ShouldRetry() {
		return errors.New("task cannot be retried")
	}

	if err := m.stateMachine.Transition(taskID, TaskStateScheduled); err != nil {
		return err
	}

	if m.store != nil {
		if err := m.store.Save(ctx, task); err != nil {
			return fmt.Errorf("failed to save task: %w", err)
		}
	}

	m.logger.Debug("Task scheduled for retry", "task_id", taskID, "attempt", task.Attempts)
	return nil
}

// Cancel cancels a task
func (m *DefaultTaskManager) Cancel(ctx context.Context, taskID string) error {
	task, err := m.stateMachine.Get(taskID)
	if err != nil {
		return err
	}

	if task.State.IsTerminal() {
		return fmt.Errorf("cannot cancel task in terminal state: %s", task.State)
	}

	if err := m.stateMachine.Transition(taskID, TaskStateCancelled); err != nil {
		return err
	}

	if m.store != nil {
		if err := m.store.UpdateState(ctx, taskID, TaskStateCancelled); err != nil {
			return fmt.Errorf("failed to update task state: %w", err)
		}
	}

	m.logger.Debug("Task cancelled", "task_id", taskID)
	return nil
}

// GetState gets the current state of a task
func (m *DefaultTaskManager) GetState(ctx context.Context, taskID string) (TaskState, error) {
	task, err := m.stateMachine.Get(taskID)
	if err != nil {
		return "", err
	}

	return task.State, nil
}

// RetryHandler handles task retries with backoff
type RetryHandler struct {
	maxRetries  int
	baseDelay   time.Duration
	maxDelay    time.Duration
	multiplier  float64
	logger      *slog.Logger
}

// NewRetryHandler creates a new retry handler
func NewRetryHandler(maxRetries int, baseDelay, maxDelay time.Duration, multiplier float64, logger *slog.Logger) *RetryHandler {
	if logger == nil {
		logger = slog.Default()
	}

	return &RetryHandler{
		maxRetries: maxRetries,
		baseDelay:  baseDelay,
		maxDelay:   maxDelay,
		multiplier: multiplier,
		logger:     logger,
	}
}

// CalculateDelay calculates the delay for a retry attempt
func (h *RetryHandler) CalculateDelay(attempt int) time.Duration {
	delay := h.baseDelay
	for i := 0; i < attempt; i++ {
		delay = time.Duration(float64(delay) * h.multiplier)
		if delay > h.maxDelay {
			delay = h.maxDelay
			break
		}
	}
	return delay
}

// IsRetryable checks if an error is retryable
func (h *RetryHandler) IsRetryable(err error, retryableErrors []string) bool {
	if err == nil {
		return false
	}

	if len(retryableErrors) == 0 {
		return true // Default to retryable
	}

	errStr := err.Error()
	for _, code := range retryableErrors {
		if code == errStr {
			return true
		}
	}

	return false
}

// InMemoryTaskStore implements TaskStore in memory
type InMemoryTaskStore struct {
	tasks map[string]*Task
	mu    sync.RWMutex
}

// NewInMemoryTaskStore creates a new in-memory task store
func NewInMemoryTaskStore() *InMemoryTaskStore {
	return &InMemoryTaskStore{
		tasks: make(map[string]*Task),
	}
}

// Save saves a task
func (s *InMemoryTaskStore) Save(ctx context.Context, task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.UpdatedAt = time.Now()
	s.tasks[task.ID] = task
	return nil
}

// Get gets a task
func (s *InMemoryTaskStore) Get(ctx context.Context, taskID string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	return task, nil
}

// Delete deletes a task
func (s *InMemoryTaskStore) Delete(ctx context.Context, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tasks, taskID)
	return nil
}

// List lists tasks
func (s *InMemoryTaskStore) List(ctx context.Context, filters TaskFilters) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Task, 0)
	for _, task := range s.tasks {
		if filters.State != "" && task.State != filters.State {
			continue
		}
		if filters.Type != "" && task.Spec.Type != filters.Type {
			continue
		}
		if filters.WorkflowID != "" && task.WorkflowID != filters.WorkflowID {
			continue
		}
		result = append(result, task)
	}

	return result, nil
}

// UpdateState updates task state
func (s *InMemoryTaskStore) UpdateState(ctx context.Context, taskID string, state TaskState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.State = state
	task.UpdatedAt = time.Now()
	return nil
}
