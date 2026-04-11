// Package service provides investment services
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/investment/repository"
	"gaas-platform/backend/internal/investment/types"
)

// InvestmentService provides investment management functionality
type InvestmentService struct {
	investmentRepo         repository.InvestmentRepository
	projectRepo            repository.ProjectRepository
	portfolioRepo          repository.PortfolioRepository
	projectStatsRepo       repository.ProjectStatsRepository
	contractRepo           repository.ContractRepository
	contractTemplateRepo   repository.ContractTemplateRepository
	dividendRepo           repository.DividendRepository
	dividendDistRepo       repository.DividendDistributionRepository
}

// NewInvestmentService creates a new investment service
func NewInvestmentService(
	investmentRepo repository.InvestmentRepository,
	projectRepo repository.ProjectRepository,
	portfolioRepo repository.PortfolioRepository,
	projectStatsRepo repository.ProjectStatsRepository,
	contractRepo repository.ContractRepository,
	contractTemplateRepo repository.ContractTemplateRepository,
	dividendRepo repository.DividendRepository,
	dividendDistRepo repository.DividendDistributionRepository,
) *InvestmentService {
	return &InvestmentService{
		investmentRepo:       investmentRepo,
		projectRepo:          projectRepo,
		portfolioRepo:        portfolioRepo,
		projectStatsRepo:     projectStatsRepo,
		contractRepo:         contractRepo,
		contractTemplateRepo: contractTemplateRepo,
		dividendRepo:         dividendRepo,
		dividendDistRepo:     dividendDistRepo,
	}
}

// InvestRequest contains investment parameters
type InvestRequest struct {
	ProjectID string `json:"project_id" binding:"required"`
	Amount    int64  `json:"amount" binding:"required,min=1"`
}

