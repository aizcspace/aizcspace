// Package service provides business logic for miner AI API
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"strings"
	"time"

	"gaas-platform/backend/internal/miner/aiapi/repository"
	"gaas-platform/backend/internal/miner/aiapi/types"
	"github.com/google/uuid"
)

// Common errors
var (
	ErrInvalidAPIKey      = errors.New("invalid API key")
	ErrAPIKeyDisabled     = errors.New("API key is disabled")
	ErrAPIKeyExpired      = errors.New("API key has expired")
	ErrRateLimitExceeded  = errors.New("rate limit exceeded")
	ErrBudgetExceeded     = errors.New("monthly budget exceeded")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrNoAvailableMiner   = errors.New("no available miner")
	ErrModelNotFound      = errors.New("model not found")
)

// WalletService defines wallet service interface
type WalletService interface {
	GetBalance(ctx context.Context, userID string) (float64, error)
	Deduct(ctx context.Context, userID string, amount float64, reason string) error
}

// EarningsService defines earnings service interface
type EarningsService interface {
	Record(ctx context.Context, minerID string, amount float64) error
}

// BifrostClient defines Bifrost AI Gateway client interface
type BifrostClient interface {
	ChatCompletion(ctx context.Context, req *types.ChatRequest) (*types.ChatResponse, error)
	StreamChatCompletion(ctx context.Context, req *types.ChatRequest) (<-chan *types.StreamResponse, error)
	ListModels(ctx context.Context) ([]*types.Model, error)
}

// RateLimiter defines rate limiter interface
type RateLimiter interface {
	CheckLimit(ctx context.Context, key string, limit int) (bool, error)
	Increment(ctx context.Context, key string) error
}

// AIService provides AI API service
type AIService struct {
	apiKeyRepo    repository.APIKeyRepository
	usageRepo     repository.UsageRepository
	walletSvc     WalletService
	earningsSvc   EarningsService
	bifrostClient BifrostClient
	rateLimiter   RateLimiter
	minerPool     *MinerPool
	config        *Config
	logger        *slog.Logger
}

// Config represents AI service config
type Config struct {
	KeyPrefix      string
	DefaultRateLimit int
	RevenueShareMiner float64
	RevenueSharePlatform float64
	ModelPricing map[string]ModelPrice
}

// ModelPrice represents model pricing
type ModelPrice struct {
	InputPrice  float64 // AIZC per 1K tokens
	OutputPrice float64 // AIZC per 1K tokens
}

// DefaultConfig returns default config
func DefaultConfig() *Config {
	return &Config{
		KeyPrefix:            "mk_",
		DefaultRateLimit:     60,
		RevenueShareMiner:    0.9,
		RevenueSharePlatform: 0.1,
		ModelPricing: map[string]ModelPrice{
			"claude-3-opus":   {InputPrice: 0.015, OutputPrice: 0.075},
			"claude-3-sonnet": {InputPrice: 0.003, OutputPrice: 0.015},
			"gemini-pro":      {InputPrice: 0.001, OutputPrice: 0.002},
			"kimi-k2":         {InputPrice: 0.002, OutputPrice: 0.006},
			"gpt-4":           {InputPrice: 0.03, OutputPrice: 0.06},
			"gpt-3.5-turbo":   {InputPrice: 0.0015, OutputPrice: 0.002},
		},
	}
}

// NewAIService creates a new AI service
func NewAIService(
	apiKeyRepo repository.APIKeyRepository,
	usageRepo repository.UsageRepository,
	walletSvc WalletService,
	earningsSvc EarningsService,
	bifrostClient BifrostClient,
	rateLimiter RateLimiter,
	config *Config,
	logger *slog.Logger,
) *AIService {
	if config == nil {
		config = DefaultConfig()
	}
	if logger == nil {
		logger = slog.Default()
	}

	minerPool := NewMinerPool()

	return &AIService{
		apiKeyRepo:    apiKeyRepo,
		usageRepo:     usageRepo,
		walletSvc:     walletSvc,
		earningsSvc:   earningsSvc,
		bifrostClient: bifrostClient,
		rateLimiter:   rateLimiter,
		minerPool:     minerPool,
		config:        config,
		logger:        logger,
	}
}

