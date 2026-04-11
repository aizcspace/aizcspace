// 代币系统 API 处理器
// GAAS Backend HTTP Handler

package token

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler 代币 HTTP 处理器
type Handler struct {
	service *Service
}

// NewHandler 创建处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// 钱包
	r.GET("/wallet", h.GetWallet)
	r.POST("/wallet/transfer", h.Transfer)

	// 余额
	r.GET("/balance/:token", h.GetBalance)

	// 交易历史
	r.GET("/transactions", h.GetTransactions)
	r.GET("/transactions/:id", h.GetTransactionDetail)
}

// WalletResponse 钱包响应
type WalletResponse struct {
	ID     string  `json:"id"`
	UserID string  `json:"user_id"`
	AIZC   float64 `json:"aizc"`
	AIT    float64 `json:"ait"`
}

// GetWallet 获取钱包信息
func (h *Handler) GetWallet(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	wallet, err := h.service.GetOrCreateWallet(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, WalletResponse{
		ID:     wallet.ID,
		UserID: wallet.UserID,
		AIZC:   wallet.AIZC,
		AIT:    wallet.AIT,
	})
}

// GetBalance 获取余额
func (h *Handler) GetBalance(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	tokenType := TokenType(c.Param("token"))
	if tokenType != TokenTypeAIZC && tokenType != TokenTypeAIT {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid token type"})
		return
	}

	balance, err := h.service.GetBalance(c.Request.Context(), userID, tokenType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token_type": tokenType,
		"balance":    balance,
	})
}

// TransferRequest 转账请求
type TransferRequest struct {
	ToUserID    string    `json:"to_user_id" binding:"required"`
	TokenType   TokenType `json:"token_type" binding:"required"`
	Amount      float64   `json:"amount" binding:"required,gt=0"`
	Description string    `json:"description"`
}

// Transfer 转账
func (h *Handler) Transfer(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := h.service.Transfer(c.Request.Context(), userID, req.ToUserID, req.TokenType, req.Amount, req.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tx)
}

// GetTransactions 获取交易历史
func (h *Handler) GetTransactions(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	tokenType := TokenType(c.Query("token_type"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	transactions, total, err := h.service.GetTransactionHistory(c.Request.Context(), userID, tokenType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": transactions,
		"meta": gin.H{
			"page":       page,
			"page_size":  pageSize,
			"total":      total,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// GetTransactionDetail 获取交易详情
func (h *Handler) GetTransactionDetail(c *gin.Context) {
	// 简化实现，实际应从数据库查询
	c.JSON(http.StatusOK, gin.H{"message": "transaction detail"})
}
