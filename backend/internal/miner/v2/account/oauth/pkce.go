package oauth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// CodeVerifierLength is the length of the code verifier (43-128 chars)
	CodeVerifierLength = 128
	// StateLength is the length of the state parameter
	StateLength = 32
	// SessionIDLength is the length of the session ID
	SessionIDLength = 32
)

// GenerateCodeVerifier generates a PKCE code verifier
// Code verifier: random string of 43-128 characters [A-Z] / [a-z] / [0-9] / "-" / "." / "_" / "~"
func GenerateCodeVerifier() (string, error) {
	// Generate random bytes
	b := make([]byte, CodeVerifierLength)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate code verifier: %w", err)
	}

	// Encode to base64url without padding
	verifier := base64.RawURLEncoding.EncodeToString(b)

	// Ensure length is within PKCE spec (43-128)
	if len(verifier) > 128 {
		verifier = verifier[:128]
	}

	return verifier, nil
}

// GenerateCodeChallenge generates a PKCE code challenge from verifier
// Code challenge: BASE64URL(SHA256(ASCII(code_verifier)))
func GenerateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

// GenerateState generates a random state parameter for CSRF protection
func GenerateState() (string, error) {
	b := make([]byte, StateLength)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate state: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// GenerateSessionID generates a random session ID
func GenerateSessionID() (string, error) {
	b := make([]byte, SessionIDLength)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate session ID: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// VerifyState verifies that the returned state matches the stored state
func VerifyState(stored, returned string) bool {
	if stored == "" || returned == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(stored), []byte(returned)) == 1
}

// IDTokenClaims represents standard OIDC claims
type IDTokenClaims struct {
	jwt.RegisteredClaims
	Email           string      `json:"email"`
	EmailVerified   bool        `json:"email_verified"`
	Name            string      `json:"name"`
	Picture         string      `json:"picture"`
	UserID          string      `json:"user_id"`
	AccountID       string      `json:"account_id"`     // OpenAI specific
	OrganizationID  string      `json:"organization_id"` // OpenAI specific
	PlanType        string      `json:"plan_type"`      // OpenAI specific
	Organizations   []OrgInfo   `json:"organizations,omitempty"`
	Auth            *OpenAIAuth `json:"https://api.openai.com/auth,omitempty"`
}

// OpenAIAuth represents OpenAI-specific auth claims
type OpenAIAuth struct {
	UserID string `json:"user_id"`
	POID   string `json:"poid"` // Personal Organization ID
}

// ParseIDToken parses an ID token and returns the claims
// Note: This does NOT verify the signature - use proper JWT library for verification
func ParseIDToken(idToken string) (*IDTokenClaims, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}

	// Decode payload (middle part)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode token payload: %w", err)
	}

	var claims IDTokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token claims: %w", err)
	}

	return &claims, nil
}

// GetUserInfo extracts user info from ID token claims
func (c *IDTokenClaims) GetUserInfo() *UserInfo {
	info := &UserInfo{
		Email:     c.Email,
		Name:      c.Name,
		Picture:   c.Picture,
		UserID:    c.UserID,
		AccountID: c.AccountID,
		PlanType:  c.PlanType,
	}

	if c.Auth != nil {
		info.UserID = c.Auth.UserID
	}

	return info
}

// DecodeAccessToken decodes an access token (for extracting org ID etc.)
// Note: This is for information only - access tokens should be treated as opaque
func DecodeAccessToken(token string) (*IDTokenClaims, error) {
	return ParseIDToken(token)
}

// BuildAuthorizationURL builds the OAuth authorization URL
func BuildAuthorizationURL(provider *Provider, state, codeChallenge, redirectURI string) string {
	if redirectURI == "" {
		redirectURI = provider.RedirectURI
	}

	params := map[string]string{
		"response_type":         "code",
		"client_id":             provider.ClientID,
		"redirect_uri":          redirectURI,
		"scope":                 provider.Scopes,
		"state":                 state,
		"code_challenge":        codeChallenge,
		"code_challenge_method": "S256",
	}

	// Add provider-specific params
	for k, v := range provider.Extra {
		if k != "user_agent" { // Skip non-param extras
			params[k] = v
		}
	}

	// Build query string
	var query strings.Builder
	first := true
	for k, v := range params {
		if !first {
			query.WriteByte('&')
		}
		query.WriteString(url.QueryEscape(k))
		query.WriteByte('=')
		query.WriteString(url.QueryEscape(v))
		first = false
	}

	return fmt.Sprintf("%s?%s", provider.AuthorizeURL, query.String())
}

// VerifyCodeChallenge verifies that a code verifier matches the challenge
func VerifyCodeChallenge(verifier, challenge string) bool {
	expected := GenerateCodeChallenge(verifier)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(challenge)) == 1
}
