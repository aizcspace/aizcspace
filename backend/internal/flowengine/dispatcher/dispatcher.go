// Package dispatcher provides task scheduling and dispatching
package dispatcher

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// TaskPriority represents task priority level
type TaskPriority int

const (
	PriorityLow TaskPriority = iota
	PriorityNormal
	PriorityHigh
	PriorityCritical
)

// TaskState represents the state of a dispatched task
type TaskState string

const (
	TaskStatePending   TaskState = "pending"
	TaskStateScheduled TaskState = "scheduled"
	TaskStateClaimed   TaskState = "claimed"
	TaskStateRunning   TaskState = "running"
	TaskStateCompleted TaskState = "completed"
	TaskStateFailed    TaskState = "failed"
	TaskStateCancelled TaskState = "cancelled"
	TaskStateTimeout   TaskState = "timeout"
)

// DispatchTask represents a task to be dispatched
type DispatchTask struct {
	ID            string                 `json:"id"`
	WorkflowID    string                 `json:"workflow_id"`
	TaskID        string                 `json:"task_id"`
	TaskType      string                 `json:"task_type"`
	Priority      TaskPriority           `json:"priority"`
	Payload       map[string]interface{} `json:"payload"`
	Timeout       time.Duration          `json:"timeout"`
	MaxRetries    int                    `json:"max_retries"`
	RetryCount    int                    `json:"retry_count"`
	ScheduledAt   time.Time              `json:"scheduled_at"`
	ClaimedAt     *time.Time             `json:"claimed_at,omitempty"`
	CompletedAt   *time.Time             `json:"completed_at,omitempty"`
	WorkerID      *string                `json:"worker_id,omitempty"`
	State         TaskState              `json:"state"`
	Result        map[string]interface{} `json:"result,omitempty"`
	Error         string                 `json:"error,omitempty"`
}

// Dispatcher handles task scheduling and dispatching
type Dispatcher struct {
	// Task queues by priority
	queues     map[TaskPriority]chan *DispatchTask
	queueSizes map[TaskPriority]int

	// Active tasks
	tasks      map[string]*DispatchTask
	tasksMux   sync.RWMutex

	// Workers
	workers    map[string]*Worker
	workersMux sync.RWMutex

	// Configuration
	config     *DispatcherConfig

	// State
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	isRunning  bool

	// Event handlers
	onTaskScheduled func(*DispatchTask)
	onTaskClaimed   func(*DispatchTask, string)
	onTaskCompleted func(*DispatchTask)
	onTaskFailed    func(*DispatchTask, error)
}

// DispatcherConfig dispatcher configuration
type DispatcherConfig struct {
	QueueSizes      map[TaskPriority]int
	PollInterval    time.Duration
	TaskTimeout     time.Duration
	MaxRetries      int
	WorkerTimeout   time.Duration
	EnablePriority  bool
}

// DefaultDispatcherConfig returns default configuration
func DefaultDispatcherConfig() *DispatcherConfig {
	return &DispatcherConfig{
		QueueSizes: map[TaskPriority]int{
			PriorityLow:      1000,
			PriorityNormal:   1000,
			PriorityHigh:     500,
			PriorityCritical: 100,
		},
		PollInterval:   100 * time.Millisecond,
		TaskTimeout:    5 * time.Minute,
		MaxRetries:     3,
		WorkerTimeout:  30 * time.Second,
		EnablePriority: true,
	}
}

// Worker represents a worker that can execute tasks
type Worker struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Capabilities []string  `json:"capabilities"`
	LastSeen     time.Time `json:"last_seen"`
	CurrentTask  *string   `json:"current_task,omitempty"`
	IsActive     bool      `json:"is_active"`
}

