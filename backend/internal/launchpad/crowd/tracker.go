// Package crowd provides crowdfunding functionality for launchpad
package crowd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"gorm.io/gorm"
)

var (
	ErrMilestoneNotFound   = errors.New("milestone not found")
	ErrInvalidMilestone    = errors.New("invalid milestone")
	ErrMilestoneReached    = errors.New("milestone already reached")
	ErrTrackerNotFound     = errors.New("tracker not found")
	ErrInvalidProgress     = errors.New("invalid progress")
)

// MilestoneType 里程碑类型
type MilestoneType string

const (
	MilestoneTypeSoftCap    MilestoneType = "soft_cap"     // 软顶
	MilestoneTypeHardCap    MilestoneType = "hard_cap"     // 硬顶
	MilestoneTypePercentage MilestoneType = "percentage"   // 百分比
	MilestoneTypeAmount     MilestoneType = "amount"       // 金额
	MilestoneTypeTime       MilestoneType = "time"         // 时间点
)

// MilestoneStatus 里程碑状态
type MilestoneStatus string

const (
	MilestoneStatusPending   MilestoneStatus = "pending"
	MilestoneStatusReached   MilestoneStatus = "reached"
	MilestoneStatusMissed    MilestoneStatus = "missed"
	MilestoneStatusCancelled MilestoneStatus = "cancelled"
)

// CrowdSaleStatus 众筹销售状态
type CrowdSaleStatus string

const (
	CrowdSaleStatusPending   CrowdSaleStatus = "pending"
	CrowdSaleStatusActive    CrowdSaleStatus = "active"
	CrowdSaleStatusPaused    CrowdSaleStatus = "paused"
	CrowdSaleStatusEnded     CrowdSaleStatus = "ended"
	CrowdSaleStatusSuccess   CrowdSaleStatus = "success"
	CrowdSaleStatusFailed    CrowdSaleStatus = "failed"
	CrowdSaleStatusCancelled CrowdSaleStatus = "cancelled"
)

