// Package service provides business logic for model market
package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gaas-platform/backend/internal/gateway/bifrost"
	"gaas-platform/backend/internal/modelmarket/models"
	"gaas-platform/backend/internal/modelmarket/repository"
	"github.com/google/uuid"
)

// Common errors
var (
	ErrModelNotFound       = errors.New("model not found")
	ErrInsufficientBalance = errors.New("insufficient AIT balance")
	ErrModelOffline        = errors.New("model is offline")
	ErrQuotaExceeded       = errors.New("quota exceeded")
	ErrInvalidRequest      = errors.New("invalid request")
)

// ModelService defines model market business logic
type ModelService interface {
	// Model management
	RegisterModel(ctx context.Context, req *RegisterModelRequest) (*models.AIModel, error)
	CreateModel(ctx context.Context, model *models.AIModel) (*models.AIModel, error)
	UpdateModelFull(ctx context.Context, model *models.AIModel) (*models.AIModel, error)
	GetModel(ctx context.Context, id string) (*models.AIModel, error)
	UpdateModel(ctx context.Context, req *UpdateModelRequest) (*models.AIModel, error)
	DeleteModel(ctx context.Context, id string) error
	ListModels(ctx context.Context, req *ListModelsRequest) ([]*models.AIModel, int64, error)

	// Model calling
	CallModel(ctx context.Context, req *models.ModelCallRequest, callerID string) (*models.ModelCallResponse, error)
	EstimateCost(ctx context.Context, modelName string, inputTokens, outputTokens int) (*models.CostEstimate, error)
	SyncFromBifrost(ctx context.Context) (int, error)

	// Sharing
	ShareModel(ctx context.Context, modelID string, config *models.ShareConfig) error
	UnshareModel(ctx context.Context, modelID string) error

	// Usage
	GetUsage(ctx context.Context, callerID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error)
	GetModelUsage(ctx context.Context, modelID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error)

	// API Keys
	AddAPIKey(ctx context.Context, req *AddAPIKeyRequest) (*models.UserAPIKey, error)
	DeleteAPIKey(ctx context.Context, id string) error
	ListAPIKeys(ctx context.Context, userID string) ([]*models.UserAPIKey, error)

	// Miner model submissions
	SubmitMinerModel(ctx context.Context, req *MinerModelSubmissionRequest) (*models.MinerModelSubmission, error)
	ListMinerSubmissions(ctx context.Context, status string, page, pageSize int) ([]*models.MinerModelSubmission, int64, error)
	ApproveMinerModel(ctx context.Context, submissionID string, adminID string) error
	RejectMinerModel(ctx context.Context, submissionID string, adminID string, reason string) error

	// Dependencies injection (for resolving circular dependencies)
	SetRouter(r Router)
	SetBifrostClient(c *bifrost.Client)
}

// RegisterModelRequest represents model registration request
type RegisterModelRequest struct {
	OwnerID      string              `json:"owner_id" binding:"required"`
	Name         string              `json:"name" binding:"required"`
	Provider     models.ModelProvider `json:"provider" binding:"required"`
	DisplayName  string              `json:"display_name"`
	Description  string              `json:"description"`
	Version      string              `json:"version"`
	APIKeyID     string              `json:"api_key_id"`
	Endpoint     string              `json:"endpoint"`
	Capabilities map[string]bool     `json:"capabilities"`
}

// UpdateModelRequest represents model update request
type UpdateModelRequest struct {
	ID           string              `json:"id" binding:"required"`
	DisplayName  string              `json:"display_name"`
	Description  string              `json:"description"`
	Status       models.ModelStatus  `json:"status"`
	PricePerToken float64            `json:"price_per_token"`
	PricePerCall  float64            `json:"price_per_call"`
	MaxPricePerCall float64          `json:"max_price_per_call"`
	DailyQuota   int                 `json:"daily_quota"`
	TotalQuota   int                 `json:"total_quota"`
}

