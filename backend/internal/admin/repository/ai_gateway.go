// Package repository provides data access layer for AI Gateway management
package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/admin/types"
	"gorm.io/gorm"
)

// AIGatewayRepository defines AI Gateway data access interface
type AIGatewayRepository interface {
	// API Key management
	ListAPIKeys(ctx context.Context, filters APIKeyFilters, offset, limit int) ([]types.APIKey, int64, error)
	GetAPIKeyByID(ctx context.Context, id string) (*types.APIKey, error)
	GetAPIKeyByHash(ctx context.Context, hash string) (*types.APIKey, error)
	UpdateAPIKeyStatus(ctx context.Context, id string, status string) error
	UpdateAPIKey(ctx context.Context, key *types.APIKey) error
	DeleteAPIKey(ctx context.Context, id string) error

	// Statistics
	GetAIGatewayStats(ctx context.Context, period string) (*types.AIGatewayStats, error)
	GetModelUsage(ctx context.Context, startTime, endTime time.Time) ([]types.ModelUsage, error)
	GetUserAIGatewayUsage(ctx context.Context, limit int) ([]types.UserAIGatewayUsage, error)

	// Logs
	ListAIGatewayLogs(ctx context.Context, filters LogFilters, offset, limit int) ([]types.AIGatewayLog, int64, error)
	GetAIGatewayLogByID(ctx context.Context, id string) (*types.AIGatewayLog, error)

	// Provider management
	ListProviders(ctx context.Context) ([]types.AIProvider, error)
	GetProviderByID(ctx context.Context, id string) (*types.AIProvider, error)
	UpdateProviderStatus(ctx context.Context, id string, status string) error
}

// APIKeyFilters contains filters for API key queries
type APIKeyFilters struct {
	UserID         string
	OrganizationID string
	Status         string
	Search         string
}

// LogFilters contains filters for log queries
type LogFilters struct {
	APIKeyID   string
	UserID     string
	Model      string
	Provider   string
	Status     string
	StartTime  *time.Time
	EndTime    *time.Time
}

// GormAIGatewayRepository implements AIGatewayRepository using GORM
type GormAIGatewayRepository struct {
	db *gorm.DB
}

// NewGormAIGatewayRepository creates a new GORM AI Gateway repository
func NewGormAIGatewayRepository(db *gorm.DB) AIGatewayRepository {
	return &GormAIGatewayRepository{db: db}
}

// ListAPIKeys lists API keys with filters and pagination
func (r *GormAIGatewayRepository) ListAPIKeys(ctx context.Context, filters APIKeyFilters, offset, limit int) ([]types.APIKey, int64, error) {
	var keys []types.APIKey
	var total int64

	query := r.db.Model(&types.APIKey{})

	if filters.UserID != "" {
		query = query.Where("user_id = ?", filters.UserID)
	}
	if filters.OrganizationID != "" {
		query = query.Where("organization_id = ?", filters.OrganizationID)
	}
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.Search != "" {
		query = query.Where("name LIKE ? OR description LIKE ? OR prefix LIKE ?",
			"%"+filters.Search+"%", "%"+filters.Search+"%", "%"+filters.Search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count API keys: %w", err)
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&keys).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list API keys: %w", err)
	}

	return keys, total, nil
}

// GetAPIKeyByID retrieves an API key by ID
func (r *GormAIGatewayRepository) GetAPIKeyByID(ctx context.Context, id string) (*types.APIKey, error) {
	var key types.APIKey
	if err := r.db.First(&key, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}
	return &key, nil
}

// GetAPIKeyByHash retrieves an API key by its hash
func (r *GormAIGatewayRepository) GetAPIKeyByHash(ctx context.Context, hash string) (*types.APIKey, error) {
	var key types.APIKey
	if err := r.db.First(&key, "key_hash = ?", hash).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get API key by hash: %w", err)
	}
	return &key, nil
}

// UpdateAPIKeyStatus updates the status of an API key
func (r *GormAIGatewayRepository) UpdateAPIKeyStatus(ctx context.Context, id string, status string) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	if status == "revoked" {
		updates["revoked_at"] = time.Now()
	}

	if err := r.db.Model(&types.APIKey{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update API key status: %w", err)
	}
	return nil
}

// UpdateAPIKey updates an API key
func (r *GormAIGatewayRepository) UpdateAPIKey(ctx context.Context, key *types.APIKey) error {
	key.UpdatedAt = time.Now()
	if err := r.db.Save(key).Error; err != nil {
		return fmt.Errorf("failed to update API key: %w", err)
	}
	return nil
}

