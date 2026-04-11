// Package dex provides DEX module integration with Vertex Protocol
package dex

import (
	"context"
	"log/slog"

	"gaas-platform/backend/internal/dex/api"
	"gaas-platform/backend/internal/dex/matching"
	"gaas-platform/backend/internal/dex/orderbook"
	"gaas-platform/backend/internal/dex/repository"
	"gaas-platform/backend/internal/dex/service"
	"gaas-platform/backend/internal/dex/types"
	"gaas-platform/backend/internal/dex/websocket"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents DEX module
type Module struct {
	db               *gorm.DB
	service          service.DEXService
	handler          *api.Handler
	matchingEngine   *matching.Engine
	orderbookManager *orderbook.Manager
	pairManager      *matching.PairManager
	websocketHub     *websocket.Hub
	logger           *slog.Logger
}

// NewModule creates a new DEX module
func NewModule(db *gorm.DB, logger *slog.Logger) *Module {
	if logger == nil {
		logger = slog.Default()
	}

	// Auto-migrate types
	db.AutoMigrate(
		&types.Order{},
		&types.Trade{},
		&types.OrderBook{},
		&types.Pool{},
		&types.Liquidity{},
		&types.Price{},
		&types.TradingPair{},
	)

	// Initialize repositories
	repo := repository.NewGormRepository(db)

	// Initialize services
	svc := service.NewDEXService(repo, logger)

	// Initialize order book manager
	obm := orderbook.NewManager(logger)

	// Initialize pair manager
	pm := matching.NewPairManager(logger)
	pm.InitializeDefaultPairs()

	// Initialize matching engine
	engine := matching.NewEngine(obm, pm, logger)

	// Initialize WebSocket hub
	hub := websocket.NewHub(logger)

	// Initialize handler
	handler := api.NewHandler(svc, engine, obm)

	return &Module{
		db:               db,
		service:          svc,
		handler:          handler,
		matchingEngine:   engine,
		orderbookManager: obm,
		pairManager:      pm,
		websocketHub:     hub,
		logger:           logger,
	}
}

// Start starts the DEX module
func (m *Module) Start(ctx context.Context) error {
	m.logger.Info("starting DEX module")

	// Start matching engine
	m.matchingEngine.Start(ctx)

	// Start WebSocket hub
	go m.websocketHub.Run(ctx)

	// Start trade broadcast goroutine
	go m.broadcastTrades(ctx)

	m.logger.Info("DEX module started")
	return nil
}

// Stop stops the DEX module
func (m *Module) Stop() error {
	m.logger.Info("stopping DEX module")
	m.matchingEngine.Stop()
	return nil
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	// Register HTTP routes
	m.handler.RegisterRoutes(router)

	// Register WebSocket route
	router.GET("/dex/ws", m.websocketHub.HandleWebSocket)
}

// GetMatchingEngine returns the matching engine
func (m *Module) GetMatchingEngine() *matching.Engine {
	return m.matchingEngine
}

// GetOrderBookManager returns the order book manager
func (m *Module) GetOrderBookManager() *orderbook.Manager {
	return m.orderbookManager
}

// GetPairManager returns the pair manager
func (m *Module) GetPairManager() *matching.PairManager {
	return m.pairManager
}

// GetWebSocketHub returns the WebSocket hub
func (m *Module) GetWebSocketHub() *websocket.Hub {
	return m.websocketHub
}

// broadcastTrades broadcasts trades to WebSocket clients
func (m *Module) broadcastTrades(ctx context.Context) {
	tradeCh := m.matchingEngine.GetTradeChannel()

	for {
		select {
		case <-ctx.Done():
			return
		case trade := <-tradeCh:
			if trade != nil {
				m.websocketHub.BroadcastTrade(trade.Pair, trade)
			}
		}
	}
}
