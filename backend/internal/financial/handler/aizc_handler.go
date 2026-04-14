// Package handler provides AIZC-driven HTTP handlers
package handler

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/financial/agent"
	"gaas-platform/backend/internal/financial/service"

	"github.com/gin-gonic/gin"
)

// AIZCHandler handles AIZC-driven financial API requests
type AIZCHandler struct {
	aizcService *service.AIZCService
}

// NewAIZCHandler creates a new AIZC handler
func NewAIZCHandler(aizcService *service.AIZCService) *AIZCHandler {
	return &AIZCHandler{aizcService: aizcService}
}

// RegisterRoutes registers AIZC-driven routes
func (h *AIZCHandler) RegisterRoutes(router *gin.RouterGroup) {
	aizc := router.Group("/financial/aizc")
	{
		// Strategy routes (AIZC-driven)
		strategies := aizc.Group("/strategies")
		{
			strategies.POST("", h.createStrategy)
			strategies.GET("", h.listStrategies)
			strategies.GET("/:id", h.getStrategy)
			strategies.POST("/:id/backtest", h.runBacktest)
		}

		// Agent routes (AIZC-driven)
		agents := aizc.Group("/agents")
		{
			agents.POST("", h.createAgent)
			agents.GET("", h.listAgents)
			agents.GET("/:id", h.getAgent)
			agents.POST("/:id/start", h.startAgent)
			agents.POST("/:id/stop", h.stopAgent)
			agents.POST("/:id/pause", h.pauseAgent)
			agents.GET("/:id/decisions", h.getAgentDecisions)
		}

		// Market analysis
		analysis := aizc.Group("/analysis")
		{
			analysis.GET("/market", h.analyzeMarket)
			analysis.GET("/sentiment", h.analyzeSentiment)
		}

		// Trading
		trading := aizc.Group("/trading")
		{
			trading.POST("/execute", h.executeTrade)
			trading.GET("/positions", h.getPositions)
			trading.GET("/performance", h.getPerformance)
		}
	}
}

// createStrategy creates a new strategy via AIZC
func (h *AIZCHandler) createStrategy(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.CreateStrategyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	strategy, err := h.aizcService.CreateStrategy(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, strategy)
}

// listStrategies lists strategies
func (h *AIZCHandler) listStrategies(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	// Use traditional service for listing
	strategies, total, err := h.aizcService.ListStrategies(c.Request.Context(), userID, page, pageSize)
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

// getStrategy gets a strategy
func (h *AIZCHandler) getStrategy(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	// Use traditional service for getting strategy
	strategy, err := h.aizcService.GetStrategy(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy not found"})
		return
	}

	c.JSON(http.StatusOK, strategy)
}

// runBacktest runs backtest via AIZC
func (h *AIZCHandler) runBacktest(c *gin.Context) {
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

	result, err := h.aizcService.RunBacktest(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// createAgent creates a trading agent via AIZC
func (h *AIZCHandler) createAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.CreateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agent, err := h.aizcService.CreateAgent(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, agent)
}

// listAgents lists trading agents
func (h *AIZCHandler) listAgents(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	agents, err := h.aizcService.ListAgents(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": agents})
}

// getAgent gets an agent
func (h *AIZCHandler) getAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	agent, err := h.aizcService.GetAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// startAgent starts a trading agent
func (h *AIZCHandler) startAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	agent, err := h.aizcService.StartAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// stopAgent stops a trading agent
func (h *AIZCHandler) stopAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	agent, err := h.aizcService.StopAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// pauseAgent pauses a trading agent
func (h *AIZCHandler) pauseAgent(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	// For now, pause is same as stop
	agent, err := h.aizcService.StopAgent(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// getAgentDecisions gets agent trading decisions
func (h *AIZCHandler) getAgentDecisions(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}
	id := c.Param("id")

	decisions, err := h.aizcService.GetAgentDecisions(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"agent_id":  id,
		"decisions": decisions,
	})
}

// analyzeMarket performs market analysis
func (h *AIZCHandler) analyzeMarket(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		symbol = "BTC/USDT"
	}

	result, err := h.aizcService.AnalyzeMarket(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"symbol":   symbol,
		"analysis": result,
	})
}

// analyzeSentiment performs sentiment analysis
func (h *AIZCHandler) analyzeSentiment(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		symbol = "BTC/USDT"
	}

	result, err := h.aizcService.AnalyzeSentiment(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"symbol":    symbol,
		"sentiment": result.Overall,
		"score":     result.Score,
		"details":   result,
	})
}

// executeTrade executes a trade
func (h *AIZCHandler) executeTrade(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req struct {
		AgentID string `json:"agent_id" binding:"required"`
		Action  string `json:"action" binding:"required"`
		Size    string `json:"size" binding:"required"`
		Price   string `json:"price"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	decision := &agent.TradeDecision{
		AgentID: req.AgentID,
		Action:  req.Action,
		Size:    req.Size,
		Price:   req.Price,
	}

	order, err := h.aizcService.ExecuteTrade(c.Request.Context(), userID, decision)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "executed",
		"agent_id": req.AgentID,
		"action":   req.Action,
		"size":     req.Size,
		"order":    order,
	})
}

// getPositions gets trading positions
func (h *AIZCHandler) getPositions(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	agentID := c.Query("agent_id")
	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id is required"})
		return
	}

	positions, err := h.aizcService.GetPositions(c.Request.Context(), userID, agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"agent_id":  agentID,
		"positions": positions,
	})
}

// getPerformance gets trading performance
func (h *AIZCHandler) getPerformance(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	agentID := c.Query("agent_id")
	if agentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id is required"})
		return
	}

	performance, err := h.aizcService.GetPerformance(c.Request.Context(), userID, agentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"agent_id":    agentID,
		"performance": performance,
	})
}
