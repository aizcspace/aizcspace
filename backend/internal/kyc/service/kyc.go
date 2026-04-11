package service

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/kyc/provider"
	"gaas-platform/backend/internal/kyc/types"
)

// KYCService KYC核心服务
type KYCService struct {
	providers map[string]provider.KYCProvider
}

// NewKYCService 创建KYC服务
func NewKYCService() *KYCService {
	return &KYCService{
		providers: make(map[string]provider.KYCProvider),
	}
}

// RegisterProvider 注册KYC提供商
func (s *KYCService) RegisterProvider(name string, p provider.KYCProvider) {
	s.providers[name] = p
}

// GetProvider 获取提供商
func (s *KYCService) GetProvider(name string) (provider.KYCProvider, error) {
	p, ok := s.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", name)
	}
	return p, nil
}

// Apply 发起KYC申请
func (s *KYCService) Apply(ctx context.Context, req *provider.KYCApplyRequest) (*provider.KYCApplyResponse, error) {
	// 验证级别
	if !types.IsValidKYCLevel(req.Level) {
		return nil, fmt.Errorf("invalid KYC level: %s", req.Level)
	}

	// 获取提供商
	p, err := s.GetProvider(req.Provider)
	if err != nil {
		return nil, err
	}

	return p.Apply(ctx, req)
}

// GetResult 获取KYC认证结果
func (s *KYCService) GetResult(ctx context.Context, providerName, applyID string) (*provider.KYCResult, error) {
	p, err := s.GetProvider(providerName)
	if err != nil {
		return nil, err
	}

	return p.GetResult(ctx, applyID)
}

// VerifyWebhook 验证回调
func (s *KYCService) VerifyWebhook(ctx context.Context, providerName string, payload []byte) error {
	p, err := s.GetProvider(providerName)
	if err != nil {
		return err
	}

	return p.VerifyWebhook(ctx, payload)
}

// HandleCallback 处理回调
func (s *KYCService) HandleCallback(ctx context.Context, providerName string, payload []byte) (*provider.KYCResult, error) {
	// 验证签名
	if err := s.VerifyWebhook(ctx, providerName, payload); err != nil {
		return nil, fmt.Errorf("webhook verification failed: %w", err)
	}

	// 获取结果
	result, err := s.GetResult(ctx, providerName, "")
	if err != nil {
		return nil, err
	}

	// 更新状态
	return result, nil
}

// GetKYCStatus 获取用户KYC状态
func (s *KYCService) GetKYCStatus(ctx context.Context, userID string) (string, error) {
	// 实际实现需要查询数据库
	// 此处返回默认值
	return types.KYCStatusPending, nil
}

// SelectProviderByCountry 根据国家选择提供商
func (s *KYCService) SelectProviderByCountry(countryCode string) string {
	// 中国使用阿里云，其他使用Jumio
	switch countryCode {
	case "CN":
		return types.KYCProviderAliyun
	default:
		return types.KYCProviderJumio
	}
}
