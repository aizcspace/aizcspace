// Package financial provides AI financial workbench module with AIZC CLI integration
package financial

import (
	"log"
	"os"
	"time"

	"gaas-platform/backend/internal/financial/aizc"
	"gaas-platform/backend/internal/financial/domain"
	"gaas-platform/backend/internal/financial/handler"
	"gaas-platform/backend/internal/financial/repository"
	"gaas-platform/backend/internal/financial/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents financial module with AIZC integration
type Module struct {
	db           *gorm.DB
	handler      *handler.Handler
	aizcHandler  *handler.AIZCHandler
}

// NewModule creates a new financial module with AIZC CLI integration
func NewModule(db *gorm.DB) *Module {
	// Initialize repositories
	strategyRepo := repository.NewStrategyRepository(db)
	agentRepo := repository.NewAgentRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	positionRepo := repository.NewPositionRepository(db)
	tradeRepo := repository.NewTradeRepository(db)
	backtestRepo := repository.NewBacktestResultRepository(db)
	logRepo := repository.NewAgentLogRepository(db)

	// Initialize AIZC client
	aizcCLIPath := os.Getenv("AIZC_CLI_PATH")
	if aizcCLIPath == "" {
		aizcCLIPath = "aizc"
	}
	aizcClient := aizc.NewClient(aizcCLIPath)
	if timeout := os.Getenv("AIZC_TIMEOUT"); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			aizcClient.SetTimeout(d)
		}
	}
	log.Printf("AIZC CLI configured: path=%s", aizcCLIPath)

	// Initialize services
	strategyService := service.NewStrategyService(strategyRepo)
	agentService := service.NewAgentService(agentRepo, strategyRepo, orderRepo, positionRepo, tradeRepo, logRepo)
	orderService := service.NewOrderService(orderRepo, positionRepo, tradeRepo)
	backtestService := service.NewBacktestService(backtestRepo, strategyRepo)

	// Initialize AIZC service with simulated execution engine
	executionEngine := &service.SimulatedExecutionEngine{}
	aizcService := service.NewAIZCService(aizcClient, strategyRepo, agentRepo, orderRepo, positionRepo, tradeRepo, executionEngine)

	// Initialize handlers
	h := handler.NewHandler(strategyService, agentService, orderService, backtestService)
	aizcHandler := handler.NewAIZCHandler(aizcService)

	return &Module{
		db:          db,
		handler:     h,
		aizcHandler: aizcHandler,
	}
}

// RegisterRoutes registers financial routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
	m.aizcHandler.RegisterRoutes(router)
	log.Println("Financial module routes registered (including AIZC routes)")
}

// AutoMigrate auto-migrates financial models
func (m *Module) AutoMigrate() error {
	return m.db.AutoMigrate(
		&domain.Strategy{},
		&domain.Agent{},
		&domain.Order{},
		&domain.Position{},
		&domain.Trade{},
		&domain.BacktestResult{},
		&domain.AgentLog{},
	)
}
