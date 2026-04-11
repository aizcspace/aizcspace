// Package service provides task scheduling service
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/vphone/gateway/repository"
	"gaas-platform/backend/internal/vphone/gateway/types"
	"github.com/google/uuid"
)

// TaskService provides task scheduling service
type TaskService struct {
	taskRepo     repository.TaskRepository
	instanceRepo repository.InstanceRepository
	gatewaySvc   *GatewayService
	aiSvc        *AIService
	logger       *slog.Logger
	stopCh       chan struct{}
}

// NewTaskService creates a new task service
func NewTaskService(
	taskRepo repository.TaskRepository,
	instanceRepo repository.InstanceRepository,
	gatewaySvc *GatewayService,
	aiSvc *AIService,
	logger *slog.Logger,
) *TaskService {
	if logger == nil {
		logger = slog.Default()
	}
	return &TaskService{
		taskRepo:     taskRepo,
		instanceRepo: instanceRepo,
		gatewaySvc:   gatewaySvc,
		aiSvc:        aiSvc,
		logger:       logger,
		stopCh:       make(chan struct{}),
	}
}

// Start starts the task scheduler
func (s *TaskService) Start() {
	go s.schedulerLoop()
}

// Stop stops the task scheduler
func (s *TaskService) Stop() {
	close(s.stopCh)
}

// schedulerLoop runs the scheduler loop
func (s *TaskService) schedulerLoop() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.processPendingTasks()
			s.processScheduledTasks()
		}
	}
}

// processPendingTasks processes pending tasks
func (s *TaskService) processPendingTasks() {
	ctx := context.Background()
	tasks, err := s.taskRepo.ListPending(ctx)
	if err != nil {
		s.logger.Error("failed to list pending tasks", "error", err)
		return
	}

	for _, task := range tasks {
		if err := s.executeTask(ctx, task); err != nil {
			s.logger.Error("failed to execute task",
				"task_id", task.ID,
				"error", err,
			)
		}
	}
}

// processScheduledTasks processes scheduled tasks
func (s *TaskService) processScheduledTasks() {
	ctx := context.Background()
	tasks, err := s.taskRepo.ListScheduled(ctx)
	if err != nil {
		s.logger.Error("failed to list scheduled tasks", "error", err)
		return
	}

	now := time.Now()
	for _, task := range tasks {
		if task.ScheduleAt != nil && task.ScheduleAt.Before(now) {
			if err := s.executeTask(ctx, task); err != nil {
				s.logger.Error("failed to execute scheduled task",
					"task_id", task.ID,
					"error", err,
				)
			}
		}
	}
}

