package store

import (
	"context"
	"time"
)

// Reward 奖励记录（在store层定义避免循环依赖）
type Reward struct {
	ID        int64      `db:"id"`
	UserID    string     `db:"user_id"`
	Amount    int64      `db:"amount"`
	Source    string     `db:"source"`
	Status    string     `db:"status"`
	CreatedAt time.Time  `db:"created_at"`
	ClaimedAt *time.Time `db:"claimed_at"`
}

// RewardRepository 奖励存储
type RewardRepository struct {
	// TODO: 实现数据库连接
}

func NewRewardRepository() *RewardRepository {
	return &RewardRepository{}
}

// Create 创建奖励记录
func (r *RewardRepository) Create(ctx context.Context, reward *Reward) error {
	// TODO: 实现数据库插入
	return nil
}

// GetByUserID 获取用户的奖励记录
func (r *RewardRepository) GetByUserID(ctx context.Context, userID string) ([]*Reward, error) {
	// TODO: 实现数据库查询
	return []*Reward{}, nil
}

// GetByID 根据ID获取奖励
func (r *RewardRepository) GetByID(ctx context.Context, id int64) (*Reward, error) {
	// TODO: 实现数据库查询
	return nil, nil
}

// Update 更新奖励记录
func (r *RewardRepository) Update(ctx context.Context, reward *Reward) error {
	// TODO: 实现数据库更新
	return nil
}

// GetPending 获取待领取奖励
func (r *RewardRepository) GetPending(ctx context.Context, userID string) ([]*Reward, error) {
	// TODO: 实现数据库查询
	return []*Reward{}, nil
}

// RewardRecord DB模型
type RewardRecord struct {
	ID        int64     `db:"id"`
	UserID    string    `db:"user_id"`
	Amount    int64     `db:"amount"`
	Source    string    `db:"source"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	ClaimedAt time.Time `db:"claimed_at"`
}
