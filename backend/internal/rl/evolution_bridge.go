// Package rl provides integration between evolution outcomes and RL training.
//
// This file implements the RLSignalPublisher that publishes evolution outcomes
// to the RL module's ReplayBuffer via NATS.
package rl

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
)

// RLSignalPublisher publishes evolution outcomes to RL training pipeline.
type RLSignalPublisher struct {
	nc     *nats.Conn
	topic  string
	logger *slog.Logger
}

// EvolutionOutcomeEvent is the NATS message format for RL training.
type EvolutionOutcomeEvent struct {
	EventType     string    `json:"event_type"`     // "evolution_outcome"
	AgentID       string    `json:"agent_id"`
	UserID        string    `json:"user_id"`
	Signals       []string  `json:"signals"`        // Signal names (one-hot encoded in RL)
	GeneCategory  string    `json:"gene_category"`  // repair=0, optimize=1, innovate=2
	MutationID    string    `json:"mutation_id"`
	ScoreBefore   float64   `json:"score_before"`
	ScoreAfter    float64   `json:"score_after"`
	ScoreDelta    float64   `json:"score_delta"`
	Accepted      bool      `json:"accepted"`
	RLReward      float64   `json:"rl_reward"`
	Timestamp     time.Time `json:"timestamp"`
	EnvFingerprint string   `json:"env_fingerprint"`
}

