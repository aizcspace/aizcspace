package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// SocialBindingClient provides methods for social account binding
type SocialBindingClient struct {
	keycloakClient *KeycloakClient
	httpClient     *http.Client
}

// NewSocialBindingClient creates a new social binding client
func NewSocialBindingClient(keycloakClient *KeycloakClient) *SocialBindingClient {
	return &SocialBindingClient{
		keycloakClient: keycloakClient,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SocialIdentity represents a social identity from Keycloak
type SocialIdentity struct {
	Provider   string `json:"provider"`
	UserID     string `json:"userId"`
	Username   string `json:"userName"`
	Email      string `json:"email"`
}

// GetUserSocialIdentities gets all social identities linked to a user
func (c *SocialBindingClient) GetUserSocialIdentities(userID string, adminToken string) ([]SocialIdentity, error) {
	// Keycloak Admin API: GET /admin/realms/{realm}/users/{id}/federated-identity
	identitiesURL := fmt.Sprintf("%s/admin/realms/%s/users/%s/federated-identity",
		c.keycloakClient.BaseURL, c.keycloakClient.Realm, userID)

	req, err := http.NewRequest("GET", identitiesURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get social identities: %s (status: %d)", string(body), resp.StatusCode)
	}

	var identities []SocialIdentity
	if err := json.NewDecoder(resp.Body).Decode(&identities); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return identities, nil
}

// LinkSocialAccount links a social account to an existing user
func (c *SocialBindingClient) LinkSocialAccount(userID string, provider string, accessToken string, adminToken string) error {
	// Keycloak Admin API: POST /admin/realms/{realm}/users/{id}/federated-identity/{provider}
	linkURL := fmt.Sprintf("%s/admin/realms/%s/users/%s/federated-identity/%s",
		c.keycloakClient.BaseURL, c.keycloakClient.Realm, userID, provider)

	payload := map[string]string{
		"identityProvider": provider,
		"accessToken":      accessToken,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", linkURL, bytes.NewBuffer(jsonData))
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

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to link social account: %s (status: %d)", string(body), resp.StatusCode)
	}

	return nil
}

// UnlinkSocialAccount unlinks a social account from a user
func (c *SocialBindingClient) UnlinkSocialAccount(userID string, provider string, adminToken string) error {
	// Keycloak Admin API: DELETE /admin/realms/{realm}/users/{id}/federated-identity/{provider}
	unlinkURL := fmt.Sprintf("%s/admin/realms/%s/users/%s/federated-identity/%s",
		c.keycloakClient.BaseURL, c.keycloakClient.Realm, userID, provider)

	req, err := http.NewRequest("DELETE", unlinkURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to unlink social account: %s (status: %d)", string(body), resp.StatusCode)
	}

	return nil
}

// CheckSocialAccountExists checks if a social account is already linked to any user
func (c *SocialBindingClient) CheckSocialAccountExists(provider string, socialUserID string, adminToken string) (bool, string, error) {
	// Search for users by federated identity
	// Keycloak Admin API: GET /admin/realms/{realm}/users?first=0&max=1&q=federatedIdentities:{provider}:{socialUserID}
	searchURL := fmt.Sprintf("%s/admin/realms/%s/users?first=0&max=1&q=federatedIdentities:%s:%s",
		c.keycloakClient.BaseURL, c.keycloakClient.Realm, provider, socialUserID)

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return false, "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, "", fmt.Errorf("failed to check social account: %s (status: %d)", string(body), resp.StatusCode)
	}

	var users []struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		return false, "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(users) > 0 {
		return true, users[0].ID, nil
	}

	return false, "", nil
}

// GetSocialAuthURL generates the OAuth URL for social login/binding
func (c *SocialBindingClient) GetSocialAuthURL(provider string, redirectURI string, state string) string {
	// Keycloak OIDC endpoint for social login
	authURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth",
		c.keycloakClient.BaseURL, c.keycloakClient.Realm)

	params := url.Values{}
	params.Set("client_id", c.keycloakClient.ClientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", redirectURI)
	params.Set("scope", "openid email profile")
	params.Set("state", state)
	params.Set("kc_idp_hint", provider)

	return authURL + "?" + params.Encode()
}
