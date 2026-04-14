// Package dispute provides dispute resolution functionality for talent contracts
package dispute

import (
	"time"
)

// DisputeStatus represents the status of a dispute
type DisputeStatus string

const (
	DisputeStatusOpen       DisputeStatus = "open"       // Dispute opened
	DisputeStatusUnderReview DisputeStatus = "under_review" // Under arbitrator review
	DisputeStatusMediation  DisputeStatus = "mediation"  // In mediation
	DisputeStatusResolved   DisputeStatus = "resolved"   // Resolved
	DisputeStatusAppealed   DisputeStatus = "appealed"   // Appealed
	DisputeStatusClosed     DisputeStatus = "closed"     // Closed
)

// DisputeType represents the type of dispute
type DisputeType string

const (
	DisputeTypePayment     DisputeType = "payment"     // Payment related
	DisputeTypeQuality     DisputeType = "quality"     // Work quality
	DisputeTypeScope       DisputeType = "scope"       // Scope disagreement
	DisputeTypeTimeline    DisputeType = "timeline"    // Timeline issues
	DisputeTypeCommunication DisputeType = "communication" // Communication issues
	DisputeTypeOther       DisputeType = "other"       // Other
)

// DisputePriority represents the priority of a dispute
type DisputePriority string

const (
	DisputePriorityLow    DisputePriority = "low"
	DisputePriorityMedium DisputePriority = "medium"
	DisputePriorityHigh   DisputePriority = "high"
	DisputePriorityUrgent DisputePriority = "urgent"
)

// ResolutionType represents how a dispute was resolved
type ResolutionType string

const (
	ResolutionTypeArbitration ResolutionType = "arbitration" // Arbitrator decision
	ResolutionTypeMediation   ResolutionType = "mediation"   // Mediated agreement
	ResolutionTypeMutual      ResolutionType = "mutual"      // Mutual agreement
	ResolutionTypeWithdrawn   ResolutionType = "withdrawn"   // Withdrawn by initiator
)

