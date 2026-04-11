// Package models provides marketplace data models
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ResourceType represents the type of marketplace resource
type ResourceType string

const (
	// Recipe - workflow template
	ResourceTypeRecipe ResourceType = "recipe"
	// MCP - Model Context Protocol server
	ResourceTypeMCP ResourceType = "mcp"
	// API - third party API wrapper
	ResourceTypeAPI ResourceType = "api"
	// Skill - reusable code snippet
	ResourceTypeSkill ResourceType = "skill"
	// CLI - command line tool
	ResourceTypeCLI ResourceType = "cli"
	// AIModel - AI model
	ResourceTypeAIModel ResourceType = "ai-model"
	// Talent - freelancer profile
	ResourceTypeTalent ResourceType = "talent"
)

// ResourceStatus represents the status of a resource
type ResourceStatus string

const (
	// Draft - resource is in draft
	ResourceStatusDraft ResourceStatus = "draft"
	// Pending - resource is pending review
	ResourceStatusPending ResourceStatus = "pending"
	// Approved - resource is approved
	ResourceStatusApproved ResourceStatus = "approved"
	// Rejected - resource is rejected
	ResourceStatusRejected ResourceStatus = "rejected"
	// Suspended - resource is suspended
	ResourceStatusSuspended ResourceStatus = "suspended"
)

// PriceModel represents the pricing model of a resource
type PriceModel string

const (
	// PriceModelFree - free resource
	PriceModelFree PriceModel = "free"
	// PriceModelOneTime - one-time purchase
	PriceModelOneTime PriceModel = "one_time"
	// PriceModelSubscription - subscription based
	PriceModelSubscription PriceModel = "subscription"
	// PriceModelUsage - usage based
	PriceModelUsage PriceModel = "usage"
)

// Resource represents a marketplace resource
// It is the unified model for all marketplace items (Recipe, MCP, API, Skill, CLI)
type Resource struct {
	ID              string                 `json:"id" gorm:"primaryKey;type:uuid"`
	Type            ResourceType           `json:"type" gorm:"index;not null"`
	Name            string                 `json:"name" gorm:"not null;index"`
	Slug            string                 `json:"slug" gorm:"uniqueIndex;not null"`
	Description     string                 `json:"description" gorm:"type:text"`
	ShortDesc       string                 `json:"short_desc" gorm:"size:200"`
	OwnerID         string                 `json:"owner_id" gorm:"index;not null"`
	OwnerName       string                 `json:"owner_name"`
	OwnerAvatar     string                 `json:"owner_avatar"`

	// Pricing - all in AIZC (smallest unit, 1 AIZC = 1000000 units)
	PriceModel    PriceModel `json:"price_model" gorm:"default:free"`
	Price         int64      `json:"price"`          // One-time price
	MonthlyPrice  int64      `json:"monthly_price"`  // Monthly subscription
	YearlyPrice   int64      `json:"yearly_price"`   // Yearly subscription
	UsagePrice    int64      `json:"usage_price"`    // Per usage price

	// Statistics
	Downloads     int64   `json:"downloads" gorm:"default:0"`
	Views         int64   `json:"views" gorm:"default:0"`
	Rating        float64 `json:"rating" gorm:"default:0"`
	ReviewCount   int     `json:"review_count" gorm:"default:0"`

	// Version management
	LatestVersion string `json:"latest_version"`
	VersionCount  int    `json:"version_count" gorm:"default:0"`

	// Status
	Status        ResourceStatus `json:"status" gorm:"default:draft;index"`
	StatusReason  string         `json:"status_reason"`
	ReviewedAt    *time.Time     `json:"reviewed_at"`
	ReviewedBy    string         `json:"reviewed_by"`

	// Content
	Content       json.RawMessage `json:"content" gorm:"type:jsonb"`      // Type-specific content
	Metadata      json.RawMessage `json:"metadata" gorm:"type:jsonb"`     // Additional metadata
	Tags          []string        `json:"tags" gorm:"serializer:json"`
	Categories    []string        `json:"categories" gorm:"serializer:json"`

	// Media
	IconURL       string   `json:"icon_url"`
	CoverURL      string   `json:"cover_url"`
	Screenshots   []string `json:"screenshots" gorm:"serializer:json"`
	DemoURL       string   `json:"demo_url"`
	DocsURL       string   `json:"docs_url"`

	// Access control
	IsPublic      bool   `json:"is_public" gorm:"default:true"`
	IsFeatured    bool   `json:"is_featured" gorm:"default:false"`
	FeaturedAt    *time.Time `json:"featured_at"`
	IsVerified    bool   `json:"is_verified" gorm:"default:false"`
	VerifiedAt    *time.Time `json:"verified_at"`

	// Security
	SecurityReportID string `json:"security_report_id"`
	SecurityScore    int    `json:"security_score" gorm:"default:0"`

	// Timestamps
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty" gorm:"index"`
	PublishedAt   *time.Time `json:"published_at"`

	// Relationships
	Versions      []ResourceVersion `json:"versions,omitempty" gorm:"foreignKey:ResourceID"`
	Reviews       []Review          `json:"reviews,omitempty" gorm:"foreignKey:ResourceID"`
}

