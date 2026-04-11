// Package client provides health checking for AIZC Pods
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/types"

	corev1 "k8s.io/api/core/v1"
)

const (
	healthCheckTimeout = 5 * time.Second
	healthCheckInterval = 30 * time.Second
)

// HealthChecker provides health checking functionality for AIZC Pods
type HealthChecker struct {
	client      *Client
	checkInterval time.Duration
	statusCache map[string]*types.HealthStatus
	mu          sync.RWMutex
	stopChan    chan struct{}
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(client *Client) *HealthChecker {
	return &HealthChecker{
		client:        client,
		checkInterval: healthCheckInterval,
		statusCache:   make(map[string]*types.HealthStatus),
		stopChan:      make(chan struct{}),
	}
}

// NewHealthCheckerWithInterval creates a health checker with custom interval
func NewHealthCheckerWithInterval(client *Client, interval time.Duration) *HealthChecker {
	return &HealthChecker{
		client:        client,
		checkInterval: interval,
		statusCache:   make(map[string]*types.HealthStatus),
		stopChan:      make(chan struct{}),
	}
}

// CheckPodHealth checks the health of a specific pod
func (hc *HealthChecker) CheckPodHealth(ctx context.Context, podName string) (*types.HealthStatus, error) {
	// Get pod from K8S
	pod, err := hc.client.GetPod(ctx, podName)
	if err != nil {
		return &types.HealthStatus{
			Status:    "unhealthy",
			Message:   fmt.Sprintf("failed to get pod: %v", err),
			Timestamp: time.Now(),
		}, nil
	}

	// Check if pod is running
	if pod.Status.Phase != corev1.PodRunning {
		return &types.HealthStatus{
			Status:    "unhealthy",
			Message:   fmt.Sprintf("pod not running: %s", pod.Status.Phase),
			Timestamp: time.Now(),
		}, nil
	}

	// Check if pod is ready
	isReady := false
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
			isReady = true
			break
		}
	}

	if !isReady {
		return &types.HealthStatus{
			Status:    "unhealthy",
			Message:   "pod not ready",
			Timestamp: time.Now(),
		}, nil
	}

	// Check AIZC application health via HTTP
	if pod.Status.PodIP != "" {
		appHealth, err := hc.checkApplicationHealth(ctx, pod.Status.PodIP)
		if err != nil {
			return &types.HealthStatus{
				Status:    "degraded",
				Message:   fmt.Sprintf("application health check failed: %v", err),
				Timestamp: time.Now(),
			}, nil
		}
		return appHealth, nil
	}

	return &types.HealthStatus{
		Status:    "healthy",
		Message:   "pod is running and ready",
		Timestamp: time.Now(),
	}, nil
}

// checkApplicationHealth checks the AIZC application health
func (hc *HealthChecker) checkApplicationHealth(ctx context.Context, podIP string) (*types.HealthStatus, error) {
	endpoint := fmt.Sprintf("http://%s:%d/health", podIP, aizcPort)

	ctx, cancel := context.WithTimeout(ctx, healthCheckTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := hc.client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &types.HealthStatus{
			Status:    "unhealthy",
			Message:   fmt.Sprintf("health endpoint returned %d", resp.StatusCode),
			Timestamp: time.Now(),
		}, nil
	}

	var healthResp struct {
		Status  string `json:"status"`
		Message string `json:"message,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&healthResp); err != nil {
		// If we can't decode but got 200, consider it healthy
		return &types.HealthStatus{
			Status:    "healthy",
			Message:   "health endpoint responded",
			Timestamp: time.Now(),
		}, nil
	}

	return &types.HealthStatus{
		Status:    healthResp.Status,
		Message:   healthResp.Message,
		Timestamp: time.Now(),
	}, nil
}

// GetCachedStatus gets the cached health status for a pod
func (hc *HealthChecker) GetCachedStatus(podName string) (*types.HealthStatus, bool) {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	status, ok := hc.statusCache[podName]
	return status, ok
}

// StartBackgroundChecks starts background health checking for all pods
func (hc *HealthChecker) StartBackgroundChecks(ctx context.Context) {
	ticker := time.NewTicker(hc.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			hc.checkAllPods(ctx)
		case <-ctx.Done():
			return
		case <-hc.stopChan:
			return
		}
	}
}

// Stop stops the background health checking
func (hc *HealthChecker) Stop() {
	close(hc.stopChan)
}

// checkAllPods checks health for all AIZC pods
func (hc *HealthChecker) checkAllPods(ctx context.Context) {
	pods, err := hc.client.ListPods(ctx, map[string]string{"app": "aizc"})
	if err != nil {
		return
	}

	for _, pod := range pods.Items {
		status, err := hc.CheckPodHealth(ctx, pod.Name)
		if err != nil {
			status = &types.HealthStatus{
				Status:    "unknown",
				Message:   fmt.Sprintf("health check error: %v", err),
				Timestamp: time.Now(),
			}
		}

		hc.mu.Lock()
		hc.statusCache[pod.Name] = status
		hc.mu.Unlock()
	}
}

// GetAllCachedStatuses returns all cached health statuses
func (hc *HealthChecker) GetAllCachedStatuses() map[string]*types.HealthStatus {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	result := make(map[string]*types.HealthStatus, len(hc.statusCache))
	for k, v := range hc.statusCache {
		result[k] = v
	}
	return result
}

// IsPodHealthy checks if a pod is healthy based on cached status
func (hc *HealthChecker) IsPodHealthy(podName string) bool {
	status, ok := hc.GetCachedStatus(podName)
	if !ok {
		return false
	}
	return status.Status == "healthy"
}

// WaitForPodReady waits for a pod to become ready
func (hc *HealthChecker) WaitForPodReady(ctx context.Context, podName string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for pod %s to be ready", podName)
		case <-ticker.C:
			status, err := hc.CheckPodHealth(ctx, podName)
			if err != nil {
				continue
			}
			if status.Status == "healthy" {
				return nil
			}
		}
	}
}
