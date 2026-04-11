// Package repository provides data access for user domain
package repository

import (
	"context"
	"errors"
	"fmt"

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
