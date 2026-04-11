// Package service provides investment services
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/investment/repository"
	"gaas-platform/backend/internal/investment/types"
)

// RiskService provides risk assessment functionality
type RiskService struct {
	riskRatingRepo  repository.RiskRatingRepository
	projectRepo     repository.ProjectRepository
}

// NewRiskService creates a new risk service
func NewRiskService(
	riskRatingRepo repository.RiskRatingRepository,
	projectRepo repository.ProjectRepository,
) *RiskService {
	return &RiskService{
		riskRatingRepo: riskRatingRepo,
		projectRepo:    projectRepo,
	}
}

// AssessProjectRequest contains risk assessment parameters
type AssessProjectRequest struct {
	TeamScore       int              `json:"team_score" binding:"min=0,max=100"`
	TechScore       int              `json:"tech_score" binding:"min=0,max=100"`
	MarketScore     int              `json:"market_score" binding:"min=0,max=100"`
	FinanceScore    int              `json:"finance_score" binding:"min=0,max=100"`
	ComplianceScore int              `json:"compliance_score" binding:"min=0,max=100"`
	Factors         []types.RiskFactor `json:"factors"`
	Report          string           `json:"report"`
}

// AssessProject assesses project risk
func (s *RiskService) AssessProject(ctx context.Context, projectID string, assessedBy string, req *AssessProjectRequest) (*types.RiskRating, error) {
	// Get project
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	// Calculate total score
	totalScore := (req.TeamScore + req.TechScore + req.MarketScore + req.FinanceScore + req.ComplianceScore) / 5

	// Determine risk level and rating
	riskLevel, rating := s.calculateRiskLevel(totalScore)

	// Check if rating already exists
	existing, err := s.riskRatingRepo.GetByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing rating: %w", err)
	}

	riskRating := &types.RiskRating{
		ID:              generateID("risk"),
		ProjectID:       projectID,
		Rating:          rating,
		Score:           totalScore,
		RiskLevel:       riskLevel,
		TeamScore:       req.TeamScore,
		TechScore:       req.TechScore,
		MarketScore:     req.MarketScore,
		FinanceScore:    req.FinanceScore,
		ComplianceScore: req.ComplianceScore,
		Factors:         req.Factors,
		Report:          req.Report,
		AssessedBy:      assessedBy,
		AssessedAt:      time.Now(),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if existing != nil {
		riskRating.ID = existing.ID
		riskRating.CreatedAt = existing.CreatedAt
		if err := s.riskRatingRepo.Update(ctx, riskRating); err != nil {
			return nil, fmt.Errorf("failed to update risk rating: %w", err)
		}
	} else {
		if err := s.riskRatingRepo.Create(ctx, riskRating); err != nil {
			return nil, fmt.Errorf("failed to create risk rating: %w", err)
		}
	}

	// Update project risk info
	project.RiskLevel = riskLevel
	project.RiskScore = totalScore
	_ = s.projectRepo.Update(ctx, project)

	return riskRating, nil
}

// calculateRiskLevel calculates risk level and rating based on score
func (s *RiskService) calculateRiskLevel(score int) (types.RiskLevel, string) {
	if score >= 90 {
		return types.RiskLevelLow, "AAA"
	} else if score >= 80 {
		return types.RiskLevelLow, "AA"
	} else if score >= 70 {
		return types.RiskLevelLow, "A"
	} else if score >= 60 {
		return types.RiskLevelMedium, "BBB"
	} else if score >= 50 {
		return types.RiskLevelMedium, "BB"
	} else if score >= 40 {
		return types.RiskLevelMedium, "B"
	} else if score >= 30 {
		return types.RiskLevelHigh, "CCC"
	} else if score >= 20 {
		return types.RiskLevelHigh, "CC"
	}
	return types.RiskLevelHigh, "C"
}

// GetRiskRating retrieves risk rating for a project
func (s *RiskService) GetRiskRating(ctx context.Context, projectID string) (*types.RiskRating, error) {
	rating, err := s.riskRatingRepo.GetByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get risk rating: %w", err)
	}
	if rating == nil {
		return nil, fmt.Errorf("risk rating not found")
	}
	return rating, nil
}

// AutoAssessProject performs automatic risk assessment
func (s *RiskService) AutoAssessProject(ctx context.Context, projectID string) (*types.RiskRating, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if project == nil {
		return nil, fmt.Errorf("project not found")
	}

	// Simple auto-assessment based on project data
	teamScore := 50
	if len(project.TeamInfo) > 0 {
		teamScore = 60 + len(project.TeamInfo)*5
		if teamScore > 100 {
			teamScore = 100
		}
	}

	techScore := 50
	if project.BusinessPlan != "" {
		techScore += 10
	}

	marketScore := 60
	financeScore := 50
	if project.Valuation > 0 {
		financeScore = 60
	}

	complianceScore := 70

	req := &AssessProjectRequest{
		TeamScore:       teamScore,
		TechScore:       techScore,
		MarketScore:     marketScore,
		FinanceScore:    financeScore,
		ComplianceScore: complianceScore,
		Factors: []types.RiskFactor{
			{
				Category:    "auto",
				Name:        "Auto Assessment",
				Score:       (teamScore + techScore + marketScore + financeScore + complianceScore) / 5,
				Weight:      1.0,
				Description: "Automatically generated risk assessment",
			},
		},
		Report: "This is an auto-generated risk assessment based on project data.",
	}

	return s.AssessProject(ctx, projectID, "system", req)
}