// ListModelsRequest represents list models request
type ListModelsRequest struct {
	OwnerID    string                 `json:"owner_id"`
	Ownership  models.ModelOwnership  `json:"ownership"`
	Visibility models.Visibility      `json:"visibility"`
	Status     models.ModelStatus     `json:"status"`
	Provider   models.ModelProvider   `json:"provider"`
	Page       int                    `json:"page"`
	PageSize   int                    `json:"page_size"`
}

// AddAPIKeyRequest represents add API key request
type AddAPIKeyRequest struct {
	UserID      string              `json:"user_id" binding:"required"`
	Provider    models.ModelProvider `json:"provider" binding:"required"`
	Name        string              `json:"name"`
	APIKey      string              `json:"api_key" binding:"required"`
	DefaultModel string             `json:"default_model"`
}

// modelService implements ModelService
type modelService struct {
	modelRepo     repository.ModelRepository
	apiKeyRepo    repository.UserAPIKeyRepository
	usageRepo     repository.UsageRepository
	priceRepo     repository.PriceTierRepository
	billingSvc    BillingService
	router        Router
	bifrostClient *bifrost.Client
	logger        *slog.Logger
}

// SetRouter sets the router for model calling
func (s *modelService) SetRouter(r Router) {
	s.router = r
}

// SetBifrostClient sets the Bifrost client for syncing models
func (s *modelService) SetBifrostClient(c *bifrost.Client) {
	s.bifrostClient = c
}

// BillingService defines billing operations interface
type BillingService interface {
	// Spend AIT tokens
	Spend(ctx context.Context, req *SpendRequest) error
	// Check balance
	GetBalance(ctx context.Context, userID string) (float64, error)
	// Record earning for model owner
	RecordEarning(ctx context.Context, req *EarningRequest) error
}

// SpendRequest represents spend request
type SpendRequest struct {
	UserID       string    `json:"user_id" binding:"required"`
	Amount       float64   `json:"amount" binding:"required"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id"`
	Description  string    `json:"description"`
	OwnerID      string    `json:"owner_id"`
}

// EarningRequest represents earning request
type EarningRequest struct {
	OwnerID      string  `json:"owner_id" binding:"required"`
	Amount       float64 `json:"amount" binding:"required"`
	ModelID      string  `json:"model_id"`
	CallerID     string  `json:"caller_id"`
	GrossAmount  float64 `json:"gross_amount"`
	PlatformFee  float64 `json:"platform_fee"`
}

// NewModelService creates a new model service
func NewModelService(
	modelRepo repository.ModelRepository,
	apiKeyRepo repository.UserAPIKeyRepository,
	usageRepo repository.UsageRepository,
	priceRepo repository.PriceTierRepository,
	billingSvc BillingService,
	logger *slog.Logger,
) ModelService {
	if logger == nil {
		logger = slog.Default()
	}
	return &modelService{
		modelRepo:  modelRepo,
		apiKeyRepo: apiKeyRepo,
		usageRepo:  usageRepo,
		priceRepo:  priceRepo,
		billingSvc: billingSvc,
		logger:     logger,
	}
}

// RegisterModel registers a new model
func (s *modelService) RegisterModel(ctx context.Context, req *RegisterModelRequest) (*models.AIModel, error) {
	capabilities := make(models.JSONB)
	for k, v := range req.Capabilities {
		capabilities[k] = v
	}
	model := &models.AIModel{
		ID:            uuid.New().String(),
		Name:          req.Name,
		Provider:      req.Provider,
		Ownership:     models.OwnershipUser,
		OwnerID:       req.OwnerID,
		DisplayName:   req.DisplayName,
		Description:   req.Description,
		Version:       req.Version,
		APIKeyID:      req.APIKeyID,
		Endpoint:      req.Endpoint,
		Status:        models.StatusPending,
		Capabilities:  capabilities,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.modelRepo.CreateModel(ctx, model); err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}

	s.logger.Info("model registered", "model_id", model.ID, "owner_id", req.OwnerID, "name", model.Name)
	return model, nil
}

