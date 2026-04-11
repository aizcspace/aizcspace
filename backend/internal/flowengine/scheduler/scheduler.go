// Package scheduler provides workflow task scheduling capabilities
package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Task represents a scheduled task
type Task struct {
	ID          string                 `json:"id"`
	InstanceID  string                 `json:"instance_id"`
	TaskID      string                 `json:"task_id"`
	TaskType    string                 `json:"task_type"`
	Config      map[string]interface{} `json:"config"`
	Inputs      map[string]interface{} `json:"inputs"`
	Priority    int                    `json:"priority"`
	Timeout     time.Duration          `json:"timeout"`
	MaxRetries  int                    `json:"max_retries"`
	ScheduledAt time.Time              `json:"scheduled_at"`
}

// TaskStatus represents the status of a scheduled task
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusScheduled TaskStatus = "scheduled"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// TaskResult represents the result of task execution
type TaskResult struct {
	TaskID      string                 `json:"task_id"`
	InstanceID  string                 `json:"instance_id"`
	Status      TaskStatus             `json:"status"`
	Outputs     map[string]interface{} `json:"outputs,omitempty"`
	Error       string                 `json:"error,omitempty"`
	StartedAt   time.Time              `json:"started_at"`
	CompletedAt time.Time              `json:"completed_at"`
	RetryCount  int                    `json:"retry_count"`
}

