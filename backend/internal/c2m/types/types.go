package types

import (
	"time"

	"github.com/google/uuid"
)

// Status constants aligned with SupplyDemandMatching.move
const (
	// DemandStatus
	DemandStatusPending     uint8 = 0
	DemandStatusMatching    uint8 = 1
	DemandStatusNegotiating uint8 = 2
	DemandStatusConfirmed   uint8 = 3
	DemandStatusProducing   uint8 = 4
	DemandStatusCompleted   uint8 = 5
	DemandStatusCancelled   uint8 = 6

	// MatchStatus
	MatchStatusProposed    uint8 = 0
	MatchStatusNegotiating uint8 = 1
	MatchStatusAccepted    uint8 = 2
	MatchStatusRejected    uint8 = 3
	MatchStatusExpired     uint8 = 4

	// MilestoneStatus
	MilestoneStatusPending    uint8 = 0
	MilestoneStatusInProgress uint8 = 1
	MilestoneStatusCompleted  uint8 = 2
	MilestoneStatusDisputed   uint8 = 3
)

// DemandSignal represents a consumer demand posted by a Consumer AGENT.
// Aligned with SupplyDemandMatching.move::DemandSignal.
type DemandSignal struct {
	ID                     uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ConsumerAgentID        uint64    `json:"consumer_agent_id" gorm:"not null;index"`
	ConsumerAddr           string    `json:"consumer_addr" gorm:"type:varchar(66);not null"`
	FederatedTaskID        uint64    `json:"federated_task_id" gorm:"not null;index"`
	Category               string    `json:"category" gorm:"type:varchar(255);not null;index"`
	Description            string    `json:"description" gorm:"type:text;not null"`
	Specifications         []byte    `json:"specifications" gorm:"type:bytea"`
	EstimatedAmount        uint64    `json:"estimated_amount" gorm:"not null"`
	Deadline               time.Time `json:"deadline" gorm:"not null"`
	Status                 uint8     `json:"status" gorm:"not null;default:0;index"`
	MatchedFactoryAgentID  uint64    `json:"matched_factory_agent_id" gorm:"default:0;index"`
	EscrowID               uint64    `json:"escrow_id" gorm:"default:0"`
	CreatedAt              time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt              time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// CapacityOffer represents a factory capacity published by a Factory AGENT.
// Aligned with SupplyDemandMatching.move::CapacityOffer.
type CapacityOffer struct {
	ID                  uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	FactoryAgentID      uint64    `json:"factory_agent_id" gorm:"not null;index"`
	FactoryAddr         string    `json:"factory_addr" gorm:"type:varchar(66);not null"`
	Category            string    `json:"category" gorm:"type:varchar(255);not null;index"`
	Capabilities        []string  `json:"capabilities" gorm:"type:text[]"`
	MinOrderAmount      uint64    `json:"min_order_amount" gorm:"not null"`
	MaxOrderAmount      uint64    `json:"max_order_amount" gorm:"not null"`
	LeadTimeDays        uint64    `json:"lead_time_days" gorm:"not null"`
	ReputationThreshold uint64    `json:"reputation_threshold" gorm:"not null"`
	IsActive            bool      `json:"is_active" gorm:"not null;default:true"`
	CreatedAt           time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// SupplyDemandMatch represents a proposed match between a demand and a capacity.
// Aligned with SupplyDemandMatching.move::SupplyDemandMatch.
type SupplyDemandMatch struct {
	ID                     uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DemandID               uuid.UUID `json:"demand_id" gorm:"type:uuid;not null;index"`
	CapacityID             uuid.UUID `json:"capacity_id" gorm:"type:uuid;not null;index"`
	ConsumerAgentID        uint64    `json:"consumer_agent_id" gorm:"not null"`
	FactoryAgentID         uint64    `json:"factory_agent_id" gorm:"not null"`
	ProposedPrice          uint64    `json:"proposed_price" gorm:"not null"`
	ProposedDeliveryDate   time.Time `json:"proposed_delivery_date" gorm:"not null"`
	NegotiatedPrice        uint64    `json:"negotiated_price" gorm:"not null"`
	NegotiatedDeliveryDate time.Time `json:"negotiated_delivery_date" gorm:"not null"`
	Status                 uint8     `json:"status" gorm:"not null;default:0;index"`
	CreatedAt              time.Time `json:"created_at" gorm:"autoCreateTime"`
	NegotiatedAt           *time.Time `json:"negotiated_at"`
	ConfirmedAt            *time.Time `json:"confirmed_at"`
	ExpiresAt              time.Time `json:"expires_at" gorm:"not null"`
}

// ProductionMilestone represents a milestone in a C2M order.
// Aligned with SupplyDemandMatching.move::ProductionMilestone.
type ProductionMilestone struct {
	ID                uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	OrderID           uuid.UUID `json:"order_id" gorm:"type:uuid;not null;index"`
	Name              string    `json:"name" gorm:"type:varchar(255);not null"`
	Description       string    `json:"description" gorm:"type:text"`
	PaymentPercentage uint64    `json:"payment_percentage" gorm:"not null"` // basis points (e.g., 2000 = 20%)
	Status            uint8     `json:"status" gorm:"not null;default:0;index"`
	DueDate           *time.Time `json:"due_date"`
	CompletedAt       *time.Time `json:"completed_at"`
	ProofHash         []byte    `json:"proof_hash" gorm:"type:bytea"`
	CreatedAt         time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// C2MOrder represents a confirmed order with milestone-based escrow.
// Aligned with SupplyDemandMatching.move::C2MOrder.
type C2MOrder struct {
	ID                    uuid.UUID             `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DemandID              uuid.UUID             `json:"demand_id" gorm:"type:uuid;not null;index"`
	MatchID               uuid.UUID             `json:"match_id" gorm:"type:uuid;not null"`
	ConsumerAgentID       uint64                `json:"consumer_agent_id" gorm:"not null"`
	FactoryAgentID        uint64                `json:"factory_agent_id" gorm:"not null"`
	ConsumerAddr          string                `json:"consumer_addr" gorm:"type:varchar(66);not null"`
	FactoryAddr           string                `json:"factory_addr" gorm:"type:varchar(66);not null"`
	TotalAmount           uint64                `json:"total_amount" gorm:"not null"`
	EscrowID              uint64                `json:"escrow_id" gorm:"default:0"`
	Status                uint8                 `json:"status" gorm:"not null;default:0;index"`
	Milestones            []ProductionMilestone `json:"milestones" gorm:"foreignKey:OrderID;references:ID"`
	CurrentMilestoneIndex uint64                `json:"current_milestone_index" gorm:"not null;default:0"`
	CreatedAt             time.Time             `json:"created_at" gorm:"autoCreateTime"`
	ProductionStartedAt   *time.Time             `json:"production_started_at"`
	CompletedAt           *time.Time             `json:"completed_at"`
	Rating                uint8                 `json:"rating" gorm:"default:0"`
	Review                string                `json:"review" gorm:"type:text"`
}

// DemandStatusText returns human-readable status text for a demand.
func DemandStatusText(status uint8) string {
	switch status {
	case DemandStatusPending:
		return "pending"
	case DemandStatusMatching:
		return "matching"
	case DemandStatusNegotiating:
		return "negotiating"
	case DemandStatusConfirmed:
		return "confirmed"
	case DemandStatusProducing:
		return "producing"
	case DemandStatusCompleted:
		return "completed"
	case DemandStatusCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

// MatchStatusText returns human-readable status text for a match.
func MatchStatusText(status uint8) string {
	switch status {
	case MatchStatusProposed:
		return "proposed"
	case MatchStatusNegotiating:
		return "negotiating"
	case MatchStatusAccepted:
		return "accepted"
	case MatchStatusRejected:
		return "rejected"
	case MatchStatusExpired:
		return "expired"
	default:
		return "unknown"
	}
}

// MilestoneStatusText returns human-readable status text for a milestone.
func MilestoneStatusText(status uint8) string {
	switch status {
	case MilestoneStatusPending:
		return "pending"
	case MilestoneStatusInProgress:
		return "in_progress"
	case MilestoneStatusCompleted:
		return "completed"
	case MilestoneStatusDisputed:
		return "disputed"
	default:
		return "unknown"
	}
}
