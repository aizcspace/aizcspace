// Package api provides HTTP API handlers for ad module
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/ad/service"
	"gaas-platform/backend/internal/ad/types"

	"github.com/gin-gonic/gin"
)

// Handler handles ad API requests
type Handler struct {
	service service.AdService
}

// NewHandler creates a new ad handler
func NewHandler(service service.AdService) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers ad routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// FL routes
	fl := router.Group("/ad/fl")
	{
		fl.POST("/join", h.JoinFL)
		fl.GET("/status/:id", h.GetFLStatus)
		fl.POST("/upload/:id", h.UploadModelUpdate)
		fl.GET("/clients", h.ListFLClients)
	}

	// Matching routes
	matching := router.Group("/ad")
	{
		matching.POST("/match", h.MatchAds)
		matching.GET("/profile/:user_id", h.GetUserProfile)
	}

	// Bidding routes
	bidding := router.Group("/ad/bid")
	{
		bidding.POST("/request", h.HandleBidRequest)
		bidding.POST("/win", h.HandleWinNotice)
	}

	// Reward routes - 90/10 split aligned with AdMatching.move
	reward := router.Group("/ad/reward")
	{
		reward.GET("/balance", h.GetRewardBalance)
		reward.GET("/history", h.ListRewards)
		reward.POST("/withdraw", h.WithdrawReward)
	}

	// Ad event tracking routes (impression/click/conversion)
	tracking := router.Group("/ad/track")
	{
		tracking.POST("/impression", h.TrackImpression)
		tracking.POST("/click", h.TrackClick)
		tracking.POST("/conversion", h.TrackConversion)
	}

	// Advertiser routes
	advertiser := router.Group("/ad/advertiser")
	{
		advertiser.POST("/campaigns", h.CreateCampaign)
		advertiser.GET("/campaigns", h.ListCampaigns)
		advertiser.POST("/ads", h.CreateAd)
		advertiser.GET("/ads", h.ListAds)
	}
}

// JoinFLRequest represents join FL request
type JoinFLRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// JoinFL handles FL client registration
func (h *Handler) JoinFL(c *gin.Context) {
	var req JoinFLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	client, err := h.service.JoinFL(c.Request.Context(), req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": client})
}

// GetFLStatus gets FL client status
func (h *Handler) GetFLStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "client ID is required"})
		return
	}

	client, err := h.service.GetFLStatus(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	if client == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "client not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": client})
}

// UploadModelUpdate handles model update upload
func (h *Handler) UploadModelUpdate(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "client ID is required"})
		return
	}

	var req struct {
		Update types.JSONB `json:"update" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.UploadModelUpdate(c.Request.Context(), id, req.Update); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "update uploaded"})
}

// ListFLClients lists FL clients
func (h *Handler) ListFLClients(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	clients, total, err := h.service.ListFLClients(c.Request.Context(), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": clients,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// MatchAds handles ad matching request
func (h *Handler) MatchAds(c *gin.Context) {
	var req types.MatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	result, err := h.service.MatchAds(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// GetUserProfile gets user profile
func (h *Handler) GetUserProfile(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "user ID is required"})
		return
	}

	profile, err := h.service.GetUserProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": profile})
}

// HandleBidRequest handles RTB bid request
func (h *Handler) HandleBidRequest(c *gin.Context) {
	var req types.BidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	resp, err := h.service.HandleBidRequest(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// HandleWinNotice handles auction win notice
func (h *Handler) HandleWinNotice(c *gin.Context) {
	var req struct {
		AuctionID string  `json:"auction_id" binding:"required"`
		Price     float64 `json:"price" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.HandleWinNotice(c.Request.Context(), req.AuctionID, req.Price); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "win notice received"})
}

// GetRewardBalance gets user's reward balance
func (h *Handler) GetRewardBalance(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	balance, err := h.service.GetRewardBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"balance": balance}})
}

// ListRewards lists user rewards
func (h *Handler) ListRewards(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	rewards, total, err := h.service.ListRewards(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": rewards,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// WithdrawReward handles reward withdrawal
func (h *Handler) WithdrawReward(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req struct {
		Amount float64 `json:"amount" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.WithdrawReward(c.Request.Context(), userID, req.Amount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "withdrawal request submitted"})
}

// CreateCampaign creates a new campaign
func (h *Handler) CreateCampaign(c *gin.Context) {
	advertiserID := getUserID(c)
	if advertiserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req service.CreateCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	campaign, err := h.service.CreateCampaign(c.Request.Context(), advertiserID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": campaign})
}

// ListCampaigns lists campaigns
func (h *Handler) ListCampaigns(c *gin.Context) {
	advertiserID := getUserID(c)
	if advertiserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	campaigns, total, err := h.service.ListCampaigns(c.Request.Context(), advertiserID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": campaigns,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// CreateAd creates a new ad
func (h *Handler) CreateAd(c *gin.Context) {
	var req service.CreateAdRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	// Get campaign ID from query or request
	campaignID := c.Query("campaign_id")
	if campaignID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "campaign_id is required"})
		return
	}

	ad, err := h.service.CreateAd(c.Request.Context(), campaignID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "data": ad})
}

// ListAds lists ads
func (h *Handler) ListAds(c *gin.Context) {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	ads, total, err := h.service.ListAds(c.Request.Context(), status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": ads,
		"meta": gin.H{
			"page":        page,
			"page_size":   pageSize,
			"total":       total,
			"total_pages": (int(total) + pageSize - 1) / pageSize,
		},
	})
}

// TrackImpression handles ad impression tracking with 90/10 reward split.
func (h *Handler) TrackImpression(c *gin.Context) {
	var req struct {
		AdID     string  `json:"ad_id" binding:"required"`
		UserID   string  `json:"user_id" binding:"required"`
		BidPrice float64 `json:"bid_price" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	dist, err := h.service.ProcessImpression(c.Request.Context(), req.AdID, req.UserID, req.BidPrice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"event_id":      dist.EventID,
			"event_type":    dist.EventType,
			"gross_revenue": dist.GrossRevenue,
			"user_reward":   dist.UserReward,
			"platform_fee":  dist.PlatformFee,
			"split":         "90/10",
		},
	})
}

// TrackClick handles ad click tracking with 90/10 reward split.
func (h *Handler) TrackClick(c *gin.Context) {
	var req struct {
		AdID     string  `json:"ad_id" binding:"required"`
		UserID   string  `json:"user_id" binding:"required"`
		BidPrice float64 `json:"bid_price" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	dist, err := h.service.ProcessClick(c.Request.Context(), req.AdID, req.UserID, req.BidPrice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"event_id":      dist.EventID,
			"event_type":    dist.EventType,
			"gross_revenue": dist.GrossRevenue,
			"user_reward":   dist.UserReward,
			"platform_fee":  dist.PlatformFee,
			"split":         "90/10",
		},
	})
}

// TrackConversion handles ad conversion tracking with 90/10 reward split.
func (h *Handler) TrackConversion(c *gin.Context) {
	var req struct {
		AdID     string  `json:"ad_id" binding:"required"`
		UserID   string  `json:"user_id" binding:"required"`
		BidPrice float64 `json:"bid_price" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	dist, err := h.service.ProcessConversion(c.Request.Context(), req.AdID, req.UserID, req.BidPrice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"event_id":      dist.EventID,
			"event_type":    dist.EventType,
			"gross_revenue": dist.GrossRevenue,
			"user_reward":   dist.UserReward,
			"platform_fee":  dist.PlatformFee,
			"split":         "90/10",
		},
	})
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
