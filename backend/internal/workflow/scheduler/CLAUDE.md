# Workflow Scheduler

## Overview

The Task Scheduler provides task queuing and scheduling functionality for the workflow engine:

- **Priority Scheduling**: Tasks with higher priority execute first
- **Delayed Execution**: Schedule tasks to run after a delay
- **Cron Scheduling**: Recurring task scheduling
- **Task Persistence**: Store task state and history
- **Retry Logic**: Automatic retry with exponential backoff

## Components

### Scheduler Interface

```go
type Scheduler interface {
    Schedule(ctx context.Context, task *Task) error
    ScheduleDelayed(ctx context.Context, task *Task, delay time.Duration) error
    ScheduleCron(ctx context.Context, scheduleID string, cron string, task *Task) error
    Cancel(ctx context.Context, taskID string) error
    GetTask(ctx context.Context, taskID string) (*Task, error)
    ListTasks(ctx context.Context, filters TaskFilters) ([]*Task, error)
    Start(ctx context.Context) error
    Stop() error
}
```

### Task

```go
type Task struct {
    ID             string
    Type           TaskType
    Status         TaskStatus
    Priority       int
    Payload        map[string]interface{}
    ScheduledAt    time.Time
    ExecuteAt      *time.Time
    MaxRetries     int
    RetryCount     int
    RetryDelay     time.Duration
    Timeout        time.Duration
    WorkerID       string
    RequiredLabels map[string]string
}
```

### Task Types

```go
const (
    TaskTypeWorkflow  TaskType = "workflow"
    TaskTypeNode      TaskType = "node"
    TaskTypeScheduled TaskType = "scheduled"
    TaskTypeCron      TaskType = "cron"
    TaskTypeDelay     TaskType = "delay"
)
```

### Task Status

```go
const (
    TaskStatusPending    TaskStatus = "pending"
    TaskStatusScheduled  TaskStatus = "scheduled"
    TaskStatusRunning    TaskStatus = "running"
    TaskStatusCompleted  TaskStatus = "completed"
    TaskStatusFailed     TaskStatus = "failed"
    TaskStatusCancelled  TaskStatus = "cancelled"
    TaskStatusRetrying   TaskStatus = "retrying"
)
```

## Implementations

### NATSScheduler

Production scheduler using NATS JetStream:

```go
config := scheduler.DefaultNATSSchedulerConfig()
config.NATSURL = "nats://localhost:4222"
config.EnablePriority = true
config.MaxPriority = 10

s := scheduler.NewNATSScheduler(config, logger)
if err := s.Connect(ctx); err != nil {
    return err
}
```

**Features**:
- Persistent message queue
- Priority-based routing
- At-least-once delivery
- Horizontal scaling

### MemoryScheduler

In-memory scheduler for development/testing:

```go
s := scheduler.NewMemoryScheduler(1000, logger)
```

## Usage

### Scheduling a Task

```go
// Create task
task := scheduler.NewTask(scheduler.TaskTypeWorkflow, map[string]interface{}{
    "workflow_id": "wf-123",
    "inputs": map[string]interface{}{
        "name": "John",
    },
})
task.Priority = 8

// Schedule
if err := scheduler.Schedule(ctx, task); err != nil {
    return err
}
```

### Scheduling with Delay

```go
task := scheduler.NewTask(scheduler.TaskTypeWorkflow, payload)
if err := scheduler.ScheduleDelayed(ctx, task, 5*time.Minute); err != nil {
    return err
}
```

### Scheduling with Cron

```go
task := scheduler.NewTask(scheduler.TaskTypeWorkflow, payload)
if err := scheduler.ScheduleCron(ctx, "schedule-1", "0 */6 * * *", task); err != nil {
    return err
}
```

### Cancelling a Task

```go
if err := scheduler.Cancel(ctx, taskID); err != nil {
    return err
}
```

### Listing Tasks

```go
filters := scheduler.TaskFilters{
    Status: scheduler.TaskStatusRunning,
    Type:   scheduler.TaskTypeWorkflow,
    Limit:  100,
}

tasks, err := scheduler.ListTasks(ctx, filters)
```

### Retry Logic

```go
task := scheduler.NewTask(scheduler.TaskTypeWorkflow, payload)
task.MaxRetries = 5
task.RetryDelay = time.Second * 10

// Check if should retry
if task.ShouldRetry() {
    delay := task.CalculateNextRetryDelay()
    scheduler.ScheduleDelayed(ctx, task, delay)
}
```

## Configuration

### NATS Scheduler Configuration

```go
type NATSSchedulerConfig struct {
    NATSURL        string
    Queue          string
    EnablePriority bool
    MaxPriority    int
}
```

### Default Configuration

```go
func DefaultNATSSchedulerConfig() NATSSchedulerConfig {
    return NATSSchedulerConfig{
        NATSURL:        "nats://localhost:4222",
        Queue:          "WORKFLOW.TASKS",
        EnablePriority: true,
        MaxPriority:    10,
    }
}
```

## Testing

Run tests:

```bash
cd backend/internal/workflow/scheduler
go test -v
```

Key tests:
- `TestNewTask`: Task creation
- `TestTask_ShouldRetry`: Retry logic
- `TestTask_CalculateNextRetryDelay`: Backoff calculation
- `TestMemoryScheduler_StartStop`: Lifecycle
- `TestMemoryScheduler_Schedule`: Task scheduling
- `TestMemoryScheduler_ScheduleDelayed`: Delayed scheduling
- `TestMemoryScheduler_Cancel`: Task cancellation

## References

- [NATS JetStream](https://docs.nats.io/nats-concepts/jetstream)
- [Hatchet Task Queue](../../../references/hatchet/internal/services/scheduler/)

---

**Last Updated**: 2026-03-30
**Version**: v1.0.0