// Worker represents a task execution worker
type Worker struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Capabilities []string  `json:"capabilities"`
	Status       string    `json:"status"`
	CurrentTask  *string   `json:"current_task,omitempty"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	TaskCount    int       `json:"task_count"`
}

// Scheduler schedules workflow tasks to workers
type Scheduler struct {
	mu sync.RWMutex

	// Task queues by priority
	pendingTasks   []*Task
	runningTasks   map[string]*Task
	completedTasks map[string]*TaskResult

	// Worker management
	workers        map[string]*Worker
	workerQueues   map[string]chan *Task

	// Configuration
	maxWorkers      int
	taskTimeout     time.Duration
	heartbeatTimeout time.Duration

	// Channels
	taskChan   chan *Task
	resultChan chan *TaskResult
	stopChan   chan struct{}

	// Callbacks
	onTaskScheduled func(*Task)
	onTaskCompleted func(*TaskResult)
	onWorkerLost    func(string)
}

// Config holds scheduler configuration
type Config struct {
	MaxWorkers       int
	TaskTimeout      time.Duration
	HeartbeatTimeout time.Duration
	QueueSize        int
}

// DefaultConfig returns default scheduler configuration
func DefaultConfig() *Config {
	return &Config{
		MaxWorkers:       100,
		TaskTimeout:      30 * time.Minute,
		HeartbeatTimeout: 30 * time.Second,
		QueueSize:        10000,
	}
}

// New creates a new scheduler
func New(config *Config) *Scheduler {
	if config == nil {
		config = DefaultConfig()
	}

	return &Scheduler{
		pendingTasks:     make([]*Task, 0),
		runningTasks:     make(map[string]*Task),
		completedTasks:   make(map[string]*TaskResult),
		workers:          make(map[string]*Worker),
		workerQueues:     make(map[string]chan *Task),
		maxWorkers:       config.MaxWorkers,
		taskTimeout:      config.TaskTimeout,
		heartbeatTimeout: config.HeartbeatTimeout,
		taskChan:         make(chan *Task, config.QueueSize),
		resultChan:       make(chan *TaskResult, config.QueueSize),
		stopChan:         make(chan struct{}),
	}
}

// Start starts the scheduler
func (s *Scheduler) Start(ctx context.Context) error {
	slog.Info("Starting workflow scheduler")

	// Start task dispatcher
	go s.dispatchLoop(ctx)

	// Start worker health checker
	go s.healthCheckLoop(ctx)

	return nil
}

// Stop stops the scheduler
func (s *Scheduler) Stop() error {
	slog.Info("Stopping workflow scheduler")
	close(s.stopChan)
	return nil
}

// Schedule schedules a task for execution
func (s *Scheduler) Schedule(ctx context.Context, task *Task) error {
	task.ID = uuid.New().String()
	task.ScheduledAt = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	// Add to pending queue
	s.pendingTasks = append(s.pendingTasks, task)

	slog.Info("Task scheduled",
		"task_id", task.ID,
		"instance_id", task.InstanceID,
		"task_type", task.TaskType,
	)

	// Notify callback
	if s.onTaskScheduled != nil {
		go s.onTaskScheduled(task)
	}

	return nil
}

// Cancel cancels a scheduled or running task
func (s *Scheduler) Cancel(ctx context.Context, taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check pending tasks
	for i, task := range s.pendingTasks {
		if task.ID == taskID {
			// Remove from pending
			s.pendingTasks = append(s.pendingTasks[:i], s.pendingTasks[i+1:]...)
			return nil
		}
	}

	// Check running tasks
	if _, ok := s.runningTasks[taskID]; ok {
		// Find worker and cancel
		for _, worker := range s.workers {
			if worker.CurrentTask != nil && *worker.CurrentTask == taskID {
				// Send cancel signal to worker
				if queue, ok := s.workerQueues[worker.ID]; ok {
					select {
					case queue <- &Task{ID: "__CANCEL__"}:
					default:
					}
				}
				break
			}
		}
		delete(s.runningTasks, taskID)
	}

	return fmt.Errorf("task not found: %s", taskID)
}

// RegisterWorker registers a new worker
func (s *Scheduler) RegisterWorker(worker *Worker) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.workers) >= s.maxWorkers {
		return fmt.Errorf("max workers reached: %d", s.maxWorkers)
	}

	worker.ID = uuid.New().String()
	worker.Status = "active"
	worker.LastHeartbeat = time.Now()

	s.workers[worker.ID] = worker
	s.workerQueues[worker.ID] = make(chan *Task, 100)

	slog.Info("Worker registered",
		"worker_id", worker.ID,
		"worker_name", worker.Name,
		"capabilities", worker.Capabilities,
	)

	return nil
}

// UnregisterWorker unregisters a worker
func (s *Scheduler) UnregisterWorker(workerID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	worker, ok := s.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	// Requeue any running task
	if worker.CurrentTask != nil {
		if task, ok := s.runningTasks[*worker.CurrentTask]; ok {
			s.pendingTasks = append([]*Task{task}, s.pendingTasks...)
			delete(s.runningTasks, *worker.CurrentTask)
		}
	}

	delete(s.workers, workerID)
	if queue, ok := s.workerQueues[workerID]; ok {
		close(queue)
		delete(s.workerQueues, workerID)
	}

	slog.Info("Worker unregistered", "worker_id", workerID)

	return nil
}

// Heartbeat updates worker heartbeat
func (s *Scheduler) Heartbeat(workerID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	worker, ok := s.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	worker.LastHeartbeat = time.Now()
	return nil
}

// SubmitResult submits task execution result
func (s *Scheduler) SubmitResult(result *TaskResult) error {
	s.resultChan <- result
	return nil
}

// dispatchLoop dispatches tasks to workers
func (s *Scheduler) dispatchLoop(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.dispatchTasks()
		case result := <-s.resultChan:
			s.handleResult(result)
		}
	}
}

// dispatchTasks dispatches pending tasks to available workers
func (s *Scheduler) dispatchTasks() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.pendingTasks) == 0 {
		return
	}

	// Find available workers
	availableWorkers := make([]*Worker, 0)
	for _, worker := range s.workers {
		if worker.Status == "active" && worker.CurrentTask == nil {
			availableWorkers = append(availableWorkers, worker)
		}
	}

	if len(availableWorkers) == 0 {
		return
	}

	// Dispatch tasks
	dispatched := 0
	for len(s.pendingTasks) > 0 && dispatched < len(availableWorkers) {
		task := s.pendingTasks[0]
		worker := s.selectWorker(task, availableWorkers)

		if worker == nil {
			break
		}

		// Move task to running
		s.pendingTasks = s.pendingTasks[1:]
		s.runningTasks[task.ID] = task
		worker.CurrentTask = &task.ID

		// Send to worker queue
		if queue, ok := s.workerQueues[worker.ID]; ok {
			select {
			case queue <- task:
				dispatched++
				worker.TaskCount++
			default:
				// Worker queue full, put back to pending
				s.pendingTasks = append([]*Task{task}, s.pendingTasks...)
				worker.CurrentTask = nil
			}
		}
	}
}

// selectWorker selects the best worker for a task
func (s *Scheduler) selectWorker(task *Task, workers []*Worker) *Worker {
	// Find workers with matching capabilities
	capableWorkers := make([]*Worker, 0)
	for _, worker := range workers {
		if worker.CurrentTask != nil {
			continue
		}
		if s.workerCanHandle(worker, task) {
			capableWorkers = append(capableWorkers, worker)
		}
	}

	if len(capableWorkers) == 0 {
		return nil
	}

	// Select worker with lowest task count (round-robin-ish)
	var selected *Worker
	minTasks := int(^uint(0) >> 1)

	for _, worker := range capableWorkers {
		if worker.TaskCount < minTasks {
			minTasks = worker.TaskCount
			selected = worker
		}
	}

	return selected
}

// workerCanHandle checks if a worker can handle a task type
func (s *Scheduler) workerCanHandle(worker *Worker, task *Task) bool {
	// If worker has no specific capabilities, it can handle any task
	if len(worker.Capabilities) == 0 {
		return true
	}

	// Check if worker has the required capability
	for _, cap := range worker.Capabilities {
		if cap == task.TaskType || cap == "*" {
			return true
		}
	}

	return false
}

// handleResult handles task execution result
func (s *Scheduler) handleResult(result *TaskResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Move from running to completed
	delete(s.runningTasks, result.TaskID)
	s.completedTasks[result.TaskID] = result

	// Update worker status
	for _, worker := range s.workers {
		if worker.CurrentTask != nil && *worker.CurrentTask == result.TaskID {
			worker.CurrentTask = nil
			break
		}
	}

	slog.Info("Task completed",
		"task_id", result.TaskID,
		"instance_id", result.InstanceID,
		"status", result.Status,
	)

	// Notify callback
	if s.onTaskCompleted != nil {
		go s.onTaskCompleted(result)
	}
}

// healthCheckLoop checks worker health
func (s *Scheduler) healthCheckLoop(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.checkWorkerHealth()
		}
	}
}

// checkWorkerHealth checks and removes unhealthy workers
func (s *Scheduler) checkWorkerHealth() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for workerID, worker := range s.workers {
		if now.Sub(worker.LastHeartbeat) > s.heartbeatTimeout {
			slog.Warn("Worker heartbeat timeout", "worker_id", workerID)

			// Requeue any running task
			if worker.CurrentTask != nil {
				if task, ok := s.runningTasks[*worker.CurrentTask]; ok {
					s.pendingTasks = append([]*Task{task}, s.pendingTasks...)
					delete(s.runningTasks, *worker.CurrentTask)
				}
			}

			// Remove worker
			delete(s.workers, workerID)
			if queue, ok := s.workerQueues[workerID]; ok {
				close(queue)
				delete(s.workerQueues, workerID)
			}

			// Notify callback
			if s.onWorkerLost != nil {
				go s.onWorkerLost(workerID)
			}
		}
	}
}

// SetCallbacks sets scheduler callbacks
func (s *Scheduler) SetCallbacks(
	onTaskScheduled func(*Task),
	onTaskCompleted func(*TaskResult),
	onWorkerLost func(string),
) {
	s.onTaskScheduled = onTaskScheduled
	s.onTaskCompleted = onTaskCompleted
	s.onWorkerLost = onWorkerLost
}

// GetQueueStats returns queue statistics
func (s *Scheduler) GetQueueStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return map[string]interface{}{
		"pending_tasks":   len(s.pendingTasks),
		"running_tasks":   len(s.runningTasks),
		"completed_tasks": len(s.completedTasks),
		"active_workers":  len(s.workers),
		"max_workers":     s.maxWorkers,
	}
}

// GetWorker returns a worker by ID
func (s *Scheduler) GetWorker(workerID string) (*Worker, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	worker, ok := s.workers[workerID]
	if !ok {
		return nil, fmt.Errorf("worker not found: %s", workerID)
	}

	return worker, nil
}

// ListWorkers returns all workers
func (s *Scheduler) ListWorkers() []*Worker {
	s.mu.RLock()
	defer s.mu.RUnlock()

	workers := make([]*Worker, 0, len(s.workers))
	for _, worker := range s.workers {
		workers = append(workers, worker)
	}

	return workers
}
