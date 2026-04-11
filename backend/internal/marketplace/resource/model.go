// 统一市场资源模型
// GAAS Platform Marketplace

package resource

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ResourceType 资源类型
type ResourceType string

const (
	TypeAIModel ResourceType = "ai-model"
	TypeAPI     ResourceType = "api"
	TypeMCP     ResourceType = "mcp"
	TypeSkill   ResourceType = "skill"
	TypeTalent  ResourceType = "talent"
)

// ResourceStatus 资源状态
type ResourceStatus string

const (
	StatusDraft     ResourceStatus = "draft"
	StatusPending   ResourceStatus = "pending"
	StatusActive    ResourceStatus = "active"
	StatusSuspended ResourceStatus = "suspended"
	StatusDeleted   ResourceStatus = "deleted"
)

// PriceModel 定价模型
type PriceModel string

const (
	PriceModelFree      PriceModel = "free"
	PriceModelFixed     PriceModel = "fixed"
	PriceModelUsage     PriceModel = "usage"
	PriceModelSubscription PriceModel = "subscription"
)

// Resource 统一资源模型
type Resource struct {
	ID          string                 `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Type        ResourceType           `json:"type" gorm:"index;not null"`
	Name        string                 `json:"name" gorm:"not null;index"`
	Description string                 `json:"description"`
	AuthorID    string                 `json:"author_id" gorm:"index;not null"`
	Version     string                 `json:"version" gorm:"default:'1.0.0'"`
	Tags        StringArray            `json:"tags" gorm:"type:text[]"`
	Category    string                 `json:"category" gorm:"index"`
	Price       float64                `json:"price" gorm:"default:0"`
	PriceModel  PriceModel             `json:"price_model" gorm:"default:'free'"`
	Status      ResourceStatus         `json:"status" gorm:"default:'draft';index"`
	Metadata    JSONMap                `json:"metadata" gorm:"type:jsonb"`
	Downloads   int                    `json:"downloads" gorm:"default:0"`
	Rating      float64                `json:"rating" gorm:"default:0"`
	Reviews     int                    `json:"reviews" gorm:"default:0"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	DeletedAt   gorm.DeletedAt         `json:"-" gorm:"index"`
}

// TableName 表名
func (Resource) TableName() string {
	return "marketplace_resources"
}

// BeforeCreate 创建前钩子
func (r *Resource) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

// Validate 验证资源
func (r *Resource) Validate() error {
	if r.Name == "" {
		return errors.New("name is required")
	}
	if r.AuthorID == "" {
		return errors.New("author_id is required")
	}
	if r.Type == "" {
		return errors.New("type is required")
	}
	return nil
}

// IncrementDownloads 增加下载数
func (r *Resource) IncrementDownloads() {
	r.Downloads++
}

// UpdateRating 更新评分
func (r *Resource) UpdateRating(newRating float64) {
	total := r.Rating*float64(r.Reviews) + newRating
	r.Reviews++
	r.Rating = total / float64(r.Reviews)
}

// IsFree 是否免费
func (r *Resource) IsFree() bool {
	return r.PriceModel == PriceModelFree || r.Price == 0
}

// GetMetadata 获取元数据
func (r *Resource) GetMetadata(key string) (interface{}, error) {
	if r.Metadata == nil {
		return nil, errors.New("metadata is nil")
	}
	val, exists := r.Metadata[key]
	if !exists {
		return nil, fmt.Errorf("key %s not found", key)
	}
	return val, nil
}

// SetMetadata 设置元数据
func (r *Resource) SetMetadata(key string, value interface{}) {
	if r.Metadata == nil {
		r.Metadata = make(JSONMap)
	}
	r.Metadata[key] = value
}

