// Package types provides type definitions for OpenClaw pod allocation system
package types

import (
	"time"
)

// PodStatus represents the status of a user pod
type PodStatus string

const (
	PodStatusPending     PodStatus = "pending"
	PodStatusCreating    PodStatus = "creating"
	PodStatusRunning     PodStatus = "running"
	PodStatusActive      PodStatus = "active"
	PodStatusTerminating PodStatus = "terminating"
	PodStatusTerminated  PodStatus = "terminated"
	PodStatusError       PodStatus = "error"
)

// WorkspaceType represents the type of workbench workspace
type WorkspaceType string

const (
	WorkspaceTypeDev        WorkspaceType = "dev"
	WorkspaceTypeFinance    WorkspaceType = "finance"
	WorkspaceTypeVideo      WorkspaceType = "video"
	WorkspaceTypeEcommerce  WorkspaceType = "ecommerce"
	WorkspaceTypeMarketing  WorkspaceType = "marketing"
)

// WorkspaceStatus represents the status of a workspace
type WorkspaceStatus string

const (
	WorkspaceStatusPending  WorkspaceStatus = "pending"
	WorkspaceStatusReady    WorkspaceStatus = "ready"
	WorkspaceStatusActive   WorkspaceStatus = "active"
	WorkspaceStatusIdle     WorkspaceStatus = "idle"
	WorkspaceStatusError    WorkspaceStatus = "error"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// TaskType represents the type of task
type TaskType string

const (
	TaskTypeCodeGeneration TaskType = "code_generation"
	TaskTypeCodeReview     TaskType = "code_review"
	TaskTypeDataAnalysis   TaskType = "data_analysis"
	TaskTypeAutoTrade      TaskType = "auto_trade"
	TaskTypeVideoEdit      TaskType = "video_edit"
	TaskTypeAutoPublish    TaskType = "auto_publish"
	TaskTypeAutoFollow     TaskType = "auto_follow"
	TaskTypeAutoLike       TaskType = "auto_like"
	TaskTypeAutoComment    TaskType = "auto_comment"
	TaskTypeAutoReply      TaskType = "auto_reply"
	TaskTypeDataCollect    TaskType = "data_collect"
	TaskTypeAIOperation    TaskType = "ai_operation"
)

// JSONB represents JSONB data type for PostgreSQL
type JSONB map[string]interface{}

// Pod represents a user pod allocation
type Pod struct {
	ID                 string                 `json:"id" gorm:"primaryKey;size:64"`
	UserID             string                 `json:"user_id" gorm:"index;size:64;not null"`
	SessionID          string                 `json:"session_id" gorm:"size:128"`
	NodeName           string                 `json:"node_name" gorm:"size:128"`
	PodIP              string                 `json:"pod_ip" gorm:"size:32"`
	Status             PodStatus              `json:"status" gorm:"size:32;not null"`
	SandboxPath        string                 `json:"sandbox_path" gorm:"size:256"`
	ResourceCPU        string                 `json:"resource_cpu" gorm:"size:32"`
	ResourceMemory     string                 `json:"resource_memory" gorm:"size:32"`
	ResourceStorage    string                 `json:"resource_storage" gorm:"size:32"`
	WorkspacesEnabled  JSONB                  `json:"workspaces_enabled" gorm:"type:jsonb"`
	Health             string                 `json:"health" gorm:"size:32"`
	ResourceUsageCPU   float64                `json:"resource_usage_cpu" gorm:"default:0"`
	ResourceUsageMem   float64                `json:"resource_usage_mem" gorm:"default:0"`
	StorageUsed        string                 `json:"storage_used" gorm:"size:32"`
	LastActivity       *time.Time             `json:"last_activity"`
	CreatedAt          time.Time              `json:"created_at" gorm:"not null"`
	ExpiresAt          time.Time              `json:"expires_at" gorm:"not null"`
	DeletedAt          *time.Time             `json:"deleted_at" gorm:"index"`
}

// Workspace represents a workspace within a pod
type Workspace struct {
	ID                 string          `json:"id" gorm:"primaryKey;size:64"`
	PodID              string          `json:"pod_id" gorm:"index;size:64;not null"`
	Type               WorkspaceType   `json:"type" gorm:"size:32;not null"`
	Status             WorkspaceStatus `json:"status" gorm:"size:32;not null"`
	Endpoint           string          `json:"endpoint" gorm:"size:256"`
	Image              string          `json:"image" gorm:"size:256"`
	Port               int             `json:"port"`
	TaskCount          int             `json:"task_count" gorm:"default:0"`
	MaxConcurrentTasks int             `json:"max_concurrent_tasks" gorm:"default:5"`
	Config             JSONB           `json:"config" gorm:"type:jsonb"`
	CreatedAt          time.Time       `json:"created_at" gorm:"not null"`
	UpdatedAt          time.Time       `json:"updated_at" gorm:"not null"`
}

// Task represents a task submitted to a workspace
type Task struct {
	ID          string     `json:"id" gorm:"primaryKey;size:64"`
	UserID      string     `json:"user_id" gorm:"index;size:64;not null"`
	PodID       string     `json:"pod_id" gorm:"index;size:64"`
	WorkspaceID string     `json:"workspace_id" gorm:"index;size:64"`
	Type        TaskType   `json:"type" gorm:"size:64"`
	Status      TaskStatus `json:"status" gorm:"size:32;not null"`
	Instruction string     `json:"instruction" gorm:"type:text"`
	Context     JSONB      `json:"context" gorm:"type:jsonb"`
	Priority    string     `json:"priority" gorm:"size:32;default:'normal'"`
	ScheduleAt  *time.Time `json:"schedule_at"`
	MaxRetries  int        `json:"max_retries" gorm:"default:3"`
	RetryCount  int        `json:"retry_count" gorm:"default:0"`
	Error       string     `json:"error" gorm:"type:text"`
	Result      JSONB      `json:"result" gorm:"type:jsonb"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at" gorm:"not null"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"not null"`
}

// ResourceRequirements represents resource requirements for a pod
type ResourceRequirements struct {
	CPU     string `json:"cpu"`
	Memory  string `json:"memory"`
	Storage string `json:"storage"`
}

// WorkspaceEndpoint represents workspace endpoint info
type WorkspaceEndpoint struct {
	Type   string `json:"type"`
	Endpoint string `json:"endpoint"`
	Status string `json:"status"`
}

// WorkspaceInfo represents workspace info in pod status
type WorkspaceInfo struct {
	Status string `json:"status"`
	Tasks  int    `json:"tasks"`
}

// ResourceUsage represents resource usage info
type ResourceUsage struct {
	CPUPercent     int    `json:"cpu_percent"`
	MemoryPercent  int    `json:"memory_percent"`
	StorageUsed    string `json:"storage_used"`
}

// AllocateRequest represents a pod allocation request
type AllocateRequest struct {
	UserID              string                 `json:"user_id" binding:"required"`
	SessionID           string                 `json:"session_id"`
	Workspaces          []string               `json:"workspaces"`
	ResourceRequirements *ResourceRequirements `json:"resource_requirements"`
}

// AllocateResponse represents a pod allocation response
type AllocateResponse struct {
	PodID         string                `json:"pod_id"`
	PodIP         string                `json:"pod_ip"`
	Status        PodStatus             `json:"status"`
	Workspaces    []*WorkspaceEndpoint  `json:"workspaces"`
	SandboxPath   string                `json:"sandbox_path"`
	ExpiresAt     time.Time             `json:"expires_at"`
}

// PodStatusResponse represents pod status response
type PodStatusResponse struct {
	PodID          string                    `json:"pod_id"`
	Status         PodStatus                 `json:"status"`
	Health         string                    `json:"health"`
	Workspaces     map[string]*WorkspaceInfo `json:"workspaces"`
	ResourceUsage  *ResourceUsage            `json:"resource_usage"`
	LastActivity   *time.Time                `json:"last_activity"`
}

// CreateTaskRequest represents a task creation request
type CreateTaskRequest struct {
	TaskType    string                 `json:"task_type" binding:"required"`
	Instruction string                 `json:"instruction" binding:"required"`
	Context     JSONB                  `json:"context"`
	Priority    string                 `json:"priority"`
}

// CreateTaskResponse represents a task creation response
type CreateTaskResponse struct {
	TaskID       string    `json:"task_id"`
	Status       TaskStatus `json:"status"`
	Workspace    string     `json:"workspace"`
	EstimatedTime int       `json:"estimated_time"`
}

// ReleaseRequest represents a pod release request
type ReleaseRequest struct {
	PreserveSandbox bool `json:"preserve_sandbox"`
	ReleaseDelay    int  `json:"release_delay"` // seconds
}

// WorkspaceConfig represents workspace configuration
type WorkspaceConfig struct {
	Type   string   `json:"type"`
	Image  string   `json:"image"`
	Port   int      `json:"port"`
	Tools  []string `json:"tools"`
}

// TableName returns the table name for Pod
func (Pod) TableName() string {
	return "openclaw_pods"
}

// TableName returns the table name for Workspace
func (Workspace) TableName() string {
	return "openclaw_workspaces"
}

// TableName returns the table name for Task
func (Task) TableName() string {
	return "openclaw_tasks"
}

// IsHealthy returns true if the pod is healthy
func (p *Pod) IsHealthy() bool {
	return p.Status == PodStatusRunning && p.Health == "healthy"
}

// IsExpired returns true if the pod has expired
func (p *Pod) IsExpired() bool {
	return time.Now().After(p.ExpiresAt)
}

// CanAcceptTasks returns true if the workspace can accept new tasks
func (w *Workspace) CanAcceptTasks() bool {
	return w.Status == WorkspaceStatusReady || w.Status == WorkspaceStatusActive || w.Status == WorkspaceStatusIdle
}

// HasCapacity returns true if the workspace has capacity for more tasks
func (w *Workspace) HasCapacity() bool {
	return w.TaskCount < w.MaxConcurrentTasks
}

// IsPending returns true if the task is pending
func (t *Task) IsPending() bool {
	return t.Status == TaskStatusPending
}

// IsRunning returns true if the task is running
func (t *Task) IsRunning() bool {
	return t.Status == TaskStatusRunning
}

// IsTerminal returns true if the task is in a terminal state
func (t *Task) IsTerminal() bool {
	return t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled
}

// IncrementRetry increments the retry count
func (t *Task) IncrementRetry() {
	t.RetryCount++
}

// CanRetry returns true if the task can be retried
func (t *Task) CanRetry() bool {
	return t.RetryCount < t.MaxRetries
}
