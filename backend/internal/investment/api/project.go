package api

import (
	"net/http"

	"gaas-platform/backend/internal/investment/service"
	"gaas-platform/backend/internal/investment/types"

	"github.com/gin-gonic/gin"
)

// CreateProject handles project creation
func (h *Handler) CreateProject(c *gin.Context) {
	var req service.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	ownerID := getUserID(c)
	if ownerID == "" {
		c.JSON(http.StatusUnauthorized, Response{Error: "unauthorized"})
		return
	}

	project, err := h.projectService.CreateProject(c.Request.Context(), ownerID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{Data: project})
}

// ListProjects handles project listing
func (h *Handler) ListProjects(c *gin.Context) {
	status := c.Query("status")
	offset, limit := parsePagination(c)

	var projects []types.Project
	var total int64
	var err error

	if status != "" {
		projects, total, err = h.projectService.ListProjects(c.Request.Context(), types.ProjectStatus(status), offset, limit)
	} else {
		projects, total, err = h.projectService.ListProjects(c.Request.Context(), "", offset, limit)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{
		Data: map[string]interface{}{
			"items": projects,
			"total": total,
		},
	})
}

// GetProjectCategories returns project categories
func (h *Handler) GetProjectCategories(c *gin.Context) {
	categories := []map[string]string{
		{"value": "llm", "label": "LLM"},
		{"value": "image", "label": "Image"},
		{"value": "audio", "label": "Audio"},
		{"value": "video", "label": "Video"},
		{"value": "code", "label": "Code"},
		{"value": "other", "label": "Other"},
	}
	c.JSON(http.StatusOK, Response{Data: categories})
}

// GetProject handles project retrieval
func (h *Handler) GetProject(c *gin.Context) {
	id := c.Param("id")

	project, err := h.projectService.GetProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: project})
}

// UpdateProject handles project update
func (h *Handler) UpdateProject(c *gin.Context) {
	id := c.Param("id")

	var req service.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	project, err := h.projectService.UpdateProject(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: project})
}

// DeleteProject handles project deletion
func (h *Handler) DeleteProject(c *gin.Context) {
	id := c.Param("id")

	if err := h.projectService.DeleteProject(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "project deleted"})
}

// SubmitProject handles project submission for review
func (h *Handler) SubmitProject(c *gin.Context) {
	id := c.Param("id")

	project, err := h.projectService.SubmitProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: project})
}

// ReviewProject handles project review
func (h *Handler) ReviewProject(c *gin.Context) {
	id := c.Param("id")
	reviewerID := getUserID(c)

	var req service.ReviewProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	project, err := h.projectService.ReviewProject(c.Request.Context(), id, reviewerID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: project})
}

// ActivateProject handles project activation
func (h *Handler) ActivateProject(c *gin.Context) {
	id := c.Param("id")

	project, err := h.projectService.ActivateProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: project})
}

// CloseProject handles project closure
func (h *Handler) CloseProject(c *gin.Context) {
	id := c.Param("id")

	project, err := h.projectService.CloseProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: project})
}

// GetProjectStats handles project stats retrieval
func (h *Handler) GetProjectStats(c *gin.Context) {
	id := c.Param("id")

	stats, err := h.projectService.GetProjectStats(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: stats})
}

// GetProjectReviews handles project reviews retrieval
func (h *Handler) GetProjectReviews(c *gin.Context) {
	id := c.Param("id")

	reviews, err := h.projectService.GetProjectReviews(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: reviews})
}

// AssessProjectRisk handles project risk assessment
func (h *Handler) AssessProjectRisk(c *gin.Context) {
	id := c.Param("id")
	assessorID := getUserID(c)

	var req service.AssessProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	rating, err := h.riskService.AssessProject(c.Request.Context(), id, assessorID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: rating})
}

// GetProjectRisk handles project risk retrieval
func (h *Handler) GetProjectRisk(c *gin.Context) {
	id := c.Param("id")

	rating, err := h.riskService.GetRiskRating(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, Response{Data: rating})
}
