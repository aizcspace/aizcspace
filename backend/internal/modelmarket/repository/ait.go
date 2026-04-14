// Package repository provides GORM implementation for AIT account data access
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/modelmarket/models"
	"gorm.io/gorm"
)

// AITAccountRepository defines data access for AIT accounts
type AITAccountRepository interface {
	GetOrCreateAccount(ctx context.Context, userID string) (*models.AITAccount, error)
	GetAccount(ctx context.Context, userID string) (*models.AITAccount, error)
	UpdateAccount(ctx context.Context, account *models.AITAccount) error
}

// AITTransactionRepository defines data access for AIT transactions
type AITTransactionRepository interface {
	Create(ctx context.Context, tx *models.AITTransaction) error
	ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.AITTransaction, int64, error)
}

// GormAITAccountRepository implements AITAccountRepository with GORM
type GormAITAccountRepository struct {
	db *gorm.DB
}

// NewGormAITAccountRepository creates a new GORM AIT account repository
func NewGormAITAccountRepository(db *gorm.DB) *GormAITAccountRepository {
	return &GormAITAccountRepository{db: db}
}

// GetOrCreateAccount gets or creates an AIT account for a user
func (r *GormAITAccountRepository) GetOrCreateAccount(ctx context.Context, userID string) (*models.AITAccount, error) {
	account, err := r.GetAccount(ctx, userID)
	if err != nil {
		return nil, err
	}
	if account != nil {
		return account, nil
	}

	account = &models.AITAccount{
		UserID: userID,
	}
	if err := r.db.WithContext(ctx).Create(account).Error; err != nil {
		return nil, err
	}
	return account, nil
}

// GetAccount gets an AIT account by user ID
func (r *GormAITAccountRepository) GetAccount(ctx context.Context, userID string) (*models.AITAccount, error) {
	var account models.AITAccount
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&account).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &account, nil
}

// UpdateAccount updates an AIT account
func (r *GormAITAccountRepository) UpdateAccount(ctx context.Context, account *models.AITAccount) error {
	return r.db.WithContext(ctx).Save(account).Error
}

// GormAITTransactionRepository implements AITTransactionRepository with GORM
type GormAITTransactionRepository struct {
	db *gorm.DB
}

// NewGormAITTransactionRepository creates a new GORM AIT transaction repository
func NewGormAITTransactionRepository(db *gorm.DB) *GormAITTransactionRepository {
	return &GormAITTransactionRepository{db: db}
}

// Create creates a new AIT transaction
func (r *GormAITTransactionRepository) Create(ctx context.Context, tx *models.AITTransaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

// ListByUser lists AIT transactions for a user
func (r *GormAITTransactionRepository) ListByUser(ctx context.Context, userID string, page, pageSize int) ([]*models.AITTransaction, int64, error) {
	var records []*models.AITTransaction
	var total int64

	query := r.db.WithContext(ctx).Model(&models.AITTransaction{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}
