// Package service provides business logic for token module
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/token/repository"
	"gaas-platform/backend/internal/token/types"
	"github.com/google/uuid"
)

// TokenService defines token business logic interface
type TokenService interface {
	// Balance operations
	GetBalance(ctx context.Context, userID string, tokenType types.TokenType) (*types.Balance, error)
	GetBalances(ctx context.Context, userID string) ([]*types.Balance, error)

	// Transaction operations
	Deposit(ctx context.Context, userID string, tokenType types.TokenType, amount float64) (*types.Transaction, error)
	Withdraw(ctx context.Context, userID string, tokenType types.TokenType, amount float64) (*types.Transaction, error)
	Transfer(ctx context.Context, fromUserID, toUserID string, tokenType types.TokenType, amount float64) (*types.Transaction, error)
	Purchase(ctx context.Context, userID string, tokenType types.TokenType, amount float64, resourceID string) (*types.Transaction, error)
	ListTransactions(ctx context.Context, userID string, page, pageSize int) ([]*types.Transaction, int64, error)

	// Staking operations
	Stake(ctx context.Context, userID string, tokenType types.TokenType, amount float64, period int) (*types.Staking, error)
	Unstake(ctx context.Context, stakingID string) error
	ListStakings(ctx context.Context, userID string, page, pageSize int) ([]*types.Staking, int64, error)
	GetStaking(ctx context.Context, stakingID string) (*types.Staking, error)
	ProcessMaturedStakings(ctx context.Context) error
}

// tokenService implements TokenService
type tokenService struct {
	repo   repository.TokenRepository
	logger *slog.Logger
}

// NewTokenService creates a new token service
func NewTokenService(repo repository.TokenRepository, logger *slog.Logger) TokenService {
	if logger == nil {
		logger = slog.Default()
	}
	return &tokenService{
		repo:   repo,
		logger: logger,
	}
}

// GetBalance gets user's balance for specific token type
func (s *tokenService) GetBalance(ctx context.Context, userID string, tokenType types.TokenType) (*types.Balance, error) {
	balance, err := s.repo.GetBalance(ctx, userID, tokenType)
	if err != nil {
		return nil, err
	}
	if balance == nil {
		// Return empty balance
		return &types.Balance{
			UserID:    userID,
			TokenType: tokenType,
			Balance:   0,
			Frozen:    0,
			TotalIn:   0,
			TotalOut:  0,
		}, nil
	}
	return balance, nil
}

// GetBalances gets all balances for user
func (s *tokenService) GetBalances(ctx context.Context, userID string) ([]*types.Balance, error) {
	return s.repo.GetBalancesByUserID(ctx, userID)
}

// Deposit adds tokens to user balance
func (s *tokenService) Deposit(ctx context.Context, userID string, tokenType types.TokenType, amount float64) (*types.Transaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Get or create balance
	balance, err := s.repo.GetBalance(ctx, userID, tokenType)
	if err != nil {
		return nil, err
	}

	if balance == nil {
		balance = &types.Balance{
			ID:        uuid.New().String(),
			UserID:    userID,
			TokenType: tokenType,
			Balance:   0,
		}
		if err := s.repo.CreateBalance(ctx, balance); err != nil {
			return nil, fmt.Errorf("failed to create balance: %w", err)
		}
	}

	// Create transaction
	tx := &types.Transaction{
		ID:            uuid.New().String(),
		UserID:        userID,
		TokenType:     tokenType,
		Type:          types.TransactionTypeDeposit,
		Amount:        amount,
		BalanceBefore: balance.Balance,
		BalanceAfter:  balance.Balance + amount,
		ReferenceID:   "",
		Description:   "Deposit",
		CreatedAt:     time.Now(),
	}

	// Update balance
	balance.Balance += amount
	balance.TotalIn += amount
	balance.UpdatedAt = time.Now()

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	s.logger.Info("deposit completed",
		"user_id", userID,
		"token_type", tokenType,
		"amount", amount,
	)

	return tx, nil
}

