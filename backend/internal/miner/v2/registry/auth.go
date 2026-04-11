// Package registry provides miner authentication
package registry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// AuthManager handles miner authentication
type AuthManager struct {
	db     *gorm.DB
	config *Config
}

// NewAuthManager creates a new authentication manager
func NewAuthManager(db *gorm.DB, config *Config) *AuthManager {
	return &AuthManager{
		db:     db,
		config: config,
	}
}

// AuthenticateRequest represents an authentication request
type AuthenticateRequest struct {
	MinerID   string `json:"miner_id" binding:"required"`
	Token     string `json:"token" binding:"required"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
}

// AuthenticateResponse represents an authentication response
type AuthenticateResponse struct {
	Success   bool      `json:"success"`
	MinerID   string    `json:"miner_id,omitempty"`
	TokenType string    `json:"token_type,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	Message   string    `json:"message,omitempty"`
}

// Authenticate authenticates a miner using their token
func (a *AuthManager) Authenticate(ctx context.Context, req *AuthenticateRequest) (*AuthenticateResponse, error) {
	// Find token in database
	var token AuthToken
	err := a.db.Where("token = ? AND miner_id = ?", req.Token, req.MinerID).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &AuthenticateResponse{
				Success: false,
				Message: "invalid token or miner_id",
			}, nil
		}
		return nil, err
	}

	// Check if token is expired
	if time.Now().After(token.ExpiresAt) {
		return &AuthenticateResponse{
			Success: false,
			Message: "token expired",
		}, nil
	}

	// Update last used time
	now := time.Now()
	token.LastUsedAt = &now
	a.db.Model(&token).Update("last_used_at", now)

	return &AuthenticateResponse{
		Success:   true,
		MinerID:   token.MinerID,
		TokenType: token.Type,
		ExpiresAt: token.ExpiresAt,
	}, nil
}

// GenerateToken generates a new authentication token for a miner
func (a *AuthManager) GenerateToken(minerID string, tokenType string) (*AuthToken, error) {
	// Check if miner exists
	var miner Miner
	if err := a.db.Where("id = ?", minerID).First(&miner).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("miner not found")
		}
		return nil, err
	}

	// Check if miner is active
	if miner.Status != string(StatusActive) {
		return nil, errors.New("miner is not active")
	}

	// Generate token
	tokenValue := generateSecureToken(32)

	token := &AuthToken{
		ID:        generateTokenID(),
		MinerID:   minerID,
		Token:     tokenValue,
		Type:      tokenType,
		ExpiresAt: time.Now().Add(a.config.TokenExpiry),
		CreatedAt: time.Now(),
	}

	// Save to database
	if err := a.db.Create(token).Error; err != nil {
		return nil, fmt.Errorf("failed to create token: %w", err)
	}

	return token, nil
}

// RevokeToken revokes an authentication token
func (a *AuthManager) RevokeToken(tokenID string) error {
	if err := a.db.Where("id = ?", tokenID).Delete(&AuthToken{}).Error; err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}
	return nil
}

// RevokeAllTokens revokes all tokens for a miner
func (a *AuthManager) RevokeAllTokens(minerID string) error {
	if err := a.db.Where("miner_id = ?", minerID).Delete(&AuthToken{}).Error; err != nil {
		return fmt.Errorf("failed to revoke tokens: %w", err)
	}
	return nil
}

// ListTokens returns all tokens for a miner
func (a *AuthManager) ListTokens(minerID string) ([]AuthToken, error) {
	var tokens []AuthToken
	err := a.db.Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Find(&tokens).Error
	if err != nil {
		return nil, err
	}
	return tokens, nil
}

// ValidateToken validates a token without updating usage
func (a *AuthManager) ValidateToken(tokenString string) (*AuthToken, error) {
	var token AuthToken
	err := a.db.Where("token = ?", tokenString).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}

	if time.Now().After(token.ExpiresAt) {
		return nil, errors.New("token expired")
	}

	return &token, nil
}

// RefreshToken refreshes an expired or expiring token
func (a *AuthManager) RefreshToken(tokenID string) (*AuthToken, error) {
	var token AuthToken
	err := a.db.Where("id = ?", tokenID).First(&token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("token not found")
		}
		return nil, err
	}

	// Update expiration
	token.ExpiresAt = time.Now().Add(a.config.TokenExpiry)
	err = a.db.Model(&token).Update("expires_at", token.ExpiresAt).Error
	if err != nil {
		return nil, err
	}

	return &token, nil
}

// CleanupExpiredTokens removes expired tokens from database
func (a *AuthManager) CleanupExpiredTokens() error {
	result := a.db.Where("expires_at < ?", time.Now()).Delete(&AuthToken{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// generateSecureToken generates a secure random token
func generateSecureToken(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// generateTokenID generates a unique token ID
func generateTokenID() string {
	return fmt.Sprintf("tok-%d-%s", time.Now().Unix(), randomHex(8))
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
