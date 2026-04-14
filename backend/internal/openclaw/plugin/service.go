// Package plugin provides OpenClaw unified plugin service implementation
package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/openclaw/memory"
)

// Common errors
var (
	ErrPluginNotFound     = errors.New("plugin not found")
	ErrPluginExists       = errors.New("plugin already exists")
	ErrPluginDisconnected = errors.New("plugin disconnected")
	ErrTaskNotFound       = errors.New("task not found")
	ErrNoAvailablePlugin  = errors.New("no available plugin for task")
	ErrInvalidRole        = errors.New("invalid plugin role")
)

// Service implements PluginService interface
type Service struct {
	db          *gorm.DB
	plugins     map[string]*OpenClawPlugin
	tasks       map[string]*Task
	mu          sync.RWMutex
	taskQueue   chan *Task
	stopCh      chan struct{}
	logger      *slog.Logger
	memoryDB    *memory.Service
}

// NewService creates a new plugin service
func NewService(db *gorm.DB, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	s := &Service{
		db:        db,
		plugins:   make(map[string]*OpenClawPlugin),
		tasks:     make(map[string]*Task),
		taskQueue: make(chan *Task, 1000),
		stopCh:    make(chan struct{}),
		logger:    logger,
		memoryDB:  memory.NewService(db),
	}

	// Auto-migrate memory tables
	s.memoryDB.AutoMigrate()

	// Start background workers
	go s.taskDistributor()
	go s.heartbeatMonitor()

	return s
}

// Close stops the service
func (s *Service) Close() error {
	close(s.stopCh)
	return nil
}

// Register registers a new OpenClaw plugin
func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*OpenClawPlugin, error) {
	if req.Role == "" {
		req.Role = RoleWorker
	}

	if req.Config.HeartbeatInterval == 0 {
		req.Config.HeartbeatInterval = 30
	}

	// Convert struct types to JSONB for database storage
	capabilitiesJSON, _ := json.Marshal(req.Capabilities)
	resourcesJSON, _ := json.Marshal(req.Resources)
	configJSON, _ := json.Marshal(req.Config)
	statsJSON, _ := json.Marshal(PluginStats{})

	plugin := &OpenClawPlugin{
		ID:            uuid.New().String(),
		Name:          req.Name,
		UserID:        req.UserID,
		Role:          req.Role,
		Status:        StatusDisconnected,
		Version:       req.Version,
		Endpoint:      req.Endpoint,
		Capabilities:  JSONB{},
		Resources:     JSONB{},
		Config:        JSONB{},
		Stats:         JSONB{},
		LastHeartbeat: time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Unmarshal JSON into JSONB fields
	json.Unmarshal(capabilitiesJSON, &plugin.Capabilities)
	json.Unmarshal(resourcesJSON, &plugin.Resources)
	json.Unmarshal(configJSON, &plugin.Config)
	json.Unmarshal(statsJSON, &plugin.Stats)

	// Save to database
	if err := s.db.WithContext(ctx).Create(plugin).Error; err != nil {
		return nil, fmt.Errorf("failed to create plugin: %w", err)
	}

	s.mu.Lock()
	s.plugins[plugin.ID] = plugin
	s.mu.Unlock()

	s.logger.Info("plugin registered",
		"plugin_id", plugin.ID,
		"name", plugin.Name,
		"user_id", plugin.UserID,
		"role", plugin.Role,
	)

	return plugin, nil
}

// Unregister removes a plugin
func (s *Service) Unregister(ctx context.Context, pluginID string) error {
	s.mu.Lock()
	if plugin, exists := s.plugins[pluginID]; exists {
		plugin.Status = StatusDisconnected
		now := time.Now()
		plugin.DisconnectedAt = &now
	}
	delete(s.plugins, pluginID)
	s.mu.Unlock()

	// Update database
	if err := s.db.WithContext(ctx).Delete(&OpenClawPlugin{}, "id = ?", pluginID).Error; err != nil {
		return fmt.Errorf("failed to delete plugin: %w", err)
	}

	s.logger.Info("plugin unregistered", "plugin_id", pluginID)
	return nil
}

// GetPlugin gets a plugin by ID
func (s *Service) GetPlugin(ctx context.Context, pluginID string) (*OpenClawPlugin, error) {
	s.mu.RLock()
	if plugin, exists := s.plugins[pluginID]; exists {
		s.mu.RUnlock()
		return plugin, nil
	}
	s.mu.RUnlock()

	// Try database
	var plugin OpenClawPlugin
	if err := s.db.WithContext(ctx).First(&plugin, "id = ?", pluginID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPluginNotFound
		}
		return nil, err
	}

	return &plugin, nil
}

