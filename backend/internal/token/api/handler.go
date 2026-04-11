// Package api provides HTTP API handlers for token module
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/token/service"
	"gaas-platform/backend/internal/token/types"

	"github.com/gin-gonic/gin"
)

// Handler handles token API requests
type Handler struct {
	service service.TokenService
}

// NewHandler creates a new token handler
func NewHandler(service service.TokenService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers token routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	tokens := router.Group("/tokens")
	{
		// Balance endpoints
		tokens.GET("/balance", h.GetBalance)
		tokens.GET("/balances", h.GetBalances)

		// Transaction endpoints
		tokens.POST("/deposit", h.Deposit)
		tokens.POST("/withdraw", h.Withdraw)
		tokens.POST("/transfer", h.Transfer)
		tokens.POST("/purchase", h.Purchase)
		tokens.GET("/transactions", h.ListTransactions)

		// Staking endpoints
		tokens.POST("/stake", h.Stake)
		tokens.POST("/unstake/:id", h.Unstake)
		tokens.GET("/stakings", h.ListStakings)
		tokens.GET("/stakings/:id", h.GetStaking)
	}
}

// GetBalanceRequest represents get balance request
type GetBalanceRequest struct {
	TokenType types.TokenType `form:"token_type" binding:"required"`
}

// GetBalance gets user's balance
func (h *Handler) GetBalance(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req GetBalanceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	balance, err := h.service.GetBalance(c.Request.Context(), userID, req.TokenType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": balance})
}

// GetBalances gets all balances for user
func (h *Handler) GetBalances(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	balances, err := h.service.GetBalances(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": balances})
}

// DepositRequest represents deposit request
type DepositRequest struct {
	TokenType types.TokenType `json:"token_type" binding:"required"`
	Amount    float64         `json:"amount" binding:"required,gt=0"`
}

// Deposit handles deposit
func (h *Handler) Deposit(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	tx, err := h.service.Deposit(c.Request.Context(), userID, req.TokenType, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": tx})
}

// WithdrawRequest represents withdraw request
type WithdrawRequest struct {
	TokenType types.TokenType `json:"token_type" binding:"required"`
	Amount    float64         `json:"amount" binding:"required,gt=0"`
}

// Withdraw handles withdraw
func (h *Handler) Withdraw(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	tx, err := h.service.Withdraw(c.Request.Context(), userID, req.TokenType, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tx})
}

// TransferRequest represents transfer request
type TransferRequest struct {
	ToUserID  string          `json:"to_user_id" binding:"required"`
	TokenType types.TokenType `json:"token_type" binding:"required"`
	Amount    float64         `json:"amount" binding:"required,gt=0"`
}

// Transfer handles transfer
func (h *Handler) Transfer(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	tx, err := h.service.Transfer(c.Request.Context(), userID, req.ToUserID, req.TokenType, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tx})
}

// PurchaseRequest represents purchase request
type PurchaseRequest struct {
	TokenType  types.TokenType `json:"token_type" binding:"required"`
	Amount     float64         `json:"amount" binding:"required,gt=0"`
	ResourceID string          `json:"resource_id" binding:"required"`
}

// Purchase handles purchase
func (h *Handler) Purchase(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req PurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	tx, err := h.service.Purchase(c.Request.Context(), userID, req.TokenType, req.Amount, req.ResourceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tx})
}

// ListTransactions lists transactions
func (h *Handler) ListTransactions(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	txs, total, err := h.service.ListTransactions(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": txs,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// StakeRequest represents stake request
type StakeRequest struct {
	TokenType types.TokenType `json:"token_type" binding:"required"`
	Amount    float64         `json:"amount" binding:"required,gt=0"`
	Period    int             `json:"period" binding:"required,gt=0"` // days
}

// Stake handles staking
func (h *Handler) Stake(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req StakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	staking, err := h.service.Stake(c.Request.Context(), userID, req.TokenType, req.Amount, req.Period)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": staking})
}

// Unstake handles unstaking
func (h *Handler) Unstake(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "staking ID is required"})
		return
	}

	if err := h.service.Unstake(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "unstaked successfully"})
}

// ListStakings lists stakings
func (h *Handler) ListStakings(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	stakings, total, err := h.service.ListStakings(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": stakings,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// GetStaking gets staking by ID
func (h *Handler) GetStaking(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "staking ID is required"})
		return
	}

	staking, err := h.service.GetStaking(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if staking == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "staking not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": staking})
}

// Helper functions

func getUserID(c *gin.Context) string {
	if userID := c.GetHeader("X-User-ID"); userID != "" {
		return userID
	}
	if userID, exists := c.Get("userID"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	return ""
}
