# GAAS Platform Phase 1 MVP Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a functional MVP with unified authentication, API Gateway integration, and end-to-end AI model marketplace connectivity within 3 weeks.

**Architecture:** The implementation follows a layered approach starting from authentication foundation, through API Gateway middleware, to frontend API client integration, and finally connecting the AI model marketplace and workflow orchestration features end-to-end.

**Tech Stack:** Go 1.24 (Gin), React 18.3 + TypeScript 5.8 + TanStack Query, Keycloak (SSO), JWT, Bifrost AI Gateway, PostgreSQL, Redis

---

## Prerequisites

Before starting, ensure:
1. Bifrost AI Gateway is running (ports 7080-7081)
2. PostgreSQL is accessible (port 35432)
3. Local models are available (IQuest at 10.54.0.17:8003, Qwen at 10.54.0.18:8010)
4. Go 1.21+ and Node.js 22+ are installed

---

## Week 1: Authentication Foundation + API Gateway

### Task 1: Deploy Keycloak Authentication Server

**Files:**
- Create: `deploy/keycloak/docker-compose.yaml`
- Create: `deploy/keycloak/realm-config.json`
- Create: `backend/internal/auth/keycloak/client.go`
- Create: `backend/internal/auth/keycloak/config.go`

**Step 1: Create Keycloak Docker Compose configuration**

```yaml
# deploy/keycloak/docker-compose.yaml
version: '3.8'

services:
  keycloak:
    image: quay.io/keycloak/keycloak:24.0
    command: start-dev --import-realm
    ports:
      - "7082:8080"
    environment:
      - KEYCLOAK_ADMIN=admin
      - KEYCLOAK_ADMIN_PASSWORD=admin
      - KC_DB=postgres
      - KC_DB_URL=jdbc:postgresql://host.docker.internal:35432/keycloak
      - KC_DB_USERNAME=postgres
      - KC_DB_PASSWORD=postgres
    volumes:
      - ./realm-config.json:/opt/keycloak/data/import/realm-config.json
    networks:
      - gaas-network

networks:
  gaas-network:
    external: true
```

**Step 2: Create GAAS realm configuration**

```json
{
  "realm": "gaas-platform",
  "enabled": true,
  "displayName": "GAAS Platform",
  "sslRequired": "external",
  "registrationAllowed": true,
  "loginWithEmailAllowed": true,
  "duplicateEmailsAllowed": false,
  "resetPasswordAllowed": true,
  "editUsernameAllowed": false,
  "bruteForceProtected": true,
  "permanentLockout": false,
  "maxFailureWaitSeconds": 900,
  "minimumQuickLoginWaitSeconds": 60,
  "waitIncrementSeconds": 60,
  "quickLoginCheckMilliSeconds": 1000,
  "maxDeltaTimeSeconds": 43200,
  "failureFactor": 5,
  "defaultSignatureAlgorithm": "RS256",
  "revokeRefreshToken": false,
  "refreshTokenMaxReuse": 0,
  "accessTokenLifespan": 3600,
  "accessTokenLifespanForImplicitFlow": 900,
  "ssoSessionIdleTimeout": 1800,
  "ssoSessionMaxLifespan": 36000,
  "ssoSessionIdleTimeoutRememberMe": 2592000,
  "ssoSessionMaxLifespanRememberMe": 5184000,
  "offlineSessionIdleTimeout": 2592000,
  "offlineSessionMaxLifespanEnabled": false,
  "clientSessionIdleTimeout": 0,
  "clientSessionMaxLifespan": 0,
  "clientOfflineSessionIdleTimeout": 0,
  "clientOfflineSessionMaxLifespan": 0,
  "accessCodeLifespan": 60,
  "accessCodeLifespanUserAction": 300,
  "accessCodeLifespanLogin": 1800,
  "actionTokenGeneratedByAdminLifespan": 43200,
  "actionTokenGeneratedByUserLifespan": 300,
  "oauth2DeviceCodeLifespan": 600,
  "oauth2DevicePollingInterval": 5,
  "enabledEventTypes": [],
  "eventsListeners": ["jboss-logging"],
  "eventsExpiration": 0,
  "adminEventsEnabled": false,
  "adminEventsDetailsEnabled": false,
  "internationalizationEnabled": false,
  "supportedLocales": [],
  "browserFlow": "browser",
  "registrationFlow": "registration",
  "directGrantFlow": "direct grant",
  "resetCredentialsFlow": "reset credentials",
  "clientAuthenticationFlow": "clients",
  "dockerAuthenticationFlow": "docker auth",
  "attributes": {
    "cibaBackchannelTokenDeliveryMode": "poll",
    "cibaExpiresIn": "120",
    "cibaAuthRequestedUserHint": "login_hint",
    "oauth2DeviceCodeLifespan": "600",
    "oauth2DevicePollingInterval": "5",
    "parRequestUriLifespan": "60",
    "cibaInterval": "5",
    "realmReusableOtpCode": "false"
  },
  "keycloakVersion": "24.0.0",
  "userManagedAccessAllowed": false,
  "clients": [
    {
      "clientId": "gaas-web",
      "name": "GAAS Web Application",
      "description": "Frontend web application",
      "rootUrl": "http://localhost:3003",
      "adminUrl": "http://localhost:3003",
      "baseUrl": "/",
      "surrogateAuthRequired": false,
      "enabled": true,
      "alwaysDisplayInConsole": false,
      "clientAuthenticatorType": "client-secret",
      "secret": "gaas-web-secret",
      "redirectUris": [
        "http://localhost:3003/*",
        "http://localhost:5173/*"
      ],
      "webOrigins": [
        "http://localhost:3003",
        "http://localhost:5173"
      ],
      "notBefore": 0,
      "bearerOnly": false,
      "consentRequired": false,
      "standardFlowEnabled": true,
      "implicitFlowEnabled": false,
      "directAccessGrantsEnabled": true,
      "serviceAccountsEnabled": false,
      "publicClient": true,
      "frontchannelLogout": true,
      "protocol": "openid-connect",
      "attributes": {
        "oidc.ciba.grant.enabled": "false",
        "client.secret.creation.time": "1704067200",
        "backchannel.logout.session.required": "true",
        "post.logout.redirect.uris": "+",
        "oauth2.device.authorization.grant.enabled": "false",
        "display.on.consent.screen": "false",
        "backchannel.logout.revoke.offline.tokens": "false"
      },
      "authenticationFlowBindingOverrides": {},
      "fullScopeAllowed": true,
      "nodeReRegistrationTimeout": -1,
      "protocolMappers": [
        {
          "name": "user_id",
          "protocol": "openid-connect",
          "protocolMapper": "oidc-usermodel-property-mapper",
          "consentRequired": false,
          "config": {
            "userinfo.token.claim": "true",
            "user.attribute": "id",
            "id.token.claim": "true",
            "access.token.claim": "true",
            "claim.name": "user_id",
            "jsonType.label": "String"
          }
        }
      ],
      "defaultClientScopes": [
        "web-origins",
        "acr",
        "roles",
        "profile",
        "email"
      ],
      "optionalClientScopes": [
        "offline_access",
        "microprofile-jwt"
      ]
    },
    {
      "clientId": "gaas-backend",
      "name": "GAAS Backend Service",
      "description": "Backend API service",
      "enabled": true,
      "clientAuthenticatorType": "client-secret",
      "secret": "gaas-backend-secret",
      "redirectUris": [],
      "webOrigins": [],
      "notBefore": 0,
      "bearerOnly": true,
      "consentRequired": false,
      "standardFlowEnabled": false,
      "implicitFlowEnabled": false,
      "directAccessGrantsEnabled": false,
      "serviceAccountsEnabled": true,
      "publicClient": false,
      "frontchannelLogout": false,
      "protocol": "openid-connect",
      "attributes": {
        "client.secret.creation.time": "1704067200",
        "backchannel.logout.session.required": "true",
        "backchannel.logout.revoke.offline.tokens": "false"
      },
      "authenticationFlowBindingOverrides": {},
      "fullScopeAllowed": true,
      "nodeReRegistrationTimeout": -1,
      "defaultClientScopes": [
        "web-origins",
        "acr",
        "roles",
        "profile",
        "email"
      ],
      "optionalClientScopes": [
        "offline_access",
        "microprofile-jwt"
      ]
    }
  ],
  "roles": {
    "realm": [
      {
        "name": "admin",
        "description": "Administrator with full access",
        "composite": false,
        "clientRole": false,
        "containerId": "gaas-platform"
      },
      {
        "name": "user",
        "description": "Regular user",
        "composite": false,
        "clientRole": false,
        "containerId": "gaas-platform"
      },
      {
        "name": "miner",
        "description": "Miner user with compute resources",
        "composite": false,
        "clientRole": false,
        "containerId": "gaas-platform"
      }
    ]
  },
  "groups": [],
  "defaultRole": {
    "name": "user",
    "description": "Regular user"
  },
  "requiredCredentials": ["password"],
  "passwordPolicy": "hashAlgorithm(pbkdf2-sha256) and hashIterations(27500) and length(8) and notUsername(undefined) and notEmail(undefined)",
  "otpPolicyType": "totp",
  "otpPolicyAlgorithm": "HmacSHA1",
  "otpPolicyInitialCounter": 0,
  "otpPolicyDigits": 6,
  "otpPolicyLookAheadWindow": 1,
  "otpPolicyPeriod": 30,
  "otpSupportedApplications": ["FreeOTP", "Google Authenticator"],
  "webAuthnPolicyRpEntityName": "keycloak",
  "webAuthnPolicySignatureAlgorithms": ["ES256", "RS256"],
  "webAuthnPolicyRpId": "",
  "webAuthnPolicyAttestationConveyancePreference": "not specified",
  "webAuthnPolicyAuthenticatorAttachment": "not specified",
  "webAuthnPolicyRequireResidentKey": "not specified",
  "webAuthnPolicyUserVerificationRequirement": "not specified",
  "webAuthnPolicyCreateTimeout": 0,
  "webAuthnPolicyAvoidSameAuthenticatorRegister": false,
  "webAuthnPolicyAcceptableAaguids": [],
  "webAuthnPolicyPasswordlessRpEntityName": "keycloak",
  "webAuthnPolicyPasswordlessSignatureAlgorithms": ["ES256", "RS256"],
  "webAuthnPolicyPasswordlessRpId": "",
  "webAuthnPolicyPasswordlessAttestationConveyancePreference": "not specified",
  "webAuthnPolicyPasswordlessAuthenticatorAttachment": "not specified",
  "webAuthnPolicyPasswordlessRequireResidentKey": "not specified",
  "webAuthnPolicyPasswordlessUserVerificationRequirement": "not specified",
  "webAuthnPolicyPasswordlessCreateTimeout": 0,
  "webAuthnPolicyPasswordlessAvoidSameAuthenticatorRegister": false,
  "webAuthnPolicyPasswordlessAcceptableAaguids": []
}
```

