package investment

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

// Service provides investment and crowdfunding business logic
type Service struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewService creates a new investment service
func NewService(db *gorm.DB, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		db:     db,
		logger: logger,
	}
}

// CreateInvestmentCampaign creates a new investment campaign
func (s *Service) CreateInvestmentCampaign(ctx context.Context, req *CreateCampaignRequest) (*ProjectInvestment, error) {
	// Validate request
	if req.TargetAmount <= 0 {
		return nil, fmt.Errorf("target amount must be greater than 0")
	}
	if req.EndDate.Before(req.StartDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}
	if req.EndDate.Before(time.Now()) {
		return nil, fmt.Errorf("end date must be in the future")
	}

	campaign := &ProjectInvestment{
		ID:              generateID(),
		ProjectID:       req.ProjectID,
		CreatorID:       req.CreatorID,
		Title:           req.Title,
		Description:     req.Description,
		Type:            req.Type,
		TargetAmount:    req.TargetAmount,
		MinInvestment:   req.MinInvestment,
		MaxInvestment:   req.MaxInvestment,
		StartDate:       req.StartDate,
		EndDate:         req.EndDate,
		TokenSymbol:     req.TokenSymbol,
		TokenPrice:      req.TokenPrice,
		TotalTokens:     req.TotalTokens,
		EquityPercent:   req.EquityPercent,
		RevenueSharePercent: req.RevenueSharePercent,
		RevenueShareDuration: req.RevenueShareDuration,
		Status:          ProjectInvestmentStatusDraft,
		AllowRefund:     req.AllowRefund,
		RefundDeadline:  req.RefundDeadline,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(campaign).Error; err != nil {
		return nil, fmt.Errorf("failed to create campaign: %w", err)
	}

	// Create milestones if provided
	for _, m := range req.Milestones {
		milestone := &InvestmentMilestone{
			ID:           generateID(),
			InvestmentID: campaign.ID,
			Title:        m.Title,
			Description:  m.Description,
			TargetAmount: m.TargetAmount,
			DueDate:      m.DueDate,
			Status:       "pending",
			CreatedAt:    time.Now(),
		}
		if err := s.db.WithContext(ctx).Create(milestone).Error; err != nil {
			s.logger.Error("failed to create milestone", "error", err)
		}
	}

	s.logger.Info("investment campaign created", "campaign_id", campaign.ID, "project_id", campaign.ProjectID)
	return campaign, nil
}

// ActivateCampaign activates an investment campaign
func (s *Service) ActivateCampaign(ctx context.Context, campaignID string) error {
	var campaign ProjectInvestment
	if err := s.db.WithContext(ctx).First(&campaign, "id = ?", campaignID).Error; err != nil {
		return fmt.Errorf("failed to find campaign: %w", err)
	}

	if campaign.Status != ProjectInvestmentStatusDraft {
		return fmt.Errorf("campaign must be in draft status to activate")
	}

	campaign.Status = ProjectInvestmentStatusActive
	campaign.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&campaign).Error; err != nil {
		return fmt.Errorf("failed to activate campaign: %w", err)
	}

	s.logger.Info("campaign activated", "campaign_id", campaignID)
	return nil
}