// DeleteAPIKey deletes an API key
func (r *GormAIGatewayRepository) DeleteAPIKey(ctx context.Context, id string) error {
	if err := r.db.Delete(&types.APIKey{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete API key: %w", err)
	}
	return nil
}

// GetAIGatewayStats gets AI Gateway statistics for a period
func (r *GormAIGatewayRepository) GetAIGatewayStats(ctx context.Context, period string) (*types.AIGatewayStats, error) {
	var startTime time.Time
	switch period {
	case "today":
		startTime = time.Now().Truncate(24 * time.Hour)
	case "week":
		startTime = time.Now().AddDate(0, 0, -7)
	case "month":
		startTime = time.Now().AddDate(0, -1, 0)
	default:
		startTime = time.Now().AddDate(0, 0, -1)
	}

	var stats types.AIGatewayStats
	stats.Period = period

	// Get total requests
	if err := r.db.Model(&types.AIGatewayLog{}).
		Where("created_at >= ?", startTime).
		Count(&stats.TotalRequests).Error; err != nil {
		return nil, fmt.Errorf("failed to get total requests: %w", err)
	}

	// Get token usage
	var tokenStats struct {
		PromptTokens     int64
		CompletionTokens int64
		TotalTokens      int64
	}
	if err := r.db.Model(&types.AIGatewayLog{}).
		Where("created_at >= ?", startTime).
		Select("COALESCE(SUM(prompt_tokens), 0) as prompt_tokens, COALESCE(SUM(completion_tokens), 0) as completion_tokens, COALESCE(SUM(total_tokens), 0) as total_tokens").
		Scan(&tokenStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get token stats: %w", err)
	}
	stats.PromptTokens = tokenStats.PromptTokens
	stats.CompletionTokens = tokenStats.CompletionTokens
	stats.TotalTokens = tokenStats.TotalTokens

	// Get active users
	if err := r.db.Model(&types.AIGatewayLog{}).
		Where("created_at >= ?", startTime).
		Select("COUNT(DISTINCT user_id)").
		Scan(&stats.ActiveUsers).Error; err != nil {
		return nil, fmt.Errorf("failed to get active users: %w", err)
	}

	// Get active keys
	var activeKeys int64
	if err := r.db.Model(&types.APIKey{}).
		Where("status = ? AND (expires_at IS NULL OR expires_at > ?)", "active", time.Now()).
		Count(&activeKeys).Error; err != nil {
		return nil, fmt.Errorf("failed to get active keys: %w", err)
	}
	stats.ActiveKeys = int(activeKeys)

	// Get average response time
	var avgLatency struct {
		AvgLatency float64
	}
	if err := r.db.Model(&types.AIGatewayLog{}).
		Where("created_at >= ? AND latency_ms > 0", startTime).
		Select("COALESCE(AVG(latency_ms), 0) as avg_latency").
		Scan(&avgLatency).Error; err != nil {
		return nil, fmt.Errorf("failed to get avg latency: %w", err)
	}
	stats.AvgResponseTime = avgLatency.AvgLatency

	// Get error rate
	var errorCount int64
	if err := r.db.Model(&types.AIGatewayLog{}).
		Where("created_at >= ? AND status = ?", startTime, "error").
		Count(&errorCount).Error; err != nil {
		return nil, fmt.Errorf("failed to get error count: %w", err)
	}
	if stats.TotalRequests > 0 {
		stats.ErrorRate = float64(errorCount) / float64(stats.TotalRequests)
	}

	return &stats, nil
}

// GetModelUsage gets usage statistics per model
func (r *GormAIGatewayRepository) GetModelUsage(ctx context.Context, startTime, endTime time.Time) ([]types.ModelUsage, error) {
	var results []struct {
		Model            string
		Provider         string
		TotalRequests    int64
		TotalTokens      int64
		AvgTokensPerReq  float64
	}

	if err := r.db.Model(&types.AIGatewayLog{}).
		Where("created_at >= ? AND created_at <= ?", startTime, endTime).
		Select("model, provider, COUNT(*) as total_requests, COALESCE(SUM(total_tokens), 0) as total_tokens, COALESCE(AVG(total_tokens), 0) as avg_tokens_per_req").
		Group("model, provider").
		Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to get model usage: %w", err)
	}

	usage := make([]types.ModelUsage, len(results))
	for i, r := range results {
		usage[i] = types.ModelUsage{
			ModelID:         r.Model,
			ModelName:       r.Model,
			Provider:        r.Provider,
			TotalRequests:   r.TotalRequests,
			TotalTokens:     r.TotalTokens,
			AvgTokensPerReq: r.AvgTokensPerReq,
			CostEstimate:    calculateCostEstimate(r.Model, r.TotalTokens),
		}
	}

	return usage, nil
}

