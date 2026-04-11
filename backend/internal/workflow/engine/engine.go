// Package engine provides the workflow execution engine
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// WorkflowEngine is the main workflow execution engine
type WorkflowEngine struct {
	registry          *models.NodeExecutorRegistry
	scheduler         Scheduler
	stateManager      *models.StateManager
	workerPool        *WorkerPool
	config            EngineConfig
	mu                sync.RWMutex
	runningExecutions map[string]context.CancelFunc
	eventHandlers     []EventHandler
	logger            *slog.Logger
}

// EngineConfig holds engine configuration
type EngineConfig struct {
	MaxConcurrentExecutions int
	DefaultTimeout          time.Duration
	EnablePersistence       bool
	EnableMetrics           bool
}

// DefaultEngineConfig returns default engine configuration
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		MaxConcurrentExecutions: 100,
		DefaultTimeout:          time.Hour,
		EnablePersistence:       true,
		EnableMetrics:           true,
	}
}

// EventHandler handles workflow events
type EventHandler func(event *WorkflowEvent)

// WorkflowEvent represents a workflow execution event
type WorkflowEvent struct {
	Type        EventType              `json:"type"`
	ExecutionID string                 `json:"execution_id"`
	WorkflowID  string                 `json:"workflow_id"`
	NodeID      string                 `json:"node_id,omitempty"`
	Status      models.ExecutionStatus `json:"status,omitempty"`
	Data        interface{}            `json:"data,omitempty"`
	Error       string                 `json:"error,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
}

// EventType represents workflow event types
type EventType string

const (
	EventExecutionStarted   EventType = "execution_started"
	EventExecutionCompleted EventType = "execution_completed"
	EventExecutionFailed    EventType = "execution_failed"
	EventExecutionCancelled EventType = "execution_cancelled"
	EventNodeStarted        EventType = "node_started"
	EventNodeCompleted      EventType = "node_completed"
	EventNodeFailed         EventType = "node_failed"
	EventNodeRetry          EventType = "node_retry"
)

// NewWorkflowEngine creates a new workflow engine
func NewWorkflowEngine(config EngineConfig, logger *slog.Logger) *WorkflowEngine {
	if logger == nil {
		logger = slog.Default()
	}
	return &WorkflowEngine{
		registry:          models.NewNodeExecutorRegistry(),
		config:            config,
		runningExecutions: make(map[string]context.CancelFunc),
		eventHandlers:     make([]EventHandler, 0),
		logger:            logger,
	}
}

// SetScheduler sets the task scheduler
func (e *WorkflowEngine) SetScheduler(scheduler Scheduler) {
	e.scheduler = scheduler
}

// SetStateManager sets the state manager
func (e *WorkflowEngine) SetStateManager(manager *models.StateManager) {
	e.stateManager = manager
}

// SetWorkerPool sets the worker pool
func (e *WorkflowEngine) SetWorkerPool(pool *WorkerPool) {
	e.workerPool = pool
}

// RegisterNodeExecutor registers a node executor
func (e *WorkflowEngine) RegisterNodeExecutor(nodeType models.NodeType, executor models.NodeExecutor) error {
	return e.registry.Register(nodeType, executor)
}

// RegisterEventHandler registers an event handler
func (e *WorkflowEngine) RegisterEventHandler(handler EventHandler) {
	e.eventHandlers = append(e.eventHandlers, handler)
}

// emitEvent emits a workflow event
func (e *WorkflowEngine) emitEvent(event *WorkflowEvent) {
	event.Timestamp = time.Now()
	for _, handler := range e.eventHandlers {
		go handler(event)
	}
}

// ExecuteWorkflow executes a workflow synchronously
func (e *WorkflowEngine) ExecuteWorkflow(ctx context.Context, workflow *models.Workflow, inputs map[string]interface{}) (*models.ExecutionResult, error) {
	// Create execution instance
	execution, err := models.NewExecution(workflow.ID, inputs)
	if err != nil {
		return nil, fmt.Errorf("failed to create execution: %w", err)
	}
	execution.Workflow = workflow

	// Execute
	return e.execute(ctx, workflow, execution, inputs)
}

// ExecuteAsync executes a workflow asynchronously
func (e *WorkflowEngine) ExecuteAsync(ctx context.Context, workflow *models.Workflow, inputs map[string]interface{}) (string, error) {
	// Create execution instance
	execution, err := models.NewExecution(workflow.ID, inputs)
	if err != nil {
		return "", fmt.Errorf("failed to create execution: %w", err)
	}

	// Schedule execution
	if e.scheduler != nil {
		task := &Task{
			ID:       execution.ID,
			Type:     TaskTypeExecution,
			Workflow: workflow,
			Inputs:   inputs,
		}
		if err := e.scheduler.Schedule(ctx, task); err != nil {
			return "", fmt.Errorf("failed to schedule execution: %w", err)
		}
		return execution.ID, nil
	}

	// Fallback to direct async execution
	go e.execute(context.Background(), workflow, execution, inputs)
	return execution.ID, nil
}

// execute performs the actual workflow execution
func (e *WorkflowEngine) execute(ctx context.Context, workflow *models.Workflow, execution *models.Execution, inputs map[string]interface{}) (*models.ExecutionResult, error) {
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

	// Execute nodes in order
	for i := 0; i < len(sortedNodes); i++ {
		node := sortedNodes[i]

		// Check if execution was cancelled
		select {
		case <-ctx.Done():
			return e.handleExecutionCancelled(execution, execCtx, ctx.Err())
		default:
		}

		// Check if node should be executed (condition evaluation)
		if !e.shouldExecuteNode(&node, execCtx) {
			e.logger.Debug("skipping node due to condition", "node_id", node.ID)
			continue
		}

		// Execute node
		result := e.executeNode(ctx, execCtx, &node)
		if !result.Success {
			// Handle error based on error strategy
			handled, shouldRetry := e.handleNodeError(execCtx, &node, result)
			if shouldRetry {
				// Retry the same node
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

// executeNode executes a single node
func (e *WorkflowEngine) executeNode(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node) *models.ExecutionResult {
	startTime := time.Now()

	// Emit node started event
	e.emitEvent(&WorkflowEvent{
		Type:        EventNodeStarted,
		ExecutionID: execCtx.ExecutionID,
		WorkflowID:  execCtx.WorkflowID,
		NodeID:      node.ID,
		Status:      models.ExecutionStatusRunning,
	})

	// Update node state
	state := &models.NodeState{
		NodeID:    node.ID,
		Status:    models.ExecutionStatusRunning,
		StartedAt: &startTime,
	}
	execCtx.SetNodeState(node.ID, state)

	// Save snapshot if persistence is enabled
	e.saveSnapshot(execCtx)

	// Get node executor
	executor, err := e.registry.Get(node.Type)
	if err != nil {
		result := models.NewExecutionFailure(node.ID, "EXECUTOR_NOT_FOUND", err.Error()).
			WithDuration(time.Since(startTime))
		e.updateNodeStateFailed(state, result)
		return result
	}

	// Build node configuration
	config := e.buildNodeConfig(node, execCtx)

	// Execute
	result := executor.Execute(ctx, execCtx, node, config)
	result.WithDuration(time.Since(startTime))

	if result.Success {
		// Store output
		execCtx.SetNodeOutput(node.ID, result.Output)
		e.updateNodeStateCompleted(state, result)

		// Emit completed event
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

		// Emit failed event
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

// shouldExecuteNode checks if a node should be executed based on conditions
func (e *WorkflowEngine) shouldExecuteNode(node *models.Node, execCtx *models.ExecutionContext) bool {
	// Check if all predecessor nodes have completed
	workflow := execCtx.Workflow
	if workflow == nil {
		return true
	}

	incomingEdges := workflow.GetIncomingEdges(node.ID)
	for _, edge := range incomingEdges {
		state, ok := execCtx.GetNodeState(edge.Source)
		if !ok || state.Status != models.ExecutionStatusCompleted {
			return false
		}

		// Check edge condition if present
		if edge.Config != nil && edge.Config["condition"] != nil {
			// Evaluate condition
			condition := edge.Config["condition"].(string)
			if !e.evaluateCondition(condition, execCtx) {
				return false
			}
		}
	}

	// Check node-level condition
	if node.Config != nil && node.Config["condition"] != nil {
		condition := node.Config["condition"].(string)
		return e.evaluateCondition(condition, execCtx)
	}

	return true
}

// evaluateCondition evaluates a condition expression
func (e *WorkflowEngine) evaluateCondition(condition string, execCtx *models.ExecutionContext) bool {
	e.logger.Debug("evaluating condition", "condition", condition)

	// Handle simple boolean values
	if condition == "true" {
		return true
	}
	if condition == "false" {
		return false
	}

	// Handle template-style variable references like {{variable}}
	if strings.HasPrefix(condition, "{{") && strings.HasSuffix(condition, "}}") {
		varName := condition[2 : len(condition)-2]
		val, err := execCtx.ResolveValue("{{" + varName + "}}")
		if err != nil {
			return false
		}
		switch v := val.(type) {
		case bool:
			return v
		case string:
			return v != "" && v != "false"
		case int, int64, float64:
			return v != 0
		default:
			return val != nil
		}
	}

	// Handle simple comparison expressions like "{{value}} > 20"
	// Parse pattern: {{variable}} operator value
	re := regexp.MustCompile(`\{\{(\w+)\}}\s*([<>]=?|==|!=)\s*(.+)`)
	matches := re.FindStringSubmatch(condition)
	if len(matches) == 4 {
		varName := matches[1]
		operator := matches[2]
		compareValue := strings.TrimSpace(matches[3])

		val, err := execCtx.ResolveValue("{{" + varName + "}}")
		if err != nil {
			return false
		}

		// Try to parse as number for numeric comparison
		if numVal, ok := toFloat64(val); ok {
			if compareNum, err := strconv.ParseFloat(compareValue, 64); err == nil {
				switch operator {
				case ">":
					return numVal > compareNum
				case ">=":
					return numVal >= compareNum
				case "<":
					return numVal < compareNum
				case "<=":
					return numVal <= compareNum
				case "==":
					return numVal == compareNum
				case "!=":
					return numVal != compareNum
				}
			}
		}

		// String comparison
		strVal := fmt.Sprintf("%v", val)
		switch operator {
		case "==":
			return strVal == compareValue
		case "!=":
			return strVal != compareValue
		}
	}

	// Default: return true for unknown conditions
	return true
}

// toFloat64 converts a value to float64
func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case int:
		return float64(val), true
	case int8:
		return float64(val), true
	case int16:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint8:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	case float32:
		return float64(val), true
	case float64:
		return val, true
	case string:
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// buildNodeConfig builds the configuration for a node
func (e *WorkflowEngine) buildNodeConfig(node *models.Node, execCtx *models.ExecutionContext) map[string]interface{} {
	config := make(map[string]interface{})

	// Copy node config
	for k, v := range node.Config {
		config[k] = v
	}

	// Resolve variable references
	for k, v := range config {
		if str, ok := v.(string); ok {
			resolved, err := execCtx.ResolveValue(str)
			if err == nil {
				config[k] = resolved
			}
		}
	}

	return config
}

// handleNodeError handles node execution errors
// Returns (handled, shouldRetry)
func (e *WorkflowEngine) handleNodeError(execCtx *models.ExecutionContext, node *models.Node, result *models.ExecutionResult) (bool, bool) {
	settings := execCtx.Settings

	// Check if we should retry
	state, ok := execCtx.GetNodeState(node.ID)
	if !ok {
		return false, false
	}

	if state.RetryCount < settings.RetryPolicy.MaxRetries {
		state.RetryCount++

		// Calculate retry delay
		delay := e.calculateRetryDelay(settings.RetryPolicy, state.RetryCount)

		// Emit retry event
		e.emitEvent(&WorkflowEvent{
			Type:        EventNodeRetry,
			ExecutionID: execCtx.ExecutionID,
			WorkflowID:  execCtx.WorkflowID,
			NodeID:      node.ID,
			Data:        map[string]int{"retry_count": state.RetryCount},
		})

		// Wait for delay
		time.Sleep(delay)

		return true, true // Retry handled, should retry
	}

	// Check error strategy
	if settings.ErrorStrategy == models.ErrorStrategyContinue {
		return true, false // Continue despite error
	}

	return false, false // Stop execution
}

// calculateRetryDelay calculates retry delay based on policy
func (e *WorkflowEngine) calculateRetryDelay(policy models.RetryPolicy, attempt int) time.Duration {
	switch policy.BackoffType {
	case models.BackoffFixed:
		return policy.BaseDelay
	case models.BackoffLinear:
		return policy.BaseDelay * time.Duration(attempt)
	case models.BackoffExponential:
		return policy.BaseDelay * time.Duration(1<<uint(attempt-1))
	default:
		return policy.BaseDelay
	}
}

// updateNodeStateCompleted updates node state to completed
func (e *WorkflowEngine) updateNodeStateCompleted(state *models.NodeState, result *models.ExecutionResult) {
	now := time.Now()
	state.Status = models.ExecutionStatusCompleted
	state.CompletedAt = &now
	if result.Output != nil {
		outputJSON, _ := json.Marshal(result.Output)
		state.Outputs = outputJSON
	}
}

// updateNodeStateFailed updates node state to failed
func (e *WorkflowEngine) updateNodeStateFailed(state *models.NodeState, result *models.ExecutionResult) {
	now := time.Now()
	state.Status = models.ExecutionStatusFailed
	state.CompletedAt = &now
	if result.Error != nil {
		state.Error = result.Error.Error()
	}
}

// saveSnapshot saves execution snapshot
func (e *WorkflowEngine) saveSnapshot(execCtx *models.ExecutionContext) {
	if e.stateManager == nil || !e.config.EnablePersistence {
		return
	}

	snapshot := execCtx.ToSnapshot()
	if err := e.stateManager.SaveSnapshot(nil, snapshot); err != nil {
		e.logger.Error("failed to save snapshot", "error", err, "execution_id", execCtx.ExecutionID)
	}
}

// handleExecutionError handles execution errors
func (e *WorkflowEngine) handleExecutionError(execution *models.Execution, execCtx *models.ExecutionContext, err error) (*models.ExecutionResult, error) {
	execCtx.Status = models.ExecutionStatusFailed
	e.emitEvent(&WorkflowEvent{
		Type:        EventExecutionFailed,
		ExecutionID: execution.ID,
		WorkflowID:  execution.WorkflowID,
		Status:      models.ExecutionStatusFailed,
		Error:       err.Error(),
	})
	return nil, err
}

// handleExecutionFailed handles failed execution
func (e *WorkflowEngine) handleExecutionFailed(execution *models.Execution, execCtx *models.ExecutionContext, err *models.ExecutionError) (*models.ExecutionResult, error) {
	execCtx.Status = models.ExecutionStatusFailed
	e.emitEvent(&WorkflowEvent{
		Type:        EventExecutionFailed,
		ExecutionID: execution.ID,
		WorkflowID:  execution.WorkflowID,
		NodeID:      err.NodeID,
		Status:      models.ExecutionStatusFailed,
		Error:       err.Error(),
	})
	return models.NewExecutionFailure(err.NodeID, err.Code, err.Error()), errors.New(err.Error())
}

// handleExecutionCancelled handles cancelled execution
func (e *WorkflowEngine) handleExecutionCancelled(execution *models.Execution, execCtx *models.ExecutionContext, err error) (*models.ExecutionResult, error) {
	execCtx.Status = models.ExecutionStatusCancelled
	e.emitEvent(&WorkflowEvent{
		Type:        EventExecutionCancelled,
		ExecutionID: execution.ID,
		WorkflowID:  execution.WorkflowID,
		Status:      models.ExecutionStatusCancelled,
		Error:       err.Error(),
	})
	return nil, err
}

// handleExecutionCompleted handles successful completion
func (e *WorkflowEngine) handleExecutionCompleted(execution *models.Execution, execCtx *models.ExecutionContext) (*models.ExecutionResult, error) {
	execCtx.Status = models.ExecutionStatusCompleted

	// Build final output from output nodes
	output := e.buildFinalOutput(execCtx)

	e.emitEvent(&WorkflowEvent{
		Type:        EventExecutionCompleted,
		ExecutionID: execution.ID,
		WorkflowID:  execution.WorkflowID,
		Status:      models.ExecutionStatusCompleted,
		Data:        output,
	})

	return models.NewExecutionResult(output), nil
}

// buildFinalOutput builds the final output from output nodes
func (e *WorkflowEngine) buildFinalOutput(execCtx *models.ExecutionContext) map[string]interface{} {
	output := make(map[string]interface{})
	workflow := execCtx.Workflow
	if workflow == nil {
		return execCtx.GetAllNodeOutputs()
	}

	// Find output nodes
	for _, node := range workflow.Nodes {
		if node.Type == models.NodeTypeOutput {
			if nodeOutput, ok := execCtx.GetNodeOutput(node.ID); ok {
				if node.Config != nil && node.Config["output_name"] != nil {
					output[node.Config["output_name"].(string)] = nodeOutput
				} else {
					output[node.ID] = nodeOutput
				}
			}
		}
	}

	if len(output) == 0 {
		return execCtx.GetAllNodeOutputs()
	}

	return output
}

// CancelExecution cancels a running execution
func (e *WorkflowEngine) CancelExecution(executionID string) error {
	e.mu.RLock()
	cancel, ok := e.runningExecutions[executionID]
	e.mu.RUnlock()

	if !ok {
		return fmt.Errorf("execution not found or not running: %s", executionID)
	}

	cancel()
	return nil
}

// GetExecutionStatus gets the status of an execution
func (e *WorkflowEngine) GetExecutionStatus(executionID string) (models.ExecutionStatus, error) {
	e.mu.RLock()
	_, running := e.runningExecutions[executionID]
	e.mu.RUnlock()

	if running {
		return models.ExecutionStatusRunning, nil
	}

	// Try to load from state manager
	if e.stateManager != nil {
		snapshot, err := e.stateManager.LoadSnapshot(nil, executionID)
		if err != nil {
			return "", fmt.Errorf("failed to load execution status: %w", err)
		}
		return snapshot.Status, nil
	}

	return "", fmt.Errorf("execution not found: %s", executionID)
}
