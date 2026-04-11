// Package service provides investment services
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/investment/repository"
	"gaas-platform/backend/internal/investment/types"
)

// ProjectService provides project management functionality
type ProjectService struct {
	projectRepo       repository.ProjectRepository
	investmentRepo    repository.InvestmentRepository
	portfolioRepo     repository.PortfolioRepository
	projectStatsRepo  repository.ProjectStatsRepository
	riskRatingRepo    repository.RiskRatingRepository
	reviewRepo        repository.ProjectReviewRepository
}

// NewProjectService creates a new project service
func NewProjectService(
	projectRepo repository.ProjectRepository,
	investmentRepo repository.InvestmentRepository,
	portfolioRepo repository.PortfolioRepository,
	projectStatsRepo repository.ProjectStatsRepository,
	riskRatingRepo repository.RiskRatingRepository,
	reviewRepo repository.ProjectReviewRepository,
) *ProjectService {
	return &ProjectService{
		projectRepo:      projectRepo,
		investmentRepo:   investmentRepo,
		portfolioRepo:    portfolioRepo,
		projectStatsRepo: projectStatsRepo,
		riskRatingRepo:   riskRatingRepo,
		reviewRepo:       reviewRepo,
	}
}

// CreateProjectRequest contains project creation parameters
type CreateProjectRequest struct {
	Name            string               `json:"name" binding:"required,max=128"`
	Description     string               `json:"description" binding:"max=2048"`
	Category        types.ProjectCategory `json:"category" binding:"required"`
	TargetAmount    int64                `json:"target_amount" binding:"required,min=1"`
	MinInvestment   int64                `json:"min_investment" binding:"required,min=1"`
	MaxInvestment   int64                `json:"max_investment"`
	Valuation       int64                `json:"valuation"`
	EquityRatio     float64              `json:"equity_ratio" binding:"min=0,max=1"`
	DividendRatio   float64              `json:"dividend_ratio" binding:"min=0,max=1"`
	DividendPeriod  string               `json:"dividend_period" binding:"required,oneof=daily weekly monthly"`
	BusinessPlan    string               `json:"business_plan"`
	TeamInfo        []types.TeamMember   `json:"team_info"`
	Roadmap         []types.Milestone    `json:"roadmap"`
	RiskFactors     []string             `json:"risk_factors"`
	Deadline        *time.Time           `json:"deadline"`
	MetaData        map[string]interface{} `json:"meta_data"`
}

// CreateProject creates a new project
func (s *ProjectService) CreateProject(ctx context.Context, ownerID string, req *CreateProjectRequest) (*types.Project, error) {
	project := &types.Project{
		ID:            generateID("proj"),
		Name:          req.Name,
		Description:   req.Description,
		Category:      req.Category,
		OwnerID:       ownerID,
		Status:        types.ProjectStatusDraft,
		TargetAmount:  req.TargetAmount,
		MinInvestment: req.MinInvestment,
		MaxInvestment: req.MaxInvestment,
		Valuation:     req.Valuation,
		EquityRatio:   req.EquityRatio,
		DividendRatio: req.DividendRatio,
		DividendPeriod: req.DividendPeriod,
		BusinessPlan:  req.BusinessPlan,
		TeamInfo:      req.TeamInfo,
		Roadmap:       req.Roadmap,
		RiskFactors:   req.RiskFactors,
		Deadline:      req.Deadline,
		MetaData:      req.MetaData,
		RiskLevel:     types.RiskLevelMedium,
		RiskScore:     50,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	// Create initial stats
	stats := &types.ProjectStats{
		ProjectID:        project.ID,
		InvestorCount:    0,
		TotalInvestment:  0,
		TotalDividends:   0,
		AvgInvestment:    0,
		UpdatedAt:        time.Now(),
	}
	_ = s.projectStatsRepo.Create(ctx, stats)

	return project, nil
}

// GetProject retrieves a project by ID
func (s *ProjectService) GetProject(ctx context.Context, id string) (*types.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}
	return project, nil
}

