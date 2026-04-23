package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"

	"gaas-platform/backend/internal/c2m/types"
)

// NegotiationStrategy defines the negotiation behavior for an AGENT.
type NegotiationStrategy int

const (
	StrategyAggressive NegotiationStrategy = iota // 激进 - 快速压低/抬高价格
	StrategyBalanced                              // 平衡 - 适中让步
	StrategyConservative                          // 保守 - 小幅让步，坚守底线
)

// NegotiationConfig configures an AGENT's negotiation behavior.
type NegotiationConfig struct {
	Strategy        NegotiationStrategy `json:"strategy"`
	MaxRounds       int                 `json:"max_rounds"`
	MinAcceptable   uint64              `json:"min_acceptable"`   // 最低可接受价格 (factory)
	MaxAcceptable   uint64              `json:"max_acceptable"`   // 最高可接受价格 (consumer)
	PriceStepRatio  float64             `json:"price_step_ratio"` // 每次让步比例
	DeadlineFlexDays int                `json:"deadline_flex_days"`
}

// DefaultNegotiationConfig returns a balanced negotiation config.
func DefaultNegotiationConfig() NegotiationConfig {
	return NegotiationConfig{
		Strategy:         StrategyBalanced,
		MaxRounds:        5,
		PriceStepRatio:   0.05,
		DeadlineFlexDays: 7,
	}
}

// NegotiationResult represents the outcome of an AGENT negotiation round.
type NegotiationResult struct {
	Round             int       `json:"round"`
	ProposedPrice     uint64    `json:"proposed_price"`
	ProposedDeadline  time.Time `json:"proposed_deadline"`
	Accepted          bool      `json:"accepted"`
	Rejected          bool      `json:"rejected"`
	CounterPrice      uint64    `json:"counter_price,omitempty"`
	CounterDeadline   time.Time `json:"counter_deadline,omitempty"`
	Reason            string    `json:"reason"`
}

// AgentNegotiator handles autonomous AGENT negotiation.
type AgentNegotiator interface {
	// ConsumerNegotiate 代表消费者AGENT进行协商
	ConsumerNegotiate(ctx context.Context, matchID uuid.UUID, config NegotiationConfig) (*NegotiationResult, error)
	// FactoryNegotiate 代表工厂AGENT进行协商
	FactoryNegotiate(ctx context.Context, matchID uuid.UUID, config NegotiationConfig) (*NegotiationResult, error)
	// AutoNegotiate 全自动多轮协商直到达成或破裂
	AutoNegotiate(ctx context.Context, matchID uuid.UUID, consumerConfig, factoryConfig NegotiationConfig) ([]NegotiationResult, error)
}

type agentNegotiator struct {
	repo interface {
		GetMatchByID(ctx context.Context, matchID uuid.UUID) (*types.SupplyDemandMatch, error)
		UpdateMatchStatus(ctx context.Context, matchID uuid.UUID, status uint8, negotiatedPrice uint64, negotiatedDeadline time.Time) error
	}
}

// NewAgentNegotiator creates a new AgentNegotiator.
func NewAgentNegotiator(repo interface {
	GetMatchByID(ctx context.Context, matchID uuid.UUID) (*types.SupplyDemandMatch, error)
	UpdateMatchStatus(ctx context.Context, matchID uuid.UUID, status uint8, negotiatedPrice uint64, negotiatedDeadline time.Time) error
}) AgentNegotiator {
	return &agentNegotiator{repo: repo}
}

// ConsumerNegotiate executes one round of negotiation from consumer side.
func (n *agentNegotiator) ConsumerNegotiate(ctx context.Context, matchID uuid.UUID, config NegotiationConfig) (*NegotiationResult, error) {
	match, err := n.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("get match: %w", err)
	}

	if match.Status != types.MatchStatusProposed && match.Status != types.MatchStatusNegotiating {
		return nil, errors.New("match is not in negotiable status")
	}

	if time.Now().After(match.ExpiresAt) {
		return nil, errors.New("match negotiation expired")
	}

	currentPrice := match.NegotiatedPrice
	currentDeadline := match.NegotiatedDeliveryDate

	// Consumer wants lower price and reasonable deadline
	var newPrice uint64
	var newDeadline time.Time
	var accepted bool

	switch config.Strategy {
	case StrategyAggressive:
		// Aggressive: demand big discount
		newPrice = uint64(float64(currentPrice) * 0.85)
		newDeadline = currentDeadline.Add(-3 * 24 * time.Hour)
	case StrategyBalanced:
		// Balanced: moderate discount
		newPrice = uint64(float64(currentPrice) * 0.93)
		newDeadline = currentDeadline.Add(-1 * 24 * time.Hour)
	case StrategyConservative:
		// Conservative: small discount or accept if within range
		if currentPrice <= config.MaxAcceptable {
			accepted = true
			newPrice = currentPrice
			newDeadline = currentDeadline
		} else {
			newPrice = uint64(float64(currentPrice) * 0.97)
			newDeadline = currentDeadline
		}
	}

	if accepted {
		return &NegotiationResult{
			Round:         1, // simplified
			ProposedPrice: newPrice,
			Accepted:      true,
			Reason:        "价格在接受范围内，同意成交",
		}, nil
	}

	// Update match with counter offer
	if err := n.repo.UpdateMatchStatus(ctx, matchID, types.MatchStatusNegotiating, newPrice, newDeadline); err != nil {
		return nil, fmt.Errorf("update match: %w", err)
	}

	return &NegotiationResult{
		Round:            1,
		ProposedPrice:    newPrice,
		ProposedDeadline: newDeadline,
		Accepted:         false,
		Reason:           fmt.Sprintf("消费者提出还价: %d, 期望交付: %s", newPrice, newDeadline.Format("2006-01-02")),
	}, nil
}

