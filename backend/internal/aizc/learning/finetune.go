// Package learning provides model fine-tuning for AIZC
package learning

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/types"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FineTuneStore stores fine-tuning job data
type FineTuneStore interface {
	Save(ctx context.Context, job *types.FineTuneJob) error
	GetByID(ctx context.Context, id string) (*types.FineTuneJob, error)
	ListByStatus(ctx context.Context, status types.JobStatus) ([]*types.FineTuneJob, error)
	ListByUserID(ctx context.Context, userID string) ([]*types.FineTuneJob, error)
	UpdateStatus(ctx context.Context, id string, status types.JobStatus, progress float64) error
	UpdateModelPath(ctx context.Context, id string, modelPath string) error
	Delete(ctx context.Context, id string) error
}

// GormFineTuneStore implements FineTuneStore using GORM
type GormFineTuneStore struct {
	db *gorm.DB
}

// FineTuneJobModel represents a fine-tuning job in the database
type FineTuneJobModel struct {
	ID         string  `gorm:"primaryKey"`
	UserID     string  `gorm:"index:idx_finetune_user"`
	BaseModel  string
	Config     []byte  // JSON encoded config
	Status     string  `gorm:"index:idx_finetune_status"`
	Progress   float64
	ModelPath  string
	Error      string
	CreatedAt  time.Time
	StartedAt  *time.Time
	FinishedAt *time.Time
}

// TableName returns the table name
func (FineTuneJobModel) TableName() string {
	return "aizc_finetune_jobs"
}

// NewGormFineTuneStore creates a new GORM fine-tuning store
func NewGormFineTuneStore(db *gorm.DB) (*GormFineTuneStore, error) {
	if err := db.AutoMigrate(&FineTuneJobModel{}); err != nil {
		return nil, fmt.Errorf("failed to migrate fine-tune jobs table: %w", err)
	}
	return &GormFineTuneStore{db: db}, nil
}

// Save saves a fine-tuning job
func (s *GormFineTuneStore) Save(ctx context.Context, job *types.FineTuneJob) error {
	configJSON, err := json.Marshal(job.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	model := &FineTuneJobModel{
		ID:         job.ID,
		UserID:     job.UserID,
		BaseModel:  job.Config.BaseModel,
		Config:     configJSON,
		Status:     string(job.Status),
		Progress:   job.Progress,
		ModelPath:  job.ModelPath,
		Error:      job.Error,
		CreatedAt:  job.CreatedAt,
		StartedAt:  job.StartedAt,
		FinishedAt: job.FinishedAt,
	}

	return s.db.WithContext(ctx).Save(model).Error
}

// GetByID gets a fine-tuning job by ID
func (s *GormFineTuneStore) GetByID(ctx context.Context, id string) (*types.FineTuneJob, error) {
	model := &FineTuneJobModel{}
	if err := s.db.WithContext(ctx).First(model, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("fine-tune job not found")
		}
		return nil, err
	}
	return modelToFineTuneJob(model)
}

// ListByStatus lists fine-tuning jobs by status
func (s *GormFineTuneStore) ListByStatus(ctx context.Context, status types.JobStatus) ([]*types.FineTuneJob, error) {
	var models []FineTuneJobModel
	if err := s.db.WithContext(ctx).Where("status = ?", string(status)).Find(&models).Error; err != nil {
		return nil, err
	}

	jobs := make([]*types.FineTuneJob, len(models))
	for i, model := range models {
		job, err := modelToFineTuneJob(&model)
		if err != nil {
			continue
		}
		jobs[i] = job
	}
	return jobs, nil
}

// ListByUserID lists fine-tuning jobs by user ID
func (s *GormFineTuneStore) ListByUserID(ctx context.Context, userID string) ([]*types.FineTuneJob, error) {
	var models []FineTuneJobModel
	if err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at desc").Find(&models).Error; err != nil {
		return nil, err
	}

	jobs := make([]*types.FineTuneJob, len(models))
	for i, model := range models {
		job, err := modelToFineTuneJob(&model)
		if err != nil {
			continue
		}
		jobs[i] = job
	}
	return jobs, nil
}

