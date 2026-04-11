// Package types provides type definitions for vphone module
package types

import (
	"time"
)

// InstanceStatus represents virtual phone instance status
type InstanceStatus string

const (
	StatusPending    InstanceStatus = "pending"
	StatusCreating   InstanceStatus = "creating"
	StatusRunning    InstanceStatus = "running"
	StatusStopped    InstanceStatus = "stopped"
	StatusError      InstanceStatus = "error"
	StatusDeleting   InstanceStatus = "deleting"
	StatusDeleted    InstanceStatus = "deleted"
)

// Instance represents a virtual phone instance
type Instance struct {
	ID            string          `json:"id" gorm:"primaryKey"`
	UserID        string          `json:"user_id" gorm:"index"`
	Name          string          `json:"name"`
	Status        InstanceStatus  `json:"status"`
	DeviceType    string          `json:"device_type"`
	AndroidVersion string         `json:"android_version"`
	CPU           int             `json:"cpu"`
	Memory        int             `json:"memory"` // MB
	Storage       int             `json:"storage"` // GB
	Resolution    string          `json:"resolution"`
	Endpoint      string          `json:"endpoint"`
	ContainerID   string          `json:"container_id"`
	Config        JSONB           `json:"config" gorm:"type:jsonb"`
	Stats         JSONB           `json:"stats" gorm:"type:jsonb"`
	StartedAt     *time.Time      `json:"started_at,omitempty"`
	StoppedAt     *time.Time      `json:"stopped_at,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	ExpiresAt     *time.Time      `json:"expires_at,omitempty"`
}

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// InstanceConfig represents instance configuration
type InstanceConfig struct {
	AutoStart     bool     `json:"auto_start"`
	EnableAdb     bool     `json:"enable_adb"`
	EnableVnc     bool     `json:"enable_vnc"`
	ProxyEnabled  bool     `json:"proxy_enabled"`
	ProxyServer   string   `json:"proxy_server,omitempty"`
	Tags          []string `json:"tags,omitempty"`
}

// InstanceStats represents instance statistics
type InstanceStats struct {
	CPUUsage      float64 `json:"cpu_usage"`
	MemoryUsage   float64 `json:"memory_usage"`
	StorageUsage  float64 `json:"storage_usage"`
	NetworkRx     int64   `json:"network_rx"`
	NetworkTx     int64   `json:"network_tx"`
	UptimeSeconds int64   `json:"uptime_seconds"`
	LastActive    time.Time `json:"last_active"`
}

// Task represents a vphone task
type Task struct {
	ID            string          `json:"id" gorm:"primaryKey"`
	InstanceID    string          `json:"instance_id" gorm:"index"`
	UserID        string          `json:"user_id" gorm:"index"`
	Type          TaskType        `json:"type"`
	Status        TaskStatus      `json:"status"`
	Payload       JSONB           `json:"payload" gorm:"type:jsonb"`
	Result        JSONB           `json:"result,omitempty" gorm:"type:jsonb"`
	ErrorMessage  string          `json:"error_message,omitempty"`
	StartedAt     *time.Time      `json:"started_at,omitempty"`
	CompletedAt   *time.Time      `json:"completed_at,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// TaskType represents task type
type TaskType string

const (
	TaskTypeScreenshot  TaskType = "screenshot"
	TaskTypeClick       TaskType = "click"
	TaskTypeSwipe       TaskType = "swipe"
	TaskTypeType        TaskType = "type"
	TaskTypeInstallApp  TaskType = "install_app"
	TaskTypeLaunchApp   TaskType = "launch_app"
	TaskTypeCustom      TaskType = "custom"
)

// TaskStatus represents task status
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCancelled  TaskStatus = "cancelled"
)