// ListPlugins lists plugins with filter
func (s *Service) ListPlugins(ctx context.Context, filter *PluginFilter) ([]*OpenClawPlugin, error) {
	if filter == nil {
		filter = &PluginFilter{Page: 1, PageSize: 20}
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}

	query := s.db.WithContext(ctx).Model(&OpenClawPlugin{})

	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Role != "" {
		query = query.Where("role = ?", filter.Role)
	}

	var plugins []*OpenClawPlugin
	offset := (filter.Page - 1) * filter.PageSize
	if err := query.Offset(offset).Limit(filter.PageSize).Find(&plugins).Error; err != nil {
		return nil, err
	}

	return plugins, nil
}

// Connect marks a plugin as connected
func (s *Service) Connect(ctx context.Context, pluginID string) error {
	s.mu.Lock()
	plugin, exists := s.plugins[pluginID]
	if !exists {
		s.mu.Unlock()
		return ErrPluginNotFound
	}

	now := time.Now()
	plugin.Status = StatusConnected
	plugin.ConnectedAt = &now
	plugin.LastHeartbeat = now
	s.mu.Unlock()

	// Update database
	if err := s.db.WithContext(ctx).Model(&OpenClawPlugin{}).
		Where("id = ?", pluginID).
		Updates(map[string]interface{}{
			"status":           StatusConnected,
			"connected_at":     now,
			"last_heartbeat":   now,
			"disconnected_at":  nil,
		}).Error; err != nil {
		return err
	}

	s.logger.Info("plugin connected", "plugin_id", pluginID)
	return nil
}

// Disconnect marks a plugin as disconnected
func (s *Service) Disconnect(ctx context.Context, pluginID string, reason string) error {
	s.mu.Lock()
	plugin, exists := s.plugins[pluginID]
	if !exists {
		s.mu.Unlock()
		return ErrPluginNotFound
	}

	now := time.Now()
	plugin.Status = StatusDisconnected
	plugin.DisconnectedAt = &now
	s.mu.Unlock()

	// Update database
	if err := s.db.WithContext(ctx).Model(&OpenClawPlugin{}).
		Where("id = ?", pluginID).
		Updates(map[string]interface{}{
			"status":          StatusDisconnected,
			"disconnected_at": now,
		}).Error; err != nil {
		return err
	}

	s.logger.Info("plugin disconnected",
		"plugin_id", pluginID,
		"reason", reason,
	)

	// Reassign pending tasks
	go s.reassignTasks(pluginID)

	return nil
}

// Heartbeat updates plugin status
func (s *Service) Heartbeat(ctx context.Context, pluginID string, status *PluginStatusReport) error {
	s.mu.Lock()
	plugin, exists := s.plugins[pluginID]
	if !exists {
		s.mu.Unlock()
		return ErrPluginNotFound
	}

	plugin.Status = status.Status
	plugin.LastHeartbeat = time.Now()

	// Update Stats from status report
	if plugin.Stats == nil {
		plugin.Stats = JSONB{}
	}
	plugin.Stats["active_tasks"] = status.ActiveTasks
	plugin.Stats["queued_tasks"] = status.QueuedTasks

	// Update other stats from status report
	plugin.Stats["total_tasks"] = status.Stats.TotalTasks
	plugin.Stats["completed_tasks"] = status.Stats.CompletedTasks
	plugin.Stats["failed_tasks"] = status.Stats.FailedTasks
	plugin.Stats["success_rate"] = status.Stats.SuccessRate
	plugin.Stats["uptime_seconds"] = status.Stats.UptimeSeconds
	plugin.Stats["avg_task_duration_ms"] = status.Stats.AvgTaskDuration

	s.mu.Unlock()

	// Update database
	statsJSON, _ := json.Marshal(plugin.Stats)
	if err := s.db.WithContext(ctx).Model(&OpenClawPlugin{}).
		Where("id = ?", pluginID).
		Updates(map[string]interface{}{
			"status":         string(status.Status),
			"last_heartbeat": time.Now(),
			"stats":          statsJSON,
		}).Error; err != nil {
		return err
	}

	return nil
}

