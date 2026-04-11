package provider

import (
	"context"
	"fmt"
	"time"
)

// MockProvider 测试用KYC提供商
type MockProvider struct{}

// NewMockProvider 创建Mock提供商
func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

// Apply 发起KYC申请 (Mock)
func (m *MockProvider) Apply(ctx context.Context, req *KYCApplyRequest) (*KYCApplyResponse, error) {
	applyID := fmt.Sprintf("MOCK-%d-%s", time.Now().UnixNano(), req.UserID[:min(8, len(req.UserID))])

	return &KYCApplyResponse{
		ApplyID:     applyID,
		RedirectURL: fmt.Sprintf("https://mock-kyc.example.com/verify?apply_id=%s", applyID),
		ExpiresAt:   time.Now().Add(30 * time.Minute).Unix(),
	}, nil
}

// GetResult 获取认证结果 (Mock - 总是返回已认证)
func (m *MockProvider) GetResult(ctx context.Context, applyID string) (*KYCResult, error) {
	return &KYCResult{
		ApplyID:     applyID,
		Status:      "approved",
		Name:        "Test User",
		IDCardType:  "id_card",
		RiskLevel:   "low",
		RiskScore:   10,
		ApprovedAt:  time.Now().Unix(),
		ExpiresAt:   time.Now().Add(365 * 24 * time.Hour).Unix(),
	}, nil
}

// VerifyWebhook 验证回调签名 (Mock - 总是通过)
func (m *MockProvider) VerifyWebhook(ctx context.Context, payload []byte) error {
	return nil
}
