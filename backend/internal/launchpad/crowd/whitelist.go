// Package crowd provides crowdfunding functionality for launchpad
package crowd

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrWhitelistNotFound   = errors.New("whitelist entry not found")
	ErrAlreadyWhitelisted  = errors.New("address already whitelisted")
	ErrNotWhitelisted      = errors.New("address not whitelisted")
	ErrKYCNotPassed        = errors.New("kyc not passed")
	ErrInvalidAddress      = errors.New("invalid address")
	ErrInvalidAllocation   = errors.New("invalid allocation amount")
	ErrSaleNotFound        = errors.New("sale not found")
	ErrWhitelistFull       = errors.New("whitelist is full")
	ErrInvalidCSVFormat    = errors.New("invalid csv format")
)

// KYCLevel KYC等级
type KYCLevel uint8

const (
	KYCLevelNone       KYCLevel = 0 // 未验证
	KYCLevelBasic      KYCLevel = 1 // 基础验证
	KYCLevelAdvanced   KYCLevel = 2 // 高级验证
	KYCLevelEnterprise KYCLevel = 3 // 企业验证
)

// KYCStatus KYC状态
type KYCStatus string

const (
	KYCStatusPending  KYCStatus = "pending"
	KYCStatusApproved KYCStatus = "approved"
	KYCStatusRejected KYCStatus = "rejected"
	KYCStatusExpired  KYCStatus = "expired"
)

// WhitelistEntry 白名单条目
type WhitelistEntry struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ProjectID       string    `gorm:"size:64;not null;index:idx_project_address" json:"project_id"`
	SaleID          string    `gorm:"size:64;not null;index:idx_sale_address" json:"sale_id"`
	UserID          string    `gorm:"size:64;not null" json:"user_id"`
	Address         string    `gorm:"size:128;not null;index:idx_project_address,idx_sale_address" json:"address"`
	MaxAllocation   int64     `gorm:"default:0" json:"max_allocation"` // 最大额度,0表示无限制
	PurchasedAmount int64     `gorm:"default:0" json:"purchased_amount"`
	KYCLevel        KYCLevel  `gorm:"default:0" json:"kyc_level"`
	KYCVerifiedAt   *time.Time `json:"kyc_verified_at,omitempty"`
	KYCExpiresAt    *time.Time `json:"kyc_expires_at,omitempty"`
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	Notes           string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy       string    `gorm:"size:64" json:"created_by"`
}

// TableName 表名
func (WhitelistEntry) TableName() string {
	return "launchpad_whitelist"
}

// KYCRecord KYC记录
type KYCRecord struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         string    `gorm:"size:64;not null;index" json:"user_id"`
	Address        string    `gorm:"size:128;not null;index" json:"address"`
	Level          KYCLevel  `gorm:"default:0" json:"level"`
	Status         KYCStatus `gorm:"size:16;default:'pending'" json:"status"`
	FullName       string    `gorm:"size:256" json:"full_name,omitempty"`
	Country        string    `gorm:"size:64" json:"country,omitempty"`
	IDNumber       string    `gorm:"size:128" json:"id_number,omitempty"`
	IDDocumentURL  string    `gorm:"size:512" json:"id_document_url,omitempty"`
	SelfieURL      string    `gorm:"size:512" json:"selfie_url,omitempty"`
	ProofOfAddress string    `gorm:"size:512" json:"proof_of_address,omitempty"`
	SubmittedAt    time.Time `gorm:"autoCreateTime" json:"submitted_at"`
	VerifiedAt     *time.Time `json:"verified_at,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
	VerifiedBy     string    `gorm:"size:128" json:"verified_by,omitempty"`
	RejectionReason string   `gorm:"type:text" json:"rejection_reason,omitempty"`
}

// TableName 表名
func (KYCRecord) TableName() string {
	return "launchpad_kyc_records"
}

// WhitelistBatch 白名单批次导入
type WhitelistBatch struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	ProjectID   string    `gorm:"size:64;not null" json:"project_id"`
	SaleID      string    `gorm:"size:64;not null" json:"sale_id"`
	FileName    string    `gorm:"size:256" json:"file_name"`
	TotalCount  int       `json:"total_count"`
	SuccessCount int      `json:"success_count"`
	FailedCount int       `json:"failed_count"`
	Status      string    `gorm:"size:16;default:'processing'" json:"status"` // processing/completed/failed
	Errors      string    `gorm:"type:text" json:"errors,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	CreatedBy   string    `gorm:"size:64" json:"created_by"`
}

