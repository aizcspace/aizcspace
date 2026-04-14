// Package scheduler provides task scheduling functionality for workflow engine
// Inspired by Hatchet's task scheduling with NATS JetStream support
package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/robfig/cron/v3"
)

// Scheduler defines the interface for task scheduling
type Scheduler interface {
	// Schedule schedules a task for execution
	Schedule(ctx context.Context, task *Task) error
	// ScheduleDelayed schedules a task to be executed after a delay
	ScheduleDelayed(ctx context.Context, task *Task, delay time.Duration) error
	// ScheduleCron schedules a task with a cron expression
	ScheduleCron(ctx context.Context, scheduleID string, cron string, task *Task) error
	// Cancel cancels a scheduled task
	Cancel(ctx context.Context, taskID string) error
	// GetTask gets a task by ID
	GetTask(ctx context.Context, taskID string) (*Task, error)
	// ListTasks lists all tasks with optional filters
	ListTasks(ctx context.Context, filters TaskFilters) ([]*Task, error)
	// Start starts the scheduler
	Start(ctx context.Context) error
	// Stop stops the scheduler
	Stop() error
}

// Task represents a unit of work to be scheduled
type Task struct {
	ID             string                 `json:"id"`
	Type           TaskType               `json:"type"`
	Status         TaskStatus             `json:"status"`
	Priority       int                    `json:"priority"`
	Payload        map[string]interface{} `json:"payload"`
	WorkflowID     string                 `json:"workflow_id,omitempty"`
	ExecutionID    string                 `json:"execution_id,omitempty"`
	NodeID         string                 `json:"node_id,omitempty"`
	ScheduledAt    time.Time              `json:"scheduled_at"`
	ExecuteAt      *time.Time             `json:"execute_at,omitempty"`
	StartedAt      *time.Time             `json:"started_at,omitempty"`
	CompletedAt    *time.Time             `json:"completed_at,omitempty"`
	MaxRetries     int                    `json:"max_retries"`
	RetryCount     int                    `json:"retry_count"`
	RetryDelay     time.Duration          `json:"retry_delay"`
	Timeout        time.Duration          `json:"timeout"`
	WorkerID       string                 `json:"worker_id,omitempty"`
	RequiredLabels map[string]string      `json:"required_labels,omitempty"`
	Error          string                 `json:"error,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// TaskType represents the type of task
type TaskType string

const (
	TaskTypeWorkflow  TaskType = "workflow"
	TaskTypeNode      TaskType = "node"
	TaskTypeScheduled TaskType = "scheduled"
	TaskTypeCron      TaskType = "cron"
	TaskTypeDelay     TaskType = "delay"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusScheduled  TaskStatus = "scheduled"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCancelled  TaskStatus = "cancelled"
	TaskStatusRetrying   TaskStatus = "retrying"
)

// TaskFilters provides filtering options for task listing
type TaskFilters struct {
	Status      TaskStatus
	Type        TaskType
	WorkflowID  string
	ExecutionID string
	WorkerID    string
	Limit       int
	Offset      int
}

// NewTask creates a new task with default values
func NewTask(taskType TaskType, payload map[string]interface{}) *Task {
	now := time.Now()
	return &Task{
		ID:          uuid.New().String(),
		Type:        taskType,
		Status:      TaskStatusPending,
		Priority:    5, // Default priority (1-10)
		Payload:     payload,
		ScheduledAt: now,
		MaxRetries:  3,
		RetryDelay:  time.Second * 5,
		Timeout:     time.Minute * 5,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// ShouldRetry checks if the task should be retried
func (t *Task) ShouldRetry() bool {
	return t.RetryCount < t.MaxRetries && t.Status == TaskStatusFailed
}

// IncrementRetry increments the retry count and updates status
func (t *Task) IncrementRetry() {
	t.RetryCount++
	t.Status = TaskStatusRetrying
	t.UpdatedAt = time.Now()
}

// CalculateNextRetryDelay calculates the next retry delay with exponential backoff
func (t *Task) CalculateNextRetryDelay() time.Duration {
	if t.RetryDelay == 0 {
		t.RetryDelay = time.Second
	}
	if t.RetryCount <= 0 {
		return t.RetryDelay
	}
	// Exponential backoff: delay * 2^(retryCount-1)
	return t.RetryDelay * time.Duration(1<<(t.RetryCount-1))
}

// NATSScheduler implements Scheduler using NATS JetStream
type NATSScheduler struct {
	nc              *nats.Conn
	js              jetstream.JetStream
	taskStream      jetstream.Stream
	queue           string
	priorityQueues  map[int]string // priority -> queue name
	tasks           map[string]*Task
	cronJobs        map[string]*CronJob
	mu              sync.RWMutex
	logger          *slog.Logger
	ctx             context.Context
	cancel          context.CancelFunc
	wg              sync.WaitGroup
	enablePriority  bool
	maxPriority     int
}

// CronJob represents a scheduled cron job
type CronJob struct {
	ID       string
	Schedule string
	Task     *Task
	NextRun  time.Time
	Active   bool
}

// NATSSchedulerConfig holds configuration for NATS scheduler
type NATSSchedulerConfig struct {
	NATSURL        string
	Queue          string
	EnablePriority bool
	MaxPriority    int
}

// DefaultNATSSchedulerConfig returns default configuration
func DefaultNATSSchedulerConfig() NATSSchedulerConfig {
	return NATSSchedulerConfig{
		NATSURL:        "nats://localhost:4222",
		Queue:          "WORKFLOW.TASKS",
		EnablePriority: true,
		MaxPriority:    10,
	}
}

// NewNATSScheduler creates a new NATS-based scheduler
func NewNATSScheduler(config NATSSchedulerConfig, logger *slog.Logger) *NATSScheduler {
	if logger == nil {
		logger = slog.Default()
	}

	priorityQueues := make(map[int]string)
	if config.EnablePriority {
		for i := 1; i <= config.MaxPriority; i++ {
			priorityQueues[i] = fmt.Sprintf("%s.P%d", config.Queue, i)
		}
	}

	return &NATSScheduler{
		queue:          config.Queue,
		priorityQueues: priorityQueues,
		tasks:          make(map[string]*Task),
		cronJobs:       make(map[string]*CronJob),
		logger:         logger,
		enablePriority: config.EnablePriority,
		maxPriority:    config.MaxPriority,
	}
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

	// Create task stream
	stream, err := js.CreateStream(ctx, jetstream.StreamConfig{
		Name:      "WORKFLOW_TASKS",
		Subjects:  []string{"WORKFLOW.TASKS.*", "WORKFLOW.DELAYED", "WORKFLOW.CRON"},
		Retention: jetstream.WorkQueuePolicy,
		MaxMsgs:   10000000,
		MaxAge:    time.Hour * 24 * 7, // 7 days
	})
	if err != nil {
		// Stream might already exist
		stream, err = js.Stream(ctx, "WORKFLOW_TASKS")
		if err != nil {
			return fmt.Errorf("failed to get/create stream: %w", err)
		}
	}
	s.taskStream = stream

	s.logger.Info("Scheduler connected to NATS")
	return nil
}

// Start starts the scheduler
func (s *NATSScheduler) Start(ctx context.Context) error {
	if s.nc == nil {
		return fmt.Errorf("scheduler not connected, call Connect first")
	}

	s.ctx, s.cancel = context.WithCancel(ctx)

	// Start delayed task processor
	s.wg.Add(1)
	go s.delayedTaskProcessor()

	// Start cron scheduler
	s.wg.Add(1)
	go s.cronScheduler()

	s.logger.Info("Scheduler started")
	return nil
}

// Stop stops the scheduler
func (s *NATSScheduler) Stop() error {
	if s.cancel != nil {
		s.cancel()
	}

	s.wg.Wait()

	if s.nc != nil {
		s.nc.Close()
	}

	s.logger.Info("Scheduler stopped")
	return nil
}

// Schedule schedules a task for immediate execution
func (s *NATSScheduler) Schedule(ctx context.Context, task *Task) error {
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	task.Status = TaskStatusScheduled
	task.ScheduledAt = time.Now()
	task.UpdatedAt = time.Now()

	// Store task
	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	// Serialize task
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	// Determine queue based on priority
	queue := s.getPriorityQueue(task.Priority)

	// Publish to NATS
	_, err = s.js.Publish(ctx, queue, data)
	if err != nil {
		task.Status = TaskStatusFailed
		task.Error = err.Error()
		return fmt.Errorf("failed to schedule task: %w", err)
	}

	s.logger.Debug("Task scheduled", "task_id", task.ID, "type", task.Type, "priority", task.Priority)
	return nil
}

// ScheduleDelayed schedules a task to be executed after a delay
func (s *NATSScheduler) ScheduleDelayed(ctx context.Context, task *Task, delay time.Duration) error {
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	executeAt := time.Now().Add(delay)
	task.ExecuteAt = &executeAt
	task.Status = TaskStatusScheduled
	task.UpdatedAt = time.Now()

	// Store task
	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	// Create delayed task payload
	delayedTask := &DelayedTask{
		Task:      task,
		ExecuteAt: executeAt,
	}

	data, err := json.Marshal(delayedTask)
	if err != nil {
		return fmt.Errorf("failed to marshal delayed task: %w", err)
	}

	// Publish to delayed queue
	_, err = s.js.Publish(ctx, "WORKFLOW.DELAYED", data)
	if err != nil {
		return fmt.Errorf("failed to schedule delayed task: %w", err)
	}

	s.logger.Debug("Delayed task scheduled", "task_id", task.ID, "delay", delay)
	return nil
}

// ScheduleCron schedules a task with a cron expression
func (s *NATSScheduler) ScheduleCron(ctx context.Context, scheduleID string, cronExpr string, task *Task) error {
	if scheduleID == "" {
		scheduleID = uuid.New().String()
	}

	// Store cron job
	s.mu.Lock()
	s.cronJobs[scheduleID] = &CronJob{
		ID:       scheduleID,
		Schedule: cronExpr,
		Task:     task,
		Active:   true,
	}
	s.mu.Unlock()

	s.logger.Info("Cron job scheduled", "schedule_id", scheduleID, "cron", cronExpr)
	return nil
}

// Cancel cancels a scheduled task
func (s *NATSScheduler) Cancel(ctx context.Context, taskID string) error {
	s.mu.Lock()
	task, ok := s.tasks[taskID]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("task not found: %s", taskID)
	}

	if task.Status == TaskStatusRunning {
		s.mu.Unlock()
		return fmt.Errorf("cannot cancel running task: %s", taskID)
	}

	task.Status = TaskStatusCancelled
	task.UpdatedAt = time.Now()
	s.mu.Unlock()

	s.logger.Debug("Task cancelled", "task_id", taskID)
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

	// Return a copy
	taskCopy := *task
	return &taskCopy, nil
}

// ListTasks lists all tasks with optional filters
func (s *NATSScheduler) ListTasks(ctx context.Context, filters TaskFilters) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Task, 0)
	count := 0

	for _, task := range s.tasks {
		// Apply filters
		if filters.Status != "" && task.Status != filters.Status {
			continue
		}
		if filters.Type != "" && task.Type != filters.Type {
			continue
		}
		if filters.WorkflowID != "" && task.WorkflowID != filters.WorkflowID {
			continue
		}
		if filters.ExecutionID != "" && task.ExecutionID != filters.ExecutionID {
			continue
		}
		if filters.WorkerID != "" && task.WorkerID != filters.WorkerID {
			continue
		}

		// Apply offset
		if filters.Offset > 0 && count < filters.Offset {
			count++
			continue
		}

		// Add to result
		taskCopy := *task
		result = append(result, &taskCopy)

		// Apply limit
		if filters.Limit > 0 && len(result) >= filters.Limit {
			break
		}
	}

	return result, nil
}

// getPriorityQueue returns the queue name for a given priority
func (s *NATSScheduler) getPriorityQueue(priority int) string {
	if !s.enablePriority {
		return s.queue
	}

	// Clamp priority to valid range
	if priority < 1 {
		priority = 1
	}
	if priority > s.maxPriority {
		priority = s.maxPriority
	}

	if queue, ok := s.priorityQueues[priority]; ok {
		return queue
	}

	return s.queue
}

// delayedTaskProcessor processes delayed tasks
func (s *NATSScheduler) delayedTaskProcessor() {
	defer s.wg.Done()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.processDelayedTasks()
		}
	}
}

// processDelayedTasks checks and executes due delayed tasks
func (s *NATSScheduler) processDelayedTasks() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for _, task := range s.tasks {
		if task.Status != TaskStatusScheduled || task.ExecuteAt == nil {
			continue
		}

		if now.After(*task.ExecuteAt) || now.Equal(*task.ExecuteAt) {
			// Move to ready queue
			task.ExecuteAt = nil
			go func(t *Task) {
				if err := s.Schedule(s.ctx, t); err != nil {
					s.logger.Error("Failed to schedule delayed task", "task_id", t.ID, "error", err)
				}
			}(task)
		}
	}
}

// cronScheduler processes cron jobs
func (s *NATSScheduler) cronScheduler() {
	defer s.wg.Done()

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.processCronJobs()
		}
	}
}

// processCronJobs checks and executes due cron jobs
func (s *NATSScheduler) processCronJobs() {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	for _, job := range s.cronJobs {
		if !job.Active {
			continue
		}

		// Simple check - in production, use a proper cron parser
		if now.After(job.NextRun) || now.Equal(job.NextRun) {
			// Create task copy and schedule
			taskCopy := *job.Task
			taskCopy.ID = uuid.New().String()
			go func(t *Task) {
				if err := s.Schedule(s.ctx, t); err != nil {
					s.logger.Error("Failed to schedule cron task", "task_id", t.ID, "error", err)
				}
			}(&taskCopy)

			// Update next run time (simplified - assumes every minute)
			job.NextRun = now.Add(time.Minute)
		}
	}
}

// DelayedTask represents a delayed task
type DelayedTask struct {
	Task      *Task     `json:"task"`
	ExecuteAt time.Time `json:"execute_at"`
}

// MemoryScheduler implements Scheduler in memory (for testing/development)
type MemoryScheduler struct {
	tasks    map[string]*Task
	cronJobs map[string]*CronJob
	queue    chan *Task
	mu       sync.RWMutex
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	logger   *slog.Logger
}

// NewMemoryScheduler creates a new in-memory scheduler
func NewMemoryScheduler(bufferSize int, logger *slog.Logger) *MemoryScheduler {
	if logger == nil {
		logger = slog.Default()
	}

	return &MemoryScheduler{
		tasks:    make(map[string]*Task),
		cronJobs: make(map[string]*CronJob),
		queue:    make(chan *Task, bufferSize),
		logger:   logger,
	}
}

// Start starts the memory scheduler
func (s *MemoryScheduler) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)

	// Start cron job processor
	s.wg.Add(1)
	go s.cronScheduler()

	s.logger.Info("Memory scheduler started")
	return nil
}

// Stop stops the memory scheduler
func (s *MemoryScheduler) Stop() error {
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
	close(s.queue)
	s.logger.Info("Memory scheduler stopped")
	return nil
}

// Schedule schedules a task
func (s *MemoryScheduler) Schedule(ctx context.Context, task *Task) error {
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	task.Status = TaskStatusScheduled
	task.ScheduledAt = time.Now()
	task.UpdatedAt = time.Now()

	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	select {
	case s.queue <- task:
		s.logger.Debug("Task scheduled (memory)", "task_id", task.ID)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ScheduleDelayed schedules a delayed task
func (s *MemoryScheduler) ScheduleDelayed(ctx context.Context, task *Task, delay time.Duration) error {
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	go func() {
		select {
		case <-time.After(delay):
			if err := s.Schedule(ctx, task); err != nil {
				s.logger.Error("Failed to schedule delayed task", "task_id", task.ID, "error", err)
			}
		case <-s.ctx.Done():
			return
		}
	}()

	return nil
}

// ScheduleCron schedules a cron task
func (s *MemoryScheduler) ScheduleCron(ctx context.Context, scheduleID string, cronExpr string, task *Task) error {
	if scheduleID == "" {
		scheduleID = uuid.New().String()
	}

	schedule, err := cron.ParseStandard(cronExpr)
	if err != nil {
		return fmt.Errorf("invalid cron expression %q: %w", cronExpr, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.cronJobs[scheduleID] = &CronJob{
		ID:       scheduleID,
		Schedule: cronExpr,
		Task:     task,
		NextRun:  schedule.Next(time.Now()),
		Active:   true,
	}

	s.logger.Info("Cron job scheduled (memory)", "schedule_id", scheduleID, "cron", cronExpr)
	return nil
}

// Cancel cancels a task
func (s *MemoryScheduler) Cancel(ctx context.Context, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.Status = TaskStatusCancelled
	task.UpdatedAt = time.Now()
	return nil
}

// GetTask gets a task
func (s *MemoryScheduler) GetTask(ctx context.Context, taskID string) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	taskCopy := *task
	return &taskCopy, nil
}

// ListTasks lists tasks
func (s *MemoryScheduler) ListTasks(ctx context.Context, filters TaskFilters) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Task, 0)
	for _, task := range s.tasks {
		// Apply filters
		if filters.Status != "" && task.Status != filters.Status {
			continue
		}
		if filters.Type != "" && task.Type != filters.Type {
			continue
		}

		taskCopy := *task
		result = append(result, &taskCopy)

		// Apply limit
		if filters.Limit > 0 && len(result) >= filters.Limit {
			break
		}
	}

	return result, nil
}

// cronScheduler runs the cron job processor loop
func (s *MemoryScheduler) cronScheduler() {
	defer s.wg.Done()

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.processCronJobs()
		}
	}
}

// processCronJobs checks and executes due cron jobs
func (s *MemoryScheduler) processCronJobs() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for _, job := range s.cronJobs {
		if !job.Active {
			continue
		}

		if now.Before(job.NextRun) {
			continue
		}

		schedule, err := cron.ParseStandard(job.Schedule)
		if err != nil {
			s.logger.Error("Failed to parse cron for job", "schedule_id", job.ID, "error", err)
			job.Active = false
			continue
		}

		// Create task copy and schedule
		taskCopy := *job.Task
		taskCopy.ID = uuid.New().String()
		go func(t *Task) {
			if err := s.Schedule(s.ctx, t); err != nil {
				s.logger.Error("Failed to schedule cron task", "task_id", t.ID, "error", err)
			}
		}(&taskCopy)

		// Update next run time
		job.NextRun = schedule.Next(now)
	}
}

// GetQueue returns the task queue channel
func (s *MemoryScheduler) GetQueue() <-chan *Task {
	return s.queue
}
