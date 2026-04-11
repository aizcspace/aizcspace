// Package repository provides GORM implementation for model market data access
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/modelmarket/models"
	"gorm.io/gorm"
)

// GormModelRepository implements ModelRepository with GORM
type GormModelRepository struct {
	db *gorm.DB
}

// NewGormModelRepository creates a new GORM model repository
func NewGormModelRepository(db *gorm.DB) *GormModelRepository {
	return &GormModelRepository{db: db}
}

// CreateModel creates a new AI model
func (r *GormModelRepository) CreateModel(ctx context.Context, model *models.AIModel) error {
	return r.db.WithContext(ctx).Create(model).Error
}

// GetModel gets a model by ID
func (r *GormModelRepository) GetModel(ctx context.Context, id string) (*models.AIModel, error) {
	var model models.AIModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &model, nil
}

// GetModelByName gets a model by name and provider
func (r *GormModelRepository) GetModelByName(ctx context.Context, name string, provider models.ModelProvider) (*models.AIModel, error) {
	var model models.AIModel
	err := r.db.WithContext(ctx).
		Where("name = ? AND provider = ?", name, provider).
		First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &model, nil
}

// UpdateModel updates a model
func (r *GormModelRepository) UpdateModel(ctx context.Context, model *models.AIModel) error {
	return r.db.WithContext(ctx).Save(model).Error
}

// DeleteModel soft-deletes a model
func (r *GormModelRepository) DeleteModel(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.AIModel{}, "id = ?", id).Error
}

// ListModels lists models with filters
func (r *GormModelRepository) ListModels(ctx context.Context, ownerID string, ownership models.ModelOwnership, visibility models.Visibility, status models.ModelStatus, page, pageSize int) ([]*models.AIModel, int64, error) {
	var modelList []*models.AIModel
	var total int64

	query := r.db.WithContext(ctx).Model(&models.AIModel{})

	if ownerID != "" {
		query = query.Where("owner_id = ?", ownerID)
	}
	if ownership != "" {
		query = query.Where("ownership = ?", ownership)
	}
	if visibility != "" {
		query = query.Where("visibility = ?", visibility)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&modelList).Error; err != nil {
		return nil, 0, err
	}

	return modelList, total, nil
}

// GetUserModels gets all models owned by a user
func (r *GormModelRepository) GetUserModels(ctx context.Context, userID string) ([]*models.AIModel, error) {
	var userModels []*models.AIModel
	err := r.db.WithContext(ctx).
		Where("owner_id = ? AND ownership = ?", userID, models.OwnershipUser).
		Find(&userModels).Error
	return userModels, err
}

// GetSharedModels gets shared models by name
func (r *GormModelRepository) GetSharedModels(ctx context.Context, modelName string) ([]*models.AIModel, error) {
	var sharedModels []*models.AIModel
	query := r.db.WithContext(ctx).
		Where("name = ? AND visibility IN (?, ?) AND status = ?",
			modelName, models.VisibilityPublic, models.VisibilityShared, models.StatusOnline)

	if err := query.Find(&sharedModels).Error; err != nil {
		return nil, err
	}
	return sharedModels, nil
}

// GetPlatformModels gets all platform-owned models
func (r *GormModelRepository) GetPlatformModels(ctx context.Context) ([]*models.AIModel, error) {
	var platformModels []*models.AIModel
	err := r.db.WithContext(ctx).
		Where("ownership = ? AND status = ?", models.OwnershipPlatform, models.StatusOnline).
		Find(&platformModels).Error
	return platformModels, err
}

// GetModelsByProvider gets models by provider
func (r *GormModelRepository) GetModelsByProvider(ctx context.Context, provider models.ModelProvider) ([]*models.AIModel, error) {
	var providerModels []*models.AIModel
	err := r.db.WithContext(ctx).
		Where("provider = ? AND status = ?", provider, models.StatusOnline).
		Find(&providerModels).Error
	return providerModels, err
}

