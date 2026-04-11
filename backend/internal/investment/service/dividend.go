// Package service provides investment services
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/investment/repository"
	"gaas-platform/backend/internal/investment/types"
)

// DividendService provides dividend management functionality
type DividendService struct {
	dividendRepo       repository.DividendRepository
	dividendDistRepo   repository.DividendDistributionRepository
	investmentRepo     repository.InvestmentRepository
	projectRepo        repository.ProjectRepository
	projectStatsRepo   repository.ProjectStatsRepository
	portfolioRepo      repository.PortfolioRepository
}

// NewDividendService creates a new dividend service
func NewDividendService(
	dividendRepo repository.DividendRepository,
	dividendDistRepo repository.DividendDistributionRepository,
	investmentRepo repository.InvestmentRepository,
	projectRepo repository.ProjectRepository,
	projectStatsRepo repository.ProjectStatsRepository,
	portfolioRepo repository.PortfolioRepository,
) *DividendService {
	return &DividendService{
		dividendRepo:     dividendRepo,
		dividendDistRepo: dividendDistRepo,
		investmentRepo:   investmentRepo,
		projectRepo:      projectRepo,
		projectStatsRepo: projectStatsRepo,
		portfolioRepo:    portfolioRepo,
	}
}

// CreateDividendRequest contains dividend creation parameters
type CreateDividendRequest struct {
	ProjectID   string `json:"project_id" binding:"required"`
	Period      string `json:"period" binding:"required"` // YYYY-MM, YYYY-WW, YYYY-MM-DD
	TotalAmount int64  `json:"total_amount" binding:"required,min=1"`
	RevenueAIT  int64  `json:"revenue_ait"`
	RevenueOther int64 `json:"revenue_other"`
}

// CreateDividend creates a new dividend
func (s *DividendService) CreateDividend(ctx context.Context, req *CreateDividendRequest) (*types.Dividend, error) {
	// Get project
	project, err := s.projectRepo.GetByID(ctx, req.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	// Check if dividend already exists for this period
	existing, err := s.dividendRepo.GetByProjectAndPeriod(ctx, req.ProjectID, req.Period)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing dividend: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("dividend already exists for this period")
	}

	dividend := &types.Dividend{
		ID:          generateID("div"),
		ProjectID:   req.ProjectID,
		Period:      req.Period,
		TotalAmount: req.TotalAmount,
		RevenueAIT:  req.RevenueAIT,
		RevenueOther: req.RevenueOther,
		Status:      "pending",
		CreatedAt:   time.Now(),
	}

	if err := s.dividendRepo.Create(ctx, dividend); err != nil {
		return nil, fmt.Errorf("failed to create dividend: %w", err)
	}

	return dividend, nil
}

// CalculateDividend calculates dividend for a project period
func (s *DividendService) CalculateDividend(ctx context.Context, projectID string, period string, totalRevenue int64) (*types.Dividend, error) {
	// Get project
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	// Calculate total dividend
	totalDividend := int64(float64(totalRevenue) * project.DividendRatio)

	req := &CreateDividendRequest{
		ProjectID:   projectID,
		Period:      period,
		TotalAmount: totalDividend,
		RevenueAIT:  totalRevenue,
		RevenueOther: 0,
	}

	return s.CreateDividend(ctx, req)
}

// DistributeDividend distributes dividend to investors
func (s *DividendService) DistributeDividend(ctx context.Context, dividendID string) error {
	dividend, err := s.dividendRepo.GetByID(ctx, dividendID)
	if err != nil {
		return fmt.Errorf("failed to get dividend: %w", err)
	}
	if dividend == nil {
		return fmt.Errorf("dividend not found")
	}

	if dividend.Status != "pending" {
		return fmt.Errorf("dividend is not pending")
	}

	// Get all active investments for the project
	investments, _, err := s.investmentRepo.GetByProject(ctx, dividend.ProjectID, 0, 10000)
	if err != nil {
		return fmt.Errorf("failed to get investments: %w", err)
	}

	// Calculate total shares
	var totalShares float64
	for _, inv := range investments {
		if inv.Status == types.InvestmentStatusActive {
			totalShares += inv.Shares
		}
	}

	if totalShares == 0 {
		return fmt.Errorf("no active investments found")
	}

	// Distribute to each investor
	for _, inv := range investments {
		if inv.Status != types.InvestmentStatusActive {
			continue
		}

		// Calculate individual dividend
		share := inv.Shares / totalShares
		amount := int64(float64(dividend.TotalAmount) * share)

		distribution := &types.DividendDistribution{
			ID:           generateID("dist"),
			DividendID:   dividendID,
			InvestmentID: inv.ID,
			InvestorID:   inv.InvestorID,
			Amount:       amount,
			Shares:       inv.Shares,
			Status:       "pending",
			CreatedAt:    time.Now(),
		}

		if err := s.dividendDistRepo.Create(ctx, distribution); err != nil {
			// Log error but continue
			continue
		}

		// Update portfolio
		portfolio, _ := s.portfolioRepo.GetByInvestor(ctx, inv.InvestorID)
		if portfolio != nil {
			portfolio.TotalDividends += amount
			portfolio.UpdatedAt = time.Now()
			_ = s.portfolioRepo.Update(ctx, portfolio)
		}
	}

	// Update dividend status
	dividend.Status = "distributed"
	dividend.DistributedAt = time.Now()
	return s.dividendRepo.Update(ctx, dividend)
}

// GetDividend retrieves a dividend by ID
func (s *DividendService) GetDividend(ctx context.Context, id string) (*types.Dividend, error) {
	dividend, err := s.dividendRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get dividend: %w", err)
	}
	if dividend == nil {
		return nil, fmt.Errorf("dividend not found")
	}
	return dividend, nil
}

// ListDividends lists dividends for a project
func (s *DividendService) ListDividends(ctx context.Context, projectID string, offset, limit int) ([]types.Dividend, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.dividendRepo.GetByProject(ctx, projectID, offset, limit)
}

// ListDividendDistributions lists distributions for a dividend
func (s *DividendService) ListDividendDistributions(ctx context.Context, dividendID string) ([]types.DividendDistribution, error) {
	return s.dividendDistRepo.GetByDividend(ctx, dividendID)
}

// GetInvestorDividends lists dividends for an investor
func (s *DividendService) GetInvestorDividends(ctx context.Context, investorID string, offset, limit int) ([]types.DividendDistribution, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.dividendDistRepo.GetByInvestor(ctx, investorID, offset, limit)
}

// UpdateDistributionStatus updates distribution status
func (s *DividendService) UpdateDistributionStatus(ctx context.Context, distributionID string, status string, txHash string) error {
	if err := s.dividendDistRepo.UpdateStatus(ctx, distributionID, status); err != nil {
		return err
	}
	if txHash != "" {
		return s.dividendDistRepo.UpdateTxHash(ctx, distributionID, txHash)
	}
	return nil
}

// GetTotalDividends calculates total dividends for a project
func (s *DividendService) GetTotalDividends(ctx context.Context, projectID string) (int64, error) {
	dividends, _, err := s.dividendRepo.GetByProject(ctx, projectID, 0, 10000)
	if err != nil {
		return 0, err
	}

	var total int64
	for _, div := range dividends {
		if div.Status == "distributed" {
			total += div.TotalAmount
		}
	}

	return total, nil
}
