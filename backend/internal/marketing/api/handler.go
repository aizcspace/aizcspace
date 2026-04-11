package api

import (
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/marketing/ads"
	"gaas-platform/backend/internal/marketing/analytics"
	"gaas-platform/backend/internal/marketing/content"
	"gaas-platform/backend/internal/marketing/crm"
	"gaas-platform/backend/internal/marketing/social"
	"gaas-platform/backend/internal/marketing/types"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Handler API处理器
type Handler struct {
	contentService    *content.Service
	socialService     *social.Service
	adsService        *ads.Service
	analyticsService  *analytics.Service
	crmService        *crm.Service
}

// NewHandler 创建新的API处理器
func NewHandler(
	contentService *content.Service,
	socialService *social.Service,
	adsService *ads.Service,
	analyticsService *analytics.Service,
	crmService *crm.Service,
) *Handler {
	return &Handler{
		contentService:   contentService,
		socialService:    socialService,
		adsService:       adsService,
		analyticsService: analyticsService,
		crmService:       crmService,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	marketing := router.Group("/marketing")
	{
		// 内容创作API
		content := marketing.Group("/content")
		{
			content.POST("/generate-copy", h.GenerateCopy)
			content.POST("/generate-poster", h.GeneratePoster)
			content.POST("/enhance", h.EnhanceContent)
			content.GET("/templates", h.ListTemplates)
			content.POST("/templates", h.CreateTemplate)
			content.GET("", h.ListContents)
			content.POST("", h.CreateContent)
			content.GET("/:id", h.GetContent)
			content.PUT("/:id", h.UpdateContent)
			content.DELETE("/:id", h.DeleteContent)
			content.POST("/:id/publish", h.PublishContent)
		}

		// 社交媒体API
		social := marketing.Group("/social")
		{
			social.GET("/accounts", h.ListSocialAccounts)
			social.POST("/accounts", h.CreateSocialAccount)
			social.DELETE("/accounts/:id", h.DeleteSocialAccount)
			social.POST("/schedule", h.SchedulePost)
			social.GET("/schedule", h.ListScheduledPosts)
			social.DELETE("/schedule/:id", h.CancelScheduledPost)
			social.GET("/inbox", h.GetUnifiedInbox)
			social.POST("/reply", h.ReplyToMessage)
		}

		// 广告投放API
		ads := marketing.Group("/ads")
		{
			ads.GET("/campaigns", h.ListCampaigns)
			ads.POST("/campaigns", h.CreateCampaign)
			ads.GET("/campaigns/:id", h.GetCampaign)
			ads.PUT("/campaigns/:id", h.UpdateCampaign)
			ads.DELETE("/campaigns/:id", h.DeleteCampaign)
			ads.POST("/campaigns/:id/launch", h.LaunchCampaign)
			ads.POST("/campaigns/:id/pause", h.PauseCampaign)
			ads.POST("/campaigns/:id/resume", h.ResumeCampaign)
			ads.GET("/campaigns/:id/metrics", h.GetCampaignMetrics)
			ads.GET("/campaigns/:id/roi", h.CalculateROI)
			ads.GET("/budget-recommendation", h.RecommendBudgetAllocation)
		}

		// 数据分析API
		analytics := marketing.Group("/analytics")
		{
			analytics.GET("/dashboard", h.GetDashboardStats)
			analytics.GET("/funnel", h.AnalyzeFunnel)
			analytics.GET("/cohort", h.AnalyzeCohort)
			analytics.GET("/attribution", h.AnalyzeAttribution)
			analytics.GET("/user-profile/:user_id", h.GetUserProfile)
		}

		// CRM API
		crm := marketing.Group("/crm")
		{
			crm.GET("/contacts", h.ListContacts)
			crm.POST("/contacts", h.CreateContact)
			crm.GET("/contacts/:id", h.GetContact)
			crm.PUT("/contacts/:id", h.UpdateContact)
			crm.DELETE("/contacts/:id", h.DeleteContact)
			crm.POST("/contacts/:id/tags", h.AddContactTag)
			crm.DELETE("/contacts/:id/tags/:tag", h.RemoveContactTag)
			crm.POST("/contacts/:id/status", h.UpdateContactStatus)
			crm.GET("/contacts/search", h.SearchContacts)
		}
	}
}

// ============ 内容创作API ============

// GenerateCopyRequest 生成文案请求
type GenerateCopyRequest struct {
	ProductName    string     `json:"product_name" binding:"required"`
	ProductType    string     `json:"product_type" binding:"required"`
	TargetAudience string     `json:"target_audience" binding:"required"`
	Goal           string     `json:"goal" binding:"required"`
	Tone           string     `json:"tone"`
	MaxWords       int        `json:"max_words"`
	Keywords       []string   `json:"keywords"`
	TemplateID     *uuid.UUID `json:"template_id"`
}

// GenerateCopy 生成营销文案
func (h *Handler) GenerateCopy(c *gin.Context) {
	var req GenerateCopyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	projectID, _ := uuid.Parse(c.GetString("project_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))

	genReq := &types.GenerateCopyRequest{
		ProductName:    req.ProductName,
		ProductType:    req.ProductType,
		TargetAudience: req.TargetAudience,
		Goal:           req.Goal,
		Tone:           req.Tone,
		MaxWords:       req.MaxWords,
		Keywords:       req.Keywords,
		TemplateID:     req.TemplateID,
	}

	content, err := h.contentService.GenerateAndSaveCopy(c.Request.Context(), projectID, userID, genReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, content)
}

// GeneratePosterRequest 生成海报请求
type GeneratePosterRequest struct {
	ProductName    string     `json:"product_name" binding:"required"`
	ProductType    string     `json:"product_type" binding:"required"`
	TargetAudience string     `json:"target_audience" binding:"required"`
	Style          string     `json:"style"`
	TemplateID     *uuid.UUID `json:"template_id"`
}

// GeneratePoster 生成营销海报
func (h *Handler) GeneratePoster(c *gin.Context) {
	var req GeneratePosterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	projectID, _ := uuid.Parse(c.GetString("project_id"))
	userID, _ := uuid.Parse(c.GetString("user_id"))

	genReq := &types.GeneratePosterRequest{
		ProductName:    req.ProductName,
		ProductType:    req.ProductType,
		TargetAudience: req.TargetAudience,
		Style:          req.Style,
		TemplateID:     req.TemplateID,
	}

	content, err := h.contentService.GenerateAndSavePoster(c.Request.Context(), projectID, userID, genReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, content)
}

// EnhanceContentRequest 优化内容请求
type EnhanceContentRequest struct {
	ContentID       uuid.UUID `json:"content_id" binding:"required"`
	EnhancementType string    `json:"enhancement_type" binding:"required"`
}

// EnhanceContent 优化内容
func (h *Handler) EnhanceContent(c *gin.Context) {
	var req EnhanceContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	content, err := h.contentService.EnhanceContent(c.Request.Context(), req.ContentID, req.EnhancementType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, content)
}

// ListTemplates 列出内容模板
func (h *Handler) ListTemplates(c *gin.Context) {
	contentType := types.ContentType(c.Query("type"))
	isPublic := c.Query("is_public") == "true"
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	templates, total, err := h.contentService.ListTemplates(c.Request.Context(), contentType, isPublic, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  templates,
		"total": total,
	})
}

// CreateTemplateRequest 创建模板请求
type CreateTemplateRequest struct {
	Name        string              `json:"name" binding:"required"`
	Type        types.ContentType `json:"type" binding:"required"`
	Description string              `json:"description"`
	Structure   string              `json:"structure"`
	Example     string              `json:"example"`
	Tags        []string            `json:"tags"`
	IsPublic    bool                `json:"is_public"`
}

// CreateTemplate 创建内容模板
func (h *Handler) CreateTemplate(c *gin.Context) {
	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := uuid.Parse(c.GetString("user_id"))

	template := &types.ContentTemplate{
		Name:        req.Name,
		Type:        req.Type,
		Description: req.Description,
		Structure:   req.Structure,
		Example:     req.Example,
		Tags:        req.Tags,
		IsPublic:    req.IsPublic,
		CreatedBy:   userID,
	}

	if err := h.contentService.CreateTemplate(c.Request.Context(), template); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, template)
}

// ListContents 列出营销内容
func (h *Handler) ListContents(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	contentType := types.ContentType(c.Query("type"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	contents, total, err := h.contentService.ListContents(c.Request.Context(), projectID, contentType, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  contents,
		"total": total,
	})
}

// CreateContent 创建营销内容
func (h *Handler) CreateContent(c *gin.Context) {
	var content types.MarketingContent
	if err := c.ShouldBindJSON(&content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	content.ProjectID, _ = uuid.Parse(c.GetString("project_id"))
	content.CreatedBy, _ = uuid.Parse(c.GetString("user_id"))

	if err := h.contentService.CreateContent(c.Request.Context(), &content); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, content)
}

// GetContent 获取营销内容
func (h *Handler) GetContent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	content, err := h.contentService.GetContent(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "content not found"})
		return
	}

	c.JSON(http.StatusOK, content)
}

