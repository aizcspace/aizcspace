// Package workflow provides the workflow engine module for GAAS Platform
package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/workflow/ai"
	"gaas-platform/backend/internal/workflow/api"
	"gaas-platform/backend/internal/workflow/dispatcher"
	"gaas-platform/backend/internal/workflow/engine"
	"gaas-platform/backend/internal/workflow/models"
	"gaas-platform/backend/internal/workflow/monitor"
	"gaas-platform/backend/internal/workflow/nodes"
	"gaas-platform/backend/internal/workflow/nodes/agent"
	"gaas-platform/backend/internal/workflow/service"
	"gaas-platform/backend/internal/workflow/storage"
)

// Module represents the workflow module
type Module struct {
	Engine          *engine.WorkflowEngine
	DistEngine      *engine.DistributedEngine
	Repository      storage.Repository
	Scheduler       engine.Scheduler
	Dispatcher      dispatcher.Dispatcher
	Monitor         monitor.Monitor
	Generator       *ai.Generator
	Config          Config
	logger          *slog.Logger
}

// Config holds workflow module configuration
type Config struct {
	EngineConfig      engine.EngineConfig
	SchedulerType     string // "nats" or "memory"
	NATSURL           string
	EnableAI          bool
	MaxWorkers        int
	MaxQueueSize      int
	EnableDistributed bool
	EnableMonitoring  bool
}

// DefaultConfig returns default module configuration
func DefaultConfig() Config {
	return Config{
		EngineConfig:      engine.DefaultEngineConfig(),
		SchedulerType:     "memory",
		NATSURL:           "nats://localhost:4222",
		EnableAI:          true,
		MaxWorkers:        10,
		MaxQueueSize:      1000,
		EnableDistributed: false,
		EnableMonitoring:  true,
	}
}

// NewModule creates a new workflow module
func NewModule(db *gorm.DB, config Config, logger *slog.Logger) (*Module, error) {
	if logger == nil {
		logger = slog.Default()
	}

	module := &Module{
		Config: config,
		logger: logger,
	}

	// Initialize repository
	module.Repository = *storage.NewRepository(db)

	// Initialize agent node default services
	agent.InitializeDefaults(db)

	// Initialize monitoring if enabled
	if config.EnableMonitoring {
		module.Monitor = monitor.NewInMemoryMonitor(logger)
	}

	// Initialize engine (distributed or local)
	if config.EnableDistributed {
		distConfig := engine.DistributedEngineConfig{
			EngineConfig:      config.EngineConfig,
			EnableDistributed: true,
			WorkerPoolConfig: engine.WorkerPoolConfig{
				NumWorkers:   config.MaxWorkers,
				MaxQueueSize: config.MaxQueueSize,
			},
		}
		module.DistEngine = engine.NewDistributedEngine(distConfig, logger)
		module.Engine = module.DistEngine.WorkflowEngine

		// Initialize distributed components
		if err := module.initDistributedComponents(); err != nil {
			return nil, fmt.Errorf("failed to initialize distributed components: %w", err)
		}
	} else {
		// Initialize local engine
		module.Engine = engine.NewWorkflowEngine(config.EngineConfig, logger)
	}

	// Initialize scheduler
	if err := module.initScheduler(); err != nil {
		return nil, fmt.Errorf("failed to initialize scheduler: %w", err)
	}

	// Register default executors
	module.registerExecutors()

	// Initialize AI generator if enabled
	if config.EnableAI {
		module.Generator = ai.NewGenerator(nil, logger) // Pass LLM client when available
	}

	logger.Info("Workflow module initialized",
		"distributed", config.EnableDistributed,
		"monitoring", config.EnableMonitoring,
	)
	return module, nil
}

// initDistributedComponents initializes distributed execution components
func (m *Module) initDistributedComponents() error {
	if !m.Config.EnableDistributed || m.DistEngine == nil {
		return nil
	}

	// Initialize worker pool
	workerPoolConfig := engine.WorkerPoolConfig{
		NumWorkers:   m.Config.MaxWorkers,
		MaxQueueSize: m.Config.MaxQueueSize,
	}
	workerPool := engine.NewWorkerPool(workerPoolConfig, m.logger)
	m.DistEngine.SetWorkerPool(workerPool)

	// Initialize dispatcher if using NATS
	if m.Config.SchedulerType == "nats" {
		dispatcherConfig := dispatcher.DefaultNATSDispatcherConfig()
		dispatcherConfig.NATSURL = m.Config.NATSURL
		d := dispatcher.NewNATSDispatcher(dispatcherConfig, m.logger)
		m.Dispatcher = d
		m.DistEngine.SetDispatcher(d)
	}

	// Set monitor
	if m.Monitor != nil {
		m.DistEngine.SetMonitor(m.Monitor)
	}

	return nil
}