// GetUserAIGatewayUsage gets top users by AI Gateway usage
func (r *GormAIGatewayRepository) GetUserAIGatewayUsage(ctx context.Context, limit int) ([]types.UserAIGatewayUsage, error) {
	if limit <= 0 {
		limit = 10
	}

	var results []struct {
		UserID        string
		TotalRequests int64
		TotalTokens   int64
		LastActiveAt  time.Time
	}

	if err := r.db.Model(&types.AIGatewayLog{}).
		Select("user_id, COUNT(*) as total_requests, COALESCE(SUM(total_tokens), 0) as total_tokens, MAX(created_at) as last_active_at").
		Group("user_id").
		Order("total_requests DESC").
		Limit(limit).
		Scan(&results).Error; err != nil {
		return nil, fmt.Errorf("failed to get user usage: %w", err)
	}

	usage := make([]types.UserAIGatewayUsage, len(results))
	for i, result := range results {
		// Get API key count for user
		var keyCount int64
		r.db.Model(&types.APIKey{}).Where("user_id = ?", result.UserID).Count(&keyCount)

		usage[i] = types.UserAIGatewayUsage{
			UserID:        result.UserID,
			TotalRequests: result.TotalRequests,
			TotalTokens:   result.TotalTokens,
			APIKeyCount:   int(keyCount),
			LastActiveAt:  result.LastActiveAt,
		}
	}

	return usage, nil
}

// ListAIGatewayLogs lists AI Gateway request logs
func (r *GormAIGatewayRepository) ListAIGatewayLogs(ctx context.Context, filters LogFilters, offset, limit int) ([]types.AIGatewayLog, int64, error) {
	var logs []types.AIGatewayLog
	var total int64

	query := r.db.Model(&types.AIGatewayLog{})

	if filters.APIKeyID != "" {
		query = query.Where("api_key_id = ?", filters.APIKeyID)
	}
	if filters.UserID != "" {
		query = query.Where("user_id = ?", filters.UserID)
	}
	if filters.Model != "" {
		query = query.Where("model = ?", filters.Model)
	}
	if filters.Provider != "" {
		query = query.Where("provider = ?", filters.Provider)
	}
	if filters.Status != "" {
		query = query.Where("status = ?", filters.Status)
	}
	if filters.StartTime != nil {
		query = query.Where("created_at >= ?", filters.StartTime)
	}
	if filters.EndTime != nil {
		query = query.Where("created_at <= ?", filters.EndTime)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count logs: %w", err)
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&logs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list logs: %w", err)
	}

	return logs, total, nil
}

// GetAIGatewayLogByID retrieves a log entry by ID
func (r *GormAIGatewayRepository) GetAIGatewayLogByID(ctx context.Context, id string) (*types.AIGatewayLog, error) {
	var log types.AIGatewayLog
	if err := r.db.First(&log, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get log: %w", err)
	}
	return &log, nil
}

// ListProviders lists all AI providers
func (r *GormAIGatewayRepository) ListProviders(ctx context.Context) ([]types.AIProvider, error) {
	var providers []types.AIProvider
	if err := r.db.Find(&providers).Error; err != nil {
		return nil, fmt.Errorf("failed to list providers: %w", err)
	}
	return providers, nil
}

// GetProviderByID retrieves a provider by ID
func (r *GormAIGatewayRepository) GetProviderByID(ctx context.Context, id string) (*types.AIProvider, error) {
	var provider types.AIProvider
	if err := r.db.First(&provider, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}
	return &provider, nil
}

// UpdateProviderStatus updates the status of a provider
func (r *GormAIGatewayRepository) UpdateProviderStatus(ctx context.Context, id string, status string) error {
	if err := r.db.Model(&types.AIProvider{}).Where("id = ?", id).Update("status", status).Error; err != nil {
		return fmt.Errorf("failed to update provider status: %w", err)
	}
	return nil
}

// calculateCostEstimate estimates cost based on model and tokens
func calculateCostEstimate(model string, tokens int64) float64 {
	// Simple cost estimation based on model type
	// In production, this should use actual pricing from configuration
	costPer1K := 0.002 // default
	switch model {
	case "gpt-4o":
		costPer1K = 0.005
	case "gpt-4o-mini":
		costPer1K = 0.00015
	case "claude-3-opus":
		costPer1K = 0.015
	case "claude-3-sonnet":
		costPer1K = 0.003
	case "claude-3-haiku":
		costPer1K = 0.00025
	}
	return float64(tokens) / 1000 * costPer1K
}

// Ensure DB schema for AI Gateway tables
func (r *GormAIGatewayRepository) Migrate() error {
	return r.db.AutoMigrate(
		&types.APIKey{},
		&types.AIGatewayLog{},
		&types.AIProvider{},
	)
}

// JSONMap is a helper type for JSON fields
type JSONMap map[string]interface{}

// Value implements driver.Valuer
func (j JSONMap) Value() (interface{}, error) {
	return json.Marshal(j)
}

// Scan implements sql.Scanner
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return fmt.Errorf("cannot scan type %T into JSONMap", value)
	}
}
