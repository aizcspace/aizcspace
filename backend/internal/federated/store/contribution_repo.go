package store

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Contribution 贡献记录（在store层定义避免循环依赖）
type Contribution struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" db:"id" json:"id"`
	UserID       string    `gorm:"size:64;not null;index" db:"user_id" json:"user_id"`
	UserAIID     string    `gorm:"size:128;not null" db:"user_ai_id" json:"user_ai_id"`
	Type         string    `gorm:"size:32;not null" db:"type" json:"type"`
	Amount       float64   `gorm:"not null" db:"amount" json:"amount"`
	QualityScore float64   `gorm:"not null" db:"quality_score" json:"quality_score"`
	CreatedAt    time.Time `gorm:"autoCreateTime" db:"created_at" json:"created_at"`
}

// TableName 指定表名
func (Contribution) TableName() string {
	return "federated_contributions"
}

// ContributionRepository 贡献度存储
type ContributionRepository struct {
	db *gorm.DB
}

// NewContributionRepository 创建贡献度存储
func NewContributionRepository(db *gorm.DB) *ContributionRepository {
	return &ContributionRepository{db: db}
}

// AutoMigrate 自动迁移表结构
func (r *ContributionRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&Contribution{})
}

// Create 创建贡献记录
func (r *ContributionRepository) Create(ctx context.Context, contrib *Contribution) error {
	return r.db.WithContext(ctx).Create(contrib).Error
}

// GetByUserID 获取用户的贡献记录
func (r *ContributionRepository) GetByUserID(ctx context.Context, userID string) ([]*Contribution, error) {
	var list []*Contribution
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

// GetRanking 获取贡献排行
func (r *ContributionRepository) GetRanking(ctx context.Context, limit int) ([]*Contribution, error) {
	var list []*Contribution
	err := r.db.WithContext(ctx).
		Order("(amount * quality_score) DESC").
		Limit(limit).
		Find(&list).Error
	return list, err
}

// SumByUserAndType 统计用户某类型贡献总量
func (r *ContributionRepository) SumByUserAndType(ctx context.Context, userID, contribType string) (float64, error) {
	var total float64
	err := r.db.WithContext(ctx).
		Model(&Contribution{}).
		Where("user_id = ? AND type = ?", userID, contribType).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}

// CountByUser 统计用户贡献次数
func (r *ContributionRepository) CountByUser(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&Contribution{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}
