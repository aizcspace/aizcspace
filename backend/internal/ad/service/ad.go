// Package service provides business logic for ad module
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/ad/repository"
	"gaas-platform/backend/internal/ad/types"
	"github.com/google/uuid"
)

// AdService defines ad business logic interface
type AdService interface {
	// FL operations
	JoinFL(ctx context.Context, userID string) (*types.FLClient, error)
	GetFLStatus(ctx context.Context, clientID string) (*types.FLClient, error)
	UploadModelUpdate(ctx context.Context, clientID string, update types.JSONB) error
	ListFLClients(ctx context.Context, page, pageSize int) ([]*types.FLClient, int64, error)

	// Matching operations
	MatchAds(ctx context.Context, req *types.MatchRequest) (*types.MatchResult, error)
	GetUserProfile(ctx context.Context, userID string) (types.JSONB, error)

	// Bidding operations
	HandleBidRequest(ctx context.Context, req *types.BidRequest) (*types.BidResponse, error)
	HandleWinNotice(ctx context.Context, auctionID string, price float64) error

	// Reward operations - aligned with AdMatching.move 90/10 split
	ProcessImpression(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error)
	ProcessClick(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error)
	ProcessConversion(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error)
	GetRewardBalance(ctx context.Context, userID string) (float64, error)
	ListRewards(ctx context.Context, userID string, page, pageSize int) ([]*types.UserReward, int64, error)
	WithdrawReward(ctx context.Context, userID string, amount float64) error

	// Advertiser operations
	CreateCampaign(ctx context.Context, advertiserID string, req *CreateCampaignRequest) (*types.Campaign, error)
	ListCampaigns(ctx context.Context, advertiserID string, page, pageSize int) ([]*types.Campaign, int64, error)
	CreateAd(ctx context.Context, campaignID string, req *CreateAdRequest) (*types.Ad, error)
	ListAds(ctx context.Context, status string, page, pageSize int) ([]*types.Ad, int64, error)
}

// RewardDistribution represents the result of an ad event revenue split.
// Matches AdMatching.move: 90% to user AI AGENT, 10% to platform.
type RewardDistribution struct {
	EventID      string    `json:"event_id"`
	AdID         string    `json:"ad_id"`
	UserID       string    `json:"user_id"`
	EventType    string    `json:"event_type"` // impression, click, conversion
	GrossRevenue float64   `json:"gross_revenue"`
	UserReward   float64   `json:"user_reward"`   // 90% of gross
	PlatformFee  float64   `json:"platform_fee"`  // 10% of gross
	CreatedAt    time.Time `json:"created_at"`
}

