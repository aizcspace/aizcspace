// Package types provides type definitions for the talent module
package types

import (
	"time"
)

// ContractStatus represents the status of a contract
type ContractStatus string

const (
	ContractStatusDraft      ContractStatus = "draft"
	ContractStatusPending    ContractStatus = "pending"    // Waiting for signatures
	ContractStatusActive     ContractStatus = "active"     // Signed and active
	ContractStatusPaused     ContractStatus = "paused"     // Temporarily paused
	ContractStatusCompleted  ContractStatus = "completed"  // Successfully completed
	ContractStatusCancelled  ContractStatus = "cancelled"  // Cancelled
	ContractStatusDisputed   ContractStatus = "disputed"   // Under dispute
)

// MilestoneStatus represents the status of a milestone
type MilestoneStatus string

const (
	MilestoneStatusPending    MilestoneStatus = "pending"
	MilestoneStatusInProgress MilestoneStatus = "in_progress"
	MilestoneStatusSubmitted  MilestoneStatus = "submitted"  // Work submitted for review
	MilestoneStatusApproved   MilestoneStatus = "approved"   // Approved, payment pending
	MilestoneStatusPaid       MilestoneStatus = "paid"       // Payment released
	MilestoneStatusRejected   MilestoneStatus = "rejected"   // Work rejected
)

// Milestone represents a project milestone
type Milestone struct {
	ID          string `json:"id" gorm:"primaryKey"`
	ContractID  string `json:"contract_id" gorm:"index;not null"`
	Title       string `json:"title"`
	Description string `json:"description"`

	// Payment
	Amount      int64  `json:"amount"`      // Amount in AIZC
	DueDate     *time.Time `json:"due_date,omitempty"`

	// Status
	Status      MilestoneStatus `json:"status"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	PaidAt      *time.Time      `json:"paid_at,omitempty"`

	// Work submission
	SubmissionURL   string   `json:"submission_url,omitempty"`
	SubmissionNotes string   `json:"submission_notes,omitempty"`
	SubmittedAt     *time.Time `json:"submitted_at,omitempty"`

	// Review
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	ReviewNotes string     `json:"review_notes,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Milestone
func (Milestone) TableName() string {
	return "milestones"
}

// IsPaid checks if the milestone is paid
func (m *Milestone) IsPaid() bool {
	return m.Status == MilestoneStatusPaid
}

// CanSubmit checks if work can be submitted for this milestone
func (m *Milestone) CanSubmit() bool {
	return m.Status == MilestoneStatusPending || m.Status == MilestoneStatusInProgress
}

// Contract represents a contract between employer and talent
type Contract struct {
	ID         string `json:"id" gorm:"primaryKey"`
	ProjectID  string `json:"project_id" gorm:"index;not null"`
	EmployerID string `json:"employer_id" gorm:"index;not null"`
	TalentID   string `json:"talent_id" gorm:"index;not null"`

	// Contract details
	Title       string `json:"title"`
	Description string `json:"description"`

	// Terms
	Type        ProjectType `json:"type"`
	TotalAmount int64       `json:"total_amount"` // Total contract value in AIZC
	StartDate   time.Time   `json:"start_date"`
	EndDate     *time.Time  `json:"end_date,omitempty"`

	// Milestones
	Milestones []Milestone `json:"milestones,omitempty" gorm:"foreignKey:ContractID"`

	// Payment schedule
	PlatformFeeRate float64 `json:"platform_fee_rate"` // e.g., 0.1 for 10%

	// Status
	Status      ContractStatus `json:"status"`

	// Signatures
	EmployerSignedAt *time.Time `json:"employer_signed_at,omitempty"`
	TalentSignedAt   *time.Time `json:"talent_signed_at,omitempty"`

	// Cancellation
	CancelledAt  *time.Time `json:"cancelled_at,omitempty"`
	CancelReason string     `json:"cancel_reason,omitempty"`

	// Completion
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Contract
func (Contract) TableName() string {
	return "contracts"
}

// IsFullySigned checks if both parties have signed
func (c *Contract) IsFullySigned() bool {
	return c.EmployerSignedAt != nil && c.TalentSignedAt != nil
}

// CalculatePlatformFee calculates the platform fee
func (c *Contract) CalculatePlatformFee() int64 {
	return int64(float64(c.TotalAmount) * c.PlatformFeeRate)
}

// CalculateTalentPayout calculates the talent's payout after platform fee
func (c *Contract) CalculateTalentPayout() int64 {
	return c.TotalAmount - c.CalculatePlatformFee()
}

// GetTotalPaidAmount returns the total amount paid so far
func (c *Contract) GetTotalPaidAmount() int64 {
	var total int64
	for _, m := range c.Milestones {
		if m.IsPaid() {
			total += m.Amount
		}
	}
	return total
}

// GetRemainingAmount returns the remaining amount to be paid
func (c *Contract) GetRemainingAmount() int64 {
	return c.TotalAmount - c.GetTotalPaidAmount()
}
