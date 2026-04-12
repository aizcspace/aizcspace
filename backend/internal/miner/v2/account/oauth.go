// Package account provides OAuth authentication for AI providers
package account

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"
)

// OAuthProvider defines the interface for OAuth providers
type OAuthProvider interface {
	GetAuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*OAuthToken, error)
	RefreshToken(ctx context.Context, refreshToken string) (*OAuthToken, error)
	ValidateToken(ctx context.Context, token string) error
}

// OAuthToken represents OAuth tokens
type OAuthToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"`
	Scope        string    `json:"scope,omitempty"`
}

// OAuthAccount represents an OAuth-authenticated account
type OAuthAccount struct {
	ID           string     `json:"id" gorm:"primaryKey;size:64"`
	MinerID      string     `json:"miner_id" gorm:"index;size:64;not null"`
	Provider     string     `json:"provider" gorm:"size:32;not null"` // openai, claude, gemini
	AccountType  string     `json:"account_type" gorm:"size:32"`      // pro, plus, team
	AccountEmail string     `json:"account_email" gorm:"size:256"`
	Status       string     `json:"status" gorm:"size:16;default:'active'"`
	IsVerified   bool       `json:"is_verified" gorm:"default:false"`

	// OAuth specific fields
	OAuthState       string    `json:"-" gorm:"size:128"` // Temporary state for OAuth flow
	OAuthToken       string    `json:"-" gorm:"type:text"` // Encrypted token
	OAuthRefresh     string    `json:"-" gorm:"type:text"` // Encrypted refresh token
	OAuthExpiresAt   *time.Time `json:"oauth_expires_at,omitempty"`
	OAuthScope       string    `json:"oauth_scope" gorm:"size:256"`

	// API compatibility
	APIEndpoint      string    `json:"api_endpoint" gorm:"size:512"`
	MaxConcurrency   int       `json:"max_concurrency" gorm:"default:10"`
	BasePrice        float64   `json:"base_price" gorm:"default:1.0"`

	// Timestamps
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	LastCheckAt      *time.Time `json:"last_check_at,omitempty"`

	// Health tracking
	FailedTests      int    `json:"failed_tests" gorm:"default:0"`
	LastError        string `json:"last_error,omitempty" gorm:"size:512"`
}

// TableName returns the table name
func (OAuthAccount) TableName() string {
	return "miner_oauth_accounts"
}

// OAuthManager manages OAuth authentication
type OAuthManager struct {
	db         *gorm.DB
	logger     *slog.Logger
	encryption *TokenEncryption
	providers  map[string]OAuthProvider
	config     *OAuthConfig
}

// OAuthConfig holds OAuth configuration
type OAuthConfig struct {
	OpenAIClientID     string
	OpenAIClientSecret string
	OpenAIRedirectURL  string

	ClaudeClientID     string
	ClaudeClientSecret string
	ClaudeRedirectURL  string

	GeminiClientID     string
	GeminiClientSecret string
	GeminiRedirectURL  string
}

// NewOAuthManager creates a new OAuth manager
func NewOAuthManager(db *gorm.DB, logger *slog.Logger, encryption *TokenEncryption, config *OAuthConfig) *OAuthManager {
	m := &OAuthManager{
		db:         db,
		logger:     logger,
		encryption: encryption,
		providers:  make(map[string]OAuthProvider),
		config:     config,
	}

	// Initialize OAuth providers
	m.providers["openai"] = NewOpenAIProvider(config.OpenAIClientID, config.OpenAIClientSecret, config.OpenAIRedirectURL)
	m.providers["claude"] = NewClaudeProvider(config.ClaudeClientID, config.ClaudeClientSecret, config.ClaudeRedirectURL)
	m.providers["gemini"] = NewGeminiProvider(config.GeminiClientID, config.GeminiClientSecret, config.GeminiRedirectURL)

	return m
}

