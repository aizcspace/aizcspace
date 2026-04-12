// Package oauth provides OAuth authentication for AI provider accounts
package oauth

import (
	"time"
)

// Provider represents an OAuth provider configuration
type Provider struct {
	Name          string            `json:"name" yaml:"name"`           // openai, anthropic, gemini
	ClientID      string            `json:"client_id" yaml:"client_id"`
	ClientSecret  string            `json:"client_secret" yaml:"client_secret"`
	AuthorizeURL  string            `json:"authorize_url" yaml:"authorize_url"`
	TokenURL      string            `json:"token_url" yaml:"token_url"`
	Scopes        string            `json:"scopes" yaml:"scopes"`
	RedirectURI   string            `json:"redirect_uri" yaml:"redirect_uri"`
	UserInfoURL   string            `json:"user_info_url" yaml:"user_info_url"` // Optional
	Extra         map[string]string `json:"extra" yaml:"extra"`                   // Provider-specific config
}

// Session represents an OAuth session for PKCE flow
type Session struct {
	ID           string    `json:"id" redis:"id"`
	MinerID      string    `json:"miner_id" redis:"miner_id"`
	Provider     string    `json:"provider" redis:"provider"`
	State        string    `json:"state" redis:"state"`
	CodeVerifier string    `json:"code_verifier" redis:"code_verifier"`
	RedirectURI  string    `json:"redirect_uri" redis:"redirect_uri"`
	ProxyURL     string    `json:"proxy_url" redis:"proxy_url"`
	Status       string    `json:"status" redis:"status"` // pending, completed, expired
	AccountID    string    `json:"account_id" redis:"account_id"`
	CreatedAt    time.Time `json:"created_at" redis:"created_at"`
	ExpiresAt    time.Time `json:"expires_at" redis:"expires_at"`
}

// SessionStatus represents the status of an OAuth session
type SessionStatus string

const (
	SessionStatusPending   SessionStatus = "pending"
	SessionStatusCompleted SessionStatus = "completed"
	SessionStatusExpired   SessionStatus = "expired"
	SessionStatusFailed    SessionStatus = "failed"
)

// TokenResponse represents the OAuth token response from provider
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
}

// UserInfo represents user information parsed from ID token
type UserInfo struct {
	Email         string   `json:"email"`
	Name          string   `json:"name"`
	Picture       string   `json:"picture"`
	UserID        string   `json:"user_id"`         // Provider-specific user ID
	AccountID     string   `json:"account_id"`      // Provider-specific account ID
	OrganizationID string  `json:"organization_id"` // For enterprise accounts
	PlanType      string   `json:"plan_type"`       // free, pro, team, enterprise
	Organizations []OrgInfo `json:"organizations"`   // For OpenAI multi-org
}

// OrgInfo represents organization information
type OrgInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	IsDefault   bool   `json:"is_default"`
}

// AuthURLResult contains the authorization URL and session info
type AuthURLResult struct {
	AuthURL   string `json:"auth_url"`
	SessionID string `json:"session_id"`
	ExpiresIn int    `json:"expires_in"` // seconds
}

// ExchangeCodeInput represents input for code exchange
type ExchangeCodeInput struct {
	SessionID   string `json:"session_id" binding:"required"`
	Code        string `json:"code" binding:"required"`
	State       string `json:"state" binding:"required"`
	RedirectURI string `json:"redirect_uri"`
}

// TokenInfo represents processed token information
type TokenInfo struct {
	AccessToken   string    `json:"access_token"`
	RefreshToken  string    `json:"refresh_token"`
	IDToken       string    `json:"id_token"`
	TokenType     string    `json:"token_type"`
	ExpiresIn     int64     `json:"expires_in"`
	ExpiresAt     time.Time `json:"expires_at"`
	Provider      string    `json:"provider"`
	Email         string    `json:"email"`
	UserID        string    `json:"user_id"`
	AccountID     string    `json:"account_id"`
	OrganizationID string   `json:"organization_id"`
	PlanType      string    `json:"plan_type"`
	Organizations []OrgInfo `json:"organizations,omitempty"`
}

