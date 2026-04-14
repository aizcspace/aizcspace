// Package proxy provides IP provider integration
package proxy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Provider represents an IP proxy provider
type Provider interface {
	// Name returns the provider name
	Name() string
	
	// AllocateIP allocates a new IP from the provider
	AllocateIP(ctx context.Context, country string) (*IPAllocation, error)
	
	// ReleaseIP releases an IP back to the provider
	ReleaseIP(ctx context.Context, ip string) error
	
	// GetIPInfo returns information about an IP
	GetIPInfo(ctx context.Context, ip string) (*IPInfo, error)
}

// IPAllocation represents an allocated IP
type IPAllocation struct {
	IP       string
	Port     int
	Username string
	Password string
	Country  string
	ISP     string
	ExpiresAt int64
}

// IPInfo represents information about an IP
type IPInfo struct {
	IP       string
	Country  string
	ISP      string
	ProxyType string // residential/datacenter
	Status   string
}

// BrightDataProvider implements BrightData integration
type BrightDataProvider struct {
	zone       string
	username   string
	password   string
	httpClient *http.Client
}

// NewBrightDataProvider creates a BrightData provider
func NewBrightDataProvider(zone, username, password string) *BrightDataProvider {
	return &BrightDataProvider{
		zone:     zone,
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider name
func (p *BrightDataProvider) Name() string {
	return "brightdata"
}

// AllocateIP allocates an IP from BrightData.
// BrightData residential proxies use a shared endpoint with session-based targeting.
// For country-specific allocation, the country code is appended to the username.
func (p *BrightDataProvider) AllocateIP(ctx context.Context, country string) (*IPAllocation, error) {
	// Build BrightData session username
	// Format: brd-customer-{customer}-zone-{zone}[-country-{country}]-session-{random}
	sessionID := fmt.Sprintf("session-%d", time.Now().Unix())
	username := fmt.Sprintf("brd-customer-%s-zone-%s", p.username, p.zone)
	if country != "" {
		username = fmt.Sprintf("%s-country-%s", username, strings.ToUpper(country))
	}
	username = fmt.Sprintf("%s-%s", username, sessionID)

	allocation := &IPAllocation{
		IP:        "brd.superproxy.io",
		Port:      22225,
		Username:  username,
		Password:  p.password,
		Country:   strings.ToUpper(country),
		ISP:       "BrightData",
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}

	return allocation, nil
}

// ReleaseIP releases an IP back to BrightData.
// For residential rotating proxies, explicit release is typically a no-op.
func (p *BrightDataProvider) ReleaseIP(ctx context.Context, ip string) error {
	return nil
}

// GetIPInfo returns information about an IP from BrightData.
// For session-based proxies, this returns the configured proxy details.
func (p *BrightDataProvider) GetIPInfo(ctx context.Context, ip string) (*IPInfo, error) {
	return &IPInfo{
		IP:        ip,
		Country:   "",
		ISP:       "BrightData",
		ProxyType: "residential",
		Status:    "active",
	}, nil
}

// OxylabsProvider implements Oxylabs integration
type OxylabsProvider struct {
	username   string
	password   string
	httpClient *http.Client
}

// NewOxylabsProvider creates an Oxylabs provider
func NewOxylabsProvider(username, password string) *OxylabsProvider {
	return &OxylabsProvider{
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider name
func (p *OxylabsProvider) Name() string {
	return "oxylabs"
}

// AllocateIP allocates an IP from Oxylabs.
// Oxylabs residential proxies use a shared endpoint with country targeting via username suffix.
func (p *OxylabsProvider) AllocateIP(ctx context.Context, country string) (*IPAllocation, error) {
	// Build Oxylabs session username
	// Format: {username}[-cc-{country}]-sessid-{session}
	sessionID := fmt.Sprintf("sessid-%d", time.Now().Unix())
	username := p.username
	if country != "" {
		username = fmt.Sprintf("%s-cc-%s", username, strings.ToUpper(country))
	}
	username = fmt.Sprintf("%s-%s", username, sessionID)

	allocation := &IPAllocation{
		IP:        "pr.oxylabs.io",
		Port:      7777,
		Username:  username,
		Password:  p.password,
		Country:   strings.ToUpper(country),
		ISP:       "Oxylabs",
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}

	return allocation, nil
}

// ReleaseIP releases an IP back to Oxylabs.
// For residential rotating proxies, explicit release is typically a no-op.
func (p *OxylabsProvider) ReleaseIP(ctx context.Context, ip string) error {
	return nil
}

// GetIPInfo returns information about an IP from Oxylabs.
func (p *OxylabsProvider) GetIPInfo(ctx context.Context, ip string) (*IPInfo, error) {
	return &IPInfo{
		IP:        ip,
		Country:   "",
		ISP:       "Oxylabs",
		ProxyType: "residential",
		Status:    "active",
	}, nil
}

// doRequest performs an HTTP request and returns the response body
func doRequest(client *http.Client, req *http.Request) ([]byte, error) {
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// parseJSON parses JSON response into the given target
func parseJSON(data []byte, target interface{}) error {
	return json.Unmarshal(data, target)
}