// Invest makes an investment in a campaign
func (s *Service) Invest(ctx context.Context, req *InvestRequest) (*Investment, error) {
	// Get campaign
	var campaign ProjectInvestment
	if err := s.db.WithContext(ctx).First(&campaign, "id = ?", req.CampaignID).Error; err != nil {
		return nil, fmt.Errorf("failed to find campaign: %w", err)
	}

	// Validate campaign
	if !campaign.IsActive() {
		return nil, fmt.Errorf("campaign is not active")
	}

	// Validate investment amount
	if campaign.MinInvestment > 0 && req.Amount < campaign.MinInvestment {
		return nil, fmt.Errorf("minimum investment is %d", campaign.MinInvestment)
	}
	if campaign.MaxInvestment > 0 && req.Amount > campaign.MaxInvestment {
		return nil, fmt.Errorf("maximum investment is %d", campaign.MaxInvestment)
	}

	// Check if would exceed target
	if campaign.CurrentAmount+req.Amount > campaign.TargetAmount*120/100 {
		return nil, fmt.Errorf("investment would exceed target by more than 20%%")
	}

	// Calculate rewards based on investment type
	investment := &Investment{
		ID:           generateID(),
		InvestmentID: campaign.ID,
		BackerID:     req.BackerID,
		Amount:       req.Amount,
		Token:        req.Token,
		Type:         campaign.Type,
		Status:       "pending",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Calculate token allocation for token investments
	if campaign.Type == InvestmentTypeToken && campaign.TokenPrice > 0 {
		tokens := int64(float64(req.Amount) / campaign.TokenPrice)
		if tokens > campaign.TotalTokens-campaign.TokensAllocated {
			return nil, fmt.Errorf("not enough tokens available")
		}
		investment.TokensAllocated = tokens
	}

	// Calculate equity allocation for equity investments
	if campaign.Type == InvestmentTypeEquity && campaign.EquityPercent > 0 {
		equity := float64(req.Amount) / float64(campaign.TargetAmount) * campaign.EquityPercent
		investment.EquityPercent = equity
	}

	// Save investment
	if err := s.db.WithContext(ctx).Create(investment).Error; err != nil {
		return nil, fmt.Errorf("failed to create investment: %w", err)
	}

	// Update campaign
	campaign.CurrentAmount += req.Amount
	campaign.BackerCount++
	if campaign.Type == InvestmentTypeToken {
		campaign.TokensAllocated += investment.TokensAllocated
	}

	if campaign.CurrentAmount >= campaign.TargetAmount {
		campaign.Status = ProjectInvestmentStatusFunded
	}

	campaign.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(&campaign).Error; err != nil {
		s.logger.Error("failed to update campaign", "error", err)
	}

	s.logger.Info("investment made", "investment_id", investment.ID, "amount", req.Amount)
	return investment, nil
}

// ConfirmInvestment confirms an investment after payment is received
func (s *Service) ConfirmInvestment(ctx context.Context, investmentID string, txHash string) error {
	var investment Investment
	if err := s.db.WithContext(ctx).First(&investment, "id = ?", investmentID).Error; err != nil {
		return fmt.Errorf("failed to find investment: %w", err)
	}

	if investment.Status != "pending" {
		return fmt.Errorf("investment is not pending")
	}

	investment.Status = "confirmed"
	investment.TxHash = txHash
	investment.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&investment).Error; err != nil {
		return fmt.Errorf("failed to confirm investment: %w", err)
	}

	s.logger.Info("investment confirmed", "investment_id", investmentID, "tx_hash", txHash)
	return nil
}

// RefundInvestment refunds an investment
func (s *Service) RefundInvestment(ctx context.Context, investmentID string) error {
	var investment Investment
	if err := s.db.WithContext(ctx).First(&investment, "id = ?", investmentID).Error; err != nil {
		return fmt.Errorf("failed to find investment: %w", err)
	}

	// Get campaign to check refund policy
	var campaign ProjectInvestment
	if err := s.db.WithContext(ctx).First(&campaign, "id = ?", investment.InvestmentID).Error; err != nil {
		return fmt.Errorf("failed to find campaign: %w", err)
	}

	if !investment.IsRefundable(&campaign) {
		return fmt.Errorf("investment cannot be refunded")
	}

	// Update investment
	now := time.Now()
	investment.Status = "refunded"
	investment.RefundedAt = &now
	investment.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&investment).Error; err != nil {
		return fmt.Errorf("failed to update investment: %w", err)
	}

	// Update campaign
	campaign.CurrentAmount -= investment.Amount
	campaign.BackerCount--
	if campaign.Type == InvestmentTypeToken {
		campaign.TokensAllocated -= investment.TokensAllocated
	}
	campaign.UpdatedAt = now

	if err := s.db.WithContext(ctx).Save(&campaign).Error; err != nil {
		s.logger.Error("failed to update campaign", "error", err)
	}

	s.logger.Info("investment refunded", "investment_id", investmentID)
	return nil
}