// Dispute represents a contract dispute between employer and talent
type Dispute struct {
	ID          string `json:"id" gorm:"primaryKey"`
	ContractID  string `json:"contract_id" gorm:"index;not null"`
	ProjectID   string `json:"project_id" gorm:"index;not null"`

	// Parties
	InitiatorID string `json:"initiator_id" gorm:"index;not null"` // Who opened the dispute
	ResponderID string `json:"responder_id" gorm:"index;not null"` // The other party

	// Details
	Type        DisputeType     `json:"type"`
	Priority    DisputePriority `json:"priority"`
	Title       string          `json:"title"`
	Description string          `json:"description" gorm:"type:text"`
	Amount      int64           `json:"amount,omitempty"` // Amount in dispute (if payment related)

	// Status
	Status      DisputeStatus `json:"status"`

	// Timeline
	OpenedAt    time.Time  `json:"opened_at"`
	ReviewStartedAt *time.Time `json:"review_started_at,omitempty"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
	ClosedAt    *time.Time `json:"closed_at,omitempty"`

	// Resolution
	ResolutionType   ResolutionType `json:"resolution_type,omitempty"`
	ResolutionNotes  string         `json:"resolution_notes,omitempty" gorm:"type:text"`
	ResolutionAmount int64          `json:"resolution_amount,omitempty"` // Amount awarded (if applicable)
	WinnerID         string         `json:"winner_id,omitempty"`         // Winner of dispute (if applicable)

	// Arbitrator
	ArbitratorID     string     `json:"arbitrator_id,omitempty" gorm:"index"`
	ArbitratorAssignedAt *time.Time `json:"arbitrator_assigned_at,omitempty"`

	// Escalation
	EscalationReason string `json:"escalation_reason,omitempty"`
	EscalatedAt      *time.Time `json:"escalated_at,omitempty"`

	// Related records
	Evidence     []DisputeEvidence `json:"evidence,omitempty" gorm:"foreignKey:DisputeID"`
	Messages     []DisputeMessage  `json:"messages,omitempty" gorm:"foreignKey:DisputeID"`
	Mediation    *MediationSession `json:"mediation,omitempty" gorm:"foreignKey:DisputeID"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Dispute
func (Dispute) TableName() string {
	return "talent_disputes"
}

// IsActive checks if the dispute is active
func (d *Dispute) IsActive() bool {
	return d.Status == DisputeStatusOpen ||
		d.Status == DisputeStatusUnderReview ||
		d.Status == DisputeStatusMediation
}

// CanRespond checks if the responder can still respond
func (d *Dispute) CanRespond() bool {
	return d.Status == DisputeStatusOpen || d.Status == DisputeStatusUnderReview
}

// EvidenceStatus represents the status of evidence
type EvidenceStatus string

const (
	EvidenceStatusPending  EvidenceStatus = "pending"
	EvidenceStatusAccepted EvidenceStatus = "accepted"
	EvidenceStatusRejected EvidenceStatus = "rejected"
)

// DisputeEvidence represents evidence submitted for a dispute
type DisputeEvidence struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	DisputeID  string    `json:"dispute_id" gorm:"index;not null"`
	SubmitterID string   `json:"submitter_id" gorm:"index;not null"`

	// Evidence details
	Type        string `json:"type"` // document, screenshot, contract, message, etc.
	Title       string `json:"title"`
	Description string `json:"description" gorm:"type:text"`
	URL         string `json:"url"`
	FileHash    string `json:"file_hash"` // Blockchain hash for verification

	// Verification
	Status      EvidenceStatus `json:"status"`
	ReviewedBy  string         `json:"reviewed_by,omitempty"`
	ReviewNotes string         `json:"review_notes,omitempty"`
	ReviewedAt  *time.Time     `json:"reviewed_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for DisputeEvidence
func (DisputeEvidence) TableName() string {
	return "talent_dispute_evidence"
}

// DisputeMessage represents a message in a dispute thread
type DisputeMessage struct {
	ID        string `json:"id" gorm:"primaryKey"`
	DisputeID string `json:"dispute_id" gorm:"index;not null"`
	SenderID  string `json:"sender_id" gorm:"index;not null"`

	// Message
	Content   string `json:"content" gorm:"type:text"`
	IsPrivate bool   `json:"is_private" gorm:"default:false"` // Private message to arbitrator

	// Attachments
	Attachments []MessageAttachment `json:"attachments,omitempty" gorm:"foreignKey:MessageID"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for DisputeMessage
func (DisputeMessage) TableName() string {
	return "talent_dispute_messages"
}

// MessageAttachment represents an attachment to a dispute message
type MessageAttachment struct {
	ID        string `json:"id" gorm:"primaryKey"`
	MessageID string `json:"message_id" gorm:"index;not null"`
	URL       string `json:"url"`
	FileName  string `json:"file_name"`
	FileType  string `json:"file_type"`
	FileSize  int64  `json:"file_size"`
}

// TableName returns the table name for MessageAttachment
func (MessageAttachment) TableName() string {
	return "talent_message_attachments"
}

// MediationStatus represents the status of mediation
type MediationStatus string

const (
	MediationStatusScheduled MediationStatus = "scheduled"
	MediationStatusInProgress MediationStatus = "in_progress"
	MediationStatusSuccessful MediationStatus = "successful"
	MediationStatusFailed    MediationStatus = "failed"
	MediationStatusCancelled MediationStatus = "cancelled"
)

// MediationSession represents a mediation session
type MediationSession struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	DisputeID  string    `json:"dispute_id" gorm:"uniqueIndex;not null"`
	MediatorID string    `json:"mediator_id" gorm:"index;not null"`

	// Scheduling
	ScheduledAt time.Time  `json:"scheduled_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`

	// Status
	Status      MediationStatus `json:"status"`

	// Outcome
	Outcome     string     `json:"outcome,omitempty"` // agreement, no_agreement, cancelled
	AgreementTerms string  `json:"agreement_terms,omitempty" gorm:"type:text"`
	AgreementSignedByInitiator bool `json:"agreement_signed_by_initiator" gorm:"default:false"`
	AgreementSignedByResponder bool `json:"agreement_signed_by_responder" gorm:"default:false"`

	// Notes
	MediatorNotes string `json:"mediator_notes,omitempty" gorm:"type:text"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for MediationSession
func (MediationSession) TableName() string {
	return "talent_mediation_sessions"
}

// IsCompleted checks if mediation is completed
func (m *MediationSession) IsCompleted() bool {
	return m.Status == MediationStatusSuccessful ||
		m.Status == MediationStatusFailed ||
		m.Status == MediationStatusCancelled
}

// Arbitrator represents a dispute arbitrator/mediator
type Arbitrator struct {
	ID     string `json:"id" gorm:"primaryKey"`
	UserID string `json:"user_id" gorm:"uniqueIndex;not null"`

	// Profile
	Name        string   `json:"name"`
	Bio         string   `json:"bio" gorm:"type:text"`
	Specialties []string `json:"specialties" gorm:"serializer:json"`

	// Stats
	TotalCases    int `json:"total_cases" gorm:"default:0"`
	ResolvedCases int `json:"resolved_cases" gorm:"default:0"`
	Rating        float64 `json:"rating" gorm:"default:0"`

	// Availability
	IsActive    bool `json:"is_active" gorm:"default:true"`
	CurrentLoad int  `json:"current_load" gorm:"default:0"`

	// Fees
	BaseFee     int64 `json:"base_fee"`     // Base fee in AIZC
	PercentFee  float64 `json:"percent_fee"` // Percentage of disputed amount

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Arbitrator
func (Arbitrator) TableName() string {
	return "talent_arbitrators"
}

// CalculateFee calculates the arbitrator fee for a dispute
func (a *Arbitrator) CalculateFee(disputedAmount int64) int64 {
	fee := a.BaseFee
	if disputedAmount > 0 && a.PercentFee > 0 {
		fee += int64(float64(disputedAmount) * a.PercentFee / 100)
	}
	return fee
}

// DisputeStats represents statistics for disputes
type DisputeStats struct {
	TotalDisputes      int64 `json:"total_disputes"`
	OpenDisputes       int64 `json:"open_disputes"`
	UnderReviewDisputes int64 `json:"under_review_disputes"`
	MediationDisputes  int64 `json:"mediation_disputes"`
	ResolvedDisputes   int64 `json:"resolved_disputes"`
	AverageResolutionTime float64 `json:"average_resolution_time"` // In hours
	SuccessRate        float64 `json:"success_rate"` // Percentage resolved in favor of initiator
}
