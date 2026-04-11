// Package repository provides data access for miner AI API
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/miner/aiapi/types"
	"gorm.io/gorm"
)

// APIKeyRepository defines API key repository interface
type APIKeyRepository interface {
	Create(ctx context.Context, key *types.APIKey) error
	GetByID(ctx context.Context, id string) (*types.APIKey, error)
	GetByKey(ctx context.Context, key string) (*types.APIKey, error)
	ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.APIKey, int64, error)
	Update(ctx context.Context, key *types.APIKey) error
	UpdateStatus(ctx context.Context, id string, status types.APIKeyStatus) error
	UpdateLastUsed(ctx context.Context, id string) error
	UpdateSpend(ctx context.Context, id string, amount float64) error
	Delete(ctx context.Context, id string) error
}

// gormAPIKeyRepository implements APIKeyRepository
type gormAPIKeyRepository struct {
	db *gorm.DB
}

// NewGormAPIKeyRepository creates a new gorm API key repository
func NewGormAPIKeyRepository(db *gorm.DB) APIKeyRepository {
	return &gormAPIKeyRepository{db: db}
}

// Create creates a new API key
func (r *gormAPIKeyRepository) Create(ctx context.Context, key *types.APIKey) error {
	return r.db.WithContext(ctx).Create(key).Error
}

// GetByID gets API key by ID
func (r *gormAPIKeyRepository) GetByID(ctx context.Context, id string) (*types.APIKey, error) {
	var key types.APIKey
	if err := r.db.WithContext(ctx).First(&key, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &key, nil
}

// GetByKey gets API key by key value
func (r *gormAPIKeyRepository) GetByKey(ctx context.Context, key string) (*types.APIKey, error) {
	var apiKey types.APIKey
	if err := r.db.WithContext(ctx).First(&apiKey, "key = ?", key).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &apiKey, nil
}

// ListByUserID lists API keys by user ID
func (r *gormAPIKeyRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]*types.APIKey, int64, error) {
	var keys []*types.APIKey
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.APIKey{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&keys).Error; err != nil {
		return nil, 0, err
	}

	return keys, total, nil
}

// Update updates API key
func (r *gormAPIKeyRepository) Update(ctx context.Context, key *types.APIKey) error {
	return r.db.WithContext(ctx).Save(key).Error
}