// TableName returns the database table name for Resource
func (Resource) TableName() string {
	return "marketplace_resources"
}

// NewResource creates a new resource with generated ID and slug
func NewResource(name string, resourceType ResourceType, ownerID string) (*Resource, error) {
	if name == "" {
		return nil, errors.New("resource name is required")
	}
	if ownerID == "" {
		return nil, errors.New("owner ID is required")
	}

	now := time.Now()
	return &Resource{
		ID:        uuid.New().String(),
		Type:      resourceType,
		Name:      name,
		Slug:      generateSlug(name),
		OwnerID:   ownerID,
		Status:    ResourceStatusDraft,
		PriceModel: PriceModelFree,
		Tags:      make([]string, 0),
		Categories: make([]string, 0),
		Screenshots: make([]string, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// generateSlug generates a URL-friendly slug from the name
func generateSlug(name string) string {
	// Simple slug generation - in production, use a proper library
	slug := ""
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			slug += string(r)
		case r >= 'A' && r <= 'Z':
			slug += string(r - 'A' + 'a')
		case r == ' ', r == '-', r == '_':
			slug += "-"
		}
	}
	return slug + "-" + uuid.New().String()[:8]
}

// Validate validates the resource
func (r *Resource) Validate() error {
	if r.Name == "" {
		return errors.New("resource name is required")
	}
	if r.OwnerID == "" {
		return errors.New("owner ID is required")
	}
	if r.Type == "" {
		return errors.New("resource type is required")
	}

	switch r.PriceModel {
	case PriceModelFree, PriceModelOneTime, PriceModelSubscription, PriceModelUsage:
		// Valid
	default:
		return fmt.Errorf("invalid price model: %s", r.PriceModel)
	}

	if r.PriceModel == PriceModelOneTime && r.Price < 0 {
		return errors.New("price cannot be negative")
	}

	return nil
}

// IsPublished returns true if the resource is published
func (r *Resource) IsPublished() bool {
	return r.Status == ResourceStatusApproved && r.PublishedAt != nil
}

// CanBePurchased returns true if the resource can be purchased
func (r *Resource) CanBePurchased() bool {
	if r.Status != ResourceStatusApproved {
		return false
	}
	if r.PriceModel == PriceModelFree {
		return false
	}
	return true
}

// UpdateRating updates the resource rating based on new review
func (r *Resource) UpdateRating(newRating int) {
	totalRating := r.Rating * float64(r.ReviewCount)
	r.ReviewCount++
	r.Rating = (totalRating + float64(newRating)) / float64(r.ReviewCount)
}

// GetEffectivePrice returns the effective price for a given purchase type
func (r *Resource) GetEffectivePrice(purchaseType string) int64 {
	switch purchaseType {
	case "monthly":
		return r.MonthlyPrice
	case "yearly":
		return r.YearlyPrice
	case "one_time":
		return r.Price
	default:
		return r.Price
	}
}

// ResourceAccess represents a user's access to a resource
type ResourceAccess struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid"`
	UserID       string    `json:"user_id" gorm:"index:idx_access_user_resource,unique;not null"`
	ResourceID   string    `json:"resource_id" gorm:"index:idx_access_user_resource,unique;not null"`
	AccessType   string    `json:"access_type"` // purchase, subscription, granted
	PurchaseType string    `json:"purchase_type"` // one_time, monthly, yearly
	ExpiresAt    *time.Time `json:"expires_at"`   // For subscriptions
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	// Relationships
	Resource     *Resource  `json:"resource,omitempty" gorm:"foreignKey:ResourceID"`
}

