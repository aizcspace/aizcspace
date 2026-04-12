// Package types provides type definitions for miner module
package types

import (
	"time"
)

// MinerStatus represents miner status
type MinerStatus string

const (
	StatusPending   MinerStatus = "pending"
	StatusOnline    MinerStatus = "online"
	StatusOffline   MinerStatus = "offline"
	StatusMining    MinerStatus = "mining"
	StatusSuspended MinerStatus = "suspended"
	MinerStatusOnline  MinerStatus = "online"
	MinerStatusPending MinerStatus = "pending"
)

// JSONB represents JSON data for GORM
type JSONB map[string]interface{}

// Miner represents a miner node
type Miner struct {
	ID            string      `json:"id" gorm:"primaryKey"`
	UserID        string      `json:"user_id" gorm:"index;not null"`
	Name          string      `json:"name"`
	Status        MinerStatus `json:"status" gorm:"default:'offline'"`
	Mode          string      `json:"mode"` // arm, k8s
	Endpoint      string      `json:"endpoint"`
	IPAddress     string      `json:"ip_address"`
	PublicIP      string      `json:"public_ip"`
	Region        string      `json:"region"`
	Port          int         `json:"port"`

	// Hardware info
	CPUCores    int    `json:"cpu_cores"`
	MemoryGB    int    `json:"memory_gb"`
	StorageGB   int    `json:"storage_gb"`
	GPUCount    int    `json:"gpu_count"`
	GPUType     string `json:"gpu_type"`
	Hardware    JSONB  `json:"hardware" gorm:"type:jsonb"`

	// Statistics
	TotalTasks     int64   `json:"total_tasks"`
	SuccessTasks   int64   `json:"success_tasks"`
	FailedTasks    int64   `json:"failed_tasks"`
	SuccessRate    float64 `json:"success_rate"`
	TotalEarnings  float64 `json:"total_earnings"`
	Earnings       float64 `json:"earnings"`
	Stats          JSONB   `json:"stats" gorm:"type:jsonb"`

	// Timestamps
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	LastOnline      *time.Time `json:"last_online,omitempty"`
	LastHeartbeat   *time.Time `json:"last_heartbeat,omitempty"`
}

// TableName returns the table name for Miner
func (Miner) TableName() string {
	return "miners"
}

// MinerTask represents a task assigned to a miner
type MinerTask struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	MinerID     string    `json:"miner_id" gorm:"index;not null"`
	TaskType    string    `json:"task_type"`
	Status      string    `json:"status"` // pending, running, completed, failed
	Payload     string    `json:"payload" gorm:"type:text"`
	Result      string    `json:"result" gorm:"type:text"`
	Error       string    `json:"error"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name for MinerTask
func (MinerTask) TableName() string {
	return "miner_tasks"
}

// Task is an alias for MinerTask for backward compatibility
type Task = MinerTask

// Earning represents miner earnings record
type Earning struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	MinerID   string    `json:"miner_id" gorm:"index;not null"`
	UserID    string    `json:"user_id" gorm:"index"`
	TaskID    string    `json:"task_id" gorm:"index"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"` // AIT, AIZC
	Status    string    `json:"status"`   // pending, confirmed, paid
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Earning
func (Earning) TableName() string {
	return "miner_earnings"
}

// MinerStats represents miner statistics
type MinerStats struct {
	CPUUsage     float64 `json:"cpu_usage"`
	MemoryUsage  float64 `json:"memory_usage"`
	GPUUsage     float64 `json:"gpu_usage"`
	ActiveTasks  int     `json:"active_tasks"`
	QueuedTasks  int     `json:"queued_tasks"`
	UptimeHours  float64 `json:"uptime_hours"`
}
