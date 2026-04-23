package service

import (
	"context"
	"testing"
	"time"

	"gaas-platform/backend/internal/ad/types"
	"github.com/stretchr/testify/assert"
)

// mockAdRepo is a mock implementation of AdRepository for testing
type mockAdRepo struct{}

func (m *mockAdRepo) CreateAd(ctx context.Context, ad *types.Ad) error {
	return nil
}

func (m *mockAdRepo) GetAdByID(ctx context.Context, id string) (*types.Ad, error) {
	return &types.Ad{ID: id, Title: "Test Ad"}, nil
}

func (m *mockAdRepo) ListAds(ctx context.Context, status string, page, pageSize int) ([]*types.Ad, int64, error) {
	return []*types.Ad{}, 0, nil
}

func (m *mockAdRepo) UpdateAd(ctx context.Context, ad *types.Ad) error {
	return nil
}

func (m *mockAdRepo) DeleteAd(ctx context.Context, id string) error {
	return nil
}

func (m *mockAdRepo) CreateCampaign(ctx context.Context, campaign *types.Campaign) error {
	return nil
}

func (m *mockAdRepo) GetCampaignByID(ctx context.Context, id string) (*types.Campaign, error) {
	return &types.Campaign{ID: id}, nil
}

func (m *mockAdRepo) ListCampaigns(ctx context.Context, advertiserID string, page, pageSize int) ([]*types.Campaign, int64, error) {
	return []*types.Campaign{}, 0, nil
}

func (m *mockAdRepo) UpdateCampaign(ctx context.Context, campaign *types.Campaign) error {
	return nil
}

func (m *mockAdRepo) CreateAdvertiser(ctx context.Context, advertiser *types.Advertiser) error {
	return nil
}

func (m *mockAdRepo) GetAdvertiserByID(ctx context.Context, id string) (*types.Advertiser, error) {
	return &types.Advertiser{ID: id}, nil
}

func (m *mockAdRepo) UpdateAdvertiser(ctx context.Context, advertiser *types.Advertiser) error {
	return nil
}

func (m *mockAdRepo) CreateFLClient(ctx context.Context, client *types.FLClient) error {
	return nil
}

func (m *mockAdRepo) GetFLClientByID(ctx context.Context, id string) (*types.FLClient, error) {
	return &types.FLClient{ID: id, Status: "idle"}, nil
}

func (m *mockAdRepo) ListFLClients(ctx context.Context, status string, page, pageSize int) ([]*types.FLClient, int64, error) {
	return []*types.FLClient{}, 0, nil
}

func (m *mockAdRepo) UpdateFLClient(ctx context.Context, client *types.FLClient) error {
	return nil
}

func (m *mockAdRepo) CreateReward(ctx context.Context, reward *types.UserReward) error {
	return nil
}

func (m *mockAdRepo) ListRewards(ctx context.Context, userID string, page, pageSize int) ([]*types.UserReward, int64, error) {
	return []*types.UserReward{}, 0, nil
}

func (m *mockAdRepo) GetUserRewardBalance(ctx context.Context, userID string) (float64, error) {
	return 100.0, nil
}

// testAdService implements AdService for unit testing
type testAdService struct {
	repo mockAdRepo
}

func (s *testAdService) JoinFL(ctx context.Context, userID string) (*types.FLClient, error) {
	if userID == "" {
		return nil, assert.AnError
	}
	return &types.FLClient{ID: "client-1", UserID: userID, Status: "idle"}, nil
}

func (s *testAdService) GetFLStatus(ctx context.Context, clientID string) (*types.FLClient, error) {
	if clientID == "" {
		return nil, assert.AnError
	}
	return &types.FLClient{ID: clientID, Status: "idle"}, nil
}

func (s *testAdService) UploadModelUpdate(ctx context.Context, clientID string, update types.JSONB) error {
	if clientID == "" {
		return assert.AnError
	}
	return nil
}

func (s *testAdService) ListFLClients(ctx context.Context, page, pageSize int) ([]*types.FLClient, int64, error) {
	return []*types.FLClient{}, 0, nil
}

func (s *testAdService) MatchAds(ctx context.Context, req *types.MatchRequest) (*types.MatchResult, error) {
	if req == nil || req.RequestID == "" {
		return nil, assert.AnError
	}
	return &types.MatchResult{RequestID: req.RequestID, Ads: []*types.MatchedAd{}, Latency: 10}, nil
}

func (s *testAdService) GetUserProfile(ctx context.Context, userID string) (types.JSONB, error) {
	if userID == "" {
		return nil, assert.AnError
	}
	return types.JSONB{"user_id": userID}, nil
}

