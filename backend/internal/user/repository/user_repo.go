// Package repository provides data access for user domain
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gaas-platform/backend/internal/user/domain"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")

// UserRepository 用户数据访问层
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓储
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// AutoMigrate 自动创建/更新 users 表结构
func (r *UserRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&domain.User{})
}

// Create 创建用户
func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	result := r.db.WithContext(ctx).Create(user)
	if result.Error != nil {
		return fmt.Errorf("failed to create user: %w", result.Error)
	}
	return nil
}

// GetByID 根据 ID 查询用户
func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	result := r.db.WithContext(ctx).Where("id = ?", id).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", result.Error)
	}
	return &user, nil
}

// GetByKeycloakID 根据 Keycloak sub 查询用户（Google/GitHub/密码登录）
func (r *UserRepository) GetByKeycloakID(ctx context.Context, keycloakID string) (*domain.User, error) {
	var user domain.User
	result := r.db.WithContext(ctx).Where("keycloak_id = ?", keycloakID).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get user by keycloak_id: %w", result.Error)
	}
	return &user, nil
}

// GetByArbitrumAddress 根据 Arbitrum 地址查询用户（MetaMask 登录）
func (r *UserRepository) GetByArbitrumAddress(ctx context.Context, address string) (*domain.User, error) {
	var user domain.User
	result := r.db.WithContext(ctx).Where("arbitrum_address = ?", address).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get user by arbitrum_address: %w", result.Error)
	}
	return &user, nil
}

// GetByEmail 根据邮箱查询用户
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	result := r.db.WithContext(ctx).Where("email = ?", email).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", result.Error)
	}
	return &user, nil
}

// Update 更新用户
func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	result := r.db.WithContext(ctx).Save(user)
	if result.Error != nil {
		return fmt.Errorf("failed to update user: %w", result.Error)
	}
	return nil
}

// UpdateAizcWallet 更新用户的 AIZC 钱包信息
func (r *UserRepository) UpdateAizcWallet(ctx context.Context, userID, walletID, aizcAddress string) error {
	result := r.db.WithContext(ctx).Model(&domain.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"aizc_wallet_id": walletID,
			"aizc_address":   aizcAddress,
		})
	if result.Error != nil {
		return fmt.Errorf("failed to update aizc wallet: %w", result.Error)
	}
	return nil
}

// LinkArbitrumAddress 绑定 Arbitrum 地址到已有用户
func (r *UserRepository) LinkArbitrumAddress(ctx context.Context, userID, address string) error {
	result := r.db.WithContext(ctx).Model(&domain.User{}).
		Where("id = ?", userID).
		Update("arbitrum_address", address)
	if result.Error != nil {
		return fmt.Errorf("failed to link arbitrum address: %w", result.Error)
	}
	return nil
}

// ===== Session Management =====

// CreateSession creates a new user session
func (r *UserRepository) CreateSession(ctx context.Context, session *domain.UserSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

// GetSessionByID gets a session by its ID
func (r *UserRepository) GetSessionByID(ctx context.Context, sessionID string) (*domain.UserSession, error) {
	var session domain.UserSession
	result := r.db.WithContext(ctx).Where("id = ?", sessionID).First(&session)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &session, nil
}

// GetActiveSessionsByUserID gets all active sessions for a user
func (r *UserRepository) GetActiveSessionsByUserID(ctx context.Context, userID string) ([]domain.UserSession, error) {
	var sessions []domain.UserSession
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND expires_at > ?", userID, time.Now()).
		Order("created_at DESC").
		Find(&sessions).Error
	return sessions, err
}

// DeleteSession deletes a specific session
func (r *UserRepository) DeleteSession(ctx context.Context, sessionID string) error {
	return r.db.WithContext(ctx).Where("id = ?", sessionID).Delete(&domain.UserSession{}).Error
}

// DeleteOtherSessions deletes all sessions except the specified one for a user
func (r *UserRepository) DeleteOtherSessions(ctx context.Context, userID, sessionID string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND id != ?", userID, sessionID).
		Delete(&domain.UserSession{}).Error
}

// ===== Password Reset =====

// CreatePasswordResetToken creates a new password reset token
func (r *UserRepository) CreatePasswordResetToken(ctx context.Context, token *domain.PasswordResetToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

// GetPasswordResetToken gets a valid unused token by its token hash
func (r *UserRepository) GetPasswordResetToken(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error) {
	var token domain.PasswordResetToken
	result := r.db.WithContext(ctx).
		Where("token_hash = ? AND expires_at > ? AND used_at IS NULL", tokenHash, time.Now()).
		First(&token)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &token, nil
}

// MarkPasswordResetTokenUsed marks a token as used
func (r *UserRepository) MarkPasswordResetTokenUsed(ctx context.Context, tokenID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&domain.PasswordResetToken{}).
		Where("id = ?", tokenID).Update("used_at", &now).Error
}
