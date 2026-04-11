// Package investment provides investment and crowdfunding functionality for talent projects
package investment

import (
	"time"
)

// InvestmentType represents the type of investment
type InvestmentType string

const (
	InvestmentTypeEquity    InvestmentType = "equity"    // Equity investment
	InvestmentTypeToken     InvestmentType = "token"     // Token investment
	InvestmentTypeDonation  InvestmentType = "donation"  // Pure donation
	InvestmentTypeRevenue   InvestmentType = "revenue"   // Revenue share
)

// ProjectInvestmentStatus represents the status of a project investment campaign
type ProjectInvestmentStatus string

const (
	ProjectInvestmentStatusDraft     ProjectInvestmentStatus = "draft"
	ProjectInvestmentStatusActive    ProjectInvestmentStatus = "active"
	ProjectInvestmentStatusFunded    ProjectInvestmentStatus = "funded"
	ProjectInvestmentStatusExpired   ProjectInvestmentStatus = "expired"
	ProjectInvestmentStatusCancelled ProjectInvestmentStatus = "cancelled"
)

// ProjectInvestment represents a project investment/crowdfunding campaign
type ProjectInvestment struct {
	ID          string `json:"id" gorm:"primaryKey"`
	ProjectID   string `json:"project_id" gorm:"uniqueIndex;not null"`
	CreatorID   string `json:"creator_id" gorm:"index;not null"`

	// Campaign details
	Title       string `json:"title"`
	Description string `json:"description" gorm:"type:text"`
	Type        InvestmentType `json:"type"`

	// Funding goals
	TargetAmount    int64      `json:"target_amount" gorm:"not null"`
	MinInvestment   int64      `json:"min_investment" gorm:"default:0"`
	MaxInvestment   int64      `json:"max_investment" gorm:"default:0"`
	CurrentAmount   int64      `json:"current_amount" gorm:"default:0"`
	BackerCount     int        `json:"backer_count" gorm:"default:0"`

	// Timeline
	StartDate   time.Time  `json:"start_date"`
	EndDate     time.Time  `json:"end_date"`

	// Token/Equity details
	TokenSymbol     string  `json:"token_symbol,omitempty"`
	TokenPrice      float64 `json:"token_price,omitempty"`      // Price per token in AIZC
	TotalTokens     int64   `json:"total_tokens,omitempty"`     // Total tokens to distribute
	TokensAllocated int64   `json:"tokens_allocated,omitempty"` // Tokens already allocated
	EquityPercent   float64 `json:"equity_percent,omitempty"`   // Equity percentage offered

	// Revenue share details
	RevenueSharePercent float64 `json:"revenue_share_percent,omitempty"` // Percent of revenue to share
	RevenueShareDuration int    `json:"revenue_share_duration,omitempty"` // Duration in months

	// Status
	Status      ProjectInvestmentStatus `json:"status"`

	// Milestones for fund release
	Milestones []InvestmentMilestone `json:"milestones,omitempty" gorm:"foreignKey:InvestmentID"`

	// Refund policy
	AllowRefund     bool `json:"allow_refund" gorm:"default:true"`
	RefundDeadline  *time.Time `json:"refund_deadline,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for ProjectInvestment
func (ProjectInvestment) TableName() string {
	return "talent_project_investments"
}

// IsActive checks if the investment campaign is active
func (pi *ProjectInvestment) IsActive() bool {
	return pi.Status == ProjectInvestmentStatusActive &&
		time.Now().After(pi.StartDate) &&
		time.Now().Before(pi.EndDate)
}

// IsFullyFunded checks if the campaign has reached its target
func (pi *ProjectInvestment) IsFullyFunded() bool {
	return pi.CurrentAmount >= pi.TargetAmount
}

// GetProgress returns the funding progress as a percentage
func (pi *ProjectInvestment) GetProgress() float64 {
	if pi.TargetAmount == 0 {
		return 0
	}
	return float64(pi.CurrentAmount) / float64(pi.TargetAmount) * 100
}

// GetDaysLeft returns the number of days left in the campaign
func (pi *ProjectInvestment) GetDaysLeft() int {
	diff := pi.EndDate.Sub(time.Now())
	if diff <= 0 {
		return 0
	}
	return int(diff.Hours() / 24)
}

// InvestmentMilestone represents a milestone for fund release
type InvestmentMilestone struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	InvestmentID string    `json:"investment_id" gorm:"index;not null"`
	Title        string    `json:"title"`
	Description  string    `json:"description" gorm:"type:text"`
	TargetAmount int64     `json:"target_amount"` // Amount to release at this milestone
	Status       string    `json:"status" gorm:"default:'pending'"` // pending, completed, released
	DueDate      time.Time `json:"due_date"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	ReleasedAt   *time.Time `json:"released_at,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name for InvestmentMilestone
func (InvestmentMilestone) TableName() string {
	return "talent_investment_milestones"
}

// Investment represents an individual investment/donation
type Investment struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	InvestmentID string    `json:"investment_id" gorm:"index;not null"`
	BackerID     string    `json:"backer_id" gorm:"index;not null"`

	// Investment details
	Amount      int64  `json:"amount" gorm:"not null"`
	Token       string `json:"token" gorm:"default:'AIZC'"`
	Type        InvestmentType `json:"type"`

	// Rewards
	TokensAllocated int64   `json:"tokens_allocated,omitempty"`
	EquityPercent   float64 `json:"equity_percent,omitempty"`

	// Status
	Status      string    `json:"status" gorm:"default:'pending'"` // pending, confirmed, refunded, cancelled
	TxHash      string    `json:"tx_hash,omitempty"`

	// Refund
	RefundedAt  *time.Time `json:"refunded_at,omitempty"`
	RefundTxHash string    `json:"refund_tx_hash,omitempty"`

	// Revenue tracking (for revenue share investments)
	TotalRevenueReceived int64 `json:"total_revenue_received" gorm:"default:0"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Investment
func (Investment) TableName() string {
	return "talent_investments"
}

// IsConfirmed checks if the investment is confirmed
func (i *Investment) IsConfirmed() bool {
	return i.Status == "confirmed"
}

// IsRefundable checks if the investment can be refunded
func (i *Investment) IsRefundable(pi *ProjectInvestment) bool {
	if i.Status != "confirmed" {
		return false
	}
	if !pi.AllowRefund {
		return false
	}
	if pi.RefundDeadline != nil && time.Now().After(*pi.RefundDeadline) {
		return false
	}
	return true
}

// Donation represents a pure donation (simplified investment)
type Donation struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	ProjectID   string    `json:"project_id" gorm:"index;not null"`
	DonorID     string    `json:"donor_id" gorm:"index;not null"`
	Amount      int64     `json:"amount" gorm:"not null"`
	Token       string    `json:"token" gorm:"default:'AIZC'"`
	Message     string    `json:"message,omitempty" gorm:"type:text"`
	IsAnonymous bool      `json:"is_anonymous" gorm:"default:false"`
	Status      string    `json:"status" gorm:"default:'confirmed'"`
	TxHash      string    `json:"tx_hash,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name for Donation
func (Donation) TableName() string {
	return "talent_donations"
}

// RevenueDistribution represents a revenue distribution to investors
type RevenueDistribution struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	InvestmentID    string    `json:"investment_id" gorm:"index;not null"`
	ProjectID       string    `json:"project_id" gorm:"index;not null"`

	// Revenue details
	TotalRevenue    int64     `json:"total_revenue" gorm:"not null"`
	DistributionPercent float64 `json:"distribution_percent"` // Percent distributed to investors
	TotalDistributed int64    `json:"total_distributed"`

	// Period
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`

	// Status
	Status      string    `json:"status" gorm:"default:'pending'"` // pending, distributed

	CreatedAt time.Time `json:"created_at"`
	DistributedAt *time.Time `json:"distributed_at,omitempty"`
}