// initScheduler initializes the task scheduler
func (m *Module) initScheduler() error {
	switch m.Config.SchedulerType {
	case "nats":
		config := engine.DefaultNATSSchedulerConfig()
		config.NATSURL = m.Config.NATSURL
		scheduler, err := engine.NewNATSScheduler(config, m.logger)
		if err != nil {
			return err
		}
		m.Scheduler = scheduler
		m.Engine.SetScheduler(scheduler)

	case "memory":
		scheduler := engine.NewInMemoryScheduler(m.logger)
		m.Scheduler = scheduler
		m.Engine.SetScheduler(scheduler)

	default:
		return fmt.Errorf("unknown scheduler type: %s", m.Config.SchedulerType)
	}

	return nil
}

// registerExecutors registers default node executors
func (m *Module) registerExecutors() {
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
	subflowExec.SetLoader(&workflowLoaderAdapter{repo: m.Repository.Workflow})
	m.Engine.RegisterNodeExecutor(models.NodeType("subflow"), subflowExec)

	eventExec := nodes.NewEventNodeExecutor()
	m.Engine.RegisterNodeExecutor(models.NodeType("event"), eventExec)

	m.Engine.RegisterNodeExecutor(models.NodeType("error_handler"), nodes.NewErrorHandlerNodeExecutor())

	// HTTP nodes (without client for now)
	// m.Engine.RegisterNodeExecutor(models.NodeTypeHTTPGet, engine.NewHTTPExecutor(nil))
	// m.Engine.RegisterNodeExecutor(models.NodeTypeHTTPPost, engine.NewHTTPExecutor(nil))

	// Code nodes (without runtime for now)
	// m.Engine.RegisterNodeExecutor(models.NodeTypeCode, engine.NewCodeExecutor(nil))

	// LLM nodes (without client for now)
	// m.Engine.RegisterNodeExecutor(models.NodeTypeLLM, engine.NewLLMExecutor(nil))

	m.logger.Debug("Registered default node executors")
}

// workflowLoaderAdapter adapts storage.WorkflowRepository to workflowLoader interface
type workflowLoaderAdapter struct {
	repo storage.WorkflowRepository
}

func (a *workflowLoaderAdapter) LoadWorkflow(ctx context.Context, workflowID string) (*models.Workflow, error) {
	sw, err := a.repo.GetByID(ctx, workflowID)
	if err != nil {
		return nil, err
	}
	return storageWorkflowToModel(sw), nil
}

func storageWorkflowToModel(sw *storage.Workflow) *models.Workflow {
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
func (m *Module) Start(ctx context.Context) error {
	// Start scheduler
	if err := m.Scheduler.Start(ctx); err != nil {
		return fmt.Errorf("failed to start scheduler: %w", err)
	}

	// Start distributed engine if enabled
	if m.DistEngine != nil {
		if err := m.DistEngine.Start(ctx); err != nil {
			return fmt.Errorf("failed to start distributed engine: %w", err)
		}
	}

	// Start worker pool if distributed
	if m.DistEngine != nil && m.DistEngine.GetWorkerPool() != nil {
		if err := m.DistEngine.GetWorkerPool().Start(ctx); err != nil {
			return fmt.Errorf("failed to start worker pool: %w", err)
		}
	}

	// Register task handlers
	if s, ok := m.Scheduler.(*engine.NATSScheduler); ok {
		s.RegisterHandler(engine.TaskTypeExecution, m.handleExecutionTask)
	} else if s, ok := m.Scheduler.(*engine.InMemoryScheduler); ok {
		s.RegisterHandler(engine.TaskTypeExecution, m.handleExecutionTask)
	}

	m.logger.Info("Workflow module started",
		"distributed", m.Config.EnableDistributed,
	)
	return nil
}

// GetWorkerPool returns the worker pool (for distributed mode)
func (m *Module) GetWorkerPool() *engine.WorkerPool {
	if m.DistEngine != nil {
		return m.DistEngine.GetWorkerPool()
	}
	return nil
}

// GetDispatcher returns the dispatcher (for distributed mode)
func (m *Module) GetDispatcher() dispatcher.Dispatcher {
	return m.Dispatcher
}

// GetMonitor returns the monitor
func (m *Module) GetMonitor() monitor.Monitor {
	return m.Monitor
}

// RegisterWorker registers a worker with the dispatcher
func (m *Module) RegisterWorker(worker *dispatcher.Worker) error {
	if m.DistEngine == nil {
		return fmt.Errorf("distributed engine not enabled")
	}
	return m.DistEngine.RegisterWorker(worker)
}

// GetWorkerStats gets statistics for all workers
func (m *Module) GetWorkerStats() map[string]*dispatcher.WorkerStats {
	if m.DistEngine == nil {
		return nil
	}
	return m.DistEngine.GetWorkerStats()
}

// GetRealTimeStats gets real-time execution statistics
func (m *Module) GetRealTimeStats() *monitor.RealTimeStats {
	if m.Monitor == nil {
		return nil
	}
	return m.Monitor.GetRealTimeStats()
}

// GetExecutionMetrics gets metrics for an execution
func (m *Module) GetExecutionMetrics(executionID string) (*monitor.ExecutionMetrics, error) {
	if m.Monitor == nil {
		return nil, fmt.Errorf("monitor not enabled")
	}
	return m.Monitor.GetExecutionMetrics(executionID)
}

// GetWorkflowMetrics gets metrics for a workflow
func (m *Module) GetWorkflowMetrics(workflowID string, timeRange time.Duration) (*monitor.WorkflowMetrics, error) {
	if m.Monitor == nil {
		return nil, fmt.Errorf("monitor not enabled")
	}
	return m.Monitor.GetWorkflowMetrics(workflowID, timeRange)
}

// Stop stops the workflow module
func (m *Module) Stop() error {
	var errs []error

	if m.DistEngine != nil {
		if err := m.DistEngine.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("failed to stop distributed engine: %w", err))
		}
	}

	if err := m.Scheduler.Stop(); err != nil {
		errs = append(errs, fmt.Errorf("failed to stop scheduler: %w", err))
	}

	if len(errs) > 0 {
		m.logger.Error("Errors stopping workflow module", "errors", errs)
		return fmt.Errorf("stop errors: %v", errs)
	}

	m.logger.Info("Workflow module stopped")
	return nil
}

