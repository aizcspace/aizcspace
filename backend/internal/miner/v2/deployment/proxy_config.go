// Package deployment provides proxy configuration for miner pods
package deployment

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ProxyConfigManager manages proxy configuration for miner pods
type ProxyConfigManager struct {
	db        *gorm.DB
	gatewayURL string // Proxy Gateway URL
}

// MinerProxyConfig holds proxy configuration for a miner
type MinerProxyConfig struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	MinerID         string    `json:"miner_id" gorm:"index;not null"`
	PodID           string    `json:"pod_id" gorm:"index"`

	// Gateway connection
	GatewayHost     string    `json:"gateway_host"`
	GatewayPort     int       `json:"gateway_port"`
	APIKey          string    `json:"api_key"`           // Encrypted

	// Usage limits
	BandwidthLimitGB int64    `json:"bandwidth_limit_gb"`
	CurrentUsageGB   int64    `json:"current_usage_gb"`

	// Status
	Status          string    `json:"status"` // active, suspended, expired
	LastUsedAt      *time.Time `json:"last_used_at"`
	ExpiresAt       *time.Time `json:"expires_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// NewProxyConfigManager creates a new proxy config manager
func NewProxyConfigManager(db *gorm.DB, gatewayURL string) *ProxyConfigManager {
	return &ProxyConfigManager{
		db:         db,
		gatewayURL: gatewayURL,
	}
}

// CreateProxyConfig creates proxy configuration for a miner
func (m *ProxyConfigManager) CreateProxyConfig(ctx context.Context, minerID string, bandwidthLimitGB int64) (*MinerProxyConfig, string, error) {
	// Call proxy gateway to generate API key
	// In production, this would call the gateway API
	apiKey, err := m.generateAPIKey(minerID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate API key: %w", err)
	}

	config := &MinerProxyConfig{
		ID:               generateID(),
		MinerID:          minerID,
		GatewayHost:      m.gatewayURL,
		GatewayPort:      8080,
		APIKey:           encryptAPIKey(apiKey),
		BandwidthLimitGB: bandwidthLimitGB,
		Status:           "active",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := m.db.Create(config).Error; err != nil {
		return nil, "", err
	}

	return config, apiKey, nil
}

// GetProxyConfigForPod gets or creates proxy config for a pod
func (m *ProxyConfigManager) GetProxyConfigForPod(ctx context.Context, minerID, podID string) (*MinerProxyConfig, string, error) {
	var config MinerProxyConfig
	if err := m.db.Where("miner_id = ? AND pod_id = ?", minerID, podID).First(&config).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create new config
			return m.CreateProxyConfig(ctx, minerID, 100) // 100GB default
		}
		return nil, "", err
	}

	// Decrypt and return API key
	apiKey := decryptAPIKey(config.APIKey)
	return &config, apiKey, nil
}

// BuildPodEnvVars builds environment variables for miner pod
func (m *ProxyConfigManager) BuildPodEnvVars(config *MinerProxyConfig, apiKey string) []EnvVar {
	return []EnvVar{
		{
			Name:  "HTTP_PROXY",
			Value: fmt.Sprintf("http://%s:%d", config.GatewayHost, config.GatewayPort),
		},
		{
			Name:  "HTTPS_PROXY",
			Value: fmt.Sprintf("http://%s:%d", config.GatewayHost, config.GatewayPort),
		},
		{
			Name:  "MINER_API_KEY",
			Value: apiKey,
		},
		{
			Name:  "PROXY_GATEWAY_URL",
			Value: fmt.Sprintf("http://%s:%d", config.GatewayHost, config.GatewayPort),
		},
		{
			Name:  "MINER_ID",
			Value: config.MinerID,
		},
		{
			Name:  "BANDWIDTH_LIMIT_GB",
			Value: fmt.Sprintf("%d", config.BandwidthLimitGB),
		},
	}
}

// EnvVar represents a Kubernetes environment variable
type EnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// generateAPIKey generates a new API key via proxy gateway
func (m *ProxyConfigManager) generateAPIKey(minerID string) (string, error) {
	// In production, call proxy gateway API
	// For now, generate locally
	key := fmt.Sprintf("sk-miner-%s-%d", minerID[:8], time.Now().Unix())
	return key, nil
}

func encryptAPIKey(key string) string {
	// Simple base64 encoding - use proper encryption in production
	return base64.StdEncoding.EncodeToString([]byte(key))
}

func decryptAPIKey(encrypted string) string {
	data, _ := base64.StdEncoding.DecodeString(encrypted)
	return string(data)
}

// RotateAPIKey rotates the API key for a miner
func (m *ProxyConfigManager) RotateAPIKey(ctx context.Context, minerID string) (*MinerProxyConfig, string, error) {
	var config MinerProxyConfig
	if err := m.db.Where("miner_id = ?", minerID).First(&config).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, "", fmt.Errorf("proxy config not found for miner %s", minerID)
		}
		return nil, "", err
	}

	// Generate new API key
	newAPIKey, err := m.generateAPIKey(minerID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate new API key: %w", err)
	}

	// Update config with new key
	config.APIKey = encryptAPIKey(newAPIKey)
	config.UpdatedAt = time.Now()

	if err := m.db.Save(&config).Error; err != nil {
		return nil, "", err
	}

	return &config, newAPIKey, nil
}

func generateID() string {
	return fmt.Sprintf("pxy-%d", time.Now().Unix())
}