// CreateAPIKey creates a new API key
func (s *AIService) CreateAPIKey(ctx context.Context, userID string, req *types.CreateAPIKeyRequest) (*types.APIKeyResponse, error) {
	// Generate API key
	key := s.generateAPIKey()

	// Set default rate limit
	rateLimit := req.RateLimit
	if rateLimit == 0 {
		rateLimit = s.config.DefaultRateLimit
	}

	apiKey := &types.APIKey{
		ID:            uuid.New().String(),
		UserID:        userID,
		Key:           key,
		Name:          req.Name,
		Permissions:   types.JSONB{"permissions": req.Permissions},
		RateLimit:     rateLimit,
		MonthlyBudget: req.MonthlyBudget,
		CurrentSpend:  0,
		Status:        types.APIKeyStatusActive,
		ExpiresAt:     req.ExpiresAt,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.apiKeyRepo.Create(ctx, apiKey); err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	s.logger.Info("API key created",
		"user_id", userID,
		"key_id", apiKey.ID,
		"name", apiKey.Name,
	)

	return s.toAPIKeyResponse(apiKey, true), nil
}

// ListAPIKeys lists API keys for a user
func (s *AIService) ListAPIKeys(ctx context.Context, userID string, page, pageSize int) ([]*types.APIKeyResponse, int64, error) {
	keys, total, err := s.apiKeyRepo.ListByUserID(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*types.APIKeyResponse, 0, len(keys))
	for _, key := range keys {
		responses = append(responses, s.toAPIKeyResponse(key, false))
	}

	return responses, total, nil
}

// GetAPIKey gets an API key by ID
func (s *AIService) GetAPIKey(ctx context.Context, userID, keyID string) (*types.APIKeyResponse, error) {
	key, err := s.apiKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, ErrInvalidAPIKey
	}
	if key.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return s.toAPIKeyResponse(key, false), nil
}

// DeleteAPIKey deletes an API key
func (s *AIService) DeleteAPIKey(ctx context.Context, userID, keyID string) error {
	key, err := s.apiKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return err
	}
	if key == nil {
		return ErrInvalidAPIKey
	}
	if key.UserID != userID {
		return errors.New("unauthorized")
	}

	return s.apiKeyRepo.Delete(ctx, keyID)
}

// ValidateAPIKey validates an API key
func (s *AIService) ValidateAPIKey(ctx context.Context, key string) (*types.APIKey, error) {
	// Check prefix
	if !strings.HasPrefix(key, s.config.KeyPrefix) {
		return nil, ErrInvalidAPIKey
	}

	// Get API key from database
	apiKey, err := s.apiKeyRepo.GetByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	if apiKey == nil {
		return nil, ErrInvalidAPIKey
	}

	// Check status
	if apiKey.Status != types.APIKeyStatusActive {
		return nil, ErrAPIKeyDisabled
	}

	// Check expiration
	if apiKey.ExpiresAt != nil && apiKey.ExpiresAt.Before(time.Now()) {
		return nil, ErrAPIKeyExpired
	}

	// Check monthly budget
	if apiKey.MonthlyBudget > 0 && apiKey.CurrentSpend >= apiKey.MonthlyBudget {
		return nil, ErrBudgetExceeded
	}

	return apiKey, nil
}

// CheckRateLimit checks rate limit for an API key
func (s *AIService) CheckRateLimit(ctx context.Context, apiKey *types.APIKey) error {
	if s.rateLimiter == nil {
		return nil
	}

	limitKey := fmt.Sprintf("ratelimit:ai:%s", apiKey.ID)

	allowed, err := s.rateLimiter.CheckLimit(ctx, limitKey, apiKey.RateLimit)
	if err != nil {
		return err
	}

	if !allowed {
		return ErrRateLimitExceeded
	}

	return s.rateLimiter.Increment(ctx, limitKey)
}

