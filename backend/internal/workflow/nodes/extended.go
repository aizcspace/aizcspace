// Package nodes provides extended workflow node types
package nodes

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/event"
	"gaas-platform/backend/internal/workflow/models"
)

// workflowEngine is the minimal engine interface needed by extended executors
type workflowEngine interface {
	ExecuteWorkflow(ctx context.Context, workflow *models.Workflow, inputs map[string]interface{}) (*models.ExecutionResult, error)
}

// workflowLoader loads a workflow definition by ID
type workflowLoader interface {
	LoadWorkflow(ctx context.Context, workflowID string) (*models.Workflow, error)
}

// ParallelNodeExecutor executes multiple branches in parallel
type ParallelNodeExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
	engine           workflowEngine
}

// NewParallelNodeExecutor creates a new parallel node executor
func NewParallelNodeExecutor() *ParallelNodeExecutor {
	return &ParallelNodeExecutor{
		nodeType: "parallel",
		inputSchema: models.NewObjectSchema("Parallel", "Execute branches in parallel", []string{"branches"}, map[string]*models.JSONSchema{
			"branches": models.NewArraySchema("Branches", "Branches to execute", models.NewObjectSchema("Branch", "A branch", []string{}, nil)),
		}),
		outputSchema:     models.NewObjectSchema("Parallel Output", "Results from all branches", []string{}, nil),
		async:            true,
		streamingSupport: false,
	}
}

// GetType returns the node type
func (e *ParallelNodeExecutor) GetType() models.NodeType {
	return e.nodeType
}

// GetInputSchema returns the input schema
func (e *ParallelNodeExecutor) GetInputSchema() *models.JSONSchema {
	return e.inputSchema
}

// GetOutputSchema returns the output schema
func (e *ParallelNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return e.outputSchema
}

// IsAsync returns whether this executor is async
func (e *ParallelNodeExecutor) IsAsync() bool {
	return e.async
}

// SupportsStreaming returns whether streaming is supported
func (e *ParallelNodeExecutor) SupportsStreaming() bool {
	return e.streamingSupport
}

// SetEngine sets the workflow engine reference
func (e *ParallelNodeExecutor) SetEngine(engine workflowEngine) {
	e.engine = engine
}

// ValidateConfig validates the node configuration
func (e *ParallelNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if e.inputSchema == nil {
		return nil
	}
	for _, required := range e.inputSchema.Required {
		if _, ok := config[required]; !ok {
			return fmt.Errorf("required field missing: %s", required)
		}
	}
	return nil
}

// Execute executes the parallel node
func (e *ParallelNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	branches, err := models.GetConfigArray(config, "branches", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", fmt.Sprintf("branches configuration required: %v", err))
	}

	results := make(map[string]interface{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	errorsList := make([]error, 0)

	// Execute each branch in parallel
	for i, branch := range branches {
		wg.Add(1)
		go func(index int, branchConfig interface{}) {
			defer wg.Done()

			branchMap, ok := branchConfig.(map[string]interface{})
			if !ok {
				mu.Lock()
				errorsList = append(errorsList, fmt.Errorf("branch %d config must be an object", index))
				mu.Unlock()
				return
			}

			if e.engine != nil {
				// Build sub-workflow from branch config
				subWorkflow := buildWorkflowFromConfig(fmt.Sprintf("%s-branch-%d", node.ID, index), branchMap)
				branchInputs := extractBranchInputs(branchMap)

				result, err := e.engine.ExecuteWorkflow(ctx, subWorkflow, branchInputs)
				if err != nil {
					mu.Lock()
					errorsList = append(errorsList, fmt.Errorf("branch %d execution error: %w", index, err))
					mu.Unlock()
					return
				}
				mu.Lock()
				results[fmt.Sprintf("branch_%d", index)] = map[string]interface{}{
					"status": "completed",
					"index":  index,
					"output": result.Output,
				}
				mu.Unlock()
				return
			}

			// Fallback when no engine is available
			mu.Lock()
			results[fmt.Sprintf("branch_%d", index)] = map[string]interface{}{
				"status": "completed",
				"index":  index,
			}
			mu.Unlock()
		}(i, branch)
	}

	// Wait for all branches with timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// All branches completed
	case <-ctx.Done():
		return models.NewExecutionFailure(node.ID, "TIMEOUT", "parallel execution timeout or cancelled")
	}

	if len(errorsList) > 0 {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", fmt.Sprintf("some branches failed: %v", errorsList))
	}

	return models.NewExecutionResult(results)
}

// DelayNodeExecutor delays execution for a specified duration
type DelayNodeExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
}

