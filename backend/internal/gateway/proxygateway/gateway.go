// Package proxygateway provides centralized residential IP proxy gateway
package proxygateway

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Gateway manages residential IP proxy pool and routes miner traffic
type Gateway struct {
	db       *gorm.DB
	logger   *slog.Logger
	config   *Config

	// IP Pool management
	ipPool      *IPPool
	router      *Router
	stats       *StatsCollector

	// Authentication
	minerKeys   map[string]*MinerKey // cache: key -> miner info
	keyMu       sync.RWMutex

	// HTTP Client for proxying
	proxyClient *http.Client

	// Control
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// Config holds gateway configuration
type Config struct {
	// Listen address
	ListenAddr string `json:"listen_addr"` // :8080

	// External proxy provider
	Provider     string `json:"provider"`      // brightdata, oxylabs
	ProviderHost string `json:"provider_host"` // brd.superproxy.io
	ProviderPort int    `json:"provider_port"` // 22225
	ProviderUser string `json:"provider_user"` // customer-zone-session
	ProviderPass string `json:"provider_pass"` // API key

	// IP Pool settings
	PoolSize           int           `json:"pool_size"`            // 100
	IPRefreshInterval  time.Duration `json:"ip_refresh_interval"`  // 1 hour
	IPHealthCheckInterval time.Duration `json:"ip_health_interval"` // 5 minutes

	// Routing
	SessionSticky      bool          `json:"session_sticky"`       // true - same miner same IP
	SessionTTL         time.Duration `json:"session_ttl"`          // 10 minutes

	// Limits
	MaxRequestsPerIP   int           `json:"max_requests_per_ip"`  // 1000/min
	BandwidthLimitPerMiner int64     `json:"bandwidth_limit_miner"` // MB/month
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		ListenAddr:            ":8080",
		Provider:              "brightdata",
		ProviderHost:          "brd.superproxy.io",
		ProviderPort:          22225,
		PoolSize:              100,
		IPRefreshInterval:     1 * time.Hour,
		IPHealthCheckInterval: 5 * time.Minute,
		SessionSticky:         true,
		SessionTTL:            10 * time.Minute,
		MaxRequestsPerIP:      1000,
		BandwidthLimitPerMiner: 100 * 1024, // 100GB
	}
}

// MinerKey represents an API key for miner authentication
type MinerKey struct {
	KeyID       string    `json:"key_id"`
	MinerID     string    `json:"miner_id"`
	APIKey      string    `json:"api_key"`      // sk-miner-xxxxx
	SecretHash  string    `json:"secret_hash"`
	RateLimit   int       `json:"rate_limit"`   // requests per minute
	Status      string    `json:"status"`       // active, revoked
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at"`

	// Runtime fields (not stored in DB)
	LastUsedAt  time.Time `json:"-"`
	RequestCount int64    `json:"-"`
}

// IPPool manages residential IP pool
type IPPool struct {
	ips      []*ProxyIP
	mu       sync.RWMutex
	index    int // round-robin index
}

// ProxyIP represents a proxy IP in the pool
type ProxyIP struct {
	ID            string    `json:"id"`
	Host          string    `json:"host"`
	Port          int       `json:"port"`
	Username      string    `json:"username"`
	Password      string    `json:"password"`
	Country       string    `json:"country"`
	Region        string    `json:"region"`

	// Health status
	Status        string    `json:"status"` // active, failed, cooldown
	LastUsedAt    time.Time `json:"last_used_at"`
	FailCount     int       `json:"fail_count"`
	SuccessCount  int64     `json:"success_count"`

	// Current assignments
	AssignedMiners map[string]time.Time `json:"-"` // miner_id -> assigned_at
}

// Session tracks miner-to-IP assignment
type Session struct {
	SessionID   string    `json:"session_id"`
	MinerID     string    `json:"miner_id"`
	IPID        string    `json:"ip_id"`
	CreatedAt   time.Time `json:"created_at"`
	LastUsedAt  time.Time `json:"last_used_at"`
	RequestCount int64    `json:"request_count"`
}

// StatsCollector tracks usage statistics
type StatsCollector struct {
	db     *gorm.DB
	logger *slog.Logger
	buffer chan *UsageRecord
}