// ListProjects lists projects with filters
func (s *ProjectService) ListProjects(ctx context.Context, status types.ProjectStatus, offset, limit int) ([]types.Project, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.projectRepo.List(ctx, status, offset, limit)
}

// ListProjectsByCategory lists projects by category
func (s *ProjectService) ListProjectsByCategory(ctx context.Context, category types.ProjectCategory, offset, limit int) ([]types.Project, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.projectRepo.ListByCategory(ctx, category, offset, limit)
}

// ListProjectsByOwner lists projects by owner
func (s *ProjectService) ListProjectsByOwner(ctx context.Context, ownerID string, offset, limit int) ([]types.Project, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.projectRepo.GetByOwner(ctx, ownerID, offset, limit)
}

// UpdateProjectRequest contains project update parameters
type UpdateProjectRequest struct {
	Name            *string              `json:"name,omitempty" binding:"omitempty,max=128"`
	Description     *string              `json:"description,omitempty" binding:"omitempty,max=2048"`
	Category        *types.ProjectCategory `json:"category,omitempty"`
	TargetAmount    *int64               `json:"target_amount,omitempty" binding:"omitempty,min=1"`
	MinInvestment   *int64               `json:"min_investment,omitempty" binding:"omitempty,min=1"`
	MaxInvestment   *int64               `json:"max_investment,omitempty"`
	Valuation       *int64               `json:"valuation,omitempty"`
	EquityRatio     *float64             `json:"equity_ratio,omitempty" binding:"omitempty,min=0,max=1"`
	DividendRatio   *float64             `json:"dividend_ratio,omitempty" binding:"omitempty,min=0,max=1"`
	DividendPeriod  *string              `json:"dividend_period,omitempty" binding:"omitempty,oneof=daily weekly monthly"`
	BusinessPlan    *string              `json:"business_plan,omitempty"`
	TeamInfo        *[]types.TeamMember  `json:"team_info,omitempty"`
	Roadmap         *[]types.Milestone   `json:"roadmap,omitempty"`
	RiskFactors     *[]string            `json:"risk_factors,omitempty"`
	Deadline        **time.Time          `json:"deadline,omitempty"`
	MetaData        *map[string]interface{} `json:"meta_data,omitempty"`
}

// UpdateProject updates a project
func (s *ProjectService) UpdateProject(ctx context.Context, id string, req *UpdateProjectRequest) (*types.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	// Can only update draft or reviewing projects
	if project.Status != types.ProjectStatusDraft && project.Status != types.ProjectStatusReviewing {
		return nil, fmt.Errorf("can only update draft or reviewing projects")
	}

	if req.Name != nil {
		project.Name = *req.Name
	}
	if req.Description != nil {
		project.Description = *req.Description
	}
	if req.Category != nil {
		project.Category = *req.Category
	}
	if req.TargetAmount != nil {
		project.TargetAmount = *req.TargetAmount
	}
	if req.MinInvestment != nil {
		project.MinInvestment = *req.MinInvestment
	}
	if req.MaxInvestment != nil {
		project.MaxInvestment = *req.MaxInvestment
	}
	if req.Valuation != nil {
		project.Valuation = *req.Valuation
	}
	if req.EquityRatio != nil {
		project.EquityRatio = *req.EquityRatio
	}
	if req.DividendRatio != nil {
		project.DividendRatio = *req.DividendRatio
	}
	if req.DividendPeriod != nil {
		project.DividendPeriod = *req.DividendPeriod
	}
	if req.BusinessPlan != nil {
		project.BusinessPlan = *req.BusinessPlan
	}
	if req.TeamInfo != nil {
		project.TeamInfo = *req.TeamInfo
	}
	if req.Roadmap != nil {
		project.Roadmap = *req.Roadmap
	}
	if req.RiskFactors != nil {
		project.RiskFactors = *req.RiskFactors
	}
	if req.Deadline != nil {
		project.Deadline = *req.Deadline
	}
	if req.MetaData != nil {
		project.MetaData = *req.MetaData
	}

	project.UpdatedAt = time.Now()

	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, fmt.Errorf("failed to update project: %w", err)
	}

	return project, nil
}

