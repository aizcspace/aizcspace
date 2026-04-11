// Package service provides business logic for ad module
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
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

	// Reward operations
	GetRewardBalance(ctx context.Context, userID string) (float64, error)
	ListRewards(ctx context.Context, userID string, page, pageSize int) ([]*types.UserReward, int64, error)
	WithdrawReward(ctx context.Context, userID string, amount float64) error

	// Advertiser operations
	CreateCampaign(ctx context.Context, advertiserID string, req *CreateCampaignRequest) (*types.Campaign, error)
	ListCampaigns(ctx context.Context, advertiserID string, page, pageSize int) ([]*types.Campaign, int64, error)
	CreateAd(ctx context.Context, campaignID string, req *CreateAdRequest) (*types.Ad, error)
	ListAds(ctx context.Context, status string, page, pageSize int) ([]*types.Ad, int64, error)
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
	repo   repository.AdRepository
	logger *slog.Logger
}

// NewAdService creates a new ad service
func NewAdService(repo repository.AdRepository, logger *slog.Logger) AdService {
	if logger == nil {
		logger = slog.Default()
	}
	return &adService{
		repo:   repo,
		logger: logger,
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

	// Mock matching - return sample ads
	ads := []*types.MatchedAd{
		{
			AdID:           uuid.New().String(),
			CampaignID:     uuid.New().String(),
			Title:          "AI模型训练服务",
			Description:    "高效稳定的GPU算力租赁",
			ImageURL:       "https://example.com/ad1.jpg",
			LandingURL:     "https://gaas.ai/miner",
			Score:          0.95,
			CTRScore:       0.85,
			CVRScore:       0.75,
			RelevanceScore: 0.90,
			BidPrice:       0.5,
			Ranking:        1,
		},
		{
			AdID:           uuid.New().String(),
			CampaignID:     uuid.New().String(),
			Title:          "去中心化存储",
			Description:    "安全可靠的分布式存储方案",
			ImageURL:       "https://example.com/ad2.jpg",
			LandingURL:     "https://gaas.ai/storage",
			Score:          0.88,
			CTRScore:       0.80,
			CVRScore:       0.70,
			RelevanceScore: 0.85,
			BidPrice:       0.3,
			Ranking:        2,
		},
	}

	latency := time.Since(start).Milliseconds()

	return &types.MatchResult{
		RequestID: req.RequestID,
		Ads:       ads,
		Latency:   latency,
	}, nil
}

// GetUserProfile gets user profile for ad matching
func (s *adService) GetUserProfile(ctx context.Context, userID string) (types.JSONB, error) {
	// Mock user profile
	return types.JSONB{
		"user_id":   userID,
		"interests": []string{"ai", "blockchain", "cloud"},
		"demographics": map[string]interface{}{
			"age":    "25-34",
			"gender": "male",
		},
		"engagement_score": 0.8,
	}, nil
}

// HandleBidRequest handles RTB bid request
func (s *adService) HandleBidRequest(ctx context.Context, req *types.BidRequest) (*types.BidResponse, error) {
	// Mock bid response
	if len(req.Imp) == 0 {
		return &types.BidResponse{
			ID:  req.ID,
			Cur: "USD",
		}, nil
	}

	imp := req.Imp[0]
	bidPrice := 0.5 + rand.Float64()*2.0 // Random bid between 0.5-2.5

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
						Price:    bidPrice,
						AdID:     uuid.New().String(),
						NURL:     fmt.Sprintf("https://gaas.ai/win/%s", req.ID),
						AdMarkup: "<script>alert('GAAS Ad')</script>",
						Width:    300,
						Height:   250,
					},
				},
			},
		},
	}, nil
}

// HandleWinNotice handles auction win notice
func (s *adService) HandleWinNotice(ctx context.Context, auctionID string, price float64) error {
	s.logger.Info("auction won", "auction_id", auctionID, "price", price)
	return nil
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
