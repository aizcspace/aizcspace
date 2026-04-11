// Package model provides GORM models for AIZC module
package model

import (
	"time"

	"gorm.io/gorm"
)

// PodStatus represents the status of a Pod
type PodStatus string

const (
	// PodStatusPending indicates the pod is pending creation
	PodStatusPending PodStatus = "pending"
	// PodStatusCreating indicates the pod is being created
	PodStatusCreating PodStatus = "creating"
	// PodStatusRunning indicates the pod is running
	PodStatusRunning PodStatus = "running"
	// PodStatusFailed indicates the pod has failed
	PodStatusFailed PodStatus = "failed"
	// PodStatusDeleting indicates the pod is being deleted
	PodStatusDeleting PodStatus = "deleting"
	// PodStatusDeleted indicates the pod has been deleted
	PodStatusDeleted PodStatus = "deleted"
)

// Pod represents a user's AIZC Pod in the database
type Pod struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      string         `gorm:"index;size:64;not null" json:"user_id"`
	WorkspaceID string         `gorm:"size:64" json:"workspace_id"`
	PodName     string         `gorm:"uniqueIndex;size:128;not null" json:"pod_name"`
	Namespace   string         `gorm:"size:64;default:'gaas-workspaces'" json:"namespace"`
	Status      PodStatus      `gorm:"size:32;default:'pending'" json:"status"`
	Phase       string         `gorm:"size:32" json:"phase"`
	IP          string         `gorm:"size:64" json:"ip"`
	NodeName    string         `gorm:"size:128" json:"node_name"`
	CPUUsage    float64        `json:"cpu_usage"`
	MemoryUsage float64        `json:"memory_usage"`
	Restarts    int32          `json:"restarts"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName returns the table name for the Pod model
func (Pod) TableName() string {
	return "aizc_pods"
}

// IsRunning returns true if the pod is in running status
func (p *Pod) IsRunning() bool {
	return p.Status == PodStatusRunning && p.Phase == "Running"
}

// CanDelete returns true if the pod can be deleted
func (p *Pod) CanDelete() bool {
	return p.Status != PodStatusDeleting && p.Status != PodStatusDeleted
}

// PodMetrics represents the metrics of a Pod
type PodMetrics struct {
	PodName     string    `json:"pod_name"`
	CPUUsage    float64   `json:"cpu_usage"`
	MemoryUsage float64   `json:"memory_usage"`
	Timestamp   time.Time `json:"timestamp"`
}

// PodEvent represents an event related to a Pod
type PodEvent struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PodName   string    `gorm:"index;size:128;not null" json:"pod_name"`
	EventType string    `gorm:"size:64;not null" json:"event_type"`
	Message   string    `gorm:"type:text" json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for the PodEvent model
func (PodEvent) TableName() string {
	return "aizc_pod_events"
}
