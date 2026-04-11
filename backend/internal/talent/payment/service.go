// Package payment provides payment-related services for the talent module
package payment

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"gaas-platform/backend/internal/talent/types"
)

// Service provides payment-related business logic
type Service struct {
	db              *gorm.DB
	logger          *slog.Logger
	overdueDetector *OverdueDetector
}

// NewService creates a new payment service
func NewService(db *gorm.DB, logger *slog.Logger) *Service {
	return &Service{
		db:              db,
		logger:          logger,
		overdueDetector: NewOverdueDetector(db, logger),
	}
}

// ProcessPayment processes a payment for a hire
func (s *Service) ProcessPayment(ctx context.Context, hireID uint64, amount int64, token string) error {
	// Get hire record
	var hire types.Hire
	if err := s.db.WithContext(ctx).First(&hire, hireID).Error; err != nil {
		return fmt.Errorf("failed to find hire: %w", err)
	}

	// Create payment record
	payment := &types.Payment{
		ID:        generateID(),
		UserID:    hire.UserID,
		Amount:    amount,
		Token:     token,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(payment).Error; err != nil {
		return fmt.Errorf("failed to create payment record: %w", err)
	}

	// In production, this would call the blockchain to transfer tokens
	// For now, simulate the transfer
	s.logger.Info("processing payment", "hire_id", hireID, "amount", amount, "token", token)

	// Update payment status to completed
	payment.Status = "completed"
	payment.TxHash = generateTxHash()
	if err := s.db.WithContext(ctx).Save(payment).Error; err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// Update hire next payment date
	hire.NextPayment = hire.NextPayment.AddDate(0, 0, 30) // Monthly payments
	hire.PaymentStatus = "pending"
	if err := s.db.WithContext(ctx).Save(&hire).Error; err != nil {
		return fmt.Errorf("failed to update hire: %w", err)
	}

	// Check if there's an overdue record to resolve
	var overdueRecord OverdueRecord
	err := s.db.WithContext(ctx).
		Where("hire_id = ? AND status IN ?", hireID, []OverdueStatus{OverdueStatusOverdue, OverdueStatusCollecting}).
		First(&overdueRecord).Error
	if err == nil {
		// Resolve the overdue record
		if err := s.overdueDetector.ResolveOverdue(ctx, overdueRecord.ID, "payment", amount, "Payment received"); err != nil {
			s.logger.Error("failed to resolve overdue record", "record_id", overdueRecord.ID, "error", err)
		}
	}

	s.logger.Info("payment processed successfully", "payment_id", payment.ID, "hire_id", hireID)
	return nil
}

// GetPaymentHistory gets payment history for a talent
func (s *Service) GetPaymentHistory(ctx context.Context, talentID string) ([]*types.Payment, error) {
	var payments []*types.Payment
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", talentID).
		Order("created_at DESC").
		Find(&payments).Error; err != nil {
		return nil, fmt.Errorf("failed to get payment history: %w", err)
	}
	return payments, nil
}

// GetPendingPayments gets all pending payments
func (s *Service) GetPendingPayments(ctx context.Context) ([]types.Hire, error) {
	var hires []types.Hire
	if err := s.db.WithContext(ctx).
		Where("payment_status = ?", "pending").
		Where("next_payment <= ?", time.Now()).
		Find(&hires).Error; err != nil {
		return nil, fmt.Errorf("failed to get pending payments: %w", err)
	}
	return hires, nil
}

// RunOverdueDetection runs the overdue detection process
func (s *Service) RunOverdueDetection(ctx context.Context) error {
	return s.overdueDetector.DetectOverduePayments(ctx)
}

// GetOverdueStats gets overdue payment statistics
func (s *Service) GetOverdueStats(ctx context.Context) (*OverdueStats, error) {
	return s.overdueDetector.GetOverdueStats(ctx)
}

// GetEmployerOverdueRecords gets overdue records for an employer
func (s *Service) GetEmployerOverdueRecords(ctx context.Context, employerID string) ([]OverdueRecord, error) {
	return s.overdueDetector.GetOverdueRecords(ctx, employerID, "")
}

// ResolveOverdue resolves an overdue payment
func (s *Service) ResolveOverdue(ctx context.Context, recordID string, resolutionType string, amount int64, notes string) error {
	return s.overdueDetector.ResolveOverdue(ctx, recordID, resolutionType, amount, notes)
}

// EscrowService handles escrow payments
type EscrowService struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewEscrowService creates a new escrow service
func NewEscrowService(db *gorm.DB, logger *slog.Logger) *EscrowService {
	return &EscrowService{
		db:     db,
		logger: logger,
	}
}

// Escrow represents an escrow payment
type Escrow struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	ContractID string    `json:"contract_id" gorm:"index;not null"`
	MilestoneID string   `json:"milestone_id" gorm:"index"`
	EmployerID string    `json:"employer_id" gorm:"index;not null"`
	TalentID   string    `json:"talent_id" gorm:"index;not null"`
	Amount     int64     `json:"amount" gorm:"not null"`
	Token      string    `json:"token" gorm:"default:'AIZC'"`
	Status     string    `json:"status" gorm:"default:'held'"` // held, released, refunded
	CreatedAt  time.Time `json:"created_at"`
	ReleasedAt *time.Time `json:"released_at,omitempty"`
}

