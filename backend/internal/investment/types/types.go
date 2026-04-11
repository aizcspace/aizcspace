// Package types provides type definitions for investment module
package types

import (
	"time"
)

// ProjectStatus represents project status
type ProjectStatus string

const (
	ProjectStatusDraft     ProjectStatus = "draft"
	ProjectStatusReviewing ProjectStatus = "reviewing"
	ProjectStatusApproved  ProjectStatus = "approved"
	ProjectStatusRejected  ProjectStatus = "rejected"
	ProjectStatusActive    ProjectStatus = "active"
	ProjectStatusClosed    ProjectStatus = "closed"
	ProjectStatusSuspended ProjectStatus = "suspended"
)

// ProjectCategory represents project category
type ProjectCategory string

const (
	ProjectCategoryLLM    ProjectCategory = "llm"
	ProjectCategoryImage  ProjectCategory = "image"
	ProjectCategoryAudio  ProjectCategory = "audio"
	ProjectCategoryVideo  ProjectCategory = "video"
	ProjectCategoryCode   ProjectCategory = "code"
	ProjectCategoryOther  ProjectCategory = "other"
)

// RiskLevel represents risk level
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

// Project represents an AI model investment project
type Project struct {
	ID              string          `json:"id" gorm:"primaryKey;size:64"`
	Name            string          `json:"name" gorm:"size:128;not null"`
	Description     string          `json:"description" gorm:"size:2048"`
	Category        ProjectCategory `json:"category" gorm:"size:16;not null"`
	OwnerID         string          `json:"owner_id" gorm:"index;size:64;not null"`
	Status          ProjectStatus   `json:"status" gorm:"size:16;default:draft"`

	// Funding info
	TargetAmount    int64           `json:"target_amount" gorm:"not null"`  // Target funding (AIZC)
	RaisedAmount    int64           `json:"raised_amount" gorm:"default:0"` // Amount raised
	MinInvestment   int64           `json:"min_investment" gorm:"not null"` // Minimum investment
	MaxInvestment   int64           `json:"max_investment"`                   // Maximum investment (0 = unlimited)
	Valuation       int64           `json:"valuation"`                        // Project valuation
	EquityRatio     float64         `json:"equity_ratio"`                     // Equity ratio (0-1)

	// Dividend
	DividendRatio   float64         `json:"dividend_ratio" gorm:"not null"` // Dividend ratio (0-1)
	DividendPeriod  string          `json:"dividend_period" gorm:"size:16"` // daily, weekly, monthly

	// Project info
	BusinessPlan    string          `json:"business_plan" gorm:"size:512"` // URL
	TeamInfo        []TeamMember    `json:"team_info" gorm:"type:jsonb"`
	Roadmap         []Milestone     `json:"roadmap" gorm:"type:jsonb"`
	RiskFactors     []string        `json:"risk_factors" gorm:"type:jsonb"`

	// Risk assessment
	RiskLevel       RiskLevel       `json:"risk_level" gorm:"size:16"`
	RiskScore       int             `json:"risk_score"` // 0-100

	// Timeline
	StartDate       *time.Time      `json:"start_date"`
	EndDate         *time.Time      `json:"end_date"`
	Deadline        *time.Time      `json:"deadline"` // Fundraising deadline

	// Metadata
	MetaData        map[string]interface{} `json:"meta_data" gorm:"type:jsonb"`

	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       *time.Time      `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName returns the table name for Project
func (Project) TableName() string {
	return "investment_projects"
}

// TeamMember represents a project team member
type TeamMember struct {
	Name        string `json:"name"`
	Role        string `json:"role"`
	Bio         string `json:"bio"`
	Avatar      string `json:"avatar"` // URL
	LinkedIn    string `json:"linkedin"`
	GitHub      string `json:"github"`
}

// Milestone represents a project milestone
type Milestone struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date"`
	Completed   bool      `json:"completed"`
	CompletedAt time.Time `json:"completed_at"`
}

// InvestmentStatus represents investment status
type InvestmentStatus string

