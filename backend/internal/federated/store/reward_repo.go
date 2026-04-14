package store

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Reward 奖励记录（在store层定义避免循环依赖）
type Reward struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" db:"id" json:"id"`
	UserID    string     `gorm:"size:64;not null;index" db:"user_id" json:"user_id"`
	Amount    int64      `gorm:"not null" db:"amount" json:"amount"`
	Source    string     `gorm:"size:64;not null" db:"source" json:"source"`
	Status    string     `gorm:"size:16;default:'pending'" db:"status" json:"status"`
	CreatedAt time.Time  `gorm:"autoCreateTime" db:"created_at" json:"created_at"`
	ClaimedAt *time.Time `db:"claimed_at" json:"claimed_at,omitempty"`
}

// TableName 指定表名
func (Reward) TableName() string {
	return "federated_rewards"
}

// RewardRepository 奖励存储
type RewardRepository struct {
	db *gorm.DB
}

// NewRewardRepository 创建奖励存储
func NewRewardRepository(db *gorm.DB) *RewardRepository {
	return &RewardRepository{db: db}
}

// AutoMigrate 自动迁移表结构
func (r *RewardRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&Reward{})
}

// Create 创建奖励记录
func (r *RewardRepository) Create(ctx context.Context, reward *Reward) error {
	return r.db.WithContext(ctx).Create(reward).Error
}

// GetByUserID 获取用户的奖励记录
func (r *RewardRepository) GetByUserID(ctx context.Context, userID string) ([]*Reward, error) {
	var list []*Reward
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

// GetByID 根据ID获取奖励
func (r *RewardRepository) GetByID(ctx context.Context, id int64) (*Reward, error) {
	var reward Reward
	err := r.db.WithContext(ctx).First(&reward, id).Error
	if err != nil {
		return nil, err
	}
	return &reward, nil
}

// Update 更新奖励记录
func (r *RewardRepository) Update(ctx context.Context, reward *Reward) error {
	return r.db.WithContext(ctx).Save(reward).Error
}

// GetPending 获取待领取奖励
func (r *RewardRepository) GetPending(ctx context.Context, userID string) ([]*Reward, error) {
	var list []*Reward
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, "pending").
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}
