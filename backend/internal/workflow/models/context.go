// Package models provides execution context and state models
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ExecutionContext holds the context for workflow execution
type ExecutionContext struct {
	mu          sync.RWMutex
	ExecutionID string
	WorkflowID  string
	Workflow    *Workflow
	Variables   map[string]interface{}
	NodeOutputs map[string]interface{}
	NodeStates  map[string]*NodeState
	ParentIDs   []string
	StartedAt   time.Time
	Status      ExecutionStatus
	Settings    WorkflowSettings
	Environment map[string]string
	TraceID     string
	SpanID      string
}

// NewExecutionContext creates a new execution context
func NewExecutionContext(executionID, workflowID string, inputs map[string]interface{}, settings WorkflowSettings) *ExecutionContext {
	vars := make(map[string]interface{})
	if inputs != nil {
		for k, v := range inputs {
			vars[k] = v
		}
	}

	env := make(map[string]string)
	for k, v := range settings.Environment {
		env[k] = v
	}

	return &ExecutionContext{
		ExecutionID: executionID,
		WorkflowID:  workflowID,
		Variables:   vars,
		NodeOutputs: make(map[string]interface{}),
		NodeStates:  make(map[string]*NodeState),
		ParentIDs:   make([]string, 0),
		StartedAt:   time.Now(),
		Status:      ExecutionStatusRunning,
		Settings:    settings,
		Environment: env,
	}
}

// SetVariable sets a variable in the context
func (c *ExecutionContext) SetVariable(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Variables == nil {
		c.Variables = make(map[string]interface{})
	}
	c.Variables[key] = value
}

// GetVariable gets a variable from the context
func (c *ExecutionContext) GetVariable(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.Variables[key]
	return val, ok
}

// GetVariableString gets a variable as string
func (c *ExecutionContext) GetVariableString(key string) (string, error) {
	val, ok := c.GetVariable(key)
	if !ok {
		return "", fmt.Errorf("variable not found: %s", key)
	}
	switch v := val.(type) {
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	default:
		return fmt.Sprintf("%v", v), nil
	}
}

// GetVariableInt gets a variable as int
func (c *ExecutionContext) GetVariableInt(key string) (int64, error) {
	val, ok := c.GetVariable(key)
	if !ok {
		return 0, fmt.Errorf("variable not found: %s", key)
	}
	switch v := val.(type) {
	case int:
		return int64(v), nil
	case int8:
		return int64(v), nil
	case int16:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case int64:
		return v, nil
	case float32:
		return int64(v), nil
	case float64:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to int", val)
	}
}

// GetVariableBool gets a variable as bool
func (c *ExecutionContext) GetVariableBool(key string) (bool, error) {
	val, ok := c.GetVariable(key)
	if !ok {
		return false, fmt.Errorf("variable not found: %s", key)
	}
	switch v := val.(type) {
	case bool:
		return v, nil
	case string:
		return v == "true" || v == "1" || v == "yes", nil
	case int:
		return v != 0, nil
	default:
		return false, fmt.Errorf("cannot convert %T to bool", val)
	}
}

// SetNodeOutput sets the output of a node
func (c *ExecutionContext) SetNodeOutput(nodeID string, output interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.NodeOutputs == nil {
		c.NodeOutputs = make(map[string]interface{})
	}
	c.NodeOutputs[nodeID] = output
}

// GetNodeOutput gets the output of a node
func (c *ExecutionContext) GetNodeOutput(nodeID string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.NodeOutputs[nodeID]
	return val, ok
}

// SetNodeState sets the execution state of a node
func (c *ExecutionContext) SetNodeState(nodeID string, state *NodeState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.NodeStates == nil {
		c.NodeStates = make(map[string]*NodeState)
	}
	c.NodeStates[nodeID] = state
}

// GetNodeState gets the execution state of a node
func (c *ExecutionContext) GetNodeState(nodeID string) (*NodeState, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state, ok := c.NodeStates[nodeID]
	return state, ok
}

// GetAllNodeOutputs returns all node outputs
func (c *ExecutionContext) GetAllNodeOutputs() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]interface{})
	for k, v := range c.NodeOutputs {
		result[k] = v
	}
	return result
}

// GetAllNodeStates returns all node states
func (c *ExecutionContext) GetAllNodeStates() []NodeState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	states := make([]NodeState, 0, len(c.NodeStates))
	for _, state := range c.NodeStates {
		states = append(states, *state)
	}
	return states
}