**Step 3: Create Keycloak Go client**

```go
// backend/internal/auth/keycloak/client.go
package keycloak

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client handles Keycloak authentication
type Client struct {
	baseURL      string
	realm        string
	clientID     string
	clientSecret string
	httpClient   *http.Client
}

// TokenResponse represents Keycloak token response
type TokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	TokenType        string `json:"token_type"`
	Scope            string `json:"scope"`
}

// UserInfo represents Keycloak user info
type UserInfo struct {
	Sub       string `json:"sub"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Preferred string `json:"preferred_username"`
}

// NewClient creates a new Keycloak client
func NewClient(baseURL, realm, clientID, clientSecret string) *Client {
	return &Client{
		baseURL:      baseURL,
		realm:        realm,
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// TokenURL returns the token endpoint URL
func (c *Client) TokenURL() string {
	return fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.baseURL, c.realm)
}

// UserInfoURL returns the userinfo endpoint URL
func (c *Client) UserInfoURL() string {
	return fmt.Sprintf("%s/realms/%s/protocol/openid-connect/userinfo", c.baseURL, c.realm)
}

// Login performs password grant login
func (c *Client) Login(ctx context.Context, username, password string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", c.clientID)
	data.Set("client_secret", c.clientSecret)
	data.Set("username", username)
	data.Set("password", password)

	req, err := http.NewRequestWithContext(ctx, "POST", c.TokenURL(), strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("login failed: %s", string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &tokenResp, nil
}

// RefreshToken refreshes an access token
func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", c.clientID)
	data.Set("client_secret", c.clientSecret)
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, "POST", c.TokenURL(), strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token refresh failed: %s", string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &tokenResp, nil
}

// GetUserInfo retrieves user information from access token
func (c *Client) GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.UserInfoURL(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get user info failed: %s", string(body))
	}

	var userInfo UserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &userInfo, nil
}

// Logout revokes the refresh token
func (c *Client) Logout(ctx context.Context, refreshToken string) error {
	data := url.Values{}
	data.Set("client_id", c.clientID)
	data.Set("client_secret", c.clientSecret)
	data.Set("refresh_token", refreshToken)

	logoutURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/logout", c.baseURL, c.realm)

	req, err := http.NewRequestWithContext(ctx, "POST", logoutURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("logout failed: %s", string(body))
	}

	return nil
}
```

**Step 4: Create Keycloak configuration**

```go
// backend/internal/auth/keycloak/config.go
package keycloak

import (
	"os"
)

// Config holds Keycloak configuration
type Config struct {
	BaseURL      string
	Realm        string
	ClientID     string
	ClientSecret string
}

// LoadConfig loads Keycloak configuration from environment
func LoadConfig() *Config {
	return &Config{
		BaseURL:      getEnv("KEYCLOAK_URL", "http://localhost:7082"),
		Realm:        getEnv("KEYCLOAK_REALM", "gaas-platform"),
		ClientID:     getEnv("KEYCLOAK_CLIENT_ID", "gaas-backend"),
		ClientSecret: getEnv("KEYCLOAK_CLIENT_SECRET", "gaas-backend-secret"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
```

**Step 5: Start Keycloak**

Run:
```bash
cd /home/anzhe/gaas-platform/deploy/keycloak
docker-compose up -d
```

Expected: Keycloak starts on port 7082

**Step 6: Verify Keycloak deployment**

Run:
```bash
curl http://localhost:7082/realms/gaas-platform/.well-known/openid-configuration
```

Expected: JSON response with OIDC configuration

**Step 7: Commit**

```bash
git add deploy/keycloak/ backend/internal/auth/keycloak/
git commit -m "feat(auth): add Keycloak deployment and Go client

- Add Docker Compose for Keycloak with PostgreSQL backend
- Add realm configuration with gaas-web and gaas-backend clients
- Add Go client for token management and user info
- Add configuration loading from environment"
```

---

### Task 2: Implement JWT Middleware for API Protection

**Files:**
- Create: `backend/internal/auth/jwt/middleware.go`
- Create: `backend/internal/auth/jwt/token.go`
- Create: `backend/internal/auth/jwt/claims.go`
- Test: `backend/internal/auth/jwt/middleware_test.go`

**Step 1: Create JWT claims structure**

```go
// backend/internal/auth/jwt/claims.go
package jwt

import (
	"github.com/golang-jwt/jwt/v5"
)

// GAASClaims represents custom JWT claims for GAAS platform
type GAASClaims struct {
	jwt.RegisteredClaims
	UserID    string   `json:"user_id"`
	Email     string   `json:"email"`
	Username  string   `json:"username"`
	Roles     []string `json:"roles"`
	Wallet    string   `json:"wallet,omitempty"`
}

// HasRole checks if the user has a specific role
func (c *GAASClaims) HasRole(role string) bool {
	for _, r := range c.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// IsAdmin checks if the user is an admin
func (c *GAASClaims) IsAdmin() bool {
	return c.HasRole("admin")
}
```

**Step 2: Create token validation logic**

```go
// backend/internal/auth/jwt/token.go
package jwt

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Validator handles JWT token validation
type Validator struct {
	keyFunc jwt.Keyfunc
	skipVerify bool
}

// NewValidator creates a new JWT validator with Keycloak public key
func NewValidator(keycloakCertsURL string) (*Validator, error) {
	// For development, we can skip signature verification
	// In production, fetch and cache Keycloak public keys
	skipVerify := keycloakCertsURL == ""

	return &Validator{
		keyFunc: func(token *jwt.Token) (interface{}, error) {
			// In production, verify algorithm and return public key
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			// Return nil for now - actual key verification would be implemented
			return nil, nil
		},
		skipVerify: skipVerify,
	}, nil
}

// NewValidatorWithSecret creates a validator for testing with a shared secret
func NewValidatorWithSecret(secret []byte) *Validator {
	return &Validator{
		keyFunc: func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return secret, nil
		},
		skipVerify: false,
	}
}

// Validate parses and validates a JWT token
func (v *Validator) Validate(tokenString string) (*GAASClaims, error) {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256", "HS256"}),
		jwt.WithIssuedAt(),
	)

	if v.skipVerify {
		// For development - parse without verification
		token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &GAASClaims{})
		if err != nil {
			return nil, fmt.Errorf("failed to parse token: %w", err)
		}

		if claims, ok := token.Claims.(*GAASClaims); ok {
			return claims, nil
		}
		return nil, fmt.Errorf("invalid claims structure")
	}

	token, err := parser.ParseWithClaims(tokenString, &GAASClaims{}, v.keyFunc)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if claims, ok := token.Claims.(*GAASClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GenerateToken creates a new JWT token (for testing/development)
func GenerateToken(claims *GAASClaims, secret []byte, duration time.Duration) (string, error) {
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(duration))
	claims.IssuedAt = jwt.NewNumericDate(time.Now())

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}
```

**Step 3: Create Gin middleware**

```go
// backend/internal/auth/jwt/middleware.go
package jwt

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ContextKey for storing claims in Gin context
type ContextKey string

const ClaimsContextKey ContextKey = "jwt_claims"

// Middleware creates a Gin middleware for JWT validation
func Middleware(validator *Validator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing authorization header",
			})
			c.Abort()
			return
		}

		// Extract Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header format",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate token
		claims, err := validator.Validate(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		// Store claims in context
		c.Set(string(ClaimsContextKey), claims)
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("username", claims.Username)
		c.Set("roles", claims.Roles)

		c.Next()
	}
}

