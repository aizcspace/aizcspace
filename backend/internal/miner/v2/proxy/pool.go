// Package proxy provides residential IP proxy pool management
package proxy

import (
	"errors"
	"log/slog"
	"sync"
	"time"
	
	"gorm.io/gorm"
)

// Pool manages the proxy pool
type Pool struct {
	logger *slog.Logger
	db     *gorm.DB
	config *PoolConfig

	mu        sync.RWMutex
	proxies   map[string]*Proxy // proxyID -> proxy
	byCountry map[string][]*Proxy  // country -> proxies
	byProvider map[string][]*Proxy // provider -> proxies

	stopCh chan struct{}
}

// PoolConfig holds proxy pool configuration
type PoolConfig struct {
	RotationInterval time.Duration
	MinQuality      float64
	MaxLatency      int // ms
}

// NewPool creates a new proxy pool
func NewPool(cfg *PoolConfig, logger *slog.Logger, db *gorm.DB) (*Pool, error) {
	if cfg.RotationInterval == 0 {
		cfg.RotationInterval = 10 * time.Minute
	}
	if cfg.MinQuality == 0 {
		cfg.MinQuality = 70.0
	}
	if cfg.MaxLatency == 0 {
		cfg.MaxLatency = 2000 // 2 seconds
	}

	return &Pool{
		logger:      logger,
		db:          db,
		config:      cfg,
		proxies:     make(map[string]*Proxy),
		byCountry:   make(map[string][]*Proxy),
		byProvider:  make(map[string][]*Proxy),
		stopCh:      make(chan struct{}),
	}, nil
}

// ListProxies returns all proxies for a miner
func (p *Pool) ListProxies(minerID string) ([]*Proxy, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var proxies []*Proxy
	for _, proxy := range p.proxies {
		if proxy.MinerID == minerID {
			proxies = append(proxies, proxy)
		}
	}
	return proxies, nil
}

// AddProxy adds a new proxy to the pool
func (p *Pool) AddProxy(proxy *Proxy) (*Proxy, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Save to database if db is available
	if p.db != nil {
		if err := p.db.Create(proxy).Error; err != nil {
			return nil, err
		}
	}

	p.proxies[proxy.ID] = proxy
	p.byCountry[proxy.Country] = append(p.byCountry[proxy.Country], proxy)
	p.byProvider[proxy.Provider] = append(p.byProvider[proxy.Provider], proxy)

	p.logger.Info("proxy added to pool", "id", proxy.ID, "country", proxy.Country)
	return proxy, nil
}

// ReleaseProxy releases a proxy
func (p *Pool) ReleaseProxy(proxyID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	proxy, ok := p.proxies[proxyID]
	if !ok {
		return errors.New("proxy not found")
	}

	// Delete from database
	if p.db != nil {
		if err := p.db.Delete(proxy).Error; err != nil {
			return err
		}
	}

	// Remove from maps
	delete(p.proxies, proxyID)
	// Remove from country list
	removeFromSlice(p.byCountry[proxy.Country], proxy)
	// Remove from provider list
	removeFromSlice(p.byProvider[proxy.Provider], proxy)

	p.logger.Info("proxy released", "id", proxyID)
	return nil
}

func removeFromSlice(slice []*Proxy, item *Proxy) {
	for i, pr := range slice {
		if pr.ID == item.ID {
			slice = append(slice[:i], slice[i+1:]...)
			break
		}
	}
}

// GetProxy returns an available proxy for the given country/provider
func (p *Pool) GetProxy(country, provider string) (*Proxy, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var candidates []*Proxy

	// Filter by country if specified
	if country != "" {
		candidates = p.byCountry[country]
	} else {
		// Use all active proxies
		for _, proxies := range p.byCountry {
			candidates = append(candidates, proxies...)
		}
	}

	// Filter by quality and latency
	var best *Proxy
	for _, pr := range candidates {
		if pr.Status != "active" {
			continue
		}
		if pr.Quality < p.config.MinQuality {
			continue
		}
		if pr.AvgLatency > p.config.MaxLatency {
			continue
		}

		// Provider filter
		if provider != "" && pr.Provider != provider {
			continue
		}

		// Select best (lowest latency, highest quality)
		if best == nil || pr.Score() > best.Score() {
			best = pr
		}
	}

	if best == nil {
		return nil, ErrNoProxyAvailable
	}

	best.LastUsed = time.Now()
	return best, nil
}

// Score calculates the proxy score for selection
func (p *Proxy) Score() float64 {
	// Weighted score: 60% quality, 40% inverse latency
	return p.Quality*0.6 + float64(100-p.AvgLatency/20)*0.4
}

// UpdateProxyStats updates proxy statistics after a request
func (p *Pool) UpdateProxyStats(id string, success bool, latency int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	pr, ok := p.proxies[id]
	if !ok {
		return
	}

	// Update success rate (exponential moving average)
	if success {
		pr.SuccessRate = pr.SuccessRate*0.95 + 0.05
	} else {
		pr.SuccessRate = pr.SuccessRate * 0.95
	}

	// Update latency
	pr.AvgLatency = int(float64(pr.AvgLatency)*0.9 + float64(latency)*0.1)

	// Update quality based on success rate
	pr.Quality = pr.SuccessRate * 100

	// Mark as blocked if success rate drops too low
	if pr.SuccessRate < 0.5 {
		pr.Status = "blocked"
	}

	pr.UpdatedAt = time.Now()
}

// StartRotation starts the proxy rotation background job
func (p *Pool) StartRotation() error {
	ticker := time.NewTicker(p.config.RotationInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				p.rotateProxies()
			case <-p.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
	p.logger.Info("proxy rotation started", "interval", p.config.RotationInterval)
	return nil
}

// StopRotation stops the proxy rotation background job
func (p *Pool) StopRotation() {
	close(p.stopCh)
}

// rotateProxies performs proxy rotation
func (p *Pool) rotateProxies() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, pr := range p.proxies {
		// Reset blocked proxies after cooldown
		if pr.Status == "blocked" && pr.SuccessRate > 0.7 {
			pr.Status = "active"
		}
	}
}

// ErrNoProxyAvailable is returned when no proxy is available
var ErrNoProxyAvailable = &ProxyError{Message: "no proxy available"}

// ProxyError represents a proxy error
type ProxyError struct {
	Message string
}

func (e *ProxyError) Error() string {
	return e.Message
}
