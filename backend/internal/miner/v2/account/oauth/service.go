// Package oauth provides OAuth authentication for AI provider accounts
package oauth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gaas-platform/backend/internal/miner/v2/account"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service provides OAuth authentication functionality
type Service struct {
	db             *gorm.DB
	sessionManager *SessionManager
	providers      map[string]*Provider
	encryptionKey  []byte
	httpClient     *http.Client
}

// NewService creates a new OAuth service
func NewService(db *gorm.DB, sessionManager *SessionManager, config *Config) (*Service, error) {
	if config == nil {
		config = &Config{
			Providers:  DefaultProviderConfigs(),
			SessionTTL: 10 * time.Minute,
		}
	}

	return &Service{
		db:             db,
		sessionManager: sessionManager,
		providers:      config.Providers,
		encryptionKey:  config.EncryptionKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// GenerateAuthURL generates an OAuth authorization URL
func (s *Service) GenerateAuthURL(ctx context.Context, minerID, providerName string) (*AuthURLResult, error) {
	provider, ok := s.providers[providerName]
	if !ok {
		return nil, fmt.Errorf(fmt.Sprintf("unsupported provider: %s", providerName))
	}

	// Create session
	session, err := s.sessionManager.Create(ctx, minerID, providerName)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to create session: %v", err))
	}

	// Generate code challenge
	codeChallenge := GenerateCodeChallenge(session.CodeVerifier)

	// Build authorization URL
	authURL := BuildAuthorizationURL(provider, session.State, codeChallenge, "")

	slog.InfoContext(ctx, "OAuth auth URL generated",
		"miner_id", minerID,
		"provider", providerName,
		"session_id", session.ID,
	)

	return &AuthURLResult{
		AuthURL:   authURL,
		SessionID: session.ID,
		ExpiresIn: int(s.sessionManager.ttl.Seconds()),
	}, nil
}

// ExchangeCode exchanges authorization code for tokens and creates an account
func (s *Service) ExchangeCode(ctx context.Context, input *ExchangeCodeInput) (*OAuthAccount, error) {
	// Get and validate session
	session, err := s.sessionManager.Get(ctx, input.SessionID)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("invalid or expired session: %v", err))
	}

	// Verify state to prevent CSRF
	if !VerifyState(session.State, input.State) {
		return nil, fmt.Errorf("invalid OAuth state")
	}

	provider, ok := s.providers[session.Provider]
	if !ok {
		return nil, fmt.Errorf(fmt.Sprintf("provider config not found: %s", session.Provider))
	}

	// Exchange code for token
	tokenResp, err := s.exchangeCodeWithProvider(ctx, provider, input.Code, session.CodeVerifier, input.RedirectURI)
	if err != nil {
		return nil, err
	}

	// Parse ID token for user info
	tokenInfo := s.processTokenResponse(session.Provider, tokenResp)

	// Create OAuth account
	account, err := s.createAccount(ctx, session.MinerID, session.Provider, tokenInfo)
	if err != nil {
		return nil, err
	}

	// Update session status
	if err := s.sessionManager.UpdateStatus(ctx, input.SessionID, SessionStatusCompleted, account.ID); err != nil {
		slog.WarnContext(ctx, "failed to update session status", "error", err)
	}

	// Delete session after successful exchange
	_ = s.sessionManager.Delete(ctx, input.SessionID)

	slog.InfoContext(ctx, "OAuth account created",
		"miner_id", session.MinerID,
		"provider", session.Provider,
		"account_id", account.ID,
		"email", tokenInfo.Email,
	)

	return account, nil
}