// SubmitTask submits a new task
func (s *Service) SubmitTask(ctx context.Context, req *SubmitTaskRequest) (*Task, error) {
	timeout := req.Timeout
	if timeout == 0 {
		timeout = 300 // default 5 minutes
	}

	timeoutAt := time.Now().Add(time.Duration(timeout) * time.Second)

	// Convert payload to JSONB
	payloadJSONB := JSONB{}
	if req.Payload != nil {
		payloadBytes, _ := json.Marshal(req.Payload)
		json.Unmarshal(payloadBytes, &payloadJSONB)
	}

	task := &Task{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		Type:      req.Type,
		Status:    TaskStatusPending,
		Priority:  req.Priority,
		Payload:   payloadJSONB,
		TimeoutAt: &timeoutAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save to database
	if err := s.db.WithContext(ctx).Create(task).Error; err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	s.mu.Lock()
	s.tasks[task.ID] = task
	s.mu.Unlock()

	// Add to task queue
	select {
	case s.taskQueue <- task:
		s.logger.Info("task submitted",
			"task_id", task.ID,
			"type", task.Type,
			"user_id", task.UserID,
		)
	default:
		return nil, errors.New("task queue is full")
	}

	return task, nil
}

// GetTask gets a task by ID
func (s *Service) GetTask(ctx context.Context, taskID string) (*Task, error) {
	s.mu.RLock()
	if task, exists := s.tasks[taskID]; exists {
		s.mu.RUnlock()
		return task, nil
	}
	s.mu.RUnlock()

	// Try database
	var task Task
	if err := s.db.WithContext(ctx).First(&task, "id = ?", taskID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	return &task, nil
}

// CancelTask cancels a task
func (s *Service) CancelTask(ctx context.Context, taskID string) error {
	s.mu.Lock()
	task, exists := s.tasks[taskID]
	if !exists {
		s.mu.Unlock()
		return ErrTaskNotFound
	}

	if task.Status == TaskStatusCompleted || task.Status == TaskStatusFailed {
		s.mu.Unlock()
		return errors.New("cannot cancel completed or failed task")
	}

	task.Status = TaskStatusCancelled
	task.UpdatedAt = time.Now()
	s.mu.Unlock()

	// Update database
	if err := s.db.WithContext(ctx).Model(&Task{}).
		Where("id = ?", taskID).
		Updates(map[string]interface{}{
			"status":     TaskStatusCancelled,
			"updated_at": time.Now(),
		}).Error; err != nil {
		return err
	}

	s.logger.Info("task cancelled", "task_id", taskID)
	return nil
}

// SubmitTaskResult updates a task with its execution result
func (s *Service) SubmitTaskResult(ctx context.Context, taskID string, result *TaskResultSubmission) error {
	s.mu.Lock()
	task, exists := s.tasks[taskID]
	if !exists {
		s.mu.Unlock()
		// Try loading from DB
		var dbTask Task
		if err := s.db.WithContext(ctx).First(&dbTask, "id = ?", taskID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrTaskNotFound
			}
			return err
		}
		task = &dbTask
		s.tasks[taskID] = task
		s.mu.Lock()
	}

	now := time.Now()
	if result.Success {
		task.Status = TaskStatusCompleted
	} else {
		task.Status = TaskStatusFailed
		task.ErrorMessage = result.ErrorMessage
	}

	resultJSON := JSONB{}
	if result.Data != nil {
		for k, v := range result.Data {
			resultJSON[k] = v
		}
	}
	if result.Output != "" {
		resultJSON["output"] = result.Output
	}
	if result.Metrics.DurationMs > 0 {
		resultJSON["duration_ms"] = result.Metrics.DurationMs
	}
	if result.Metrics.TokensUsed > 0 {
		resultJSON["tokens_used"] = result.Metrics.TokensUsed
	}
	if result.Metrics.MemoryPeakMB > 0 {
		resultJSON["memory_peak_mb"] = result.Metrics.MemoryPeakMB
	}
	if result.Metrics.CPUTimeMs > 0 {
		resultJSON["cpu_time_ms"] = result.Metrics.CPUTimeMs
	}
	task.Result = resultJSON
	task.CompletedAt = &now
	task.UpdatedAt = now
	s.mu.Unlock()

	updates := map[string]interface{}{
		"status":       task.Status,
		"result":       task.Result,
		"error_message": task.ErrorMessage,
		"completed_at": task.CompletedAt,
		"updated_at":   task.UpdatedAt,
	}
	if err := s.db.WithContext(ctx).Model(&Task{}).Where("id = ?", taskID).Updates(updates).Error; err != nil {
		return err
	}

	s.logger.Info("task result submitted", "task_id", taskID, "status", task.Status)
	return nil
}

// ListTasks lists tasks with filter
func (s *Service) ListTasks(ctx context.Context, filter *TaskFilter) ([]*Task, error) {
	if filter == nil {
		filter = &TaskFilter{Page: 1, PageSize: 20}
	}
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}

	query := s.db.WithContext(ctx).Model(&Task{})

	if filter.PluginID != "" {
		query = query.Where("plugin_id = ?", filter.PluginID)
	}
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	var tasks []*Task
	offset := (filter.Page - 1) * filter.PageSize
	if err := query.Offset(offset).Limit(filter.PageSize).Find(&tasks).Error; err != nil {
		return nil, err
	}

	return tasks, nil
}

