# Workflow Engine Components

## Summary

This directory contains the complete workflow engine implementation for GAAS Platform, inspired by Hatchet's architecture. The engine provides distributed task execution with DAG-based workflows.

## Components

### 1. DAG Execution Engine (`engine/dag.go`)

**Purpose**: Directed Acyclic Graph construction and execution

**Features**:
- DAG construction from workflow definitions
- Cycle detection using DFS
- Topological sorting (Kahn's algorithm)
- Parallel execution support
- Execution state tracking
- Critical path analysis

**Key Types**:
- `DAG`: Execution graph representation
- `DAGNode`: Node with execution metadata
- `DAGBuilder`: Builds DAG from workflow
- `DAGExecutor`: Executes DAG with parallelism
- `DAGAnalyzer`: Analyzes DAG structure

**Usage**:
```go
builder := engine.NewDAGBuilder(workflow)
dag, err := builder.Build()
executor := engine.NewDAGExecutor(dag, 10, nodeExecutor)
err := executor.Execute(ctx)
```

### 2. Task Scheduler (`scheduler/scheduler.go`)

**Purpose**: Task queuing and scheduling

**Features**:
- Priority-based scheduling
- Delayed task execution
- Cron-based recurring tasks
- Retry with exponential backoff
- Task persistence

**Key Types**:
- `Scheduler`: Scheduler interface
- `Task`: Task definition
- `TaskType`: Task type constants
- `TaskStatus`: Task status constants
- `NATSScheduler`: Production scheduler
- `MemoryScheduler`: Development scheduler

**Usage**:
```go
scheduler := scheduler.NewMemoryScheduler(1000, logger)
task := scheduler.NewTask(scheduler.TaskTypeWorkflow, payload)
scheduler.Schedule(ctx, task)
scheduler.ScheduleDelayed(ctx, task, 5*time.Minute)
```

### 3. Worker Management (`worker/pool.go`)

**Purpose**: Worker registration, load balancing, and health checking

**Features**:
- Worker registration/deregistration
- Multiple load balancing strategies
- Label-based worker selection
- Heartbeat monitoring
- Statistics tracking

**Key Types**:
- `Worker`: Worker node representation
- `WorkerPool`: Worker pool interface
- `LoadBalancer`: Load balancer interface
- `LeastConnectionsBalancer`: Least connections strategy
- `RoundRobinBalancer`: Round-robin strategy
- `DefaultWorkerPool`: Default implementation

**Usage**:
```go
pool := worker.NewDefaultWorkerPool(config, logger)
pool.Register(&worker.Worker{ID: "w1", Capacity: 10})
selected, err := pool.SelectWorker(labels)
pool.UpdateHeartbeat("w1")
```

### 4. Task Management (`task/task.go`)

**Purpose**: Task lifecycle and state management

**Features**:
- State machine with valid transitions
- Retry logic with configurable backoff
- Task persistence
- Task filtering and listing

**Key Types**:
- `Task`: Task with lifecycle state
- `TaskState`: State enumeration
- `TaskManager`: Manager interface
- `TaskSpec`: Task specification
- `RetryPolicy`: Retry configuration
- `StateMachine`: State transition manager
- `DefaultTaskManager`: Default implementation

**Usage**:
```go
manager := task.NewDefaultTaskManager(store, logger)
task, err := manager.Create(ctx, spec)
manager.Start(ctx, task.ID)
manager.Complete(ctx, task.ID, output)
manager.Fail(ctx, task.ID, err)
```

### 5. Event System (`event/event.go`)

**Purpose**: Event publishing, subscription, and audit logging

**Features**:
- Event publishing with NATS/Memory
- Event subscription with filters
- Audit logging
- Event aggregation for metrics

**Key Types**:
- `EventBus`: Event bus interface
- `Event`: Event representation
- `EventType`: Event type constants
- `EventFilters`: Filter options
- `NATSEventBus`: Production event bus
- `MemoryEventBus`: Development event bus
- `AuditLogger`: Audit logging

**Usage**:
```go
bus := event.NewMemoryEventBus(logger)
event := event.NewEvent(event.EventExecutionStarted, "engine").
    WithWorkflow("wf-123")
bus.Publish(ctx, event)
bus.Subscribe(ctx, filters, handler)
```

### 6. Module Integration (`module_v2.go`)

**Purpose**: Integrates all components into a unified module

**Features**:
- Component initialization
- Lifecycle management
- Configuration management
- High-level API

**Usage**:
```go
config := workflow.DefaultModuleV2Config()
module, err := workflow.NewModuleV2(db, config, logger)
module.Start(ctx)
result, err := module.ExecuteWorkflow(ctx, workflow, inputs)
module.Stop()
```

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        Workflow Module                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │    DAG      │  │   Engine    │  │   Monitor   │             │
│  │   Engine    │  │             │  │             │             │
│  └──────┬──────┘  └──────┬──────┘  └─────────────┘             │
│         │                │                                      │
│         ▼                ▼                                      │
│  ┌─────────────────────────────────┐                          │
│  │         Task Manager            │                          │
│  └─────────────────────────────────┘                          │
│         │                │                                      │
│         ▼                ▼                                      │
│  ┌─────────────┐  ┌─────────────┐                             │
│  │  Scheduler  │  │  Worker     │                             │
│  │             │  │   Pool      │                             │
│  └──────┬──────┘  └──────┬──────┘                             │
│         │                │                                      │
│         ▼                ▼                                      │
│  ┌─────────────────────────────────┐                          │
│  │          Event Bus              │                          │
│  └─────────────────────────────────┘                          │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## Testing

Run all component tests:

```bash
cd backend/internal/workflow

# DAG Engine
go test ./engine -v

# Scheduler
go test ./scheduler -v

# Worker Pool
go test ./worker -v

# Task Manager
go test ./task -v

# Event System
go test ./event -v
```

## Dependencies

- NATS (for distributed mode)
- GORM (for persistence)
- Gin (for API)
- Google UUID

## Configuration

Environment variables:

```bash
# NATS
NATS_URL=nats://localhost:4222

# Scheduler
SCHEDULER_TYPE=memory  # or "nats"
ENABLE_PRIORITY=true
MAX_PRIORITY=10

# Worker
MAX_WORKERS=10
HEARTBEAT_TTL=30s
CLEANUP_INTERVAL=10s
LOAD_BALANCER=least_connections

# Features
ENABLE_DISTRIBUTED=false
ENABLE_MONITORING=true
ENABLE_EVENTS=true
```

## Documentation

- [DAG Engine](engine/CLAUDE.md)
- [Scheduler](scheduler/CLAUDE.md)
- [Worker Pool](worker/CLAUDE.md)
- [Task Manager](task/CLAUDE.md)
- [Event System](event/CLAUDE.md)
- [Main Workflow Module](CLAUDE.md)

## References

- [Hatchet Workflow Engine](../../references/hatchet/)
- [NATS JetStream](https://docs.nats.io/nats-concepts/jetstream)

---

**Last Updated**: 2026-03-30
**Version**: v2.0.0
