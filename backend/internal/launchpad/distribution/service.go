// Package distribution provides token distribution functionality for launchpad
package distribution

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
	ErrDistributionNotFound = errors.New("distribution not found")
	ErrInvalidRecipient     = errors.New("invalid recipient")
	ErrInvalidAmount        = errors.New("invalid amount")
	ErrDistributionFailed   = errors.New("distribution failed")
	ErrAlreadyDistributed   = errors.New("tokens already distributed")
	ErrNotClaimable         = errors.New("tokens not claimable yet")
	ErrAlreadyClaimed       = errors.New("tokens already claimed")
	ErrAirdropFailed        = errors.New("airdrop failed")
)

// DistributionStatus 分发状态
type DistributionStatus string

const (
	DistributionStatusPending    DistributionStatus = "pending"
	DistributionStatusProcessing DistributionStatus = "processing"
	DistributionStatusCompleted  DistributionStatus = "completed"
	DistributionStatusFailed     DistributionStatus = "failed"
	DistributionStatusPartial    DistributionStatus = "partial"
)

// ClaimStatus 领取状态
type ClaimStatus string

const (
	ClaimStatusPending   ClaimStatus = "pending"
	ClaimStatusClaimable ClaimStatus = "claimable"
	ClaimStatusClaimed   ClaimStatus = "claimed"
	ClaimStatusFailed    ClaimStatus = "failed"
)

// DistributionType 分发类型
type DistributionType string

const (
	DistributionTypeAutomatic DistributionType = "automatic" // 自动分发
	DistributionTypeManual    DistributionType = "manual"    // 手动分发
	DistributionTypeAirdrop   DistributionType = "airdrop"   // 空投
	DistributionTypeVesting   DistributionType = "vesting"   // 锁仓释放
)

// DistributionRecord 分发记录
type DistributionRecord struct {
	ID              string             `gorm:"primaryKey;size:64" json:"id"`
	ProjectID       string             `gorm:"size:64;not null;index" json:"project_id"`
	SaleID          string             `gorm:"size:64;not null" json:"sale_id"`
	Type            DistributionType   `gorm:"size:16;not null" json:"type"`
	TokenAddress    string             `gorm:"size:128;not null" json:"token_address"`
	TotalAmount     int64              `json:"total_amount"`
	RecipientCount  int                `json:"recipient_count"`
	SuccessCount    int                `gorm:"default:0" json:"success_count"`
	FailedCount     int                `gorm:"default:0" json:"failed_count"`
	Status          DistributionStatus `gorm:"size:16;default:'pending'" json:"status"`
	TxHash          string             `gorm:"size:128" json:"tx_hash,omitempty"`
	ErrorMessage    string             `gorm:"type:text" json:"error_message,omitempty"`
	ExecutedAt      *time.Time         `json:"executed_at,omitempty"`
	CompletedAt     *time.Time         `json:"completed_at,omitempty"`
	CreatedAt       time.Time          `gorm:"autoCreateTime" json:"created_at"`
	CreatedBy       string             `gorm:"size:64" json:"created_by"`
}

// TableName 表名
func (DistributionRecord) TableName() string {
	return "launchpad_distribution_records"
}

