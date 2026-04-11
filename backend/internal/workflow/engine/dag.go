// Package engine provides DAG execution functionality for workflow engine
// Inspired by Hatchet's workflow execution architecture
package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// DAG represents a Directed Acyclic Graph for workflow execution
type DAG struct {
	Nodes       map[string]*DAGNode
	Edges       map[string][]string // source -> targets
	ReverseEdges map[string][]string // target -> sources
	mu          sync.RWMutex
}

// DAGNode represents a node in the DAG with execution metadata
type DAGNode struct {
	Node           models.Node
	Status         models.ExecutionStatus
	Dependencies   []string
	Dependents     []string
	StartedAt      *time.Time
	CompletedAt    *time.Time
	RetryCount     int
	Error          error
	Output         interface{}
}

// DAGBuilder builds a DAG from a workflow definition
type DAGBuilder struct {
	workflow *models.Workflow
}

// NewDAGBuilder creates a new DAG builder
func NewDAGBuilder(workflow *models.Workflow) *DAGBuilder {
	return &DAGBuilder{workflow: workflow}
}

// Build constructs a DAG from the workflow definition
func (b *DAGBuilder) Build() (*DAG, error) {
	dag := &DAG{
		Nodes:        make(map[string]*DAGNode),
		Edges:        make(map[string][]string),
		ReverseEdges: make(map[string][]string),
	}

	// Create nodes
	for _, node := range b.workflow.Nodes {
		dag.Nodes[node.ID] = &DAGNode{
			Node:         node,
			Status:       models.ExecutionStatusPending,
			Dependencies: make([]string, 0),
			Dependents:   make([]string, 0),
		}
	}

	// Build edges
	for _, edge := range b.workflow.Edges {
		if _, ok := dag.Nodes[edge.Source]; !ok {
			return nil, fmt.Errorf("edge references non-existent source node: %s", edge.Source)
		}
		if _, ok := dag.Nodes[edge.Target]; !ok {
			return nil, fmt.Errorf("edge references non-existent target node: %s", edge.Target)
		}

		dag.Edges[edge.Source] = append(dag.Edges[edge.Source], edge.Target)
		dag.ReverseEdges[edge.Target] = append(dag.ReverseEdges[edge.Target], edge.Source)

		// Update node dependencies
		dag.Nodes[edge.Target].Dependencies = append(
			dag.Nodes[edge.Target].Dependencies,
			edge.Source,
		)
		dag.Nodes[edge.Source].Dependents = append(
			dag.Nodes[edge.Source].Dependents,
			edge.Target,
		)
	}

	// Check for cycles
	if err := dag.detectCycle(); err != nil {
		return nil, err
	}

	return dag, nil
}

// detectCycle performs cycle detection using DFS
func (d *DAG) detectCycle() error {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var dfs func(nodeID string) bool
	dfs = func(nodeID string) bool {
		visited[nodeID] = true
		recStack[nodeID] = true

		for _, neighbor := range d.Edges[nodeID] {
			if !visited[neighbor] {
				if dfs(neighbor) {
					return true
				}
			} else if recStack[neighbor] {
				return true
			}
		}

		recStack[nodeID] = false
		return false
	}

	for nodeID := range d.Nodes {
		if !visited[nodeID] {
			if dfs(nodeID) {
				return errors.New("workflow DAG contains a cycle")
			}
		}
	}

	return nil
}

// TopologicalSort returns nodes in topological order
func (d *DAG) TopologicalSort() ([]string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// Calculate in-degrees
	inDegree := make(map[string]int)
	for nodeID := range d.Nodes {
		inDegree[nodeID] = 0
	}
	for _, targets := range d.Edges {
		for _, target := range targets {
			inDegree[target]++
		}
	}

	// Kahn's algorithm
	queue := make([]string, 0)
	for nodeID, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, nodeID)
		}
	}

	result := make([]string, 0, len(d.Nodes))
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		for _, neighbor := range d.Edges[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(result) != len(d.Nodes) {
		return nil, errors.New("workflow contains a cycle")
	}

	return result, nil
}

// GetReadyNodes returns nodes that are ready to execute
// (all dependencies are completed)
func (d *DAG) GetReadyNodes() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()

	ready := make([]string, 0)
	for nodeID, node := range d.Nodes {
		if node.Status != models.ExecutionStatusPending {
			continue
		}

		// Check if all dependencies are completed
		allDepsCompleted := true
		for _, depID := range node.Dependencies {
			dep, ok := d.Nodes[depID]
			if !ok || dep.Status != models.ExecutionStatusCompleted {
				allDepsCompleted = false
				break
			}
		}

		if allDepsCompleted {
			ready = append(ready, nodeID)
		}
	}

	return ready
}

