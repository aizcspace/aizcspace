// Package api provides HTTP handlers for DEX API
package api

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/dex/matching"
	"gaas-platform/backend/internal/dex/orderbook"
	"gaas-platform/backend/internal/dex/service"
	"gaas-platform/backend/internal/dex/types"

	"github.com/gin-gonic/gin"
)

// Handler handles DEX API requests
type Handler struct {
	service          service.DEXService
	matchingEngine   *matching.Engine
	orderbookManager *orderbook.Manager
}

// NewHandler creates a new DEX handler
func NewHandler(service service.DEXService, engine *matching.Engine, obm *orderbook.Manager) *Handler {
	return &Handler{
		service:          service,
		matchingEngine:   engine,
		orderbookManager: obm,
	}
}

// RegisterRoutes registers DEX routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Order routes
	orders := router.Group("/dex/orders")
	{
		orders.POST("", h.CreateOrder)
		orders.GET("", h.ListOrders)
		orders.GET("/:id", h.GetOrder)
		orders.DELETE("/:id", h.CancelOrder)
	}

	// Order book routes
	router.GET("/dex/orderbook/:pair", h.GetOrderBook)
	router.GET("/dex/orderbook/:pair/depth", h.GetOrderBookDepth)
	router.GET("/dex/trades", h.ListTrades)

	// Ticker routes
	router.GET("/dex/ticker/:pair", h.GetTicker)
	router.GET("/dex/tickers", h.ListTickers)

	// Pool routes
	pools := router.Group("/dex/pools")
	{
		pools.POST("", h.CreatePool)
		pools.GET("", h.ListPools)
		pools.GET("/:pair", h.GetPool)
		pools.POST("/:id/liquidity", h.AddLiquidity)
		pools.DELETE("/liquidity/:id", h.RemoveLiquidity)
	}

	// Price routes
	router.GET("/dex/price/:token", h.GetPrice)
}

// CreateOrderRequest represents create order request
type CreateOrderRequest struct {
	Pair      string            `json:"pair" binding:"required"`
	Type      types.OrderType   `json:"type" binding:"required"`
	Side      types.OrderSide   `json:"side" binding:"required"`
	Price     float64           `json:"price"`
	Amount    float64           `json:"amount" binding:"required,gt=0"`
	ExpiresAt *time.Time        `json:"expires_at,omitempty"`
}

// CreateOrder creates a new order
func (h *Handler) CreateOrder(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.CreateOrderRequest{
		UserID:    userID,
		Pair:      req.Pair,
		Type:      req.Type,
		Side:      req.Side,
		Price:     req.Price,
		Amount:    req.Amount,
		ExpiresAt: req.ExpiresAt,
	}

	order, err := h.service.CreateOrder(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	// Try to match the order immediately
	if h.matchingEngine != nil {
		go func() {
			_, _ = h.matchingEngine.MatchOrder(order)
		}()
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": order})
}

// GetOrder gets an order by ID
func (h *Handler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "order ID is required"})
		return
	}

	order, err := h.service.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": order})
}

// ListOrders lists user's orders
func (h *Handler) ListOrders(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	orders, total, err := h.service.ListOrders(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": orders,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// CancelOrder cancels an order
func (h *Handler) CancelOrder(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "order ID is required"})
		return
	}

	if err := h.service.CancelOrder(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "order cancelled"})
}

// GetOrderBook gets order book for a pair
func (h *Handler) GetOrderBook(c *gin.Context) {
	pair := c.Param("pair")
	if pair == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "pair is required"})
		return
	}

	depth, _ := strconv.Atoi(c.DefaultQuery("depth", "20"))

	orderbook, err := h.service.GetOrderBook(c.Request.Context(), pair, depth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": orderbook})
}