// TableName 表名
func (WhitelistBatch) TableName() string {
	return "launchpad_whitelist_batches"
}

// AddWhitelistRequest 添加白名单请求
type AddWhitelistRequest struct {
	ProjectID     string   `json:"project_id" binding:"required"`
	SaleID        string   `json:"sale_id" binding:"required"`
	UserID        string   `json:"user_id" binding:"required"`
	Address       string   `json:"address" binding:"required"`
	MaxAllocation int64    `json:"max_allocation"` // 0 = 无限制
	KYCLevel      KYCLevel `json:"kyc_level"`       // 要求的KYC等级
}

// BatchAddWhitelistRequest 批量添加白名单请求
type BatchAddWhitelistRequest struct {
	ProjectID string                `json:"project_id" binding:"required"`
	SaleID    string                `json:"sale_id" binding:"required"`
	Entries   []*AddWhitelistRequest `json:"entries" binding:"required"`
}

// ImportWhitelistRequest 导入白名单请求
type ImportWhitelistRequest struct {
	ProjectID string    `json:"project_id" binding:"required"`
	SaleID    string    `json:"sale_id" binding:"required"`
	CSVData   io.Reader `json:"-"`
	FileName  string    `json:"file_name"`
}

// WhitelistQuery 白名单查询条件
type WhitelistQuery struct {
	ProjectID string    `form:"project_id"`
	SaleID    string    `form:"sale_id"`
	UserID    string    `form:"user_id"`
	Address   string    `form:"address"`
	IsActive  *bool     `form:"is_active"`
	KYCLevel  KYCLevel  `form:"kyc_level"`
}

// KYCContractClient KYC合约客户端接口
type KYCContractClient interface {
	IsKYCValid(ctx context.Context, address string) (bool, error)
	GetKYCLevel(ctx context.Context, address string) (KYCLevel, error)
	GetKYCInfo(ctx context.Context, address string) (*KYCInfo, error)
}

