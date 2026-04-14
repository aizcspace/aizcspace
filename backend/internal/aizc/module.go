// Package aizc provides AIZC (AI Zero Code) module for GAAS Platform
//
// This module integrates with AIZC Pods running in Kubernetes to provide:
// - AI model training and inference
// - Agent orchestration and coordination
// - CLI routing (Claude, Gemini, OpenAI, etc.)
// - Knowledge base management (RAG)
// - Automatic learning and strategy optimization
//
// Architecture:
// - Pod Manager: Manages K8S Pod lifecycle for each user
// - AIZC Client: Communicates with AIZC Pods via HTTP/gRPC
// - Learning Engine: Collects feedback and optimizes strategies
// - Fine-tuning Service: Manages model fine-tuning jobs
//
// Example usage:
//
//	module := aizc.NewModule(db)
//	module.RegisterRoutes(router)
//
//	// Execute a task
//	resp, err := module.ExecuteTask(ctx, userID, workspaceID, &types.TaskRequest{
//	    Type:        types.TaskTypeInference,
//	    Description: "Generate code for a REST API",
//	})
package aizc

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/aizc/api"
	"gaas-platform/backend/internal/aizc/client"
	"gaas-platform/backend/internal/aizc/daemon"
	"gaas-platform/backend/internal/aizc/learning"
	"gaas-platform/backend/internal/aizc/model"
	"gaas-platform/backend/internal/aizc/pod"
	"gaas-platform/backend/internal/aizc/session"
	"gaas-platform/backend/internal/aizc/stream"
	"gaas-platform/backend/internal/aizc/task"
	"gaas-platform/backend/internal/aizc/types"
	"gaas-platform/backend/internal/insights"
	"gaas-platform/backend/internal/project"
	"gaas-platform/backend/internal/realtime"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the AIZC module
type Module struct {
	db                *gorm.DB
	podManager        *pod.Manager
	aizcClient        *client.Client
	streamClient      *client.StreamClient
	healthChecker     *client.HealthChecker
	feedbackCollector *learning.FeedbackCollector
	strategyEngine    *learning.StrategyEngine
	fineTuneService   *learning.FineTuneService
	insightsEngine    *insights.Engine
	monitor           *pod.Monitor
	stateManager      *pod.StateManager
	taskQueue         task.Queue
	daemonRegistry    daemon.Registry
	sessionManager    session.Manager
	streamReporter    stream.Reporter
}

// NewModule creates a new AIZC module
func NewModule(db *gorm.DB, hub *realtime.Hub) (*Module, error) {
	// Initialize pod manager
	podManager, err := pod.NewManager()
	if err != nil {
		return nil, err
	}

	// Initialize AIZC client
	aizcClient, err := client.NewClient()
	if err != nil {
		return nil, err
	}

	// Initialize stream client
	streamClient := client.NewStreamClient(aizcClient)

	// Initialize health checker
	healthChecker := client.NewHealthChecker(aizcClient)

	// Initialize learning components
	feedbackCollector, err := learning.NewFeedbackCollectorWithDB(db)
	if err != nil {
		return nil, err
	}

	strategyEngine, err := learning.NewStrategyEngineWithDB(db)
	if err != nil {
		return nil, err
	}

	fineTuneService, err := learning.NewFineTuneServiceWithDB(db, nil)
	if err != nil {
		return nil, err
	}

	// Initialize monitor
	monitor := pod.NewMonitor(podManager, nil)

	// Initialize state manager
	stateManager, err := pod.NewStateManager(podManager)
	if err != nil {
		return nil, err
	}

	// Initialize insights engine
	insightsEngine := insights.NewEngine(db)

	// Initialize task queue and daemon registry (Multica-inspired daemon runtime)
	taskQueue := task.NewGormQueue(db)
	daemonRegistry := daemon.NewGormRegistry(db)

	// Initialize session manager and stream reporter
	sessionManager := session.NewGormManager(db)
	streamReporter := stream.NewHubReporter(hub, taskQueue)

	module := &Module{
		db:                db,
		podManager:        podManager,
		aizcClient:        aizcClient,
		streamClient:      streamClient,
		healthChecker:     healthChecker,
		feedbackCollector: feedbackCollector,
		strategyEngine:    strategyEngine,
		fineTuneService:   fineTuneService,
		insightsEngine:    insightsEngine,
		monitor:           monitor,
		stateManager:      stateManager,
		taskQueue:         taskQueue,
		daemonRegistry:    daemonRegistry,
		sessionManager:    sessionManager,
		streamReporter:    streamReporter,
	}

	// Auto-migrate database tables
	if err := module.migrate(); err != nil {
		return nil, err
	}

	return module, nil
}

// migrate auto-migrates database tables
func (m *Module) migrate() error {
	// Auto-migrate Pod model
	if err := m.db.AutoMigrate(&model.Pod{}, &model.PodEvent{}); err != nil {
		return fmt.Errorf("failed to migrate database tables: %w", err)
	}
	// Auto-migrate Task Queue and Daemon models
	if err := m.db.AutoMigrate(&model.Task{}, &model.TaskMessage{}, &model.Daemon{}, &model.SessionCheckpoint{}); err != nil {
		return fmt.Errorf("failed to migrate task/daemon tables: %w", err)
	}
	// Auto-migrate insights models
	if err := m.insightsEngine.AutoMigrate(); err != nil {
		return fmt.Errorf("failed to migrate insights tables: %w", err)
	}
	return nil
}

// RegisterRoutes registers module routes using the new handler
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	handler := api.NewHandler(m, m.podManager, m.sessionManager, m.streamReporter, m.stateManager, m.strategyEngine)
	handler.RegisterRoutes(router)
}

