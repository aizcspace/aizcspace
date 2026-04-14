package service

import (
	"context"
	"fmt"
	"sync"
)

// DistributionStatus 分发状态
type DistributionStatus string

const (
	DistributionStatusPending    DistributionStatus = "pending"
	DistributionStatusProcessing DistributionStatus = "processing"
	DistributionStatusCompleted  DistributionStatus = "completed"
)

// DistributionRecord 内部分发记录
type DistributionRecord struct {
	ProjectID     string
	Recipients    []string
	Amounts       []int64
	Status        DistributionStatus
	SuccessCount  int
	FailedCount   int
	ErrorMessages map[string]string
}

// DistributionService 分发服务
type DistributionService struct {
	mu    sync.RWMutex
	store map[string]*DistributionRecord
}

// NewDistributionService 创建分发服务
func NewDistributionService() *DistributionService {
	return &DistributionService{
		store: make(map[string]*DistributionRecord),
	}
}

// DistributeToken 分发代币
func (s *DistributionService) DistributeToken(ctx context.Context, projectID string, recipients []string, amounts []int64) error {
	if len(recipients) == 0 || len(recipients) != len(amounts) {
		return fmt.Errorf("invalid recipients or amounts")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	record := &DistributionRecord{
		ProjectID:     projectID,
		Recipients:    recipients,
		Amounts:       amounts,
		Status:        DistributionStatusCompleted,
		SuccessCount:  len(recipients),
		FailedCount:   0,
		ErrorMessages: make(map[string]string),
	}

	// 模拟分发结果验证
	for i, recipient := range recipients {
		if amounts[i] <= 0 {
			record.FailedCount++
			record.SuccessCount--
			record.ErrorMessages[recipient] = "amount must be positive"
		}
	}

	if record.FailedCount > 0 {
		record.Status = DistributionStatusProcessing
	}

	s.store[projectID] = record
	return nil
}

// GetDistributionStatus 获取分发状态
func (s *DistributionService) GetDistributionStatus(ctx context.Context, projectID string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, ok := s.store[projectID]
	if !ok {
		return "", fmt.Errorf("distribution not found for project: %s", projectID)
	}

	return string(record.Status), nil
}