// GetParallelizableNodes returns nodes that can be executed in parallel
func (d *DAG) GetParallelizableNodes() []string {
	return d.GetReadyNodes()
}

// UpdateNodeStatus updates the status of a node
func (d *DAG) UpdateNodeStatus(nodeID string, status models.ExecutionStatus) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	node, ok := d.Nodes[nodeID]
	if !ok {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	node.Status = status
	now := time.Now()

	switch status {
	case models.ExecutionStatusRunning:
		node.StartedAt = &now
	case models.ExecutionStatusCompleted, models.ExecutionStatusFailed:
		node.CompletedAt = &now
	}

	return nil
}

// SetNodeOutput sets the output of a node
func (d *DAG) SetNodeOutput(nodeID string, output interface{}) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	node, ok := d.Nodes[nodeID]
	if !ok {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	node.Output = output
	return nil
}

// SetNodeError sets the error for a node
func (d *DAG) SetNodeError(nodeID string, err error) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	node, ok := d.Nodes[nodeID]
	if !ok {
		return fmt.Errorf("node not found: %s", nodeID)
	}

	node.Error = err
	return nil
}

// GetNode returns a DAG node by ID
func (d *DAG) GetNode(nodeID string) (*DAGNode, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	node, ok := d.Nodes[nodeID]
	if !ok {
		return nil, fmt.Errorf("node not found: %s", nodeID)
	}

	return node, nil
}

// GetExecutionProgress returns the progress of DAG execution
func (d *DAG) GetExecutionProgress() (completed, total int) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	total = len(d.Nodes)
	for _, node := range d.Nodes {
		if node.Status == models.ExecutionStatusCompleted ||
			node.Status == models.ExecutionStatusFailed {
			completed++
		}
	}

	return completed, total
}

// IsComplete checks if all nodes have been executed
func (d *DAG) IsComplete() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, node := range d.Nodes {
		if node.Status != models.ExecutionStatusCompleted &&
			node.Status != models.ExecutionStatusFailed {
			return false
		}
	}

	return true
}

// GetCriticalPath returns the critical path of the DAG
// (longest path from start to end)
func (d *DAG) GetCriticalPath() ([]string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	// Topological sort
	sorted, err := d.TopologicalSort()
	if err != nil {
		return nil, err
	}

	// Calculate longest path distances
	dist := make(map[string]int)
	prev := make(map[string]string)

	for _, nodeID := range sorted {
		if dist[nodeID] == 0 {
			dist[nodeID] = 1
		}

		for _, neighbor := range d.Edges[nodeID] {
			if dist[neighbor] < dist[nodeID]+1 {
				dist[neighbor] = dist[nodeID] + 1
				prev[neighbor] = nodeID
			}
		}
	}

	// Find the node with maximum distance
	maxDist := 0
	endNode := ""
	for nodeID, d := range dist {
		if d > maxDist {
			maxDist = d
			endNode = nodeID
		}
	}

	// Reconstruct path
	path := make([]string, 0)
	for node := endNode; node != ""; node = prev[node] {
		path = append([]string{node}, path...)
	}

	return path, nil
}

// DAGExecutor executes a DAG with parallel support
type DAGExecutor struct {
	dag         *DAG
	maxParallel int
	executor    NodeExecutor
	mu          sync.RWMutex
}

// NodeExecutor executes a single node
type NodeExecutor interface {
	Execute(ctx context.Context, node *DAGNode) error
}

// NewDAGExecutor creates a new DAG executor
func NewDAGExecutor(dag *DAG, maxParallel int, executor NodeExecutor) *DAGExecutor {
	if maxParallel <= 0 {
		maxParallel = 1
	}
	return &DAGExecutor{
		dag:         dag,
		maxParallel: maxParallel,
		executor:    executor,
	}
}

// Execute executes the DAG
func (e *DAGExecutor) Execute(ctx context.Context) error {
	// Get execution order
	order, err := e.dag.TopologicalSort()
	if err != nil {
		return err
	}

	// If maxParallel is 1, execute sequentially
	if e.maxParallel == 1 {
		return e.executeSequential(ctx, order)
	}

	// Execute with parallelism
	return e.executeParallel(ctx, order)
}

// executeSequential executes nodes in sequence
func (e *DAGExecutor) executeSequential(ctx context.Context, order []string) error {
	for _, nodeID := range order {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		node, err := e.dag.GetNode(nodeID)
		if err != nil {
			return err
		}

		if err := e.dag.UpdateNodeStatus(nodeID, models.ExecutionStatusRunning); err != nil {
			return err
		}

		if err := e.executor.Execute(ctx, node); err != nil {
			e.dag.SetNodeError(nodeID, err)
			e.dag.UpdateNodeStatus(nodeID, models.ExecutionStatusFailed)
			return err
		}

		if err := e.dag.UpdateNodeStatus(nodeID, models.ExecutionStatusCompleted); err != nil {
			return err
		}
	}

	return nil
}