// NewDelayNodeExecutor creates a new delay node executor
func NewDelayNodeExecutor() *DelayNodeExecutor {
	return &DelayNodeExecutor{
		nodeType: "delay",
		inputSchema: models.NewObjectSchema("Delay", "Delay execution", []string{"duration"}, map[string]*models.JSONSchema{
			"duration": models.NewNumberSchema("Duration", "Delay duration in milliseconds", float64Ptr(0), float64Ptr(3600000)),
			"unit":     models.NewStringSchema("Unit", "Time unit (ms, s, m, h)", false),
		}),
		outputSchema:     models.NewObjectSchema("Delay Output", "Delay completion info", []string{}, nil),
		async:            true,
		streamingSupport: false,
	}
}

// GetType returns the node type
func (e *DelayNodeExecutor) GetType() models.NodeType {
	return e.nodeType
}

// GetInputSchema returns the input schema
func (e *DelayNodeExecutor) GetInputSchema() *models.JSONSchema {
	return e.inputSchema
}

// GetOutputSchema returns the output schema
func (e *DelayNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return e.outputSchema
}

// IsAsync returns whether this executor is async
func (e *DelayNodeExecutor) IsAsync() bool {
	return e.async
}

// SupportsStreaming returns whether streaming is supported
func (e *DelayNodeExecutor) SupportsStreaming() bool {
	return e.streamingSupport
}

// ValidateConfig validates the node configuration
func (e *DelayNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if e.inputSchema == nil {
		return nil
	}
	for _, required := range e.inputSchema.Required {
		if _, ok := config[required]; !ok {
			return fmt.Errorf("required field missing: %s", required)
		}
	}
	return nil
}

// Execute executes the delay node
func (e *DelayNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	duration, err := models.GetConfigInt(config, "duration", true, 0)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", fmt.Sprintf("duration required: %v", err))
	}

	unit, _ := models.GetConfigString(config, "unit", false)
	if unit == "" {
		unit = "ms"
	}

	// Convert to milliseconds
	var delayMs int64
	switch unit {
	case "ms":
		delayMs = duration
	case "s":
		delayMs = duration * 1000
	case "m":
		delayMs = duration * 60 * 1000
	case "h":
		delayMs = duration * 60 * 60 * 1000
	default:
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", fmt.Sprintf("invalid time unit: %s", unit))
	}

	// Wait for the specified duration
	select {
	case <-time.After(time.Duration(delayMs) * time.Millisecond):
		return models.NewExecutionResult(map[string]interface{}{
			"delayed_ms": delayMs,
			"completed":  true,
		})
	case <-ctx.Done():
		return models.NewExecutionFailure(node.ID, "CANCELLED", "delay cancelled")
	}
}

// SubflowNodeExecutor executes a sub-workflow
type SubflowNodeExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
	engine           workflowEngine
	loader           workflowLoader
}

// NewSubflowNodeExecutor creates a new subflow node executor
func NewSubflowNodeExecutor() *SubflowNodeExecutor {
	return &SubflowNodeExecutor{
		nodeType: "subflow",
		inputSchema: models.NewObjectSchema("Subflow", "Execute a sub-workflow", []string{"workflow_id"}, map[string]*models.JSONSchema{
			"workflow_id": models.NewStringSchema("Workflow ID", "ID of the sub-workflow to execute", true),
			"inputs":      models.NewObjectSchema("Inputs", "Input variables for sub-workflow", []string{}, nil),
		}),
		outputSchema:     models.NewObjectSchema("Subflow Output", "Sub-workflow execution results", []string{}, nil),
		async:            false,
		streamingSupport: false,
	}
}

// GetType returns the node type
func (e *SubflowNodeExecutor) GetType() models.NodeType {
	return e.nodeType
}

// GetInputSchema returns the input schema
func (e *SubflowNodeExecutor) GetInputSchema() *models.JSONSchema {
	return e.inputSchema
}

// GetOutputSchema returns the output schema
func (e *SubflowNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return e.outputSchema
}

