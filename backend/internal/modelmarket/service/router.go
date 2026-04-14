// Package service provides intelligent routing for model calls
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"gaas-platform/backend/internal/gateway/bifrost"
	"gaas-platform/backend/internal/modelmarket/models"
	"gaas-platform/backend/internal/modelmarket/repository"
	"github.com/google/uuid"
)

// RoutingSource represents the source of routed model
type RoutingSource string

const (
	SourceUserOwned   RoutingSource = "user_owned"   // User's own model
	SourceUserAPIKey  RoutingSource = "user_api_key"  // User's API key
	SourceShared      RoutingSource = "shared"         // Shared model (AIT cost)
	SourcePlatform    RoutingSource = "platform"       // Platform model (AIT cost)
)

// RoutingPriority defines routing priority
type RoutingPriority int

const (
	PriorityUserOwned  RoutingPriority = 1
	PriorityUserAPIKey RoutingPriority = 2
	PriorityShared     RoutingPriority = 3
	PriorityPlatform   RoutingPriority = 4
)

// Router provides intelligent model routing
type Router interface {
	// Route finds the best model based on priority
	Route(ctx context.Context, req *RouteRequest) (*RouteResult, error)
	// RouteAndCall routes and calls the model
	RouteAndCall(ctx context.Context, req *models.ModelCallRequest, callerID string) (*models.ModelCallResponse, error)
}

// RouteRequest represents routing request
type RouteRequest struct {
	ModelName string                 `json:"model_name" binding:"required"`
	CallerID  string                 `json:"caller_id" binding:"required"`
	Provider  models.ModelProvider   `json:"provider,omitempty"`
}

// RouteResult represents routing result
type RouteResult struct {
	Model       *models.AIModel     `json:"model"`
	Source      RoutingSource       `json:"source"`
	Priority    RoutingPriority     `json:"priority"`
	OwnerID     string              `json:"owner_id,omitempty"`
	APICredentials *APICredentials `json:"api_credentials,omitempty"`
}

// APICredentials represents API credentials for model access
type APICredentials struct {
	APIKeyID    string `json:"api_key_id"`
	APIKey      string `json:"api_key,omitempty"` // Only for user-owned keys
	Endpoint    string `json:"endpoint,omitempty"`
	Provider    string `json:"provider"`
}

// ErrNoModelAvailable is returned when no model is available
var ErrNoModelAvailable = errors.New("no model available for routing")

// modelRouter implements Router
type modelRouter struct {
	modelRepo     repository.ModelRepository
	apiKeyRepo    repository.UserAPIKeyRepository
	usageRepo     repository.UsageRepository
	modelSvc      ModelService
	billingSvc    BillingService
	bifrostClient *bifrost.Client
	logger        *slog.Logger
}

// NewRouter creates a new model router
func NewRouter(
	modelRepo repository.ModelRepository,
	apiKeyRepo repository.UserAPIKeyRepository,
	usageRepo repository.UsageRepository,
	modelSvc ModelService,
	billingSvc BillingService,
	bifrostClient *bifrost.Client,
	logger *slog.Logger,
) Router {
	if logger == nil {
		logger = slog.Default()
	}
	if bifrostClient == nil {
		bifrostClient = bifrost.DefaultClient()
	}
	return &modelRouter{
		modelRepo:     modelRepo,
		apiKeyRepo:    apiKeyRepo,
		usageRepo:     usageRepo,
		modelSvc:      modelSvc,
		billingSvc:    billingSvc,
		bifrostClient: bifrostClient,
		logger:        logger,
	}
}

