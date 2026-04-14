// Package scheduler provides render task scheduling with NATS and Harvester VM integration
package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/harvester/client"
	"gaas-platform/backend/internal/harvester/types"
	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/repository"
	"gaas-platform/backend/internal/video/service"

	"github.com/nats-io/nats.go"
)

// Scheduler manages render task scheduling with NATS and Harvester VM integration
type Scheduler struct {
	repo            *repository.RenderTaskRepository
	projectRepo     *repository.VideoProjectRepository
	renderSvc       *service.RenderService
	harvesterClient *client.K8sClient
	natsConn        *nats.Conn
	subscription    *nats.Subscription
	logger          *slog.Logger
	config          SchedulerConfig
	running         bool
	stopCh          chan struct{}
	vmPool          map[string]*types.VM // available idle VMs keyed by VM ID
	vmPoolMu        sync.RWMutex
}

// SchedulerConfig represents scheduler configuration
type SchedulerConfig struct {
	NATSURL           string
	QueueSubject      string
	ResultSubject     string
	MaxConcurrentJobs int
	VMNamespace       string
	CheckInterval     time.Duration
}

// DefaultSchedulerConfig returns default scheduler configuration
func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{
		NATSURL:           nats.DefaultURL,
		QueueSubject:      "video.render.tasks",
		ResultSubject:     "video.render.results",
		MaxConcurrentJobs: 10,
		VMNamespace:       "video-render",
		CheckInterval:     5 * time.Second,
	}
}

// NewScheduler creates a new render task scheduler
func NewScheduler(
	repo *repository.RenderTaskRepository,
	projectRepo *repository.VideoProjectRepository,
	renderSvc *service.RenderService,
	harvesterClient *client.K8sClient,
	config SchedulerConfig,
	logger *slog.Logger,
) (*Scheduler, error) {
	if logger == nil {
		logger = slog.Default()
	}

	// Connect to NATS
	nc, err := nats.Connect(config.NATSURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &Scheduler{
		repo:            repo,
		projectRepo:     projectRepo,
		renderSvc:       renderSvc,
		harvesterClient: harvesterClient,
		natsConn:        nc,
		logger:          logger,
		config:          config,
		stopCh:          make(chan struct{}),
		vmPool:          make(map[string]*types.VM),
	}, nil
}

// Start starts the scheduler
func (s *Scheduler) Start(ctx context.Context) error {
	s.logger.Info("starting video render scheduler")

	// Subscribe to render results
	sub, err := s.natsConn.Subscribe(s.config.ResultSubject, s.handleRenderResult)
	if err != nil {
		return fmt.Errorf("failed to subscribe to results: %w", err)
	}
	s.subscription = sub

	s.running = true

	// Start the scheduling loop
	go s.schedulingLoop(ctx)

	s.logger.Info("video render scheduler started")
	return nil
}

// Stop stops the scheduler
func (s *Scheduler) Stop() error {
	s.logger.Info("stopping video render scheduler")
	s.running = false

	if s.subscription != nil {
		if err := s.subscription.Unsubscribe(); err != nil {
			s.logger.Error("failed to unsubscribe", "error", err)
		}
	}

	if s.natsConn != nil {
		s.natsConn.Close()
	}

	close(s.stopCh)
	s.logger.Info("video render scheduler stopped")
	return nil
}

// schedulingLoop is the main scheduling loop
func (s *Scheduler) schedulingLoop(ctx context.Context) {
	ticker := time.NewTicker(s.config.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			if err := s.schedulePendingTasks(ctx); err != nil {
				s.logger.Error("failed to schedule pending tasks", "error", err)
			}
		}
	}
}

// schedulePendingTasks schedules pending tasks to available VMs
func (s *Scheduler) schedulePendingTasks(ctx context.Context) error {
	// Get currently running tasks
	runningTasks, err := s.repo.ListRunningTasks(ctx)
	if err != nil {
		return fmt.Errorf("failed to list running tasks: %w", err)
	}

	// Check if we have capacity
	availableSlots := s.config.MaxConcurrentJobs - len(runningTasks)
	if availableSlots <= 0 {
		s.logger.Debug("no available slots for new tasks", "running", len(runningTasks), "max", s.config.MaxConcurrentJobs)
		return nil
	}

	// Get pending tasks
	pendingTasks, err := s.repo.ListPendingTasks(ctx, availableSlots)
	if err != nil {
		return fmt.Errorf("failed to list pending tasks: %w", err)
	}

	if len(pendingTasks) == 0 {
		return nil
	}

	s.logger.Info("scheduling pending tasks", "count", len(pendingTasks), "availableSlots", availableSlots)

	// Schedule each pending task
	for _, task := range pendingTasks {
		if err := s.scheduleTask(ctx, &task); err != nil {
			s.logger.Error("failed to schedule task", "taskID", task.ID, "error", err)
			// Mark task as failed
			s.renderSvc.FailTask(ctx, task.ID, fmt.Sprintf("scheduling failed: %v", err))
		}
	}

	return nil
}

