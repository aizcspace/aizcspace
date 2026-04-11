package api

import (
	"github.com/gin-gonic/gin"
)

const (
	// APIPrefix API前缀
	APIPrefix = "/api/v1/federated"
)

// RegisterRoutes 注册联邦学习路由
func RegisterRoutes(r *gin.RouterGroup, h *Handler) {
	group := r.Group(APIPrefix)
	{
		// ========== 客户端管理接口 ==========
		group.POST("/join", h.Join)
		group.POST("/leave", h.Leave)
		group.POST("/heartbeat", h.Heartbeat)
		group.GET("/clients", h.GetClients)
		group.GET("/clients/stats", h.GetClientStats)

		// ========== 模型管理接口 ==========
		group.GET("/model", h.GetGlobalModel)
		group.GET("/model/:version", h.GetModelByVersion)
		group.GET("/models/history", h.GetModelHistory)
		group.POST("/models/distribute", h.DistributeModel)
		group.POST("/models/sync", h.SyncModel)

		// ========== 训练管理接口 ==========
		group.GET("/status", h.GetTrainingStatus)
		group.POST("/rounds/start", h.StartRound)
		group.POST("/aggregate", h.Aggregate)

		// ========== 模型更新接口 ==========
		group.POST("/update", h.SubmitUpdate)
		group.POST("/gradients/upload", h.UploadGradient)

		// ========== 贡献度接口 ==========
		group.POST("/contributions", h.ReportContribution)
		group.GET("/contributions", h.GetMyContributions)
		group.GET("/ranking", h.GetRanking)

		// ========== 奖励接口 ==========
		group.GET("/rewards", h.GetMyRewards)
		group.POST("/rewards/claim", h.ClaimReward)

		// ========== 隐私接口 ==========
		group.GET("/privacy/report", h.GetPrivacyReport)
	}
}
