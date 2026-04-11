// Package executor provides workflow execution engine for strategy workbench
package executor

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"gaas-platform/backend/internal/financial/agent/skills"
	"gaas-platform/backend/internal/financial/workbench/graph"
)

// NodeExecutor defines the interface for executing workflow nodes
type NodeExecutor interface {
	Type() graph.NodeType
	Execute(ctx context.Context, node *graph.Node, input map[string]interface{}) (map[string]interface{}, error)
	Validate(node *graph.Node) error
}

// Engine executes strategy workflows
type Engine struct {
	mu         sync.RWMutex
	executors  map[graph.NodeType]NodeExecutor
	skillRegistry *skills.Registry
	executions map[string]*graph.Execution
}

// NewEngine creates a new workflow execution engine
func NewEngine(skillRegistry *skills.Registry) *Engine {
	return &Engine{
		executors:     make(map[graph.NodeType]NodeExecutor),
		skillRegistry: skillRegistry,
		executions:    make(map[string]*graph.Execution),
	}
}

// RegisterExecutor registers a node executor
func (e *Engine) RegisterExecutor(executor NodeExecutor) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.executors[executor.Type()] = executor
}

// ExecuteWorkflow executes a workflow
func (e *Engine) ExecuteWorkflow(ctx context.Context, workflow *graph.Workflow, userID string, input map[string]interface{}) (*graph.Execution, error) {
	// Validate workflow
	if err := workflow.Validate(); err != nil {
		return nil, fmt.Errorf("workflow validation failed: %w", err)
	}

	// Create execution
	execution := &graph.Execution{
		ID:         generateExecutionID(),
		WorkflowID: workflow.ID,
		UserID:     userID,
		Status:     graph.ExecutionStatusRunning,
		Input:      input,
		Output:     make(map[string]interface{}),
		NodeStates: make(map[string]graph.NodeState),
		StartedAt:  time.Now(),
	}

	// Initialize node states
	for _, node := range workflow.Nodes {
		execution.NodeStates[node.ID] = graph.NodeState{
			NodeID: node.ID,
			Status: graph.NodeStatusPending,
		}
	}

	e.mu.Lock()
	e.executions[execution.ID] = execution
	e.mu.Unlock()

	// Execute asynchronously
	go e.runWorkflow(context.Background(), execution, workflow)

	return execution, nil
}

// runWorkflow executes the workflow nodes
func (e *Engine) runWorkflow(ctx context.Context, execution *graph.Execution, workflow *graph.Workflow) {
	defer func() {
		if r := recover(); r != nil {
			execution.Status = graph.ExecutionStatusFailed
			execution.Error = fmt.Sprintf("panic: %v", r)
			execution.EndedAt = &[]time.Time{time.Now()}[0]
		}
	}()

	// Find start node
	var startNode *graph.Node
	for i := range workflow.Nodes {
		if workflow.Nodes[i].Type == graph.NodeTypeStart {
			startNode = &workflow.Nodes[i]
			break
		}
	}

	if startNode == nil {
		execution.Status = graph.ExecutionStatusFailed
		execution.Error = "no start node found"
		execution.EndedAt = &[]time.Time{time.Now()}[0]
		return
	}

	// Execute from start node
	variables := make(map[string]interface{})
	for k, v := range execution.Input {
		variables[k] = v
	}

	err := e.executeNodeChain(ctx, execution, workflow, startNode, variables)
	if err != nil {
		execution.Status = graph.ExecutionStatusFailed
		execution.Error = err.Error()
	} else {
		execution.Status = graph.ExecutionStatusCompleted
		execution.Output = variables
	}

	now := time.Now()
	execution.EndedAt = &now
}

// executeNodeChain executes a chain of nodes starting from the given node
func (e *Engine) executeNodeChain(ctx context.Context, execution *graph.Execution, workflow *graph.Workflow, node *graph.Node, variables map[string]interface{}) error {
	// Check if execution was cancelled
	if execution.Status == graph.ExecutionStatusCancelled {
		return fmt.Errorf("execution cancelled")
	}

	// Execute current node
	output, err := e.executeNode(ctx, execution, node, variables)
	if err != nil {
		return fmt.Errorf("node %s execution failed: %w", node.ID, err)
	}

	// Merge output into variables
	for k, v := range output {
		variables[k] = v
	}

	// Get next nodes
	nextNodes := workflow.GetNextNodes(node.ID)

	// Handle conditional branching for condition nodes
	if node.Type == graph.NodeTypeCondition && len(node.Config.Conditions) > 0 {
		// Evaluate conditions to determine which path to take
		nextNodes = e.evaluateConditions(node, nextNodes, variables)
	}

	// Execute next nodes
	for _, nextNode := range nextNodes {
		if err := e.executeNodeChain(ctx, execution, workflow, nextNode, variables); err != nil {
			return err
		}
	}

	return nil
}

