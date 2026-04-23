package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/c2m/types"
)

// C2MRepository defines database operations for C2M supply-demand matching.
type C2MRepository interface {
	// Demand operations
	CreateDemand(ctx context.Context, demand *types.DemandSignal) error
	GetDemandByID(ctx context.Context, id uuid.UUID) (*types.DemandSignal, error)
	ListDemands(ctx context.Context, filter DemandFilter) ([]types.DemandSignal, error)
	UpdateDemandStatus(ctx context.Context, id uuid.UUID, status uint8) error
	UpdateDemandFactoryMatch(ctx context.Context, id uuid.UUID, factoryAgentID, escrowID uint64) error

	// Capacity operations
	CreateCapacity(ctx context.Context, capacity *types.CapacityOffer) error
	GetCapacityByID(ctx context.Context, id uuid.UUID) (*types.CapacityOffer, error)
	ListCapacities(ctx context.Context, filter CapacityFilter) ([]types.CapacityOffer, error)
	UpdateCapacity(ctx context.Context, capacity *types.CapacityOffer) error

	// Match operations
	CreateMatch(ctx context.Context, match *types.SupplyDemandMatch) error
	GetMatchByID(ctx context.Context, id uuid.UUID) (*types.SupplyDemandMatch, error)
	UpdateMatchStatus(ctx context.Context, id uuid.UUID, status uint8, negotiatedPrice uint64, negotiatedDeliveryDate time.Time) error
	ConfirmMatch(ctx context.Context, id uuid.UUID, confirmedAt time.Time) error

	// Order operations
	CreateOrder(ctx context.Context, order *types.C2MOrder) error
	GetOrderByID(ctx context.Context, id uuid.UUID) (*types.C2MOrder, error)
	UpdateOrderStatus(ctx context.Context, id uuid.UUID, status uint8) error
	UpdateOrderEscrow(ctx context.Context, id uuid.UUID, escrowID uint64, status uint8) error
	CompleteOrder(ctx context.Context, id uuid.UUID, rating uint8, review string, completedAt time.Time) error

	// Milestone operations
	CreateMilestones(ctx context.Context, milestones []types.ProductionMilestone) error
	GetMilestonesByOrderID(ctx context.Context, orderID uuid.UUID) ([]types.ProductionMilestone, error)
	CompleteMilestone(ctx context.Context, id uuid.UUID, proofHash []byte, completedAt time.Time) error
	UpdateMilestoneStatus(ctx context.Context, id uuid.UUID, status uint8) error
}

// DemandFilter filters for listing demands.
type DemandFilter struct {
	Category        string
	ConsumerAgentID uint64
	Status          *uint8
	Limit           int
	Offset          int
}

// CapacityFilter filters for listing capacities.
type CapacityFilter struct {
	Category       string
	FactoryAgentID uint64
	IsActive       *bool
	Limit          int
	Offset         int
}

// c2mRepo implements C2MRepository using GORM.
type c2mRepo struct {
	db *gorm.DB
}

// NewC2MRepository creates a new C2M repository.
func NewC2MRepository(db *gorm.DB) C2MRepository {
	return &c2mRepo{db: db}
}

// Migrate auto-migrates C2M tables.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&types.DemandSignal{},
		&types.CapacityOffer{},
		&types.SupplyDemandMatch{},
		&types.C2MOrder{},
		&types.ProductionMilestone{},
	)
}

// CreateDemand inserts a new demand signal.
func (r *c2mRepo) CreateDemand(ctx context.Context, demand *types.DemandSignal) error {
	return r.db.WithContext(ctx).Create(demand).Error
}

