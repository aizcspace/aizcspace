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

// TransferService 转账服务
type TransferService struct {
	txRepo     *repository.TxRepository
	walletRepo *repository.WalletRepository
	vault      *crypto.Vault
	aptos      *chain.AptosClient
	feePercent int64 // 平台抽成比例，默认10
}

// NewTransferService 创建转账服务
func NewTransferService(txRepo *repository.TxRepository, walletRepo *repository.WalletRepository, vault *crypto.Vault, aptos *chain.AptosClient, feePercent int64) *TransferService {
	if feePercent == 0 {
		feePercent = 10
	}
	return &TransferService{
		txRepo:     txRepo,
		walletRepo: walletRepo,
		vault:      vault,
		aptos:      aptos,
		feePercent: feePercent,
	}
}

// Transfer 转账
func (s *TransferService) Transfer(ctx context.Context, userID, toAddress string, amount int64, token, memo string) (*domain.WalletTx, error) {
	// 获取钱包
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("wallet not found")
	}

	// 验证地址
	if !crypto.ValidateAddress(toAddress) {
		return nil, fmt.Errorf("invalid recipient address")
	}

	// 计算平台抽成
	platformFee := amount * s.feePercent / 100
	actualAmount := amount - platformFee

	// 验证余额
	if s.aptos != nil {
		balance, err := s.aptos.GetBalance(w.Address)
		if err != nil {
			return nil, fmt.Errorf("failed to check balance: %w", err)
		}
		if balance < amount {
			return nil, fmt.Errorf("insufficient balance")
		}
	}

	// 确定token
	tokenName := token
	if tokenName == "" {
		tokenName = "AIZC"
	}

	// 创建交易记录
	tx := &domain.WalletTx{
		ID:          uuid.New().String(),
		FromAddress: w.Address,
		ToAddress:   toAddress,
		Amount:      amount,
		Token:       tokenName,
		Fee:         0,
		PlatformFee: platformFee,
		Status:      domain.TxStatusPending,
		Type:        domain.TxTypeTransfer,
		Memo:        memo,
		CreatedAt:   time.Now(),
	}

	if err := s.txRepo.Create(tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// 签名并发送交易
	signed, err := s.signTransaction(w, toAddress, actualAmount)
	if err != nil {
		tx.Status = domain.TxStatusFailed
		s.txRepo.Update(tx)
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	// 提交交易
	txHash, err := s.aptos.SubmitTransaction(w.Address, signed, nil)
	if err != nil {
		tx.Status = domain.TxStatusFailed
		s.txRepo.Update(tx)
		return nil, fmt.Errorf("failed to submit transaction: %w", err)
	}

	tx.TxHash = txHash
	tx.Status = domain.TxStatusConfirmed
	now := time.Now()
	tx.ConfirmedAt = &now
	s.txRepo.Update(tx)

	return tx, nil
}

// Withdraw 提现
func (s *TransferService) Withdraw(ctx context.Context, userID, toAddress string, amount int64, token string) (*domain.WalletTx, error) {
	// 获取钱包
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("wallet not found")
	}

	// 验证地址
	if !crypto.ValidateAddress(toAddress) {
		return nil, fmt.Errorf("invalid withdrawal address")
	}

	// 计算平台抽成
	platformFee := amount * s.feePercent / 100
	actualAmount := amount - platformFee

	// 验证余额
	if s.aptos != nil {
		balance, err := s.aptos.GetBalance(w.Address)
		if err != nil {
			return nil, fmt.Errorf("failed to check balance: %w", err)
		}
		if balance < amount {
			return nil, fmt.Errorf("insufficient balance")
		}
	}

	// 确定token
	tokenName := token
	if tokenName == "" {
		tokenName = "AIZC"
	}

	// 创建交易记录
	tx := &domain.WalletTx{
		ID:          uuid.New().String(),
		FromAddress: w.Address,
		ToAddress:   toAddress,
		Amount:      amount,
		Token:       tokenName,
		Fee:         0,
		PlatformFee: platformFee,
		Status:      domain.TxStatusPending,
		Type:        domain.TxTypeWithdraw,
		CreatedAt:   time.Now(),
	}

	if err := s.txRepo.Create(tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// 签名并发送交易
	signed, err := s.signTransaction(w, toAddress, actualAmount)
	if err != nil {
		tx.Status = domain.TxStatusFailed
		s.txRepo.Update(tx)
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	// 提交交易
	txHash, err := s.aptos.SubmitTransaction(w.Address, signed, nil)
	if err != nil {
		tx.Status = domain.TxStatusFailed
		s.txRepo.Update(tx)
		return nil, fmt.Errorf("failed to submit transaction: %w", err)
	}

	tx.TxHash = txHash
	tx.Status = domain.TxStatusConfirmed
	now := time.Now()
	tx.ConfirmedAt = &now
	s.txRepo.Update(tx)

	return tx, nil
}

// signTransaction 签名交易
func (s *TransferService) signTransaction(w *domain.Wallet, to string, amount int64) (interface{}, error) {
	// 解密私钥
	privateKey, err := s.vault.Decrypt([]byte(w.EncryptedKey))
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt private key: %w", err)
	}

	// 创建签名器
	_, err = chain.NewAptosSigner(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create signer: %w", err)
	}

	// 构建payload
	payload := map[string]interface{}{
		"type":           "entry_function_payload",
		"function":       "0x1::coin::transfer",
		"type_arguments": []string{"0x1::aptos_coin::AptosCoin"},
		"arguments":      []interface{}{to, fmt.Sprintf("%d", amount)},
	}

	return payload, nil
}

// Hold 冻结资金（预留）
func (s *TransferService) Hold(ctx context.Context, userID string, amount int64, reason string) (*domain.WalletTx, error) {
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("wallet not found")
	}

	if amount <= 0 {
		return nil, fmt.Errorf("invalid hold amount")
	}

	// 验证余额
	if s.aptos != nil {
		balance, err := s.aptos.GetBalance(w.Address)
		if err != nil {
			return nil, fmt.Errorf("failed to check balance: %w", err)
		}
		if balance < amount {
			return nil, fmt.Errorf("insufficient balance")
		}
	}

	tx := &domain.WalletTx{
		ID:          uuid.New().String(),
		FromAddress: w.Address,
		ToAddress:   w.Address,
		Amount:      amount,
		Token:       "AIZC",
		Status:      domain.TxStatusPending,
		Type:        domain.TxTypeHold,
		Memo:        reason,
		CreatedAt:   time.Now(),
	}

	if err := s.txRepo.Create(tx); err != nil {
		return nil, fmt.Errorf("failed to create hold transaction: %w", err)
	}

	return tx, nil
}

// Deduct 扣减资金
func (s *TransferService) Deduct(ctx context.Context, userID string, amount int64, reason string) (*domain.WalletTx, error) {
	w, err := s.walletRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("wallet not found")
	}

	if amount <= 0 {
		return nil, fmt.Errorf("invalid deduct amount")
	}

	tx := &domain.WalletTx{
		ID:          uuid.New().String(),
		FromAddress: w.Address,
		ToAddress:   "platform",
		Amount:      amount,
		Token:       "AIZC",
		Status:      domain.TxStatusConfirmed,
		Type:        domain.TxTypeFee,
		Memo:        reason,
		CreatedAt:   time.Now(),
	}

	if err := s.txRepo.Create(tx); err != nil {
		return nil, fmt.Errorf("failed to create deduction transaction: %w", err)
	}

	return tx, nil
}