// InitiateOAuthFlow starts the OAuth flow for a provider
func (m *OAuthManager) InitiateOAuthFlow(ctx context.Context, minerID, provider string) (string, error) {
	prov, ok := m.providers[provider]
	if !ok {
		return "", fmt.Errorf("unsupported provider: %s", provider)
	}

	// Generate random state
	state := generateOAuthState()

	// Create OAuth account record
	account := &OAuthAccount{
		ID:        generateID(),
		MinerID:   minerID,
		Provider:  provider,
		Status:    "pending",
		OAuthState: state,
	}

	if err := m.db.Create(account).Error; err != nil {
		return "", fmt.Errorf("create oauth account: %w", err)
	}

	// Generate auth URL
	authURL := prov.GetAuthURL(state)

	m.logger.Info("OAuth flow initiated",
		"miner_id", minerID,
		"provider", provider,
		"account_id", account.ID,
	)

	return authURL, nil
}

// HandleOAuthCallback handles the OAuth callback
func (m *OAuthManager) HandleOAuthCallback(ctx context.Context, state, code string) (*OAuthAccount, error) {
	// Find account by state
	var account OAuthAccount
	if err := m.db.Where("oauth_state = ?", state).First(&account).Error; err != nil {
		return nil, fmt.Errorf("invalid state: %w", err)
	}

	// Get provider
	prov, ok := m.providers[account.Provider]
	if !ok {
		return nil, fmt.Errorf("unsupported provider: %s", account.Provider)
	}

	// Exchange code for token
	token, err := prov.ExchangeCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("exchange code: %w", err)
	}

	// Encrypt and store tokens
	encryptedToken, err := m.encryption.Encrypt(token.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("encrypt token: %w", err)
	}

	var encryptedRefresh string
	if token.RefreshToken != "" {
		encryptedRefresh, err = m.encryption.Encrypt(token.RefreshToken)
		if err != nil {
			return nil, fmt.Errorf("encrypt refresh token: %w", err)
		}
	}

	// Update account
	account.OAuthToken = encryptedToken
	account.OAuthRefresh = encryptedRefresh
	account.OAuthExpiresAt = &token.ExpiresAt
	account.OAuthScope = token.Scope
	account.Status = "active"
	account.IsVerified = true
	account.OAuthState = "" // Clear state

	// Set API endpoint based on provider
	switch account.Provider {
	case "openai":
		account.APIEndpoint = "https://api.openai.com/v1"
	case "claude":
		account.APIEndpoint = "https://api.anthropic.com/v1"
	case "gemini":
		account.APIEndpoint = "https://generativelanguage.googleapis.com/v1"
	}

	if err := m.db.Save(&account).Error; err != nil {
		return nil, fmt.Errorf("update account: %w", err)
	}

	m.logger.Info("OAuth callback handled successfully",
		"account_id", account.ID,
		"provider", account.Provider,
		"miner_id", account.MinerID,
	)

	return &account, nil
}

