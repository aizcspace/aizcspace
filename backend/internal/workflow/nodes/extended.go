// Package nodes provides extended workflow node types
package nodes

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// ParallelNodeExecutor executes multiple branches in parallel
type ParallelNodeExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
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

			// TODO: Execute branch workflow
			// This would call the workflow engine to execute the branch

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

	// TODO: Call workflow engine to execute sub-workflow
	// This would:
	// 1. Load the sub-workflow definition
	// 2. Create a new execution context
	// 3. Execute the sub-workflow
	// 4. Return the results

	// Placeholder implementation
	return models.NewExecutionResult(map[string]interface{}{
		"workflow_id": workflowID,
		"status":      "completed",
		"inputs":      inputs,
		"outputs":     map[string]interface{}{},
	})
}

// EventNodeExecutor waits for or emits an event
type EventNodeExecutor struct {
	nodeType         models.NodeType
	inputSchema      *models.JSONSchema
	outputSchema     *models.JSONSchema
	async            bool
	streamingSupport bool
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
		// TODO: Emit event to event bus
		return models.NewExecutionResult(map[string]interface{}{
			"action":     "emit",
			"event_type": eventType,
			"payload":    payload,
		})

	case "wait":
		timeout, _ := models.GetConfigInt(config, "timeout", false, 30000)

		// TODO: Wait for event from event bus
		// Placeholder: just wait for timeout
		select {
		case <-time.After(time.Duration(timeout) * time.Millisecond):
			return models.NewExecutionResult(map[string]interface{}{
				"action":     "wait",
				"event_type": eventType,
				"status":     "timeout",
			})
		case <-ctx.Done():
			return models.NewExecutionFailure(node.ID, "CANCELLED", "wait cancelled")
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

// Helper function
func float64Ptr(f float64) *float64 {
	return &f
}
