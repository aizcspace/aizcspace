package matching

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"gaas-platform/backend/internal/c2m/repository"
	"gaas-platform/backend/internal/c2m/types"
)

// MatchScore represents the score and details of a capacity-demand match.
type MatchScore struct {
	CapacityID           uuid.UUID `json:"capacity_id"`
	FactoryAgentID       uint64    `json:"factory_agent_id"`
	Score                float64   `json:"score"`
	CategoryScore        float64   `json:"category_score"`
	AmountScore          float64   `json:"amount_score"`
	DeadlineScore        float64   `json:"deadline_score"`
	CapabilityScore      float64   `json:"capability_score"`
	ReputationScore      float64   `json:"reputation_score"`
	ProposedPrice        uint64    `json:"proposed_price"`
	ProposedDeliveryDate time.Time `json:"proposed_delivery_date"`
	MatchReason          string    `json:"match_reason"`
}

// SmartMatcher provides intelligent supply-demand matching.
type SmartMatcher interface {
	FindMatches(ctx context.Context, demandID uuid.UUID, topN int) ([]MatchScore, error)
	AutoMatch(ctx context.Context, demandID uuid.UUID) (*types.SupplyDemandMatch, error)
	ScoreMatch(demand *types.DemandSignal, capacity *types.CapacityOffer) MatchScore
}

type smartMatcher struct {
	repo repository.C2MRepository
}

// NewSmartMatcher creates a new SmartMatcher.
func NewSmartMatcher(repo repository.C2MRepository) SmartMatcher {
	return &smartMatcher{repo: repo}
}

// ScoreMatch calculates a match score between a demand and capacity.
// Score ranges from 0.0 to 100.0, higher is better.
func (m *smartMatcher) ScoreMatch(demand *types.DemandSignal, capacity *types.CapacityOffer) MatchScore {
	now := time.Now()
	score := MatchScore{
		CapacityID:     capacity.ID,
		FactoryAgentID: capacity.FactoryAgentID,
	}

	// 1. Category Match (weight: 30) - exact or partial category match
	score.CategoryScore = m.calculateCategoryScore(demand.Category, capacity.Category, capacity.Capabilities)

	// 2. Amount Compatibility (weight: 25) - demand amount within capacity range
	score.AmountScore = m.calculateAmountScore(demand.EstimatedAmount, capacity.MinOrderAmount, capacity.MaxOrderAmount)

	// 3. Deadline Feasibility (weight: 25) - can deliver before deadline
	score.DeadlineScore = m.calculateDeadlineScore(demand.Deadline, now, capacity.LeadTimeDays)

	// 4. Capability Match (weight: 10) - capabilities match demand description
	score.CapabilityScore = m.calculateCapabilityScore(demand.Description, capacity.Capabilities)

	// 5. Reputation (weight: 10) - factory reputation
	score.ReputationScore = m.calculateReputationScore(capacity.ReputationThreshold)

	// Weighted total score
	score.Score = score.CategoryScore*0.30 +
		score.AmountScore*0.25 +
		score.DeadlineScore*0.25 +
		score.CapabilityScore*0.10 +
		score.ReputationScore*0.10

	// Calculate proposed price and delivery date
	score.ProposedPrice = m.calculateProposedPrice(demand.EstimatedAmount, capacity.MinOrderAmount, capacity.MaxOrderAmount)
	score.ProposedDeliveryDate = now.Add(time.Duration(capacity.LeadTimeDays) * 24 * time.Hour)

	score.MatchReason = m.generateMatchReason(score, demand, capacity)

	return score
}

// calculateCategoryScore scores category compatibility (0-100).
func (m *smartMatcher) calculateCategoryScore(demandCat, capacityCat string, capabilities []string) float64 {
	demandLower := strings.ToLower(demandCat)
	capacityLower := strings.ToLower(capacityCat)

	// Exact match
	if demandLower == capacityLower {
		return 100.0
	}

	// Partial match - contains
	if strings.Contains(demandLower, capacityLower) || strings.Contains(capacityLower, demandLower) {
		return 80.0
	}

	// Check capabilities for category keywords
	for _, cap := range capabilities {
		capLower := strings.ToLower(cap)
		if strings.Contains(demandLower, capLower) || strings.Contains(capLower, demandLower) {
			return 60.0
		}
	}

	return 0.0
}