// UpdateContent 更新营销内容
func (h *Handler) UpdateContent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var content types.MarketingContent
	if err := c.ShouldBindJSON(&content); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	content.ID = id
	if err := h.contentService.UpdateContent(c.Request.Context(), &content); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, content)
}

// DeleteContent 删除营销内容
func (h *Handler) DeleteContent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.contentService.DeleteContent(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// PublishContent 发布内容
func (h *Handler) PublishContent(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.contentService.PublishContent(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "content published"})
}

// ============ 社交媒体API ============

// ListSocialAccounts 列出社交账号
func (h *Handler) ListSocialAccounts(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	platform := types.SocialPlatform(c.Query("platform"))

	accounts, err := h.socialService.ListSocialAccounts(c.Request.Context(), projectID, platform)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, accounts)
}

// CreateSocialAccountRequest 创建社交账号请求
type CreateSocialAccountRequest struct {
	Platform    types.SocialPlatform `json:"platform" binding:"required"`
	AccountName string                   `json:"account_name" binding:"required"`
	AccountID   string                   `json:"account_id" binding:"required"`
}

// CreateSocialAccount 创建社交账号
func (h *Handler) CreateSocialAccount(c *gin.Context) {
	var req CreateSocialAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account := &types.SocialAccount{
		ProjectID:   uuid.MustParse(c.GetString("project_id")),
		Platform:    req.Platform,
		AccountName: req.AccountName,
		AccountID:   req.AccountID,
	}

	if err := h.socialService.CreateSocialAccount(c.Request.Context(), account); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, account)
}