// NewDispatcher creates a new task dispatcher
func NewDispatcher(config *DispatcherConfig) *Dispatcher {
	if config == nil {
		config = DefaultDispatcherConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	d := &Dispatcher{
		queues:     make(map[TaskPriority]chan *DispatchTask),
		queueSizes: config.QueueSizes,
		tasks:      make(map[string]*DispatchTask),
		workers:    make(map[string]*Worker),
		config:     config,
		ctx:        ctx,
		cancel:     cancel,
	}

	// Initialize queues
	for priority, size := range config.QueueSizes {
		d.queues[priority] = make(chan *DispatchTask, size)
	}

	return d
}

// Start starts the dispatcher
func (d *Dispatcher) Start() error {
	if d.isRunning {
		return fmt.Errorf("dispatcher already running")
	}

	d.isRunning = true

	// Start task timeout monitor
	d.wg.Add(1)
	go d.timeoutMonitor()

	// Start worker health check
	d.wg.Add(1)
	go d.workerHealthCheck()

	return nil
}

// Stop stops the dispatcher
func (d *Dispatcher) Stop() {
	if !d.isRunning {
		return
	}

	d.cancel()
	d.wg.Wait()
	d.isRunning = false
}

// Schedule schedules a task for execution
func (d *Dispatcher) Schedule(ctx context.Context, workflowID, taskID, taskType string, priority TaskPriority, payload map[string]interface{}) (*DispatchTask, error) {
	task := &DispatchTask{
		ID:          uuid.New().String(),
		WorkflowID:  workflowID,
		TaskID:      taskID,
		TaskType:    taskType,
		Priority:    priority,
		Payload:     payload,
		Timeout:     d.config.TaskTimeout,
		MaxRetries:  d.config.MaxRetries,
		RetryCount:  0,
		ScheduledAt: time.Now(),
		State:       TaskStatePending,
	}

	// Store task
	d.tasksMux.Lock()
	d.tasks[task.ID] = task
	d.tasksMux.Unlock()

	// Add to queue
	select {
	case d.queues[priority] <- task:
		task.State = TaskStateScheduled
		if d.onTaskScheduled != nil {
			d.onTaskScheduled(task)
		}
		return task, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		// Queue full
		return nil, fmt.Errorf("queue full for priority %d", priority)
	}
}

// ClaimTask claims a task for execution by a worker
func (d *Dispatcher) ClaimTask(workerID string, capabilities []string) (*DispatchTask, error) {
	// Check worker
	d.workersMux.RLock()
	worker, ok := d.workers[workerID]
	d.workersMux.RUnlock()

	if !ok {
		return nil, fmt.Errorf("worker not found: %s", workerID)
	}

	if !worker.IsActive {
		return nil, fmt.Errorf("worker not active: %s", workerID)
	}

	// Try to get task from queues (priority order)
	priorities := []TaskPriority{PriorityCritical, PriorityHigh, PriorityNormal, PriorityLow}

	for _, priority := range priorities {
		select {
		case task := <-d.queues[priority]:
			// Check if task type matches worker capabilities
			if !d.canExecute(worker, task) {
				// Put back in queue
				d.queues[priority] <- task
				continue
			}

			// Claim task
			now := time.Now()
			task.State = TaskStateClaimed
			task.WorkerID = &workerID
			task.ClaimedAt = &now

			// Update worker
			d.workersMux.Lock()
			worker.CurrentTask = &task.ID
			worker.LastSeen = now
			d.workersMux.Unlock()

			if d.onTaskClaimed != nil {
				d.onTaskClaimed(task, workerID)
			}

			return task, nil
		default:
			// Queue empty, try next priority
			continue
		}
	}

	return nil, nil // No task available
}

// canExecute checks if a worker can execute a task
func (d *Dispatcher) canExecute(worker *Worker, task *DispatchTask) bool {
	if len(worker.Capabilities) == 0 {
		return true // Worker can execute any task
	}

	for _, cap := range worker.Capabilities {
		if cap == task.TaskType {
			return true
		}
	}

	return false
}

// CompleteTask marks a task as completed
func (d *Dispatcher) CompleteTask(taskID string, result map[string]interface{}) error {
	d.tasksMux.Lock()
	task, ok := d.tasks[taskID]
	if !ok {
		d.tasksMux.Unlock()
		return fmt.Errorf("task not found: %s", taskID)
	}

	now := time.Now()
	task.State = TaskStateCompleted
	task.Result = result
	task.CompletedAt = &now

	// Update worker
	if task.WorkerID != nil {
		d.workersMux.Lock()
		if worker, ok := d.workers[*task.WorkerID]; ok {
			worker.CurrentTask = nil
			worker.LastSeen = now
		}
		d.workersMux.Unlock()
	}

	d.tasksMux.Unlock()

	if d.onTaskCompleted != nil {
		d.onTaskCompleted(task)
	}

	return nil
}

// FailTask marks a task as failed
func (d *Dispatcher) FailTask(taskID string, err error) error {
	d.tasksMux.Lock()
	task, ok := d.tasks[taskID]
	if !ok {
		d.tasksMux.Unlock()
		return fmt.Errorf("task not found: %s", taskID)
	}

	task.State = TaskStateFailed
	task.Error = err.Error()

	// Update worker
	if task.WorkerID != nil {
		d.workersMux.Lock()
		if worker, ok := d.workers[*task.WorkerID]; ok {
			worker.CurrentTask = nil
			worker.LastSeen = time.Now()
		}
		d.workersMux.Unlock()
	}

	d.tasksMux.Unlock()

	if d.onTaskFailed != nil {
		d.onTaskFailed(task, err)
	}

	// Retry if applicable
	if task.RetryCount < task.MaxRetries {
		return d.retryTask(task)
	}

	return nil
}

// retryTask retries a failed task
func (d *Dispatcher) retryTask(task *DispatchTask) error {
	task.RetryCount++
	task.State = TaskStatePending
	task.Error = ""
	task.WorkerID = nil
	task.ClaimedAt = nil

	// Re-queue with same priority
	select {
	case d.queues[task.Priority] <- task:
		return nil
	default:
		return fmt.Errorf("queue full, cannot retry task")
	}
}

// CancelTask cancels a pending or scheduled task
func (d *Dispatcher) CancelTask(taskID string) error {
	d.tasksMux.Lock()
	task, ok := d.tasks[taskID]
	if !ok {
		d.tasksMux.Unlock()
		return fmt.Errorf("task not found: %s", taskID)
	}

	if task.State != TaskStatePending && task.State != TaskStateScheduled {
		d.tasksMux.Unlock()
		return fmt.Errorf("cannot cancel task in state: %s", task.State)
	}

	task.State = TaskStateCancelled
	d.tasksMux.Unlock()

	return nil
}

// RegisterWorker registers a new worker
func (d *Dispatcher) RegisterWorker(name string, capabilities []string) (*Worker, error) {
	worker := &Worker{
		ID:           uuid.New().String(),
		Name:         name,
		Capabilities: capabilities,
		LastSeen:     time.Now(),
		IsActive:     true,
	}

	d.workersMux.Lock()
	d.workers[worker.ID] = worker
	d.workersMux.Unlock()

	return worker, nil
}

// UnregisterWorker unregisters a worker
func (d *Dispatcher) UnregisterWorker(workerID string) error {
	d.workersMux.Lock()
	defer d.workersMux.Unlock()

	worker, ok := d.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	// If worker has a task, fail it
	if worker.CurrentTask != nil {
		d.tasksMux.Lock()
		if task, ok := d.tasks[*worker.CurrentTask]; ok {
			task.State = TaskStateFailed
			task.Error = "worker unregistered"
		}
		d.tasksMux.Unlock()
	}

	delete(d.workers, workerID)
	return nil
}

// Heartbeat updates worker heartbeat
func (d *Dispatcher) Heartbeat(workerID string) error {
	d.workersMux.Lock()
	defer d.workersMux.Unlock()

	worker, ok := d.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	worker.LastSeen = time.Now()
	return nil
}

// timeoutMonitor monitors task timeouts
func (d *Dispatcher) timeoutMonitor() {
	defer d.wg.Done()

	ticker := time.NewTicker(d.config.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.checkTimeouts()
		}
	}
}