// handleExecutionTask handles execution tasks from the scheduler
func (m *Module) handleExecutionTask(ctx context.Context, task *engine.Task) error {
	if task.Workflow == nil {
		return fmt.Errorf("workflow not provided in task")
	}

	_, err := m.Engine.ExecuteWorkflow(ctx, task.Workflow, task.Inputs)
	return err
}

// GenerateWorkflow generates a workflow from a natural language prompt
func (m *Module) GenerateWorkflow(ctx context.Context, prompt string) (*models.Workflow, error) {
	if m.Generator == nil {
		return nil, fmt.Errorf("AI generator not enabled")
	}

	return m.Generator.GenerateFromPrompt(ctx, prompt)
}

// ValidateWorkflow validates a workflow definition
func (m *Module) ValidateWorkflow(workflow *models.Workflow) error {
	return workflow.Validate()
}

// GetEngine returns the workflow engine
func (m *Module) GetEngine() *engine.WorkflowEngine {
	return m.Engine
}

// GetRepository returns the workflow repository
func (m *Module) GetRepository() storage.Repository {
	return m.Repository
}

// AutoMigrate performs database migrations
func (m *Module) AutoMigrate() error {
	// AutoMigrate implementation
	return nil
}

// RegisterRoutes registers API routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	// Create workflow service and handler
	svc := service.NewWorkflowService(&m.Repository)
	handler := api.NewWorkflowHandler(svc)
	handler.RegisterRoutes(router)
}

// RegisterNodeExecutor registers a custom node executor
func (m *Module) RegisterNodeExecutor(nodeType models.NodeType, executor models.NodeExecutor) error {
	return m.Engine.RegisterNodeExecutor(nodeType, executor)
}

// SetLLMClient sets the LLM client for AI features
func (m *Module) SetLLMClient(client ai.LLMClient) {
	if m.Generator != nil {
		m.Generator = ai.NewGenerator(client, m.logger)
	}
}

// SetHTTPClient sets the HTTP client for HTTP nodes
func (m *Module) SetHTTPClient(client engine.HTTPClient) {
	// Re-register HTTP executors with client
	m.Engine.RegisterNodeExecutor(models.NodeTypeHTTPGet, engine.NewHTTPExecutor(client))
	m.Engine.RegisterNodeExecutor(models.NodeTypeHTTPPost, engine.NewHTTPExecutor(client))
}

// SetCodeRuntime sets the code runtime for code execution nodes
func (m *Module) SetCodeRuntime(runtime engine.CodeRuntime) {
	m.Engine.RegisterNodeExecutor(models.NodeTypeCode, engine.NewCodeExecutor(runtime))
}

// SetLLMClientForNodes sets the LLM client for LLM nodes
func (m *Module) SetLLMClientForNodes(client engine.LLMClient) {
	m.Engine.RegisterNodeExecutor(models.NodeTypeLLM, engine.NewLLMExecutor(client))
}
