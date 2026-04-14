// Package worker provides worker management functionality for workflow engine
// Inspired by Hatchet's worker pool architecture with load balancing and health checking
package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

// Worker represents a task execution worker
type Worker struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Labels        map[string]string `json:"labels"`
	Capacity      int               `json:"capacity"`
	CurrentLoad   int32             `json:"current_load"`
	Status        WorkerStatus      `json:"status"`
	Version       string            `json:"version"`
	Address       string            `json:"address"`
	LastHeartbeat time.Time         `json:"last_heartbeat"`
	RegisteredAt  time.Time         `json:"registered_at"`
	Stats         *WorkerStats      `json:"stats"`
}

// WorkerStatus represents the status of a worker
type WorkerStatus string

const (
	WorkerStatusActive   WorkerStatus = "active"
	WorkerStatusInactive WorkerStatus = "inactive"
	WorkerStatusDraining WorkerStatus = "draining"
	WorkerStatusOffline  WorkerStatus = "offline"
)

// WorkerStats contains worker execution statistics
type WorkerStats struct {
	TasksAssigned  int64         `json:"tasks_assigned"`
	TasksCompleted int64         `json:"tasks_completed"`
	TasksFailed    int64         `json:"tasks_failed"`
	AvgExecTime    time.Duration `json:"avg_exec_time"`
	LastActive     time.Time     `json:"last_active"`
}

// WorkerPool manages a pool of workers
type WorkerPool interface {
	// Register registers a new worker
	Register(worker *Worker) error
	// Unregister unregisters a worker
	Unregister(workerID string) error
	// GetWorker gets a worker by ID
	GetWorker(workerID string) (*Worker, error)
	// SelectWorker selects a worker for task execution
	SelectWorker(labels map[string]string) (*Worker, error)
	// UpdateHeartbeat updates worker heartbeat
	UpdateHeartbeat(workerID string) error
	// GetAllWorkers returns all registered workers
	GetAllWorkers() []*Worker
	// GetActiveWorkers returns all active workers
	GetActiveWorkers() []*Worker
	// GetWorkerStats returns statistics for all workers
	GetWorkerStats() map[string]*WorkerStats
	// Start starts the worker pool
	Start(ctx context.Context) error
	// Stop stops the worker pool
	Stop() error
}

// LoadBalancer defines the interface for load balancing strategies
type LoadBalancer interface {
	// Select selects a worker from the available workers
	Select(workers []*Worker, labels map[string]string) *Worker
}

// LeastConnectionsBalancer implements least connections load balancing
type LeastConnectionsBalancer struct{}

// Select selects the worker with the least current load
func (b *LeastConnectionsBalancer) Select(workers []*Worker, labels map[string]string) *Worker {
	var selected *Worker
	minLoad := int(^uint(0) >> 1) // Max int

	for _, worker := range workers {
		// Skip workers that don't match labels
		if !matchesLabels(worker.Labels, labels) {
			continue
		}

		load := int(atomic.LoadInt32(&worker.CurrentLoad))
		if load < minLoad {
			minLoad = load
			selected = worker
		}
	}

	return selected
}

// RoundRobinBalancer implements round-robin load balancing
type RoundRobinBalancer struct {
	counter uint64
}

// Select selects a worker using round-robin
func (b *RoundRobinBalancer) Select(workers []*Worker, labels map[string]string) *Worker {
	// Filter workers by labels
	filtered := make([]*Worker, 0)
	for _, worker := range workers {
		if matchesLabels(worker.Labels, labels) {
			filtered = append(filtered, worker)
		}
	}

	if len(filtered) == 0 {
		return nil
	}

	// Get next index
	idx := atomic.AddUint64(&b.counter, 1) % uint64(len(filtered))
	return filtered[idx]
}

// WeightedBalancer implements weighted load balancing
type WeightedBalancer struct {
	weights map[string]int
}

// NewWeightedBalancer creates a new weighted balancer
func NewWeightedBalancer(weights map[string]int) *WeightedBalancer {
	return &WeightedBalancer{weights: weights}
}