// GetDemandByID retrieves a demand by its UUID.
func (r *c2mRepo) GetDemandByID(ctx context.Context, id uuid.UUID) (*types.DemandSignal, error) {
	var d types.DemandSignal
	if err := r.db.WithContext(ctx).First(&d, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// ListDemands queries demands with optional filters.
func (r *c2mRepo) ListDemands(ctx context.Context, filter DemandFilter) ([]types.DemandSignal, error) {
	var demands []types.DemandSignal
	q := r.db.WithContext(ctx).Model(&types.DemandSignal{})
	if filter.Category != "" {
		q = q.Where("category = ?", filter.Category)
	}
	if filter.ConsumerAgentID != 0 {
		q = q.Where("consumer_agent_id = ?", filter.ConsumerAgentID)
	}
	if filter.Status != nil {
		q = q.Where("status = ?", *filter.Status)
	}
	if filter.Limit > 0 {
		q = q.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		q = q.Offset(filter.Offset)
	}
	if err := q.Order("created_at DESC").Find(&demands).Error; err != nil {
		return nil, err
	}
	return demands, nil
}

// UpdateDemandStatus updates the status of a demand.
func (r *c2mRepo) UpdateDemandStatus(ctx context.Context, id uuid.UUID, status uint8) error {
	return r.db.WithContext(ctx).Model(&types.DemandSignal{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateDemandFactoryMatch updates matched factory and escrow for a demand.
func (r *c2mRepo) UpdateDemandFactoryMatch(ctx context.Context, id uuid.UUID, factoryAgentID, escrowID uint64) error {
	return r.db.WithContext(ctx).Model(&types.DemandSignal{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"matched_factory_agent_id": factoryAgentID,
			"escrow_id":                escrowID,
		}).Error
}

// CreateCapacity inserts a new capacity offer.
func (r *c2mRepo) CreateCapacity(ctx context.Context, capacity *types.CapacityOffer) error {
	return r.db.WithContext(ctx).Create(capacity).Error
}

// GetCapacityByID retrieves a capacity by its UUID.
func (r *c2mRepo) GetCapacityByID(ctx context.Context, id uuid.UUID) (*types.CapacityOffer, error) {
	var c types.CapacityOffer
	if err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// ListCapacities queries capacity offers with optional filters.
func (r *c2mRepo) ListCapacities(ctx context.Context, filter CapacityFilter) ([]types.CapacityOffer, error) {
	var capacities []types.CapacityOffer
	q := r.db.WithContext(ctx).Model(&types.CapacityOffer{})
	if filter.Category != "" {
		q = q.Where("category = ?", filter.Category)
	}
	if filter.FactoryAgentID != 0 {
		q = q.Where("factory_agent_id = ?", filter.FactoryAgentID)
	}
	if filter.IsActive != nil {
		q = q.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Limit > 0 {
		q = q.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		q = q.Offset(filter.Offset)
	}
	if err := q.Order("created_at DESC").Find(&capacities).Error; err != nil {
		return nil, err
	}
	return capacities, nil
}

// UpdateCapacity updates an existing capacity offer.
func (r *c2mRepo) UpdateCapacity(ctx context.Context, capacity *types.CapacityOffer) error {
	return r.db.WithContext(ctx).Save(capacity).Error
}

// CreateMatch inserts a new supply-demand match record.
func (r *c2mRepo) CreateMatch(ctx context.Context, match *types.SupplyDemandMatch) error {
	return r.db.WithContext(ctx).Create(match).Error
}

// GetMatchByID retrieves a match by its UUID.
func (r *c2mRepo) GetMatchByID(ctx context.Context, id uuid.UUID) (*types.SupplyDemandMatch, error) {
	var m types.SupplyDemandMatch
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// UpdateMatchStatus updates negotiation fields and status.
func (r *c2mRepo) UpdateMatchStatus(ctx context.Context, id uuid.UUID, status uint8, negotiatedPrice uint64, negotiatedDeliveryDate time.Time) error {
	updates := map[string]interface{}{
		"status":                   status,
		"negotiated_price":         negotiatedPrice,
		"negotiated_delivery_date": negotiatedDeliveryDate,
		"negotiated_at":            time.Now(),
	}
	return r.db.WithContext(ctx).Model(&types.SupplyDemandMatch{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// ConfirmMatch marks a match as accepted and sets confirmed_at.
func (r *c2mRepo) ConfirmMatch(ctx context.Context, id uuid.UUID, confirmedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&types.SupplyDemandMatch{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       types.MatchStatusAccepted,
			"confirmed_at": confirmedAt,
		}).Error
}

// CreateOrder inserts a new C2M order along with its milestones.
func (r *c2mRepo) CreateOrder(ctx context.Context, order *types.C2MOrder) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return fmt.Errorf("create order: %w", err)
		}
		for i := range order.Milestones {
			order.Milestones[i].OrderID = order.ID
		}
		if len(order.Milestones) > 0 {
			if err := tx.CreateInBatches(order.Milestones, 50).Error; err != nil {
				return fmt.Errorf("create milestones: %w", err)
			}
		}
		return nil
	})
}

// GetOrderByID retrieves an order by its UUID, preloading milestones.
func (r *c2mRepo) GetOrderByID(ctx context.Context, id uuid.UUID) (*types.C2MOrder, error) {
	var o types.C2MOrder
	if err := r.db.WithContext(ctx).Preload("Milestones").First(&o, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

// UpdateOrderStatus updates the status of an order.
func (r *c2mRepo) UpdateOrderStatus(ctx context.Context, id uuid.UUID, status uint8) error {
	return r.db.WithContext(ctx).Model(&types.C2MOrder{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateOrderEscrow sets escrow_id and transitions to producing status.
func (r *c2mRepo) UpdateOrderEscrow(ctx context.Context, id uuid.UUID, escrowID uint64, status uint8) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.C2MOrder{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"escrow_id":               escrowID,
			"status":                  status,
			"production_started_at":   now,
		}).Error
}

// CompleteOrder finalizes an order with rating and review.
func (r *c2mRepo) CompleteOrder(ctx context.Context, id uuid.UUID, rating uint8, review string, completedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&types.C2MOrder{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       types.DemandStatusCompleted,
			"rating":       rating,
			"review":       review,
			"completed_at": completedAt,
		}).Error
}

// CreateMilestones inserts production milestones.
func (r *c2mRepo) CreateMilestones(ctx context.Context, milestones []types.ProductionMilestone) error {
	if len(milestones) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(milestones, 50).Error
}

// GetMilestonesByOrderID lists milestones for an order.
func (r *c2mRepo) GetMilestonesByOrderID(ctx context.Context, orderID uuid.UUID) ([]types.ProductionMilestone, error) {
	var ms []types.ProductionMilestone
	if err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Order("created_at ASC").Find(&ms).Error; err != nil {
		return nil, err
	}
	return ms, nil
}

// CompleteMilestone marks a milestone completed with proof.
func (r *c2mRepo) CompleteMilestone(ctx context.Context, id uuid.UUID, proofHash []byte, completedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&types.ProductionMilestone{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        types.MilestoneStatusCompleted,
			"proof_hash":    proofHash,
			"completed_at":  completedAt,
		}).Error
}

// UpdateMilestoneStatus updates a milestone status.
func (r *c2mRepo) UpdateMilestoneStatus(ctx context.Context, id uuid.UUID, status uint8) error {
	return r.db.WithContext(ctx).Model(&types.ProductionMilestone{}).
		Where("id = ?", id).
		Update("status", status).Error
}