// OptionalMiddleware creates a Gin middleware that validates JWT if present
func OptionalMiddleware(validator *Validator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.Next()
			return
		}

		tokenString := parts[1]
		claims, err := validator.Validate(tokenString)
		if err == nil {
			c.Set(string(ClaimsContextKey), claims)
			c.Set("user_id", claims.UserID)
			c.Set("email", claims.Email)
			c.Set("username", claims.Username)
			c.Set("roles", claims.Roles)
		}

		c.Next()
	}
}

// GetClaims retrieves JWT claims from Gin context
func GetClaims(c *gin.Context) (*GAASClaims, bool) {
	claims, exists := c.Get(string(ClaimsContextKey))
	if !exists {
		return nil, false
	}

	jwtClaims, ok := claims.(*GAASClaims)
	return jwtClaims, ok
}

// RequireRole creates middleware that requires a specific role
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, exists := GetClaims(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			c.Abort()
			return
		}

		if !claims.HasRole(role) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "insufficient permissions",
				"required_role": role,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAuth creates middleware that requires authentication
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, exists := GetClaims(c)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
```

**Step 4: Create middleware tests**

```go
// backend/internal/auth/jwt/middleware_test.go
package jwt

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMiddleware_ValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := []byte("test-secret")
	validator := NewValidatorWithSecret(secret)

	// Generate test token
	claims := &GAASClaims{
		UserID:   "user-123",
		Email:    "test@example.com",
		Username: "testuser",
		Roles:    []string{"user"},
	}
	token, err := GenerateToken(claims, secret, time.Hour)
	require.NoError(t, err)

	// Create router with middleware
	router := gin.New()
	router.Use(Middleware(validator))
	router.GET("/protected", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})

	// Test request with valid token
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "user-123")
}

func TestMiddleware_MissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator := NewValidatorWithSecret([]byte("test"))

	router := gin.New()
	router.Use(Middleware(validator))
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "missing authorization header")
}

func TestMiddleware_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	validator := NewValidatorWithSecret([]byte("test"))

	router := gin.New()
	router.Use(Middleware(validator))
	router.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRequireRole_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := []byte("test-secret")

	router := gin.New()
	router.Use(func(c *gin.Context) {
		// Simulate middleware setting claims
		c.Set(string(ClaimsContextKey), &GAASClaims{
			UserID: "user-123",
			Roles:  []string{"user", "admin"},
		})
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/admin", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "admin access granted"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequireRole_Forbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ClaimsContextKey), &GAASClaims{
			UserID: "user-123",
			Roles:  []string{"user"},
		})
		c.Next()
	})
	router.Use(RequireRole("admin"))
	router.GET("/admin", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "admin access granted"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/admin", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "insufficient permissions")
}

func TestGetClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("claims exist", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		expectedClaims := &GAASClaims{
			UserID: "user-123",
			Roles:  []string{"user"},
		}
		c.Set(string(ClaimsContextKey), expectedClaims)

		claims, ok := GetClaims(c)
		assert.True(t, ok)
		assert.Equal(t, "user-123", claims.UserID)
	})

	t.Run("claims do not exist", func(t *testing.T) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())

		claims, ok := GetClaims(c)
		assert.False(t, ok)
		assert.Nil(t, claims)
	})
}

func TestGAASClaims_HasRole(t *testing.T) {
	claims := &GAASClaims{
		Roles: []string{"user", "miner"},
	}

	assert.True(t, claims.HasRole("user"))
	assert.True(t, claims.HasRole("miner"))
	assert.False(t, claims.HasRole("admin"))
}

func TestGAASClaims_IsAdmin(t *testing.T) {
	t.Run("is admin", func(t *testing.T) {
		claims := &GAASClaims{Roles: []string{"admin"}}
		assert.True(t, claims.IsAdmin())
	})

	t.Run("is not admin", func(t *testing.T) {
		claims := &GAASClaims{Roles: []string{"user"}}
		assert.False(t, claims.IsAdmin())
	})
}
```

**Step 5: Run tests to verify**

Run:
```bash
cd /home/anzhe/gaas-platform/backend
go test ./internal/auth/jwt/... -v
```

Expected: All tests pass

**Step 6: Commit**

```bash
git add backend/internal/auth/jwt/
git commit -m "feat(auth): implement JWT middleware for API protection

- Add JWT claims structure with GAAS-specific fields
- Add token validation with Keycloak integration support
- Add Gin middleware for JWT authentication
- Add role-based access control helpers
- Add comprehensive unit tests"
```

---

### Task 3: Implement Authentication API Handlers

**Files:**
- Create: `backend/internal/api/handlers/auth.go`
- Create: `backend/internal/api/routes/auth.go`
- Create: `backend/internal/api/dto/auth.go`

**Step 1: Create authentication DTOs**

```go
// backend/internal/api/dto/auth.go
package dto

import (
	"time"
)

// LoginRequest represents login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginResponse represents login response
type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int       `json:"expires_in"`
	TokenType    string    `json:"token_type"`
	User         UserInfo  `json:"user"`
}

// RefreshTokenRequest represents refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RegisterRequest represents registration request
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Username string `json:"username" binding:"required,min=3,max=30"`
}

// UserInfo represents user information
type UserInfo struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Roles     []string  `json:"roles"`
	Wallet    string    `json:"wallet,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// WalletLoginRequest represents wallet login request
type WalletLoginRequest struct {
	WalletAddress string `json:"wallet_address" binding:"required"`
	Signature     string `json:"signature" binding:"required"`
	Message       string `json:"message" binding:"required"`
}

// LogoutRequest represents logout request
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
```

**Step 2: Create authentication handlers**