// Milestone 里程碑
type Milestone struct {
	ID          uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID   string          `gorm:"size:64;not null;index" json:"project_id"`
	SaleID      string          `gorm:"size:64;not null;index" json:"sale_id"`
	Name        string          `gorm:"size:256;not null" json:"name"`
	Description string          `gorm:"type:text" json:"description,omitempty"`
	Type        MilestoneType   `gorm:"size:16;not null" json:"type"`
	TargetValue int64           `json:"target_value"` // 目标值(金额或百分比)
	Status      MilestoneStatus `gorm:"size:16;default:'pending'" json:"status"`
	ReachedAt   *time.Time      `json:"reached_at,omitempty"`
	NotifyUsers bool            `gorm:"default:true" json:"notify_users"`
	CreatedAt   time.Time       `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 表名
func (Milestone) TableName() string {
	return "launchpad_milestones"
}

// CrowdProgress 众筹进度
type CrowdProgress struct {
	ID               uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID        string          `gorm:"size:64;not null;index" json:"project_id"`
	SaleID           string          `gorm:"size:64;not null;index" json:"sale_id"`
	TotalRaised      int64           `gorm:"default:0" json:"total_raised"`
	TargetAmount     int64           `json:"target_amount"`
	ParticipantCount int             `gorm:"default:0" json:"participant_count"`
	ProgressPercent  float64         `gorm:"type:decimal(5,2)" json:"progress_percent"`
	Status           CrowdSaleStatus `gorm:"size:16;default:'pending'" json:"status"`
	StartTime        time.Time       `json:"start_time"`
	EndTime          time.Time       `json:"end_time"`
	LastUpdated      time.Time       `gorm:"autoUpdateTime" json:"last_updated"`
}

// TableName 表名
func (CrowdProgress) TableName() string {
	return "launchpad_crowd_progress"
}

// ProgressHistory 进度历史
type ProgressHistory struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID   string    `gorm:"size:64;not null;index" json:"project_id"`
	SaleID      string    `gorm:"size:64;not null;index" json:"sale_id"`
	Amount      int64     `json:"amount"`
	TotalRaised int64     `json:"total_raised"`
	Action      string    `gorm:"size:32" json:"action"` // contribute/withdraw/refund
	UserID      string    `gorm:"size:64" json:"user_id"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 表名
func (ProgressHistory) TableName() string {
	return "launchpad_progress_history"
}

// FailureRecord 失败记录
type FailureRecord struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID    string    `gorm:"size:64;not null;index" json:"project_id"`
	SaleID       string    `gorm:"size:64;not null" json:"sale_id"`
	Reason       string    `gorm:"type:text" json:"reason"`
	RefundStatus string    `gorm:"size:16;default:'pending'" json:"refund_status"`
	RefundTxHash string    `gorm:"size:128" json:"refund_tx_hash,omitempty"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
}

// TableName 表名
func (FailureRecord) TableName() string {
	return "launchpad_failure_records"
}

// CreateMilestoneRequest 创建里程碑请求
type CreateMilestoneRequest struct {
	ProjectID   string        `json:"project_id" binding:"required"`
	SaleID      string        `json:"sale_id" binding:"required"`
	Name        string        `json:"name" binding:"required"`
	Description string        `json:"description"`
	Type        MilestoneType `json:"type" binding:"required"`
	TargetValue int64         `json:"target_value" binding:"required"`
	NotifyUsers bool          `json:"notify_users"`
}

// ProgressUpdate 进度更新
type ProgressUpdate struct {
	ProjectID   string    `json:"project_id"`
	SaleID      string    `json:"sale_id"`
	Amount      int64     `json:"amount"`
	Action      string    `json:"action"`
	UserID      string    `json:"user_id"`
	TotalRaised int64     `json:"total_raised"`
	Timestamp   time.Time `json:"timestamp"`
}

// ProgressStats 进度统计
type ProgressStats struct {
	ProjectID           string         `json:"project_id"`
	SaleID              string         `json:"sale_id"`
	TotalRaised         int64          `json:"total_raised"`
	TargetAmount        int64          `json:"target_amount"`
	ProgressPercent     float64        `json:"progress_percent"`
	ParticipantCount    int            `json:"participant_count"`
	AverageContribution float64        `json:"average_contribution"`
	TimeElapsed         int64          `json:"time_elapsed"` // 秒
	TimeRemaining       int64          `json:"time_remaining"` // 秒
	Status              CrowdSaleStatus     `json:"status"`
	Milestones          []*Milestone   `json:"milestones,omitempty"`
	RecentHistory       []*ProgressHistory `json:"recent_history,omitempty"`
}

// NotificationHandler 通知处理器
type NotificationHandler func(ctx context.Context, event string, data interface{}) error

// Tracker 众筹进度追踪器
type Tracker struct {
	db              *gorm.DB
	logger          *slog.Logger
	notifyHandler   NotificationHandler
	milestoneCache  map[string][]*Milestone
}

// NewTracker 创建追踪器
func NewTracker(db *gorm.DB, logger *slog.Logger, handler NotificationHandler) *Tracker {
	if logger == nil {
		logger = slog.Default()
	}
	return &Tracker{
		db:             db,
		logger:         logger,
		notifyHandler:  handler,
		milestoneCache: make(map[string][]*Milestone),
	}
}

// CreateMilestone 创建里程碑
func (t *Tracker) CreateMilestone(ctx context.Context, req *CreateMilestoneRequest) (*Milestone, error) {
	// 验证里程碑类型
	if !t.isValidMilestoneType(req.Type) {
		return nil, ErrInvalidMilestone
	}

	milestone := &Milestone{
		ProjectID:   req.ProjectID,
		SaleID:      req.SaleID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		TargetValue: req.TargetValue,
		Status:      MilestoneStatusPending,
		NotifyUsers: req.NotifyUsers,
	}

	if err := t.db.WithContext(ctx).Create(milestone).Error; err != nil {
		t.logger.Error("failed to create milestone", "error", err)
		return nil, fmt.Errorf("failed to create milestone: %w", err)
	}

	t.logger.Info("milestone created",
		"milestone_id", milestone.ID,
		"project_id", req.ProjectID,
		"sale_id", req.SaleID,
	)

	// 清除缓存
	t.clearMilestoneCache(req.ProjectID, req.SaleID)

	return milestone, nil
}

// GetMilestone 获取里程碑
func (t *Tracker) GetMilestone(ctx context.Context, milestoneID uint64) (*Milestone, error) {
	var milestone Milestone
	if err := t.db.WithContext(ctx).First(&milestone, milestoneID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMilestoneNotFound
		}
		return nil, err
	}
	return &milestone, nil
}

// GetMilestones 获取里程碑列表
func (t *Tracker) GetMilestones(ctx context.Context, projectID, saleID string) ([]*Milestone, error) {
	cacheKey := fmt.Sprintf("%s:%s", projectID, saleID)

	// 检查缓存
	if cached, ok := t.milestoneCache[cacheKey]; ok {
		return cached, nil
	}

	var milestones []*Milestone
	if err := t.db.WithContext(ctx).
		Where("project_id = ? AND sale_id = ?", projectID, saleID).
		Order("target_value ASC").
		Find(&milestones).Error; err != nil {
		return nil, err
	}

	// 更新缓存
	t.milestoneCache[cacheKey] = milestones

	return milestones, nil
}

// UpdateMilestoneStatus 更新里程碑状态
func (t *Tracker) UpdateMilestoneStatus(ctx context.Context, milestoneID uint64, status MilestoneStatus) error {
	milestone, err := t.GetMilestone(ctx, milestoneID)
	if err != nil {
		return err
	}

	if milestone.Status == MilestoneStatusReached {
		return ErrMilestoneReached
	}

	updates := map[string]interface{}{
		"status": status,
	}

	if status == MilestoneStatusReached {
		now := time.Now()
		updates["reached_at"] = &now

		// 发送通知
		if milestone.NotifyUsers && t.notifyHandler != nil {
			go t.notifyHandler(context.Background(), "milestone_reached", milestone)
		}
	}

	if err := t.db.WithContext(ctx).Model(&Milestone{}).
		Where("id = ?", milestoneID).
		Updates(updates).Error; err != nil {
		return err
	}

	t.clearMilestoneCache(milestone.ProjectID, milestone.SaleID)

	t.logger.Info("milestone status updated",
		"milestone_id", milestoneID,
		"status", status,
	)

	return nil
}

// DeleteMilestone 删除里程碑
func (t *Tracker) DeleteMilestone(ctx context.Context, milestoneID uint64) error {
	milestone, err := t.GetMilestone(ctx, milestoneID)
	if err != nil {
		return err
	}

	if err := t.db.WithContext(ctx).Delete(&Milestone{}, milestoneID).Error; err != nil {
		return err
	}

	t.clearMilestoneCache(milestone.ProjectID, milestone.SaleID)
	return nil
}

// InitializeProgress 初始化众筹进度
func (t *Tracker) InitializeProgress(ctx context.Context, projectID, saleID string, targetAmount int64, startTime, endTime time.Time) (*CrowdProgress, error) {
	progress := &CrowdProgress{
		ProjectID:       projectID,
		SaleID:          saleID,
		TotalRaised:     0,
		TargetAmount:    targetAmount,
		ParticipantCount: 0,
		ProgressPercent: 0,
		Status:          CrowdSaleStatusPending,
		StartTime:       startTime,
		EndTime:         endTime,
	}

	if err := t.db.WithContext(ctx).Create(progress).Error; err != nil {
		return nil, err
	}

	return progress, nil
}

// GetProgress 获取众筹进度
func (t *Tracker) GetProgress(ctx context.Context, projectID, saleID string) (*CrowdProgress, error) {
	var progress CrowdProgress
	if err := t.db.WithContext(ctx).
		Where("project_id = ? AND sale_id = ?", projectID, saleID).
		First(&progress).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTrackerNotFound
		}
		return nil, err
	}
	return &progress, nil
}

// UpdateProgress 更新众筹进度
func (t *Tracker) UpdateProgress(ctx context.Context, update *ProgressUpdate) error {
	progress, err := t.GetProgress(ctx, update.ProjectID, update.SaleID)
	if err != nil {
		return err
	}

	// 更新金额
	oldRaised := progress.TotalRaised

	switch update.Action {
	case "contribute":
		progress.TotalRaised += update.Amount
		progress.ParticipantCount++
	case "withdraw":
		progress.TotalRaised -= update.Amount
	case "refund":
		progress.TotalRaised -= update.Amount
	}

	// 计算百分比
	if progress.TargetAmount > 0 {
		progress.ProgressPercent = float64(progress.TotalRaised) / float64(progress.TargetAmount) * 100
		if progress.ProgressPercent > 100 {
			progress.ProgressPercent = 100
		}
	}

	// 更新状态
	if progress.Status == CrowdSaleStatusPending && time.Now().After(progress.StartTime) {
		progress.Status = CrowdSaleStatusActive
	}

	// 保存进度
	if err := t.db.WithContext(ctx).Save(progress).Error; err != nil {
		return err
	}

	// 记录历史
	history := &ProgressHistory{
		ProjectID:   update.ProjectID,
		SaleID:      update.SaleID,
		Amount:      update.Amount,
		TotalRaised: progress.TotalRaised,
		Action:      update.Action,
		UserID:      update.UserID,
	}
	t.db.WithContext(ctx).Create(history)

	// 检查里程碑
	go t.checkMilestones(update.ProjectID, update.SaleID, oldRaised, progress.TotalRaised)

	t.logger.Info("progress updated",
		"project_id", update.ProjectID,
		"sale_id", update.SaleID,
		"action", update.Action,
		"amount", update.Amount,
		"total_raised", progress.TotalRaised,
	)

	return nil
}

// checkMilestones 检查里程碑
func (t *Tracker) checkMilestones(projectID, saleID string, oldRaised, newRaised int64) {
	ctx := context.Background()

	milestones, err := t.GetMilestones(ctx, projectID, saleID)
	if err != nil {
		return
	}

	for _, milestone := range milestones {
		if milestone.Status != MilestoneStatusPending {
			continue
		}

		reached := false

		switch milestone.Type {
		case MilestoneTypeAmount:
			if newRaised >= milestone.TargetValue && oldRaised < milestone.TargetValue {
				reached = true
			}
		case MilestoneTypePercentage:
			// 需要获取目标金额来计算百分比
			progress, _ := t.GetProgress(ctx, projectID, saleID)
			if progress != nil && progress.TargetAmount > 0 {
				targetPercent := float64(milestone.TargetValue)
				oldPercent := float64(oldRaised) / float64(progress.TargetAmount) * 100
				newPercent := float64(newRaised) / float64(progress.TargetAmount) * 100

				if newPercent >= targetPercent && oldPercent < targetPercent {
					reached = true
				}
			}
		}

		if reached {
			t.UpdateMilestoneStatus(ctx, milestone.ID, MilestoneStatusReached)
		}
	}
}

// GetProgressStats 获取进度统计
func (t *Tracker) GetProgressStats(ctx context.Context, projectID, saleID string) (*ProgressStats, error) {
	progress, err := t.GetProgress(ctx, projectID, saleID)
	if err != nil {
		return nil, err
	}

	milestones, _ := t.GetMilestones(ctx, projectID, saleID)

	// 获取最近历史
	var history []*ProgressHistory
	t.db.WithContext(ctx).
		Where("project_id = ? AND sale_id = ?", projectID, saleID).
		Order("created_at DESC").
		Limit(10).
		Find(&history)

	// 计算时间
	now := time.Now()
	var timeElapsed, timeRemaining int64

	if now.After(progress.StartTime) {
		timeElapsed = int64(now.Sub(progress.StartTime).Seconds())
	}

	if now.Before(progress.EndTime) {
		timeRemaining = int64(progress.EndTime.Sub(now).Seconds())
	}

	// 计算平均贡献
	avgContribution := 0.0
	if progress.ParticipantCount > 0 {
		avgContribution = float64(progress.TotalRaised) / float64(progress.ParticipantCount)
	}

	return &ProgressStats{
		ProjectID:           projectID,
		SaleID:              saleID,
		TotalRaised:         progress.TotalRaised,
		TargetAmount:        progress.TargetAmount,
		ProgressPercent:     progress.ProgressPercent,
		ParticipantCount:    progress.ParticipantCount,
		AverageContribution: avgContribution,
		TimeElapsed:         timeElapsed,
		TimeRemaining:       timeRemaining,
		Status:              progress.Status,
		Milestones:          milestones,
		RecentHistory:       history,
	}, nil
}

// GetProgressHistory 获取进度历史
func (t *Tracker) GetProgressHistory(ctx context.Context, projectID, saleID string, limit int) ([]*ProgressHistory, error) {
	if limit <= 0 {
		limit = 50
	}

	var history []*ProgressHistory
	if err := t.db.WithContext(ctx).
		Where("project_id = ? AND sale_id = ?", projectID, saleID).
		Order("created_at DESC").
		Limit(limit).
		Find(&history).Error; err != nil {
		return nil, err
	}
	return history, nil
}

// RecordFailure 记录失败
func (t *Tracker) RecordFailure(ctx context.Context, projectID, saleID, reason string) (*FailureRecord, error) {
	record := &FailureRecord{
		ProjectID:    projectID,
		SaleID:       saleID,
		Reason:       reason,
		RefundStatus: "pending",
	}

	if err := t.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, err
	}

	// 更新众筹状态为失败
	t.db.WithContext(ctx).Model(&CrowdProgress{}).
		Where("project_id = ? AND sale_id = ?", projectID, saleID).
		Update("status", CrowdSaleStatusFailed)

	// 发送通知
	if t.notifyHandler != nil {
		go t.notifyHandler(context.Background(), "crowd_failed", record)
	}

	t.logger.Error("crowdfunding failed recorded",
		"project_id", projectID,
		"sale_id", saleID,
		"reason", reason,
	)

	return record, nil
}

// UpdateRefundStatus 更新退款状态
func (t *Tracker) UpdateRefundStatus(ctx context.Context, failureID uint64, status, txHash string) error {
	now := time.Now()
	return t.db.WithContext(ctx).Model(&FailureRecord{}).
		Where("id = ?", failureID).
		Updates(map[string]interface{}{
			"refund_status":  status,
			"refund_tx_hash": txHash,
			"resolved_at":    &now,
		}).Error
}

// GetFailureRecords 获取失败记录
func (t *Tracker) GetFailureRecords(ctx context.Context, projectID, saleID string) ([]*FailureRecord, error) {
	var records []*FailureRecord
	if err := t.db.WithContext(ctx).
		Where("project_id = ? AND sale_id = ?", projectID, saleID).
		Order("created_at DESC").
		Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// EndCrowdfunding 结束众筹
func (t *Tracker) EndCrowdfunding(ctx context.Context, projectID, saleID string, success bool) error {
	status := CrowdSaleStatusFailed
	if success {
		status = CrowdSaleStatusSuccess
	}

	if err := t.db.WithContext(ctx).Model(&CrowdProgress{}).
		Where("project_id = ? AND sale_id = ?", projectID, saleID).
		Update("status", status).Error; err != nil {
		return err
	}

	// 发送通知
	if t.notifyHandler != nil {
		event := "crowd_failed"
		if success {
			event = "crowd_success"
		}
		go t.notifyHandler(context.Background(), event, map[string]string{
			"project_id": projectID,
			"sale_id":    saleID,
		})
	}

	return nil
}

// GetActiveCrowds 获取进行中的众筹
func (t *Tracker) GetActiveCrowds(ctx context.Context) ([]*CrowdProgress, error) {
	var progresses []*CrowdProgress
	if err := t.db.WithContext(ctx).
		Where("status IN ?", []CrowdSaleStatus{CrowdSaleStatusPending, CrowdSaleStatusActive}).
		Find(&progresses).Error; err != nil {
		return nil, err
	}
	return progresses, nil
}

// CheckAndUpdateExpired 检查并更新过期众筹
func (t *Tracker) CheckAndUpdateExpired(ctx context.Context) error {
	now := time.Now()

	var progresses []*CrowdProgress
	if err := t.db.WithContext(ctx).
		Where("status = ? AND end_time < ?", CrowdSaleStatusActive, now).
		Find(&progresses).Error; err != nil {
		return err
	}

	for _, progress := range progresses {
		success := progress.TotalRaised >= progress.TargetAmount
		if err := t.EndCrowdfunding(ctx, progress.ProjectID, progress.SaleID, success); err != nil {
			t.logger.Error("failed to end crowdfunding",
				"project_id", progress.ProjectID,
				"error", err,
			)
		}
	}

	return nil
}

// GetLeaderboard 获取贡献排行榜
func (t *Tracker) GetLeaderboard(ctx context.Context, projectID, saleID string, limit int) ([]*LeaderboardEntry, error) {
	if limit <= 0 {
		limit = 10
	}

	// 查询贡献记录并聚合
	type Result struct {
		UserID string
		Total  int64
		Count  int
	}

	var results []Result
	err := t.db.WithContext(ctx).Model(&ProgressHistory{}).
		Select("user_id, SUM(amount) as total, COUNT(*) as count").
		Where("project_id = ? AND sale_id = ? AND action = ?", projectID, saleID, "contribute").
		Group("user_id").
		Order("total DESC").
		Limit(limit).
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	entries := make([]*LeaderboardEntry, len(results))
	for i, r := range results {
		entries[i] = &LeaderboardEntry{
			Rank:   i + 1,
			UserID: r.UserID,
			Amount: r.Total,
			Count:  r.Count,
		}
	}

	return entries, nil
}

// LeaderboardEntry 排行榜条目
type LeaderboardEntry struct {
	Rank   int    `json:"rank"`
	UserID string `json:"user_id"`
	Amount int64  `json:"amount"`
	Count  int    `json:"count"`
}

// PredictEndTime 预测结束时间
func (t *Tracker) PredictEndTime(ctx context.Context, projectID, saleID string) (*PredictionResult, error) {
	stats, err := t.GetProgressStats(ctx, projectID, saleID)
	if err != nil {
		return nil, err
	}

	if stats.Status != CrowdSaleStatusActive {
		return nil, errors.New("crowdfunding is not active")
	}

	if stats.TotalRaised >= stats.TargetAmount {
		return &PredictionResult{
			WillReachTarget: true,
			PredictedTime:   time.Now(),
			Confidence:      1.0,
		}, nil
	}

	if stats.TimeElapsed == 0 || stats.TotalRaised == 0 {
		return &PredictionResult{
			WillReachTarget: false,
			Confidence:      0,
		}, nil
	}

	// 简单线性预测
	raiseRate := float64(stats.TotalRaised) / float64(stats.TimeElapsed) // 每秒筹集金额
	remaining := stats.TargetAmount - stats.TotalRaised
	predictedSeconds := float64(remaining) / raiseRate

	predictedTime := time.Now().Add(time.Duration(predictedSeconds) * time.Second)

	// 计算置信度 (基于参与人数和筹集速度)
	confidence := math.Min(1.0, float64(stats.ParticipantCount)/100.0)
	if raiseRate < 0.001 {
		confidence *= 0.5
	}

	willReach := predictedTime.Before(time.Now().Add(time.Duration(stats.TimeRemaining) * time.Second))

	return &PredictionResult{
		WillReachTarget: willReach,
		PredictedTime:   predictedTime,
		Confidence:      confidence,
		CurrentRate:     raiseRate,
	}, nil
}

// PredictionResult 预测结果
type PredictionResult struct {
	WillReachTarget bool      `json:"will_reach_target"`
	PredictedTime   time.Time `json:"predicted_time,omitempty"`
	Confidence      float64   `json:"confidence"`
	CurrentRate     float64   `json:"current_rate"`
}

// isValidMilestoneType 验证里程碑类型
func (t *Tracker) isValidMilestoneType(mt MilestoneType) bool {
	switch mt {
	case MilestoneTypeSoftCap, MilestoneTypeHardCap, MilestoneTypePercentage,
		 MilestoneTypeAmount, MilestoneTypeTime:
		return true
	}
	return false
}

// clearMilestoneCache 清除里程碑缓存
func (t *Tracker) clearMilestoneCache(projectID, saleID string) {
	cacheKey := fmt.Sprintf("%s:%s", projectID, saleID)
	delete(t.milestoneCache, cacheKey)
}

// StartAutoCheck 启动自动检查
func (t *Tracker) StartAutoCheck(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
				if err := t.CheckAndUpdateExpired(ctx); err != nil {
					t.logger.Error("auto check failed", "error", err)
				}
			}
		}
	}()
}
