package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/kyc/provider"
	"gaas-platform/backend/internal/kyc/repository"
	"gaas-platform/backend/internal/kyc/types"
)

// KYCLog KYC日志
type KYCLog struct {
	ID           int64                  `json:"id"`
	UserID       string                 `json:"user_id"`
	ApplyID      string                 `json:"apply_id"`
	Action       string                 `json:"action"`
	RequestData  map[string]interface{} `json:"request_data,omitempty"`
	ResponseData map[string]interface{} `json:"response_data,omitempty"`
	ErrorMsg     string                 `json:"error_msg,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

// WebhookService 回调处理服务
type WebhookService struct {
	kycService    *KYCService
	logRepository repository.LogRepository
}

// NewWebhookService 创建回调服务
func NewWebhookService(kycService *KYCService, logRepo repository.LogRepository) *WebhookService {
	return &WebhookService{
		kycService:    kycService,
		logRepository: logRepo,
	}
}

// SetLogRepository 设置日志仓储
func (s *WebhookService) SetLogRepository(logRepo repository.LogRepository) {
	s.logRepository = logRepo
}

// WebhookPayload 回调payload
type WebhookPayload struct {
	Provider  string                 `json:"provider"`
	ApplyID   string                 `json:"apply_id"`
	Status    string                 `json:"status"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Signature string                 `json:"signature,omitempty"`
	Timestamp int64                  `json:"timestamp"`
}

// HandleJumioWebhook 处理Jumio回调
func (s *WebhookService) HandleJumioWebhook(ctx context.Context, payload []byte) (*provider.KYCResult, error) {
	var webhookPayload WebhookPayload
	if err := json.Unmarshal(payload, &webhookPayload); err != nil {
		return nil, fmt.Errorf("failed to parse webhook payload: %w", err)
	}

	// 验证签名
	if err := s.kycService.VerifyWebhook(ctx, types.KYCProviderJumio, payload); err != nil {
		return nil, fmt.Errorf("webhook signature verification failed: %w", err)
	}

	// 获取认证结果
	result, err := s.kycService.GetResult(ctx, types.KYCProviderJumio, webhookPayload.ApplyID)
	if err != nil {
		return nil, err
	}

	// 记录日志
	s.log(ctx, webhookPayload.ApplyID, "jumio_callback", map[string]interface{}{
		"status": webhookPayload.Status,
	}, map[string]interface{}{"result": result}, nil)

	return result, nil
}

// HandleAliyunWebhook 处理阿里云回调
func (s *WebhookService) HandleAliyunWebhook(ctx context.Context, payload []byte) (*provider.KYCResult, error) {
	var webhookPayload WebhookPayload
	if err := json.Unmarshal(payload, &webhookPayload); err != nil {
		return nil, fmt.Errorf("failed to parse webhook payload: %w", err)
	}

	// 验证签名
	if err := s.kycService.VerifyWebhook(ctx, types.KYCProviderAliyun, payload); err != nil {
		return nil, fmt.Errorf("webhook signature verification failed: %w", err)
	}

	// 获取认证结果
	result, err := s.kycService.GetResult(ctx, types.KYCProviderAliyun, webhookPayload.ApplyID)
	if err != nil {
		return nil, err
	}

	// 记录日志
	s.log(ctx, webhookPayload.ApplyID, "aliyun_callback", map[string]interface{}{
		"status": webhookPayload.Status,
	}, map[string]interface{}{"result": result}, nil)

	return result, nil
}

// log 记录KYC日志
func (s *WebhookService) log(ctx context.Context, applyID, action string, reqData, respData map[string]interface{}, err error) {
	if s.logRepository == nil {
		return
	}

	model := &repository.KYCLogModel{
		UserID:       "",
		ApplyID:      applyID,
		Action:       action,
		RequestData:  reqData,
		ResponseData: respData,
		CreatedAt:    time.Now(),
	}

	if err != nil {
		model.ErrorMsg = err.Error()
	}

	_ = s.logRepository.Save(ctx, model)
}

// LogService 日志服务 (兼容旧接口，已废弃，请直接使用 repository.LogRepository)
type LogService struct {
	repo repository.LogRepository
}

// NewLogService 创建日志服务
func NewLogService(repo repository.LogRepository) *LogService {
	return &LogService{repo: repo}
}

// Save 保存日志
func (s *LogService) Save(ctx context.Context, log *KYCLog) error {
	if s.repo == nil {
		return nil
	}
	model := &repository.KYCLogModel{
		UserID:       log.UserID,
		ApplyID:      log.ApplyID,
		Action:       log.Action,
		RequestData:  log.RequestData,
		ResponseData: log.ResponseData,
		ErrorMsg:     log.ErrorMsg,
		CreatedAt:    log.CreatedAt,
	}
	return s.repo.Save(ctx, model)
}

// GetByApplyID 根据申请ID获取日志
func (s *LogService) GetByApplyID(ctx context.Context, applyID string) ([]*KYCLog, error) {
	if s.repo == nil {
		return nil, nil
	}
	models, err := s.repo.GetByApplyID(ctx, applyID)
	if err != nil {
		return nil, err
	}
	logs := make([]*KYCLog, 0, len(models))
	for _, m := range models {
		logs = append(logs, &KYCLog{
			ID:           m.ID,
			UserID:       m.UserID,
			ApplyID:      m.ApplyID,
			Action:       m.Action,
			RequestData:  m.RequestData,
			ResponseData: m.ResponseData,
			ErrorMsg:     m.ErrorMsg,
			CreatedAt:    m.CreatedAt,
		})
	}
	return logs, nil
}