// ListTrades lists user's trades
func (h *Handler) ListTrades(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	trades, total, err := h.service.ListTrades(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": trades,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// CreatePoolRequest represents create pool request
type CreatePoolRequest struct {
	Pair     string  `json:"pair" binding:"required"`
	Token0   string  `json:"token0" binding:"required"`
	Token1   string  `json:"token1" binding:"required"`
	Reserve0 float64 `json:"reserve0" binding:"required,gt=0"`
	Reserve1 float64 `json:"reserve1" binding:"required,gt=0"`
	FeeRate  float64 `json:"fee_rate"`
}

// CreatePool creates a new liquidity pool
func (h *Handler) CreatePool(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreatePoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.CreatePoolRequest{
		Pair:     req.Pair,
		Token0:   req.Token0,
		Token1:   req.Token1,
		Reserve0: req.Reserve0,
		Reserve1: req.Reserve1,
		FeeRate:  req.FeeRate,
	}

	pool, err := h.service.CreatePool(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": pool})
}

// GetPool gets a pool by pair
func (h *Handler) GetPool(c *gin.Context) {
	pair := c.Param("pair")
	if pair == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "pair is required"})
		return
	}

	pool, err := h.service.GetPool(c.Request.Context(), pair)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": pool})
}

// ListPools lists all pools
func (h *Handler) ListPools(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	pools, _, err := h.service.ListPools(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": pools})
}

// AddLiquidityRequest represents add liquidity request
type AddLiquidityRequest struct {
	Amount0 float64 `json:"amount0" binding:"required,gt=0"`
	Amount1 float64 `json:"amount1" binding:"required,gt=0"`
}

// AddLiquidity adds liquidity to a pool
func (h *Handler) AddLiquidity(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	poolID := c.Param("id")
	if poolID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "pool ID is required"})
		return
	}

	var req AddLiquidityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	svcReq := &service.AddLiquidityRequest{
		UserID:  userID,
		PoolID:  poolID,
		Amount0: req.Amount0,
		Amount1: req.Amount1,
	}

	liquidity, err := h.service.AddLiquidity(c.Request.Context(), svcReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": liquidity})
}

// RemoveLiquidity removes liquidity from a pool
func (h *Handler) RemoveLiquidity(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "liquidity ID is required"})
		return
	}

	if err := h.service.RemoveLiquidity(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "liquidity removed"})
}

// GetPrice gets token price
func (h *Handler) GetPrice(c *gin.Context) {
	token := c.Param("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "token is required"})
		return
	}

	price, err := h.service.GetPrice(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": price})
}

// GetOrderBookDepth gets order book depth
func (h *Handler) GetOrderBookDepth(c *gin.Context) {
	pair := c.Param("pair")
	if pair == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "pair is required"})
		return
	}

	book, exists := h.orderbookManager.GetBook(pair)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "order book not found"})
		return
	}

	bidPrice, bidAmount, hasBid := book.GetBestBid()
	askPrice, askAmount, hasAsk := book.GetBestAsk()

	spread := float64(0)
	if hasBid && hasAsk {
		spread = askPrice - bidPrice
	}

	c.JSON(http.StatusOK, gin.H{
		"code":       0,
		"pair":       pair,
		"best_bid":   bidPrice,
		"bid_amount": bidAmount,
		"best_ask":   askPrice,
		"ask_amount": askAmount,
		"spread":     spread,
		"has_bid":    hasBid,
		"has_ask":    hasAsk,
	})
}

// GetTicker gets ticker for a pair
func (h *Handler) GetTicker(c *gin.Context) {
	pair := c.Param("pair")
	if pair == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "pair is required"})
		return
	}

	book, exists := h.orderbookManager.GetBook(pair)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "order book not found"})
		return
	}

	bidPrice, _, hasBid := book.GetBestBid()
	askPrice, _, hasAsk := book.GetBestAsk()

	c.JSON(http.StatusOK, gin.H{
		"code":      0,
		"pair":      pair,
		"bid":       bidPrice,
		"ask":       askPrice,
		"has_bid":   hasBid,
		"has_ask":   hasAsk,
		"timestamp": time.Now(),
	})
}

// ListTickers lists all tickers
func (h *Handler) ListTickers(c *gin.Context) {
	pairs := h.orderbookManager.ListBooks()

	tickers := make([]gin.H, 0, len(pairs))
	for _, pair := range pairs {
		book, exists := h.orderbookManager.GetBook(pair)
		if !exists {
			continue
		}

		bidPrice, _, hasBid := book.GetBestBid()
		askPrice, _, hasAsk := book.GetBestAsk()

		tickers = append(tickers, gin.H{
			"pair":      pair,
			"bid":       bidPrice,
			"ask":       askPrice,
			"has_bid":   hasBid,
			"has_ask":   hasAsk,
			"timestamp": time.Now(),
		})
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tickers})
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
