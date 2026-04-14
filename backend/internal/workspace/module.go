// Package workspace provides workspace management functionality
package workspace

import (
	ragmodule "gaas-platform/backend/internal/rag"
	"gaas-platform/backend/internal/rag/generation"
	ragservice "gaas-platform/backend/internal/rag/service"
	"gaas-platform/backend/internal/workspace/api"
	"gaas-platform/backend/internal/workspace/manager"
	"gaas-platform/backend/internal/workspace/mcp"
	"gaas-platform/backend/internal/workspace/rag"
	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/router"
	"gaas-platform/backend/internal/workspace/skill"
	"gaas-platform/backend/internal/workspace/types"

	"gaas-platform/backend/internal/agent/subagent"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents workspace module
type Module struct {
	Handler *api.Handler
}

// NewModule creates a new workspace module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	db.AutoMigrate(
		&types.Workspace{},
		&types.WorkspaceMember{},
		&types.CLIConfig{},
		&types.RAGConfig{},
		&types.Collection{},
		&types.MCPServer{},
		&types.Skill{},
	)

	// Create repositories
	workspaceRepo := repository.NewGormWorkspaceRepository(db)
	cliConfigRepo := repository.NewGormCLIConfigRepository(db)
	ragConfigRepo := repository.NewGormRAGConfigRepository(db)
	mcpServerRepo := repository.NewGormMCPServerRepository(db)
	skillRepo := repository.NewGormSkillRepository(db)

	// Create services
	workspaceService := manager.NewService(
		workspaceRepo,
		cliConfigRepo,
		ragConfigRepo,
		mcpServerRepo,
		skillRepo,
	)

	// Initialize RAG module for workspace integration
	ragLLMProvider := generation.NewSimpleLLMProvider()
	ragMod, _ := ragmodule.NewModuleWithConfig(db, ragLLMProvider, nil)
	var ragService ragservice.RAGService
	if ragMod != nil {
		ragService = ragMod.Service
	}

	// Initialize sub-agent system for skill execution
	subAgentRegistry := subagent.NewRegistry()
	for _, agent := range subagent.DefaultSubAgents() {
		subAgentRegistry.Register(agent)
	}
	subAgentMgr := subagent.NewManager(subAgentRegistry)

	cliRouter := router.NewCLIRouter(cliConfigRepo)
	ragManager := rag.NewManager(ragConfigRepo, ragService)
	mcpManager := mcp.NewManager(mcpServerRepo)
	skillManager := skill.NewManagerWithSubAgents(skillRepo, subAgentMgr)

	// Create handler
	handler := api.NewHandler(
		workspaceService,
		cliRouter,
		ragManager,
		mcpManager,
		skillManager,
	)

	return &Module{
		Handler: handler,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil {
		m.Handler.RegisterRoutes(router)
	}
}