// DistributionDetail 分发详情
type DistributionDetail struct {
	ID               uint64      `gorm:"primaryKey;autoIncrement" json:"id"`
	DistributionID   string      `gorm:"size:64;not null;index" json:"distribution_id"`
	ProjectID        string      `gorm:"size:64;not null" json:"project_id"`
	UserID           string      `gorm:"size:64;not null" json:"user_id"`
	RecipientAddress string      `gorm:"size:128;not null" json:"recipient_address"`
	TokenAddress     string      `gorm:"size:128" json:"token_address"`
	Amount           int64       `json:"amount"`
	Status           ClaimStatus `gorm:"size:16;default:'pending'" json:"status"`
	TxHash           string      `gorm:"size:128" json:"tx_hash,omitempty"`
	ClaimableAt      *time.Time  `json:"claimable_at,omitempty"`
	ClaimedAt        *time.Time  `json:"claimed_at,omitempty"`
	ErrorMessage     string      `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt        time.Time   `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 表名
func (DistributionDetail) TableName() string {
	return "launchpad_distribution_details"
}

// AirdropRecord 空投记录
type AirdropRecord struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID      string    `gorm:"size:64;not null;index" json:"project_id"`
	CampaignName   string    `gorm:"size:256;not null" json:"campaign_name"`
	TokenAddress   string    `gorm:"size:128;not null" json:"token_address"`
	TotalAmount    int64     `json:"total_amount"`
	RecipientCount int       `json:"recipient_count"`
	SuccessCount   int       `gorm:"default:0" json:"success_count"`
	Criteria       string    `gorm:"type:text" json:"criteria"` // 空投条件JSON
	Status         string    `gorm:"size:16;default:'pending'" json:"status"`
	TxHash         string    `gorm:"size:128" json:"tx_hash,omitempty"`
	ExecutedAt     *time.Time `json:"executed_at,omitempty"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	CreatedBy      string    `gorm:"size:64" json:"created_by"`
}

// TableName 表名
func (AirdropRecord) TableName() string {
	return "launchpad_airdrop_records"
}

// AirdropDetail 空投详情
type AirdropDetail struct {
	ID               uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	AirdropID        uint64    `gorm:"not null;index" json:"airdrop_id"`
	UserID           string    `gorm:"size:64;not null" json:"user_id"`
	RecipientAddress string    `gorm:"size:128;not null" json:"recipient_address"`
	Amount           int64     `json:"amount"`
	Status           string    `gorm:"size:16;default:'pending'" json:"status"`
	TxHash           string    `gorm:"size:128" json:"tx_hash,omitempty"`
	DistributedAt    *time.Time `json:"distributed_at,omitempty"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName 表名
func (AirdropDetail) TableName() string {
	return "launchpad_airdrop_details"
}

// DistributionRequest 分发请求
type DistributionRequest struct {
	ProjectID      string              `json:"project_id" binding:"required"`
	SaleID         string              `json:"sale_id" binding:"required"`
	TokenAddress   string              `json:"token_address" binding:"required"`
	Type           DistributionType    `json:"type" binding:"required"`
	ClaimableDelay int64               `json:"claimable_delay"` // 延迟多少秒后可领取
	Recipients     []*RecipientRequest `json:"recipients" binding:"required"`
}

// RecipientRequest 接收者请求
type RecipientRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	Address   string `json:"address" binding:"required"`
	Amount    int64  `json:"amount" binding:"required,gt=0"`
	Claimable bool   `json:"claimable"` // 是否立即可领取
}

// AirdropRequest 空投请求
type AirdropRequest struct {
	ProjectID    string `json:"project_id" binding:"required"`
	CampaignName string `json:"campaign_name" binding:"required"`
	TokenAddress string `json:"token_address" binding:"required"`
	Criteria     string `json:"criteria"` // 空投条件描述
	Recipients   []*RecipientRequest
}

// ClaimRequest 领取请求
type ClaimRequest struct {
	DistributionID string `json:"distribution_id" binding:"required"`
	UserID         string `json:"user_id" binding:"required"`
	RecipientAddress string `json:"recipient_address" binding:"required"`
}

// DistributionStats 分发统计
type DistributionStats struct {
	TotalDistributed    int64   `json:"total_distributed"`
	TotalRecipients     int     `json:"total_recipients"`
	SuccessRate         float64 `json:"success_rate"`
	PendingClaims       int     `json:"pending_claims"`
	ClaimedCount        int     `json:"claimed_count"`
	ClaimRate           float64 `json:"claim_rate"`
	AverageClaimTime    int64   `json:"average_claim_time"` // 秒
}

