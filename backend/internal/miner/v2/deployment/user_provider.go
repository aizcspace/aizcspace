// Package deployment provides user-level provider management
// Each user is registered as a single provider in Bifrost with multiple models
package deployment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"gorm.io/gorm"
)

// UserProviderManager manages user as a provider in Bifrost
type UserProviderManager struct {
	db         *gorm.DB
	bifrostURL string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

// NewUserProviderManager creates a new user provider manager
func NewUserProviderManager(db *gorm.DB, bifrostURL, apiKey string, logger *slog.Logger) *UserProviderManager {
	if bifrostURL == "" {
		bifrostURL = "http://gaas-bifrost-gateway.gaas-platform.svc.cluster.local:8080"
	}
	return &UserProviderManager{
		db:         db,
		bifrostURL: bifrostURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     logger,
	}
}

// UserProviderRegistration represents a user registered as a provider
type UserProviderRegistration struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	UserID   string `json:"user_id" gorm:"uniqueIndex;size:64;not null"`
	UserName string `json:"user_name" gorm:"size:128"`

	// Provider info in Bifrost
	ProviderID   string `json:"provider_id" gorm:"size:64"`   // Bifrost provider ID
	ProviderName string `json:"provider_name" gorm:"size:128"` // Display name

	// Connection info
	Endpoint    string `json:"endpoint" gorm:"size:512"`
	Status      string `json:"status" gorm:"size:16;default:'inactive'"` // active, inactive, suspended

	// Stats
	TotalModels   int   `json:"total_models" gorm:"default:0"`
	ActiveModels  int   `json:"active_models" gorm:"default:0"`
	TotalRequests int64 `json:"total_requests" gorm:"default:0"`

	// Timestamps
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	SyncedAt  *time.Time `json:"synced_at,omitempty"`
}

// TableName returns table name
func (UserProviderRegistration) TableName() string {
	return "user_provider_registrations"
}

// RegisterUserAsProvider registers a user as a provider in Bifrost
func (upm *UserProviderManager) RegisterUserAsProvider(ctx context.Context, userID, userName string, podEndpoint string) (*UserProviderRegistration, error) {
	// Check if already registered
	var existing UserProviderRegistration
	err := upm.db.Where("user_id = ?", userID).First(&existing).Error
	if err == nil {
		// Already registered, update
		return upm.updateProvider(ctx, &existing, podEndpoint)
	}

	// Create new registration
	reg := &UserProviderRegistration{
		UserID:       userID,
		UserName:     userName,
		ProviderID:   fmt.Sprintf("user-%s", userID),
		ProviderName: userName,
		Endpoint:     podEndpoint,
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Register with Bifrost
	if err := upm.registerWithBifrost(ctx, reg); err != nil {
		return nil, fmt.Errorf("register with bifrost: %w", err)
	}

	// Save to database
	if err := upm.db.Create(reg).Error; err != nil {
		return nil, fmt.Errorf("save registration: %w", err)
	}

	upm.logger.Info("user registered as provider",
		"user_id", userID,
		"provider_id", reg.ProviderID,
		"endpoint", podEndpoint,
	)

	return reg, nil
}

// UpdateProviderModels updates the models offered by this provider
func (upm *UserProviderManager) UpdateProviderModels(ctx context.Context, userID string, models []ModelPriceInfo) error {
	var reg UserProviderRegistration
	if err := upm.db.Where("user_id = ?", userID).First(&reg).Error; err != nil {
		return fmt.Errorf("provider not found: %w", err)
	}

	// Build model list for Bifrost
	var bifrostModels []BifrostModel
	for _, m := range models {
		bifrostModels = append(bifrostModels, BifrostModel{
			ID:          m.ModelID,
			Name:        m.ModelName,
			Provider:    reg.ProviderID,
			InputPrice:  m.InputPrice,
			OutputPrice: m.OutputPrice,
			Currency:    "AIT",
		})
	}

	// Update Bifrost
	if err := upm.updateBifrostModels(ctx, reg.ProviderID, bifrostModels); err != nil {
		return fmt.Errorf("update bifrost models: %w", err)
	}

	// Update stats
	reg.TotalModels = len(models)
	reg.ActiveModels = len(models)
	reg.UpdatedAt = time.Now()

	if err := upm.db.Save(&reg).Error; err != nil {
		return err
	}

	upm.logger.Info("provider models updated",
		"user_id", userID,
		"models", len(models),
	)

	return nil
}

// UnregisterUserProvider unregisters a user from Bifrost
func (upm *UserProviderManager) UnregisterUserProvider(ctx context.Context, userID string) error {
	var reg UserProviderRegistration
	if err := upm.db.Where("user_id = ?", userID).First(&reg).Error; err != nil {
		return err
	}

	// Unregister from Bifrost
	url := fmt.Sprintf("%s/v1/admin/providers/%s", upm.bifrostURL, reg.ProviderID)
	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+upm.apiKey)

	resp, err := upm.httpClient.Do(req)
	if err != nil {
		upm.logger.Warn("failed to unregister from bifrost", "error", err)
	} else {
		resp.Body.Close()
	}

	// Update status
	reg.Status = "inactive"
	reg.UpdatedAt = time.Now()
	upm.db.Save(&reg)

	upm.logger.Info("user provider unregistered", "user_id", userID)
	return nil
}

