// Package service provides billing business logic
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/billing/repository"
	"gaas-platform/backend/internal/billing/types"
	"github.com/google/uuid"
)

// BillingService defines billing service interface
type BillingService interface {
	// Wallet management
	GetWallet(ctx context.Context, userID string) (*types.Wallet, error)
	CreateWallet(ctx context.Context, userID string) (*types.Wallet, error)
	Deposit(ctx context.Context, userID string, amount float64) error
	DepositWithCurrency(ctx context.Context, userID string, amount float64, currency string) error
	Withdraw(ctx context.Context, userID string, amount float64) error
	WithdrawWithCurrency(ctx context.Context, userID string, amount float64, currency string) error
	ListTransactions(ctx context.Context, userID string, page, pageSize int) ([]*types.Transaction, int64, error)

	// Charging
	CreateCharge(ctx context.Context, req *CreateChargeRequest) (*types.Charge, error)
	ProcessCharge(ctx context.Context, chargeID string) error
	GetCharge(ctx context.Context, chargeID string) (*types.Charge, error)
	ListCharges(ctx context.Context, userID string) ([]*types.Charge, error)

	// Pricing
	CalculatePrice(ctx context.Context, resourceType types.ResourceType, resourceID string, amount float64) (float64, error)

	// Usage tracking
	RecordUsage(ctx context.Context, req *RecordUsageRequest) error
	GetUsageStats(ctx context.Context, userID string) (*UsageStats, error)

	// Transaction creation
	CreateTransaction(ctx context.Context, req *CreateTransactionRequest) (*types.Transaction, error)
}

// CreateChargeRequest represents create charge request
type CreateChargeRequest struct {
	UserID        string            `json:"user_id" binding:"required"`
	ResourceType  types.ResourceType `json:"resource_type" binding:"required"`
	ResourceID    string            `json:"resource_id"`
	Amount        float64           `json:"amount" binding:"required"`
	Currency      string            `json:"currency"`
	PaymentMethod types.PaymentMethod `json:"payment_method"`
	Description   string            `json:"description"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// RecordUsageRequest represents record usage request
type RecordUsageRequest struct {
	UserID       string  `json:"user_id" binding:"required"`
	ResourceType types.ResourceType `json:"resource_type" binding:"required"`
	ResourceID   string  `json:"resource_id"`
	Amount       float64 `json:"amount" binding:"required"`
	Unit         string  `json:"unit"`
}

// CreateTransactionRequest represents create transaction request
type CreateTransactionRequest struct {
	UserID      string                 `json:"user_id" binding:"required"`
	Type        types.TxType           `json:"type" binding:"required"`
	Amount      float64                `json:"amount" binding:"required"`
	Currency    string                 `json:"currency"`
	Description string                 `json:"description"`
	ReferenceID string                 `json:"reference_id"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// UsageStats represents aggregated usage statistics
type UsageStats struct {
	Period       string  `json:"period"`
	APICalls     float64 `json:"api_calls"`
	StorageGB    float64 `json:"storage_gb"`
	ComputeHours float64 `json:"compute_hours"`
}

// billingService implements BillingService
type billingService struct {
	repo   repository.BillingRepository
	logger *slog.Logger
}

// NewBillingService creates a new billing service
func NewBillingService(repo repository.BillingRepository, logger *slog.Logger) BillingService {
	if logger == nil {
		logger = slog.Default()
	}
	return &billingService{
		repo:   repo,
		logger: logger,
	}
}

// GetWallet gets user's wallet
func (s *billingService) GetWallet(ctx context.Context, userID string) (*types.Wallet, error) {
	wallet, err := s.repo.GetWallet(ctx, userID)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		// Auto-create wallet
		return s.CreateWallet(ctx, userID)
	}
	return wallet, nil
}

// CreateWallet creates a new wallet for user
func (s *billingService) CreateWallet(ctx context.Context, userID string) (*types.Wallet, error) {
	wallet := &types.Wallet{
		ID:        uuid.New().String(),
		UserID:    userID,
		AIZCBalance: 0,
		AITBalance:  0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.CreateWallet(ctx, wallet); err != nil {
		return nil, fmt.Errorf("failed to create wallet: %w", err)
	}

	s.logger.Info("wallet created", "user_id", userID, "wallet_id", wallet.ID)
	return wallet, nil
}

// Deposit adds funds to wallet (default currency: AIZC)
func (s *billingService) Deposit(ctx context.Context, userID string, amount float64) error {
	return s.DepositWithCurrency(ctx, userID, amount, "AIZC")
}

// DepositWithCurrency adds funds to wallet with specified currency
func (s *billingService) DepositWithCurrency(ctx context.Context, userID string, amount float64, currency string) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	wallet, err := s.GetWallet(ctx, userID)
	if err != nil {
		return err
	}

	// Update balance
	if err := s.repo.UpdateBalance(ctx, userID, amount, currency); err != nil {
		return err
	}

	// Record transaction
	tx := &types.Transaction{
		ID:          uuid.New().String(),
		WalletID:    wallet.ID,
		UserID:      userID,
		Type:        types.TxTypeDeposit,
		Amount:      amount,
		Currency:    currency,
		Description: fmt.Sprintf("Deposit %f %s", amount, currency),
		CreatedAt:   time.Now(),
	}

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		s.logger.Error("failed to create deposit transaction", "error", err)
	}

	s.logger.Info("deposit completed", "user_id", userID, "amount", amount, "currency", currency)
	return nil
}

