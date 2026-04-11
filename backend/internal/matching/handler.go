// Package matching provides HTTP API handlers for the matching engine
package matching

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"log/slog"

	"gaas-platform/backend/internal/matching/engine"
)

// Handler handles matching API requests
type Handler struct {
	engine *engine.MatchingEngine
	logger *slog.Logger
}

// NewHandler creates a new matching handler
func NewHandler(eng *engine.MatchingEngine, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		engine: eng,
		logger: logger,
	}
}

// RegisterRoutes registers matching routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	matching := router.Group("/matching")
	{
		// Search and recommendation
		matching.POST("/search", h.Search)
		matching.POST("/recommend", h.Recommend)
		matching.GET("/similar/:product_id", h.FindSimilar)
		matching.GET("/bundle/:product_id", h.FindBundle)

		// Intent understanding
		matching.POST("/intent", h.ParseIntent)

		// Profiles
		matching.GET("/profile/user/:id", h.GetUserProfile)
		matching.GET("/profile/product/:id", h.GetProductProfile)

		// Index management
		matching.POST("/index/product", h.IndexProduct)
		matching.DELETE("/index/product/:id", h.DeleteProductIndex)
		matching.POST("/index/rebuild", h.RebuildIndex)

		// Operations
		matching.POST("/trigger/new-product", h.TriggerNewProduct)
		matching.POST("/trigger/hot-product", h.TriggerHotProduct)
	}
}

// SearchRequest represents a search request
type SearchRequest struct {
	Query    string            `json:"query" binding:"required"`
	Category string            `json:"category"`
	Limit    int               `json:"limit"`
	Filters  *SearchFilters    `json:"filters,omitempty"`
}

// SearchFilters represents search filters
type SearchFilters struct {
	Category   string              `json:"category"`
	Brands     []string            `json:"brands"`
	MinPrice   int64               `json:"min_price"`
	MaxPrice   int64               `json:"max_price"`
	Attributes map[string][]string `json:"attributes"`
}

// Search performs semantic search
func (h *Handler) Search(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	userID := c.GetString("userID")

	filters := &engine.SearchFilters{}
	if req.Filters != nil {
		filters.Category = req.Filters.Category
		filters.Brands = req.Filters.Brands
		filters.MinPrice = req.Filters.MinPrice
		filters.MaxPrice = req.Filters.MaxPrice
		filters.Attributes = req.Filters.Attributes
	}

	resp, err := h.engine.Match(c.Request.Context(), &engine.MatchRequest{
		UserID:  userID,
		Query:   req.Query,
		Limit:   req.Limit,
		Filters: filters,
	})
	if err != nil {
		h.logger.Error("search failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"products": resp.Products,
			"intent":   resp.Intent,
			"query":    resp.Query,
		},
	})
}

// RecommendRequest represents a recommendation request
type RecommendRequest struct {
	UserID string `json:"user_id"`
	Limit  int    `json:"limit"`
}

// Recommend provides personalized recommendations
func (h *Handler) Recommend(c *gin.Context) {
	var req RecommendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	userID := req.UserID
	if userID == "" {
		userID = c.GetString("userID")
	}

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "user_id required"})
		return
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}

	resp, err := h.engine.Recommend(c.Request.Context(), userID, limit)
	if err != nil {
		h.logger.Error("recommend failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"products": resp.Products,
			"intent":   resp.Intent,
		},
	})
}

// FindSimilar finds similar products
func (h *Handler) FindSimilar(c *gin.Context) {
	productID := c.Param("product_id")
	if productID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "product_id required"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	results, err := h.engine.FindSimilar(c.Request.Context(), productID, limit)
	if err != nil {
		h.logger.Error("find similar failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": results,
	})
}

// FindBundle finds product bundles
func (h *Handler) FindBundle(c *gin.Context) {
	productID := c.Param("product_id")
	if productID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "product_id required"})
		return
	}

	// TODO: Implement bundle finding logic
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": []interface{}{},
	})
}

// IntentRequest represents an intent parsing request
type IntentRequest struct {
	Query string `json:"query" binding:"required"`
}

// IntentResponse represents intent parsing response
type IntentResponse struct {
	Intent     string            `json:"intent"`
	Entities   map[string]interface{} `json:"entities"`
	QueryText  string            `json:"query_text"`
}

// ParseIntent parses user intent
func (h *Handler) ParseIntent(c *gin.Context) {
	var req IntentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// TODO: Implement intent parsing via intent service
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"intent": "search",
			"entities": gin.H{},
			"query_text": req.Query,
		},
	})
}

// GetUserProfile gets user profile
func (h *Handler) GetUserProfile(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "user_id required"})
		return
	}

	// TODO: Implement via profile service
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"user_id": userID,
			"status": "profile service integration pending",
		},
	})
}

// GetProductProfile gets product profile
func (h *Handler) GetProductProfile(c *gin.Context) {
	productID := c.Param("id")
	if productID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "product_id required"})
		return
	}

	product, err := h.engine.GetProduct(c.Request.Context(), productID)
	if err != nil {
		h.logger.Error("get product profile failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": product,
	})
}

// IndexProductRequest represents a product indexing request
type IndexProductRequest struct {
	ProductID   string    `json:"product_id" binding:"required"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`
	CategoryL1  string    `json:"category_l1"`
	CategoryL2  string    `json:"category_l2"`
	Brand       string    `json:"brand"`
	Price       int64     `json:"price"`
	Stock       int       `json:"stock"`
	Rating      float64   `json:"rating"`
	SalesCount  int       `json:"sales_count"`
	Tags        []string  `json:"tags"`
}

// IndexProduct indexes a product
func (h *Handler) IndexProduct(c *gin.Context) {
	var req IndexProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// TODO: Implement product indexing via vector service
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Product indexed successfully",
	})
}

// DeleteProductIndex deletes a product index
func (h *Handler) DeleteProductIndex(c *gin.Context) {
	productID := c.Param("id")
	if productID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "product_id required"})
		return
	}

	// TODO: Implement product deletion
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Product index deleted",
	})
}

// RebuildIndex rebuilds the search index
func (h *Handler) RebuildIndex(c *gin.Context) {
	// TODO: Implement index rebuilding
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Index rebuild started",
	})
}

// TriggerNewProduct triggers new product marketing
func (h *Handler) TriggerNewProduct(c *gin.Context) {
	var req struct {
		ProductID string `json:"product_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// TODO: Get product and trigger
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "New product trigger activated",
	})
}

// TriggerHotProduct triggers hot product marketing
func (h *Handler) TriggerHotProduct(c *gin.Context) {
	var req struct {
		ProductID string `json:"product_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.engine.OnProductHot(c.Request.Context(), req.ProductID); err != nil {
		h.logger.Error("trigger hot product failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "Hot product trigger activated",
	})
}