// UpdateStatus updates the status of a fine-tuning job
func (s *GormFineTuneStore) UpdateStatus(ctx context.Context, id string, status types.JobStatus, progress float64) error {
	updates := map[string]interface{}{
		"status":   string(status),
		"progress": progress,
	}

	if status == types.JobStatusRunning {
		now := time.Now()
		updates["started_at"] = &now
	}

	if status == types.JobStatusCompleted || status == types.JobStatusFailed || status == types.JobStatusCancelled {
		now := time.Now()
		updates["finished_at"] = &now
	}

	return s.db.WithContext(ctx).Model(&FineTuneJobModel{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateModelPath updates the model path of a fine-tuning job
func (s *GormFineTuneStore) UpdateModelPath(ctx context.Context, id string, modelPath string) error {
	return s.db.WithContext(ctx).Model(&FineTuneJobModel{}).Where("id = ?", id).Update("model_path", modelPath).Error
}

// Delete deletes a fine-tuning job
func (s *GormFineTuneStore) Delete(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&FineTuneJobModel{}, "id = ?", id).Error
}

// modelToFineTuneJob converts a model to fine-tune job
func modelToFineTuneJob(model *FineTuneJobModel) (*types.FineTuneJob, error) {
	var config types.FineTuneConfig
	if len(model.Config) > 0 {
		if err := json.Unmarshal(model.Config, &config); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config: %w", err)
		}
	}

	return &types.FineTuneJob{
		ID:         model.ID,
		Config:     config,
		Status:     types.JobStatus(model.Status),
		Progress:   model.Progress,
		ModelPath:  model.ModelPath,
		Error:      model.Error,
		CreatedAt:  model.CreatedAt,
		StartedAt:  model.StartedAt,
		FinishedAt: model.FinishedAt,
	}, nil
}

// FineTuneService manages fine-tuning jobs
type FineTuneService struct {
	store        FineTuneStore
	executor     FineTuneExecutor
	mu           sync.RWMutex
	runningJobs  map[string]context.CancelFunc
}

// FineTuneExecutor executes fine-tuning jobs
type FineTuneExecutor interface {
	Execute(ctx context.Context, job *types.FineTuneJob, progressChan chan<- float64) error
	ValidateConfig(config *types.FineTuneConfig) error
	GetSupportedModels() []string
}

// NewFineTuneService creates a new fine-tuning service
func NewFineTuneService(store FineTuneStore, executor FineTuneExecutor) *FineTuneService {
	return &FineTuneService{
		store:       store,
		executor:    executor,
		runningJobs: make(map[string]context.CancelFunc),
	}
}

// NewFineTuneServiceWithDB creates a fine-tuning service with database
func NewFineTuneServiceWithDB(db *gorm.DB, executor FineTuneExecutor) (*FineTuneService, error) {
	store, err := NewGormFineTuneStore(db)
	if err != nil {
		return nil, err
	}
	return NewFineTuneService(store, executor), nil
}

// CreateJob creates a new fine-tuning job
func (s *FineTuneService) CreateJob(ctx context.Context, userID string, config *types.FineTuneConfig) (*types.FineTuneJob, error) {
	// Validate config
	if s.executor != nil {
		if err := s.executor.ValidateConfig(config); err != nil {
			return nil, fmt.Errorf("invalid config: %w", err)
		}
	}

	// Create job
	job := &types.FineTuneJob{
		ID:        uuid.New().String(),
		Config:    *config,
		Status:    types.JobStatusPending,
		Progress:  0,
		CreatedAt: time.Now(),
	}

	// Save job
	if err := s.store.Save(ctx, job); err != nil {
		return nil, err
	}

	return job, nil
}

// StartJob starts a fine-tuning job
func (s *FineTuneService) StartJob(ctx context.Context, jobID string) error {
	// Get job
	job, err := s.store.GetByID(ctx, jobID)
	if err != nil {
		return err
	}

	// Check if already running
	if job.Status == types.JobStatusRunning {
		return fmt.Errorf("job is already running")
	}

	// Update status to running
	if err := s.store.UpdateStatus(ctx, jobID, types.JobStatusRunning, 0); err != nil {
		return err
	}

	// Start job in background
	jobCtx, cancel := context.WithCancel(context.Background())
	s.mu.Lock()
	s.runningJobs[jobID] = cancel
	s.mu.Unlock()

	go s.runJob(jobCtx, job)

	return nil
}

// runJob runs a fine-tuning job
func (s *FineTuneService) runJob(ctx context.Context, job *types.FineTuneJob) {
	defer func() {
		s.mu.Lock()
		delete(s.runningJobs, job.ID)
		s.mu.Unlock()
	}()

	progressChan := make(chan float64, 100)

	// Update progress in background
	go func() {
		for progress := range progressChan {
			// Update progress in database
			s.store.UpdateStatus(context.Background(), job.ID, types.JobStatusRunning, progress)
		}
	}()

	// Execute job
	var status types.JobStatus
	var err error

	if s.executor != nil {
		err = s.executor.Execute(ctx, job, progressChan)
	} else {
		// Mock execution for testing
		err = s.mockExecute(ctx, job, progressChan)
	}

	close(progressChan)

	if err != nil {
		status = types.JobStatusFailed
		job.Error = err.Error()
	} else {
		status = types.JobStatusCompleted
		job.Progress = 100
	}

	// Update final status
	s.store.UpdateStatus(context.Background(), job.ID, status, job.Progress)
}

// mockExecute is a mock implementation for testing
func (s *FineTuneService) mockExecute(ctx context.Context, job *types.FineTuneJob, progressChan chan<- float64) error {
	// Simulate training
	totalSteps := job.Config.Epochs * len(job.Config.TrainingData) / job.Config.BatchSize
	if totalSteps == 0 {
		totalSteps = 100
	}

	for step := 0; step < totalSteps; step++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
			progress := float64(step+1) / float64(totalSteps) * 100
			progressChan <- progress
		}
	}

	return nil
}