// AIModelMetadata AI模型元数据
type AIModelMetadata struct {
	Provider      string            `json:"provider"`
	ModelID       string            `json:"model_id"`
	ContextWindow int               `json:"context_window"`
	MaxTokens     int               `json:"max_tokens"`
	Pricing       ModelPricing      `json:"pricing"`
	Capabilities  []string          `json:"capabilities"`
	Endpoint      string            `json:"endpoint,omitempty"`
}

// ModelPricing 模型定价
type ModelPricing struct {
	InputPrice  float64 `json:"input_price_per_1k"`  // AIZC per 1K tokens
	OutputPrice float64 `json:"output_price_per_1k"` // AIZC per 1K tokens
}

// APIMetadata API元数据
type APIMetadata struct {
	Endpoint    string            `json:"endpoint"`
	Method      string            `json:"method"`
	Parameters  []APIParameter    `json:"parameters"`
	Responses   map[string]interface{} `json:"responses"`
	RateLimit   RateLimitConfig   `json:"rate_limit"`
}

// APIParameter API参数
type APIParameter struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	RequestsPerSecond int `json:"requests_per_second"`
	RequestsPerMinute int `json:"requests_per_minute"`
	RequestsPerDay    int `json:"requests_per_day"`
}

// MCPMetadata MCP元数据
type MCPMetadata struct {
	ServerName    string            `json:"server_name"`
	Command       string            `json:"command"`
	Args          []string          `json:"args"`
	Env           map[string]string `json:"env"`
	Tools         []MCPTool         `json:"tools"`
}

// MCPTool MCP工具
type MCPTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// SkillMetadata 技能元数据
type SkillMetadata struct {
	EntryPoint   string   `json:"entry_point"`
	Language     string   `json:"language"`
	Dependencies []string `json:"dependencies"`
	Tools        []string `json:"tools"`
	Sandbox      bool     `json:"sandbox"`
	Timeout      int      `json:"timeout"`
}

// TalentMetadata 人才元数据
type TalentMetadata struct {
	Skills      []string `json:"skills"`
	Experience  int      `json:"experience_years"`
	HourlyRate  float64  `json:"hourly_rate"`
	Availability string  `json:"availability"`
	Portfolio   []string `json:"portfolio"`
	Languages   []string `json:"languages"`
}

// StringArray 字符串数组类型
type StringArray []string

// Value 实现 driver.Valuer
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(a)
}

// Scan 实现 sql.Scanner
func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, a)
}

// JSONMap JSON Map类型
type JSONMap map[string]interface{}

// Value 实现 driver.Valuer
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

// Scan 实现 sql.Scanner
func (m *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*m = nil
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(bytes, m)
}

// Repository 资源仓储接口
type Repository interface {
	Create(ctx context.Context, resource *Resource) error
	GetByID(ctx context.Context, id string) (*Resource, error)
	GetByAuthor(ctx context.Context, authorID string) ([]*Resource, error)
	List(ctx context.Context, filter *Filter) ([]*Resource, error)
	Update(ctx context.Context, resource *Resource) error
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, query string, filter *Filter) ([]*Resource, error)
	IncrementDownloads(ctx context.Context, id string) error
	AddReview(ctx context.Context, id string, rating float64) error
}

// Filter 资源过滤条件
type Filter struct {
	Type       ResourceType
	Category   string
	AuthorID   string
	Status     ResourceStatus
	Tags       []string
	MinPrice   *float64
	MaxPrice   *float64
	SortBy     string
	SortOrder  string
	Page       int
	PageSize   int
}

// DefaultFilter 默认过滤条件
func DefaultFilter() *Filter {
	return &Filter{
		Status:    StatusActive,
		SortBy:    "created_at",
		SortOrder: "desc",
		Page:      1,
		PageSize:  20,
	}
}

// Offset 计算偏移量
func (f *Filter) Offset() int {
	return (f.Page - 1) * f.PageSize
}

// Limit 获取限制数
func (f *Filter) Limit() int {
	if f.PageSize <= 0 {
		return 20
	}
	if f.PageSize > 100 {
		return 100
	}
	return f.PageSize
}
