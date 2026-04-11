// Package repository provides data access layer for video module
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/video/domain"

	"gorm.io/gorm"
)

// VideoProjectRepository handles video project data access
type VideoProjectRepository struct {
	db *gorm.DB
}

// NewVideoProjectRepository creates a new video project repository
func NewVideoProjectRepository(db *gorm.DB) *VideoProjectRepository {
	return &VideoProjectRepository{db: db}
}

// Create creates a new video project
func (r *VideoProjectRepository) Create(ctx context.Context, project *domain.VideoProject) error {
	return r.db.WithContext(ctx).Create(project).Error
}

// GetByID gets a video project by ID
func (r *VideoProjectRepository) GetByID(ctx context.Context, id string) (*domain.VideoProject, error) {
	var project domain.VideoProject
	err := r.db.WithContext(ctx).First(&project, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// ListByUserID lists video projects by user ID
func (r *VideoProjectRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]domain.VideoProject, int64, error) {
	var projects []domain.VideoProject
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.VideoProject{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&projects).Error

	return projects, total, err
}

// Update updates a video project
func (r *VideoProjectRepository) Update(ctx context.Context, project *domain.VideoProject) error {
	project.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(project).Error
}

// UpdateStatus updates project status
func (r *VideoProjectRepository) UpdateStatus(ctx context.Context, id string, status domain.ProjectStatus, outputURL string) error {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}
	if outputURL != "" {
		updates["output_url"] = outputURL
	}
	if status == domain.ProjectStatusCompleted || status == domain.ProjectStatusFailed {
		now := time.Now()
		updates["completed_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&domain.VideoProject{}).Where("id = ?", id).Updates(updates).Error
}

// Delete deletes a video project
func (r *VideoProjectRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.VideoProject{}, "id = ?", id).Error
}

// ListByStatus lists projects by status
func (r *VideoProjectRepository) ListByStatus(ctx context.Context, status domain.ProjectStatus, limit int) ([]domain.VideoProject, error) {
	var projects []domain.VideoProject
	err := r.db.WithContext(ctx).Where("status = ?", status).
		Order("created_at ASC").
		Limit(limit).
		Find(&projects).Error
	return projects, err
}

// RenderTaskRepository handles render task data access
type RenderTaskRepository struct {
	db *gorm.DB
}

// NewRenderTaskRepository creates a new render task repository
func NewRenderTaskRepository(db *gorm.DB) *RenderTaskRepository {
	return &RenderTaskRepository{db: db}
}

// Create creates a new render task
func (r *RenderTaskRepository) Create(ctx context.Context, task *domain.RenderTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByID gets a render task by ID
func (r *RenderTaskRepository) GetByID(ctx context.Context, id string) (*domain.RenderTask, error) {
	var task domain.RenderTask
	err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// GetByProjectID gets a render task by project ID
func (r *RenderTaskRepository) GetByProjectID(ctx context.Context, projectID string) (*domain.RenderTask, error) {
	var task domain.RenderTask
	err := r.db.WithContext(ctx).Where("project_id = ?", projectID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// ListPendingTasks lists pending tasks ordered by priority
func (r *RenderTaskRepository) ListPendingTasks(ctx context.Context, limit int) ([]domain.RenderTask, error) {
	var tasks []domain.RenderTask
	err := r.db.WithContext(ctx).Where("status = ?", domain.TaskStatusPending).
		Order("priority DESC, created_at ASC").
		Limit(limit).
		Find(&tasks).Error
	return tasks, err
}

// ListRunningTasks lists running tasks
func (r *RenderTaskRepository) ListRunningTasks(ctx context.Context) ([]domain.RenderTask, error) {
	var tasks []domain.RenderTask
	err := r.db.WithContext(ctx).Where("status = ?", domain.TaskStatusRunning).Find(&tasks).Error
	return tasks, err
}

// ListByUserID lists render tasks by user ID
func (r *RenderTaskRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]domain.RenderTask, int64, error) {
	var tasks []domain.RenderTask
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.RenderTask{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&tasks).Error

	return tasks, total, err
}

// Update updates a render task
func (r *RenderTaskRepository) Update(ctx context.Context, task *domain.RenderTask) error {
	task.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(task).Error
}

// UpdateStatus updates task status
func (r *RenderTaskRepository) UpdateStatus(ctx context.Context, id string, status domain.TaskStatus, progress int, errorMsg string) error {
	updates := map[string]interface{}{
		"status":     status,
		"progress":   progress,
		"updated_at": time.Now(),
	}
	if errorMsg != "" {
		updates["error_message"] = errorMsg
	}
	if status == domain.TaskStatusRunning {
		now := time.Now()
		updates["started_at"] = &now
	}
	if status.IsTerminal() {
		now := time.Now()
		updates["completed_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&domain.RenderTask{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateVMInfo updates VM information for a task
func (r *RenderTaskRepository) UpdateVMInfo(ctx context.Context, id string, vmID, nodeName string) error {
	return r.db.WithContext(ctx).Model(&domain.RenderTask{}).Where("id = ?", id).Updates(map[string]interface{}{
		"vm_id":       vmID,
		"node_name":   nodeName,
		"updated_at":  time.Now(),
	}).Error
}

// Delete deletes a render task
func (r *RenderTaskRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.RenderTask{}, "id = ?", id).Error
}

// GetQueueStats gets render queue statistics
func (r *RenderTaskRepository) GetQueueStats(ctx context.Context) (*domain.RenderQueueStats, error) {
	var stats domain.RenderQueueStats

	if err := r.db.WithContext(ctx).Model(&domain.RenderTask{}).Where("status = ?", domain.TaskStatusPending).Count(&stats.PendingCount).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&domain.RenderTask{}).Where("status = ?", domain.TaskStatusRunning).Count(&stats.RunningCount).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&domain.RenderTask{}).Where("status = ?", domain.TaskStatusCompleted).Count(&stats.CompletedCount).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&domain.RenderTask{}).Where("status = ?", domain.TaskStatusFailed).Count(&stats.FailedCount).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}

// AssetRepository handles asset data access
type AssetRepository struct {
	db *gorm.DB
}

// NewAssetRepository creates a new asset repository
func NewAssetRepository(db *gorm.DB) *AssetRepository {
	return &AssetRepository{db: db}
}

// Create creates a new asset
func (r *AssetRepository) Create(ctx context.Context, asset *domain.Asset) error {
	return r.db.WithContext(ctx).Create(asset).Error
}

// GetByID gets an asset by ID
func (r *AssetRepository) GetByID(ctx context.Context, id string) (*domain.Asset, error) {
	var asset domain.Asset
	err := r.db.WithContext(ctx).First(&asset, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

// ListByUserID lists assets by user ID
func (r *AssetRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]domain.Asset, int64, error) {
	var assets []domain.Asset
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.Asset{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&assets).Error

	return assets, total, err
}

// ListByProjectID lists assets by project ID
func (r *AssetRepository) ListByProjectID(ctx context.Context, projectID string) ([]domain.Asset, error) {
	var assets []domain.Asset
	err := r.db.WithContext(ctx).Where("project_id = ?", projectID).Find(&assets).Error
	return assets, err
}

// ListByType lists assets by type
func (r *AssetRepository) ListByType(ctx context.Context, userID string, assetType domain.AssetType, page, pageSize int) ([]domain.Asset, int64, error) {
	var assets []domain.Asset
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.Asset{}).Where("user_id = ? AND type = ?", userID, assetType).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ? AND type = ?", userID, assetType).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&assets).Error

	return assets, total, err
}

// Update updates an asset
func (r *AssetRepository) Update(ctx context.Context, asset *domain.Asset) error {
	asset.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(asset).Error
}

// Delete deletes an asset
func (r *AssetRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Asset{}, "id = ?", id).Error
}

// SearchByTags searches assets by tags
func (r *AssetRepository) SearchByTags(ctx context.Context, userID string, tags []string) ([]domain.Asset, error) {
	var assets []domain.Asset
	// This is a simplified implementation; in production, you might want to use a proper tag search
	for _, tag := range tags {
		var tagAssets []domain.Asset
		err := r.db.WithContext(ctx).Where("user_id = ? AND ? = ANY(tags)", userID, tag).Find(&tagAssets).Error
		if err != nil {
			return nil, err
		}
		assets = append(assets, tagAssets...)
	}
	return assets, nil
}

// AIGenerationRepository handles AI generation request data access
type AIGenerationRepository struct {
	db *gorm.DB
}

// NewAIGenerationRepository creates a new AI generation repository
func NewAIGenerationRepository(db *gorm.DB) *AIGenerationRepository {
	return &AIGenerationRepository{db: db}
}

// Create creates a new AI generation request
func (r *AIGenerationRepository) Create(ctx context.Context, req *domain.AIGenerationRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

// GetByID gets an AI generation request by ID
func (r *AIGenerationRepository) GetByID(ctx context.Context, id string) (*domain.AIGenerationRequest, error) {
	var req domain.AIGenerationRequest
	err := r.db.WithContext(ctx).First(&req, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

// ListByUserID lists AI generation requests by user ID
func (r *AIGenerationRepository) ListByUserID(ctx context.Context, userID string, page, pageSize int) ([]domain.AIGenerationRequest, int64, error) {
	var requests []domain.AIGenerationRequest
	var total int64

	err := r.db.WithContext(ctx).Model(&domain.AIGenerationRequest{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&requests).Error

	return requests, total, err
}

// UpdateStatus updates AI generation request status
func (r *AIGenerationRepository) UpdateStatus(ctx context.Context, id string, status domain.AIRequestStatus, resultURL, errorMsg string, cost int64) error {
	updates := map[string]interface{}{
		"status":      status,
		"updated_at":  time.Now(),
	}
	if resultURL != "" {
		updates["result_url"] = resultURL
	}
	if errorMsg != "" {
		updates["error_message"] = errorMsg
	}
	if cost > 0 {
		updates["cost"] = cost
	}
	if status == domain.AIRequestStatusCompleted || status == domain.AIRequestStatusFailed {
		now := time.Now()
		updates["completed_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&domain.AIGenerationRequest{}).Where("id = ?", id).Updates(updates).Error
}

// VideoSceneRepository handles video scene data access
type VideoSceneRepository struct {
	db *gorm.DB
}

// NewVideoSceneRepository creates a new video scene repository
func NewVideoSceneRepository(db *gorm.DB) *VideoSceneRepository {
	return &VideoSceneRepository{db: db}
}

// Create creates a new video scene
func (r *VideoSceneRepository) Create(ctx context.Context, scene *domain.VideoScene) error {
	return r.db.WithContext(ctx).Create(scene).Error
}

// GetByID gets a video scene by ID
func (r *VideoSceneRepository) GetByID(ctx context.Context, id string) (*domain.VideoScene, error) {
	var scene domain.VideoScene
	err := r.db.WithContext(ctx).First(&scene, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &scene, nil
}

// ListByProjectID lists video scenes by project ID
func (r *VideoSceneRepository) ListByProjectID(ctx context.Context, projectID string) ([]domain.VideoScene, error) {
	var scenes []domain.VideoScene
	err := r.db.WithContext(ctx).Where("project_id = ?", projectID).Order("").Find(&scenes).Error
	return scenes, err
}

// Update updates a video scene
func (r *VideoSceneRepository) Update(ctx context.Context, scene *domain.VideoScene) error {
	scene.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(scene).Error
}

// Delete deletes a video scene
func (r *VideoSceneRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.VideoScene{}, "id = ?", id).Error
}

// Repository combines all repositories
type Repository struct {
	Project      *VideoProjectRepository
	Task         *RenderTaskRepository
	Asset        *AssetRepository
	AIGeneration *AIGenerationRepository
	Scene        *VideoSceneRepository
}

// NewRepository creates a new combined repository
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		Project:      NewVideoProjectRepository(db),
		Task:         NewRenderTaskRepository(db),
		Asset:        NewAssetRepository(db),
		AIGeneration: NewAIGenerationRepository(db),
		Scene:        NewVideoSceneRepository(db),
	}
}