// Route finds the best model based on priority routing
// Priority 1: User's own model (free)
// Priority 2: User's API Key (free)
// Priority 3: Shared models (costs AIT)
// Priority 4: Platform models (costs AIT)
func (r *modelRouter) Route(ctx context.Context, req *RouteRequest) (*RouteResult, error) {
	// Priority 1: Check if user owns a model with this name
	result, err := r.routeUserOwned(ctx, req)
	if err == nil && result != nil {
		r.logger.Debug("routed to user owned model", "model", req.ModelName, "caller", req.CallerID)
		return result, nil
	}

	// Priority 2: Check if user has an API key for this provider
	result, err = r.routeUserAPIKey(ctx, req)
	if err == nil && result != nil {
		r.logger.Debug("routed to user API key", "model", req.ModelName, "caller", req.CallerID)
		return result, nil
	}

	// Check AIT balance for paid routes
	balance, err := r.billingSvc.GetBalance(ctx, req.CallerID)
	if err != nil {
		r.logger.Warn("failed to get balance", "error", err, "user_id", req.CallerID)
		balance = 0
	}

	// Priority 3: Check shared models (if user has AIT)
	if balance > 0 {
		result, err = r.routeShared(ctx, req)
		if err == nil && result != nil {
			r.logger.Debug("routed to shared model", "model", req.ModelName, "caller", req.CallerID)
			return result, nil
		}
	}

	// Priority 4: Check platform models (if user has AIT)
	if balance > 0 {
		result, err = r.routePlatform(ctx, req)
		if err == nil && result != nil {
			r.logger.Debug("routed to platform model", "model", req.ModelName, "caller", req.CallerID)
			return result, nil
		}
	}

	// No route available
	r.logger.Warn("no model available for routing",
		"model", req.ModelName,
		"caller", req.CallerID,
		"balance", balance)

	return nil, ErrNoModelAvailable
}

// routeUserOwned checks if caller owns a model with the requested name
func (r *modelRouter) routeUserOwned(ctx context.Context, req *RouteRequest) (*RouteResult, error) {
	// Get user's models
	userModels, err := r.modelRepo.GetUserModels(ctx, req.CallerID)
	if err != nil {
		return nil, err
	}

	// Find matching model
	for _, model := range userModels {
		if model.Name == req.ModelName && model.Status == models.StatusOnline {
			// Verify ownership
			if model.OwnerID == req.CallerID && model.Ownership == models.OwnershipUser {
				return &RouteResult{
					Model:    model,
					Source:   SourceUserOwned,
					Priority: PriorityUserOwned,
					OwnerID:  model.OwnerID,
				}, nil
			}
		}
	}

	return nil, nil
}

// routeUserAPIKey checks if user has an API key for this model/provider
func (r *modelRouter) routeUserAPIKey(ctx context.Context, req *RouteRequest) (*RouteResult, error) {
	var provider models.ModelProvider
	if req.Provider != "" {
		provider = req.Provider
	} else {
		// Infer provider from model name
		provider = inferProvider(req.ModelName)
	}

	// Get user's API key for this provider
	apiKey, err := r.apiKeyRepo.GetActiveByUserAndProvider(ctx, req.CallerID, provider)
	if err != nil {
		return nil, err
	}
	if apiKey == nil {
		return nil, nil
	}

	// Create a virtual model using user's API key
	modelName := req.ModelName
	if apiKey.DefaultModel != "" {
		modelName = apiKey.DefaultModel
	}

	model := &models.AIModel{
		ID:        uuid.New().String(),
		Name:      modelName,
		Provider:  provider,
		OwnerID:   req.CallerID,
		Status:    models.StatusOnline,
	}

	// In production, we'd retrieve the actual API key here
	return &RouteResult{
		Model:   model,
		Source:  SourceUserAPIKey,
		Priority: PriorityUserAPIKey,
		OwnerID: req.CallerID,
		APICredentials: &APICredentials{
			APIKeyID: apiKey.ID,
			APIKey:   "", // Would be retrieved from secure storage
			Provider: string(provider),
		},
	}, nil
}

