// Package api provides HTTP handlers for billing API
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/billing/service"
	"gaas-platform/backend/internal/billing/types"

	"github.com/gin-gonic/gin"
)

// Handler handles billing API requests
type Handler struct {
	service service.BillingService
}

// NewHandler creates a new billing handler
func NewHandler(service service.BillingService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers billing routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Wallet routes
	wallet := router.Group("/wallet")
	{
		wallet.GET("", h.GetWallet)
		wallet.POST("/deposit", h.Deposit)
		wallet.POST("/withdraw", h.Withdraw)
		wallet.GET("/transactions", h.ListTransactions)
	}

	// Charge routes
	charges := router.Group("/charges")
	{
		charges.GET("", h.ListCharges)
		charges.GET("/:id", h.GetCharge)
		charges.POST("", h.CreateCharge)
		charges.POST("/:id/pay", h.PayCharge)
	}

	// Usage routes
	usage := router.Group("/usage")
	{
		usage.POST("", h.RecordUsage)
	}
}

// GetWallet gets user's wallet
func (h *Handler) GetWallet(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	wallet, err := h.service.GetWallet(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": wallet})
}

// DepositRequest represents deposit request
type DepositRequest struct {
	Amount   float64 `json:"amount" binding:"required,gt=0"`
	Currency string  `json:"currency"`
}

// Deposit adds funds to wallet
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

	var err error
	if req.Currency != "" {
		err = h.service.DepositWithCurrency(c.Request.Context(), userID, req.Amount, req.Currency)
	} else {
		err = h.service.Deposit(c.Request.Context(), userID, req.Amount)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "deposit successful"})
}

// WithdrawRequest represents withdraw request
type WithdrawRequest struct {
	Amount   float64 `json:"amount" binding:"required,gt=0"`
	Currency string  `json:"currency"`
}

// Withdraw removes funds from wallet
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

	var err error
	if req.Currency != "" {
		err = h.service.WithdrawWithCurrency(c.Request.Context(), userID, req.Amount, req.Currency)
	} else {
		err = h.service.Withdraw(c.Request.Context(), userID, req.Amount)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "withdrawal successful"})
}

// ListTransactions lists wallet transactions
func (h *Handler) ListTransactions(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	transactions, total, err := h.service.ListTransactions(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": transactions,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// CreateChargeRequest represents create charge request
type CreateChargeRequest struct {
	ResourceType  types.ResourceType `json:"resource_type" binding:"required"`
	ResourceID    string             `json:"resource_id"`
	Amount        float64            `json:"amount" binding:"required,gt=0"`
	Currency      string             `json:"currency"`
	PaymentMethod types.PaymentMethod `json:"payment_method"`
	Description   string             `json:"description"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// CreateCharge creates a new charge
func (h *Handler) CreateCharge(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreateChargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.CreateChargeRequest{
		UserID:        userID,
		ResourceType:  req.ResourceType,
		ResourceID:    req.ResourceID,
		Amount:        req.Amount,
		Currency:      req.Currency,
		PaymentMethod: req.PaymentMethod,
		Description:   req.Description,
		Metadata:      req.Metadata,
	}

	charge, err := h.service.CreateCharge(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": charge})
}

// GetCharge gets a charge by ID
func (h *Handler) GetCharge(c *gin.Context) {
	chargeID := c.Param("id")
	if chargeID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "charge ID is required"})
		return
	}

	charge, err := h.service.GetCharge(c.Request.Context(), chargeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": charge})
}

// ListCharges lists user's charges
func (h *Handler) ListCharges(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	charges, err := h.service.ListCharges(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": charges,
		"meta": gin.H{
			"total": len(charges),
		},
	})
}

// PayCharge processes payment for a charge
func (h *Handler) PayCharge(c *gin.Context) {
	chargeID := c.Param("id")
	if chargeID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "charge ID is required"})
		return
	}

	if err := h.service.ProcessCharge(c.Request.Context(), chargeID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "payment successful"})
}

// RecordUsageRequest represents record usage request
type RecordUsageRequest struct {
	ResourceType types.ResourceType `json:"resource_type" binding:"required"`
	ResourceID   string             `json:"resource_id"`
	Amount       float64            `json:"amount" binding:"required,gt=0"`
	Unit         string             `json:"unit"`
}

// RecordUsage records resource usage
func (h *Handler) RecordUsage(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req RecordUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.RecordUsageRequest{
		UserID:       userID,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		Amount:       req.Amount,
		Unit:         req.Unit,
	}

	if err := h.service.RecordUsage(c.Request.Context(), svcReq); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "usage recorded"})
}

// GetUserBilling gets user billing summary
func (h *Handler) GetUserBilling(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusOK, gin.H{
			"balance":       0,
			"currency":      "AIZC",
			"total_spent":   0,
			"total_deposit": 0,
		})
		return
	}

	wallet, err := h.service.GetWallet(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"balance":       0,
			"currency":      "AIZC",
			"total_spent":   0,
			"total_deposit": 0,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"balance":       wallet.AIZCBalance,
		"currency":      "AIZC",
		"total_spent":   wallet.TotalSpent,
		"total_deposit": wallet.TotalDeposited,
	})
}

// GetUserUsage gets user usage statistics
func (h *Handler) GetUserUsage(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusOK, gin.H{
			"period":        "monthly",
			"api_calls":     0,
			"storage_gb":    0,
			"compute_hours": 0,
		})
		return
	}

	stats, err := h.service.GetUsageStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"period":        "monthly",
			"api_calls":     0,
			"storage_gb":    0,
			"compute_hours": 0,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"period":        stats.Period,
		"api_calls":     stats.APICalls,
		"storage_gb":    stats.StorageGB,
		"compute_hours": stats.ComputeHours,
	})
}

// GetUserInvoices gets user invoices
func (h *Handler) GetUserInvoices(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusOK, gin.H{
			"items": []interface{}{},
			"total": 0,
		})
		return
	}

	charges, err := h.service.ListCharges(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"items": []interface{}{},
			"total": 0,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": charges,
		"total": len(charges),
	})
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