// GetOnlineModels gets all online models
func (r *GormModelRepository) GetOnlineModels(ctx context.Context) ([]*models.AIModel, error) {
	var onlineModels []*models.AIModel
	err := r.db.WithContext(ctx).
		Where("status = ?", models.StatusOnline).
		Find(&onlineModels).Error
	return onlineModels, err
}

// IncrementUsage increments model usage counters
func (r *GormModelRepository) IncrementUsage(ctx context.Context, modelID string, calls int, tokens int) error {
	return r.db.WithContext(ctx).
		Model(&models.AIModel{}).
		Where("id = ?", modelID).
		Updates(map[string]interface{}{
			"total_calls":  gorm.Expr("total_calls + ?", calls),
			"total_tokens": gorm.Expr("total_tokens + ?", tokens),
		}).Error
}

// GormUserAPIKeyRepository implements UserAPIKeyRepository with GORM
type GormUserAPIKeyRepository struct {
	db *gorm.DB
}

// NewGormUserAPIKeyRepository creates a new GORM user API key repository
func NewGormUserAPIKeyRepository(db *gorm.DB) *GormUserAPIKeyRepository {
	return &GormUserAPIKeyRepository{db: db}
}

// Create creates a new user API key
func (r *GormUserAPIKeyRepository) Create(ctx context.Context, key *models.UserAPIKey) error {
	return r.db.WithContext(ctx).Create(key).Error
}

// Get gets a user API key by ID
func (r *GormUserAPIKeyRepository) Get(ctx context.Context, id string) (*models.UserAPIKey, error) {
	var key models.UserAPIKey
	if err := r.db.WithContext(ctx).First(&key, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &key, nil
}

// GetByUserID gets all API keys for a user
func (r *GormUserAPIKeyRepository) GetByUserID(ctx context.Context, userID string) ([]*models.UserAPIKey, error) {
	var keys []*models.UserAPIKey
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&keys).Error
	return keys, err
}

// GetActiveByUserAndProvider gets active API key for user and provider
func (r *GormUserAPIKeyRepository) GetActiveByUserAndProvider(ctx context.Context, userID string, provider models.ModelProvider) (*models.UserAPIKey, error) {
	var key models.UserAPIKey
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND provider = ? AND is_active = ?", userID, provider, true).
		First(&key).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &key, nil
}

// Update updates a user API key
func (r *GormUserAPIKeyRepository) Update(ctx context.Context, key *models.UserAPIKey) error {
	return r.db.WithContext(ctx).Save(key).Error
}

// Delete deletes a user API key
func (r *GormUserAPIKeyRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.UserAPIKey{}, "id = ?", id).Error
}

// IncrementUsage increments API key usage
func (r *GormUserAPIKeyRepository) IncrementUsage(ctx context.Context, id string, calls int, spent float64) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&models.UserAPIKey{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"total_calls":  gorm.Expr("total_calls + ?", calls),
			"total_spent":  gorm.Expr("total_spent + ?", spent),
			"last_used_at": now,
		}).Error
}

// GormUsageRepository implements UsageRepository with GORM
type GormUsageRepository struct {
	db *gorm.DB
}

// NewGormUsageRepository creates a new GORM usage repository
func NewGormUsageRepository(db *gorm.DB) *GormUsageRepository {
	return &GormUsageRepository{db: db}
}