```go
// backend/internal/api/handlers/auth.go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gaas-platform/backend/internal/api/dto"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/auth/keycloak"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	keycloakClient *keycloak.Client
	jwtValidator   *jwt.Validator
	jwtSecret      []byte
}

// NewAuthHandler creates a new authentication handler
func NewAuthHandler(keycloakClient *keycloak.Client, jwtValidator *jwt.Validator, jwtSecret []byte) *AuthHandler {
	return &AuthHandler{
		keycloakClient: keycloakClient,
		jwtValidator:   jwtValidator,
		jwtSecret:      jwtSecret,
	}
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	// Authenticate with Keycloak
	tokenResp, err := h.keycloakClient.Login(c, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "authentication failed",
			"details": err.Error(),
		})
		return
	}

	// Get user info
	userInfo, err := h.keycloakClient.GetUserInfo(c, tokenResp.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to get user info",
			"details": err.Error(),
		})
		return
	}

	// Build response
	resp := dto.LoginResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
		TokenType:    tokenResp.TokenType,
		User: dto.UserInfo{
			ID:       userInfo.Sub,
			Email:    userInfo.Email,
			Username: userInfo.Preferred,
			Roles:    []string{"user"}, // Would be fetched from Keycloak
		},
	}

	c.JSON(http.StatusOK, resp)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	tokenResp, err := h.keycloakClient.RefreshToken(c, req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "token refresh failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
		TokenType:    tokenResp.TokenType,
	})
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	if err := h.keycloakClient.Logout(c, req.RefreshToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "logout failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "logout successful",
	})
}

// GetCurrentUser returns current user information
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "authentication required",
		})
		return
	}

	c.JSON(http.StatusOK, dto.UserInfo{
		ID:       claims.UserID,
		Email:    claims.Email,
		Username: claims.Username,
		Roles:    claims.Roles,
		Wallet:   claims.Wallet,
	})
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	// TODO: Implement Keycloak user registration
	// For now, return placeholder
	c.JSON(http.StatusCreated, dto.UserInfo{
		ID:       uuid.New().String(),
		Email:    req.Email,
		Username: req.Username,
		Roles:    []string{"user"},
	})
}

// WalletLogin handles wallet-based authentication
func (h *AuthHandler) WalletLogin(c *gin.Context) {
	var req dto.WalletLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	// TODO: Implement wallet signature verification
	// 1. Verify signature against wallet address
	// 2. Create or retrieve user associated with wallet
	// 3. Generate JWT token

	c.JSON(http.StatusOK, dto.LoginResponse{
		AccessToken:  "placeholder-token",
		RefreshToken: "placeholder-refresh",
		ExpiresIn:    3600,
		TokenType:    "Bearer",
		User: dto.UserInfo{
			ID:     uuid.New().String(),
			Wallet: req.WalletAddress,
			Roles:  []string{"user"},
		},
	})
}
```

**Step 3: Create authentication routes**

```go
// backend/internal/api/routes/auth.go
package routes

import (
	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/api/handlers"
	"gaas-platform/backend/internal/auth/jwt"
)

// RegisterAuthRoutes registers authentication routes
func RegisterAuthRoutes(router *gin.RouterGroup, authHandler *handlers.AuthHandler, jwtValidator *jwt.Validator) {
	// Public routes
	router.POST("/login", authHandler.Login)
	router.POST("/refresh", authHandler.RefreshToken)
	router.POST("/register", authHandler.Register)
	router.POST("/wallet/login", authHandler.WalletLogin)

	// Protected routes
	protected := router.Group("")
	protected.Use(jwt.Middleware(jwtValidator))
	{
		protected.GET("/me", authHandler.GetCurrentUser)
		protected.POST("/logout", authHandler.Logout)
	}
}
```

**Step 4: Commit**

```bash
git add backend/internal/api/handlers/auth.go backend/internal/api/routes/auth.go backend/internal/api/dto/auth.go
git commit -m "feat(auth): implement authentication API handlers

- Add authentication DTOs for login, register, wallet login
- Add auth handlers for Keycloak integration
- Add protected routes with JWT middleware
- Add current user endpoint"
```

---

### Task 4: Integrate API Gateway with Bifrost

**Files:**
- Create: `backend/internal/api/middleware/billing.go`
- Create: `backend/internal/api/middleware/ratelimit.go`
- Create: `backend/internal/api/handlers/ai.go`
- Create: `backend/internal/api/routes/ai.go`

**Step 1: Create billing middleware**

```go
// backend/internal/api/middleware/billing.go
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// BillingMiddleware tracks and deducts tokens for AI usage
type BillingMiddleware struct {
	billingService BillingService
}

// BillingService interface for billing operations
type BillingService interface {
	DeductTokens(userID string, tokens int64) error
	GetBalance(userID string) (int64, error)
}

// NewBillingMiddleware creates a new billing middleware
func NewBillingMiddleware(service BillingService) *BillingMiddleware {
	return &BillingMiddleware{
		billingService: service,
	}
}

// TrackUsage tracks token usage and deducts from user balance
func (m *BillingMiddleware) TrackUsage() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Store initial request info
		c.Set("track_billing", true)

		c.Next()

		// After request completes, calculate and deduct tokens
		if usage, exists := c.Get("token_usage"); exists {
			if tokens, ok := usage.(int64); ok && tokens > 0 {
				userID, _ := c.Get("user_id")
				if userIDStr, ok := userID.(string); ok {
					// Deduct tokens asynchronously
					go m.billingService.DeductTokens(userIDStr, tokens)
				}
			}
		}
	}
}

// CheckBalance checks if user has sufficient balance
func (m *BillingMiddleware) CheckBalance(minimum int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			c.Abort()
			return
		}

		userIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "invalid user ID",
			})
			c.Abort()
			return
		}

		balance, err := m.billingService.GetBalance(userIDStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "failed to check balance",
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		if balance < minimum {
			c.JSON(http.StatusPaymentRequired, gin.H{
				"error":          "insufficient balance",
				"current_balance": balance,
				"required":       minimum,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
```

**Step 2: Create rate limiting middleware**

```go
// backend/internal/api/middleware/ratelimit.go
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	requests map[string]*rateLimitEntry
	mu       sync.RWMutex
	rate     int           // requests per period
	period   time.Duration // time period
}

type rateLimitEntry struct {
	tokens    int
	lastCheck time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate int, period time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: make(map[string]*rateLimitEntry),
		rate:     rate,
		period:   period,
	}
}

// Limit applies rate limiting based on user ID
func (rl *RateLimiter) Limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			// Apply IP-based limiting for unauthenticated requests
			userID = c.ClientIP()
		}

		key, ok := userID.(string)
		if !ok {
			key = c.ClientIP()
		}

		if !rl.allow(key) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (rl *RateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	entry, exists := rl.requests[key]

	if !exists {
		rl.requests[key] = &rateLimitEntry{
			tokens:    rl.rate - 1,
			lastCheck: now,
		}
		return true
	}

	// Calculate tokens to add based on time elapsed
	elapsed := now.Sub(entry.lastCheck)
	tokensToAdd := int(elapsed / rl.period * time.Duration(rl.rate))

	if tokensToAdd > 0 {
		entry.tokens = min(entry.tokens+tokensToAdd, rl.rate)
		entry.lastCheck = now
	}

	if entry.tokens > 0 {
		entry.tokens--
		return true
	}

	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

**Step 3: Create AI handlers using Bifrost**

```go
// backend/internal/api/handlers/ai.go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/gateway/bifrost"
)

// AIHandler handles AI-related requests
type AIHandler struct {
	bifrostClient *bifrost.Client
}