// ListRiskRatingsByLevel lists risk ratings by risk level
func (s *RiskService) ListRiskRatingsByLevel(ctx context.Context, level types.RiskLevel, offset, limit int) ([]types.RiskRating, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.riskRatingRepo.GetByRiskLevel(ctx, level, offset, limit)
}

// ContractService provides contract management functionality
type ContractService struct {
	contractRepo         repository.ContractRepository
	contractTemplateRepo repository.ContractTemplateRepository
	investmentRepo       repository.InvestmentRepository
}

// NewContractService creates a new contract service
func NewContractService(
	contractRepo repository.ContractRepository,
	contractTemplateRepo repository.ContractTemplateRepository,
	investmentRepo repository.InvestmentRepository,
) *ContractService {
	return &ContractService{
		contractRepo:         contractRepo,
		contractTemplateRepo: contractTemplateRepo,
		investmentRepo:       investmentRepo,
	}
}

// GenerateContractRequest contains contract generation parameters
type GenerateContractRequest struct {
	InvestmentID string `json:"investment_id" binding:"required"`
	TemplateID   string `json:"template_id"`
}

// GenerateContract generates a contract for an investment
func (s *ContractService) GenerateContract(ctx context.Context, req *GenerateContractRequest) (*types.Contract, error) {
	// Get investment
	investment, err := s.investmentRepo.GetByID(ctx, req.InvestmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get investment: %w", err)
	}
	if investment == nil {
		return nil, fmt.Errorf("investment not found")
	}

	// Check if contract already exists
	existing, err := s.contractRepo.GetByInvestment(ctx, req.InvestmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing contract: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("contract already exists for this investment")
	}

	// Get template
	var template *types.ContractTemplate
	if req.TemplateID != "" {
		template, _ = s.contractTemplateRepo.GetByID(ctx, req.TemplateID)
	}
	if template == nil {
		// Get default template for category
		template, _ = s.contractTemplateRepo.GetByCategory(ctx, "default")
	}

	// Generate contract content
	content := "Investment Contract\n\n"
	if template != nil {
		content = template.Content
	}

	contract := &types.Contract{
		ID:           generateID("ctr"),
		InvestmentID: req.InvestmentID,
		ProjectID:    investment.ProjectID,
		InvestorID:   investment.InvestorID,
		TemplateID:   req.TemplateID,
		Content:      content,
		Status:       "draft",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.contractRepo.Create(ctx, contract); err != nil {
		return nil, fmt.Errorf("failed to create contract: %w", err)
	}

	return contract, nil
}

// GetContract retrieves a contract by ID
func (s *ContractService) GetContract(ctx context.Context, id string) (*types.Contract, error) {
	contract, err := s.contractRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get contract: %w", err)
	}
	if contract == nil {
		return nil, fmt.Errorf("contract not found")
	}
	return contract, nil
}

// GetContractByInvestment retrieves contract by investment
func (s *ContractService) GetContractByInvestment(ctx context.Context, investmentID string) (*types.Contract, error) {
	return s.contractRepo.GetByInvestment(ctx, investmentID)
}

// ListContracts lists contracts for an investor
func (s *ContractService) ListContracts(ctx context.Context, investorID string, offset, limit int) ([]types.Contract, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.contractRepo.GetByInvestor(ctx, investorID, offset, limit)
}

// SignContractRequest contains contract signing parameters
type SignContractRequest struct {
	Signature string `json:"signature" binding:"required"`
}

// SignContractByInvestor signs a contract by investor
func (s *ContractService) SignContractByInvestor(ctx context.Context, contractID string) (*types.Contract, error) {
	contract, err := s.contractRepo.GetByID(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contract: %w", err)
	}
	if contract == nil {
		return nil, fmt.Errorf("contract not found")
	}

	contract.InvestorSigned = true
	now := time.Now()
	contract.InvestorSignedAt = &now

	// Check if both parties signed
	if contract.OwnerSigned {
		contract.Status = "executed"
	} else {
		contract.Status = "signed"
	}

	contract.UpdatedAt = now

	if err := s.contractRepo.Update(ctx, contract); err != nil {
		return nil, fmt.Errorf("failed to update contract: %w", err)
	}

	return contract, nil
}

// SignContractByOwner signs a contract by project owner
func (s *ContractService) SignContractByOwner(ctx context.Context, contractID string) (*types.Contract, error) {
	contract, err := s.contractRepo.GetByID(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("failed to get contract: %w", err)
	}
	if contract == nil {
		return nil, fmt.Errorf("contract not found")
	}

	contract.OwnerSigned = true
	now := time.Now()
	contract.OwnerSignedAt = &now

	// Check if both parties signed
	if contract.InvestorSigned {
		contract.Status = "executed"
	} else {
		contract.Status = "signed"
	}

	contract.UpdatedAt = now

	if err := s.contractRepo.Update(ctx, contract); err != nil {
		return nil, fmt.Errorf("failed to update contract: %w", err)
	}

	return contract, nil
}

// CreateContractTemplate creates a contract template
func (s *ContractService) CreateContractTemplate(ctx context.Context, name, category, content string, variables []string, createdBy string) (*types.ContractTemplate, error) {
	template := &types.ContractTemplate{
		ID:        generateID("tmpl"),
		Name:      name,
		Category:  category,
		Content:   content,
		Variables: variables,
		Version:   "1.0",
		IsActive:  true,
		CreatedBy: createdBy,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.contractTemplateRepo.Create(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	return template, nil
}
