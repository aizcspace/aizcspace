// Package types provides hub type definitions
package types

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// Skill represents a reusable skill/template
type Skill struct {
	ID          string     `json:"id" gorm:"primaryKey;type:uuid"`
	UserID      string     `json:"user_id" gorm:"index"`
	WorkbenchID string     `json:"workbench_id" gorm:"index"` // 所属工作台
	Name        string     `json:"name" gorm:"uniqueIndex"`
	Category    string     `json:"category"` // financial/video/ecommerce/marketing/general
	Type        string     `json:"type"`     // agent/script/template
	Source      string     `json:"source"`    // builtin/user_marketplace/private
	Config      JSONB      `json:"config" gorm:"type:jsonb"`
	Manifest    JSONB      `json:"manifest" gorm:"type:jsonb"`
	Tags        string     `json:"tags" gorm:"serializer:json"`
	IsPublic    bool       `json:"is_public"`
	Version     int        `json:"version"`
	// Evolution tracking (EvoMap Gene Capsule equivalent)
	// 进化追踪字段 - 实现 EvoMap Gene Capsule 的进化统计
	SuccessCount  int       `json:"success_count" gorm:"default:0"`   // 成功执行次数
	FailureCount  int       `json:"failure_count" gorm:"default:0"`   // 失败次数
	AvgScore      float64   `json:"avg_score" gorm:"default:0"`       // 平均效果分（来自 feedback）
	SuccessStreak int       `json:"success_streak" gorm:"default:0"`  // 当前连续成功次数
	Promoted      bool      `json:"promoted" gorm:"default:false"`    // 是否已推广到市场
	ParentSkillID string    `json:"parent_skill_id"`                  // 继承自哪个技能（进化谱系）
	Generation    int       `json:"generation" gorm:"default:0"`      // 第几代（0=原始）
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Memory represents centralized memory entry
type Memory struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	UserID      string    `json:"user_id" gorm:"index;not null"`
	WorkbenchID string    `json:"workbench_id" gorm:"index"` // 所属工作台
	Source      string    `json:"source"`     // 来源工作台
	Type        string    `json:"type" gorm:"index"` // session/context/preference/skill/history
	Key         string    `json:"key" gorm:"index"`
	Value       string    `json:"value" gorm:"type:text"`
	Metadata    JSONB     `json:"metadata" gorm:"type:jsonb"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// MCPConfig represents MCP server configuration
type MCPConfig struct {
	ID            string    `json:"id" gorm:"primaryKey;type:uuid"`
	UserID        string    `json:"user_id" gorm:"index"`
	WorkbenchID   string    `json:"workbench_id"` // 可为空（全局MCP）
	Name          string    `json:"name"`
	Type          string    `json:"type"`     // official/community/private
	Endpoint      string    `json:"endpoint"`
	AuthConfig    JSONB     `json:"auth_config" gorm:"type:jsonb"`
	Capabilities  []string  `json:"capabilities" gorm:"serializer:json"`
	Status       string    `json:"status"`    // active/inactive/testing
	HealthStatus JSONB      `json:"health_status" gorm:"type:jsonb"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// WorkflowTemplate represents workflow template
type WorkflowTemplate struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	UserID      string    `json:"user_id" gorm:"index"`
	WorkbenchID string    `json:"workbench_id"` // 所属工作台
	Name        string    `json:"name"`
	Category    string    `json:"category"` // financial/video/ecommerce/marketing/general
	Description string    `json:"description"`
	Graph       JSONB     `json:"graph" gorm:"type:jsonb"`
	Variables   JSONB     `json:"variables" gorm:"type:jsonb"`
	Version     int       `json:"version"`
	IsPublic    bool      `json:"is_public"`
	Status      string    `json:"status"` // draft/published/archived
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SharePolicy defines sharing rules
type SharePolicy struct {
	ID           string   `json:"id" gorm:"primaryKey;type:uuid"`
	UserID       string   `json:"user_id"`
	ResourceType string   `json:"resource_type"` // skill/memory/mcp/workflow
	ResourceID   string   `json:"resource_id"`
	Policy       string   `json:"policy"` // private/shared/org
	WorkbenchIDs []string `json:"workbench_ids" gorm:"serializer:json"`
	CreatedAt   time.Time `json:"created_at"`
}

// MCP Health Check Constants
const (
	MCPStatusActive   = "active"
	MCPStatusInactive = "inactive"
	MCPStatusTesting  = "testing"
)

// MCPHealthCheck represents MCP health check record
type MCPHealthCheck struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid"`
	MCPID        string    `json:"mcp_id" gorm:"index"`
	Status       string    `json:"status"` // success/failed
	ResponseTime int64     `json:"response_time"` // milliseconds
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
}

