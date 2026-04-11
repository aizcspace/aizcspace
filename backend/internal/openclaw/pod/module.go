// Package pod provides OpenClaw pod allocation module
package pod

import (
	"log/slog"

	"gaas-platform/backend/internal/openclaw/pod/repository"
	"gaas-platform/backend/internal/openclaw/pod/service"
	"gaas-platform/backend/internal/openclaw/pod/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PodAllocationModule represents the pod allocation module
type PodAllocationModule struct {
	db          *gorm.DB
	podService  *service.PodService
	handler     *Handler
	logger      *slog.Logger
}

// NewPodAllocationModule creates a new pod module
func NewPodAllocationModule(db *gorm.DB, logger *slog.Logger) (*PodAllocationModule, error) {
	// Auto-migrate database tables
	if err := repository.MigrateTables(db); err != nil {
		return nil, err
	}

	// Create repositories
	podRepo := repository.NewGormPodRepository(db)
	workspaceRepo := repository.NewGormWorkspaceRepository(db)
	taskRepo := repository.NewGormTaskRepository(db)

	// Create service (with nil K8sManager and SandboxManager for now)
	podService := service.NewPodService(
		podRepo,
		workspaceRepo,
		taskRepo,
		nil, // K8sManager - will be injected later
		nil, // SandboxManager - will be injected later
		nil, // AIService - will be injected later
		nil, // TaskQueue - will be injected later
		nil, // Config - use default
		logger,
	)

	// Start background tasks
	podService.Start()

	// Create handler
	handler := NewHandler(podService)

	return &PodAllocationModule{
		db:          db,
		podService:  podService,
		handler:     handler,
		logger:      logger,
	}, nil
}

// RegisterRoutes registers module routes
func (m *PodAllocationModule) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// Close closes the module
func (m *PodAllocationModule) Close() error {
	if m.podService != nil {
		m.podService.Stop()
	}
	return nil
}

// GetService returns the pod service
func (m *PodAllocationModule) GetService() *service.PodService {
	return m.podService
}

// AutoMigrate auto migrates database tables
func (m *PodAllocationModule) AutoMigrate() error {
	return m.db.AutoMigrate(
		&types.Pod{},
		&types.Workspace{},
		&types.Task{},
	)
}

// Name returns module name
func (m *PodAllocationModule) Name() string {
	return "openclaw-pod"
}

// Version returns module version
func (m *PodAllocationModule) Version() string {
	return "v1.0.0"
}
