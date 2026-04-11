// Package service provides business logic for video module
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/repository"
)

// RenderService handles render task business logic
type RenderService struct {
	taskRepo    *repository.RenderTaskRepository
	projectRepo *repository.VideoProjectRepository
	logger      *slog.Logger
}

// NewRenderService creates a new render service
func NewRenderService(taskRepo *repository.RenderTaskRepository, projectRepo *repository.VideoProjectRepository, logger *slog.Logger) *RenderService {
	if logger == nil {
		logger = slog.Default()
	}
	return &RenderService{
		taskRepo:    taskRepo,
		projectRepo: projectRepo,
		logger:      logger,
	}
}

// GetTask gets a render task by ID
func (s *RenderService) GetTask(ctx context.Context, id string) (*domain.RenderTask, error) {
	return s.taskRepo.GetByID(ctx, id)
}

// GetTaskByProject gets a render task by project ID
func (s *RenderService) GetTaskByProject(ctx context.Context, projectID string) (*domain.RenderTask, error) {
	return s.taskRepo.GetByProjectID(ctx, projectID)
}

// ListTasks lists render tasks for a user
func (s *RenderService) ListTasks(ctx context.Context, userID string, page, pageSize int) ([]domain.RenderTask, int64, error) {
	return s.taskRepo.ListByUserID(ctx, userID, page, pageSize)
}

// ListPendingTasks lists pending tasks for the scheduler
func (s *RenderService) ListPendingTasks(ctx context.Context, limit int) ([]domain.RenderTask, error) {
	return s.taskRepo.ListPendingTasks(ctx, limit)
}

// ListRunningTasks lists running tasks
func (s *RenderService) ListRunningTasks(ctx context.Context) ([]domain.RenderTask, error) {
	return s.taskRepo.ListRunningTasks(ctx)
}

// UpdateTaskProgress updates task progress
func (s *RenderService) UpdateTaskProgress(ctx context.Context, taskID string, progress int) error {
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}

	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	task.Progress = progress
	task.UpdatedAt = time.Now()

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return err
	}

	// Also update project progress
	if err := s.projectRepo.UpdateStatus(ctx, task.ProjectID, domain.ProjectStatusRendering, ""); err != nil {
		s.logger.Error("failed to update project status", "error", err)
	}

	return nil
}

// CompleteTask marks a task as completed
func (s *RenderService) CompleteTask(ctx context.Context, taskID string, outputURL string) error {
	if err := s.taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusCompleted, 100, ""); err != nil {
		return err
	}

	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	return s.projectRepo.UpdateStatus(ctx, task.ProjectID, domain.ProjectStatusCompleted, outputURL)
}

// FailTask marks a task as failed
func (s *RenderService) FailTask(ctx context.Context, taskID string, errorMsg string) error {
	if err := s.taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusFailed, 0, errorMsg); err != nil {
		return err
	}

	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	return s.projectRepo.UpdateStatus(ctx, task.ProjectID, domain.ProjectStatusFailed, "")
}

// AssignTaskToVM assigns a task to a VM
func (s *RenderService) AssignTaskToVM(ctx context.Context, taskID string, vmID, nodeName string) error {
	return s.taskRepo.UpdateVMInfo(ctx, taskID, vmID, nodeName)
}

// CancelTask cancels a task
func (s *RenderService) CancelTask(ctx context.Context, userID, taskID string) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task.UserID != userID {
		return fmt.Errorf("unauthorized access to task")
	}

	if task.Status.IsTerminal() {
		return fmt.Errorf("task is already in terminal state")
	}

	if err := s.taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusCancelled, task.Progress, ""); err != nil {
		return err
	}

	return s.projectRepo.UpdateStatus(ctx, task.ProjectID, domain.ProjectStatusDraft, "")
}

// GetQueueStats gets render queue statistics
func (s *RenderService) GetQueueStats(ctx context.Context) (*domain.RenderQueueStats, error) {
	return s.taskRepo.GetQueueStats(ctx)
}

// RenderWorker represents a render worker interface
// This will be implemented by the scheduler to integrate with Harvester VMs
type RenderWorker interface {
	StartTask(ctx context.Context, task *domain.RenderTask) error
	StopTask(ctx context.Context, taskID string) error
	GetTaskStatus(ctx context.Context, taskID string) (*TaskStatusInfo, error)
}

// TaskStatusInfo represents task status information from a worker
type TaskStatusInfo struct {
	TaskID    string    `json:"task_id"`
	Status    string    `json:"status"`
	Progress  int       `json:"progress"`
	OutputURL string    `json:"output_url,omitempty"`
	Error     string    `json:"error,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RenderJob represents a render job configuration
type RenderJob struct {
	TaskID    string                 `json:"task_id"`
	ProjectID string                 `json:"project_id"`
	Type      string                 `json:"type"`
	Config    map[string]interface{} `json:"config"`
	Assets    []AssetInfo            `json:"assets"`
	Output    OutputConfig           `json:"output"`
}

// AssetInfo represents asset information for rendering
type AssetInfo struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	URL      string `json:"url"`
	Duration int    `json:"duration,omitempty"`
}

// OutputConfig represents output configuration
type OutputConfig struct {
	Format     string `json:"format"`      // mp4, webm, etc.
	Resolution string `json:"resolution"`  // 720p, 1080p, etc.
	FPS        int    `json:"fps"`
	Codec      string `json:"codec"`       // h264, h265, etc.
	Quality    string `json:"quality"`     // high, medium, low
}

// ToJSON converts render job to JSON
func (j *RenderJob) ToJSON() ([]byte, error) {
	return json.Marshal(j)
}

// FromJSON parses render job from JSON
func (j *RenderJob) FromJSON(data []byte) error {
	return json.Unmarshal(data, j)
}

// CreateRenderJob creates a render job from a task
func (s *RenderService) CreateRenderJob(ctx context.Context, task *domain.RenderTask) (*RenderJob, error) {
	// Get project assets
	// This would typically query the asset repository
	// For now, we'll create a basic job from task config

	job := &RenderJob{
		TaskID:    task.ID,
		ProjectID: task.ProjectID,
		Type:      string(task.Type),
		Config:    task.Config,
		Assets:    []AssetInfo{}, // Would be populated from project assets
		Output: OutputConfig{
			Format:     "mp4",
			Resolution: "1080p",
			FPS:        30,
			Codec:      "h264",
			Quality:    "high",
		},
	}

	// Extract output config from task config if available
	if task.Config != nil {
		if format, ok := task.Config["output_format"].(string); ok {
			job.Output.Format = format
		}
		if resolution, ok := task.Config["resolution"].(string); ok {
			job.Output.Resolution = resolution
		}
		if fps, ok := task.Config["fps"].(float64); ok {
			job.Output.FPS = int(fps)
		}
	}

	return job, nil
}

// CleanupOldTasks cleans up old completed/failed tasks
func (s *RenderService) CleanupOldTasks(ctx context.Context, olderThan time.Duration) error {
	// This would delete old tasks from the database
	// Implementation depends on your retention policy
	s.logger.Info("cleaning up old tasks", "olderThan", olderThan)
	return nil
}
