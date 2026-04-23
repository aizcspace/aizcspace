package c2m

import (
	"gaas-platform/backend/internal/c2m/api"
	"gaas-platform/backend/internal/c2m/repository"
	"gaas-platform/backend/internal/c2m/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module provides C2M supply-demand matching module initialization.
type Module struct {
	db     *gorm.DB
	router *gin.RouterGroup
	handler *api.Handler
}

// NewModule creates a new C2M module.
func NewModule(db *gorm.DB, router *gin.RouterGroup) *Module {
	return &Module{
		db:     db,
		router: router,
	}
}

// Init initializes the C2M module: migrates tables and wires dependencies.
func (m *Module) Init() error {
	if err := repository.Migrate(m.db); err != nil {
		return err
	}

	repo := repository.NewC2MRepository(m.db)
	svc := service.NewC2MService(repo)
	m.handler = api.NewHandler(svc)
	return nil
}

// RegisterRoutes registers HTTP routes.
func (m *Module) RegisterRoutes() {
	if m.handler == nil {
		panic("C2M module not initialized")
	}
	m.handler.RegisterRoutes(m.router)
}

// ProvideHandler exposes the handler for external registration if needed.
func (m *Module) ProvideHandler() *api.Handler {
	return m.handler
}
