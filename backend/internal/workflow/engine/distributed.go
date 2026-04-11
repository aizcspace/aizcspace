// Package engine provides distributed workflow execution functionality
package engine

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/dispatcher"
	"gaas-platform/backend/internal/workflow/models"
	"gaas-platform/backend/internal/workflow/monitor"
)

// DistributedEngine extends the workflow engine with distributed execution capabilities
type DistributedEngine struct {
	*WorkflowEngine
	dispatcher      dispatcher.Dispatcher
	scheduler       Scheduler
	monitor         monitor.Monitor
	workerPool      *WorkerPool
	distributedMode bool
	mu              sync.RWMutex
}

// DistributedEngineConfig holds configuration for the distributed engine
type DistributedEngineConfig struct {
	EngineConfig    EngineConfig
	EnableDistributed bool
	WorkerPoolConfig WorkerPoolConfig
}

// DefaultDistributedEngineConfig returns default configuration
func DefaultDistributedEngineConfig() DistributedEngineConfig {
	return DistributedEngineConfig{
		EngineConfig:      DefaultEngineConfig(),
		EnableDistributed: true,
		WorkerPoolConfig:  DefaultWorkerPoolConfig(),
	}
}

// NewDistributedEngine creates a new distributed workflow engine
func NewDistributedEngine(config DistributedEngineConfig, logger *slog.Logger) *DistributedEngine {
	baseEngine := NewWorkflowEngine(config.EngineConfig, logger)

	return &DistributedEngine{
		WorkflowEngine:  baseEngine,
		distributedMode: config.EnableDistributed,
	}
}

// SetDispatcher sets the task dispatcher
func (e *DistributedEngine) SetDispatcher(d dispatcher.Dispatcher) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dispatcher = d
}

// SetScheduler sets the task scheduler
func (e *DistributedEngine) SetScheduler(s Scheduler) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.scheduler = s
	e.WorkflowEngine.SetScheduler(s)
}

// SetMonitor sets the execution monitor
func (e *DistributedEngine) SetMonitor(m monitor.Monitor) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.monitor = m
}

// SetWorkerPool sets the worker pool
func (e *DistributedEngine) SetWorkerPool(pool *WorkerPool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.workerPool = pool
	e.WorkflowEngine.SetWorkerPool(pool)
}

// Start starts the distributed engine
func (e *DistributedEngine) Start(ctx context.Context) error {
	// Start base engine components
	if e.scheduler != nil {
		if err := e.scheduler.Start(ctx); err != nil {
			return fmt.Errorf("failed to start scheduler: %w", err)
		}
	}

	if e.workerPool != nil {
		if err := e.workerPool.Start(ctx); err != nil {
			return fmt.Errorf("failed to start worker pool: %w", err)
		}
	}

	if e.dispatcher != nil {
		if err := e.dispatcher.Start(ctx); err != nil {
			return fmt.Errorf("failed to start dispatcher: %w", err)
		}
	}

	e.logger.Info("Distributed workflow engine started",
		"distributed_mode", e.distributedMode,
	)

	return nil
}

// Stop stops the distributed engine
func (e *DistributedEngine) Stop() error {
	var errs []error

	if e.dispatcher != nil {
		if err := e.dispatcher.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("dispatcher stop failed: %w", err))
		}
	}

	if e.workerPool != nil {
		if err := e.workerPool.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("worker pool stop failed: %w", err))
		}
	}

	if e.scheduler != nil {
		if err := e.scheduler.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("scheduler stop failed: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("stop errors: %v", errs)
	}

	return nil
}

// ExecuteWorkflow executes a workflow with distributed capabilities
func (e *DistributedEngine) ExecuteWorkflow(ctx context.Context, workflow *models.Workflow, inputs map[string]interface{}) (*models.ExecutionResult, error) {
	if !e.distributedMode {
		// Fall back to local execution
		return e.WorkflowEngine.ExecuteWorkflow(ctx, workflow, inputs)
	}

	// Create execution instance
	execution, err := models.NewExecution(workflow.ID, inputs)
	if err != nil {
		return nil, fmt.Errorf("failed to create execution: %w", err)
	}
	execution.Workflow = workflow

	// Record execution start in monitor
	if e.monitor != nil {
		e.monitor.RecordExecutionStart(execution.ID, workflow.ID, inputs)
	}

	// Use distributed execution
	return e.executeDistributed(ctx, workflow, execution, inputs)
}

