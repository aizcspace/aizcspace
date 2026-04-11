// Package tool provides Hub tool marketplace types and models
package tool

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// Tool represents a tool in the marketplace
type Tool struct {
	ID          string       `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string       `json:"name" gorm:"not null;index"`
	Description string       `json:"description"`
	Version     string       `json:"version" gorm:"not null;default:'1.0.0'"`
	Category    ToolCategory `json:"category" gorm:"index;not null"`

	// Visibility control
	Visibility  ToolVisibility `json:"visibility" gorm:"index;not null;default:'global'"`
	OwnerID     string         `json:"owner_id" gorm:"index;not null"`
	Workbench   string         `json:"workbench,omitempty" gorm:"index"`      // financial, video, dev, etc.
	WorkspaceID string         `json:"workspace_id,omitempty" gorm:"index"`

	// Permission control
	RequiredPermission ToolPermission `json:"required_permission" gorm:"not null;default:'execute'"`
	AllowedUsers       StringArray    `json:"allowed_users,omitempty" gorm:"type:jsonb;default:'[]'"`
	AllowedWorkspaces  StringArray    `json:"allowed_workspaces,omitempty" gorm:"type:jsonb;default:'[]'"`

	// Schema definitions
	ConfigSchema  JSONB `json:"config_schema,omitempty" gorm:"type:jsonb;default:'{}'"`
	InputSchema   JSONB `json:"input_schema,omitempty" gorm:"type:jsonb;default:'{}'"`
	OutputSchema  JSONB `json:"output_schema,omitempty" gorm:"type:jsonb;default:'{}'"`

	// MCP configuration
	MCPServerID string `json:"mcp_server_id,omitempty"`
	MCPToolName string `json:"mcp_tool_name,omitempty"`

	// Runtime configuration
	Timeout    int `json:"timeout" gorm:"default:60"`
	MaxRetries int `json:"max_retries" gorm:"default:3"`

	// Statistics
	UsageCount      int64   `json:"usage_count" gorm:"default:0"`
	SuccessRate     float64 `json:"success_rate" gorm:"default:1.0"`
	AvgExecTime     float64 `json:"avg_exec_time" gorm:"default:0"`
	LastExecutedAt  *time.Time `json:"last_executed_at,omitempty"`

	// Metadata
	Tags      StringArray `json:"tags,omitempty" gorm:"type:jsonb;default:'[]'"`
	IsActive  bool        `json:"is_active" gorm:"default:true;index"`
	IsDeleted bool        `json:"is_deleted" gorm:"default:false;index"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName specifies the table name
type Tabler interface {
	TableName() string
}

func (Tool) TableName() string {
	return "hub_tools"
}

// ToolCategory represents tool categories
type ToolCategory string

const (
	ToolCategoryFile      ToolCategory = "file"
	ToolCategorySearch    ToolCategory = "search"
	ToolCategoryExecute   ToolCategory = "execute"
	ToolCategoryWeb       ToolCategory = "web"
	ToolCategoryCode      ToolCategory = "code"
	ToolCategoryMCP       ToolCategory = "mcp"
	ToolCategoryWorkbench ToolCategory = "workbench"
)

// ToolVisibility represents tool visibility levels
type ToolVisibility string

const (
	ToolVisibilityGlobal    ToolVisibility = "global"
	ToolVisibilityWorkbench ToolVisibility = "workbench"
	ToolVisibilityWorkspace ToolVisibility = "workspace"
	ToolVisibilityPrivate   ToolVisibility = "private"
)

// ToolPermission represents tool permission levels
type ToolPermission string

const (
	ToolPermissionRead    ToolPermission = "read"
	ToolPermissionExecute ToolPermission = "execute"
	ToolPermissionManage  ToolPermission = "manage"
	ToolPermissionAdmin   ToolPermission = "admin"
)

// ToolExecution represents a tool execution record
type ToolExecution struct {
	ID          string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ToolID      string `json:"tool_id" gorm:"index;not null"`
	UserID      string `json:"user_id" gorm:"index;not null"`
	WorkspaceID string `json:"workspace_id,omitempty" gorm:"index"`
	Workbench   string `json:"workbench,omitempty" gorm:"index"`

	InputParams    JSONB      `json:"input_params" gorm:"type:jsonb;default:'{}'"`
	OutputResult   JSONB      `json:"output_result,omitempty" gorm:"type:jsonb"`
	ErrorMessage   string     `json:"error_message,omitempty"`
	ExecutionLogs  string     `json:"execution_logs,omitempty" gorm:"type:text"`

	Status      ExecutionStatus `json:"status" gorm:"index;not null;default:'pending'"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	DurationMs  int             `json:"duration_ms" gorm:"default:0"`

	// Execution target (for distributed execution)
	TargetType   string `json:"target_type,omitempty"`   // harvest, kubernetes, local
	TargetNodeID string `json:"target_node_id,omitempty"`
	TargetPodID  string `json:"target_pod_id,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

func (ToolExecution) TableName() string {
	return "hub_tool_executions"
}

// ExecutionStatus represents execution status
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusSuccess   ExecutionStatus = "success"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
	ExecutionStatusTimeout   ExecutionStatus = "timeout"
)

// JSONB is a custom type for JSONB columns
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
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// StringArray is a custom type for string arrays
type StringArray []string

// Value implements the driver.Valuer interface
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(a)
}

