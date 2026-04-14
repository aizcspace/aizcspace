// Package key provides virtual API key management for the Gateway
// Supports key generation, rotation, permissions, and usage tracking
package key

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Manager manages virtual API keys
type Manager struct {
	store  KeyStore
	config *ManagerConfig
	mu     sync.RWMutex
}

// ManagerConfig configures the key manager
type ManagerConfig struct {
	// Key format
	Prefix        string        `json:"prefix"`
	Length        int           `json:"length"`
	HashAlgorithm string        `json:"hash_algorithm"`
	
	// Rotation settings
	RotationPeriod    time.Duration `json:"rotation_period"`
	ExpirationPeriod  time.Duration `json:"expiration_period"`
	
	// Rate limiting
	DefaultRateLimit  int           `json:"default_rate_limit"`
	DefaultBurst      int           `json:"default_burst"`
	
	// Security
	MaxKeysPerUser    int           `json:"max_keys_per_user"`
	RequireIPBinding  bool          `json:"require_ip_binding"`
}

// DefaultManagerConfig returns default configuration
func DefaultManagerConfig() *ManagerConfig {
	return &ManagerConfig{
		Prefix:           "gaas",
		Length:           48,
		HashAlgorithm:    "sha256",
		RotationPeriod:   90 * 24 * time.Hour, // 90 days
		ExpirationPeriod: 365 * 24 * time.Hour, // 1 year
		DefaultRateLimit: 100,
		DefaultBurst:     10,
		MaxKeysPerUser:   10,
		RequireIPBinding: false,
	}
}

// KeyStore defines the storage interface for API keys
type KeyStore interface {
	// Create stores a new key
	Create(ctx context.Context, key *VirtualKey) error
	
	// Get retrieves a key by its hash
	Get(ctx context.Context, keyHash string) (*VirtualKey, error)
	
	// GetByPrefix retrieves a key by its prefix
	GetByPrefix(ctx context.Context, prefix string) (*VirtualKey, error)
	
	// Update updates a key
	Update(ctx context.Context, key *VirtualKey) error
	
	// Delete removes a key
	Delete(ctx context.Context, keyHash string) error
	
	// List lists keys for a user
	List(ctx context.Context, userID string) ([]*VirtualKey, error)
	
	// IncrementUsage increments usage counters
	IncrementUsage(ctx context.Context, keyHash string, tokens int, cost float64) error
}