// DeleteSocialAccount 删除社交账号
func (h *Handler) DeleteSocialAccount(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.socialService.DeleteSocialAccount(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// SchedulePostRequest 排期发布请求
type SchedulePostRequest struct {
	Content     string                   `json:"content" binding:"required"`
	Platforms   []types.SocialPlatform `json:"platforms" binding:"required"`
	ScheduledAt time.Time                `json:"scheduled_at" binding:"required"`
}

// SchedulePost 排期发布
func (h *Handler) SchedulePost(c *gin.Context) {
	var req SchedulePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post := &types.ScheduledPost{
		ProjectID:   uuid.MustParse(c.GetString("project_id")),
		Content:     req.Content,
		Platforms:   req.Platforms,
		ScheduledAt: req.ScheduledAt,
	}

	if err := h.socialService.SchedulePost(c.Request.Context(), post); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, post)
}

// ListScheduledPosts 列出排期发布
func (h *Handler) ListScheduledPosts(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	status := types.PostStatus(c.Query("status"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	posts, total, err := h.socialService.ListScheduledPosts(c.Request.Context(), projectID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  posts,
		"total": total,
	})
}

// CancelScheduledPost 取消排期发布
func (h *Handler) CancelScheduledPost(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.socialService.CancelScheduledPost(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "post cancelled"})
}

// GetUnifiedInbox 获取统一收件箱
func (h *Handler) GetUnifiedInbox(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	messages, err := h.socialService.GetUnifiedInbox(c.Request.Context(), projectID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, messages)
}

// ReplyToMessageRequest 回复消息请求
type ReplyToMessageRequest struct {
	Platform  types.SocialPlatform `json:"platform" binding:"required"`
	MessageID string                   `json:"message_id" binding:"required"`
	Reply     string                   `json:"reply" binding:"required"`
}

// ReplyToMessage 回复消息
func (h *Handler) ReplyToMessage(c *gin.Context) {
	var req ReplyToMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.socialService.ReplyToMessage(c.Request.Context(), req.Platform, req.MessageID, req.Reply); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "reply sent"})
}

