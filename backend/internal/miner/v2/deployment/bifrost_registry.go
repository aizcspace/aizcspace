// Package deployment provides Bifrost service registration
package deployment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// BifrostRegistry handles registration with Bifrost Gateway
type BifrostRegistry struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

// ProviderRegistration represents a provider registration request
type ProviderRegistration struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Endpoint    string            `json:"endpoint"`
	Models      []ModelInfo       `json:"models"`
	Auth        AuthConfig        `json:"auth"`
	RateLimits  RateLimitConfig   `json:"rate_limits"`
	HealthCheck HealthCheckConfig `json:"health_check"`
	Metadata    map[string]string `json:"metadata"`
}

// ModelInfo represents a model provided by the miner
type ModelInfo struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Provider string  `json:"provider"`
	Pricing  Pricing `json:"pricing"`
}

// Pricing represents model pricing
type Pricing struct {
	InputPrice  float64 `json:"input_price_per_1k"`
	OutputPrice float64 `json:"output_price_per_1k"`
	Currency    string  `json:"currency"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	Type   string `json:"type"`
	Header string `json:"header"`
	Prefix string `json:"prefix"`
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	RequestsPerMinute int `json:"requests_per_minute"`
	RequestsPerHour   int `json:"requests_per_hour"`
	RequestsPerDay    int `json:"requests_per_day"`
}

// HealthCheckConfig represents health check configuration
type HealthCheckConfig struct {
	Enabled  bool   `json:"enabled"`
	Interval string `json:"interval"`
	Timeout  string `json:"timeout"`
	Path     string `json:"path"`
}

// NewBifrostRegistry creates a new Bifrost registry client
func NewBifrostRegistry(baseURL, apiKey string, logger *slog.Logger) *BifrostRegistry {
	if baseURL == "" {
		baseURL = "http://gaas-bifrost-gateway.gaas-platform.svc.cluster.local:8080"
	}

	return &BifrostRegistry{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     logger,
	}
}

// RegisterMiner registers a miner as a provider with Bifrost
func (r *BifrostRegistry) RegisterMiner(ctx context.Context, config *MinerPodConfig) error {
	registration := r.buildRegistration(config)

	url := fmt.Sprintf("%s/v1/admin/providers", r.baseURL)

	body, err := json.Marshal(registration)
	if err != nil {
		return fmt.Errorf("marshal registration: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.apiKey)

	r.logger.Info("registering miner with Bifrost",
		"miner_id", config.MinerID,
		"endpoint", registration.Endpoint,
		"models", len(registration.Models),
	)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("register request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("registration failed: status %d", resp.StatusCode)
	}

	r.logger.Info("miner registered successfully", "miner_id", config.MinerID)
	return nil
}

// UnregisterMiner unregisters a miner from Bifrost
func (r *BifrostRegistry) UnregisterMiner(ctx context.Context, minerID string) error {
	url := fmt.Sprintf("%s/v1/admin/providers/%s", r.baseURL, minerID)

	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+r.apiKey)

	r.logger.Info("unregistering miner from Bifrost", "miner_id", minerID)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("unregister request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("unregistration failed: status %d", resp.StatusCode)
	}

	r.logger.Info("miner unregistered successfully", "miner_id", minerID)
	return nil
}

// UpdateMiner updates miner registration
func (r *BifrostRegistry) UpdateMiner(ctx context.Context, config *MinerPodConfig) error {
	registration := r.buildRegistration(config)

	url := fmt.Sprintf("%s/v1/admin/providers/%s", r.baseURL, config.MinerID)

	body, err := json.Marshal(registration)
	if err != nil {
		return fmt.Errorf("marshal registration: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.apiKey)

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("update request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("update failed: status %d", resp.StatusCode)
	}

	return nil
}

// CheckHealth checks if Bifrost is healthy
func (r *BifrostRegistry) CheckHealth(ctx context.Context) error {
	url := fmt.Sprintf("%s/health", r.baseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bifrost health check failed: %d", resp.StatusCode)
	}

	return nil
}

// buildRegistration builds a ProviderRegistration from MinerPodConfig
func (r *BifrostRegistry) buildRegistration(config *MinerPodConfig) *ProviderRegistration {
	// Build model list
	var models []ModelInfo
	for _, provider := range config.Providers {
		if !provider.Enabled {
			continue
		}

		for _, modelID := range provider.Models {
			models = append(models, ModelInfo{
				ID:       modelID,
				Name:     modelID,
				Provider: provider.Name,
				Pricing: Pricing{
					InputPrice:  0.001, // Default pricing
					OutputPrice: 0.002,
					Currency:    "AIT",
				},
			})
		}
	}

	// Build endpoint URL
	endpoint := fmt.Sprintf("http://miner-pod-%s-service.gaas-miners.svc.cluster.local", config.MinerID)
	if config.BifrostURL != "" {
		// If external access is needed, use Ingress URL
		endpoint = fmt.Sprintf("https://miner-%s.gaas.aizcspace.com", config.MinerID)
	}

	return &ProviderRegistration{
		Name:     config.MinerID,
		Type:     "miner",
		Endpoint: endpoint,
		Models:   models,
		Auth: AuthConfig{
			Type:   "bearer",
			Header: "Authorization",
			Prefix: "Bearer",
		},
		RateLimits: RateLimitConfig{
			RequestsPerMinute: 60,
			RequestsPerHour:   1000,
			RequestsPerDay:    10000,
		},
		HealthCheck: HealthCheckConfig{
			Enabled:  true,
			Interval: "30s",
			Timeout:  "5s",
			Path:     "/health",
		},
		Metadata: map[string]string{
			"miner_id": config.MinerID,
			"user_id":  config.UserID,
			"mode":     config.Mode,
		},
	}
}

// RegisterMinerPod creates a miner pod and registers USER (not pod) as a provider with Bifrost
// Flow: User (as Provider) -> POD -> AI accounts -> Bifrost routes to user's models
func (m *CLIPROXYPodManager) RegisterMinerPod(ctx context.Context, userID, userName string, config *MinerPodConfig) (*UserProviderRegistration, error) {
	// 1. Create the pod infrastructure
	if err := m.CreateMinerPod(ctx, config); err != nil {
		return nil, fmt.Errorf("create miner pod: %w", err)
	}

	// 2. Wait for pod to be ready
	if err := m.waitForPodReady(ctx, config.MinerID, 60*time.Second); err != nil {
		return nil, fmt.Errorf("wait for pod ready: %w", err)
	}

	// 3. Build endpoint for this POD
	podEndpoint := fmt.Sprintf("http://miner-pod-%s-service.gaas-miners.svc.cluster.local", config.MinerID)

	// 4. Register USER as a provider (not the POD)
	// One user = One provider, can have multiple PODs and accounts
	userProviderMgr := NewUserProviderManager(nil, m.bifrostURL, "", slog.Default())
	reg, err := userProviderMgr.RegisterUserAsProvider(ctx, userID, userName, podEndpoint)
	if err != nil {
		// Log warning but don't fail - pod is still usable
		slog.Warn("failed to register user as provider, pod is still active",
			"user_id", userID,
			"miner_id", config.MinerID,
			"error", err,
		)
		return nil, fmt.Errorf("register user as provider: %w", err)
	}

	slog.Info("user registered as provider with POD",
		"user_id", userID,
		"provider_id", reg.ProviderID,
		"pod_id", config.MinerID,
	)

	return reg, nil
}

// waitForPodReady waits for a pod to be ready
func (m *CLIPROXYPodManager) waitForPodReady(ctx context.Context, minerID string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for pod")
		case <-ticker.C:
			status, err := m.GetMinerPodStatus(ctx, minerID)
			if err != nil {
				continue
			}
			if status.ReadyReplicas > 0 {
				return nil
			}
		}
	}
}

// UnregisterMinerPod unregisters a miner from Bifrost and deletes the pod
func (m *CLIPROXYPodManager) UnregisterMinerPod(ctx context.Context, minerID string) error {
	// 1. Unregister from Bifrost
	registry := NewBifrostRegistry(m.bifrostURL, "", nil)
	if err := registry.UnregisterMiner(ctx, minerID); err != nil {
		slog.Warn("failed to unregister from Bifrost",
			"miner_id", minerID,
			"error", err,
		)
	}

	// 2. Delete the pod
	if err := m.DeleteMinerPod(ctx, minerID); err != nil {
		return fmt.Errorf("delete miner pod: %w", err)
	}

	return nil
}
