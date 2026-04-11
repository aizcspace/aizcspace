// Package service provides business logic for video module
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/repository"

	"github.com/google/uuid"
)

// ProjectService handles video project business logic
type ProjectService struct {
	projectRepo *repository.VideoProjectRepository
	taskRepo    *repository.RenderTaskRepository
	assetRepo   *repository.AssetRepository
	sceneRepo   *repository.VideoSceneRepository
}

// NewProjectService creates a new project service
func NewProjectService(
	projectRepo *repository.VideoProjectRepository,
	taskRepo *repository.RenderTaskRepository,
	assetRepo *repository.AssetRepository,
	sceneRepo *repository.VideoSceneRepository,
) *ProjectService {
	return &ProjectService{
		projectRepo: projectRepo,
		taskRepo:    taskRepo,
		assetRepo:   assetRepo,
		sceneRepo:   sceneRepo,
	}
}

// CreateProjectRequest represents a request to create a video project
type CreateProjectRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Type        domain.ProjectType     `json:"type" binding:"required"`
	Config      map[string]interface{} `json:"config"`
}

// CreateProject creates a new video project
func (s *ProjectService) CreateProject(ctx context.Context, userID string, req *CreateProjectRequest) (*domain.VideoProject, error) {
	project := &domain.VideoProject{
		ID:          uuid.New().String(),
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Status:      domain.ProjectStatusDraft,
		Config:      req.Config,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	return project, nil
}

// GetProject gets a project by ID
func (s *ProjectService) GetProject(ctx context.Context, userID, id string) (*domain.VideoProject, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to project")
	}
	return project, nil
}

// ListProjects lists projects for a user
func (s *ProjectService) ListProjects(ctx context.Context, userID string, page, pageSize int) ([]domain.VideoProject, int64, error) {
	return s.projectRepo.ListByUserID(ctx, userID, page, pageSize)
}

// UpdateProjectRequest represents a request to update a project
type UpdateProjectRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Config      map[string]interface{} `json:"config"`
}

// UpdateProject updates a project
func (s *ProjectService) UpdateProject(ctx context.Context, userID, id string, req *UpdateProjectRequest) (*domain.VideoProject, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to project")
	}

	if req.Name != "" {
		project.Name = req.Name
	}
	if req.Description != "" {
		project.Description = req.Description
	}
	if req.Config != nil {
		project.Config = req.Config
	}

	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, err
	}

	return project, nil
}

// DeleteProject deletes a project
func (s *ProjectService) DeleteProject(ctx context.Context, userID, id string) error {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if project.UserID != userID {
		return fmt.Errorf("unauthorized access to project")
	}

	// Check if project can be deleted (not rendering)
	if project.Status == domain.ProjectStatusRendering {
		return fmt.Errorf("cannot delete project while rendering")
	}

	return s.projectRepo.Delete(ctx, id)
}

// StartRenderRequest represents a request to start rendering
type StartRenderRequest struct {
	Priority int `json:"priority"` // 1-10
}

// StartRender starts rendering a project
func (s *ProjectService) StartRender(ctx context.Context, userID, projectID string, req *StartRenderRequest) (*domain.RenderTask, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to project")
	}

	if !project.CanStart() {
		return nil, fmt.Errorf("project cannot be started from status %s", project.Status)
	}

	// Check if there's already a pending/running task for this project
	existingTask, err := s.taskRepo.GetByProjectID(ctx, projectID)
	if err == nil && existingTask != nil && !existingTask.Status.IsTerminal() {
		return nil, fmt.Errorf("a render task already exists for this project")
	}

	// Create render task
	priority := req.Priority
	if priority < 1 {
		priority = 5 // default priority
	}
	if priority > 10 {
		priority = 10
	}

	task := &domain.RenderTask{
		ID:        uuid.New().String(),
		ProjectID: projectID,
		UserID:    userID,
		Status:    domain.TaskStatusPending,
		Priority:  priority,
		Type:      domain.TaskTypeRender,
		Config:    project.Config,
		Progress:  0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create render task: %w", err)
	}

	// Update project status
	if err := s.projectRepo.UpdateStatus(ctx, projectID, domain.ProjectStatusQueued, ""); err != nil {
		return nil, fmt.Errorf("failed to update project status: %w", err)
	}

	return task, nil
}

// CancelRender cancels rendering for a project
func (s *ProjectService) CancelRender(ctx context.Context, userID, projectID string) error {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.UserID != userID {
		return fmt.Errorf("unauthorized access to project")
	}

	if !project.CanCancel() {
		return fmt.Errorf("project cannot be cancelled from status %s", project.Status)
	}

	// Get and cancel the render task
	task, err := s.taskRepo.GetByProjectID(ctx, projectID)
	if err != nil {
		return err
	}

	if err := s.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusCancelled, task.Progress, ""); err != nil {
		return err
	}

	return s.projectRepo.UpdateStatus(ctx, projectID, domain.ProjectStatusDraft, "")
}

// GetProjectWithAssets gets a project with its assets
func (s *ProjectService) GetProjectWithAssets(ctx context.Context, userID, id string) (*ProjectWithAssets, error) {
	project, err := s.GetProject(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	assets, err := s.assetRepo.ListByProjectID(ctx, id)
	if err != nil {
		return nil, err
	}

	scenes, err := s.sceneRepo.ListByProjectID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &ProjectWithAssets{
		Project: project,
		Assets:  assets,
		Scenes:  scenes,
	}, nil
}

// ProjectWithAssets represents a project with its assets
type ProjectWithAssets struct {
	Project *domain.VideoProject `json:"project"`
	Assets  []domain.Asset       `json:"assets"`
	Scenes  []domain.VideoScene  `json:"scenes"`
}

// DuplicateProject duplicates a project
func (s *ProjectService) DuplicateProject(ctx context.Context, userID, id string, newName string) (*domain.VideoProject, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if project.UserID != userID {
		return nil, fmt.Errorf("unauthorized access to project")
	}

	newProject := &domain.VideoProject{
		ID:          uuid.New().String(),
		UserID:      userID,
		Name:        newName,
		Description: project.Description,
		Type:        project.Type,
		Status:      domain.ProjectStatusDraft,
		Config:      project.Config,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.projectRepo.Create(ctx, newProject); err != nil {
		return nil, err
	}

	// Duplicate scenes
	scenes, err := s.sceneRepo.ListByProjectID(ctx, id)
	if err != nil {
		return nil, err
	}

	for _, scene := range scenes {
		newScene := &domain.VideoScene{
			ID:        uuid.New().String(),
			ProjectID: newProject.ID,
			Name:      scene.Name,
			Order:     scene.Order,
			Duration:  scene.Duration,
			Config:    scene.Config,
			Assets:    scene.Assets,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := s.sceneRepo.Create(ctx, newScene); err != nil {
			return nil, err
		}
	}

	return newProject, nil
}
