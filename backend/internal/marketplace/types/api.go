// Package types provides marketplace type definitions for different resource types
package types

import (
	"encoding/json"
)

// APIMethod represents HTTP methods
type APIMethod string

const (
	// APIMethodGET
	APIMethodGET APIMethod = "GET"
	// APIMethodPOST
	APIMethodPOST APIMethod = "POST"
	// APIMethodPUT
	APIMethodPUT APIMethod = "PUT"
	// APIMethodDELETE
	APIMethodDELETE APIMethod = "DELETE"
	// APIMethodPATCH
	APIMethodPATCH APIMethod = "PATCH"
)

// APIAuthType represents API authentication types
type APIAuthType string

const (
	// APIAuthTypeNone
	APIAuthTypeNone APIAuthType = "none"
	// APIAuthTypeAPIKey
	APIAuthTypeAPIKey APIAuthType = "api_key"
	// APIAuthTypeBearer
	APIAuthTypeBearer APIAuthType = "bearer"
	// APIAuthTypeBasic
	APIAuthTypeBasic APIAuthType = "basic"
	// APIAuthTypeOAuth2
	APIAuthTypeOAuth2 APIAuthType = "oauth2"
)

// APIMetadata represents API specific metadata
type APIMetadata struct {
	BaseURL        string            `json:"base_url"`
	Version        string            `json:"version"`
	Documentation  string            `json:"documentation"`
	Endpoints      []APIEndpoint     `json:"endpoints"`
	Auth           APIAuth           `json:"auth"`
	RateLimit      APIRateLimit      `json:"rate_limit"`
	RequestFormat  string            `json:"request_format"`
	ResponseFormat string            `json:"response_format"`
	Webhooks       []APIWebhook      `json:"webhooks,omitempty"`
	SDKs           []APISDK          `json:"sdks,omitempty"`
}

// APIEndpoint represents an API endpoint
type APIEndpoint struct {
	Path        string                 `json:"path"`
	Method      APIMethod              `json:"method"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  []APIParameter         `json:"parameters"`
	Responses   []APIResponse          `json:"responses"`
	Headers     map[string]string      `json:"headers,omitempty"`
}

// APIParameter represents an API parameter
type APIParameter struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Location    string `json:"location"` // query, path, header, body
	Required    bool   `json:"required"`
	Description string `json:"description"`
	Default     string `json:"default,omitempty"`
}

// APIResponse represents an API response
type APIResponse struct {
	StatusCode  int                    `json:"status_code"`
	Description string                 `json:"description"`
	Schema      map[string]interface{} `json:"schema,omitempty"`
}

// APIAuth represents API authentication configuration
type APIAuth struct {
	Type        APIAuthType            `json:"type"`
	Location    string                 `json:"location,omitempty"` // header, query
	Name        string                 `json:"name,omitempty"`
	Description string                 `json:"description"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

// APIRateLimit represents API rate limiting
type APIRateLimit struct {
	RequestsPerSecond int    `json:"requests_per_second"`
	RequestsPerMinute int    `json:"requests_per_minute"`
	RequestsPerDay    int    `json:"requests_per_day"`
	BurstSize         int    `json:"burst_size"`
	LimitType         string `json:"limit_type"` // ip, user, api_key
}

// APIWebhook represents an API webhook configuration
type APIWebhook struct {
	Event       string `json:"event"`
	Description string `json:"description"`
	Payload     string `json:"payload"`
}

// APISDK represents an available SDK
type APISDK struct {
	Language    string `json:"language"`
	PackageName string `json:"package_name"`
	InstallCmd  string `json:"install_cmd"`
	Repository  string `json:"repository,omitempty"`
}

// ToJSON converts APIMetadata to JSON
func (m *APIMetadata) ToJSON() json.RawMessage {
	data, _ := json.Marshal(m)
	return data
}

// APIMetadataFromJSON parses JSON to APIMetadata
func APIMetadataFromJSON(data json.RawMessage) (*APIMetadata, error) {
	var metadata APIMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, err
	}
	return &metadata, nil
}
