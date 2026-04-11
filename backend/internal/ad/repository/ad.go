// Package repository provides data access for ad module
package repository

import (
	"context"
	"errors"

	"gaas-platform/backend/internal/ad/types"
	"gorm.io/gorm"
)

// AdRepository defines ad data access interface
type AdRepository interface {
	// Ad operations
	CreateAd(ctx context.Context, ad *types.Ad) error
	GetAdByID(ctx context.Context, id string) (*types.Ad, error)
	ListAds(ctx context.Context, status string, page, pageSize int) ([]*types.Ad, int64, error)
	UpdateAd(ctx context.Context, ad *types.Ad) error
	DeleteAd(ctx context.Context, id string) error

	// Campaign operations
	CreateCampaign(ctx context.Context, campaign *types.Campaign) error
	GetCampaignByID(ctx context.Context, id string) (*types.Campaign, error)
	ListCampaigns(ctx context.Context, advertiserID string, page, pageSize int) ([]*types.Campaign, int64, error)
	UpdateCampaign(ctx context.Context, campaign *types.Campaign) error

	// Advertiser operations
	CreateAdvertiser(ctx context.Context, advertiser *types.Advertiser) error
	GetAdvertiserByID(ctx context.Context, id string) (*types.Advertiser, error)
	UpdateAdvertiser(ctx context.Context, advertiser *types.Advertiser) error

	// FL operations
	CreateFLClient(ctx context.Context, client *types.FLClient) error
	GetFLClientByID(ctx context.Context, id string) (*types.FLClient, error)
	ListFLClients(ctx context.Context, status string, page, pageSize int) ([]*types.FLClient, int64, error)
	UpdateFLClient(ctx context.Context, client *types.FLClient) error

	// Reward operations
	CreateReward(ctx context.Context, reward *types.UserReward) error
	ListRewards(ctx context.Context, userID string, page, pageSize int) ([]*types.UserReward, int64, error)
	GetUserRewardBalance(ctx context.Context, userID string) (float64, error)
}

// GormAdRepository implements AdRepository with GORM
type GormAdRepository struct {
	db *gorm.DB
}

// NewGormAdRepository creates a new ad repository
func NewGormAdRepository(db *gorm.DB) *GormAdRepository {
	return &GormAdRepository{db: db}
}

// CreateAd creates a new ad
func (r *GormAdRepository) CreateAd(ctx context.Context, ad *types.Ad) error {
	return r.db.WithContext(ctx).Create(ad).Error
}

// GetAdByID gets ad by ID
func (r *GormAdRepository) GetAdByID(ctx context.Context, id string) (*types.Ad, error) {
	var ad types.Ad
	if err := r.db.WithContext(ctx).First(&ad, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &ad, nil
}

// ListAds lists ads with pagination
func (r *GormAdRepository) ListAds(ctx context.Context, status string, page, pageSize int) ([]*types.Ad, int64, error) {
	var ads []*types.Ad
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Ad{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&ads).Error; err != nil {
		return nil, 0, err
	}

	return ads, total, nil
}

// UpdateAd updates an ad
func (r *GormAdRepository) UpdateAd(ctx context.Context, ad *types.Ad) error {
	return r.db.WithContext(ctx).Save(ad).Error
}

// DeleteAd deletes an ad
func (r *GormAdRepository) DeleteAd(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Ad{}, "id = ?", id).Error
}

// CreateCampaign creates a new campaign
func (r *GormAdRepository) CreateCampaign(ctx context.Context, campaign *types.Campaign) error {
	return r.db.WithContext(ctx).Create(campaign).Error
}

// GetCampaignByID gets campaign by ID
func (r *GormAdRepository) GetCampaignByID(ctx context.Context, id string) (*types.Campaign, error) {
	var campaign types.Campaign
	if err := r.db.WithContext(ctx).First(&campaign, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &campaign, nil
}

// ListCampaigns lists campaigns by advertiser ID
func (r *GormAdRepository) ListCampaigns(ctx context.Context, advertiserID string, page, pageSize int) ([]*types.Campaign, int64, error) {
	var campaigns []*types.Campaign
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Campaign{})
	if advertiserID != "" {
		query = query.Where("advertiser_id = ?", advertiserID)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

// UpdateCampaign updates a campaign
func (r *GormAdRepository) UpdateCampaign(ctx context.Context, campaign *types.Campaign) error {
	return r.db.WithContext(ctx).Save(campaign).Error
}

// CreateAdvertiser creates a new advertiser
func (r *GormAdRepository) CreateAdvertiser(ctx context.Context, advertiser *types.Advertiser) error {
	return r.db.WithContext(ctx).Create(advertiser).Error
}

// GetAdvertiserByID gets advertiser by ID
func (r *GormAdRepository) GetAdvertiserByID(ctx context.Context, id string) (*types.Advertiser, error) {
	var advertiser types.Advertiser
	if err := r.db.WithContext(ctx).First(&advertiser, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &advertiser, nil
}

// UpdateAdvertiser updates an advertiser
func (r *GormAdRepository) UpdateAdvertiser(ctx context.Context, advertiser *types.Advertiser) error {
	return r.db.WithContext(ctx).Save(advertiser).Error
}

// CreateFLClient creates a new FL client
func (r *GormAdRepository) CreateFLClient(ctx context.Context, client *types.FLClient) error {
	return r.db.WithContext(ctx).Create(client).Error
}

// GetFLClientByID gets FL client by ID
func (r *GormAdRepository) GetFLClientByID(ctx context.Context, id string) (*types.FLClient, error) {
	var client types.FLClient
	if err := r.db.WithContext(ctx).First(&client, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &client, nil
}

// ListFLClients lists FL clients
func (r *GormAdRepository) ListFLClients(ctx context.Context, status string, page, pageSize int) ([]*types.FLClient, int64, error) {
	var clients []*types.FLClient
	var total int64

	query := r.db.WithContext(ctx).Model(&types.FLClient{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&clients).Error; err != nil {
		return nil, 0, err
	}

	return clients, total, nil
}

// UpdateFLClient updates an FL client
func (r *GormAdRepository) UpdateFLClient(ctx context.Context, client *types.FLClient) error {
	return r.db.WithContext(ctx).Save(client).Error
}

// CreateReward creates a new reward record
func (r *GormAdRepository) CreateReward(ctx context.Context, reward *types.UserReward) error {
	return r.db.WithContext(ctx).Create(reward).Error
}

// ListRewards lists rewards by user ID
func (r *GormAdRepository) ListRewards(ctx context.Context, userID string, page, pageSize int) ([]*types.UserReward, int64, error) {
	var rewards []*types.UserReward
	var total int64

	query := r.db.WithContext(ctx).Model(&types.UserReward{}).Where("user_id = ?", userID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&rewards).Error; err != nil {
		return nil, 0, err
	}

	return rewards, total, nil
}

// GetUserRewardBalance gets user's total reward balance
func (r *GormAdRepository) GetUserRewardBalance(ctx context.Context, userID string) (float64, error) {
	var total float64
	err := r.db.WithContext(ctx).Model(&types.UserReward{}).
		Where("user_id = ? AND status = ?", userID, "confirmed").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&total).Error
	return total, err
}