// CreateTask creates a new task
func (s *TaskService) CreateTask(ctx context.Context, req *types.CreateTaskRequest) (*types.Task, error) {
	// Verify instance ownership
	instance, err := s.gatewaySvc.GetInstance(ctx, req.UserID, req.InstanceID)
	if err != nil {
		return nil, err
	}
	if instance.Status != types.RentStatusActive {
		return nil, ErrInstanceNotActive
	}

	task := &types.Task{
		ID:         uuid.New().String(),
		UserID:     req.UserID,
		InstanceID: req.InstanceID,
		Type:       req.Type,
		Status:     types.TaskStatusPending,
		Config:     req.Config,
		ScheduleAt: req.ScheduleAt,
		MaxRetries: req.MaxRetries,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if task.MaxRetries == 0 {
		task.MaxRetries = 3
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	s.logger.Info("task created",
		"task_id", task.ID,
		"type", task.Type,
		"instance_id", task.InstanceID,
	)

	return task, nil
}

// CreateBatchTasks creates batch tasks
func (s *TaskService) CreateBatchTasks(ctx context.Context, req *types.BatchTaskRequest) ([]*types.Task, error) {
	// Get active instances for user
	instances, err := s.instanceRepo.ListActiveByUserID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	if len(instances) < req.InstanceCount {
		return nil, fmt.Errorf("insufficient instances: have %d, need %d", len(instances), req.InstanceCount)
	}

	tasks := make([]*types.Task, 0, req.InstanceCount)
	for i := 0; i < req.InstanceCount && i < len(instances); i++ {
		task := &types.Task{
			ID:         uuid.New().String(),
			UserID:     req.UserID,
			InstanceID: instances[i].ID,
			Type:       req.TaskTemplate.Type,
			Status:     types.TaskStatusPending,
			Config:     req.TaskTemplate.Config,
			MaxRetries: req.TaskTemplate.MaxRetries,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}

		if err := s.taskRepo.Create(ctx, task); err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

// GetTask gets task by ID
func (s *TaskService) GetTask(ctx context.Context, userID, taskID string) (*types.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	if task.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	return task, nil
}

// ListTasks lists tasks by user ID
func (s *TaskService) ListTasks(ctx context.Context, userID string, status types.TaskStatus, page, pageSize int) ([]*types.Task, int64, error) {
	return s.taskRepo.ListByUserID(ctx, userID, status, page, pageSize)
}

// CancelTask cancels a task
func (s *TaskService) CancelTask(ctx context.Context, userID, taskID string) error {
	task, err := s.GetTask(ctx, userID, taskID)
	if err != nil {
		return err
	}

	if task.Status != types.TaskStatusPending && task.Status != types.TaskStatusRunning {
		return errors.New("task cannot be cancelled")
	}

	return s.taskRepo.UpdateStatus(ctx, taskID, types.TaskStatusCancelled, "")
}

// executeTask executes a task
func (s *TaskService) executeTask(ctx context.Context, task *types.Task) error {
	// Update status to running
	now := time.Now()
	task.Status = types.TaskStatusRunning
	task.StartedAt = &now
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return err
	}

	var err error
	switch task.Type {
	case types.TaskTypeAutoPublish:
		err = s.executeAutoPublish(ctx, task)
	case types.TaskTypeAutoFollow:
		err = s.executeAutoFollow(ctx, task)
	case types.TaskTypeAutoLike:
		err = s.executeAutoLike(ctx, task)
	case types.TaskTypeAutoComment:
		err = s.executeAutoComment(ctx, task)
	case types.TaskTypeAutoReply:
		err = s.executeAutoReply(ctx, task)
	case types.TaskTypeDataCollect:
		err = s.executeDataCollect(ctx, task)
	case types.TaskTypeAIOperation:
		err = s.executeAIOperation(ctx, task)
	default:
		err = fmt.Errorf("unknown task type: %s", task.Type)
	}

	if err != nil {
		task.RetryCount++
		if task.RetryCount >= task.MaxRetries {
			task.Status = types.TaskStatusFailed
			task.Error = err.Error()
		} else {
			task.Status = types.TaskStatusPending
		}
	} else {
		task.Status = types.TaskStatusCompleted
	}

	completedAt := time.Now()
	task.CompletedAt = &completedAt
	task.UpdatedAt = completedAt

	return s.taskRepo.Update(ctx, task)
}

// executeAutoPublish executes auto-publish task
func (s *TaskService) executeAutoPublish(ctx context.Context, task *types.Task) error {
	var config struct {
		Platform string                 `json:"platform"`
		Content  types.MarketingContent `json:"content"`
	}
	if err := json.Unmarshal(mustMarshalJSON(task.Config), &config); err != nil {
		return err
	}

	s.logger.Info("executing auto-publish",
		"task_id", task.ID,
		"platform", config.Platform,
	)

	// Use AI to perform the publish operation
	instruction := fmt.Sprintf("在%s上发布内容: %s", config.Platform, config.Content.Title)
	return s.aiSvc.ExecuteTask(ctx, task.InstanceID, instruction, 10)
}

// executeAutoFollow executes auto-follow task
func (s *TaskService) executeAutoFollow(ctx context.Context, task *types.Task) error {
	var config struct {
		Platform   string   `json:"platform"`
		TargetUser string   `json:"target_user"`
		Keywords   []string `json:"keywords"`
	}
	if err := json.Unmarshal(mustMarshalJSON(task.Config), &config); err != nil {
		return err
	}

	instruction := fmt.Sprintf("在%s上关注用户 %s", config.Platform, config.TargetUser)
	return s.aiSvc.ExecuteTask(ctx, task.InstanceID, instruction, 10)
}

// executeAutoLike executes auto-like task
func (s *TaskService) executeAutoLike(ctx context.Context, task *types.Task) error {
	var config struct {
		Platform string `json:"platform"`
		ContentID string `json:"content_id"`
	}
	if err := json.Unmarshal(mustMarshalJSON(task.Config), &config); err != nil {
		return err
	}

	instruction := fmt.Sprintf("在%s上点赞内容 %s", config.Platform, config.ContentID)
	return s.aiSvc.ExecuteTask(ctx, task.InstanceID, instruction, 10)
}

// executeAutoComment executes auto-comment task
func (s *TaskService) executeAutoComment(ctx context.Context, task *types.Task) error {
	var config struct {
		Platform string `json:"platform"`
		ContentID string `json:"content_id"`
		Comment  string `json:"comment"`
	}
	if err := json.Unmarshal(mustMarshalJSON(task.Config), &config); err != nil {
		return err
	}

	instruction := fmt.Sprintf("在%s上评论内容 %s: %s", config.Platform, config.ContentID, config.Comment)
	return s.aiSvc.ExecuteTask(ctx, task.InstanceID, instruction, 10)
}

// executeAutoReply executes auto-reply task
func (s *TaskService) executeAutoReply(ctx context.Context, task *types.Task) error {
	instruction := "自动回复消息"
	return s.aiSvc.ExecuteTask(ctx, task.InstanceID, instruction, 10)
}

// executeDataCollect executes data collection task
func (s *TaskService) executeDataCollect(ctx context.Context, task *types.Task) error {
	var config struct {
		Platform string `json:"platform"`
		DataType string `json:"data_type"`
	}
	if err := json.Unmarshal(mustMarshalJSON(task.Config), &config); err != nil {
		return err
	}

	instruction := fmt.Sprintf("在%s上收集%s数据", config.Platform, config.DataType)
	return s.aiSvc.ExecuteTask(ctx, task.InstanceID, instruction, 10)
}

// executeAIOperation executes AI operation task
func (s *TaskService) executeAIOperation(ctx context.Context, task *types.Task) error {
	var config struct {
		Instruction string `json:"instruction"`
	}
	if err := json.Unmarshal(mustMarshalJSON(task.Config), &config); err != nil {
		return err
	}

	return s.aiSvc.ExecuteTask(ctx, task.InstanceID, config.Instruction, 10)
}

// mustMarshalJSON marshals a JSONB map to bytes
func mustMarshalJSON(v types.JSONB) []byte {
	if v == nil {
		return []byte("{}")
	}
	data, _ := json.Marshal(v)
	return data
}
