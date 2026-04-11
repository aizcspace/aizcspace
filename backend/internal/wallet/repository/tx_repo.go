package repository

import (
	"gaas-platform/backend/internal/wallet/domain"

	"gorm.io/gorm"
)

// TxRepository 交易记录仓储
type TxRepository struct {
	db *gorm.DB
}

// NewTxRepository 创建交易记录仓储
func NewTxRepository(db *gorm.DB) *TxRepository {
	return &TxRepository{db: db}
}

// Create 创建交易记录
func (r *TxRepository) Create(tx *domain.WalletTx) error {
	return r.db.Create(tx).Error
}

// GetByID 根据ID获取
func (r *TxRepository) GetByID(id string) (*domain.WalletTx, error) {
	var tx domain.WalletTx
	err := r.db.Where("id = ?", id).First(&tx).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &tx, nil
}

// GetByTxHash 根据交易哈希获取
func (r *TxRepository) GetByTxHash(hash string) (*domain.WalletTx, error) {
	var tx domain.WalletTx
	err := r.db.Where("tx_hash = ?", hash).First(&tx).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &tx, nil
}

// Update 更新交易
func (r *TxRepository) Update(tx *domain.WalletTx) error {
	return r.db.Save(tx).Error
}

// ListByUserID 列出用户交易记录
func (r *TxRepository) ListByUserID(userID string, limit, offset int) ([]domain.WalletTx, error) {
	var txs []domain.WalletTx
	query := r.db.Where("from_address IN (SELECT address FROM wallets WHERE user_id = ?) OR to_address IN (SELECT address FROM wallets WHERE user_id = ?)", userID, userID).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&txs).Error
	return txs, err
}

// ListByAddress 列出地址的交易记录
func (r *TxRepository) ListByAddress(address string, limit, offset int) ([]domain.WalletTx, error) {
	var txs []domain.WalletTx
	query := r.db.Where("from_address = ? OR to_address = ?", address, address).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&txs).Error
	return txs, err
}

// CountByStatus 统计状态数量
func (r *TxRepository) CountByStatus(status domain.TxStatus) (int64, error) {
	var count int64
	err := r.db.Model(&domain.WalletTx{}).Where("status = ?", status).Count(&count).Error
	return count, err
}
