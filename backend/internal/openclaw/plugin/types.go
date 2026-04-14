// Package plugin provides OpenClaw unified plugin system for GAAS Platform
// This allows user's OpenClaw to connect to GAAS cloud platform for parallel work
package plugin

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"time"
)

// PluginStatus represents plugin connection status
type PluginStatus string

const (
	StatusConnected    PluginStatus = "connected"
	StatusDisconnected PluginStatus = "disconnected"
	StatusConnecting   PluginStatus = "connecting"
	StatusError        PluginStatus = "error"
)

// PluginRole represents the role of OpenClaw instance
type PluginRole string

const (
	RoleWorker   PluginRole = "worker"   // Execute tasks
	RoleMaster   PluginRole = "master"   // Distribute tasks
	RoleHybrid   PluginRole = "hybrid"   // Both worker and master
)

// OpenClawPlugin represents a registered OpenClaw plugin instance
type OpenClawPlugin struct {
	ID              string          `json:"id" gorm:"primaryKey"`
	Name            string          `json:"name"`
	UserID          string          `json:"user_id" gorm:"index"`
	Role            PluginRole      `json:"role"`
	Status          PluginStatus    `json:"status"`
	Version         string          `json:"version"`
	Endpoint        string          `json:"endpoint"`       // OpenClaw instance endpoint
	CloudEndpoint   string          `json:"cloud_endpoint"` // Assigned cloud endpoint
	Capabilities    JSONB           `json:"capabilities" gorm:"type:jsonb"`
	Resources       JSONB           `json:"resources" gorm:"type:jsonb"`
	Config          JSONB           `json:"config" gorm:"type:jsonb"`
	Stats           JSONB           `json:"stats" gorm:"type:jsonb"`
	LastHeartbeat   time.Time       `json:"last_heartbeat"`
	ConnectedAt     *time.Time      `json:"connected_at,omitempty"`
	DisconnectedAt  *time.Time      `json:"disconnected_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return json.Unmarshal([]byte(v.(string)), j)
	}
}

// PluginCapabilities defines what this OpenClaw can do
type PluginCapabilities struct {
	Skills          []string `json:"skills"`           // Available skills
	Models          []string `json:"models"`           // Supported AI models
	MaxParallelTasks int     `json:"max_parallel_tasks"`
	SupportsMemory  bool     `json:"supports_memory"`
	SupportsRAG     bool     `json:"supports_rag"`
	SupportsTools   bool     `json:"supports_tools"`
}

// PluginResources defines available resources
type PluginResources struct {
	CPU           string `json:"cpu"`            // e.g., "8 cores"
	Memory        string `json:"memory"`         // e.g., "32GB"
	GPU           string `json:"gpu,omitempty"`  // e.g., "RTX 4090"
	Storage       string `json:"storage"`        // e.g., "1TB SSD"
	NetworkSpeed  string `json:"network_speed"`  // e.g., "1Gbps"
}

// PluginConfig defines plugin configuration
type PluginConfig struct {
	AutoAcceptTasks   bool              `json:"auto_accept_tasks"`
	TaskTimeout       int               `json:"task_timeout_seconds"`
	HeartbeatInterval int               `json:"heartbeat_interval_seconds"`
	MaxQueueSize      int               `json:"max_queue_size"`
	Priority          int               `json:"priority"`           // 1-10, higher = more priority
	Tags              []string          `json:"tags"`
	CustomSettings    map[string]interface{} `json:"custom_settings,omitempty"`
}

// PluginStats defines runtime statistics
type PluginStats struct {
	TotalTasks      int64   `json:"total_tasks"`
	CompletedTasks  int64   `json:"completed_tasks"`
	FailedTasks     int64   `json:"failed_tasks"`
	ActiveTasks     int     `json:"active_tasks"`
	QueuedTasks     int     `json:"queued_tasks"`
	AvgTaskDuration float64 `json:"avg_task_duration_ms"`
	SuccessRate     float64 `json:"success_rate"`
	UptimeSeconds   int64   `json:"uptime_seconds"`
}

// Task represents a distributed task
type Task struct {
	ID            string          `json:"id" gorm:"primaryKey"`
	PluginID      string          `json:"plugin_id" gorm:"index"`
	UserID        string          `json:"user_id" gorm:"index"`
	Type          TaskType        `json:"type"`
	Status        TaskStatus      `json:"status"`
	Priority      int             `json:"priority"`
	Payload       JSONB           `json:"payload" gorm:"type:jsonb"`
	Result        JSONB           `json:"result,omitempty" gorm:"type:jsonb"`
	ErrorMessage  string          `json:"error_message,omitempty"`
	StartedAt     *time.Time      `json:"started_at,omitempty"`
	CompletedAt   *time.Time      `json:"completed_at,omitempty"`
	TimeoutAt     *time.Time      `json:"timeout_at,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// TaskType defines task types
type TaskType string

const (
	TaskTypeSkillExecution TaskType = "skill_execution"
	TaskTypeModelInference TaskType = "model_inference"
	TaskTypeRAGQuery       TaskType = "rag_query"
	TaskTypeDataProcessing TaskType = "data_processing"
	TaskTypeCustom         TaskType = "custom"
)

// TaskStatus defines task status
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusAssigned   TaskStatus = "assigned"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCancelled  TaskStatus = "cancelled"
	TaskStatusTimeout    TaskStatus = "timeout"
)