// UsageRecord represents a single usage record
type UsageRecord struct {
	ID           string    `json:"id"`
	MinerID      string    `json:"miner_id"`
	SessionID    string    `json:"session_id"`
	IPID         string    `json:"ip_id"`
	TargetHost   string    `json:"target_host"`
	RequestSize  int64     `json:"request_size"`
	ResponseSize int64     `json:"response_size"`
	Duration     int64     `json:"duration_ms"`
	StatusCode   int       `json:"status_code"`
	Timestamp    time.Time `json:"timestamp"`
}

// NewGateway creates a new proxy gateway
func NewGateway(db *gorm.DB, logger *slog.Logger, config *Config) *Gateway {
	if config == nil {
		config = DefaultConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	g := &Gateway{
		db:        db,
		logger:    logger,
		config:    config,
		ipPool:    &IPPool{ips: make([]*ProxyIP, 0)},
		router:    &Router{},
		stats:     &StatsCollector{db: db, logger: logger, buffer: make(chan *UsageRecord, 10000)},
		minerKeys: make(map[string]*MinerKey),
		ctx:       ctx,
		cancel:    cancel,
	}

	// Initialize HTTP client with proxy support
	g.proxyClient = &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        1000,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return g
}

// Start starts the gateway
func (g *Gateway) Start() error {
	g.logger.Info("starting proxy gateway", "addr", g.config.ListenAddr)

	// Initialize IP pool
	if err := g.initializeIPPool(); err != nil {
		return fmt.Errorf("failed to initialize IP pool: %w", err)
	}

	// Load miner keys
	if err := g.loadMinerKeys(); err != nil {
		return fmt.Errorf("failed to load miner keys: %w", err)
	}

	// Start background workers
	g.wg.Add(3)
	go g.ipPoolWorker()
	go g.statsWorker()
	go g.sessionCleaner()

	// Start HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/health", g.handleHealth)
	mux.HandleFunc("/proxy/", g.handleProxy)
	mux.HandleFunc("/api/v1/stats", g.handleStats)
	mux.HandleFunc("/api/v1/ip-pool", g.handleIPPool)

	server := &http.Server{
		Addr:    g.config.ListenAddr,
		Handler: mux,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			g.logger.Error("server error", "error", err)
		}
	}()

	return nil
}

// Stop stops the gateway
func (g *Gateway) Stop() {
	g.logger.Info("stopping proxy gateway")
	g.cancel()
	g.wg.Wait()
}

// Initialize IP pool from provider
func (g *Gateway) initializeIPPool() error {
	g.logger.Info("initializing IP pool", "size", g.config.PoolSize)

	// For Bright Data, we create session-based proxy configs
	// Each session gets a different exit IP
	for i := 0; i < g.config.PoolSize; i++ {
		sessionID := uuid.New().String()[:8]
		ip := &ProxyIP{
			ID:       fmt.Sprintf("ip-%s", sessionID),
			Host:     g.config.ProviderHost,
			Port:     g.config.ProviderPort,
			Username: fmt.Sprintf("%s-session-%s", g.config.ProviderUser, sessionID),
			Password: g.config.ProviderPass,
			Status:   "active",
			AssignedMiners: make(map[string]time.Time),
		}
		g.ipPool.ips = append(g.ipPool.ips, ip)
	}

	return nil
}

// Load miner keys from database
func (g *Gateway) loadMinerKeys() error {
	var keys []MinerKey
	if err := g.db.Where("status = ?", "active").Find(&keys).Error; err != nil {
		return err
	}

	g.keyMu.Lock()
	defer g.keyMu.Unlock()

	for _, key := range keys {
		g.minerKeys[key.APIKey] = &key
	}

	g.logger.Info("loaded miner keys", "count", len(keys))
	return nil
}

// AuthenticateKey validates API key and returns miner info
func (g *Gateway) AuthenticateKey(apiKey string) (*MinerKey, error) {
	g.keyMu.RLock()
	key, exists := g.minerKeys[apiKey]
	g.keyMu.RUnlock()

	if !exists {
		return nil, errors.New("invalid API key")
	}

	if key.Status != "active" {
		return nil, errors.New("API key revoked")
	}

	if key.ExpiresAt != nil && time.Now().After(*key.ExpiresAt) {
		return nil, errors.New("API key expired")
	}

	return key, nil
}