// TableName returns the table name for Escrow
func (Escrow) TableName() string {
	return "talent_escrows"
}

// CreateEscrow creates a new escrow payment
func (s *EscrowService) CreateEscrow(ctx context.Context, contractID, employerID, talentID string, amount int64) (*Escrow, error) {
	escrow := &Escrow{
		ID:         generateID(),
		ContractID: contractID,
		EmployerID: employerID,
		TalentID:   talentID,
		Amount:     amount,
		Token:      "AIZC",
		Status:     "held",
		CreatedAt:  time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(escrow).Error; err != nil {
		return nil, fmt.Errorf("failed to create escrow: %w", err)
	}

	s.logger.Info("escrow created", "escrow_id", escrow.ID, "amount", amount)
	return escrow, nil
}

// ReleaseEscrow releases funds from escrow to talent
func (s *EscrowService) ReleaseEscrow(ctx context.Context, escrowID string) error {
	var escrow Escrow
	if err := s.db.WithContext(ctx).First(&escrow, "id = ?", escrowID).Error; err != nil {
		return fmt.Errorf("failed to find escrow: %w", err)
	}

	if escrow.Status != "held" {
		return fmt.Errorf("escrow is not in held status")
	}

	now := time.Now()
	escrow.Status = "released"
	escrow.ReleasedAt = &now

	if err := s.db.WithContext(ctx).Save(&escrow).Error; err != nil {
		return fmt.Errorf("failed to update escrow: %w", err)
	}

	// Create payment record for the talent
	payment := &types.Payment{
		ID:        generateID(),
		UserID:    escrow.TalentID,
		Amount:    escrow.Amount,
		Token:     escrow.Token,
		Status:    "completed",
		TxHash:    generateTxHash(),
		CreatedAt: time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(payment).Error; err != nil {
		s.logger.Error("failed to create payment record", "error", err)
	}

	s.logger.Info("escrow released", "escrow_id", escrowID, "amount", escrow.Amount)
	return nil
}

// RefundEscrow refunds escrow to employer
func (s *EscrowService) RefundEscrow(ctx context.Context, escrowID string) error {
	var escrow Escrow
	if err := s.db.WithContext(ctx).First(&escrow, "id = ?", escrowID).Error; err != nil {
		return fmt.Errorf("failed to find escrow: %w", err)
	}

	if escrow.Status != "held" {
		return fmt.Errorf("escrow is not in held status")
	}

	now := time.Now()
	escrow.Status = "refunded"
	escrow.ReleasedAt = &now

	if err := s.db.WithContext(ctx).Save(&escrow).Error; err != nil {
		return fmt.Errorf("failed to update escrow: %w", err)
	}

	s.logger.Info("escrow refunded", "escrow_id", escrowID, "amount", escrow.Amount)
	return nil
}

// GetEscrowByContract gets escrow by contract ID
func (s *EscrowService) GetEscrowByContract(ctx context.Context, contractID string) (*Escrow, error) {
	var escrow Escrow
	if err := s.db.WithContext(ctx).First(&escrow, "contract_id = ?", contractID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &escrow, nil
}

// generateTxHash generates a mock transaction hash
func generateTxHash() string {
	return "0x" + randomString(64)
}