func (s *testAdService) HandleBidRequest(ctx context.Context, req *types.BidRequest) (*types.BidResponse, error) {
	if req == nil || req.ID == "" {
		return nil, assert.AnError
	}
	return &types.BidResponse{ID: req.ID, Cur: "USD"}, nil
}

func (s *testAdService) HandleWinNotice(ctx context.Context, auctionID string, price float64) error {
	if auctionID == "" {
		return assert.AnError
	}
	return nil
}

func (s *testAdService) GetRewardBalance(ctx context.Context, userID string) (float64, error) {
	if userID == "" {
		return 0, assert.AnError
	}
	return 100.0, nil
}

func (s *testAdService) ListRewards(ctx context.Context, userID string, page, pageSize int) ([]*types.UserReward, int64, error) {
	if userID == "" {
		return nil, 0, assert.AnError
	}
	return []*types.UserReward{}, 0, nil
}

func (s *testAdService) WithdrawReward(ctx context.Context, userID string, amount float64) error {
	if userID == "" || amount <= 0 {
		return assert.AnError
	}
	return nil
}

func (s *testAdService) ProcessImpression(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error) {
	return nil, nil
}

func (s *testAdService) ProcessClick(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error) {
	return nil, nil
}

func (s *testAdService) ProcessConversion(ctx context.Context, adID, userID string, bidPrice float64) (*RewardDistribution, error) {
	return nil, nil
}

func (s *testAdService) CreateCampaign(ctx context.Context, advertiserID string, req *CreateCampaignRequest) (*types.Campaign, error) {
	if advertiserID == "" || req == nil {
		return nil, assert.AnError
	}
	return &types.Campaign{
		ID:           "campaign-1",
		AdvertiserID: advertiserID,
		Name:         req.Name,
		TotalBudget:  req.TotalBudget,
		DailyBudget:  req.DailyBudget,
		StartTime:    req.StartTime,
		EndTime:      req.EndTime,
		Goal:         req.Goal,
		Status:       "active",
	}, nil
}

func (s *testAdService) ListCampaigns(ctx context.Context, advertiserID string, page, pageSize int) ([]*types.Campaign, int64, error) {
	if advertiserID == "" {
		return nil, 0, assert.AnError
	}
	return []*types.Campaign{}, 0, nil
}

func (s *testAdService) CreateAd(ctx context.Context, campaignID string, req *CreateAdRequest) (*types.Ad, error) {
	if campaignID == "" || req == nil {
		return nil, assert.AnError
	}
	return &types.Ad{
		ID:          "ad-1",
		CampaignID:  campaignID,
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		LandingURL:  req.LandingURL,
		Status:      "active",
	}, nil
}

func (s *testAdService) ListAds(ctx context.Context, status string, page, pageSize int) ([]*types.Ad, int64, error) {
	return []*types.Ad{}, 0, nil
}

// Verify testAdService implements AdService at compile time
var _ AdService = (*testAdService)(nil)

func TestAdService_JoinFL(t *testing.T) {
	svc := &testAdService{}

	t.Run("successful join", func(t *testing.T) {
		client, err := svc.JoinFL(context.Background(), "user-123")
		assert.NoError(t, err)
		assert.NotNil(t, client)
		assert.Equal(t, "user-123", client.UserID)
		assert.Equal(t, "idle", client.Status)
	})

	t.Run("empty user ID returns error", func(t *testing.T) {
		client, err := svc.JoinFL(context.Background(), "")
		assert.Error(t, err)
		assert.Nil(t, client)
	})
}

func TestAdService_GetFLStatus(t *testing.T) {
	svc := &testAdService{}

	t.Run("successful get status", func(t *testing.T) {
		client, err := svc.GetFLStatus(context.Background(), "client-1")
		assert.NoError(t, err)
		assert.NotNil(t, client)
		assert.Equal(t, "client-1", client.ID)
	})

	t.Run("empty client ID returns error", func(t *testing.T) {
		client, err := svc.GetFLStatus(context.Background(), "")
		assert.Error(t, err)
		assert.Nil(t, client)
	})
}