// executeParallel executes nodes with maximum parallelism
func (e *DAGExecutor) executeParallel(ctx context.Context, order []string) error {
	semaphore := make(chan struct{}, e.maxParallel)
	var wg sync.WaitGroup
	errChan := make(chan error, 1)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Track completed nodes
	completed := make(map[string]bool)
	completedMu := sync.Mutex{}

	// Execute nodes as they become ready
	for !e.dag.IsComplete() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errChan:
			return err
		default:
		}

		// Get ready nodes
		ready := e.dag.GetReadyNodes()

		for _, nodeID := range ready {
			completedMu.Lock()
			if completed[nodeID] {
				completedMu.Unlock()
				continue
			}
			completed[nodeID] = true
			completedMu.Unlock()

			wg.Add(1)
			go func(id string) {
				defer wg.Done()

				select {
				case semaphore <- struct{}{}:
					defer func() { <-semaphore }()
				case <-ctx.Done():
					return
				}

				node, err := e.dag.GetNode(id)
				if err != nil {
					select {
					case errChan <- err:
						cancel()
					default:
					}
					return
				}

				if err := e.dag.UpdateNodeStatus(id, models.ExecutionStatusRunning); err != nil {
					select {
					case errChan <- err:
						cancel()
					default:
					}
					return
				}

				if err := e.executor.Execute(ctx, node); err != nil {
					e.dag.SetNodeError(id, err)
					e.dag.UpdateNodeStatus(id, models.ExecutionStatusFailed)
					select {
					case errChan <- err:
						cancel()
					default:
					}
					return
				}

				if err := e.dag.UpdateNodeStatus(id, models.ExecutionStatusCompleted); err != nil {
					select {
					case errChan <- err:
						cancel()
					default:
					}
					return
				}
			}(nodeID)
		}

		// Small delay to avoid busy waiting
		time.Sleep(10 * time.Millisecond)
	}

	wg.Wait()

	select {
	case err := <-errChan:
		return err
	default:
		return nil
	}
}

// DAGAnalyzer provides analysis capabilities for DAGs
type DAGAnalyzer struct {
	dag *DAG
}

// NewDAGAnalyzer creates a new DAG analyzer
func NewDAGAnalyzer(dag *DAG) *DAGAnalyzer {
	return &DAGAnalyzer{dag: dag}
}

// Analyze performs comprehensive DAG analysis
func (a *DAGAnalyzer) Analyze() *DAGAnalysis {
	a.dag.mu.RLock()
	defer a.dag.mu.RUnlock()

	analysis := &DAGAnalysis{
		NodeCount:    len(a.dag.Nodes),
		EdgeCount:    0,
		Depth:        0,
		Width:        0,
		IsConnected:  true,
		EntryPoints:  make([]string, 0),
		ExitPoints:   make([]string, 0),
	}

	// Count edges
	for _, targets := range a.dag.Edges {
		analysis.EdgeCount += len(targets)
	}

	// Find entry and exit points
	for nodeID, node := range a.dag.Nodes {
		if len(node.Dependencies) == 0 {
			analysis.EntryPoints = append(analysis.EntryPoints, nodeID)
		}
		if len(node.Dependents) == 0 {
			analysis.ExitPoints = append(analysis.ExitPoints, nodeID)
		}
	}

	// Calculate depth (longest path)
	criticalPath, _ := a.dag.GetCriticalPath()
	analysis.Depth = len(criticalPath)

	// Calculate width (maximum nodes at any level)
	levelCounts := a.calculateLevelWidths()
	for _, count := range levelCounts {
		if count > analysis.Width {
			analysis.Width = count
		}
	}

	return analysis
}

// calculateLevelWidths calculates the number of nodes at each level
func (a *DAGAnalyzer) calculateLevelWidths() map[int]int {
	// BFS to calculate levels
	levels := make(map[string]int)
	queue := make([]string, 0)

	// Start from entry points
	for nodeID, node := range a.dag.Nodes {
		if len(node.Dependencies) == 0 {
			levels[nodeID] = 0
			queue = append(queue, nodeID)
		}
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentLevel := levels[current]

		for _, neighbor := range a.dag.Edges[current] {
			if _, ok := levels[neighbor]; !ok {
				levels[neighbor] = currentLevel + 1
				queue = append(queue, neighbor)
			}
		}
	}

	// Count nodes at each level
	levelCounts := make(map[int]int)
	for _, level := range levels {
		levelCounts[level]++
	}

	return levelCounts
}

// DAGAnalysis contains analysis results for a DAG
type DAGAnalysis struct {
	NodeCount   int
	EdgeCount   int
	Depth       int
	Width       int
	IsConnected bool
	EntryPoints []string
	ExitPoints  []string
}