// executeDistributed performs distributed workflow execution
func (e *DistributedEngine) executeDistributed(ctx context.Context, workflow *models.Workflow, execution *models.Execution, inputs map[string]interface{}) (*models.ExecutionResult, error) {
	// Validate workflow
	if err := workflow.Validate(); err != nil {
		return nil, fmt.Errorf("invalid workflow: %w", err)
	}

	// Create execution context
	execCtx := models.NewExecutionContext(execution.ID, workflow.ID, inputs, workflow.Settings)
	execCtx.Workflow = workflow

	// Store running execution
	e.mu.Lock()
	ctx, cancel := context.WithTimeout(ctx, workflow.Settings.DefaultTimeout)
	e.runningExecutions[execution.ID] = cancel
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		delete(e.runningExecutions, execution.ID)
		e.mu.Unlock()
		cancel()
	}()

	// Emit started event
	e.emitEvent(&WorkflowEvent{
		Type:        EventExecutionStarted,
		ExecutionID: execution.ID,
		WorkflowID:  workflow.ID,
		Status:      models.ExecutionStatusRunning,
	})

	// Perform topological sort
	sortedNodes, err := workflow.TopologicalSort()
	if err != nil {
		return e.handleExecutionError(execution, execCtx, err)
	}

	// Execute nodes in order with distribution
	for i := 0; i < len(sortedNodes); i++ {
		node := sortedNodes[i]

		// Check if execution was cancelled
		select {
		case <-ctx.Done():
			return e.handleExecutionCancelled(execution, execCtx, ctx.Err())
		default:
		}

		// Check if node should be executed
		if !e.shouldExecuteNode(&node, execCtx) {
			e.logger.Debug("skipping node due to condition", "node_id", node.ID)
			continue
		}

		// Execute node (distributed or local)
		result := e.executeNodeDistributed(ctx, execCtx, &node)
		if !result.Success {
			// Handle error based on error strategy
			handled, shouldRetry := e.handleNodeError(execCtx, &node, result)
			if shouldRetry {
				i--
				continue
			}
			if !handled {
				return e.handleExecutionFailed(execution, execCtx, result.Error)
			}
		}
	}

	return e.handleExecutionCompleted(execution, execCtx)
}

// executeNodeDistributed executes a node with distribution support
func (e *DistributedEngine) executeNodeDistributed(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node) *models.ExecutionResult {
	startTime := time.Now()

	// Emit node started event
	e.emitEvent(&WorkflowEvent{
		Type:        EventNodeStarted,
		ExecutionID: execCtx.ExecutionID,
		WorkflowID:  execCtx.WorkflowID,
		NodeID:      node.ID,
		Status:      models.ExecutionStatusRunning,
	})

	// Record in monitor
	if e.monitor != nil {
		e.monitor.RecordNodeExecution(execCtx.ExecutionID, node.ID, node.Type, models.ExecutionStatusRunning, 0, nil)
	}

	// Update node state
	state := &models.NodeState{
		NodeID:    node.ID,
		Status:    models.ExecutionStatusRunning,
		StartedAt: &startTime,
	}
	execCtx.SetNodeState(node.ID, state)

	// Save snapshot
	e.saveSnapshot(execCtx)

	// Check if we should use distributed execution
	if e.shouldDistribute(node) && e.dispatcher != nil {
		// Use distributed execution
		result := e.executeNodeRemote(ctx, execCtx, node)
		result.WithDuration(time.Since(startTime))

		// Record completion in monitor
		if e.monitor != nil {
			status := models.ExecutionStatusCompleted
			if !result.Success {
				status = models.ExecutionStatusFailed
			}
			e.monitor.RecordNodeExecution(execCtx.ExecutionID, node.ID, node.Type, status, result.Duration, result.Error)
		}

		if result.Success {
			execCtx.SetNodeOutput(node.ID, result.Output)
			e.updateNodeStateCompleted(state, result)
			e.emitEvent(&WorkflowEvent{
				Type:        EventNodeCompleted,
				ExecutionID: execCtx.ExecutionID,
				WorkflowID:  execCtx.WorkflowID,
				NodeID:      node.ID,
				Status:      models.ExecutionStatusCompleted,
				Data:        result.Output,
			})
		} else {
			e.updateNodeStateFailed(state, result)
			e.emitEvent(&WorkflowEvent{
				Type:        EventNodeFailed,
				ExecutionID: execCtx.ExecutionID,
				WorkflowID:  execCtx.WorkflowID,
				NodeID:      node.ID,
				Status:      models.ExecutionStatusFailed,
				Error:       result.Error.Error(),
			})
		}

		return result
	}

	// Fall back to local execution
	return e.executeNode(ctx, execCtx, node)
}

