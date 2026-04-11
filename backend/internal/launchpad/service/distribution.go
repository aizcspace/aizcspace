package service

import (
	"context"
)

// DistributionService 分发服务
type DistributionService struct{}

// NewDistributionService 创建分发服务
func NewDistributionService() *DistributionService {
	return &DistributionService{}
}

// DistributeToken 分发代币
func (s *DistributionService) DistributeToken(ctx context.Context, projectID string, recipients []string, amounts []int64) error {
	// 预留分发逻辑
	return nil
}

// GetDistributionStatus 获取分发状态
func (s *DistributionService) GetDistributionStatus(ctx context.Context, projectID string) (string, error) {
	// 预留状态查询
	return "", nil
}