// Select selects a worker based on weights
func (b *WeightedBalancer) Select(workers []*Worker, labels map[string]string) *Worker {
	// Filter workers by labels
	filtered := make([]*Worker, 0)
	for _, worker := range workers {
		if matchesLabels(worker.Labels, labels) {
			filtered = append(filtered, worker)
		}
	}

	if len(filtered) == 0 {
		return nil
	}

	// Select based on available capacity (weight)
	var selected *Worker
	maxCapacity := 0

	for _, worker := range workers {
		available := worker.Capacity - int(atomic.LoadInt32(&worker.CurrentLoad))
		if available > maxCapacity {
			maxCapacity = available
			selected = worker
		}
	}

	return selected
}

// matchesLabels checks if worker labels match required labels
func matchesLabels(workerLabels, requiredLabels map[string]string) bool {
	if len(requiredLabels) == 0 {
		return true
	}

	for key, value := range requiredLabels {
		if workerLabels[key] != value {
			return false
		}
	}

	return true
}

// DefaultWorkerPool implements WorkerPool with NATS support
type DefaultWorkerPool struct {
	workers         map[string]*Worker
	mu              sync.RWMutex
	balancer        LoadBalancer
	logger          *slog.Logger
	ctx             context.Context
	cancel          context.CancelFunc
	wg              sync.WaitGroup
	heartbeatTTL    time.Duration
	cleanupInterval time.Duration
	nc              *nats.Conn
	heartbeatSub    *nats.Subscription
	workerFactory   WorkerFactory
}

// WorkerFactory creates new workers
type WorkerFactory interface {
	CreateWorker(config WorkerConfig) (*Worker, error)
}

// WorkerConfig holds worker configuration
type WorkerConfig struct {
	Name     string
	Labels   map[string]string
	Capacity int
	Version  string
	Address  string
}

// DefaultWorkerPoolConfig holds configuration for DefaultWorkerPool
type DefaultWorkerPoolConfig struct {
	Balancer        LoadBalancer
	HeartbeatTTL    time.Duration
	CleanupInterval time.Duration
	NATSURL         string
}

// DefaultDefaultWorkerPoolConfig returns default configuration
func DefaultDefaultWorkerPoolConfig() DefaultWorkerPoolConfig {
	return DefaultWorkerPoolConfig{
		Balancer:        &LeastConnectionsBalancer{},
		HeartbeatTTL:    time.Second * 30,
		CleanupInterval: time.Second * 10,
		NATSURL:         "nats://localhost:4222",
	}
}

// NewDefaultWorkerPool creates a new default worker pool
func NewDefaultWorkerPool(config DefaultWorkerPoolConfig, logger *slog.Logger) *DefaultWorkerPool {
	if logger == nil {
		logger = slog.Default()
	}

	if config.Balancer == nil {
		config.Balancer = &LeastConnectionsBalancer{}
	}

	return &DefaultWorkerPool{
		workers:         make(map[string]*Worker),
		balancer:        config.Balancer,
		logger:          logger,
		heartbeatTTL:    config.HeartbeatTTL,
		cleanupInterval: config.CleanupInterval,
	}
}

// Connect establishes NATS connection for distributed worker management
func (p *DefaultWorkerPool) Connect(ctx context.Context) error {
	config := DefaultDefaultWorkerPoolConfig()

	nc, err := nats.Connect(config.NATSURL)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}
	p.nc = nc

	p.logger.Info("Worker pool connected to NATS")
	return nil
}

// Start starts the worker pool
func (p *DefaultWorkerPool) Start(ctx context.Context) error {
	p.ctx, p.cancel = context.WithCancel(ctx)

	// Subscribe to worker heartbeats if NATS is available
	if p.nc != nil {
		sub, err := p.nc.Subscribe("WORKFLOW.HEARTBEAT", p.handleHeartbeat)
		if err != nil {
			return fmt.Errorf("failed to subscribe to heartbeats: %w", err)
		}
		p.heartbeatSub = sub
	}

	// Start cleanup goroutine
	p.wg.Add(1)
	go p.cleanupLoop()

	p.logger.Info("Worker pool started")
	return nil
}

// Stop stops the worker pool
func (p *DefaultWorkerPool) Stop() error {
	if p.cancel != nil {
		p.cancel()
	}

	if p.heartbeatSub != nil {
		p.heartbeatSub.Unsubscribe()
	}

	p.wg.Wait()

	if p.nc != nil {
		p.nc.Close()
	}

	p.logger.Info("Worker pool stopped")
	return nil
}

