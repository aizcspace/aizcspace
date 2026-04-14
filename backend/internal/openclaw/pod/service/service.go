// Package service provides business logic for OpenClaw pod allocation
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"gaas-platform/backend/internal/openclaw/pod/repository"
	"gaas-platform/backend/internal/openclaw/pod/types"
	"github.com/google/uuid"
)

// Common errors
var (
	ErrNoAvailableNode     = errors.New("no available node")
	ErrPodNotFound         = errors.New("pod not found")
	ErrWorkspaceNotFound   = errors.New("workspace not found")
	ErrTaskNotFound        = errors.New("task not found")
	ErrInsufficientQuota   = errors.New("insufficient resource quota")
	ErrPodNotHealthy       = errors.New("pod is not healthy")
	ErrWorkspaceFull       = errors.New("workspace task queue is full")
)

// K8sManager defines Kubernetes manager interface
type K8sManager interface {
	CreatePod(pod *types.Pod, workspaces []*types.Workspace) error
	DeletePod(podID string) error
	GetPodStatus(podID string) (string, error)
	SelectNode(requirements *types.ResourceRequirements) (*Node, error)
}

// Node represents a Kubernetes node
type Node struct {
	Name      string
	IP        string
	Capacity  *types.ResourceRequirements
	Available *types.ResourceRequirements
}

// SandboxManager defines sandbox manager interface
type SandboxManager interface {
	Initialize(config *SandboxConfig) error
	CreateVolume(userID string) (*Volume, error)
	DeleteVolume(userID string) error
	Snapshot(path string) error
}

// Volume represents a sandbox volume
type Volume struct {
	Name       string
	ClaimName  string
	MountPath  string
	Size       string
}

// SandboxConfig represents sandbox configuration
type SandboxConfig struct {
	UserID     string
	BaseImage  string
	Tools      []string
	Extensions []string
}

// AIService defines AI service interface
type AIService interface {
	ExecuteTask(ctx context.Context, instanceID string, instruction string, timeoutMinutes int) error
}

// TaskQueue defines task queue interface
type TaskQueue interface {
	Enqueue(ctx context.Context, task *types.Task) error
	Dequeue(ctx context.Context, workspaceType string) (*types.Task, error)
	Size(ctx context.Context, workspaceType string) (int, error)
}

// Config represents service configuration
type Config struct {
	DefaultCPU     string
	DefaultMemory  string
	DefaultStorage string
	MaxCPU         string
	MaxMemory      string
	MaxIdleTime    time.Duration
	MaxSessionTime time.Duration
	GracePeriod    time.Duration
	PreserveSandbox bool
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		DefaultCPU:      "2",
		DefaultMemory:   "4Gi",
		DefaultStorage:  "10Gi",
		MaxCPU:          "8",
		MaxMemory:       "16Gi",
		MaxIdleTime:     30 * time.Minute,
		MaxSessionTime:  24 * time.Hour,
		GracePeriod:     5 * time.Minute,
		PreserveSandbox: true,
	}
}

// WorkspaceConfig represents workspace configuration from config
type WorkspaceConfig struct {
	Type   types.WorkspaceType
	Image  string
	Port   int
	Tools  []string
}

// PodService provides pod allocation service
type PodService struct {
	podRepo       repository.PodRepository
	workspaceRepo repository.WorkspaceRepository
	taskRepo      repository.TaskRepository
	k8sManager    K8sManager
	sandboxMgr    SandboxManager
	aiSvc         AIService
	taskQueue     TaskQueue
	config        *Config
	logger        *slog.Logger
	stopCh        chan struct{}
}

// NewPodService creates a new pod service
func NewPodService(
	podRepo repository.PodRepository,
	workspaceRepo repository.WorkspaceRepository,
	taskRepo repository.TaskRepository,
	k8sManager K8sManager,
	sandboxMgr SandboxManager,
	aiSvc AIService,
	taskQueue TaskQueue,
	config *Config,
	logger *slog.Logger,
) *PodService {
	if config == nil {
		config = DefaultConfig()
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &PodService{
		podRepo:       podRepo,
		workspaceRepo: workspaceRepo,
		taskRepo:      taskRepo,
		k8sManager:    k8sManager,
		sandboxMgr:    sandboxMgr,
		aiSvc:         aiSvc,
		taskQueue:     taskQueue,
		config:        config,
		logger:        logger,
		stopCh:        make(chan struct{}),
	}
}

// Start starts the pod service background tasks
func (s *PodService) Start() {
	go s.cleanupLoop()
	go s.schedulerLoop()
}

// Stop stops the pod service background tasks
func (s *PodService) Stop() {
	close(s.stopCh)
}

// cleanupLoop runs the cleanup loop for expired pods
func (s *PodService) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.CleanupInactivePods(context.Background())
		}
	}
}

