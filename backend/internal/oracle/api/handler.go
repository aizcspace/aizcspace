package api

import (
	"net/http"

	"gaas-platform/backend/internal/oracle"
	"gaas-platform/backend/internal/oracle/fetcher"
	"gaas-platform/backend/internal/oracle/scheduler"
	"gaas-platform/backend/internal/oracle/store"

	"github.com/gin-gonic/gin"
)

// Handler 处理请求
type Handler struct {
	fetcherMgr *fetcher.Manager
	priceRepo  *store.PriceRepo
	cache      *store.Cache
	scheduler  *scheduler.Scheduler
}

// NewHandler 创建处理器
func NewHandler(fetcherMgr *fetcher.Manager, priceRepo *store.PriceRepo, cache *store.Cache, scheduler *scheduler.Scheduler) *Handler {
	return &Handler{
		fetcherMgr: fetcherMgr,
		priceRepo:  priceRepo,
		cache:      cache,
		scheduler:  scheduler,
	}
}

// GetPrices 获取所有价格
// GET /api/v1/oracle/prices
func (h *Handler) GetPrices(c *gin.Context) {
	prices, err := h.priceRepo.GetLatestPrices(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"prices": prices,
		"total":  len(prices),
	})
}

// GetPriceByProvider 获取指定提供商的价格
// GET /api/v1/oracle/prices/:provider
func (h *Handler) GetPriceByProvider(c *gin.Context) {
	provider := c.Param("provider")

	prices, err := h.priceRepo.GetPriceByProvider(c.Request.Context(), provider)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"provider": provider,
		"prices":   prices,
		"total":    len(prices),
	})
}

// GetPriceByModel 获取指定模型的价格
// GET /api/v1/oracle/prices/:model
func (h *Handler) GetPriceByModel(c *gin.Context) {
	model := c.Param("model")

	price, err := h.priceRepo.GetPriceByModel(c.Request.Context(), model)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if price == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "price not found"})
		return
	}

	c.JSON(http.StatusOK, price)
}

// ManualFetch 手动抓取价格
// POST /api/v1/admin/oracle/fetch
func (h *Handler) ManualFetch(c *gin.Context) {
	var req oracle.FetchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 如果没有指定 provider，抓取所有
		req.Provider = ""
	}

	ctx := c.Request.Context()
	var prices []*oracle.Price
	var err error

	if req.Provider != "" {
		prices, err = h.fetcherMgr.Fetch(ctx, req.Provider)
	} else {
		prices, err = h.fetcherMgr.FetchAll(ctx)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, oracle.FetchResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// 保存价格
	for _, price := range prices {
		if saveErr := h.priceRepo.SavePrice(ctx, price); saveErr != nil {
			continue
		}
	}

	// 更新缓存
	h.cache.InvalidateAll(ctx)

	c.JSON(http.StatusOK, oracle.FetchResponse{
		Success:   true,
		Provider:  req.Provider,
		Prices:    prices,
		FetchedAt: prices[0].FetchedAt,
	})
}

// GetPriceHistory 获取价格历史
// GET /api/v1/admin/oracle/history
func (h *Handler) GetPriceHistory(c *gin.Context) {
	provider := c.Query("provider")
	model := c.Query("model")
	if provider == "" || model == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provider and model are required"})
		return
	}

	history, err := h.priceRepo.GetPriceHistory(c.Request.Context(), provider, model, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"provider": provider,
		"model":    model,
		"history":  history,
		"total":    len(history),
	})
}

// GetProviders 获取所有提供商
// GET /api/v1/oracle/providers
func (h *Handler) GetProviders(c *gin.Context) {
	providers := h.fetcherMgr.Providers()
	c.JSON(http.StatusOK, gin.H{
		"providers": providers,
	})
}