// DeleteProject deletes a project
func (s *ProjectService) DeleteProject(ctx context.Context, id string) error {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return fmt.Errorf("project not found")
	}

	// Can only delete draft projects
	if project.Status != types.ProjectStatusDraft {
		return fmt.Errorf("can only delete draft projects")
	}

	return s.projectRepo.Delete(ctx, id)
}

// SubmitProject submits a project for review
func (s *ProjectService) SubmitProject(ctx context.Context, id string) (*types.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	if project.Status != types.ProjectStatusDraft {
		return nil, fmt.Errorf("can only submit draft projects")
	}

	if err := s.projectRepo.UpdateStatus(ctx, id, types.ProjectStatusReviewing); err != nil {
		return nil, fmt.Errorf("failed to update project status: %w", err)
	}

	project.Status = types.ProjectStatusReviewing
	return project, nil
}

// ReviewProjectRequest contains project review parameters
type ReviewProjectRequest struct {
	Status   string `json:"status" binding:"required,oneof=approved rejected"`
	Comments string `json:"comments" binding:"max=2048"`
}

// ReviewProject reviews a project
func (s *ProjectService) ReviewProject(ctx context.Context, projectID string, reviewerID string, req *ReviewProjectRequest) (*types.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	if project.Status != types.ProjectStatusReviewing {
		return nil, fmt.Errorf("project is not under review")
	}

	var newStatus types.ProjectStatus
	if req.Status == "approved" {
		newStatus = types.ProjectStatusApproved
	} else {
		newStatus = types.ProjectStatusRejected
	}

	if err := s.projectRepo.UpdateStatus(ctx, projectID, newStatus); err != nil {
		return nil, fmt.Errorf("failed to update project status: %w", err)
	}

	// Create review record
	review := &types.ProjectReview{
		ID:        generateID("rev"),
		ProjectID: projectID,
		ReviewerID: reviewerID,
		Status:    req.Status,
		Comments:  req.Comments,
		CreatedAt: time.Now(),
	}
	_ = s.reviewRepo.Create(ctx, review)

	project.Status = newStatus
	return project, nil
}

// ActivateProject activates an approved project
func (s *ProjectService) ActivateProject(ctx context.Context, id string) (*types.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	if project.Status != types.ProjectStatusApproved {
		return nil, fmt.Errorf("project must be approved to activate")
	}

	if err := s.projectRepo.UpdateStatus(ctx, id, types.ProjectStatusActive); err != nil {
		return nil, fmt.Errorf("failed to update project status: %w", err)
	}

	project.Status = types.ProjectStatusActive
	project.StartDate = &[]time.Time{time.Now()}[0]
	return project, nil
}

// CloseProject closes an active project
func (s *ProjectService) CloseProject(ctx context.Context, id string) (*types.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	if project.Status != types.ProjectStatusActive {
		return nil, fmt.Errorf("project must be active to close")
	}

	if err := s.projectRepo.UpdateStatus(ctx, id, types.ProjectStatusClosed); err != nil {
		return nil, fmt.Errorf("failed to update project status: %w", err)
	}

	project.Status = types.ProjectStatusClosed
	project.EndDate = &[]time.Time{time.Now()}[0]
	return project, nil
}

// GetProjectStats retrieves project stats
func (s *ProjectService) GetProjectStats(ctx context.Context, projectID string) (*types.ProjectStats, error) {
	return s.projectStatsRepo.GetByProject(ctx, projectID)
}

// GetProjectReviews retrieves project reviews
func (s *ProjectService) GetProjectReviews(ctx context.Context, projectID string) ([]types.ProjectReview, error) {
	return s.reviewRepo.GetByProject(ctx, projectID)
}
