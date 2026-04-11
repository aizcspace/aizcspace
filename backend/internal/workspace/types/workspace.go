package types

import (
	"time"
)

// Workspace 工作空间
type Workspace struct {
	ID          string            `json:"id" db:"id"`
	Name        string            `json:"name" db:"name"`
	Description string            `json:"description" db:"description"`
	OwnerID     string            `json:"owner_id" db:"owner_id"`
	Settings    WorkspaceSettings `json:"settings" db:"settings"`
	Status      WorkspaceStatus   `json:"status" db:"status"`
	CreatedAt   time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at" db:"updated_at"`
}

// WorkspaceStatus 工作空间状态
type WorkspaceStatus string

const (
	WorkspaceStatusActive   WorkspaceStatus = "active"
	WorkspaceStatusInactive WorkspaceStatus = "inactive"
	WorkspaceStatusDeleted  WorkspaceStatus = "deleted"
)

// WorkspaceMember 工作空间成员
type WorkspaceMember struct {
	ID          string        `json:"id" db:"id"`
	WorkspaceID string        `json:"workspace_id" db:"workspace_id"`
	UserID      string        `json:"user_id" db:"user_id"`
	Role        WorkspaceRole `json:"role" db:"role"`
	JoinedAt    time.Time     `json:"joined_at" db:"joined_at"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
}

// WorkspaceRole 工作空间角色
type WorkspaceRole string

const (
	WorkspaceRoleOwner  WorkspaceRole = "owner"
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleMember WorkspaceRole = "member"
	WorkspaceRoleViewer WorkspaceRole = "viewer"
)

// CLIConfig CLI配置
type CLIConfig struct {
	ID          string        `json:"id" db:"id"`
	WorkspaceID string        `json:"workspace_id" db:"workspace_id"`
	Provider    CLIProvider   `json:"provider" db:"provider"` // claude, openai, gemini
	Priority    int           `json:"priority" db:"priority"`
	Weight      int           `json:"weight" db:"weight"`
	AuthID      string        `json:"auth_id" db:"auth_id"`
	Models      []string      `json:"models" db:"models"`
	Endpoint    string        `json:"endpoint" db:"endpoint"`
	Enabled     bool          `json:"enabled" db:"enabled"`
	LastUsedAt  *time.Time    `json:"last_used_at" db:"last_used_at"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
}

// RAGConfig RAG配置
type RAGConfig struct {
	ID             string       `json:"id" db:"id"`
	WorkspaceID    string       `json:"workspace_id" db:"workspace_id"`
	Enabled        bool         `json:"enabled" db:"enabled"`
	EmbedModel     string       `json:"embed_model" db:"embed_model"`
	EmbedProvider  string       `json:"embed_provider" db:"embed_provider"`
	ChunkSize      int          `json:"chunk_size" db:"chunk_size"`
	ChunkOverlap   int          `json:"chunk_overlap" db:"chunk_overlap"`
	TopK           int          `json:"top_k" db:"top_k"`
	ScoreThreshold float64      `json:"score_threshold" db:"score_threshold"`
	Collections    []Collection `json:"collections" db:"collections"`
	CreatedAt      time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at" db:"updated_at"`
}

