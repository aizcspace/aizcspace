package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/wallet/chain"
	"gaas-platform/backend/internal/wallet/crypto"
	"gaas-platform/backend/internal/wallet/domain"
	"gaas-platform/backend/internal/wallet/repository"

	"github.com/google/uuid"
)

// WalletService 钱包服务
type WalletService struct {
	walletRepo *repository.WalletRepository
	txRepo     *repository.TxRepository
	vault      *crypto.Vault
	aptos      *chain.AptosClient
	cache      *repository.Cache
}

// NewWalletService 创建钱包服务
func NewWalletService(walletRepo *repository.WalletRepository, vault *crypto.Vault, aptos *chain.AptosClient, cache *repository.Cache) *WalletService {
	return &WalletService{
		walletRepo: walletRepo,
		vault:      vault,
		aptos:      aptos,
		cache:      cache,
	}
}

// SetTxRepo 设置交易仓储
func (s *WalletService) SetTxRepo(txRepo *repository.TxRepository) {
	s.txRepo = txRepo
}

// Create 创建钱包
func (s *WalletService) Create(ctx context.Context, userID string, chainType domain.Chain) (*domain.Wallet, error) {
	// 检查是否已有钱包
	existing, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing wallet: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("wallet already exists")
	}

	// 生成密钥对
	publicKey, privateKey, err := crypto.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	// 加密私钥
	encryptedKey, err := s.vault.Encrypt(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt private key: %w", err)
	}

	// 生成地址
	address := crypto.GenerateAddress(publicKey)

	// 创建钱包
	w := &domain.Wallet{
		ID:           uuid.New().String(),
		UserID:       userID,
		Address:      address,
		Chain:        chainType,
		Type:         domain.WalletTypeMain,
		Status:       domain.WalletStatusActive,
		EncryptedKey: string(encryptedKey),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.walletRepo.Create(w); err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	return w, nil
}

// GetByUserID 获取用户钱包
func (s *WalletService) GetByUserID(ctx context.Context, userID string) (*domain.Wallet, error) {
	return s.walletRepo.GetByUserID(userID)
}

// GetBalance 获取余额
func (s *WalletService) GetBalance(ctx context.Context, userID string) (*domain.Balance, error) {
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("wallet not found")
	}

	// 从链上获取余额
	chainBalance, err := s.aptos.GetBalance(w.Address)
	if err != nil {
		// 如果获取失败，返回0
		return &domain.Balance{
			Available: 0,
			Locked:    0,
			Total:     0,
		}, nil
	}

	return &domain.Balance{
		Available: chainBalance,
		Locked:    0,
		Total:     chainBalance,
	}, nil
}

// GetTransactions 获取交易记录
func (s *WalletService) GetTransactions(ctx context.Context, userID string, limit, offset int) ([]domain.WalletTx, error) {
	if s.txRepo == nil {
		return nil, fmt.Errorf("transaction repository not initialized")
	}
	return s.txRepo.ListByUserID(userID, limit, offset)
}

// ExportKey 导出私钥
func (s *WalletService) ExportKey(ctx context.Context, userID, password string) (string, error) {
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return "", err
	}
	if w == nil {
		return "", fmt.Errorf("wallet not found")
	}

	// 解密私钥
	privateKey, err := s.vault.Decrypt([]byte(w.EncryptedKey))
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	// 用密码再次加密
	encrypted, err := s.vault.EncryptWithPassword(privateKey, password)
	if err != nil {
		return "", fmt.Errorf("failed to encrypt with password: %w", err)
	}

	return fmt.Sprintf("0x%x", encrypted), nil
}

// Backup 钱包备份
func (s *WalletService) Backup(ctx context.Context, userID, password string) (map[string]interface{}, error) {
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("wallet not found")
	}

	// 解密私钥
	privateKey, err := s.vault.Decrypt([]byte(w.EncryptedKey))
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	// 用密码加密备份
	encrypted, err := s.vault.EncryptWithPassword(privateKey, password)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt backup: %w", err)
	}

	return map[string]interface{}{
		"address":    w.Address,
		"chain":      w.Chain,
		"backup":     fmt.Sprintf("0x%x", encrypted),
		"created_at": w.CreatedAt,
		"version":    "1.0",
	}, nil
}

// CreateSubWallet 创建子钱包
func (s *WalletService) CreateSubWallet(ctx context.Context, userID string, resourceType domain.ResourceType) (*domain.SubWallet, error) {
	// 需要主钱包
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("main wallet not found")
	}

	// 生成子钱包密钥
	publicKey, privateKey, err := crypto.GenerateKeyPair()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	// 加密私钥
	encryptedKey, err := s.vault.Encrypt(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt: %w", err)
	}

	// 生成地址
	address := crypto.GenerateAddress(publicKey)

	sub := &domain.SubWallet{
		ID:           uuid.New().String(),
		WalletID:     w.ID,
		UserID:       userID,
		Address:      address,
		ResourceType: resourceType,
		Type:         domain.WalletTypeSub,
		EncryptedKey: string(encryptedKey),
		Status:       domain.WalletStatusActive,
		CreatedAt:    time.Now(),
	}

	if err := s.walletRepo.CreateSubWallet(sub); err != nil {
		return nil, fmt.Errorf("failed to create subwallet: %w", err)
	}

	return sub, nil
}
