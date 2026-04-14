package crowd

import (
	"context"
)

// Contribution 贡献记录
type Contribution struct {
	ID        uint   `json:"id"`
	ProjectID string `json:"project_id"`
	UserID    string `json:"user_id"`
	Token     string `json:"token"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
}

// ParticipateRequest 参与众筹请求
type ParticipateRequest struct {
	ProjectID string `json:"project_id"`
	Token     string `json:"token"`
	Amount    int64  `json:"amount"`
}

// ContributionService 贡献服务
type ContributionService struct{}

// NewContributionService 创建贡献服务
func NewContributionService() *ContributionService {
	return &ContributionService{}
}

// Participate 参与众筹
func (s *ContributionService) Participate(ctx context.Context, req *ParticipateRequest, userID string) (*Contribution, error) {
	contribution := &Contribution{
		ID:        0,
		ProjectID: req.ProjectID,
		UserID:    userID,
		Token:     req.Token,
		Amount:    req.Amount,
		Status:    "pending",
	}
	return contribution, nil
}

// GetUserContributions 获取用户贡献记录
func (s *ContributionService) GetUserContributions(ctx context.Context, userID string) ([]*Contribution, error) {
	// 预留查询逻辑: 实际生产环境应从数据库查询
	return []*Contribution{}, nil
}