// ============ 广告投放API ============

// ListCampaigns 列出广告活动
func (h *Handler) ListCampaigns(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	status := types.CampaignStatus(c.Query("status"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	campaigns, total, err := h.adsService.ListCampaigns(c.Request.Context(), projectID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  campaigns,
		"total": total,
	})
}

// CreateCampaign 创建广告活动
func (h *Handler) CreateCampaign(c *gin.Context) {
	var campaign types.AdCampaign
	if err := c.ShouldBindJSON(&campaign); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	campaign.ProjectID, _ = uuid.Parse(c.GetString("project_id"))

	if err := h.adsService.CreateCampaign(c.Request.Context(), &campaign); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, campaign)
}

// GetCampaign 获取广告活动
func (h *Handler) GetCampaign(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	campaign, err := h.adsService.GetCampaign(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "campaign not found"})
		return
	}

	c.JSON(http.StatusOK, campaign)
}

// UpdateCampaign 更新广告活动
func (h *Handler) UpdateCampaign(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var campaign types.AdCampaign
	if err := c.ShouldBindJSON(&campaign); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	campaign.ID = id
	if err := h.adsService.UpdateCampaign(c.Request.Context(), &campaign); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, campaign)
}

// DeleteCampaign 删除广告活动
func (h *Handler) DeleteCampaign(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.adsService.DeleteCampaign(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// LaunchCampaign 启动广告活动
func (h *Handler) LaunchCampaign(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.adsService.LaunchCampaign(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "campaign launched"})
}

// PauseCampaign 暂停广告活动
func (h *Handler) PauseCampaign(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.adsService.PauseCampaign(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "campaign paused"})
}

// ResumeCampaign 恢复广告活动
func (h *Handler) ResumeCampaign(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.adsService.ResumeCampaign(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "campaign resumed"})
}

// GetCampaignMetrics 获取广告活动指标
func (h *Handler) GetCampaignMetrics(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	metrics, err := h.adsService.GetCampaignMetrics(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, metrics)
}

// CalculateROI 计算ROI
func (h *Handler) CalculateROI(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	roi, err := h.adsService.CalculateROI(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"roi": roi})
}

// RecommendBudgetAllocation 推荐预算分配
func (h *Handler) RecommendBudgetAllocation(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))

	allocations, err := h.adsService.RecommendBudgetAllocation(c.Request.Context(), projectID, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, allocations)
}

// ============ 数据分析API ============

