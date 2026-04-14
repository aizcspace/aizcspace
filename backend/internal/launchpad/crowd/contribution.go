package crowd

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Contribution 贡献记录
type Contribution struct {
	ID        uint   `json:"id"`
	ProjectID string `json:"project_id"`
	UserID    string `json:"user_id"`
	Token     string `json:"token"`
	Amount    int64  `json:"amount"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"created_at"`
}

// ParticipateRequest 参与众筹请求
type ParticipateRequest struct {
	ProjectID string `json:"project_id"`
	Token     string `json:"token"`
	Amount    int64  `json:"amount"`
}

// ContributionService 贡献服务
type ContributionService struct {
	mu            sync.RWMutex
	contributions map[uint]*Contribution
	nextID        uint
}

// NewContributionService 创建贡献服务
func NewContributionService() *ContributionService {
	return &ContributionService{
		contributions: make(map[uint]*Contribution),
		nextID:        1,
	}
}

// Participate 参与众筹
func (s *ContributionService) Participate(ctx context.Context, req *ParticipateRequest, userID string) (*Contribution, error) {
	if req.ProjectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	contribution := &Contribution{
		ID:        s.nextID,
		ProjectID: req.ProjectID,
		UserID:    userID,
		Token:     req.Token,
		Amount:    req.Amount,
		Status:    "pending",
		CreatedAt: time.Now().Unix(),
	}
	s.contributions[contribution.ID] = contribution
	s.nextID++
	return contribution, nil
}

// GetUserContributions 获取用户贡献记录
func (s *ContributionService) GetUserContributions(ctx context.Context, userID string) ([]*Contribution, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []*Contribution
	for _, c := range s.contributions {
		if c.UserID == userID {
			copy := *c
			results = append(results, &copy)
		}
	}
	return results, nil
}

// GetProjectContributions 获取项目贡献记录
func (s *ContributionService) GetProjectContributions(ctx context.Context, projectID string) ([]*Contribution, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []*Contribution
	for _, c := range s.contributions {
		if c.ProjectID == projectID {
			copy := *c
			results = append(results, &copy)
		}
	}
	return results, nil
}

// UpdateStatus 更新贡献状态
func (s *ContributionService) UpdateStatus(ctx context.Context, id uint, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.contributions[id]
	if !ok {
		return fmt.Errorf("contribution not found: %d", id)
	}
	c.Status = status
	return nil
}
