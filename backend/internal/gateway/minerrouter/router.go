// Package minerrouter provides miner-specific routing for AI requests
package minerrouter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"

	"gaas-platform/backend/pkg/errors"
	"gaas-platform/backend/pkg/logger"

	"github.com/redis/go-redis/v9"
)

// Router provides miner-specific request routing
type Router struct {
	mu           sync.RWMutex
	minerPods    map[string]*MinerPod // minerID -> pod info
	discovery    MinerDiscovery
	healthChecker *HealthChecker
	redis        *redis.Client
	bifrostURL   string
}

// MinerPod represents a miner's pod endpoint
type MinerPod struct {
	MinerID     string    `json:"miner_id"`
	UserID      string    `json:"user_id"`
	Endpoint    string    `json:"endpoint"`     // http://miner-pod-xxx:8080
	Namespace   string    `json:"namespace"`
	PodName     string    `json:"pod_name"`
	Status      string    `json:"status"`       // online, offline, degraded
	LastHealth  time.Time `json:"last_health"`
	Latency     int       `json:"latency_ms"`
	Load        float64   `json:"load"`         // 0-100%
}

// MinerDiscovery discovers miner pods
type MinerDiscovery interface {
	GetMinerPod(minerID string) (*MinerPod, error)
	ListActiveMiners() ([]*MinerPod, error)
}

// K8sDiscovery implements MinerDiscovery using Kubernetes
type K8sDiscovery struct {
	namespace string
}

// NewRouter creates a new miner router
func NewRouter(redisClient *redis.Client, bifrostURL string) *Router {
	return &Router{
		minerPods:     make(map[string]*MinerPod),
		redis:         redisClient,
		bifrostURL:    bifrostURL,
		healthChecker: NewHealthChecker(),
	}
}

// RegisterMinerPod registers a miner's pod endpoint
func (r *Router) RegisterMinerPod(pod *MinerPod) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	pod.LastHealth = time.Now()
	if pod.Status == "" {
		pod.Status = "online"
	}

	r.minerPods[pod.MinerID] = pod

	// Also store in Redis for persistence
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, _ := json.Marshal(pod)
	key := fmt.Sprintf("miner:pod:%s", pod.MinerID)
	if err := r.redis.Set(ctx, key, data, 5*time.Minute).Err(); err != nil {
		logger.Warn(ctx, "failed to cache miner pod", "miner_id", pod.MinerID, "error", err)
	}

	return nil
}

// UnregisterMinerPod removes a miner's pod
func (r *Router) UnregisterMinerPod(minerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.minerPods, minerID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	key := fmt.Sprintf("miner:pod:%s", minerID)
	r.redis.Del(ctx, key)
}

// GetMinerPod gets a miner's pod info
func (r *Router) GetMinerPod(minerID string) (*MinerPod, error) {
	// Try memory first
	r.mu.RLock()
	pod, ok := r.minerPods[minerID]
	r.mu.RUnlock()

	if ok && pod.Status == "online" {
		return pod, nil
	}

	// Try Redis
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	key := fmt.Sprintf("miner:pod:%s", minerID)
	data, err := r.redis.Get(ctx, key).Bytes()
	if err == nil {
		var cachedPod MinerPod
		if json.Unmarshal(data, &cachedPod) == nil {
			return &cachedPod, nil
		}
	}

	return nil, errors.NewNotFound(fmt.Sprintf("miner pod not found: %s", minerID))
}

// RouteRequest routes a request to a specific miner's pod
func (r *Router) RouteRequest(ctx context.Context, minerID string, req *http.Request, w http.ResponseWriter) error {
	// Get miner pod
	pod, err := r.GetMinerPod(minerID)
	if err != nil {
		return err
	}

	// Check if miner is online
	if pod.Status != "online" {
		return errors.NewServiceUnavailable(fmt.Sprintf("miner %s is %s", minerID, pod.Status))
	}

	// Parse target URL
	target, err := url.Parse(pod.Endpoint)
	if err != nil {
		return errors.NewInternal(fmt.Sprintf("invalid miner endpoint: %v", err))
	}

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(target)

	// Customize transport for timeouts
	proxy.Transport = &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		// Timeout for connecting to miner pod
		DialTimeout: 5 * time.Second,
	}

	// Add miner headers
	req.Header.Set("X-Miner-ID", minerID)
	req.Header.Set("X-Miner-Endpoint", pod.Endpoint)

	// Update request host
	req.Host = target.Host

	logger.Info(ctx, "routing to miner pod",
		"miner_id", minerID,
		"endpoint", pod.Endpoint,
		"path", req.URL.Path,
	)

	// Execute proxy
	proxy.ServeHTTP(w, req)
	return nil
}

// CheckMinerHealth checks if a miner is healthy
func (r *Router) CheckMinerHealth(minerID string) (*HealthStatus, error) {
	pod, err := r.GetMinerPod(minerID)
	if err != nil {
		return nil, err
	}

	// Perform health check
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	start := time.Now()
	healthURL := fmt.Sprintf("%s/health", pod.Endpoint)

	req, _ := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)
	latency := time.Since(start)

	status := &HealthStatus{
		MinerID:  minerID,
		Latency:  int(latency.Milliseconds()),
		CheckedAt: time.Now(),
	}

	if err != nil {
		status.IsHealthy = false
		status.Error = err.Error()
		pod.Status = "offline"
	} else {
		defer resp.Body.Close()
		status.IsHealthy = resp.StatusCode == http.StatusOK
		status.StatusCode = resp.StatusCode

		if status.IsHealthy {
			pod.Status = "online"
			pod.Latency = status.Latency
		} else {
			pod.Status = "degraded"
		}
	}

	pod.LastHealth = time.Now()
	r.RegisterMinerPod(pod) // Update cache

	return status, nil
}

// GetMinerStatus gets the current status of a miner
func (r *Router) GetMinerStatus(minerID string) (*MinerStatus, error) {
	pod, err := r.GetMinerPod(minerID)
	if err != nil {
		return nil, err
	}

	return &MinerStatus{
		MinerID:    pod.MinerID,
		IsOnline:   pod.Status == "online",
		Latency:    pod.Latency,
		Load:       pod.Load,
		Status:     pod.Status,
		LastHealth: pod.LastHealth,
	}, nil
}

// ListActiveMiners lists all active miners
func (r *Router) ListActiveMiners() ([]*MinerPod, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var active []*MinerPod
	for _, pod := range r.minerPods {
		if pod.Status == "online" || pod.Status == "degraded" {
			active = append(active, pod)
		}
	}

	return active, nil
}

// HealthStatus represents the health check result
type HealthStatus struct {
	MinerID    string    `json:"miner_id"`
	IsHealthy  bool      `json:"is_healthy"`
	Latency    int       `json:"latency_ms"`
	StatusCode int       `json:"status_code"`
	Error      string    `json:"error,omitempty"`
	CheckedAt  time.Time `json:"checked_at"`
}

// MinerStatus represents public miner status
type MinerStatus struct {
	MinerID    string    `json:"miner_id"`
	IsOnline   bool      `json:"is_online"`
	Status     string    `json:"status"`
	Latency    int       `json:"latency_ms"`
	Load       float64   `json:"load"`
	LastHealth time.Time `json:"last_health"`
}

// GetMinerEndpoint returns the endpoint for a miner (for internal use)
func (r *Router) GetMinerEndpoint(minerID string) (string, error) {
	pod, err := r.GetMinerPod(minerID)
	if err != nil {
		return "", err
	}
	return pod.Endpoint, nil
}
