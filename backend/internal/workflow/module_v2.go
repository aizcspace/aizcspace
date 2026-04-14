// Package workflow provides the workflow engine module for GAAS Platform
// This is the v2 module that integrates all new components:
// - DAG execution engine (engine/dag.go)
// - Task scheduler (scheduler/scheduler.go)
// - Worker pool management (worker/pool.go)
// - Task management (task/task.go)
// - Event system (event/event.go)
package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/workflow/api"
	"gaas-platform/backend/internal/workflow/dispatcher"
	"gaas-platform/backend/internal/workflow/engine"
	eventpkg "gaas-platform/backend/internal/workflow/event"
	"gaas-platform/backend/internal/workflow/models"
	"gaas-platform/backend/internal/workflow/monitor"
	"gaas-platform/backend/internal/workflow/nodes"
	"gaas-platform/backend/internal/workflow/scheduler"
	"gaas-platform/backend/internal/workflow/service"
	"gaas-platform/backend/internal/workflow/storage"
	taskpkg "gaas-platform/backend/internal/workflow/task"
	"gaas-platform/backend/internal/workflow/worker"
)

// ModuleV2 represents the enhanced workflow module with all new components
type ModuleV2 struct {
	// Core components
	Engine      *engine.WorkflowEngine
	DAGEngine   *engine.DAGExecutor
	Repository  storage.Repository
	
	// Scheduling components
	Scheduler   scheduler.Scheduler
	TaskManager taskpkg.TaskManager
	
	// Worker management
	WorkerPool  worker.WorkerPool
	Dispatcher  dispatcher.Dispatcher
	
	// Event system
	EventBus    eventpkg.EventBus
	AuditLogger *eventpkg.AuditLogger
	
	// Monitoring
	Monitor     monitor.Monitor
	
	// Configuration
	Config      ModuleV2Config
	logger      *slog.Logger
	ctx         context.Context
	cancel      context.CancelFunc
}

// ModuleV2Config holds module configuration
type ModuleV2Config struct {
	// Engine configuration
	EngineConfig      engine.EngineConfig
	MaxParallel       int
	
	// Scheduler configuration
	SchedulerType     string // "nats" or "memory"
	NATSURL           string
	EnablePriority    bool
	MaxPriority       int
	
	// Worker configuration
	MaxWorkers        int
	MaxQueueSize      int
	HeartbeatTTL      time.Duration
	CleanupInterval   time.Duration
	LoadBalancerType  string // "least_connections", "round_robin", "weighted"
	
	// Event configuration
	EnableEvents      bool
	EventStream       string
	
	// Feature flags
	EnableDistributed bool
	EnableMonitoring  bool
	EnableAuditLog    bool
}

// DefaultModuleV2Config returns default configuration
func DefaultModuleV2Config() ModuleV2Config {
	return ModuleV2Config{
		EngineConfig:      engine.DefaultEngineConfig(),
		MaxParallel:       10,
		SchedulerType:     "memory",
		NATSURL:           "nats://localhost:4222",
		EnablePriority:    true,
		MaxPriority:       10,
		MaxWorkers:        10,
		MaxQueueSize:      1000,
		HeartbeatTTL:      time.Second * 30,
		CleanupInterval:   time.Second * 10,
		LoadBalancerType:  "least_connections",
		EnableEvents:      true,
		EventStream:       "WORKFLOW_EVENTS",
		EnableDistributed: false,
		EnableMonitoring:  true,
		EnableAuditLog:    true,
	}
}

// NewModuleV2 creates a new enhanced workflow module
func NewModuleV2(db *gorm.DB, config ModuleV2Config, logger *slog.Logger) (*ModuleV2, error) {
	if logger == nil {
		logger = slog.Default()
	}

	module := &ModuleV2{
		Config: config,
		logger: logger,
	}

	// Initialize repository
	module.Repository = *storage.NewRepository(db)

	// Initialize monitoring if enabled
	if config.EnableMonitoring {
		module.Monitor = monitor.NewInMemoryMonitor(logger)
	}

	// Initialize event system
	if err := module.initEventSystem(); err != nil {
		return nil, fmt.Errorf("failed to initialize event system: %w", err)
	}

	// Initialize task manager
	if err := module.initTaskManager(); err != nil {
		return nil, fmt.Errorf("failed to initialize task manager: %w", err)
	}

	// Initialize scheduler
	if err := module.initScheduler(); err != nil {
		return nil, fmt.Errorf("failed to initialize scheduler: %w", err)
	}

	// Initialize worker pool
	if err := module.initWorkerPool(); err != nil {
		return nil, fmt.Errorf("failed to initialize worker pool: %w", err)
	}

	// Initialize engine
	module.initEngine()

	// Register default executors
	module.registerExecutors()

	logger.Info("Workflow module v2 initialized",
		"distributed", config.EnableDistributed,
		"monitoring", config.EnableMonitoring,
		"events", config.EnableEvents,
	)

	return module, nil
}

