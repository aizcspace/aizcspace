package repository

import (
	"gaas-platform/backend/internal/wallet/domain"

	"gorm.io/gorm"
)

// WalletRepository 钱包仓储
type WalletRepository struct {
	db *gorm.DB
}

// NewWalletRepository 创建钱包仓储
func NewWalletRepository(db *gorm.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

// Create 创建钱包
func (r *WalletRepository) Create(w *domain.Wallet) error {
	return r.db.Create(w).Error
}

// GetByID 根据ID获取
func (r *WalletRepository) GetByID(id string) (*domain.Wallet, error) {
	var w domain.Wallet
	err := r.db.Where("id = ?", id).First(&w).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

// GetByUserID 根据用户ID获取
func (r *WalletRepository) GetByUserID(userID string) (*domain.Wallet, error) {
	var w domain.Wallet
	err := r.db.Where("user_id = ? AND type = ?", userID, domain.WalletTypeMain).First(&w).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

// GetByAddress 根据地址获取
func (r *WalletRepository) GetByAddress(address string) (*domain.Wallet, error) {
	var w domain.Wallet
	err := r.db.Where("address = ?", address).First(&w).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &w, nil
}

// Update 更新钱包
func (r *WalletRepository) Update(w *domain.Wallet) error {
	return r.db.Save(w).Error
}

// Delete 删除钱包
func (r *WalletRepository) Delete(id string) error {
	return r.db.Delete(&domain.Wallet{}, "id = ?", id).Error
}

// ListByUserID 列出用户所有钱包
func (r *WalletRepository) ListByUserID(userID string) ([]domain.Wallet, error) {
	var ws []domain.Wallet
	err := r.db.Where("user_id = ?", userID).Find(&ws).Error
	return ws, err
}

// GetSubWalletByID 根据ID获取子钱包
func (r *WalletRepository) GetSubWalletByID(id string) (*domain.SubWallet, error) {
	var sw domain.SubWallet
	err := r.db.Where("id = ?", id).First(&sw).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &sw, nil
}

// ListSubWalletsByUserID 列出用户所有子钱包
func (r *WalletRepository) ListSubWalletsByUserID(userID string) ([]domain.SubWallet, error) {
	var sws []domain.SubWallet
	err := r.db.Where("user_id = ?", userID).Find(&sws).Error
	return sws, err
}

// CreateSubWallet 创建子钱包
func (r *WalletRepository) CreateSubWallet(sw *domain.SubWallet) error {
	return r.db.Create(sw).Error
}