// checkTimeouts checks for timed out tasks
func (d *Dispatcher) checkTimeouts() {
	d.tasksMux.Lock()
	defer d.tasksMux.Unlock()

	now := time.Now()

	for _, task := range d.tasks {
		if task.State != TaskStateClaimed && task.State != TaskStateRunning {
			continue
		}

		if task.ClaimedAt == nil {
			continue
		}

		if now.Sub(*task.ClaimedAt) > task.Timeout {
			task.State = TaskStateTimeout
			task.Error = "task timeout"

			// Update worker
			if task.WorkerID != nil {
				d.workersMux.Lock()
				if worker, ok := d.workers[*task.WorkerID]; ok {
					worker.CurrentTask = nil
				}
				d.workersMux.Unlock()
			}

			// Retry
			if task.RetryCount < task.MaxRetries {
				go d.retryTask(task)
			}
		}
	}
}

// workerHealthCheck checks worker health
func (d *Dispatcher) workerHealthCheck() {
	defer d.wg.Done()

	ticker := time.NewTicker(d.config.WorkerTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.checkWorkerHealth()
		}
	}
}

// checkWorkerHealth checks for unhealthy workers
func (d *Dispatcher) checkWorkerHealth() {
	d.workersMux.Lock()
	defer d.workersMux.Unlock()

	now := time.Now()

	for id, worker := range d.workers {
		if now.Sub(worker.LastSeen) > d.config.WorkerTimeout {
			// Worker timeout - mark as inactive
			worker.IsActive = false

			// If worker has a task, fail it
			if worker.CurrentTask != nil {
				d.tasksMux.Lock()
				if task, ok := d.tasks[*worker.CurrentTask]; ok {
					task.State = TaskStateFailed
					task.Error = "worker timeout"
				}
				d.tasksMux.Unlock()
			}

			// Remove worker
			delete(d.workers, id)
		}
	}
}