// initEventSystem initializes the event system
func (m *ModuleV2) initEventSystem() error {
	if !m.Config.EnableEvents {
		m.EventBus = eventpkg.NewMemoryEventBus(m.logger)
		return nil
	}

	// Try NATS event bus
	config := eventpkg.DefaultNATSEventBusConfig()
	config.NATSURL = m.Config.NATSURL
	config.Stream = m.Config.EventStream

	bus := eventpkg.NewNATSEventBus(config, m.logger)
	if err := bus.Connect(context.Background()); err != nil {
		m.logger.Warn("Failed to connect to NATS for events, using memory bus", "error", err)
		m.EventBus = eventpkg.NewMemoryEventBus(m.logger)
	} else {
		m.EventBus = bus
	}

	// Initialize audit logger
	if m.Config.EnableAuditLog {
		m.AuditLogger = eventpkg.NewAuditLogger(m.EventBus, m.logger)
	}

	return nil
}

// initTaskManager initializes the task manager
func (m *ModuleV2) initTaskManager() error {
	// Use in-memory store for now
	store := taskpkg.NewInMemoryTaskStore()
	m.TaskManager = taskpkg.NewDefaultTaskManager(store, m.logger)
	return nil
}

// initScheduler initializes the task scheduler
func (m *ModuleV2) initScheduler() error {
	switch m.Config.SchedulerType {
	case "nats":
		config := scheduler.DefaultNATSSchedulerConfig()
		config.NATSURL = m.Config.NATSURL
		config.EnablePriority = m.Config.EnablePriority
		config.MaxPriority = m.Config.MaxPriority

		s := scheduler.NewNATSScheduler(config, m.logger)
		if err := s.Connect(context.Background()); err != nil {
			m.logger.Warn("Failed to connect to NATS for scheduler, using memory scheduler", "error", err)
			// Fall back to memory scheduler
			m.Scheduler = scheduler.NewMemoryScheduler(m.Config.MaxQueueSize, m.logger)
		} else {
			m.Scheduler = s
		}

	case "memory":
		m.Scheduler = scheduler.NewMemoryScheduler(m.Config.MaxQueueSize, m.logger)

	default:
		return fmt.Errorf("unknown scheduler type: %s", m.Config.SchedulerType)
	}

	return nil
}

// initWorkerPool initializes the worker pool
func (m *ModuleV2) initWorkerPool() error {
	// Create load balancer
	var balancer worker.LoadBalancer
	switch m.Config.LoadBalancerType {
	case "round_robin":
		balancer = &worker.RoundRobinBalancer{}
	case "weighted":
		balancer = &worker.WeightedBalancer{}
	default:
		balancer = &worker.LeastConnectionsBalancer{}
	}

	// Create worker pool
	config := worker.DefaultDefaultWorkerPoolConfig()
	config.Balancer = balancer
	config.HeartbeatTTL = m.Config.HeartbeatTTL
	config.CleanupInterval = m.Config.CleanupInterval
	config.NATSURL = m.Config.NATSURL

	pool := worker.NewDefaultWorkerPool(config, m.logger)

	// Connect to NATS if distributed
	if m.Config.EnableDistributed {
		if err := pool.Connect(context.Background()); err != nil {
			m.logger.Warn("Failed to connect to NATS for worker pool", "error", err)
		}
	}

	m.WorkerPool = pool
	return nil
}

// initEngine initializes the workflow engine
func (m *ModuleV2) initEngine() {
	// Create base engine
	m.Engine = engine.NewWorkflowEngine(m.Config.EngineConfig, m.logger)
	m.Engine.SetScheduler(engine.NewSchedulerAdapter(m.Scheduler))

	// Set state manager if available
	stateManager := models.NewStateManager(nil) // Pass DB when available
	m.Engine.SetStateManager(stateManager)
}