// UpdateStatus updates API key status
func (r *gormAPIKeyRepository) UpdateStatus(ctx context.Context, id string, status types.APIKeyStatus) error {
	return r.db.WithContext(ctx).
		Model(&types.APIKey{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateLastUsed updates last used time
func (r *gormAPIKeyRepository) UpdateLastUsed(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&types.APIKey{}).
		Where("id = ?", id).
		Update("last_used_at", time.Now()).Error
}

// UpdateSpend updates current spend
func (r *gormAPIKeyRepository) UpdateSpend(ctx context.Context, id string, amount float64) error {
	return r.db.WithContext(ctx).
		Model(&types.APIKey{}).
		Where("id = ?", id).
		Update("current_spend", gorm.Expr("current_spend + ?", amount)).Error
}

// Delete deletes API key
func (r *gormAPIKeyRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.APIKey{}, "id = ?", id).Error
}

// UsageRepository defines usage repository interface
type UsageRepository interface {
	Create(ctx context.Context, record *types.UsageRecord) error
	GetByID(ctx context.Context, id string) (*types.UsageRecord, error)
	ListByAPIKeyID(ctx context.Context, apiKeyID string, page, pageSize int) ([]*types.UsageRecord, int64, error)
	ListByUserID(ctx context.Context, userID string, startDate, endDate time.Time, page, pageSize int) ([]*types.UsageRecord, int64, error)
	GetStatsByPeriod(ctx context.Context, userID string, period string) (*types.UsageStats, error)
	GetTotalUsage(ctx context.Context, apiKeyID string) (*types.UsageStats, error)
}

// gormUsageRepository implements UsageRepository
type gormUsageRepository struct {
	db *gorm.DB
}

// NewGormUsageRepository creates a new gorm usage repository
func NewGormUsageRepository(db *gorm.DB) UsageRepository {
	return &gormUsageRepository{db: db}
}

// Create creates a new usage record
func (r *gormUsageRepository) Create(ctx context.Context, record *types.UsageRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetByID gets usage record by ID
func (r *gormUsageRepository) GetByID(ctx context.Context, id string) (*types.UsageRecord, error) {
	var record types.UsageRecord
	if err := r.db.WithContext(ctx).First(&record, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

// ListByAPIKeyID lists usage records by API key ID
func (r *gormUsageRepository) ListByAPIKeyID(ctx context.Context, apiKeyID string, page, pageSize int) ([]*types.UsageRecord, int64, error) {
	var records []*types.UsageRecord
	var total int64

	if err := r.db.WithContext(ctx).Model(&types.UsageRecord{}).Where("api_key_id = ?", apiKeyID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Where("api_key_id = ?", apiKeyID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// ListByUserID lists usage records by user ID and date range
func (r *gormUsageRepository) ListByUserID(ctx context.Context, userID string, startDate, endDate time.Time, page, pageSize int) ([]*types.UsageRecord, int64, error) {
	var records []*types.UsageRecord
	var total int64

	db := r.db.WithContext(ctx).Model(&types.UsageRecord{}).
		Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, startDate, endDate)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// GetStatsByPeriod gets usage stats by period
func (r *gormUsageRepository) GetStatsByPeriod(ctx context.Context, userID string, period string) (*types.UsageStats, error) {
	var stats types.UsageStats
	stats.Period = period

	// Parse period (YYYY-MM format)
	startDate, err := time.Parse("2006-01", period)
	if err != nil {
		return nil, err
	}
	endDate := startDate.AddDate(0, 1, 0)

	// Get aggregated stats
	var result struct {
		TotalRequests int64
		InputTokens   int64
		OutputTokens  int64
		TotalTokens   int64
		Cost          float64
		AvgLatency    float64
	}

	if err := r.db.WithContext(ctx).Model(&types.UsageRecord{}).
		Where("user_id = ? AND created_at BETWEEN ? AND ? AND status = ?", userID, startDate, endDate, "success").
		Select(
			"COUNT(*) as total_requests",
			"COALESCE(SUM(input_tokens), 0) as input_tokens",
			"COALESCE(SUM(output_tokens), 0) as output_tokens",
			"COALESCE(SUM(input_tokens + output_tokens), 0) as total_tokens",
			"COALESCE(SUM(cost), 0) as cost",
			"COALESCE(AVG(latency), 0) as avg_latency",
		).
		Scan(&result).Error; err != nil {
		return nil, err
	}

	stats.TotalRequests = result.TotalRequests
	stats.InputTokens = result.InputTokens
	stats.OutputTokens = result.OutputTokens
	stats.TotalTokens = result.TotalTokens
	stats.Cost = result.Cost
	stats.AverageLatency = int64(result.AvgLatency)

	return &stats, nil
}

// GetTotalUsage gets total usage for an API key
func (r *gormUsageRepository) GetTotalUsage(ctx context.Context, apiKeyID string) (*types.UsageStats, error) {
	var stats types.UsageStats

	var result struct {
		TotalRequests int64
		InputTokens   int64
		OutputTokens  int64
		TotalTokens   int64
		Cost          float64
		AvgLatency    float64
	}

	if err := r.db.WithContext(ctx).Model(&types.UsageRecord{}).
		Where("api_key_id = ? AND status = ?", apiKeyID, "success").
		Select(
			"COUNT(*) as total_requests",
			"COALESCE(SUM(input_tokens), 0) as input_tokens",
			"COALESCE(SUM(output_tokens), 0) as output_tokens",
			"COALESCE(SUM(input_tokens + output_tokens), 0) as total_tokens",
			"COALESCE(SUM(cost), 0) as cost",
			"COALESCE(AVG(latency), 0) as avg_latency",
		).
		Scan(&result).Error; err != nil {
		return nil, err
	}

	stats.TotalRequests = result.TotalRequests
	stats.InputTokens = result.InputTokens
	stats.OutputTokens = result.OutputTokens
	stats.TotalTokens = result.TotalTokens
	stats.Cost = result.Cost
	stats.AverageLatency = int64(result.AvgLatency)

	return &stats, nil
}

// MigrateTables migrates all tables
func MigrateTables(db *gorm.DB) error {
	return db.AutoMigrate(
		&types.APIKey{},
		&types.UsageRecord{},
	)
}