// Withdraw removes tokens from user balance
func (s *tokenService) Withdraw(ctx context.Context, userID string, tokenType types.TokenType, amount float64) (*types.Transaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Get balance
	balance, err := s.repo.GetBalance(ctx, userID, tokenType)
	if err != nil {
		return nil, err
	}
	if balance == nil || balance.Balance < amount {
		return nil, errors.New("insufficient balance")
	}

	// Create transaction
	tx := &types.Transaction{
		ID:            uuid.New().String(),
		UserID:        userID,
		TokenType:     tokenType,
		Type:          types.TransactionTypeWithdraw,
		Amount:        amount,
		BalanceBefore: balance.Balance,
		BalanceAfter:  balance.Balance - amount,
		ReferenceID:   "",
		Description:   "Withdraw",
		CreatedAt:     time.Now(),
	}

	// Update balance
	balance.Balance -= amount
	balance.TotalOut += amount
	balance.UpdatedAt = time.Now()

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	s.logger.Info("withdraw completed",
		"user_id", userID,
		"token_type", tokenType,
		"amount", amount,
	)

	return tx, nil
}

// Transfer transfers tokens between users
func (s *tokenService) Transfer(ctx context.Context, fromUserID, toUserID string, tokenType types.TokenType, amount float64) (*types.Transaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	if fromUserID == toUserID {
		return nil, errors.New("cannot transfer to self")
	}

	// Check sender balance
	fromBalance, err := s.repo.GetBalance(ctx, fromUserID, tokenType)
	if err != nil {
		return nil, err
	}
	if fromBalance == nil || fromBalance.Balance < amount {
		return nil, errors.New("insufficient balance")
	}

	// Get or create receiver balance
	toBalance, err := s.repo.GetBalance(ctx, toUserID, tokenType)
	if err != nil {
		return nil, err
	}
	if toBalance == nil {
		toBalance = &types.Balance{
			ID:        uuid.New().String(),
			UserID:    toUserID,
			TokenType: tokenType,
			Balance:   0,
		}
		if err := s.repo.CreateBalance(ctx, toBalance); err != nil {
			return nil, fmt.Errorf("failed to create receiver balance: %w", err)
		}
	}

	// Create transaction for sender
	tx := &types.Transaction{
		ID:            uuid.New().String(),
		UserID:        fromUserID,
		TokenType:     tokenType,
		Type:          types.TransactionTypeTransfer,
		Amount:        -amount,
		BalanceBefore: fromBalance.Balance,
		BalanceAfter:  fromBalance.Balance - amount,
		ReferenceID:   toUserID,
		Description:   fmt.Sprintf("Transfer to %s", toUserID),
		CreatedAt:     time.Now(),
	}

	// Update sender balance
	fromBalance.Balance -= amount
	fromBalance.TotalOut += amount
	fromBalance.UpdatedAt = time.Now()

	// Update receiver balance
	toBalance.Balance += amount
	toBalance.TotalIn += amount
	toBalance.UpdatedAt = time.Now()

	// Create transaction for receiver
	receiverTx := &types.Transaction{
		ID:            uuid.New().String(),
		UserID:        toUserID,
		TokenType:     tokenType,
		Type:          types.TransactionTypeTransfer,
		Amount:        amount,
		BalanceBefore: toBalance.Balance - amount,
		BalanceAfter:  toBalance.Balance,
		ReferenceID:   fromUserID,
		Description:   fmt.Sprintf("Transfer from %s", fromUserID),
		CreatedAt:     time.Now(),
	}

	// Save all
	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}
	if err := s.repo.CreateTransaction(ctx, receiverTx); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBalance(ctx, fromBalance); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBalance(ctx, toBalance); err != nil {
		return nil, err
	}

	s.logger.Info("transfer completed",
		"from", fromUserID,
		"to", toUserID,
		"token_type", tokenType,
		"amount", amount,
	)

	return tx, nil
}

// Purchase handles purchase transaction
func (s *tokenService) Purchase(ctx context.Context, userID string, tokenType types.TokenType, amount float64, resourceID string) (*types.Transaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	// Check balance
	balance, err := s.repo.GetBalance(ctx, userID, tokenType)
	if err != nil {
		return nil, err
	}
	if balance == nil || balance.Balance < amount {
		return nil, errors.New("insufficient balance")
	}

	// Create transaction
	tx := &types.Transaction{
		ID:            uuid.New().String(),
		UserID:        userID,
		TokenType:     tokenType,
		Type:          types.TransactionTypePurchase,
		Amount:        amount,
		BalanceBefore: balance.Balance,
		BalanceAfter:  balance.Balance - amount,
		ReferenceID:   resourceID,
		Description:   fmt.Sprintf("Purchase resource %s", resourceID),
		CreatedAt:     time.Now(),
	}

	// Update balance
	balance.Balance -= amount
	balance.TotalOut += amount
	balance.UpdatedAt = time.Now()

	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return nil, err
	}

	s.logger.Info("purchase completed",
		"user_id", userID,
		"resource_id", resourceID,
		"token_type", tokenType,
		"amount", amount,
	)

	return tx, nil
}