// registerExecutors registers default node executors
func (m *ModuleV2) registerExecutors() {
	// Input/Output nodes
	m.Engine.RegisterNodeExecutor(models.NodeTypeInput, engine.NewInputExecutor())
	m.Engine.RegisterNodeExecutor(models.NodeTypeOutput, engine.NewOutputExecutor())

	// Control flow nodes
	m.Engine.RegisterNodeExecutor(models.NodeTypeCondition, engine.NewConditionExecutor())
	m.Engine.RegisterNodeExecutor(models.NodeTypeLoop, engine.NewLoopExecutor())
	m.Engine.RegisterNodeExecutor(models.NodeTypeDelay, engine.NewDelayExecutor())
	m.Engine.RegisterNodeExecutor(models.NodeTypeRetry, engine.NewRetryExecutor())
	m.Engine.RegisterNodeExecutor(models.NodeTypeTransform, engine.NewTransformExecutor())

	// Extended nodes
	parallelExec := nodes.NewParallelNodeExecutor()
	parallelExec.SetEngine(m.Engine)
	m.Engine.RegisterNodeExecutor(models.NodeType("parallel"), parallelExec)

	subflowExec := nodes.NewSubflowNodeExecutor()
	subflowExec.SetEngine(m.Engine)
	subflowExec.SetLoader(&v2WorkflowLoaderAdapter{repo: m.Repository.Workflow})
	m.Engine.RegisterNodeExecutor(models.NodeType("subflow"), subflowExec)

	eventExec := nodes.NewEventNodeExecutor()
	eventExec.SetEventBus(m.EventBus)
	m.Engine.RegisterNodeExecutor(models.NodeType("event"), eventExec)

	m.Engine.RegisterNodeExecutor(models.NodeType("error_handler"), nodes.NewErrorHandlerNodeExecutor())

	m.logger.Debug("Registered default node executors")
}

// v2WorkflowLoaderAdapter adapts storage.WorkflowRepository to workflowLoader interface
type v2WorkflowLoaderAdapter struct {
	repo storage.WorkflowRepository
}

func (a *v2WorkflowLoaderAdapter) LoadWorkflow(ctx context.Context, workflowID string) (*models.Workflow, error) {
	sw, err := a.repo.GetByID(ctx, workflowID)
	if err != nil {
		return nil, err
	}
	return v2StorageWorkflowToModel(sw), nil
}

func v2StorageWorkflowToModel(sw *storage.Workflow) *models.Workflow {
	if sw == nil {
		return nil
	}
	data, _ := json.Marshal(sw)
	var mw models.Workflow
	_ = json.Unmarshal(data, &mw)
	mw.CreatedBy = sw.OwnerID
	return &mw
}

// Start starts the workflow module
func (m *ModuleV2) Start(ctx context.Context) error {
	m.ctx, m.cancel = context.WithCancel(ctx)

	// Start event system
	if err := m.EventBus.Start(m.ctx); err != nil {
		return fmt.Errorf("failed to start event bus: %w", err)
	}

	// Start scheduler
	if err := m.Scheduler.Start(m.ctx); err != nil {
		return fmt.Errorf("failed to start scheduler: %w", err)
	}

	// Start worker pool
	if err := m.WorkerPool.Start(m.ctx); err != nil {
		return fmt.Errorf("failed to start worker pool: %w", err)
	}

	// Start monitoring
	if m.Monitor != nil {
		if err := m.Monitor.Start(m.ctx); err != nil {
			return fmt.Errorf("failed to start monitor: %w", err)
		}
	}

	// Publish module started event
	if m.EventBus != nil {
		event := eventpkg.NewEvent(eventpkg.EventSystemInfo, "workflow_module").
			WithData("action", "started").
			WithData("distributed", m.Config.EnableDistributed)
		if err := m.EventBus.Publish(m.ctx, event); err != nil {
			m.logger.Warn("Failed to publish module started event", "error", err)
		}
	}

	m.logger.Info("Workflow module v2 started")
	return nil
}

