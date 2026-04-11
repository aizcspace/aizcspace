// Package repository provides data access for token module
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/token/types"
	"gorm.io/gorm"
)

// TokenRepository defines token data access interface
type TokenRepository interface {
	// Balance operations
	GetBalance(ctx context.Context, userID string, tokenType types.TokenType) (*types.Balance, error)
	GetBalancesByUserID(ctx context.Context, userID string) ([]*types.Balance, error)
	CreateBalance(ctx context.Context, balance *types.Balance) error
	UpdateBalance(ctx context.Context, balance *types.Balance) error

	// Transaction operations
	CreateTransaction(ctx context.Context, tx *types.Transaction) error
	GetTransactionByID(ctx context.Context, id string) (*types.Transaction, error)
	ListTransactions(ctx context.Context, userID string, tokenType types.TokenType, page, pageSize int) ([]*types.Transaction, int64, error)
	ListTransactionsByType(ctx context.Context, userID string, txType types.TransactionType, page, pageSize int) ([]*types.Transaction, int64, error)

	// Staking operations
	CreateStaking(ctx context.Context, staking *types.Staking) error
	GetStakingByID(ctx context.Context, id string) (*types.Staking, error)
	ListStakings(ctx context.Context, userID string, page, pageSize int) ([]*types.Staking, int64, error)
	UpdateStaking(ctx context.Context, staking *types.Staking) error
	ListActiveStakings(ctx context.Context, userID string) ([]*types.Staking, error)
	ListMaturedStakings(ctx context.Context, userID string) ([]*types.Staking, error)
}

// GormTokenRepository implements TokenRepository with GORM
type GormTokenRepository struct {
	db *gorm.DB
}

// NewGormTokenRepository creates a new token repository
func NewGormTokenRepository(db *gorm.DB) *GormTokenRepository {
	return &GormTokenRepository{db: db}
}

// GetBalance gets balance by user ID and token type
func (r *GormTokenRepository) GetBalance(ctx context.Context, userID string, tokenType types.TokenType) (*types.Balance, error) {
	var balance types.Balance
	if err := r.db.WithContext(ctx).Where("user_id = ? AND token_type = ?", userID, tokenType).First(&balance).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &balance, nil
}

// GetBalancesByUserID gets all balances by user ID
func (r *GormTokenRepository) GetBalancesByUserID(ctx context.Context, userID string) ([]*types.Balance, error) {
	var balances []*types.Balance
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&balances).Error; err != nil {
		return nil, err
	}
	return balances, nil
}

// CreateBalance creates a new balance
func (r *GormTokenRepository) CreateBalance(ctx context.Context, balance *types.Balance) error {
	return r.db.WithContext(ctx).Create(balance).Error
}

// UpdateBalance updates a balance
func (r *GormTokenRepository) UpdateBalance(ctx context.Context, balance *types.Balance) error {
	return r.db.WithContext(ctx).Save(balance).Error
}

// CreateTransaction creates a new transaction
func (r *GormTokenRepository) CreateTransaction(ctx context.Context, tx *types.Transaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

// GetTransactionByID gets transaction by ID
func (r *GormTokenRepository) GetTransactionByID(ctx context.Context, id string) (*types.Transaction, error) {
	var tx types.Transaction
	if err := r.db.WithContext(ctx).First(&tx, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tx, nil
}

// ListTransactions lists transactions with pagination
func (r *GormTokenRepository) ListTransactions(ctx context.Context, userID string, tokenType types.TokenType, page, pageSize int) ([]*types.Transaction, int64, error) {
	var txs []*types.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Transaction{}).Where("user_id = ?", userID)
	if tokenType != "" {
		query = query.Where("token_type = ?", tokenType)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&txs).Error; err != nil {
		return nil, 0, err
	}

	return txs, total, nil
}

// ListTransactionsByType lists transactions by type
func (r *GormTokenRepository) ListTransactionsByType(ctx context.Context, userID string, txType types.TransactionType, page, pageSize int) ([]*types.Transaction, int64, error) {
	var txs []*types.Transaction
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Transaction{}).Where("user_id = ? AND type = ?", userID, txType)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&txs).Error; err != nil {
		return nil, 0, err
	}

	return txs, total, nil
}

// CreateStaking creates a new staking
func (r *GormTokenRepository) CreateStaking(ctx context.Context, staking *types.Staking) error {
	return r.db.WithContext(ctx).Create(staking).Error
}

// GetStakingByID gets staking by ID
func (r *GormTokenRepository) GetStakingByID(ctx context.Context, id string) (*types.Staking, error) {
	var staking types.Staking
	if err := r.db.WithContext(ctx).First(&staking, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &staking, nil
}

// ListStakings lists stakings with pagination
func (r *GormTokenRepository) ListStakings(ctx context.Context, userID string, page, pageSize int) ([]*types.Staking, int64, error) {
	var stakings []*types.Staking
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Staking{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&stakings).Error; err != nil {
		return nil, 0, err
	}

	return stakings, total, nil
}

// UpdateStaking updates a staking
func (r *GormTokenRepository) UpdateStaking(ctx context.Context, staking *types.Staking) error {
	return r.db.WithContext(ctx).Save(staking).Error
}

// ListActiveStakings lists active stakings
func (r *GormTokenRepository) ListActiveStakings(ctx context.Context, userID string) ([]*types.Staking, error) {
	var stakings []*types.Staking
	if err := r.db.WithContext(ctx).Where("user_id = ? AND status = ? AND matures_at > ?", userID, types.StakingStatusActive, time.Now()).Find(&stakings).Error; err != nil {
		return nil, err
	}
	return stakings, nil
}

// ListMaturedStakings lists matured but not withdrawn stakings
func (r *GormTokenRepository) ListMaturedStakings(ctx context.Context, userID string) ([]*types.Staking, error) {
	var stakings []*types.Staking
	if err := r.db.WithContext(ctx).Where("user_id = ? AND status = ? AND matures_at <= ?", userID, types.StakingStatusActive, time.Now()).Find(&stakings).Error; err != nil {
		return nil, err
	}
	return stakings, nil
}
