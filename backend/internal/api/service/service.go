// Package service provides API gateway services
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/apikey"
)

// GatewayService provides API gateway business logic
type GatewayService struct {
	apiKeyService *apikey.Service
}

// NewGatewayService creates a new gateway service
func NewGatewayService(apiKeyService *apikey.Service) *GatewayService {
	return &GatewayService{
		apiKeyService: apiKeyService,
	}
}

// ValidateRequest validates an incoming API request using the API key service
func (s *GatewayService) ValidateRequest(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, nil
	}

	_, err := s.apiKeyService.ValidateAPIKey(ctx, key)
	if err != nil {
		return false, nil
	}

	return true, nil
}

// GetRateLimit returns rate limit for a client based on their API key
func (s *GatewayService) GetRateLimit(ctx context.Context, apiKey string) (int, error) {
	if apiKey == "" {
		return 0, fmt.Errorf("api key is required")
	}

	k, err := s.apiKeyService.ValidateAPIKey(ctx, apiKey)
	if err != nil {
		return 0, fmt.Errorf("invalid api key: %w", err)
	}

	if k.RateLimit <= 0 {
		return 100, nil // default: 100 requests per minute
	}

	return k.RateLimit, nil
}

// RecordAPIUsage records API usage for an API key
func (s *GatewayService) RecordAPIUsage(ctx context.Context, apiKey string, tokensUsed int64, latency time.Duration) error {
	if s.apiKeyService == nil {
		return fmt.Errorf("api key service not initialized")
	}

	k, err := s.apiKeyService.ValidateAPIKey(ctx, apiKey)
	if err != nil {
		return fmt.Errorf("invalid api key: %w", err)
	}

	// Update last used timestamp (already done by ValidateAPIKey)
	// Additional usage recording can be added here when usage tracker is wired
	_ = k
	_ = tokensUsed
	_ = latency
	return nil
}
