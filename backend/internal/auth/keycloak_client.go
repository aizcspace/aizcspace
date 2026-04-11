package auth

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// KeycloakClient provides client for Keycloak authentication
type KeycloakClient struct {
	BaseURL            string
	Realm              string
	ClientID           string
	ClientSecret       string
	httpClient         *http.Client
	keycloakAdminUser  string
	keycloakAdminPass  string
}

// GetAdminCredentials returns the admin credentials (for internal use)
func (c *KeycloakClient) GetAdminCredentials() (username, password string) {
	return c.keycloakAdminUser, c.keycloakAdminPass
}

// NewKeycloakClient creates a new Keycloak client
func NewKeycloakClient(baseURL, realm, clientID, clientSecret string) *KeycloakClient {
	slog.Info("creating keycloak client",
		"base_url", baseURL,
		"realm", realm,
		"client_id", clientID,
		"client_secret_set", clientSecret != "",
	)
	return &KeycloakClient{
		BaseURL:           baseURL,
		Realm:             realm,
		ClientID:          clientID,
		ClientSecret:      clientSecret,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		keycloakAdminUser: os.Getenv("KEYCLOAK_ADMIN_USERNAME"),
		keycloakAdminPass: os.Getenv("KEYCLOAK_ADMIN_PASSWORD"),
	}
}

// KeycloakAuthResponse represents the response from Keycloak token endpoint
type KeycloakAuthResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	TokenType        string `json:"token_type"`
}

// KeycloakUserInfo represents user info from Keycloak
type KeycloakUserInfo struct {
	Sub               string `json:"sub"`
	Email             string `json:"email"`
	PreferredUsername string `json:"preferred_username"`
	RealmAccess       struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	ResourceAccess map[string]struct {
		Roles []string `json:"roles"`
	} `json:"resource_access"`
}

// AuthResponse represents the processed authentication response
type AuthResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
	UserID       string
	Email        string
	Username     string
	Roles        []string
}

// KeycloakRefreshResponse represents the processed refresh response from Keycloak
type KeycloakRefreshResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// Login authenticates a user with username and password
func (c *KeycloakClient) Login(username, password string) (*AuthResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", c.ClientID)
	data.Set("client_secret", c.ClientSecret)
	data.Set("username", username)
	data.Set("password", password)

	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.BaseURL, c.Realm)

	slog.Info("keycloak login attempt",
		"token_url", tokenURL,
		"client_id", c.ClientID,
		"username", username,
		"realm", c.Realm,
	)

	req, err := http.NewRequest("POST", tokenURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		slog.Error("keycloak authentication failed",
			"status_code", resp.StatusCode,
			"token_url", tokenURL,
			"client_id", c.ClientID,
			"username", username,
			"response", string(body),
		)
		return nil, fmt.Errorf("authentication failed: %s", string(body))
	}

	var tokenResp KeycloakAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Get user info from token
	userInfo, err := c.GetUserInfo(tokenResp.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Merge roles from realm_access and resource_access
	allRoles := make([]string, 0)
	roleMap := make(map[string]bool)

	// Add realm roles
	for _, role := range userInfo.RealmAccess.Roles {
		if !roleMap[role] {
			roleMap[role] = true
			allRoles = append(allRoles, role)
		}
	}

	// Add client roles from resource_access
	for _, clientAccess := range userInfo.ResourceAccess {
		for _, role := range clientAccess.Roles {
			if !roleMap[role] {
				roleMap[role] = true
				allRoles = append(allRoles, role)
			}
		}
	}

	return &AuthResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
		UserID:       userInfo.Sub,
		Email:        userInfo.Email,
		Username:     userInfo.PreferredUsername,
		Roles:        allRoles,
	}, nil
}

// RefreshToken refreshes an access token using a refresh token
func (c *KeycloakClient) RefreshToken(refreshToken string) (*KeycloakRefreshResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", c.ClientID)
	data.Set("client_secret", c.ClientSecret)
	data.Set("refresh_token", refreshToken)

	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", c.BaseURL, c.Realm)

	req, err := http.NewRequest("POST", tokenURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token refresh failed: %s", string(body))
	}

	var tokenResp KeycloakAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &KeycloakRefreshResponse{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresIn:    tokenResp.ExpiresIn,
	}, nil
}

// Logout invalidates a refresh token
func (c *KeycloakClient) Logout(refreshToken string) error {
	data := url.Values{}
	data.Set("client_id", c.ClientID)
	data.Set("client_secret", c.ClientSecret)
	data.Set("refresh_token", refreshToken)

	logoutURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/logout", c.BaseURL, c.Realm)

	req, err := http.NewRequest("POST", logoutURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("logout failed: %s", string(body))
	}

	return nil
}

