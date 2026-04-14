package investment

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var testDBCounter int64

func setupTestDB(t *testing.T) *gorm.DB {
	testDBCounter++
	dbName := fmt.Sprintf("file:memdb%d?mode=memory&cache=shared", testDBCounter)
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Migrate tables
	err = db.AutoMigrate(
		&ProjectInvestment{},
		&InvestmentMilestone{},
		&Investment{},
		&Donation{},
		&RevenueDistribution{},
		&InvestorPayout{},
	)
	if err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	return db
}

func TestProjectInvestment_IsActive(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		status   ProjectInvestmentStatus
		startDate time.Time
		endDate   time.Time
		want     bool
	}{
		{
			name:     "active campaign",
			status:   ProjectInvestmentStatusActive,
			startDate: now.Add(-24 * time.Hour),
			endDate:   now.Add(24 * time.Hour),
			want:     true,
		},
		{
			name:     "draft campaign",
			status:   ProjectInvestmentStatusDraft,
			startDate: now.Add(-24 * time.Hour),
			endDate:   now.Add(24 * time.Hour),
			want:     false,
		},
		{
			name:     "expired campaign",
			status:   ProjectInvestmentStatusActive,
			startDate: now.Add(-48 * time.Hour),
			endDate:   now.Add(-24 * time.Hour),
			want:     false,
		},
		{
			name:     "future campaign",
			status:   ProjectInvestmentStatusActive,
			startDate: now.Add(24 * time.Hour),
			endDate:   now.Add(48 * time.Hour),
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pi := &ProjectInvestment{
				Status:    tt.status,
				StartDate: tt.startDate,
				EndDate:   tt.endDate,
			}
			assert.Equal(t, tt.want, pi.IsActive())
		})
	}
}

func TestProjectInvestment_IsFullyFunded(t *testing.T) {
	tests := []struct {
		name          string
		targetAmount  int64
		currentAmount int64
		want          bool
	}{
		{"fully funded", 10000, 10000, true},
		{"over funded", 10000, 12000, true},
		{"partially funded", 10000, 5000, false},
		{"not funded", 10000, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pi := &ProjectInvestment{
				TargetAmount:  tt.targetAmount,
				CurrentAmount: tt.currentAmount,
			}
			assert.Equal(t, tt.want, pi.IsFullyFunded())
		})
	}
}

func TestProjectInvestment_GetProgress(t *testing.T) {
	tests := []struct {
		name          string
		targetAmount  int64
		currentAmount int64
		want          float64
	}{
		{"0% progress", 10000, 0, 0},
		{"50% progress", 10000, 5000, 50},
		{"100% progress", 10000, 10000, 100},
		{"150% progress", 10000, 15000, 150},
		{"zero target", 0, 1000, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pi := &ProjectInvestment{
				TargetAmount:  tt.targetAmount,
				CurrentAmount: tt.currentAmount,
			}
			assert.InDelta(t, tt.want, pi.GetProgress(), 0.01)
		})
	}
}

func TestService_CreateInvestmentCampaign(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	now := time.Now()
	req := &CreateCampaignRequest{
		ProjectID:     "project-1",
		CreatorID:     "creator-1",
		Title:         "Test Campaign",
		Description:   "Test Description",
		Type:          InvestmentTypeToken,
		TargetAmount:  10000,
		MinInvestment: 100,
		MaxInvestment: 5000,
		StartDate:     now,
		EndDate:       now.Add(30 * 24 * time.Hour),
		TokenSymbol:   "TEST",
		TokenPrice:    1.0,
		TotalTokens:   10000,
	}

	campaign, err := service.CreateInvestmentCampaign(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, campaign)
	assert.Equal(t, req.Title, campaign.Title)
	assert.Equal(t, req.TargetAmount, campaign.TargetAmount)
	assert.Equal(t, ProjectInvestmentStatusDraft, campaign.Status)
}

func TestService_CreateInvestmentCampaign_InvalidTarget(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	now := time.Now()
	req := &CreateCampaignRequest{
		ProjectID:    "project-1",
		CreatorID:    "creator-1",
		Title:        "Test Campaign",
		TargetAmount: 0, // Invalid
		StartDate:    now,
		EndDate:      now.Add(30 * 24 * time.Hour),
	}

	campaign, err := service.CreateInvestmentCampaign(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, campaign)
	assert.Contains(t, err.Error(), "target amount must be greater than 0")
}

