package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRouter 配置路由
func SetupRouter(h *Handler, r *gin.Engine) {
	// API v1 路由组
	v1 := r.Group("/api/v1")

	// 公开接口
	oracle := v1.Group("/oracle")
	{
		oracle.GET("/prices", h.GetPrices)
		oracle.GET("/prices/:provider", h.GetPriceByProvider)
		oracle.GET("/prices/:model", h.GetPriceByModel)
		oracle.GET("/providers", h.GetProviders)
	}

	// 管理接口
	admin := v1.Group("/admin")
	{
		oracleAdmin := admin.Group("/oracle")
		{
			oracleAdmin.POST("/fetch", h.ManualFetch)
			oracleAdmin.GET("/history", h.GetPriceHistory)
		}
	}
}
