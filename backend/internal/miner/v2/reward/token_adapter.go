package reward

import (
	"context"

	tokenService "gaas-platform/backend/internal/token/service"
	tokenTypes "gaas-platform/backend/internal/token/types"
)

// TokenAdapter adapts the platform token.TokenService to the miner reward TokenService interface.
type TokenAdapter struct {
	svc tokenService.TokenService
}

// NewTokenAdapter creates a new token adapter for reward service.
func NewTokenAdapter(svc tokenService.TokenService) *TokenAdapter {
	return &TokenAdapter{svc: svc}
}

// MintTo deposits AIT tokens to the miner account.
func (a *TokenAdapter) MintTo(minerID string, amount int64) error {
	if amount <= 0 {
		return nil
	}
	_, err := a.svc.Deposit(context.Background(), minerID, tokenTypes.TokenTypeAIT, float64(amount))
	return err
}

// Transfer transfers AIT tokens between miner accounts.
func (a *TokenAdapter) Transfer(from, to string, amount int64) error {
	if amount <= 0 {
		return nil
	}
	_, err := a.svc.Transfer(context.Background(), from, to, tokenTypes.TokenTypeAIT, float64(amount))
	return err
}

// BalanceOf returns the AIT balance for a miner.
func (a *TokenAdapter) BalanceOf(minerID string) (int64, error) {
	balance, err := a.svc.GetBalance(context.Background(), minerID, tokenTypes.TokenTypeAIT)
	if err != nil {
		return 0, err
	}
	if balance == nil {
		return 0, nil
	}
	return int64(balance.Balance), nil
}
