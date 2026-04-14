// Package api provides HTTP routes for the marketplace
package api

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all marketplace routes
func RegisterRoutes(router *gin.RouterGroup, handler *Handler, aiHandler *AIModelHandler, marketDataHandler *MarketDataHandler) {
	// Public routes
	public := router.Group("/marketplace")
	{
		// Resources
		public.GET("/resources", handler.ListResources)
		public.GET("/resources/:id", handler.GetResource)
		public.GET("/resources/:id/reviews", handler.ListReviews)
		public.GET("/resources/:id/versions", handler.ListVersions)

		// Search & Discovery
		public.GET("/search", handler.SearchResources)
		public.GET("/recommend", handler.GetRecommendations)
		public.GET("/trending", handler.GetTrending)
		public.GET("/new-arrivals", handler.GetNewArrivals)
		public.GET("/featured", handler.GetFeatured)
		public.GET("/categories", handler.GetCategories)
		public.GET("/tags", handler.GetTags)

		// AI Models
		public.GET("/ai-models", aiHandler.ListAIModels)
		public.GET("/ai-models/:id", aiHandler.GetAIModel)
		public.GET("/ai-models/stats", aiHandler.GetAIModelStats)
		public.GET("/ai-models/stats/summary", aiHandler.GetAIModelStatsSummary) // 修复：添加stats/summary端点
		public.GET("/ai-models/providers", aiHandler.GetProviders)
		public.GET("/ai-models/capabilities", aiHandler.GetCapabilities)
		public.GET("/ai-models/search", aiHandler.SearchAIModels)

		// Market Data (Unified API)
		public.GET("/marketdata/price/:symbol", marketDataHandler.GetPrice)
		public.GET("/marketdata/klines/:symbol", marketDataHandler.GetKlines)
		public.GET("/marketdata/orderbook/:symbol", marketDataHandler.GetOrderBook)
		public.GET("/marketdata/24hstats/:symbol", marketDataHandler.Get24hStats)
		public.GET("/marketdata/indicators/:symbol", marketDataHandler.GetIndicators)
		public.GET("/marketdata/full/:symbol", marketDataHandler.GetFullMarketData)
		public.POST("/marketdata/prices", marketDataHandler.GetMultiplePrices)

		// Oracle prices API - 修复：添加oracle/prices端点
		public.GET("/oracle/prices", marketDataHandler.GetOraclePrices)
	}

	// Protected routes (require authentication)
	protected := router.Group("/marketplace")
	// protected.Use(middleware.AuthRequired()) // Uncomment when auth middleware is available
	{
		// Resource management
		protected.POST("/resources", handler.CreateResource)
		protected.PUT("/resources/:id", handler.UpdateResource)
		protected.DELETE("/resources/:id", handler.DeleteResource)
		protected.GET("/my-resources", handler.GetMyPurchasedResources)

		// Purchase
		protected.POST("/resources/:id/purchase", handler.PurchaseResource)

		// Reviews
		protected.POST("/resources/:id/reviews", handler.SubmitReview)
		protected.POST("/reviews/:reviewId/vote", handler.VoteReview)

		// Versions
		protected.POST("/resources/:id/versions", handler.CreateVersion)

		// Security
		protected.POST("/resources/:id/scan", handler.ScanResource)
		protected.GET("/resources/:id/security-report", handler.GetResourceSecurityReport)
		protected.POST("/security-reports/:reportId/approve", handler.ApproveSecurityReport)
		protected.POST("/security-reports/:reportId/reject", handler.RejectSecurityReport)
	}

	// Admin routes (require admin role)
	admin := router.Group("/marketplace/admin")
	// admin.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		admin.GET("/security-reports", handler.ListPendingSecurityReports)
	}
}

// RegisterPublicRoutes registers only public marketplace routes
func RegisterPublicRoutes(router *gin.RouterGroup, handler *Handler) {
	// Resources
	router.GET("/resources", handler.ListResources)
	router.GET("/resources/:id", handler.GetResource)
	router.GET("/resources/:id/reviews", handler.ListReviews)
	router.GET("/resources/:id/versions", handler.ListVersions)

	// Search & Discovery
	router.GET("/search", handler.SearchResources)
	router.GET("/recommend", handler.GetRecommendations)
	router.GET("/trending", handler.GetTrending)
	router.GET("/new-arrivals", handler.GetNewArrivals)
	router.GET("/featured", handler.GetFeatured)
	router.GET("/categories", handler.GetCategories)
	router.GET("/tags", handler.GetTags)
}

// RegisterProtectedRoutes registers protected marketplace routes
func RegisterProtectedRoutes(router *gin.RouterGroup, handler *Handler) {
	// Resource management
	router.POST("/resources", handler.CreateResource)
	router.PUT("/resources/:id", handler.UpdateResource)
	router.DELETE("/resources/:id", handler.DeleteResource)

	// Purchase
	router.POST("/resources/:id/purchase", handler.PurchaseResource)

	// Reviews
	router.POST("/resources/:id/reviews", handler.SubmitReview)
	router.POST("/reviews/:reviewId/vote", handler.VoteReview)

	// Versions
	router.POST("/resources/:id/versions", handler.CreateVersion)
}

// RegisterMarketDataRoutes registers market data routes
func RegisterMarketDataRoutes(router *gin.RouterGroup, handler *MarketDataHandler) {
	marketData := router.Group("/marketdata")
	{
		marketData.GET("/price/:symbol", handler.GetPrice)
		marketData.GET("/klines/:symbol", handler.GetKlines)
		marketData.GET("/orderbook/:symbol", handler.GetOrderBook)
		marketData.GET("/24hstats/:symbol", handler.Get24hStats)
		marketData.GET("/indicators/:symbol", handler.GetIndicators)
		marketData.GET("/full/:symbol", handler.GetFullMarketData)
		marketData.POST("/prices", handler.GetMultiplePrices)
	}
}