// KYCInfo KYC信息
type KYCInfo struct {
	Level       KYCLevel  `json:"level"`
	Status      KYCStatus `json:"status"`
	VerifiedAt  time.Time `json:"verified_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// WhitelistService 白名单管理服务
type WhitelistService struct {
	db             *gorm.DB
	logger         *slog.Logger
	kycClient      KYCContractClient
	maxWhitelistSize int
}

// NewWhitelistService 创建白名单服务
func NewWhitelistService(db *gorm.DB, logger *slog.Logger, kycClient KYCContractClient) *WhitelistService {
	if logger == nil {
		logger = slog.Default()
	}
	return &WhitelistService{
		db:               db,
		logger:           logger,
		kycClient:        kycClient,
		maxWhitelistSize: 10000, // 默认最大白名单数量
	}
}

// SetMaxWhitelistSize 设置最大白名单数量
func (s *WhitelistService) SetMaxWhitelistSize(size int) {
	s.maxWhitelistSize = size
}

// AddToWhitelist 添加到白名单
func (s *WhitelistService) AddToWhitelist(ctx context.Context, req *AddWhitelistRequest, createdBy string) (*WhitelistEntry, error) {
	// 验证地址格式
	if !s.isValidAddress(req.Address) {
		return nil, ErrInvalidAddress
	}

	// 检查是否已存在
	exists, err := s.IsWhitelisted(ctx, req.ProjectID, req.SaleID, req.Address)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrAlreadyWhitelisted
	}

	// 检查白名单数量限制
	count, err := s.GetWhitelistCount(ctx, req.ProjectID, req.SaleID)
	if err != nil {
		return nil, err
	}
	if int(count) >= s.maxWhitelistSize {
		return nil, ErrWhitelistFull
	}

	// 检查KYC状态
	var kycVerifiedAt, kycExpiresAt *time.Time
	var kycLevel KYCLevel

	if s.kycClient != nil {
		valid, err := s.kycClient.IsKYCValid(ctx, req.Address)
		if err != nil {
			s.logger.Warn("failed to check kyc status", "error", err, "address", req.Address)
		} else if valid {
			level, _ := s.kycClient.GetKYCLevel(ctx, req.Address)
			kycLevel = level

			// 获取KYC信息
			info, err := s.kycClient.GetKYCInfo(ctx, req.Address)
			if err == nil {
				kycVerifiedAt = &info.VerifiedAt
				kycExpiresAt = &info.ExpiresAt
			}
		}
	}

	// 创建白名单条目
	entry := &WhitelistEntry{
		ProjectID:       req.ProjectID,
		SaleID:          req.SaleID,
		UserID:          req.UserID,
		Address:         strings.ToLower(req.Address),
		MaxAllocation:   req.MaxAllocation,
		KYCLevel:        kycLevel,
		KYCVerifiedAt:   kycVerifiedAt,
		KYCExpiresAt:    kycExpiresAt,
		IsActive:        true,
		CreatedBy:       createdBy,
	}

	if err := s.db.WithContext(ctx).Create(entry).Error; err != nil {
		s.logger.Error("failed to create whitelist entry", "error", err)
		return nil, fmt.Errorf("failed to add to whitelist: %w", err)
	}

	s.logger.Info("added to whitelist",
		"project_id", req.ProjectID,
		"sale_id", req.SaleID,
		"address", req.Address,
	)

	return entry, nil
}

// BatchAddToWhitelist 批量添加到白名单
func (s *WhitelistService) BatchAddToWhitelist(ctx context.Context, req *BatchAddWhitelistRequest, createdBy string) (*BatchResult, error) {
	result := &BatchResult{
		Total:   len(req.Entries),
		Success: 0,
		Failed:  0,
		Errors:  make(map[string]string),
	}

	for _, entry := range req.Entries {
		entry.ProjectID = req.ProjectID
		entry.SaleID = req.SaleID

		_, err := s.AddToWhitelist(ctx, entry, createdBy)
		if err != nil {
			result.Failed++
			result.Errors[entry.Address] = err.Error()
		} else {
			result.Success++
		}
	}

	s.logger.Info("batch add whitelist completed",
		"project_id", req.ProjectID,
		"sale_id", req.SaleID,
		"total", result.Total,
		"success", result.Success,
		"failed", result.Failed,
	)

	return result, nil
}

// ImportWhitelistFromCSV 从CSV导入白名单
func (s *WhitelistService) ImportWhitelistFromCSV(ctx context.Context, req *ImportWhitelistRequest, createdBy string) (*WhitelistBatch, error) {
	// 创建批次记录
	batch := &WhitelistBatch{
		ID:        uuid.New().String(),
		ProjectID: req.ProjectID,
		SaleID:    req.SaleID,
		FileName:  req.FileName,
		Status:    "processing",
		CreatedBy: createdBy,
	}

	if err := s.db.WithContext(ctx).Create(batch).Error; err != nil {
		return nil, err
	}

	// 异步处理
	go s.processCSVImport(batch.ID, req.CSVData)

	return batch, nil
}

// processCSVImport 处理CSV导入
func (s *WhitelistService) processCSVImport(batchID string, reader io.Reader) {
	ctx := context.Background()

	// 解析CSV
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true

	// 读取表头
	headers, err := csvReader.Read()
	if err != nil {
		s.updateBatchStatus(ctx, batchID, "failed", 0, 0, err.Error())
		return
	}

	// 验证表头
	if !s.validateCSVHeaders(headers) {
		s.updateBatchStatus(ctx, batchID, "failed", 0, 0, "invalid csv headers")
		return
	}

	// 获取批次信息
	var batch WhitelistBatch
	if err := s.db.WithContext(ctx).First(&batch, "id = ?", batchID).Error; err != nil {
		return
	}

	totalCount := 0
	successCount := 0
	failedCount := 0
	var errors []string

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			errors = append(errors, fmt.Sprintf("row %d: %v", totalCount+1, err))
			continue
		}

		totalCount++

		// 解析记录
		entry, err := s.parseCSVRecord(record, headers, batch.ProjectID, batch.SaleID)
		if err != nil {
			failedCount++
			errors = append(errors, fmt.Sprintf("row %d: %v", totalCount, err))
			continue
		}

		// 添加到白名单
		_, err = s.AddToWhitelist(ctx, entry, batch.CreatedBy)
		if err != nil {
			failedCount++
			errors = append(errors, fmt.Sprintf("row %d: %v", totalCount, err))
		} else {
			successCount++
		}
	}

	// 更新批次状态
	status := "completed"
	if successCount == 0 {
		status = "failed"
	}
	errorStr := ""
	if len(errors) > 0 {
		errorStr = strings.Join(errors, "; ")
	}

	s.updateBatchStatus(ctx, batchID, status, totalCount, successCount, errorStr)
}

// updateBatchStatus 更新批次状态
func (s *WhitelistService) updateBatchStatus(ctx context.Context, batchID, status string, total, success int, errors string) {
	s.db.WithContext(ctx).Model(&WhitelistBatch{}).
		Where("id = ?", batchID).
		Updates(map[string]interface{}{
			"status":        status,
			"total_count":   total,
			"success_count": success,
			"failed_count":  total - success,
			"errors":        errors,
		})
}

// validateCSVHeaders 验证CSV表头
func (s *WhitelistService) validateCSVHeaders(headers []string) bool {
	required := []string{"address", "user_id"}
	headerMap := make(map[string]bool)
	for _, h := range headers {
		headerMap[strings.ToLower(strings.TrimSpace(h))] = true
	}
	for _, r := range required {
		if !headerMap[r] {
			return false
		}
	}
	return true
}

// parseCSVRecord 解析CSV记录
func (s *WhitelistService) parseCSVRecord(record []string, headers []string, projectID, saleID string) (*AddWhitelistRequest, error) {
	entry := &AddWhitelistRequest{
		ProjectID: projectID,
		SaleID:    saleID,
	}

	headerMap := make(map[int]string)
	for i, h := range headers {
		headerMap[i] = strings.ToLower(strings.TrimSpace(h))
	}

	for i, value := range record {
		if i >= len(headers) {
			break
		}

		header := headerMap[i]
		switch header {
		case "address":
			entry.Address = strings.TrimSpace(value)
		case "user_id":
			entry.UserID = strings.TrimSpace(value)
		case "max_allocation":
			if value != "" {
				allocation, err := strconv.ParseInt(value, 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid max_allocation: %v", err)
				}
				entry.MaxAllocation = allocation
			}
		case "kyc_level":
			if value != "" {
				level, err := strconv.ParseUint(value, 10, 8)
				if err != nil {
					return nil, fmt.Errorf("invalid kyc_level: %v", err)
				}
				entry.KYCLevel = KYCLevel(level)
			}
		}
	}

	if entry.Address == "" || entry.UserID == "" {
		return nil, ErrInvalidCSVFormat
	}

	return entry, nil
}

// ExportWhitelistToCSV 导出白名单到CSV
func (s *WhitelistService) ExportWhitelistToCSV(ctx context.Context, projectID, saleID string) (*CSVExport, error) {
	entries, err := s.GetWhitelist(ctx, &WhitelistQuery{
		ProjectID: projectID,
		SaleID:    saleID,
	})
	if err != nil {
		return nil, err
	}

	// 构建CSV
	var buf strings.Builder
	writer := csv.NewWriter(&buf)

	// 写入表头
	writer.Write([]string{"address", "user_id", "max_allocation", "purchased_amount", "kyc_level", "is_active", "created_at"})

	// 写入数据
	for _, entry := range entries {
		writer.Write([]string{
			entry.Address,
			entry.UserID,
			strconv.FormatInt(entry.MaxAllocation, 10),
			strconv.FormatInt(entry.PurchasedAmount, 10),
			strconv.FormatUint(uint64(entry.KYCLevel), 10),
			strconv.FormatBool(entry.IsActive),
			entry.CreatedAt.Format(time.RFC3339),
		})
	}

	writer.Flush()

	return &CSVExport{
		Filename: fmt.Sprintf("whitelist_%s_%s_%s.csv", projectID, saleID, time.Now().Format("YYYYMMDD")),
		Content:  buf.String(),
		Count:    len(entries),
	}, nil
}

// CSVExport CSV导出结果
type CSVExport struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
	Count    int    `json:"count"`
}

// BatchResult 批量操作结果
type BatchResult struct {
	Total   int               `json:"total"`
	Success int               `json:"success"`
	Failed  int               `json:"failed"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// RemoveFromWhitelist 从白名单移除
func (s *WhitelistService) RemoveFromWhitelist(ctx context.Context, projectID, saleID, address string) error {
	result := s.db.WithContext(ctx).
		Where("project_id = ? AND sale_id = ? AND address = ?", projectID, saleID, strings.ToLower(address)).
		Delete(&WhitelistEntry{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrWhitelistNotFound
	}

	s.logger.Info("removed from whitelist",
		"project_id", projectID,
		"sale_id", saleID,
		"address", address,
	)

	return nil
}

// UpdateWhitelistEntry 更新白名单条目
func (s *WhitelistService) UpdateWhitelistEntry(ctx context.Context, entryID uint64, updates map[string]interface{}) error {
	return s.db.WithContext(ctx).Model(&WhitelistEntry{}).
		Where("id = ?", entryID).
		Updates(updates).Error
}

// IsWhitelisted 检查是否在白名单中
func (s *WhitelistService) IsWhitelisted(ctx context.Context, projectID, saleID, address string) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&WhitelistEntry{}).
		Where("project_id = ? AND sale_id = ? AND address = ? AND is_active = ?",
			projectID, saleID, strings.ToLower(address), true).
		Count(&count).Error
	return count > 0, err
}

