// Package types provides type definitions for admin module
package types

import (
	"time"
)

// Admin represents a platform administrator
type Admin struct {
	ID            string         `json:"id" gorm:"primaryKey;size:64"`
	Username      string         `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Email         string         `json:"email" gorm:"uniqueIndex;size:256;not null"`
	PasswordHash  string         `json:"-" gorm:"size:256;not null"`
	Role          AdminRole      `json:"role" gorm:"size:16;not null"`
	Status        AdminStatus    `json:"status" gorm:"size:16;default:active"`
	LastLoginAt   *time.Time     `json:"last_login_at,omitempty"`
	LastLoginIP   string         `json:"last_login_ip,omitempty" gorm:"size:64"`
	LoginAttempts int            `json:"login_attempts" gorm:"default:0"`
	LockedAt      *time.Time     `json:"locked_at,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     *time.Time     `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName returns the table name for Admin
func (Admin) TableName() string {
	return "admins"
}

// AdminRole represents admin role type
type AdminRole string

const (
	AdminRoleSuper    AdminRole = "super"    // 超级管理员
	AdminRoleAdmin    AdminRole = "admin"    // 管理员
	AdminRoleOperator AdminRole = "operator" // 运营
	AdminRoleFinance  AdminRole = "finance"  // 财务
	AdminRoleSupport  AdminRole = "support"  // 客服
	AdminRoleAudit    AdminRole = "audit"    // 审计
)

// AdminStatus represents admin status
type AdminStatus string

const (
	AdminStatusActive   AdminStatus = "active"
	AdminStatusInactive AdminStatus = "inactive"
	AdminStatusLocked   AdminStatus = "locked"
)

// Permission represents a permission definition
type Permission struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Code        string    `json:"code" gorm:"uniqueIndex;size:64;not null"`
	Description string    `json:"description" gorm:"size:512"`
	Category    string    `json:"category" gorm:"size:32"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for Permission
func (Permission) TableName() string {
	return "permissions"
}

// RolePermission represents role-permission mapping
type RolePermission struct {
	ID           uint64    `json:"id" gorm:"primaryKey"`
	Role         string    `json:"role" gorm:"index;size:16;not null"`
	PermissionID string    `json:"permission_id" gorm:"index;size:64;not null"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name for RolePermission
func (RolePermission) TableName() string {
	return "role_permissions"
}

// AuditLog represents an admin operation audit log
type AuditLog struct {
	ID         uint64         `json:"id" gorm:"primaryKey"`
	AdminID    string         `json:"admin_id" gorm:"index;size:64"`
	Action     string         `json:"action" gorm:"size:64;not null"`
	TargetType string         `json:"target_type" gorm:"size:32;not null"`
	TargetID   string         `json:"target_id" gorm:"index;size:64"`
	Detail     AuditLogDetail `json:"detail" gorm:"type:jsonb"`
	IPAddress  string         `json:"ip_address" gorm:"size:64"`
	UserAgent  string         `json:"user_agent" gorm:"size:512"`
	Status     string         `json:"status" gorm:"size:16;default:success"` // success, failed
	ErrorMsg   string         `json:"error_msg,omitempty" gorm:"size:1024"`
	CreatedAt  time.Time      `json:"created_at"`
}

// TableName returns the table name for AuditLog
func (AuditLog) TableName() string {
	return "audit_logs"
}

// AuditLogDetail contains audit log details
type AuditLogDetail map[string]interface{}

// SystemConfig represents system configuration
type SystemConfig struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Category    string    `json:"category" gorm:"index;size:32;not null"`
	Key         string    `json:"key" gorm:"index;size:64;not null"`
	Value       string    `json:"value" gorm:"type:text"`
	Description string    `json:"description" gorm:"size:512"`
	UpdatedBy   string    `json:"updated_by" gorm:"size:64"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for SystemConfig
func (SystemConfig) TableName() string {
	return "system_configs"
}

// UserOperation represents a user operation by admin
type UserOperation struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	AdminID     string    `json:"admin_id" gorm:"index;size:64;not null"`
	UserID      string    `json:"user_id" gorm:"index;size:64;not null"`
	Operation   string    `json:"operation" gorm:"size:32;not null"` // freeze, unfreeze, kyc_review, role_change
	Reason      string    `json:"reason" gorm:"size:1024"`
	BeforeState UserState `json:"before_state" gorm:"type:jsonb"`
	AfterState  UserState `json:"after_state" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name for UserOperation
func (UserOperation) TableName() string {
	return "user_operations"
}

// UserState represents user state snapshot
type UserState struct {
	Status   string `json:"status"`
	Role     string `json:"role"`
	KYCLevel int    `json:"kyc_level"`
}

// LoginAttempt represents admin login attempts
type LoginAttempt struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"index;size:64;not null"`
	IPAddress string    `json:"ip_address" gorm:"size:64"`
	Success   bool      `json:"success"`
	FailReason string   `json:"fail_reason,omitempty" gorm:"size:256"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for LoginAttempt
func (LoginAttempt) TableName() string {
	return "login_attempts"
}

// Notification represents a system notification
// CREATE TABLE IF NOT EXISTS notifications (
//     id BIGSERIAL PRIMARY KEY,
//     admin_id VARCHAR(64),
//     title VARCHAR(256) NOT NULL,
//     message TEXT,
//     type VARCHAR(32) DEFAULT 'info',
//     status VARCHAR(16) DEFAULT 'unread',
//     created_at TIMESTAMP DEFAULT NOW(),
//     read_at TIMESTAMP
// );
type Notification struct {
	ID        uint64           `json:"id" gorm:"primaryKey"`
	AdminID   string           `json:"admin_id,omitempty" gorm:"index;size:64"`
	Title     string           `json:"title" gorm:"size:256;not null"`
	Message   string           `json:"message"`
	Type      NotificationType `json:"type" gorm:"size:32;default:'info'"`
	Status    NotifStatus      `json:"status" gorm:"size:16;default:'unread'"`
	CreatedAt time.Time        `json:"created_at"`
	ReadAt    *time.Time       `json:"read_at,omitempty"`
}

// TableName returns the table name for Notification
func (Notification) TableName() string {
	return "notifications"
}

// NotificationType represents notification type
type NotificationType string

const (
	NotifTypeInfo    NotificationType = "info"
	NotifTypeWarning NotificationType = "warning"
	NotifTypeError   NotificationType = "error"
	NotifTypeSuccess NotificationType = "success"
)

// NotifStatus represents notification status
type NotifStatus string

const (
	NotifStatusUnread NotifStatus = "unread"
	NotifStatusRead   NotifStatus = "read"
)

// Backup represents a system backup record
type Backup struct {
	ID          string         `json:"id" gorm:"primaryKey;size:64"`
	Name        string         `json:"name" gorm:"size:256;not null"`
	Type        string         `json:"type" gorm:"size:32;not null"` // database, files, full
	Size        int64          `json:"size"`                         // bytes
	Path        string         `json:"path" gorm:"size:512"`
	Status      string         `json:"status" gorm:"size:16;default:'completed'"` // pending, completed, failed
	CreatedBy   string         `json:"created_by" gorm:"size:64"`
	CreatedAt   time.Time      `json:"created_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
}

// TableName returns the table name for Backup
func (Backup) TableName() string {
	return "backups"
}

// ExportRecord represents an export operation record
type ExportRecord struct {
	ID         uint64    `json:"id" gorm:"primaryKey"`
	AdminID    string    `json:"admin_id" gorm:"index;size:64"`
	Type       string    `json:"type" gorm:"size:32;not null"` // audit, users, billing
	Format     string    `json:"format" gorm:"size:16;default:'csv'"` // csv, json, xlsx
	FilePath   string    `json:"file_path" gorm:"size:512"`
	FileSize   int64     `json:"file_size"`
	Status     string    `json:"status" gorm:"size:16;default:'pending'"` // pending, processing, completed, failed
	Filters    JSONMap   `json:"filters" gorm:"type:jsonb"`
	CreatedAt  time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// TableName returns the table name for ExportRecord
func (ExportRecord) TableName() string {
	return "export_records"
}

// JSONMap for JSONB fields
type JSONMap map[string]interface{}

// BatchOperation represents a batch operation record
type BatchOperation struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	AdminID     string    `json:"admin_id" gorm:"index;size:64;not null"`
	Operation   string    `json:"operation" gorm:"size:32;not null"` // update_status, set_roles, delete
	TargetType  string    `json:"target_type" gorm:"size:32;not null"` // user, project
	TargetIDs   JSONSlice `json:"target_ids" gorm:"type:jsonb"`
	Params      JSONMap   `json:"params" gorm:"type:jsonb"`
	Status      string    `json:"status" gorm:"size:16;default:'processing'"` // processing, completed, failed
	SuccessCount int      `json:"success_count" gorm:"default:0"`
	FailCount   int       `json:"fail_count" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// TableName returns the table name for BatchOperation
func (BatchOperation) TableName() string {
	return "batch_operations"
}

// JSONSlice for JSONB array fields
type JSONSlice []string

// SystemSecret represents system secrets/tokens
type SystemSecret struct {
	ID          string     `json:"id" gorm:"primaryKey;size:64"`
	Name        string     `json:"name" gorm:"size:256;not null"`
	Type        string     `json:"type" gorm:"size:32;not null"` // api-key, password, token, certificate
	Value       string     `json:"-" gorm:"size:1024"`             // encrypted value
	Description string     `json:"description" gorm:"size:512"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedBy   string     `json:"created_by" gorm:"size:64"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name for SystemSecret
func (SystemSecret) TableName() string {
	return "system_secrets"
}

// SystemAlert represents system alerts
type SystemAlert struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"size:256;not null"`
	Message     string    `json:"message"`
	Level       string    `json:"level" gorm:"size:16;default:'info'"` // info, warning, error, critical
	Status      string    `json:"status" gorm:"size:16;default:'active'"` // active, resolved, ignored
	Source      string    `json:"source" gorm:"size:64"`                   // service/component that triggered the alert
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	ResolvedBy  string     `json:"resolved_by,omitempty" gorm:"size:64"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TableName returns the table name for SystemAlert
func (SystemAlert) TableName() string {
	return "system_alerts"
}

// MonitoringLog represents system monitoring logs
type MonitoringLog struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	Service   string    `json:"service" gorm:"size:64;not null"`
	Level     string    `json:"level" gorm:"size:16;not null"` // debug, info, warn, error
	Message   string    `json:"message"`
	Metadata  JSONMap   `json:"metadata" gorm:"type:jsonb"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for MonitoringLog
func (MonitoringLog) TableName() string {
	return "monitoring_logs"
}

// UsageStats represents usage statistics for billing
type UsageStats struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	UserID      string    `json:"user_id" gorm:"index;size:64"`
	ResourceType string   `json:"resource_type" gorm:"size:32;not null"` // compute, storage, api
	Amount      float64   `json:"amount"`                                   // usage amount
	Unit        string    `json:"unit" gorm:"size:16"`                      // hours, gb, requests
	Cost        float64   `json:"cost"`                                     // calculated cost
	Period      string    `json:"period" gorm:"size:16"`                    // daily, monthly
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name for UsageStats
func (UsageStats) TableName() string {
	return "usage_stats"
}

// ModelProvider represents an AI model provider
type ModelProvider struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Type        string    `json:"type" gorm:"size:32;not null"` // openai, anthropic, google, etc.
	Endpoint    string    `json:"endpoint" gorm:"size:512"`
	Status      string    `json:"status" gorm:"size:16;default:'active'"` // active, inactive, error
	Config      JSONMap   `json:"config" gorm:"type:jsonb"`
	ModelsCount int       `json:"models_count" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for ModelProvider
func (ModelProvider) TableName() string {
	return "model_providers"
}

// AIModel represents an AI model
type AIModel struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	ProviderID  string    `json:"provider_id" gorm:"index;size:64"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	DisplayName string    `json:"display_name" gorm:"size:256"`
	Description string    `json:"description"`
	Status      string    `json:"status" gorm:"size:16;default:'active'"`
	Pricing     JSONMap   `json:"pricing" gorm:"type:jsonb"` // {input_price, output_price, unit}
	Capabilities JSONSlice `json:"capabilities" gorm:"type:jsonb"`
	ContextWindow int     `json:"context_window"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for AIModel
func (AIModel) TableName() string {
	return "ai_models"
}

// WorkflowTemplate represents a workflow template
type WorkflowTemplate struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Description string    `json:"description"`
	Category    string    `json:"category" gorm:"size:64"`
	Version     string    `json:"version" gorm:"size:32;default:'1.0.0'"`
	Status      string    `json:"status" gorm:"size:16;default:'draft'"` // draft, published, deprecated
	Definition  JSONMap   `json:"definition" gorm:"type:jsonb"`
	CreatedBy   string    `json:"created_by" gorm:"size:64"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for WorkflowTemplate
func (WorkflowTemplate) TableName() string {
	return "workflow_templates"
}

// WorkflowRun represents a workflow execution
type WorkflowRun struct {
	ID           string     `json:"id" gorm:"primaryKey;size:64"`
	TemplateID   string     `json:"template_id" gorm:"index;size:64"`
	Name         string     `json:"name" gorm:"size:256"`
	Status       string     `json:"status" gorm:"size:16;default:'pending'"` // pending, running, completed, failed, cancelled
	Input        JSONMap    `json:"input" gorm:"type:jsonb"`
	Output       JSONMap    `json:"output" gorm:"type:jsonb"`
	Error        string     `json:"error" gorm:"size:1024"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	CreatedBy    string     `json:"created_by" gorm:"size:64"`
	CreatedAt    time.Time  `json:"created_at"`
}

// TableName returns the table name for WorkflowRun
func (WorkflowRun) TableName() string {
	return "workflow_runs"
}

// LaunchpadProject represents a launchpad project
type LaunchpadProject struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Description string    `json:"description"`
	Status      string    `json:"status" gorm:"size:16;default:'pending'"` // pending, approved, rejected, launched
	Category    string    `json:"category" gorm:"size:64"`
	OwnerID     string    `json:"owner_id" gorm:"size:64"`
	ReviewedBy  string    `json:"reviewed_by" gorm:"size:64"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	ReviewNote  string     `json:"review_note"`
	LaunchedAt  *time.Time `json:"launched_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name for LaunchpadProject
func (LaunchpadProject) TableName() string {
	return "launchpad_projects"
}

// AIAgent represents an AI agent
type AIAgent struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Description string    `json:"description"`
	Type        string    `json:"type" gorm:"size:32"` // chat, task, workflow
	Status      string    `json:"status" gorm:"size:16;default:'active'"` // active, inactive, error
	Config      JSONMap   `json:"config" gorm:"type:jsonb"`
	ModelID     string    `json:"model_id" gorm:"size:64"`
	UserID      string    `json:"user_id" gorm:"size:64"`
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name for AIAgent
func (AIAgent) TableName() string {
	return "ai_agents"
}

// CommunityPost represents a community post
type CommunityPost struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"size:512;not null"`
	Content     string    `json:"content"`
	AuthorID    string    `json:"author_id" gorm:"size:64"`
	Status      string    `json:"status" gorm:"size:16;default:'pending'"` // pending, approved, rejected
	Category    string    `json:"category" gorm:"size:64"`
	Views       int       `json:"views" gorm:"default:0"`
	Likes       int       `json:"likes" gorm:"default:0"`
	ReviewedBy  string    `json:"reviewed_by" gorm:"size:64"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name for CommunityPost
func (CommunityPost) TableName() string {
	return "community_posts"
}

// MCPServer represents an MCP server
type MCPServer struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Description string    `json:"description"`
	Version     string    `json:"version" gorm:"size:32"`
	Status      string    `json:"status" gorm:"size:16;default:'pending'"` // pending, published, rejected
	OwnerID     string    `json:"owner_id" gorm:"size:64"`
	Downloads   int       `json:"downloads" gorm:"default:0"`
	Rating      float64   `json:"rating" gorm:"default:0"`
	ToolsCount  int       `json:"tools_count" gorm:"default:0"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name for MCPServer
func (MCPServer) TableName() string {
	return "mcp_servers"
}

// OpenHandsSession represents an OpenHands session
type OpenHandsSession struct {
	ID          string     `json:"id" gorm:"primaryKey;size:64"`
	UserID      string     `json:"user_id" gorm:"size:64"`
	Status      string     `json:"status" gorm:"size:16;default:'active'"` // active, completed, error
	TaskCount   int        `json:"task_count" gorm:"default:0"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TableName returns the table name for OpenHandsSession
func (OpenHandsSession) TableName() string {
	return "openhands_sessions"
}

// WAFRules represents WAF rules configuration
type WAFRules struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Type        string    `json:"type" gorm:"size:32"` // xss, sql_injection, ddos, etc.
	Pattern     string    `json:"pattern" gorm:"size:512"`
	Action      string    `json:"action" gorm:"size:16;default:'block'"` // block, log, allow
	Status      string    `json:"status" gorm:"size:16;default:'active'"`
	Priority    int       `json:"priority" gorm:"default:0"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for WAFRules
func (WAFRules) TableName() string {
	return "waf_rules"
}

// Pricing represents pricing configuration for services
type Pricing struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	ServiceType string    `json:"service_type" gorm:"size:32"` // model, api, workflow, etc.
	Tier        string    `json:"tier" gorm:"size:32"`         // free, basic, pro, enterprise
	Price       float64   `json:"price"`
	Currency    string    `json:"currency" gorm:"size:8;default:'AIZC'"`
	Unit        string    `json:"unit" gorm:"size:32"` // per_call, per_token, per_month
	Limits      JSONMap   `json:"limits" gorm:"type:jsonb"`
	Features    JSONMap   `json:"features" gorm:"type:jsonb"`
	Status      string    `json:"status" gorm:"size:16;default:'active'"`
	Version     int       `json:"version" gorm:"default:1"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for Pricing
func (Pricing) TableName() string {
	return "pricing"
}

// PricingVersion represents pricing version history
type PricingVersion struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	PricingID uint64    `json:"pricing_id"`
	Version   int       `json:"version"`
	Price     float64   `json:"price"`
	Limits    JSONMap   `json:"limits" gorm:"type:jsonb"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for PricingVersion
func (PricingVersion) TableName() string {
	return "pricing_versions"
}

// Transaction represents a billing transaction
type Transaction struct {
	ID            uint64    `json:"id" gorm:"primaryKey"`
	UserID        string    `json:"user_id" gorm:"size:64"`
	Type          string    `json:"type" gorm:"size:32"` // deposit, withdrawal, payment, refund
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency" gorm:"size:8"`
	Status        string    `json:"status" gorm:"size:16;default:'pending'"`
	ReferenceID   string    `json:"reference_id" gorm:"size:128"`
	Description   string    `json:"description"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// TableName returns the table name for Transaction
func (Transaction) TableName() string {
	return "transactions"
}

// Wallet represents user wallet
type Wallet struct {
	ID        string    `json:"id" gorm:"primaryKey;size:64"`
	UserID    string    `json:"user_id" gorm:"size:64"`
	Type      string    `json:"type" gorm:"size:16"` // aizc, ait, eth, apt
	Balance   float64   `json:"balance" gorm:"default:0"`
	Frozen    float64   `json:"frozen" gorm:"default:0"`
	Address   string    `json:"address" gorm:"size:128"`
	Status    string    `json:"status" gorm:"size:16;default:'active'"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Wallet
func (Wallet) TableName() string {
	return "wallets"
}

// TalentCandidate represents a talent candidate
type TalentCandidate struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	UserID      string    `json:"user_id" gorm:"size:64"`
	Name        string    `json:"name" gorm:"size:256"`
	Title       string    `json:"title" gorm:"size:256"`
	Bio         string    `json:"bio"`
	Skills      JSONMap   `json:"skills" gorm:"type:jsonb"`
	Experience  int       `json:"experience"` // years
	HourlyRate  float64   `json:"hourly_rate"`
	Currency    string    `json:"currency" gorm:"size:8;default:'AIZC'"`
	Status      string    `json:"status" gorm:"size:16;default:'active'"`
	Rating      float64   `json:"rating" gorm:"default:0"`
	Projects    int       `json:"projects" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for TalentCandidate
func (TalentCandidate) TableName() string {
	return "talent_candidates"
}

// TalentJob represents a job posting
type TalentJob struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	EmployerID  string    `json:"employer_id" gorm:"size:64"`
	Title       string    `json:"title" gorm:"size:512;not null"`
	Description string    `json:"description"`
	Requirements string   `json:"requirements"`
	Skills      JSONMap   `json:"skills" gorm:"type:jsonb"`
	Budget      float64   `json:"budget"`
	Currency    string    `json:"currency" gorm:"size:8;default:'AIZC'"`
	Status      string    `json:"status" gorm:"size:16;default:'open'"` // open, closed, filled
	Views       int       `json:"views" gorm:"default:0"`
	Applications int      `json:"applications" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for TalentJob
func (TalentJob) TableName() string {
	return "talent_jobs"
}

// TalentApplication represents a job application
type TalentApplication struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	JobID       uint64    `json:"job_id"`
	CandidateID string    `json:"candidate_id" gorm:"size:64"`
	CoverLetter string    `json:"cover_letter"`
	ProposedRate float64  `json:"proposed_rate"`
	Currency    string    `json:"currency" gorm:"size:8;default:'AIZC'"`
	Status      string    `json:"status" gorm:"size:16;default:'pending'"` // pending, accepted, rejected
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for TalentApplication
func (TalentApplication) TableName() string {
	return "talent_applications"
}

// AIZCDataset represents an AIZC dataset
type AIZCDataset struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Description string    `json:"description"`
	Type        string    `json:"type" gorm:"size:32"` // training, validation, test
	Format      string    `json:"format" gorm:"size:32"` // csv, json, parquet
	Size        int64     `json:"size"` // bytes
	Records     int64     `json:"records"`
	Source      string    `json:"source" gorm:"size:256"`
	Status      string    `json:"status" gorm:"size:16;default:'active'"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for AIZCDataset
func (AIZCDataset) TableName() string {
	return "aizc_datasets"
}

// AIZCIndex represents a vector index
type AIZCIndex struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Type        string    `json:"type" gorm:"size:32"` // faiss, pinecone, milvus
	Dimensions  int       `json:"dimensions"`
	Vectors     int64     `json:"vectors" gorm:"default:0"`
	Status      string    `json:"status" gorm:"size:16;default:'active'"`
	LastBuiltAt *time.Time `json:"last_built_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName returns the table name for AIZCIndex
func (AIZCIndex) TableName() string {
	return "aizc_indexes"
}

// AIZCJob represents an AIZC training/indexing job
type AIZCJob struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Type        string    `json:"type" gorm:"size:32"` // training, indexing, embedding
	Status      string    `json:"status" gorm:"size:16;default:'pending'"` // pending, running, completed, failed
	Progress    float64   `json:"progress" gorm:"default:0"`
	DatasetID   string    `json:"dataset_id" gorm:"size:64"`
	Config      JSONMap   `json:"config" gorm:"type:jsonb"`
	Result      JSONMap   `json:"result" gorm:"type:jsonb"`
	Error       string    `json:"error"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TableName returns the table name for AIZCJob
func (AIZCJob) TableName() string {
	return "aizc_jobs"
}

// ExternalConnector represents an external API connector
type ExternalConnector struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:256;not null"`
	Type        string    `json:"type" gorm:"size:32"` // rest, graphql, grpc
	BaseURL     string    `json:"base_url" gorm:"size:512"`
	AuthType    string    `json:"auth_type" gorm:"size:32"` // none, api_key, oauth, basic
	Status      string    `json:"status" gorm:"size:16;default:'active'"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// TableName returns the table name for ExternalConnector
func (ExternalConnector) TableName() string {
	return "external_connectors"
}

// GatewayConfig represents gateway configuration
type GatewayConfig struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Key         string    `json:"key" gorm:"size:128;not null;uniqueIndex"`
	Value       string    `json:"value"`
	Category    string    `json:"category" gorm:"size:32"`
	Description string    `json:"description"`
	UpdatedBy   string    `json:"updated_by" gorm:"size:64"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for GatewayConfig
func (GatewayConfig) TableName() string {
	return "gateway_configs"
}