// CreateCampaignRequest represents create campaign request
type CreateCampaignRequest struct {
	Name        string    `json:"name"`
	TotalBudget float64   `json:"total_budget"`
	DailyBudget float64   `json:"daily_budget"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Goal        string    `json:"goal"`
}

// CreateAdRequest represents create ad request
type CreateAdRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	ImageURL    string  `json:"image_url"`
	LandingURL  string  `json:"landing_url"`
	BidType     string  `json:"bid_type"`
	BidPrice    float64 `json:"bid_price"`
}

// adService implements AdService
type adService struct {
	repo         repository.AdRepository
	rewardConfig *RewardConfig
	logger       *slog.Logger
}

// RewardConfig holds the 90/10 revenue split configuration aligned with on-chain contract.
type RewardConfig struct {
	UserShare     float64 // 90% to user AI AGENT
	PlatformShare float64 // 10% to platform
}

// defaultRewardConfig returns the on-chain aligned 90/10 split.
func defaultRewardConfig() *RewardConfig {
	return &RewardConfig{
		UserShare:     0.90,
		PlatformShare: 0.10,
	}
}

// NewAdService creates a new ad service with 90/10 revenue split.
func NewAdService(repo repository.AdRepository, logger *slog.Logger) AdService {
	if logger == nil {
		logger = slog.Default()
	}
	return &adService{
		repo:         repo,
		rewardConfig: defaultRewardConfig(),
		logger:       logger,
	}
}

// JoinFL registers a user as FL client
func (s *adService) JoinFL(ctx context.Context, userID string) (*types.FLClient, error) {
	client := &types.FLClient{
		ID:            uuid.New().String(),
		UserID:        userID,
		Status:        "online",
		LastHeartbeat: time.Now(),
		TotalRounds:   0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.repo.CreateFLClient(ctx, client); err != nil {
		return nil, fmt.Errorf("failed to create FL client: %w", err)
	}

	s.logger.Info("FL client joined", "client_id", client.ID, "user_id", userID)
	return client, nil
}

// GetFLStatus gets FL client status
func (s *adService) GetFLStatus(ctx context.Context, clientID string) (*types.FLClient, error) {
	return s.repo.GetFLClientByID(ctx, clientID)
}

// UploadModelUpdate handles model update upload
func (s *adService) UploadModelUpdate(ctx context.Context, clientID string, update types.JSONB) error {
	client, err := s.repo.GetFLClientByID(ctx, clientID)
	if err != nil {
		return err
	}
	if client == nil {
		return errors.New("FL client not found")
	}

	client.TotalRounds++
	client.LastHeartbeat = time.Now()
	client.UpdatedAt = time.Now()

	return s.repo.UpdateFLClient(ctx, client)
}

// ListFLClients lists FL clients
func (s *adService) ListFLClients(ctx context.Context, page, pageSize int) ([]*types.FLClient, int64, error) {
	return s.repo.ListFLClients(ctx, "", page, pageSize)
}

// MatchAds matches ads for a request
func (s *adService) MatchAds(ctx context.Context, req *types.MatchRequest) (*types.MatchResult, error) {
	start := time.Now()

	ads, _, err := s.repo.ListAds(ctx, "active", 1, 100)
	if err != nil {
		return nil, fmt.Errorf("failed to list ads: %w", err)
	}

	var matched []*types.MatchedAd
	for _, ad := range ads {
		score := s.calculateRelevance(ad, req)
		if score <= 0 {
			continue
		}
		matched = append(matched, &types.MatchedAd{
			AdID:           ad.ID,
			CampaignID:     ad.CampaignID,
			Title:          ad.Title,
			Description:    ad.Description,
			ImageURL:       ad.ImageURL,
			LandingURL:     ad.LandingURL,
			Score:          score,
			CTRScore:       score * 0.9,
			CVRScore:       score * 0.8,
			RelevanceScore: score,
			BidPrice:       ad.BidPrice,
		})
	}

	// Sort by score descending
	for i := 0; i < len(matched); i++ {
		for j := i + 1; j < len(matched); j++ {
			if matched[j].Score > matched[i].Score {
				matched[i], matched[j] = matched[j], matched[i]
			}
		}
		matched[i].Ranking = i + 1
	}

	latency := time.Since(start).Milliseconds()

	return &types.MatchResult{
		RequestID: req.RequestID,
		Ads:       matched,
		Latency:   latency,
	}, nil
}

// calculateRelevance calculates a simple relevance score between an ad and match request
func (s *adService) calculateRelevance(ad *types.Ad, req *types.MatchRequest) float64 {
	score := 0.5 // base score

	// Boost by keyword overlap
	if len(req.Keywords) > 0 && ad.Targeting != nil {
		if targetKeywords, ok := ad.Targeting["keywords"].([]interface{}); ok {
			for _, kw := range req.Keywords {
				for _, tkw := range targetKeywords {
					if kw == fmt.Sprintf("%v", tkw) {
						score += 0.1
					}
				}
			}
		}
	}

	// Boost by page category match
	if req.PageCategory != "" && ad.Targeting != nil {
		if categories, ok := ad.Targeting["categories"].([]interface{}); ok {
			for _, cat := range categories {
				if req.PageCategory == fmt.Sprintf("%v", cat) {
					score += 0.2
				}
			}
		}
	}

	if score > 1.0 {
		score = 1.0
	}
	return score
}

// GetUserProfile gets user profile for ad matching
func (s *adService) GetUserProfile(ctx context.Context, userID string) (types.JSONB, error) {
	// Build a minimal profile from available data.
	// In production this should integrate with the user analytics service.
	profile := types.JSONB{
		"user_id": userID,
	}

	// Try to enrich from rewards history (privacy-safe aggregation)
	rewards, _, err := s.repo.ListRewards(ctx, userID, 1, 100)
	if err == nil && len(rewards) > 0 {
		var total float64
		for _, r := range rewards {
			if r.Amount > 0 {
				total += r.Amount
			}
		}
		profile["lifetime_rewards"] = total
		profile["engagement_score"] = min(total/10.0, 1.0)
	}

	return profile, nil
}

// HandleBidRequest handles RTB bid request
func (s *adService) HandleBidRequest(ctx context.Context, req *types.BidRequest) (*types.BidResponse, error) {
	if len(req.Imp) == 0 {
		return &types.BidResponse{
			ID:  req.ID,
			Cur: "USD",
		}, nil
	}

	imp := req.Imp[0]

	// Fetch active ads to bid on
	ads, _, err := s.repo.ListAds(ctx, "active", 1, 50)
	if err != nil {
		return nil, fmt.Errorf("failed to list ads for bidding: %w", err)
	}

	if len(ads) == 0 {
		return &types.BidResponse{
			ID:  req.ID,
			Cur: "USD",
		}, nil
	}

	// Select the ad with the highest bid price that meets the floor price
	var selected *types.Ad
	for _, ad := range ads {
		if ad.BidPrice < imp.BidFloor {
			continue
		}
		if selected == nil || ad.BidPrice > selected.BidPrice {
			selected = ad
		}
	}

	if selected == nil {
		return &types.BidResponse{
			ID:  req.ID,
			Cur: "USD",
		}, nil
	}

	return &types.BidResponse{
		ID:    req.ID,
		BidID: uuid.New().String(),
		Cur:   "USD",
		SeatBid: []types.SeatBid{
			{
				Seat: "gaas",
				Bid: []types.Bid{
					{
						ID:       uuid.New().String(),
						ImpID:    imp.ID,
						Price:    selected.BidPrice,
						AdID:     selected.ID,
						NURL:     fmt.Sprintf("https://gaas.ai/win/%s", req.ID),
						AdMarkup: fmt.Sprintf(`<a href="%s" target="_blank"><img src="%s" alt="%s" width="%d" height="%d"/></a>`, selected.LandingURL, selected.ImageURL, selected.Title, 300, 250),
						Width:    300,
						Height:   250,
					},
				},
			},
		},
	}, nil
}

// HandleWinNotice handles auction win notice and triggers reward distribution.
func (s *adService) HandleWinNotice(ctx context.Context, auctionID string, price float64) error {
	s.logger.Info("auction won", "auction_id", auctionID, "price", price)
	// In a real system, this would look up the auction details and distribute rewards.
	// For now, we log the win notice; actual reward distribution happens on impression/click/conversion.
	return nil
}

// distributeReward calculates and records the 90/10 revenue split.
// Aligned with AdMatching.move: USER_REWARD_RATE=9000, PLATFORM_FEE_RATE=1000.
func (s *adService) distributeReward(ctx context.Context, adID, userID, eventType string, grossRevenue float64) (*RewardDistribution, error) {
	if grossRevenue <= 0 {
		return nil, errors.New("gross revenue must be positive")
	}

	userReward := grossRevenue * s.rewardConfig.UserShare   // 90%
	platformFee := grossRevenue * s.rewardConfig.PlatformShare // 10%

	distribution := &RewardDistribution{
		EventID:      uuid.New().String(),
		AdID:         adID,
		UserID:       userID,
		EventType:    eventType,
		GrossRevenue: grossRevenue,
		UserReward:   userReward,
		PlatformFee:  platformFee,
		CreatedAt:    time.Now(),
	}

	// Record user reward
	reward := &types.UserReward{
		ID:        distribution.EventID,
		UserID:    userID,
		EventID:   adID,
		EventType: eventType,
		Amount:    userReward,
		Status:    "confirmed",
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateReward(ctx, reward); err != nil {
		s.logger.Error("failed to create reward record", "error", err, "user_id", userID)
		return nil, fmt.Errorf("failed to record reward: %w", err)
	}

	s.logger.Info("reward distributed",
		"event_type", eventType,
		"ad_id", adID,
		"user_id", userID,
		"gross_revenue", grossRevenue,
		"user_reward", userReward,
		"platform_fee", platformFee,
		"split", "90/10",
	)

	return distribution, nil
}

// ProcessImpression handles ad impression and distributes 90% to user, 10% to platform.
func (s *adService) ProcessImpression(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error) {
	// CPM: cost per 1000 impressions, so single impression cost = bidPrice / 1000
	grossRevenue := bidPrice / 1000.0
	if grossRevenue <= 0 {
		return nil, errors.New("invalid bid price for impression")
	}

	dist, err := s.distributeReward(ctx, adID, userID, "impression", grossRevenue)
	if err != nil {
		return nil, err
	}

	// Update ad impression count (in production, would also update campaign spent)
	_ = s.updateAdMetrics(ctx, adID, "impression")

	return dist, nil
}

// ProcessClick handles ad click and distributes 90% to user, 10% to platform.
func (s *adService) ProcessClick(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error) {
	// CPC: cost per click
	grossRevenue := bidPrice
	if grossRevenue <= 0 {
		return nil, errors.New("invalid bid price for click")
	}

	dist, err := s.distributeReward(ctx, adID, userID, "click", grossRevenue)
	if err != nil {
		return nil, err
	}

	_ = s.updateAdMetrics(ctx, adID, "click")

	return dist, nil
}

// ProcessConversion handles ad conversion and distributes 90% to user, 10% to platform.
func (s *adService) ProcessConversion(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error) {
	// CPA: cost per conversion
	grossRevenue := bidPrice
	if grossRevenue <= 0 {
		return nil, errors.New("invalid bid price for conversion")
	}

	dist, err := s.distributeReward(ctx, adID, userID, "conversion", grossRevenue)
	if err != nil {
		return nil, err
	}

	_ = s.updateAdMetrics(ctx, adID, "conversion")

	return dist, nil
}

// updateAdMetrics updates ad metrics (impression/click/conversion count).
func (s *adService) updateAdMetrics(ctx context.Context, adID, metricType string) error {
	ad, err := s.repo.GetAdByID(ctx, adID)
	if err != nil || ad == nil {
		return err
	}

	switch metricType {
	case "impression":
		// In production, update impression count in database
	case "click":
		ad.Clicks++
	case "conversion":
		ad.Conversions++
	}

	return s.repo.UpdateAd(ctx, ad)
}

// GetRewardBalance gets user's reward balance
func (s *adService) GetRewardBalance(ctx context.Context, userID string) (float64, error) {
	return s.repo.GetUserRewardBalance(ctx, userID)
}

// ListRewards lists user rewards
func (s *adService) ListRewards(ctx context.Context, userID string, page, pageSize int) ([]*types.UserReward, int64, error) {
	return s.repo.ListRewards(ctx, userID, page, pageSize)
}

// WithdrawReward handles reward withdrawal
func (s *adService) WithdrawReward(ctx context.Context, userID string, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	balance, err := s.repo.GetUserRewardBalance(ctx, userID)
	if err != nil {
		return err
	}
	if balance < amount {
		return errors.New("insufficient balance")
	}

	// Create withdrawal record
	reward := &types.UserReward{
		ID:        uuid.New().String(),
		UserID:    userID,
		EventID:   "withdrawal",
		EventType: "withdrawal",
		Amount:    -amount,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	return s.repo.CreateReward(ctx, reward)
}

// CreateCampaign creates a new campaign
func (s *adService) CreateCampaign(ctx context.Context, advertiserID string, req *CreateCampaignRequest) (*types.Campaign, error) {
	campaign := &types.Campaign{
		ID:           uuid.New().String(),
		AdvertiserID: advertiserID,
		Name:         req.Name,
		TotalBudget:  req.TotalBudget,
		DailyBudget:  req.DailyBudget,
		StartTime:    req.StartTime,
		EndTime:      req.EndTime,
		Goal:         req.Goal,
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.CreateCampaign(ctx, campaign); err != nil {
		return nil, err
	}

	return campaign, nil
}

// ListCampaigns lists campaigns
func (s *adService) ListCampaigns(ctx context.Context, advertiserID string, page, pageSize int) ([]*types.Campaign, int64, error) {
	return s.repo.ListCampaigns(ctx, advertiserID, page, pageSize)
}

// CreateAd creates a new ad
func (s *adService) CreateAd(ctx context.Context, campaignID string, req *CreateAdRequest) (*types.Ad, error) {
	ad := &types.Ad{
		ID:          uuid.New().String(),
		CampaignID:  campaignID,
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		LandingURL:  req.LandingURL,
		BidType:     req.BidType,
		BidPrice:    req.BidPrice,
		Status:      "active",
		Targeting:   types.JSONB{},
		Embedding:   types.JSONB{},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateAd(ctx, ad); err != nil {
		return nil, err
	}

	return ad, nil
}

// ListAds lists ads
func (s *adService) ListAds(ctx context.Context, status string, page, pageSize int) ([]*types.Ad, int64, error) {
	return s.repo.ListAds(ctx, status, page, pageSize)
}
