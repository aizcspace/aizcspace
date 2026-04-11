# Workflow Engine - DAG Execution Engine

## Overview

The DAG (Directed Acyclic Graph) Execution Engine provides core workflow execution capabilities including:

- **DAG Construction**: Build execution graphs from workflow definitions
- **Topological Sorting**: Determine execution order with cycle detection
- **Parallel Execution**: Execute independent nodes concurrently
- **State Management**: Track node execution states
- **DAG Analysis**: Analyze workflow structure and critical paths

## Components

### DAG

The `DAG` struct represents a workflow execution graph:

```go
type DAG struct {
    Nodes        map[string]*DAGNode
    Edges        map[string][]string    // source -> targets
    ReverseEdges map[string][]string    // target -> sources
}
```

### DAGNode

Each node in the DAG tracks execution metadata:

```go
type DAGNode struct {
    Node         models.Node
    Status       models.ExecutionStatus
    Dependencies []string
    Dependents   []string
    StartedAt    *time.Time
    CompletedAt  *time.Time
    RetryCount   int
    Error        error
    Output       interface{}
}
```

### DAGBuilder

Builds a DAG from a workflow definition:

```go
builder := NewDAGBuilder(workflow)
dag, err := builder.Build()
```

**Features**:
- Validates node references
- Builds adjacency lists
- Detects cycles

### DAGExecutor

Executes the DAG with support for parallel execution:

```go
executor := NewDAGExecutor(dag, maxParallel, nodeExecutor)
err := executor.Execute(ctx)
```

**Execution modes**:
- Sequential (maxParallel=1)
- Parallel (maxParallel>1)

### DAGAnalyzer

Analyzes DAG structure:

```go
analyzer := NewDAGAnalyzer(dag)
analysis := analyzer.Analyze()
```

**Analysis includes**:
- Node and edge counts
- Depth (critical path length)
- Width (max parallel nodes)
- Entry and exit points

## Usage

### Building and Executing a DAG

```go
// Build DAG
builder := NewDAGBuilder(workflow)
dag, err := builder.Build()
if err != nil {
    return err
}

// Execute with custom executor
executor := &MyNodeExecutor{}
dagExecutor := NewDAGExecutor(dag, 10, executor)
err = dagExecutor.Execute(ctx)
```

### Checking Ready Nodes

```go
// Get nodes ready for execution
ready := dag.GetReadyNodes()
for _, nodeID := range ready {
    // Execute node
}
```

### Tracking Progress

```go
completed, total := dag.GetExecutionProgress()
progress := float64(completed) / float64(total) * 100
```

### Getting Critical Path

```go
path, err := dag.GetCriticalPath()
// path contains node IDs in critical path order
```

## Implementation Details

### Cycle Detection

Uses DFS to detect cycles during DAG construction:

```go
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
    // ...
}
```

### Topological Sort

Implements Kahn's algorithm:

```go
func (d *DAG) TopologicalSort() ([]string, error) {
    // Calculate in-degrees
    inDegree := make(map[string]int)
    // ...
    
    // Kahn's algorithm
    queue := []string{}
    for nodeID, degree := range inDegree {
        if degree == 0 {
            queue = append(queue, nodeID)
        }
    }
    
    result := []string{}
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
    
    return result, nil
}
```

### Parallel Execution

Uses semaphore pattern for concurrency control:

```go
semaphore := make(chan struct{}, maxParallel)
var wg sync.WaitGroup

for _, nodeID := range readyNodes {
    wg.Add(1)
    go func(id string) {
        defer wg.Done()
        
        semaphore <- struct{}{}
        defer func() { <-semaphore }()
        
        // Execute node
    }(nodeID)
}

wg.Wait()
```

## Testing

Run tests:

```bash
cd backend/internal/workflow/engine
go test -v -run TestDAG
```

Key tests:
- `TestDAGBuilder_Build`: DAG construction
- `TestDAGBuilder_BuildWithCycle`: Cycle detection
- `TestDAG_TopologicalSort`: Execution ordering
- `TestDAG_GetReadyNodes`: Ready node detection
- `TestDAG_GetCriticalPath`: Critical path calculation
- `TestDAGExecutor_ExecuteSequential`: Sequential execution
- `TestDAGExecutor_ExecuteParallel`: Parallel execution
- `TestDAGAnalyzer_Analyze`: DAG analysis

## References

- [Hatchet Dispatcher Architecture](../../../references/hatchet/internal/services/dispatcher/)
- [Workflow Models](../models/workflow.go)

---

**Last Updated**: 2026-03-30
**Version**: v1.0.0