// Donate makes a donation to a project
func (s *Service) Donate(ctx context.Context, req *DonateRequest) (*Donation, error) {
	donation := &Donation{
		ID:          generateID(),
		ProjectID:   req.ProjectID,
		DonorID:     req.DonorID,
		Amount:      req.Amount,
		Token:       req.Token,
		Message:     req.Message,
		IsAnonymous: req.IsAnonymous,
		Status:      "confirmed",
		CreatedAt:   time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(donation).Error; err != nil {
		return nil, fmt.Errorf("failed to create donation: %w", err)
	}

	s.logger.Info("donation made", "donation_id", donation.ID, "amount", req.Amount)
	return donation, nil
}

// GetCampaign gets a campaign by ID
func (s *Service) GetCampaign(ctx context.Context, campaignID string) (*ProjectInvestment, error) {
	var campaign ProjectInvestment
	if err := s.db.WithContext(ctx).
		Preload("Milestones").
		First(&campaign, "id = ?", campaignID).Error; err != nil {
		return nil, fmt.Errorf("failed to find campaign: %w", err)
	}
	return &campaign, nil
}

// ListCampaigns lists investment campaigns
func (s *Service) ListCampaigns(ctx context.Context, status ProjectInvestmentStatus, offset, limit int) ([]*ProjectInvestment, int64, error) {
	var campaigns []*ProjectInvestment
	var total int64

	query := s.db.WithContext(ctx).Model(&ProjectInvestment{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&campaigns).Error; err != nil {
		return nil, 0, err
	}

	return campaigns, total, nil
}

// GetCampaignInvestments gets all investments for a campaign
func (s *Service) GetCampaignInvestments(ctx context.Context, campaignID string) ([]*Investment, error) {
	var investments []*Investment
	if err := s.db.WithContext(ctx).
		Where("investment_id = ?", campaignID).
		Order("created_at DESC").
		Find(&investments).Error; err != nil {
		return nil, err
	}
	return investments, nil
}

// GetUserInvestments gets all investments made by a user
func (s *Service) GetUserInvestments(ctx context.Context, userID string) ([]*Investment, error) {
	var investments []*Investment
	if err := s.db.WithContext(ctx).
		Where("backer_id = ?", userID).
		Order("created_at DESC").
		Find(&investments).Error; err != nil {
		return nil, err
	}
	return investments, nil
}

// GetUserDonations gets all donations made by a user
func (s *Service) GetUserDonations(ctx context.Context, userID string) ([]*Donation, error) {
	var donations []*Donation
	if err := s.db.WithContext(ctx).
		Where("donor_id = ?", userID).
		Order("created_at DESC").
		Find(&donations).Error; err != nil {
		return nil, err
	}
	return donations, nil
}

// DistributeRevenue distributes revenue to investors
func (s *Service) DistributeRevenue(ctx context.Context, campaignID string, revenue int64, periodStart, periodEnd time.Time) error {
	// Get campaign
	var campaign ProjectInvestment
	if err := s.db.WithContext(ctx).First(&campaign, "id = ?", campaignID).Error; err != nil {
		return fmt.Errorf("failed to find campaign: %w", err)
	}

	if campaign.Type != InvestmentTypeRevenue {
		return fmt.Errorf("campaign is not a revenue share type")
	}

	// Calculate distribution amount
	distributionAmount := int64(float64(revenue) * campaign.RevenueSharePercent / 100)

	// Create distribution record
	distribution := &RevenueDistribution{
		ID:               generateID(),
		InvestmentID:     campaignID,
		ProjectID:        campaign.ProjectID,
		TotalRevenue:     revenue,
		DistributionPercent: campaign.RevenueSharePercent,
		TotalDistributed: distributionAmount,
		PeriodStart:      periodStart,
		PeriodEnd:        periodEnd,
		Status:           "pending",
		CreatedAt:        time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(distribution).Error; err != nil {
		return fmt.Errorf("failed to create distribution record: %w", err)
	}

	// Get all confirmed investments
	var investments []*Investment
	if err := s.db.WithContext(ctx).
		Where("investment_id = ? AND status = ?", campaignID, "confirmed").
		Find(&investments).Error; err != nil {
		return fmt.Errorf("failed to find investments: %w", err)
	}

	// Calculate and create payouts
	for _, inv := range investments {
		// Calculate payout based on investment proportion
		payoutAmount := int64(float64(distributionAmount) * float64(inv.Amount) / float64(campaign.CurrentAmount))

		payout := &InvestorPayout{
			ID:             generateID(),
			DistributionID: distribution.ID,
			InvestmentID:   inv.ID,
			InvestorID:     inv.BackerID,
			Amount:         payoutAmount,
			Token:          inv.Token,
			Status:         "pending",
			CreatedAt:      time.Now(),
		}

		if err := s.db.WithContext(ctx).Create(payout).Error; err != nil {
			s.logger.Error("failed to create payout", "error", err)
			continue
		}

		// Update investment's total revenue received
		inv.TotalRevenueReceived += payoutAmount
		if err := s.db.WithContext(ctx).Save(inv).Error; err != nil {
			s.logger.Error("failed to update investment", "error", err)
		}
	}

	s.logger.Info("revenue distribution created", "distribution_id", distribution.ID, "amount", distributionAmount)
	return nil
}

// GetInvestmentStats gets investment statistics
func (s *Service) GetInvestmentStats(ctx context.Context) (*InvestmentStats, error) {
	var stats InvestmentStats

	// Total campaigns
	if err := s.db.WithContext(ctx).Model(&ProjectInvestment{}).Count(&stats.TotalCampaigns).Error; err != nil {
		return nil, err
	}

	// Active campaigns
	if err := s.db.WithContext(ctx).Model(&ProjectInvestment{}).
		Where("status = ?", ProjectInvestmentStatusActive).
		Count(&stats.ActiveCampaigns).Error; err != nil {
		return nil, err
	}

	// Total raised
	if err := s.db.WithContext(ctx).Model(&ProjectInvestment{}).
		Select("COALESCE(SUM(current_amount), 0)").
		Scan(&stats.TotalRaised).Error; err != nil {
		return nil, err
	}

	// Total backers
	if err := s.db.WithContext(ctx).Model(&Investment{}).
		Where("status = ?", "confirmed").
		Select("COUNT(DISTINCT backer_id)").
		Scan(&stats.TotalBackers).Error; err != nil {
		return nil, err
	}

	// Success rate
	var fundedCount int64
	if err := s.db.WithContext(ctx).Model(&ProjectInvestment{}).
		Where("status = ?", ProjectInvestmentStatusFunded).
		Count(&fundedCount).Error; err != nil {
		return nil, err
	}

	if stats.TotalCampaigns > 0 {
		stats.SuccessRate = float64(fundedCount) / float64(stats.TotalCampaigns) * 100
	}

	// Average raise amount
	if err := s.db.WithContext(ctx).Model(&ProjectInvestment{}).
		Where("status = ?", ProjectInvestmentStatusFunded).
		Select("COALESCE(AVG(current_amount), 0)").
		Scan(&stats.AverageRaiseAmount).Error; err != nil {
		return nil, err
	}

	return &stats, nil
}

// CheckAndUpdateExpiredCampaigns checks and updates expired campaigns
func (s *Service) CheckAndUpdateExpiredCampaigns(ctx context.Context) error {
	now := time.Now()

	result := s.db.WithContext(ctx).
		Model(&ProjectInvestment{}).
		Where("status = ? AND end_date < ?", ProjectInvestmentStatusActive, now).
		Updates(map[string]interface{}{
			"status":     ProjectInvestmentStatusExpired,
			"updated_at": now,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update expired campaigns: %w", result.Error)
	}

	if result.RowsAffected > 0 {
		s.logger.Info("updated expired campaigns", "count", result.RowsAffected)
	}

	return nil
}

// Request types

// CreateCampaignRequest represents a request to create an investment campaign
type CreateCampaignRequest struct {
	ProjectID            string
	CreatorID            string
	Title                string
	Description          string
	Type                 InvestmentType
	TargetAmount         int64
	MinInvestment        int64
	MaxInvestment        int64
	StartDate            time.Time
	EndDate              time.Time
	TokenSymbol          string
	TokenPrice           float64
	TotalTokens          int64
	EquityPercent        float64
	RevenueSharePercent  float64
	RevenueShareDuration int
	AllowRefund          bool
	RefundDeadline       *time.Time
	Milestones           []MilestoneRequest
}

// MilestoneRequest represents a milestone request
type MilestoneRequest struct {
	Title        string
	Description  string
	TargetAmount int64
	DueDate      time.Time
}

// InvestRequest represents an investment request
type InvestRequest struct {
	CampaignID string
	BackerID   string
	Amount     int64
	Token      string
}

// DonateRequest represents a donation request
type DonateRequest struct {
	ProjectID   string
	DonorID     string
	Amount      int64
	Token       string
	Message     string
	IsAnonymous bool
}

// Helper functions

func generateID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
