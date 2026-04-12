package minerrouter

import (
	"context"
	"net/http"
	"sync"
	"time"

	"gaas-platform/backend/pkg/logger"
)

// HealthChecker monitors miner pod health
type HealthChecker struct {
	router    *Router
	interval  time.Duration
	mu        sync.RWMutex
	statuses  map[string]*HealthStatus
	stopChan  chan struct{}
	wg        sync.WaitGroup
}

// NewHealthChecker creates a new health checker
func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		interval: 30 * time.Second,
		statuses: make(map[string]*HealthStatus),
		stopChan: make(chan struct{}),
	}
}

// SetRouter sets the router reference
func (hc *HealthChecker) SetRouter(r *Router) {
	hc.router = r
}

// Start begins the health check loop
func (hc *HealthChecker) Start() {
	hc.wg.Add(1)
	go hc.checkLoop()
}

// Stop stops the health check loop
func (hc *HealthChecker) Stop() {
	close(hc.stopChan)
	hc.wg.Wait()
}

// checkLoop runs health checks periodically
func (hc *HealthChecker) checkLoop() {
	defer hc.wg.Done()

	// Initial check
	hc.checkAll()

	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			hc.checkAll()
		case <-hc.stopChan:
			return
		}
	}
}

// checkAll checks health of all registered miners
func (hc *HealthChecker) checkAll() {
	if hc.router == nil {
		return
	}

	miners, err := hc.router.ListActiveMiners()
	if err != nil {
		logger.Error(context.Background(), "failed to list miners for health check", "error", err)
		return
	}

	for _, miner := range miners {
		hc.wg.Add(1)
		go func(m *MinerPod) {
			defer hc.wg.Done()
			hc.checkMiner(m.MinerID)
		}(miner)
	}
}

// checkMiner checks health of a single miner
func (hc *HealthChecker) checkMiner(minerID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	status, err := hc.router.CheckMinerHealth(minerID)
	if err != nil {
		logger.Warn(ctx, "health check failed for miner", "miner_id", minerID, "error", err)
		hc.updateStatus(minerID, &HealthStatus{
			MinerID:   minerID,
			IsHealthy: false,
			Error:     err.Error(),
			CheckedAt: time.Now(),
		})
		return
	}

	hc.updateStatus(minerID, status)
}

// updateStatus updates the health status for a miner
func (hc *HealthChecker) updateStatus(minerID string, status *HealthStatus) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	hc.statuses[minerID] = status
}

// GetStatus gets the health status for a miner
func (hc *HealthChecker) GetStatus(minerID string) *HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	return hc.statuses[minerID]
}

// GetAllStatuses gets all health statuses
func (hc *HealthChecker) GetAllStatuses() map[string]*HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	result := make(map[string]*HealthStatus)
	for k, v := range hc.statuses {
		result[k] = v
	}
	return result
}

// CheckHealth performs a single health check
func CheckHealth(endpoint string) (*HealthStatus, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	healthURL := endpoint + "/health"

	req, err := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	start := time.Now()

	resp, err := client.Do(req)
	latency := time.Since(start)

	status := &HealthStatus{
		Latency:   int(latency.Milliseconds()),
		CheckedAt: time.Now(),
	}

	if err != nil {
		status.IsHealthy = false
		status.Error = err.Error()
		return status, err
	}
	defer resp.Body.Close()

	status.IsHealthy = resp.StatusCode == http.StatusOK
	status.StatusCode = resp.StatusCode

	return status, nil
}
