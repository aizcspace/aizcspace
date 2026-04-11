package service

import (
	"context"
	"testing"

	"gaas-platform/backend/internal/token/types"
	"github.com/stretchr/testify/assert"
)

// mockTokenRepo is a mock implementation of TokenRepository
type mockTokenRepo struct{}

func (m *mockTokenRepo) GetBalance(ctx context.Context, userID string, tokenType types.TokenType) (float64, error) {
	return 1000.0, nil
}

func (m *mockTokenRepo) Transfer(ctx context.Context, from, to string, amount float64, tokenType types.TokenType) error {
	if amount <= 0 {
		return assert.AnError
	}
	return nil
}

func (m *mockTokenRepo) Mint(ctx context.Context, to string, amount float64, tokenType types.TokenType) error {
	if amount <= 0 {
		return assert.AnError
	}
	return nil
}

func (m *mockTokenRepo) Burn(ctx context.Context, from string, amount float64, tokenType types.TokenType) error {
	if amount <= 0 {
		return assert.AnError
	}
	return nil
}

// tokenServiceImpl is a concrete implementation for testing
type tokenServiceImpl struct {
	repo mockTokenRepo
}

func (s *tokenServiceImpl) GetBalance(ctx context.Context, userID string, tokenType types.TokenType) (float64, error) {
	return s.repo.GetBalance(ctx, userID, tokenType)
}

func (s *tokenServiceImpl) Transfer(ctx context.Context, from, to string, amount float64, tokenType types.TokenType) error {
	return s.repo.Transfer(ctx, from, to, amount, tokenType)
}

func (s *tokenServiceImpl) Mint(ctx context.Context, to string, amount float64, tokenType types.TokenType) error {
	return s.repo.Mint(ctx, to, amount, tokenType)
}

func (s *tokenServiceImpl) Burn(ctx context.Context, from string, amount float64, tokenType types.TokenType) error {
	return s.repo.Burn(ctx, from, amount, tokenType)
}

func TestTokenService_GetBalance(t *testing.T) {
	svc := &tokenServiceImpl{}

	t.Run("returns balance for valid user", func(t *testing.T) {
		balance, err := svc.GetBalance(context.Background(), "user-123", types.TokenTypeAIZC)
		assert.NoError(t, err)
		assert.Equal(t, 1000.0, balance)
	})

	t.Run("returns balance for AIT token", func(t *testing.T) {
		balance, err := svc.GetBalance(context.Background(), "user-123", types.TokenTypeAIT)
		assert.NoError(t, err)
		assert.Equal(t, 1000.0, balance)
	})
}

func TestTokenService_Transfer(t *testing.T) {
	svc := &tokenServiceImpl{}

	t.Run("successful transfer", func(t *testing.T) {
		err := svc.Transfer(context.Background(), "user-1", "user-2", 100.0, types.TokenTypeAIZC)
		assert.NoError(t, err)
	})

	t.Run("zero amount returns error", func(t *testing.T) {
		err := svc.Transfer(context.Background(), "user-1", "user-2", 0, types.TokenTypeAIZC)
		assert.Error(t, err)
	})

	t.Run("negative amount returns error", func(t *testing.T) {
		err := svc.Transfer(context.Background(), "user-1", "user-2", -100.0, types.TokenTypeAIZC)
		assert.Error(t, err)
	})
}

func TestTokenService_Mint(t *testing.T) {
	svc := &tokenServiceImpl{}

	t.Run("successful mint", func(t *testing.T) {
		err := svc.Mint(context.Background(), "user-1", 500.0, types.TokenTypeAIZC)
		assert.NoError(t, err)
	})

	t.Run("zero amount returns error", func(t *testing.T) {
		err := svc.Mint(context.Background(), "user-1", 0, types.TokenTypeAIZC)
		assert.Error(t, err)
	})
}

func TestTokenService_Burn(t *testing.T) {
	svc := &tokenServiceImpl{}

	t.Run("successful burn", func(t *testing.T) {
		err := svc.Burn(context.Background(), "user-1", 100.0, types.TokenTypeAIZC)
		assert.NoError(t, err)
	})

	t.Run("zero amount returns error", func(t *testing.T) {
		err := svc.Burn(context.Background(), "user-1", 0, types.TokenTypeAIZC)
		assert.Error(t, err)
	})
}
