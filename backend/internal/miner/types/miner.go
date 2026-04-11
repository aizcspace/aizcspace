// Package types provides type definitions for miner module
package types

import (
	"time"
)

// MinerStatus represents miner status
type MinerStatus string

const (
	StatusOffline   MinerStatus = "offline"
	StatusOnline    MinerStatus = "online"
	StatusMining    MinerStatus = "mining"
	StatusPaused    MinerStatus = "paused"
	StatusError     MinerStatus = "error"
)

// Miner represents a mining node
type Miner struct {
	ID            string          `json:"id" gorm:"primaryKey"`
	UserID        string          `json:"user_id" gorm:"index"`
	Name          string          `json:"name"`
	Status        MinerStatus     `json:"status"`
	Endpoint      string          `json:"endpoint"`
	PublicIP      string          `json:"public_ip"`
	Region        string          `json:"region"`
	Hardware      JSONB           `json:"hardware" gorm:"type:jsonb"`
	Stats         JSONB           `json:"stats" gorm:"type:jsonb"`
	Earnings      float64         `json:"earnings"` // AIZC
	TotalTasks    int64           `json:"total_tasks"`
	SuccessRate   float64         `json:"success_rate"`
	LastHeartbeat *time.Time      `json:"last_heartbeat,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// HardwareInfo represents miner hardware information
type HardwareInfo struct {
	CPU          string  `json:"cpu"`
	CPUCores     int     `json:"cpu_cores"`
	Memory       int64   `json:"memory"` // MB
	GPU          string  `json:"gpu,omitempty"`
	GPUCount     int     `json:"gpu_count,omitempty"`
	Storage      int64   `json:"storage"` // GB
	NetworkSpeed int     `json:"network_speed"` // Mbps
}

// MinerStats represents miner statistics
type MinerStats struct {
	CPUUsage      float64 `json:"cpu_usage"`
	MemoryUsage   float64 `json:"memory_usage"`
	GPUUsage      float64 `json:"gpu_usage,omitempty"`
	ActiveTasks   int     `json:"active_tasks"`
	QueuedTasks   int     `json:"queued_tasks"`
	UptimeHours   float64 `json:"uptime_hours"`
}

// Task represents a mining task
type Task struct {
	ID           string     `json:"id" gorm:"primaryKey"`
	MinerID      string     `json:"miner_id" gorm:"index"`
	UserID       string     `json:"user_id" gorm:"index"`
	Type         string     `json:"type"`
	Status       TaskStatus `json:"status"`
	Payload      JSONB      `json:"payload" gorm:"type:jsonb"`
	Result       JSONB      `json:"result,omitempty" gorm:"type:jsonb"`
	Reward       float64    `json:"reward"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// TaskStatus represents task status
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusAssigned   TaskStatus = "assigned"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

// Earning represents miner earnings record
type Earning struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	MinerID   string    `json:"miner_id" gorm:"index"`
	UserID    string    `json:"user_id" gorm:"index"`
	TaskID    string    `json:"task_id"`
	Amount    float64   `json:"amount"`
	Type      string    `json:"type"` // mining, referral, bonus
	CreatedAt time.Time `json:"created_at"`
}
