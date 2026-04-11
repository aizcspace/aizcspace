// Package service provides business logic for launchpad module
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrVestingNotFound     = errors.New("vesting schedule not found")
	ErrInvalidVestingType  = errors.New("invalid vesting type")
	ErrCliffNotReached     = errors.New("cliff period not reached")
	ErrNoTokensToRelease   = errors.New("no tokens to release")
	ErrVestingRevoked      = errors.New("vesting schedule has been revoked")
	ErrVestingCompleted    = errors.New("vesting schedule already completed")
	ErrNotRevocable        = errors.New("vesting schedule is not revocable")
	ErrUnauthorized        = errors.New("unauthorized access")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrInvalidVestingTime  = errors.New("invalid vesting time range")
)

// VestingType 释放类型
type VestingType uint8

const (
	VestingTypeLinear      VestingType = 1 // 线性释放
	VestingTypeStep        VestingType = 2 // 阶梯释放
	VestingTypeExponential VestingType = 3 // 指数释放
)

// VestingStatus 释放状态
type VestingStatus uint8

const (
	VestingStatusActive    VestingStatus = 1 // 进行中
	VestingStatusCompleted VestingStatus = 2 // 已完成
	VestingStatusRevoked   VestingStatus = 3 // 已撤销
)

// VestingSchedule 锁仓释放计划
type VestingSchedule struct {
	ID              string          `gorm:"primaryKey;size:64" json:"id"`
	ProjectID       string          `gorm:"size:64;not null;index" json:"project_id"`
	UserID          string          `gorm:"size:64;not null;index" json:"user_id"`
	ContractID      uint64          `gorm:"default:0" json:"contract_id"` // 链上合约ID
	Beneficiary     string          `gorm:"size:128;not null" json:"beneficiary"` // 受益人地址
	TokenAddress    string          `gorm:"size:128;not null" json:"token_address"`
	TotalAmount     int64           `gorm:"not null" json:"total_amount"`
	ReleasedAmount  int64           `gorm:"default:0" json:"released_amount"`
	StartTime       time.Time       `gorm:"not null" json:"start_time"`
	CliffDuration   int64           `json:"cliff_duration"` // 锁定期(秒)
	VestingDuration int64           `json:"vesting_duration"` // 释放期(秒)
	VestingType     VestingType     `gorm:"default:1" json:"vesting_type"`
	StepCount       uint8           `gorm:"default:0" json:"step_count"` // 阶梯数(仅阶梯释放)
	Revocable       bool            `gorm:"default:false" json:"revocable"`
	Status          VestingStatus   `gorm:"default:1" json:"status"`
	CreatedAt       time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	RevokedAt       *time.Time      `json:"revoked_at,omitempty"`
	RevokedBy       string          `gorm:"size:128" json:"revoked_by,omitempty"`
}

// TableName 表名
func (VestingSchedule) TableName() string {
	return "launchpad_vesting_schedules"
}

// VestingRelease 释放记录
type VestingRelease struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ScheduleID string    `gorm:"size:64;not null;index" json:"schedule_id"`
	Amount     int64     `gorm:"not null" json:"amount"`
	TxHash     string    `gorm:"size:128" json:"tx_hash"`
	ReleasedAt time.Time `gorm:"autoCreateTime" json:"released_at"`
}

// TableName 表名
func (VestingRelease) TableName() string {
	return "launchpad_vesting_releases"
}

// CreateVestingRequest 创建释放计划请求
type CreateVestingRequest struct {
	ProjectID       string      `json:"project_id" binding:"required"`
	UserID          string      `json:"user_id" binding:"required"`
	Beneficiary     string      `json:"beneficiary" binding:"required"`
	TokenAddress    string      `json:"token_address" binding:"required"`
	TotalAmount     int64       `json:"total_amount" binding:"required,gt=0"`
	StartTime       time.Time   `json:"start_time" binding:"required"`
	CliffDuration   int64       `json:"cliff_duration" binding:"gte=0"`
	VestingDuration int64       `json:"vesting_duration" binding:"required,gt=0"`
	VestingType     VestingType `json:"vesting_type" binding:"required,oneof=1 2 3"`
	StepCount       uint8       `json:"step_count" binding:"gte=0,lte=100"`
	Revocable       bool        `json:"revocable"`
}

// VestingProgress 释放进度
type VestingProgress struct {
	ScheduleID      string        `json:"schedule_id"`
	TotalAmount     int64         `json:"total_amount"`
	ReleasedAmount  int64         `json:"released_amount"`
	ClaimableAmount int64         `json:"claimable_amount"`
	LockedAmount    int64         `json:"locked_amount"`
	ProgressPercent float64       `json:"progress_percent"`
	Status          VestingStatus `json:"status"`
	CliffEndTime    time.Time     `json:"cliff_end_time"`
	VestingEndTime  time.Time     `json:"vesting_end_time"`
	TimeRemaining   int64         `json:"time_remaining"` // 秒
}

