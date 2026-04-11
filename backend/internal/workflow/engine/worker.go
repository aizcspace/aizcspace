// Package engine provides worker pool functionality
package engine

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// WorkerPool manages a pool of workers for task execution
type WorkerPool struct {
	workers      []*Worker
	taskQueue    chan *WorkerTask
	resultQueue  chan *WorkerResult
	numWorkers   int
	maxQueueSize int
	mu           sync.RWMutex
	running      bool
	stopChan     chan struct{}
	wg           sync.WaitGroup
	logger       *slog.Logger
	metrics      *WorkerMetrics
}

// WorkerTask represents a task to be executed by a worker
type WorkerTask struct {
	ID          string
	Type        models.NodeType
	Node        *models.Node
	Context     *models.ExecutionContext
	Executor    models.NodeExecutor
	ResultChan  chan *WorkerResult
	SubmittedAt time.Time
	Timeout     time.Duration
}

// WorkerResult represents the result of a worker task
type WorkerResult struct {
	TaskID   string
	Result   *models.ExecutionResult
	Error    error
	Duration time.Duration
}

// WorkerMetrics tracks worker pool metrics
type WorkerMetrics struct {
	TasksSubmitted   int64
	TasksCompleted   int64
	TasksFailed      int64
	TasksTimedOut    int64
	ActiveWorkers    int64
	QueueDepth       int64
	AvgExecutionTime time.Duration
	mu               sync.RWMutex
}

// Worker represents a single worker in the pool
type Worker struct {
	id       int
	pool     *WorkerPool
	taskChan chan *WorkerTask
	stopChan chan struct{}
	logger   *slog.Logger
}

// WorkerPoolConfig holds worker pool configuration
type WorkerPoolConfig struct {
	NumWorkers   int
	MaxQueueSize int
	Timeout      time.Duration
}

// DefaultWorkerPoolConfig returns default configuration
func DefaultWorkerPoolConfig() WorkerPoolConfig {
	return WorkerPoolConfig{
		NumWorkers:   10,
		MaxQueueSize: 1000,
		Timeout:      time.Minute * 5,
	}
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(config WorkerPoolConfig, logger *slog.Logger) *WorkerPool {
	if logger == nil {
		logger = slog.Default()
	}

	return &WorkerPool{
		taskQueue:    make(chan *WorkerTask, config.MaxQueueSize),
		resultQueue:  make(chan *WorkerResult, config.MaxQueueSize),
		numWorkers:   config.NumWorkers,
		maxQueueSize: config.MaxQueueSize,
		stopChan:     make(chan struct{}),
		logger:       logger,
		metrics:      &WorkerMetrics{},
	}
}

// Start starts the worker pool
func (p *WorkerPool) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return nil
	}

	p.workers = make([]*Worker, p.numWorkers)
	for i := 0; i < p.numWorkers; i++ {
		worker := &Worker{
			id:       i,
			pool:     p,
			taskChan: make(chan *WorkerTask),
			stopChan: make(chan struct{}),
			logger:   p.logger.With("worker_id", i),
		}
		p.workers[i] = worker
		p.wg.Add(1)
		go worker.run(ctx)
	}

	p.running = true
	p.logger.Info("Worker pool started", "workers", p.numWorkers)
	return nil
}

// Stop stops the worker pool
func (p *WorkerPool) Stop() error {
	p.mu.Lock()
	if !p.running {
		p.mu.Unlock()
		return nil
	}
	p.running = false
	close(p.stopChan)
	p.mu.Unlock()

	// Stop all workers
	for _, worker := range p.workers {
		close(worker.stopChan)
	}

	// Wait for all workers to finish
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		p.logger.Info("Worker pool stopped")
	case <-time.After(time.Second * 30):
		p.logger.Warn("Worker pool stop timeout")
	}

	return nil
}

