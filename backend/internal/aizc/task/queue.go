package task

import (
	"context"
	"time"
)

// Status represents the lifecycle state of a task
type Status string

const (
	StatusPending    Status = "pending"
	StatusClaimed    Status = "claimed"
	StatusRunning    Status = "running"
	StatusCompleted  Status = "completed"
	StatusFailed     Status = "failed"
	StatusCancelled  Status = "cancelled"
)

// Task is a unit of work that can be claimed by a Daemon
type Task struct {
	ID             string
	UserID         string
	WorkspaceID    string
	SessionID      string
	Type           string    // chat / skill / workflow
	Payload        []byte
	Status         Status
	DaemonID       string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ClaimedAt      *time.Time
	CompletedAt    *time.Time
	Result         []byte
	ErrorMsg       string
	DurationMs     int64
	PriorSessionID string    // for session resume
}

// TaskResult contains the outcome of a completed task
type TaskResult struct {
	TaskID      string
	Status      Status
	Output      []byte
	ErrorMsg    string
	DurationMs  int64
	Messages    []byte    // serialized task messages
}

// Queue defines the interface for the cloud-side task queue
type Queue interface {
	// Enqueue adds a new task to the queue
	Enqueue(ctx context.Context, task *Task) error

	// ClaimTask pulls the next available task for a daemon
	ClaimTask(ctx context.Context, daemonID string) (*Task, error)

	// CompleteTask marks a task as successfully finished
	CompleteTask(ctx context.Context, taskID string, result *TaskResult) error

	// FailTask marks a task as failed with an error message
	FailTask(ctx context.Context, taskID string, errMsg string) error

	// CancelTask cancels a pending or claimed task
	CancelTask(ctx context.Context, taskID string) error

	// GetTask retrieves a task by ID
	GetTask(ctx context.Context, taskID string) (*Task, error)

	// ListPendingTasks returns pending tasks for a user/workspace
	ListPendingTasks(ctx context.Context, userID, workspaceID string) ([]*Task, error)
}
