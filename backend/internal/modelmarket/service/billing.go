// Package service provides billing logic for model market
package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"gaas-platform/backend/internal/modelmarket/models"
	"gaas-platform/backend/internal/modelmarket/repository"
	"github.com/google/uuid"
)

// aitBillingService implements BillingService using the AIT dual-account system
type aitBillingService struct {
	accountRepo repository.AITAccountRepository
	txRepo      repository.AITTransactionRepository
	earningRepo repository.EarningRepository
	logger      *slog.Logger
}

// NewAITBillingService creates a real AIT billing service
func NewAITBillingService(
	accountRepo repository.AITAccountRepository,
	txRepo repository.AITTransactionRepository,
	earningRepo repository.EarningRepository,
	logger *slog.Logger,
) BillingService {
	if logger == nil {
		logger = slog.Default()
	}
	return &aitBillingService{
		accountRepo: accountRepo,
		txRepo:      txRepo,
		earningRepo: earningRepo,
		logger:      logger,
	}
}

// Spend deducts AIT from the user's account (spending first, then earnings)
func (s *aitBillingService) Spend(ctx context.Context, req *SpendRequest) error {
	if req.Amount <= 0 {
		return nil
	}

	account, err := s.accountRepo.GetOrCreateAccount(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
	}

	spendable := account.GetSpendableBalance()
	if spendable < req.Amount {
		return ErrInsufficientBalance
	}

	// Deduct from spending first, then earnings
	fromSpending := math.Min(req.Amount, account.SpendingBalance)
	fromEarnings := req.Amount - fromSpending

	now := time.Now()

	if fromSpending > 0 {
		account.SpendingBalance -= fromSpending
		account.TotalSpent += fromSpending

		tx := &models.AITTransaction{
			ID:            uuid.New().String(),
			UserID:        req.UserID,
			Type:          models.TxTypeSpend,
			Amount:        -fromSpending,
			AccountType:   "spending",
			BalanceAfter:  account.SpendingBalance,
			Reason:        req.Description,
			RelatedID:     req.ResourceID,
			RelatedUserID: req.OwnerID,
			CreatedAt:     now,
		}
		if err := s.txRepo.Create(ctx, tx); err != nil {
			s.logger.Error("failed to create spending transaction", "error", err)
		}
	}

	if fromEarnings > 0 {
		account.EarningsBalance -= fromEarnings

		tx := &models.AITTransaction{
			ID:            uuid.New().String(),
			UserID:        req.UserID,
			Type:          models.TxTypeSpend,
			Amount:        -fromEarnings,
			AccountType:   "earnings",
			BalanceAfter:  account.EarningsBalance,
			Reason:        req.Description,
			RelatedID:     req.ResourceID,
			RelatedUserID: req.OwnerID,
			CreatedAt:     now,
		}
		if err := s.txRepo.Create(ctx, tx); err != nil {
			s.logger.Error("failed to create earnings transaction", "error", err)
		}
	}

	account.TotalBalance = account.CalculateTotalBalance()
	if err := s.accountRepo.UpdateAccount(ctx, account); err != nil {
		return fmt.Errorf("failed to update account: %w", err)
	}

	s.logger.Info("ait spent",
		"user_id", req.UserID,
		"amount", req.Amount,
		"from_spending", fromSpending,
		"from_earnings", fromEarnings,
		"resource_id", req.ResourceID,
	)
	return nil
}

// GetBalance returns the user's total spendable AIT balance
func (s *aitBillingService) GetBalance(ctx context.Context, userID string) (float64, error) {
	account, err := s.accountRepo.GetOrCreateAccount(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to get account: %w", err)
	}
	return account.GetSpendableBalance(), nil
}

// RecordEarning credits the model owner's earnings account
func (s *aitBillingService) RecordEarning(ctx context.Context, req *EarningRequest) error {
	if req.Amount <= 0 {
		return nil
	}

	account, err := s.accountRepo.GetOrCreateAccount(ctx, req.OwnerID)
	if err != nil {
		return fmt.Errorf("failed to get owner account: %w", err)
	}

	account.EarningsBalance += req.Amount
	account.TotalEarned += req.Amount
	account.TotalBalance = account.CalculateTotalBalance()

	now := time.Now()

	tx := &models.AITTransaction{
		ID:            uuid.New().String(),
		UserID:        req.OwnerID,
		Type:          models.TxTypeModelEarning,
		Amount:        req.Amount,
		AccountType:   "earnings",
		BalanceAfter:  account.EarningsBalance,
		Reason:        fmt.Sprintf("模型收益: %s", req.ModelID),
		RelatedID:     req.ModelID,
		RelatedUserID: req.CallerID,
		CreatedAt:     now,
	}
	if err := s.txRepo.Create(ctx, tx); err != nil {
		s.logger.Error("failed to create earning transaction", "error", err)
	}

	if err := s.accountRepo.UpdateAccount(ctx, account); err != nil {
		return fmt.Errorf("failed to update owner account: %w", err)
	}

	// Also persist a structured earning record for reporting
	record := &models.EarningRecord{
		ID:           uuid.New().String(),
		UserID:       req.OwnerID,
		ModelID:      req.ModelID,
		CallerID:     req.CallerID,
		Amount:       req.Amount,
		GrossAmount:  req.GrossAmount,
		PlatformFee:  req.PlatformFee,
		NetAmount:    req.Amount,
		CallCount:    1,
		BalanceAfter: account.EarningsBalance,
		Period:       now.Format("2006-01"),
		CreatedAt:    now,
	}
	if err := s.earningRepo.Create(ctx, record); err != nil {
		s.logger.Error("failed to create earning record", "error", err)
	}

	s.logger.Info("ait earning recorded",
		"owner_id", req.OwnerID,
		"amount", req.Amount,
		"model_id", req.ModelID,
		"caller_id", req.CallerID,
	)
	return nil
}