// Submit submits a task to the worker pool
func (p *WorkerPool) Submit(ctx context.Context, task *WorkerTask) (*WorkerResult, error) {
	p.mu.RLock()
	if !p.running {
		p.mu.RUnlock()
		return nil, fmt.Errorf("worker pool not running")
	}
	p.mu.RUnlock()

	// Check queue depth
	if len(p.taskQueue) >= p.maxQueueSize {
		return nil, fmt.Errorf("task queue full")
	}

	// Set defaults
	if task.ID == "" {
		task.ID = fmt.Sprintf("task-%d", time.Now().UnixNano())
	}
	if task.ResultChan == nil {
		task.ResultChan = make(chan *WorkerResult, 1)
	}
	if task.SubmittedAt.IsZero() {
		task.SubmittedAt = time.Now()
	}

	// Update metrics
	p.metrics.mu.Lock()
	p.metrics.TasksSubmitted++
	p.metrics.QueueDepth = int64(len(p.taskQueue))
	p.metrics.mu.Unlock()

	// Submit task
	select {
	case p.taskQueue <- task:
		p.logger.Debug("Task submitted", "task_id", task.ID)
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-p.stopChan:
		return nil, fmt.Errorf("worker pool stopped")
	}

	// Wait for result
	select {
	case result := <-task.ResultChan:
		return result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(task.Timeout):
		p.metrics.mu.Lock()
		p.metrics.TasksTimedOut++
		p.metrics.mu.Unlock()
		return nil, fmt.Errorf("task timeout")
	}
}

// SubmitAsync submits a task asynchronously
func (p *WorkerPool) SubmitAsync(ctx context.Context, task *WorkerTask) error {
	p.mu.RLock()
	if !p.running {
		p.mu.RUnlock()
		return fmt.Errorf("worker pool not running")
	}
	p.mu.RUnlock()

	if task.ID == "" {
		task.ID = fmt.Sprintf("task-%d", time.Now().UnixNano())
	}
	if task.SubmittedAt.IsZero() {
		task.SubmittedAt = time.Now()
	}

	p.metrics.mu.Lock()
	p.metrics.TasksSubmitted++
	p.metrics.mu.Unlock()

	select {
	case p.taskQueue <- task:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-p.stopChan:
		return fmt.Errorf("worker pool stopped")
	}
}

// GetMetrics returns current metrics
func (p *WorkerPool) GetMetrics() WorkerMetrics {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()
	return WorkerMetrics{
		TasksSubmitted:   p.metrics.TasksSubmitted,
		TasksCompleted:   p.metrics.TasksCompleted,
		TasksFailed:      p.metrics.TasksFailed,
		TasksTimedOut:    p.metrics.TasksTimedOut,
		ActiveWorkers:    p.metrics.ActiveWorkers,
		QueueDepth:       p.metrics.QueueDepth,
		AvgExecutionTime: p.metrics.AvgExecutionTime,
	}
}

// run is the main worker loop
func (w *Worker) run(ctx context.Context) {
	defer w.pool.wg.Done()

	w.logger.Debug("Worker started")

	for {
		select {
		case task := <-w.pool.taskQueue:
			w.executeTask(ctx, task)
		case <-w.stopChan:
			w.logger.Debug("Worker stopped")
			return
		case <-ctx.Done():
			w.logger.Debug("Worker context cancelled")
			return
		}
	}
}

