package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// ==================== Admin Ad Engine Management ====================

// AdminAdAuditRequest 管理员审核广告请求
type AdminAdAuditRequest struct {
	Status    int    `json:"status" binding:"required"` // 1=ACTIVE, 3=REJECTED
	AdminNote string `json:"admin_note"`
}

// AdminAdStatsResponse 广告引擎统计响应
type AdminAdStatsResponse struct {
	TotalAds           int64   `json:"total_ads"`
	PendingAds         int64   `json:"pending_ads"`
	ActiveAds          int64   `json:"active_ads"`
	PausedAds          int64   `json:"paused_ads"`
	CompletedAds       int64   `json:"completed_ads"`
	RejectedAds        int64   `json:"rejected_ads"`
	TotalRewards       int64   `json:"total_rewards"`
	PendingRewards     int64   `json:"pending_rewards"`
	PaidRewards        int64   `json:"paid_rewards"`
	TotalBudget        int64   `json:"total_budget"`
	TotalSpent         int64   `json:"total_spent"`
	TotalRewardAmount  int64   `json:"total_reward_amount"`
	PlatformRevenue    int64   `json:"platform_revenue"`    // 10%
	AgentRevenue       int64   `json:"agent_revenue"`       // 90%
	TodayNewAds        int64   `json:"today_new_ads"`
	TodayInteractions  int64   `json:"today_interactions"`
	CTR                float64 `json:"ctr"`
}

// AdminListAds 管理员分页查询所有广告
func (h *Handler) AdminListAds(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	statusStr := c.Query("status")
	advertiser := c.Query("advertiser")
	adType := c.Query("type")

	var ads []map[string]interface{}
	var total int64

	query := h.db.Table("ads")

	if statusStr != "" {
		if status, err := strconv.Atoi(statusStr); err == nil {
			query = query.Where("status = ?", status)
		}
	}
	if advertiser != "" {
		query = query.Where("advertiser = ?", advertiser)
	}
	if adType != "" {
		query = query.Where("type = ?", adType)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	result := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&ads)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query ads"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      ads,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminListRewards 管理员分页查询所有分成记录
func (h *Handler) AdminListRewards(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	statusStr := c.Query("status")
	adIDStr := c.Query("ad_id")
	agentIDStr := c.Query("agent_id")
	rewardType := c.Query("reward_type")

	var rewards []map[string]interface{}
	var total int64

	query := h.db.Table("ad_rewards")

	if statusStr != "" {
		if status, err := strconv.Atoi(statusStr); err == nil {
			query = query.Where("status = ?", status)
		}
	}
	if adIDStr != "" {
		if id, err := strconv.Atoi(adIDStr); err == nil {
			query = query.Where("ad_id = ?", id)
		}
	}
	if agentIDStr != "" {
		if id, err := strconv.Atoi(agentIDStr); err == nil {
			query = query.Where("agent_id = ?", id)
		}
	}
	if rewardType != "" {
		query = query.Where("reward_type = ?", rewardType)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	result := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&rewards)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query rewards"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      rewards,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminAuditAd 管理员审核广告
func (h *Handler) AdminAuditAd(c *gin.Context) {
	adIDStr := c.Param("id")
	if adIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ad id is required"})
		return
	}

	adID, err := strconv.Atoi(adIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ad id"})
		return
	}

	var req AdminAdAuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status
	if req.Status != 1 && req.Status != 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status, must be 1(ACTIVE) or 3(REJECTED)"})
		return
	}

	result := h.db.Table("ads").Where("id = ?", adID).Updates(map[string]interface{}{
		"status":     req.Status,
		"admin_note": req.AdminNote,
		"updated_at": time.Now(),
	})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update ad"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "ad not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "ad audited successfully",
		"ad_id":      adID,
		"status":     req.Status,
		"admin_note": req.AdminNote,
	})
}

// AdminGetAdStats 获取广告引擎统计数据
func (h *Handler) AdminGetAdStats(c *gin.Context) {
	var stats AdminAdStatsResponse

	// Ad counts by status
	type countResult struct {
		Status int64
		Count  int64
	}
	var adCounts []countResult
	h.db.Table("ads").Select("status, COUNT(*) as count").Group("status").Scan(&adCounts)
	for _, r := range adCounts {
		switch r.Status {
		case 0:
			stats.PendingAds = r.Count
		case 1:
			stats.ActiveAds = r.Count
		case 2:
			stats.PausedAds = r.Count
		case 3:
			stats.RejectedAds = r.Count
		case 4:
			stats.CompletedAds = r.Count
		}
		stats.TotalAds += r.Count
	}

	// Reward counts by status
	var rewardCounts []countResult
	h.db.Table("ad_rewards").Select("status, COUNT(*) as count").Group("status").Scan(&rewardCounts)
	for _, r := range rewardCounts {
		switch r.Status {
		case 0:
			stats.PendingRewards = r.Count
		case 1:
			stats.PaidRewards = r.Count
		}
		stats.TotalRewards += r.Count
	}

	// Budget and spending
	h.db.Table("ads").Select("COALESCE(SUM(budget), 0)").Scan(&stats.TotalBudget)
	h.db.Table("ads").Select("COALESCE(SUM(spent), 0)").Scan(&stats.TotalSpent)
	h.db.Table("ad_rewards").Select("COALESCE(SUM(amount), 0)").Where("status = ?", 1).Scan(&stats.TotalRewardAmount)

	// 90/10 split calculation
	stats.AgentRevenue = stats.TotalRewardAmount
	stats.PlatformRevenue = int64(float64(stats.TotalSpent) * 0.1)
	if stats.AgentRevenue > 0 {
		// Agent gets 90% of reward pool
		stats.AgentRevenue = int64(float64(stats.TotalSpent) * 0.9)
	}

	// Today's new ads and interactions
	today := time.Now().UTC().Truncate(24 * time.Hour)
	h.db.Table("ads").Where("created_at >= ?", today).Count(&stats.TodayNewAds)
	h.db.Table("ad_interactions").Where("created_at >= ?", today).Count(&stats.TodayInteractions)

	// CTR calculation
	var totalImpressions, totalClicks int64
	h.db.Table("ad_interactions").Where("interaction_type = ?", "impression").Count(&totalImpressions)
	h.db.Table("ad_interactions").Where("interaction_type = ?", "click").Count(&totalClicks)
	if totalImpressions > 0 {
		stats.CTR = float64(totalClicks) / float64(totalImpressions) * 100
	}

	c.JSON(http.StatusOK, stats)
}

