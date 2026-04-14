package service

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// KYCStatus KYC状态
type KYCStatus string

const (
	KYCStatusPending  KYCStatus = "pending"
	KYCStatusPassed   KYCStatus = "passed"
	KYCStatusRejected KYCStatus = "rejected"
)

// KYCRecord KYC记录
type KYCRecord struct {
	UserID      string
	Status      KYCStatus
	Data        map[string]interface{}
	SubmittedAt time.Time
	VerifiedAt  *time.Time
	Reason      string
}

// KYCService KYC审核服务
type KYCService struct {
	mu      sync.RWMutex
	records map[string]*KYCRecord
}

// NewKYCService 创建KYC服务
func NewKYCService() *KYCService {
	return &KYCService{
		records: make(map[string]*KYCRecord),
	}
}

// Submit 提交KYC申请
func (s *KYCService) Submit(ctx context.Context, userID string, data map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.records[userID] = &KYCRecord{
		UserID:      userID,
		Status:      KYCStatusPending,
		Data:        data,
		SubmittedAt: time.Now(),
	}
	return nil
}

// GetStatus 获取KYC状态
func (s *KYCService) GetStatus(ctx context.Context, userID string) (KYCStatus, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, ok := s.records[userID]
	if !ok {
		return KYCStatusPending, nil
	}
	return record.Status, nil
}

// Verify 审核KYC
func (s *KYCService) Verify(ctx context.Context, userID string, passed bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	record, ok := s.records[userID]
	if !ok {
		return fmt.Errorf("kyc record not found for user: %s", userID)
	}

	now := time.Now()
	record.VerifiedAt = &now
	if passed {
		record.Status = KYCStatusPassed
		record.Reason = ""
	} else {
		record.Status = KYCStatusRejected
		record.Reason = "manual review rejected"
	}
	return nil
}