// GetUserInfo retrieves user information from Keycloak using an access token
func (c *KeycloakClient) GetUserInfo(accessToken string) (*KeycloakUserInfo, error) {
	// 尝试从 JWT token 直接解析用户信息，避免调用 userinfo 端点返回 403
	userInfo, err := c.parseTokenClaims(accessToken)
	if err == nil && userInfo.Sub != "" {
		slog.Debug("parsed user info from token claims")
		return userInfo, nil
	}

	// 如果解析失败，回退到调用 userinfo 端点
	userInfoURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/userinfo", c.BaseURL, c.Realm)

	slog.Debug("getting user info", "url", userInfoURL)

	req, err := http.NewRequest("GET", userInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		slog.Error("get user info failed",
			"status_code", resp.StatusCode,
			"url", userInfoURL,
			"response", string(body),
		)
		return nil, fmt.Errorf("failed to get user info: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var userInfoFromEndpoint KeycloakUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfoFromEndpoint); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &userInfoFromEndpoint, nil
}

// parseTokenClaims 从 JWT token 中解析用户信息
func (c *KeycloakClient) parseTokenClaims(accessToken string) (*KeycloakUserInfo, error) {
	// JWT token 格式: header.payload.signature
	parts := strings.Split(accessToken, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT token format")
	}

	// 解析 payload (Base64URL 编码)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode token payload: %w", err)
	}

	// 解析 claims
	var claims struct {
		Sub               string                 `json:"sub"`
		Email             string                 `json:"email"`
		PreferredUsername string                 `json:"preferred_username"`
		RealmAccess       map[string]interface{} `json:"realm_access"`
		ResourceAccess    map[string]interface{} `json:"resource_access"`
	}

	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token claims: %w", err)
	}

	userInfo := &KeycloakUserInfo{
		Sub:               claims.Sub,
		Email:             claims.Email,
		PreferredUsername: claims.PreferredUsername,
	}

	// 解析 realm_access 中的角色
	if claims.RealmAccess != nil {
		if roles, ok := claims.RealmAccess["roles"].([]interface{}); ok {
			for _, role := range roles {
				if roleStr, ok := role.(string); ok {
					userInfo.RealmAccess.Roles = append(userInfo.RealmAccess.Roles, roleStr)
				}
			}
		}
	}

	// 解析 resource_access 中的客户端角色
	if claims.ResourceAccess != nil {
		userInfo.ResourceAccess = make(map[string]struct{ Roles []string `json:"roles"` })
		for clientID, clientAccess := range claims.ResourceAccess {
			if accessMap, ok := clientAccess.(map[string]interface{}); ok {
				if roles, ok := accessMap["roles"].([]interface{}); ok {
					var roleList []string
					for _, role := range roles {
						if roleStr, ok := role.(string); ok {
							roleList = append(roleList, roleStr)
						}
					}
					userInfo.ResourceAccess[clientID] = struct{ Roles []string `json:"roles"` }{Roles: roleList}
				}
			}
		}
	}

	return userInfo, nil
}