// GetWhitelistEntry 获取白名单条目
func (s *WhitelistService) GetWhitelistEntry(ctx context.Context, projectID, saleID, address string) (*WhitelistEntry, error) {
	var entry WhitelistEntry
	err := s.db.WithContext(ctx).
		Where("project_id = ? AND sale_id = ? AND address = ?", projectID, saleID, strings.ToLower(address)).
		First(&entry).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWhitelistNotFound
		}
		return nil, err
	}
	return &entry, nil
}

// GetWhitelist 获取白名单列表
func (s *WhitelistService) GetWhitelist(ctx context.Context, query *WhitelistQuery) ([]*WhitelistEntry, error) {
	db := s.db.WithContext(ctx).Model(&WhitelistEntry{})

	if query.ProjectID != "" {
		db = db.Where("project_id = ?", query.ProjectID)
	}
	if query.SaleID != "" {
		db = db.Where("sale_id = ?", query.SaleID)
	}
	if query.UserID != "" {
		db = db.Where("user_id = ?", query.UserID)
	}
	if query.Address != "" {
		db = db.Where("address = ?", strings.ToLower(query.Address))
	}
	if query.IsActive != nil {
		db = db.Where("is_active = ?", *query.IsActive)
	}
	if query.KYCLevel > 0 {
		db = db.Where("kyc_level >= ?", query.KYCLevel)
	}

	var entries []*WhitelistEntry
	if err := db.Order("created_at DESC").Find(&entries).Error; err != nil {
		return nil, err
	}

	return entries, nil
}