// schedulerLoop runs the task scheduler loop
func (s *PodService) schedulerLoop() {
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

// AllocatePod allocates a pod for a user
func (s *PodService) AllocatePod(ctx context.Context, req *types.AllocateRequest) (*types.Pod, error) {
	// 1. Check if user already has an active pod
	existingPod, err := s.podRepo.GetActivePodByUserID(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	// 2. If exists and healthy, add workspaces to existing pod
	if existingPod != nil && existingPod.IsHealthy() {
		return s.addWorkspacesToPod(ctx, existingPod, req.Workspaces)
	}

	// 3. Check resource quota
	if err := s.checkResourceQuota(ctx, req.UserID, req.ResourceRequirements); err != nil {
		return nil, err
	}

	// 4. Select optimal node
	node, err := s.k8sManager.SelectNode(req.ResourceRequirements)
	if err != nil {
		return nil, ErrNoAvailableNode
	}

	// 5. Create Pod
	pod := &types.Pod{
		ID:              generatePodID(req.UserID),
		UserID:          req.UserID,
		SessionID:       req.SessionID,
		NodeName:        node.Name,
		Status:          types.PodStatusPending,
		SandboxPath:     fmt.Sprintf("/sandbox/%s", req.UserID),
		ResourceCPU:     s.getCPU(req.ResourceRequirements),
		ResourceMemory:  s.getMemory(req.ResourceRequirements),
		ResourceStorage: s.getStorage(req.ResourceRequirements),
		Health:          "unknown",
		CreatedAt:       time.Now(),
		ExpiresAt:       time.Now().Add(s.config.MaxSessionTime),
	}

	// 6. Save to database
	if err := s.podRepo.Create(ctx, pod); err != nil {
		return nil, fmt.Errorf("failed to create pod: %w", err)
	}

	// 7. Create workspaces
	workspaces := make([]*types.Workspace, 0, len(req.Workspaces))
	for _, wsType := range req.Workspaces {
		wsConfig := s.getWorkspaceConfig(types.WorkspaceType(wsType))
		workspace := &types.Workspace{
			ID:                 uuid.New().String(),
			PodID:              pod.ID,
			Type:               types.WorkspaceType(wsType),
			Status:             types.WorkspaceStatusPending,
			Image:              wsConfig.Image,
			Port:               wsConfig.Port,
			MaxConcurrentTasks: 5,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}
		workspaces = append(workspaces, workspace)
		if err := s.workspaceRepo.Create(ctx, workspace); err != nil {
			return nil, fmt.Errorf("failed to create workspace: %w", err)
		}
	}

	// 8. Setup shared sandbox
	if err := s.SetupSharedSandbox(pod, workspaces); err != nil {
		s.logger.Error("failed to setup shared sandbox", "error", err)
	}

	// 9. Async create K8s Pod
	go func() {
		if err := s.k8sManager.CreatePod(pod, workspaces); err != nil {
			s.logger.Error("failed to create k8s pod", "pod_id", pod.ID, "error", err)
			s.podRepo.UpdateStatus(context.Background(), pod.ID, types.PodStatusError)
			return
		}
		s.podRepo.UpdateStatus(context.Background(), pod.ID, types.PodStatusRunning)
		s.podRepo.UpdateHealth(context.Background(), pod.ID, "healthy")
		// Update workspace status
		for _, ws := range workspaces {
			s.workspaceRepo.UpdateStatus(context.Background(), ws.ID, types.WorkspaceStatusReady)
		}
	}()

	s.logger.Info("pod allocated",
		"pod_id", pod.ID,
		"user_id", req.UserID,
		"workspaces", len(req.Workspaces),
	)

	return pod, nil
}

// GetPodStatus gets pod status by user ID
func (s *PodService) GetPodStatus(ctx context.Context, userID string) (*types.PodStatusResponse, error) {
	pod, err := s.podRepo.GetActivePodByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if pod == nil {
		return nil, ErrPodNotFound
	}

	// Get workspace info
	workspaces, err := s.workspaceRepo.ListByPodID(ctx, pod.ID)
	if err != nil {
		return nil, err
	}

	wsInfo := make(map[string]*types.WorkspaceInfo)
	for _, ws := range workspaces {
		wsInfo[string(ws.Type)] = &types.WorkspaceInfo{
			Status: string(ws.Status),
			Tasks:  ws.TaskCount,
		}
	}

	return &types.PodStatusResponse{
		PodID:         pod.ID,
		Status:        pod.Status,
		Health:        pod.Health,
		Workspaces:    wsInfo,
		ResourceUsage: &types.ResourceUsage{
			CPUPercent:    int(pod.ResourceUsageCPU),
			MemoryPercent: int(pod.ResourceUsageMem),
			StorageUsed:   pod.StorageUsed,
		},
		LastActivity: pod.LastActivity,
	}, nil
}

// ScheduleTask schedules a task to a workspace
func (s *PodService) ScheduleTask(ctx context.Context, userID string, workspaceType string, req *types.CreateTaskRequest) (*types.Task, error) {
	// 1. Get user pod
	pod, err := s.podRepo.GetActivePodByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if pod == nil {
		return nil, ErrPodNotFound
	}

	// 2. Check if pod is healthy
	if !pod.IsHealthy() {
		return nil, ErrPodNotHealthy
	}

	// 3. Get workspace
	ws, err := s.workspaceRepo.GetByPodIDAndType(ctx, pod.ID, types.WorkspaceType(workspaceType))
	if err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, ErrWorkspaceNotFound
	}

	// 4. Check if workspace can accept tasks
	if !ws.CanAcceptTasks() {
		return nil, errors.New("workspace is not ready")
	}

	// 5. Create task
	task := &types.Task{
		ID:          uuid.New().String(),
		UserID:      userID,
		PodID:       pod.ID,
		WorkspaceID: ws.ID,
		Type:        types.TaskType(req.TaskType),
		Status:      types.TaskStatusPending,
		Instruction: req.Instruction,
		Context:     req.Context,
		Priority:    req.Priority,
		MaxRetries:  3,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 6. Check workspace capacity
	if !ws.HasCapacity() {
		// Add to task queue
		if s.taskQueue != nil {
			if err := s.taskQueue.Enqueue(ctx, task); err != nil {
				return nil, fmt.Errorf("failed to enqueue task: %w", err)
			}
		}
		// Still save to DB but with pending status
	}

	// 7. Save task
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// 8. Update workspace task count
	if ws.HasCapacity() {
		if err := s.workspaceRepo.UpdateTaskCount(ctx, ws.ID, 1); err != nil {
			s.logger.Error("failed to update task count", "error", err)
		}
		// Execute task immediately
		go s.executeTask(task)
	}

	s.logger.Info("task scheduled",
		"task_id", task.ID,
		"user_id", userID,
		"workspace", workspaceType,
	)

	return task, nil
}

// GetTask gets a task by ID
func (s *PodService) GetTask(ctx context.Context, userID, taskID string) (*types.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}
	if task.UserID != userID {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

// CancelTask cancels a task
func (s *PodService) CancelTask(ctx context.Context, userID, taskID string) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return ErrTaskNotFound
	}
	if task.UserID != userID {
		return ErrTaskNotFound
	}
	if task.IsTerminal() {
		return errors.New("task is already in terminal state")
	}
	return s.taskRepo.UpdateStatus(ctx, taskID, types.TaskStatusCancelled, "")
}

// ListTasks lists tasks for a user
func (s *PodService) ListTasks(ctx context.Context, userID string, status types.TaskStatus, page, pageSize int) ([]*types.Task, int64, error) {
	return s.taskRepo.ListByUserID(ctx, userID, status, page, pageSize)
}

// ReleasePod releases a pod
func (s *PodService) ReleasePod(ctx context.Context, userID string, req *types.ReleaseRequest) error {
	pod, err := s.podRepo.GetActivePodByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if pod == nil {
		return ErrPodNotFound
	}

	// Update status to terminating
	if err := s.podRepo.UpdateStatus(ctx, pod.ID, types.PodStatusTerminating); err != nil {
		return err
	}

	// Handle release delay
	if req.ReleaseDelay > 0 {
		time.AfterFunc(time.Duration(req.ReleaseDelay)*time.Second, func() {
			s.doReleasePod(pod.ID, req.PreserveSandbox)
		})
	} else {
		s.doReleasePod(pod.ID, req.PreserveSandbox)
	}

	return nil
}

// doReleasePod actually releases the pod
func (s *PodService) doReleasePod(podID string, preserveSandbox bool) {
	ctx := context.Background()

	// Get pod
	pod, err := s.podRepo.GetByID(ctx, podID)
	if err != nil {
		s.logger.Error("failed to get pod for release", "pod_id", podID, "error", err)
		return
	}
	if pod == nil {
		return
	}

	// Save sandbox snapshot if requested
	if preserveSandbox && s.config.PreserveSandbox {
		if err := s.sandboxMgr.Snapshot(pod.SandboxPath); err != nil {
			s.logger.Error("failed to snapshot sandbox", "error", err)
		}
	}

	// Delete K8s Pod
	if err := s.k8sManager.DeletePod(podID); err != nil {
		s.logger.Error("failed to delete k8s pod", "error", err)
	}

	// Delete sandbox volume if not preserved
	if !preserveSandbox {
		if err := s.sandboxMgr.DeleteVolume(pod.UserID); err != nil {
			s.logger.Error("failed to delete sandbox volume", "error", err)
		}
	}

	// Update status
	pod.Status = types.PodStatusTerminated
	pod.DeletedAt = &time.Time{}
	*pod.DeletedAt = time.Now()
	if err := s.podRepo.Update(ctx, pod); err != nil {
		s.logger.Error("failed to update pod status", "error", err)
	}

	s.logger.Info("pod released", "pod_id", podID)
}

// CleanupInactivePods cleans up expired pods
func (s *PodService) CleanupInactivePods(ctx context.Context) error {
	// Find expired pods
	expiredPods, err := s.podRepo.ListExpiredPods(ctx, time.Now().Add(-s.config.MaxIdleTime))
	if err != nil {
		return err
	}

	for _, pod := range expiredPods {
		// Check if there are active tasks
		tasks, err := s.taskRepo.ListByPodID(ctx, pod.ID)
		if err != nil {
			s.logger.Error("failed to list tasks", "error", err)
			continue
		}

		hasActiveTasks := false
		for _, task := range tasks {
			if task.IsRunning() {
				hasActiveTasks = true
				break
			}
		}

		// If no active tasks, release the pod
		if !hasActiveTasks {
			s.doReleasePod(pod.ID, true)
		}
	}

	return nil
}

// SetupSharedSandbox sets up shared sandbox for workspaces
func (s *PodService) SetupSharedSandbox(pod *types.Pod, workspaces []*types.Workspace) error {
	// 1. Create shared storage volume
	_, err := s.sandboxMgr.CreateVolume(pod.UserID)
	if err != nil {
		return fmt.Errorf("failed to create sandbox volume: %w", err)
	}

	// 2. Initialize sandbox environment
	sandboxConfig := &SandboxConfig{
		UserID:     pod.UserID,
		BaseImage:  "gaas/sandbox-base:latest",
		Tools:      []string{"git", "python", "node", "go"},
		Extensions: []string{},
	}

	if err := s.sandboxMgr.Initialize(sandboxConfig); err != nil {
		return fmt.Errorf("failed to initialize sandbox: %w", err)
	}

	return nil
}

// addWorkspacesToPod adds new workspaces to an existing pod
func (s *PodService) addWorkspacesToPod(ctx context.Context, pod *types.Pod, newWorkspaces []string) (*types.Pod, error) {
	// Get existing workspaces
	existingWorkspaces, err := s.workspaceRepo.ListByPodID(ctx, pod.ID)
	if err != nil {
		return nil, err
	}

	existingTypes := make(map[types.WorkspaceType]bool)
	for _, ws := range existingWorkspaces {
		existingTypes[ws.Type] = true
	}

	// Add only new workspaces
	for _, wsType := range newWorkspaces {
		if existingTypes[types.WorkspaceType(wsType)] {
			continue
		}

		wsConfig := s.getWorkspaceConfig(types.WorkspaceType(wsType))
		workspace := &types.Workspace{
			ID:                 uuid.New().String(),
			PodID:              pod.ID,
			Type:               types.WorkspaceType(wsType),
			Status:             types.WorkspaceStatusPending,
			Image:              wsConfig.Image,
			Port:               wsConfig.Port,
			MaxConcurrentTasks: 5,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}

		if err := s.workspaceRepo.Create(ctx, workspace); err != nil {
			return nil, fmt.Errorf("failed to create workspace: %w", err)
		}

		// Update existing types map
		existingTypes[types.WorkspaceType(wsType)] = true
	}

	// Update last activity
	if err := s.podRepo.UpdateLastActivity(ctx, pod.ID); err != nil {
		s.logger.Error("failed to update last activity", "error", err)
	}

	return pod, nil
}

// processPendingTasks processes pending tasks
func (s *PodService) processPendingTasks() {
	ctx := context.Background()
	tasks, err := s.taskRepo.ListPending(ctx)
	if err != nil {
		s.logger.Error("failed to list pending tasks", "error", err)
		return
	}

	for _, task := range tasks {
		// Get workspace
		ws, err := s.workspaceRepo.GetByID(ctx, task.WorkspaceID)
		if err != nil {
			s.logger.Error("failed to get workspace", "error", err)
			continue
		}
		if ws == nil {
			continue
		}

		// Check if workspace has capacity
		if ws.HasCapacity() {
			if err := s.workspaceRepo.UpdateTaskCount(ctx, ws.ID, 1); err != nil {
				s.logger.Error("failed to update task count", "error", err)
				continue
			}
			go s.executeTask(task)
		}
	}
}

// processScheduledTasks processes scheduled tasks
func (s *PodService) processScheduledTasks() {
	ctx := context.Background()
	tasks, err := s.taskRepo.ListScheduled(ctx)
	if err != nil {
		s.logger.Error("failed to list scheduled tasks", "error", err)
		return
	}

	now := time.Now()
	for _, task := range tasks {
		if task.ScheduleAt != nil && task.ScheduleAt.Before(now) {
			// Update task status to pending
			if err := s.taskRepo.UpdateStatus(ctx, task.ID, types.TaskStatusPending, ""); err != nil {
				s.logger.Error("failed to update task status", "error", err)
			}
		}
	}
}

// executeTask executes a task
func (s *PodService) executeTask(task *types.Task) {
	ctx := context.Background()

	// Update task status to running
	now := time.Now()
	task.Status = types.TaskStatusRunning
	task.StartedAt = &now
	if err := s.taskRepo.Update(ctx, task); err != nil {
		s.logger.Error("failed to update task status", "error", err)
		return
	}

	// Update last activity
	if err := s.podRepo.UpdateLastActivity(ctx, task.PodID); err != nil {
		s.logger.Error("failed to update last activity", "error", err)
	}

	// Execute task based on type
	var err error
	switch task.Type {
	case types.TaskTypeCodeGeneration, types.TaskTypeCodeReview:
		err = s.executeDevTask(ctx, task)
	case types.TaskTypeDataAnalysis, types.TaskTypeAutoTrade:
		err = s.executeFinanceTask(ctx, task)
	case types.TaskTypeVideoEdit:
		err = s.executeVideoTask(ctx, task)
	case types.TaskTypeAutoPublish, types.TaskTypeAutoFollow, types.TaskTypeAutoLike,
		types.TaskTypeAutoComment, types.TaskTypeAutoReply, types.TaskTypeDataCollect:
		err = s.executeEcommerceTask(ctx, task)
	case types.TaskTypeAIOperation:
		err = s.executeAITask(ctx, task)
	default:
		err = fmt.Errorf("unknown task type: %s", task.Type)
	}

	// Update task status
	completedAt := time.Now()
	task.CompletedAt = &completedAt
	task.UpdatedAt = completedAt

	if err != nil {
		task.RetryCount++
		if task.CanRetry() {
			task.Status = types.TaskStatusPending
		} else {
			task.Status = types.TaskStatusFailed
			task.Error = err.Error()
		}
	} else {
		task.Status = types.TaskStatusCompleted
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		s.logger.Error("failed to update task status", "error", err)
	}

	// Decrement workspace task count
	if task.Status == types.TaskStatusCompleted || task.Status == types.TaskStatusFailed {
		if err := s.workspaceRepo.UpdateTaskCount(ctx, task.WorkspaceID, -1); err != nil {
			s.logger.Error("failed to decrement task count", "error", err)
		}
	}
}

// executeDevTask executes development task
func (s *PodService) executeDevTask(ctx context.Context, task *types.Task) error {
	s.logger.Info("executing dev task", "task_id", task.ID, "instruction", task.Instruction)

	if s.aiSvc != nil {
		ws, err := s.workspaceRepo.GetByID(ctx, task.WorkspaceID)
		if err != nil {
			return err
		}
		if ws == nil {
			return ErrWorkspaceNotFound
		}
		return s.aiSvc.ExecuteTask(ctx, ws.ID, task.Instruction, 10)
	}

	task.Result = types.JSONB{
		"status":  "completed",
		"output":  "Dev task executed (AI service not configured)",
		"task_id": task.ID,
	}
	return nil
}

// executeFinanceTask executes finance task
func (s *PodService) executeFinanceTask(ctx context.Context, task *types.Task) error {
	s.logger.Info("executing finance task", "task_id", task.ID, "instruction", task.Instruction)

	if s.aiSvc != nil {
		ws, err := s.workspaceRepo.GetByID(ctx, task.WorkspaceID)
		if err != nil {
			return err
		}
		if ws == nil {
			return ErrWorkspaceNotFound
		}
		return s.aiSvc.ExecuteTask(ctx, ws.ID, task.Instruction, 10)
	}

	task.Result = types.JSONB{
		"status":  "completed",
		"output":  "Finance task executed (AI service not configured)",
		"task_id": task.ID,
	}
	return nil
}

// executeVideoTask executes video task
func (s *PodService) executeVideoTask(ctx context.Context, task *types.Task) error {
	s.logger.Info("executing video task", "task_id", task.ID, "instruction", task.Instruction)

	if s.aiSvc != nil {
		ws, err := s.workspaceRepo.GetByID(ctx, task.WorkspaceID)
		if err != nil {
			return err
		}
		if ws == nil {
			return ErrWorkspaceNotFound
		}
		return s.aiSvc.ExecuteTask(ctx, ws.ID, task.Instruction, 10)
	}

	task.Result = types.JSONB{
		"status":  "completed",
		"output":  "Video task executed (AI service not configured)",
		"task_id": task.ID,
	}
	return nil
}

// executeEcommerceTask executes ecommerce/marketing task
func (s *PodService) executeEcommerceTask(ctx context.Context, task *types.Task) error {
	s.logger.Info("executing ecommerce task", "task_id", task.ID, "instruction", task.Instruction)

	if s.aiSvc != nil {
		ws, err := s.workspaceRepo.GetByID(ctx, task.WorkspaceID)
		if err != nil {
			return err
		}
		if ws == nil {
			return ErrWorkspaceNotFound
		}
		return s.aiSvc.ExecuteTask(ctx, ws.ID, task.Instruction, 10)
	}

	task.Result = types.JSONB{
		"status":  "completed",
		"output":  "Ecommerce task executed (AI service not configured)",
		"task_id": task.ID,
	}
	return nil
}

// executeAITask executes AI operation task
func (s *PodService) executeAITask(ctx context.Context, task *types.Task) error {
	s.logger.Info("executing AI task", "task_id", task.ID, "instruction", task.Instruction)

	if s.aiSvc != nil {
		// Get workspace endpoint for AI execution
		ws, err := s.workspaceRepo.GetByID(ctx, task.WorkspaceID)
		if err != nil {
			return err
		}
		if ws == nil {
			return ErrWorkspaceNotFound
		}

		return s.aiSvc.ExecuteTask(ctx, ws.ID, task.Instruction, 10)
	}

	return nil
}

// Helper functions

func (s *PodService) checkResourceQuota(ctx context.Context, userID string, req *types.ResourceRequirements) error {
	// 1. Check active pod quota: 1 active pod per user
	existing, err := s.podRepo.GetActivePodByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if existing != nil {
		return ErrInsufficientQuota
	}

	// 2. Check per-pod resource limits
	cpu := s.getCPU(req)
	memory := s.getMemory(req)

	if err := checkCPULimit(cpu, s.config.MaxCPU); err != nil {
		return err
	}
	if err := checkMemoryLimit(memory, s.config.MaxMemory); err != nil {
		return err
	}

	return nil
}

func checkCPULimit(requested, max string) error {
	reqVal, err := strconv.ParseFloat(strings.TrimSpace(requested), 64)
	if err != nil {
		return fmt.Errorf("invalid CPU format: %w", err)
	}
	maxVal, err := strconv.ParseFloat(strings.TrimSpace(max), 64)
	if err != nil {
		return fmt.Errorf("invalid max CPU format: %w", err)
	}
	if reqVal > maxVal {
		return ErrInsufficientQuota
	}
	return nil
}

func checkMemoryLimit(requested, max string) error {
	reqVal, err := parseMemoryToMi(requested)
	if err != nil {
		return fmt.Errorf("invalid memory format: %w", err)
	}
	maxVal, err := parseMemoryToMi(max)
	if err != nil {
		return fmt.Errorf("invalid max memory format: %w", err)
	}
	if reqVal > maxVal {
		return ErrInsufficientQuota
	}
	return nil
}

func parseMemoryToMi(val string) (float64, error) {
	val = strings.ToLower(strings.TrimSpace(val))
	if val == "" {
		return 0, nil
	}

	var multiplier float64 = 1
	switch {
	case strings.HasSuffix(val, "gi"):
		multiplier = 1024
		val = strings.TrimSuffix(val, "gi")
	case strings.HasSuffix(val, "mi"):
		multiplier = 1
		val = strings.TrimSuffix(val, "mi")
	case strings.HasSuffix(val, "ki"):
		multiplier = 1.0 / 1024
		val = strings.TrimSuffix(val, "ki")
	case strings.HasSuffix(val, "g"):
		multiplier = 1000 * 1000 * 1000 / (1024 * 1024)
		val = strings.TrimSuffix(val, "g")
	case strings.HasSuffix(val, "m"):
		multiplier = 1000 * 1000 / (1024 * 1024)
		val = strings.TrimSuffix(val, "m")
	case strings.HasSuffix(val, "k"):
		multiplier = 1000.0 / (1024 * 1024)
		val = strings.TrimSuffix(val, "k")
	}

	num, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	if err != nil {
		return 0, err
	}
	return num * multiplier, nil
}

func (s *PodService) getCPU(req *types.ResourceRequirements) string {
	if req != nil && req.CPU != "" {
		return req.CPU
	}
	return s.config.DefaultCPU
}

func (s *PodService) getMemory(req *types.ResourceRequirements) string {
	if req != nil && req.Memory != "" {
		return req.Memory
	}
	return s.config.DefaultMemory
}

func (s *PodService) getStorage(req *types.ResourceRequirements) string {
	if req != nil && req.Storage != "" {
		return req.Storage
	}
	return s.config.DefaultStorage
}

func (s *PodService) getWorkspaceConfig(wsType types.WorkspaceType) WorkspaceConfig {
	configs := map[types.WorkspaceType]WorkspaceConfig{
		types.WorkspaceTypeDev: {
			Type:  types.WorkspaceTypeDev,
			Image: "gaas/dev-workspace:latest",
			Port:  8081,
			Tools: []string{"vscode", "terminal", "git"},
		},
		types.WorkspaceTypeFinance: {
			Type:  types.WorkspaceTypeFinance,
			Image: "gaas/finance-workspace:latest",
			Port:  8082,
			Tools: []string{"jupyter", "pandas", "numpy"},
		},
		types.WorkspaceTypeVideo: {
			Type:  types.WorkspaceTypeVideo,
			Image: "gaas/video-workspace:latest",
			Port:  8083,
			Tools: []string{"ffmpeg", "opencv", "timeline"},
		},
		types.WorkspaceTypeEcommerce: {
			Type:  types.WorkspaceTypeEcommerce,
			Image: "gaas/ecommerce-workspace:latest",
			Port:  8084,
			Tools: []string{"product-manager", "order-system"},
		},
		types.WorkspaceTypeMarketing: {
			Type:  types.WorkspaceTypeMarketing,
			Image: "gaas/marketing-workspace:latest",
			Port:  8085,
			Tools: []string{"analytics", "scheduler"},
		},
	}

	if config, ok := configs[wsType]; ok {
		return config
	}

	// Default to dev workspace
	return configs[types.WorkspaceTypeDev]
}

func generatePodID(userID string) string {
	return fmt.Sprintf("pod_%s_%s", userID, uuid.New().String()[:8])
}

// mustMarshalJSON marshals a JSONB map to bytes
func mustMarshalJSON(v types.JSONB) []byte {
	if v == nil {
		return []byte("{}")
	}
	data, _ := json.Marshal(v)
	return data
}
