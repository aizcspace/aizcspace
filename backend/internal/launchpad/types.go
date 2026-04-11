// Package launchpad provides AI project token launchpad functionality
package launchpad

import "time"

// ProjectStatus 项目状态
type ProjectStatus string

const (
	ProjectStatusPending   ProjectStatus = "pending"   // 待审核
	ProjectStatusPassed    ProjectStatus = "passed"    // 审核通过
	ProjectStatusRejected  ProjectStatus = "rejected"  // 审核拒绝
	ProjectStatusCrowding  ProjectStatus = "crowding"  // 众筹中
	ProjectStatusTraded    ProjectStatus = "traded"     // 已上市
)

// KYCStatus KYC状态
type KYCStatus string

const (
	KYCStatusPending  KYCStatus = "pending"  // 待审核
	KYCStatusPassed   KYCStatus = "passed"  // 通过
	KYCStatusRejected KYCStatus = "rejected" // 拒绝
)

// SaleStatus 销售状态
type SaleStatus string

const (
	SaleStatusPending  SaleStatus = "pending"  // 待开始
	SaleStatusActive   SaleStatus = "active"   // 进行中
	SaleStatusEnded    SaleStatus = "ended"    // 已结束
	SaleStatusCancelled SaleStatus = "cancelled" // 已取消
)

// Project 项目
type Project struct {
	ID            string        `gorm:"primaryKey;size:64" json:"id"`
	OwnerID       string        `gorm:"size:64;not null" json:"owner_id"`
	Name          string        `gorm:"size:256;not null" json:"name"`
	TokenAddress  string        `gorm:"size:128" json:"token_address"`
	Status        ProjectStatus `gorm:"size:16;default:pending" json:"status"`
	KYCStatus     KYCStatus     `gorm:"size:16;default:pending" json:"kyc_status"`
	MinRaise      int64         `gorm:"default:0" json:"min_raise"`       // 最低众筹额 AIZC
	MaxRaise      int64         `gorm:"default:0" json:"max_raise"`       // 最高众筹额
	StartTime     time.Time     `gorm:"not null" json:"start_time"`
	EndTime       time.Time     `gorm:"not null" json:"end_time"`
	VestingRatio  float64       `gorm:"type:decimal(5,2)" json:"vesting_ratio"` // 锁仓比例
	CreatedAt     time.Time     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time     `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 表名
func (Project) TableName() string {
	return "launchpad_projects"
}

// Sale 销售
type Sale struct {
	ID          string     `gorm:"primaryKey;size:64" json:"id"`
	ProjectID   string     `gorm:"size:64;not null;index" json:"project_id"`
	StartTime   time.Time  `gorm:"not null" json:"start_time"`
	EndTime     time.Time  `gorm:"not null" json:"end_time"`
	MinRaise    int64      `gorm:"default:0" json:"min_raise"`
	MaxRaise    int64      `gorm:"default:0" json:"max_raise"`
	Status      SaleStatus `gorm:"size:16;default:pending" json:"status"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 表名
func (Sale) TableName() string {
	return "launchpad_sales"
}

// Contribution 贡献/认购记录
type Contribution struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID string    `gorm:"size:64;not null;index" json:"project_id"`
	UserID    string    `gorm:"size:64;not null;index" json:"user_id"`
	Token     string    `gorm:"size:32;not null" json:"token"` // AIZC/USDT/BTC/ETH
	Amount    int64     `gorm:"not null" json:"amount"`
	Status    string    `gorm:"size:16;default:pending" json:"status"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 表名
func (Contribution) TableName() string {
	return "launchpad_contributions"
}

// CreateProjectRequest 创建项目请求
type CreateProjectRequest struct {
	Name         string `json:"name" binding:"required"`
	TokenAddress string `json:"token_address" binding:"required"`
	MinRaise     int64  `json:"min_raise" binding:"required"`
	MaxRaise     int64  `json:"max_raise" binding:"required"`
	StartTime    string `json:"start_time" binding:"required"`
	EndTime      string `json:"end_time" binding:"required"`
	VestingRatio float64 `json:"vesting_ratio"`
}

// ParticipateCrowdRequest 参与众筹请求
type ParticipateCrowdRequest struct {
	ProjectID string `json:"project_id" binding:"required"`
	Token     string `json:"token" binding:"required"`
	Amount    int64  `json:"amount" binding:"required"`
}
