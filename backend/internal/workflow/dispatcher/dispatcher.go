// Package dispatcher provides distributed task dispatching functionality
// Inspired by Hatchet's dispatcher architecture
package dispatcher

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
)

// Dispatcher is responsible for distributing tasks to workers
type Dispatcher interface {
	// Start starts the dispatcher
	Start(ctx context.Context) error
	// Stop stops the dispatcher
	Stop() error
	// Dispatch dispatches a task to available workers
	Dispatch(ctx context.Context, task *DispatchTask) error
	// RegisterWorker registers a new worker
	RegisterWorker(worker *Worker) error
	// UnregisterWorker unregisters a worker
	UnregisterWorker(workerID string) error
	// GetWorkerStats returns statistics for all workers
	GetWorkerStats() map[string]*WorkerStats
}

// DispatchTask represents a task to be dispatched
type DispatchTask struct {
	ID             string                 `json:"id"`
	Type           string                 `json:"type"`
	WorkflowID     string                 `json:"workflow_id"`
	ExecutionID    string                 `json:"execution_id"`
	NodeID         string                 `json:"node_id"`
	Payload        map[string]interface{} `json:"payload"`
	Priority       int                    `json:"priority"`
	ScheduledAt    time.Time              `json:"scheduled_at"`
	MaxRetries     int                    `json:"max_retries"`
	RetryCount     int                    `json:"retry_count"`
	Timeout        time.Duration          `json:"timeout"`
	WorkerID       string                 `json:"worker_id,omitempty"`
	RequiredLabels map[string]string      `json:"required_labels,omitempty"`
}

// Worker represents a registered worker
type Worker struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Labels        map[string]string `json:"labels"`
	Capacity      int               `json:"capacity"`
	CurrentLoad   int               `json:"current_load"`
	LastHeartbeat time.Time         `json:"last_heartbeat"`
	Status        WorkerStatus      `json:"status"`
	Version       string            `json:"version"`
	Address       string            `json:"address"`
}

// WorkerStatus represents the status of a worker
type WorkerStatus string

const (
	WorkerStatusActive    WorkerStatus = "active"
	WorkerStatusInactive  WorkerStatus = "inactive"
	WorkerStatusDraining  WorkerStatus = "draining"
	WorkerStatusOffline   WorkerStatus = "offline"
)

// WorkerStats contains statistics for a worker
type WorkerStats struct {
	WorkerID       string        `json:"worker_id"`
	TasksAssigned  int64         `json:"tasks_assigned"`
	TasksCompleted int64         `json:"tasks_completed"`
	TasksFailed    int64         `json:"tasks_failed"`
	AvgExecTime    time.Duration `json:"avg_exec_time"`
	LastActive     time.Time     `json:"last_active"`
}

// NATSDispatcher implements Dispatcher using NATS
type NATSDispatcher struct {
	nc              *nats.Conn
	js              jetstream.JetStream
	workers         map[string]*Worker
	workerStats     map[string]*WorkerStats
	taskQueue       string
	resultSubject   string
	heartbeatSub    *nats.Subscription
	mu              sync.RWMutex
	logger          *slog.Logger
	ctx             context.Context
	cancel          context.CancelFunc
	wg              sync.WaitGroup
	heartbeatTTL    time.Duration
	cleanupInterval time.Duration
}

// NATSDispatcherConfig holds configuration for NATS dispatcher
type NATSDispatcherConfig struct {
	NATSURL         string
	TaskQueue       string
	ResultSubject   string
	HeartbeatTTL    time.Duration
	CleanupInterval time.Duration
}

// DefaultNATSDispatcherConfig returns default configuration
func DefaultNATSDispatcherConfig() NATSDispatcherConfig {
	return NATSDispatcherConfig{
		NATSURL:         "nats://localhost:4222",
		TaskQueue:       "WORKFLOW.DISPATCH",
		ResultSubject:   "WORKFLOW.RESULT",
		HeartbeatTTL:    time.Second * 30,
		CleanupInterval: time.Second * 10,
	}
}

// NewNATSDispatcher creates a new NATS-based dispatcher
func NewNATSDispatcher(config NATSDispatcherConfig, logger *slog.Logger) *NATSDispatcher {
	if logger == nil {
		logger = slog.Default()
	}

	return &NATSDispatcher{
		workers:         make(map[string]*Worker),
		workerStats:     make(map[string]*WorkerStats),
		taskQueue:       config.TaskQueue,
		resultSubject:   config.ResultSubject,
		logger:          logger,
		heartbeatTTL:    config.HeartbeatTTL,
		cleanupInterval: config.CleanupInterval,
	}
}