// ResolveValue resolves a value that may contain variable references
// Supports syntax: {{varName}} or ${varName} or simple variable name
func (c *ExecutionContext) ResolveValue(value string) (interface{}, error) {
	if len(value) == 0 {
		return value, nil
	}

	// Check if it's a template variable reference: {{var}} or ${var}
	if len(value) >= 4 {
		if (value[:2] == "{{" && value[len(value)-2:] == "}}") ||
			(len(value) >= 3 && value[:1] == "$" && value[1:2] == "{") {
			varName := ""
			if value[:2] == "{{" {
				varName = value[2 : len(value)-2]
			} else {
				varName = value[2 : len(value)-1]
			}

			// Check node outputs first
			if output, ok := c.GetNodeOutput(varName); ok {
				return output, nil
			}

			// Check variables
			if val, ok := c.GetVariable(varName); ok {
				return val, nil
			}

			// Check environment
			c.mu.RLock()
			if env, ok := c.Environment[varName]; ok {
				c.mu.RUnlock()
				return env, nil
			}
			c.mu.RUnlock()

			return nil, fmt.Errorf("variable not found: %s", varName)
		}
	}

	// Try as simple variable name (no template syntax)
	// Check node outputs first
	if output, ok := c.GetNodeOutput(value); ok {
		return output, nil
	}

	// Check variables
	if val, ok := c.GetVariable(value); ok {
		return val, nil
	}

	// Check environment
	c.mu.RLock()
	if env, ok := c.Environment[value]; ok {
		c.mu.RUnlock()
		return env, nil
	}
	c.mu.RUnlock()

	// If not found as variable, treat as literal value
	// but return error for non-existent references
	return nil, fmt.Errorf("variable not found: %s", value)
}

// ResolveTemplate resolves variable references in a template string
func (c *ExecutionContext) ResolveTemplate(template string) string {
	if c == nil {
		return template
	}

	// Replace {{var}} patterns with variable values
	re := regexp.MustCompile(`\{\{\s*([^}]+)\s*\}\}`)
	return re.ReplaceAllStringFunc(template, func(match string) string {
		parts := re.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}
		key := strings.TrimSpace(parts[1])
		val, ok := c.GetVariable(key)
		if !ok {
			// Try node outputs
			c.mu.RLock()
			val, ok = c.NodeOutputs[key]
			c.mu.RUnlock()
		}
		if !ok {
			return match
		}
		switch v := val.(type) {
		case string:
			return v
		case int, int8, int16, int32, int64:
			return fmt.Sprintf("%d", v)
		case float32, float64:
			return fmt.Sprintf("%g", v)
		case bool:
			return strconv.FormatBool(v)
		default:
			if b, err := json.Marshal(v); err == nil {
				return string(b)
			}
			return fmt.Sprintf("%v", v)
		}
	})
}

// Merge merges another context into this one
func (c *ExecutionContext) Merge(other *ExecutionContext) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for k, v := range other.Variables {
		c.Variables[k] = v
	}
	for k, v := range other.NodeOutputs {
		c.NodeOutputs[k] = v
	}
}

// Clone creates a deep copy of the context
func (c *ExecutionContext) Clone() *ExecutionContext {
	c.mu.RLock()
	defer c.mu.RUnlock()

	vars := make(map[string]interface{})
	for k, v := range c.Variables {
		vars[k] = v
	}

	outputs := make(map[string]interface{})
	for k, v := range c.NodeOutputs {
		outputs[k] = v
	}

	states := make(map[string]*NodeState)
	for k, v := range c.NodeStates {
		states[k] = v
	}

	parentIDs := make([]string, len(c.ParentIDs))
	copy(parentIDs, c.ParentIDs)

	env := make(map[string]string)
	for k, v := range c.Environment {
		env[k] = v
	}

	return &ExecutionContext{
		ExecutionID: c.ExecutionID,
		WorkflowID:  c.WorkflowID,
		Workflow:    c.Workflow,
		Variables:   vars,
		NodeOutputs: outputs,
		NodeStates:  states,
		ParentIDs:   parentIDs,
		StartedAt:   c.StartedAt,
		Status:      c.Status,
		Settings:    c.Settings,
		Environment: env,
		TraceID:     c.TraceID,
		SpanID:      c.SpanID,
	}
}

// ExecutionSnapshot represents a snapshot of execution state for persistence
type ExecutionSnapshot struct {
	ExecutionID  string                 `json:"execution_id"`
	WorkflowID   string                 `json:"workflow_id"`
	Status       ExecutionStatus        `json:"status"`
	Variables    map[string]interface{} `json:"variables"`
	NodeOutputs  map[string]interface{} `json:"node_outputs"`
	NodeStates   []NodeState            `json:"node_states"`
	CurrentNodes []string               `json:"current_nodes"`
	CreatedAt    time.Time              `json:"created_at"`
}