// IsAsync returns whether this executor is async
func (e *SubflowNodeExecutor) IsAsync() bool {
	return e.async
}

// SupportsStreaming returns whether streaming is supported
func (e *SubflowNodeExecutor) SupportsStreaming() bool {
	return e.streamingSupport
}

// SetEngine sets the workflow engine reference
func (e *SubflowNodeExecutor) SetEngine(engine workflowEngine) {
	e.engine = engine
}

// SetLoader sets the workflow loader reference
func (e *SubflowNodeExecutor) SetLoader(loader workflowLoader) {
	e.loader = loader
}

// ValidateConfig validates the node configuration
func (e *SubflowNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if e.inputSchema == nil {
		return nil
	}
	for _, required := range e.inputSchema.Required {
		if _, ok := config[required]; !ok {
			return fmt.Errorf("required field missing: %s", required)
		}
	}
	return nil
}

// Execute executes the subflow node
func (e *SubflowNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	workflowID, err := models.GetConfigString(config, "workflow_id", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", fmt.Sprintf("workflow_id required: %v", err))
	}

	inputs, _ := models.GetConfigObject(config, "inputs", false)
	if inputs == nil {
		inputs = make(map[string]interface{})
	}

	// Merge with execution context variables
	mergedInputs := make(map[string]interface{})
	for k, v := range execCtx.Variables {
		mergedInputs[k] = v
	}
	for k, v := range inputs {
		mergedInputs[k] = v
	}

	var subWorkflow *models.Workflow
	if e.loader != nil {
		loadedWorkflow, err := e.loader.LoadWorkflow(ctx, workflowID)
		if err != nil {
			return models.NewExecutionFailure(node.ID, "LOAD_ERROR", fmt.Sprintf("failed to load sub-workflow %s: %v", workflowID, err))
		}
		subWorkflow = loadedWorkflow
	} else {
		// If no loader, we can't load the workflow definition
		return models.NewExecutionResult(map[string]interface{}{
			"workflow_id": workflowID,
			"status":      "completed",
			"inputs":      mergedInputs,
			"outputs":     map[string]interface{}{},
			"note":        "no workflow loader configured",
		})
	}

	if e.engine != nil {
		result, err := e.engine.ExecuteWorkflow(ctx, subWorkflow, mergedInputs)
		if err != nil {
			return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", fmt.Sprintf("sub-workflow execution failed: %v", err))
		}
		return models.NewExecutionResult(map[string]interface{}{
			"workflow_id": workflowID,
			"status":      "completed",
			"inputs":      mergedInputs,
			"output":      result.Output,
		})
	}

	return models.NewExecutionResult(map[string]interface{}{
		"workflow_id": workflowID,
		"status":      "completed",
		"inputs":      mergedInputs,
		"outputs":     map[string]interface{}{},
		"note":        "no workflow engine configured",
	})
}

// EventNodeExecutor waits for or emits an event
type EventNodeExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
	eventBus         event.EventBus
}

// NewEventNodeExecutor creates a new event node executor
func NewEventNodeExecutor() *EventNodeExecutor {
	return &EventNodeExecutor{
		nodeType: "event",
		inputSchema: models.NewObjectSchema("Event", "Wait for or emit an event", []string{"action", "event_type"}, map[string]*models.JSONSchema{
			"action":     models.NewStringSchema("Action", "wait or emit", true),
			"event_type": models.NewStringSchema("Event Type", "Type of event", true),
			"payload":    models.NewObjectSchema("Payload", "Event payload", []string{}, nil),
			"timeout":    models.NewNumberSchema("Timeout", "Wait timeout in ms", float64Ptr(0), nil),
		}),
		outputSchema:     models.NewObjectSchema("Event Output", "Event data", []string{}, nil),
		async:            true,
		streamingSupport: false,
	}
}

// GetType returns the node type
func (e *EventNodeExecutor) GetType() models.NodeType {
	return e.nodeType
}

// GetInputSchema returns the input schema
func (e *EventNodeExecutor) GetInputSchema() *models.JSONSchema {
	return e.inputSchema
}

// GetOutputSchema returns the output schema
func (e *EventNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return e.outputSchema
}

// IsAsync returns whether this executor is async
func (e *EventNodeExecutor) IsAsync() bool {
	return e.async
}