// ContractClient 合约客户端接口
type ContractClient interface {
	DistributeTokens(ctx context.Context, tokenAddress string, recipients []string, amounts []int64) (string, error)
	ClaimTokens(ctx context.Context, distributionID string, recipient string) (string, error)
	TransferTokens(ctx context.Context, tokenAddress string, recipient string, amount int64) (string, error)
}

// Service 分发服务
type Service struct {
	db             *gorm.DB
	logger         *slog.Logger
	contractClient ContractClient
}

// NewService 创建分发服务
func NewService(db *gorm.DB, logger *slog.Logger, client ContractClient) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		db:             db,
		logger:         logger,
		contractClient: client,
	}
}

// CreateDistribution 创建分发任务
func (s *Service) CreateDistribution(ctx context.Context, req *DistributionRequest, createdBy string) (*DistributionRecord, error) {
	// 验证接收者
	if len(req.Recipients) == 0 {
		return nil, ErrInvalidRecipient
	}

	// 计算总金额
	var totalAmount int64
	for _, r := range req.Recipients {
		if r.Amount <= 0 {
			return nil, ErrInvalidAmount
		}
		totalAmount += r.Amount
	}

	// 创建分发记录
	record := &DistributionRecord{
		ID:             uuid.New().String(),
		ProjectID:      req.ProjectID,
		SaleID:         req.SaleID,
		Type:           req.Type,
		TokenAddress:   req.TokenAddress,
		TotalAmount:    totalAmount,
		RecipientCount: len(req.Recipients),
		Status:         DistributionStatusPending,
		CreatedBy:      createdBy,
	}

	if err := s.db.WithContext(ctx).Create(record).Error; err != nil {
		s.logger.Error("failed to create distribution record", "error", err)
		return nil, fmt.Errorf("failed to create distribution: %w", err)
	}

	// 创建分发详情
	now := time.Now()
	claimableTime := now.Add(time.Duration(req.ClaimableDelay) * time.Second)

	details := make([]*DistributionDetail, len(req.Recipients))
	for i, r := range req.Recipients {
		detail := &DistributionDetail{
			DistributionID:   record.ID,
			ProjectID:        req.ProjectID,
			UserID:           r.UserID,
			RecipientAddress: r.Address,
			Amount:           r.Amount,
			Status:           ClaimStatusPending,
		}

		if r.Claimable {
			detail.Status = ClaimStatusClaimable
			detail.ClaimableAt = &claimableTime
		}

		details[i] = detail
	}

	if err := s.db.WithContext(ctx).CreateInBatches(details, 100).Error; err != nil {
		s.logger.Error("failed to create distribution details", "error", err)
		return nil, err
	}

	s.logger.Info("distribution created",
		"distribution_id", record.ID,
		"project_id", req.ProjectID,
		"type", req.Type,
		"recipients", len(req.Recipients),
	)

	return record, nil
}

// ExecuteDistribution 执行自动分发
func (s *Service) ExecuteDistribution(ctx context.Context, distributionID string) error {
	record, err := s.GetDistribution(ctx, distributionID)
	if err != nil {
		return err
	}

	if record.Status != DistributionStatusPending {
		return ErrAlreadyDistributed
	}

	// 更新状态为处理中
	now := time.Now()
	s.db.WithContext(ctx).Model(&DistributionRecord{}).
		Where("id = ?", distributionID).
		Updates(map[string]interface{}{
			"status":      DistributionStatusProcessing,
			"executed_at": &now,
		})

	// 获取分发详情
	details, err := s.GetDistributionDetails(ctx, distributionID)
	if err != nil {
		return err
	}

	// 根据类型执行不同的分发逻辑
	switch record.Type {
	case DistributionTypeAutomatic:
		return s.executeAutomaticDistribution(ctx, record, details)
	case DistributionTypeAirdrop:
		return s.executeAirdrop(ctx, record, details)
	case DistributionTypeManual:
		// 手动分发只需要标记为可领取
		return s.markAsClaimable(ctx, distributionID)
	default:
		return fmt.Errorf("unknown distribution type: %s", record.Type)
	}
}

