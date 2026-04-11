// Package handler provides HTTP handlers for video module
package handler

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/scheduler"
	"gaas-platform/backend/internal/video/service"

	"github.com/gin-gonic/gin"
)

// Handler handles video API requests
type Handler struct {
	projectSvc *service.ProjectService
	assetSvc   *service.AssetService
	aiSvc      *service.AIService
	renderSvc  *service.RenderService
	sceneSvc   *service.SceneService
	scheduler  *scheduler.Scheduler
}

// NewHandler creates a new video handler
func NewHandler(
	projectSvc *service.ProjectService,
	assetSvc *service.AssetService,
	aiSvc *service.AIService,
	renderSvc *service.RenderService,
	sceneSvc *service.SceneService,
	sched *scheduler.Scheduler,
) *Handler {
	return &Handler{
		projectSvc: projectSvc,
		assetSvc:   assetSvc,
		aiSvc:      aiSvc,
		renderSvc:  renderSvc,
		sceneSvc:   sceneSvc,
		scheduler:  sched,
	}
}

// RegisterRoutes registers video routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	video := router.Group("/video")
	{
		// Project routes
		projects := video.Group("/projects")
		{
			projects.POST("", h.createProject)
			projects.GET("", h.listProjects)
			projects.GET("/:id", h.getProject)
			projects.PUT("/:id", h.updateProject)
			projects.DELETE("/:id", h.deleteProject)
			projects.POST("/:id/duplicate", h.duplicateProject)
			projects.POST("/:id/render", h.startRender)
			projects.POST("/:id/cancel", h.cancelRender)
			projects.GET("/:id/with-assets", h.getProjectWithAssets)
		}

		// Asset routes
		assets := video.Group("/assets")
		{
			assets.POST("", h.uploadAsset)
			assets.GET("", h.listAssets)
			assets.GET("/by-type/:type", h.listAssetsByType)
			assets.GET("/:id", h.getAsset)
			assets.PUT("/:id", h.updateAsset)
			assets.DELETE("/:id", h.deleteAsset)
			assets.POST("/:id/thumbnail", h.generateThumbnail)
			assets.GET("/stats", h.getAssetStats)
		}

		// AI Generation routes
		ai := video.Group("/ai")
		{
			ai.POST("/text-to-video", h.generateTextToVideo)
			ai.POST("/image-to-video", h.generateImageToVideo)
			ai.POST("/style-transfer", h.styleTransfer)
			ai.GET("/generations", h.listGenerationRequests)
			ai.GET("/generations/:id", h.getGenerationRequest)
			ai.GET("/models", h.getAvailableModels)
			ai.POST("/estimate-cost", h.estimateCost)
			ai.POST("/create-project", h.createProjectFromGeneration)
		}

		// Render task routes
		tasks := video.Group("/tasks")
		{
			tasks.GET("", h.listRenderTasks)
			tasks.GET("/:id", h.getRenderTask)
			tasks.POST("/:id/cancel", h.cancelRenderTask)
			tasks.GET("/queue/stats", h.getQueueStats)
		}

		// Scene routes
		scenes := video.Group("/scenes")
		{
			scenes.POST("", h.createScene)
			scenes.GET("/project/:projectId", h.listScenes)
			scenes.GET("/:id", h.getScene)
			scenes.PUT("/:id", h.updateScene)
			scenes.DELETE("/:id", h.deleteScene)
			scenes.POST("/:id/duplicate", h.duplicateScene)
			scenes.POST("/:id/assets/:assetId", h.addAssetToScene)
			scenes.DELETE("/:id/assets/:assetId", h.removeAssetFromScene)
		}
	}
}

// Project handlers

