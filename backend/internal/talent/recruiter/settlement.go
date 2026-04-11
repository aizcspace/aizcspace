// Package recruiter provides recruiter-side functionality
package recruiter

import (
	"context"
	"time"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"
)

// SettlementService handles recruiter's settlement/payment logic
type SettlementService struct {
	repo *repository.Repository
}

// NewSettlementService creates a new settlement service
func NewSettlementService(repo *repository.Repository) *SettlementService {
	return &SettlementService{repo: repo}
}

// SettleContract settles payment for a completed contract
func (s *SettlementService) SettleContract(ctx context.Context, contractID string) error {
	contract, err := s.repo.Contract.GetByID(ctx, contractID)
	if err != nil {
		return err
	}

	// Update contract status to completed
	contract.Status = types.ContractStatusCompleted
	contract.CompletedAt = timePtr(time.Now())
	return s.repo.Contract.Update(ctx, contract)
}

// ProcessMilestonePayment processes payment for a milestone
func (s *SettlementService) ProcessMilestonePayment(ctx context.Context, milestoneID string) error {
	milestones, err := s.repo.Milestone.ListByContract(ctx, "")
	if err != nil {
		return err
	}

	for _, m := range milestones {
		if m.ID == milestoneID {
			m.Status = types.MilestoneStatusPaid
			return s.repo.Milestone.Update(ctx, m)
		}
	}
	return nil
}

// ListEmployerContracts lists all contracts for an employer
func (s *SettlementService) ListEmployerContracts(ctx context.Context, employerID string, offset, limit int) ([]*types.Contract, int64, error) {
	return s.repo.Contract.ListByEmployer(ctx, employerID, offset, limit)
}

// GetContractWithMilestones gets a contract with all milestones
func (s *SettlementService) GetContractWithMilestones(ctx context.Context, id string) (*types.Contract, error) {
	return s.repo.Contract.GetByID(ctx, id)
}

func timePtr(t time.Time) *time.Time {
	return &t
}
