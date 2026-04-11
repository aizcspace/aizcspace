package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/kyc/provider"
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
	logService    *LogService
}

// NewWebhookService 创建回调服务
func NewWebhookService(kycService *KYCService) *WebhookService {
	return &WebhookService{
		kycService: kycService,
	}
}

// SetLogService 设置日志服务
func (s *WebhookService) SetLogService(logService *LogService) {
	s.logService = logService
}

// WebhookPayload 回调payload
type WebhookPayload struct {
	Provider    string                 `json:"provider"`
	ApplyID     string                 `json:"apply_id"`
	Status      string                 `json:"status"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Signature   string                 `json:"signature,omitempty"`
	Timestamp   int64                  `json:"timestamp"`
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
	if s.logService == nil {
		return
	}

	log := &KYCLog{
		UserID:       "",
		ApplyID:      applyID,
		Action:       action,
		RequestData:  reqData,
		ResponseData: respData,
		CreatedAt:    time.Now(),
	}

	if err != nil {
		log.ErrorMsg = err.Error()
	}

	s.logService.Save(ctx, log)
}

// LogService 日志服务
type LogService struct {
	// 实际实现需要注入存储
}

// Save 保存日志
func (s *LogService) Save(ctx context.Context, log *KYCLog) error {
	// 实际实现需要保存到数据库
	return nil
}

// GetByApplyID 根据申请ID获取日志
func (s *LogService) GetByApplyID(ctx context.Context, applyID string) ([]*KYCLog, error) {
	// 实际实现需要从数据库查询
	return nil, nil
}