// routeShared finds a shared model available to the user
func (r *modelRouter) routeShared(ctx context.Context, req *RouteRequest) (*RouteResult, error) {
	sharedModels, err := r.modelRepo.GetSharedModels(ctx, req.ModelName)
	if err != nil {
		return nil, err
	}

	for _, model := range sharedModels {
		if model.Status != models.StatusOnline {
			continue
		}

		// Check if user is allowed
		if !isUserAllowed(model, req.CallerID) {
			continue
		}

		// Check quota
		if !hasAvailableQuota(model) {
			continue
		}

		// Check caller's AIT balance
		balance, err := r.billingSvc.GetBalance(ctx, req.CallerID)
		if err != nil || balance <= 0 {
			continue
		}

		return &RouteResult{
			Model:    model,
			Source:   SourceShared,
			Priority: PriorityShared,
			OwnerID:  model.OwnerID,
		}, nil
	}

	return nil, nil
}

// routePlatform finds a platform model
func (r *modelRouter) routePlatform(ctx context.Context, req *RouteRequest) (*RouteResult, error) {
	platformModels, err := r.modelRepo.GetPlatformModels(ctx)
	if err != nil {
		return nil, err
	}

	for _, model := range platformModels {
		if model.Name == req.ModelName && model.Status == models.StatusOnline {
			// Check caller's AIT balance
			balance, err := r.billingSvc.GetBalance(ctx, req.CallerID)
			if err != nil || balance <= 0 {
				continue
			}

			return &RouteResult{
				Model:    model,
				Source:   SourcePlatform,
				Priority: PriorityPlatform,
				OwnerID:  model.OwnerID,
			}, nil
		}
	}

	return nil, nil
}

// RouteAndCall routes and calls the model
func (r *modelRouter) RouteAndCall(ctx context.Context, req *models.ModelCallRequest, callerID string) (*models.ModelCallResponse, error) {
	// Route the request
	routeReq := &RouteRequest{
		ModelName: req.Model,
		CallerID:  callerID,
		Provider:  req.Provider,
	}

	routeResult, err := r.Route(ctx, routeReq)
	if err != nil {
		return nil, fmt.Errorf("routing failed: %w", err)
	}

	// Execute the call
	response, err := r.executeCall(ctx, req, routeResult, callerID)
	if err != nil {
		// Record failed usage
		r.recordUsage(ctx, routeResult, callerID, req, 0, 0, 0, "failed", err.Error())
		return nil, err
	}

	// Record successful usage
	r.recordUsage(ctx, routeResult, callerID, req,
		response.Usage.PromptTokens,
		response.Usage.CompletionTokens,
		response.Usage.TotalTokens,
		"success",
		"")

	return response, nil
}

// executeCall executes the actual model call
func (r *modelRouter) executeCall(ctx context.Context, req *models.ModelCallRequest, result *RouteResult, callerID string) (*models.ModelCallResponse, error) {
	// If using user's own model, no billing needed
	if result.Source == SourceUserOwned {
		return r.executeDirectCall(ctx, req, result)
	}

	// Calculate cost first
	var totalCost float64
	inputTokens := estimateTokens(req.Messages)
	outputTokens := estimateOutputTokens(req.MaxTokens)

	if result.Model.PricePerToken > 0 {
		totalCost = float64(inputTokens+outputTokens) * result.Model.PricePerToken
	} else if result.Model.PricePerCall > 0 {
		totalCost = result.Model.PricePerCall
	}

	// Cap at max price
	if result.Model.MaxPricePerCall > 0 && totalCost > result.Model.MaxPricePerCall {
		totalCost = result.Model.MaxPricePerCall
	}

	// If there's a cost, bill the caller and credit the owner
	if totalCost > 0 && callerID != result.OwnerID {
		// Deduct from caller's AIT
		spendReq := &SpendRequest{
			UserID:       callerID,
			Amount:       totalCost,
			ResourceType: "model_call",
			ResourceID:   result.Model.ID,
			Description:  fmt.Sprintf("Model call: %s", result.Model.Name),
			OwnerID:      result.OwnerID,
		}

		if err := r.billingSvc.Spend(ctx, spendReq); err != nil {
			return nil, fmt.Errorf("billing failed: %w", err)
		}

		// Credit the model owner (90% of cost)
		ownerAmount := totalCost * 0.9
		platformFee := totalCost * 0.1

		earningReq := &EarningRequest{
			OwnerID:     result.OwnerID,
			Amount:      ownerAmount,
			ModelID:     result.Model.ID,
			CallerID:    callerID,
			GrossAmount: totalCost,
			PlatformFee: platformFee,
		}

		if err := r.billingSvc.RecordEarning(ctx, earningReq); err != nil {
			r.logger.Error("failed to record earning", "error", err)
		}
	}

	// Execute the actual call
	return r.executeDirectCall(ctx, req, result)
}

