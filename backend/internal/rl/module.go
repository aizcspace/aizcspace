// Package rl provides reinforcement learning capabilities for GAAS Platform
//
// This module implements RL algorithms (PPO, DQN) for trading strategy optimization.
// It integrates with the financial module for backtesting and market data.
//
// Basic usage:
//
//	// Create service
//	dataProvider := rl.NewFinancialMarketDataProvider(marketProvider)
//	service := rl.NewService(dataProvider)
//
//	// Start training
//	status, err := service.StartTraining(ctx, &rl.StartTrainingRequest{
//	    Algorithm: "ppo",
//	    Symbol:    "BTC/USDT",
//	    Episodes:  1000,
//	})
//
//	// Run backtest
//	result, err := service.RunBacktest(ctx, &rl.RunBacktestRequest{
//	    ModelID:   modelID,
//	    Symbol:    "BTC/USDT",
//	    StartTime: start,
//	    EndTime:   end,
//	})
//
// API Endpoints:
//   POST /api/v1/rl/train           - Start training
//   GET  /api/v1/rl/train/:id       - Get training status
//   POST /api/v1/rl/train/:id/stop  - Stop training
//   GET  /api/v1/rl/train           - List training jobs
//   GET  /api/v1/rl/models          - List models
//   GET  /api/v1/rl/models/:id      - Get model
//   POST /api/v1/rl/models/:id/deploy   - Deploy model
//   POST /api/v1/rl/models/:id/undeploy - Undeploy model
//   DELETE /api/v1/rl/models/:id    - Delete model
//   POST /api/v1/rl/predict         - Make prediction
//   POST /api/v1/rl/backtest        - Run backtest
//
package rl

import (
	"context"

	"gaas-platform/backend/internal/financial/market"
)

// Module provides the RL module interface
type Module struct {
	Service *Service
	Handler *Handler
}

// NewModule creates a new RL module
func NewModule(marketProvider market.DataProvider) *Module {
	dataProvider := NewFinancialMarketDataProvider(marketProvider)
	service := NewService(dataProvider)
	handler := NewHandler(service)

	return &Module{
		Service: service,
		Handler: handler,
	}
}

// Initialize initializes the module
func (m *Module) Initialize(ctx context.Context) error {
	// Any initialization logic
	return nil
}

// Shutdown shuts down the module
func (m *Module) Shutdown(ctx context.Context) error {
	// Any cleanup logic
	return nil
}