// NewAIHandler creates a new AI handler
func NewAIHandler(bifrostClient *bifrost.Client) *AIHandler {
	return &AIHandler{
		bifrostClient: bifrostClient,
	}
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Model    string    `json:"model" binding:"required"`
	Messages []Message `json:"messages" binding:"required,min=1"`
	Stream   bool      `json:"stream,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatCompletionResponse represents a chat completion response
type ChatCompletionResponse struct {
	ID      string   `json:"id"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice represents a completion choice
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage represents token usage
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// CreateChatCompletion handles chat completion requests
func (h *AIHandler) CreateChatCompletion(c *gin.Context) {
	var req ChatCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	// Get user context
	userID, _ := c.Get("user_id")
	userIDStr, _ := userID.(string)

	// Convert to Bifrost request
	bifrostReq := &bifrost.ChatCompletionRequest{
		Model: req.Model,
		GAASContext: &bifrost.GAASContext{
			UserID: userIDStr,
		},
	}

	for _, msg := range req.Messages {
		bifrostReq.Messages = append(bifrostReq.Messages, bifrost.ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// Call Bifrost
	resp, err := h.bifrostClient.CreateChatCompletion(c, bifrostReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "AI request failed",
			"details": err.Error(),
		})
		return
	}

	// Track usage for billing
	if resp.Usage != nil {
		c.Set("token_usage", resp.Usage.TotalTokens)
	}

	// Convert response
	var choices []Choice
	for i, ch := range resp.Choices {
		choices = append(choices, Choice{
			Index: i,
			Message: Message{
				Role:    ch.Message.Role,
				Content: ch.Message.Content,
			},
			FinishReason: ch.FinishReason,
		})
	}

	c.JSON(http.StatusOK, ChatCompletionResponse{
		ID:      resp.ID,
		Model:   resp.Model,
		Choices: choices,
		Usage: Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	})
}

// ListModels returns available AI models
func (h *AIHandler) ListModels(c *gin.Context) {
	// Return configured models from Bifrost
	models := []gin.H{
		{
			"id":          "smart",
			"name":        "Smart Router",
			"description": "Automatically selects the best model",
			"provider":    "bifrost",
		},
		{
			"id":          "fast",
			"name":        "Fast Response",
			"description": "Optimized for quick responses",
			"provider":    "bifrost",
		},
		{
			"id":          "code",
			"name":        "Code Generation",
			"description": "Optimized for code generation tasks",
			"provider":    "bifrost",
		},
		{
			"id":          "iquest-coder-40b",
			"name":        "IQuest Coder 40B",
			"description": "Local code generation model",
			"provider":    "local",
		},
		{
			"id":          "qwen3.5-35b",
			"name":        "Qwen3.5-35B",
			"description": "Local general purpose model",
			"provider":    "local",
		},
		{
			"id":          "moonshotai/kimi-k2.5",
			"name":        "Kimi K2.5",
			"description": "Long context conversation",
			"provider":    "nvidia",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"models": models,
	})
}
```

**Step 4: Create AI routes**

```go
// backend/internal/api/routes/ai.go
package routes

import (
	"github.com/gin-gonic/gin"

	"gaas-platform/backend/internal/api/handlers"
	"gaas-platform/backend/internal/api/middleware"
	"gaas-platform/backend/internal/auth/jwt"
)

// RegisterAIRoutes registers AI-related routes
func RegisterAIRoutes(
	router *gin.RouterGroup,
	aiHandler *handlers.AIHandler,
	jwtValidator *jwt.Validator,
	billingMiddleware *middleware.BillingMiddleware,
	rateLimiter *middleware.RateLimiter,
) {
	// AI routes - protected and rate limited
	ai := router.Group("/ai")
	ai.Use(jwt.Middleware(jwtValidator))
	ai.Use(rateLimiter.Limit())
	ai.Use(billingMiddleware.TrackUsage())
	{
		ai.POST("/chat/completions", aiHandler.CreateChatCompletion)
		ai.GET("/models", aiHandler.ListModels)
	}
}
```

**Step 5: Commit**

```bash
git add backend/internal/api/middleware/ backend/internal/api/handlers/ai.go backend/internal/api/routes/ai.go
git commit -m "feat(api): implement API Gateway middleware and AI handlers

- Add billing middleware for token tracking and balance checking
- Add rate limiting middleware with token bucket algorithm
- Add AI handlers for chat completions using Bifrost
- Add model listing endpoint
- Integrate JWT, billing, and rate limiting for AI routes"
```

---

## Week 2: Frontend API Integration + AI Model Market

### Task 5: Setup TanStack Query and API Client

**Files:**
- Create: `frontend/src/services/api/client.ts`
- Create: `frontend/src/services/api/config.ts`
- Create: `frontend/src/services/query/provider.tsx`
- Create: `frontend/src/types/api.ts`

**Step 1: Create API client configuration**

```typescript
// frontend/src/services/api/config.ts
export const API_CONFIG = {
  BASE_URL: import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1',
  TIMEOUT: 30000,
  RETRY_COUNT: 3,
  STALE_TIME: 5 * 60 * 1000, // 5 minutes
  CACHE_TIME: 10 * 60 * 1000, // 10 minutes
} as const;

export const API_ENDPOINTS = {
  AUTH: {
    LOGIN: '/auth/login',
    REGISTER: '/auth/register',
    REFRESH: '/auth/refresh',
    LOGOUT: '/auth/logout',
    ME: '/auth/me',
    WALLET_LOGIN: '/auth/wallet/login',
  },
  AI: {
    CHAT: '/ai/chat/completions',
    MODELS: '/ai/models',
  },
  WORKFLOW: {
    LIST: '/workflows',
    CREATE: '/workflows',
    GET: (id: string) => `/workflows/${id}`,
    UPDATE: (id: string) => `/workflows/${id}`,
    DELETE: (id: string) => `/workflows/${id}`,
    EXECUTE: (id: string) => `/workflows/${id}/execute`,
  },
  MARKETPLACE: {
    MODELS: '/marketplace/models',
    APIS: '/marketplace/apis',
    SKILLS: '/marketplace/skills',
  },
  BILLING: {
    BALANCE: '/billing/balance',
    USAGE: '/billing/usage',
  },
} as const;
```

**Step 2: Create API client with interceptors**

```typescript
// frontend/src/services/api/client.ts
import { API_CONFIG } from './config';

interface RequestConfig extends RequestInit {
  skipAuth?: boolean;
}

class ApiClient {
  private baseURL: string;
  private defaultHeaders: Record<string, string>;

  constructor() {
    this.baseURL = API_CONFIG.BASE_URL;
    this.defaultHeaders = {
      'Content-Type': 'application/json',
    };
  }

  private async request<T>(
    endpoint: string,
    config: RequestConfig = {}
  ): Promise<T> {
    const { skipAuth, ...requestConfig } = config;
    const url = `${this.baseURL}${endpoint}`;

    const headers: Record<string, string> = {
      ...this.defaultHeaders,
      ...((config.headers as Record<string, string>) || {}),
    };

    // Add auth token if not skipped
    if (!skipAuth) {
      const token = localStorage.getItem('access_token');
      if (token) {
        headers['Authorization'] = `Bearer ${token}`;
      }
    }

    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), API_CONFIG.TIMEOUT);

    try {
      const response = await fetch(url, {
        ...requestConfig,
        headers,
        signal: controller.signal,
      });

      clearTimeout(timeoutId);

      // Handle token expiration
      if (response.status === 401) {
        const refreshed = await this.refreshToken();
        if (refreshed) {
          // Retry the original request
          return this.request(endpoint, config);
        } else {
          // Redirect to login
          localStorage.removeItem('access_token');
          localStorage.removeItem('refresh_token');
          window.location.href = '/login';
          throw new Error('Session expired');
        }
      }

      if (!response.ok) {
        const error = await response.json().catch(() => ({}));
        throw new ApiError(
          error.error || 'Request failed',
          response.status,
          error.details
        );
      }

      // Handle empty responses
      if (response.status === 204) {
        return undefined as T;
      }

      return await response.json();
    } catch (error) {
      clearTimeout(timeoutId);
      throw error;
    }
  }

  private async refreshToken(): Promise<boolean> {
    const refreshToken = localStorage.getItem('refresh_token');
    if (!refreshToken) return false;

    try {
      const response = await fetch(`${this.baseURL}/auth/refresh`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refreshToken }),
      });

      if (!response.ok) return false;

      const data = await response.json();
      localStorage.setItem('access_token', data.access_token);
      localStorage.setItem('refresh_token', data.refresh_token);
      return true;
    } catch {
      return false;
    }
  }

  // HTTP methods
  get<T>(endpoint: string, config?: RequestConfig): Promise<T> {
    return this.request<T>(endpoint, { ...config, method: 'GET' });
  }

  post<T>(endpoint: string, body: unknown, config?: RequestConfig): Promise<T> {
    return this.request<T>(endpoint, {
      ...config,
      method: 'POST',
      body: JSON.stringify(body),
    });
  }

  put<T>(endpoint: string, body: unknown, config?: RequestConfig): Promise<T> {
    return this.request<T>(endpoint, {
      ...config,
      method: 'PUT',
      body: JSON.stringify(body),
    });
  }

  patch<T>(endpoint: string, body: unknown, config?: RequestConfig): Promise<T> {
    return this.request<T>(endpoint, {
      ...config,
      method: 'PATCH',
      body: JSON.stringify(body),
    });
  }

  delete<T>(endpoint: string, config?: RequestConfig): Promise<T> {
    return this.request<T>(endpoint, { ...config, method: 'DELETE' });
  }
}