// FactoryNegotiate executes one round of negotiation from factory side.
func (n *agentNegotiator) FactoryNegotiate(ctx context.Context, matchID uuid.UUID, config NegotiationConfig) (*NegotiationResult, error) {
	match, err := n.repo.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("get match: %w", err)
	}

	if match.Status != types.MatchStatusProposed && match.Status != types.MatchStatusNegotiating {
		return nil, errors.New("match is not in negotiable status")
	}

	if time.Now().After(match.ExpiresAt) {
		return nil, errors.New("match negotiation expired")
	}

	currentPrice := match.NegotiatedPrice
	currentDeadline := match.NegotiatedDeliveryDate

	var newPrice uint64
	var newDeadline time.Time
	var accepted bool

	switch config.Strategy {
	case StrategyAggressive:
		// Aggressive: hold price firm, extend deadline
		newPrice = uint64(float64(currentPrice) * 1.02)
		newDeadline = currentDeadline.Add(5 * 24 * time.Hour)
	case StrategyBalanced:
		// Balanced: small increase, slight extension
		newPrice = uint64(float64(currentPrice) * 1.01)
		newDeadline = currentDeadline.Add(2 * 24 * time.Hour)
	case StrategyConservative:
		// Conservative: accept if above minimum
		if currentPrice >= config.MinAcceptable {
			accepted = true
			newPrice = currentPrice
			newDeadline = currentDeadline
		} else {
			newPrice = uint64(float64(currentPrice) * 1.03)
			newDeadline = currentDeadline.Add(3 * 24 * time.Hour)
		}
	}

	if accepted {
		return &NegotiationResult{
			Round:         1,
			ProposedPrice: newPrice,
			Accepted:      true,
			Reason:        "价格达到最低要求，同意成交",
		}, nil
	}

	if err := n.repo.UpdateMatchStatus(ctx, matchID, types.MatchStatusNegotiating, newPrice, newDeadline); err != nil {
		return nil, fmt.Errorf("update match: %w", err)
	}

	return &NegotiationResult{
		Round:            1,
		ProposedPrice:    newPrice,
		ProposedDeadline: newDeadline,
		Accepted:         false,
		Reason:           fmt.Sprintf("工厂提出还价: %d, 预计交付: %s", newPrice, newDeadline.Format("2006-01-02")),
	}, nil
}

// AutoNegotiate runs multi-round autonomous negotiation until deal or break.
func (n *agentNegotiator) AutoNegotiate(ctx context.Context, matchID uuid.UUID, consumerConfig, factoryConfig NegotiationConfig) ([]NegotiationResult, error) {
	results := make([]NegotiationResult, 0, consumerConfig.MaxRounds+factoryConfig.MaxRounds)

	for round := 1; round <= min(consumerConfig.MaxRounds, factoryConfig.MaxRounds); round++ {
		// Consumer round
		consumerResult, err := n.ConsumerNegotiate(ctx, matchID, consumerConfig)
		if err != nil {
			return results, err
		}
		consumerResult.Round = round
		results = append(results, *consumerResult)

		if consumerResult.Accepted {
			break
		}

		// Factory round
		factoryResult, err := n.FactoryNegotiate(ctx, matchID, factoryConfig)
		if err != nil {
			return results, err
		}
		factoryResult.Round = round
		results = append(results, *factoryResult)

		if factoryResult.Accepted {
			break
		}

		// Check convergence: if price difference < 2%, auto-accept
		_, err := n.repo.GetMatchByID(ctx, matchID)
		if err != nil {
			return results, err
		}

		priceDiff := math.Abs(float64(consumerResult.ProposedPrice)-float64(factoryResult.ProposedPrice)) / float64(consumerResult.ProposedPrice)
		if priceDiff < 0.02 {
			// Auto-accept at midpoint
			midPrice := (consumerResult.ProposedPrice + factoryResult.ProposedPrice) / 2
			midDeadline := middleTime(consumerResult.ProposedDeadline, factoryResult.ProposedDeadline)
			if err := n.repo.UpdateMatchStatus(ctx, matchID, types.MatchStatusNegotiating, midPrice, midDeadline); err != nil {
				return results, err
			}
			results = append(results, NegotiationResult{
				Round:         round,
				ProposedPrice: midPrice,
				Accepted:      true,
				Reason:        fmt.Sprintf("价格差异 %.1f%% < 2%%，自动达成中间价 %d", priceDiff*100, midPrice),
			})
			break
		}
	}

	return results, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func middleTime(a, b time.Time) time.Time {
	return a.Add(b.Sub(a) / 2)
}
