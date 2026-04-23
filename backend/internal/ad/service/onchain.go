package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/ad/chain"
	"gaas-platform/backend/internal/ad/types"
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
func (s *OnChainService) CreateCampaignOnChain(ctx context.Context, campaign *types.AdCampaign) (uint64, error) {
	req := chain.CreateCampaignOnChainReq{
		AdvertiserAgentID: campaign.AdvertiserAgentID,
		Name:              campaign.Name,
		TotalBudget:       uint64(campaign.TotalBudget),
		DailyBudget:       uint64(campaign.DailyBudget),
		TokenType:         campaign.TokenType,
		StartTime:         uint64(campaign.StartTime.Unix()),
		EndTime:           uint64(campaign.EndTime.Unix()),
		Goal:              campaign.Goal,
	}

	campaignID, err := s.chainClient.CreateCampaign(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("create campaign on chain: %w", err)
	}

	return campaignID, nil
}

// CreateAdOnChain creates an ad on-chain.
func (s *OnChainService) CreateAdOnChain(ctx context.Context, ad *types.Ad) (uint64, error) {
	req := chain.CreateAdOnChainReq{
		CampaignID:        ad.CampaignID,
		AdvertiserAgentID: ad.AdvertiserAgentID,
		Title:             ad.Title,
		Description:       ad.Description,
		CreativeHash:      []byte(ad.CreativeURL), // Simplified
		LandingURLHash:    []byte(ad.LandingURL),
		BidType:           ad.BidType,
		BidPrice:          uint64(ad.BidPrice),
		TargetingHash:     []byte(fmt.Sprintf("%v", ad.Targeting)),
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
		Amount:            uint64(amount * 1e8), // Convert to smallest unit
		TokenType:         tokenType,
	}

	if err := s.chainClient.AdvertiserDeposit(ctx, req); err != nil {
		return fmt.Errorf("deposit advertiser budget: %w", err)
	}

	return nil
}

// RecordImpressionOnChain records an ad impression on-chain.
func (s *OnChainService) RecordImpressionOnChain(ctx context.Context, impression *types.AdImpression) (uint64, error) {
	req := chain.RecordImpressionOnChainReq{
		AdID:        impression.AdID,
		UserAgentID: impression.UserAgentID,
		UserAddr:    impression.UserAddr,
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
func (s *OnChainService) GetUserRewardInfo(ctx context.Context, userAgentID uint64) (*types.UserReward, error) {
	info, err := s.chainClient.GetUserReward(ctx, userAgentID)
	if err != nil {
		return nil, fmt.Errorf("get user reward: %w", err)
	}

	return &types.UserReward{
		UserAgentID:     info.UserAgentID,
		TotalEarned:     float64(info.TotalEarned) / 1e8,
		TotalClaimed:    float64(info.TotalClaimed) / 1e8,
		PendingClaim:    float64(info.PendingClaim) / 1e8,
		ImpressionCount: info.ImpressionCount,
		ClickCount:      info.ClickCount,
		ConversionCount: info.ConversionCount,
		LastClaimTime:   time.Unix(int64(info.LastClaimTime), 0),
	}, nil
}

// GetAdvertiserBalance retrieves advertiser balance from chain.
func (s *OnChainService) GetAdvertiserBalance(ctx context.Context, advertiserAgentID uint64) (balance float64, lockedBudget float64, error error) {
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
	// Subscribe to CampaignCreated events
	if err := s.chainClient.SubscribeCampaignCreated(ctx, s.handleCampaignCreated); err != nil {
		return fmt.Errorf("subscribe campaign created: %w", err)
	}

	// Subscribe to AdDisplayed events
	if err := s.chainClient.SubscribeAdDisplayed(ctx, s.handleAdDisplayed); err != nil {
		return fmt.Errorf("subscribe ad displayed: %w", err)
	}

	// Subscribe to UserRewardEarned events
	if err := s.chainClient.SubscribeUserRewardEarned(ctx, s.handleUserRewardEarned); err != nil {
		return fmt.Errorf("subscribe user reward earned: %w", err)
	}

	// Subscribe to UserRewardClaimed events
	if err := s.chainClient.SubscribeUserRewardClaimed(ctx, s.handleUserRewardClaimed); err != nil {
		return fmt.Errorf("subscribe user reward claimed: %w", err)
	}

	return nil
}

// handleCampaignCreated handles CampaignCreated events.
func (s *OnChainService) handleCampaignCreated(event chain.CampaignCreatedEvent) {
	// TODO: Update local database with campaign info
	// This would typically involve calling a repository method
}

// handleAdDisplayed handles AdDisplayed events.
func (s *OnChainService) handleAdDisplayed(event chain.AdDisplayedEvent) {
	// TODO: Update impression status and user rewards in local database
}

// handleUserRewardEarned handles UserRewardEarned events.
func (s *OnChainService) handleUserRewardEarned(event chain.UserRewardEarnedEvent) {
	// TODO: Update user reward balance in local database
}

// handleUserRewardClaimed handles UserRewardClaimed events.
func (s *OnChainService) handleUserRewardClaimed(event chain.UserRewardClaimedEvent) {
	// TODO: Update user reward claim status in local database
}