// SelectBestPlugin selects the best plugin for a task
func (s *Service) SelectBestPlugin(ctx context.Context, taskType TaskType, requirements *TaskRequirements) (*OpenClawPlugin, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var candidates []*OpenClawPlugin

	for _, plugin := range s.plugins {
		// Check status
		if plugin.Status != StatusConnected {
			continue
		}

		// Check role
		if plugin.Role != RoleWorker && plugin.Role != RoleHybrid {
			continue
		}

		// Check capacity
		maxParallelTasks := 0
		if maxTasks, ok := plugin.Capabilities["max_parallel_tasks"].(float64); ok {
			maxParallelTasks = int(maxTasks)
		}
		activeTasks := 0
		if at, ok := plugin.Stats["active_tasks"].(float64); ok {
			activeTasks = int(at)
		}
		if activeTasks >= maxParallelTasks {
			continue
		}

		// Check requirements
		if requirements != nil && !s.meetsRequirements(plugin, requirements) {
			continue
		}

		candidates = append(candidates, plugin)
	}

	if len(candidates) == 0 {
		return nil, ErrNoAvailablePlugin
	}

	// Score candidates and select best
	best := s.scoreAndSelect(candidates)
	return best, nil
}

// DistributeTask distributes a task to a plugin
func (s *Service) DistributeTask(ctx context.Context, task *Task) (*OpenClawPlugin, error) {
	plugin, err := s.SelectBestPlugin(ctx, task.Type, nil)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	task.PluginID = plugin.ID
	task.Status = TaskStatusAssigned
	task.UpdatedAt = time.Now()
	s.mu.Unlock()

	// Update database
	if err := s.db.WithContext(ctx).Model(&Task{}).
		Where("id = ?", task.ID).
		Updates(map[string]interface{}{
			"plugin_id":  plugin.ID,
			"status":     TaskStatusAssigned,
			"updated_at": time.Now(),
		}).Error; err != nil {
		return nil, err
	}

	s.logger.Info("task distributed",
		"task_id", task.ID,
		"plugin_id", plugin.ID,
	)

	return plugin, nil
}

