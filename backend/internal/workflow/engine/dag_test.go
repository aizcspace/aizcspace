package engine

import (
	"context"
	"errors"
	"testing"

	"gaas-platform/backend/internal/workflow/models"
)

func TestDAGBuilder_Build(t *testing.T) {
	// Create a simple workflow
	workflow := &models.Workflow{
		ID:   "wf-1",
		Name: "Test Workflow",
		Nodes: []models.Node{
			{ID: "node-1", Type: models.NodeTypeInput, Name: "Input"},
			{ID: "node-2", Type: models.NodeTypeLLM, Name: "LLM"},
			{ID: "node-3", Type: models.NodeTypeOutput, Name: "Output"},
		},
		Edges: []models.Edge{
			{ID: "edge-1", Source: "node-1", Target: "node-2"},
			{ID: "edge-2", Source: "node-2", Target: "node-3"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, err := builder.Build()

	if err != nil {
		t.Fatalf("Failed to build DAG: %v", err)
	}

	if len(dag.Nodes) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(dag.Nodes))
	}

	if len(dag.Edges) != 2 {
		t.Errorf("Expected 2 edges, got %d", len(dag.Edges))
	}
}

func TestDAGBuilder_BuildWithCycle(t *testing.T) {
	// Create a workflow with a cycle
	workflow := &models.Workflow{
		ID:   "wf-1",
		Name: "Cyclic Workflow",
		Nodes: []models.Node{
			{ID: "node-1", Type: models.NodeTypeInput},
			{ID: "node-2", Type: models.NodeTypeLLM},
			{ID: "node-3", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{ID: "edge-1", Source: "node-1", Target: "node-2"},
			{ID: "edge-2", Source: "node-2", Target: "node-3"},
			{ID: "edge-3", Source: "node-3", Target: "node-1"}, // Creates cycle
		},
	}

	builder := NewDAGBuilder(workflow)
	_, err := builder.Build()

	if err == nil {
		t.Error("Expected error for cyclic workflow, got nil")
	}
}

func TestDAG_TopologicalSort(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Name: "Test Workflow",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeLLM},
			{ID: "C", Type: models.NodeTypeLLM},
			{ID: "D", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
			{Source: "A", Target: "C"},
			{Source: "B", Target: "D"},
			{Source: "C", Target: "D"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	sorted, err := dag.TopologicalSort()
	if err != nil {
		t.Fatalf("Failed to sort: %v", err)
	}

	// Check that dependencies come before dependents
	nodeIndex := make(map[string]int)
	for i, nodeID := range sorted {
		nodeIndex[nodeID] = i
	}

	if nodeIndex["A"] >= nodeIndex["B"] || nodeIndex["A"] >= nodeIndex["C"] {
		t.Error("A should come before B and C")
	}
	if nodeIndex["B"] >= nodeIndex["D"] || nodeIndex["C"] >= nodeIndex["D"] {
		t.Error("B and C should come before D")
	}
}

func TestDAG_GetReadyNodes(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeLLM},
			{ID: "C", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
			{Source: "B", Target: "C"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	// Initially, only A should be ready
	ready := dag.GetReadyNodes()
	if len(ready) != 1 || ready[0] != "A" {
		t.Errorf("Expected [A] to be ready, got %v", ready)
	}

	// Mark A as completed
	dag.UpdateNodeStatus("A", models.ExecutionStatusCompleted)

	// Now B should be ready
	ready = dag.GetReadyNodes()
	if len(ready) != 1 || ready[0] != "B" {
		t.Errorf("Expected [B] to be ready, got %v", ready)
	}
}

func TestDAG_GetExecutionProgress(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeLLM},
			{ID: "C", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
			{Source: "B", Target: "C"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	completed, total := dag.GetExecutionProgress()
	if completed != 0 || total != 3 {
		t.Errorf("Expected 0/3, got %d/%d", completed, total)
	}

	dag.UpdateNodeStatus("A", models.ExecutionStatusCompleted)
	completed, _ = dag.GetExecutionProgress()
	if completed != 1 {
		t.Errorf("Expected 1 completed, got %d", completed)
	}
}

func TestDAG_IsComplete(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	if dag.IsComplete() {
		t.Error("DAG should not be complete initially")
	}

	dag.UpdateNodeStatus("A", models.ExecutionStatusCompleted)
	dag.UpdateNodeStatus("B", models.ExecutionStatusCompleted)

	if !dag.IsComplete() {
		t.Error("DAG should be complete after all nodes done")
	}
}

func TestDAG_GetCriticalPath(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeLLM},
			{ID: "C", Type: models.NodeTypeLLM},
			{ID: "D", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
			{Source: "A", Target: "C"},
			{Source: "B", Target: "D"},
			{Source: "C", Target: "D"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	path, err := dag.GetCriticalPath()
	if err != nil {
		t.Fatalf("Failed to get critical path: %v", err)
	}

	if len(path) != 3 {
		t.Errorf("Expected path length 3, got %d", len(path))
	}

	// Path should be A -> B/C -> D
	if path[0] != "A" || path[2] != "D" {
		t.Errorf("Expected path to start with A and end with D, got %v", path)
	}
}

// MockNodeExecutor is a mock executor for testing
type MockNodeExecutor struct {
	executeFunc func(ctx context.Context, node *DAGNode) error
}

func (m *MockNodeExecutor) Execute(ctx context.Context, node *DAGNode) error {
	if m.executeFunc != nil {
		return m.executeFunc(ctx, node)
	}
	return nil
}

func TestDAGExecutor_ExecuteSequential(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeLLM},
			{ID: "C", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
			{Source: "B", Target: "C"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	executionOrder := []string{}
	executor := &MockNodeExecutor{
		executeFunc: func(ctx context.Context, node *DAGNode) error {
			executionOrder = append(executionOrder, node.Node.ID)
			return nil
		},
	}

	dagExecutor := NewDAGExecutor(dag, 1, executor)
	err := dagExecutor.Execute(context.Background())

	if err != nil {
		t.Fatalf("Execution failed: %v", err)
	}

	if len(executionOrder) != 3 {
		t.Errorf("Expected 3 executions, got %d", len(executionOrder))
	}

	// Check order
	if executionOrder[0] != "A" || executionOrder[2] != "C" {
		t.Errorf("Expected order A -> B -> C, got %v", executionOrder)
	}
}

func TestDAGExecutor_ExecuteWithError(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeLLM},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	executor := &MockNodeExecutor{
		executeFunc: func(ctx context.Context, node *DAGNode) error {
			if node.Node.ID == "B" {
				return errors.New("execution failed")
			}
			return nil
		},
	}

	dagExecutor := NewDAGExecutor(dag, 1, executor)
	err := dagExecutor.Execute(context.Background())

	if err == nil {
		t.Error("Expected error from failed execution")
	}
}

func TestDAGAnalyzer_Analyze(t *testing.T) {
	workflow := &models.Workflow{
		ID:   "wf-1",
		Nodes: []models.Node{
			{ID: "A", Type: models.NodeTypeInput},
			{ID: "B", Type: models.NodeTypeLLM},
			{ID: "C", Type: models.NodeTypeLLM},
			{ID: "D", Type: models.NodeTypeOutput},
		},
		Edges: []models.Edge{
			{Source: "A", Target: "B"},
			{Source: "A", Target: "C"},
			{Source: "B", Target: "D"},
			{Source: "C", Target: "D"},
		},
	}

	builder := NewDAGBuilder(workflow)
	dag, _ := builder.Build()

	analyzer := NewDAGAnalyzer(dag)
	analysis := analyzer.Analyze()

	if analysis.NodeCount != 4 {
		t.Errorf("Expected 4 nodes, got %d", analysis.NodeCount)
	}

	if analysis.EdgeCount != 4 {
		t.Errorf("Expected 4 edges, got %d", analysis.EdgeCount)
	}

	if analysis.Depth != 3 {
		t.Errorf("Expected depth 3, got %d", analysis.Depth)
	}

	if analysis.Width != 2 {
		t.Errorf("Expected width 2, got %d", analysis.Width)
	}

	if len(analysis.EntryPoints) != 1 || analysis.EntryPoints[0] != "A" {
		t.Errorf("Expected entry point A, got %v", analysis.EntryPoints)
	}

	if len(analysis.ExitPoints) != 1 || analysis.ExitPoints[0] != "D" {
		t.Errorf("Expected exit point D, got %v", analysis.ExitPoints)
	}
}