// Register registers a new worker
func (p *DefaultWorkerPool) Register(worker *Worker) error {
	if worker.ID == "" {
		worker.ID = uuid.New().String()
	}

	if worker.Status == "" {
		worker.Status = WorkerStatusActive
	}
	worker.LastHeartbeat = time.Now()
	worker.RegisteredAt = time.Now()
	if worker.Stats == nil {
		worker.Stats = &WorkerStats{}
	}

	p.mu.Lock()
	p.workers[worker.ID] = worker
	p.mu.Unlock()

	p.logger.Info("Worker registered", "worker_id", worker.ID, "name", worker.Name)
	return nil
}

// Unregister unregisters a worker
func (p *DefaultWorkerPool) Unregister(workerID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	worker, ok := p.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	worker.Status = WorkerStatusOffline
	delete(p.workers, workerID)

	p.logger.Info("Worker unregistered", "worker_id", workerID)
	return nil
}

// GetWorker gets a worker by ID
func (p *DefaultWorkerPool) GetWorker(workerID string) (*Worker, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	worker, ok := p.workers[workerID]
	if !ok {
		return nil, fmt.Errorf("worker not found: %s", workerID)
	}

	return worker, nil
}

// SelectWorker selects a worker for task execution
func (p *DefaultWorkerPool) SelectWorker(labels map[string]string) (*Worker, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Get active workers
	activeWorkers := make([]*Worker, 0)
	for _, worker := range p.workers {
		if worker.Status == WorkerStatusActive {
			activeWorkers = append(activeWorkers, worker)
		}
	}

	if len(activeWorkers) == 0 {
		return nil, errors.New("no active workers available")
	}

	// Use load balancer to select worker
	selected := p.balancer.Select(activeWorkers, labels)
	if selected == nil {
		return nil, errors.New("no worker matches the required labels")
	}

	return selected, nil
}

// UpdateHeartbeat updates worker heartbeat
func (p *DefaultWorkerPool) UpdateHeartbeat(workerID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	worker, ok := p.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	worker.LastHeartbeat = time.Now()
	if worker.Status == WorkerStatusInactive {
		worker.Status = WorkerStatusActive
	}

	return nil
}

// GetAllWorkers returns all registered workers
func (p *DefaultWorkerPool) GetAllWorkers() []*Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	workers := make([]*Worker, 0, len(p.workers))
	for _, worker := range p.workers {
		workers = append(workers, worker)
	}

	return workers
}

// GetActiveWorkers returns all active workers
func (p *DefaultWorkerPool) GetActiveWorkers() []*Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	workers := make([]*Worker, 0)
	for _, worker := range p.workers {
		if worker.Status == WorkerStatusActive {
			workers = append(workers, worker)
		}
	}

	return workers
}

// GetWorkerStats returns statistics for all workers
func (p *DefaultWorkerPool) GetWorkerStats() map[string]*WorkerStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	stats := make(map[string]*WorkerStats)
	for id, worker := range p.workers {
		if worker.Stats != nil {
			stats[id] = &WorkerStats{
				TasksAssigned:  worker.Stats.TasksAssigned,
				TasksCompleted: worker.Stats.TasksCompleted,
				TasksFailed:    worker.Stats.TasksFailed,
				AvgExecTime:    worker.Stats.AvgExecTime,
				LastActive:     worker.Stats.LastActive,
			}
		}
	}

	return stats
}

// IncrementLoad increments the load counter for a worker
func (p *DefaultWorkerPool) IncrementLoad(workerID string) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	worker, ok := p.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	atomic.AddInt32(&worker.CurrentLoad, 1)
	atomic.AddInt64(&worker.Stats.TasksAssigned, 1)
	worker.Stats.LastActive = time.Now()

	return nil
}

// DecrementLoad decrements the load counter for a worker
func (p *DefaultWorkerPool) DecrementLoad(workerID string) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	worker, ok := p.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	current := atomic.LoadInt32(&worker.CurrentLoad)
	if current > 0 {
		atomic.AddInt32(&worker.CurrentLoad, -1)
	}

	return nil
}