// TaskResult represents task execution result
type TaskResult struct {
	Success   bool                   `json:"success"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Output    string                 `json:"output,omitempty"`
	Metrics   TaskMetrics            `json:"metrics"`
}

// TaskMetrics represents task execution metrics
type TaskMetrics struct {
	DurationMs    int64  `json:"duration_ms"`
	TokensUsed    int    `json:"tokens_used,omitempty"`
	MemoryPeakMB  int    `json:"memory_peak_mb,omitempty"`
	CPUTimeMs     int64  `json:"cpu_time_ms,omitempty"`
}

// TaskResultSubmission represents a task result submission from a plugin
type TaskResultSubmission struct {
	Success      bool                   `json:"success"`
	Data         map[string]interface{} `json:"data,omitempty"`
	Output       string                 `json:"output,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	Metrics      TaskMetrics            `json:"metrics"`
}

// Message represents communication between cloud and plugin
type Message struct {
	ID        string                 `json:"id"`
	Type      MessageType            `json:"type"`
	PluginID  string                 `json:"plugin_id"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp time.Time              `json:"timestamp"`
}

// MessageType defines message types
type MessageType string

const (
	MsgTypeHeartbeat     MessageType = "heartbeat"
	MsgTypeTaskAssign    MessageType = "task_assign"
	MsgTypeTaskResult    MessageType = "task_result"
	MsgTypeTaskCancel    MessageType = "task_cancel"
	MsgTypeConfigUpdate  MessageType = "config_update"
	MsgTypeStatusUpdate  MessageType = "status_update"
	MsgTypeError         MessageType = "error"
)

// PluginService defines plugin management interface
type PluginService interface {
	// Plugin lifecycle
	Register(ctx context.Context, req *RegisterRequest) (*OpenClawPlugin, error)
	Unregister(ctx context.Context, pluginID string) error
	GetPlugin(ctx context.Context, pluginID string) (*OpenClawPlugin, error)
	ListPlugins(ctx context.Context, filter *PluginFilter) ([]*OpenClawPlugin, error)

	// Connection management
	Connect(ctx context.Context, pluginID string) error
	Disconnect(ctx context.Context, pluginID string, reason string) error
	Heartbeat(ctx context.Context, pluginID string, status *PluginStatusReport) error

	// Task management
	SubmitTask(ctx context.Context, req *SubmitTaskRequest) (*Task, error)
	GetTask(ctx context.Context, taskID string) (*Task, error)
	CancelTask(ctx context.Context, taskID string) error
	ListTasks(ctx context.Context, filter *TaskFilter) ([]*Task, error)
	SubmitTaskResult(ctx context.Context, taskID string, result *TaskResultSubmission) error

	// Load balancing
	SelectBestPlugin(ctx context.Context, taskType TaskType, requirements *TaskRequirements) (*OpenClawPlugin, error)
	DistributeTask(ctx context.Context, task *Task) (*OpenClawPlugin, error)

	// Lifecycle
	Close() error

	// Memory management (unified workbench memory)
	StoreMemory(ctx context.Context, userID, source, sourceID, memType, key, value string) error
	GetMemory(ctx context.Context, userID, key string) (interface{}, error)
	ListMemory(ctx context.Context, userID string) ([]interface{}, error)
	DeleteMemory(ctx context.Context, userID, key string) error
	SyncMemoryToOpenClaw(ctx context.Context, userID string) (map[string]interface{}, error)

	// Session management
	StartSession(ctx context.Context, userID, source, sourceID string) (string, error)
	EndSession(ctx context.Context, sessionID string) error
	GetSessionContext(ctx context.Context, sessionID string) (map[string]interface{}, error)
}

// RegisterRequest represents plugin registration request
type RegisterRequest struct {
	Name          string             `json:"name" binding:"required"`
	UserID        string             `json:"user_id" binding:"required"`
	Role          PluginRole         `json:"role"`
	Version       string             `json:"version"`
	Endpoint      string             `json:"endpoint"`
	Capabilities  PluginCapabilities `json:"capabilities"`
	Resources     PluginResources    `json:"resources"`
	Config        PluginConfig       `json:"config"`
}

// PluginStatusReport represents heartbeat status report
type PluginStatusReport struct {
	Status          PluginStatus `json:"status"`
	ActiveTasks     int          `json:"active_tasks"`
	QueuedTasks     int          `json:"queued_tasks"`
	ResourceUsage   ResourceUsage `json:"resource_usage"`
	Stats           PluginStats   `json:"stats"`
}

// ResourceUsage represents current resource usage
type ResourceUsage struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	GPUPercent    float64 `json:"gpu_percent,omitempty"`
	DiskPercent   float64 `json:"disk_percent"`
}

// SubmitTaskRequest represents task submission request
type SubmitTaskRequest struct {
	UserID       string                 `json:"user_id" binding:"required"`
	Type         TaskType               `json:"type" binding:"required"`
	Priority     int                    `json:"priority"`
	Payload      map[string]interface{} `json:"payload" binding:"required"`
	Timeout      int                    `json:"timeout_seconds"`
	Requirements *TaskRequirements      `json:"requirements,omitempty"`
}

// TaskRequirements defines plugin requirements for a task
type TaskRequirements struct {
	MinMemory     string   `json:"min_memory,omitempty"`
	MinCPU        int      `json:"min_cpu_cores,omitempty"`
	RequiredGPU   bool     `json:"required_gpu,omitempty"`
	RequiredSkills []string `json:"required_skills,omitempty"`
	Tags          []string `json:"tags,omitempty"`
}

// PluginFilter defines filter for listing plugins
type PluginFilter struct {
	UserID   string       `json:"user_id,omitempty"`
	Status   PluginStatus `json:"status,omitempty"`
	Role     PluginRole   `json:"role,omitempty"`
	Tags     []string     `json:"tags,omitempty"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

// TaskFilter defines filter for listing tasks
type TaskFilter struct {
	PluginID string     `json:"plugin_id,omitempty"`
	UserID   string     `json:"user_id,omitempty"`
	Status   TaskStatus `json:"status,omitempty"`
	Type     TaskType   `json:"type,omitempty"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}