func (h *Handler) createProject(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.projectSvc.CreateProject(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

func (h *Handler) listProjects(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	projects, total, err := h.projectSvc.ListProjects(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  projects,
		"total": total,
		"page":  page,
	})
}

func (h *Handler) getProject(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	project, err := h.projectSvc.GetProject(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *Handler) updateProject(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	var req service.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.projectSvc.UpdateProject(c.Request.Context(), userID, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, project)
}

func (h *Handler) deleteProject(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	if err := h.projectSvc.DeleteProject(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) duplicateProject(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.projectSvc.DuplicateProject(c.Request.Context(), userID, id, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

func (h *Handler) startRender(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	var req service.StartRenderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.projectSvc.StartRender(c.Request.Context(), userID, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (h *Handler) cancelRender(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	if err := h.projectSvc.CancelRender(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "render cancelled"})
}

func (h *Handler) getProjectWithAssets(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	project, err := h.projectSvc.GetProjectWithAssets(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, project)
}

// Asset handlers

func (h *Handler) uploadAsset(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	projectID := c.Query("project_id")

	var req service.UploadAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := h.assetSvc.UploadAsset(c.Request.Context(), userID, projectID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, asset)
}

func (h *Handler) listAssets(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	assets, total, err := h.assetSvc.ListAssets(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  assets,
		"total": total,
		"page":  page,
	})
}

func (h *Handler) listAssetsByType(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	assetType := domain.AssetType(c.Param("type"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	assets, total, err := h.assetSvc.ListAssetsByType(c.Request.Context(), userID, assetType, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  assets,
		"total": total,
		"page":  page,
	})
}

func (h *Handler) getAsset(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	asset, err := h.assetSvc.GetAsset(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, asset)
}

func (h *Handler) updateAsset(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	var req service.UpdateAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := h.assetSvc.UpdateAsset(c.Request.Context(), userID, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, asset)
}

func (h *Handler) deleteAsset(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	if err := h.assetSvc.DeleteAsset(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) generateThumbnail(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	thumbnailURL, err := h.assetSvc.GenerateThumbnail(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"thumbnail_url": thumbnailURL})
}

func (h *Handler) getAssetStats(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	stats, err := h.assetSvc.GetAssetStats(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// AI Generation handlers

func (h *Handler) generateTextToVideo(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.GenerateTextToVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	genReq, err := h.aiSvc.GenerateTextToVideo(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, genReq)
}

func (h *Handler) generateImageToVideo(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.GenerateImageToVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	genReq, err := h.aiSvc.GenerateImageToVideo(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, genReq)
}

func (h *Handler) styleTransfer(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req service.StyleTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	genReq, err := h.aiSvc.StyleTransfer(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, genReq)
}

func (h *Handler) listGenerationRequests(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	requests, total, err := h.aiSvc.ListGenerationRequests(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  requests,
		"total": total,
		"page":  page,
	})
}

func (h *Handler) getGenerationRequest(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	genReq, err := h.aiSvc.GetGenerationRequest(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, genReq)
}

func (h *Handler) getAvailableModels(c *gin.Context) {
	models := h.aiSvc.GetAvailableModels()
	c.JSON(http.StatusOK, models)
}

func (h *Handler) estimateCost(c *gin.Context) {
	var req service.EstimateCostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cost := h.aiSvc.EstimateCost(&req)
	c.JSON(http.StatusOK, gin.H{"estimated_cost": cost})
}

func (h *Handler) createProjectFromGeneration(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	var req struct {
		GenerationID string `json:"generation_id" binding:"required"`
		ProjectName  string `json:"project_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.aiSvc.CreateProjectFromGeneration(c.Request.Context(), userID, req.GenerationID, req.ProjectName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

// Render task handlers

func (h *Handler) listRenderTasks(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	tasks, total, err := h.renderSvc.ListTasks(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  tasks,
		"total": total,
		"page":  page,
	})
}

func (h *Handler) getRenderTask(c *gin.Context) {
	id := c.Param("id")
	task, err := h.renderSvc.GetTask(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *Handler) cancelRenderTask(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	if err := h.renderSvc.CancelTask(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "task cancelled"})
}

func (h *Handler) getQueueStats(c *gin.Context) {
	if h.scheduler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "scheduler not available"})
		return
	}

	status, err := h.scheduler.GetQueueStatus(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// Scene handlers

func (h *Handler) createScene(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	projectID := c.Query("project_id")

	var req service.CreateSceneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	scene, err := h.sceneSvc.CreateScene(c.Request.Context(), userID, projectID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, scene)
}

func (h *Handler) listScenes(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	projectID := c.Param("projectId")
	scenes, err := h.sceneSvc.ListScenes(c.Request.Context(), userID, projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, scenes)
}

func (h *Handler) getScene(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	scene, err := h.sceneSvc.GetScene(c.Request.Context(), userID, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, scene)
}

func (h *Handler) updateScene(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	var req service.UpdateSceneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	scene, err := h.sceneSvc.UpdateScene(c.Request.Context(), userID, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, scene)
}

func (h *Handler) deleteScene(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	if err := h.sceneSvc.DeleteScene(c.Request.Context(), userID, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) duplicateScene(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	id := c.Param("id")
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	scene, err := h.sceneSvc.DuplicateScene(c.Request.Context(), userID, id, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, scene)
}

func (h *Handler) addAssetToScene(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	sceneID := c.Param("id")
	assetID := c.Param("assetId")

	if err := h.sceneSvc.AddAssetToScene(c.Request.Context(), userID, sceneID, assetID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "asset added to scene"})
}

func (h *Handler) removeAssetFromScene(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = "default_user"
	}

	sceneID := c.Param("id")
	assetID := c.Param("assetId")

	if err := h.sceneSvc.RemoveAssetFromScene(c.Request.Context(), userID, sceneID, assetID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "asset removed from scene"})
}
