// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// ExecutorRegistry manages node executors
type ExecutorRegistry struct {
	mu        sync.RWMutex
	executors map[models.NodeType]models.NodeExecutor
}

// NewExecutorRegistry creates a new executor registry
func NewExecutorRegistry() *ExecutorRegistry {
	return &ExecutorRegistry{
		executors: make(map[models.NodeType]models.NodeExecutor),
	}
}

// Register registers a node executor
func (r *ExecutorRegistry) Register(executor models.NodeExecutor) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	nodeType := executor.GetType()
	if _, exists := r.executors[nodeType]; exists {
		return fmt.Errorf("executor already registered for type: %s", nodeType)
	}
	r.executors[nodeType] = executor
	return nil
}

// Get gets a node executor by type
func (r *ExecutorRegistry) Get(nodeType models.NodeType) (models.NodeExecutor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	executor, exists := r.executors[nodeType]
	if !exists {
		return nil, fmt.Errorf("no executor found for type: %s", nodeType)
	}
	return executor, nil
}

// Unregister removes a node executor
func (r *ExecutorRegistry) Unregister(nodeType models.NodeType) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.executors, nodeType)
}

// ListTypes returns all registered node types
func (r *ExecutorRegistry) ListTypes() []models.NodeType {
	r.mu.RLock()
	defer r.mu.RUnlock()

	types := make([]models.NodeType, 0, len(r.executors))
	for t := range r.executors {
		types = append(types, t)
	}
	return types
}

// Has checks if a node type is registered
func (r *ExecutorRegistry) Has(nodeType models.NodeType) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.executors[nodeType]
	return exists
}

// RegisterDefaults registers all default node executors
func (r *ExecutorRegistry) RegisterDefaults() error {
	executors := []models.NodeExecutor{
		NewLLMNodeExecutor(),
		NewConditionNodeExecutor(),
		NewLoopNodeExecutor(),
		NewHTTPNodeExecutor(),
		NewCodeNodeExecutor(),
		NewRAGNodeExecutor(),
		NewMCPNodeExecutor(),
		NewInputNodeExecutor(),
		NewOutputNodeExecutor(),
		NewTransformNodeExecutor(),
		// Extended nodes
		NewParallelNodeExecutor(),
		NewDelayNodeExecutor(),
		NewSubflowNodeExecutor(),
		NewEventNodeExecutor(),
		NewErrorHandlerNodeExecutor(),
		// AutoResearch: Ratchet Loop 自动迭代优化节点
		// 参考 references/autoresearch/ (Karpathy AutoResearch)
		NewAutoResearchNodeExecutor(),
	}

	for _, executor := range executors {
		if err := r.Register(executor); err != nil {
			return err
		}
	}

	return nil
}

// Global registry instance
var globalRegistry = NewExecutorRegistry()

// RegisterGlobal registers an executor to the global registry
func RegisterGlobal(executor models.NodeExecutor) error {
	return globalRegistry.Register(executor)
}

// GetGlobal gets an executor from the global registry
func GetGlobal(nodeType models.NodeType) (models.NodeExecutor, error) {
	return globalRegistry.Get(nodeType)
}

// InitGlobalRegistry initializes the global registry with default executors
func InitGlobalRegistry() error {
	return globalRegistry.RegisterDefaults()
}

// ExecutionResult represents the result of a node execution
type ExecutionResult struct {
	Success  bool
	Output   map[string]interface{}
	Error    error
	Logs     []string
	Metrics  map[string]float64
	Duration int64 // milliseconds
}

// NewExecutionResult creates a successful execution result
func NewExecutionResult(output map[string]interface{}) *ExecutionResult {
	return &ExecutionResult{
		Success: true,
		Output:  output,
		Logs:    make([]string, 0),
		Metrics: make(map[string]float64),
	}
}

// NewExecutionError creates a failed execution result
func NewExecutionError(err error) *ExecutionResult {
	return &ExecutionResult{
		Success: false,
		Error:   err,
		Logs:    make([]string, 0),
		Metrics: make(map[string]float64),
	}
}

// WithLog adds a log entry
func (r *ExecutionResult) WithLog(log string) *ExecutionResult {
	r.Logs = append(r.Logs, log)
	return r
}

// WithMetric adds a metric
func (r *ExecutionResult) WithMetric(key string, value float64) *ExecutionResult {
	r.Metrics[key] = value
	return r
}

// NodeExecutorContext provides context for node execution
type NodeExecutorContext struct {
	Context    context.Context
	Execution  *models.ExecutionContext
	Node       *models.Node
	Inputs     map[string]interface{}
	CancelFunc context.CancelFunc
}

// NewNodeExecutorContext creates a new executor context
func NewNodeExecutorContext(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, inputs map[string]interface{}) *NodeExecutorContext {
	ctx, cancel := context.WithCancel(ctx)
	return &NodeExecutorContext{
		Context:    ctx,
		Execution:  execCtx,
		Node:       node,
		Inputs:     inputs,
		CancelFunc: cancel,
	}
}

// WithTimeout adds timeout to the context
func (c *NodeExecutorContext) WithTimeout(timeoutMs int64) *NodeExecutorContext {
	ctx, cancel := context.WithTimeout(c.Context, time.Duration(timeoutMs)*time.Millisecond)
	c.Context = ctx
	c.CancelFunc = cancel
	return c
}

// GetInput gets an input value by key
func (c *NodeExecutorContext) GetInput(key string) (interface{}, bool) {
	val, ok := c.Inputs[key]
	return val, ok
}

// GetInputString gets an input value as string
func (c *NodeExecutorContext) GetInputString(key string) (string, bool) {
	val, ok := c.Inputs[key]
	if !ok {
		return "", false
	}
	switch v := val.(type) {
	case string:
		return v, true
	default:
		return fmt.Sprintf("%v", v), true
	}
}

// GetInputInt gets an input value as int64
func (c *NodeExecutorContext) GetInputInt(key string) (int64, bool) {
	val, ok := c.Inputs[key]
	if !ok {
		return 0, false
	}
	switch v := val.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	default:
		return 0, false
	}
}

// GetInputBool gets an input value as bool
func (c *NodeExecutorContext) GetInputBool(key string) (bool, bool) {
	val, ok := c.Inputs[key]
	if !ok {
		return false, false
	}
	switch v := val.(type) {
	case bool:
		return v, true
	case string:
		return v == "true" || v == "1", true
	default:
		return false, false
	}
}

// GetInputMap gets an input value as map
func (c *NodeExecutorContext) GetInputMap(key string) (map[string]interface{}, bool) {
	val, ok := c.Inputs[key]
	if !ok {
		return nil, false
	}
	switch v := val.(type) {
	case map[string]interface{}:
		return v, true
	default:
		return nil, false
	}
}

// GetInputArray gets an input value as array
func (c *NodeExecutorContext) GetInputArray(key string) ([]interface{}, bool) {
	val, ok := c.Inputs[key]
	if !ok {
		return nil, false
	}
	switch v := val.(type) {
	case []interface{}:
		return v, true
	default:
		return nil, false
	}
}

// ResolveTemplate resolves variable references in a template string
func (c *NodeExecutorContext) ResolveTemplate(template string) string {
	if c.Execution == nil {
		return template
	}
	return c.Execution.ResolveTemplate(template)
}

// ResolveValue resolves a value that may contain variable references
func (c *NodeExecutorContext) ResolveValue(value string) (interface{}, error) {
	if c.Execution == nil {
		return value, nil
	}
	return c.Execution.ResolveValue(value)
}