// TableName returns the database table name for ResourceAccess
func (ResourceAccess) TableName() string {
	return "marketplace_resource_access"
}

// IsValid returns true if the access is still valid
func (a *ResourceAccess) IsValid() bool {
	if a.ExpiresAt == nil {
		return true
	}
	return time.Now().Before(*a.ExpiresAt)
}

// ResourceFavorite represents a user's favorite resource
type ResourceFavorite struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid"`
	UserID     string    `json:"user_id" gorm:"index:idx_fav_user_resource,unique;not null"`
	ResourceID string    `json:"resource_id" gorm:"index:idx_fav_user_resource,unique;not null"`
	CreatedAt  time.Time `json:"created_at"`

	// Relationships
	Resource   *Resource `json:"resource,omitempty" gorm:"foreignKey:ResourceID"`
}

// TableName returns the database table name for ResourceFavorite
func (ResourceFavorite) TableName() string {
	return "marketplace_resource_favorites"
}

// BeforeCreate hook is called before creating a resource
func (r *Resource) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	if r.Slug == "" {
		r.Slug = generateSlug(r.Name)
	}
	return nil
}

// ResourceContent represents the type-specific content of a resource
// This is stored as JSON in the Content field
type ResourceContent struct {
	// Common fields
	EntryPoint  string                 `json:"entry_point,omitempty"`
	Dependencies []string              `json:"dependencies,omitempty"`

	// Recipe specific
	WorkflowID  string                 `json:"workflow_id,omitempty"`
	NodeCount   int                    `json:"node_count,omitempty"`

	// MCP specific
	MCPServerURL string                `json:"mcp_server_url,omitempty"`
	MCPTools    []MCPTool              `json:"mcp_tools,omitempty"`

	// API specific
	APIEndpoint string                 `json:"api_endpoint,omitempty"`
	APIMethod   string                 `json:"api_method,omitempty"`
	APIHeaders  map[string]string      `json:"api_headers,omitempty"`

	// Skill specific
	SkillCode   string                 `json:"skill_code,omitempty"`
	SkillLanguage string               `json:"skill_language,omitempty"`
	SkillTests  []string               `json:"skill_tests,omitempty"`

	// CLI specific
	CLICommand  string                 `json:"cli_command,omitempty"`
	CLIInstallCmd string              `json:"cli_install_cmd,omitempty"`

	// AI Model specific
	ModelProvider string               `json:"model_provider,omitempty"`
	ModelID       string               `json:"model_id,omitempty"`
	ContextWindow int                  `json:"context_window,omitempty"`

	// Talent specific
	Skills      []string               `json:"skills,omitempty"`
	Experience  string                 `json:"experience,omitempty"`
	HourlyRate  int64                  `json:"hourly_rate,omitempty"`
}

// MCPTool represents an MCP tool definition
type MCPTool struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// ToJSON converts ResourceContent to JSON bytes
func (c *ResourceContent) ToJSON() json.RawMessage {
	data, _ := json.Marshal(c)
	return data
}

// ResourceContentFromJSON parses JSON bytes to ResourceContent
func ResourceContentFromJSON(data json.RawMessage) (*ResourceContent, error) {
	var content ResourceContent
	if err := json.Unmarshal(data, &content); err != nil {
		return nil, err
	}
	return &content, nil
}

// ResourceStats represents resource statistics
type ResourceStats struct {
	ResourceID     string    `json:"resource_id" gorm:"primaryKey"`
	DailyDownloads int64     `json:"daily_downloads" gorm:"default:0"`
	WeeklyDownloads int64    `json:"weekly_downloads" gorm:"default:0"`
	MonthlyDownloads int64   `json:"monthly_downloads" gorm:"default:0"`
	DailyViews     int64     `json:"daily_views" gorm:"default:0"`
	Revenue        int64     `json:"revenue" gorm:"default:0"` // Total revenue in AIZC
	LastCalculatedAt time.Time `json:"last_calculated_at"`
}

// TableName returns the database table name for ResourceStats
func (ResourceStats) TableName() string {
	return "marketplace_resource_stats"
}