// VestingContractClient Vesting合约客户端接口
type VestingContractClient interface {
	CreateVesting(ctx context.Context, req *CreateVestingRequest) (uint64, error)
	ReleaseTokens(ctx context.Context, scheduleID uint64, beneficiary string) (string, error)
	RevokeVesting(ctx context.Context, scheduleID uint64, revoker string) error
	GetReleasableAmount(ctx context.Context, scheduleID uint64) (int64, error)
	GetVestingProgress(ctx context.Context, scheduleID uint64) (*VestingProgress, error)
}

// VestingService 锁仓释放服务
type VestingService struct {
	db             *gorm.DB
	logger         *slog.Logger
	contractClient VestingContractClient
}

// NewVestingService 创建Vesting服务
func NewVestingService(db *gorm.DB, logger *slog.Logger, client VestingContractClient) *VestingService {
	if logger == nil {
		logger = slog.Default()
	}
	return &VestingService{
		db:             db,
		logger:         logger,
		contractClient: client,
	}
}

// CreateSchedule 创建锁仓释放计划
func (s *VestingService) CreateSchedule(ctx context.Context, req *CreateVestingRequest) (*VestingSchedule, error) {
	// 验证参数
	if req.TotalAmount <= 0 {
		return nil, ErrInvalidAmount
	}
	if req.VestingDuration <= 0 {
		return nil, ErrInvalidVestingTime
	}
	if req.CliffDuration < 0 || req.CliffDuration > req.VestingDuration {
		return nil, ErrInvalidVestingTime
	}
	if req.VestingType == VestingTypeStep && req.StepCount == 0 {
		return nil, ErrInvalidVestingType
	}

	// 创建计划
	schedule := &VestingSchedule{
		ID:              uuid.New().String(),
		ProjectID:       req.ProjectID,
		UserID:          req.UserID,
		Beneficiary:     req.Beneficiary,
		TokenAddress:    req.TokenAddress,
		TotalAmount:     req.TotalAmount,
		ReleasedAmount:  0,
		StartTime:       req.StartTime,
		CliffDuration:   req.CliffDuration,
		VestingDuration: req.VestingDuration,
		VestingType:     req.VestingType,
		StepCount:       req.StepCount,
		Revocable:       req.Revocable,
		Status:          VestingStatusActive,
	}

	// 保存到数据库
	if err := s.db.WithContext(ctx).Create(schedule).Error; err != nil {
		s.logger.Error("failed to create vesting schedule", "error", err)
		return nil, fmt.Errorf("failed to create vesting schedule: %w", err)
	}

	// 调用合约创建链上计划
	if s.contractClient != nil {
		contractID, err := s.contractClient.CreateVesting(ctx, req)
		if err != nil {
			s.logger.Error("failed to create vesting on chain", "error", err)
			// 记录错误但不中断，可以后续同步
		} else {
			schedule.ContractID = contractID
			s.db.WithContext(ctx).Model(schedule).Update("contract_id", contractID)
		}
	}

	s.logger.Info("vesting schedule created",
		"schedule_id", schedule.ID,
		"project_id", schedule.ProjectID,
		"user_id", schedule.UserID,
	)

	return schedule, nil
}

// GetSchedule 获取释放计划
func (s *VestingService) GetSchedule(ctx context.Context, scheduleID string) (*VestingSchedule, error) {
	var schedule VestingSchedule
	if err := s.db.WithContext(ctx).First(&schedule, "id = ?", scheduleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVestingNotFound
		}
		return nil, err
	}
	return &schedule, nil
}

// GetUserSchedules 获取用户的所有释放计划
func (s *VestingService) GetUserSchedules(ctx context.Context, userID string) ([]*VestingSchedule, error) {
	var schedules []*VestingSchedule
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&schedules).Error; err != nil {
		return nil, err
	}
	return schedules, nil
}

// GetProjectSchedules 获取项目的所有释放计划
func (s *VestingService) GetProjectSchedules(ctx context.Context, projectID string) ([]*VestingSchedule, error) {
	var schedules []*VestingSchedule
	if err := s.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Order("created_at DESC").
		Find(&schedules).Error; err != nil {
		return nil, err
	}
	return schedules, nil
}

