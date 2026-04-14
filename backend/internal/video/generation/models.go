package generation

import (
	"context"
	"fmt"
	"sync"

	videotypes "gaas-platform/backend/internal/video/types"
)

// ModelRegistry manages AI video generation models
type ModelRegistry struct {
	models map[string]GenerationModel
}

// NewModelRegistry creates a new model registry
func NewModelRegistry() *ModelRegistry {
	return &ModelRegistry{
		models: make(map[string]GenerationModel),
	}
}

// Register registers a generation model
func (r *ModelRegistry) Register(name string, model GenerationModel) {
	r.models[name] = model
}

// Get retrieves a generation model by name
func (r *ModelRegistry) Get(name string) GenerationModel {
	return r.models[name]
}

// List returns all registered model names
func (r *ModelRegistry) List() []string {
	names := make([]string, 0, len(r.models))
	for name := range r.models {
		names = append(names, name)
	}
	return names
}

// Unregister removes a model from the registry
func (r *ModelRegistry) Unregister(name string) {
	delete(r.models, name)
}

// SoraModel implements GenerationModel for OpenAI Sora
type SoraModel struct {
	APIKey     string
	APIEndpoint string
	Client     HTTPClient
}

// HTTPClient interface for HTTP requests
type HTTPClient interface {
	Post(ctx context.Context, url string, body []byte) ([]byte, error)
	Get(ctx context.Context, url string) ([]byte, error)
}

// Generate implements text-to-video generation using Sora
func (m *SoraModel) Generate(ctx context.Context, input *ModelInput) ([]byte, error) {
	// Implementation for Sora API call
	return nil, nil
}

// GetName returns the model name
func (m *SoraModel) GetName() string {
	return "sora"
}

// GetCapabilities returns supported capabilities
func (m *SoraModel) GetCapabilities() []string {
	return []string{"text2video", "image2video", "video_extension"}
}

// SVDModel implements GenerationModel for Stable Video Diffusion
type SVDModel struct {
	ModelPath  string
	Device     string
	BatchSize  int
}

// Generate implements image-to-video generation using SVD
func (m *SVDModel) Generate(ctx context.Context, input *ModelInput) ([]byte, error) {
	// Implementation for SVD generation
	return nil, nil
}

// GetName returns the model name
func (m *SVDModel) GetName() string {
	return "svd"
}

// GetCapabilities returns supported capabilities
func (m *SVDModel) GetCapabilities() []string {
	return []string{"image2video", "video_variation"}
}

// AnimateDiffModel implements GenerationModel for AnimateDiff
type AnimateDiffModel struct {
	ModelPath     string
	MotionModule  string
	VAEPath       string
	Device        string
}

// Generate implements animation generation using AnimateDiff
func (m *AnimateDiffModel) Generate(ctx context.Context, input *ModelInput) ([]byte, error) {
	// Implementation for AnimateDiff generation
	return nil, nil
}

// GetName returns the model name
func (m *AnimateDiffModel) GetName() string {
	return "animatediff"
}

// GetCapabilities returns supported capabilities
func (m *AnimateDiffModel) GetCapabilities() []string {
	return []string{"text2video", "image2video", "animation", "motion_control"}
}

// RunwayModel implements GenerationModel for Runway Gen-2
type RunwayModel struct {
	APIKey      string
	APIEndpoint string
	Client      HTTPClient
}

// Generate implements generation using Runway API
func (m *RunwayModel) Generate(ctx context.Context, input *ModelInput) ([]byte, error) {
	// Implementation for Runway API
	return nil, nil
}

// GetName returns the model name
func (m *RunwayModel) GetName() string {
	return "runway"
}

// GetCapabilities returns supported capabilities
func (m *RunwayModel) GetCapabilities() []string {
	return []string{"text2video", "image2video", "motion_brush", "camera_control"}
}

// PikaModel implements GenerationModel for Pika Labs
type PikaModel struct {
	APIKey      string
	APIEndpoint string
	Client      HTTPClient
}

// Generate implements generation using Pika API
func (m *PikaModel) Generate(ctx context.Context, input *ModelInput) ([]byte, error) {
	// Implementation for Pika API
	return nil, nil
}

// GetName returns the model name
func (m *PikaModel) GetName() string {
	return "pika"
}

// GetCapabilities returns supported capabilities
func (m *PikaModel) GetCapabilities() []string {
	return []string{"text2video", "image2video", "video2video", "expand"}
}

// VideoGenerationService provides high-level video generation services
type VideoGenerationService struct {
	Registry      *ModelRegistry
	Storage       StorageManager
	TaskQueue     *videotypes.TaskQueue
	MaxWorkers    int
	tasks         map[string]*GenerationTask
	mu            sync.RWMutex
}

// NewVideoGenerationService creates a new video generation service
func NewVideoGenerationService(registry *ModelRegistry, storage StorageManager, maxWorkers int) *VideoGenerationService {
	return &VideoGenerationService{
		Registry:   registry,
		Storage:    storage,
		TaskQueue:  videotypes.NewTaskQueue(1000),
		MaxWorkers: maxWorkers,
		tasks:      make(map[string]*GenerationTask),
	}
}

// Start starts the generation service workers
func (s *VideoGenerationService) Start(ctx context.Context) {
	for i := 0; i < s.MaxWorkers; i++ {
		go s.worker(ctx, i)
	}
}

// worker processes tasks from the queue
func (s *VideoGenerationService) worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		case task := <-s.TaskQueue.Tasks:
			// Convert *videotypes.Task to *GenerationTask
			if genTask, ok := task.(*GenerationTask); ok {
				s.processGenerationTask(ctx, genTask)
			}
		}
	}
}

// processGenerationTask processes a single generation task
func (s *VideoGenerationService) processGenerationTask(ctx context.Context, task *GenerationTask) {
	generator := NewVideoGenerator(task.UserID, task.Config, s.Registry, s.Storage)
	generator.processTask(ctx, task)
}

// SubmitTask submits a generation task to the queue
func (s *VideoGenerationService) SubmitTask(task *GenerationTask) error {
	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()
	return s.TaskQueue.Push(task.Task)
}

// GetTaskStatus returns the status of a task
func (s *VideoGenerationService) GetTaskStatus(taskID string) (*GenerationTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, exists := s.tasks[taskID]
	if !exists {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	return task, nil
}

// CancelTask cancels a running task
func (s *VideoGenerationService) CancelTask(taskID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, exists := s.tasks[taskID]
	if !exists {
		return fmt.Errorf("task not found: %s", taskID)
	}
	if task.Status == videotypes.TaskStatusPending {
		task.Status = videotypes.TaskStatusCancelled
		return nil
	}
	if task.Status == videotypes.TaskStatusRunning {
		// For running tasks, mark as cancelled; the worker will check this flag
		task.Status = videotypes.TaskStatusCancelled
		return nil
	}
	return fmt.Errorf("task cannot be cancelled in status: %s", task.Status)
}