// calculateAmountScore scores amount compatibility (0-100).
func (m *smartMatcher) calculateAmountScore(demandAmount, minAmount, maxAmount uint64) float64 {
	if demandAmount < minAmount {
		// Below minimum - penalty based on how far below
		ratio := float64(demandAmount) / float64(minAmount)
		if ratio < 0.5 {
			return 0.0
		}
		return ratio * 50.0 // Max 50 if below minimum but close
	}

	if demandAmount > maxAmount {
		// Above maximum - penalty based on how far above
		ratio := float64(maxAmount) / float64(demandAmount)
		if ratio < 0.5 {
			return 0.0
		}
		return ratio * 50.0 // Max 50 if above maximum but close
	}

	// Within range - optimal is middle of range
	midpoint := float64(minAmount+maxAmount) / 2.0
	distance := math.Abs(float64(demandAmount) - midpoint)
	rangeSize := float64(maxAmount - minAmount)
	if rangeSize == 0 {
		return 100.0
	}

	// 100 at midpoint, decreasing towards edges
	score := 100.0 - (distance/rangeSize)*20.0
	if score < 70 {
		score = 70
	}
	return score
}

// calculateDeadlineScore scores deadline feasibility (0-100).
func (m *smartMatcher) calculateDeadlineScore(deadline, now time.Time, leadTimeDays uint64) float64 {
	availableTime := deadline.Sub(now)
	requiredTime := time.Duration(leadTimeDays) * 24 * time.Hour

	if availableTime <= 0 {
		return 0.0 // Already past deadline
	}

	if availableTime >= requiredTime {
		// Plenty of time - score based on buffer
		bufferRatio := float64(availableTime-requiredTime) / float64(requiredTime)
		if bufferRatio > 1.0 {
			return 100.0 // More than double the time needed
		}
		return 70.0 + bufferRatio*30.0 // 70-100 based on buffer
	}

	// Tight deadline - penalty based on how tight
	ratio := float64(availableTime) / float64(requiredTime)
	if ratio < 0.5 {
		return 0.0 // Less than half the time needed
	}
	return ratio * 60.0 // 30-60 for tight but possible
}

// calculateCapabilityScore scores capability match with demand description (0-100).
func (m *smartMatcher) calculateCapabilityScore(description string, capabilities []string) float64 {
	if len(capabilities) == 0 {
		return 50.0 // Neutral if no capabilities specified
	}

	descLower := strings.ToLower(description)
	matches := 0
	for _, cap := range capabilities {
		capLower := strings.ToLower(cap)
		if strings.Contains(descLower, capLower) || strings.Contains(capLower, descLower) {
			matches++
		}
	}

	if matches == 0 {
		return 30.0 // Low but not zero
	}

	// Score based on match ratio
	matchRatio := float64(matches) / float64(len(capabilities))
	return 50.0 + matchRatio*50.0 // 50-100 based on match ratio
}

// calculateReputationScore scores factory reputation (0-100).
func (m *smartMatcher) calculateReputationScore(reputationThreshold uint64) float64 {
	if reputationThreshold == 0 {
		return 50.0 // Neutral if no threshold set
	}
	// Higher threshold = higher reputation requirement = better factory
	if reputationThreshold >= 90 {
		return 100.0
	}
	if reputationThreshold >= 70 {
		return 85.0
	}
	if reputationThreshold >= 50 {
		return 70.0
	}
	if reputationThreshold >= 30 {
		return 55.0
	}
	return 40.0
}

