// Package types provides shared types for the marketing module
package types

import (
	"time"

	"github.com/google/uuid"
)

// ContentType 内容类型
type ContentType string

const (
	ContentTypeCopy   ContentType = "copy"   // 文案
	ContentTypePoster ContentType = "poster" // 海报
	ContentTypeVideo  ContentType = "video"  // 视频
	ContentTypeEmail  ContentType = "email"  // 邮件
)

// ContentStatus 内容状态
type ContentStatus string

const (
	ContentStatusDraft     ContentStatus = "draft"
	ContentStatusPublished ContentStatus = "published"
	ContentStatusArchived  ContentStatus = "archived"
)

// MarketingContent 营销内容
type MarketingContent struct {
	ID          uuid.UUID       `json:"id" db:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID   uuid.UUID       `json:"project_id" db:"project_id" gorm:"index"`
	Type        ContentType     `json:"type" db:"type"`
	Title       string          `json:"title" db:"title"`
	Content     string          `json:"content" db:"content"`
	MediaURL    string          `json:"media_url" db:"media_url"`
	TemplateID  *uuid.UUID      `json:"template_id,omitempty" db:"template_id"`
	Status      ContentStatus   `json:"status" db:"status"`
	Metadata    ContentMetadata `json:"metadata" db:"metadata" gorm:"type:jsonb"`
	CreatedBy   uuid.UUID       `json:"created_by" db:"created_by"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// ContentMetadata 内容元数据
type ContentMetadata struct {
	WordCount   int      `json:"word_count,omitempty"`
	Tone        string   `json:"tone,omitempty"`
	Target      string   `json:"target,omitempty"`
	Keywords    []string `json:"keywords,omitempty"`
	GeneratedBy string   `json:"generated_by,omitempty"` // AI 模型名称
}

// ContentTemplate 内容模板
type ContentTemplate struct {
	ID          uuid.UUID   `json:"id" db:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string      `json:"name" db:"name"`
	Type        ContentType `json:"type" db:"type"`
	Description string      `json:"description" db:"description"`
	Structure   string      `json:"structure" db:"structure"` // 模板结构 JSON
	Example     string      `json:"example" db:"example"`
	Tags        []string    `json:"tags" db:"tags" gorm:"type:text[]"`
	IsPublic    bool        `json:"is_public" db:"is_public"`
	CreatedBy   uuid.UUID   `json:"created_by" db:"created_by"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// SocialPlatform 社交媒体平台
type SocialPlatform string

const (
	PlatformTwitter  SocialPlatform = "twitter"
	PlatformDiscord  SocialPlatform = "discord"
	PlatformTelegram SocialPlatform = "telegram"
	PlatformReddit   SocialPlatform = "reddit"
	PlatformLinkedIn SocialPlatform = "linkedin"
)

// ScheduledPost 排期发布
type ScheduledPost struct {
	ID             uuid.UUID        `json:"id" db:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID      uuid.UUID        `json:"project_id" db:"project_id" gorm:"index"`
	ContentID      *uuid.UUID       `json:"content_id,omitempty" db:"content_id"`
	Content        string           `json:"content" db:"content"`
	Platforms      []SocialPlatform `json:"platforms" db:"platforms" gorm:"type:text[]"`
	ScheduledAt    time.Time        `json:"scheduled_at" db:"scheduled_at"`
	PublishedAt    *time.Time       `json:"published_at,omitempty" db:"published_at"`
	Status         PostStatus       `json:"status" db:"status"`
	JobID          string           `json:"job_id,omitempty" db:"job_id"`
	ErrorMessage   string           `json:"error_message,omitempty" db:"error_message"`
	PlatformIDs    map[string]string `json:"platform_ids,omitempty" db:"platform_ids" gorm:"type:jsonb"` // 各平台发布ID
	CreatedAt      time.Time        `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time        `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// PostStatus 发布状态
type PostStatus string

const (
	PostStatusPending   PostStatus = "pending"
	PostStatusPublished PostStatus = "published"
	PostStatusFailed    PostStatus = "failed"
	PostStatusCancelled PostStatus = "cancelled"
)

// SocialAccount 社交媒体账号
type SocialAccount struct {
	ID           uuid.UUID      `json:"id" db:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID    uuid.UUID      `json:"project_id" db:"project_id" gorm:"index"`
	Platform     SocialPlatform `json:"platform" db:"platform"`
	AccountName  string         `json:"account_name" db:"account_name"`
	AccountID    string         `json:"account_id" db:"account_id"`
	AccessToken  string         `json:"-" db:"access_token"` // 敏感信息不序列化
	RefreshToken string         `json:"-" db:"refresh_token"`
	TokenExpiry  time.Time      `json:"token_expiry" db:"token_expiry"`
	Status       AccountStatus  `json:"status" db:"status"`
	Followers    int            `json:"followers" db:"followers"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time      `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// AccountStatus 账号状态
type AccountStatus string

const (
	AccountStatusActive   AccountStatus = "active"
	AccountStatusInactive AccountStatus = "inactive"
	AccountStatusExpired  AccountStatus = "expired"
)

// AdCampaign 广告活动
type AdCampaign struct {
	ID          uuid.UUID       `json:"id" db:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID   uuid.UUID       `json:"project_id" db:"project_id" gorm:"index"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Platform    AdPlatform      `json:"platform" db:"platform"`
	Budget      float64         `json:"budget" db:"budget"`
	DailyBudget float64         `json:"daily_budget" db:"daily_budget"`
	Spent       float64         `json:"spent" db:"spent"`
	StartDate   time.Time       `json:"start_date" db:"start_date"`
	EndDate     *time.Time      `json:"end_date,omitempty" db:"end_date"`
	Targeting   AdTargeting     `json:"targeting" db:"targeting" gorm:"type:jsonb"`
	Creatives   []AdCreative    `json:"creatives" db:"creatives" gorm:"type:jsonb"`
	Status      CampaignStatus  `json:"status" db:"status"`
	ExternalID  string          `json:"external_id,omitempty" db:"external_id"` // 外部平台广告ID
	Metrics     CampaignMetrics `json:"metrics,omitempty" db:"metrics" gorm:"type:jsonb"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// AdPlatform 广告平台
type AdPlatform string

const (
	AdPlatformGoogle   AdPlatform = "google"
	AdPlatformFacebook AdPlatform = "facebook"
	AdPlatformTwitter  AdPlatform = "twitter"
	AdPlatformLinkedIn AdPlatform = "linkedin"
)

// CampaignStatus 广告活动状态
type CampaignStatus string

const (
	CampaignStatusDraft     CampaignStatus = "draft"
	CampaignStatusActive    CampaignStatus = "active"
	CampaignStatusPaused    CampaignStatus = "paused"
	CampaignStatusCompleted CampaignStatus = "completed"
)

// AdTargeting 广告定向
type AdTargeting struct {
	AgeMin         int      `json:"age_min,omitempty"`
	AgeMax         int      `json:"age_max,omitempty"`
	Gender         string   `json:"gender,omitempty"` // male, female, all
	Locations      []string `json:"locations,omitempty"`
	Interests      []string `json:"interests,omitempty"`
	Languages      []string `json:"languages,omitempty"`
	CustomAudience string   `json:"custom_audience,omitempty"`
}

// AdCreative 广告创意
type AdCreative struct {
	ID          string `json:"id"`
	Type        string `json:"type"` // image, video, carousel
	Headline    string `json:"headline"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url,omitempty"`
	VideoURL    string `json:"video_url,omitempty"`
	CTAText     string `json:"cta_text"`
	LandingURL  string `json:"landing_url"`
}

// CampaignMetrics 广告指标
type CampaignMetrics struct {
	Impressions       int     `json:"impressions"`
	Clicks            int     `json:"clicks"`
	CTR               float64 `json:"ctr"`
	Conversions       int     `json:"conversions"`
	CVR               float64 `json:"cvr"`
	CostPerClick      float64 `json:"cost_per_click"`
	CostPerConversion float64 `json:"cost_per_conversion"`
	ROAS              float64 `json:"roas"` // Return on Ad Spend
}

// AudienceSegment 受众群体
type AudienceSegment struct {
	ID           uuid.UUID            `json:"id" db:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID    uuid.UUID            `json:"project_id" db:"project_id" gorm:"index"`
	Name         string               `json:"name" db:"name"`
	Description  string               `json:"description" db:"description"`
	Size         int                  `json:"size" db:"size"`
	MatchRate    float64              `json:"match_rate" db:"match_rate"`
	Demographics AudienceDemographics `json:"demographics" db:"demographics" gorm:"type:jsonb"`
	Source       string               `json:"source" db:"source"` // ai_generated, manual, imported
	Tags         []string             `json:"tags" db:"tags" gorm:"type:text[]"`
	CreatedAt    time.Time            `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time            `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// AudienceDemographics 受众人口统计
type AudienceDemographics struct {
	AgeRange  string   `json:"age_range,omitempty"`
	Gender    string   `json:"gender,omitempty"`
	Location  string   `json:"location,omitempty"`
	Interests []string `json:"interests,omitempty"`
	Income    string   `json:"income,omitempty"`
	Education string   `json:"education,omitempty"`
}

// CRMContact CRM联系人
type CRMContact struct {
	ID           uuid.UUID              `json:"id" db:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ProjectID    uuid.UUID              `json:"project_id" db:"project_id" gorm:"index"`
	Email        string                 `json:"email" db:"email"`
	Phone        string                 `json:"phone,omitempty" db:"phone"`
	FirstName    string                 `json:"first_name" db:"first_name"`
	LastName     string                 `json:"last_name" db:"last_name"`
	Company      string                 `json:"company,omitempty" db:"company"`
	Title        string                 `json:"title,omitempty" db:"title"`
	Source       string                 `json:"source" db:"source"` // lead_source
	Status       ContactStatus          `json:"status" db:"status"`
	Score        int                    `json:"score" db:"score"` // 线索评分
	Tags         []string               `json:"tags" db:"tags" gorm:"type:text[]"`
	CustomFields map[string]interface{} `json:"custom_fields,omitempty" db:"custom_fields" gorm:"type:jsonb"`
	LastContactAt *time.Time            `json:"last_contact_at,omitempty" db:"last_contact_at"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at" gorm:"autoUpdateTime"`
}

// ContactStatus 联系人状态
type ContactStatus string

const (
	ContactStatusLead      ContactStatus = "lead"
	ContactStatusQualified ContactStatus = "qualified"
	ContactStatusCustomer  ContactStatus = "customer"
	ContactStatusChurned   ContactStatus = "churned"
)

// MarketingEvent 营销事件 (用于分析)
type MarketingEvent struct {
	EventID   uuid.UUID `json:"event_id" db:"event_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	ProjectID uuid.UUID `json:"project_id" db:"project_id"`
	EventType string    `json:"event_type" db:"event_type"` // impression, click, signup, purchase
	Platform  string    `json:"platform" db:"platform"`
	CampaignID *uuid.UUID `json:"campaign_id,omitempty" db:"campaign_id"`
	Metadata  string    `json:"metadata" db:"metadata"` // JSON
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
}

// TableName 返回营销事件表名 (ClickHouse)
func (MarketingEvent) TableName() string {
	return "marketing_events"
}

// FunnelStep 漏斗步骤
type FunnelStep struct {
	Step           string  `json:"step"`
	Users          int     `json:"users"`
	ConversionRate float64 `json:"conversion_rate"`
	DropOffRate    float64 `json:"drop_off_rate"`
}

// DashboardStats 仪表板统计
type DashboardStats struct {
	TotalCampaigns   int     `json:"total_campaigns"`
	ActiveCampaigns  int     `json:"active_campaigns"`
	TotalBudget      float64 `json:"total_budget"`
	TotalSpent       float64 `json:"total_spent"`
	TotalImpressions int     `json:"total_impressions"`
	TotalClicks      int     `json:"total_clicks"`
	AvgCTR           float64 `json:"avg_ctr"`
	TotalConversions int     `json:"total_conversions"`
	AvgCVR           float64 `json:"avg_cvr"`
	TotalRevenue     float64 `json:"total_revenue"`
	ROAS             float64 `json:"roas"`
}

// GenerateCopyRequest AI生成文案请求
type GenerateCopyRequest struct {
	ProductName    string     `json:"product_name" binding:"required"`
	ProductType    string     `json:"product_type" binding:"required"`
	TargetAudience string     `json:"target_audience" binding:"required"`
	Goal           string     `json:"goal" binding:"required"`
	Tone           string     `json:"tone"` // professional, casual, humorous, etc.
	MaxWords       int        `json:"max_words"`
	Keywords       []string   `json:"keywords,omitempty"`
	TemplateID     *uuid.UUID `json:"template_id,omitempty"`
}

// GenerateCopyResponse AI生成文案响应
type GenerateCopyResponse struct {
	Content string `json:"content"`
	Tokens  int    `json:"tokens"`
}

// GeneratePosterRequest AI生成海报请求
type GeneratePosterRequest struct {
	ProductName    string     `json:"product_name" binding:"required"`
	ProductType    string     `json:"product_type" binding:"required"`
	TargetAudience string     `json:"target_audience" binding:"required"`
	Style          string     `json:"style"` // modern, minimalist, vibrant, etc.
	TemplateID     *uuid.UUID `json:"template_id,omitempty"`
}

// GeneratePosterResponse AI生成海报响应
type GeneratePosterResponse struct {
	PosterURL string `json:"poster_url"`
	Copy      string `json:"copy"`
}