// NewRLSignalPublisher creates a new publisher connected to NATS.
//
// Usage:
//   publisher, err := rl.NewRLSignalPublisher("nats://localhost:4222", logger)
//   if err != nil { log.Fatal(err) }
//   defer publisher.Close()
func NewRLSignalPublisher(natsURL string, logger *slog.Logger) (*RLSignalPublisher, error) {
	if logger == nil {
		logger = slog.Default()
	}

	nc, err := nats.Connect(natsURL,
		nats.Name("GAAS-RL-SignalPublisher"),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(10),
		nats.ReconnectWait(time.Second),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			logger.Warn("NATS disconnected", "error", err)
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			logger.Info("NATS reconnected")
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &RLSignalPublisher{
		nc:     nc,
		topic:  "gaas.rl.evolution.outcome",
		logger: logger,
	}, nil
}

// PublishOutcome publishes an evolution outcome to the RL training pipeline.
//
// This method is called by the evolution module after recording an outcome.
// The RL module subscribes to this topic and writes to its ReplayBuffer.
func (p *RLSignalPublisher) PublishOutcome(ctx context.Context, outcome *EvolutionOutcomeEvent) error {
	if outcome == nil {
		return fmt.Errorf("outcome is nil")
	}

	// Set defaults
	outcome.EventType = "evolution_outcome"
	if outcome.Timestamp.IsZero() {
		outcome.Timestamp = time.Now().UTC()
	}

	// Serialize to JSON
	data, err := json.Marshal(outcome)
	if err != nil {
		return fmt.Errorf("failed to marshal outcome: %w", err)
	}

	// Publish with context timeout
	done := make(chan error, 1)
	go func() {
		err := p.nc.Publish(p.topic, data)
		if err != nil {
			done <- fmt.Errorf("failed to publish: %w", err)
			return
		}
		done <- p.nc.Flush()
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("publish timeout: %w", ctx.Err())
	case err := <-done:
		if err != nil {
			return err
		}
	}

	p.logger.Debug("published evolution outcome to RL",
		"agent_id", outcome.AgentID,
		"mutation_id", outcome.MutationID,
		"rl_reward", outcome.RLReward,
		"topic", p.topic,
	)

	return nil
}

// PublishOutcomeAsync publishes outcome asynchronously (fire-and-forget).
// Use this when you don't need to wait for confirmation.
func (p *RLSignalPublisher) PublishOutcomeAsync(outcome *EvolutionOutcomeEvent) {
	if outcome == nil {
		return
	}

	outcome.EventType = "evolution_outcome"
	if outcome.Timestamp.IsZero() {
		outcome.Timestamp = time.Now().UTC()
	}

	data, err := json.Marshal(outcome)
	if err != nil {
		p.logger.Error("failed to marshal outcome", "error", err)
		return
	}

	if err := p.nc.Publish(p.topic, data); err != nil {
		p.logger.Error("failed to publish outcome", "error", err)
		return
	}

	p.logger.Debug("published evolution outcome (async)",
		"agent_id", outcome.AgentID,
		"mutation_id", outcome.MutationID,
	)
}

// Close closes the NATS connection.
func (p *RLSignalPublisher) Close() {
	if p.nc != nil && !p.nc.IsClosed() {
		p.nc.Close()
		p.logger.Info("NATS connection closed")
	}
}

// Health checks if NATS connection is healthy.
func (p *RLSignalPublisher) Health() bool {
	return p.nc != nil && p.nc.IsConnected()
}

// --- Integration with Evolution Module ---

// EvolutionOutcomeAdapter adapts evolution.OutcomeRecord to RL event.
type EvolutionOutcomeAdapter struct {
	publisher *RLSignalPublisher
	logger    *slog.Logger
}

// NewEvolutionOutcomeAdapter creates an adapter for the evolution module.
func NewEvolutionOutcomeAdapter(publisher *RLSignalPublisher, logger *slog.Logger) *EvolutionOutcomeAdapter {
	return &EvolutionOutcomeAdapter{
		publisher: publisher,
		logger:    logger,
	}
}

// AdaptAndPublish converts evolution outcome to RL event and publishes.
//
// Parameters:
//   - agentID: Agent ID
//   - userID: User ID
//   - signals: List of signal names (for one-hot encoding in RL)
//   - geneCategory: "repair", "optimize", or "innovate"
//   - mutationID: Mutation ID
//   - scoreBefore: Score before evolution
//   - scoreAfter: Score after evolution
//   - accepted: Whether the mutation was accepted
//   - rlReward: Calculated RL reward
//   - envFingerprint: Environment fingerprint
func (a *EvolutionOutcomeAdapter) AdaptAndPublish(
	ctx context.Context,
	agentID, userID string,
	signals []string,
	geneCategory, mutationID string,
	scoreBefore, scoreAfter float64,
	accepted bool,
	rlReward float64,
	envFingerprint string,
) error {
	event := &EvolutionOutcomeEvent{
		AgentID:        agentID,
		UserID:         userID,
		Signals:        signals,
		GeneCategory:   geneCategory,
		MutationID:     mutationID,
		ScoreBefore:    scoreBefore,
		ScoreAfter:     scoreAfter,
		ScoreDelta:     scoreAfter - scoreBefore,
		Accepted:       accepted,
		RLReward:       rlReward,
		EnvFingerprint: envFingerprint,
	}

	return a.publisher.PublishOutcome(ctx, event)
}

// --- NATS Subscriber for RL Module (Example) ---

// RLSubscriber subscribes to evolution outcomes and writes to ReplayBuffer.
type RLSubscriber struct {
	nc       *nats.Conn
	topic    string
	handler  func(*EvolutionOutcomeEvent) error
	logger   *slog.Logger
	sub      *nats.Subscription
}

// NewRLSubscriber creates a subscriber for the RL module.
func NewRLSubscriber(natsURL string, logger *slog.Logger) (*RLSubscriber, error) {
	if logger == nil {
		logger = slog.Default()
	}

	nc, err := nats.Connect(natsURL,
		nats.Name("GAAS-RL-Subscriber"),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(10),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &RLSubscriber{
		nc:     nc,
		topic:  "gaas.rl.evolution.outcome",
		logger: logger,
	}, nil
}

// Subscribe starts consuming evolution outcomes.
func (s *RLSubscriber) Subscribe(handler func(*EvolutionOutcomeEvent) error) error {
	s.handler = handler

	sub, err := s.nc.Subscribe(s.topic, func(msg *nats.Msg) {
		var event EvolutionOutcomeEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			s.logger.Error("failed to unmarshal outcome", "error", err)
			return
		}

		if err := handler(&event); err != nil {
			s.logger.Error("failed to handle outcome", "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)

	}

	s.sub = sub
	s.logger.Info("subscribed to evolution outcomes", "topic", s.topic)
	return nil
}

// Unsubscribe stops consuming.
func (s *RLSubscriber) Unsubscribe() error {
	if s.sub != nil {
		return s.sub.Unsubscribe()
	}
	return nil
}

// Close closes the connection.
func (s *RLSubscriber) Close() {
	if s.nc != nil && !s.nc.IsClosed() {
		s.nc.Close()
	}
}
