// Package repository provides data access for wallet management
package repository

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/wallet/types"

	"gorm.io/gorm"
)

// SubWalletRepository provides data access for sub-wallets
type SubWalletRepository struct {
	db *gorm.DB
}

// NewSubWalletRepository creates a new sub-wallet repository
func NewSubWalletRepository(db *gorm.DB) *SubWalletRepository {
	return &SubWalletRepository{db: db}
}

// Create creates a new sub-wallet
func (r *SubWalletRepository) Create(ctx context.Context, wallet *types.SubWallet) error {
	return r.db.WithContext(ctx).Create(wallet).Error
}

// GetByID retrieves a sub-wallet by ID
func (r *SubWalletRepository) GetByID(ctx context.Context, id string) (*types.SubWallet, error) {
	var wallet types.SubWallet
	err := r.db.WithContext(ctx).First(&wallet, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("sub-wallet not found")
		}
		return nil, err
	}
	return &wallet, nil
}

// GetByAddress retrieves a sub-wallet by address
func (r *SubWalletRepository) GetByAddress(ctx context.Context, address string) (*types.SubWallet, error) {
	var wallet types.SubWallet
	err := r.db.WithContext(ctx).First(&wallet, "address = ?", address).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("sub-wallet not found")
		}
		return nil, err
	}
	return &wallet, nil
}

// ListByUser retrieves all sub-wallets for a user
func (r *SubWalletRepository) ListByUser(ctx context.Context, userID string) ([]*types.SubWallet, error) {
	var wallets []*types.SubWallet
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&wallets).Error
	return wallets, err
}

// ListByMaster retrieves all sub-wallets for a master wallet
func (r *SubWalletRepository) ListByMaster(ctx context.Context, masterID string) ([]*types.SubWallet, error) {
	var wallets []*types.SubWallet
	err := r.db.WithContext(ctx).Where("master_id = ?", masterID).Find(&wallets).Error
	return wallets, err
}

// ListByType retrieves sub-wallets by type for a user
func (r *SubWalletRepository) ListByType(ctx context.Context, userID string, walletType types.SubWalletType) ([]*types.SubWallet, error) {
	var wallets []*types.SubWallet
	err := r.db.WithContext(ctx).Where("user_id = ? AND type = ?", userID, walletType).Find(&wallets).Error
	return wallets, err
}

// Update updates a sub-wallet
func (r *SubWalletRepository) Update(ctx context.Context, wallet *types.SubWallet) error {
	return r.db.WithContext(ctx).Save(wallet).Error
}

// UpdateBalance updates the balance of a sub-wallet
func (r *SubWalletRepository) UpdateBalance(ctx context.Context, id string, amount float64) error {
	return r.db.WithContext(ctx).Model(&types.SubWallet{}).Where("id = ?", id).Update("balance", amount).Error
}

// Delete deletes a sub-wallet
func (r *SubWalletRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.SubWallet{}, "id = ?", id).Error
}

// CountByUser counts sub-wallets for a user
func (r *SubWalletRepository) CountByUser(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.SubWallet{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

// MasterWalletRepository provides data access for master wallets
type MasterWalletRepository struct {
	db *gorm.DB
}

// NewMasterWalletRepository creates a new master wallet repository
func NewMasterWalletRepository(db *gorm.DB) *MasterWalletRepository {
	return &MasterWalletRepository{db: db}
}

// Create creates a new master wallet
func (r *MasterWalletRepository) Create(ctx context.Context, wallet *types.MasterWallet) error {
	return r.db.WithContext(ctx).Create(wallet).Error
}

// GetByID retrieves a master wallet by ID
func (r *MasterWalletRepository) GetByID(ctx context.Context, id string) (*types.MasterWallet, error) {
	var wallet types.MasterWallet
	err := r.db.WithContext(ctx).First(&wallet, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("master wallet not found")
		}
		return nil, err
	}
	return &wallet, nil
}

// GetByUserID retrieves a master wallet by user ID
func (r *MasterWalletRepository) GetByUserID(ctx context.Context, userID string) (*types.MasterWallet, error) {
	var wallet types.MasterWallet
	err := r.db.WithContext(ctx).First(&wallet, "user_id = ?", userID).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("master wallet not found")
		}
		return nil, err
	}
	return &wallet, nil
}

// GetByAddress retrieves a master wallet by address
func (r *MasterWalletRepository) GetByAddress(ctx context.Context, address string) (*types.MasterWallet, error) {
	var wallet types.MasterWallet
	err := r.db.WithContext(ctx).First(&wallet, "address = ?", address).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("master wallet not found")
		}
		return nil, err
	}
	return &wallet, nil
}

// Update updates a master wallet
func (r *MasterWalletRepository) Update(ctx context.Context, wallet *types.MasterWallet) error {
	return r.db.WithContext(ctx).Save(wallet).Error
}

// UpdateBalance updates the balance of a master wallet
func (r *MasterWalletRepository) UpdateBalance(ctx context.Context, id string, amount float64) error {
	return r.db.WithContext(ctx).Model(&types.MasterWallet{}).Where("id = ?", id).Update("balance", amount).Error
}

// UpdateStakedAmount updates the staked amount of a master wallet
func (r *MasterWalletRepository) UpdateStakedAmount(ctx context.Context, id string, amount float64) error {
	return r.db.WithContext(ctx).Model(&types.MasterWallet{}).Where("id = ?", id).Update("staked_amount", amount).Error
}

// Delete deletes a master wallet
func (r *MasterWalletRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.MasterWallet{}, "id = ?", id).Error
}

// TransactionRepository provides data access for wallet transactions
type TransactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create creates a new transaction
func (r *TransactionRepository) Create(ctx context.Context, tx *types.WalletTransaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

// GetByID retrieves a transaction by ID
func (r *TransactionRepository) GetByID(ctx context.Context, id string) (*types.WalletTransaction, error) {
	var tx types.WalletTransaction
	err := r.db.WithContext(ctx).First(&tx, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, err
	}
	return &tx, nil
}

// ListByWallet retrieves transactions for a wallet
func (r *TransactionRepository) ListByWallet(ctx context.Context, walletID string, limit int) ([]*types.WalletTransaction, error) {
	var txs []*types.WalletTransaction
	query := r.db.WithContext(ctx).Where("from_wallet_id = ? OR to_wallet_id = ?", walletID, walletID).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	err := query.Find(&txs).Error
	return txs, err
}

// UpdateStatus updates transaction status
func (r *TransactionRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).Model(&types.WalletTransaction{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateTxHash updates transaction hash
func (r *TransactionRepository) UpdateTxHash(ctx context.Context, id string, txHash string) error {
	return r.db.WithContext(ctx).Model(&types.WalletTransaction{}).Where("id = ?", id).Update("tx_hash", txHash).Error
}
