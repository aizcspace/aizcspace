package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// KYCLogModel KYC日志数据库模型
type KYCLogModel struct {
	ID           int64                  `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       string                 `gorm:"size:64;index:idx_kyc_logs_user_id" json:"user_id"`
	ApplyID      string                 `gorm:"size:128;index:idx_kyc_logs_apply_id" json:"apply_id"`
	Action       string                 `gorm:"size:64;not null" json:"action"`
	RequestData  map[string]interface{} `gorm:"type:jsonb" json:"request_data,omitempty"`
	ResponseData map[string]interface{} `gorm:"type:jsonb" json:"response_data,omitempty"`
	ErrorMsg     string                 `gorm:"type:text" json:"error_msg,omitempty"`
	CreatedAt    time.Time              `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (KYCLogModel) TableName() string {
	return "kyc_logs"
}

// LogRepository KYC日志仓储接口
type LogRepository interface {
	Save(ctx context.Context, log *KYCLogModel) error
	GetByApplyID(ctx context.Context, applyID string) ([]*KYCLogModel, error)
}

// GormLogRepository GORM实现的KYC日志仓储
type GormLogRepository struct {
	db *gorm.DB
}

// NewGormLogRepository 创建GORM日志仓储
func NewGormLogRepository(db *gorm.DB) *GormLogRepository {
	return &GormLogRepository{db: db}
}

// AutoMigrate 自动迁移表结构
func (r *GormLogRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&KYCLogModel{})
}

// Save 保存日志
func (r *GormLogRepository) Save(ctx context.Context, log *KYCLogModel) error {
	if err := r.db.WithContext(ctx).Create(log).Error; err != nil {
		return fmt.Errorf("failed to save kyc log: %w", err)
	}
	return nil
}

// GetByApplyID 根据申请ID获取日志
func (r *GormLogRepository) GetByApplyID(ctx context.Context, applyID string) ([]*KYCLogModel, error) {
	var logs []*KYCLogModel
	if err := r.db.WithContext(ctx).Where("apply_id = ?", applyID).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, fmt.Errorf("failed to get kyc logs by apply_id: %w", err)
	}
	return logs, nil
}

// Ensure GormLogRepository implements LogRepository
var _ LogRepository = (*GormLogRepository)(nil)
