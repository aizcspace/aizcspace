# Workflow Engine - Distributed Workflow Execution System

> Version: v2.0 | Last Updated: 2026-03-28

## Overview

The Workflow Engine is a distributed workflow execution system for GAAS Platform, inspired by Hatchet's architecture. It provides robust DAG-based workflow execution with support for distributed task processing, worker management, and comprehensive monitoring.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         Distributed Workflow Engine                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                         API Layer (Gin)                              │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐   │   │
│  │  │   Create    │ │   Execute   │ │   Monitor   │ │   Admin     │   │   │
│  │  │  Workflow   │ │  Workflow   │ │   Stats     │ │   APIs      │   │   │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    Distributed Engine                                 │   │
│  │  ┌─────────────────────────────────────────────────────────────┐   │   │
│  │  │              Workflow Engine (Core)                          │   │   │
│  │  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐          │   │   │
│  │  │  │  DAG    │ │  State  │ │  Retry  │ │  Event  │          │   │   │
│  │  │  │ Engine  │ │ Manager │ │ Handler │ │ Emitter │          │   │   │
│  │  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘          │   │   │
│  │  └─────────────────────────────────────────────────────────────┘   │   │
│  │                           ↓                                         │   │
│  │  ┌─────────────────────────────────────────────────────────────┐   │   │
│  │  │              Task Scheduler (NATS JetStream)                 │   │   │
│  │  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────────────┐   │   │   │
│  │  │  │ Task Queue  │ │ Delay Queue │ │  Priority Queue     │   │   │   │
│  │  │  │  (Stream)   │ │  (Stream)   │ │    (Stream)         │   │   │   │
│  │  │  └─────────────┘ └─────────────┘ └─────────────────────┘   │   │   │
│  │  └─────────────────────────────────────────────────────────────┘   │   │
│  │                           ↓                                         │   │
│  │  ┌─────────────────────────────────────────────────────────────┐   │   │
│  │  │              Task Dispatcher                                  │   │   │
│  │  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────────────┐   │   │   │
│  │  │  │   Worker    │ │   Load      │ │   Heartbeat         │   │   │   │
│  │  │  │  Registry   │ │  Balancer   │ │   Monitor           │   │   │   │
│  │  │  └─────────────┘ └─────────────┘ └─────────────────────┘   │   │   │
│  │  └─────────────────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                         Worker Pool                                   │   │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐       │   │
│  │  │ Worker  │ │ Worker  │ │ Worker  │ │ Worker  │ │ Worker  │       │   │
│  │  │   1     │ │   2     │ │   3     │ │   ...   │ │   N     │       │   │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘       │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    Execution Monitor                                  │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐   │   │
│  │  │   Metrics   │ │    Logs     │ │    Traces   │ │   Events    │   │   │
│  │  │   Store     │ │    Store    │ │    Store    │ │   Stream    │   │   │
│  │  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘   │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Core Components

### 1. DAG Workflow Definition

Workflows are defined as Directed Acyclic Graphs (DAGs) with nodes and edges:

```go
// Workflow represents a workflow definition
type Workflow struct {
    ID          string
    Name        string
    Description string
    Version     int
    Nodes       []Node
    Edges       []Edge
    Settings    WorkflowSettings
}

// Node represents a workflow node
type Node struct {
    ID       string
    Type     NodeType
    Name     string
    Position Position
    Config   map[string]interface{}
}

// Edge represents a connection between nodes
type Edge struct {
    ID           string
    Source       string
    Target       string
    Config       map[string]interface{}
}
```

**Features:**
- Topological sorting for execution order
- Cycle detection
- Conditional branching
- Parallel execution support

### 2. Task Scheduler

The scheduler manages task queuing and dispatching using NATS JetStream:

```go
// Scheduler interface
type Scheduler interface {
    Schedule(ctx context.Context, task *Task) error
    GetTask(ctx context.Context, taskID string) (*Task, error)
    CancelTask(ctx context.Context, taskID string) error
    Start(ctx context.Context) error
    Stop() error
}
```

**Features:**
- Priority-based scheduling
- Delayed task execution
- Retry with exponential backoff
- Dead letter queue for failed tasks

### 3. Worker Management

Workers register with the dispatcher and receive tasks via NATS:

```go
// Worker represents a registered worker
type Worker struct {
    ID            string
    Name          string
    Labels        map[string]string
    Capacity      int
    CurrentLoad   int
    Status        WorkerStatus
    LastHeartbeat time.Time
}
```