// VirtualKey represents a virtual API key
type VirtualKey struct {
	// Identification
	ID        string    `json:"id"`
	KeyHash   string    `json:"key_hash"`    // Hashed key for storage
	Prefix    string    `json:"prefix"`      // First 8 chars of key for identification
	FullKey   string    `json:"-"`           // Full key (only shown once on creation)
	
	// Ownership
	UserID         string `json:"user_id"`
	OrganizationID string `json:"organization_id,omitempty"`
	
	// Metadata
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	LastUsedAt  time.Time `json:"last_used_at"`
	
	// Status
	Status     KeyStatus `json:"status"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	RevokedBy  string     `json:"revoked_by,omitempty"`
	RevokeReason string  `json:"revoke_reason,omitempty"`
	
	// Permissions
	Permissions *KeyPermissions `json:"permissions"`
	
	// Rate limiting
	RateLimit int `json:"rate_limit"`
	Burst     int `json:"burst"`
	
	// Usage tracking
	Usage *KeyUsage `json:"usage"`
	
	// Security
	AllowedIPs    []string `json:"allowed_ips,omitempty"`
	AllowedModels []string `json:"allowed_models,omitempty"`
}

// KeyStatus represents the status of an API key
type KeyStatus string

const (
	KeyStatusActive   KeyStatus = "active"
	KeyStatusInactive KeyStatus = "inactive"
	KeyStatusRevoked  KeyStatus = "revoked"
	KeyStatusExpired  KeyStatus = "expired"
)

// KeyPermissions defines what an API key can do
type KeyPermissions struct {
	// Model access
	AllowedModels []string `json:"allowed_models,omitempty"`
	BlockedModels []string `json:"blocked_models,omitempty"`
	
	// Feature access
	AllowChat       bool `json:"allow_chat"`
	AllowEmbeddings bool `json:"allow_embeddings"`
	AllowImages     bool `json:"allow_images"`
	AllowAudio      bool `json:"allow_audio"`
	AllowMCP        bool `json:"allow_mcp"`
	
	// Admin features
	AllowKeyManagement bool `json:"allow_key_management"`
	AllowBilling       bool `json:"allow_billing"`
	AllowAdmin         bool `json:"allow_admin"`
}

// DefaultKeyPermissions returns default permissions
func DefaultKeyPermissions() *KeyPermissions {
	return &KeyPermissions{
		AllowChat:       true,
		AllowEmbeddings: true,
		AllowImages:     false,
		AllowAudio:      false,
		AllowMCP:        false,
		AllowKeyManagement: false,
		AllowBilling:    false,
		AllowAdmin:      false,
	}
}

// KeyUsage tracks usage statistics
type KeyUsage struct {
	TotalRequests  int64   `json:"total_requests"`
	TotalTokens    int64   `json:"total_tokens"`
	TotalCost      float64 `json:"total_cost"`
	TodayRequests  int64   `json:"today_requests"`
	TodayTokens    int64   `json:"today_tokens"`
	TodayCost      float64 `json:"today_cost"`
	MonthRequests  int64   `json:"month_requests"`
	MonthTokens    int64   `json:"month_tokens"`
	MonthCost      float64 `json:"month_cost"`
}

// NewManager creates a new key manager
func NewManager(store KeyStore, config *ManagerConfig) *Manager {
	if config == nil {
		config = DefaultManagerConfig()
	}
	
	return &Manager{
		store:  store,
		config: config,
	}
}

// CreateKey creates a new virtual API key
func (m *Manager) CreateKey(ctx context.Context, userID string, req *CreateKeyRequest) (*VirtualKey, string, error) {
	// Check key limit
	existingKeys, err := m.store.List(ctx, userID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to list existing keys: %w", err)
	}
	
	activeCount := 0
	for _, k := range existingKeys {
		if k.Status == KeyStatusActive {
			activeCount++
		}
	}
	
	if activeCount >= m.config.MaxKeysPerUser {
		return nil, "", fmt.Errorf("maximum number of keys (%d) reached", m.config.MaxKeysPerUser)
	}
	
	// Generate key
	fullKey, err := m.generateKey()
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate key: %w", err)
	}
	
	// Hash key for storage
	keyHash := m.hashKey(fullKey)
	prefix := fullKey[:8]
	
	// Set defaults
	now := time.Now()
	permissions := req.Permissions
	if permissions == nil {
		permissions = DefaultKeyPermissions()
	}
	
	rateLimit := req.RateLimit
	if rateLimit == 0 {
		rateLimit = m.config.DefaultRateLimit
	}
	
	burst := req.Burst
	if burst == 0 {
		burst = m.config.DefaultBurst
	}
	
	key := &VirtualKey{
		ID:             generateID(),
		KeyHash:        keyHash,
		Prefix:         prefix,
		FullKey:        fullKey,
		UserID:         userID,
		OrganizationID: req.OrganizationID,
		Name:           req.Name,
		Description:    req.Description,
		CreatedAt:      now,
		UpdatedAt:      now,
		ExpiresAt:      now.Add(m.config.ExpirationPeriod),
		Status:         KeyStatusActive,
		Permissions:    permissions,
		RateLimit:      rateLimit,
		Burst:          burst,
		Usage:          &KeyUsage{},
		AllowedIPs:     req.AllowedIPs,
		AllowedModels:  req.AllowedModels,
	}
	
	if err := m.store.Create(ctx, key); err != nil {
		return nil, "", fmt.Errorf("failed to store key: %w", err)
	}
	
	// Return key without FullKey field populated in struct
	keyCopy := *key
	keyCopy.FullKey = ""
	
	return &keyCopy, fullKey, nil
}

// CreateKeyRequest contains parameters for creating a key
type CreateKeyRequest struct {
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	OrganizationID string          `json:"organization_id,omitempty"`
	Permissions    *KeyPermissions `json:"permissions,omitempty"`
	RateLimit      int             `json:"rate_limit,omitempty"`
	Burst          int             `json:"burst,omitempty"`
	AllowedIPs     []string        `json:"allowed_ips,omitempty"`
	AllowedModels  []string        `json:"allowed_models,omitempty"`
	ExpiresAt      *time.Time      `json:"expires_at,omitempty"`
}

// ValidateKey validates and retrieves key information
func (m *Manager) ValidateKey(ctx context.Context, key string) (*VirtualKey, error) {
	// Hash the provided key
	keyHash := m.hashKey(key)
	
	// Retrieve from store
	virtualKey, err := m.store.Get(ctx, keyHash)
	if err != nil {
		return nil, ErrInvalidKey
	}
	
	// Check status
	if virtualKey.Status != KeyStatusActive {
		return nil, fmt.Errorf("key is %s", virtualKey.Status)
	}
	
	// Check expiration
	if time.Now().After(virtualKey.ExpiresAt) {
		virtualKey.Status = KeyStatusExpired
		m.store.Update(ctx, virtualKey)
		return nil, ErrKeyExpired
	}
	
	// Update last used
	virtualKey.LastUsedAt = time.Now()
	m.store.Update(ctx, virtualKey)
	
	return virtualKey, nil
}

// RevokeKey revokes an API key
func (m *Manager) RevokeKey(ctx context.Context, keyHash, revokedBy, reason string) error {
	key, err := m.store.Get(ctx, keyHash)
	if err != nil {
		return err
	}
	
	if key.Status == KeyStatusRevoked {
		return errors.New("key is already revoked")
	}
	
	now := time.Now()
	key.Status = KeyStatusRevoked
	key.RevokedAt = &now
	key.RevokedBy = revokedBy
	key.RevokeReason = reason
	key.UpdatedAt = now
	
	return m.store.Update(ctx, key)
}

// RotateKey rotates an API key (creates new, revokes old)
func (m *Manager) RotateKey(ctx context.Context, keyHash string) (*VirtualKey, string, error) {
	oldKey, err := m.store.Get(ctx, keyHash)
	if err != nil {
		return nil, "", err
	}
	
	// Create new key with same permissions
	req := &CreateKeyRequest{
		Name:           oldKey.Name + " (rotated)",
		Description:    oldKey.Description,
		OrganizationID: oldKey.OrganizationID,
		Permissions:    oldKey.Permissions,
		RateLimit:      oldKey.RateLimit,
		Burst:          oldKey.Burst,
		AllowedIPs:     oldKey.AllowedIPs,
		AllowedModels:  oldKey.AllowedModels,
	}
	
	newKey, fullKey, err := m.CreateKey(ctx, oldKey.UserID, req)
	if err != nil {
		return nil, "", err
	}
	
	// Revoke old key
	if err := m.RevokeKey(ctx, keyHash, "system", "rotated"); err != nil {
		// Log error but don't fail
	}
	
	return newKey, fullKey, nil
}

// GetKey retrieves key information by hash
func (m *Manager) GetKey(ctx context.Context, keyHash string) (*VirtualKey, error) {
	return m.store.Get(ctx, keyHash)
}

// GetKeyByPrefix retrieves key information by prefix
func (m *Manager) GetKeyByPrefix(ctx context.Context, prefix string) (*VirtualKey, error) {
	return m.store.GetByPrefix(ctx, prefix)
}

// ListKeys lists all keys for a user
func (m *Manager) ListKeys(ctx context.Context, userID string) ([]*VirtualKey, error) {
	return m.store.List(ctx, userID)
}

// UpdateKey updates key metadata
func (m *Manager) UpdateKey(ctx context.Context, keyHash string, updates *UpdateKeyRequest) error {
	key, err := m.store.Get(ctx, keyHash)
	if err != nil {
		return err
	}
	
	if updates.Name != "" {
		key.Name = updates.Name
	}
	if updates.Description != "" {
		key.Description = updates.Description
	}
	if updates.Permissions != nil {
		key.Permissions = updates.Permissions
	}
	if updates.RateLimit > 0 {
		key.RateLimit = updates.RateLimit
	}
	if updates.Burst > 0 {
		key.Burst = updates.Burst
	}
	if len(updates.AllowedIPs) > 0 {
		key.AllowedIPs = updates.AllowedIPs
	}
	if len(updates.AllowedModels) > 0 {
		key.AllowedModels = updates.AllowedModels
	}
	
	key.UpdatedAt = time.Now()
	return m.store.Update(ctx, key)
}

// UpdateKeyRequest contains fields that can be updated
type UpdateKeyRequest struct {
	Name          string          `json:"name,omitempty"`
	Description   string          `json:"description,omitempty"`
	Permissions   *KeyPermissions `json:"permissions,omitempty"`
	RateLimit     int             `json:"rate_limit,omitempty"`
	Burst         int             `json:"burst,omitempty"`
	AllowedIPs    []string        `json:"allowed_ips,omitempty"`
	AllowedModels []string        `json:"allowed_models,omitempty"`
}

// RecordUsage records usage for a key
func (m *Manager) RecordUsage(ctx context.Context, keyHash string, tokens int, cost float64) error {
	return m.store.IncrementUsage(ctx, keyHash, tokens, cost)
}

// CheckPermission checks if a key has a specific permission
func (m *Manager) CheckPermission(key *VirtualKey, permission string) bool {
	if key.Permissions == nil {
		return false
	}
	
	switch permission {
	case "chat":
		return key.Permissions.AllowChat
	case "embeddings":
		return key.Permissions.AllowEmbeddings
	case "images":
		return key.Permissions.AllowImages
	case "audio":
		return key.Permissions.AllowAudio
	case "mcp":
		return key.Permissions.AllowMCP
	case "key_management":
		return key.Permissions.AllowKeyManagement
	case "billing":
		return key.Permissions.AllowBilling
	case "admin":
		return key.Permissions.AllowAdmin
	default:
		return false
	}
}

// CheckModelAccess checks if a key can access a specific model
func (m *Manager) CheckModelAccess(key *VirtualKey, model string) bool {
	// Check blocked models
	for _, blocked := range key.Permissions.BlockedModels {
		if blocked == model || strings.HasSuffix(model, blocked) {
			return false
		}
	}
	
	// Check allowed models
	if len(key.Permissions.AllowedModels) > 0 {
		for _, allowed := range key.Permissions.AllowedModels {
			if allowed == model || strings.HasSuffix(model, allowed) {
				return true
			}
		}
		return false
	}
	
	// Check key-specific allowed models
	if len(key.AllowedModels) > 0 {
		for _, allowed := range key.AllowedModels {
			if allowed == model {
				return true
			}
		}
		return false
	}
	
	return true
}

// CheckIPAllowed checks if an IP is allowed for this key
func (m *Manager) CheckIPAllowed(key *VirtualKey, ip string) bool {
	if !m.config.RequireIPBinding || len(key.AllowedIPs) == 0 {
		return true
	}
	
	for _, allowed := range key.AllowedIPs {
		if allowed == ip {
			return true
		}
	}
	
	return false
}

// generateKey generates a new API key
func (m *Manager) generateKey() (string, error) {
	// Generate random bytes
	bytes := make([]byte, m.config.Length/2)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	
	// Encode to hex
	randomPart := hex.EncodeToString(bytes)
	
	// Format: prefix_randompart
	return fmt.Sprintf("%s_%s", m.config.Prefix, randomPart), nil
}

// hashKey hashes an API key for storage
func (m *Manager) hashKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

// generateID generates a unique ID
func generateID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// Common errors
var (
	ErrInvalidKey = errors.New("invalid API key")
	ErrKeyExpired = errors.New("API key has expired")
	ErrKeyRevoked = errors.New("API key has been revoked")
)