// ListTransactions lists user transactions
func (s *tokenService) ListTransactions(ctx context.Context, userID string, page, pageSize int) ([]*types.Transaction, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListTransactions(ctx, userID, "", page, pageSize)
}

// Stake creates a new staking
func (s *tokenService) Stake(ctx context.Context, userID string, tokenType types.TokenType, amount float64, period int) (*types.Staking, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	if period <= 0 {
		return nil, errors.New("period must be positive")
	}

	// Check balance
	balance, err := s.repo.GetBalance(ctx, userID, tokenType)
	if err != nil {
		return nil, err
	}
	if balance == nil || balance.Balance < amount {
		return nil, errors.New("insufficient balance")
	}

	// Calculate APY and reward (simplified)
	apy := 0.05 // 5% base APY
	if period >= 90 {
		apy = 0.15 // 15% for 3 months
	} else if period >= 30 {
		apy = 0.10 // 10% for 1 month
	}
	reward := amount * apy * float64(period) / 365.0

	// Create staking
	staking := &types.Staking{
		ID:        uuid.New().String(),
		UserID:    userID,
		TokenType: tokenType,
		Amount:    amount,
		Period:    period,
		APY:       apy,
		Reward:    reward,
		Status:    types.StakingStatusActive,
		CreatedAt: time.Now(),
		MaturesAt: time.Now().AddDate(0, 0, period),
	}

	// Update balance
	balance.Balance -= amount
	balance.Frozen += amount
	balance.UpdatedAt = time.Now()

	if err := s.repo.CreateStaking(ctx, staking); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return nil, err
	}

	s.logger.Info("staking created",
		"user_id", userID,
		"staking_id", staking.ID,
		"token_type", tokenType,
		"amount", amount,
		"period", period,
		"apy", apy,
	)

	return staking, nil
}

// Unstake withdraws staking after maturity
func (s *tokenService) Unstake(ctx context.Context, stakingID string) error {
	staking, err := s.repo.GetStakingByID(ctx, stakingID)
	if err != nil {
		return err
	}
	if staking == nil {
		return errors.New("staking not found")
	}
	if staking.Status != types.StakingStatusMatured {
		return errors.New("staking not matured")
	}

	// Get balance
	balance, err := s.repo.GetBalance(ctx, staking.UserID, staking.TokenType)
	if err != nil {
		return err
	}
	if balance == nil {
		return errors.New("balance not found")
	}

	// Update staking
	now := time.Now()
	staking.Status = types.StakingStatusWithdrawn
	staking.CompletedAt = &now

	// Update balance (return principal + reward)
	totalReturn := staking.Amount + staking.Reward
	balance.Balance += totalReturn
	balance.Frozen -= staking.Amount
	balance.UpdatedAt = time.Now()

	// Create reward transaction
	tx := &types.Transaction{
		ID:            uuid.New().String(),
		UserID:        staking.UserID,
		TokenType:     staking.TokenType,
		Type:          types.TransactionTypeReward,
		Amount:        totalReturn,
		BalanceBefore: balance.Balance - totalReturn,
		BalanceAfter:  balance.Balance,
		ReferenceID:   staking.ID,
		Description:   fmt.Sprintf("Staking reward (principal + %f)", staking.Reward),
		CreatedAt:     time.Now(),
	}

	if err := s.repo.UpdateStaking(ctx, staking); err != nil {
		return err
	}
	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return err
	}
	if err := s.repo.CreateTransaction(ctx, tx); err != nil {
		return err
	}

	s.logger.Info("staking withdrawn",
		"staking_id", staking.ID,
		"user_id", staking.UserID,
		"amount", staking.Amount,
		"reward", staking.Reward,
	)

	return nil
}

// ListStakings lists user stakings
func (s *tokenService) ListStakings(ctx context.Context, userID string, page, pageSize int) ([]*types.Staking, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.ListStakings(ctx, userID, page, pageSize)
}

// GetStaking gets staking by ID
func (s *tokenService) GetStaking(ctx context.Context, stakingID string) (*types.Staking, error) {
	return s.repo.GetStakingByID(ctx, stakingID)
}

// ProcessMaturedStakings processes matured stakings
func (s *tokenService) ProcessMaturedStakings(ctx context.Context) error {
	// This would be called by a cron job
	// For now, just log that it was called
	s.logger.Info("processing matured stakings")
	return nil
}
