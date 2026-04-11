// Package repository provides data access layer for investment module
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/investment/types"
)

// ProjectRepository defines project data access interface
type ProjectRepository interface {
	Create(ctx context.Context, project *types.Project) error
	GetByID(ctx context.Context, id string) (*types.Project, error)
	GetByOwner(ctx context.Context, ownerID string, offset, limit int) ([]types.Project, int64, error)
	Update(ctx context.Context, project *types.Project) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, status types.ProjectStatus, offset, limit int) ([]types.Project, int64, error)
	ListByCategory(ctx context.Context, category types.ProjectCategory, offset, limit int) ([]types.Project, int64, error)
	UpdateStatus(ctx context.Context, id string, status types.ProjectStatus) error
	UpdateRaisedAmount(ctx context.Context, id string, amount int64) error
}

// InvestmentRepository defines investment data access interface
type InvestmentRepository interface {
	Create(ctx context.Context, investment *types.Investment) error
	GetByID(ctx context.Context, id string) (*types.Investment, error)
	GetByProjectAndInvestor(ctx context.Context, projectID, investorID string) (*types.Investment, error)
	GetByInvestor(ctx context.Context, investorID string, offset, limit int) ([]types.Investment, int64, error)
	GetByProject(ctx context.Context, projectID string, offset, limit int) ([]types.Investment, int64, error)
	Update(ctx context.Context, investment *types.Investment) error
	UpdateStatus(ctx context.Context, id string, status types.InvestmentStatus) error
	Delete(ctx context.Context, id string) error
	GetTotalInvestmentByProject(ctx context.Context, projectID string) (int64, error)
	GetTotalInvestmentByInvestor(ctx context.Context, investorID string) (int64, error)
}

// DividendRepository defines dividend data access interface
type DividendRepository interface {
	Create(ctx context.Context, dividend *types.Dividend) error
	GetByID(ctx context.Context, id string) (*types.Dividend, error)
	GetByProjectAndPeriod(ctx context.Context, projectID, period string) (*types.Dividend, error)
	GetByProject(ctx context.Context, projectID string, offset, limit int) ([]types.Dividend, int64, error)
	Update(ctx context.Context, dividend *types.Dividend) error
	UpdateStatus(ctx context.Context, id string, status string) error
	ListPending(ctx context.Context, offset, limit int) ([]types.Dividend, int64, error)
}

// DividendDistributionRepository defines dividend distribution data access interface
type DividendDistributionRepository interface {
	Create(ctx context.Context, distribution *types.DividendDistribution) error
	GetByID(ctx context.Context, id string) (*types.DividendDistribution, error)
	GetByDividend(ctx context.Context, dividendID string) ([]types.DividendDistribution, error)
	GetByInvestor(ctx context.Context, investorID string, offset, limit int) ([]types.DividendDistribution, int64, error)
	Update(ctx context.Context, distribution *types.DividendDistribution) error
	UpdateStatus(ctx context.Context, id string, status string) error
	UpdateTxHash(ctx context.Context, id string, txHash string) error
}

// RiskRatingRepository defines risk rating data access interface
type RiskRatingRepository interface {
	Create(ctx context.Context, rating *types.RiskRating) error
	GetByID(ctx context.Context, id string) (*types.RiskRating, error)
	GetByProject(ctx context.Context, projectID string) (*types.RiskRating, error)
	Update(ctx context.Context, rating *types.RiskRating) error
	Delete(ctx context.Context, id string) error
	GetByRiskLevel(ctx context.Context, level types.RiskLevel, offset, limit int) ([]types.RiskRating, int64, error)
}

// ContractRepository defines contract data access interface
type ContractRepository interface {
	Create(ctx context.Context, contract *types.Contract) error
	GetByID(ctx context.Context, id string) (*types.Contract, error)
	GetByInvestment(ctx context.Context, investmentID string) (*types.Contract, error)
	GetByInvestor(ctx context.Context, investorID string, offset, limit int) ([]types.Contract, int64, error)
	GetByProject(ctx context.Context, projectID string, offset, limit int) ([]types.Contract, int64, error)
	Update(ctx context.Context, contract *types.Contract) error
	UpdateStatus(ctx context.Context, id string, status string) error
	Delete(ctx context.Context, id string) error
}

// ContractTemplateRepository defines contract template data access interface
type ContractTemplateRepository interface {
	Create(ctx context.Context, template *types.ContractTemplate) error
	GetByID(ctx context.Context, id string) (*types.ContractTemplate, error)
	GetByCategory(ctx context.Context, category string) (*types.ContractTemplate, error)
	List(ctx context.Context, offset, limit int) ([]types.ContractTemplate, int64, error)
	Update(ctx context.Context, template *types.ContractTemplate) error
	Delete(ctx context.Context, id string) error
}

// PortfolioRepository defines portfolio data access interface
type PortfolioRepository interface {
	Create(ctx context.Context, portfolio *types.Portfolio) error
	GetByInvestor(ctx context.Context, investorID string) (*types.Portfolio, error)
	Update(ctx context.Context, portfolio *types.Portfolio) error
	Delete(ctx context.Context, investorID string) error
}

// ProjectReviewRepository defines project review data access interface
type ProjectReviewRepository interface {
	Create(ctx context.Context, review *types.ProjectReview) error
	GetByID(ctx context.Context, id string) (*types.ProjectReview, error)
	GetByProject(ctx context.Context, projectID string) ([]types.ProjectReview, error)
	List(ctx context.Context, status string, offset, limit int) ([]types.ProjectReview, int64, error)
	Delete(ctx context.Context, id string) error
}

// ProjectStatsRepository defines project stats data access interface
type ProjectStatsRepository interface {
	Create(ctx context.Context, stats *types.ProjectStats) error
	GetByProject(ctx context.Context, projectID string) (*types.ProjectStats, error)
	Update(ctx context.Context, stats *types.ProjectStats) error
	IncrementInvestorCount(ctx context.Context, projectID string) error
	AddInvestment(ctx context.Context, projectID string, amount int64) error
	AddDividend(ctx context.Context, projectID string, amount int64) error
}

// TimeRange represents a time range for queries
type TimeRange struct {
	StartTime *time.Time
	EndTime   *time.Time
}
