package service

import (
	"context"
	"time"

	"gaas-platform/backend/internal/federated/store"
)

// RewardStatusPending 奖励状态 - 待领取
const RewardStatusPending = "pending"

// RewardStatusClaimed 奖励状态 - 已领取
const RewardStatusClaimed = "claimed"

// RewardService 奖励服务
type RewardService struct {
	contribRepo *store.ContributionRepository
	rewardRepo  *store.RewardRepository
	calc        *Calculator
}

// Reward 奖励记录（从store导入）
type Reward = store.Reward

// NewRewardService 创建奖励服务
func NewRewardService(contribRepo *store.ContributionRepository, rewardRepo *store.RewardRepository, calc *Calculator) *RewardService {
	return &RewardService{
		contribRepo: contribRepo,
		rewardRepo:  rewardRepo,
		calc:        calc,
	}
}

// GetByUser 获取用户的奖励记录
func (s *RewardService) GetByUser(ctx context.Context, userID string) ([]*Reward, error) {
	return s.rewardRepo.GetByUserID(ctx, userID)
}

// Claim 领取奖励
func (s *RewardService) Claim(ctx context.Context, userID string, rewardID int64) error {
	reward, err := s.rewardRepo.GetByID(ctx, rewardID)
	if err != nil {
		return err
	}

	if reward.UserID != userID {
		return ErrUnauthorized
	}

	if reward.Status == RewardStatusClaimed {
		return ErrAlreadyClaimed
	}

	now := time.Now()
	reward.Status = RewardStatusClaimed
	reward.ClaimedAt = &now

	return s.rewardRepo.Update(ctx, reward)
}

// DistributeByMonth 月底发放奖励
func (s *RewardService) DistributeByMonth(ctx context.Context, userID string, adFee float64) error {
	// 获取用户当月所有贡献
	contributions, err := s.contribRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	// 计算总奖励
	var totalReward float64
	for _, c := range contributions {
		reward := s.calc.CalculateFromContribution(c)
		totalReward += reward
	}

	// 创建奖励记录
	reward := &Reward{
		UserID:    userID,
		Amount:    int64(totalReward),
		Source:    ContributionTypeConversation,
		Status:    RewardStatusPending,
		CreatedAt: time.Now(),
	}

	return s.rewardRepo.Create(ctx, reward)
}

// 错误定义
var (
	ErrUnauthorized   = &RewardError{Code: "unauthorized", Message: "unauthorized"}
	ErrAlreadyClaimed = &RewardError{Code: "already_claimed", Message: "reward already claimed"}
)

// RewardError 奖励错误
type RewardError struct {
	Code    string
	Message string
}

func (e *RewardError) Error() string {
	return e.Message
}