// Stop stops the workflow module
func (m *ModuleV2) Stop() error {
	if m.cancel != nil {
		m.cancel()
	}

	var errs []error

	if err := m.WorkerPool.Stop(); err != nil {
		errs = append(errs, fmt.Errorf("failed to stop worker pool: %w", err))
	}

	if err := m.Scheduler.Stop(); err != nil {
		errs = append(errs, fmt.Errorf("failed to stop scheduler: %w", err))
	}

	if err := m.EventBus.Stop(); err != nil {
		errs = append(errs, fmt.Errorf("failed to stop event bus: %w", err))
	}

	if m.Monitor != nil {
		if err := m.Monitor.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("failed to stop monitor: %w", err))
		}
	}

	if len(errs) > 0 {
		m.logger.Error("Errors stopping workflow module", "errors", errs)
		return fmt.Errorf("stop errors: %v", errs)
	}

	m.logger.Info("Workflow module v2 stopped")
	return nil
}

// ExecuteWorkflow executes a workflow synchronously
func (m *ModuleV2) ExecuteWorkflow(ctx context.Context, workflow *models.Workflow, inputs map[string]interface{}) (*models.ExecutionResult, error) {
	// Create execution task
	taskSpec := taskpkg.TaskSpec{
		Type:    "workflow_execution",
		Payload: inputs,
	}

	task, err := m.TaskManager.Create(ctx, taskSpec)
	if err != nil {
		return nil, fmt.Errorf("failed to create execution task: %w", err)
	}

	// Start task
	if err := m.TaskManager.Start(ctx, task.ID); err != nil {
		return nil, fmt.Errorf("failed to start execution task: %w", err)
	}

	// Execute workflow
	result, err := m.Engine.ExecuteWorkflow(ctx, workflow, inputs)

	// Complete or fail task
	if err != nil {
		if err := m.TaskManager.Fail(ctx, task.ID, err); err != nil {
			m.logger.Error("Failed to mark task as failed", "task_id", task.ID, "error", err)
		}
	} else {
		if err := m.TaskManager.Complete(ctx, task.ID, result.Output); err != nil {
			m.logger.Error("Failed to mark task as completed", "task_id", task.ID, "error", err)
		}
	}

	// Publish execution event
	if m.EventBus != nil {
		var eventType eventpkg.EventType
		if err != nil {
			eventType = eventpkg.EventExecutionFailed
		} else {
			eventType = eventpkg.EventExecutionCompleted
		}

		event := eventpkg.NewEvent(eventType, "workflow_engine").
			WithWorkflow(workflow.ID).
			WithTask(task.ID).
			WithData("success", err == nil)

		if err := m.EventBus.Publish(ctx, event); err != nil {
			m.logger.Warn("Failed to publish execution event", "error", err)
		}
	}

	return result, err
}

// ExecuteWorkflowAsync executes a workflow asynchronously
func (m *ModuleV2) ExecuteWorkflowAsync(ctx context.Context, workflow *models.Workflow, inputs map[string]interface{}) (string, error) {
	// Create scheduler task
	task := scheduler.NewTask(scheduler.TaskTypeWorkflow, inputs)
	task.WorkflowID = workflow.ID

	// Schedule task
	if err := m.Scheduler.Schedule(ctx, task); err != nil {
		return "", fmt.Errorf("failed to schedule workflow: %w", err)
	}

	// Publish scheduled event
	if m.EventBus != nil {
		event := eventpkg.NewEvent(eventpkg.EventWorkflowTriggered, "workflow_engine").
			WithWorkflow(workflow.ID).
			WithTask(task.ID)

		if err := m.EventBus.Publish(ctx, event); err != nil {
			m.logger.Warn("Failed to publish scheduled event", "error", err)
		}
	}

	return task.ID, nil
}

// CreateDAG creates a DAG from a workflow
func (m *ModuleV2) CreateDAG(workflow *models.Workflow) (*engine.DAG, error) {
	builder := engine.NewDAGBuilder(workflow)
	return builder.Build()
}

// ExecuteDAG executes a DAG with parallel support
func (m *ModuleV2) ExecuteDAG(ctx context.Context, dag *engine.DAG, executor engine.NodeExecutor) error {
	dagExecutor := engine.NewDAGExecutor(dag, m.Config.MaxParallel, executor)
	return dagExecutor.Execute(ctx)
}