// taskDistributor distributes tasks to available plugins
func (s *Service) taskDistributor() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case task := <-s.taskQueue:
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			_, err := s.DistributeTask(ctx, task)
			cancel()

			if err != nil {
				s.logger.Error("failed to distribute task",
					"task_id", task.ID,
					"error", err,
				)
				// Re-queue after delay
				go func(t *Task) {
					time.Sleep(10 * time.Second)
					select {
					case s.taskQueue <- t:
					default:
					}
				}(task)
			}
		case <-ticker.C:
			// Process pending tasks in database
			s.processPendingTasks()
		}
	}
}

// heartbeatMonitor monitors plugin heartbeats
func (s *Service) heartbeatMonitor() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkHeartbeats()
		}
	}
}

// checkHeartbeats checks for disconnected plugins
func (s *Service) checkHeartbeats() {
	s.mu.Lock()
	defer s.mu.Unlock()

	threshold := time.Now().Add(-2 * time.Minute)

	for id, plugin := range s.plugins {
		if plugin.Status == StatusConnected && plugin.LastHeartbeat.Before(threshold) {
			plugin.Status = StatusDisconnected
			now := time.Now()
			plugin.DisconnectedAt = &now

			s.logger.Warn("plugin heartbeat timeout",
				"plugin_id", id,
				"last_heartbeat", plugin.LastHeartbeat,
			)

			// Update database
			go func(pid string) {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				s.db.WithContext(ctx).Model(&OpenClawPlugin{}).
					Where("id = ?", pid).
					Updates(map[string]interface{}{
						"status":          StatusDisconnected,
						"disconnected_at": time.Now(),
					})
			}(id)

			// Reassign tasks
			go s.reassignTasks(id)
		}
	}
}

// processPendingTasks processes pending tasks from database
func (s *Service) processPendingTasks() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var pendingTasks []*Task
	if err := s.db.WithContext(ctx).
		Where("status = ?", TaskStatusPending).
		Limit(100).
		Find(&pendingTasks).Error; err != nil {
		s.logger.Error("failed to fetch pending tasks", "error", err)
		return
	}

	for _, task := range pendingTasks {
		select {
		case s.taskQueue <- task:
			s.mu.Lock()
			s.tasks[task.ID] = task
			s.mu.Unlock()
		default:
			return // Queue is full
		}
	}
}

// reassignTasks reassigns tasks from a disconnected plugin
func (s *Service) reassignTasks(pluginID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var tasks []*Task
	if err := s.db.WithContext(ctx).
		Where("plugin_id = ? AND status IN (?, ?)", pluginID, TaskStatusAssigned, TaskStatusRunning).
		Find(&tasks).Error; err != nil {
		s.logger.Error("failed to fetch tasks for reassignment", "error", err)
		return
	}

	for _, task := range tasks {
		s.mu.Lock()
		task.PluginID = ""
		task.Status = TaskStatusPending
		task.UpdatedAt = time.Now()
		s.mu.Unlock()

		// Update database
		s.db.WithContext(ctx).Model(&Task{}).
			Where("id = ?", task.ID).
			Updates(map[string]interface{}{
				"plugin_id":  "",
				"status":     TaskStatusPending,
				"updated_at": time.Now(),
			})

		// Re-queue
		select {
		case s.taskQueue <- task:
		default:
		}
	}
}

// meetsRequirements checks if plugin meets task requirements
func (s *Service) meetsRequirements(plugin *OpenClawPlugin, req *TaskRequirements) bool {
	// Check GPU requirement
	if req.RequiredGPU {
		gpu := ""
		if g, ok := plugin.Resources["gpu"].(string); ok {
			gpu = g
		}
		if gpu == "" {
			return false
		}
	}

	// Check required skills
	if len(req.RequiredSkills) > 0 {
		hasSkills := true
		skills := []string{}
		if s, ok := plugin.Capabilities["skills"].([]interface{}); ok {
			for _, skill := range s {
				if str, ok := skill.(string); ok {
					skills = append(skills, str)
				}
			}
		}
		for _, skill := range req.RequiredSkills {
			found := false
			for _, ps := range skills {
				if ps == skill {
					found = true
					break
				}
			}
			if !found {
				hasSkills = false
				break
			}
		}
		if !hasSkills {
			return false
		}
	}

	return true
}