// Withdraw removes funds from wallet (default currency: AIZC)
func (s *billingService) Withdraw(ctx context.Context, userID string, amount float64) error {
	return s.WithdrawWithCurrency(ctx, userID, amount, "AIZC")
}

// WithdrawWithCurrency removes funds from wallet with specified currency
func (s *billingService) WithdrawWithCurrency(ctx context.Context, userID string, amount float64, currency string) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	wallet, err := s.GetWallet(ctx, userID)
	if err != nil {
		return err
	}

	// Check balance
	switch currency {
	case "AIZC":
		if wallet.AIZCBalance < amount {
			return errors.New("insufficient AIZC balance")
		}
	case "AIT":
		if wallet.AITBalance < amount {
			return errors.New("insufficient AIT balance")
		}
	default:
		return errors.New("unsupported currency")
	}

	// Update balance (negative amount)
	if err := s.repo.UpdateBalance(ctx, userID, -amount, currency); err != nil {
		return err
	}

	// Record transaction
	tx := &types.Transaction{
		ID:          uuid.New().String(),
		WalletID:    wallet.ID,
		UserID:      userID,
		Type:        types.TxTypeWithdraw,
		Amount:      -amount,
		Currency:    currency,
		Description: fmt.Sprintf("Withdraw %f %s", amount, currency),
		CreatedAt:   time.Now(),
	}

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		s.logger.Error("failed to create withdraw transaction", "error", err)
	}

	s.logger.Info("withdraw completed", "user_id", userID, "amount", amount, "currency", currency)
	return nil
}

// CreateCharge creates a new charge
func (s *billingService) CreateCharge(ctx context.Context, req *CreateChargeRequest) (*types.Charge, error) {
	// Calculate price
	price, err := s.CalculatePrice(ctx, req.ResourceType, req.ResourceID, req.Amount)
	if err != nil {
		return nil, err
	}

	currency := req.Currency
	if currency == "" {
		currency = "AIZC"
	}

	charge := &types.Charge{
		ID:            uuid.New().String(),
		UserID:        req.UserID,
		ResourceType:  req.ResourceType,
		ResourceID:    req.ResourceID,
		Amount:        price,
		Currency:      currency,
		Status:        types.ChargeStatusPending,
		PaymentMethod: req.PaymentMethod,
		Description:   req.Description,
		Metadata:      types.JSONB(req.Metadata),
		UsageAmount:   req.Amount,
		UsageUnit:     "",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.repo.CreateCharge(ctx, charge); err != nil {
		return nil, fmt.Errorf("failed to create charge: %w", err)
	}

	s.logger.Info("charge created", "charge_id", charge.ID, "user_id", req.UserID, "amount", price)
	return charge, nil
}

// ProcessCharge processes payment for a charge
func (s *billingService) ProcessCharge(ctx context.Context, chargeID string) error {
	charge, err := s.repo.GetCharge(ctx, chargeID)
	if err != nil {
		return err
	}
	if charge == nil {
		return errors.New("charge not found")
	}

	if charge.Status != types.ChargeStatusPending {
		return errors.New("charge is not pending")
	}

	wallet, err := s.GetWallet(ctx, charge.UserID)
	if err != nil {
		return err
	}

	// Check balance
	var balance float64
	switch charge.Currency {
	case "AIZC":
		balance = wallet.AIZCBalance
	case "AIT":
		balance = wallet.AITBalance
	}

	if balance < charge.Amount {
		charge.Status = types.ChargeStatusFailed
		now := time.Now()
		charge.FailedAt = &now
		if err := s.repo.UpdateCharge(ctx, charge); err != nil {
			s.logger.Error("failed to update charge status", "error", err)
		}
		return errors.New("insufficient balance")
	}

	// Deduct balance
	if err := s.repo.UpdateBalance(ctx, charge.UserID, -charge.Amount, charge.Currency); err != nil {
		return err
	}

	// Update charge status
	charge.Status = types.ChargeStatusSuccess
	now := time.Now()
	charge.PaidAt = &now
	if err := s.repo.UpdateCharge(ctx, charge); err != nil {
		s.logger.Error("failed to update charge status", "error", err)
	}

	// Record transaction
	tx := &types.Transaction{
		ID:          uuid.New().String(),
		WalletID:    wallet.ID,
		UserID:      charge.UserID,
		Type:        types.TxTypeCharge,
		Amount:      -charge.Amount,
		Currency:    charge.Currency,
		Balance:     balance - charge.Amount,
		Description: charge.Description,
		ReferenceID: charge.ID,
		CreatedAt:   time.Now(),
	}

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		s.logger.Error("failed to create charge transaction", "error", err)
	}

	s.logger.Info("charge processed", "charge_id", chargeID, "amount", charge.Amount)
	return nil
}

