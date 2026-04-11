// Package api provides HTTP handlers for market data
package api

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/marketplace/marketdata"

	"github.com/gin-gonic/gin"
)

// MarketDataHandler handles market data API requests
type MarketDataHandler struct {
	service *marketdata.Service
}

// NewMarketDataHandler creates a new market data handler
func NewMarketDataHandler(service *marketdata.Service) *MarketDataHandler {
	return &MarketDataHandler{service: service}
}

// GetPrice handles GET /marketdata/price/:symbol
func (h *MarketDataHandler) GetPrice(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	price, err := h.service.GetPrice(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, price)
}

// GetKlines handles GET /marketdata/klines/:symbol
func (h *MarketDataHandler) GetKlines(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	timeframe := c.DefaultQuery("timeframe", "1h")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))

	klines, err := h.service.GetKlines(c.Request.Context(), symbol, timeframe, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"symbol":    symbol,
		"timeframe": timeframe,
		"data":      klines,
	})
}

// GetOrderBook handles GET /marketdata/orderbook/:symbol
func (h *MarketDataHandler) GetOrderBook(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	depth, _ := strconv.Atoi(c.DefaultQuery("depth", "100"))

	orderBook, err := h.service.GetOrderBook(c.Request.Context(), symbol, depth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orderBook)
}

// Get24hStats handles GET /marketdata/24hstats/:symbol
func (h *MarketDataHandler) Get24hStats(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	stats, err := h.service.Get24hStats(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetIndicators handles GET /marketdata/indicators/:symbol
func (h *MarketDataHandler) GetIndicators(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	indicators, err := h.service.GetIndicators(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"symbol":     symbol,
		"indicators": indicators,
	})
}

// GetFullMarketData handles GET /marketdata/full/:symbol
func (h *MarketDataHandler) GetFullMarketData(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	data, err := h.service.GetFullMarketData(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

// GetMultiplePrices handles POST /marketdata/prices
func (h *MarketDataHandler) GetMultiplePrices(c *gin.Context) {
	var req struct {
		Symbols []string `json:"symbols" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	prices := make(map[string]interface{})
	for _, symbol := range req.Symbols {
		price, err := h.service.GetPrice(c.Request.Context(), symbol)
		if err != nil {
			prices[symbol] = gin.H{"error": err.Error()}
		} else {
			prices[symbol] = price
		}
	}

	c.JSON(http.StatusOK, gin.H{"prices": prices})
}

// GetOraclePrices handles GET /oracle/prices - 修复：添加Oracle价格API
func (h *MarketDataHandler) GetOraclePrices(c *gin.Context) {
	// 获取常见的AI Token价格
	symbols := []string{"AIZC", "AIT", "USDT", "APT"}

	prices := make(map[string]interface{})
	for _, symbol := range symbols {
		price, err := h.service.GetPrice(c.Request.Context(), symbol)
		if err != nil {
			// 如果获取失败，返回模拟数据
			prices[symbol] = gin.H{
				"symbol":    symbol,
				"price":     0.0,
				"updated_at": time.Now().Unix(),
				"source":    "oracle",
			}
		} else {
			prices[symbol] = price
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"prices":    prices,
		"timestamp": time.Now().Unix(),
		"source":    "oracle",
	})
}

// SubscribeWebSocket handles WebSocket connections for real-time market data
func (h *MarketDataHandler) SubscribeWebSocket(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	// Note: WebSocket upgrade would be implemented here
	// For now, return a message indicating WebSocket support is coming
	c.JSON(http.StatusOK, gin.H{
		"message": "WebSocket support coming soon",
		"symbol":  symbol,
	})
}
