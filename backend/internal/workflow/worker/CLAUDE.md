# Worker Management

## Overview

The Worker Management system provides:

- **Worker Registration**: Register and manage worker nodes
- **Load Balancing**: Distribute tasks across workers
- **Health Checking**: Monitor worker health via heartbeats
- **Label Matching**: Route tasks to workers with matching labels
- **Statistics**: Track worker performance metrics

## Components

### Worker

```go
type Worker struct {
    ID            string
    Name          string
    Labels        map[string]string
    Capacity      int
    CurrentLoad   int32
    Status        WorkerStatus
    Version       string
    Address       string
    LastHeartbeat time.Time
    RegisteredAt  time.Time
    Stats         *WorkerStats
}
```

### WorkerStatus

```go
const (
    WorkerStatusActive   WorkerStatus = "active"
    WorkerStatusInactive WorkerStatus = "inactive"
    WorkerStatusDraining WorkerStatus = "draining"
    WorkerStatusOffline  WorkerStatus = "offline"
)
```

### WorkerPool Interface

```go
type WorkerPool interface {
    Register(worker *Worker) error
    Unregister(workerID string) error
    GetWorker(workerID string) (*Worker, error)
    SelectWorker(labels map[string]string) (*Worker, error)
    UpdateHeartbeat(workerID string) error
    GetAllWorkers() []*Worker
    GetActiveWorkers() []*Worker
    GetWorkerStats() map[string]*WorkerStats
    Start(ctx context.Context) error
    Stop() error
}
```

## Load Balancers

### LeastConnectionsBalancer

Selects the worker with the lowest current load:

```go
balancer := &worker.LeastConnectionsBalancer{}
```

### RoundRobinBalancer

Distributes tasks evenly across workers:

```go
balancer := &worker.RoundRobinBalancer{}
```

### WeightedBalancer

Considers worker capacity when selecting:

```go
balancer := &worker.WeightedBalancer{}
```

## Usage

### Creating a Worker Pool

```go
config := worker.DefaultDefaultWorkerPoolConfig()
config.Balancer = &worker.LeastConnectionsBalancer{}
config.HeartbeatTTL = time.Second * 30

pool := worker.NewDefaultWorkerPool(config, logger)

if err := pool.Start(ctx); err != nil {
    return err
}
```

### Registering a Worker

```go
w := &worker.Worker{
    ID:       "worker-1",
    Name:     "LLM Worker",
    Capacity: 10,
    Labels: map[string]string{
        "type": "llm",
        "gpu":  "true",
    },
    Version: "1.0.0",
    Address: "localhost:8080",
}

if err := pool.Register(w); err != nil {
    return err
}
```

### Selecting a Worker

```go
// Select any available worker
selected, err := pool.SelectWorker(nil)

// Select worker with specific labels
selected, err := pool.SelectWorker(map[string]string{
    "type": "llm",
    "gpu":  "true",
})
```

### Sending Heartbeats

```go
// Update worker heartbeat
if err := pool.UpdateHeartbeat("worker-1"); err != nil {
    return err
}

// Or use auto-heartbeat via NATS
type WorkerHeartbeat struct {
    WorkerID    string
    WorkerName  string
    Labels      map[string]string
    Capacity    int
    CurrentLoad int
}

heartbeat := worker.WorkerHeartbeat{
    WorkerID:    "worker-1",
    CurrentLoad: 3,
}
// Publish to NATS
```

### Tracking Load

```go
// Increment when task assigned
pool.IncrementLoad("worker-1")

// Decrement when task completed
pool.DecrementLoad("worker-1")
```

### Recording Statistics

```go
pool.RecordTaskCompletion("worker-1", true, time.Second*5)
pool.RecordTaskCompletion("worker-1", false, time.Second*3)
```

### Getting Worker Stats

```go
stats := pool.GetWorkerStats()
for workerID, stat := range stats {
    fmt.Printf("Worker %s: %d completed, %d failed\n",
        workerID, stat.TasksCompleted, stat.TasksFailed)
}
```

## Configuration

```go
type DefaultWorkerPoolConfig struct {
    NATSURL         string
    HeartbeatTTL    time.Duration
    CleanupInterval time.Duration
    LoadBalancerType string
}

func DefaultDefaultWorkerPoolConfig() DefaultWorkerPoolConfig {
    return DefaultWorkerPoolConfig{
        NATSURL:          "nats://localhost:4222",
        HeartbeatTTL:     time.Second * 30,
        CleanupInterval:  time.Second * 10,
        LoadBalancerType: "least_connections",
    }
}
```

## Label Matching

Workers are selected based on label requirements:

```go
// Worker labels
workerLabels := map[string]string{
    "type": "llm",
    "gpu":  "true",
    "region": "us-west",
}

// Task requirements
requiredLabels := map[string]string{
    "type": "llm",
    "gpu":  "true",
}

// Matches - all required labels present
```

## Testing

Run tests:

```bash
cd backend/internal/workflow/worker
go test -v
```

Key tests:
- `TestNewWorker`: Worker creation
- `TestMatchesLabels`: Label matching
- `TestLeastConnectionsBalancer`: Load balancing
- `TestDefaultWorkerPool_Register`: Registration
- `TestDefaultWorkerPool_SelectWorker`: Worker selection
- `TestDefaultWorkerPool_GetActiveWorkers`: Status filtering
- `TestDefaultWorkerPool_LoadTracking`: Load tracking
- `TestDefaultWorkerPool_RecordTaskCompletion`: Statistics

## References

- [Hatchet Worker Management](../../../references/hatchet/internal/services/worker/)
- [Dispatcher](../dispatcher/dispatcher.go)

---

**Last Updated**: 2026-03-30
**Version**: v1.0.0
