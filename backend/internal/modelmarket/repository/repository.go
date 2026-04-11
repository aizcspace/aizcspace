// Package repository provides data access for model market
package repository

import (
	"context"

	"gaas-platform/backend/internal/modelmarket/models"
)

// ModelRepository defines data access for AI models
type ModelRepository interface {
	// Model CRUD
	CreateModel(ctx context.Context, model *models.AIModel) error
	GetModel(ctx context.Context, id string) (*models.AIModel, error)
	GetModelByName(ctx context.Context, name string, provider models.ModelProvider) (*models.AIModel, error)
	UpdateModel(ctx context.Context, model *models.AIModel) error
	DeleteModel(ctx context.Context, id string) error
	ListModels(ctx context.Context, ownerID string, ownership models.ModelOwnership, visibility models.Visibility, status models.ModelStatus, page, pageSize int) ([]*models.AIModel, int64, error)

	// Query methods
	GetUserModels(ctx context.Context, userID string) ([]*models.AIModel, error)
	GetSharedModels(ctx context.Context, modelName string) ([]*models.AIModel, error)
	GetPlatformModels(ctx context.Context) ([]*models.AIModel, error)
	GetModelsByProvider(ctx context.Context, provider models.ModelProvider) ([]*models.AIModel, error)
	GetOnlineModels(ctx context.Context) ([]*models.AIModel, error)

	// Usage
	IncrementUsage(ctx context.Context, modelID string, calls int, tokens int) error

	// Miner model submissions
	CreateMinerSubmission(ctx context.Context, submission *models.MinerModelSubmission) error
	GetMinerSubmission(ctx context.Context, id string) (*models.MinerModelSubmission, error)
	UpdateMinerSubmission(ctx context.Context, submission *models.MinerModelSubmission) error
	ListMinerSubmissions(ctx context.Context, status string, page, pageSize int) ([]*models.MinerModelSubmission, int64, error)
}

// UserAPIKeyRepository defines data access for user API keys
type UserAPIKeyRepository interface {
	Create(ctx context.Context, key *models.UserAPIKey) error
	Get(ctx context.Context, id string) (*models.UserAPIKey, error)
	GetByUserID(ctx context.Context, userID string) ([]*models.UserAPIKey, error)
	GetActiveByUserAndProvider(ctx context.Context, userID string, provider models.ModelProvider) (*models.UserAPIKey, error)
	Update(ctx context.Context, key *models.UserAPIKey) error
	Delete(ctx context.Context, id string) error
	IncrementUsage(ctx context.Context, id string, calls int, spent float64) error
}

// UsageRepository defines data access for usage records
type UsageRepository interface {
	Create(ctx context.Context, record *models.ModelUsageRecord) error
	GetByID(ctx context.Context, id string) (*models.ModelUsageRecord, error)
	ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error)
	ListByModel(ctx context.Context, modelID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error)
	ListByCaller(ctx context.Context, callerID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error)
	GetDailyUsage(ctx context.Context, modelID, userID string, date string) (*DailyUsage, error)
	GetMonthlyUsage(ctx context.Context, userID, period string) ([]*MonthlyUsageItem, error)
}

// DailyUsage represents daily usage summary
type DailyUsage struct {
	Date       string  `json:"date"`
	TotalCalls int     `json:"total_calls"`
	TotalTokens int64  `json:"total_tokens"`
	TotalCost  float64 `json:"total_cost"`
}

// MonthlyUsageItem represents monthly usage per model
type MonthlyUsageItem struct {
	ModelID     string  `json:"model_id"`
	ModelName   string  `json:"model_name"`
	TotalCalls  int     `json:"total_calls"`
	TotalTokens int64   `json:"total_tokens"`
	TotalCost   float64 `json:"total_cost"`
}

// PriceTierRepository defines data access for price tiers
type PriceTierRepository interface {
	Create(ctx context.Context, tier *models.PriceTier) error
	Get(ctx context.Context, id string) (*models.PriceTier, error)
	GetByModel(ctx context.Context, modelID string) ([]*models.PriceTier, error)
	GetDefault(ctx context.Context, modelID string) (*models.PriceTier, error)
	GetForQuantity(ctx context.Context, modelID string, quantity int) (*models.PriceTier, error)
	Update(ctx context.Context, tier *models.PriceTier) error
	Delete(ctx context.Context, id string) error
}

// EarningRepository defines data access for earning records
type EarningRepository interface {
	Create(ctx context.Context, record *models.EarningRecord) error
	GetByID(ctx context.Context, id string) (*models.EarningRecord, error)
	ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.EarningRecord, int64, error)
	ListByModel(ctx context.Context, modelID string, page, pageSize int) ([]*models.EarningRecord, int64, error)
	GetMonthlyEarnings(ctx context.Context, userID, period string) (*MonthlyEarnings, error)
	GetTotalEarnings(ctx context.Context, userID string) (*TotalEarnings, error)
}

// MonthlyEarnings represents monthly earnings summary
type MonthlyEarnings struct {
	Period        string  `json:"period"`
	GrossEarnings float64 `json:"gross_earnings"`
	PlatformFees float64 `json:"platform_fees"`
	NetEarnings   float64 `json:"net_earnings"`
	TotalCalls    int     `json:"total_calls"`
	TotalTokens   int64   `json:"total_tokens"`
}

// TotalEarnings represents total earnings summary
type TotalEarnings struct {
	TotalEarned    float64 `json:"total_earned"`
	TotalWithdrawn float64 `json:"total_withdrawn"`
	Balance        float64 `json:"balance"`
}