// Custom API error class
export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public details?: string
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

export const apiClient = new ApiClient();
```

**Step 3: Create API types**

```typescript
// frontend/src/types/api.ts
// Auth types
export interface LoginRequest {
  email: string;
  password: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  expires_in: number;
  token_type: string;
  user: UserInfo;
}

export interface RegisterRequest {
  email: string;
  password: string;
  username: string;
}

export interface WalletLoginRequest {
  wallet_address: string;
  signature: string;
  message: string;
}

export interface UserInfo {
  id: string;
  email: string;
  username: string;
  roles: string[];
  wallet?: string;
  created_at?: string;
}

// AI types
export interface ChatMessage {
  role: 'system' | 'user' | 'assistant';
  content: string;
}

export interface ChatCompletionRequest {
  model: string;
  messages: ChatMessage[];
  stream?: boolean;
}

export interface ChatCompletionResponse {
  id: string;
  model: string;
  choices: {
    index: number;
    message: ChatMessage;
    finish_reason: string;
  }[];
  usage: {
    prompt_tokens: number;
    completion_tokens: number;
    total_tokens: number;
  };
}

export interface AIModel {
  id: string;
  name: string;
  description: string;
  provider: string;
}

// Workflow types
export interface Workflow {
  id: string;
  name: string;
  description: string;
  status: 'draft' | 'active' | 'paused';
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
  created_at: string;
  updated_at: string;
}

export interface WorkflowNode {
  id: string;
  type: string;
  position: { x: number; y: number };
  data: Record<string, unknown>;
}

export interface WorkflowEdge {
  id: string;
  source: string;
  target: string;
  type?: string;
}

export interface CreateWorkflowRequest {
  name: string;
  description?: string;
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
}

// Marketplace types
export interface ModelListing {
  id: string;
  name: string;
  description: string;
  provider: string;
  pricing: {
    input: number;
    output: number;
  };
}

// Billing types
export interface BalanceInfo {
  balance: number;
  currency: string;
}

export interface UsageInfo {
  tokens_used: number;
  requests_made: number;
  period: string;
}
```

**Step 4: Setup TanStack Query provider**

```typescript
// frontend/src/services/query/provider.tsx
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';
import { ReactNode } from 'react';
import { API_CONFIG } from '../api/config';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: API_CONFIG.STALE_TIME,
      gcTime: API_CONFIG.CACHE_TIME,
      retry: API_CONFIG.RETRY_COUNT,
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 1,
    },
  },
});

interface QueryProviderProps {
  children: ReactNode;
}

export function QueryProvider({ children }: QueryProviderProps) {
  return (
    <QueryClientProvider client={queryClient}>
      {children}
      {import.meta.env.DEV && <ReactQueryDevtools initialIsOpen={false} />}
    </QueryClientProvider>
  );
}

export { queryClient };
```

**Step 5: Commit**

```bash
git add frontend/src/services/api/ frontend/src/services/query/ frontend/src/types/api.ts
git commit -m "feat(frontend): setup TanStack Query and API client

- Add API configuration with environment-based URLs
- Add ApiClient class with interceptors for auth and error handling
- Add TypeScript types for Auth, AI, Workflow, and Marketplace
- Add TanStack Query provider with default options"
```

---

### Task 6: Create Authentication Hooks and Services

**Files:**
- Create: `frontend/src/services/api/auth.ts`
- Create: `frontend/src/hooks/useAuth.ts`
- Create: `frontend/src/hooks/useLogin.ts`
- Create: `frontend/src/hooks/useCurrentUser.ts`

**Step 1: Create auth API service**

```typescript
// frontend/src/services/api/auth.ts
import { apiClient } from './client';
import { API_ENDPOINTS } from './config';
import type {
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  WalletLoginRequest,
  UserInfo,
} from '@/types/api';

export const authApi = {
  login: (data: LoginRequest): Promise<LoginResponse> =>
    apiClient.post(API_ENDPOINTS.AUTH.LOGIN, data, { skipAuth: true }),

  register: (data: RegisterRequest): Promise<UserInfo> =>
    apiClient.post(API_ENDPOINTS.AUTH.REGISTER, data, { skipAuth: true }),

  refreshToken: (refreshToken: string): Promise<LoginResponse> =>
    apiClient.post(API_ENDPOINTS.AUTH.REFRESH, { refresh_token: refreshToken }, { skipAuth: true }),

  logout: (refreshToken: string): Promise<void> =>
    apiClient.post(API_ENDPOINTS.AUTH.LOGOUT, { refresh_token: refreshToken }),

  getCurrentUser: (): Promise<UserInfo> =>
    apiClient.get(API_ENDPOINTS.AUTH.ME),

  walletLogin: (data: WalletLoginRequest): Promise<LoginResponse> =>
    apiClient.post(API_ENDPOINTS.AUTH.WALLET_LOGIN, data, { skipAuth: true }),
};
```

**Step 2: Create auth hooks**

```typescript
// frontend/src/hooks/useLogin.ts
import { useMutation } from '@tanstack/react-query';
import { authApi } from '@/services/api/auth';
import type { LoginRequest, LoginResponse } from '@/types/api';

interface UseLoginOptions {
  onSuccess?: (data: LoginResponse) => void;
  onError?: (error: Error) => void;
}

export function useLogin(options: UseLoginOptions = {}) {
  return useMutation({
    mutationFn: (data: LoginRequest) => authApi.login(data),
    onSuccess: (data) => {
      // Store tokens
      localStorage.setItem('access_token', data.access_token);
      localStorage.setItem('refresh_token', data.refresh_token);
      localStorage.setItem('user', JSON.stringify(data.user));
      options.onSuccess?.(data);
    },
    onError: options.onError,
  });
}
```

```typescript
// frontend/src/hooks/useCurrentUser.ts
import { useQuery } from '@tanstack/react-query';
import { authApi } from '@/services/api/auth';

const USER_QUERY_KEY = ['user', 'current'];

export function useCurrentUser() {
  return useQuery({
    queryKey: USER_QUERY_KEY,
    queryFn: () => authApi.getCurrentUser(),
    staleTime: 5 * 60 * 1000, // 5 minutes
    retry: false,
  });
}

export function getCurrentUserQueryKey() {
  return USER_QUERY_KEY;
}
```

```typescript
// frontend/src/hooks/useAuth.ts
import { useCallback } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useCurrentUser, getCurrentUserQueryKey } from './useCurrentUser';
import { authApi } from '@/services/api/auth';

export function useAuth() {
  const queryClient = useQueryClient();
  const { data: user, isLoading, error } = useCurrentUser();

  const logout = useCallback(async () => {
    const refreshToken = localStorage.getItem('refresh_token');
    if (refreshToken) {
      try {
        await authApi.logout(refreshToken);
      } catch {
        // Ignore logout errors
      }
    }

    // Clear storage
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    localStorage.removeItem('user');

    // Clear query cache
    queryClient.removeQueries({ queryKey: getCurrentUserQueryKey() });

    // Redirect to login
    window.location.href = '/login';
  }, [queryClient]);

  const isAuthenticated = !!user;
  const isAdmin = user?.roles.includes('admin') ?? false;

  return {
    user,
    isLoading,
    isAuthenticated,
    isAdmin,
    error,
    logout,
  };
}
```

**Step 3: Commit**

```bash
git add frontend/src/services/api/auth.ts frontend/src/hooks/useAuth.ts frontend/src/hooks/useLogin.ts frontend/src/hooks/useCurrentUser.ts
git commit -m "feat(frontend): add authentication hooks and services

- Add auth API service with login, register, logout methods
- Add useLogin hook with token storage
- Add useCurrentUser hook for fetching user data
- Add useAuth hook for authentication state management"
```

---

### Task 7: Create AI Service Hooks

**Files:**
- Create: `frontend/src/services/api/ai.ts`
- Create: `frontend/src/hooks/useChat.ts`
- Create: `frontend/src/hooks/useAIModels.ts`

**Step 1: Create AI API service**

```typescript
// frontend/src/services/api/ai.ts
import { apiClient } from './client';
import { API_ENDPOINTS } from './config';
import type {
  ChatCompletionRequest,
  ChatCompletionResponse,
  AIModel,
} from '@/types/api';