// GetProxyIPForMiner assigns a proxy IP to a miner
func (g *Gateway) GetProxyIPForMiner(minerID string) (*ProxyIP, error) {
	g.ipPool.mu.Lock()
	defer g.ipPool.mu.Unlock()

	// Check if miner already has a sticky session
	if g.config.SessionSticky {
		for _, ip := range g.ipPool.ips {
			if assignedAt, exists := ip.AssignedMiners[minerID]; exists {
				if time.Since(assignedAt) < g.config.SessionTTL {
					ip.LastUsedAt = time.Now()
					return ip, nil
				}
				// Session expired, remove assignment
				delete(ip.AssignedMiners, minerID)
			}
		}
	}

	// Find best available IP using round-robin + load balancing
	startIndex := g.ipPool.index
	for i := 0; i < len(g.ipPool.ips); i++ {
		idx := (startIndex + i) % len(g.ipPool.ips)
		ip := g.ipPool.ips[idx]

		if ip.Status == "active" && len(ip.AssignedMiners) < 10 {
			ip.AssignedMiners[minerID] = time.Now()
			ip.LastUsedAt = time.Now()
			g.ipPool.index = (idx + 1) % len(g.ipPool.ips)
			return ip, nil
		}
	}

	return nil, errors.New("no available proxy IP")
}

// HTTP Handlers

func (g *Gateway) handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"ip_pool":   len(g.ipPool.ips),
		"timestamp": time.Now().Unix(),
	})
}

func (g *Gateway) handleProxy(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// 1. Authenticate
	apiKey := r.Header.Get("X-Miner-API-Key")
	if apiKey == "" {
		http.Error(w, "Missing API key", http.StatusUnauthorized)
		return
	}

	minerKey, err := g.AuthenticateKey(apiKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	// 2. Get proxy IP
	proxyIP, err := g.GetProxyIPForMiner(minerKey.MinerID)
	if err != nil {
		http.Error(w, "No available proxy", http.StatusServiceUnavailable)
		return
	}

	// 3. Parse target URL
	targetURL := r.URL.Query().Get("url")
	if targetURL == "" {
		targetURL = r.Header.Get("X-Target-URL")
	}
	if targetURL == "" {
		http.Error(w, "Missing target URL", http.StatusBadRequest)
		return
	}

	// 4. Create proxy request
	proxyURL, _ := url.Parse(fmt.Sprintf("http://%s:%d", proxyIP.Host, proxyIP.Port))

	// Create transport with proxy
	transport := &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
		ProxyConnectHeader: http.Header{
			"Proxy-Authorization": []string{fmt.Sprintf("Basic %s",
				basicAuth(proxyIP.Username, proxyIP.Password))},
		},
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        100,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	// 5. Forward request
	req, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Copy headers
	for key, values := range r.Header {
		if key != "X-Miner-API-Key" && key != "X-Target-URL" {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		g.logger.Error("proxy request failed", "error", err, "miner", minerKey.MinerID)
		proxyIP.FailCount++
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	proxyIP.SuccessCount++

	// 6. Record stats
	duration := time.Since(start).Milliseconds()

	g.stats.buffer <- &UsageRecord{
		ID:         uuid.New().String(),
		MinerID:    minerKey.MinerID,
		IPID:       proxyIP.ID,
		TargetHost: targetURL,
		Duration:   duration,
		StatusCode: resp.StatusCode,
		Timestamp:  time.Now(),
	}

	// 7. Return response
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func (g *Gateway) handleStats(w http.ResponseWriter, r *http.Request) {
	// Return gateway stats
	g.ipPool.mu.RLock()
	activeIPs := 0
	for _, ip := range g.ipPool.ips {
		if ip.Status == "active" {
			activeIPs++
		}
	}
	g.ipPool.mu.RUnlock()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"ip_pool_total":   len(g.ipPool.ips),
		"ip_pool_active":  activeIPs,
		"session_sticky":  g.config.SessionSticky,
	})
}

func (g *Gateway) handleIPPool(w http.ResponseWriter, r *http.Request) {
	// Admin endpoint to view IP pool status
	g.ipPool.mu.RLock()
	ips := make([]map[string]interface{}, 0, len(g.ipPool.ips))
	for _, ip := range g.ipPool.ips {
		ips = append(ips, map[string]interface{}{
			"id":            ip.ID,
			"status":        ip.Status,
			"country":       ip.Country,
			"assigned_count": len(ip.AssignedMiners),
			"success_count": ip.SuccessCount,
			"fail_count":    ip.FailCount,
		})
	}
	g.ipPool.mu.RUnlock()

	json.NewEncoder(w).Encode(ips)
}

// Background workers

func (g *Gateway) ipPoolWorker() {
	defer g.wg.Done()

	ticker := time.NewTicker(g.config.IPHealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-g.ctx.Done():
			return
		case <-ticker.C:
			g.healthCheckIPs()
		}
	}
}

func (g *Gateway) healthCheckIPs() {
	g.ipPool.mu.Lock()
	defer g.ipPool.mu.Unlock()

	for _, ip := range g.ipPool.ips {
		// Simple health check - check if IP is responding
		go func(p *ProxyIP) {
			if err := g.checkIPHealth(p); err != nil {
				p.FailCount++
				if p.FailCount > 5 {
					p.Status = "failed"
					g.logger.Warn("IP marked as failed", "ip", p.ID)
				}
			} else {
				p.FailCount = 0
				p.Status = "active"
			}
		}(ip)
	}
}

func (g *Gateway) checkIPHealth(ip *ProxyIP) error {
	// Simple TCP connection check
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", ip.Host, ip.Port), 5*time.Second)
	if err != nil {
		return err
	}
	conn.Close()
	return nil
}

func (g *Gateway) statsWorker() {
	defer g.wg.Done()

	batch := make([]*UsageRecord, 0, 100)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-g.ctx.Done():
			return
		case record := <-g.stats.buffer:
			batch = append(batch, record)
			if len(batch) >= 100 {
				g.flushStats(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				g.flushStats(batch)
				batch = batch[:0]
			}
		}
	}
}