// scheduleTask schedules a single task to a VM
func (s *Scheduler) scheduleTask(ctx context.Context, task *domain.RenderTask) error {
	s.logger.Info("scheduling task", "taskID", task.ID, "projectID", task.ProjectID)

	// Update task status to queued
	if err := s.repo.UpdateStatus(ctx, task.ID, domain.TaskStatusQueued, 0, ""); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	// Find or create a VM for rendering
	vm, err := s.findOrCreateRenderVM(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to get render VM: %w", err)
	}

	// Update task with VM info
	if err := s.repo.UpdateVMInfo(ctx, task.ID, vm.ID, vm.NodeName); err != nil {
		return fmt.Errorf("failed to update task VM info: %w", err)
	}

	// Create render job
	renderJob, err := s.renderSvc.CreateRenderJob(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to create render job: %w", err)
	}

	// Publish task to NATS queue
	taskMsg := &RenderTaskMessage{
		TaskID:  task.ID,
		VMID:    vm.ID,
		Job:     renderJob,
		UserID:  task.UserID,
	}

	msgData, err := json.Marshal(taskMsg)
	if err != nil {
		return fmt.Errorf("failed to marshal task message: %w", err)
	}

	if err := s.natsConn.Publish(s.config.QueueSubject, msgData); err != nil {
		return fmt.Errorf("failed to publish task to NATS: %w", err)
	}

	// Update task status to running
	if err := s.repo.UpdateStatus(ctx, task.ID, domain.TaskStatusRunning, 0, ""); err != nil {
		return fmt.Errorf("failed to update task status to running: %w", err)
	}

	// Update project status
	if err := s.projectRepo.UpdateStatus(ctx, task.ProjectID, domain.ProjectStatusRendering, ""); err != nil {
		s.logger.Error("failed to update project status", "error", err)
	}

	s.logger.Info("task scheduled successfully", "taskID", task.ID, "vmID", vm.ID)
	return nil
}

// findOrCreateRenderVM finds an available VM or creates a new one
func (s *Scheduler) findOrCreateRenderVM(ctx context.Context, task *domain.RenderTask) (*types.VM, error) {
	// Determine task requirements
	cpu := 4
	memory := int64(8192) // 8GB
	diskSize := int64(50) // 50GB

	if task.Config != nil {
		if c, ok := task.Config["cpu"].(float64); ok {
			cpu = int(c)
		}
		if m, ok := task.Config["memory"].(float64); ok {
			memory = int64(m)
		}
	}

	// 1. Look for an idle VM in the pool that meets requirements
	s.vmPoolMu.Lock()
	for id, vm := range s.vmPool {
		if vm.CPU >= cpu && vm.Memory >= memory && vm.DiskSize >= diskSize {
			delete(s.vmPool, id)
			s.vmPoolMu.Unlock()
			vm.Status = types.VMStatusRunning
			vm.UpdatedAt = time.Now()
			s.logger.Info("reusing idle render VM", "vmID", vm.ID, "taskID", task.ID)
			return vm, nil
		}
	}
	s.vmPoolMu.Unlock()

	// 2. No suitable idle VM found; create a new one
	vmReq := &CreateRenderVMRequest{
		UserID:   task.UserID,
		TaskID:   task.ID,
		CPU:      cpu,
		Memory:   memory,
		DiskSize: diskSize,
	}

	vm, err := s.createRenderVM(ctx, vmReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create render VM: %w", err)
	}

	return vm, nil
}

// CreateRenderVMRequest represents a request to create a render VM
type CreateRenderVMRequest struct {
	UserID   string `json:"user_id"`
	TaskID   string `json:"task_id"`
	CPU      int    `json:"cpu"`
	Memory   int64  `json:"memory"`    // MB
	DiskSize int64  `json:"disk_size"` // GB
}

