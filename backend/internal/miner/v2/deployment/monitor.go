// Package deployment provides monitoring for deployed models
package deployment

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// Monitor monitors deployed models
type Monitor struct {
	db        *gorm.DB
	logger    *slog.Logger
	k8sClient K8SClient

	mu        sync.RWMutex
	monitors  map[string]*DeploymentMonitor // deploymentID -> monitor
	stopCh    chan struct{}
}

// DeploymentMonitor represents a deployment monitor
type DeploymentMonitor struct {
	DeploymentID string
	LastCheck    time.Time
	Status       string
	Metrics      *DeploymentMetrics
}

// DeploymentMetrics represents deployment metrics
type DeploymentMetrics struct {
	CPUUsage       float64 `json:"cpu_usage"`
	MemoryUsage    float64 `json:"memory_usage"`
	GPUUsage       float64 `json:"gpu_usage,omitempty"`
	NetworkRx      int64   `json:"network_rx"`      // bytes
	NetworkTx      int64   `json:"network_tx"`      // bytes
	RequestCount   int64   `json:"request_count"`
	ErrorCount     int64   `json:"error_count"`
	AvgLatency     float64 `json:"avg_latency"`     // ms
	P99Latency     float64 `json:"p99_latency"`     // ms
}

// NewMonitor creates a new monitor
func NewMonitor(db *gorm.DB, logger *slog.Logger, k8sClient K8SClient) *Monitor {
	return &Monitor{
		db:        db,
		logger:    logger,
		k8sClient: k8sClient,
		monitors:  make(map[string]*DeploymentMonitor),
		stopCh:    make(chan struct{}),
	}
}

// Start starts the monitoring loop
func (m *Monitor) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				m.checkAllDeployments()
			case <-m.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
	m.logger.Info("deployment monitor started", "interval", interval)
}

// Stop stops the monitoring loop
func (m *Monitor) Stop() {
	close(m.stopCh)
}

// RegisterDeployment registers a deployment for monitoring
func (m *Monitor) RegisterDeployment(deploymentID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.monitors[deploymentID] = &DeploymentMonitor{
		DeploymentID: deploymentID,
		LastCheck:    time.Now(),
		Status:       "monitoring",
		Metrics:      &DeploymentMetrics{},
	}
}

// UnregisterDeployment unregisters a deployment from monitoring
func (m *Monitor) UnregisterDeployment(deploymentID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.monitors, deploymentID)
}

// checkAllDeployments checks all registered deployments
func (m *Monitor) checkAllDeployments() {
	m.mu.RLock()
	deploymentIDs := make([]string, 0, len(m.monitors))
	for id := range m.monitors {
		deploymentIDs = append(deploymentIDs, id)
	}
	m.mu.RUnlock()

	for _, id := range deploymentIDs {
		if err := m.checkDeployment(id); err != nil {
			m.logger.Warn("deployment check failed", "deployment_id", id, "error", err)
		}
	}
}

// checkDeployment checks a single deployment
func (m *Monitor) checkDeployment(deploymentID string) error {
	ctx := context.Background()

	// Get deployment
	var deployment ModelDeployment
	if err := m.db.Where("id = ?", deploymentID).First(&deployment).Error; err != nil {
		return err
	}

	// Check K8S status
	status, err := m.k8sClient.GetPodStatus(ctx, deploymentID)
	if err != nil {
		// Update deployment status to failed
		m.updateDeploymentStatus(deploymentID, string(ModelStatusFailed))
		return fmt.Errorf("failed to get pod status: %w", err)
	}

	// Get metrics
	metrics, err := m.k8sClient.GetPodMetrics(ctx, deploymentID)
	if err != nil {
		m.logger.Warn("failed to get pod metrics", "deployment_id", deploymentID, "error", err)
	}

	// Update monitor
	m.mu.Lock()
	if monitor, ok := m.monitors[deploymentID]; ok {
		monitor.LastCheck = time.Now()
		monitor.Metrics = &DeploymentMetrics{
			CPUUsage:    metrics.CPUUsage,
			MemoryUsage: metrics.MemoryUsage,
			GPUUsage:    metrics.GPUUsage,
		}
	}
	m.mu.Unlock()

	// Update deployment if status changed
	if status == "Running" && deployment.Status != string(ModelStatusRunning) {
		m.updateDeploymentStatus(deploymentID, string(ModelStatusRunning))
	}

	return nil
}

// updateDeploymentStatus updates the status of a deployment
func (m *Monitor) updateDeploymentStatus(deploymentID, status string) {
	m.db.Model(&ModelDeployment{}).Where("id = ?", deploymentID).Updates(map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	})
}

// GetMetrics returns the current metrics for a deployment
func (m *Monitor) GetMetrics(deploymentID string) (*DeploymentMetrics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	monitor, ok := m.monitors[deploymentID]
	if !ok {
		return nil, fmt.Errorf("deployment not monitored")
	}

	return monitor.Metrics, nil
}

