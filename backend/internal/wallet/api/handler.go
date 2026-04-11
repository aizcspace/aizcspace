package api

import (
	"context"
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/wallet/domain"

	"github.com/gin-gonic/gin"
)

// WalletServiceInterface 钱包服务接口（用于解耦）
type WalletServiceInterface interface {
	GetByUserID(ctx context.Context, userID string) (*domain.Wallet, error)
	GetBalance(ctx context.Context, userID string) (*domain.Balance, error)
	GetTransactions(ctx context.Context, userID string, limit, offset int) ([]domain.WalletTx, error)
	ExportKey(ctx context.Context, userID, password string) (string, error)
	Backup(ctx context.Context, userID, password string) (map[string]interface{}, error)
}

// TransferServiceInterface 转账服务接口
type TransferServiceInterface interface {
	Transfer(ctx context.Context, userID, toAddress string, amount int64, token, memo string) (*domain.WalletTx, error)
	Withdraw(ctx context.Context, userID, toAddress string, amount int64, token string) (*domain.WalletTx, error)
}

// SubWalletServiceInterface 子钱包服务接口
type SubWalletServiceInterface interface {
	Create(ctx context.Context, userID string, resourceType domain.ResourceType) (*domain.SubWallet, error)
	GetByID(ctx context.Context, userID, id string) (*domain.SubWallet, error)
	ListByUserID(ctx context.Context, userID string) ([]domain.SubWallet, error)
}

// Handler API处理器
type Handler struct {
	walletSvc    WalletServiceInterface
	transferSvc  TransferServiceInterface
	subwalletSvc SubWalletServiceInterface
}

// NewHandler 创建API处理器
func NewHandler(walletSvc WalletServiceInterface, transferSvc TransferServiceInterface, subwalletSvc SubWalletServiceInterface) *Handler {
	return &Handler{
		walletSvc:    walletSvc,
		transferSvc:  transferSvc,
		subwalletSvc: subwalletSvc,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	wallet := r.Group("/wallet")
	{
		wallet.GET("", h.GetMyWallet)
		wallet.GET("/balance", h.GetBalance)
		wallet.GET("/transactions", h.GetTransactions)

		// 子钱包
		wallet.GET("/sub-wallets", h.ListSubWallets)
		wallet.POST("/sub-wallets", h.CreateSubWallet)
		wallet.GET("/sub-wallets/:id", h.GetSubWallet)

		// 转账
		wallet.POST("/transfer", h.Transfer)
		wallet.POST("/withdraw", h.Withdraw)

		// 安全
		wallet.POST("/export", h.ExportKey)
		wallet.POST("/backup", h.Backup)
	}
}

// GetMyWallet 获取我的钱包
func (h *Handler) GetMyWallet(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	w, err := h.walletSvc.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	if w == nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "wallet not found"})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: FromDomainWallet(w)})
}

// GetBalance 获取余额
func (h *Handler) GetBalance(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	balance, err := h.walletSvc.GetBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: FromDomainBalance(balance)})
}

// GetTransactions 获取交易历史
func (h *Handler) GetTransactions(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 64)
	offset, _ := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64)

	txs, err := h.walletSvc.GetTransactions(c.Request.Context(), userID, int(limit), int(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	// 转换
	result := make([]*WalletTx, len(txs))
	for i, tx := range txs {
		result[i] = FromDomainWalletTx(&tx)
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: result})
}

// ListSubWallets 获取子钱包列表
func (h *Handler) ListSubWallets(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	subWallets, err := h.subwalletSvc.ListByUserID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	// 转换
	result := make([]*SubWallet, len(subWallets))
	for i, sw := range subWallets {
		result[i] = FromDomainSubWallet(&sw)
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: result})
}

// CreateSubWallet 创建子钱包
func (h *Handler) CreateSubWallet(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req CreateSubWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request", Details: err.Error()})
		return
	}

	subWallet, err := h.subwalletSvc.Create(c.Request.Context(), userID, domain.ResourceType(req.ResourceType))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: FromDomainSubWallet(subWallet)})
}

// GetSubWallet 获取子钱包详情
func (h *Handler) GetSubWallet(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	id := c.Param("id")
	subWallet, err := h.subwalletSvc.GetByID(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	if subWallet == nil {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "sub wallet not found"})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: FromDomainSubWallet(subWallet)})
}

// Transfer 转账
func (h *Handler) Transfer(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request", Details: err.Error()})
		return
	}

	tx, err := h.transferSvc.Transfer(c.Request.Context(), userID, req.ToAddress, req.Amount, req.Token, req.Memo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: FromDomainWalletTx(tx)})
}

// Withdraw 提现
func (h *Handler) Withdraw(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request", Details: err.Error()})
		return
	}

	tx, err := h.transferSvc.Withdraw(c.Request.Context(), userID, req.ToAddress, req.Amount, req.Token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: FromDomainWalletTx(tx)})
}

// ExportKey 导出私钥
func (h *Handler) ExportKey(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req ExportKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request", Details: err.Error()})
		return
	}

	key, err := h.walletSvc.ExportKey(c.Request.Context(), userID, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: gin.H{"private_key": key}})
}

// Backup 钱包备份
func (h *Handler) Backup(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "unauthorized"})
		return
	}

	var req BackupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request", Details: err.Error()})
		return
	}

	backup, err := h.walletSvc.Backup(c.Request.Context(), userID, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "success", Data: backup})
}