// GetWhitelistCount 获取白名单数量
func (s *WhitelistService) GetWhitelistCount(ctx context.Context, projectID, saleID string) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).Model(&WhitelistEntry{}).
		Where("project_id = ? AND sale_id = ? AND is_active = ?", projectID, saleID, true).
		Count(&count).Error
	return count, err
}

// CheckKYCStatus 检查KYC状态
func (s *WhitelistService) CheckKYCStatus(ctx context.Context, address string) (*KYCStatusResult, error) {
	// 优先从链上查询
	if s.kycClient != nil {
		valid, err := s.kycClient.IsKYCValid(ctx, address)
		if err == nil && valid {
			level, _ := s.kycClient.GetKYCLevel(ctx, address)
			return &KYCStatusResult{
				Address:  address,
				IsValid:  true,
				Level:    level,
				Status:   KYCStatusApproved,
				Source:   "blockchain",
			}, nil
		}
	}

	// 从数据库查询
	var record KYCRecord
	err := s.db.WithContext(ctx).
		Where("address = ?", strings.ToLower(address)).
		Order("submitted_at DESC").
		First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &KYCStatusResult{
				Address:  address,
				IsValid:  false,
				Status:   "",
				Source:   "database",
			}, nil
		}
		return nil, err
	}

	// 检查是否过期
	isValid := record.Status == KYCStatusApproved
	if isValid && record.ExpiresAt != nil && time.Now().After(*record.ExpiresAt) {
		isValid = false
	}

	return &KYCStatusResult{
		Address:   record.Address,
		IsValid:   isValid,
		Level:     record.Level,
		Status:    record.Status,
		VerifiedAt: record.VerifiedAt,
		ExpiresAt:  record.ExpiresAt,
		Source:    "database",
	}, nil
}

