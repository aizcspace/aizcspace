// Package service provides business logic for video module
package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/repository"

	"github.com/google/uuid"
)

// SceneService handles video scene business logic
type SceneService struct {
	sceneRepo   *repository.VideoSceneRepository
	projectRepo *repository.VideoProjectRepository
	assetRepo   *repository.AssetRepository
}

// NewSceneService creates a new scene service
func NewSceneService(
	sceneRepo *repository.VideoSceneRepository,
	projectRepo *repository.VideoProjectRepository,
	assetRepo *repository.AssetRepository,
) *SceneService {
	return &SceneService{
		sceneRepo:   sceneRepo,
		projectRepo: projectRepo,
		assetRepo:   assetRepo,
	}
}

// CreateSceneRequest represents a request to create a scene
type CreateSceneRequest struct {
	Name     string                 `json:"name" binding:"required"`
	Order    int                    `json:"order"`
	Duration int                    `json:"duration"` // seconds
	Config   map[string]interface{} `json:"config"`
	Assets   []string               `json:"assets"` // Asset IDs
}

// CreateScene creates a new scene in a project
func (s *SceneService) CreateScene(ctx context.Context, userID, projectID string, req *CreateSceneRequest) (*domain.VideoScene, error) {
	// Verify project ownership
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to project")
	}

	// Get current scenes to determine order if not specified
	if req.Order <= 0 {
		scenes, err := s.sceneRepo.ListByProjectID(ctx, projectID)
		if err != nil {
			return nil, err
		}
		maxOrder := 0
		for _, scene := range scenes {
			if scene.Order > maxOrder {
				maxOrder = scene.Order
			}
		}
		req.Order = maxOrder + 1
	}

	scene := &domain.VideoScene{
		ID:        uuid.New().String(),
		ProjectID: projectID,
		Name:      req.Name,
		Order:     req.Order,
		Duration:  req.Duration,
		Config:    req.Config,
		Assets:    req.Assets,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.sceneRepo.Create(ctx, scene); err != nil {
		return nil, fmt.Errorf("failed to create scene: %w", err)
	}

	return scene, nil
}

// GetScene gets a scene by ID
func (s *SceneService) GetScene(ctx context.Context, userID, id string) (*domain.VideoScene, error) {
	scene, err := s.sceneRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Verify project ownership
	project, err := s.projectRepo.GetByID(ctx, scene.ProjectID)
	if err != nil {
		return nil, err
	}
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to scene")
	}

	return scene, nil
}

// ListScenes lists all scenes in a project
func (s *SceneService) ListScenes(ctx context.Context, userID, projectID string) ([]domain.VideoScene, error) {
	// Verify project ownership
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to project")
	}

	scenes, err := s.sceneRepo.ListByProjectID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Sort by order
	sort.Slice(scenes, func(i, j int) bool {
		return scenes[i].Order < scenes[j].Order
	})

	return scenes, nil
}

// UpdateSceneRequest represents a request to update a scene
type UpdateSceneRequest struct {
	Name     string                 `json:"name"`
	Order    int                    `json:"order"`
	Duration int                    `json:"duration"`
	Config   map[string]interface{} `json:"config"`
	Assets   []string               `json:"assets"`
}

// UpdateScene updates a scene
func (s *SceneService) UpdateScene(ctx context.Context, userID, id string, req *UpdateSceneRequest) (*domain.VideoScene, error) {
	scene, err := s.GetScene(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		scene.Name = req.Name
	}
	if req.Order > 0 {
		scene.Order = req.Order
	}
	if req.Duration > 0 {
		scene.Duration = req.Duration
	}
	if req.Config != nil {
		scene.Config = req.Config
	}
	if req.Assets != nil {
		scene.Assets = req.Assets
	}

	if err := s.sceneRepo.Update(ctx, scene); err != nil {
		return nil, err
	}

	return scene, nil
}

// DeleteScene deletes a scene
func (s *SceneService) DeleteScene(ctx context.Context, userID, id string) error {
	scene, err := s.GetScene(ctx, userID, id)
	if err != nil {
		return err
	}

	projectID := scene.ProjectID

	if err := s.sceneRepo.Delete(ctx, id); err != nil {
		return err
	}

	// Reorder remaining scenes
	scenes, err := s.sceneRepo.ListByProjectID(ctx, projectID)
	if err != nil {
		return err
	}

	sort.Slice(scenes, func(i, j int) bool {
		return scenes[i].Order < scenes[j].Order
	})

	for i, scene := range scenes {
		if scene.Order != i+1 {
			scene.Order = i + 1
			if err := s.sceneRepo.Update(ctx, &scene); err != nil {
				return err
			}
		}
	}

	return nil
}

