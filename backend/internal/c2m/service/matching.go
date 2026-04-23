package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"gaas-platform/backend/internal/c2m/matching"
	"gaas-platform/backend/internal/c2m/types"
)

// FindMatchesRequest requests matching capacities for a demand.
type FindMatchesRequest struct {
	DemandID uuid.UUID `json:"demand_id"`
	TopN     int       `json:"top_n"`
}

// FindMatchesResponse returns matching results.
type FindMatchesResponse struct {
	DemandID    uuid.UUID           `json:"demand_id"`
	Matches     []matching.MatchScore `json:"matches"`
	TotalFound  int                   `json:"total_found"`
}

// AutoMatchRequest requests automatic matching for a demand.
type AutoMatchRequest struct {
	DemandID uuid.UUID `json:"demand_id"`
}

// AutoMatchResponse returns the auto-created match.
type AutoMatchResponse struct {
	DemandID uuid.UUID               `json:"demand_id"`
	Match    *types.SupplyDemandMatch `json:"match,omitempty"`
	Success  bool                     `json:"success"`
	Reason   string                   `json:"reason"`
}

// FindMatches finds the best matching capacities for a demand.
func (s *c2mService) FindMatches(ctx context.Context, demandID uuid.UUID, topN int) (*FindMatchesResponse, error) {
	matcher := matching.NewSmartMatcher(s.repo)
	scores, err := matcher.FindMatches(ctx, demandID, topN)
	if err != nil {
		return nil, fmt.Errorf("find matches: %w", err)
	}

	return &FindMatchesResponse{
		DemandID:   demandID,
		Matches:    scores,
		TotalFound: len(scores),
	}, nil
}

// AutoMatch automatically creates a match for a demand.
func (s *c2mService) AutoMatch(ctx context.Context, demandID uuid.UUID) (*AutoMatchResponse, error) {
	matcher := matching.NewSmartMatcher(s.repo)

	// Get demand for consumer agent ID
	demand, err := s.repo.GetDemandByID(ctx, demandID)
	if err != nil {
		return nil, fmt.Errorf("get demand: %w", err)
	}

	match, err := matcher.AutoMatch(ctx, demandID)
	if err != nil {
		return nil, fmt.Errorf("auto match: %w", err)
	}

	if match == nil {
		return &AutoMatchResponse{
			DemandID: demandID,
			Success:  false,
			Reason:   "no suitable capacity found",
		}, nil
	}

	// Fill in consumer agent ID
	match.ConsumerAgentID = demand.ConsumerAgentID

	// Save the match
	if err := s.repo.CreateMatch(ctx, match); err != nil {
		return nil, fmt.Errorf("create match: %w", err)
	}

	// Update demand status to matching
	if demand.Status == types.DemandStatusPending {
		if err := s.repo.UpdateDemandStatus(ctx, demand.ID, types.DemandStatusMatching); err != nil {
			return nil, fmt.Errorf("update demand status: %w", err)
		}
	}

	return &AutoMatchResponse{
		DemandID: demandID,
		Match:    match,
		Success:  true,
		Reason:   "auto-matched successfully",
	}, nil
}
