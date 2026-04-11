// Package types provides type definitions for vphone gateway
package types

import (
	"time"
)

// JSONB is a custom type for JSONB data
type JSONB map[string]interface{}

// RentStatus represents rent status
type RentStatus string

const (
	RentStatusActive    RentStatus = "active"
	RentStatusExpired   RentStatus = "expired"
	RentStatusReleased  RentStatus = "released"
	RentStatusSuspended RentStatus = "suspended"
)

// Instance represents a rented virtual phone instance
type Instance struct {
	ID           string     `json:"id" gorm:"primaryKey"`
	UserID       string     `json:"user_id" gorm:"index"`
	Name         string     `json:"name"`
	Status       RentStatus `json:"status"`
	Scenario     string     `json:"scenario"` // ecommerce, marketing, etc.
	Apps         JSONB      `json:"apps" gorm:"type:jsonb"` // installed apps
	DeviceType   string     `json:"device_type"`
	AndroidVer   string     `json:"android_version"`
	IP           string     `json:"ip"`
	Port         int        `json:"port"`
	StreamURL    string     `json:"stream_url"`
	RentedAt     time.Time  `json:"rented_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	ReleasedAt   *time.Time `json:"released_at"`
	AutoRenew    bool       `json:"auto_renew"`
	EnableAI     bool       `json:"enable_ai"`
	HourlyRate   float64    `json:"hourly_rate"` // AIZC per hour
	TotalCost    float64    `json:"total_cost"`  // accumulated cost
	Config       JSONB      `json:"config" gorm:"type:jsonb"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// TableName returns the table name
func (Instance) TableName() string {
	return "vphone_gateway_instances"
}

// TaskType represents task type
type TaskType string

const (
	TaskTypeAutoPublish  TaskType = "auto_publish"
	TaskTypeAutoFollow   TaskType = "auto_follow"
	TaskTypeAutoLike     TaskType = "auto_like"
	TaskTypeAutoComment  TaskType = "auto_comment"
	TaskTypeAutoReply    TaskType = "auto_reply"
	TaskTypeDataCollect  TaskType = "data_collect"
	TaskTypeAIOperation  TaskType = "ai_operation"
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

// Task represents an automation task
type Task struct {
	ID           string     `json:"id" gorm:"primaryKey"`
	UserID       string     `json:"user_id" gorm:"index"`
	InstanceID   string     `json:"instance_id" gorm:"index"`
	Type         TaskType   `json:"type"`
	Status       TaskStatus `json:"status"`
	Config       JSONB      `json:"config" gorm:"type:jsonb"` // task-specific config
	ScheduleAt   *time.Time `json:"schedule_at"`
	StartedAt    *time.Time `json:"started_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	Error        string     `json:"error"`
	Result       JSONB      `json:"result" gorm:"type:jsonb"`
	RetryCount   int        `json:"retry_count"`
	MaxRetries   int        `json:"max_retries"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// TableName returns the table name
func (Task) TableName() string {
	return "vphone_gateway_tasks"
}

// BillingRecord represents billing record
type BillingRecord struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	UserID     string    `json:"user_id" gorm:"index"`
	InstanceID string    `json:"instance_id" gorm:"index"`
	Type       string    `json:"type"` // rent, app, ai
	Amount     float64   `json:"amount"` // AIZC amount
	Hours      float64   `json:"hours"`  // duration in hours
	Status     string    `json:"status"` // pending, paid, refunded
	PaidAt     *time.Time `json:"paid_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName returns the table name
func (BillingRecord) TableName() string {
	return "vphone_gateway_billing"
}

// RentRequest represents rent request
type RentRequest struct {
	UserID       string   `json:"user_id" binding:"required"`
	Count        int      `json:"count" binding:"required,min=1,max=100"`
	Duration     int      `json:"duration" binding:"required,min=1"` // hours
	Apps         []string `json:"apps"`                                  // apps to install
	Scenario     string   `json:"scenario" binding:"required"`           // ecommerce, marketing
	AutoRenew    bool     `json:"auto_renew"`
	EnableAI     bool     `json:"enable_ai"`
	Requirements JSONB    `json:"requirements"`
}

// Cost represents cost breakdown
type Cost struct {
	BaseCost  float64 `json:"base_cost"`
	AppCost   float64 `json:"app_cost"`
	AICost    float64 `json:"ai_cost"`
	TotalCost float64 `json:"total_cost"`
}

// ReleaseRequest represents release request
type ReleaseRequest struct {
	InstanceIDs []string `json:"instance_ids" binding:"required"`
}

// CreateTaskRequest represents create task request
type CreateTaskRequest struct {
	UserID     string    `json:"user_id" binding:"required"`
	InstanceID string    `json:"instance_id" binding:"required"`
	Type       TaskType  `json:"type" binding:"required"`
	Config     JSONB     `json:"config" binding:"required"`
	ScheduleAt *time.Time `json:"schedule_at"`
	MaxRetries int       `json:"max_retries"`
}

// BatchTaskRequest represents batch task request
type BatchTaskRequest struct {
	UserID         string   `json:"user_id" binding:"required"`
	InstanceCount  int      `json:"instance_count" binding:"required,min=1"`
	TaskTemplate   Task     `json:"task_template" binding:"required"`
}

// AIActionRequest represents AI action request
type AIActionRequest struct {
	InstanceID  string `json:"instance_id" binding:"required"`
	Instruction string `json:"instruction" binding:"required"`
	Context     JSONB  `json:"context"`
}

// AIVisionRequest represents AI vision request
type AIVisionRequest struct {
	InstanceID string `json:"instance_id" binding:"required"`
	Task       string `json:"task" binding:"required"` // find_and_click, read_text, etc.
	Target     string `json:"target" binding:"required"`
}

// EcommerceProduct represents ecommerce product for auto-publish
type EcommerceProduct struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Category    string   `json:"category"`
	Images      []string `json:"images"`
	Videos      []string `json:"videos"`
}

// MarketingContent represents marketing content for auto-publish
type MarketingContent struct {
	Platform      string   `json:"platform"` // douyin, xiaohongshu, etc.
	Title         string   `json:"title"`
	Content       string   `json:"content"`
	MediaURLs     []string `json:"media_urls"`
	Tags          []string `json:"tags"`
	TargetAudience string  `json:"target_audience"`
}

// AIAction represents AI action
type AIAction struct {
	Type   string                 `json:"type"` // click, swipe, input, wait
	Params map[string]interface{} `json:"params"`
}

// ScreenAnalysis represents screen analysis result
type ScreenAnalysis struct {
	GoalAchieved bool      `json:"goal_achieved"`
	NextAction   *AIAction `json:"next_action"`
	Confidence   float64   `json:"confidence"`
	Description  string    `json:"description"`
}