// IntrospectToken validates and returns information about a token
func (c *KeycloakClient) IntrospectToken(token string) (map[string]interface{}, error) {
	data := url.Values{}
	data.Set("token", token)
	data.Set("client_id", c.ClientID)
	data.Set("client_secret", c.ClientSecret)

	introspectURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token/introspect", c.BaseURL, c.Realm)

	req, err := http.NewRequest("POST", introspectURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token introspection failed: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// SetupPassword sets up a password for a user (used after OAuth login)
// This requires admin privileges or the user to already be authenticated
func (c *KeycloakClient) SetupPassword(userID, password string, adminToken string) error {
	// Use Keycloak Admin API to set user password
	// PUT /admin/realms/{realm}/users/{id}/reset-password
	resetURL := fmt.Sprintf("%s/admin/realms/%s/users/%s/reset-password", c.BaseURL, c.Realm, userID)

	payload := map[string]interface{}{
		"type":      "password",
		"value":     password,
		"temporary": false,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("PUT", resetURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to set password: %s (status: %d)", string(body), resp.StatusCode)
	}

	// Clear UPDATE_PASSWORD required action after successful password setup
	if err := c.clearUpdatePasswordAction(userID, adminToken); err != nil {
		// Log warning but don't fail - password was set successfully
		slog.Warn("failed to clear UPDATE_PASSWORD action", "error", err, "userID", userID)
	}

	return nil
}

// clearUpdatePasswordAction removes the UPDATE_PASSWORD required action from user
func (c *KeycloakClient) clearUpdatePasswordAction(userID, adminToken string) error {
	// PUT /admin/realms/{realm}/users/{id}
	userURL := fmt.Sprintf("%s/admin/realms/%s/users/%s", c.BaseURL, c.Realm, userID)

	// Get current user details first
	req, err := http.NewRequest("GET", userURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create get request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to get user: %s", string(body))
	}

	var userDetails struct {
		RequiredActions []string `json:"requiredActions"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userDetails); err != nil {
		return fmt.Errorf("failed to decode user: %w", err)
	}

	// Filter out UPDATE_PASSWORD from required actions
	newActions := make([]string, 0)
	for _, action := range userDetails.RequiredActions {
		if action != "UPDATE_PASSWORD" {
			newActions = append(newActions, action)
		}
	}

	// If no change needed, return early
	if len(newActions) == len(userDetails.RequiredActions) {
		return nil
	}

	// Update user with cleared required actions
	payload := map[string]interface{}{
		"requiredActions": newActions,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal update: %w", err)
	}

	req, err = http.NewRequest("PUT", userURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create update request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to clear required actions: %s", string(body))
	}

	return nil
}

// RegisterUser creates a new user in Keycloak and returns the user ID
func (c *KeycloakClient) RegisterUser(username, email, password string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get admin token using stored admin credentials
	adminToken, err := c.GetAdminToken(c.keycloakAdminUser, c.keycloakAdminPass)
	if err != nil {
		return "", fmt.Errorf("failed to get admin token: %w", err)
	}

	// Create user via Admin API
	userURL := fmt.Sprintf("%s/admin/realms/%s/users", c.BaseURL, c.Realm)

	userData := map[string]interface{}{
		"username": username,
		"email":    email,
		"enabled":  true,
		"credentials": []map[string]string{
			{
				"type":      "password",
				"value":     password,
				"temporary": "false",
			},
		},
	}

	jsonBody, err := json.Marshal(userData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal user data: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", userURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusConflict {
		return "", fmt.Errorf("user already exists")
	}

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("user registration failed (status %d): %s", resp.StatusCode, string(body))
	}

	// Extract user ID from Location header
	location := resp.Header.Get("Location")
	if location != "" {
		// Extract ID from URL like /admin/realms/gaas/users/12345
		parts := strings.Split(location, "/")
		if len(parts) > 0 {
			return parts[len(parts)-1], nil
		}
	}

	return "", fmt.Errorf("failed to extract user ID from response")
}

// GetAdminToken obtains an admin token for Keycloak Admin API
func (c *KeycloakClient) GetAdminToken(adminUsername, adminPassword string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", "admin-cli")
	data.Set("username", adminUsername)
	data.Set("password", adminPassword)

	tokenURL := fmt.Sprintf("%s/realms/master/protocol/openid-connect/token", c.BaseURL)

	req, err := http.NewRequest("POST", tokenURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to get admin token: %s", string(body))
	}

	var tokenResp KeycloakAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return tokenResp.AccessToken, nil
}

// CheckPasswordSetup checks if a user has set up their password
// Returns true if the user needs to set up a password (OAuth user without password)
func (c *KeycloakClient) CheckPasswordSetup(userID string, adminToken string) (bool, error) {
	// Use Keycloak Admin API to get user details
	// GET /admin/realms/{realm}/users/{id}
	userURL := fmt.Sprintf("%s/admin/realms/%s/users/%s", c.BaseURL, c.Realm, userID)

	req, err := http.NewRequest("GET", userURL, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("failed to get user: %s (status: %d)", string(body), resp.StatusCode)
	}

	var userDetails struct {
		ID               string `json:"id"`
		Email            string `json:"email"`
		Username         string `json:"username"`
		FederationLink   string `json:"federationLink"`
		Attributes       map[string][]string `json:"attributes"`
		RequiredActions  []string `json:"requiredActions"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userDetails); err != nil {
		return false, fmt.Errorf("failed to decode response: %w", err)
	}

	// Check if user has required actions for password setup
	for _, action := range userDetails.RequiredActions {
		if action == "UPDATE_PASSWORD" || action == "CONFIGURE_TOTP" {
			return true, nil
		}
	}

	// Check if user is from an identity provider (OAuth user)
	// OAuth users typically have federationLink set
	if userDetails.FederationLink != "" {
		// This is an OAuth user, check if they have a local password
		// by looking at credentials
		return c.checkUserCredentials(userID, adminToken)
	}

	// Regular user, assume password is set
	return false, nil
}

// checkUserCredentials checks if a user has local credentials set
func (c *KeycloakClient) checkUserCredentials(userID string, adminToken string) (bool, error) {
	// GET /admin/realms/{realm}/users/{id}/credentials
	credsURL := fmt.Sprintf("%s/admin/realms/%s/users/%s/credentials", c.BaseURL, c.Realm, userID)

	req, err := http.NewRequest("GET", credsURL, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("failed to get credentials: %s (status: %d)", string(body), resp.StatusCode)
	}

	var credentials []struct {
		ID       string `json:"id"`
		Type     string `json:"type"`
		UserLabel string `json:"userLabel"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&credentials); err != nil {
		return false, fmt.Errorf("failed to decode response: %w", err)
	}

	// Check if user has a password credential
	for _, cred := range credentials {
		if cred.Type == "password" {
			// User has a password set
			return false, nil
		}
	}

	// No password credential found, user needs to set up password
	return true, nil
}
