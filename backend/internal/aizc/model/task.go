// Package model provides GORM models for AIZC module
package model

import (
	"time"

	"gorm.io/gorm"
)

// TaskStatus represents the status of a task in the queue
type TaskStatus string

const (
	// TaskStatusPending indicates the task is waiting to be claimed
	TaskStatusPending TaskStatus = "pending"
	// TaskStatusClaimed indicates the task has been claimed by a daemon
	TaskStatusClaimed TaskStatus = "claimed"
	// TaskStatusRunning indicates the task is being executed
	TaskStatusRunning TaskStatus = "running"
	// TaskStatusCompleted indicates the task finished successfully
	TaskStatusCompleted TaskStatus = "completed"
	// TaskStatusFailed indicates the task failed
	TaskStatusFailed TaskStatus = "failed"
	// TaskStatusCancelled indicates the task was cancelled
	TaskStatusCancelled TaskStatus = "cancelled"
)

// Task represents a unit of work in the AIZC task queue
type Task struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	TaskID         string         `gorm:"uniqueIndex;size:64;not null" json:"task_id"`
	UserID         string         `gorm:"index;size:64;not null" json:"user_id"`
	WorkspaceID    string         `gorm:"index;size:64" json:"workspace_id"`
	SessionID      string         `gorm:"index;size:64" json:"session_id"`
	PriorSessionID string         `gorm:"index;size:64" json:"prior_session_id"`
	Type           string         `gorm:"size:32;not null" json:"type"`
	Payload        []byte         `gorm:"type:text" json:"payload"`
	Status         TaskStatus     `gorm:"index;size:32;default:'pending'" json:"status"`
	DaemonID       string         `gorm:"index;size:64" json:"daemon_id"`
	Result         []byte         `gorm:"type:text" json:"result"`
	ErrorMsg       string         `gorm:"type:text" json:"error_msg"`
	DurationMs     int64          `json:"duration_ms"`
	ClaimedAt      *time.Time     `json:"claimed_at"`
	CompletedAt    *time.Time     `json:"completed_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName returns the table name for the Task model
func (Task) TableName() string {
	return "aizc_tasks"
}

// IsTerminal returns true if the task has reached a terminal state
func (t *Task) IsTerminal() bool {
	return t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled
}

// CanClaim returns true if the task can be claimed by a daemon
func (t *Task) CanClaim() bool {
	return t.Status == TaskStatusPending
}

// TaskMessage represents a streamed message from a task execution
type TaskMessage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    string    `gorm:"index;size:64;not null" json:"task_id"`
	Type      string    `gorm:"size:32;not null" json:"type"`
	Content   string    `gorm:"type:text" json:"content"`
	Metadata  string    `gorm:"type:text" json:"metadata"`
	Timestamp time.Time `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for the TaskMessage model
func (TaskMessage) TableName() string {
	return "aizc_task_messages"
}

// SessionCheckpoint represents a persisted session snapshot for resume.
type SessionCheckpoint struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SessionID string    `gorm:"index;size:64;not null" json:"session_id"`
	Payload   string    `gorm:"type:text" json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for the SessionCheckpoint model.
func (SessionCheckpoint) TableName() string {
	return "aizc_session_checkpoints"
}
