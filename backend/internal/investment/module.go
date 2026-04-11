// Package investment provides investment module initialization
package investment

import (
	"fmt"
	"time"

	"gaas-platform/backend/internal/investment/api"
	"gaas-platform/backend/internal/investment/repository"
	"gaas-platform/backend/internal/investment/service"
	"gaas-platform/backend/internal/investment/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module provides investment module components
type Module struct {
	Handler *api.Handler
	db      *gorm.DB
}

// NewModule creates a new investment module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate types
	_ = AutoMigrate(db)

	// Create repositories
	projectRepo := repository.NewGormProjectRepository(db)
	investmentRepo := repository.NewGormInvestmentRepository(db)
	dividendRepo := repository.NewGormDividendRepository(db)
	dividendDistRepo := repository.NewGormDividendDistributionRepository(db)
	riskRatingRepo := repository.NewGormRiskRatingRepository(db)
	contractRepo := repository.NewGormContractRepository(db)
	contractTemplateRepo := repository.NewGormContractTemplateRepository(db)
	portfolioRepo := repository.NewGormPortfolioRepository(db)
	projectStatsRepo := repository.NewGormProjectStatsRepository(db)
	projectReviewRepo := repository.NewGormProjectReviewRepository(db)

	// Create services
	projectService := service.NewProjectService(
		projectRepo,
		investmentRepo,
		portfolioRepo,
		projectStatsRepo,
		riskRatingRepo,
		projectReviewRepo,
	)
	investmentService := service.NewInvestmentService(
		investmentRepo,
		projectRepo,
		portfolioRepo,
		projectStatsRepo,
		contractRepo,
		contractTemplateRepo,
		dividendRepo,
		dividendDistRepo,
	)
	dividendService := service.NewDividendService(
		dividendRepo,
		dividendDistRepo,
		investmentRepo,
		projectRepo,
		projectStatsRepo,
		portfolioRepo,
	)
	riskService := service.NewRiskService(
		riskRatingRepo,
		projectRepo,
	)
	contractService := service.NewContractService(
		contractRepo,
		contractTemplateRepo,
		investmentRepo,
	)

	// Create handler
	handler := api.NewHandler(
		projectService,
		investmentService,
		dividendService,
		riskService,
		contractService,
	)

	return &Module{
		Handler: handler,
		db:      db,
	}
}

// RegisterRoutes registers investment module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}

// AutoMigrate performs database migration for investment module
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&types.Project{},
		&types.Investment{},
		&types.Dividend{},
		&types.DividendDistribution{},
		&types.RiskRating{},
		&types.Contract{},
		&types.ContractTemplate{},
		&types.Portfolio{},
		&types.ProjectReview{},
		&types.ProjectStats{},
	)
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