// CalculateClaimable 计算可领取数量
func (s *VestingService) CalculateClaimable(schedule *VestingSchedule) int64 {
	now := time.Now()

	// 检查状态
	if schedule.Status != VestingStatusActive {
		return 0
	}

	// 检查锁定期
	cliffEnd := schedule.StartTime.Add(time.Duration(schedule.CliffDuration) * time.Second)
	if now.Before(cliffEnd) {
		return 0
	}

	// 计算已释放数量
	vested := s.calculateVestedAmount(schedule, now)

	// 计算可领取数量
	claimable := vested - schedule.ReleasedAmount
	if claimable < 0 {
		claimable = 0
	}

	return claimable
}

// calculateVestedAmount 计算已释放数量
func (s *VestingService) calculateVestedAmount(schedule *VestingSchedule, currentTime time.Time) int64 {
	elapsed := currentTime.Sub(schedule.StartTime)
	totalDuration := time.Duration(schedule.VestingDuration) * time.Second

	if elapsed >= totalDuration {
		return schedule.TotalAmount
	}

	var vested int64
	switch schedule.VestingType {
	case VestingTypeLinear:
		vested = s.calculateLinearVesting(schedule, elapsed, totalDuration)
	case VestingTypeStep:
		vested = s.calculateStepVesting(schedule, elapsed, totalDuration)
	case VestingTypeExponential:
		vested = s.calculateExponentialVesting(schedule, elapsed, totalDuration)
	default:
		vested = s.calculateLinearVesting(schedule, elapsed, totalDuration)
	}

	if vested > schedule.TotalAmount {
		vested = schedule.TotalAmount
	}

	return vested
}

// calculateLinearVesting 线性释放计算
func (s *VestingService) calculateLinearVesting(schedule *VestingSchedule, elapsed, totalDuration time.Duration) int64 {
	if elapsed >= totalDuration {
		return schedule.TotalAmount
	}
	ratio := float64(elapsed) / float64(totalDuration)
	return int64(float64(schedule.TotalAmount) * ratio)
}

// calculateStepVesting 阶梯释放计算
func (s *VestingService) calculateStepVesting(schedule *VestingSchedule, elapsed, totalDuration time.Duration) int64 {
	if schedule.StepCount == 0 {
		return s.calculateLinearVesting(schedule, elapsed, totalDuration)
	}

	stepDuration := totalDuration / time.Duration(schedule.StepCount)
	completedSteps := int64(elapsed / stepDuration)

	if completedSteps >= int64(schedule.StepCount) {
		return schedule.TotalAmount
	}

	ratio := float64(completedSteps) / float64(schedule.StepCount)
	return int64(float64(schedule.TotalAmount) * ratio)
}

// calculateExponentialVesting 指数释放计算 (前期少，后期多)
func (s *VestingService) calculateExponentialVesting(schedule *VestingSchedule, elapsed, totalDuration time.Duration) int64 {
	if elapsed >= totalDuration {
		return schedule.TotalAmount
	}

	// 使用平方函数模拟指数增长
	progress := float64(elapsed) * 10000 / float64(totalDuration)
	vestedRatio := (progress * progress) / 10000 / 10000

	return int64(float64(schedule.TotalAmount) * vestedRatio)
}

