// Package api provides HTTP API handlers for the workflow module
package api

import (
	"time"

	"github.com/google/uuid"
)

// ResponseCode 响应状态码
type ResponseCode int

const (
	CodeSuccess       ResponseCode = 0
	CodeBadRequest    ResponseCode = 400
	CodeUnauthorized  ResponseCode = 401
	CodeForbidden     ResponseCode = 403
	CodeNotFound      ResponseCode = 404
	CodeConflict      ResponseCode = 409
	CodeInternalError ResponseCode = 500
)

// Response 统一响应结构
type Response struct {
	Code    ResponseCode `json:"code"`
	Message string       `json:"message"`
	Data    interface{}  `json:"data,omitempty"`
}

// PagedResponse 分页响应结构
type PagedResponse struct {
	Code    ResponseCode `json:"code"`
	Message string       `json:"message"`
	Data    interface{}  `json:"data"`
	Meta    PageMeta     `json:"meta"`
}

// PageMeta 分页元数据
type PageMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// ListWorkflowsRequest 工作流列表请求
type ListWorkflowsRequest struct {
	Page       int      `form:"page,default=1" binding:"min=1"`
	PageSize   int      `form:"page_size,default=20" binding:"min=1,max=100"`
	Name       string   `form:"name"`
	Status     string   `form:"status"`
	Tags       []string `form:"tags"`
	SortBy     string   `form:"sort_by,default=updated_at"`
	SortOrder  string   `form:"sort_order,default=desc" binding:"oneof=asc desc"`
}

// CreateWorkflowRequest 创建工作流请求
type CreateWorkflowRequest struct {
	Name        string                 `json:"name" binding:"required,min=1,max=100"`
	Description string                 `json:"description" binding:"max=500"`
	Nodes       []NodeDTO              `json:"nodes" binding:"required,min=2"`
	Edges       []EdgeDTO              `json:"edges" binding:"required"`
	Variables   map[string]VariableDTO `json:"variables,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	Settings    WorkflowSettingsDTO    `json:"settings,omitempty"`
}

// UpdateWorkflowRequest 更新工作流请求
type UpdateWorkflowRequest struct {
	Name        string                 `json:"name,omitempty" binding:"omitempty,min=1,max=100"`
	Description string                 `json:"description,omitempty" binding:"omitempty,max=500"`
	Nodes       []NodeDTO              `json:"nodes,omitempty" binding:"omitempty,min=2"`
	Edges       []EdgeDTO              `json:"edges,omitempty"`
	Variables   map[string]VariableDTO `json:"variables,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	Settings    *WorkflowSettingsDTO   `json:"settings,omitempty"`
}

// WorkflowResponse 工作流响应
type WorkflowResponse struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Version     int                    `json:"version"`
	Status      string                 `json:"status"`
	Nodes       []NodeDTO              `json:"nodes"`
	Edges       []EdgeDTO              `json:"edges"`
	Variables   map[string]VariableDTO `json:"variables"`
	Tags        []string               `json:"tags"`
	Settings    WorkflowSettingsDTO    `json:"settings"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	CreatedBy   string                 `json:"created_by"`
}

// NodeDTO 节点数据传输对象
type NodeDTO struct {
	ID       string                 `json:"id" binding:"required"`
	Type     string                 `json:"type" binding:"required"`
	Name     string                 `json:"name" binding:"required"`
	Position PositionDTO            `json:"position"`
	Config   map[string]interface{} `json:"config,omitempty"`
	Inputs   []PortDTO              `json:"inputs,omitempty"`
	Outputs  []PortDTO              `json:"outputs,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// EdgeDTO 边数据传输对象
type EdgeDTO struct {
	ID        string `json:"id" binding:"required"`
	Source    string `json:"source" binding:"required"`
	Target    string `json:"target" binding:"required"`
	SourceHandle string `json:"source_handle,omitempty"`
	TargetHandle string `json:"target_handle,omitempty"`
	Condition string `json:"condition,omitempty"`
	Label     string `json:"label,omitempty"`
}

