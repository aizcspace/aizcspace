// Package launchpad provides AI project token launchpad functionality
package launchpad

import (
	"log/slog"
	"net/http"

	"gaas-platform/backend/internal/launchpad/crowd"
	"gaas-platform/backend/internal/launchpad/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler 处理器
type Handler struct {
	projectService       *service.ProjectService
	kycService           *service.KYCService
	vestingService       *service.VestingService
	distributionService  *service.DistributionService
	saleService          *crowd.SaleService
	contributionService  *crowd.ContributionService
	allocationService    *crowd.AllocationService
}

// NewHandler 创建处理器
func NewHandler(db *gorm.DB) *Handler {
	logger := slog.Default()
	return &Handler{
		projectService:      service.NewProjectService(),
		kycService:          service.NewKYCService(),
		vestingService:      service.NewVestingService(db, logger, nil),
		distributionService: service.NewDistributionService(),
		saleService:         crowd.NewSaleService(),
		contributionService: crowd.NewContributionService(),
		allocationService:   crowd.NewAllocationService(),
	}
}

// CreateProject 创建项目
// POST /api/v1/launchpad/projects
func (h *Handler) CreateProject(c *gin.Context) {
	var req service.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.projectService.Create(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

// ListProjects 获取项目列表
// GET /api/v1/launchpad/projects
func (h *Handler) ListProjects(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"projects": []service.Project{},
	})
}

// GetProject 获取项目详情
// GET /api/v1/launchpad/projects/:id
func (h *Handler) GetProject(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "project id required"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

// ParticipateCrowd 参与众筹
// POST /api/v1/launchpad/crowds
func (h *Handler) ParticipateCrowd(c *gin.Context) {
	var req crowd.ParticipateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := "current_user_id"
	contribution, err := h.contributionService.Participate(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, contribution)
}

// GetMyContributions 获取我的份额
// GET /api/v1/launchpad/my-contributions
func (h *Handler) GetMyContributions(c *gin.Context) {
	userID := "current_user_id"
	contributions, err := h.contributionService.GetUserContributions(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"contributions": contributions})
}

// RegisterRoutes 注册路由
func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB) {
	h := NewHandler(db)

	launchpadGroup := router.Group("/launchpad")
	{
		// 项目管理
		launchpadGroup.POST("/projects", h.CreateProject)
		launchpadGroup.GET("/projects", h.ListProjects)
		launchpadGroup.GET("/projects/:id", h.GetProject)

		// 众筹
		launchpadGroup.POST("/crowds", h.ParticipateCrowd)
		launchpadGroup.GET("/my-contributions", h.GetMyContributions)
	}
}
