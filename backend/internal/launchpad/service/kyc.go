package service

import (
	"context"
)

// KYCStatus KYC状态
type KYCStatus string

const (
	KYCStatusPending  KYCStatus = "pending"
	KYCStatusPassed   KYCStatus = "passed"
	KYCStatusRejected KYCStatus = "rejected"
)

// KYCService KYC审核服务
type KYCService struct{}

// NewKYCService 创建KYC服务
func NewKYCService() *KYCService {
	return &KYCService{}
}

// Submit 提交KYC申请
func (s *KYCService) Submit(ctx context.Context, userID string, data map[string]interface{}) error {
	// 预留KYC提交逻辑
	return nil
}

// GetStatus 获取KYC状态
func (s *KYCService) GetStatus(ctx context.Context, userID string) (KYCStatus, error) {
	// 预留KYC状态查询
	return KYCStatusPending, nil
}

// Verify 审核KYC
func (s *KYCService) Verify(ctx context.Context, userID string, passed bool) error {
	// 预留KYC审核逻辑
	return nil
}
