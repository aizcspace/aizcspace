// Package dispatcher provides worker client functionality for distributed execution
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

// WorkerClient represents a worker that can execute tasks
type WorkerClient struct {
	id            string
	name          string
	labels        map[string]string
	capacity      int
	currentLoad   int
	executor      TaskExecutor
	natsConn      *nats.Conn
	js            jetstream.JetStream
	logger        *slog.Logger
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
	heartbeatInterval time.Duration
}

// TaskExecutor is the interface for executing tasks
type TaskExecutor interface {
	// Execute executes a task and returns the result
	Execute(ctx context.Context, task *DispatchTask) (*TaskResult, error)
	// CanExecute checks if this executor can handle the given task type
	CanExecute(taskType string) bool
}

// WorkerClientConfig holds configuration for worker client
type WorkerClientConfig struct {
	NATSURL           string
	Name              string
	Labels            map[string]string
	Capacity          int
	HeartbeatInterval time.Duration
}

// DefaultWorkerClientConfig returns default configuration
func DefaultWorkerClientConfig() WorkerClientConfig {
	return WorkerClientConfig{
		NATSURL:           "nats://localhost:4222",
		Capacity:          10,
		HeartbeatInterval: time.Second * 5,
	}
}

// NewWorkerClient creates a new worker client
func NewWorkerClient(config WorkerClientConfig, executor TaskExecutor, logger *slog.Logger) *WorkerClient {
	if logger == nil {
		logger = slog.Default()
	}

	return &WorkerClient{
		id:                uuid.New().String(),
		name:              config.Name,
		labels:            config.Labels,
		capacity:          config.Capacity,
		executor:          executor,
		logger:            logger,
		heartbeatInterval: config.HeartbeatInterval,
	}
}

// ID returns the worker ID
func (w *WorkerClient) ID() string {
	return w.id
}

// Connect establishes connection to NATS
func (w *WorkerClient) Connect(ctx context.Context) error {
	config := DefaultWorkerClientConfig()

	// Connect to NATS
	nc, err := nats.Connect(config.NATSURL)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	w.natsConn = nc

	// Create JetStream context
	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return fmt.Errorf("failed to create JetStream: %w", err)
	}
	w.js = js

	w.logger.Info("Worker connected to NATS", "worker_id", w.id)
	return nil
}

// Start starts the worker
func (w *WorkerClient) Start(ctx context.Context) error {
	if w.natsConn == nil {
		return fmt.Errorf("worker not connected, call Connect first")
	}

	w.ctx, w.cancel = context.WithCancel(ctx)

	// Start heartbeat sender
	w.wg.Add(1)
	go w.heartbeatLoop()

	// Start task consumer
	w.wg.Add(1)
	go w.taskLoop()

	w.logger.Info("Worker started", "worker_id", w.id, "name", w.name)
	return nil
}

// Stop stops the worker
func (w *WorkerClient) Stop() error {
	if w.cancel != nil {
		w.cancel()
	}

	w.wg.Wait()

	if w.natsConn != nil {
		w.natsConn.Close()
	}

	w.logger.Info("Worker stopped", "worker_id", w.id)
	return nil
}

// heartbeatLoop sends periodic heartbeats to the dispatcher
func (w *WorkerClient) heartbeatLoop() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.heartbeatInterval)
	defer ticker.Stop()

	// Send initial heartbeat
	w.sendHeartbeat()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			w.sendHeartbeat()
		}
	}
}

// sendHeartbeat sends a heartbeat message
func (w *WorkerClient) sendHeartbeat() {
	heartbeat := WorkerHeartbeat{
		WorkerID:    w.id,
		WorkerName:  w.name,
		Labels:      w.labels,
		Capacity:    w.capacity,
		CurrentLoad: w.currentLoad,
		Version:     "1.0.0",
		Address:     w.natsConn.ConnectedUrl(),
	}

	data, err := json.Marshal(heartbeat)
	if err != nil {
		w.logger.Error("Failed to marshal heartbeat", "error", err)
		return
	}

	if err := w.natsConn.Publish("WORKFLOW.HEARTBEAT", data); err != nil {
		w.logger.Error("Failed to publish heartbeat", "error", err)
	}
}

// taskLoop consumes and executes tasks
func (w *WorkerClient) taskLoop() {
	defer w.wg.Done()

	ctx, cancel := context.WithCancel(w.ctx)
	defer cancel()

	// Get or create stream
	stream, err := w.js.Stream(ctx, "WORKFLOW_DISPATCH")
	if err != nil {
		w.logger.Error("Failed to get stream", "error", err)
		return
	}

	// Create consumer for this worker
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Name:          fmt.Sprintf("worker-%s", w.id),
		Durable:       fmt.Sprintf("worker-%s", w.id),
		FilterSubject: fmt.Sprintf("WORK.DISPATCH.%s", w.id),
		MaxDeliver:    3,
	})
	if err != nil {
		w.logger.Error("Failed to create consumer", "error", err)
		return
	}

	cons, err := consumer.Consume(func(msg jetstream.Msg) {
		w.handleTask(ctx, msg)
	})
	if err != nil {
		w.logger.Error("Failed to start consumer", "error", err)
		return
	}

	<-ctx.Done()
	cons.Stop()
}

// handleTask processes a task message
func (w *WorkerClient) handleTask(ctx context.Context, msg jetstream.Msg) {
	var task DispatchTask
	if err := json.Unmarshal(msg.Data(), &task); err != nil {
		w.logger.Error("Failed to unmarshal task", "error", err)
		msg.Nak()
		return
	}

	// Check if we can execute this task type
	if !w.executor.CanExecute(task.Type) {
		w.logger.Warn("Cannot execute task type", "task_id", task.ID, "type", task.Type)
		msg.Nak()
		return
	}

	// Check capacity
	if w.currentLoad >= w.capacity {
		w.logger.Warn("Worker at capacity, rejecting task", "task_id", task.ID)
		msg.Nak()
		return
	}

	// Increment load
	w.currentLoad++

	// Execute task
	start := time.Now()
	result, err := w.executor.Execute(ctx, &task)
	duration := time.Since(start)

	// Decrement load
	w.currentLoad--

	// Build result
	if err != nil {
		result = &TaskResult{
			TaskID:   task.ID,
			WorkerID: w.id,
			Success:  false,
			Error:    err.Error(),
			Duration: duration,
		}
	}

	// Send result
	if err := w.sendResult(result); err != nil {
		w.logger.Error("Failed to send result", "error", err)
		msg.Nak()
		return
	}

	msg.Ack()
	w.logger.Debug("Task executed", "task_id", task.ID, "duration", duration)
}

// sendResult sends the task result back to the dispatcher
func (w *WorkerClient) sendResult(result *TaskResult) error {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("failed to marshal result: %w", err)
	}

	_, err = w.js.Publish(w.ctx, "WORKFLOW.RESULT", data)
	if err != nil {
		return fmt.Errorf("failed to publish result: %w", err)
	}

	return nil
}

// GetLoad returns the current load of the worker
func (w *WorkerClient) GetLoad() int {
	return w.currentLoad
}

// GetCapacity returns the capacity of the worker
func (w *WorkerClient) GetCapacity() int {
	return w.capacity
}