// GetCharge gets a charge by ID
func (s *billingService) GetCharge(ctx context.Context, chargeID string) (*types.Charge, error) {
	return s.repo.GetCharge(ctx, chargeID)
}

// ListCharges lists charges for a user
func (s *billingService) ListCharges(ctx context.Context, userID string) ([]*types.Charge, error) {
	charges, _, err := s.repo.ListCharges(ctx, userID, 1, 100)
	return charges, err
}

// ListTransactions lists wallet transactions
func (s *billingService) ListTransactions(ctx context.Context, userID string, page, pageSize int) ([]*types.Transaction, int64, error) {
	return s.repo.ListTransactions(ctx, userID, page, pageSize)
}

// CalculatePrice calculates price based on pricing tiers
func (s *billingService) CalculatePrice(ctx context.Context, resourceType types.ResourceType, resourceID string, amount float64) (float64, error) {
	tier, err := s.repo.GetPricingTier(ctx, resourceType, resourceID, amount)
	if err != nil {
		return 0, err
	}
	if tier == nil {
		// Default pricing
		return amount * 0.001, nil // Default: 0.001 AIZC per unit
	}

	return amount * tier.UnitPrice, nil
}

// RecordUsage records resource usage
func (s *billingService) RecordUsage(ctx context.Context, req *RecordUsageRequest) error {
	record := &types.UsageRecord{
		ID:           uuid.New().String(),
		UserID:       req.UserID,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		Amount:       req.Amount,
		Unit:         req.Unit,
		Status:       "unbilled",
		RecordedAt:   time.Now(),
		CreatedAt:    time.Now(),
	}

	if err := s.repo.CreateUsageRecord(ctx, record); err != nil {
		return fmt.Errorf("failed to record usage: %w", err)
	}

	return nil
}

// GetUsageStats aggregates usage records for a user
func (s *billingService) GetUsageStats(ctx context.Context, userID string) (*UsageStats, error) {
	records, err := s.repo.GetUnbilledUsage(ctx, userID, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get usage records: %w", err)
	}

	stats := &UsageStats{
		Period: "monthly",
	}
	for _, r := range records {
		switch r.ResourceType {
		case types.ResourceTypeAPI:
			stats.APICalls += r.Amount
		case types.ResourceTypeStorage:
			if r.Unit == "MB" {
				stats.StorageGB += r.Amount / 1024
			} else {
				stats.StorageGB += r.Amount
			}
		case types.ResourceTypeCompute:
			if r.Unit == "minutes" {
				stats.ComputeHours += r.Amount / 60
			} else {
				stats.ComputeHours += r.Amount
			}
		}
	}

	return stats, nil
}

// CreateTransaction creates a new transaction and updates wallet balance
func (s *billingService) CreateTransaction(ctx context.Context, req *CreateTransactionRequest) (*types.Transaction, error) {
	wallet, err := s.GetWallet(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	currency := req.Currency
	if currency == "" {
		currency = "AIZC"
	}

	// Calculate balance change based on transaction type
	var balanceChange float64
	switch req.Type {
	case types.TxTypeDeposit, types.TxTypeReward:
		balanceChange = req.Amount
	case types.TxTypeWithdraw, types.TxTypeCharge, types.TxTypeTransfer:
		balanceChange = -req.Amount
	case types.TxTypeRefund:
		balanceChange = req.Amount
	default:
		balanceChange = req.Amount
	}

	// Check sufficient balance for outgoing transactions
	if balanceChange < 0 {
		var balance float64
		switch currency {
		case "AIZC":
			balance = wallet.AIZCBalance
		case "AIT":
			balance = wallet.AITBalance
		}
		if balance < -balanceChange {
			return nil, errors.New("insufficient balance")
		}
	}

	// Update wallet balance
	if err := s.repo.UpdateBalance(ctx, req.UserID, balanceChange, currency); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	// Calculate new balance for transaction record
	var newBalance float64
	switch currency {
	case "AIZC":
		newBalance = wallet.AIZCBalance + balanceChange
	case "AIT":
		newBalance = wallet.AITBalance + balanceChange
	}

	// Create transaction
	tx := &types.Transaction{
		ID:          uuid.New().String(),
		WalletID:    wallet.ID,
		UserID:      req.UserID,
		Type:        req.Type,
		Amount:      balanceChange,
		Currency:    currency,
		Balance:     newBalance,
		Description: req.Description,
		ReferenceID: req.ReferenceID,
		Metadata:    types.JSONB(req.Metadata),
		CreatedAt:   time.Now(),
	}

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	s.logger.Info("transaction created",
		"tx_id", tx.ID,
		"user_id", req.UserID,
		"type", req.Type,
		"amount", req.Amount,
		"currency", currency,
	)

	return tx, nil
}