// executeTask executes a single task
func (w *Worker) executeTask(ctx context.Context, task *WorkerTask) {
	start := time.Now()

	w.logger.Debug("Executing task", "task_id", task.ID, "type", task.Type)

	// Create task context with timeout
	taskCtx, cancel := context.WithTimeout(ctx, task.Timeout)
	defer cancel()

	// Execute
	result := task.Executor.Execute(taskCtx, task.Context, task.Node, task.Node.Config)
	duration := time.Since(start)

	workerResult := &WorkerResult{
		TaskID:   task.ID,
		Result:   result,
		Duration: duration,
	}

	// Update metrics
	w.pool.metrics.mu.Lock()
	if result.Success {
		w.pool.metrics.TasksCompleted++
	} else {
		w.pool.metrics.TasksFailed++
	}
	w.pool.metrics.QueueDepth = int64(len(w.pool.taskQueue))
	w.pool.metrics.mu.Unlock()

	// Send result
	if task.ResultChan != nil {
		select {
		case task.ResultChan <- workerResult:
		case <-time.After(time.Second * 5):
			w.logger.Warn("Timeout sending result", "task_id", task.ID)
		}
	}

	w.logger.Debug("Task completed", "task_id", task.ID, "duration", duration)
}

// ConcurrentExecutor executes nodes concurrently
type ConcurrentExecutor struct {
	pool        *WorkerPool
	maxParallel int
}

// NewConcurrentExecutor creates a new concurrent executor
func NewConcurrentExecutor(pool *WorkerPool, maxParallel int) *ConcurrentExecutor {
	if maxParallel <= 0 {
		maxParallel = 5
	}
	return &ConcurrentExecutor{
		pool:        pool,
		maxParallel: maxParallel,
	}
}

// ExecuteConcurrent executes multiple nodes concurrently
func (e *ConcurrentExecutor) ExecuteConcurrent(ctx context.Context, tasks []*WorkerTask) ([]*WorkerResult, error) {
	if len(tasks) == 0 {
		return []*WorkerResult{}, nil
	}

	// Use semaphore to limit concurrency
	sem := make(chan struct{}, e.maxParallel)
	results := make([]*WorkerResult, len(tasks))
	errChan := make(chan error, len(tasks))
	var wg sync.WaitGroup

	for i, task := range tasks {
		wg.Add(1)
		go func(index int, t *WorkerTask) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			result, err := e.pool.Submit(ctx, t)
			if err != nil {
				errChan <- fmt.Errorf("task %s failed: %w", t.ID, err)
				return
			}
			results[index] = result
		}(i, task)
	}

	wg.Wait()
	close(errChan)

	// Check for errors
	var errs []error
	for err := range errChan {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return results, fmt.Errorf("concurrent execution had %d errors", len(errs))
	}

	return results, nil
}

// BatchProcessor processes tasks in batches
type BatchProcessor struct {
	pool      *WorkerPool
	batchSize int
	logger    *slog.Logger
}

// NewBatchProcessor creates a new batch processor
func NewBatchProcessor(pool *WorkerPool, batchSize int, logger *slog.Logger) *BatchProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if batchSize <= 0 {
		batchSize = 10
	}
	return &BatchProcessor{
		pool:      pool,
		batchSize: batchSize,
		logger:    logger,
	}
}

// ProcessBatch processes a batch of tasks
func (p *BatchProcessor) ProcessBatch(ctx context.Context, tasks []*WorkerTask) ([]*WorkerResult, error) {
	results := make([]*WorkerResult, 0, len(tasks))

	for i := 0; i < len(tasks); i += p.batchSize {
		end := i + p.batchSize
		if end > len(tasks) {
			end = len(tasks)
		}

		batch := tasks[i:end]
		batchResults, err := p.processBatchInternal(ctx, batch)
		if err != nil {
			p.logger.Error("Batch processing failed", "batch_index", i/p.batchSize, "error", err)
			return results, err
		}

		results = append(results, batchResults...)
	}

	return results, nil
}

func (p *BatchProcessor) processBatchInternal(ctx context.Context, tasks []*WorkerTask) ([]*WorkerResult, error) {
	results := make([]*WorkerResult, len(tasks))
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error

	for i, task := range tasks {
		wg.Add(1)
		go func(index int, t *WorkerTask) {
			defer wg.Done()

			result, err := p.pool.Submit(ctx, t)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			results[index] = result
		}(i, task)
	}

	wg.Wait()

	if firstErr != nil {
		return results, firstErr
	}

	return results, nil
}