// executeAutomaticDistribution 执行自动分发
func (s *Service) executeAutomaticDistribution(ctx context.Context, record *DistributionRecord, details []*DistributionDetail) error {
	if s.contractClient == nil {
		return ErrDistributionFailed
	}

	// 准备参数
	recipients := make([]string, len(details))
	amounts := make([]int64, len(details))
	for i, d := range details {
		recipients[i] = d.RecipientAddress
		amounts[i] = d.Amount
	}

	// 调用合约分发
	txHash, err := s.contractClient.DistributeTokens(ctx, record.TokenAddress, recipients, amounts)
	if err != nil {
		s.logger.Error("contract distribution failed", "error", err)
		s.db.WithContext(ctx).Model(&DistributionRecord{}).
			Where("id = ?", record.ID).
			Updates(map[string]interface{}{
				"status":        DistributionStatusFailed,
				"error_message": err.Error(),
			})
		return err
	}

	// 更新记录
	now := time.Now()
	s.db.WithContext(ctx).Model(&DistributionRecord{}).
		Where("id = ?", record.ID).
		Updates(map[string]interface{}{
			"status":       DistributionStatusCompleted,
			"tx_hash":      txHash,
			"success_count": len(details),
			"completed_at": &now,
		})

	// 更新所有详情状态
	s.db.WithContext(ctx).Model(&DistributionDetail{}).
		Where("distribution_id = ?", record.ID).
		Updates(map[string]interface{}{
			"status":      ClaimStatusClaimed,
			"tx_hash":     txHash,
			"claimed_at":  now,
		})

	s.logger.Info("automatic distribution completed",
		"distribution_id", record.ID,
		"tx_hash", txHash,
	)

	return nil
}

// executeAirdrop 执行空投
func (s *Service) executeAirdrop(ctx context.Context, record *DistributionRecord, details []*DistributionDetail) error {
	successCount := 0
	failedCount := 0
	var lastError error

	for _, detail := range details {
		if s.contractClient == nil {
			continue
		}

		// 单独转账
		txHash, err := s.contractClient.TransferTokens(ctx, record.TokenAddress, detail.RecipientAddress, detail.Amount)
		if err != nil {
			s.logger.Error("airdrop transfer failed",
				"recipient", detail.RecipientAddress,
				"error", err,
			)
			failedCount++
			lastError = err

			s.db.WithContext(ctx).Model(&DistributionDetail{}).
				Where("id = ?", detail.ID).
				Updates(map[string]interface{}{
					"status":        ClaimStatusFailed,
					"error_message": err.Error(),
				})
		} else {
			successCount++
			now := time.Now()
			s.db.WithContext(ctx).Model(&DistributionDetail{}).
				Where("id = ?", detail.ID).
				Updates(map[string]interface{}{
					"status":         ClaimStatusClaimed,
					"tx_hash":        txHash,
					"claimed_at":     now,
				})
		}
	}

	// 更新总记录
	status := DistributionStatusCompleted
	if failedCount > 0 {
		if successCount == 0 {
			status = DistributionStatusFailed
		} else {
			status = DistributionStatusPartial
		}
	}

	now := time.Now()
	s.db.WithContext(ctx).Model(&DistributionRecord{}).
		Where("id = ?", record.ID).
		Updates(map[string]interface{}{
			"status":        status,
			"success_count": successCount,
			"failed_count":  failedCount,
			"completed_at":  &now,
		})

	if status == DistributionStatusFailed && lastError != nil {
		return lastError
	}

	s.logger.Info("airdrop completed",
		"distribution_id", record.ID,
		"success", successCount,
		"failed", failedCount,
	)

	return nil
}

// markAsClaimable 标记为可领取
func (s *Service) markAsClaimable(ctx context.Context, distributionID string) error {
	now := time.Now()

	if err := s.db.WithContext(ctx).Model(&DistributionDetail{}).
		Where("distribution_id = ? AND status = ?", distributionID, ClaimStatusPending).
		Updates(map[string]interface{}{
			"status":       ClaimStatusClaimable,
			"claimable_at": &now,
		}).Error; err != nil {
		return err
	}

	return s.db.WithContext(ctx).Model(&DistributionRecord{}).
		Where("id = ?", distributionID).
		Update("status", DistributionStatusCompleted).Error
}