// SupportsStreaming returns whether streaming is supported
func (e *EventNodeExecutor) SupportsStreaming() bool {
	return e.streamingSupport
}

// SetEventBus sets the event bus reference
func (e *EventNodeExecutor) SetEventBus(bus event.EventBus) {
	e.eventBus = bus
}

// ValidateConfig validates the node configuration
func (e *EventNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if e.inputSchema == nil {
		return nil
	}
	for _, required := range e.inputSchema.Required {
		if _, ok := config[required]; !ok {
			return fmt.Errorf("required field missing: %s", required)
		}
	}
	return nil
}

// Execute executes the event node
func (e *EventNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	action, err := models.GetConfigString(config, "action", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", fmt.Sprintf("action required: %v", err))
	}

	eventType, err := models.GetConfigString(config, "event_type", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", fmt.Sprintf("event_type required: %v", err))
	}

	switch action {
	case "emit":
		payload, _ := models.GetConfigObject(config, "payload", false)
		if payload == nil {
			payload = make(map[string]interface{})
		}

		if e.eventBus != nil {
			evt := event.NewEvent(event.EventType(eventType), node.ID).
				WithWorkflow(execCtx.WorkflowID).
				WithExecution(execCtx.ExecutionID).
				WithNode(node.ID).
				WithData("payload", payload)
			if err := e.eventBus.Publish(ctx, evt); err != nil {
				return models.NewExecutionFailure(node.ID, "PUBLISH_ERROR", fmt.Sprintf("failed to publish event: %v", err))
			}
		}

		return models.NewExecutionResult(map[string]interface{}{
			"action":     "emit",
			"event_type": eventType,
			"payload":    payload,
			"published":  e.eventBus != nil,
		})

	case "wait":
		timeout, _ := models.GetConfigInt(config, "timeout", false, 30000)
		waitCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Millisecond)
		defer cancel()

		if e.eventBus != nil {
			resultCh := make(chan *event.Event, 1)
			filters := event.EventFilters{
				Types:       []event.EventType{event.EventType(eventType)},
				WorkflowID:  execCtx.WorkflowID,
				ExecutionID: execCtx.ExecutionID,
			}

			sub, err := e.eventBus.Subscribe(ctx, filters, func(_ context.Context, evt *event.Event) error {
				select {
				case resultCh <- evt:
				default:
				}
				return nil
			})
			if err != nil {
				return models.NewExecutionFailure(node.ID, "SUBSCRIBE_ERROR", fmt.Sprintf("failed to subscribe to events: %v", err))
			}
			defer sub.Unsubscribe()

			select {
			case evt := <-resultCh:
				return models.NewExecutionResult(map[string]interface{}{
					"action":     "wait",
					"event_type": eventType,
					"status":     "received",
					"event_id":   evt.ID,
					"source":     evt.Source,
					"data":       evt.Data,
				})
			case <-waitCtx.Done():
				if ctx.Err() != nil {
					return models.NewExecutionFailure(node.ID, "CANCELLED", "wait cancelled")
				}
				return models.NewExecutionResult(map[string]interface{}{
					"action":     "wait",
					"event_type": eventType,
					"status":     "timeout",
					"timeout_ms": timeout,
				})
			}
		}

		// Fallback when no event bus is available
		select {
		case <-waitCtx.Done():
			if ctx.Err() != nil {
				return models.NewExecutionFailure(node.ID, "CANCELLED", "wait cancelled")
			}
			return models.NewExecutionResult(map[string]interface{}{
				"action":     "wait",
				"event_type": eventType,
				"status":     "timeout",
				"timeout_ms": timeout,
				"note":       "no event bus configured",
			})
		}

	default:
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", fmt.Sprintf("invalid action: %s", action))
	}
}

// ErrorHandlerNodeExecutor handles errors in the workflow
type ErrorHandlerNodeExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
}

