// Package service provides AI Gateway management services
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/types"
)

// AIGatewayService provides AI Gateway management functionality
type AIGatewayService struct {
	aiGatewayRepo repository.AIGatewayRepository
}

// NewAIGatewayService creates a new AI Gateway service
func NewAIGatewayService(aiGatewayRepo repository.AIGatewayRepository) *AIGatewayService {
	return &AIGatewayService{
		aiGatewayRepo: aiGatewayRepo,
	}
}

// ListAPIKeysRequest contains API key list request parameters
type ListAPIKeysRequest struct {
	UserID         string `form:"user_id"`
	OrganizationID string `form:"organization_id"`
	Status         string `form:"status"`
	Search         string `form:"search"`
	Offset         int    `form:"offset,default=0"`
	Limit          int    `form:"limit,default=20"`
}

// ListAPIKeysResponse contains API key list response
type ListAPIKeysResponse struct {
	Keys  []types.APIKey `json:"keys"`
	Total int64          `json:"total"`
}

// ListAPIKeys lists API keys with pagination and filters
func (s *AIGatewayService) ListAPIKeys(ctx context.Context, req *ListAPIKeysRequest) (*ListAPIKeysResponse, error) {
	filters := repository.APIKeyFilters{
		UserID:         req.UserID,
		OrganizationID: req.OrganizationID,
		Status:         req.Status,
		Search:         req.Search,
	}

	keys, total, err := s.aiGatewayRepo.ListAPIKeys(ctx, filters, req.Offset, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list API keys: %w", err)
	}

	return &ListAPIKeysResponse{
		Keys:  keys,
		Total: total,
	}, nil
}

// GetAPIKey retrieves an API key by ID
func (s *AIGatewayService) GetAPIKey(ctx context.Context, id string) (*types.APIKey, error) {
	key, err := s.aiGatewayRepo.GetAPIKeyByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}
	if key == nil {
		return nil, fmt.Errorf("API key not found")
	}
	return key, nil
}

