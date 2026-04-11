package models

import (
	"time"
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusQueued    TaskStatus = "queued"
	TaskStatusExecuting TaskStatus = "executing"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// TaskType 任务类型
type TaskType string

const (
	TaskTypeAutoGLM TaskType = "autoglm"
	TaskTypeControl TaskType = "control"
)

// Task 任务模型
type Task struct {
	ID          string        `json:"id" db:"id"`
	DeviceID    string        `json:"device_id" db:"device_id"`
	WorkbenchID WorkbenchType `json:"workbench_id" db:"workbench_id"`
	UserID      string        `json:"user_id" db:"user_id"`
	Type        TaskType      `json:"type" db:"type"`
	Instruction string        `json:"instruction" db:"instruction"`
	Priority    int           `json:"priority" db:"priority"`
	Status      TaskStatus    `json:"status" db:"status"`
	Result      *string       `json:"result,omitempty" db:"result"`
	Error       *string       `json:"error,omitempty" db:"error"`
	Screenshot  *string       `json:"screenshot,omitempty" db:"screenshot"`
	Timeout     int           `json:"timeout" db:"timeout"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	QueuedAt    *time.Time    `json:"queued_at,omitempty" db:"queued_at"`
	StartedAt   *time.Time    `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time    `json:"completed_at,omitempty" db:"completed_at"`
}

// TaskLog 任务日志
type TaskLog struct {
	ID         string    `json:"id" db:"id"`
	TaskID     string    `json:"task_id" db:"task_id"`
	Timestamp  time.Time `json:"timestamp" db:"timestamp"`
	Level      string    `json:"level" db:"level"`
	Message    string    `json:"message" db:"message"`
	Screenshot *string   `json:"screenshot,omitempty" db:"screenshot"`
}