func TestService_Invest(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create a campaign
	now := time.Now()
	campaign := &ProjectInvestment{
		ID:            "campaign-1",
		ProjectID:     "project-1",
		CreatorID:     "creator-1",
		Type:          InvestmentTypeToken,
		TargetAmount:  10000,
		CurrentAmount: 0,
		TotalTokens:   10000,
		TokenPrice:    1.0,
		StartDate:     now.Add(-24 * time.Hour),
		EndDate:       now.Add(30 * 24 * time.Hour),
		Status:        ProjectInvestmentStatusActive,
		AllowRefund:   true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	err := db.Create(campaign).Error
	assert.NoError(t, err)

	// Make an investment
	req := &InvestRequest{
		CampaignID: campaign.ID,
		BackerID:   "backer-1",
		Amount:     1000,
		Token:      "AIZC",
	}

	investment, err := service.Invest(ctx, req)
	if !assert.NoError(t, err) {
		return
	}
	assert.NotNil(t, investment)
	assert.Equal(t, req.Amount, investment.Amount)
	assert.Equal(t, int64(1000), investment.TokensAllocated) // 1000 AIZC / 1.0 = 1000 tokens

	// Check campaign was updated
	var updatedCampaign ProjectInvestment
	err = db.First(&updatedCampaign, "id = ?", campaign.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(1000), updatedCampaign.CurrentAmount)
	assert.Equal(t, 1, updatedCampaign.BackerCount)
}

func TestService_Invest_BelowMin(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	// Create a campaign with min investment
	now := time.Now()
	campaign := &ProjectInvestment{
		ID:            "campaign-1",
		ProjectID:     "project-1",
		CreatorID:     "creator-1",
		Type:          InvestmentTypeEquity,
		TargetAmount:  10000,
		MinInvestment: 500,
		StartDate:     now.Add(-24 * time.Hour),
		EndDate:       now.Add(30 * 24 * time.Hour),
		Status:        ProjectInvestmentStatusActive,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	err := db.Create(campaign).Error
	assert.NoError(t, err)

	// Try to invest below minimum
	req := &InvestRequest{
		CampaignID: campaign.ID,
		BackerID:   "backer-1",
		Amount:     100, // Below min
		Token:      "AIZC",
	}

	investment, err := service.Invest(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, investment)
	assert.Contains(t, err.Error(), "minimum investment")
}

func TestService_Donate(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	req := &DonateRequest{
		ProjectID:   "project-1",
		DonorID:     "donor-1",
		Amount:      500,
		Token:       "AIZC",
		Message:     "Good luck!",
		IsAnonymous: false,
	}

	donation, err := service.Donate(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, donation)
	assert.Equal(t, req.Amount, donation.Amount)
	assert.Equal(t, req.Message, donation.Message)
	assert.Equal(t, "confirmed", donation.Status)
}

func TestService_RefundInvestment(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	now := time.Now()

	// Create campaign
	campaign := &ProjectInvestment{
		ID:            "campaign-1",
		ProjectID:     "project-1",
		CreatorID:     "creator-1",
		Type:          InvestmentTypeEquity,
		TargetAmount:  10000,
		CurrentAmount: 1000,
		BackerCount:   1,
		StartDate:     now.Add(-24 * time.Hour),
		EndDate:       now.Add(30 * 24 * time.Hour),
		Status:        ProjectInvestmentStatusActive,
		AllowRefund:   true,
		RefundDeadline: func() *time.Time { t := now.Add(7 * 24 * time.Hour); return &t }(),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	err := db.Create(campaign).Error
	assert.NoError(t, err)

	// Create confirmed investment
	investment := &Investment{
		ID:           "investment-1",
		InvestmentID: campaign.ID,
		BackerID:     "backer-1",
		Amount:       1000,
		Status:       "confirmed",
		CreatedAt:    now,
	}
	err = db.Create(investment).Error
	assert.NoError(t, err)

	// Refund the investment
	err = service.RefundInvestment(ctx, investment.ID)
	assert.NoError(t, err)

	// Check investment was refunded
	var refunded Investment
	err = db.First(&refunded, "id = ?", investment.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, "refunded", refunded.Status)
	assert.NotNil(t, refunded.RefundedAt)

	// Check campaign was updated
	var updatedCampaign ProjectInvestment
	err = db.First(&updatedCampaign, "id = ?", campaign.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(0), updatedCampaign.CurrentAmount)
	assert.Equal(t, 0, updatedCampaign.BackerCount)
}

func TestService_CheckAndUpdateExpiredCampaigns(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	service := NewService(db, nil)

	now := time.Now()

	// Create expired campaign
	campaign := &ProjectInvestment{
		ID:        "campaign-1",
		ProjectID: "project-1",
		CreatorID: "creator-1",
		EndDate:   now.Add(-24 * time.Hour), // Expired
		Status:    ProjectInvestmentStatusActive,
		CreatedAt: now.Add(-48 * time.Hour),
		UpdatedAt: now.Add(-48 * time.Hour),
	}
	err := db.Create(campaign).Error
	assert.NoError(t, err)

	// Run check
	err = service.CheckAndUpdateExpiredCampaigns(ctx)
	assert.NoError(t, err)

	// Check campaign was expired
	var updated ProjectInvestment
	err = db.First(&updated, "id = ?", campaign.ID).Error
	assert.NoError(t, err)
	assert.Equal(t, ProjectInvestmentStatusExpired, updated.Status)
}

func TestInvestment_IsConfirmed(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"confirmed", "confirmed", true},
		{"pending", "pending", false},
		{"refunded", "refunded", false},
		{"cancelled", "cancelled", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := &Investment{Status: tt.status}
			assert.Equal(t, tt.want, inv.IsConfirmed())
		})
	}
}

func TestInvestment_IsRefundable(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name       string
		invStatus  string
		allowRefund bool
		refundDeadline *time.Time
		want       bool
	}{
		{
			name:       "refundable",
			invStatus:  "confirmed",
			allowRefund: true,
			refundDeadline: func() *time.Time { t := now.Add(24 * time.Hour); return &t }(),
			want:       true,
		},
		{
			name:       "not confirmed",
			invStatus:  "pending",
			allowRefund: true,
			refundDeadline: func() *time.Time { t := now.Add(24 * time.Hour); return &t }(),
			want:       false,
		},
		{
			name:       "refund not allowed",
			invStatus:  "confirmed",
			allowRefund: false,
			refundDeadline: func() *time.Time { t := now.Add(24 * time.Hour); return &t }(),
			want:       false,
		},
		{
			name:       "deadline passed",
			invStatus:  "confirmed",
			allowRefund: true,
			refundDeadline: func() *time.Time { t := now.Add(-24 * time.Hour); return &t }(),
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := &Investment{Status: tt.invStatus}
			campaign := &ProjectInvestment{
				AllowRefund:    tt.allowRefund,
				RefundDeadline: tt.refundDeadline,
			}
			assert.Equal(t, tt.want, inv.IsRefundable(campaign))
		})
	}
}