// ChatCompletion handles chat completion request
func (s *AIService) ChatCompletion(ctx context.Context, apiKey *types.APIKey, req *types.ChatRequest) (*types.ChatResponse, error) {
	startTime := time.Now()

	// Update last used
	if err := s.apiKeyRepo.UpdateLastUsed(ctx, apiKey.ID); err != nil {
		s.logger.Error("failed to update last used", "error", err)
	}

	// Check user balance
	if s.walletSvc != nil {
		balance, err := s.walletSvc.GetBalance(ctx, apiKey.UserID)
		if err != nil {
			return nil, err
		}
		if balance < 0.01 { // Minimum balance check
			return nil, ErrInsufficientBalance
		}
	}

	// Select miner
	miner := s.minerPool.SelectOptimal(req.Model)
	if miner == nil {
		return nil, ErrNoAvailableMiner
	}

	// Call Bifrost
	var resp *types.ChatResponse
	var err error

	if s.bifrostClient != nil {
		resp, err = s.bifrostClient.ChatCompletion(ctx, req)
	} else {
		// Mock response for testing
		resp = s.mockChatResponse(req)
	}

	if err != nil {
		s.recordUsage(ctx, apiKey, req.Model, 0, 0, 0, miner.ID, 0, "error", err.Error())
		return nil, err
	}

	// Calculate cost
	latency := time.Since(startTime).Milliseconds()
	cost := s.calculateCost(req.Model, resp.Usage.PromptTokens, resp.Usage.CompletionTokens)

	// Record usage
	s.recordUsage(ctx, apiKey, req.Model, resp.Usage.PromptTokens, resp.Usage.CompletionTokens,
		cost, miner.ID, latency, "success", "")

	// Deduct from wallet
	if s.walletSvc != nil {
		if err := s.walletSvc.Deduct(ctx, apiKey.UserID, cost, "ai_api_usage"); err != nil {
			s.logger.Error("failed to deduct", "error", err)
		}
	}

	// Update API key spend
	if err := s.apiKeyRepo.UpdateSpend(ctx, apiKey.ID, cost); err != nil {
		s.logger.Error("failed to update spend", "error", err)
	}

	// Record miner earnings (90% to miner)
	if s.earningsSvc != nil {
		minerEarnings := cost * s.config.RevenueShareMiner
		if err := s.earningsSvc.Record(ctx, miner.ID, minerEarnings); err != nil {
			s.logger.Error("failed to record earnings", "error", err)
		}
	}

	return resp, nil
}

// StreamChatCompletion handles streaming chat completion
func (s *AIService) StreamChatCompletion(ctx context.Context, apiKey *types.APIKey, req *types.ChatRequest) (<-chan *types.StreamResponse, error) {
	// Update last used
	if err := s.apiKeyRepo.UpdateLastUsed(ctx, apiKey.ID); err != nil {
		s.logger.Error("failed to update last used", "error", err)
	}

	// Select miner
	miner := s.minerPool.SelectOptimal(req.Model)
	if miner == nil {
		return nil, ErrNoAvailableMiner
	}

	// Call Bifrost
	if s.bifrostClient != nil {
		return s.bifrostClient.StreamChatCompletion(ctx, req)
	}

	// Mock streaming for testing
	return s.mockStreamResponse(req), nil
}

// ListModels lists available models
func (s *AIService) ListModels(ctx context.Context) ([]*types.Model, error) {
	if s.bifrostClient != nil {
		return s.bifrostClient.ListModels(ctx)
	}

	// Return default models
	models := make([]*types.Model, 0, len(s.config.ModelPricing))
	now := time.Now().Unix()

	for modelID := range s.config.ModelPricing {
		models = append(models, &types.Model{
			ID:      modelID,
			Object:  "model",
			Created: now,
			OwnedBy: "gaas-platform",
			Permission: []types.Permission{
				{
					ID:                 fmt.Sprintf("perm-%s", modelID),
					Object:             "model_permission",
					Created:            now,
					AllowCreateEngine:  false,
					AllowSampling:      true,
					AllowLogprobs:      true,
					AllowSearchIndices: false,
					AllowView:          true,
					AllowFineTuning:    false,
					Organization:       "*",
					Group:              "",
					IsBlocking:         false,
				},
			},
		})
	}

	return models, nil
}

// GetUsageStats gets usage statistics
func (s *AIService) GetUsageStats(ctx context.Context, userID, period string) (*types.UsageStats, error) {
	return s.usageRepo.GetStatsByPeriod(ctx, userID, period)
}

// GetAPIKeyUsage gets usage for an API key
func (s *AIService) GetAPIKeyUsage(ctx context.Context, userID, keyID string) (*types.UsageStats, error) {
	// Verify ownership
	key, err := s.apiKeyRepo.GetByID(ctx, keyID)
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, ErrInvalidAPIKey
	}
	if key.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return s.usageRepo.GetTotalUsage(ctx, keyID)
}

// GetModelPricing gets model pricing
func (s *AIService) GetModelPricing() []*types.ModelPricing {
	pricing := make([]*types.ModelPricing, 0, len(s.config.ModelPricing))
	for model, price := range s.config.ModelPricing {
		pricing = append(pricing, &types.ModelPricing{
			Model:       model,
			InputPrice:  price.InputPrice,
			OutputPrice: price.OutputPrice,
			ContextSize: 128000, // Default context size
		})
	}
	return pricing
}

// generateAPIKey generates a new API key
func (s *AIService) generateAPIKey() string {
	// Generate random string
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 32)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return s.config.KeyPrefix + string(b)
}