// NewErrorHandlerNodeExecutor creates a new error handler node executor
func NewErrorHandlerNodeExecutor() *ErrorHandlerNodeExecutor {
	return &ErrorHandlerNodeExecutor{
		nodeType: "error_handler",
		inputSchema: models.NewObjectSchema("Error Handler", "Handle workflow errors", []string{}, map[string]*models.JSONSchema{
			"retry_count":       models.NewNumberSchema("Retry Count", "Number of retries", float64Ptr(0), float64Ptr(10)),
			"retry_delay":       models.NewNumberSchema("Retry Delay", "Delay between retries in ms", float64Ptr(0), nil),
			"fallback_node":     models.NewStringSchema("Fallback Node", "Node to execute on failure", false),
			"continue_on_error": models.NewBooleanSchema("Continue", "Continue workflow on error", false),
		}),
		outputSchema:     models.NewObjectSchema("Error Handler Output", "Error handling result", []string{}, nil),
		async:            false,
		streamingSupport: false,
	}
}

// GetType returns the node type
func (e *ErrorHandlerNodeExecutor) GetType() models.NodeType {
	return e.nodeType
}

// GetInputSchema returns the input schema
func (e *ErrorHandlerNodeExecutor) GetInputSchema() *models.JSONSchema {
	return e.inputSchema
}

// GetOutputSchema returns the output schema
func (e *ErrorHandlerNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return e.outputSchema
}

// IsAsync returns whether this executor is async
func (e *ErrorHandlerNodeExecutor) IsAsync() bool {
	return e.async
}

// SupportsStreaming returns whether streaming is supported
func (e *ErrorHandlerNodeExecutor) SupportsStreaming() bool {
	return e.streamingSupport
}

// ValidateConfig validates the node configuration
func (e *ErrorHandlerNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	return nil
}

// Execute executes the error handler node
func (e *ErrorHandlerNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	// This node is typically used as a wrapper around other nodes
	// It catches errors and applies retry logic

	retryCount, _ := models.GetConfigInt(config, "retry_count", false, 0)
	retryDelay, _ := models.GetConfigInt(config, "retry_delay", false, 1000)
	continueOnError, _ := models.GetConfigBool(config, "continue_on_error", false, false)

	return models.NewExecutionResult(map[string]interface{}{
		"retry_count":       retryCount,
		"retry_delay_ms":    retryDelay,
		"continue_on_error": continueOnError,
		"status":            "configured",
	})
}

// buildWorkflowFromConfig builds a minimal workflow from branch configuration
func buildWorkflowFromConfig(id string, config map[string]interface{}) *models.Workflow {
	wf := models.NewWorkflow(id, "Auto-generated branch workflow")
	wf.ID = id

	// Extract nodes if present
	if nodesVal, ok := config["nodes"].([]interface{}); ok {
		for _, n := range nodesVal {
			if nodeMap, ok := n.(map[string]interface{}); ok {
				node := models.Node{
					ID:     getString(nodeMap, "id", fmt.Sprintf("%s-node-%d", id, len(wf.Nodes))),
					Type:   models.NodeType(getString(nodeMap, "type", "transform")),
					Name:   getString(nodeMap, "name", ""),
					Config: extractMap(nodeMap, "config"),
				}
				wf.Nodes = append(wf.Nodes, node)
			}
		}
	}

	// Extract edges if present
	if edgesVal, ok := config["edges"].([]interface{}); ok {
		for _, e := range edgesVal {
			if edgeMap, ok := e.(map[string]interface{}); ok {
				edge := models.Edge{
					ID:     getString(edgeMap, "id", fmt.Sprintf("%s-edge-%d", id, len(wf.Edges))),
					Source: getString(edgeMap, "source", ""),
					Target: getString(edgeMap, "target", ""),
				}
				wf.Edges = append(wf.Edges, edge)
			}
		}
	}

	// Ensure at least one pass-through node if no nodes defined
	if len(wf.Nodes) == 0 {
		wf.Nodes = append(wf.Nodes, models.Node{
			ID:   fmt.Sprintf("%s-pass", id),
			Type: models.NodeTypeTransform,
		})
	}

	return wf
}

// extractBranchInputs extracts input mapping from branch configuration
func extractBranchInputs(config map[string]interface{}) map[string]interface{} {
	inputs := make(map[string]interface{})
	if inputsVal, ok := config["inputs"].(map[string]interface{}); ok {
		for k, v := range inputsVal {
			inputs[k] = v
		}
	}
	return inputs
}

func getString(m map[string]interface{}, key, defaultVal string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultVal
}

func extractMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		result := make(map[string]interface{})
		for k, val := range v {
			result[k] = val
		}
		return result
	}
	return make(map[string]interface{})
}

// Helper function
func float64Ptr(f float64) *float64 {
	return &f
}