const (
	InvestmentStatusActive   InvestmentStatus = "active"
	InvestmentStatusExited   InvestmentStatus = "exited"
	InvestmentStatusPending  InvestmentStatus = "pending"
	InvestmentStatusCanceled InvestmentStatus = "canceled"
)

// Investment represents an investment record
type Investment struct {
	ID            string           `json:"id" gorm:"primaryKey;size:64"`
	ProjectID     string           `json:"project_id" gorm:"index;size:64;not null"`
	InvestorID    string           `json:"investor_id" gorm:"index;size:64;not null"`
	Amount        int64            `json:"amount" gorm:"not null"` // AIZC amount
	Shares        float64          `json:"shares" gorm:"not null"` // Share percentage
	Status        InvestmentStatus `json:"status" gorm:"size:16;default:active"`
	TxHash        string           `json:"tx_hash" gorm:"size:128"` // Blockchain tx hash

	// Exit info
	ExitAmount    int64            `json:"exit_amount"` // Exit amount if exited
	ExitAt        *time.Time       `json:"exit_at"`
	ExitReason    string           `json:"exit_reason" gorm:"size:256"`

	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

// TableName returns the table name for Investment
func (Investment) TableName() string {
	return "investment_records"
}

// Dividend represents a dividend distribution
type Dividend struct {
	ID            string    `json:"id" gorm:"primaryKey;size:64"`
	ProjectID     string    `json:"project_id" gorm:"index;size:64;not null"`
	Period        string    `json:"period" gorm:"size:16;not null"` // YYYY-MM, YYYY-WW, YYYY-MM-DD
	TotalAmount   int64     `json:"total_amount" gorm:"not null"`   // Total dividend (AIT)
	DistributedAt time.Time `json:"distributed_at"`
	Status        string    `json:"status" gorm:"size:16"` // pending, distributed, failed

	// Revenue source
	RevenueAIT    int64     `json:"revenue_ait"`    // Revenue from AIT
	RevenueOther  int64     `json:"revenue_other"`  // Other revenue

	CreatedAt     time.Time `json:"created_at"`
}

// TableName returns the table name for Dividend
func (Dividend) TableName() string {
	return "investment_dividends"
}

// DividendDistribution represents individual investor dividend
type DividendDistribution struct {
	ID           string    `json:"id" gorm:"primaryKey;size:64"`
	DividendID   string    `json:"dividend_id" gorm:"index;size:64;not null"`
	InvestmentID string    `json:"investment_id" gorm:"index;size:64;not null"`
	InvestorID   string    `json:"investor_id" gorm:"index;size:64;not null"`
	Amount       int64     `json:"amount" gorm:"not null"` // Dividend amount (AIT)
	Shares       float64   `json:"shares" gorm:"not null"` // Share at distribution
	TxHash       string    `json:"tx_hash" gorm:"size:128"` // Blockchain tx hash
	Status       string    `json:"status" gorm:"size:16"` // pending, sent, confirmed, failed
	SentAt       *time.Time `json:"sent_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// TableName returns the table name for DividendDistribution
func (DividendDistribution) TableName() string {
	return "investment_dividend_distributions"
}

// RiskRating represents project risk rating
type RiskRating struct {
	ID            string    `json:"id" gorm:"primaryKey;size:64"`
	ProjectID     string    `json:"project_id" gorm:"uniqueIndex;size:64;not null"`
	Rating        string    `json:"rating" gorm:"size:8"`     // AAA, AA, A, BBB, BB, B, CCC, CC, C
	Score         int       `json:"score"`                      // 0-100
	RiskLevel     RiskLevel `json:"risk_level" gorm:"size:16"`  // low, medium, high

	// Rating factors
	TeamScore     int       `json:"team_score"`     // 0-100
	TechScore     int       `json:"tech_score"`     // 0-100
	MarketScore   int       `json:"market_score"`   // 0-100
	FinanceScore  int       `json:"finance_score"`  // 0-100
	ComplianceScore int     `json:"compliance_score"` // 0-100

	// Analysis
	Factors       []RiskFactor `json:"factors" gorm:"type:jsonb"`
	Report        string       `json:"report" gorm:"type:text"`

	AssessedBy    string    `json:"assessed_by" gorm:"size:64"`
	AssessedAt    time.Time `json:"assessed_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName returns the table name for RiskRating
func (RiskRating) TableName() string {
	return "investment_risk_ratings"
}

// RiskFactor represents a risk factor
type RiskFactor struct {
	Category    string `json:"category"` // team, tech, market, finance, compliance
	Name        string `json:"name"`
	Score       int    `json:"score"` // 0-100
	Weight      float64 `json:"weight"`
	Description string `json:"description"`
}

// Contract represents an investment contract
type Contract struct {
	ID            string    `json:"id" gorm:"primaryKey;size:64"`
	InvestmentID  string    `json:"investment_id" gorm:"uniqueIndex;size:64;not null"`
	ProjectID     string    `json:"project_id" gorm:"index;size:64;not null"`
	InvestorID    string    `json:"investor_id" gorm:"index;size:64;not null"`

	// Contract content
	TemplateID    string    `json:"template_id" gorm:"size:64"`
	Content       string    `json:"content" gorm:"type:text"` // HTML/PDF content
	Hash          string    `json:"hash" gorm:"size:256"`     // Content hash

	// Signatures
	InvestorSigned   bool      `json:"investor_signed"`
	InvestorSignedAt *time.Time `json:"investor_signed_at"`
	OwnerSigned      bool      `json:"owner_signed"`
	OwnerSignedAt    *time.Time `json:"owner_signed_at"`

	// Status
	Status        string    `json:"status" gorm:"size:16"` // draft, signed, executed, terminated

	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName returns the table name for Contract
func (Contract) TableName() string {
	return "investment_contracts"
}

// ContractTemplate represents a contract template
type ContractTemplate struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	Name        string    `json:"name" gorm:"size:128;not null"`
	Category    string    `json:"category" gorm:"size:32"` // llm, image, etc.
	Content     string    `json:"content" gorm:"type:text"` // Template with placeholders
	Variables   []string  `json:"variables" gorm:"type:jsonb"`
	Version     string    `json:"version" gorm:"size:16"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedBy   string    `json:"created_by" gorm:"size:64"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for ContractTemplate
func (ContractTemplate) TableName() string {
	return "investment_contract_templates"
}

// Portfolio represents an investor's portfolio
type Portfolio struct {
	InvestorID        string    `json:"investor_id" gorm:"primaryKey;size:64"`
	TotalInvested     int64     `json:"total_invested"`
	TotalDividends    int64     `json:"total_dividends"`
	ActiveProjects    int       `json:"active_projects"`
	TotalProjects     int       `json:"total_projects"`
	CurrentValue      int64     `json:"current_value"` // Estimated current value
	ROI               float64   `json:"roi"`           // Return on investment

	UpdatedAt         time.Time `json:"updated_at"`
}

// TableName returns the table name for Portfolio
func (Portfolio) TableName() string {
	return "investment_portfolios"
}

// ProjectReview represents a project review record
type ProjectReview struct {
	ID          string    `json:"id" gorm:"primaryKey;size:64"`
	ProjectID   string    `json:"project_id" gorm:"index;size:64;not null"`
	ReviewerID  string    `json:"reviewer_id" gorm:"size:64;not null"`
	Status      string    `json:"status" gorm:"size:16"` // approved, rejected
	Comments    string    `json:"comments" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name for ProjectReview
func (ProjectReview) TableName() string {
	return "investment_project_reviews"
}

// ProjectStats represents project statistics
type ProjectStats struct {
	ProjectID         string    `json:"project_id" gorm:"primaryKey;size:64"`
	InvestorCount     int       `json:"investor_count"`
	TotalInvestment   int64     `json:"total_investment"`
	TotalDividends    int64     `json:"total_dividends"`
	AvgInvestment     float64   `json:"avg_investment"`
	LastInvestmentAt  *time.Time `json:"last_investment_at"`
	LastDividendAt    *time.Time `json:"last_dividend_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// TableName returns the table name for ProjectStats
func (ProjectStats) TableName() string {
	return "investment_project_stats"
}