// Connect establishes connection to NATS
func (d *NATSDispatcher) Connect(ctx context.Context) error {
	config := DefaultNATSDispatcherConfig()

	// Connect to NATS
	nc, err := nats.Connect(config.NATSURL)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	d.nc = nc

	// Create JetStream context
	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return fmt.Errorf("failed to create JetStream: %w", err)
	}
	d.js = js

	// Create stream for task dispatching
	_, err = js.CreateStream(ctx, jetstream.StreamConfig{
		Name:      "WORKFLOW_DISPATCH",
		Subjects:  []string{"WORKFLOW.DISPATCH.*", "WORKFLOW.HEARTBEAT", "WORKFLOW.RESULT"},
		Retention: jetstream.WorkQueuePolicy,
		MaxMsgs:   1000000,
		MaxAge:    time.Hour * 24,
	})
	if err != nil && err.Error() != "stream name already in use" {
		return fmt.Errorf("failed to create stream: %w", err)
	}

	d.logger.Info("Dispatcher connected to NATS")
	return nil
}

// Start starts the dispatcher
func (d *NATSDispatcher) Start(ctx context.Context) error {
	if d.nc == nil {
		return fmt.Errorf("dispatcher not connected, call Connect first")
	}

	d.ctx, d.cancel = context.WithCancel(ctx)

	// Subscribe to worker heartbeats
	sub, err := d.nc.Subscribe("WORKFLOW.HEARTBEAT", d.handleHeartbeat)
	if err != nil {
		return fmt.Errorf("failed to subscribe to heartbeats: %w", err)
	}
	d.heartbeatSub = sub

	// Start cleanup goroutine
	d.wg.Add(1)
	go d.cleanupLoop()

	// Start result listener
	d.wg.Add(1)
	go d.resultLoop()

	d.logger.Info("Dispatcher started")
	return nil
}

// Stop stops the dispatcher
func (d *NATSDispatcher) Stop() error {
	if d.cancel != nil {
		d.cancel()
	}

	if d.heartbeatSub != nil {
		d.heartbeatSub.Unsubscribe()
	}

	d.wg.Wait()

	if d.nc != nil {
		d.nc.Close()
	}

	d.logger.Info("Dispatcher stopped")
	return nil
}

// Dispatch dispatches a task to available workers
func (d *NATSDispatcher) Dispatch(ctx context.Context, task *DispatchTask) error {
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	// Select worker based on load balancing strategy
	worker := d.selectWorker(task)
	if worker == nil {
		return fmt.Errorf("no available workers for task %s", task.ID)
	}

	task.WorkerID = worker.ID

	// Serialize task
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	// Publish to worker-specific subject
	subject := fmt.Sprintf("WORK.DISPATCH.%s", worker.ID)
	_, err = d.js.Publish(ctx, subject, data)
	if err != nil {
		return fmt.Errorf("failed to dispatch task: %w", err)
	}

	// Update worker load
	d.mu.Lock()
	worker.CurrentLoad++
	if stats, ok := d.workerStats[worker.ID]; ok {
		stats.TasksAssigned++
	}
	d.mu.Unlock()

	d.logger.Debug("Task dispatched", "task_id", task.ID, "worker_id", worker.ID)
	return nil
}

// selectWorker selects the best worker for a task using load balancing
func (d *NATSDispatcher) selectWorker(task *DispatchTask) *Worker {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var selected *Worker
	minLoad := int(^uint(0) >> 1) // Max int

	for _, worker := range d.workers {
		// Skip inactive or offline workers
		if worker.Status != WorkerStatusActive {
			continue
		}

		// Check if worker has required labels
		if !d.matchesLabels(worker, task.RequiredLabels) {
			continue
		}

		// Check if worker has capacity
		if worker.CurrentLoad >= worker.Capacity {
			continue
		}

		// Select worker with minimum load (least connections)
		if worker.CurrentLoad < minLoad {
			minLoad = worker.CurrentLoad
			selected = worker
		}
	}

	return selected
}

// matchesLabels checks if a worker matches the required labels
func (d *NATSDispatcher) matchesLabels(worker *Worker, required map[string]string) bool {
	if len(required) == 0 {
		return true
	}

	for key, value := range required {
		if worker.Labels[key] != value {
			return false
		}
	}

	return true
}

// RegisterWorker registers a new worker
func (d *NATSDispatcher) RegisterWorker(worker *Worker) error {
	if worker.ID == "" {
		worker.ID = uuid.New().String()
	}

	worker.LastHeartbeat = time.Now()
	worker.Status = WorkerStatusActive

	d.mu.Lock()
	d.workers[worker.ID] = worker
	if _, ok := d.workerStats[worker.ID]; !ok {
		d.workerStats[worker.ID] = &WorkerStats{
			WorkerID: worker.ID,
		}
	}
	d.mu.Unlock()

	d.logger.Info("Worker registered", "worker_id", worker.ID, "name", worker.Name)
	return nil
}

// UnregisterWorker unregisters a worker
func (d *NATSDispatcher) UnregisterWorker(workerID string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if worker, ok := d.workers[workerID]; ok {
		worker.Status = WorkerStatusOffline
		delete(d.workers, workerID)
		d.logger.Info("Worker unregistered", "worker_id", workerID)
	}

	return nil
}