// Collection 知识库集合
type Collection struct {
	ID            string    `json:"id" db:"id"`
	RAGConfigID   string    `json:"rag_config_id" db:"rag_config_id"`
	Name          string    `json:"name" db:"name"`
	Description   string    `json:"description" db:"description"`
	Enabled       bool      `json:"enabled" db:"enabled"`
	DocumentCount int       `json:"document_count" db:"document_count"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// MCPServer MCP服务器配置
type MCPServer struct {
	ID          string            `json:"id" db:"id"`
	WorkspaceID string            `json:"workspace_id" db:"workspace_id"`
	Name        string            `json:"name" db:"name"`
	Description string            `json:"description" db:"description"`
	Type        MCPServerType     `json:"type" db:"type"` // stdio, sse
	Transport   MCPTransport      `json:"transport" db:"transport"`
	Command     string            `json:"command" db:"command"`
	Args        []string          `json:"args" db:"args"`
	Env         []MCPEnv          `json:"env" db:"env"`
	URL         string            `json:"url" db:"url"`
	Endpoint    string            `json:"endpoint" db:"endpoint"`
	Enabled     bool              `json:"enabled" db:"enabled"`
	Status      MCPStatus         `json:"status" db:"status"`
	Tools       []MCPTool         `json:"tools" db:"tools"`
	Config      map[string]interface{} `json:"config" db:"config"`
	CreatedAt   time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at" db:"updated_at"`
}

// MCPStatus MCP服务器状态
type MCPStatus string

const (
	MCPStatusPending    MCPStatus = "pending"
	MCPStatusActive     MCPStatus = "active"
	MCPStatusInactive   MCPStatus = "inactive"
	MCPStatusDisabled   MCPStatus = "disabled"
	MCPStatusError      MCPStatus = "error"
)

// SkillType 技能类型
type SkillType string

const (
	SkillTypeBuiltin SkillType = "builtin"
	SkillTypeCustom  SkillType = "custom"
)

// SkillConfig 技能配置
type SkillConfig struct {
	Timeout     int               `json:"timeout"`
	MaxRetries  int               `json:"max_retries"`
	Environment map[string]string `json:"environment"`
	Resources   ResourceLimits    `json:"resources"`
}

// ResourceLimits 资源限制
type ResourceLimits struct {
	MaxMemoryMB int `json:"max_memory_mb"`
	MaxCPUs     int `json:"max_cpus"`
	MaxTimeout  int `json:"max_timeout"`
}

// Skill 技能配置
type Skill struct {
	ID           string                 `json:"id" db:"id"`
	WorkspaceID  string                 `json:"workspace_id" db:"workspace_id"`
	Name         string                 `json:"name" db:"name"`
	Description  string                 `json:"description" db:"description"`
	Type         SkillType              `json:"type" db:"type"`
	EntryPoint   string                 `json:"entry_point" db:"entry_point"`
	Language     string                 `json:"language" db:"language"`
	Dependencies []string               `json:"dependencies" db:"dependencies"`
	Tools        []string               `json:"tools" db:"tools"`
	Enabled      bool                   `json:"enabled" db:"enabled"`
	Config       SkillConfig            `json:"config" db:"config"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at"`
}

// WorkspaceSettings 工作空间设置
type WorkspaceSettings struct {
	MaxMembers   int    `json:"max_members"`
	MaxStorageGB int    `json:"max_storage_gb"`
	Theme        string `json:"theme"`
	Language     string `json:"language"`
}

// CLIProvider CLI提供商
type CLIProvider string

const (
	CLIProviderClaude   CLIProvider = "claude"
	CLIProviderCursor   CLIProvider = "cursor"
	CLIProviderWindsurf CLIProvider = "windsurf"
	CLIProviderCopilot  CLIProvider = "copilot"
	CLIProviderOpenAI   CLIProvider = "openai"
	CLIProviderCustom   CLIProvider = "custom"
)

// MCPServerType MCP服务器类型
type MCPServerType string

const (
	MCPServerTypeStdio MCPServerType = "stdio"
	MCPServerTypeSSE   MCPServerType = "sse"
	MCPServerTypeHTTP  MCPServerType = "http"
)

// MCPTransport MCP传输方式
type MCPTransport string

const (
	MCPTransportStdio MCPTransport = "stdio"
	MCPTransportSSE   MCPTransport = "sse"
	MCPTransportHTTP  MCPTransport = "http"
)

// MCPEnv MCP环境变量
type MCPEnv struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// MCPTool MCP工具
type MCPTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  string `json:"parameters"` // JSON Schema
}
