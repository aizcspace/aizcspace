package rl

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler handles RL HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new RL handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers RL routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	rl := router.Group("/rl")
	{
		// Training
		rl.POST("/train", h.StartTraining)
		rl.GET("/train/:id", h.GetTrainingStatus)
		rl.POST("/train/:id/stop", h.StopTraining)
		rl.GET("/train", h.ListTrainingJobs)

		// Models
		rl.GET("/models", h.ListModels)
		rl.GET("/models/:id", h.GetModel)
		rl.POST("/models/:id/deploy", h.DeployModel)
		rl.POST("/models/:id/undeploy", h.UndeployModel)
		rl.DELETE("/models/:id", h.DeleteModel)

		// Inference
		rl.POST("/predict", h.Predict)

		// Backtest
		rl.POST("/backtest", h.RunBacktest)
	}
}

// StartTraining starts a new training job
func (h *Handler) StartTraining(c *gin.Context) {
	var req StartTrainingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status, err := h.service.StartTraining(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, status)
}

// GetTrainingStatus gets training status
func (h *Handler) GetTrainingStatus(c *gin.Context) {
	jobID := c.Param("id")

	status, err := h.service.GetTrainingStatus(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// StopTraining stops a training job
func (h *Handler) StopTraining(c *gin.Context) {
	jobID := c.Param("id")

	if err := h.service.StopTraining(jobID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "training stopped"})
}

// ListTrainingJobs lists all training jobs
func (h *Handler) ListTrainingJobs(c *gin.Context) {
	jobs, err := h.service.ListTrainingJobs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"jobs": jobs})
}

// ListModels lists all models
func (h *Handler) ListModels(c *gin.Context) {
	models, err := h.service.ListModels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"models": models})
}

// GetModel gets a model
func (h *Handler) GetModel(c *gin.Context) {
	modelID := c.Param("id")

	model, err := h.service.GetModel(modelID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model)
}

// DeployModel deploys a model
func (h *Handler) DeployModel(c *gin.Context) {
	modelID := c.Param("id")

	if err := h.service.DeployModel(modelID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "model deployed"})
}

// UndeployModel undeploys a model
func (h *Handler) UndeployModel(c *gin.Context) {
	modelID := c.Param("id")

	if err := h.service.UndeployModel(modelID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "model undeployed"})
}

// DeleteModel deletes a model
func (h *Handler) DeleteModel(c *gin.Context) {
	modelID := c.Param("id")

	if err := h.service.DeleteModel(modelID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "model deleted"})
}

// Predict makes a prediction
func (h *Handler) Predict(c *gin.Context) {
	var req PredictRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.Predict(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// RunBacktest runs a backtest
func (h *Handler) RunBacktest(c *gin.Context) {
	var req RunBacktestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.RunBacktest(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