// UpdateAPIKeyRequest contains API key update parameters
type UpdateAPIKeyRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	RateLimit   *int    `json:"rate_limit,omitempty"`
	Burst       *int    `json:"burst,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// UpdateAPIKey updates an API key
func (s *AIGatewayService) UpdateAPIKey(ctx context.Context, id string, req *UpdateAPIKeyRequest) (*types.APIKey, error) {
	key, err := s.aiGatewayRepo.GetAPIKeyByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get API key: %w", err)
	}
	if key == nil {
		return nil, fmt.Errorf("API key not found")
	}

	if req.Name != nil {
		key.Name = *req.Name
	}
	if req.Description != nil {
		key.Description = *req.Description
	}
	if req.RateLimit != nil {
		key.RateLimit = *req.RateLimit
	}
	if req.Burst != nil {
		key.Burst = *req.Burst
	}

	if err := s.aiGatewayRepo.UpdateAPIKey(ctx, key); err != nil {
		return nil, fmt.Errorf("failed to update API key: %w", err)
	}

	// Update status separately if provided
	if req.Status != nil && *req.Status != key.Status {
		if err := s.aiGatewayRepo.UpdateAPIKeyStatus(ctx, id, *req.Status); err != nil {
			return nil, fmt.Errorf("failed to update API key status: %w", err)
		}
		key.Status = *req.Status
	}

	return key, nil
}

// RevokeAPIKey revokes an API key
func (s *AIGatewayService) RevokeAPIKey(ctx context.Context, id string, reason string) error {
	key, err := s.aiGatewayRepo.GetAPIKeyByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get API key: %w", err)
	}
	if key == nil {
		return fmt.Errorf("API key not found")
	}

	if key.Status == "revoked" {
		return fmt.Errorf("API key is already revoked")
	}

	if err := s.aiGatewayRepo.UpdateAPIKeyStatus(ctx, id, "revoked"); err != nil {
		return fmt.Errorf("failed to revoke API key: %w", err)
	}

	return nil
}

// ActivateAPIKey activates a revoked or inactive API key
func (s *AIGatewayService) ActivateAPIKey(ctx context.Context, id string) error {
	key, err := s.aiGatewayRepo.GetAPIKeyByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get API key: %w", err)
	}
	if key == nil {
		return fmt.Errorf("API key not found")
	}

	if key.Status == "active" {
		return fmt.Errorf("API key is already active")
	}

	if err := s.aiGatewayRepo.UpdateAPIKeyStatus(ctx, id, "active"); err != nil {
		return fmt.Errorf("failed to activate API key: %w", err)
	}

	return nil
}

// GetAIGatewayStats retrieves AI Gateway statistics
func (s *AIGatewayService) GetAIGatewayStats(ctx context.Context, period string) (*types.AIGatewayStats, error) {
	validPeriods := map[string]bool{
		"today": true,
		"week":  true,
		"month": true,
	}

	if !validPeriods[period] {
		period = "today"
	}

	stats, err := s.aiGatewayRepo.GetAIGatewayStats(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI Gateway stats: %w", err)
	}

	return stats, nil
}

// GetModelUsageRequest contains model usage request parameters
type GetModelUsageRequest struct {
	StartTime time.Time `form:"start_time"`
	EndTime   time.Time `form:"end_time"`
}

// GetModelUsage retrieves model usage statistics
func (s *AIGatewayService) GetModelUsage(ctx context.Context, req *GetModelUsageRequest) ([]types.ModelUsage, error) {
	// Default to last 7 days if not specified
	if req.EndTime.IsZero() {
		req.EndTime = time.Now()
	}
	if req.StartTime.IsZero() {
		req.StartTime = req.EndTime.AddDate(0, 0, -7)
	}

	usage, err := s.aiGatewayRepo.GetModelUsage(ctx, req.StartTime, req.EndTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get model usage: %w", err)
	}

	return usage, nil
}

// GetTopUsersRequest contains top users request parameters
type GetTopUsersRequest struct {
	Limit int `form:"limit,default=10"`
}

// GetTopUsers retrieves top users by AI Gateway usage
func (s *AIGatewayService) GetTopUsers(ctx context.Context, req *GetTopUsersRequest) ([]types.UserAIGatewayUsage, error) {
	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 10
	}

	users, err := s.aiGatewayRepo.GetUserAIGatewayUsage(ctx, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top users: %w", err)
	}

	return users, nil
}

// ListAIGatewayLogsRequest contains log list request parameters
type ListAIGatewayLogsRequest struct {
	APIKeyID  string     `form:"api_key_id"`
	UserID    string     `form:"user_id"`
	Model     string     `form:"model"`
	Provider  string     `form:"provider"`
	Status    string     `form:"status"`
	StartTime *time.Time `form:"start_time"`
	EndTime   *time.Time `form:"end_time"`
	Offset    int        `form:"offset,default=0"`
	Limit     int        `form:"limit,default=20"`
}

// ListAIGatewayLogsResponse contains log list response
type ListAIGatewayLogsResponse struct {
	Logs  []types.AIGatewayLog `json:"logs"`
	Total int64                `json:"total"`
}

// ListAIGatewayLogs lists AI Gateway request logs
func (s *AIGatewayService) ListAIGatewayLogs(ctx context.Context, req *ListAIGatewayLogsRequest) (*ListAIGatewayLogsResponse, error) {
	filters := repository.LogFilters{
		APIKeyID:  req.APIKeyID,
		UserID:    req.UserID,
		Model:     req.Model,
		Provider:  req.Provider,
		Status:    req.Status,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	}

	logs, total, err := s.aiGatewayRepo.ListAIGatewayLogs(ctx, filters, req.Offset, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list logs: %w", err)
	}

	return &ListAIGatewayLogsResponse{
		Logs:  logs,
		Total: total,
	}, nil
}

// GetAIGatewayLog retrieves a log entry by ID
func (s *AIGatewayService) GetAIGatewayLog(ctx context.Context, id string) (*types.AIGatewayLog, error) {
	log, err := s.aiGatewayRepo.GetAIGatewayLogByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get log: %w", err)
	}
	if log == nil {
		return nil, fmt.Errorf("log not found")
	}
	return log, nil
}

// ListProviders retrieves all AI providers
func (s *AIGatewayService) ListProviders(ctx context.Context) ([]types.AIProvider, error) {
	providers, err := s.aiGatewayRepo.ListProviders(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list providers: %w", err)
	}
	return providers, nil
}

// GetProvider retrieves a provider by ID
func (s *AIGatewayService) GetProvider(ctx context.Context, id string) (*types.AIProvider, error) {
	provider, err := s.aiGatewayRepo.GetProviderByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}
	if provider == nil {
		return nil, fmt.Errorf("provider not found")
	}
	return provider, nil
}

// EnableProvider enables an AI provider
func (s *AIGatewayService) EnableProvider(ctx context.Context, id string) error {
	provider, err := s.aiGatewayRepo.GetProviderByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get provider: %w", err)
	}
	if provider == nil {
		return fmt.Errorf("provider not found")
	}

	if err := s.aiGatewayRepo.UpdateProviderStatus(ctx, id, "active"); err != nil {
		return fmt.Errorf("failed to enable provider: %w", err)
	}

	return nil
}

// DisableProvider disables an AI provider
func (s *AIGatewayService) DisableProvider(ctx context.Context, id string) error {
	provider, err := s.aiGatewayRepo.GetProviderByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get provider: %w", err)
	}
	if provider == nil {
		return fmt.Errorf("provider not found")
	}

	if err := s.aiGatewayRepo.UpdateProviderStatus(ctx, id, "inactive"); err != nil {
		return fmt.Errorf("failed to disable provider: %w", err)
	}

	return nil
}

// GetDashboardStats retrieves dashboard statistics combining multiple metrics
type DashboardStats struct {
	PeriodStats  *types.AIGatewayStats    `json:"period_stats"`
	ModelUsage   []types.ModelUsage       `json:"model_usage"`
	TopUsers     []types.UserAIGatewayUsage `json:"top_users"`
	ActiveProviders int                   `json:"active_providers"`
	TotalProviders  int                    `json:"total_providers"`
}

// GetDashboardStats retrieves comprehensive dashboard statistics
func (s *AIGatewayService) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	// Get today's stats
	periodStats, err := s.aiGatewayRepo.GetAIGatewayStats(ctx, "today")
	if err != nil {
		return nil, fmt.Errorf("failed to get period stats: %w", err)
	}

	// Get model usage for last 7 days
	endTime := time.Now()
	startTime := endTime.AddDate(0, 0, -7)
	modelUsage, err := s.aiGatewayRepo.GetModelUsage(ctx, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get model usage: %w", err)
	}

	// Get top 5 users
	topUsers, err := s.aiGatewayRepo.GetUserAIGatewayUsage(ctx, 5)
	if err != nil {
		return nil, fmt.Errorf("failed to get top users: %w", err)
	}

	// Get provider stats
	providers, err := s.aiGatewayRepo.ListProviders(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list providers: %w", err)
	}

	activeProviders := 0
	for _, p := range providers {
		if p.Status == "active" {
			activeProviders++
		}
	}

	return &DashboardStats{
		PeriodStats:     periodStats,
		ModelUsage:      modelUsage,
		TopUsers:        topUsers,
		ActiveProviders: activeProviders,
		TotalProviders:  len(providers),
	}, nil
}
