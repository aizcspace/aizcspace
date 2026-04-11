// Package api provides HTTP handlers for the talent module
package api

import (
	"net/http"
	"strings"
	"time"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/service"
	"gaas-platform/backend/internal/talent/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler handles HTTP requests for talent module
type Handler struct {
	projectService  *service.ProjectService
	resumeService  *service.ResumeService
	matchingService *service.MatchingService
	paymentService *service.PaymentService
	repo           *repository.Repository
}

// NewHandler creates a new API handler
func NewHandler(db *gorm.DB) *Handler {
	repo := repository.New(db)
	return &Handler{
		projectService:  service.NewProjectService(repo),
		resumeService:   service.NewResumeService(repo),
		matchingService: service.NewMatchingService(repo),
		paymentService:  service.NewPaymentService(repo),
		repo:            repo,
	}
}

// RegisterRoutes registers all talent routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Project routes
	projects := router.Group("/projects")
	{
		projects.POST("", h.CreateProject)
		projects.GET("", h.ListProjects)
		projects.GET("/:id", h.GetProject)
		projects.PUT("/:id", h.UpdateProject)
		projects.POST("/:id/salary", h.ConfigureSalary)
		projects.DELETE("/:id", h.DeleteProject)
	}

	// Resume routes
	resumes := router.Group("/resumes")
	{
		resumes.POST("", h.CreateResume)
		resumes.GET("", h.ListResumes)
		resumes.PUT("/:id", h.UpdateResume)
		resumes.DELETE("/:id", h.DeleteResume)
	}

	// Match routes
	matches := router.Group("/matches")
	{
		matches.GET("", h.ListMatches)
		matches.POST("/:id/accept", h.AcceptMatch)
		matches.POST("/:id/reject", h.RejectMatch)
	}

	// Payment routes
	payments := router.Group("/payments")
	{
		payments.POST("/disburse", h.DisbursePayment)
		payments.GET("/:id", h.GetPayment)
		payments.GET("/user/:userId", h.ListUserPayments)
	}
}

// Project Handlers

// CreateProject creates a new project
func (h *Handler) CreateProject(c *gin.Context) {
	var project types.Project
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	project.Status = types.ProjectStatusOpen
	project.ID = generateID()
	if err := h.repo.Project.Create(c.Request.Context(), &project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, project)
}

// ListProjects lists all projects
func (h *Handler) ListProjects(c *gin.Context) {
	offset, limit := getPagination(c)
	employerID := c.Query("employer_id")

	var projects []*types.Project
	var total int64
	var err error

	if employerID != "" {
		projects, total, err = h.repo.Project.ListByEmployer(c.Request.Context(), employerID, offset, limit)
	} else {
		projects, total, err = h.repo.Project.List(c.Request.Context(), offset, limit)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": projects, "total": total})
}

// GetProject gets a project by ID
func (h *Handler) GetProject(c *gin.Context) {
	id := c.Param("id")
	project, err := h.repo.Project.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if project == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.JSON(http.StatusOK, project)
}

// UpdateProject updates a project
func (h *Handler) UpdateProject(c *gin.Context) {
	id := c.Param("id")
	var project types.Project
	if err := c.ShouldBindJSON(&project); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	project.ID = id
	if err := h.repo.Project.Update(c.Request.Context(), &project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, project)
}

// ConfigureSalary configures salary for a project
func (h *Handler) ConfigureSalary(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		SalaryAIZC  int64 `json:"salary_aizc"`
		SalaryToken int64 `json:"salary_token"`
		VestingDays int   `json:"vesting_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Salary is configured via application when hiring
	c.JSON(http.StatusOK, gin.H{"message": "salary configured", "project_id": id})
}

// DeleteProject deletes a project
func (h *Handler) DeleteProject(c *gin.Context) {
	id := c.Param("id")
	if err := h.repo.Project.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// Resume Handlers

// CreateResume creates a new resume
func (h *Handler) CreateResume(c *gin.Context) {
	var resume types.Talent
	if err := c.ShouldBindJSON(&resume); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resume.ID = generateID()
	resume.Status = types.TalentStatusActive
	if err := h.repo.Talent.Create(c.Request.Context(), &resume); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resume)
}

// ListResumes lists all resumes
func (h *Handler) ListResumes(c *gin.Context) {
	offset, limit := getPagination(c)
	talents, total, err := h.repo.Talent.List(c.Request.Context(), offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": talents, "total": total})
}

// UpdateResume updates a resume
func (h *Handler) UpdateResume(c *gin.Context) {
	id := c.Param("id")
	var talent types.Talent
	if err := c.ShouldBindJSON(&talent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	talent.ID = id
	if err := h.repo.Talent.Update(c.Request.Context(), &talent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, talent)
}

// DeleteResume deletes a resume
func (h *Handler) DeleteResume(c *gin.Context) {
	id := c.Param("id")
	if err := h.repo.Talent.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// Match Handlers

// ListMatches lists AI matches
func (h *Handler) ListMatches(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id required"})
		return
	}
	offset, limit := getPagination(c)
	matches, total, err := h.matchingService.ListMatches(c.Request.Context(), userID, offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": matches, "total": total})
}

// AcceptMatch accepts a match
func (h *Handler) AcceptMatch(c *gin.Context) {
	id := c.Param("id")
	parts := strings.Split(id, "-")
	if len(parts) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match id"})
		return
	}
	projectID := parts[0]
	talentID := parts[1]
	if err := h.matchingService.AcceptMatch(c.Request.Context(), projectID, talentID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "match accepted"})
}

// RejectMatch rejects a match
func (h *Handler) RejectMatch(c *gin.Context) {
	id := c.Param("id")
	parts := strings.Split(id, "-")
	if len(parts) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid match id"})
		return
	}
	projectID := parts[0]
	talentID := parts[1]
	if err := h.matchingService.RejectMatch(c.Request.Context(), projectID, talentID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "match rejected"})
}

// Payment Handlers

// DisbursePayment disburses payment
func (h *Handler) DisbursePayment(c *gin.Context) {
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Amount int64  `json:"amount" binding:"required"`
		Token  string `json:"token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Token == "" {
		req.Token = "AIZC"
	}
	if err := h.paymentService.DisbursePayment(c.Request.Context(), req.UserID, req.Amount, req.Token); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "payment disbursed"})
}

// GetPayment gets a payment by ID
func (h *Handler) GetPayment(c *gin.Context) {
	id := c.Param("id")
	payment, err := h.paymentService.GetPayment(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if payment == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
		return
	}
	c.JSON(http.StatusOK, payment)
}

// ListUserPayments lists payments for a user
func (h *Handler) ListUserPayments(c *gin.Context) {
	userID := c.Param("userId")
	payments, err := h.paymentService.ListUserPayments(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": payments})
}

// Helper functions

func getPagination(c *gin.Context) (offset, limit int) {
	offset = 0
	limit = 20
	if o := c.Query("offset"); o != "" {
		if v := parseInt(o); v > 0 {
			offset = v
		}
	}
	if l := c.Query("limit"); l != "" {
		if v := parseInt(l); v > 0 && v <= 100 {
			limit = v
		}
	}
	return
}

func parseInt(s string) int {
	var n int
	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			n = n*10 + int(ch-'0')
		}
	}
	return n
}

func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	now := time.Now().UnixNano()
	for i := range b {
		b[i] = letters[now%int64(len(letters))]
		now = now/10 + 1
	}
	return string(b)
}