// scoreAndSelect scores candidates and selects the best one
func (s *Service) scoreAndSelect(candidates []*OpenClawPlugin) *OpenClawPlugin {
	type scoredPlugin struct {
		plugin *OpenClawPlugin
		score  float64
	}

	scored := make([]scoredPlugin, 0, len(candidates))

	for _, p := range candidates {
		score := 0.0

		// Priority bonus
		priority := 0
		if pr, ok := p.Config["priority"].(float64); ok {
			priority = int(pr)
		}
		score += float64(priority) * 10

		// Available capacity bonus
		maxParallelTasks := 0
		if mpt, ok := p.Capabilities["max_parallel_tasks"].(float64); ok {
			maxParallelTasks = int(mpt)
		}
		activeTasks := 0
		if at, ok := p.Stats["active_tasks"].(float64); ok {
			activeTasks = int(at)
		}
		capacity := maxParallelTasks - activeTasks
		score += float64(capacity) * 5

		// Success rate bonus
		totalTasks := int64(0)
		if tt, ok := p.Stats["total_tasks"].(float64); ok {
			totalTasks = int64(tt)
		}
		successRate := 0.0
		if sr, ok := p.Stats["success_rate"].(float64); ok {
			successRate = sr
		}
		if totalTasks > 0 {
			score += successRate * 10
		}

		// Random factor for load balancing
		score += rand.Float64() * 5

		scored = append(scored, scoredPlugin{plugin: p, score: score})
	}

	// Sort by score descending
	for i := 0; i < len(scored)-1; i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].score > scored[i].score {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	return scored[0].plugin
}

// Memory management methods - delegate to memory service

// StoreMemory stores a memory entry
func (s *Service) StoreMemory(ctx context.Context, userID, source, sourceID, memType, key, value string) error {
	_, err := s.memoryDB.Store(ctx, userID, source, sourceID, memory.MemoryType(memType), key, value)
	return err
}

// GetMemory retrieves a memory entry
func (s *Service) GetMemory(ctx context.Context, userID, key string) (interface{}, error) {
	// Search across all sources for this user and key
	memories, err := s.memoryDB.ListAll(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, m := range memories {
		if m.Key == key {
			return m, nil
		}
	}
	return nil, errors.New("memory not found")
}

// ListMemory lists all memories for user
func (s *Service) ListMemory(ctx context.Context, userID string) ([]interface{}, error) {
	memories, err := s.memoryDB.ListAll(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]interface{}, len(memories))
	for i, m := range memories {
		result[i] = m
	}
	return result, nil
}

// DeleteMemory deletes a memory entry
func (s *Service) DeleteMemory(ctx context.Context, userID, key string) error {
	memories, err := s.memoryDB.ListAll(ctx, userID)
	if err != nil {
		return err
	}
	for _, m := range memories {
		if m.Key == key {
			return s.memoryDB.Delete(ctx, m.ID)
		}
	}
	return errors.New("memory not found")
}

// SyncMemoryToOpenClaw syncs all memories to OpenClaw format
func (s *Service) SyncMemoryToOpenClaw(ctx context.Context, userID string) (map[string]interface{}, error) {
	return s.memoryDB.SyncToOpenClaw(ctx, userID)
}

// Session management

// StartSession starts a new session
func (s *Service) StartSession(ctx context.Context, userID, source, sourceID string) (string, error) {
	sessionID := uuid.New().String()
	// Store session start in memory
	_, err := s.memoryDB.Store(ctx, userID, source, sourceID, memory.MemoryTypeSession, "session_start", sessionID)
	return sessionID, err
}

// EndSession ends a session
func (s *Service) EndSession(ctx context.Context, sessionID string) error {
	// Session cleanup would be handled by garbage collection
	return nil
}

// GetSessionContext retrieves session context for OpenClaw
func (s *Service) GetSessionContext(ctx context.Context, sessionID string) (map[string]interface{}, error) {
	// Retrieve session context from memory
	return map[string]interface{}{
		"session_id": sessionID,
		"context":    nil,
	}, nil
}