// HealthCheckResult represents a health check result
type HealthCheckResult struct {
	DeploymentID string    `json:"deployment_id"`
	Healthy      bool      `json:"healthy"`
	Status       string    `json:"status"`
	Message      string    `json:"message,omitempty"`
	CheckedAt    time.Time `json:"checked_at"`
	ResponseTime int64     `json:"response_time_ms"`
}

// HealthChecker performs health checks on deployments
type HealthChecker struct {
	db     *gorm.DB
	client *HTTPClient
}

// HTTPClient is a simple HTTP client for health checks
type HTTPClient struct {
	timeout time.Duration
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(db *gorm.DB) *HealthChecker {
	return &HealthChecker{
		db:     db,
		client: &HTTPClient{timeout: 5 * time.Second},
	}
}

// CheckHealth checks the health of a deployment
func (h *HealthChecker) CheckHealth(deploymentID string) (*HealthCheckResult, error) {
	// Get deployment
	var deployment ModelDeployment
	if err := h.db.Where("id = ?", deploymentID).First(&deployment).Error; err != nil {
		return nil, err
	}

	// Build health check URL
	_ = fmt.Sprintf("%s%s", deployment.Endpoint, deployment.HealthCheck.Path)

	start := time.Now()

	// Perform health check (mock)
	// In a real implementation, this would make an HTTP request
	healthy := true
	status := "healthy"
	message := ""

	// Simulate check
	time.Sleep(10 * time.Millisecond)

	responseTime := time.Since(start).Milliseconds()

	return &HealthCheckResult{
		DeploymentID: deploymentID,
		Healthy:      healthy,
		Status:       status,
		Message:      message,
		CheckedAt:    time.Now(),
		ResponseTime: responseTime,
	}, nil
}

// CheckAll checks health of all running deployments
func (h *HealthChecker) CheckAll() ([]*HealthCheckResult, error) {
	var deployments []ModelDeployment
	if err := h.db.Where("status = ?", string(ModelStatusRunning)).Find(&deployments).Error; err != nil {
		return nil, err
	}

	results := make([]*HealthCheckResult, 0, len(deployments))
	for _, dep := range deployments {
		result, err := h.CheckHealth(dep.ID)
		if err != nil {
			result = &HealthCheckResult{
				DeploymentID: dep.ID,
				Healthy:      false,
				Status:       "error",
				Message:      err.Error(),
				CheckedAt:    time.Now(),
			}
		}
		results = append(results, result)
	}

	return results, nil
}

// Alert represents an alert
type Alert struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	DeploymentID string    `json:"deployment_id" gorm:"index"`
	MinerID      string    `json:"miner_id" gorm:"index"`
	Type         string    `json:"type"` // health, performance, resource
	Severity     string    `json:"severity"` // info, warning, critical
	Message      string    `json:"message"`
	Resolved     bool      `json:"resolved"`
	CreatedAt    time.Time `json:"created_at"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
}

// AlertManager manages alerts
type AlertManager struct {
	db *gorm.DB
}

// NewAlertManager creates a new alert manager
func NewAlertManager(db *gorm.DB) *AlertManager {
	return &AlertManager{db: db}
}

// CreateAlert creates a new alert
func (a *AlertManager) CreateAlert(deploymentID, minerID, alertType, severity, message string) (*Alert, error) {
	alert := &Alert{
		ID:           generateAlertID(),
		DeploymentID: deploymentID,
		MinerID:      minerID,
		Type:         alertType,
		Severity:     severity,
		Message:      message,
		Resolved:     false,
		CreatedAt:    time.Now(),
	}

	if err := a.db.Create(alert).Error; err != nil {
		return nil, err
	}

	return alert, nil
}

// ResolveAlert resolves an alert
func (a *AlertManager) ResolveAlert(alertID string) error {
	now := time.Now()
	return a.db.Model(&Alert{}).Where("id = ?", alertID).Updates(map[string]interface{}{
		"resolved":    true,
		"resolved_at": now,
	}).Error
}

// GetAlerts returns alerts for a deployment or miner
func (a *AlertManager) GetAlerts(deploymentID, minerID string, resolved bool, limit int) ([]Alert, error) {
	var alerts []Alert

	query := a.db
	if deploymentID != "" {
		query = query.Where("deployment_id = ?", deploymentID)
	}
	if minerID != "" {
		query = query.Where("miner_id = ?", minerID)
	}
	query = query.Where("resolved = ?", resolved)

	err := query.Order("created_at DESC").Limit(limit).Find(&alerts).Error
	if err != nil {
		return nil, err
	}

	return alerts, nil
}

// generateAlertID generates a unique alert ID
func generateAlertID() string {
	return fmt.Sprintf("alert-%d-%s", time.Now().Unix(), randomHex(8))
}


