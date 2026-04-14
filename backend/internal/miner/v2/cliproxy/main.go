// Package main provides CLIPROXY - AI Gateway Proxy for Miner v2
// This proxy forwards AI model requests to Bifrost Gateway
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Config holds proxy configuration
type Config struct {
	Port         string
	BifrostURL   string
	BifrostKey   string
	MinerID      string
	LogLevel     string
}

// ProviderConfig represents an AI provider configuration
type ProviderConfig struct {
	Name      string   `json:"name"`
	Enabled   bool     `json:"enabled"`
	Models    []string `json:"models"`
	APIKey    string   `json:"api_key"`
	BaseURL   string   `json:"base_url"`
	RateLimit int      `json:"rate_limit"`
}

// CLIPROXY is the main proxy server
type CLIPROXY struct {
	config    *Config
	router    *gin.Engine
	logger    *slog.Logger
	bifrost   *BifrostClient
	providers map[string]*ProviderConfig
	startTime time.Time
}

// BifrostClient handles communication with Bifrost Gateway
type BifrostClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// ChatCompletionRequest represents an OpenAI-compatible chat request
type ChatCompletionRequest struct {
	Model       string                 `json:"model"`
	Messages    []Message              `json:"messages"`
	MaxTokens   int                    `json:"max_tokens,omitempty"`
	Temperature float64                `json:"temperature,omitempty"`
	Stream      bool                   `json:"stream,omitempty"`
	TopP        float64                `json:"top_p,omitempty"`
	User        string                 `json:"user,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// NewCLIPROXY creates a new CLIPROXY instance
func NewCLIPROXY(cfg *Config) *CLIPROXY {
	// Setup logger
	level := slog.LevelInfo
	if cfg.LogLevel == "debug" {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))

	// Setup gin
	if cfg.LogLevel != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery())

	// Create Bifrost client
	bifrost := &BifrostClient{
		baseURL:    cfg.BifrostURL,
		apiKey:     cfg.BifrostKey,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}

	return &CLIPROXY{
		config:    cfg,
		router:    router,
		logger:    logger,
		bifrost:   bifrost,
		providers: make(map[string]*ProviderConfig),
		startTime: time.Now(),
	}
}

// SetupRoutes configures all routes
func (p *CLIPROXY) SetupRoutes() {
	// Health check
	p.router.GET("/health", p.handleHealth)
	p.router.GET("/ready", p.handleReady)

	// Metrics
	p.router.GET("/metrics", p.handleMetrics)

	// OpenAI-compatible endpoints
	p.router.GET("/v1/models", p.handleListModels)
	p.router.POST("/v1/chat/completions", p.handleChatCompletions)
	p.router.POST("/v1/completions", p.handleCompletions)
	p.router.POST("/v1/embeddings", p.handleEmbeddings)

	// Provider-specific endpoints (direct access)
	p.router.Any("/v1/proxy/:provider/*path", p.handleProviderProxy)

	// Admin endpoints
	p.router.GET("/admin/providers", p.handleListProviders)
	p.router.POST("/admin/providers/register", p.handleRegisterProvider)
	p.router.POST("/admin/providers/unregister", p.handleUnregisterProvider)
}

// handleHealth returns health status
func (p *CLIPROXY) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":   "healthy",
		"miner_id": p.config.MinerID,
		"time":     time.Now().Unix(),
	})
}

// handleReady returns readiness status
func (p *CLIPROXY) handleReady(c *gin.Context) {
	// Check Bifrost connectivity
	if err := p.bifrost.CheckHealth(); err != nil {
		p.logger.Warn("bifrost not ready", "error", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"error":  "bifrost connectivity failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ready",
		"miner_id": p.config.MinerID,
	})
}

// handleMetrics returns metrics
func (p *CLIPROXY) handleMetrics(c *gin.Context) {
	providerCount := 0
	enabledProviderCount := 0
	modelCount := 0
	for _, provider := range p.providers {
		providerCount++
		if provider.Enabled {
			enabledProviderCount++
			modelCount += len(provider.Models)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"miner_id":             p.config.MinerID,
		"uptime_seconds":       time.Since(p.startTime).Seconds(),
		"provider_count":       providerCount,
		"enabled_providers":    enabledProviderCount,
		"available_models":     modelCount,
		"bifrost_url":          p.config.BifrostURL,
	})
}

// handleListModels returns available models
func (p *CLIPROXY) handleListModels(c *gin.Context) {
	var models []gin.H

	for _, provider := range p.providers {
		if !provider.Enabled {
			continue
		}
		for _, model := range provider.Models {
			models = append(models, gin.H{
				"id":       model,
				"object":   "model",
				"owned_by": provider.Name,
			})
		}
	}

	// Also get models from Bifrost
	bifrostModels, err := p.bifrost.ListModels()
	if err == nil {
		for _, model := range bifrostModels {
			models = append(models, gin.H{
				"id":       model,
				"object":   "model",
				"owned_by": "bifrost",
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"object": "list",
		"data":   models,
	})
}

// handleChatCompletions handles chat completion requests
func (p *CLIPROXY) handleChatCompletions(c *gin.Context) {
	var req ChatCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.logger.Info("chat completion request",
		"model", req.Model,
		"stream", req.Stream,
		"miner_id", p.config.MinerID,
	)

	// Determine provider from model
	provider := p.detectProvider(req.Model)

	// Forward to Bifrost
	resp, err := p.bifrost.ForwardRequest(c.Request.Context(), p.config.MinerID, "", provider, &req)
	if err != nil {
		p.logger.Error("failed to forward request", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Handle streaming response
	if req.Stream {
		p.handleStreamingResponse(c, resp)
		return
	}

	c.JSON(http.StatusOK, resp)
}

// handleStreamingResponse handles streaming responses
func (p *CLIPROXY) handleStreamingResponse(c *gin.Context, resp *http.Response) {
	defer resp.Body.Close()

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	// Copy streaming response
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			c.Writer.Write(buf[:n])
			c.Writer.Flush()
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			p.logger.Error("stream error", "error", err)
			break
		}
	}
}

// handleCompletions handles legacy completion requests
func (p *CLIPROXY) handleCompletions(c *gin.Context) {
	// Convert to chat completions and forward
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Forward to Bifrost
	resp, err := p.bifrost.ForwardRaw(c.Request.Context(), "/v1/completions", req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// handleEmbeddings handles embedding requests
func (p *CLIPROXY) handleEmbeddings(c *gin.Context) {
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := p.bifrost.ForwardRaw(c.Request.Context(), "/v1/embeddings", req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// handleProviderProxy proxies requests directly to a provider
func (p *CLIPROXY) handleProviderProxy(c *gin.Context) {
	provider := c.Param("provider")
	path := c.Param("path")

	provCfg, ok := p.providers[provider]
	if !ok || !provCfg.Enabled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown or disabled provider"})
		return
	}

	// Build target URL
	targetURL, err := url.JoinPath(provCfg.BaseURL, path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create reverse proxy
	target, _ := url.Parse(targetURL)
	proxy := httputil.NewSingleHostReverseProxy(target)

	// Modify request
	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.URL.Path = path
		req.Header.Set("Authorization", "Bearer "+provCfg.APIKey)
		req.Header.Set("X-Forwarded-By", "cliproxy")
		req.Header.Set("X-Miner-ID", p.config.MinerID)
	}

	proxy.ServeHTTP(c.Writer, c.Request)
}

// handleListProviders returns configured providers
func (p *CLIPROXY) handleListProviders(c *gin.Context) {
	var providers []gin.H
	for name, cfg := range p.providers {
		providers = append(providers, gin.H{
			"name":     name,
			"enabled":  cfg.Enabled,
			"models":   cfg.Models,
			"base_url": cfg.BaseURL,
		})
	}
	c.JSON(http.StatusOK, providers)
}

// handleRegisterProvider registers a new provider
func (p *CLIPROXY) handleRegisterProvider(c *gin.Context) {
	var cfg ProviderConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.providers[cfg.Name] = &cfg
	p.logger.Info("provider registered", "name", cfg.Name, "models", len(cfg.Models))

	c.JSON(http.StatusOK, gin.H{"message": "provider registered"})
}

// handleUnregisterProvider unregisters a provider
func (p *CLIPROXY) handleUnregisterProvider(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	delete(p.providers, req.Name)
	p.logger.Info("provider unregistered", "name", req.Name)

	c.JSON(http.StatusOK, gin.H{"message": "provider unregistered"})
}

// detectProvider determines the provider from a model name
func (p *CLIPROXY) detectProvider(model string) string {
	model = strings.ToLower(model)

	// Direct model mapping
	switch {
	case strings.Contains(model, "gpt"):
		return "openai"
	case strings.Contains(model, "claude"):
		return "claude"
	case strings.Contains(model, "gemini"):
		return "gemini"
	case strings.Contains(model, "deepseek"):
		return "deepseek"
	case strings.Contains(model, "qwen"):
		return "qwen"
	}

	// Check configured providers
	for name, cfg := range p.providers {
		if !cfg.Enabled {
			continue
		}
		for _, m := range cfg.Models {
			if strings.EqualFold(m, model) {
				return name
			}
		}
	}

	return "unknown"
}

// LoadProvidersFromEnv loads provider config from environment
func (p *CLIPROXY) LoadProvidersFromEnv() {
	// Load from PROVIDERS env var (JSON format)
	providersJSON := os.Getenv("PROVIDERS")
	if providersJSON == "" {
		// Default providers
		p.providers["openai"] = &ProviderConfig{
			Name:    "openai",
			Enabled: true,
			Models:  []string{"gpt-4", "gpt-4-turbo", "gpt-3.5-turbo"},
			BaseURL: "https://api.openai.com/v1",
		}
		p.providers["claude"] = &ProviderConfig{
			Name:    "claude",
			Enabled: true,
			Models:  []string{"claude-3-opus", "claude-3-sonnet", "claude-3-haiku"},
			BaseURL: "https://api.anthropic.com/v1",
		}
		return
	}

	var providers []ProviderConfig
	if err := json.Unmarshal([]byte(providersJSON), &providers); err != nil {
		p.logger.Error("failed to parse providers", "error", err)
		return
	}

	for _, cfg := range providers {
		p.providers[cfg.Name] = &cfg
		p.logger.Info("loaded provider", "name", cfg.Name, "models", len(cfg.Models))
	}
}

// Run starts the proxy server
func (p *CLIPROXY) Run() error {
	p.SetupRoutes()
	p.LoadProvidersFromEnv()

	addr := ":" + p.config.Port
	p.logger.Info("starting CLIPROXY", "addr", addr, "bifrost", p.config.BifrostURL)
	return p.router.Run(addr)
}

// BifrostClient methods

// ForwardRequest forwards a chat completion request to Bifrost
func (c *BifrostClient) ForwardRequest(ctx context.Context, minerID, accountID, provider string, req *ChatCompletionRequest) (*http.Response, error) {
	url := fmt.Sprintf("%s/v1/chat/completions", c.baseURL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("X-Miner-ID", minerID)
	httpReq.Header.Set("X-Account-ID", accountID)
	httpReq.Header.Set("X-Provider", provider)

	return c.httpClient.Do(httpReq)
}

// ForwardRaw forwards a raw request to Bifrost
func (c *BifrostClient) ForwardRaw(ctx context.Context, path string, data interface{}) (interface{}, error) {
	url := fmt.Sprintf("%s%s", c.baseURL, path)

	body, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("bifrost error: %d - %s", resp.StatusCode, string(body))
	}

	var result interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

// ListModels returns available models from Bifrost
func (c *BifrostClient) ListModels() ([]string, error) {
	url := fmt.Sprintf("%s/v1/models", c.baseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status: %d", resp.StatusCode)
	}

	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var models []string
	for _, m := range result.Data {
		models = append(models, m.ID)
	}

	return models, nil
}

// CheckHealth checks Bifrost health
func (c *BifrostClient) CheckHealth() error {
	url := fmt.Sprintf("%s/health", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed: %d", resp.StatusCode)
	}

	return nil
}

func main() {
	// Load configuration from environment
	cfg := &Config{
		Port:       getEnv("PORT", "8080"),
		BifrostURL: getEnv("BIFROST_URL", "http://gaas-bifrost-gateway.gaas-platform.svc.cluster.local:8080"),
		BifrostKey: getEnv("BIFROST_API_KEY", ""),
		MinerID:    getEnv("MINER_ID", "unknown"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}

	// Create and run proxy
	proxy := NewCLIPROXY(cfg)
	if err := proxy.Run(); err != nil {
		slog.Error("failed to run proxy", "error", err)
		os.Exit(1)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