// calculateCost calculates cost for a request
func (s *AIService) calculateCost(model string, inputTokens, outputTokens int64) float64 {
	pricing, ok := s.config.ModelPricing[model]
	if !ok {
		// Default pricing
		pricing = ModelPrice{InputPrice: 0.01, OutputPrice: 0.02}
	}

	inputCost := float64(inputTokens) / 1000 * pricing.InputPrice
	outputCost := float64(outputTokens) / 1000 * pricing.OutputPrice

	return inputCost + outputCost
}

// recordUsage records usage
func (s *AIService) recordUsage(ctx context.Context, apiKey *types.APIKey, model string,
	inputTokens, outputTokens int64, cost float64, minerID string,
	latency int64, status, errorMsg string) {

	record := &types.UsageRecord{
		ID:           uuid.New().String(),
		APIKeyID:     apiKey.ID,
		UserID:       apiKey.UserID,
		Model:        model,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		Cost:         cost,
		MinerID:      minerID,
		Latency:      latency,
		Status:       status,
		ErrorMessage: errorMsg,
		CreatedAt:    time.Now(),
	}

	if err := s.usageRepo.Create(ctx, record); err != nil {
		s.logger.Error("failed to record usage", "error", err)
	}
}

// toAPIKeyResponse converts APIKey to APIKeyResponse
func (s *AIService) toAPIKeyResponse(key *types.APIKey, includeKey bool) *types.APIKeyResponse {
	resp := &types.APIKeyResponse{
		ID:            key.ID,
		Name:          key.Name,
		RateLimit:     key.RateLimit,
		MonthlyBudget: key.MonthlyBudget,
		CurrentSpend:  key.CurrentSpend,
		Status:        key.Status,
		LastUsedAt:    key.LastUsedAt,
		ExpiresAt:     key.ExpiresAt,
		CreatedAt:     key.CreatedAt,
	}

	if includeKey {
		resp.Key = key.Key
	}

	// Parse permissions
	if perms, ok := key.Permissions["permissions"].([]interface{}); ok {
		for _, p := range perms {
			if perm, ok := p.(string); ok {
				resp.Permissions = append(resp.Permissions, perm)
			}
		}
	}

	return resp
}

// mockChatResponse generates a mock chat response
func (s *AIService) mockChatResponse(req *types.ChatRequest) *types.ChatResponse {
	return &types.ChatResponse{
		ID:      fmt.Sprintf("chatcmpl-%s", uuid.New().String()[:8]),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   req.Model,
		Choices: []types.Choice{
			{
				Index: 0,
				Message: types.Message{
					Role:    "assistant",
					Content: "This is a mock response from GAAS Platform AI API.",
				},
				FinishReason: "stop",
			},
		},
		Usage: types.Usage{
			PromptTokens:     10,
			CompletionTokens: 10,
			TotalTokens:      20,
		},
	}
}

// mockStreamResponse generates a mock streaming response
func (s *AIService) mockStreamResponse(req *types.ChatRequest) <-chan *types.StreamResponse {
	ch := make(chan *types.StreamResponse)

	go func() {
		defer close(ch)

		// Send role
		ch <- &types.StreamResponse{
			ID:      fmt.Sprintf("chatcmpl-%s", uuid.New().String()[:8]),
			Object:  "chat.completion.chunk",
			Created: time.Now().Unix(),
			Model:   req.Model,
			Choices: []types.StreamChoice{
				{
					Index: 0,
					Delta: types.Delta{
						Role: "assistant",
					},
				},
			},
		}

		// Send content chunks
		content := "This is a mock streaming response from GAAS Platform AI API."
		words := strings.Split(content, " ")

		for _, word := range words {
			ch <- &types.StreamResponse{
				ID:      fmt.Sprintf("chatcmpl-%s", uuid.New().String()[:8]),
				Object:  "chat.completion.chunk",
				Created: time.Now().Unix(),
				Model:   req.Model,
				Choices: []types.StreamChoice{
					{
						Index: 0,
						Delta: types.Delta{
							Content: word + " ",
						},
					},
				},
			}
			time.Sleep(50 * time.Millisecond)
		}

		// Send finish
		ch <- &types.StreamResponse{
			ID:      fmt.Sprintf("chatcmpl-%s", uuid.New().String()[:8]),
			Object:  "chat.completion.chunk",
			Created: time.Now().Unix(),
			Model:   req.Model,
			Choices: []types.StreamChoice{
				{
					Index:        0,
					Delta:        types.Delta{},
					FinishReason: "stop",
				},
			},
		}
	}()

	return ch
}