**Features:**
- Automatic worker discovery via heartbeats
- Load balancing (least connections)
- Label-based task routing
- Health monitoring

### 4. Execution Engine

The engine executes workflows with support for:

- **Synchronous Execution**: Execute and wait for completion
- **Asynchronous Execution**: Submit and receive results via events
- **Distributed Execution**: Offload heavy tasks to remote workers
- **Error Handling**: Retry, continue on error, or stop

### 5. Monitoring

Comprehensive monitoring with:

- **Execution Metrics**: Duration, success rate, node statistics
- **Real-time Stats**: Active executions, queue depth, worker status
- **Event Streaming**: WebSocket/SSE for live updates
- **Historical Analysis**: Aggregated metrics over time ranges

## Usage

### Basic Workflow Execution

```go
package main

import (
    "context"
    "log"

    "gaas-platform/backend/internal/workflow"
    "gaas-platform/backend/internal/workflow/models"
)

func main() {
    // Create module
    config := workflow.DefaultConfig()
    module, err := workflow.NewModule(db, config, nil)
    if err != nil {
        log.Fatal(err)
    }

    // Start module
    ctx := context.Background()
    if err := module.Start(ctx); err != nil {
        log.Fatal(err)
    }
    defer module.Stop()

    // Create workflow
    wf := models.NewWorkflow("My Workflow", "Description")
    wf.Nodes = []models.Node{
        {
            ID:   "input-1",
            Type: models.NodeTypeInput,
            Config: map[string]interface{}{
                "schema": map[string]string{"name": "string"},
            },
        },
        {
            ID:   "llm-1",
            Type: models.NodeTypeLLM,
            Config: map[string]interface{}{
                "model":    "gpt-4",
                "prompt":   "Hello {{name}}",
            },
        },
        {
            ID:   "output-1",
            Type: models.NodeTypeOutput,
        },
    }
    wf.Edges = []models.Edge{
        {Source: "input-1", Target: "llm-1"},
        {Source: "llm-1", Target: "output-1"},
    }

    // Execute workflow
    result, err := module.GetEngine().ExecuteWorkflow(ctx, wf, map[string]interface{}{
        "name": "World",
    })
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Result: %+v", result)
}
```

### Distributed Execution

```go
// Enable distributed mode
config := workflow.DefaultConfig()
config.EnableDistributed = true
config.SchedulerType = "nats"
config.NATSURL = "nats://localhost:4222"

module, err := workflow.NewModule(db, config, nil)
if err != nil {
    log.Fatal(err)
}

// Start module
ctx := context.Background()
if err := module.Start(ctx); err != nil {
    log.Fatal(err)
}

// Register workers
worker := &dispatcher.Worker{
    ID:       "worker-1",
    Name:     "LLM Worker",
    Capacity: 10,
    Labels: map[string]string{
        "type": "llm",
        "gpu":  "true",
    },
}
if err := module.RegisterWorker(worker); err != nil {
    log.Fatal(err)
}

// Execute workflow (automatically distributes LLM tasks)
result, err := module.GetEngine().ExecuteWorkflow(ctx, workflow, inputs)
```

### Monitoring

```go
// Get real-time stats
stats := module.GetRealTimeStats()
fmt.Printf("Active executions: %d\n", stats.ActiveExecutions)
fmt.Printf("Success rate: %.2f%%\n", stats.SuccessRate)

// Get execution metrics
metrics, err := module.GetExecutionMetrics("exec-123")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Duration: %v\n", metrics.Duration)
fmt.Printf("Nodes completed: %d/%d\n", metrics.NodesCompleted, metrics.NodeCount)

// Get workflow metrics
workflowMetrics, err := module.GetWorkflowMetrics("workflow-1", time.Hour*24)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Total executions: %d\n", workflowMetrics.TotalExecutions)
fmt.Printf("P95 execution time: %v\n", workflowMetrics.P95ExecutionTime)
```

## Configuration

### Environment Variables

```bash
# NATS Configuration
NATS_URL=nats://localhost:4222

# Worker Configuration
WORKER_COUNT=10
WORKER_QUEUE_SIZE=1000
WORKER_HEARTBEAT_INTERVAL=5s

# Scheduler Configuration
SCHEDULER_TYPE=nats  # or "memory"
TASK_MAX_RETRIES=3
TASK_TIMEOUT=5m

# Monitoring Configuration
ENABLE_MONITORING=true
METRICS_RETENTION=24h
```