// KYCStatusResult KYC状态查询结果
type KYCStatusResult struct {
	Address    string     `json:"address"`
	IsValid    bool       `json:"is_valid"`
	Level      KYCLevel   `json:"level"`
	Status     KYCStatus  `json:"status"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	Source     string     `json:"source"`
}

// UpdatePurchasedAmount 更新已购买数量
func (s *WhitelistService) UpdatePurchasedAmount(ctx context.Context, projectID, saleID, address string, amount int64) error {
	entry, err := s.GetWhitelistEntry(ctx, projectID, saleID, address)
	if err != nil {
		return err
	}

	newAmount := entry.PurchasedAmount + amount

	// 检查是否超过最大额度
	if entry.MaxAllocation > 0 && newAmount > entry.MaxAllocation {
		return ErrInvalidAllocation
	}

	return s.db.WithContext(ctx).Model(&WhitelistEntry{}).
		Where("id = ?", entry.ID).
		Update("purchased_amount", newAmount).Error
}

// GetRemainingAllocation 获取剩余额度
func (s *WhitelistService) GetRemainingAllocation(ctx context.Context, projectID, saleID, address string) (int64, error) {
	entry, err := s.GetWhitelistEntry(ctx, projectID, saleID, address)
	if err != nil {
		return 0, err
	}

	if entry.MaxAllocation == 0 {
		return -1, nil // 无限制
	}

	remaining := entry.MaxAllocation - entry.PurchasedAmount
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}

// isValidAddress 验证地址格式
func (s *WhitelistService) isValidAddress(address string) bool {
	// Aptos地址格式验证: 0x + 64位十六进制
	if len(address) != 66 {
		return false
	}
	if !strings.HasPrefix(address, "0x") {
		return false
	}
	for i := 2; i < len(address); i++ {
		c := address[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// SyncKYCStatus 同步KYC状态
func (s *WhitelistService) SyncKYCStatus(ctx context.Context, address string) error {
	if s.kycClient == nil {
		return nil
	}

	valid, err := s.kycClient.IsKYCValid(ctx, address)
	if err != nil {
		return err
	}

	var level KYCLevel
	var verifiedAt, expiresAt *time.Time

	if valid {
		level, _ = s.kycClient.GetKYCLevel(ctx, address)
		info, err := s.kycClient.GetKYCInfo(ctx, address)
		if err == nil {
			verifiedAt = &info.VerifiedAt
			expiresAt = &info.ExpiresAt
		}
	}

	// 更新所有相关白名单条目
	return s.db.WithContext(ctx).Model(&WhitelistEntry{}).
		Where("address = ?", strings.ToLower(address)).
		Updates(map[string]interface{}{
			"kyc_level":       level,
			"kyc_verified_at": verifiedAt,
			"kyc_expires_at":  expiresAt,
		}).Error
}

// GetBatchStatus 获取导入批次状态
func (s *WhitelistService) GetBatchStatus(ctx context.Context, batchID string) (*WhitelistBatch, error) {
	var batch WhitelistBatch
	if err := s.db.WithContext(ctx).First(&batch, "id = ?", batchID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("batch not found")
		}
		return nil, err
	}
	return &batch, nil
}