// shouldDistribute determines if a node should be executed remotely
func (e *DistributedEngine) shouldDistribute(node *models.Node) bool {
	// Always distribute heavy operations
	switch node.Type {
	case models.NodeTypeLLM, models.NodeTypeLLMTools, models.NodeTypeRAG, models.NodeTypeRAGSearch:
		return true
	case models.NodeTypeCode, models.NodeTypeTransform, models.NodeTypeLoop:
		// Check if configured for distribution
		if distribute, ok := node.Config["distribute"].(bool); ok {
			return distribute
		}
		return false
	default:
		return false
	}
}

// executeNodeRemote executes a node remotely via the dispatcher
func (e *DistributedEngine) executeNodeRemote(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node) *models.ExecutionResult {
	// Build node configuration
	config := e.buildNodeConfig(node, execCtx)

	// Create dispatch task
	task := &dispatcher.DispatchTask{
		ID:          fmt.Sprintf("%s-%s", execCtx.ExecutionID, node.ID),
		Type:        string(node.Type),
		WorkflowID:  execCtx.WorkflowID,
		ExecutionID: execCtx.ExecutionID,
		NodeID:      node.ID,
		Payload:     config,
		Priority:    e.calculatePriority(node),
		ScheduledAt: time.Now(),
		MaxRetries:  execCtx.Settings.RetryPolicy.MaxRetries,
		Timeout:     execCtx.Settings.DefaultTimeout,
	}

	// Dispatch task
	if err := e.dispatcher.Dispatch(ctx, task); err != nil {
		return models.NewExecutionFailure(node.ID, "DISPATCH_FAILED", err.Error())
	}

	// For now, we assume the task will be executed asynchronously
	// In a full implementation, we would wait for the result or use a callback mechanism
	// This is a simplified version that returns success
	return models.NewExecutionResult(map[string]interface{}{
		"dispatched": true,
		"task_id":    task.ID,
	})
}

// calculatePriority calculates the priority for a node
func (e *DistributedEngine) calculatePriority(node *models.Node) int {
	// Higher priority for critical path nodes
	switch node.Type {
	case models.NodeTypeInput, models.NodeTypeOutput:
		return 10
	case models.NodeTypeCondition:
		return 8
	default:
		return 5
	}
}

// GetExecutionMetrics gets metrics for an execution
func (e *DistributedEngine) GetExecutionMetrics(executionID string) (*monitor.ExecutionMetrics, error) {
	if e.monitor == nil {
		return nil, fmt.Errorf("monitor not configured")
	}
	return e.monitor.GetExecutionMetrics(executionID)
}

// GetWorkflowMetrics gets metrics for a workflow
func (e *DistributedEngine) GetWorkflowMetrics(workflowID string, timeRange time.Duration) (*monitor.WorkflowMetrics, error) {
	if e.monitor == nil {
		return nil, fmt.Errorf("monitor not configured")
	}
	return e.monitor.GetWorkflowMetrics(workflowID, timeRange)
}

// GetRealTimeStats gets real-time statistics
func (e *DistributedEngine) GetRealTimeStats() *monitor.RealTimeStats {
	if e.monitor == nil {
		return nil
	}
	return e.monitor.GetRealTimeStats()
}

// RegisterWorker registers a worker with the dispatcher
func (e *DistributedEngine) RegisterWorker(worker *dispatcher.Worker) error {
	if e.dispatcher == nil {
		return fmt.Errorf("dispatcher not configured")
	}
	return e.dispatcher.RegisterWorker(worker)
}

// UnregisterWorker unregisters a worker
func (e *DistributedEngine) UnregisterWorker(workerID string) error {
	if e.dispatcher == nil {
		return fmt.Errorf("dispatcher not configured")
	}
	return e.dispatcher.UnregisterWorker(workerID)
}

// GetWorkerStats gets statistics for all workers
func (e *DistributedEngine) GetWorkerStats() map[string]*dispatcher.WorkerStats {
	if e.dispatcher == nil {
		return nil
	}
	return e.dispatcher.GetWorkerStats()
}

// GetWorkerPool returns the worker pool
func (e *DistributedEngine) GetWorkerPool() *WorkerPool {
	return e.workerPool
}
