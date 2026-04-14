// Package hub provides centralized multi-workbench management
package hub

import (
	"log/slog"

	"gaas-platform/backend/internal/hub/api"
	"gaas-platform/backend/internal/hub/repository"
	"gaas-platform/backend/internal/hub/service"
	"gaas-platform/backend/internal/hub/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module provides centralized hub services
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new hub module
func NewModule(db *gorm.DB, logger *slog.Logger) *Module {
	return NewModuleWithEngine(db, logger, nil)
}

// NewModuleWithEngine creates a new hub module with workflow engine integration
func NewModuleWithEngine(db *gorm.DB, logger *slog.Logger, workflowEngine service.WorkflowEngine) *Module {
	if logger == nil {
		logger = slog.Default()
	}

	// Auto migrate all hub types
	db.AutoMigrate(
		&types.Skill{},
		&types.Memory{},
		&types.MCPConfig{},
		&types.MCPHealthCheck{},
		&types.WorkflowTemplate{},
		&types.WorkflowVersion{},
		&types.WorkflowExecution{},
		&types.SharePolicy{},
	)

	// Initialize repositories
	skillRepo := repository.NewSkillRepository(db)
	memoryRepo := repository.NewMemoryRepository(db)
	mcpRepo := repository.NewMCPRepository(db)
	workflowRepo := repository.NewWorkflowRepository(db)

	// Initialize services
	skillSvc := service.NewSkillService(skillRepo)
	memorySvc := service.NewMemoryService(memoryRepo)
	mcpSvc := service.NewMCPService(mcpRepo)
	workflowSvc := service.NewWorkflowService(workflowRepo)
	if workflowEngine != nil {
		workflowSvc.SetEngine(workflowEngine)
	}

	// Initialize handlers
	h := api.NewHandler(skillSvc, memorySvc, mcpSvc, workflowSvc)

	logger.Info("Hub module initialized")
	return &Module{Handler: h}
}

// RegisterRoutes registers hub routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}