export const aiApi = {
  createChatCompletion: (data: ChatCompletionRequest): Promise<ChatCompletionResponse> =>
    apiClient.post(API_ENDPOINTS.AI.CHAT, data),

  getModels: (): Promise<{ models: AIModel[] }> =>
    apiClient.get(API_ENDPOINTS.AI.MODELS),
};
```

**Step 2: Create chat hook**

```typescript
// frontend/src/hooks/useChat.ts
import { useState, useCallback } from 'react';
import { useMutation } from '@tanstack/react-query';
import { aiApi } from '@/services/api/ai';
import type { ChatMessage, ChatCompletionRequest } from '@/types/api';

interface UseChatOptions {
  model?: string;
}

export function useChat(options: UseChatOptions = {}) {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [isStreaming, setIsStreaming] = useState(false);

  const chatMutation = useMutation({
    mutationFn: (data: ChatCompletionRequest) => aiApi.createChatCompletion(data),
  });

  const sendMessage = useCallback(
    async (content: string) => {
      const userMessage: ChatMessage = { role: 'user', content };
      setMessages((prev) => [...prev, userMessage]);
      setIsStreaming(true);

      try {
        const response = await chatMutation.mutateAsync({
          model: options.model || 'smart',
          messages: [...messages, userMessage],
        });

        const assistantMessage = response.choices[0]?.message;
        if (assistantMessage) {
          setMessages((prev) => [...prev, assistantMessage]);
        }

        return response;
      } finally {
        setIsStreaming(false);
      }
    },
    [messages, options.model, chatMutation]
  );

  const clearMessages = useCallback(() => {
    setMessages([]);
  }, []);

  return {
    messages,
    sendMessage,
    clearMessages,
    isLoading: chatMutation.isPending || isStreaming,
    error: chatMutation.error,
  };
}
```

**Step 3: Create AI models hook**

```typescript
// frontend/src/hooks/useAIModels.ts
import { useQuery } from '@tanstack/react-query';
import { aiApi } from '@/services/api/ai';

const MODELS_QUERY_KEY = ['ai', 'models'];

export function useAIModels() {
  return useQuery({
    queryKey: MODELS_QUERY_KEY,
    queryFn: () => aiApi.getModels(),
    staleTime: 10 * 60 * 1000, // 10 minutes
  });
}
```

**Step 4: Commit**

```bash
git add frontend/src/services/api/ai.ts frontend/src/hooks/useChat.ts frontend/src/hooks/useAIModels.ts
git commit -m "feat(frontend): add AI service hooks

- Add AI API service for chat completions and model listing
- Add useChat hook with message state management
- Add useAIModels hook for fetching available models"
```

---

## Week 3: Wallet Integration + Final Integration

### Task 8: Implement Aptos Wallet Adapter

**Files:**
- Create: `frontend/src/services/wallet/aptos.ts`
- Create: `frontend/src/hooks/useWallet.ts`
- Create: `frontend/src/components/wallet/WalletButton.tsx`

**Step 1: Create wallet service**

```typescript
// frontend/src/services/wallet/aptos.ts
import { Aptos, AptosConfig, Network } from '@aptos-labs/ts-sdk';

const config = new AptosConfig({
  network: Network.TESTNET, // Change to MAINNET for production
});

export const aptosClient = new Aptos(config);

// Wallet adapter interface
export interface WalletAdapter {
  name: string;
  icon: string;
  connect: () => Promise<string>; // Returns wallet address
  disconnect: () => Promise<void>;
  signMessage: (message: string) => Promise<string>;
  isInstalled: () => boolean;
}

// Petra wallet adapter
export const petraWallet: WalletAdapter = {
  name: 'Petra',
  icon: '/wallets/petra.svg',

  isInstalled: () => {
    return typeof window !== 'undefined' && 'aptos' in window;
  },

  connect: async () => {
    if (!petraWallet.isInstalled()) {
      throw new Error('Petra wallet is not installed');
    }

    const aptos = (window as Window & { aptos?: { connect: () => Promise<{ address: string }> } }).aptos;
    if (!aptos) {
      throw new Error('Petra wallet not found');
    }

    const response = await aptos.connect();
    return response.address;
  },

  disconnect: async () => {
    const aptos = (window as Window & { aptos?: { disconnect: () => Promise<void> } }).aptos;
    if (aptos) {
      await aptos.disconnect();
    }
  },

  signMessage: async (message: string) => {
    const aptos = (window as Window & { aptos?: { signMessage: (args: { message: string }) => Promise<{ signature: string }> } }).aptos;
    if (!aptos) {
      throw new Error('Petra wallet not found');
    }

    const response = await aptos.signMessage({ message });
    return response.signature;
  },
};

// Martian wallet adapter
export const martianWallet: WalletAdapter = {
  name: 'Martian',
  icon: '/wallets/martian.svg',

  isInstalled: () => {
    return typeof window !== 'undefined' && 'martian' in window;
  },

  connect: async () => {
    if (!martianWallet.isInstalled()) {
      throw new Error('Martian wallet is not installed');
    }

    const martian = (window as Window & { martian?: { connect: () => Promise<string> } }).martian;
    if (!martian) {
      throw new Error('Martian wallet not found');
    }

    return await martian.connect();
  },

  disconnect: async () => {
    const martian = (window as Window & { martian?: { disconnect: () => Promise<void> } }).martian;
    if (martian) {
      await martian.disconnect();
    }
  },

  signMessage: async (message: string) => {
    const martian = (window as Window & { martian?: { signMessage: (message: string) => Promise<string> } }).martian;
    if (!martian) {
      throw new Error('Martian wallet not found');
    }

    return await martian.signMessage(message);
  },
};

export const supportedWallets = [petraWallet, martianWallet];

// Get wallet balance
export async function getBalance(address: string): Promise<string> {
  try {
    const resource = await aptosClient.getAccountResource({
      accountAddress: address,
      resourceType: '0x1::coin::CoinStore<0x1::aptos_coin::AptosCoin>',
    });

    const balance = (resource as { coin: { value: string } }).coin.value;
    return balance;
  } catch {
    return '0';
  }
}
```

**Step 2: Create wallet hook**

```typescript
// frontend/src/hooks/useWallet.ts
import { useState, useCallback, useEffect } from 'react';
import {
  supportedWallets,
  type WalletAdapter,
  getBalance,
} from '@/services/wallet/aptos';
import { useWalletLogin } from './useWalletLogin';

interface UseWalletReturn {
  address: string | null;
  balance: string;
  isConnecting: boolean;
  isConnected: boolean;
  error: Error | null;
  connect: (wallet: WalletAdapter) => Promise<void>;
  disconnect: () => Promise<void>;
  refreshBalance: () => Promise<void>;
  supportedWallets: WalletAdapter[];
}

export function useWallet(): UseWalletReturn {
  const [address, setAddress] = useState<string | null>(null);
  const [balance, setBalance] = useState<string>('0');
  const [isConnecting, setIsConnecting] = useState(false);
  const [error, setError] = useState<Error | null>(null);
  const walletLogin = useWalletLogin();

  // Load saved wallet on mount
  useEffect(() => {
    const savedAddress = localStorage.getItem('wallet_address');
    if (savedAddress) {
      setAddress(savedAddress);
      getBalance(savedAddress).then(setBalance).catch(console.error);
    }
  }, []);

  const connect = useCallback(
    async (wallet: WalletAdapter) => {
      setIsConnecting(true);
      setError(null);

      try {
        const walletAddress = await wallet.connect();
        setAddress(walletAddress);
        localStorage.setItem('wallet_address', walletAddress);

        // Get balance
        const bal = await getBalance(walletAddress);
        setBalance(bal);

        // Sign message for backend authentication
        const message = `Login to GAAS Platform at ${Date.now()}`;
        const signature = await wallet.signMessage(message);

        // Authenticate with backend
        await walletLogin.mutateAsync({
          wallet_address: walletAddress,
          signature,
          message,
        });
      } catch (err) {
        setError(err instanceof Error ? err : new Error('Failed to connect wallet'));
        throw err;
      } finally {
        setIsConnecting(false);
      }
    },
    [walletLogin]
  );

  const disconnect = useCallback(async () => {
    // Find connected wallet and disconnect
    for (const wallet of supportedWallets) {
      if (wallet.isInstalled()) {
        try {
          await wallet.disconnect();
        } catch {
          // Ignore errors
        }
      }
    }

    setAddress(null);
    setBalance('0');
    localStorage.removeItem('wallet_address');
  }, []);

  const refreshBalance = useCallback(async () => {
    if (address) {
      const bal = await getBalance(address);
      setBalance(bal);
    }
  }, [address]);

  return {
    address,
    balance,
    isConnecting,
    isConnected: !!address,
    error,
    connect,
    disconnect,
    refreshBalance,
    supportedWallets,
  };
}
```

```typescript
// frontend/src/hooks/useWalletLogin.ts
import { useMutation } from '@tanstack/react-query';
import { authApi } from '@/services/api/auth';
import type { WalletLoginRequest, LoginResponse } from '@/types/api';