// GetModel gets a model by ID
func (s *modelService) GetModel(ctx context.Context, id string) (*models.AIModel, error) {
	model, err := s.modelRepo.GetModel(ctx, id)
	if err != nil {
		return nil, err
	}
	if model == nil {
		return nil, ErrModelNotFound
	}
	return model, nil
}

// UpdateModel updates a model
func (s *modelService) UpdateModel(ctx context.Context, req *UpdateModelRequest) (*models.AIModel, error) {
	model, err := s.modelRepo.GetModel(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if model == nil {
		return nil, ErrModelNotFound
	}

	if req.DisplayName != "" {
		model.DisplayName = req.DisplayName
	}
	if req.Description != "" {
		model.Description = req.Description
	}
	if req.Status != "" {
		model.Status = req.Status
	}
	if req.PricePerToken > 0 {
		model.PricePerToken = req.PricePerToken
	}
	if req.PricePerCall > 0 {
		model.PricePerCall = req.PricePerCall
	}
	if req.MaxPricePerCall > 0 {
		model.MaxPricePerCall = req.MaxPricePerCall
	}
	if req.DailyQuota >= 0 {
		model.DailyQuota = req.DailyQuota
	}
	if req.TotalQuota >= 0 {
		model.TotalQuota = req.TotalQuota
	}
	model.UpdatedAt = time.Now()

	if err := s.modelRepo.UpdateModel(ctx, model); err != nil {
		return nil, fmt.Errorf("failed to update model: %w", err)
	}

	return model, nil
}

// DeleteModel deletes a model
func (s *modelService) DeleteModel(ctx context.Context, id string) error {
	model, err := s.modelRepo.GetModel(ctx, id)
	if err != nil {
		return err
	}
	if model == nil {
		return ErrModelNotFound
	}

	// Unshare first if shared
	if model.Visibility != models.VisibilityPrivate {
		if err := s.UnshareModel(ctx, id); err != nil {
			s.logger.Warn("failed to unshare model during delete", "model_id", id, "error", err)
		}
	}

	return s.modelRepo.DeleteModel(ctx, id)
}

// ListModels lists models with filters
func (s *modelService) ListModels(ctx context.Context, req *ListModelsRequest) ([]*models.AIModel, int64, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	return s.modelRepo.ListModels(ctx, req.OwnerID, req.Ownership, req.Visibility, req.Status, req.Page, req.PageSize)
}

// EstimateCost estimates cost for a model call
func (s *modelService) EstimateCost(ctx context.Context, modelName string, inputTokens, outputTokens int) (*models.CostEstimate, error) {
	// Find model by name
	model, err := s.modelRepo.GetModelByName(ctx, modelName, "")
	if err != nil {
		return nil, err
	}
	if model == nil {
		return nil, ErrModelNotFound
	}

	var inputCost, outputCost float64
	if model.PricePerToken > 0 {
		inputCost = float64(inputTokens) * model.PricePerToken
		outputCost = float64(outputTokens) * model.PricePerToken
	} else if model.PricePerCall > 0 {
		// Price per call covers both
		inputCost = model.PricePerCall / 2
		outputCost = model.PricePerCall / 2
	}

	return &models.CostEstimate{
		ModelID:       model.ID,
		ModelName:     model.Name,
		Provider:      string(model.Provider),
		InputTokens:   inputTokens,
		InputCost:     inputCost,
		OutputTokens:  outputTokens,
		OutputCost:    outputCost,
		TotalTokens:   inputTokens + outputTokens,
		TotalCost:     inputCost + outputCost,
		Currency:      "AIT",
		PricingModel:  string(models.PricingPerToken),
	}, nil
}

// ShareModel enables model sharing
func (s *modelService) ShareModel(ctx context.Context, modelID string, config *models.ShareConfig) error {
	model, err := s.modelRepo.GetModel(ctx, modelID)
	if err != nil {
		return err
	}
	if model == nil {
		return ErrModelNotFound
	}

	// Set defaults
	if config.OwnerShare == 0 {
		config.OwnerShare = 0.9
	}
	if config.PlatformShare == 0 {
		config.PlatformShare = 0.1
	}

	model.Visibility = models.VisibilityShared
	sharedConfig := make(models.JSONB)
	sharedConfig["enabled"] = config.Enabled
	sharedConfig["price_per_token"] = config.PricePerToken
	sharedConfig["price_per_call"] = config.PricePerCall
	sharedConfig["daily_quota"] = config.DailyQuota
	sharedConfig["total_quota"] = config.TotalQuota
	sharedConfig["allowed_users"] = config.AllowedUsers
	sharedConfig["blocked_users"] = config.BlockedUsers
	sharedConfig["min_ait_balance"] = config.MinAITBalance
	sharedConfig["owner_share"] = config.OwnerShare
	sharedConfig["platform_share"] = config.PlatformShare
	model.SharedConfig = sharedConfig

	return s.modelRepo.UpdateModel(ctx, model)
}

// UnshareModel disables model sharing
func (s *modelService) UnshareModel(ctx context.Context, modelID string) error {
	model, err := s.modelRepo.GetModel(ctx, modelID)
	if err != nil {
		return err
	}
	if model == nil {
		return ErrModelNotFound
	}

	model.Visibility = models.VisibilityPrivate
	model.SharedConfig = nil

	return s.modelRepo.UpdateModel(ctx, model)
}

// GetUsage gets usage records for a caller
func (s *modelService) GetUsage(ctx context.Context, callerID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return s.usageRepo.ListByUser(ctx, callerID, page, pageSize)
}

// GetModelUsage gets usage records for a model
func (s *modelService) GetModelUsage(ctx context.Context, modelID string, page, pageSize int) ([]*models.ModelUsageRecord, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return s.usageRepo.ListByModel(ctx, modelID, page, pageSize)
}

// AddAPIKey adds a user API key
func (s *modelService) AddAPIKey(ctx context.Context, req *AddAPIKeyRequest) (*models.UserAPIKey, error) {
	// In production, hash the API key before storing
	// For now, we'll store a hash representation
	apiKey := &models.UserAPIKey{
		ID:            uuid.New().String(),
		UserID:        req.UserID,
		Provider:      req.Provider,
		Name:          req.Name,
		APIKeyHash:    hashAPIKey(req.APIKey), // Implement proper hashing
		IsActive:      true,
		DefaultModel:  req.DefaultModel,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.apiKeyRepo.Create(ctx, apiKey); err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	s.logger.Info("API key added", "user_id", req.UserID, "provider", req.Provider)
	return apiKey, nil
}

// DeleteAPIKey deletes a user API key
func (s *modelService) DeleteAPIKey(ctx context.Context, id string) error {
	return s.apiKeyRepo.Delete(ctx, id)
}

// ListAPIKeys lists user's API keys
func (s *modelService) ListAPIKeys(ctx context.Context, userID string) ([]*models.UserAPIKey, error) {
	return s.apiKeyRepo.GetByUserID(ctx, userID)
}

// CallModel calls a model via the router
func (s *modelService) CallModel(ctx context.Context, req *models.ModelCallRequest, callerID string) (*models.ModelCallResponse, error) {
	if s.router == nil {
		return nil, fmt.Errorf("router not initialized")
	}
	return s.router.RouteAndCall(ctx, req, callerID)
}

// hashAPIKey hashes an API key using SHA-256
func hashAPIKey(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SyncFromBifrost syncs available models from Bifrost gateway
func (s *modelService) SyncFromBifrost(ctx context.Context) (int, error) {
	if s.bifrostClient == nil {
		return 0, fmt.Errorf("bifrost client not initialized")
	}

	resp, err := s.bifrostClient.ListModels(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to list models from bifrost: %w", err)
	}

	var synced int
	for _, m := range resp.Data {
		provider := models.ModelProvider(m.OwnedBy)
		if provider == "" {
			provider = models.ProviderOpenAI
		}

		// Check if model already exists
		existing, err := s.modelRepo.GetModelByName(ctx, m.ID, provider)
		if err != nil {
			s.logger.Warn("failed to check existing model", "model", m.ID, "error", err)
			continue
		}

		caps := make(models.JSONB)
		caps["text-generation"] = true

		model := &models.AIModel{
			Name:          m.ID,
			Provider:      provider,
			Ownership:     models.OwnershipPlatform,
			DisplayName:   m.ID,
			Status:        models.StatusOnline,
			Visibility:    models.VisibilityPublic,
			Capabilities:  caps,
			PricePerToken: 0,
			PricePerCall:  0,
		}

		if existing != nil {
			model.ID = existing.ID
			model.CreatedAt = existing.CreatedAt
			if err := s.modelRepo.UpdateModel(ctx, model); err != nil {
				s.logger.Warn("failed to update model from bifrost", "model", m.ID, "error", err)
				continue
			}
		} else {
			model.ID = uuid.New().String()
			model.CreatedAt = time.Now()
			if err := s.modelRepo.CreateModel(ctx, model); err != nil {
				s.logger.Warn("failed to create model from bifrost", "model", m.ID, "error", err)
				continue
			}
		}
		synced++
	}

	s.logger.Info("bifrost sync completed", "synced", synced, "total_from_bifrost", len(resp.Data))
	return synced, nil
}

// CreateModel creates a model directly (for admin use)
func (s *modelService) CreateModel(ctx context.Context, model *models.AIModel) (*models.AIModel, error) {
	if model.ID == "" {
		model.ID = uuid.New().String()
	}
	model.CreatedAt = time.Now()
	model.UpdatedAt = time.Now()

	if err := s.modelRepo.CreateModel(ctx, model); err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}

	s.logger.Info("model created", "model_id", model.ID, "name", model.Name)
	return model, nil
}

// UpdateModelFull updates a model with full object (for admin use)
func (s *modelService) UpdateModelFull(ctx context.Context, model *models.AIModel) (*models.AIModel, error) {
	model.UpdatedAt = time.Now()

	if err := s.modelRepo.UpdateModel(ctx, model); err != nil {
		return nil, fmt.Errorf("failed to update model: %w", err)
	}

	s.logger.Info("model updated", "model_id", model.ID, "name", model.Name)
	return model, nil
}

// SubmitMinerModel allows miners to submit models for approval
type MinerModelSubmissionRequest struct {
	MinerID        string   `json:"miner_id" binding:"required"`
	MinerName      string   `json:"miner_name"`
	ModelName      string   `json:"model_name" binding:"required"`
	Provider       string   `json:"provider" binding:"required"`
	DisplayName    string   `json:"display_name"`
	Description    string   `json:"description"`
	Category       string   `json:"category"`
	Capabilities   []string `json:"capabilities"`
	ContextWindow  int      `json:"context_window"`
	PricePerToken  float64  `json:"price_per_token"`
	APIEndpoint    string   `json:"api_endpoint"`
	Latency        int      `json:"latency"`
	Throughput     int      `json:"throughput"`
	MaxConcurrency int      `json:"max_concurrency"`
}

// SubmitMinerModel submits a model from a miner for admin approval
func (s *modelService) SubmitMinerModel(ctx context.Context, req *MinerModelSubmissionRequest) (*models.MinerModelSubmission, error) {
	submission := &models.MinerModelSubmission{
		ID:             uuid.New().String(),
		MinerID:        req.MinerID,
		MinerName:      req.MinerName,
		ModelName:      req.ModelName,
		Provider:       req.Provider,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		Category:       req.Category,
		Capabilities:   req.Capabilities,
		ContextWindow:  req.ContextWindow,
		PricePerToken:  req.PricePerToken,
		APIEndpoint:    req.APIEndpoint,
		Latency:        req.Latency,
		Throughput:     req.Throughput,
		MaxConcurrency: req.MaxConcurrency,
		Status:         "pending",
		SubmittedAt:    time.Now(),
	}

	if err := s.modelRepo.CreateMinerSubmission(ctx, submission); err != nil {
		return nil, fmt.Errorf("failed to create miner submission: %w", err)
	}

	s.logger.Info("miner model submitted", "submission_id", submission.ID, "miner_id", req.MinerID, "model", req.ModelName)
	return submission, nil
}

// ListMinerSubmissions lists miner model submissions
func (s *modelService) ListMinerSubmissions(ctx context.Context, status string, page, pageSize int) ([]*models.MinerModelSubmission, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return s.modelRepo.ListMinerSubmissions(ctx, status, page, pageSize)
}

// ApproveMinerModel approves a miner model submission
func (s *modelService) ApproveMinerModel(ctx context.Context, submissionID string, adminID string) error {
	submission, err := s.modelRepo.GetMinerSubmission(ctx, submissionID)
	if err != nil {
		return err
	}
	if submission == nil {
		return ErrModelNotFound
	}

	// Create the actual model
	caps := make(models.JSONB)
	for _, cap := range submission.Capabilities {
		caps[cap] = true
	}

	model := &models.AIModel{
		ID:            uuid.New().String(),
		Name:          submission.ModelName,
		Provider:      models.ModelProvider(submission.Provider),
		Ownership:     models.OwnershipShared,
		OwnerID:       submission.MinerID,
		DisplayName:   submission.DisplayName,
		Description:   submission.Description,
		ContextWindow: submission.ContextWindow,
		Capabilities:  caps,
		PricePerToken: submission.PricePerToken,
		Status:        models.StatusOnline,
		Visibility:    models.VisibilityPublic,
		Endpoint:      submission.APIEndpoint,
	}

	// Store miner-specific metadata
	metadata := map[string]interface{}{
		"category":        submission.Category,
		"capabilities":    submission.Capabilities,
		"latency":         submission.Latency,
		"throughput":      submission.Throughput,
		"max_concurrency": submission.MaxConcurrency,
		"is_miner_model":  true,
		"miner_name":      submission.MinerName,
		"submission_id":   submission.ID,
	}
	model.SharedConfig = metadata

	if err := s.modelRepo.CreateModel(ctx, model); err != nil {
		return fmt.Errorf("failed to create model from submission: %w", err)
	}

	// Update submission status
	submission.Status = "approved"
	submission.ApprovedBy = adminID
	now := time.Now()
	submission.ApprovedAt = &now
	submission.ModelID = model.ID

	if err := s.modelRepo.UpdateMinerSubmission(ctx, submission); err != nil {
		s.logger.Warn("failed to update submission status", "submission_id", submissionID, "error", err)
	}

	s.logger.Info("miner model approved", "submission_id", submissionID, "model_id", model.ID, "admin_id", adminID)
	return nil
}

// RejectMinerModel rejects a miner model submission
func (s *modelService) RejectMinerModel(ctx context.Context, submissionID string, adminID string, reason string) error {
	submission, err := s.modelRepo.GetMinerSubmission(ctx, submissionID)
	if err != nil {
		return err
	}
	if submission == nil {
		return ErrModelNotFound
	}

	submission.Status = "rejected"
	submission.RejectedBy = adminID
	rejectedAt := time.Now()
	submission.RejectedAt = &rejectedAt
	submission.RejectReason = reason

	if err := s.modelRepo.UpdateMinerSubmission(ctx, submission); err != nil {
		return fmt.Errorf("failed to update submission status: %w", err)
	}

	s.logger.Info("miner model rejected", "submission_id", submissionID, "admin_id", adminID, "reason", reason)
	return nil
}