// AccountCredentials represents OAuth credentials stored in account
type AccountCredentials struct {
	AccessToken    string    `json:"access_token"`
	RefreshToken   string    `json:"refresh_token,omitempty"`
	IDToken        string    `json:"id_token,omitempty"`
	ExpiresAt      time.Time `json:"expires_at"`
	Email          string    `json:"email"`
	UserID         string    `json:"user_id"`
	AccountID      string    `json:"account_id"`
	OrganizationID string    `json:"organization_id,omitempty"`
	PlanType       string    `json:"plan_type"`
	ClientID       string    `json:"client_id,omitempty"`
}

// OAuthAccount represents an OAuth-based account
type OAuthAccount struct {
	ID            string             `json:"id"`
	MinerID       string             `json:"miner_id"`
	Provider      string             `json:"provider"`       // openai, anthropic, gemini
	AccountType   string             `json:"account_type"`   // oauth, api_key
	Status        string             `json:"status"`         // active, expired, invalid
	Credentials   AccountCredentials `json:"credentials" gorm:"-"` // Stored encrypted
	EncryptedCreds []byte            `json:"-" gorm:"column:encrypted_credentials"`
	Email         string             `json:"email"`
	UserID        string             `json:"user_id"`
	PlanType      string             `json:"plan_type"`
	IsVerified    bool               `json:"is_verified"`
	LastRefreshedAt *time.Time       `json:"last_refreshed_at"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// CreateOAuthAccountInput represents input for creating OAuth account
type CreateOAuthAccountInput struct {
	MinerID       string             `json:"miner_id" binding:"required"`
	Provider      string             `json:"provider" binding:"required"`
	Credentials   AccountCredentials `json:"credentials" binding:"required"`
	Email         string             `json:"email"`
	UserID        string             `json:"user_id"`
	PlanType      string             `json:"plan_type"`
	MaxConcurrency int               `json:"max_concurrency"`
}

// RefreshTokenInput represents input for refreshing token
type RefreshTokenInput struct {
	AccountID    string `json:"account_id" binding:"required"`
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Config holds OAuth service configuration
type Config struct {
	Providers     map[string]*Provider `json:"providers" yaml:"providers"`
	SessionTTL    time.Duration        `json:"session_ttl" yaml:"session_ttl"`       // Default: 10 minutes
	TokenTTL      time.Duration        `json:"token_ttl" yaml:"token_ttl"`           // Default: 30 days
	EncryptionKey []byte               `json:"-"`                                      // AES-256 key for credentials
	RedisAddr     string               `json:"redis_addr" yaml:"redis_addr"`
	RedisPassword string               `json:"redis_password" yaml:"redis_password"`
	RedisDB       int                  `json:"redis_db" yaml:"redis_db"`
}

// DefaultProviderConfigs returns default provider configurations
func DefaultProviderConfigs() map[string]*Provider {
	return map[string]*Provider{
		"openai": {
			Name:         "openai",
			ClientID:     "app_EMoamEEZ73f0CkXaXp7hrann", // OpenAI's official client ID for Codex CLI
			AuthorizeURL: "https://auth.openai.com/oauth/authorize",
			TokenURL:     "https://auth.openai.com/oauth/token",
			Scopes:       "openid email profile offline_access model.read model.request organization.read",
			RedirectURI:  "http://localhost:1455/auth/callback",
			Extra: map[string]string{
				"user_agent": "codex-cli/0.91.0",
			},
		},
		"anthropic": {
			Name:         "anthropic",
			ClientID:     "anthropic-client-id", // Placeholder - Anthropic doesn't have public OAuth yet
			AuthorizeURL: "https://console.anthropic.com/oauth/authorize",
			TokenURL:     "https://console.anthropic.com/oauth/token",
			Scopes:       "openid email profile",
			RedirectURI:  "http://localhost:1455/auth/callback",
		},
		"gemini": {
			Name:         "gemini",
			ClientID:     "gemini-client-id", // Google's OAuth
			AuthorizeURL: "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL:     "https://oauth2.googleapis.com/token",
			Scopes:       "openid email profile https://www.googleapis.com/auth/cloud-vision",
			RedirectURI:  "http://localhost:1455/auth/callback",
		},
	}
}

// IsValidProvider checks if provider is supported
func IsValidProvider(provider string) bool {
	_, ok := DefaultProviderConfigs()[provider]
	return ok
}

// TableName returns the table name for OAuthAccount
func (OAuthAccount) TableName() string {
	return "miner_oauth_accounts"
}