// GetDashboardStats 获取仪表板统计
func (h *Handler) GetDashboardStats(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))

	stats, err := h.analyticsService.GetDashboardStats(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// AnalyzeFunnel 分析转化漏斗
func (h *Handler) AnalyzeFunnel(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	steps := c.QueryArray("steps")
	if len(steps) == 0 {
		steps = []string{"impression", "click", "signup", "purchase"}
	}

	startTime, _ := time.Parse(time.RFC3339, c.DefaultQuery("start_time", time.Now().AddDate(0, -1, 0).Format(time.RFC3339)))
	endTime, _ := time.Parse(time.RFC3339, c.DefaultQuery("end_time", time.Now().Format(time.RFC3339)))

	funnel, err := h.analyticsService.AnalyzeFunnel(c.Request.Context(), projectID, steps, startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, funnel)
}

// AnalyzeCohort 分析群组
func (h *Handler) AnalyzeCohort(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	startDate, _ := time.Parse("2006-01-02", c.DefaultQuery("start_date", time.Now().AddDate(0, -3, 0).Format("2006-01-02")))
	endDate, _ := time.Parse("2006-01-02", c.DefaultQuery("end_date", time.Now().Format("2006-01-02")))
	cohortSize, _ := strconv.Atoi(c.DefaultQuery("cohort_size", "30"))

	analysis, err := h.analyticsService.AnalyzeCohort(c.Request.Context(), projectID, startDate, endDate, cohortSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, analysis)
}

// AnalyzeAttribution 归因分析
func (h *Handler) AnalyzeAttribution(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	startTime, _ := time.Parse(time.RFC3339, c.DefaultQuery("start_time", time.Now().AddDate(0, -1, 0).Format(time.RFC3339)))
	endTime, _ := time.Parse(time.RFC3339, c.DefaultQuery("end_time", time.Now().Format(time.RFC3339)))

	// 简化实现 - 直接返回可用的归因分析
	results, err := h.analyticsService.GetAttribution(c.Request.Context(), projectID, startTime, endTime, "last_touch")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

// GetUserProfile 获取用户画像
func (h *Handler) GetUserProfile(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	profile, err := h.analyticsService.GetUserProfile(c.Request.Context(), projectID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

// ============ CRM API ============

// ListContacts 列出联系人
func (h *Handler) ListContacts(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	status := types.ContactStatus(c.Query("status"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	contacts, total, err := h.crmService.ListContacts(c.Request.Context(), projectID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  contacts,
		"total": total,
	})
}

// CreateContact 创建联系人
func (h *Handler) CreateContact(c *gin.Context) {
	var contact types.CRMContact
	if err := c.ShouldBindJSON(&contact); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	contact.ProjectID, _ = uuid.Parse(c.GetString("project_id"))

	if err := h.crmService.CreateContact(c.Request.Context(), &contact); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, contact)
}

// GetContact 获取联系人
func (h *Handler) GetContact(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	contact, err := h.crmService.GetContact(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "contact not found"})
		return
	}

	c.JSON(http.StatusOK, contact)
}

// UpdateContact 更新联系人
func (h *Handler) UpdateContact(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var contact types.CRMContact
	if err := c.ShouldBindJSON(&contact); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	contact.ID = id
	if err := h.crmService.UpdateContact(c.Request.Context(), &contact); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, contact)
}

// DeleteContact 删除联系人
func (h *Handler) DeleteContact(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.crmService.DeleteContact(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// AddContactTagRequest 添加标签请求
type AddContactTagRequest struct {
	Tag string `json:"tag" binding:"required"`
}

// AddContactTag 添加联系人标签
func (h *Handler) AddContactTag(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req AddContactTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.crmService.AddContactTag(c.Request.Context(), id, req.Tag); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tag added"})
}

// RemoveContactTag 移除联系人标签
func (h *Handler) RemoveContactTag(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	tag := c.Param("tag")

	if err := h.crmService.RemoveContactTag(c.Request.Context(), id, tag); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tag removed"})
}

// UpdateContactStatusRequest 更新状态请求
type UpdateContactStatusRequest struct {
	Status types.ContactStatus `json:"status" binding:"required"`
}

// UpdateContactStatus 更新联系人状态
func (h *Handler) UpdateContactStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req UpdateContactStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.crmService.UpdateContactStatus(c.Request.Context(), id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "status updated"})
}

// SearchContacts 搜索联系人
func (h *Handler) SearchContacts(c *gin.Context) {
	projectID, _ := uuid.Parse(c.GetString("project_id"))
	query := c.Query("q")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	contacts, err := h.crmService.SearchContacts(c.Request.Context(), projectID, query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, contacts)
}