// MCPRegisterRequest represents MCP registration request
type MCPRegisterRequest struct {
	Name         string   `json:"name" binding:"required"`
	Type         string   `json:"type" binding:"required"` // official/community/private
	Endpoint     string   `json:"endpoint" binding:"required"`
	WorkbenchID  string   `json:"workbench_id"`
	AuthConfig   JSONB    `json:"auth_config"`
	Capabilities []string `json:"capabilities"`
}

// MCPUpdateRequest represents MCP update request
type MCPUpdateRequest struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Endpoint     string   `json:"endpoint"`
	AuthConfig   JSONB    `json:"auth_config"`
	Capabilities []string `json:"capabilities"`
}

// MCPTestResult represents MCP connection test result
type MCPTestResult struct {
	Success      bool   `json:"success"`
	ResponseTime int64  `json:"response_time"` // milliseconds
	Message      string `json:"message"`
}

// MCPStats represents MCP statistics
type MCPStats struct {
	Total    int            `json:"total"`
	Active   int            `json:"active"`
	ByStatus map[string]int `json:"by_status"`
	ByType   map[string]int `json:"by_type"`
}

// Workflow Status Constants
const (
	WorkflowStatusDraft     = "draft"
	WorkflowStatusPublished = "published"
	WorkflowStatusArchived  = "archived"
)

// WorkflowExecutionStatus Constants
const (
	WorkflowExecutionStatusPending   = "pending"
	WorkflowExecutionStatusRunning   = "running"
	WorkflowExecutionStatusSuccess   = "success"
	WorkflowExecutionStatusFailed    = "failed"
	WorkflowExecutionStatusCancelled = "cancelled"
)

// WorkflowVersion represents workflow version
type WorkflowVersion struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	WorkflowID  string    `json:"workflow_id" gorm:"index;type:uuid"`
	Version     int       `json:"version"`
	Graph       JSONB     `json:"graph" gorm:"type:jsonb"`
	Variables   JSONB     `json:"variables" gorm:"type:jsonb"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// WorkflowExecution represents workflow execution
type WorkflowExecution struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid"`
	WorkflowID string    `json:"workflow_id" gorm:"index;type:uuid"`
	UserID     string    `json:"user_id" gorm:"index;type:uuid"`
	Input      JSONB     `json:"input" gorm:"type:jsonb"`
	Output     JSONB     `json:"output" gorm:"type:jsonb"`
	Status     string    `json:"status"`
	Error      string    `json:"error"`
	StartedAt  *time.Time `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// WorkflowCreateRequest represents workflow creation request
type WorkflowCreateRequest struct {
	Name        string `json:"name" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
	WorkbenchID string `json:"workbench_id"`
	Graph       JSONB  `json:"graph"`
	Variables   JSONB  `json:"variables"`
	IsPublic    bool   `json:"is_public"`
}

// WorkflowUpdateRequest represents workflow update request
type WorkflowUpdateRequest struct {
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Graph       JSONB  `json:"graph"`
	Variables   JSONB  `json:"variables"`
	IsPublic    *bool  `json:"is_public"`
}

// WorkflowVersionRequest represents workflow version creation request
type WorkflowVersionRequest struct {
	Graph       JSONB  `json:"graph" binding:"required"`
	Variables   JSONB  `json:"variables"`
	Description string `json:"description"`
}

// WorkflowCloneRequest represents workflow clone request
type WorkflowCloneRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	WorkbenchID string `json:"workbench_id"`
}

// WorkflowExecuteRequest represents workflow execution request
type WorkflowExecuteRequest struct {
	Input JSONB `json:"input"`
}

// WorkflowStats represents workflow statistics
type WorkflowStats struct {
	Total      int            `json:"total"`
	Public     int            `json:"public"`
	ByStatus   map[string]int `json:"by_status"`
	ByCategory map[string]int `json:"by_category"`
}

// JSONB is custom type for JSONB columns
type JSONB map[string]interface{}

// Value implements driver.Valuer
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements sql.Scanner
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}