// GetWorkerStats returns statistics for all workers
func (d *NATSDispatcher) GetWorkerStats() map[string]*WorkerStats {
	d.mu.RLock()
	defer d.mu.RUnlock()

	stats := make(map[string]*WorkerStats)
	for id, s := range d.workerStats {
		stats[id] = &WorkerStats{
			WorkerID:       s.WorkerID,
			TasksAssigned:  s.TasksAssigned,
			TasksCompleted: s.TasksCompleted,
			TasksFailed:    s.TasksFailed,
			AvgExecTime:    s.AvgExecTime,
			LastActive:     s.LastActive,
		}
	}

	return stats
}

// handleHeartbeat processes worker heartbeat messages
func (d *NATSDispatcher) handleHeartbeat(msg *nats.Msg) {
	var heartbeat WorkerHeartbeat
	if err := json.Unmarshal(msg.Data, &heartbeat); err != nil {
		d.logger.Error("Failed to unmarshal heartbeat", "error", err)
		return
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	worker, ok := d.workers[heartbeat.WorkerID]
	if !ok {
		// New worker, register it
		worker = &Worker{
			ID:       heartbeat.WorkerID,
			Name:     heartbeat.WorkerName,
			Labels:   heartbeat.Labels,
			Capacity: heartbeat.Capacity,
			Version:  heartbeat.Version,
			Address:  heartbeat.Address,
			Status:   WorkerStatusActive,
		}
		d.workers[heartbeat.WorkerID] = worker
		d.workerStats[heartbeat.WorkerID] = &WorkerStats{
			WorkerID: heartbeat.WorkerID,
		}
		d.logger.Info("New worker registered via heartbeat", "worker_id", heartbeat.WorkerID)
	}

	worker.LastHeartbeat = time.Now()
	worker.CurrentLoad = heartbeat.CurrentLoad
	if stats, ok := d.workerStats[heartbeat.WorkerID]; ok {
		stats.LastActive = time.Now()
	}
}

// cleanupLoop periodically cleans up stale workers
func (d *NATSDispatcher) cleanupLoop() {
	defer d.wg.Done()

	ticker := time.NewTicker(d.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.cleanupStaleWorkers()
		}
	}
}

// cleanupStaleWorkers removes workers that haven't sent heartbeats
func (d *NATSDispatcher) cleanupStaleWorkers() {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	for id, worker := range d.workers {
		if now.Sub(worker.LastHeartbeat) > d.heartbeatTTL {
			worker.Status = WorkerStatusOffline
			delete(d.workers, id)
			d.logger.Warn("Worker removed due to stale heartbeat", "worker_id", id)
		}
	}
}

// resultLoop listens for task results
func (d *NATSDispatcher) resultLoop() {
	defer d.wg.Done()

	ctx, cancel := context.WithCancel(d.ctx)
	defer cancel()

	// Create consumer for results
	stream, err := d.js.Stream(ctx, "WORKFLOW_DISPATCH")
	if err != nil {
		d.logger.Error("Failed to get stream", "error", err)
		return
	}

	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Name:          "result-consumer",
		FilterSubject: "WORKFLOW.RESULT",
	})
	if err != nil {
		d.logger.Error("Failed to create consumer", "error", err)
		return
	}

	cons, err := consumer.Consume(func(msg jetstream.Msg) {
		d.handleResult(msg)
	})
	if err != nil {
		d.logger.Error("Failed to start consumer", "error", err)
		return
	}

	<-ctx.Done()
	cons.Stop()
}

// handleResult processes task results
func (d *NATSDispatcher) handleResult(msg jetstream.Msg) {
	var result TaskResult
	if err := json.Unmarshal(msg.Data(), &result); err != nil {
		d.logger.Error("Failed to unmarshal result", "error", err)
		msg.Nak()
		return
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	// Update worker stats
	if stats, ok := d.workerStats[result.WorkerID]; ok {
		if result.Success {
			stats.TasksCompleted++
		} else {
			stats.TasksFailed++
		}
		// Update average execution time
		if stats.AvgExecTime == 0 {
			stats.AvgExecTime = result.Duration
		} else {
			stats.AvgExecTime = (stats.AvgExecTime + result.Duration) / 2
		}
	}

	// Update worker load
	if worker, ok := d.workers[result.WorkerID]; ok {
		if worker.CurrentLoad > 0 {
			worker.CurrentLoad--
		}
	}

	msg.Ack()
	d.logger.Debug("Task result processed", "task_id", result.TaskID, "success", result.Success)
}

// WorkerHeartbeat represents a heartbeat message from a worker
type WorkerHeartbeat struct {
	WorkerID      string            `json:"worker_id"`
	WorkerName    string            `json:"worker_name"`
	Labels        map[string]string `json:"labels"`
	Capacity      int               `json:"capacity"`
	CurrentLoad   int               `json:"current_load"`
	Version       string            `json:"version"`
	Address       string            `json:"address"`
}

// TaskResult represents the result of a task execution
type TaskResult struct {
	TaskID    string        `json:"task_id"`
	WorkerID  string        `json:"worker_id"`
	Success   bool          `json:"success"`
	Output    interface{}   `json:"output,omitempty"`
	Error     string        `json:"error,omitempty"`
	Duration  time.Duration `json:"duration"`
}