// ToSnapshot converts the context to a snapshot
func (c *ExecutionContext) ToSnapshot() *ExecutionSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return &ExecutionSnapshot{
		ExecutionID:  c.ExecutionID,
		WorkflowID:   c.WorkflowID,
		Status:       c.Status,
		Variables:    c.GetAllNodeOutputs(),
		NodeOutputs:  c.GetAllNodeOutputs(),
		NodeStates:   c.GetAllNodeStates(),
		CurrentNodes: c.getCurrentNodes(),
		CreatedAt:    time.Now(),
	}
}

// getCurrentNodes returns nodes currently being executed
func (c *ExecutionContext) getCurrentNodes() []string {
	nodes := make([]string, 0)
	for id, state := range c.NodeStates {
		if state.Status == ExecutionStatusRunning {
			nodes = append(nodes, id)
		}
	}
	return nodes
}

// FromSnapshot restores context from a snapshot
func (c *ExecutionContext) FromSnapshot(snapshot *ExecutionSnapshot) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.ExecutionID = snapshot.ExecutionID
	c.WorkflowID = snapshot.WorkflowID
	c.Status = snapshot.Status
	c.Variables = snapshot.Variables
	c.NodeOutputs = snapshot.NodeOutputs

	c.NodeStates = make(map[string]*NodeState)
	for _, state := range snapshot.NodeStates {
		c.NodeStates[state.NodeID] = &state
	}

	return nil
}

// StateManager manages execution state persistence
type StateManager struct {
	store StateStore
}

// StateStore interface for state persistence
type StateStore interface {
	SaveSnapshot(ctx interface{}, snapshot *ExecutionSnapshot) error
	LoadSnapshot(ctx interface{}, executionID string) (*ExecutionSnapshot, error)
	DeleteSnapshot(ctx interface{}, executionID string) error
	ListSnapshots(ctx interface{}, workflowID string) ([]*ExecutionSnapshot, error)
}

// NewStateManager creates a new state manager
func NewStateManager(store StateStore) *StateManager {
	return &StateManager{store: store}
}

// SaveSnapshot saves the execution snapshot
func (m *StateManager) SaveSnapshot(ctx interface{}, snapshot *ExecutionSnapshot) error {
	if m.store == nil {
		return errors.New("state store not configured")
	}
	return m.store.SaveSnapshot(ctx, snapshot)
}

// LoadSnapshot loads an execution snapshot
func (m *StateManager) LoadSnapshot(ctx interface{}, executionID string) (*ExecutionSnapshot, error) {
	if m.store == nil {
		return nil, errors.New("state store not configured")
	}
	return m.store.LoadSnapshot(ctx, executionID)
}

// ExecutionError represents an execution error with context
type ExecutionError struct {
	NodeID    string                 `json:"node_id"`
	Message   string                 `json:"message"`
	Code      string                 `json:"code"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// NewExecutionError creates a new execution error
func NewExecutionError(nodeID, code, message string) *ExecutionError {
	return &ExecutionError{
		NodeID:    nodeID,
		Message:   message,
		Code:      code,
		Timestamp: time.Now(),
		Details:   make(map[string]interface{}),
	}
}

// Error implements error interface
func (e *ExecutionError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.NodeID, e.Code, e.Message)
}

// WithDetails adds details to the error
func (e *ExecutionError) WithDetails(key string, value interface{}) *ExecutionError {
	e.Details[key] = value
	return e
}

// ExecutionResult represents the result of a node execution
type ExecutionResult struct {
	Success  bool                   `json:"success"`
	Output   interface{}            `json:"output,omitempty"`
	Error    *ExecutionError        `json:"error,omitempty"`
	Duration time.Duration          `json:"duration"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// NewExecutionResult creates a successful execution result
func NewExecutionResult(output interface{}) *ExecutionResult {
	return &ExecutionResult{
		Success:  true,
		Output:   output,
		Duration: 0,
		Metadata: make(map[string]interface{}),
	}
}

// NewExecutionFailure creates a failed execution result
func NewExecutionFailure(nodeID, code, message string) *ExecutionResult {
	return &ExecutionResult{
		Success:  false,
		Error:    NewExecutionError(nodeID, code, message),
		Metadata: make(map[string]interface{}),
	}
}

// WithMetadata adds metadata to the result
func (r *ExecutionResult) WithMetadata(key string, value interface{}) *ExecutionResult {
	r.Metadata[key] = value
	return r
}

// WithDuration sets the execution duration
func (r *ExecutionResult) WithDuration(duration time.Duration) *ExecutionResult {
	r.Duration = duration
	return r
}

// MarshalJSON implements custom JSON marshaling
func (s ExecutionStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(s))
}

// UnmarshalJSON implements custom JSON unmarshaling
func (s *ExecutionStatus) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	*s = ExecutionStatus(str)
	return nil
}