### Module Configuration

```go
config := workflow.Config{
    EngineConfig: engine.EngineConfig{
        MaxConcurrentExecutions: 100,
        DefaultTimeout:          time.Hour,
        EnablePersistence:       true,
        EnableMetrics:           true,
    },
    SchedulerType:     "nats",
    NATSURL:           "nats://localhost:4222",
    EnableAI:          true,
    MaxWorkers:        10,
    MaxQueueSize:      1000,
    EnableDistributed: true,
    EnableMonitoring:  true,
}
```

## API Endpoints

### Workflow Management

```
POST   /api/v1/workflows              Create workflow
GET    /api/v1/workflows              List workflows
GET    /api/v1/workflows/:id          Get workflow
PUT    /api/v1/workflows/:id          Update workflow
DELETE /api/v1/workflows/:id          Delete workflow
POST   /api/v1/workflows/:id/execute  Execute workflow
GET    /api/v1/workflows/:id/runs     Get execution history
```

### Execution Management

```
GET    /api/v1/runs/:id               Get execution details
POST   /api/v1/runs/:id/cancel        Cancel execution
GET    /api/v1/runs/:id/logs          Get execution logs
GET    /api/v1/runs/:id/stream        Stream execution events (SSE)
```

### Monitoring

```
GET    /api/v1/monitor/stats          Get real-time statistics
GET    /api/v1/monitor/metrics/:id    Get execution metrics
GET    /api/v1/monitor/workers        Get worker statistics
GET    /api/v1/admin/stats            Get system statistics
```

### Admin

```
GET    /api/v1/admin/workflows        List all workflows (admin)
GET    /api/v1/admin/runs             List all runs (admin)
GET    /api/v1/admin/stats            Get system stats (admin)
```

## Testing

### Unit Tests

```bash
cd backend/internal/workflow

go test ./... -v

# Run specific package tests
go test ./engine/... -v
go test ./dispatcher/... -v
go test ./monitor/... -v
```

### Integration Tests

```bash
# Start NATS server
docker run -d --name nats -p 4222:4222 nats:latest

# Run integration tests
go test ./... -tags=integration -v
```

### Load Testing

```bash
# Using k6 or similar tool
k6 run load-test.js
```

## Performance

### Benchmarks

| Metric | Value |
|--------|-------|
| Workflow Execution Latency (p99) | < 100ms |
| Task Dispatch Latency (p99) | < 10ms |
| Concurrent Executions | 1000+ |
| Tasks/Second | 10,000+ |
| Worker Registration | < 50ms |

### Optimization Tips

1. **Use distributed mode** for CPU-intensive tasks (LLM, code execution)
2. **Configure appropriate worker capacity** based on available resources
3. **Use labels** to route tasks to specialized workers
4. **Enable monitoring** to identify bottlenecks
5. **Tune NATS JetStream** for your workload

## Architecture Decisions

### Why NATS JetStream?

- **Persistence**: Messages survive restarts
- **At-least-once delivery**: Reliable task processing
- **Horizontal scaling**: Multiple consumers
- **Observability**: Built-in monitoring

### Why Least-Connections Load Balancing?

- Simple and effective
- Adapts to varying task durations
- No complex state management
- Works well with heterogeneous workers

### Why In-Memory Monitor?

- Low latency for real-time queries
- Sufficient for single-instance deployments
- Easy to extend with external storage
- Configurable retention

## Future Enhancements

1. **Persistent Monitoring**: Integration with Prometheus/Grafana
2. **Dynamic Scaling**: Auto-scale workers based on queue depth
3. **Workflow Versioning**: Support for workflow updates
4. **Sub-workflows**: Nested workflow execution
5. **Event Sourcing**: Full audit trail
6. **Multi-tenancy**: Isolated workflow namespaces

## References

- [Hatchet](https://github.com/hatchet-dev/hatchet) - Workflow engine inspiration
- [NATS](https://nats.io/) - Message queue
- [Temporal](https://temporal.io/) - Workflow patterns
- [Cadence](https://cadenceworkflow.io/) - Workflow engine patterns

## Contributing

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for guidelines.

## License

MIT License - See [LICENSE](../../LICENSE) for details.