// calculateProposedPrice calculates a competitive proposed price.
func (m *smartMatcher) calculateProposedPrice(demandAmount, minAmount, maxAmount uint64) uint64 {
	midpoint := (minAmount + maxAmount) / 2
	if demandAmount <= midpoint {
		// Smaller order - slightly higher per-unit price
		return uint64(float64(demandAmount) * 1.05)
	}
	// Larger order - volume discount
	return uint64(float64(demandAmount) * 0.95)
}

// generateMatchReason generates a human-readable match explanation.
func (m *smartMatcher) generateMatchReason(score MatchScore, demand *types.DemandSignal, capacity *types.CapacityOffer) string {
	reasons := []string{}

	if score.CategoryScore >= 80 {
		reasons = append(reasons, "类别完全匹配")
	} else if score.CategoryScore >= 60 {
		reasons = append(reasons, "类别部分匹配")
	}

	if score.AmountScore >= 80 {
		reasons = append(reasons, "订单金额在最佳范围内")
	} else if score.AmountScore >= 50 {
		reasons = append(reasons, "订单金额可接受")
	}

	if score.DeadlineScore >= 80 {
		reasons = append(reasons, "交付时间充裕")
	} else if score.DeadlineScore >= 50 {
		reasons = append(reasons, "交付时间可行")
	}

	if score.ReputationScore >= 80 {
		reasons = append(reasons, "工厂信誉优秀")
	}

	if len(reasons) == 0 {
		return "基础匹配"
	}

	return strings.Join(reasons, "，")
}

// FindMatches finds the top N matching capacities for a demand.
func (m *smartMatcher) FindMatches(ctx context.Context, demandID uuid.UUID, topN int) ([]MatchScore, error) {
	// Get demand
	demand, err := m.repo.GetDemandByID(ctx, demandID)
	if err != nil {
		return nil, err
	}

	// Get active capacities in same category or all if no category match
	filter := repository.CapacityFilter{
		Category: demand.Category,
		IsActive: boolPtr(true),
		Limit:    100,
	}
	capacities, err := m.repo.ListCapacities(ctx, filter)
	if err != nil {
		return nil, err
	}

	// If no category match, try all active capacities
	if len(capacities) == 0 {
		filter.Category = ""
		capacities, err = m.repo.ListCapacities(ctx, filter)
		if err != nil {
			return nil, err
		}
	}

	// Score each capacity
	scores := make([]MatchScore, 0, len(capacities))
	for _, capacity := range capacities {
		// Skip factory's own capacities if same agent
		if capacity.FactoryAgentID == demand.ConsumerAgentID {
			continue
		}
		score := m.ScoreMatch(demand, &capacity)
		if score.Score > 0 {
			scores = append(scores, score)
		}
	}

	// Sort by score descending
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	// Return top N
	if topN > 0 && len(scores) > topN {
		return scores[:topN], nil
	}
	return scores, nil
}

// AutoMatch automatically creates the best match for a demand.
func (m *smartMatcher) AutoMatch(ctx context.Context, demandID uuid.UUID) (*types.SupplyDemandMatch, error) {
	scores, err := m.FindMatches(ctx, demandID, 1)
	if err != nil {
		return nil, err
	}

	if len(scores) == 0 || scores[0].Score < 50.0 {
		return nil, nil // No good match found
	}

	best := scores[0]

	// Create match proposal
	match := &types.SupplyDemandMatch{
		DemandID:               demandID,
		CapacityID:             best.CapacityID,
		ConsumerAgentID:        0, // Will be filled from demand
		FactoryAgentID:         best.FactoryAgentID,
		ProposedPrice:          best.ProposedPrice,
		ProposedDeliveryDate:   best.ProposedDeliveryDate,
		NegotiatedPrice:        best.ProposedPrice,
		NegotiatedDeliveryDate: best.ProposedDeliveryDate,
		Status:                 types.MatchStatusProposed,
		ExpiresAt:              time.Now().Add(7 * 24 * time.Hour),
	}

	return match, nil
}

func boolPtr(b bool) *bool {
	return &b
}
