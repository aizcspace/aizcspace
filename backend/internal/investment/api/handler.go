// Package api provides HTTP handlers for investment module
package api

import (
	"strconv"

	"gaas-platform/backend/internal/investment/service"

	"github.com/gin-gonic/gin"
)

// Handler provides HTTP handlers for investment module
type Handler struct {
	projectService     *service.ProjectService
	investmentService  *service.InvestmentService
	dividendService    *service.DividendService
	riskService        *service.RiskService
	contractService    *service.ContractService
}

// NewHandler creates a new investment handler
func NewHandler(
	projectService *service.ProjectService,
	investmentService *service.InvestmentService,
	dividendService *service.DividendService,
	riskService *service.RiskService,
	contractService *service.ContractService,
) *Handler {
	return &Handler{
		projectService:    projectService,
		investmentService: investmentService,
		dividendService:   dividendService,
		riskService:       riskService,
		contractService:   contractService,
	}
}

// RegisterRoutes registers investment routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Projects
	projects := router.Group("/investment/projects")
	{
		projects.POST("", h.CreateProject)
		projects.GET("", h.ListProjects)
		projects.GET("/categories", h.GetProjectCategories)
		projects.GET("/:id", h.GetProject)
		projects.PUT("/:id", h.UpdateProject)
		projects.DELETE("/:id", h.DeleteProject)
		projects.POST("/:id/submit", h.SubmitProject)
		projects.POST("/:id/review", h.ReviewProject)
		projects.POST("/:id/activate", h.ActivateProject)
		projects.POST("/:id/close", h.CloseProject)
		projects.GET("/:id/stats", h.GetProjectStats)
		projects.GET("/:id/reviews", h.GetProjectReviews)

		// Risk
		projects.POST("/:id/risk-assess", h.AssessProjectRisk)
		projects.GET("/:id/risk", h.GetProjectRisk)

		// Investments
		projects.GET("/:id/investments", h.ListProjectInvestments)
		projects.POST("/:id/invest", h.Invest)

		// Dividends
		projects.GET("/:id/dividends", h.ListDividends)
		projects.POST("/:id/dividends", h.CreateDividend)
		projects.POST("/:id/dividends/calculate", h.CalculateDividend)

		// Contracts
		projects.GET("/:id/contracts", h.ListProjectContracts)
	}

	// Investments
	investments := router.Group("/investment/investments")
	{
		investments.GET("/:id", h.GetInvestment)
		investments.POST("/:id/exit", h.ExitInvestment)
	}

	// Portfolio
	router.GET("/investment/portfolio", h.GetPortfolio)
	router.GET("/investment/portfolio/summary", h.GetPortfolioSummary)
	router.GET("/investment/portfolio/stats", h.GetInvestorStats)

	// Dividends
	router.GET("/investment/dividends/:id", h.GetDividend)
	router.POST("/investment/dividends/:id/distribute", h.DistributeDividend)
	router.GET("/investment/dividends/:id/distributions", h.ListDividendDistributions)
	router.GET("/investment/my-dividends", h.GetMyDividends)

	// Contracts
	contracts := router.Group("/investment/contracts")
	{
		contracts.POST("", h.GenerateContract)
		contracts.GET("/my", h.ListMyContracts)
		contracts.GET("/:id", h.GetContract)
		contracts.POST("/:id/sign", h.SignContract)
	}
}

// Response represents a standard API response
type Response struct {
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// getUserID gets user ID from context
func getUserID(c *gin.Context) string {
	return c.GetString("user_id")
}

// parsePagination parses pagination parameters
func parsePagination(c *gin.Context) (offset, limit int) {
	offsetStr := c.Query("offset")
	limitStr := c.Query("limit")

	offset, _ = strconv.Atoi(offsetStr)
	if offset < 0 {
		offset = 0
	}

	limit, _ = strconv.Atoi(limitStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return offset, limit
}