// Create creates a new usage record
func (r *GormUsageRepository) Create(ctx context.Context, record *models.ModelUsageRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetByID gets a usage record by ID
func (r *GormUsageRepository) GetByID(ctx context.Context, id string) (*models.ModelUsageRecord, error) {
	var record models.ModelUsageRecord
	if err := r.db.WithContext(ctx).First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

// ListByUser lists usage records for a user
func (r *GormUsageRepository) ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error) {
	var records []*models.ModelUsageRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ModelUsageRecord{}).Where("caller_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// ListByModel lists usage records for a model
func (r *GormUsageRepository) ListByModel(ctx context.Context, modelID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error) {
	var records []*models.ModelUsageRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ModelUsageRecord{}).Where("model_id = ?", modelID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// ListByCaller lists usage records by caller
func (r *GormUsageRepository) ListByCaller(ctx context.Context, callerID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error) {
	return r.ListByUser(ctx, callerID, page, pageSize)
}

// GetDailyUsage gets daily usage for a model and user
func (r *GormUsageRepository) GetDailyUsage(ctx context.Context, modelID, userID, date string) (*DailyUsage, error) {
	var result DailyUsage
	err := r.db.WithContext(ctx).
		Model(&models.ModelUsageRecord{}).
		Select("DATE(created_at) as date, COUNT(*) as total_calls, COALESCE(SUM(total_tokens), 0) as total_tokens, COALESCE(SUM(total_cost), 0) as total_cost").
		Where("model_id = ? AND caller_id = ? AND DATE(created_at) = ?", modelID, userID, date).
		Group("DATE(created_at)").
		Scan(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetMonthlyUsage gets monthly usage per model for a user
func (r *GormUsageRepository) GetMonthlyUsage(ctx context.Context, userID, period string) ([]*MonthlyUsageItem, error) {
	var items []*MonthlyUsageItem
	startDate := period + "-01"
	endDate := period + "-31"

	err := r.db.WithContext(ctx).
		Model(&models.ModelUsageRecord{}).
		Select("model_id, SUM(total_calls) as total_calls, COALESCE(SUM(total_tokens), 0) as total_tokens, COALESCE(SUM(total_cost), 0) as total_cost").
		Joins("JOIN ai_models ON ai_models.id = model_usage_records.model_id").
		Where("caller_id = ? AND created_at >= ? AND created_at <= ?", userID, startDate, endDate).
		Group("model_id").
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// GormPriceTierRepository implements PriceTierRepository with GORM
type GormPriceTierRepository struct {
	db *gorm.DB
}

// NewGormPriceTierRepository creates a new GORM price tier repository
func NewGormPriceTierRepository(db *gorm.DB) *GormPriceTierRepository {
	return &GormPriceTierRepository{db: db}
}

// Create creates a new price tier
func (r *GormPriceTierRepository) Create(ctx context.Context, tier *models.PriceTier) error {
	return r.db.WithContext(ctx).Create(tier).Error
}

// Get gets a price tier by ID
func (r *GormPriceTierRepository) Get(ctx context.Context, id string) (*models.PriceTier, error) {
	var tier models.PriceTier
	if err := r.db.WithContext(ctx).First(&tier, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tier, nil
}

// GetByModel gets all price tiers for a model
func (r *GormPriceTierRepository) GetByModel(ctx context.Context, modelID string) ([]*models.PriceTier, error) {
	var tiers []*models.PriceTier
	err := r.db.WithContext(ctx).
		Where("model_id = ? AND is_active = ?", modelID, true).
		Order("min_quantity ASC").
		Find(&tiers).Error
	return tiers, err
}

// GetDefault gets the default price tier for a model
func (r *GormPriceTierRepository) GetDefault(ctx context.Context, modelID string) (*models.PriceTier, error) {
	var tier models.PriceTier
	err := r.db.WithContext(ctx).
		Where("model_id = ? AND is_default = ? AND is_active = ?", modelID, true, true).
		First(&tier).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tier, nil
}

// GetForQuantity gets the applicable price tier for a quantity
func (r *GormPriceTierRepository) GetForQuantity(ctx context.Context, modelID string, quantity int) (*models.PriceTier, error) {
	var tier models.PriceTier
	err := r.db.WithContext(ctx).
		Where("model_id = ? AND is_active = ? AND min_quantity <= ? AND (max_quantity >= ? OR max_quantity = -1)", modelID, true, quantity, quantity).
		Order("min_quantity DESC").
		First(&tier).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tier, nil
}

// Update updates a price tier
func (r *GormPriceTierRepository) Update(ctx context.Context, tier *models.PriceTier) error {
	return r.db.WithContext(ctx).Save(tier).Error
}

// Delete deletes a price tier
func (r *GormPriceTierRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.PriceTier{}, "id = ?", id).Error
}

// GormEarningRepository implements EarningRepository with GORM
type GormEarningRepository struct {
	db *gorm.DB
}

// NewGormEarningRepository creates a new GORM earning repository
func NewGormEarningRepository(db *gorm.DB) *GormEarningRepository {
	return &GormEarningRepository{db: db}
}

// Create creates a new earning record
func (r *GormEarningRepository) Create(ctx context.Context, record *models.EarningRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetByID gets an earning record by ID
func (r *GormEarningRepository) GetByID(ctx context.Context, id string) (*models.EarningRecord, error) {
	var record models.EarningRecord
	if err := r.db.WithContext(ctx).First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

// ListByUser lists earning records for a user
func (r *GormEarningRepository) ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.EarningRecord, int64, error) {
	var records []*models.EarningRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&models.EarningRecord{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// ListByModel lists earning records for a model
func (r *GormEarningRepository) ListByModel(ctx context.Context, modelID string, page, pageSize int) ([]*models.EarningRecord, int64, error) {
	var records []*models.EarningRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&models.EarningRecord{}).Where("model_id = ?", modelID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// GetMonthlyEarnings gets monthly earnings summary
func (r *GormEarningRepository) GetMonthlyEarnings(ctx context.Context, userID, period string) (*MonthlyEarnings, error) {
	var result MonthlyEarnings
	err := r.db.WithContext(ctx).
		Model(&models.EarningRecord{}).
		Select("period, SUM(gross_amount) as gross_earnings, SUM(platform_fee) as platform_fees, SUM(net_amount) as net_earnings, SUM(call_count) as total_calls, COALESCE(SUM(tokens_used), 0) as total_tokens").
		Where("user_id = ? AND period = ?", userID, period).
		Group("period").
		Scan(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// GetTotalEarnings gets total earnings summary
func (r *GormEarningRepository) GetTotalEarnings(ctx context.Context, userID string) (*TotalEarnings, error) {
	var result TotalEarnings
	err := r.db.WithContext(ctx).
		Model(&models.EarningRecord{}).
		Select("SUM(net_amount) as total_earned, 0 as total_withdrawn, SUM(net_amount) as balance").
		Where("user_id = ?", userID).
		Scan(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateMinerSubmission creates a new miner model submission
func (r *GormModelRepository) CreateMinerSubmission(ctx context.Context, submission *models.MinerModelSubmission) error {
	return r.db.WithContext(ctx).Create(submission).Error
}

// GetMinerSubmission gets a miner submission by ID
func (r *GormModelRepository) GetMinerSubmission(ctx context.Context, id string) (*models.MinerModelSubmission, error) {
	var submission models.MinerModelSubmission
	if err := r.db.WithContext(ctx).First(&submission, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &submission, nil
}

// UpdateMinerSubmission updates a miner submission
func (r *GormModelRepository) UpdateMinerSubmission(ctx context.Context, submission *models.MinerModelSubmission) error {
	return r.db.WithContext(ctx).Save(submission).Error
}

// ListMinerSubmissions lists miner submissions with optional status filter
func (r *GormModelRepository) ListMinerSubmissions(ctx context.Context, status string, page, pageSize int) ([]*models.MinerModelSubmission, int64, error) {
	var submissions []*models.MinerModelSubmission
	var total int64

	query := r.db.WithContext(ctx).Model(&models.MinerModelSubmission{})

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("submitted_at DESC").Offset(offset).Limit(pageSize).Find(&submissions).Error; err != nil {
		return nil, 0, err
	}

	return submissions, total, nil
}