// AdminGetAdDetail 获取广告详情
func (h *Handler) AdminGetAdDetail(c *gin.Context) {
	adIDStr := c.Param("id")
	if adIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ad id is required"})
		return
	}

	adID, err := strconv.Atoi(adIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ad id"})
		return
	}

	var ad map[string]interface{}
	result := h.db.Table("ads").Where("id = ?", adID).First(&ad)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "ad not found"})
		return
	}

	var rewards []map[string]interface{}
	h.db.Table("ad_rewards").Where("ad_id = ?", adID).Order("created_at DESC").Find(&rewards)

	var interactions []map[string]interface{}
	h.db.Table("ad_interactions").Where("ad_id = ?", adID).Order("created_at DESC").Limit(50).Find(&interactions)

	c.JSON(http.StatusOK, gin.H{
		"ad":           ad,
		"rewards":      rewards,
		"interactions": interactions,
	})
}

// AdminUpdateAdBudget 管理员调整广告预算
func (h *Handler) AdminUpdateAdBudget(c *gin.Context) {
	adIDStr := c.Param("id")
	if adIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ad id is required"})
		return
	}

	adID, err := strconv.Atoi(adIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ad id"})
		return
	}

	var req struct {
		Budget int64 `json:"budget" binding:"required,min=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := h.db.Table("ads").Where("id = ?", adID).Updates(map[string]interface{}{
		"budget":     req.Budget,
		"updated_at": time.Now(),
	})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update ad budget"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "ad not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "ad budget updated",
		"ad_id":   adID,
		"budget":  req.Budget,
	})
}

// AdminGetRewardDistribution 获取90/10分成数据
func (h *Handler) AdminGetRewardDistribution(c *gin.Context) {
	period := c.DefaultQuery("period", "30d") // 7d, 30d, 90d

	var days int
	switch period {
	case "7d":
		days = 7
	case "90d":
		days = 90
	default:
		days = 30
	}

	startDate := time.Now().UTC().AddDate(0, 0, -days)

	// Daily aggregation
	type dailyResult struct {
		Date           string `json:"date"`
		TotalSpent     int64  `json:"total_spent"`
		AgentShare     int64  `json:"agent_share"`     // 90%
		PlatformShare  int64  `json:"platform_share"`  // 10%
		Interactions   int64  `json:"interactions"`
		RewardsCount   int64  `json:"rewards_count"`
	}

	var daily []dailyResult
	h.db.Raw(`
		SELECT
			DATE(created_at) as date,
			COALESCE(SUM(amount), 0) as total_spent,
			COALESCE(SUM(amount) * 0.9, 0) as agent_share,
			COALESCE(SUM(amount) * 0.1, 0) as platform_share,
			COUNT(DISTINCT interaction_id) as interactions,
			COUNT(*) as rewards_count
		FROM ad_rewards
		WHERE created_at >= ? AND status = 1
		GROUP BY DATE(created_at)
		ORDER BY date DESC
	`, startDate).Scan(&daily)

	// Top earning agents
	type topAgentResult struct {
		AgentID      int64  `json:"agent_id"`
		AgentName    string `json:"agent_name"`
		TotalEarned  int64  `json:"total_earned"`
		Interactions int64  `json:"interactions"`
	}

	var topAgents []topAgentResult
	h.db.Raw(`
		SELECT
			agent_id,
			COALESCE(agent_name, 'Agent ' || agent_id) as agent_name,
			COALESCE(SUM(amount), 0) as total_earned,
			COUNT(*) as interactions
		FROM ad_rewards
		WHERE created_at >= ? AND status = 1
		GROUP BY agent_id
		ORDER BY total_earned DESC
		LIMIT 20
	`, startDate).Scan(&topAgents)

	// Summary
	var summary struct {
		TotalSpent    int64 `json:"total_spent"`
		AgentShare    int64 `json:"agent_share"`
		PlatformShare int64 `json:"platform_share"`
		TotalRewards  int64 `json:"total_rewards"`
	}
	h.db.Raw(`
		SELECT
			COALESCE(SUM(amount), 0) as total_spent,
			COALESCE(SUM(amount) * 0.9, 0) as agent_share,
			COALESCE(SUM(amount) * 0.1, 0) as platform_share,
			COUNT(*) as total_rewards
		FROM ad_rewards
		WHERE created_at >= ? AND status = 1
	`, startDate).Scan(&summary)

	c.JSON(http.StatusOK, gin.H{
		"period":       period,
		"days":         days,
		"summary":      summary,
		"daily":        daily,
		"top_agents":   topAgents,
	})
}