func (g *Gateway) flushStats(records []*UsageRecord) {
	if err := g.db.CreateInBatches(records, 100).Error; err != nil {
		g.logger.Error("failed to flush stats", "error", err)
	}
}

func (g *Gateway) sessionCleaner() {
	defer g.wg.Done()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-g.ctx.Done():
			return
		case <-ticker.C:
			g.cleanExpiredSessions()
		}
	}
}

func (g *Gateway) cleanExpiredSessions() {
	g.ipPool.mu.Lock()
	defer g.ipPool.mu.Unlock()

	now := time.Now()
	for _, ip := range g.ipPool.ips {
		for minerID, assignedAt := range ip.AssignedMiners {
			if now.Sub(assignedAt) > g.config.SessionTTL {
				delete(ip.AssignedMiners, minerID)
			}
		}
	}
}

// Helper functions

func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

// GenerateMinerAPIKey generates a new API key for a miner
func (g *Gateway) GenerateMinerAPIKey(minerID string, rateLimit int) (*MinerKey, string, error) {
	keyID := uuid.New().String()[:12]
	apiKey := fmt.Sprintf("sk-miner-%s", keyID)
	secret := generateSecret()
	secretHash := hashSecret(secret)

	key := &MinerKey{
		KeyID:      keyID,
		MinerID:    minerID,
		APIKey:     apiKey,
		SecretHash: secretHash,
		RateLimit:  rateLimit,
		Status:     "active",
		CreatedAt:  time.Now(),
	}

	if err := g.db.Create(key).Error; err != nil {
		return nil, "", err
	}

	// Update cache
	g.keyMu.Lock()
	g.minerKeys[apiKey] = key
	g.keyMu.Unlock()

	// Return key and plaintext secret (secret shown only once)
	return key, apiKey + "." + secret, nil
}

func generateSecret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func hashSecret(secret string) string {
	hash := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(hash[:])
}

