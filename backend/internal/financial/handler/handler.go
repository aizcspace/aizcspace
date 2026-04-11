// Package handler provides HTTP handlers for financial module
package handler

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/financial/domain"
	"gaas-platform/backend/internal/financial/service"

	"github.com/gin-gonic/gin"
)

// Handler handles financial API requests
type Handler struct {
	strategyService *service.StrategyService
	agentService    *service.AgentService
	orderService    *service.OrderService
	backtestService *service.BacktestService
}

// NewHandler creates a new financial handler
func NewHandler(
	strategyService *service.StrategyService,
	agentService *service.AgentService,
	orderService *service.OrderService,
	backtestService *service.BacktestService,
) *Handler {
	return &Handler{
		strategyService: strategyService,
		agentService:    agentService,
		orderService:    orderService,
		backtestService: backtestService,
	}
}

// RegisterRoutes registers financial routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	financial := router.Group("/financial")
	{
		// Strategy routes
		strategies := financial.Group("/strategies")
		{
			strategies.POST("", h.createStrategy)
			strategies.GET("", h.listStrategies)
			strategies.GET("/templates", h.getStrategyTemplates)
			strategies.GET("/:id", h.getStrategy)
			strategies.PUT("/:id", h.updateStrategy)
			strategies.DELETE("/:id", h.deleteStrategy)
			strategies.POST("/:id/backtest", h.backtestStrategy)
		}

		// Agent routes
		agents := financial.Group("/agents")
		{
			agents.POST("", h.createAgent)
			agents.GET("", h.listAgents)
			agents.GET("/:id", h.getAgent)
			agents.POST("/:id/start", h.startAgent)
			agents.POST("/:id/stop", h.stopAgent)
			agents.POST("/:id/pause", h.pauseAgent)
			agents.DELETE("/:id", h.deleteAgent)
			agents.GET("/:id/logs", h.getAgentLogs)
		}

		// Order routes
		orders := financial.Group("/orders")
		{
			orders.POST("", h.createOrder)
			orders.GET("", h.listOrders)
			orders.GET("/:id", h.getOrder)
		}

		// Position routes
		financial.GET("/positions", h.getPositions)

		// P&L routes
		financial.GET("/pnl", h.getPnLStats)

		// Backtest routes
		financial.GET("/backtests", h.listBacktestResults)
		financial.GET("/backtests/:id", h.getBacktestResult)

		// Market data routes
		financial.GET("/market/price", h.getMarketPrice)
		financial.GET("/market/klines", h.getKlines)
	}
}

// Strategy handlers

func (h *Handler) createStrategy(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.CreateStrategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	strategy, err := h.strategyService.CreateStrategy(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, strategy)
}

func (h *Handler) getStrategy(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	strategy, err := h.strategyService.GetStrategy(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
		return
	}

	c.JSON(http.StatusOK, strategy)
}

func (h *Handler) listStrategies(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	page := 1
	pageSize := 20
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 {
			pageSize = v
		}
	}

	strategies, total, err := h.strategyService.ListStrategies(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  strategies,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *Handler) updateStrategy(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	var req service.UpdateStrategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	strategy, err := h.strategyService.UpdateStrategy(c.Request.Context(), userID, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, strategy)
}

func (h *Handler) deleteStrategy(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	if err := h.strategyService.DeleteStrategy(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) getStrategyTemplates(c *gin.Context) {
	templates := h.strategyService.GetStrategyTemplates()
	c.JSON(http.StatusOK, gin.H{"templates": templates})
}

func (h *Handler) backtestStrategy(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	var req service.RunBacktestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.StrategyID = id

	result, err := h.backtestService.RunBacktest(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Agent handlers

func (h *Handler) createAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.CreateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agent, err := h.agentService.CreateAgent(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, agent)
}

func (h *Handler) getAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	agent, err := h.agentService.GetAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	c.JSON(http.StatusOK, agent)
}

func (h *Handler) listAgents(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	page := 1
	pageSize := 20
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 {
			pageSize = v
		}
	}

	agents, total, err := h.agentService.ListAgents(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  agents,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *Handler) startAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	agent, err := h.agentService.StartAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agent)
}

func (h *Handler) stopAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	agent, err := h.agentService.StopAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agent)
}

func (h *Handler) pauseAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	agent, err := h.agentService.PauseAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agent)
}

func (h *Handler) deleteAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	if err := h.agentService.DeleteAgent(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) getAgentLogs(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	page := 1
	pageSize := 50
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 {
			pageSize = v
		}
	}

	level := c.Query("level")

	logs, total, err := h.agentService.GetAgentLogs(c.Request.Context(), userID, id, level, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  logs,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// Order handlers

func (h *Handler) createOrder(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.orderService.CreateOrder(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *Handler) getOrder(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	order, err := h.orderService.GetOrder(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	c.JSON(http.StatusOK, order)
}

func (h *Handler) listOrders(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	agentID := c.Query("agent_id")
	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id is required"})
		return
	}

	page := 1
	pageSize := 20
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 {
			pageSize = v
		}
	}

	orders, total, err := h.orderService.ListOrders(c.Request.Context(), userID, agentID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  orders,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *Handler) getPositions(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	agentID := c.Query("agent_id")
	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id is required"})
		return
	}

	positions, err := h.orderService.GetPositions(c.Request.Context(), userID, agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": positions})
}

func (h *Handler) getPnLStats(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	agentID := c.Query("agent_id")
	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id is required"})
		return
	}

	stats, err := h.orderService.GetPnLStats(c.Request.Context(), userID, agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// Backtest handlers

func (h *Handler) listBacktestResults(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	strategyID := c.Query("strategy_id")
	if strategyID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "strategy_id is required"})
		return
	}

	page := 1
	pageSize := 20
	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v > 0 {
			pageSize = v
		}
	}

	results, total, err := h.backtestService.ListBacktestResults(c.Request.Context(), userID, strategyID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  results,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *Handler) getBacktestResult(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	result, err := h.backtestService.GetBacktestResult(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "backtest result not found"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Market data handlers

func (h *Handler) getMarketPrice(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		symbol = "BTC/USDT"
	}

	// Mock market data
	price := 65000.0
	if symbol == "ETH/USDT" {
		price = 3500.0
	}

	c.JSON(http.StatusOK, domain.MarketData{
		Symbol:    symbol,
		Price:     price,
		Change24h: 2.5,
		Volume24h: 1000000000,
		High24h:   price + 1000,
		Low24h:    price - 1000,
		Timestamp: time.Now().Unix(),
	})
}

func (h *Handler) getKlines(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		symbol = "BTC/USDT"
	}
	timeframe := c.Query("timeframe")
	if timeframe == "" {
		timeframe = "1h"
	}

	// Mock kline data
	var klines []domain.Kline
	basePrice := 65000.0
	if symbol == "ETH/USDT" {
		basePrice = 3500.0
	}

	now := time.Now().Unix()
	for i := 0; i < 100; i++ {
		open := basePrice + float64(i*10)
		klines = append(klines, domain.Kline{
			Symbol:    symbol,
			Open:      open,
			High:      open + 50,
			Low:       open - 50,
			Close:     open + 10,
			Volume:    1000000,
			Timestamp: now - int64((100-i)*3600),
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": klines})
}