// ExecuteTask executes a task for a user
func (m *Module) ExecuteTask(ctx context.Context, userID, workspaceID string, req *types.TaskRequest) (*types.TaskResponse, error) {
	// Ensure user's pod is running
	_, err := m.podManager.EnsurePodRunning(ctx, userID, workspaceID)
	if err != nil {
		return nil, err
	}

	// Register pod with state manager for activity tracking
	podName := fmt.Sprintf("aizc-%s", userID)
	m.stateManager.RegisterPod(podName, userID, workspaceID, project.PodRuntimeModeAutoSuspend)

	// Set request metadata
	req.UserID = userID
	req.WorkspaceID = workspaceID
	if req.ID == "" {
		req.ID = generateID()
	}
	if req.Timeout == 0 {
		req.Timeout = 30 * time.Second
	}

	// Record insights session for this task
	sess := &insights.Session{
		ID:            req.ID,
		UserID:        userID,
		Model:         req.ModelPreference,
		StartedAt:     time.Now(),
		WorkbenchType: req.WorkbenchType,
	}
	_ = m.insightsEngine.RecordSession(ctx, sess)

	// Execute task
	startTime := time.Now()
	resp, err := m.aizcClient.ExecuteTaskWithUser(ctx, userID, workspaceID, req)
	if err != nil {
		// Collect failure feedback
		m.feedbackCollector.CollectExecutionFailure(ctx, req.ID, userID, "", 0, err.Error())
		_ = m.insightsEngine.EndSession(ctx, req.ID)
		return nil, err
	}

	// Record duration
	resp.Duration = time.Since(startTime)

	// Collect success feedback
	m.feedbackCollector.CollectExecutionSuccess(ctx, req.ID, userID, resp.ToolUsed, resp.Confidence)

	// Collect performance feedback
	m.feedbackCollector.CollectPerformance(ctx, req.ID, userID, resp.Duration, 0)

	// Record insights turn
	turn := &insights.Turn{
		ID:        generateID(),
		SessionID: req.ID,
		UserID:    userID,
		ModelUsed: resp.ModelUsed,
		Timestamp: time.Now(),
	}
	_ = m.insightsEngine.RecordTurn(ctx, turn)
	_ = m.insightsEngine.EndSession(ctx, req.ID)

	return resp, nil
}

// ExecuteTaskStream executes a task with streaming response
func (m *Module) ExecuteTaskStream(ctx context.Context, userID, workspaceID string, req *types.TaskRequest) (
	<-chan types.StreamEvent, error) {
	// Ensure user's pod is running
	_, err := m.podManager.EnsurePodRunning(ctx, userID, workspaceID)
	if err != nil {
		return nil, err
	}

	// Register pod with state manager for activity tracking
	podName := fmt.Sprintf("aizc-%s", userID)
	m.stateManager.RegisterPod(podName, userID, workspaceID, project.PodRuntimeModeAutoSuspend)

	// Set request metadata
	req.UserID = userID
	req.WorkspaceID = workspaceID
	if req.ID == "" {
		req.ID = generateID()
	}

	return m.streamClient.ExecuteTaskStreamWithUser(ctx, userID, workspaceID, req)
}

// GetPodManager returns the pod manager
func (m *Module) GetPodManager() *pod.Manager {
	return m.podManager
}

// GetClient returns the AIZC client
func (m *Module) GetClient() *client.Client {
	return m.aizcClient
}

// GetFeedbackCollector returns the feedback collector
func (m *Module) GetFeedbackCollector() *learning.FeedbackCollector {
	return m.feedbackCollector
}

// GetStrategyEngine returns the strategy engine
func (m *Module) GetStrategyEngine() *learning.StrategyEngine {
	return m.strategyEngine
}

// GetFineTuneService returns the fine-tuning service
func (m *Module) GetFineTuneService() *learning.FineTuneService {
	return m.fineTuneService
}

// GetMonitor returns the pod monitor
func (m *Module) GetMonitor() *pod.Monitor {
	return m.monitor
}

// GetStateManager returns the pod state manager
func (m *Module) GetStateManager() *pod.StateManager {
	return m.stateManager
}

// GetInsightsEngine returns the insights engine
func (m *Module) GetInsightsEngine() *insights.Engine {
	return m.insightsEngine
}

// StartBackgroundTasks starts background tasks
func (m *Module) StartBackgroundTasks(ctx context.Context) {
	// Start health checker
	go m.healthChecker.StartBackgroundChecks(ctx)

	// Start monitor
	go m.monitor.Start(ctx)

	// Start state manager hibernate checker
	m.stateManager.Start()

	// Start daemon stale-offline checker
	go m.startDaemonStaleChecker(ctx)
}

func (m *Module) startDaemonStaleChecker(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if r, ok := m.daemonRegistry.(*daemon.GormRegistry); ok {
				_, _ = r.MarkStaleDaemonsOffline(ctx)
			}
		}
	}
}

// Stop stops the module
func (m *Module) Stop() {
	m.healthChecker.Stop()
	m.monitor.Stop()
	m.stateManager.Stop()
	m.aizcClient.Close()
}

// GetHealthChecker returns the health checker
func (m *Module) GetHealthChecker() api.HealthCheckerInterface {
	return m.healthChecker
}

// GetTaskQueue returns the task queue
func (m *Module) GetTaskQueue() task.Queue {
	return m.taskQueue
}

// GetDaemonRegistry returns the daemon registry
func (m *Module) GetDaemonRegistry() daemon.Registry {
	return m.daemonRegistry
}

// GetSessionManager returns the session manager
func (m *Module) GetSessionManager() session.Manager {
	return m.sessionManager
}

// GetStreamReporter returns the stream reporter
func (m *Module) GetStreamReporter() stream.Reporter {
	return m.streamReporter
}

// Helper functions

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
