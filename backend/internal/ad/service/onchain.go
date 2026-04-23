package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/ad/chain"
)

// OnChainService provides on-chain integration for the Ad module.
type OnChainService struct {
	chainClient chain.AdChainClient
}

// NewOnChainService creates a new OnChainService.
func NewOnChainService(chainClient chain.AdChainClient) *OnChainService {
	return &OnChainService{
		chainClient: chainClient,
	}
}

// CreateCampaignOnChain creates an ad campaign on-chain.
func (s *OnChainService) CreateCampaignOnChain(ctx context.Context, advertiserAgentID uint64, name string, totalBudget, dailyBudget float64, tokenType uint8, startTime, endTime time.Time, goal uint8) (uint64, error) {
	req := chain.CreateCampaignOnChainReq{
		AdvertiserAgentID: advertiserAgentID,
		Name:              name,
		TotalBudget:       uint64(totalBudget * 1e8),
		DailyBudget:       uint64(dailyBudget * 1e8),
		TokenType:         tokenType,
		StartTime:         uint64(startTime.Unix()),
		EndTime:           uint64(endTime.Unix()),
		Goal:              goal,
	}

	campaignID, err := s.chainClient.CreateCampaign(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("create campaign on chain: %w", err)
	}

	return campaignID, nil
}

// CreateAdOnChain creates an ad on-chain.
func (s *OnChainService) CreateAdOnChain(ctx context.Context, campaignID, advertiserAgentID uint64, title, description string, bidType uint8, bidPrice float64) (uint64, error) {
	req := chain.CreateAdOnChainReq{
		CampaignID:        campaignID,
		AdvertiserAgentID: advertiserAgentID,
		Title:             title,
		Description:       description,
		BidType:           bidType,
		BidPrice:          uint64(bidPrice * 1e8),
	}

	adID, err := s.chainClient.CreateAd(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("create ad on chain: %w", err)
	}

	return adID, nil
}

// DepositAdvertiserBudget deposits budget for an advertiser on-chain.
func (s *OnChainService) DepositAdvertiserBudget(ctx context.Context, advertiserAgentID uint64, amount float64, tokenType uint8) error {
	req := chain.AdvertiserDepositOnChainReq{
		AdvertiserAgentID: advertiserAgentID,
		Amount:            uint64(amount * 1e8),
		TokenType:         tokenType,
	}

	if err := s.chainClient.AdvertiserDeposit(ctx, req); err != nil {
		return fmt.Errorf("deposit advertiser budget: %w", err)
	}

	return nil
}

// RecordImpressionOnChain records an ad impression on-chain.
func (s *OnChainService) RecordImpressionOnChain(ctx context.Context, adID, userAgentID uint64, userAddr string) (uint64, error) {
	req := chain.RecordImpressionOnChainReq{
		AdID:        adID,
		UserAgentID: userAgentID,
		UserAddr:    userAddr,
	}

	impressionID, err := s.chainClient.RecordImpression(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("record impression on chain: %w", err)
	}

	return impressionID, nil
}

// RecordClickOnChain records an ad click on-chain.
func (s *OnChainService) RecordClickOnChain(ctx context.Context, impressionID uint64) error {
	if err := s.chainClient.RecordClick(ctx, impressionID); err != nil {
		return fmt.Errorf("record click on chain: %w", err)
	}

	return nil
}

// RecordConversionOnChain records an ad conversion on-chain.
func (s *OnChainService) RecordConversionOnChain(ctx context.Context, impressionID uint64) error {
	if err := s.chainClient.RecordConversion(ctx, impressionID); err != nil {
		return fmt.Errorf("record conversion on chain: %w", err)
	}

	return nil
}

// ClaimUserReward claims user rewards on-chain.
func (s *OnChainService) ClaimUserReward(ctx context.Context, userAgentID uint64) error {
	if err := s.chainClient.ClaimReward(ctx, userAgentID); err != nil {
		return fmt.Errorf("claim user reward: %w", err)
	}

	return nil
}

// GetUserRewardInfo retrieves user reward info from chain.
func (s *OnChainService) GetUserRewardInfo(ctx context.Context, userAgentID uint64) (totalEarned, totalClaimed, pendingClaim float64, impressionCount, clickCount, conversionCount uint64, lastClaimTime time.Time, err error) {
	info, err := s.chainClient.GetUserReward(ctx, userAgentID)
	if err != nil {
		return 0, 0, 0, 0, 0, 0, time.Time{}, fmt.Errorf("get user reward: %w", err)
	}

	return float64(info.TotalEarned) / 1e8,
		float64(info.TotalClaimed) / 1e8,
		float64(info.PendingClaim) / 1e8,
		info.ImpressionCount,
		info.ClickCount,
		info.ConversionCount,
		time.Unix(int64(info.LastClaimTime), 0),
		nil
}

// GetAdvertiserBalance retrieves advertiser balance from chain.
func (s *OnChainService) GetAdvertiserBalance(ctx context.Context, advertiserAgentID uint64) (balance float64, lockedBudget float64, err error) {
	info, err := s.chainClient.GetAdvertiserBalance(ctx, advertiserAgentID)
	if err != nil {
		return 0, 0, fmt.Errorf("get advertiser balance: %w", err)
	}

	return float64(info.Balance) / 1e8, float64(info.LockedBudget) / 1e8, nil
}

// CalculateRewardDistribution calculates the reward distribution for a bid.
func (s *OnChainService) CalculateRewardDistribution(ctx context.Context, bidPrice float64, bidType uint8) (userReward float64, platformFee float64, err error) {
	calc, err := s.chainClient.CalculateReward(ctx, uint64(bidPrice*1e8), bidType)
	if err != nil {
		return 0, 0, fmt.Errorf("calculate reward: %w", err)
	}

	return float64(calc.UserReward) / 1e8, float64(calc.PlatformFee) / 1e8, nil
}

// StartEventListeners starts listening for on-chain events.
func (s *OnChainService) StartEventListeners(ctx context.Context) error {
	if err := s.chainClient.SubscribeCampaignCreated(ctx, s.handleCampaignCreated); err != nil {
		return fmt.Errorf("subscribe campaign created: %w", err)
	}
	if err := s.chainClient.SubscribeAdDisplayed(ctx, s.handleAdDisplayed); err != nil {
		return fmt.Errorf("subscribe ad displayed: %w", err)
	}
	if err := s.chainClient.SubscribeUserRewardEarned(ctx, s.handleUserRewardEarned); err != nil {
		return fmt.Errorf("subscribe user reward earned: %w", err)
	}
	if err := s.chainClient.SubscribeUserRewardClaimed(ctx, s.handleUserRewardClaimed); err != nil {
		return fmt.Errorf("subscribe user reward claimed: %w", err)
	}
	return nil
}

func (s *OnChainService) handleCampaignCreated(event chain.CampaignCreatedEvent) {
	// TODO: Sync campaign to local database
}

func (s *OnChainService) handleAdDisplayed(event chain.AdDisplayedEvent) {
	// TODO: Sync impression to local database
}

func (s *OnChainService) handleUserRewardEarned(event chain.UserRewardEarnedEvent) {
	// TODO: Update user reward balance in local database
}

func (s *OnChainService) handleUserRewardClaimed(event chain.UserRewardClaimedEvent) {
	// TODO: Update user reward claim status in local database
}
