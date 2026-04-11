// AIZC/AIT 双代币系统
// GAAS Platform Token Economy

package token

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrWalletNotFound      = errors.New("wallet not found")
)

// TokenType 代币类型
type TokenType string

const (
	TokenTypeAIZC TokenType = "AIZC" // 平台代币
	TokenTypeAIT  TokenType = "AIT"  // 应用代币
)

// Wallet 钱包
type Wallet struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID    string    `json:"user_id" gorm:"uniqueIndex;not null"`
	AIZC      float64   `json:"aizc" gorm:"default:0"`
	AIT       float64   `json:"ait" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 表名
func (Wallet) TableName() string {
	return "wallets"
}

// HasSufficientBalance 检查余额
func (w *Wallet) HasSufficientBalance(tokenType TokenType, amount float64) bool {
	switch tokenType {
	case TokenTypeAIZC:
		return w.AIZC >= amount
	case TokenTypeAIT:
		return w.AIT >= amount
	default:
		return false
	}
}

// Deduct 扣除代币
func (w *Wallet) Deduct(tokenType TokenType, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	switch tokenType {
	case TokenTypeAIZC:
		if w.AIZC < amount {
			return ErrInsufficientBalance
		}
		w.AIZC -= amount
	case TokenTypeAIT:
		if w.AIT < amount {
			return ErrInsufficientBalance
		}
		w.AIT -= amount
	default:
		return ErrInvalidAmount
	}

	return nil
}

// Add 增加代币
func (w *Wallet) Add(tokenType TokenType, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	switch tokenType {
	case TokenTypeAIZC:
		w.AIZC += amount
	case TokenTypeAIT:
		w.AIT += amount
	default:
		return ErrInvalidAmount
	}

	return nil
}

// Transaction 交易记录
type Transaction struct {
	ID            string        `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	FromWalletID  string        `json:"from_wallet_id" gorm:"index"`
	ToWalletID    string        `json:"to_wallet_id" gorm:"index"`
	TokenType     TokenType     `json:"token_type" gorm:"index"`
	Amount        float64       `json:"amount"`
	Fee           float64       `json:"fee"`
	TransactionType string      `json:"transaction_type" gorm:"index"`
	ReferenceID   string        `json:"reference_id" gorm:"index"` // 关联业务ID
	Description   string        `json:"description"`
	Status        string        `json:"status" gorm:"default:'pending'"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// TableName 表名
func (Transaction) TableName() string {
	return "token_transactions"
}

// TransactionType 交易类型
const (
	TxTypeTransfer      = "transfer"
	TxTypeDeposit       = "deposit"
	TxTypeWithdrawal    = "withdrawal"
	TxTypeFee           = "fee"
	TxTypeReward        = "reward"
	TxTypeSkillUsage    = "skill_usage"
	TxTypeModelUsage    = "model_usage"
	TxTypeAPICall       = "api_call"
	TxTypeStaking       = "staking"
	TxTypeUnstaking     = "unstaking"
	TxTypeMiningReward  = "mining_reward"
)

// Service 代币服务
type Service struct {
	db *gorm.DB
}

// NewService 创建代币服务
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// GetOrCreateWallet 获取或创建钱包
func (s *Service) GetOrCreateWallet(ctx context.Context, userID string) (*Wallet, error) {
	var wallet Wallet
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建新钱包
			wallet = Wallet{
				UserID: userID,
				AIZC:   0,
				AIT:    0,
			}
			if err := s.db.WithContext(ctx).Create(&wallet).Error; err != nil {
				return nil, err
			}
			return &wallet, nil
		}
		return nil, err
	}
	return &wallet, nil
}

// GetBalance 获取余额
func (s *Service) GetBalance(ctx context.Context, userID string, tokenType TokenType) (float64, error) {
	wallet, err := s.GetOrCreateWallet(ctx, userID)
	if err != nil {
		return 0, err
	}

	switch tokenType {
	case TokenTypeAIZC:
		return wallet.AIZC, nil
	case TokenTypeAIT:
		return wallet.AIT, nil
	default:
		return 0, ErrInvalidAmount
	}
}

// CheckBalance 检查余额
func (s *Service) CheckBalance(ctx context.Context, userID string, tokenType TokenType, amount float64) error {
	balance, err := s.GetBalance(ctx, userID, tokenType)
	if err != nil {
		return err
	}

	if balance < amount {
		return ErrInsufficientBalance
	}

	return nil
}

// Transfer 转账
func (s *Service) Transfer(ctx context.Context, fromUserID, toUserID string, tokenType TokenType, amount float64, description string) (*Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	// 获取双方钱包
	fromWallet, err := s.GetOrCreateWallet(ctx, fromUserID)
	if err != nil {
		return nil, err
	}

	toWallet, err := s.GetOrCreateWallet(ctx, toUserID)
	if err != nil {
		return nil, err
	}

	// 创建交易记录
	tx := &Transaction{
		FromWalletID:  fromWallet.ID,
		ToWalletID:    toWallet.ID,
		TokenType:     tokenType,
		Amount:        amount,
		Fee:           0,
		TransactionType: TxTypeTransfer,
		Description:   description,
		Status:        "pending",
	}

	// 执行转账 (使用事务)
	err = s.db.WithContext(ctx).Transaction(func(txDB *gorm.DB) error {
		// 扣除转出方
		if err := fromWallet.Deduct(tokenType, amount); err != nil {
			return err
		}
		if err := txDB.Save(fromWallet).Error; err != nil {
			return err
		}

		// 增加转入方
		if err := toWallet.Add(tokenType, amount); err != nil {
			return err
		}
		if err := txDB.Save(toWallet).Error; err != nil {
			return err
		}

		// 保存交易记录
		tx.Status = "completed"
		return txDB.Create(tx).Error
	})

	if err != nil {
		return nil, err
	}

	return tx, nil
}

// Deduct 扣除代币
func (s *Service) Deduct(ctx context.Context, userID string, tokenType TokenType, amount float64, txType string, referenceID string, description string) (*Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	wallet, err := s.GetOrCreateWallet(ctx, userID)
	if err != nil {
		return nil, err
	}

	tx := &Transaction{
		FromWalletID:  wallet.ID,
		TokenType:     tokenType,
		Amount:        amount,
		TransactionType: txType,
		ReferenceID:   referenceID,
		Description:   description,
		Status:        "pending",
	}

	err = s.db.WithContext(ctx).Transaction(func(txDB *gorm.DB) error {
		if err := wallet.Deduct(tokenType, amount); err != nil {
			return err
		}
		if err := txDB.Save(wallet).Error; err != nil {
			return err
		}

		tx.Status = "completed"
		return txDB.Create(tx).Error
	})

	if err != nil {
		return nil, err
	}

	return tx, nil
}

// Add 增加代币
func (s *Service) Add(ctx context.Context, userID string, tokenType TokenType, amount float64, txType string, referenceID string, description string) (*Transaction, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	wallet, err := s.GetOrCreateWallet(ctx, userID)
	if err != nil {
		return nil, err
	}

	tx := &Transaction{
		ToWalletID:    wallet.ID,
		TokenType:     tokenType,
		Amount:        amount,
		TransactionType: txType,
		ReferenceID:   referenceID,
		Description:   description,
		Status:        "completed",
	}

	err = s.db.WithContext(ctx).Transaction(func(txDB *gorm.DB) error {
		if err := wallet.Add(tokenType, amount); err != nil {
			return err
		}
		if err := txDB.Save(wallet).Error; err != nil {
			return err
		}

		return txDB.Create(tx).Error
	})

	if err != nil {
		return nil, err
	}

	return tx, nil
}

// GetTransactionHistory 获取交易历史
func (s *Service) GetTransactionHistory(ctx context.Context, userID string, tokenType TokenType, page, pageSize int) ([]Transaction, int64, error) {
	wallet, err := s.GetOrCreateWallet(ctx, userID)
	if err != nil {
		return nil, 0, err
	}

	var transactions []Transaction
	var total int64

	query := s.db.WithContext(ctx).Model(&Transaction{}).
		Where("(from_wallet_id = ? OR to_wallet_id = ?)", wallet.ID, wallet.ID)

	if tokenType != "" {
		query = query.Where("token_type = ?", tokenType)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}