// PositionDTO 位置数据传输对象
type PositionDTO struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// PortDTO 端口数据传输对象
type PortDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// VariableDTO 变量数据传输对象
type VariableDTO struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Default     interface{} `json:"default,omitempty"`
	Description string      `json:"description,omitempty"`
	Required    bool        `json:"required"`
}

// WorkflowSettingsDTO 工作流设置数据传输对象
type WorkflowSettingsDTO struct {
	MaxConcurrentRuns int           `json:"max_concurrent_runs,omitempty"`
	DefaultTimeout    time.Duration `json:"default_timeout,omitempty"`
	RetryPolicy       RetryPolicyDTO `json:"retry_policy,omitempty"`
	AutoRetry         bool          `json:"auto_retry,omitempty"`
}

// RetryPolicyDTO 重试策略数据传输对象
type RetryPolicyDTO struct {
	MaxAttempts int           `json:"max_attempts"`
	Backoff     string        `json:"backoff" binding:"omitempty,oneof=fixed expo"`
	Delay       time.Duration `json:"delay"`
}

// ExecuteWorkflowRequest 执行工作流请求
type ExecuteWorkflowRequest struct {
	WorkflowID  string                 `json:"workflow_id,omitempty" binding:"omitempty,uuid"`
	Variables   map[string]interface{} `json:"variables,omitempty"`
	Mode        string                 `json:"mode" binding:"omitempty,oneof=sync async stream"`
	CallbackURL string                 `json:"callback_url,omitempty"`
	Timeout     time.Duration          `json:"timeout,omitempty"`
}

// ExecuteWorkflowResponse 执行工作流响应
type ExecuteWorkflowResponse struct {
	RunID     string    `json:"run_id"`
	Status    string    `json:"status"`
	Message   string    `json:"message,omitempty"`
	StartedAt time.Time `json:"started_at"`
}

// WorkflowRunResponse 工作流执行记录响应
type WorkflowRunResponse struct {
	ID          string                 `json:"id"`
	WorkflowID  string                 `json:"workflow_id"`
	Status      string                 `json:"status"`
	Variables   map[string]interface{} `json:"variables,omitempty"`
	NodeStates  map[string]NodeStateDTO `json:"node_states,omitempty"`
	Outputs     map[string]interface{} `json:"outputs,omitempty"`
	Error       *ErrorInfoDTO          `json:"error,omitempty"`
	StartedAt   time.Time              `json:"started_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    time.Duration          `json:"duration,omitempty"`
	TriggeredBy string                 `json:"triggered_by"`
}

// NodeStateDTO 节点状态数据传输对象
type NodeStateDTO struct {
	NodeID      string                 `json:"node_id"`
	Status      string                 `json:"status"`
	Input       map[string]interface{} `json:"input,omitempty"`
	Output      map[string]interface{} `json:"output,omitempty"`
	Error       *ErrorInfoDTO          `json:"error,omitempty"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    time.Duration          `json:"duration,omitempty"`
	RetryCount  int                    `json:"retry_count"`
}

// ErrorInfoDTO 错误信息数据传输对象
type ErrorInfoDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// CancelRunRequest 取消执行请求
type CancelRunRequest struct {
	Reason string `json:"reason,omitempty"`
}

