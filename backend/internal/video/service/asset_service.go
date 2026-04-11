// Package service provides business logic for video module
package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/repository"

	"github.com/google/uuid"
)

// AssetService handles asset business logic
type AssetService struct {
	assetRepo *repository.AssetRepository
}

// NewAssetService creates a new asset service
func NewAssetService(assetRepo *repository.AssetRepository) *AssetService {
	return &AssetService{assetRepo: assetRepo}
}

// UploadAssetRequest represents a request to upload an asset
type UploadAssetRequest struct {
	Name     string                 `json:"name" binding:"required"`
	Type     domain.AssetType       `json:"type" binding:"required"`
	URL      string                 `json:"url" binding:"required"`
	Duration int                    `json:"duration"` // for video/audio
	Width    int                    `json:"width"`
	Height   int                    `json:"height"`
	FileSize int64                  `json:"file_size"`
	Tags     []string               `json:"tags"`
	Metadata map[string]interface{} `json:"metadata"`
}

// UploadAsset uploads a new asset
func (s *AssetService) UploadAsset(ctx context.Context, userID, projectID string, req *UploadAssetRequest) (*domain.Asset, error) {
	// Extract format from URL
	ext := strings.ToLower(filepath.Ext(req.URL))
	if ext != "" {
		ext = ext[1:] // remove the dot
	}

	asset := &domain.Asset{
		ID:        uuid.New().String(),
		UserID:    userID,
		ProjectID: projectID,
		Name:      req.Name,
		Type:      req.Type,
		URL:       req.URL,
		Duration:  req.Duration,
		Width:     req.Width,
		Height:    req.Height,
		FileSize:  req.FileSize,
		Format:    ext,
		Tags:      req.Tags,
		Metadata:  req.Metadata,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.assetRepo.Create(ctx, asset); err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	return asset, nil
}

// GetAsset gets an asset by ID
func (s *AssetService) GetAsset(ctx context.Context, userID, id string) (*domain.Asset, error) {
	asset, err := s.assetRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if asset.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to asset")
	}
	return asset, nil
}

// ListAssets lists assets for a user
func (s *AssetService) ListAssets(ctx context.Context, userID string, page, pageSize int) ([]domain.Asset, int64, error) {
	return s.assetRepo.ListByUserID(ctx, userID, page, pageSize)
}

// ListAssetsByType lists assets by type
func (s *AssetService) ListAssetsByType(ctx context.Context, userID string, assetType domain.AssetType, page, pageSize int) ([]domain.Asset, int64, error) {
	return s.assetRepo.ListByType(ctx, userID, assetType, page, pageSize)
}

// ListAssetsByProject lists assets by project
func (s *AssetService) ListAssetsByProject(ctx context.Context, userID, projectID string) ([]domain.Asset, error) {
	// Verify project ownership
	assets, err := s.assetRepo.ListByProjectID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Filter by user ownership
	var userAssets []domain.Asset
	for _, asset := range assets {
		if asset.UserID == userID {
			userAssets = append(userAssets, asset)
		}
	}

	return userAssets, nil
}

// UpdateAssetRequest represents a request to update an asset
type UpdateAssetRequest struct {
	Name     string   `json:"name"`
	Tags     []string `json:"tags"`
	Metadata map[string]interface{} `json:"metadata"`
}

// UpdateAsset updates an asset
func (s *AssetService) UpdateAsset(ctx context.Context, userID, id string, req *UpdateAssetRequest) (*domain.Asset, error) {
	asset, err := s.assetRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if asset.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to asset")
	}

	if req.Name != "" {
		asset.Name = req.Name
	}
	if req.Tags != nil {
		asset.Tags = req.Tags
	}
	if req.Metadata != nil {
		asset.Metadata = req.Metadata
	}

	if err := s.assetRepo.Update(ctx, asset); err != nil {
		return nil, err
	}

	return asset, nil
}

// DeleteAsset deletes an asset
func (s *AssetService) DeleteAsset(ctx context.Context, userID, id string) error {
	asset, err := s.assetRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if asset.UserID != userID {
		return fmt.Errorf("unauthorized access to asset")
	}

	return s.assetRepo.Delete(ctx, id)
}

// SearchAssetsByTags searches assets by tags
func (s *AssetService) SearchAssetsByTags(ctx context.Context, userID string, tags []string) ([]domain.Asset, error) {
	return s.assetRepo.SearchByTags(ctx, userID, tags)
}

// GenerateThumbnail generates a thumbnail for an asset
func (s *AssetService) GenerateThumbnail(ctx context.Context, userID, id string) (string, error) {
	asset, err := s.GetAsset(ctx, userID, id)
	if err != nil {
		return "", err
	}

	// For video assets, generate thumbnail at 1 second mark
	// For image assets, use the image itself as thumbnail
	// For audio assets, generate a waveform image

	thumbnailURL := ""
	switch asset.Type {
	case domain.AssetTypeVideo:
		// TODO: Integrate with video processing service to generate thumbnail
		thumbnailURL = asset.URL + "?thumbnail=1"
	case domain.AssetTypeImage:
		thumbnailURL = asset.URL + "?resize=300x200"
	case domain.AssetTypeAudio:
		// TODO: Generate waveform
		thumbnailURL = "/assets/audio-placeholder.png"
	}

	// Update asset with thumbnail URL
	asset.ThumbnailURL = thumbnailURL
	if err := s.assetRepo.Update(ctx, asset); err != nil {
		return "", err
	}

	return thumbnailURL, nil
}

// GetAssetStats gets asset statistics for a user
func (s *AssetService) GetAssetStats(ctx context.Context, userID string) (*AssetStats, error) {
	// Get all assets for user
	assets, total, err := s.assetRepo.ListByUserID(ctx, userID, 1, 10000)
	if err != nil {
		return nil, err
	}

	stats := &AssetStats{
		TotalCount: total,
	}

	var totalSize int64
	typeCount := make(map[domain.AssetType]int64)

	for _, asset := range assets {
		totalSize += asset.FileSize
		typeCount[asset.Type]++
	}

	stats.TotalSize = totalSize
	stats.TypeCount = typeCount

	return stats, nil
}

// AssetStats represents asset statistics
type AssetStats struct {
	TotalCount int64                       `json:"total_count"`
	TotalSize  int64                       `json:"total_size"`
	TypeCount  map[domain.AssetType]int64  `json:"type_count"`
}
