// Package repository provides data access layer for the marketplace
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// UserWallet represents a user's blockchain wallet information
type UserWallet struct {
	ID            string `json:"id" gorm:"primaryKey"`
	UserID        string `json:"user_id" gorm:"uniqueIndex;not null"`
	WalletAddress string `json:"wallet_address" gorm:"not null"`
	ChainType     string `json:"chain_type" gorm:"default:'aptos'"` // aptos, ethereum, etc.
	CreatedAt     int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for UserWallet
func (UserWallet) TableName() string {
	return "user_wallets"
}

// UserRepository provides data access for users in the marketplace context
type UserRepository struct {
	db              *gorm.DB
	purchaseRepo    *UserPurchaseRepository
	transactionRepo *TransactionRepository
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db:              db,
		purchaseRepo:    NewUserPurchaseRepository(db),
		transactionRepo: NewTransactionRepository(db),
	}
}

// GetWalletAddress retrieves the wallet address for a user
// This implements the UserRepository interface required by PaymentService
func (r *UserRepository) GetWalletAddress(ctx context.Context, userID string) (string, error) {
	var wallet UserWallet
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Return empty string if no wallet found
			// The caller should handle this case
			return "", nil
		}
		return "", err
	}
	return wallet.WalletAddress, nil
}

// HasPurchased checks if a user has purchased a resource
// This implements the UserRepository interface required by PaymentService
func (r *UserRepository) HasPurchased(ctx context.Context, userID, resourceID string) (bool, error) {
	return r.purchaseRepo.HasPurchased(ctx, userID, resourceID)
}

// CreateOrUpdateWallet creates or updates a user's wallet address
func (r *UserRepository) CreateOrUpdateWallet(ctx context.Context, userID, walletAddress, chainType string) error {
	var wallet UserWallet
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new wallet record
			wallet = UserWallet{
				UserID:        userID,
				WalletAddress: walletAddress,
				ChainType:     chainType,
			}
			return r.db.WithContext(ctx).Create(&wallet).Error
		}
		return err
	}

	// Update existing wallet
	wallet.WalletAddress = walletAddress
	wallet.ChainType = chainType
	return r.db.WithContext(ctx).Save(&wallet).Error
}

// GetWalletByAddress retrieves a wallet by its address
func (r *UserRepository) GetWalletByAddress(ctx context.Context, address string) (*UserWallet, error) {
	var wallet UserWallet
	err := r.db.WithContext(ctx).Where("wallet_address = ?", address).First(&wallet).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &wallet, nil
}

// EnsureUserWalletTable ensures the user_wallets table exists
func (r *UserRepository) EnsureUserWalletTable() error {
	return r.db.AutoMigrate(&UserWallet{})
}
