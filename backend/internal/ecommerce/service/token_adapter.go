package service

import (
	"context"

	tokenservice "gaas-platform/backend/internal/token/service"
	tokentypes "gaas-platform/backend/internal/token/types"
)

// TokenServiceAdapter adapts token.TokenService to ecommerce TokenServiceInterface
type TokenServiceAdapter struct {
	svc tokenservice.TokenService
}

// NewTokenServiceAdapter creates a new adapter
func NewTokenServiceAdapter(svc tokenservice.TokenService) TokenServiceInterface {
	return &TokenServiceAdapter{svc: svc}
}

// GetBalance gets user's balance for specific token type
func (a *TokenServiceAdapter) GetBalance(ctx context.Context, userID string, tokenType string) (float64, error) {
	balance, err := a.svc.GetBalance(ctx, userID, tokentypes.TokenType(tokenType))
	if err != nil {
		return 0, err
	}
	if balance == nil {
		return 0, nil
	}
	return balance.Balance, nil
}

// Transfer transfers tokens between users
func (a *TokenServiceAdapter) Transfer(ctx context.Context, fromUserID, toUserID string, tokenType string, amount float64) error {
	_, err := a.svc.Transfer(ctx, fromUserID, toUserID, tokentypes.TokenType(tokenType), amount)
	return err
}