// RegisterWorker registers a worker
func (m *ModuleV2) RegisterWorker(worker *worker.Worker) error {
	return m.WorkerPool.Register(worker)
}

// UnregisterWorker unregisters a worker
func (m *ModuleV2) UnregisterWorker(workerID string) error {
	return m.WorkerPool.Unregister(workerID)
}

// GetWorker returns a worker by ID
func (m *ModuleV2) GetWorker(workerID string) (*worker.Worker, error) {
	return m.WorkerPool.GetWorker(workerID)
}

// GetAllWorkers returns all workers
func (m *ModuleV2) GetAllWorkers() []*worker.Worker {
	return m.WorkerPool.GetAllWorkers()
}

// GetWorkerStats returns worker statistics
func (m *ModuleV2) GetWorkerStats() map[string]*worker.WorkerStats {
	return m.WorkerPool.GetWorkerStats()
}

// SubscribeToEvents subscribes to workflow events
func (m *ModuleV2) SubscribeToEvents(ctx context.Context, filters eventpkg.EventFilters, handler eventpkg.EventHandler) (eventpkg.Subscription, error) {
	return m.EventBus.Subscribe(ctx, filters, handler)
}

// GetEvents returns events matching filters
func (m *ModuleV2) GetEvents(ctx context.Context, filters eventpkg.EventFilters) ([]*eventpkg.Event, error) {
	return m.EventBus.ListEvents(ctx, filters)
}

// GetRealTimeStats returns real-time statistics
func (m *ModuleV2) GetRealTimeStats() *monitor.RealTimeStats {
	if m.Monitor == nil {
		return nil
	}
	return m.Monitor.GetRealTimeStats()
}

// GetExecutionMetrics returns execution metrics
func (m *ModuleV2) GetExecutionMetrics(executionID string) (*monitor.ExecutionMetrics, error) {
	if m.Monitor == nil {
		return nil, fmt.Errorf("monitor not enabled")
	}
	return m.Monitor.GetExecutionMetrics(executionID)
}

// GetWorkflowMetrics returns workflow metrics
func (m *ModuleV2) GetWorkflowMetrics(workflowID string, timeRange time.Duration) (*monitor.WorkflowMetrics, error) {
	if m.Monitor == nil {
		return nil, fmt.Errorf("monitor not enabled")
	}
	return m.Monitor.GetWorkflowMetrics(workflowID, timeRange)
}

// GetEngine returns the workflow engine
func (m *ModuleV2) GetEngine() *engine.WorkflowEngine {
	return m.Engine
}

// GetScheduler returns the scheduler
func (m *ModuleV2) GetScheduler() scheduler.Scheduler {
	return m.Scheduler
}

// GetWorkerPool returns the worker pool
func (m *ModuleV2) GetWorkerPool() worker.WorkerPool {
	return m.WorkerPool
}

// GetEventBus returns the event bus
func (m *ModuleV2) GetEventBus() eventpkg.EventBus {
	return m.EventBus
}

// GetTaskManager returns the task manager
func (m *ModuleV2) GetTaskManager() taskpkg.TaskManager {
	return m.TaskManager
}

// GetRepository returns the repository
func (m *ModuleV2) GetRepository() storage.Repository {
	return m.Repository
}

// RegisterNodeExecutor registers a custom node executor
func (m *ModuleV2) RegisterNodeExecutor(nodeType models.NodeType, executor models.NodeExecutor) error {
	return m.Engine.RegisterNodeExecutor(nodeType, executor)
}

// RegisterRoutes registers API routes
func (m *ModuleV2) RegisterRoutes(router *gin.RouterGroup) {
	svc := service.NewWorkflowService(&m.Repository)
	handler := api.NewWorkflowHandler(svc)
	handler.RegisterRoutes(router)
}

// ValidateWorkflow validates a workflow definition
func (m *ModuleV2) ValidateWorkflow(workflow *models.Workflow) error {
	return workflow.Validate()
}

// AnalyzeWorkflow analyzes a workflow DAG
func (m *ModuleV2) AnalyzeWorkflow(workflow *models.Workflow) (*engine.DAGAnalysis, error) {
	dag, err := m.CreateDAG(workflow)
	if err != nil {
		return nil, err
	}

	analyzer := engine.NewDAGAnalyzer(dag)
	return analyzer.Analyze(), nil
}
