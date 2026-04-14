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

// SubWalletService 子钱包服务
type SubWalletService struct {
	walletRepo *repository.WalletRepository
	vault      *crypto.Vault
	aptos      *chain.AptosClient
}

// NewSubWalletService 创建子钱包服务
func NewSubWalletService(walletRepo *repository.WalletRepository, vault *crypto.Vault, aptos *chain.AptosClient) *SubWalletService {
	return &SubWalletService{
		walletRepo: walletRepo,
		vault:      vault,
		aptos:      aptos,
	}
}

// Create 创建子钱包
func (s *SubWalletService) Create(ctx context.Context, userID string, resourceType domain.ResourceType) (*domain.SubWallet, error) {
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

	return sub, nil
}

// GetByID 获取子钱包
func (s *SubWalletService) GetByID(ctx context.Context, userID, id string) (*domain.SubWallet, error) {
	sw, err := s.walletRepo.GetSubWalletByID(id)
	if err != nil {
		return nil, err
	}
	if sw == nil {
		return nil, fmt.Errorf("sub wallet not found")
	}
	if sw.UserID != userID {
		return nil, fmt.Errorf("sub wallet not found")
	}
	return sw, nil
}

// ListByUserID 列出用户子钱包
func (s *SubWalletService) ListByUserID(ctx context.Context, userID string) ([]domain.SubWallet, error) {
	return s.walletRepo.ListSubWalletsByUserID(userID)
}

// GetBalance 获取子钱包余额
func (s *SubWalletService) GetBalance(ctx context.Context, address string) (int64, error) {
	return s.aptos.GetBalance(address)
}