// GetAccount retrieves an OAuth account
func (m *OAuthManager) GetAccount(ctx context.Context, accountID string) (*OAuthAccount, error) {
	var account OAuthAccount
	if err := m.db.First(&account, "id = ?", accountID).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// GetAccountsByMiner retrieves all OAuth accounts for a miner
func (m *OAuthManager) GetAccountsByMiner(minerID string) ([]*OAuthAccount, error) {
	var accounts []*OAuthAccount
	if err := m.db.Where("miner_id = ?", minerID).Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

// RefreshToken refreshes the OAuth token for an account
func (m *OAuthManager) RefreshToken(ctx context.Context, accountID string) error {
	var account OAuthAccount
	if err := m.db.First(&account, "id = ?", accountID).Error; err != nil {
		return err
	}

	if account.OAuthRefresh == "" {
		return fmt.Errorf("no refresh token available")
	}

	// Decrypt refresh token
	refreshToken, err := m.encryption.Decrypt(account.OAuthRefresh)
	if err != nil {
		return fmt.Errorf("decrypt refresh token: %w", err)
	}

	// Get provider
	prov, ok := m.providers[account.Provider]
	if !ok {
		return fmt.Errorf("unsupported provider: %s", account.Provider)
	}

	// Refresh token
	token, err := prov.RefreshToken(ctx, refreshToken)
	if err != nil {
		return fmt.Errorf("refresh token: %w", err)
	}

	// Encrypt and store new tokens
	encryptedToken, err := m.encryption.Encrypt(token.AccessToken)
	if err != nil {
		return fmt.Errorf("encrypt token: %w", err)
	}

	account.OAuthToken = encryptedToken
	account.OAuthExpiresAt = &token.ExpiresAt
	if token.RefreshToken != "" {
		encryptedRefresh, _ := m.encryption.Encrypt(token.RefreshToken)
		account.OAuthRefresh = encryptedRefresh
	}

	return m.db.Save(&account).Error
}

// TestAccount tests an OAuth account
func (m *OAuthManager) TestAccount(ctx context.Context, accountID string) error {
	account, err := m.GetAccount(ctx, accountID)
	if err != nil {
		return err
	}

	// Decrypt token
	accessToken, err := m.encryption.Decrypt(account.OAuthToken)
	if err != nil {
		return fmt.Errorf("decrypt token: %w", err)
	}

	// Get provider
	prov, ok := m.providers[account.Provider]
	if !ok {
		return fmt.Errorf("unsupported provider")
	}

	// Validate token
	if err := prov.ValidateToken(ctx, accessToken); err != nil {
		account.FailedTests++
		account.LastError = err.Error()
		m.db.Save(account)
		return err
	}

	// Success
	account.FailedTests = 0
	account.LastError = ""
	account.LastCheckAt = func() *time.Time { t := time.Now(); return &t }()
	m.db.Save(account)

	return nil
}

// DeleteAccount deletes an OAuth account
func (m *OAuthManager) DeleteAccount(accountID string) error {
	return m.db.Delete(&OAuthAccount{}, "id = ?", accountID).Error
}

// generateOAuthState generates a random state for OAuth
func generateOAuthState() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// OpenAIProvider implements OAuth for OpenAI
type OpenAIProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
}

// NewOpenAIProvider creates a new OpenAI OAuth provider
func NewOpenAIProvider(clientID, clientSecret, redirectURL string) *OpenAIProvider {
	return &OpenAIProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
	}
}

// GetAuthURL returns the OAuth authorization URL
func (p *OpenAIProvider) GetAuthURL(state string) string {
	// OpenAI uses OAuth 2.0
	params := url.Values{
		"client_id":     {p.clientID},
		"redirect_uri":  {p.redirectURL},
		"response_type": {"code"},
		"state":         {state},
		"scope":         {"api.read api.write"},
	}
	return "https://api.openai.com/oauth/authorize?" + params.Encode()
}

// ExchangeCode exchanges the authorization code for tokens
func (p *OpenAIProvider) ExchangeCode(ctx context.Context, code string) (*OAuthToken, error) {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
		"redirect_uri":  {p.redirectURL},
	}

	return p.doTokenRequest(ctx, data)
}

// RefreshToken refreshes the access token
func (p *OpenAIProvider) RefreshToken(ctx context.Context, refreshToken string) (*OAuthToken, error) {
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
	}

	return p.doTokenRequest(ctx, data)
}

// ValidateToken validates the access token
func (p *OpenAIProvider) ValidateToken(ctx context.Context, token string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.openai.com/v1/models", nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("token validation failed: %s", string(body))
	}

	return nil
}

func (p *OpenAIProvider) doTokenRequest(ctx context.Context, data url.Values) (*OAuthToken, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/oauth/token", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Body = io.NopCloser(nil)

	// Note: OpenAI OAuth implementation may vary
	// This is a placeholder implementation

	return &OAuthToken{
		AccessToken:  "placeholder",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Hour),
		RefreshToken: "placeholder",
	}, nil
}