// RecordTaskCompletion records task completion statistics
func (p *DefaultWorkerPool) RecordTaskCompletion(workerID string, success bool, duration time.Duration) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	worker, ok := p.workers[workerID]
	if !ok {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	if success {
		atomic.AddInt64(&worker.Stats.TasksCompleted, 1)
	} else {
		atomic.AddInt64(&worker.Stats.TasksFailed, 1)
	}

	// Update average execution time
	if worker.Stats.AvgExecTime == 0 {
		worker.Stats.AvgExecTime = duration
	} else {
		worker.Stats.AvgExecTime = (worker.Stats.AvgExecTime + duration) / 2
	}

	return nil
}

// handleHeartbeat processes heartbeat messages from workers
func (p *DefaultWorkerPool) handleHeartbeat(msg *nats.Msg) {
	var heartbeat WorkerHeartbeat
	if err := json.Unmarshal(msg.Data, &heartbeat); err != nil {
		p.logger.Error("Failed to unmarshal heartbeat", "error", err)
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	worker, ok := p.workers[heartbeat.WorkerID]
	if !ok {
		// Auto-register new worker
		worker = &Worker{
			ID:       heartbeat.WorkerID,
			Name:     heartbeat.WorkerName,
			Labels:   heartbeat.Labels,
			Capacity: heartbeat.Capacity,
			Version:  heartbeat.Version,
			Address:  heartbeat.Address,
			Status:   WorkerStatusActive,
			Stats:    &WorkerStats{},
		}
		p.workers[heartbeat.WorkerID] = worker
		p.logger.Info("New worker auto-registered via heartbeat", "worker_id", heartbeat.WorkerID)
	}

	worker.LastHeartbeat = time.Now()
	worker.CurrentLoad = int32(heartbeat.CurrentLoad)
	if worker.Status != WorkerStatusActive {
		worker.Status = WorkerStatusActive
		p.logger.Info("Worker reactivated", "worker_id", heartbeat.WorkerID)
	}
}

// cleanupLoop periodically cleans up stale workers
func (p *DefaultWorkerPool) cleanupLoop() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			p.cleanupStaleWorkers()
		}
	}
}

// cleanupStaleWorkers removes workers that haven't sent heartbeats
func (p *DefaultWorkerPool) cleanupStaleWorkers() {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	for id, worker := range p.workers {
		if now.Sub(worker.LastHeartbeat) > p.heartbeatTTL {
			if worker.Status != WorkerStatusOffline {
				worker.Status = WorkerStatusInactive
				p.logger.Warn("Worker marked inactive due to stale heartbeat", "worker_id", id)
			}
		}
	}
}

// WorkerHeartbeat represents a heartbeat message from a worker
type WorkerHeartbeat struct {
	WorkerID    string            `json:"worker_id"`
	WorkerName  string            `json:"worker_name"`
	Labels      map[string]string `json:"labels"`
	Capacity    int               `json:"capacity"`
	CurrentLoad int               `json:"current_load"`
	Version     string            `json:"version"`
	Address     string            `json:"address"`
}

// WorkerClient represents a client that can execute tasks
type WorkerClient interface {
	// Connect connects to the worker pool
	Connect(ctx context.Context) error
	// Disconnect disconnects from the worker pool
	Disconnect() error
	// Execute executes a task
	Execute(ctx context.Context, task *TaskRequest) (*TaskResponse, error)
	// StartHeartbeat starts sending heartbeats
	StartHeartbeat(ctx context.Context) error
}

// TaskRequest represents a task execution request
type TaskRequest struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Payload     map[string]interface{} `json:"payload"`
	WorkflowID  string                 `json:"workflow_id,omitempty"`
	ExecutionID string                 `json:"execution_id,omitempty"`
	NodeID      string                 `json:"node_id,omitempty"`
	Timeout     time.Duration          `json:"timeout"`
}

// TaskResponse represents a task execution response
type TaskResponse struct {
	TaskID   string      `json:"task_id"`
	Success  bool        `json:"success"`
	Output   interface{} `json:"output,omitempty"`
	Error    string      `json:"error,omitempty"`
	Duration time.Duration `json:"duration"`
}