// ReorderScenes reorders scenes in a project
func (s *SceneService) ReorderScenes(ctx context.Context, userID, projectID string, sceneIDs []string) error {
	// Verify project ownership
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.UserID != userID {
		return fmt.Errorf("unauthorized access to project")
	}

	for i, sceneID := range sceneIDs {
		scene, err := s.sceneRepo.GetByID(ctx, sceneID)
		if err != nil {
			return err
		}
		if scene.ProjectID != projectID {
			return fmt.Errorf("scene %s does not belong to project %s", sceneID, projectID)
		}

		scene.Order = i + 1
		if err := s.sceneRepo.Update(ctx, scene); err != nil {
			return err
		}
	}

	return nil
}

// AddAssetToScene adds an asset to a scene
func (s *SceneService) AddAssetToScene(ctx context.Context, userID, sceneID, assetID string) error {
	scene, err := s.GetScene(ctx, userID, sceneID)
	if err != nil {
		return err
	}

	// Verify asset ownership
	asset, err := s.assetRepo.GetByID(ctx, assetID)
	if err != nil {
		return err
	}
	if asset.UserID != userID {
		return fmt.Errorf("unauthorized access to asset")
	}

	// Check if asset is already in scene
	for _, id := range scene.Assets {
		if id == assetID {
			return nil // Already added
		}
	}

	scene.Assets = append(scene.Assets, assetID)
	return s.sceneRepo.Update(ctx, scene)
}

// RemoveAssetFromScene removes an asset from a scene
func (s *SceneService) RemoveAssetFromScene(ctx context.Context, userID, sceneID, assetID string) error {
	scene, err := s.GetScene(ctx, userID, sceneID)
	if err != nil {
		return err
	}

	// Find and remove asset
	for i, id := range scene.Assets {
		if id == assetID {
			scene.Assets = append(scene.Assets[:i], scene.Assets[i+1:]...)
			return s.sceneRepo.Update(ctx, scene)
		}
	}

	return nil // Asset not found, nothing to remove
}

// GetSceneWithAssets gets a scene with its full asset details
func (s *SceneService) GetSceneWithAssets(ctx context.Context, userID, id string) (*SceneWithAssets, error) {
	scene, err := s.GetScene(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	var assets []domain.Asset
	for _, assetID := range scene.Assets {
		asset, err := s.assetRepo.GetByID(ctx, assetID)
		if err != nil {
			continue // Skip missing assets
		}
		if asset.UserID == userID {
			assets = append(assets, *asset)
		}
	}

	return &SceneWithAssets{
		Scene:  scene,
		Assets: assets,
	}, nil
}

// SceneWithAssets represents a scene with its assets
type SceneWithAssets struct {
	Scene  *domain.VideoScene `json:"scene"`
	Assets []domain.Asset     `json:"assets"`
}

// CalculateTotalDuration calculates the total duration of all scenes in a project
func (s *SceneService) CalculateTotalDuration(ctx context.Context, userID, projectID string) (int, error) {
	scenes, err := s.ListScenes(ctx, userID, projectID)
	if err != nil {
		return 0, err
	}

	totalDuration := 0
	for _, scene := range scenes {
		totalDuration += scene.Duration
	}

	return totalDuration, nil
}

// DuplicateScene duplicates a scene
func (s *SceneService) DuplicateScene(ctx context.Context, userID, id string, newName string) (*domain.VideoScene, error) {
	scene, err := s.GetScene(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	// Get current max order
	scenes, err := s.sceneRepo.ListByProjectID(ctx, scene.ProjectID)
	if err != nil {
		return nil, err
	}
	maxOrder := 0
	for _, s := range scenes {
		if s.Order > maxOrder {
			maxOrder = s.Order
		}
	}

	newScene := &domain.VideoScene{
		ID:        uuid.New().String(),
		ProjectID: scene.ProjectID,
		Name:      newName,
		Order:     maxOrder + 1,
		Duration:  scene.Duration,
		Config:    scene.Config,
		Assets:    scene.Assets,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.sceneRepo.Create(ctx, newScene); err != nil {
		return nil, err
	}

	return newScene, nil
}
