// Package memory provides memory-related workflow nodes
package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// QueryNodeExecutor adapts QueryNode to models.NodeExecutor
type QueryNodeExecutor struct{}

// NewQueryNodeExecutor creates a new query node executor
func NewQueryNodeExecutor() *QueryNodeExecutor {
	return &QueryNodeExecutor{}
}

// GetType returns the node type
func (e *QueryNodeExecutor) GetType() models.NodeType {
	return "memory.query"
}

// Execute executes the query node
func (e *QueryNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	// Convert config to JSON
	configJSON, err := json.Marshal(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Create node instance
	queryNode, err := NewQueryNode(configJSON)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "NODE_CREATE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Build input from execution context
	input := make(map[string]interface{})
	if execCtx != nil {
		input = execCtx.Variables
	}

	// Create execution context wrapper
	executionContext := &ExecutionContextWrapper{execCtx: execCtx}

	// Execute
	output, err := queryNode.Execute(ctx, input, executionContext)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	return models.NewExecutionResult(output).WithDuration(time.Since(startTime))
}

// ValidateConfig validates the node configuration
func (e *QueryNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	required := []string{"source"}
	for _, field := range required {
		if _, ok := config[field]; !ok {
			return fmt.Errorf("required field missing: %s", field)
		}
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *QueryNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Query Input",
		"Input for memory query node",
		[]string{},
		map[string]*models.JSONSchema{
			"query": models.NewStringSchema("Query", "Search query text", false),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *QueryNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Query Output",
		"Output from memory query node",
		[]string{},
		map[string]*models.JSONSchema{
			"memories": models.NewArraySchema("Memories", "Query results", nil),
			"count":    models.NewNumberSchema("Count", "Number of memories", nil, nil),
		},
	)
}

// IsAsync returns whether this executor is async
func (e *QueryNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether streaming is supported
func (e *QueryNodeExecutor) SupportsStreaming() bool {
	return false
}

// StoreNodeExecutor adapts StoreNode to models.NodeExecutor
type StoreNodeExecutor struct{}

// NewStoreNodeExecutor creates a new store node executor
func NewStoreNodeExecutor() *StoreNodeExecutor {
	return &StoreNodeExecutor{}
}

// GetType returns the node type
func (e *StoreNodeExecutor) GetType() models.NodeType {
	return "memory.store"
}

// Execute executes the store node
func (e *StoreNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	// Convert config to JSON
	configJSON, err := json.Marshal(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Create node instance
	storeNode, err := NewStoreNode(configJSON)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "NODE_CREATE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Build input from execution context
	input := make(map[string]interface{})
	if execCtx != nil {
		input = execCtx.Variables
	}

	// Create execution context wrapper
	executionContext := &ExecutionContextWrapper{execCtx: execCtx}

	// Execute
	output, err := storeNode.Execute(ctx, input, executionContext)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	return models.NewExecutionResult(output).WithDuration(time.Since(startTime))
}

// ValidateConfig validates the node configuration
func (e *StoreNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	required := []string{"source", "type", "key", "value"}
	for _, field := range required {
		if _, ok := config[field]; !ok {
			return fmt.Errorf("required field missing: %s", field)
		}
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *StoreNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Store Input",
		"Input for memory store node",
		[]string{},
		map[string]*models.JSONSchema{
			"key":   models.NewStringSchema("Key", "Memory key", false),
			"value": models.NewStringSchema("Value", "Memory value", false),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *StoreNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Store Output",
		"Output from memory store node",
		[]string{},
		map[string]*models.JSONSchema{
			"memory_id": models.NewStringSchema("Memory ID", "ID of stored memory", false),
			"stored":    models.NewBooleanSchema("Stored", "Whether storage was successful", true),
		},
	)
}

// IsAsync returns whether this executor is async
func (e *StoreNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether streaming is supported
func (e *StoreNodeExecutor) SupportsStreaming() bool {
	return false
}

// InjectionNodeExecutor adapts InjectionNode to models.NodeExecutor
type InjectionNodeExecutor struct{}

// NewInjectionNodeExecutor creates a new injection node executor
func NewInjectionNodeExecutor() *InjectionNodeExecutor {
	return &InjectionNodeExecutor{}
}

// GetType returns the node type
func (e *InjectionNodeExecutor) GetType() models.NodeType {
	return "memory.injection"
}

// Execute executes the injection node
func (e *InjectionNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	// Convert config to JSON
	configJSON, err := json.Marshal(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Create node instance
	injectionNode, err := NewInjectionNode(configJSON)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "NODE_CREATE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Build input from execution context
	input := make(map[string]interface{})
	if execCtx != nil {
		input = execCtx.Variables
	}

	// Create execution context wrapper
	executionContext := &ExecutionContextWrapper{execCtx: execCtx}

	// Execute
	output, err := injectionNode.Execute(ctx, input, executionContext)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	return models.NewExecutionResult(output).WithDuration(time.Since(startTime))
}

// ValidateConfig validates the node configuration
func (e *InjectionNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	required := []string{"source"}
	for _, field := range required {
		if _, ok := config[field]; !ok {
			return fmt.Errorf("required field missing: %s", field)
		}
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *InjectionNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Injection Input",
		"Input for memory injection node",
		[]string{},
		nil,
	)
}

// GetOutputSchema returns the output schema
func (e *InjectionNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Injection Output",
		"Output from memory injection node",
		[]string{},
		map[string]*models.JSONSchema{
			"memory_context": models.NewObjectSchema("Memory Context", "Injected memory context", nil, nil),
			"memory_count":   models.NewNumberSchema("Memory Count", "Number of memories injected", nil, nil),
		},
	)
}

// IsAsync returns whether this executor is async
func (e *InjectionNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether streaming is supported
func (e *InjectionNodeExecutor) SupportsStreaming() bool {
	return false
}

// ExtractionNodeExecutor adapts ExtractionNode to models.NodeExecutor
type ExtractionNodeExecutor struct{}

// NewExtractionNodeExecutor creates a new extraction node executor
func NewExtractionNodeExecutor() *ExtractionNodeExecutor {
	return &ExtractionNodeExecutor{}
}

// GetType returns the node type
func (e *ExtractionNodeExecutor) GetType() models.NodeType {
	return "memory.extraction"
}

// Execute executes the extraction node
func (e *ExtractionNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	// Convert config to JSON
	configJSON, err := json.Marshal(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Create node instance
	extractionNode, err := NewExtractionNode(configJSON)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "NODE_CREATE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	// Build input from execution context
	input := make(map[string]interface{})
	if execCtx != nil {
		input = execCtx.Variables
	}

	// Create execution context wrapper
	executionContext := &ExecutionContextWrapper{execCtx: execCtx}

	// Execute
	output, err := extractionNode.Execute(ctx, input, executionContext)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	return models.NewExecutionResult(output).WithDuration(time.Since(startTime))
}

// ValidateConfig validates the node configuration
func (e *ExtractionNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	required := []string{"source", "type", "key", "value_path"}
	for _, field := range required {
		if _, ok := config[field]; !ok {
			return fmt.Errorf("required field missing: %s", field)
		}
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *ExtractionNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Extraction Input",
		"Input for memory extraction node",
		[]string{},
		nil,
	)
}

// GetOutputSchema returns the output schema
func (e *ExtractionNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Memory Extraction Output",
		"Output from memory extraction node",
		[]string{},
		map[string]*models.JSONSchema{
			"memory_id": models.NewStringSchema("Memory ID", "ID of extracted memory", false),
			"extracted": models.NewBooleanSchema("Extracted", "Whether extraction was successful", true),
		},
	)
}

// IsAsync returns whether this executor is async
func (e *ExtractionNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether streaming is supported
func (e *ExtractionNodeExecutor) SupportsStreaming() bool {
	return false
}

// LayeredQueryNodeExecutor adapts LayeredQueryNode to models.NodeExecutor
type LayeredQueryNodeExecutor struct{}

// NewLayeredQueryNodeExecutor creates a new layered query node executor
func NewLayeredQueryNodeExecutor() *LayeredQueryNodeExecutor {
	return &LayeredQueryNodeExecutor{}
}

// GetType returns the node type
func (e *LayeredQueryNodeExecutor) GetType() models.NodeType {
	return "memory.layered_query"
}

// Execute executes the layered query node
func (e *LayeredQueryNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	configJSON, err := json.Marshal(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	queryNode, err := NewLayeredQueryNode(configJSON)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "NODE_CREATE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	input := make(map[string]interface{})
	if execCtx != nil {
		input = execCtx.Variables
	}

	executionContext := &ExecutionContextWrapper{execCtx: execCtx}

	output, err := queryNode.Execute(ctx, input, executionContext)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	return models.NewExecutionResult(output).WithDuration(time.Since(startTime))
}

// ValidateConfig validates the node configuration
func (e *LayeredQueryNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	required := []string{"source"}
	for _, field := range required {
		if _, ok := config[field]; !ok {
			return fmt.Errorf("required field missing: %s", field)
		}
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *LayeredQueryNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Layered Memory Query Input",
		"Input for layered memory query node",
		[]string{},
		map[string]*models.JSONSchema{
			"query": models.NewStringSchema("Query", "Search query text", false),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *LayeredQueryNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Layered Memory Query Output",
		"Output from layered memory query node",
		[]string{},
		map[string]*models.JSONSchema{
			"memories":       models.NewArraySchema("Memories", "Query results", nil),
			"count":          models.NewNumberSchema("Count", "Number of memories", nil, nil),
			"memory_context": models.NewStringSchema("Memory Context", "Formatted context for LLM", false),
		},
	)
}

// IsAsync returns whether this executor is async
func (e *LayeredQueryNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether streaming is supported
func (e *LayeredQueryNodeExecutor) SupportsStreaming() bool {
	return false
}

// ContextInjectionNodeExecutor adapts ContextInjectionNode to models.NodeExecutor
type ContextInjectionNodeExecutor struct{}

// NewContextInjectionNodeExecutor creates a new context injection node executor
func NewContextInjectionNodeExecutor() *ContextInjectionNodeExecutor {
	return &ContextInjectionNodeExecutor{}
}

// GetType returns the node type
func (e *ContextInjectionNodeExecutor) GetType() models.NodeType {
	return "memory.context_injection"
}

// Execute executes the context injection node
func (e *ContextInjectionNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	configJSON, err := json.Marshal(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	injectionNode, err := NewContextInjectionNode(configJSON)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "NODE_CREATE_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	input := make(map[string]interface{})
	if execCtx != nil {
		input = execCtx.Variables
	}

	executionContext := &ExecutionContextWrapper{execCtx: execCtx}

	output, err := injectionNode.Execute(ctx, input, executionContext)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	return models.NewExecutionResult(output).WithDuration(time.Since(startTime))
}

// ValidateConfig validates the node configuration
func (e *ContextInjectionNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	required := []string{"source"}
	for _, field := range required {
		if _, ok := config[field]; !ok {
			return fmt.Errorf("required field missing: %s", field)
		}
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *ContextInjectionNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Context Injection Input",
		"Input for context injection node",
		[]string{},
		map[string]*models.JSONSchema{
			"query": models.NewStringSchema("Query", "Query for relevance ranking", false),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *ContextInjectionNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Context Injection Output",
		"Output from context injection node",
		[]string{},
		map[string]*models.JSONSchema{
			"memory_context":          models.NewStringSchema("Memory Context", "Formatted context for LLM", false),
			"memory_context_structured": models.NewObjectSchema("Structured Context", "Layered context data", nil, nil),
			"memory_count":            models.NewNumberSchema("Memory Count", "Total memories in context", nil, nil),
		},
	)
}

// IsAsync returns whether this executor is async
func (e *ContextInjectionNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns whether streaming is supported
func (e *ContextInjectionNodeExecutor) SupportsStreaming() bool {
	return false
}

// ExecutionContextWrapper wraps models.ExecutionContext to implement engine.ExecutionContext
type ExecutionContextWrapper struct {
	execCtx *models.ExecutionContext
}

// GetVariable gets a variable from the execution context
func (w *ExecutionContextWrapper) GetVariable(name string) (interface{}, bool) {
	if w.execCtx == nil {
		return nil, false
	}
	val, err := w.execCtx.ResolveValue("{{" + name + "}}")
	if err != nil {
		return nil, false
	}
	return val, true
}

// SetVariable sets a variable in the execution context
func (w *ExecutionContextWrapper) SetVariable(name string, value interface{}) {
	if w.execCtx != nil {
		w.execCtx.Variables[name] = value
	}
}

// GetUserID returns the user ID from the execution context
func (w *ExecutionContextWrapper) GetUserID() string {
	if w.execCtx == nil {
		return ""
	}
	if userID, ok := w.execCtx.Variables["user_id"].(string); ok {
		return userID
	}
	return ""
}
