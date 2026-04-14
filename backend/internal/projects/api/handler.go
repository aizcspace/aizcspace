// Package api provides HTTP handlers for projects
package api

import (
	"net/http"
	"strconv"

	billingService "gaas-platform/backend/internal/billing/service"
	projectService "gaas-platform/backend/internal/projects/service"
	tokenService "gaas-platform/backend/internal/token/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Handler provides HTTP handlers for project operations
type Handler struct {
	service        *projectService.Service
	billingService billingService.BillingService
	tokenService   tokenService.TokenService
}

// NewHandler creates a new project handler
func NewHandler(service *projectService.Service, billingService billingService.BillingService, tokenService tokenService.TokenService) *Handler {
	return &Handler{
		service:        service,
		billingService: billingService,
		tokenService:   tokenService,
	}
}

// RegisterRoutes registers project routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	projects := router.Group("/projects")
	// Add test auth middleware - extracts userID from X-User-ID header
	projects.Use(func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			userID = "test-user-123"
		}
		c.Set("userID", userID)
		c.Next()
	})
	{
		projects.GET("", h.ListProjects)
		projects.POST("", h.CreateProject)
		projects.GET("/:id", h.GetProject)
		projects.PUT("/:id", h.UpdateProject)
		projects.DELETE("/:id", h.DeleteProject)

		// Balance and staking routes
		projects.GET("/:id/balance", h.GetProjectBalance)
		projects.GET("/:id/staking-status", h.GetStakingStatus)

		// Member routes
		projects.GET("/:id/members", h.ListMembers)
		projects.POST("/:id/members", h.AddMember)
		projects.DELETE("/:id/members/:keycloakId", h.RemoveMember)
	}
}

// CreateProject handles project creation
func (h *Handler) CreateProject(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by auth middleware)
	ownerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	project, err := h.service.CreateProject(c.Request.Context(), &projectService.CreateProjectRequest{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		OwnerID:         ownerID.(string),
		GitlabProjectID: req.GitlabProjectID,
		GitlabRepoURL:   req.GitlabRepoURL,
		DefaultBranch:   req.DefaultBranch,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ToProjectResponse(project))
}

// GetProject handles getting a single project
func (h *Handler) GetProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	project, err := h.service.GetProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	c.JSON(http.StatusOK, ToProjectResponse(project))
}

// ListProjects handles listing projects
func (h *Handler) ListProjects(c *gin.Context) {
	ownerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	resp, err := h.service.ListProjects(c.Request.Context(), &projectService.ListProjectsRequest{
		OwnerID: ownerID.(string),
		Page:    page,
		Limit:   limit,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ToProjectListResponse(resp.Projects, resp.Page, resp.Limit, resp.Total))
}

// UpdateProject handles updating a project
func (h *Handler) UpdateProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	var req UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.service.UpdateProject(c.Request.Context(), id, &projectService.UpdateProjectRequest{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		Status:          req.Status,
		GitlabProjectID: req.GitlabProjectID,
		GitlabRepoURL:   req.GitlabRepoURL,
		DefaultBranch:   req.DefaultBranch,
	})

	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ToProjectResponse(project))
}

// DeleteProject handles deleting a project
func (h *Handler) DeleteProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	if err := h.service.DeleteProject(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// ListMembers handles listing project members
func (h *Handler) ListMembers(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	members, err := h.service.ListMembers(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]MemberResponse, len(members))
	for i, m := range members {
		items[i] = ToMemberResponse(&m)
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

// AddMember handles adding a member to a project
func (h *Handler) AddMember(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	var req AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	member, err := h.service.AddMember(c.Request.Context(), &projectService.AddMemberRequest{
		ProjectID:  id,
		KeycloakID: req.KeycloakID,
		Role:       req.Role,
	})

	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "member already exists" {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ToMemberResponse(member))
}

// RemoveMember handles removing a member from a project
func (h *Handler) RemoveMember(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	keycloakID := c.Param("keycloakId")

	if err := h.service.RemoveMember(c.Request.Context(), id, keycloakID); err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "cannot remove project owner" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetProjectBalance handles getting project balance
func (h *Handler) GetProjectBalance(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	project, err := h.service.GetProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	currency := c.DefaultQuery("currency", "AIZC")

	wallet, err := h.billingService.GetWallet(c.Request.Context(), project.OwnerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var balance float64
	switch currency {
	case "AIZC":
		balance = wallet.AIZCBalance
	case "AIT":
		balance = wallet.AITBalance
	default:
		balance = wallet.AIZCBalance
	}

	c.JSON(http.StatusOK, gin.H{
		"project_id": id.String(),
		"owner_id":   project.OwnerID,
		"balance":    strconv.FormatFloat(balance, 'f', 2, 64),
		"currency":   currency,
	})
}

// GetStakingStatus handles getting project staking status
func (h *Handler) GetStakingStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	project, err := h.service.GetProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	stakings, total, err := h.tokenService.ListStakings(c.Request.Context(), project.OwnerID, 1, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var totalStaked, pendingRewards, claimedRewards float64
	var activeStakes int
	var avgAPY float64
	var lockPeriodDays int

	for _, s := range stakings {
		totalStaked += s.Amount
		pendingRewards += s.Reward
		avgAPY += s.APY
		if s.Status == "active" {
			activeStakes++
		}
		if lockPeriodDays == 0 || s.Period < lockPeriodDays {
			lockPeriodDays = s.Period
		}
	}

	if len(stakings) > 0 {
		avgAPY = avgAPY / float64(len(stakings))
	}

	status := "inactive"
	if activeStakes > 0 {
		status = "active"
	}

	c.JSON(http.StatusOK, gin.H{
		"project_id":       id.String(),
		"owner_id":         project.OwnerID,
		"status":           status,
		"staked_amount":    strconv.FormatFloat(totalStaked, 'f', 2, 64),
		"pending_rewards":  strconv.FormatFloat(pendingRewards, 'f', 2, 64),
		"claimed_rewards":  strconv.FormatFloat(claimedRewards, 'f', 2, 64),
		"apy":              avgAPY * 100, // percentage
		"lock_period_days": lockPeriodDays,
		"total_stakes":     total,
		"active_stakes":    activeStakes,
	})
}
