// Package engine provides task scheduling functionality
package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Scheduler manages task scheduling and execution
type Scheduler interface {
	// Schedule schedules a task for execution
	Schedule(ctx context.Context, task *Task) error

	// GetTask gets a task by ID
	GetTask(ctx context.Context, taskID string) (*Task, error)

	// CancelTask cancels a scheduled task
	CancelTask(ctx context.Context, taskID string) error

	// ListTasks lists tasks with optional filters
	ListTasks(ctx context.Context, workflowID string, status TaskStatus) ([]*Task, error)

	// Start starts the scheduler
	Start(ctx context.Context) error

	// Stop stops the scheduler
	Stop() error
}

// Task represents a scheduled task
type Task struct {
	ID          string                 `json:"id"`
	Type        TaskType               `json:"type"`
	Workflow    *models.Workflow       `json:"workflow"`
	ExecutionID string                 `json:"execution_id"`
	Inputs      map[string]interface{} `json:"inputs"`
	Status      TaskStatus             `json:"status"`
	Priority    int                    `json:"priority"`
	ScheduledAt time.Time              `json:"scheduled_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetries  int                    `json:"max_retries"`
	Error       string                 `json:"error,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// TaskType represents the type of task
type TaskType string

const (
	TaskTypeExecution TaskType = "execution"
	TaskTypeRetry     TaskType = "retry"
	TaskTypeCron      TaskType = "cron"
)

// TaskStatus represents task status
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// NATSScheduler implements Scheduler using NATS JetStream
type NATSScheduler struct {
	nc         *nats.Conn
	js         jetstream.JetStream
	consumer   jetstream.Consumer
	taskStream string
	workQueue  string
	mu         sync.RWMutex
	handlers   map[TaskType]TaskHandler
	tasks      map[string]*Task
	logger     *slog.Logger
	started    bool
	cancelFunc context.CancelFunc
}

// TaskHandler handles task execution
type TaskHandler func(ctx context.Context, task *Task) error

// NATSSchedulerConfig holds NATS scheduler configuration
type NATSSchedulerConfig struct {
	NATSURL      string
	StreamName   string
	ConsumerName string
	MaxRetries   int
}

// DefaultNATSSchedulerConfig returns default configuration
func DefaultNATSSchedulerConfig() NATSSchedulerConfig {
	return NATSSchedulerConfig{
		NATSURL:      "nats://localhost:4222",
		StreamName:   "WORKFLOW_TASKS",
		ConsumerName: "workflow-worker",
		MaxRetries:   3,
	}
}

// NewNATSScheduler creates a new NATS-based scheduler
func NewNATSScheduler(config NATSSchedulerConfig, logger *slog.Logger) (*NATSScheduler, error) {
	if logger == nil {
		logger = slog.Default()
	}

	return &NATSScheduler{
		taskStream: config.StreamName,
		workQueue:  config.ConsumerName,
		handlers:   make(map[TaskType]TaskHandler),
		tasks:      make(map[string]*Task),
		logger:     logger,
	}, nil
}

// Connect establishes connection to NATS
func (s *NATSScheduler) Connect(ctx context.Context) error {
	config := DefaultNATSSchedulerConfig()

	// Connect to NATS
	nc, err := nats.Connect(config.NATSURL)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	s.nc = nc

	// Create JetStream context
	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return fmt.Errorf("failed to create JetStream: %w", err)
	}
	s.js = js

	// Create or get stream
	stream, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name:      s.taskStream,
		Subjects:  []string{"WORKFLOW.*"},
		Retention: jetstream.WorkQueuePolicy,
		MaxMsgs:   100000,
		MaxAge:    time.Hour * 24 * 7,
	})
	if err != nil {
		if err.Error() == "stream name already in use" {
			stream, err = js.Stream(ctx, s.taskStream)
			if err != nil {
				return fmt.Errorf("failed to get stream: %w", err)
			}
		} else {
			return fmt.Errorf("failed to create stream: %w", err)
		}
	}

	// Create consumer
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Name:          s.workQueue,
		Durable:       s.workQueue,
		FilterSubject: "WORKFLOW.EXECUTION",
		MaxDeliver:    3,
	})
	if err != nil {
		return fmt.Errorf("failed to create consumer: %w", err)
	}
	s.consumer = consumer

	s.logger.Info("Connected to NATS JetStream", "stream", s.taskStream)
	return nil
}

