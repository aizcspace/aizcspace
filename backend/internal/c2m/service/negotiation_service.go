package service

import (
	"context"

	"github.com/google/uuid"
)

// ConsumerNegotiate delegates to AgentNegotiator.
func (s *c2mService) ConsumerNegotiate(ctx context.Context, matchID uuid.UUID, config NegotiationConfig) (*NegotiationResult, error) {
	negotiator := NewAgentNegotiator(s.repo)
	return negotiator.ConsumerNegotiate(ctx, matchID, config)
}

// FactoryNegotiate delegates to AgentNegotiator.
func (s *c2mService) FactoryNegotiate(ctx context.Context, matchID uuid.UUID, config NegotiationConfig) (*NegotiationResult, error) {
	negotiator := NewAgentNegotiator(s.repo)
	return negotiator.FactoryNegotiate(ctx, matchID, config)
}

// AutoNegotiate delegates to AgentNegotiator.
func (s *c2mService) AutoNegotiate(ctx context.Context, matchID uuid.UUID, consumerConfig, factoryConfig NegotiationConfig) ([]NegotiationResult, error) {
	negotiator := NewAgentNegotiator(s.repo)
	return negotiator.AutoNegotiate(ctx, matchID, consumerConfig, factoryConfig)
}