// exchangeCodeWithProvider exchanges code with the OAuth provider
func (s *Service) exchangeCodeWithProvider(ctx context.Context, provider *Provider, code, codeVerifier, redirectURI string) (*TokenResponse, error) {
	if redirectURI == "" {
		redirectURI = provider.RedirectURI
	}

	formData := url.Values{}
	formData.Set("grant_type", "authorization_code")
	formData.Set("client_id", provider.ClientID)
	formData.Set("code", code)
	formData.Set("redirect_uri", redirectURI)
	formData.Set("code_verifier", codeVerifier)

	req, err := http.NewRequestWithContext(ctx, "POST", provider.TokenURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to create request: %v", err))
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if ua := provider.Extra["user_agent"]; ua != "" {
		req.Header.Set("User-Agent", ua)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("token exchange failed: %v", err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(fmt.Sprintf("token exchange failed: status %d", resp.StatusCode))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to decode token response: %v", err))
	}

	return &tokenResp, nil
}

// processTokenResponse processes the token response and extracts user info
func (s *Service) processTokenResponse(provider string, tokenResp *TokenResponse) *TokenInfo {
	tokenInfo := &TokenInfo{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		IDToken:      tokenResp.IDToken,
		TokenType:    tokenResp.TokenType,
		ExpiresIn:    int64(tokenResp.ExpiresIn),
		Provider:     provider,
	}

	if tokenResp.ExpiresIn > 0 {
		tokenInfo.ExpiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	}

	// Parse ID token for user info
	if tokenResp.IDToken != "" {
		claims, err := ParseIDToken(tokenResp.IDToken)
		if err == nil {
			info := claims.GetUserInfo()
			tokenInfo.Email = info.Email
			tokenInfo.UserID = info.UserID
			tokenInfo.AccountID = info.AccountID
			tokenInfo.OrganizationID = info.OrganizationID
			tokenInfo.PlanType = info.PlanType
			tokenInfo.Organizations = info.Organizations
		}
	}

	return tokenInfo
}

// createAccount creates a new OAuth account in the database
func (s *Service) createAccount(ctx context.Context, minerID, provider string, tokenInfo *TokenInfo) (*OAuthAccount, error) {
	// Check if account already exists
	var existing OAuthAccount
	if err := s.db.Where("miner_id = ? AND user_id = ?", minerID, tokenInfo.UserID).First(&existing).Error; err == nil {
		return nil, fmt.Errorf(fmt.Sprintf("OAuth account already exists for user: %s", tokenInfo.Email))
	}

	// Prepare credentials
	creds := AccountCredentials{
		AccessToken:    tokenInfo.AccessToken,
		RefreshToken:   tokenInfo.RefreshToken,
		IDToken:        tokenInfo.IDToken,
		ExpiresAt:      tokenInfo.ExpiresAt,
		Email:          tokenInfo.Email,
		UserID:         tokenInfo.UserID,
		AccountID:      tokenInfo.AccountID,
		OrganizationID: tokenInfo.OrganizationID,
		PlanType:       tokenInfo.PlanType,
		ClientID:       s.providers[provider].ClientID,
	}

	// Encrypt credentials
	encryptedCreds, err := s.encryptCredentials(&creds)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to encrypt credentials: %v", err))
	}

	now := time.Now()
	oauthAccount := &OAuthAccount{
		ID:              uuid.New().String(),
		MinerID:         minerID,
		Provider:        provider,
		AccountType:     "oauth",
		Status:          "active",
		EncryptedCreds:  encryptedCreds,
		Email:           tokenInfo.Email,
		UserID:          tokenInfo.UserID,
		PlanType:        tokenInfo.PlanType,
		IsVerified:      true,
		LastRefreshedAt: &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.db.Create(oauthAccount).Error; err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to create account: %v", err))
	}

	// Also create a legacy account record for compatibility
	legacyAccount := &account.Account{
		ID:             oauthAccount.ID,
		MinerID:        minerID,
		Provider:       provider,
		AccountType:    "oauth",
		Status:         "active",
		APIKey:         tokenInfo.AccessToken, // Store access token as API key for compatibility
		APIEndpoint:    s.getAPIEndpoint(provider),
		MaxConcurrency: 10,
		IsVerified:     true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.db.Table("miner_accounts").Create(legacyAccount).Error; err != nil {
		slog.WarnContext(ctx, "failed to create legacy account record", "error", err)
	}

	return oauthAccount, nil
}

// RefreshToken refreshes the access token for an OAuth account
func (s *Service) RefreshToken(ctx context.Context, accountID string) (*OAuthAccount, error) {
	var oauthAcc OAuthAccount
	if err := s.db.Where("id = ? AND account_type = ?", accountID, "oauth").First(&oauthAcc).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("OAuth account not found")
		}
		return nil, fmt.Errorf(fmt.Sprintf("failed to get account: %v", err))
	}

	// Decrypt credentials
	creds, err := s.decryptCredentials(oauthAcc.EncryptedCreds)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to decrypt credentials: %v", err))
	}

	if creds.RefreshToken == "" {
		return nil, fmt.Errorf("no refresh token available")
	}

	provider, ok := s.providers[oauthAcc.Provider]
	if !ok {
		return nil, fmt.Errorf(fmt.Sprintf("provider not found: %s", oauthAcc.Provider))
	}

	// Refresh token
	tokenResp, err := s.refreshTokenWithProvider(ctx, provider, creds.RefreshToken, creds.ClientID)
	if err != nil {
		// Mark account as invalid if refresh fails
		oauthAcc.Status = "invalid"
		oauthAcc.LastRefreshedAt = func() *time.Time { t := time.Now(); return &t }()
		_ = s.db.Save(&oauthAcc).Error
		return nil, err
	}

	// Process new tokens
	tokenInfo := s.processTokenResponse(oauthAcc.Provider, tokenResp)

	// Update credentials
	newCreds := AccountCredentials{
		AccessToken:    tokenInfo.AccessToken,
		RefreshToken:   tokenInfo.RefreshToken,
		IDToken:        tokenInfo.IDToken,
		ExpiresAt:      tokenInfo.ExpiresAt,
		Email:          creds.Email,
		UserID:         creds.UserID,
		AccountID:      creds.AccountID,
		OrganizationID: creds.OrganizationID,
		PlanType:       tokenInfo.PlanType,
		ClientID:       creds.ClientID,
	}

	// Encrypt and save
	encryptedCreds, err := s.encryptCredentials(&newCreds)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to encrypt credentials: %v", err))
	}

	now := time.Now()
	oauthAcc.EncryptedCreds = encryptedCreds
	oauthAcc.PlanType = tokenInfo.PlanType
	oauthAcc.LastRefreshedAt = &now
	oauthAcc.UpdatedAt = now

	if err := s.db.Save(&oauthAcc).Error; err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to update account: %v", err))
	}

	slog.InfoContext(ctx, "OAuth token refreshed",
		"account_id", accountID,
		"provider", oauthAcc.Provider,
		"email", creds.Email,
	)

	return &oauthAcc, nil
}