interface UseWalletLoginOptions {
  onSuccess?: (data: LoginResponse) => void;
  onError?: (error: Error) => void;
}

export function useWalletLogin(options: UseWalletLoginOptions = {}) {
  return useMutation({
    mutationFn: (data: WalletLoginRequest) => authApi.walletLogin(data),
    onSuccess: (data) => {
      localStorage.setItem('access_token', data.access_token);
      localStorage.setItem('refresh_token', data.refresh_token);
      localStorage.setItem('user', JSON.stringify(data.user));
      options.onSuccess?.(data);
    },
    onError: options.onError,
  });
}
```

**Step 3: Create wallet button component**

```typescript
// frontend/src/components/wallet/WalletButton.tsx
import { useState } from 'react';
import { useWallet } from '@/hooks/useWallet';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';

export function WalletButton() {
  const { address, balance, isConnected, isConnecting, connect, disconnect, supportedWallets } = useWallet();
  const [showWalletDialog, setShowWalletDialog] = useState(false);

  if (isConnected && address) {
    return (
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="outline">
            {address.slice(0, 6)}...{address.slice(-4)}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem disabled>
            Balance: {(parseInt(balance) / 1e8).toFixed(2)} APT
          </DropdownMenuItem>
          <DropdownMenuItem onClick={disconnect}>Disconnect</DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    );
  }

  return (
    <>
      <Button onClick={() => setShowWalletDialog(true)} disabled={isConnecting}>
        {isConnecting ? 'Connecting...' : 'Connect Wallet'}
      </Button>

      <Dialog open={showWalletDialog} onOpenChange={setShowWalletDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Connect Wallet</DialogTitle>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            {supportedWallets.map((wallet) => (
              <Button
                key={wallet.name}
                variant="outline"
                className="flex items-center gap-3 h-16"
                onClick={() => {
                  connect(wallet);
                  setShowWalletDialog(false);
                }}
                disabled={!wallet.isInstalled()}
              >
                <img src={wallet.icon} alt={wallet.name} className="w-8 h-8" />
                <div className="flex flex-col items-start">
                  <span className="font-semibold">{wallet.name}</span>
                  {!wallet.isInstalled() && (
                    <span className="text-xs text-muted-foreground">Not installed</span>
                  )}
                </div>
              </Button>
            ))}
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}
```

**Step 4: Commit**

```bash
git add frontend/src/services/wallet/ frontend/src/hooks/useWallet.ts frontend/src/hooks/useWalletLogin.ts frontend/src/components/wallet/WalletButton.tsx
git commit -m "feat(frontend): implement Aptos wallet integration

- Add wallet adapters for Petra and Martian wallets
- Add useWallet hook for wallet connection state
- Add useWalletLogin hook for backend authentication
- Add WalletButton component with wallet selection dialog"
```

---

### Task 9: Integrate Routes into Main Application

**Files:**
- Modify: `backend/cmd/server/main.go`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/main.tsx`

**Step 1: Integrate auth and AI routes into Go server**

Add to `backend/cmd/server/main.go`:

```go
// Add imports
import (
    // ... existing imports
    "gaas-platform/backend/internal/api/handlers"
    "gaas-platform/backend/internal/api/routes"
    "gaas-platform/backend/internal/auth/jwt"
    "gaas-platform/backend/internal/auth/keycloak"
    "gaas-platform/backend/internal/gateway/bifrost"
)

// In main function, add route registration:
func main() {
    // ... existing setup

    // Initialize Keycloak client
    keycloakConfig := keycloak.LoadConfig()
    keycloakClient := keycloak.NewClient(
        keycloakConfig.BaseURL,
        keycloakConfig.Realm,
        keycloakConfig.ClientID,
        keycloakConfig.ClientSecret,
    )

    // Initialize JWT validator
    jwtValidator := jwt.NewValidatorWithSecret([]byte("your-secret-key"))

    // Initialize Bifrost client
    bifrostClient := bifrost.DefaultClient()

    // Initialize handlers
    authHandler := handlers.NewAuthHandler(keycloakClient, jwtValidator, []byte("your-secret-key"))
    aiHandler := handlers.NewAIHandler(bifrostClient)

    // Register routes
    api := router.Group("/api/v1")
    routes.RegisterAuthRoutes(api.Group("/auth"), authHandler, jwtValidator)
    routes.RegisterAIRoutes(api.Group(""), aiHandler, jwtValidator, nil, nil)

    // ... rest of server setup
}
```

**Step 2: Integrate QueryProvider into React app**

Modify `frontend/src/main.tsx`:

```typescript
import React from 'react';
import ReactDOM from 'react-dom/client';
import { QueryProvider } from '@/services/query/provider';
import App from './App';
import './index.css';

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <QueryProvider>
      <App />
    </QueryProvider>
  </React.StrictMode>
);
```

**Step 3: Commit**

```bash
git add backend/cmd/server/main.go frontend/src/main.tsx
git commit -m "feat: integrate auth and AI routes into main application

- Register auth and AI routes in Go server
- Add QueryProvider to React application root
- Wire up all handlers and middleware"
```

---

## Testing Checklist

### Backend Tests

```bash
# Run auth tests
cd backend
go test ./internal/auth/... -v

# Run API handler tests
go test ./internal/api/handlers/... -v

# Run all tests
go test ./... -v
```

### Frontend Tests

```bash
# Run TypeScript type checking
cd frontend
npm run type-check

# Run linter
npm run lint

# Run tests
npm run test
```

### Integration Tests

1. **Start all services:**
```bash
# Start Keycloak
cd deploy/keycloak && docker-compose up -d

# Start backend
cd backend && go run cmd/server/main.go

# Start frontend
cd frontend && npm run dev
```

2. **Test authentication flow:**
- Register a new user
- Login with credentials
- Access protected endpoint
- Refresh token
- Logout

3. **Test AI integration:**
- Get AI models list
- Create chat completion
- Verify token usage tracking

4. **Test wallet integration:**
- Connect wallet
- Sign message
- Verify backend authentication

---

## Summary

This implementation plan provides a complete roadmap to GAAS Platform MVP:

### Week 1 Deliverables
- Keycloak authentication server (port 7082)
- JWT middleware for API protection
- Authentication API (login, register, refresh, logout)
- API Gateway with billing and rate limiting middleware
- AI handlers integrated with Bifrost

### Week 2 Deliverables
- TanStack Query setup with API client
- Authentication hooks (useAuth, useLogin, useCurrentUser)
- AI service hooks (useChat, useAIModels)
- TypeScript types for all APIs

### Week 3 Deliverables
- Aptos wallet integration (Petra, Martian)
- Wallet authentication flow
- WalletButton component
- Full application integration

### Final MVP Features
✅ User registration/login (email + password)
✅ Wallet login (Petra/Martian)
✅ JWT-based authentication
✅ AI model marketplace with Bifrost integration
✅ Chat completion with token tracking
✅ Rate limiting and billing middleware
✅ Frontend API client with automatic token refresh
✅ React hooks for auth and AI operations

---

**Plan complete and saved to `docs/plans/2026-03-25-gaas-platform-phase1-mvp.md`.**

## Execution Options

**1. Subagent-Driven (this session)** - I dispatch fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** - Open new session with executing-plans, batch execution with checkpoints

**Which approach would you prefer?**