// CancelJob cancels a running fine-tuning job
func (s *FineTuneService) CancelJob(ctx context.Context, jobID string) error {
	s.mu.Lock()
	cancel, ok := s.runningJobs[jobID]
	s.mu.Unlock()

	if ok {
		cancel()
	}

	return s.store.UpdateStatus(ctx, jobID, types.JobStatusCancelled, 0)
}

// GetJob gets a fine-tuning job by ID
func (s *FineTuneService) GetJob(ctx context.Context, jobID string) (*types.FineTuneJob, error) {
	return s.store.GetByID(ctx, jobID)
}

// ListJobs lists fine-tuning jobs for a user
func (s *FineTuneService) ListJobs(ctx context.Context, userID string) ([]*types.FineTuneJob, error) {
	return s.store.ListByUserID(ctx, userID)
}

// ListRunningJobs lists all running fine-tuning jobs
func (s *FineTuneService) ListRunningJobs(ctx context.Context) ([]*types.FineTuneJob, error) {
	return s.store.ListByStatus(ctx, types.JobStatusRunning)
}

// DeleteJob deletes a fine-tuning job
func (s *FineTuneService) DeleteJob(ctx context.Context, jobID string) error {
	// Cancel if running
	s.mu.Lock()
	cancel, ok := s.runningJobs[jobID]
	s.mu.Unlock()

	if ok {
		cancel()
	}

	return s.store.Delete(ctx, jobID)
}

// DeployModel deploys a fine-tuned model
func (s *FineTuneService) DeployModel(ctx context.Context, jobID string) error {
	job, err := s.store.GetByID(ctx, jobID)
	if err != nil {
		return err
	}

	if job.Status != types.JobStatusCompleted {
		return fmt.Errorf("job is not completed")
	}

	// In a real implementation, this would deploy the model to serving infrastructure
	// For now, we just update the model path
	return s.store.UpdateModelPath(ctx, jobID, fmt.Sprintf("/models/%s", jobID))
}