// refreshTokenWithProvider refreshes token with the OAuth provider
func (s *Service) refreshTokenWithProvider(ctx context.Context, provider *Provider, refreshToken, clientID string) (*TokenResponse, error) {
	if clientID == "" {
		clientID = provider.ClientID
	}

	formData := url.Values{}
	formData.Set("grant_type", "refresh_token")
	formData.Set("refresh_token", refreshToken)
	formData.Set("client_id", clientID)

	req, err := http.NewRequestWithContext(ctx, "POST", provider.TokenURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to create request: %v", err))
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if ua := provider.Extra["user_agent"]; ua != "" {
		req.Header.Set("User-Agent", ua)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("token refresh failed: %v", err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(fmt.Sprintf("token refresh failed: status %d", resp.StatusCode))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to decode token response: %v", err))
	}

	return &tokenResp, nil
}

// GetAccount retrieves an OAuth account by ID
func (s *Service) GetAccount(ctx context.Context, accountID string) (*OAuthAccount, error) {
	var account OAuthAccount
	if err := s.db.Where("id = ?", accountID).First(&account).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("OAuth account not found")
		}
		return nil, fmt.Errorf(fmt.Sprintf("failed to get account: %v", err))
	}

	return &account, nil
}

// ListAccounts lists OAuth accounts for a miner
func (s *Service) ListAccounts(ctx context.Context, minerID string) ([]*OAuthAccount, error) {
	var accounts []*OAuthAccount
	if err := s.db.Where("miner_id = ?", minerID).Order("created_at DESC").Find(&accounts).Error; err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("failed to list accounts: %v", err))
	}

	return accounts, nil
}

// DeleteAccount deletes an OAuth account
func (s *Service) DeleteAccount(ctx context.Context, minerID, accountID string) error {
	result := s.db.Where("id = ? AND miner_id = ?", accountID, minerID).Delete(&OAuthAccount{})
	if result.Error != nil {
		return fmt.Errorf(fmt.Sprintf("failed to delete account: %v", result.Error))
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("OAuth account not found")
	}

	// Also delete legacy record
	_ = s.db.Table("miner_accounts").Where("id = ?", accountID).Delete(&account.Account{}).Error

	return nil
}

// getAPIEndpoint returns the API endpoint for a provider
func (s *Service) getAPIEndpoint(provider string) string {
	switch provider {
	case "openai":
		return "https://api.openai.com/v1"
	case "anthropic":
		return "https://api.anthropic.com/v1"
	case "gemini":
		return "https://generativelanguage.googleapis.com/v1"
	default:
		return ""
	}
}

// encryptCredentials encrypts account credentials using AES-256-GCM
func (s *Service) encryptCredentials(creds *AccountCredentials) ([]byte, error) {
	plaintext, err := json.Marshal(creds)
	if err != nil {
		return nil, err
	}

	if len(s.encryptionKey) == 0 {
		// Fallback to plaintext JSON for development only
		return plaintext, nil
	}

	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// decryptCredentials decrypts account credentials using AES-256-GCM
func (s *Service) decryptCredentials(data []byte) (*AccountCredentials, error) {
	var plaintext []byte

	if len(s.encryptionKey) == 0 {
		// Fallback to plaintext JSON for development only
		plaintext = data
	} else {
		block, err := aes.NewCipher(s.encryptionKey)
		if err != nil {
			return nil, fmt.Errorf("failed to create cipher: %w", err)
		}

		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return nil, fmt.Errorf("failed to create GCM: %w", err)
		}

		nonceSize := gcm.NonceSize()
		if len(data) < nonceSize {
			return nil, fmt.Errorf("ciphertext too short")
		}

		nonce, ciphertext := data[:nonceSize], data[nonceSize:]
		plaintext, err = gcm.Open(nil, nonce, ciphertext, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt: %w", err)
		}
	}

	var creds AccountCredentials
	if err := json.Unmarshal(plaintext, &creds); err != nil {
		return nil, err
	}
	return &creds, nil
}

// GetSessionStatus gets the status of an OAuth session
func (s *Service) GetSessionStatus(ctx context.Context, sessionID string) (*Session, error) {
	return s.sessionManager.Get(ctx, sessionID)
}