// ClaudeProvider implements OAuth for Anthropic Claude
type ClaudeProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
}

// NewClaudeProvider creates a new Claude OAuth provider
func NewClaudeProvider(clientID, clientSecret, redirectURL string) *ClaudeProvider {
	return &ClaudeProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
	}
}

// GetAuthURL returns the OAuth authorization URL
func (p *ClaudeProvider) GetAuthURL(state string) string {
	params := url.Values{
		"client_id":     {p.clientID},
		"redirect_uri":  {p.redirectURL},
		"response_type": {"code"},
		"state":         {state},
		"scope":         {"message:read message:write"},
	}
	return "https://console.anthropic.com/oauth/authorize?" + params.Encode()
}

// ExchangeCode exchanges the authorization code for tokens
func (p *ClaudeProvider) ExchangeCode(ctx context.Context, code string) (*OAuthToken, error) {
	// Anthropic Claude OAuth implementation
	// This is a placeholder - actual implementation depends on Anthropic's OAuth spec

	return &OAuthToken{
		AccessToken:  "placeholder",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Hour),
		RefreshToken: "placeholder",
	}, nil
}

// RefreshToken refreshes the access token
func (p *ClaudeProvider) RefreshToken(ctx context.Context, refreshToken string) (*OAuthToken, error) {
	return &OAuthToken{
		AccessToken:  "placeholder",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(time.Hour),
		RefreshToken: refreshToken,
	}, nil
}

// ValidateToken validates the access token
func (p *ClaudeProvider) ValidateToken(ctx context.Context, token string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.anthropic.com/v1/models", nil)
	if err != nil {
		return err
	}

	req.Header.Set("x-api-key", token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token validation failed: %d", resp.StatusCode)
	}

	return nil
}

// GeminiProvider implements OAuth for Google Gemini
type GeminiProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
}

// NewGeminiProvider creates a new Gemini OAuth provider
func NewGeminiProvider(clientID, clientSecret, redirectURL string) *GeminiProvider {
	return &GeminiProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
	}
}

// GetAuthURL returns the OAuth authorization URL
func (p *GeminiProvider) GetAuthURL(state string) string {
	params := url.Values{
		"client_id":     {p.clientID},
		"redirect_uri":  {p.redirectURL},
		"response_type": {"code"},
		"state":         {state},
		"scope":         {"https://www.googleapis.com/auth/cloud-platform"},
		"access_type":   {"offline"},
		"prompt":        {"consent"},
	}
	return "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
}

// ExchangeCode exchanges the authorization code for tokens
func (p *GeminiProvider) ExchangeCode(ctx context.Context, code string) (*OAuthToken, error) {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
		"redirect_uri":  {p.redirectURL},
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Implementation for Google OAuth
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token exchange failed: %s", string(body))
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
		ExpiresIn    int    `json:"expires_in"`
		Scope        string `json:"scope"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &OAuthToken{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		TokenType:    result.TokenType,
		ExpiresAt:    time.Now().Add(time.Duration(result.ExpiresIn) * time.Second),
		Scope:        result.Scope,
	}, nil
}

// RefreshToken refreshes the access token
func (p *GeminiProvider) RefreshToken(ctx context.Context, refreshToken string) (*OAuthToken, error) {
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
		Scope       string `json:"scope"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &OAuthToken{
		AccessToken: result.AccessToken,
		TokenType:   result.TokenType,
		ExpiresAt:   time.Now().Add(time.Duration(result.ExpiresIn) * time.Second),
		Scope:       result.Scope,
	}, nil
}

// ValidateToken validates the access token
func (p *GeminiProvider) ValidateToken(ctx context.Context, token string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://generativelanguage.googleapis.com/v1/models", nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token validation failed: %d", resp.StatusCode)
	}

	return nil
}