// createRenderVM creates a new VM for rendering via the Harvester client.
func (s *Scheduler) createRenderVM(ctx context.Context, req *CreateRenderVMRequest) (*types.VM, error) {
	vm := &types.VM{
		ID:        fmt.Sprintf("vm-render-%s", req.TaskID),
		UserID:    req.UserID,
		Name:      fmt.Sprintf("render-vm-%s", req.TaskID),
		CPU:       req.CPU,
		Memory:    req.Memory,
		DiskSize:  req.DiskSize,
		Status:    types.VMStatusPending,
		Namespace: s.config.VMNamespace,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if s.harvesterClient == nil {
		return nil, fmt.Errorf("harvester client not configured")
	}

	if err := s.harvesterClient.CreateVirtualMachine(ctx, vm); err != nil {
		return nil, fmt.Errorf("failed to create VM in harvester: %w", err)
	}

	vm.Status = types.VMStatusCreating
	s.logger.Info("created render VM", "vmID", vm.ID, "taskID", req.TaskID, "namespace", vm.Namespace)
	return vm, nil
}

// RenderTaskMessage represents a task message published to NATS
type RenderTaskMessage struct {
	TaskID string              `json:"task_id"`
	VMID   string              `json:"vm_id"`
	Job    *service.RenderJob  `json:"job"`
	UserID string              `json:"user_id"`
}

// RenderResultMessage represents a result message from workers
type RenderResultMessage struct {
	TaskID    string `json:"task_id"`
	Success   bool   `json:"success"`
	OutputURL string `json:"output_url,omitempty"`
	Error     string `json:"error,omitempty"`
	Progress  int    `json:"progress"`
}

// handleRenderResult handles render result messages from workers
func (s *Scheduler) handleRenderResult(msg *nats.Msg) {
	var result RenderResultMessage
	if err := json.Unmarshal(msg.Data, &result); err != nil {
		s.logger.Error("failed to unmarshal render result", "error", err)
		return
	}

	ctx := context.Background()

	s.logger.Info("received render result", "taskID", result.TaskID, "success", result.Success)

	if result.Success {
		// Task completed successfully
		if err := s.renderSvc.CompleteTask(ctx, result.TaskID, result.OutputURL); err != nil {
			s.logger.Error("failed to complete task", "taskID", result.TaskID, "error", err)
		}
	} else {
		// Task failed
		if err := s.renderSvc.FailTask(ctx, result.TaskID, result.Error); err != nil {
			s.logger.Error("failed to fail task", "taskID", result.TaskID, "error", err)
		}
	}

	// Clean up VM after task completion
	s.cleanupVM(ctx, result.TaskID)
}

// cleanupVM cleans up a VM after task completion and returns it to the pool for reuse
func (s *Scheduler) cleanupVM(ctx context.Context, taskID string) {
	// Get task to find VM
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		s.logger.Error("failed to get task for cleanup", "taskID", taskID, "error", err)
		return
	}

	if task.VMID == "" {
		return
	}

	// Return VM to the idle pool for reuse
	s.vmPoolMu.Lock()
	s.vmPool[task.VMID] = &types.VM{
		ID:        task.VMID,
		Name:      fmt.Sprintf("render-vm-%s", taskID),
		Status:    types.VMStatusRunning,
		Namespace: s.config.VMNamespace,
		NodeName:  task.NodeName,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.vmPoolMu.Unlock()

	s.logger.Info("returned render VM to pool", "vmID", task.VMID, "taskID", taskID)
}

// PublishProgressUpdate publishes a progress update for a task
func (s *Scheduler) PublishProgressUpdate(taskID string, progress int) error {
	update := map[string]interface{}{
		"task_id":  taskID,
		"progress": progress,
		"type":     "progress_update",
	}

	data, err := json.Marshal(update)
	if err != nil {
		return err
	}

	return s.natsConn.Publish(fmt.Sprintf("%s.progress", s.config.QueueSubject), data)
}

// GetQueueStatus gets the current queue status
func (s *Scheduler) GetQueueStatus(ctx context.Context) (*QueueStatus, error) {
	stats, err := s.repo.GetQueueStats(ctx)
	if err != nil {
		return nil, err
	}

	runningTasks, err := s.repo.ListRunningTasks(ctx)
	if err != nil {
		return nil, err
	}

	return &QueueStatus{
		Stats:        stats,
		RunningTasks: runningTasks,
		MaxSlots:     s.config.MaxConcurrentJobs,
		AvailableSlots: s.config.MaxConcurrentJobs - len(runningTasks),
	}, nil
}

// QueueStatus represents the current queue status
type QueueStatus struct {
	Stats          *domain.RenderQueueStats `json:"stats"`
	RunningTasks   []domain.RenderTask      `json:"running_tasks"`
	MaxSlots       int                      `json:"max_slots"`
	AvailableSlots int                      `json:"available_slots"`
}

// PauseQueue pauses the queue (stops accepting new tasks)
func (s *Scheduler) PauseQueue() {
	s.logger.Info("pausing render queue")
	// Implementation depends on your requirements
	// Could set a flag to stop scheduling new tasks
}

// ResumeQueue resumes the queue
func (s *Scheduler) ResumeQueue() {
	s.logger.Info("resuming render queue")
	// Resume accepting new tasks
}