// GetJobLogs gets logs for a fine-tuning job
func (s *FineTuneService) GetJobLogs(ctx context.Context, jobID string) ([]string, error) {
	// In a real implementation, this would retrieve logs from storage
	// For now, return mock logs
	return []string{
		"Starting fine-tuning job...",
		"Loading training data...",
		"Initializing model...",
		"Training in progress...",
		"Fine-tuning completed successfully.",
	}, nil
}

// EstimateCost estimates the cost of a fine-tuning job
func (s *FineTuneService) EstimateCost(config *types.FineTuneConfig) (*FineTuneCost, error) {
	// Calculate estimated cost based on training parameters
	totalTokens := len(config.TrainingData) * config.MaxSeqLength
	estimatedHours := float64(totalTokens) / 1000000 * float64(config.Epochs) / 10

	// Mock pricing
	costPerHour := 2.0 // $2 per hour
	totalCost := estimatedHours * costPerHour

	return &FineTuneCost{
		EstimatedHours: estimatedHours,
		CostPerHour:    costPerHour,
		TotalCost:      totalCost,
		Currency:       "USD",
	}, nil
}

// FineTuneCost represents the estimated cost of fine-tuning
type FineTuneCost struct {
	EstimatedHours float64 `json:"estimated_hours"`
	CostPerHour    float64 `json:"cost_per_hour"`
	TotalCost      float64 `json:"total_cost"`
	Currency       string  `json:"currency"`
}

// ValidateTrainingData validates training data
func (s *FineTuneService) ValidateTrainingData(data []types.TrainingExample) error {
	if len(data) == 0 {
		return fmt.Errorf("training data is empty")
	}

	for i, example := range data {
		if example.Input == "" {
			return fmt.Errorf("example %d: input is empty", i)
		}
		if example.Output == "" {
			return fmt.Errorf("example %d: output is empty", i)
		}
	}

	return nil
}

// GenerateTrainingData generates training data from feedback
func (s *FineTuneService) GenerateTrainingData(ctx context.Context, userID string, taskType types.TaskType) ([]types.TrainingExample, error) {
	// In a real implementation, this would generate training data from user feedback
	// For now, return empty data
	return []types.TrainingExample{}, nil
}

// GetSupportedModels returns supported base models
func (s *FineTuneService) GetSupportedModels() []string {
	if s.executor != nil {
		return s.executor.GetSupportedModels()
	}

	// Default supported models
	return []string{
		"gpt-3.5-turbo",
		"gpt-4",
		"claude-3-haiku",
		"claude-3-sonnet",
		"llama-2-7b",
		"llama-2-13b",
	}
}

// IsJobRunning checks if a job is currently running
func (s *FineTuneService) IsJobRunning(jobID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.runningJobs[jobID]
	return ok
}

// GetRunningJobCount returns the number of running jobs
func (s *FineTuneService) GetRunningJobCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.runningJobs)
}

// FineTuneMetrics represents metrics for fine-tuning
type FineTuneMetrics struct {
	TotalJobs      int            `json:"total_jobs"`
	RunningJobs    int            `json:"running_jobs"`
	CompletedJobs  int            `json:"completed_jobs"`
	FailedJobs     int            `json:"failed_jobs"`
	AverageDuration time.Duration  `json:"average_duration"`
}

// GetMetrics returns metrics for fine-tuning
func (s *FineTuneService) GetMetrics(ctx context.Context, userID string) (*FineTuneMetrics, error) {
	jobs, err := s.store.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	metrics := &FineTuneMetrics{}
	var totalDuration time.Duration

	for _, job := range jobs {
		metrics.TotalJobs++

		switch job.Status {
		case types.JobStatusRunning:
			metrics.RunningJobs++
		case types.JobStatusCompleted:
			metrics.CompletedJobs++
			if job.StartedAt != nil && job.FinishedAt != nil {
				totalDuration += job.FinishedAt.Sub(*job.StartedAt)
			}
		case types.JobStatusFailed:
			metrics.FailedJobs++
		}
	}

	if metrics.CompletedJobs > 0 {
		metrics.AverageDuration = totalDuration / time.Duration(metrics.CompletedJobs)
	}

	return metrics, nil
}