// executeNode executes a single node
func (e *Engine) executeNode(ctx context.Context, execution *graph.Execution, node *graph.Node, variables map[string]interface{}) (map[string]interface{}, error) {
	// Update node state to running
	e.updateNodeState(execution, node.ID, graph.NodeStatusRunning, nil, nil)

	// Get executor for node type
	e.mu.RLock()
	executor, ok := e.executors[node.Type]
	e.mu.RUnlock()

	if !ok {
		e.updateNodeState(execution, node.ID, graph.NodeStatusFailed, nil, fmt.Errorf("no executor for node type: %s", node.Type))
		return nil, fmt.Errorf("no executor for node type: %s", node.Type)
	}

	// Validate node configuration
	if err := executor.Validate(node); err != nil {
		e.updateNodeState(execution, node.ID, graph.NodeStatusFailed, nil, err)
		return nil, err
	}

	// Prepare input from variables
	input := make(map[string]interface{})
	for _, inputVar := range node.Config.Inputs {
		if val, ok := variables[inputVar]; ok {
			input[inputVar] = val
		}
	}

	// Execute with timeout
	timeout := node.Config.Timeout
	if timeout == 0 {
		timeout = 30 // Default 30 seconds
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	output, err := executor.Execute(ctx, node, input)
	if err != nil {
		// Check for retries
		state := execution.NodeStates[node.ID]
		if state.RetryCount < node.Config.Retries {
			state.RetryCount++
			execution.NodeStates[node.ID] = state
			log.Printf("Retrying node %s (attempt %d/%d)", node.ID, state.RetryCount, node.Config.Retries)
			return e.executeNode(ctx, execution, node, variables)
		}

		e.updateNodeState(execution, node.ID, graph.NodeStatusFailed, nil, err)
		return nil, err
	}

	// Update node state to completed
	e.updateNodeState(execution, node.ID, graph.NodeStatusCompleted, output, nil)

	return output, nil
}

// evaluateConditions evaluates condition node branches
func (e *Engine) evaluateConditions(node *graph.Node, nextNodes []*graph.Node, variables map[string]interface{}) []*graph.Node {
	// For each condition, check if it matches and return the corresponding next node
	for _, condition := range node.Config.Conditions {
		if e.evaluateCondition(condition, variables) {
			// Find the node that matches this condition
			for _, nextNode := range nextNodes {
				// Match by condition ID in edge label or node data
				if nextNode.Data["condition_id"] == condition.ID {
					return []*graph.Node{nextNode}
				}
			}
		}
	}

	// Return default path (first next node)
	if len(nextNodes) > 0 {
		return []*graph.Node{nextNodes[0]}
	}

	return nil
}

// evaluateCondition evaluates a single condition
func (e *Engine) evaluateCondition(condition graph.Condition, variables map[string]interface{}) bool {
	fieldValue, ok := variables[condition.Field]
	if !ok {
		return false
	}

	switch condition.Operator {
	case "eq":
		return fmt.Sprintf("%v", fieldValue) == fmt.Sprintf("%v", condition.Value)
	case "ne":
		return fmt.Sprintf("%v", fieldValue) != fmt.Sprintf("%v", condition.Value)
	case "gt":
		return compareValues(fieldValue, condition.Value) > 0
	case "lt":
		return compareValues(fieldValue, condition.Value) < 0
	case "gte":
		return compareValues(fieldValue, condition.Value) >= 0
	case "lte":
		return compareValues(fieldValue, condition.Value) <= 0
	case "contains":
		return containsValue(fieldValue, condition.Value)
	default:
		return false
	}
}

// updateNodeState updates the execution state of a node
func (e *Engine) updateNodeState(execution *graph.Execution, nodeID string, status graph.NodeExecutionStatus, output map[string]interface{}, err error) {
	state := execution.NodeStates[nodeID]
	state.Status = status

	if output != nil {
		state.Output = output
	}

	if err != nil {
		state.Error = err.Error()
	}

	now := time.Now()
	if status == graph.NodeStatusRunning {
		state.StartedAt = now
	} else if status == graph.NodeStatusCompleted || status == graph.NodeStatusFailed {
		state.EndedAt = now
	}

	execution.NodeStates[nodeID] = state
}

// GetExecution gets a workflow execution by ID
func (e *Engine) GetExecution(id string) (*graph.Execution, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	execution, ok := e.executions[id]
	if !ok {
		return nil, fmt.Errorf("execution not found: %s", id)
	}
	return execution, nil
}

// CancelExecution cancels a running execution
func (e *Engine) CancelExecution(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	execution, ok := e.executions[id]
	if !ok {
		return fmt.Errorf("execution not found: %s", id)
	}

	if execution.Status != graph.ExecutionStatusRunning {
		return fmt.Errorf("execution is not running")
	}

	execution.Status = graph.ExecutionStatusCancelled
	return nil
}

// Helper functions

func generateExecutionID() string {
	return fmt.Sprintf("exec_%d", time.Now().UnixNano())
}

func compareValues(a, b interface{}) int {
	// Simple comparison for numeric values
	switch av := a.(type) {
	case float64:
		bv, ok := b.(float64)
		if !ok {
			return 0
		}
		if av < bv {
			return -1
		} else if av > bv {
			return 1
		}
		return 0
	case int:
		bv, ok := b.(int)
		if !ok {
			return 0
		}
		if av < bv {
			return -1
		} else if av > bv {
			return 1
		}
		return 0
	}
	return 0
}

func containsValue(container, value interface{}) bool {
	switch c := container.(type) {
	case string:
		v, ok := value.(string)
		if !ok {
			return false
		}
		return containsSubstring(c, v)
	case []interface{}:
		for _, item := range c {
			if fmt.Sprintf("%v", item) == fmt.Sprintf("%v", value) {
				return true
			}
		}
	}
	return false
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
