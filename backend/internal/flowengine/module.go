// Package flowengine provides the workflow execution engine module
package flowengine

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/flowengine/api"
	"gaas-platform/backend/internal/flowengine/engine"
	"gaas-platform/backend/internal/flowengine/scheduler"
)

// Module represents the flowengine module
type Module struct {
	config    *Config
	engine    *engine.Engine
	scheduler *scheduler.Scheduler
	handler   *api.Handler
}

// Config holds module configuration
type Config struct {
	NATSURL     string
	PostgresURL string
	RedisURL    string
}

// DefaultConfig returns default module configuration
func DefaultConfig() *Config {
	return &Config{
		NATSURL:     "nats://localhost:4222",
		PostgresURL: "postgres://localhost:5432/flowengine",
		RedisURL:    "redis://localhost:6379",
	}
}

// NewModule creates a new flowengine module
func NewModule(config *Config) (*Module, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// Create scheduler
	schedConfig := scheduler.DefaultConfig()
	sched := scheduler.New(schedConfig)

	// Create engine with dispatcher and storage interfaces
	// Note: These are placeholders - actual implementations needed
	eng := engine.NewEngine(nil, nil)

	// Create API handler with stub implementations to avoid nil panics
	handler := api.NewHandler(api.NewStubWorkflowEngine(), api.NewStubScheduler())

	module := &Module{
		config:    config,
		engine:    eng,
		scheduler: sched,
		handler:   handler,
	}

	slog.Info("FlowEngine module initialized")
	return module, nil
}

// Start starts the module
func (m *Module) Start(ctx context.Context) error {
	slog.Info("Starting FlowEngine module")

	// Start scheduler
	if err := m.scheduler.Start(ctx); err != nil {
		return err
	}

	slog.Info("FlowEngine module started")
	return nil
}

// Stop stops the module
func (m *Module) Stop() error {
	slog.Info("Stopping FlowEngine module")

	// Stop scheduler
	if err := m.scheduler.Stop(); err != nil {
		slog.Error("Failed to stop scheduler", "error", err)
	}

	slog.Info("FlowEngine module stopped")
	return nil
}

// RegisterRoutes registers HTTP API routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
	slog.Info("FlowEngine API routes registered")
}

// GetEngine returns the workflow engine
func (m *Module) GetEngine() *engine.Engine {
	return m.engine
}

// GetScheduler returns the task scheduler
func (m *Module) GetScheduler() *scheduler.Scheduler {
	return m.scheduler
}

// RegisterTaskHandler registers a task handler
func (m *Module) RegisterTaskHandler(taskType string, handler engine.TaskHandler) {
	m.engine.RegisterTaskHandler(taskType, handler)
}

// RegisterWorker registers a new worker
func (m *Module) RegisterWorker(worker *scheduler.Worker) error {
	return m.scheduler.RegisterWorker(worker)
}