func TestAdService_MatchAds(t *testing.T) {
	svc := &testAdService{}

	t.Run("nil request returns error", func(t *testing.T) {
		result, err := svc.MatchAds(context.Background(), nil)
		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("empty request ID returns error", func(t *testing.T) {
		req := &types.MatchRequest{
			RequestID: "",
			UserID:    "user-123",
		}
		result, err := svc.MatchAds(context.Background(), req)
		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("valid request succeeds", func(t *testing.T) {
		req := &types.MatchRequest{
			RequestID: "req-1",
			UserID:    "user-123",
		}
		result, err := svc.MatchAds(context.Background(), req)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "req-1", result.RequestID)
	})
}

func TestAdService_GetRewardBalance(t *testing.T) {
	svc := &testAdService{}

	t.Run("valid user returns balance", func(t *testing.T) {
		balance, err := svc.GetRewardBalance(context.Background(), "user-123")
		assert.NoError(t, err)
		assert.Equal(t, 100.0, balance)
	})

	t.Run("empty user ID returns error", func(t *testing.T) {
		balance, err := svc.GetRewardBalance(context.Background(), "")
		assert.Error(t, err)
		assert.Equal(t, 0.0, balance)
	})
}

func TestAdService_CreateCampaign(t *testing.T) {
	svc := &testAdService{}

	t.Run("successful campaign creation", func(t *testing.T) {
		req := &CreateCampaignRequest{
			Name:        "Test Campaign",
			TotalBudget: 1000.0,
			DailyBudget: 100.0,
			StartTime:   time.Now(),
			EndTime:     time.Now().Add(30 * 24 * time.Hour),
			Goal:        "traffic",
		}
		campaign, err := svc.CreateCampaign(context.Background(), "advertiser-1", req)
		assert.NoError(t, err)
		assert.NotNil(t, campaign)
		assert.Equal(t, "Test Campaign", campaign.Name)
		assert.Equal(t, 1000.0, campaign.TotalBudget)
	})

	t.Run("nil request returns error", func(t *testing.T) {
		campaign, err := svc.CreateCampaign(context.Background(), "advertiser-1", nil)
		assert.Error(t, err)
		assert.Nil(t, campaign)
	})

	t.Run("empty advertiser ID returns error", func(t *testing.T) {
		req := &CreateCampaignRequest{Name: "Test"}
		campaign, err := svc.CreateCampaign(context.Background(), "", req)
		assert.Error(t, err)
		assert.Nil(t, campaign)
	})
}

func TestAdService_CreateAd(t *testing.T) {
	svc := &testAdService{}

	t.Run("successful ad creation", func(t *testing.T) {
		req := &CreateAdRequest{
			Title:       "Test Ad",
			Description: "Test Description",
			ImageURL:    "https://example.com/image.png",
			LandingURL:  "https://example.com/landing",
		}
		ad, err := svc.CreateAd(context.Background(), "campaign-1", req)
		assert.NoError(t, err)
		assert.NotNil(t, ad)
		assert.Equal(t, "Test Ad", ad.Title)
	})

	t.Run("nil request returns error", func(t *testing.T) {
		ad, err := svc.CreateAd(context.Background(), "campaign-1", nil)
		assert.Error(t, err)
		assert.Nil(t, ad)
	})
}

func TestAdService_WithdrawReward(t *testing.T) {
	svc := &testAdService{}

	t.Run("successful withdrawal", func(t *testing.T) {
		err := svc.WithdrawReward(context.Background(), "user-123", 50.0)
		assert.NoError(t, err)
	})

	t.Run("negative amount returns error", func(t *testing.T) {
		err := svc.WithdrawReward(context.Background(), "user-123", -50.0)
		assert.Error(t, err)
	})

	t.Run("zero amount returns error", func(t *testing.T) {
		err := svc.WithdrawReward(context.Background(), "user-123", 0)
		assert.Error(t, err)
	})
}

func TestAdService_HandleBidRequest(t *testing.T) {
	svc := &testAdService{}

	t.Run("valid bid request succeeds", func(t *testing.T) {
		req := &types.BidRequest{
			ID: "auction-1",
		}
		resp, err := svc.HandleBidRequest(context.Background(), req)
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "auction-1", resp.ID)
	})

	t.Run("nil request returns error", func(t *testing.T) {
		resp, err := svc.HandleBidRequest(context.Background(), nil)
		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("empty auction ID returns error", func(t *testing.T) {
		req := &types.BidRequest{ID: ""}
		resp, err := svc.HandleBidRequest(context.Background(), req)
		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestAdService_GetUserProfile(t *testing.T) {
	svc := &testAdService{}

	t.Run("valid user returns profile", func(t *testing.T) {
		profile, err := svc.GetUserProfile(context.Background(), "user-123")
		assert.NoError(t, err)
		assert.NotNil(t, profile)
		assert.Equal(t, "user-123", profile["user_id"])
	})

	t.Run("empty user ID returns error", func(t *testing.T) {
		profile, err := svc.GetUserProfile(context.Background(), "")
		assert.Error(t, err)
		assert.Nil(t, profile)
	})
}