// executeDirectCall executes a direct call to the model via Bifrost
func (r *modelRouter) executeDirectCall(ctx context.Context, req *models.ModelCallRequest, result *RouteResult) (*models.ModelCallResponse, error) {
	start := time.Now()

	// Map messages to Bifrost format
	messages := make([]bifrost.ChatMessage, 0, len(req.Messages))
	for _, msg := range req.Messages {
		messages = append(messages, bifrost.ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	bifrostReq := &bifrost.ChatCompletionRequest{
		Model:       result.Model.Name,
		Messages:    messages,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		TopP:        req.TopP,
		Stream:      req.Stream,
		User:        result.OwnerID,
	}

	bifrostResp, err := r.bifrostClient.CreateChatCompletion(ctx, bifrostReq)
	if err != nil {
		return nil, fmt.Errorf("bifrost call failed: %w", err)
	}

	// Map Bifrost response to model market response
	choices := make([]models.Choice, 0, len(bifrostResp.Choices))
	for _, c := range bifrostResp.Choices {
		choices = append(choices, models.Choice{
			Index: c.Index,
			Message: models.Message{
				Role:    c.Message.Role,
				Content: c.Message.Content,
			},
			FinishReason: c.FinishReason,
		})
	}

	response := &models.ModelCallResponse{
		ID:            bifrostResp.ID,
		Model:         result.Model.Name,
		Provider:      result.Model.Provider,
		CreatedAt:     bifrostResp.Created,
		Choices:       choices,
		Usage: models.Usage{
			PromptTokens:     bifrostResp.Usage.PromptTokens,
			CompletionTokens: bifrostResp.Usage.CompletionTokens,
			TotalTokens:      bifrostResp.Usage.TotalTokens,
		},
		LatencyMs:     int(time.Since(start).Milliseconds()),
		RoutingSource: string(result.Source),
		ActualModel:   bifrostResp.Model,
	}

	return response, nil
}

// recordUsage records model usage
func (r *modelRouter) recordUsage(ctx context.Context, result *RouteResult, callerID string, req *models.ModelCallRequest, inputTokens, outputTokens, totalTokens int, status, errorMsg string) {
	record := &models.ModelUsageRecord{
		ID:           uuid.New().String(),
		ModelID:      result.Model.ID,
		CallerID:     callerID,
		OwnerID:      result.OwnerID,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		TotalTokens:  totalTokens,
		TotalCost:    0, // Calculated from tokens
		Status:       status,
		ErrorMessage: errorMsg,
		RequestID:    uuid.New().String(),
		CreatedAt:    time.Now(),
	}

	// Calculate cost
	if result.Model.PricePerToken > 0 {
		record.TotalCost = float64(totalTokens) * result.Model.PricePerToken
	} else if result.Model.PricePerCall > 0 {
		record.TotalCost = result.Model.PricePerCall
	}

	if err := r.usageRepo.Create(ctx, record); err != nil {
		r.logger.Warn("failed to record usage", "error", err)
	}

	r.logger.Debug("usage recorded",
		"model_id", result.Model.ID,
		"caller", callerID,
		"tokens", totalTokens,
		"status", status)
}

// isUserAllowed checks if a user is allowed to use a shared model
func isUserAllowed(model *models.AIModel, userID string) bool {
	config, ok := model.SharedConfig["enabled"].(bool)
	if !ok || !config {
		return false
	}

	// Check blocked users
	if blocked, ok := model.SharedConfig["blocked_users"].([]interface{}); ok {
		for _, b := range blocked {
			if b.(string) == userID {
				return false
			}
		}
	}

	// Check allowed users (if specified, only those allowed)
	if allowed, ok := model.SharedConfig["allowed_users"].([]interface{}); ok {
		if len(allowed) > 0 {
			for _, a := range allowed {
				if a.(string) == userID {
					return true
				}
			}
			return false
		}
	}

	return true
}

// hasAvailableQuota checks if model has available quota
func hasAvailableQuota(model *models.AIModel) bool {
	if model.TotalQuota > 0 && model.QuotaUsed >= model.TotalQuota {
		return false
	}
	return true
}

// inferProvider infers provider from model name
func inferProvider(modelName string) models.ModelProvider {
	switch {
	case contains(modelName, "gpt", "dall-e", "whisper", "tts", "o1", "o3"):
		return models.ProviderOpenAI
	case contains(modelName, "claude", "sonnet", "opus"):
		return models.ProviderAnthropic
	case contains(modelName, "gemini", "palm"):
		return models.ProviderGoogle
	case contains(modelName, "mistral", "mixtral"):
		return models.ProviderMistral
	case contains(modelName, "llama", "mistral"):
		return models.ProviderOllama
	default:
		return models.ProviderOpenAI
	}
}

func contains(s string, parts ...string) bool {
	for _, part := range parts {
		if len(s) >= len(part) {
			for i := 0; i <= len(s)-len(part); i++ {
				if s[i:i+len(part)] == part {
					return true
				}
			}
		}
	}
	return false
}

// estimateTokens estimates token count (simplified)
func estimateTokens(messages []models.Message) int {
	total := 0
	for _, msg := range messages {
		// Rough estimate: 4 chars per token
		total += len(msg.Content) / 4
	}
	return total
}

// estimateOutputTokens estimates output tokens from max_tokens
func estimateOutputTokens(maxTokens int) int {
	if maxTokens > 0 {
		return maxTokens
	}
	// Default estimate
	return 100
}

// CostCalculator provides cost calculation
type CostCalculator struct {
	priceRepo repository.PriceTierRepository
}

// NewCostCalculator creates a new cost calculator
func NewCostCalculator(priceRepo repository.PriceTierRepository) *CostCalculator {
	return &CostCalculator{priceRepo: priceRepo}
}

// CalculateCost calculates the cost for a model call
func (c *CostCalculator) CalculateCost(ctx context.Context, modelID string, inputTokens, outputTokens int) (*models.CostEstimate, error) {
	// Get model's price tiers
	tiers, err := c.priceRepo.GetByModel(ctx, modelID)
	if err != nil {
		return nil, err
	}

	if len(tiers) == 0 {
		return nil, errors.New("no pricing configured for model")
	}

	// Find applicable tier
	var tier *models.PriceTier
	totalTokens := inputTokens + outputTokens

	for _, t := range tiers {
		if t.MinQuantity <= totalTokens && (t.MaxQuantity == -1 || t.MaxQuantity >= totalTokens) {
			tier = t
			break
		}
	}

	if tier == nil {
		tier = tiers[len(tiers)-1] // Use last tier if no match
	}

	// Calculate cost
	inputCost := float64(inputTokens) / 1_000_000 * tier.InputPricePerMillion
	outputCost := float64(outputTokens) / 1_000_000 * tier.OutputPricePerMillion

	// Apply discount
	var discount float64
	if tier.Discount > 0 {
		discount = (inputCost + outputCost) * tier.Discount / 100
	}

	totalCost := inputCost + outputCost - discount

	return &models.CostEstimate{
		ModelID:       modelID,
		InputTokens:   inputTokens,
		InputCost:     inputCost,
		OutputTokens:  outputTokens,
		OutputCost:    outputCost,
		TotalTokens:   totalTokens,
		TotalCost:     math.Max(0, totalCost),
		Currency:      tier.Currency,
		PricingModel:  string(tier.PricingModel),
	}, nil
}