// GetDistribution 获取分发记录
func (s *Service) GetDistribution(ctx context.Context, distributionID string) (*DistributionRecord, error) {
	var record DistributionRecord
	if err := s.db.WithContext(ctx).First(&record, "id = ?", distributionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDistributionNotFound
		}
		return nil, err
	}
	return &record, nil
}

// GetDistributionDetails 获取分发详情
func (s *Service) GetDistributionDetails(ctx context.Context, distributionID string) ([]*DistributionDetail, error) {
	var details []*DistributionDetail
	if err := s.db.WithContext(ctx).
		Where("distribution_id = ?", distributionID).
		Find(&details).Error; err != nil {
		return nil, err
	}
	return details, nil
}

// GetUserDistribution 获取用户的分发详情
func (s *Service) GetUserDistribution(ctx context.Context, distributionID, userID string) (*DistributionDetail, error) {
	var detail DistributionDetail
	if err := s.db.WithContext(ctx).
		Where("distribution_id = ? AND user_id = ?", distributionID, userID).
		First(&detail).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDistributionNotFound
		}
		return nil, err
	}
	return &detail, nil
}

// ClaimTokens 领取代币
func (s *Service) ClaimTokens(ctx context.Context, req *ClaimRequest) (*DistributionDetail, error) {
	detail, err := s.GetUserDistribution(ctx, req.DistributionID, req.UserID)
	if err != nil {
		return nil, err
	}

	// 验证地址
	if detail.RecipientAddress != req.RecipientAddress {
		return nil, ErrInvalidRecipient
	}

	// 检查状态
	if detail.Status == ClaimStatusClaimed {
		return nil, ErrAlreadyClaimed
	}

	if detail.Status != ClaimStatusClaimable {
		// 检查是否已到领取时间
		if detail.ClaimableAt != nil && time.Now().Before(*detail.ClaimableAt) {
			return nil, ErrNotClaimable
		}
	}

	// 调用合约领取
	var txHash string
	if s.contractClient != nil {
		txHash, err = s.contractClient.ClaimTokens(ctx, req.DistributionID, req.RecipientAddress)
		if err != nil {
			s.logger.Error("claim tokens failed", "error", err)
			return nil, err
		}
	}

	// 更新状态
	now := time.Now()
	detail.Status = ClaimStatusClaimed
	detail.TxHash = txHash
	detail.ClaimedAt = &now

	if err := s.db.WithContext(ctx).Save(detail).Error; err != nil {
		return nil, err
	}

	s.logger.Info("tokens claimed",
		"distribution_id", req.DistributionID,
		"user_id", req.UserID,
		"tx_hash", txHash,
	)

	return detail, nil
}

// CreateAirdrop 创建空投
func (s *Service) CreateAirdrop(ctx context.Context, req *AirdropRequest, createdBy string) (*AirdropRecord, error) {
	// 计算总金额
	var totalAmount int64
	for _, r := range req.Recipients {
		totalAmount += r.Amount
	}

	record := &AirdropRecord{
		ProjectID:      req.ProjectID,
		CampaignName:   req.CampaignName,
		TokenAddress:   req.TokenAddress,
		TotalAmount:    totalAmount,
		RecipientCount: len(req.Recipients),
		Criteria:       req.Criteria,
		CreatedBy:      createdBy,
	}

	if err := s.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, err
	}

	// 创建空投详情
	details := make([]*AirdropDetail, len(req.Recipients))
	for i, r := range req.Recipients {
		details[i] = &AirdropDetail{
			AirdropID:        record.ID,
			UserID:           r.UserID,
			RecipientAddress: r.Address,
			Amount:           r.Amount,
			Status:           "pending",
		}
	}

	if err := s.db.WithContext(ctx).CreateInBatches(details, 100).Error; err != nil {
		return nil, err
	}

	return record, nil
}