// TableName returns the table name for RevenueDistribution
func (RevenueDistribution) TableName() string {
	return "talent_revenue_distributions"
}

// InvestorPayout represents an individual investor payout
type InvestorPayout struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	DistributionID  string    `json:"distribution_id" gorm:"index;not null"`
	InvestmentID    string    `json:"investment_id" gorm:"index;not null"`
	InvestorID      string    `json:"investor_id" gorm:"index;not null"`

	Amount      int64  `json:"amount" gorm:"not null"`
	Token       string `json:"token" gorm:"default:'AIZC'"`
	Status      string `json:"status" gorm:"default:'pending'"` // pending, paid
	TxHash      string `json:"tx_hash,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	PaidAt    *time.Time `json:"paid_at,omitempty"`
}

// TableName returns the table name for InvestorPayout
func (InvestorPayout) TableName() string {
	return "talent_investor_payouts"
}

// InvestmentStats represents statistics for investments
type InvestmentStats struct {
	TotalCampaigns      int64   `json:"total_campaigns"`
	ActiveCampaigns     int64   `json:"active_campaigns"`
	TotalRaised         int64   `json:"total_raised"`
	TotalBackers        int64   `json:"total_backers"`
	SuccessRate         float64 `json:"success_rate"`
	AverageRaiseAmount  int64   `json:"average_raise_amount"`
}