// Schedule schedules a task for execution
func (s *NATSScheduler) Schedule(ctx context.Context, task *Task) error {
	if s.js == nil {
		return fmt.Errorf("scheduler not connected")
	}

	// Serialize task
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	// Publish to appropriate subject
	subject := fmt.Sprintf("WORKFLOW.%s", task.Type)
	_, err = s.js.Publish(ctx, subject, data)
	if err != nil {
		return fmt.Errorf("failed to publish task: %w", err)
	}

	task.Status = TaskStatusPending
	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()
	s.logger.Debug("Task scheduled", "task_id", task.ID, "type", task.Type)
	return nil
}

// ScheduleWithDelay schedules a task with a delay
func (s *NATSScheduler) ScheduleWithDelay(ctx context.Context, task *Task, delay time.Duration) error {
	if s.js == nil {
		return fmt.Errorf("scheduler not connected")
	}

	// Use delayed message (if supported) or manual scheduling
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	subject := fmt.Sprintf("WORKFLOW.%s", task.Type)

	// For now, just schedule immediately with a goroutine for delay
	// In production, use proper delayed messaging
	go func() {
		time.Sleep(delay)
		s.js.Publish(ctx, subject, data)
	}()

	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	s.logger.Debug("Task scheduled with delay", "task_id", task.ID, "delay", delay)
	return nil
}

// GetTask gets a task by ID
func (s *NATSScheduler) GetTask(ctx context.Context, taskID string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	// Return a copy to avoid races
	taskCopy := *task
	return &taskCopy, nil
}

// CancelTask cancels a scheduled task
func (s *NATSScheduler) CancelTask(ctx context.Context, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}

	if task.Status == TaskStatusCompleted || task.Status == TaskStatusFailed || task.Status == TaskStatusCancelled {
		return fmt.Errorf("task cannot be cancelled in status: %s", task.Status)
	}

	task.Status = TaskStatusCancelled
	return nil
}

// ListTasks lists tasks with optional filters
func (s *NATSScheduler) ListTasks(ctx context.Context, workflowID string, status TaskStatus) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		if workflowID != "" && (task.Workflow == nil || task.Workflow.ID != workflowID) {
			continue
		}
		if status != "" && task.Status != status {
			continue
		}
		taskCopy := *task
		result = append(result, &taskCopy)
	}

	return result, nil
}

// RegisterHandler registers a handler for a task type
func (s *NATSScheduler) RegisterHandler(taskType TaskType, handler TaskHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[taskType] = handler
}

// Start starts the scheduler and begins consuming messages
func (s *NATSScheduler) Start(ctx context.Context) error {
	if s.consumer == nil {
		return fmt.Errorf("consumer not initialized, call Connect first")
	}

	if s.started {
		return nil
	}

	ctx, cancel := context.WithCancel(ctx)
	s.cancelFunc = cancel

	s.started = true
	s.logger.Info("Scheduler started")

	// Start consuming messages
	cons, err := s.consumer.Consume(func(msg jetstream.Msg) {
		s.handleMessage(ctx, msg)
	})
	if err != nil {
		return fmt.Errorf("failed to start consumer: %w", err)
	}

	go func() {
		<-ctx.Done()
		cons.Stop()
	}()

	return nil
}

// Stop stops the scheduler
func (s *NATSScheduler) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return nil
	}

	if s.cancelFunc != nil {
		s.cancelFunc()
	}

	if s.nc != nil {
		s.nc.Close()
	}

	s.started = false
	s.logger.Info("Scheduler stopped")
	return nil
}