// Invest invests in a project
func (s *InvestmentService) Invest(ctx context.Context, investorID string, req *InvestRequest) (*types.Investment, error) {
	// Get project
	project, err := s.projectRepo.GetByID(ctx, req.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	// Check project status
	if project.Status != types.ProjectStatusActive {
		return nil, fmt.Errorf("project is not active")
	}

	// Check deadline
	if project.Deadline != nil && project.Deadline.Before(time.Now()) {
		return nil, fmt.Errorf("project fundraising has ended")
	}

	// Check investment amount
	if req.Amount < project.MinInvestment {
		return nil, fmt.Errorf("investment amount must be at least %d", project.MinInvestment)
	}
	if project.MaxInvestment > 0 && req.Amount > project.MaxInvestment {
		return nil, fmt.Errorf("investment amount must not exceed %d", project.MaxInvestment)
	}

	// Check remaining target
	remaining := project.TargetAmount - project.RaisedAmount
	if req.Amount > remaining {
		return nil, fmt.Errorf("investment amount exceeds remaining target: %d", remaining)
	}

	// Check if investor already invested
	existing, err := s.investmentRepo.GetByProjectAndInvestor(ctx, req.ProjectID, investorID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing investment: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("already invested in this project")
	}

	// Calculate shares
	shares := 0.0
	if project.Valuation > 0 {
		shares = float64(req.Amount) / float64(project.Valuation) * project.EquityRatio
	}

	investment := &types.Investment{
		ID:         generateID("inv"),
		ProjectID:  req.ProjectID,
		InvestorID: investorID,
		Amount:     req.Amount,
		Shares:     shares,
		Status:     types.InvestmentStatusActive,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.investmentRepo.Create(ctx, investment); err != nil {
		return nil, fmt.Errorf("failed to create investment: %w", err)
	}

	// Update project raised amount
	if err := s.projectRepo.UpdateRaisedAmount(ctx, req.ProjectID, req.Amount); err != nil {
		// Log error but don't fail
	}

	// Update project stats
	_ = s.projectStatsRepo.AddInvestment(ctx, req.ProjectID, req.Amount)
	_ = s.projectStatsRepo.IncrementInvestorCount(ctx, req.ProjectID)

	// Update or create portfolio
	portfolio, _ := s.portfolioRepo.GetByInvestor(ctx, investorID)
	if portfolio == nil {
		portfolio = &types.Portfolio{
			InvestorID:     investorID,
			TotalInvested:  0,
			TotalDividends: 0,
			ActiveProjects: 0,
			TotalProjects:  0,
			CurrentValue:   0,
			ROI:            0,
			UpdatedAt:      time.Now(),
		}
		_ = s.portfolioRepo.Create(ctx, portfolio)
	}
	portfolio.TotalInvested += req.Amount
	portfolio.TotalProjects++
	portfolio.ActiveProjects++
	portfolio.UpdatedAt = time.Now()
	_ = s.portfolioRepo.Update(ctx, portfolio)

	return investment, nil
}

// GetInvestment retrieves an investment by ID
func (s *InvestmentService) GetInvestment(ctx context.Context, id string) (*types.Investment, error) {
	investment, err := s.investmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get investment: %w", err)
	}
	if investment == nil {
		return nil, fmt.Errorf("investment not found")
	}
	return investment, nil
}

// ListInvestments lists investments for an investor
func (s *InvestmentService) ListInvestments(ctx context.Context, investorID string, offset, limit int) ([]types.Investment, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.investmentRepo.GetByInvestor(ctx, investorID, offset, limit)
}

// ListProjectInvestments lists investments for a project
func (s *InvestmentService) ListProjectInvestments(ctx context.Context, projectID string, offset, limit int) ([]types.Investment, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.investmentRepo.GetByProject(ctx, projectID, offset, limit)
}

// ExitInvestmentRequest contains exit parameters
type ExitInvestmentRequest struct {
	Reason string `json:"reason" binding:"max=256"`
}

// ExitInvestment exits an investment
func (s *InvestmentService) ExitInvestment(ctx context.Context, investmentID string, req *ExitInvestmentRequest) (*types.Investment, error) {
	investment, err := s.investmentRepo.GetByID(ctx, investmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get investment: %w", err)
	}
	if investment == nil {
		return nil, fmt.Errorf("investment not found")
	}

	if investment.Status != types.InvestmentStatusActive {
		return nil, fmt.Errorf("investment is not active")
	}

	// Update investment status
	if err := s.investmentRepo.UpdateStatus(ctx, investmentID, types.InvestmentStatusExited); err != nil {
		return nil, fmt.Errorf("failed to update investment status: %w", err)
	}

	investment.Status = types.InvestmentStatusExited
	investment.ExitAt = &[]time.Time{time.Now()}[0]
	investment.ExitReason = req.Reason

	// Update portfolio
	portfolio, _ := s.portfolioRepo.GetByInvestor(ctx, investment.InvestorID)
	if portfolio != nil {
		portfolio.ActiveProjects--
		portfolio.UpdatedAt = time.Now()
		_ = s.portfolioRepo.Update(ctx, portfolio)
	}

	return investment, nil
}

// GetPortfolio retrieves investor's portfolio
func (s *InvestmentService) GetPortfolio(ctx context.Context, investorID string) (*types.Portfolio, error) {
	portfolio, err := s.portfolioRepo.GetByInvestor(ctx, investorID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio: %w", err)
	}
	if portfolio == nil {
		// Return empty portfolio
		return &types.Portfolio{
			InvestorID:     investorID,
			TotalInvested:  0,
			TotalDividends: 0,
			ActiveProjects: 0,
			TotalProjects:  0,
			CurrentValue:   0,
			ROI:            0,
			UpdatedAt:      time.Now(),
		}, nil
	}
	return portfolio, nil
}

// GetPortfolioSummary calculates portfolio summary
func (s *InvestmentService) GetPortfolioSummary(ctx context.Context, investorID string) (map[string]interface{}, error) {
	portfolio, err := s.portfolioRepo.GetByInvestor(ctx, investorID)
	if err != nil {
		return nil, err
	}

	investments, total, err := s.investmentRepo.GetByInvestor(ctx, investorID, 0, 1000)
	if err != nil {
		return nil, err
	}

	summary := map[string]interface{}{
		"total_invested":    portfolio.TotalInvested,
		"total_dividends":   portfolio.TotalDividends,
		"active_projects":   portfolio.ActiveProjects,
		"total_projects":    portfolio.TotalProjects,
		"current_value":     portfolio.CurrentValue,
		"roi":               portfolio.ROI,
		"investment_count":  total,
	}

	// Calculate active investments
	activeCount := 0
	var totalShares float64
	for _, inv := range investments {
		if inv.Status == types.InvestmentStatusActive {
			activeCount++
			totalShares += inv.Shares
		}
	}
	summary["active_investments"] = activeCount
	summary["total_shares"] = totalShares

	return summary, nil
}

// GetInvestorStats retrieves investor statistics
func (s *InvestmentService) GetInvestorStats(ctx context.Context, investorID string) (map[string]interface{}, error) {
	totalInvested, err := s.investmentRepo.GetTotalInvestmentByInvestor(ctx, investorID)
	if err != nil {
		return nil, err
	}

	investments, _, err := s.investmentRepo.GetByInvestor(ctx, investorID, 0, 1000)
	if err != nil {
		return nil, err
	}

	// Get total dividends
	distributions, _, err := s.dividendDistRepo.GetByInvestor(ctx, investorID, 0, 10000)
	if err != nil {
		return nil, err
	}

	var totalDividends int64
	for _, dist := range distributions {
		totalDividends += dist.Amount
	}

	activeCount := 0
	for _, inv := range investments {
		if inv.Status == types.InvestmentStatusActive {
			activeCount++
		}
	}

	roi := 0.0
	if totalInvested > 0 {
		roi = float64(totalDividends) / float64(totalInvested) * 100
	}

	return map[string]interface{}{
		"total_invested":   totalInvested,
		"total_dividends":  totalDividends,
		"total_investments": len(investments),
		"active_investments": activeCount,
		"roi":              roi,
	}, nil
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