// GenerateWorkflowRequest AI生成工作流请求
type GenerateWorkflowRequest struct {
	Prompt      string   `json:"prompt" binding:"required,min=10,max=2000"`
	Name        string   `json:"name,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	MaxNodes    int      `json:"max_nodes,omitempty" binding:"omitempty,min=2,max=50"`
	IncludeTypes []string `json:"include_types,omitempty"`
}

// GenerateWorkflowResponse AI生成工作流响应
type GenerateWorkflowResponse struct {
	Workflow    WorkflowResponse `json:"workflow"`
	GeneratedBy string           `json:"generated_by"`
	Confidence  float64          `json:"confidence"`
	Explanation string           `json:"explanation,omitempty"`
}

// ValidateWorkflowRequest 验证工作流请求
type ValidateWorkflowRequest struct {
	Nodes []NodeDTO `json:"nodes" binding:"required"`
	Edges []EdgeDTO `json:"edges" binding:"required"`
}

// ValidateWorkflowResponse 验证工作流响应
type ValidateWorkflowResponse struct {
	Valid   bool       `json:"valid"`
	Errors  []ValidationErrorDTO `json:"errors,omitempty"`
	Warnings []ValidationErrorDTO `json:"warnings,omitempty"`
}

// ValidationErrorDTO 验证错误数据传输对象
type ValidationErrorDTO struct {
	Type     string `json:"type"`
	Field    string `json:"field,omitempty"`
	NodeID   string `json:"node_id,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity" binding:"oneof=error warning info"`
}

// NodeTypeResponse 节点类型响应
type NodeTypeResponse struct {
	Key         string                 `json:"key"`
	Type        string                 `json:"type"`
	LabelZh     string                 `json:"label_zh"`
	LabelEn     string                 `json:"label_en"`
	Icon        string                 `json:"icon"`
	TitleZh     string                 `json:"title_zh,omitempty"`
	TitleEn     string                 `json:"title_en,omitempty"`
	Schema      map[string]interface{} `json:"schema,omitempty"`
	Defaults    map[string]interface{} `json:"defaults,omitempty"`
	Category    string                 `json:"category"`
	Description string                 `json:"description,omitempty"`
	InputTypes  []string               `json:"input_types,omitempty"`
	OutputTypes []string               `json:"output_types,omitempty"`
}

// NodeTypeCategoryResponse 节点类型分类响应
type NodeTypeCategoryResponse struct {
	Key         string             `json:"key"`
	LabelZh     string             `json:"label_zh"`
	LabelEn     string             `json:"label_en"`
	Icon        string             `json:"icon,omitempty"`
	Description string             `json:"description,omitempty"`
	NodeTypes   []NodeTypeResponse `json:"node_types"`
}

// ListRunsRequest 执行记录列表请求
type ListRunsRequest struct {
	Page      int    `form:"page,default=1" binding:"min=1"`
	PageSize  int    `form:"page_size,default=20" binding:"min=1,max=100"`
	Status    string `form:"status,omitempty"`
	SortBy    string `form:"sort_by,default=started_at"`
	SortOrder string `form:"sort_order,default=desc" binding:"oneof=asc desc"`
}

// WorkflowLogResponse 工作流日志响应
type WorkflowLogResponse struct {
	ID        string    `json:"id"`
	RunID     string    `json:"run_id"`
	NodeID    string    `json:"node_id,omitempty"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// StreamEvent 流式事件
type StreamEvent struct {
	Type      string                 `json:"type"`
	RunID     string                 `json:"run_id"`
	NodeID    string                 `json:"node_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Progress  float64                `json:"progress,omitempty"`
	Message   string                 `json:"message,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data interface{}) Response {
	return Response{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
	}
}

// NewPagedResponse 创建分页响应
func NewPagedResponse(data interface{}, meta PageMeta) PagedResponse {
	return PagedResponse{
		Code:    CodeSuccess,
		Message: "success",
		Data:    data,
		Meta:    meta,
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code ResponseCode, message string) Response {
	return Response{
		Code:    code,
		Message: message,
	}
}

// ScheduleResponse 定时任务响应
type ScheduleResponse struct {
	ID             string                 `json:"id"`
	WorkflowID     string                 `json:"workflow_id"`
	Name           string                 `json:"name"`
	Description    string                 `json:"description,omitempty"`
	CronExpression string                 `json:"cron_expression"`
	Timezone       string                 `json:"timezone"`
	Input          map[string]interface{} `json:"input,omitempty"`
	IsActive       bool                   `json:"is_active"`
	LastRunAt      *time.Time             `json:"last_run_at,omitempty"`
	NextRunAt      *time.Time             `json:"next_run_at,omitempty"`
	RunCount       int                    `json:"run_count"`
	CreatedBy      string                 `json:"created_by"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// CreateScheduleRequest 创建定时任务请求
type CreateScheduleRequest struct {
	WorkflowID     string                 `json:"workflow_id" binding:"required"`
	Name           string                 `json:"name" binding:"required,min=1,max=100"`
	Description    string                 `json:"description,omitempty" binding:"max=500"`
	CronExpression string                 `json:"cron_expression" binding:"required"`
	Timezone       string                 `json:"timezone,omitempty"`
	Input          map[string]interface{} `json:"input,omitempty"`
	IsActive       bool                   `json:"is_active,omitempty"`
}

// UpdateScheduleRequest 更新定时任务请求
type UpdateScheduleRequest struct {
	Name           string                 `json:"name,omitempty" binding:"omitempty,min=1,max=100"`
	Description    string                 `json:"description,omitempty" binding:"omitempty,max=500"`
	CronExpression string                 `json:"cron_expression,omitempty"`
	Timezone       string                 `json:"timezone,omitempty"`
	Input          map[string]interface{} `json:"input,omitempty"`
	IsActive       bool                   `json:"is_active"`
}

// WebhookResponse Webhook响应
type WebhookResponse struct {
	ID          string     `json:"id"`
	WorkflowID  string     `json:"workflow_id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	IsActive    bool       `json:"is_active"`
	AuthType    string     `json:"auth_type"`
	RunCount    int        `json:"run_count"`
	LastRunAt   *time.Time `json:"last_run_at,omitempty"`
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateWebhookRequest 创建Webhook请求
type CreateWebhookRequest struct {
	WorkflowID  string `json:"workflow_id" binding:"required"`
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description,omitempty" binding:"omitempty,max=500"`
	IsActive    bool   `json:"is_active,omitempty"`
	AuthType    string `json:"auth_type,omitempty" binding:"omitempty,oneof=none secret jwt api_key"`
}

// UpdateWebhookRequest 更新Webhook请求
type UpdateWebhookRequest struct {
	Name        string `json:"name,omitempty" binding:"omitempty,min=1,max=100"`
	Description string `json:"description,omitempty" binding:"omitempty,max=500"`
	IsActive    bool   `json:"is_active"`
}

// TemplateResponse 模板响应
type TemplateResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Category    string    `json:"category"`
	Nodes       []NodeDTO `json:"nodes"`
	Edges       []EdgeDTO `json:"edges"`
	Icon        string    `json:"icon,omitempty"`
	IsBuiltin   bool      `json:"is_builtin"`
	IsPublic    bool      `json:"is_public"`
	Tags        []string  `json:"tags,omitempty"`
	AuthorID    string    `json:"author_id,omitempty"`
	UsageCount  int       `json:"usage_count"`
	Rating      float64   `json:"rating"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WorkflowVersionResponse 工作流版本响应
type WorkflowVersionResponse struct {
	ID         string                 `json:"id"`
	WorkflowID string                 `json:"workflow_id"`
	Version    int                    `json:"version"`
	Nodes      []NodeDTO              `json:"nodes"`
	Edges      []EdgeDTO              `json:"edges"`
	Variables  map[string]interface{} `json:"variables,omitempty"`
	ChangeLog  string                 `json:"change_log,omitempty"`
	CreatedBy  string                 `json:"created_by"`
	CreatedAt  time.Time              `json:"created_at"`
}

// ListTemplatesRequest 模板列表请求
type ListTemplatesRequest struct {
	Page       int      `form:"page,default=1" binding:"min=1"`
	PageSize   int      `form:"page_size,default=20" binding:"min=1,max=100"`
	Category   string   `form:"category,omitempty"`
	IsBuiltin  *bool    `form:"is_builtin,omitempty"`
	IsPublic   *bool    `form:"is_public,omitempty"`
	Search     string   `form:"search,omitempty"`
	Tags       []string `form:"tags,omitempty"`
	SortBy     string   `form:"sort_by,default=usage_count"`
	SortOrder  string   `form:"sort_order,default=desc" binding:"oneof=asc desc"`
}

// GenerateID 生成唯一ID
func GenerateID() string {
	return uuid.New().String()
}