// handleMessage processes a received message
func (s *NATSScheduler) handleMessage(ctx context.Context, msg jetstream.Msg) {
	// Deserialize task
	var task Task
	if err := json.Unmarshal(msg.Data(), &task); err != nil {
		s.logger.Error("Failed to unmarshal task", "error", err)
		msg.Nak()
		return
	}

	// Get handler
	s.mu.RLock()
	handler, ok := s.handlers[task.Type]
	s.mu.RUnlock()

	if !ok {
		s.logger.Error("No handler for task type", "type", task.Type)
		msg.Term()
		return
	}

	// Execute task
	now := time.Now()
	task.StartedAt = &now
	task.Status = TaskStatusRunning

	// Track in-memory state
	s.mu.Lock()
	if tracked, ok := s.tasks[task.ID]; ok {
		tracked.Status = TaskStatusRunning
		tracked.StartedAt = &now
	}
	s.mu.Unlock()

	if err := handler(ctx, &task); err != nil {
		s.logger.Error("Task execution failed", "task_id", task.ID, "error", err)
		task.Status = TaskStatusFailed
		task.Error = err.Error()

		s.mu.Lock()
		if tracked, ok := s.tasks[task.ID]; ok {
			tracked.Status = TaskStatusFailed
			tracked.Error = err.Error()

			// Check retry
			if tracked.RetryCount < tracked.MaxRetries {
				tracked.RetryCount++
				tracked.Status = TaskStatusPending
				// Re-queue for retry
				s.mu.Unlock()
				s.ScheduleWithDelay(ctx, tracked, time.Second*time.Duration(tracked.RetryCount))
				msg.Nak()
				return
			}
		}
		s.mu.Unlock()

		msg.Nak()
		return
	}

	// Task completed successfully
	completedAt := time.Now()
	task.CompletedAt = &completedAt
	task.Status = TaskStatusCompleted

	s.mu.Lock()
	if tracked, ok := s.tasks[task.ID]; ok {
		tracked.Status = TaskStatusCompleted
		tracked.CompletedAt = &completedAt
	}
	s.mu.Unlock()

	msg.Ack()
	s.logger.Debug("Task completed", "task_id", task.ID)
}

// InMemoryScheduler is an in-memory implementation for testing
type InMemoryScheduler struct {
	tasks    map[string]*Task
	handlers map[TaskType]TaskHandler
	mu       sync.RWMutex
	running  bool
	wg       sync.WaitGroup
	stopChan chan struct{}
	logger   *slog.Logger
}

// NewInMemoryScheduler creates a new in-memory scheduler
func NewInMemoryScheduler(logger *slog.Logger) *InMemoryScheduler {
	if logger == nil {
		logger = slog.Default()
	}
	return &InMemoryScheduler{
		tasks:    make(map[string]*Task),
		handlers: make(map[TaskType]TaskHandler),
		stopChan: make(chan struct{}),
		logger:   logger,
	}
}

// Schedule implements Scheduler
func (s *InMemoryScheduler) Schedule(ctx context.Context, task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return fmt.Errorf("scheduler is not running")
	}

	task.Status = TaskStatusPending
	task.ScheduledAt = time.Now()
	s.tasks[task.ID] = task

	// Execute immediately in background
	s.wg.Add(1)
	go s.executeTask(ctx, task)

	return nil
}

// GetTask implements Scheduler
func (s *InMemoryScheduler) GetTask(ctx context.Context, taskID string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	return task, nil
}

// CancelTask implements Scheduler
func (s *InMemoryScheduler) CancelTask(ctx context.Context, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.Status = TaskStatusCancelled
	return nil
}

// ListTasks implements Scheduler
func (s *InMemoryScheduler) ListTasks(ctx context.Context, workflowID string, status TaskStatus) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Task, 0)
	for _, task := range s.tasks {
		if workflowID != "" && task.Workflow != nil && task.Workflow.ID != workflowID {
			continue
		}
		if status != "" && task.Status != status {
			continue
		}
		result = append(result, task)
	}

	return result, nil
}

// RegisterHandler registers a handler
func (s *InMemoryScheduler) RegisterHandler(taskType TaskType, handler TaskHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[taskType] = handler
}

// Start implements Scheduler
func (s *InMemoryScheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil
	}

	s.running = true
	s.logger.Info("InMemory scheduler started")
	return nil
}

// Stop implements Scheduler
func (s *InMemoryScheduler) Stop() error {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = false
	close(s.stopChan)
	s.mu.Unlock()

	s.wg.Wait()
	s.logger.Info("InMemory scheduler stopped")
	return nil
}

// executeTask executes a task
func (s *InMemoryScheduler) executeTask(ctx context.Context, task *Task) {
	defer s.wg.Done()

	s.mu.RLock()
	handler, ok := s.handlers[task.Type]
	s.mu.RUnlock()

	if !ok {
		s.logger.Error("No handler for task type", "type", task.Type)
		return
	}

	now := time.Now()
	task.StartedAt = &now
	task.Status = TaskStatusRunning

	if err := handler(ctx, task); err != nil {
		s.logger.Error("Task execution failed", "task_id", task.ID, "error", err)
		task.Status = TaskStatusFailed
		task.Error = err.Error()
		return
	}

	completedAt := time.Now()
	task.CompletedAt = &completedAt
	task.Status = TaskStatusCompleted
}