// Scan implements the sql.Scanner interface
func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, a)
}

// ToolCreateRequest represents a tool creation request
type ToolCreateRequest struct {
	Name        string         `json:"name" binding:"required"`
	Description string         `json:"description"`
	Version     string         `json:"version" binding:"required"`
	Category    ToolCategory   `json:"category" binding:"required"`
	Visibility  ToolVisibility `json:"visibility" binding:"required"`
	Workbench   string         `json:"workbench,omitempty"`
	WorkspaceID string         `json:"workspace_id,omitempty"`

	ConfigSchema JSONB `json:"config_schema,omitempty"`
	InputSchema  JSONB `json:"input_schema,omitempty"`
	OutputSchema JSONB `json:"output_schema,omitempty"`

	MCPServerID string `json:"mcp_server_id,omitempty"`
	MCPToolName string `json:"mcp_tool_name,omitempty"`

	Timeout    int         `json:"timeout,omitempty"`
	MaxRetries int         `json:"max_retries,omitempty"`
	Tags       StringArray `json:"tags,omitempty"`
}

// ToolUpdateRequest represents a tool update request
type ToolUpdateRequest struct {
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	Version     *string         `json:"version,omitempty"`
	Category    *ToolCategory   `json:"category,omitempty"`
	Visibility  *ToolVisibility `json:"visibility,omitempty"`

	ConfigSchema  JSONB       `json:"config_schema,omitempty"`
	InputSchema   JSONB       `json:"input_schema,omitempty"`
	OutputSchema  JSONB       `json:"output_schema,omitempty"`
	Timeout       *int        `json:"timeout,omitempty"`
	MaxRetries    *int        `json:"max_retries,omitempty"`
	Tags          StringArray `json:"tags,omitempty"`
	IsActive      *bool       `json:"is_active,omitempty"`
}

// ToolListRequest represents a tool list request
type ToolListRequest struct {
	UserID      string         `json:"user_id,omitempty" form:"user_id"`
	WorkspaceID string         `json:"workspace_id,omitempty" form:"workspace_id"`
	Workbench   string         `json:"workbench,omitempty" form:"workbench"`
	Category    ToolCategory   `json:"category,omitempty" form:"category"`
	Visibility  ToolVisibility `json:"visibility,omitempty" form:"visibility"`
	Search      string         `json:"search,omitempty" form:"search"`
	Tags        []string       `json:"tags,omitempty" form:"tags"`
	Page        int            `json:"page,omitempty" form:"page,default=1"`
	PageSize    int            `json:"page_size,omitempty" form:"page_size,default=20"`
}

// ToolListResponse represents a tool list response
type ToolListResponse struct {
	Total int64  `json:"total"`
	Page  int    `json:"page"`
	Items []Tool `json:"items"`
}

// ToolExecuteRequest represents a tool execution request
type ToolExecuteRequest struct {
	ToolID      string       `json:"tool_id" binding:"required"`
	Params      JSONB        `json:"params,omitempty"`
	WorkspaceID string       `json:"workspace_id,omitempty"`
	Workbench   string       `json:"workbench,omitempty"`
	Async       bool         `json:"async,omitempty"`
	Timeout     int          `json:"timeout,omitempty"`
}

// ToolExecuteResponse represents a tool execution response
type ToolExecuteResponse struct {
	ExecutionID string          `json:"execution_id"`
	Status      ExecutionStatus `json:"status"`
	Result      JSONB           `json:"result,omitempty"`
	Error       string          `json:"error,omitempty"`
	DurationMs  int             `json:"duration_ms,omitempty"`
}

// ToolPermissionRequest represents a permission update request
type ToolPermissionRequest struct {
	UserID     string         `json:"user_id" binding:"required"`
	Permission ToolPermission `json:"permission" binding:"required"`
}

// ToolStats represents tool statistics
type ToolStats struct {
	ToolID          string  `json:"tool_id"`
	UsageCount      int64   `json:"usage_count"`
	SuccessRate     float64 `json:"success_rate"`
	AvgExecTime     float64 `json:"avg_exec_time"`
	LastExecutedAt  *time.Time `json:"last_executed_at,omitempty"`
	DailyUsage      []DailyStat `json:"daily_usage,omitempty"`
}

// DailyStat represents daily usage statistics
type DailyStat struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// ToolCategoryInfo represents tool category information
type ToolCategoryInfo struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Icon        string `json:"icon,omitempty"`
	ToolCount   int64  `json:"tool_count"`
}

// PopularTool represents a popular tool entry
type PopularTool struct {
	Tool
	Rank int `json:"rank"`
}