// GetUserProvider gets provider registration for a user
func (upm *UserProviderManager) GetUserProvider(userID string) (*UserProviderRegistration, error) {
	var reg UserProviderRegistration
	if err := upm.db.Where("user_id = ?", userID).First(&reg).Error; err != nil {
		return nil, err
	}
	return &reg, nil
}

// ListActiveProviders lists all active providers
func (upm *UserProviderManager) ListActiveProviders() ([]*UserProviderRegistration, error) {
	var regs []*UserProviderRegistration
	if err := upm.db.Where("status = ?", "active").Find(&regs).Error; err != nil {
		return nil, err
	}
	return regs, nil
}

// registerWithBifrost registers the user as a provider with Bifrost
func (upm *UserProviderManager) registerWithBifrost(ctx context.Context, reg *UserProviderRegistration) error {
	bifrostReq := BifrostProviderRequest{
		ID:       reg.ProviderID,
		Name:     reg.ProviderName,
		Type:     "miner",
		Endpoint: reg.Endpoint,
		Auth: BifrostAuthConfig{
			Type:   "bearer",
			Header: "Authorization",
			Prefix: "Bearer",
		},
		RateLimits: BifrostRateLimits{
			RequestsPerMinute: 60,
			RequestsPerHour:   1000,
			RequestsPerDay:    10000,
		},
		HealthCheck: BifrostHealthCheck{
			Enabled:  true,
			Interval: "30s",
			Timeout:  "5s",
			Path:     "/health",
		},
		Metadata: map[string]string{
			"user_id":    reg.UserID,
			"user_name":  reg.UserName,
			"provider_type": "user",
		},
	}

	url := fmt.Sprintf("%s/v1/admin/providers", upm.bifrostURL)
	body, _ := json.Marshal(bifrostReq)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+upm.apiKey)

	resp, err := upm.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("bifrost registration failed: %d", resp.StatusCode)
	}

	now := time.Now()
	reg.SyncedAt = &now
	return nil
}

// updateProvider updates an existing provider
func (upm *UserProviderManager) updateProvider(ctx context.Context, reg *UserProviderRegistration, newEndpoint string) (*UserProviderRegistration, error) {
	reg.Endpoint = newEndpoint
	reg.Status = "active"
	reg.UpdatedAt = time.Now()

	// Re-register with Bifrost (update endpoint)
	if err := upm.registerWithBifrost(ctx, reg); err != nil {
		return nil, err
	}

	if err := upm.db.Save(reg).Error; err != nil {
		return nil, err
	}

	return reg, nil
}

// updateBifrostModels updates models in Bifrost
func (upm *UserProviderManager) updateBifrostModels(ctx context.Context, providerID string, models []BifrostModel) error {
	url := fmt.Sprintf("%s/v1/admin/providers/%s/models", upm.bifrostURL, providerID)
	body, _ := json.Marshal(models)

	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+upm.apiKey)

	resp, err := upm.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("update models failed: %d", resp.StatusCode)
	}

	return nil
}

// BifrostProviderRequest represents registration request to Bifrost
type BifrostProviderRequest struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Endpoint    string            `json:"endpoint"`
	Models      []BifrostModel    `json:"models,omitempty"`
	Auth        BifrostAuthConfig `json:"auth"`
	RateLimits  BifrostRateLimits `json:"rate_limits"`
	HealthCheck BifrostHealthCheck `json:"health_check"`
	Metadata    map[string]string `json:"metadata"`
}

// BifrostModel represents a model in Bifrost
type BifrostModel struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Provider    string  `json:"provider"`
	InputPrice  float64 `json:"input_price_per_1k"`
	OutputPrice float64 `json:"output_price_per_1k"`
	Currency    string  `json:"currency"`
}

// BifrostAuthConfig represents auth config
type BifrostAuthConfig struct {
	Type   string `json:"type"`
	Header string `json:"header"`
	Prefix string `json:"prefix"`
}

// BifrostRateLimits represents rate limits
type BifrostRateLimits struct {
	RequestsPerMinute int `json:"requests_per_minute"`
	RequestsPerHour   int `json:"requests_per_hour"`
	RequestsPerDay    int `json:"requests_per_day"`
}

// BifrostHealthCheck represents health check config
type BifrostHealthCheck struct {
	Enabled  bool   `json:"enabled"`
	Interval string `json:"interval"`
	Timeout  string `json:"timeout"`
	Path     string `json:"path"`
}

// ModelPriceInfo represents model pricing info
type ModelPriceInfo struct {
	ModelID      string  `json:"model_id"`
	ModelName    string  `json:"model_name"`
	InputPrice   float64 `json:"input_price"`
	OutputPrice  float64 `json:"output_price"`
	MinerDiscount float64 `json:"miner_discount"`
}