// GetProgress 获取释放进度
func (s *VestingService) GetProgress(ctx context.Context, scheduleID string) (*VestingProgress, error) {
	schedule, err := s.GetSchedule(ctx, scheduleID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	claimable := s.CalculateClaimable(schedule)
	vested := s.calculateVestedAmount(schedule, now)

	cliffEnd := schedule.StartTime.Add(time.Duration(schedule.CliffDuration) * time.Second)
	vestingEnd := schedule.StartTime.Add(time.Duration(schedule.VestingDuration) * time.Second)

	var timeRemaining int64
	if now.Before(vestingEnd) {
		timeRemaining = int64(vestingEnd.Sub(now).Seconds())
	}

	progressPercent := float64(0)
	if schedule.TotalAmount > 0 {
		progressPercent = float64(schedule.ReleasedAmount) / float64(schedule.TotalAmount) * 100
	}

	return &VestingProgress{
		ScheduleID:      schedule.ID,
		TotalAmount:     schedule.TotalAmount,
		ReleasedAmount:  schedule.ReleasedAmount,
		ClaimableAmount: claimable,
		LockedAmount:    schedule.TotalAmount - vested,
		ProgressPercent: progressPercent,
		Status:          schedule.Status,
		CliffEndTime:    cliffEnd,
		VestingEndTime:  vestingEnd,
		TimeRemaining:   timeRemaining,
	}, nil
}

// ReleaseTokens 释放代币
func (s *VestingService) ReleaseTokens(ctx context.Context, scheduleID string, beneficiary string) (*VestingRelease, error) {
	schedule, err := s.GetSchedule(ctx, scheduleID)
	if err != nil {
		return nil, err
	}

	// 验证权限
	if schedule.Beneficiary != beneficiary {
		return nil, ErrUnauthorized
	}

	// 检查状态
	if schedule.Status == VestingStatusRevoked {
		return nil, ErrVestingRevoked
	}
	if schedule.Status == VestingStatusCompleted {
		return nil, ErrVestingCompleted
	}

	// 计算可释放数量
	claimable := s.CalculateClaimable(schedule)
	if claimable <= 0 {
		return nil, ErrNoTokensToRelease
	}

	// 调用合约释放代币
	var txHash string
	if s.contractClient != nil && schedule.ContractID > 0 {
		txHash, err = s.contractClient.ReleaseTokens(ctx, schedule.ContractID, beneficiary)
		if err != nil {
			s.logger.Error("failed to release tokens on chain", "error", err)
			return nil, fmt.Errorf("failed to release tokens: %w", err)
		}
	}

	// 更新释放记录
	release := &VestingRelease{
		ScheduleID: scheduleID,
		Amount:     claimable,
		TxHash:     txHash,
	}

	if err := s.db.WithContext(ctx).Create(release).Error; err != nil {
		s.logger.Error("failed to create release record", "error", err)
		return nil, err
	}

	// 更新计划状态
	schedule.ReleasedAmount += claimable
	if schedule.ReleasedAmount >= schedule.TotalAmount {
		schedule.Status = VestingStatusCompleted
	}

	if err := s.db.WithContext(ctx).Save(schedule).Error; err != nil {
		s.logger.Error("failed to update vesting schedule", "error", err)
		return nil, err
	}

	s.logger.Info("tokens released",
		"schedule_id", scheduleID,
		"amount", claimable,
		"tx_hash", txHash,
	)

	return release, nil
}

// RevokeSchedule 撤销释放计划
func (s *VestingService) RevokeSchedule(ctx context.Context, scheduleID string, revoker string) error {
	schedule, err := s.GetSchedule(ctx, scheduleID)
	if err != nil {
		return err
	}

	// 检查是否可撤销
	if !schedule.Revocable {
		return ErrNotRevocable
	}
	if schedule.Status != VestingStatusActive {
		return ErrVestingRevoked
	}

	// 调用合约撤销
	if s.contractClient != nil && schedule.ContractID > 0 {
		if err := s.contractClient.RevokeVesting(ctx, schedule.ContractID, revoker); err != nil {
			s.logger.Error("failed to revoke vesting on chain", "error", err)
			return fmt.Errorf("failed to revoke vesting: %w", err)
		}
	}

	// 更新状态
	now := time.Now()
	schedule.Status = VestingStatusRevoked
	schedule.RevokedAt = &now
	schedule.RevokedBy = revoker

	if err := s.db.WithContext(ctx).Save(schedule).Error; err != nil {
		s.logger.Error("failed to update vesting schedule", "error", err)
		return err
	}

	s.logger.Info("vesting schedule revoked",
		"schedule_id", scheduleID,
		"revoker", revoker,
	)

	return nil
}

// GetReleaseHistory 获取释放历史
func (s *VestingService) GetReleaseHistory(ctx context.Context, scheduleID string) ([]*VestingRelease, error) {
	var releases []*VestingRelease
	if err := s.db.WithContext(ctx).
		Where("schedule_id = ?", scheduleID).
		Order("released_at DESC").
		Find(&releases).Error; err != nil {
		return nil, err
	}
	return releases, nil
}

// BatchCreateSchedules 批量创建释放计划
func (s *VestingService) BatchCreateSchedules(ctx context.Context, reqs []*CreateVestingRequest) ([]*VestingSchedule, error) {
	schedules := make([]*VestingSchedule, 0, len(reqs))

	for _, req := range reqs {
		schedule, err := s.CreateSchedule(ctx, req)
		if err != nil {
			s.logger.Error("failed to create vesting schedule", "error", err, "user_id", req.UserID)
			continue
		}
		schedules = append(schedules, schedule)
	}

	return schedules, nil
}

// SyncWithContract 与链上合约同步状态
func (s *VestingService) SyncWithContract(ctx context.Context, scheduleID string) error {
	if s.contractClient == nil {
		return nil
	}

	schedule, err := s.GetSchedule(ctx, scheduleID)
	if err != nil {
		return err
	}

	if schedule.ContractID == 0 {
		return nil
	}

	// 获取链上进度
	progress, err := s.contractClient.GetVestingProgress(ctx, schedule.ContractID)
	if err != nil {
		return err
	}

	// 更新本地状态
	schedule.ReleasedAmount = progress.ReleasedAmount
	schedule.Status = progress.Status

	return s.db.WithContext(ctx).Save(schedule).Error
}