// GetClaimableTokens 获取用户可领取的代币
func (s *Service) GetClaimableTokens(ctx context.Context, userID string) ([]*DistributionDetail, error) {
	var details []*DistributionDetail
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, ClaimStatusClaimable).
		Or("user_id = ? AND status = ? AND claimable_at <= ?", userID, ClaimStatusPending, time.Now()).
		Find(&details).Error; err != nil {
		return nil, err
	}
	return details, nil
}

// GetDistributionStats 获取分发统计
func (s *Service) GetDistributionStats(ctx context.Context, projectID string) (*DistributionStats, error) {
	var stats DistributionStats

	// 总分发金额和接收者数
	s.db.WithContext(ctx).Model(&DistributionRecord{}).
		Where("project_id = ? AND status = ?", projectID, DistributionStatusCompleted).
		Select("COALESCE(SUM(total_amount), 0), COALESCE(SUM(recipient_count), 0)").
		Row().Scan(&stats.TotalDistributed, &stats.TotalRecipients)

	// 成功率
	var total, completed int64
	s.db.WithContext(ctx).Model(&DistributionRecord{}).
		Where("project_id = ?", projectID).Count(&total)
	s.db.WithContext(ctx).Model(&DistributionRecord{}).
		Where("project_id = ? AND status = ?", projectID, DistributionStatusCompleted).Count(&completed)

	if total > 0 {
		stats.SuccessRate = float64(completed) / float64(total) * 100
	}

	// 领取统计
	var pendingCount, claimedCount int64
	s.db.WithContext(ctx).Model(&DistributionDetail{}).
		Where("project_id = ? AND status = ?", projectID, ClaimStatusPending).Count(&pendingCount)
	s.db.WithContext(ctx).Model(&DistributionDetail{}).
		Where("project_id = ? AND status = ?", projectID, ClaimStatusClaimed).Count(&claimedCount)
	stats.PendingClaims = int(pendingCount)
	stats.ClaimedCount = int(claimedCount)

	if stats.TotalRecipients > 0 {
		stats.ClaimRate = float64(stats.ClaimedCount) / float64(stats.TotalRecipients) * 100
	}

	return &stats, nil
}

// GetProjectDistributions 获取项目的所有分发记录
func (s *Service) GetProjectDistributions(ctx context.Context, projectID string) ([]*DistributionRecord, error) {
	var records []*DistributionRecord
	if err := s.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Order("created_at DESC").
		Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}

// BatchUpdateClaimable 批量更新为可领取状态
func (s *Service) BatchUpdateClaimable(ctx context.Context, distributionID string) error {
	now := time.Now()
	return s.db.WithContext(ctx).Model(&DistributionDetail{}).
		Where("distribution_id = ? AND status = ?", distributionID, ClaimStatusPending).
		Updates(map[string]interface{}{
			"status":       ClaimStatusClaimable,
			"claimable_at": &now,
		}).Error
}

// RetryFailedDistribution 重试失败的分发
func (s *Service) RetryFailedDistribution(ctx context.Context, distributionID string) error {
	details, err := s.GetDistributionDetails(ctx, distributionID)
	if err != nil {
		return err
	}

	for _, detail := range details {
		if detail.Status != ClaimStatusFailed {
			continue
		}

		// 重试转账
		if s.contractClient != nil {
			txHash, err := s.contractClient.TransferTokens(ctx, detail.TokenAddress, detail.RecipientAddress, detail.Amount)
			if err != nil {
				s.logger.Error("retry transfer failed", "error", err)
				continue
			}

			now := time.Now()
			s.db.WithContext(ctx).Model(&DistributionDetail{}).
				Where("id = ?", detail.ID).
				Updates(map[string]interface{}{
					"status":         ClaimStatusClaimed,
					"tx_hash":        txHash,
					"claimed_at":     now,
					"error_message":  "",
				})
		}
	}

	return nil
}
