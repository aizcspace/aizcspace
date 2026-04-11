package store

import (
	"context"
	"time"
)

// Contribution 贡献记录（在store层定义避免循环依赖）
type Contribution struct {
	ID           int64     `db:"id"`
	UserID       string    `db:"user_id"`
	UserAIID     string    `db:"user_ai_id"`
	Type         string    `db:"type"`
	Amount       float64   `db:"amount"`
	QualityScore float64   `db:"quality_score"`
	CreatedAt    time.Time `db:"created_at"`
}

// ContributionRepository 贡献度存储
type ContributionRepository struct {
	// TODO: 实现数据库连接
}

func NewContributionRepository() *ContributionRepository {
	return &ContributionRepository{}
}

// Create 创建贡献记录
func (r *ContributionRepository) Create(ctx context.Context, contrib *Contribution) error {
	// TODO: 实现数据库插入
	return nil
}

// GetByUserID 获取用户的贡献记录
func (r *ContributionRepository) GetByUserID(ctx context.Context, userID string) ([]*Contribution, error) {
	// TODO: 实现数据库查询
	return []*Contribution{}, nil
}

// GetRanking 获取贡献排行
func (r *ContributionRepository) GetRanking(ctx context.Context, limit int) ([]*Contribution, error) {
	// TODO: 实现排行查询
	return []*Contribution{}, nil
}

// SumByUserAndType 统计用户某类型贡献总量
func (r *ContributionRepository) SumByUserAndType(ctx context.Context, userID, contribType string) (float64, error) {
	// TODO: 实现统计查询
	return 0, nil
}

// CountByUser 统计用户贡献次数
func (r *ContributionRepository) CountByUser(ctx context.Context, userID string) (int64, error) {
	// TODO: 实现计数查询
	return 0, nil
}

// ContributionRecord DB模型
type ContributionRecord struct {
	ID           int64     `db:"id"`
	UserID       string    `db:"user_id"`
	UserAIID     string    `db:"user_ai_id"`
	Type         string    `db:"type"`
	Amount       float64   `db:"amount"`
	QualityScore float64   `db:"quality_score"`
	CreatedAt    time.Time `db:"created_at"`
}
