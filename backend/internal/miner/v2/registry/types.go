// Package registry provides miner registration and authentication
package registry

import (
	"time"
)

// Miner represents a registered mining node
type Miner struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	UserID      string    `json:"user_id" gorm:"index;not null;unique"`
	Name        string    `json:"name" gorm:"not null"`
	Status      string    `json:"status" gorm:"index;default:'pending'"` // pending, active, suspended, terminated
	Mode        string    `json:"mode" gorm:"not null"`                   // k8s, arm, hybrid

	// Contact information
	Email       string    `json:"email" gorm:"index"`
	Phone       string    `json:"phone"`

	// Hardware information
	Hardware    HardwareInfo `json:"hardware" gorm:"type:jsonb"`

	// Network configuration
	PublicIP    string    `json:"public_ip"`
	Region      string    `json:"region"`
	Country     string    `json:"country"`

	// Statistics
	TotalEarnings   float64   `json:"total_earnings" gorm:"default:0"`
	TotalTasks      int64     `json:"total_tasks" gorm:"default:0"`
	SuccessRate     float64   `json:"success_rate" gorm:"default:0"`
	UptimeHours     float64   `json:"uptime_hours" gorm:"default:0"`

	// Subscription
	SubscriptionStatus string    `json:"subscription_status" gorm:"default:'inactive'"`
	SubscriptionEnd    *time.Time `json:"subscription_end,omitempty"`

	// Reputation
	ReputationScore float64   `json:"reputation_score" gorm:"default:50"`
	RatingCount     int       `json:"rating_count" gorm:"default:0"`
	AvgRating       float64   `json:"avg_rating" gorm:"default:0"`

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LastSeenAt  *time.Time `json:"last_seen_at,omitempty"`
}

// HardwareInfo represents miner hardware information
type HardwareInfo struct {
	CPU          string  `json:"cpu"`
	CPUCores     int     `json:"cpu_cores"`
	Memory       int64   `json:"memory"` // MB
	GPU          string  `json:"gpu,omitempty"`
	GPUCount     int     `json:"gpu_count,omitempty"`
	GPUType      string  `json:"gpu_type,omitempty"`
	Storage      int64   `json:"storage"` // GB
	NetworkSpeed int     `json:"network_speed"` // Mbps
}

// MinerStatus represents miner status
type MinerStatus string

const (
	StatusPending    MinerStatus = "pending"
	StatusActive     MinerStatus = "active"
	StatusSuspended  MinerStatus = "suspended"
	StatusTerminated MinerStatus = "terminated"
)

// MinerMode represents miner deployment mode
type MinerMode string

const (
	ModeK8S   MinerMode = "k8s"
	ModeARM   MinerMode = "arm"
	ModeHybrid MinerMode = "hybrid"
)

// RegisterRequest represents a miner registration request
type RegisterRequest struct {
	UserID   string       `json:"user_id" binding:"required"`
	Name     string       `json:"name" binding:"required"`
	Mode     string       `json:"mode" binding:"required"`
	Email    string       `json:"email"`
	Phone    string       `json:"phone"`
	Hardware HardwareInfo `json:"hardware"`
	PublicIP string       `json:"public_ip"`
	Region   string       `json:"region"`
	Country  string       `json:"country"`
}

// UpdateProfileRequest represents a profile update request
type UpdateProfileRequest struct {
	Name     string       `json:"name,omitempty"`
	Email    string       `json:"email,omitempty"`
	Phone    string       `json:"phone,omitempty"`
	Hardware *HardwareInfo `json:"hardware,omitempty"`
	Region   string       `json:"region,omitempty"`
	Country  string       `json:"country,omitempty"`
}

// MinerProfile represents public miner profile
type MinerProfile struct {
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	Status          string       `json:"status"`
	Mode            string       `json:"mode"`
	Hardware        HardwareInfo `json:"hardware"`
	Region          string       `json:"region"`
	Country         string       `json:"country"`
	TotalEarnings   float64      `json:"total_earnings"`
	TotalTasks      int64        `json:"total_tasks"`
	SuccessRate     float64      `json:"success_rate"`
	ReputationScore float64      `json:"reputation_score"`
	AvgRating       float64      `json:"avg_rating"`
	RatingCount     int          `json:"rating_count"`
	CreatedAt       time.Time    `json:"created_at"`
}

// MinerStats represents miner statistics summary
type MinerStats struct {
	MinerID         string  `json:"miner_id"`
	OnlineStatus    string  `json:"online_status"`
	CurrentTasks    int     `json:"current_tasks"`
	CPUUsage        float64 `json:"cpu_usage"`
	MemoryUsage     float64 `json:"memory_usage"`
	GPUUsage        float64 `json:"gpu_usage,omitempty"`
	NetworkLatency  int64   `json:"network_latency"` // ms
	LastHeartbeat   time.Time `json:"last_heartbeat"`
}

// HeartbeatRequest represents a heartbeat request from miner
type HeartbeatRequest struct {
	MinerID        string  `json:"miner_id" binding:"required"`
	CPUUsage       float64 `json:"cpu_usage"`
	MemoryUsage    float64 `json:"memory_usage"`
	GPUUsage       float64 `json:"gpu_usage,omitempty"`
	ActiveTasks    int     `json:"active_tasks"`
	QueuedTasks    int     `json:"queued_tasks"`
	SuccessCount   int     `json:"success_count"`
	FailureCount   int     `json:"failure_count"`
}

// AuthToken represents an authentication token
type AuthToken struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	MinerID   string    `json:"miner_id" gorm:"index;not null"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null"`
	Type      string    `json:"type"` // api, websocket
	ExpiresAt time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Config holds registry configuration
type Config struct {
	TokenExpiry        time.Duration
	MaxMinersPerUser   int
	RequireVerification bool
	DefaultReputation  float64
}