// GetTask retrieves a task by ID
func (d *Dispatcher) GetTask(taskID string) (*DispatchTask, error) {
	d.tasksMux.RLock()
	defer d.tasksMux.RUnlock()

	task, ok := d.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}

	return task, nil
}

// GetWorker retrieves a worker by ID
func (d *Dispatcher) GetWorker(workerID string) (*Worker, error) {
	d.workersMux.RLock()
	defer d.workersMux.RUnlock()

	worker, ok := d.workers[workerID]
	if !ok {
		return nil, fmt.Errorf("worker not found: %s", workerID)
	}

	return worker, nil
}

// GetQueueStats returns queue statistics
func (d *Dispatcher) GetQueueStats() map[string]interface{} {
	stats := make(map[string]interface{})

	for priority, queue := range d.queues {
		stats[fmt.Sprintf("priority_%d", priority)] = map[string]interface{}{
			"size":     len(queue),
			"capacity": cap(queue),
		}
	}

	d.tasksMux.RLock()
	stats["total_tasks"] = len(d.tasks)
	d.tasksMux.RUnlock()

	d.workersMux.RLock()
	stats["active_workers"] = len(d.workers)
	d.workersMux.RUnlock()

	return stats
}

// SetEventHandlers sets event handlers
func (d *Dispatcher) SetEventHandlers(
	onScheduled func(*DispatchTask),
	onClaimed func(*DispatchTask, string),
	onCompleted func(*DispatchTask),
	onFailed func(*DispatchTask, error),
) {
	d.onTaskScheduled = onScheduled
	d.onTaskClaimed = onClaimed
	d.onTaskCompleted = onCompleted
	d.onTaskFailed = onFailed
}
