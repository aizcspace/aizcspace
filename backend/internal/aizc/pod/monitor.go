// Package pod provides monitoring functionality for AIZC Pods
package pod

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/types"

	corev1 "k8s.io/api/core/v1"
)

// Monitor monitors AIZC Pods and collects metrics
type Monitor struct {
	manager      *Manager
	scaler       *Scaler
	eventChan    chan *PodEvent
	metricsStore *MetricsStore

	// Configuration
	checkInterval time.Duration
	retentionTime time.Duration

	// Control
	stopChan chan struct{}
	mu       sync.RWMutex
}

// PodEvent represents a pod event
type PodEvent struct {
	Type      PodEventType `json:"type"`
	PodName   string       `json:"pod_name"`
	UserID    string       `json:"user_id,omitempty"`
	Message   string       `json:"message"`
	Timestamp time.Time    `json:"timestamp"`
	Metadata  interface{}  `json:"metadata,omitempty"`
}

// PodEventType represents the type of pod event
type PodEventType string

const (
	PodEventCreated   PodEventType = "created"
	PodEventDeleted   PodEventType = "deleted"
	PodEventReady     PodEventType = "ready"
	PodEventFailed    PodEventType = "failed"
	PodEventScaled    PodEventType = "scaled"
	PodEventWarning   PodEventType = "warning"
	PodEventError     PodEventType = "error"
)

// MetricsStore stores pod metrics
type MetricsStore struct {
	metrics map[string][]*types.PodMetrics
	mu      sync.RWMutex
}

// NewMetricsStore creates a new metrics store
func NewMetricsStore() *MetricsStore {
	return &MetricsStore{
		metrics: make(map[string][]*types.PodMetrics),
	}
}

// Add adds a metric to the store
func (ms *MetricsStore) Add(podName string, metric *types.PodMetrics) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if _, ok := ms.metrics[podName]; !ok {
		ms.metrics[podName] = make([]*types.PodMetrics, 0)
	}

	ms.metrics[podName] = append(ms.metrics[podName], metric)

	// Keep only last 100 metrics per pod
	if len(ms.metrics[podName]) > 100 {
		ms.metrics[podName] = ms.metrics[podName][len(ms.metrics[podName])-100:]
	}
}

// Get gets metrics for a pod
func (ms *MetricsStore) Get(podName string) []*types.PodMetrics {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	metrics, ok := ms.metrics[podName]
	if !ok {
		return nil
	}

	// Return a copy
	result := make([]*types.PodMetrics, len(metrics))
	copy(result, metrics)
	return result
}

// GetLatest gets the latest metric for a pod
func (ms *MetricsStore) GetLatest(podName string) *types.PodMetrics {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	metrics, ok := ms.metrics[podName]
	if !ok || len(metrics) == 0 {
		return nil
	}

	return metrics[len(metrics)-1]
}

// Clear clears metrics for a pod
func (ms *MetricsStore) Clear(podName string) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	delete(ms.metrics, podName)
}

// NewMonitor creates a new pod monitor
func NewMonitor(manager *Manager, scaler *Scaler) *Monitor {
	return &Monitor{
		manager:       manager,
		scaler:        scaler,
		eventChan:     make(chan *PodEvent, 1000),
		metricsStore:  NewMetricsStore(),
		checkInterval: 30 * time.Second,
		retentionTime: 24 * time.Hour,
		stopChan:      make(chan struct{}),
	}
}

// NewMonitorWithInterval creates a monitor with custom interval
func NewMonitorWithInterval(manager *Manager, scaler *Scaler, interval time.Duration) *Monitor {
	return &Monitor{
		manager:       manager,
		scaler:        scaler,
		eventChan:     make(chan *PodEvent, 1000),
		metricsStore:  NewMetricsStore(),
		checkInterval: interval,
		retentionTime: 24 * time.Hour,
		stopChan:      make(chan struct{}),
	}
}

// Start starts the monitor
func (m *Monitor) Start(ctx context.Context) {
	// Start metrics collection
	go m.collectMetrics(ctx)

	// Start event watching
	go m.watchEvents(ctx)

	// Start cleanup
	go m.cleanup(ctx)
}

// Stop stops the monitor
func (m *Monitor) Stop() {
	close(m.stopChan)
}

// collectMetrics collects metrics from all pods
func (m *Monitor) collectMetrics(ctx context.Context) {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.collectAllMetrics(ctx)
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		}
	}
}

// collectAllMetrics collects metrics from all pods
func (m *Monitor) collectAllMetrics(ctx context.Context) {
	if m.scaler == nil {
		return
	}

	metrics, err := m.scaler.GetAllPodMetrics(ctx)
	if err != nil {
		return
	}

	for _, metric := range metrics {
		m.metricsStore.Add(metric.PodName, metric)
	}
}

// watchEvents watches for pod events
func (m *Monitor) watchEvents(ctx context.Context) {
	// In a real implementation, this would use K8S watch API
	// For now, we'll poll for changes
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	knownPods := make(map[string]*corev1.Pod)

	for {
		select {
		case <-ticker.C:
			m.checkPodChanges(ctx, knownPods)
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		}
	}
}

// checkPodChanges checks for pod changes
func (m *Monitor) checkPodChanges(ctx context.Context, knownPods map[string]*corev1.Pod) {
	pods, err := m.manager.ListPods(ctx, map[string]string{"app": "aizc"})
	if err != nil {
		return
	}

	currentPods := make(map[string]*corev1.Pod)
	for _, pod := range pods.Items {
		currentPods[pod.Name] = &pod
	}

	// Check for new pods
	for name, pod := range currentPods {
		if _, ok := knownPods[name]; !ok {
			// New pod
			m.emitEvent(&PodEvent{
				Type:      PodEventCreated,
				PodName:   name,
				UserID:    pod.Labels["user"],
				Message:   fmt.Sprintf("Pod %s created", name),
				Timestamp: time.Now(),
			})
			knownPods[name] = pod
		} else {
			// Check for status changes
			oldPod := knownPods[name]
			if oldPod.Status.Phase != pod.Status.Phase {
				m.handleStatusChange(name, pod, oldPod.Status.Phase, pod.Status.Phase)
			}
			knownPods[name] = pod
		}
	}

	// Check for deleted pods
	for name := range knownPods {
		if _, ok := currentPods[name]; !ok {
			m.emitEvent(&PodEvent{
				Type:      PodEventDeleted,
				PodName:   name,
				Message:   fmt.Sprintf("Pod %s deleted", name),
				Timestamp: time.Now(),
			})
			delete(knownPods, name)
		}
	}
}

// handleStatusChange handles pod status changes
func (m *Monitor) handleStatusChange(podName string, pod *corev1.Pod, oldPhase, newPhase corev1.PodPhase) {
	switch newPhase {
	case corev1.PodRunning:
		// Check if ready
		for _, condition := range pod.Status.Conditions {
			if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
				m.emitEvent(&PodEvent{
					Type:      PodEventReady,
					PodName:   podName,
					UserID:    pod.Labels["user"],
					Message:   fmt.Sprintf("Pod %s is ready", podName),
					Timestamp: time.Now(),
				})
				return
			}
		}
	case corev1.PodFailed:
		m.emitEvent(&PodEvent{
			Type:      PodEventFailed,
			PodName:   podName,
			UserID:    pod.Labels["user"],
			Message:   fmt.Sprintf("Pod %s failed", podName),
			Timestamp: time.Now(),
			Metadata: map[string]string{
				"reason": pod.Status.Reason,
			},
		})
	}
}

// emitEvent emits a pod event
func (m *Monitor) emitEvent(event *PodEvent) {
	select {
	case m.eventChan <- event:
	default:
		// Channel full, drop event
	}
}

// GetEvents returns the event channel
func (m *Monitor) GetEvents() <-chan *PodEvent {
	return m.eventChan
}

// GetMetrics returns metrics for a pod
func (m *Monitor) GetMetrics(podName string) []*types.PodMetrics {
	return m.metricsStore.Get(podName)
}

// GetLatestMetric returns the latest metric for a pod
func (m *Monitor) GetLatestMetric(podName string) *types.PodMetrics {
	return m.metricsStore.GetLatest(podName)
}

// GetAllMetrics returns all metrics
func (m *Monitor) GetAllMetrics() map[string][]*types.PodMetrics {
	return m.metricsStore.metrics
}

// GetPodStats returns statistics for a pod
func (m *Monitor) GetPodStats(podName string) (*PodStats, error) {
	metrics := m.metricsStore.Get(podName)
	if len(metrics) == 0 {
		return nil, fmt.Errorf("no metrics available for pod %s", podName)
	}

	var totalCPU, totalMemory, maxCPU, maxMemory float64
	minCPU := metrics[0].CPUUsage
	minMemory := metrics[0].MemoryUsage

	for _, m := range metrics {
		totalCPU += m.CPUUsage
		totalMemory += m.MemoryUsage

		if m.CPUUsage > maxCPU {
			maxCPU = m.CPUUsage
		}
		if m.MemoryUsage > maxMemory {
			maxMemory = m.MemoryUsage
		}
		if m.CPUUsage < minCPU {
			minCPU = m.CPUUsage
		}
		if m.MemoryUsage < minMemory {
			minMemory = m.MemoryUsage
		}
	}

	count := float64(len(metrics))
	return &PodStats{
		PodName:      podName,
		SampleCount:  len(metrics),
		AvgCPU:       totalCPU / count,
		AvgMemory:    totalMemory / count,
		MaxCPU:       maxCPU,
		MaxMemory:    maxMemory,
		MinCPU:       minCPU,
		MinMemory:    minMemory,
		LastUpdated:  metrics[len(metrics)-1].Timestamp,
	}, nil
}

// PodStats represents statistics for a pod
type PodStats struct {
	PodName     string    `json:"pod_name"`
	SampleCount int       `json:"sample_count"`
	AvgCPU      float64   `json:"avg_cpu"`
	AvgMemory   float64   `json:"avg_memory"`
	MaxCPU      float64   `json:"max_cpu"`
	MaxMemory   float64   `json:"max_memory"`
	MinCPU      float64   `json:"min_cpu"`
	MinMemory   float64   `json:"min_memory"`
	LastUpdated time.Time `json:"last_updated"`
}

// cleanup cleans up old metrics
func (m *Monitor) cleanup(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.cleanupOldMetrics()
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		}
	}
}

// cleanupOldMetrics removes metrics older than retention time
func (m *Monitor) cleanupOldMetrics() {
	m.metricsStore.mu.Lock()
	defer m.metricsStore.mu.Unlock()

	cutoff := time.Now().Add(-m.retentionTime)

	for podName, metrics := range m.metricsStore.metrics {
		var newMetrics []*types.PodMetrics
		for _, metric := range metrics {
			if metric.Timestamp.After(cutoff) {
				newMetrics = append(newMetrics, metric)
			}
		}
		m.metricsStore.metrics[podName] = newMetrics
	}
}

// GetActivePods returns the list of active pods
func (m *Monitor) GetActivePods(ctx context.Context) ([]*types.PodStatus, error) {
	pods, err := m.manager.ListPods(ctx, map[string]string{"app": "aizc"})
	if err != nil {
		return nil, err
	}

	var statuses []*types.PodStatus
	for _, pod := range pods.Items {
		status := types.ToPodStatus(&pod)
		if status.Phase == types.PodPhaseRunning {
			statuses = append(statuses, status)
		}
	}

	return statuses, nil
}

// GetPodHealth returns the health status of a pod
func (m *Monitor) GetPodHealth(ctx context.Context, podName string) (*PodHealth, error) {
	pod, err := m.manager.GetPod(ctx, podName)
	if err != nil {
		return nil, err
	}

	health := &PodHealth{
		PodName:   podName,
		Phase:     string(pod.Status.Phase),
		Timestamp: time.Now(),
	}

	// Check conditions
	for _, condition := range pod.Status.Conditions {
		health.Conditions = append(health.Conditions, PodCondition{
			Type:    string(condition.Type),
			Status:  string(condition.Status),
			Reason:  condition.Reason,
			Message: condition.Message,
		})
	}

	// Get latest metrics
	if metric := m.metricsStore.GetLatest(podName); metric != nil {
		health.Metrics = &PodHealthMetrics{
			CPUUsage:    metric.CPUUsage,
			MemoryUsage: metric.MemoryUsage,
		}
	}

	// Determine overall health
	health.Healthy = pod.Status.Phase == corev1.PodRunning
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady && condition.Status != corev1.ConditionTrue {
			health.Healthy = false
			health.Issues = append(health.Issues, condition.Message)
		}
	}

	return health, nil
}

// PodHealth represents the health status of a pod
type PodHealth struct {
	PodName    string            `json:"pod_name"`
	Phase      string            `json:"phase"`
	Healthy    bool              `json:"healthy"`
	Conditions []PodCondition    `json:"conditions"`
	Metrics    *PodHealthMetrics `json:"metrics,omitempty"`
	Issues     []string          `json:"issues,omitempty"`
	Timestamp  time.Time         `json:"timestamp"`
}

// PodCondition represents a condition in pod health
type PodCondition struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// PodHealthMetrics represents health metrics
type PodHealthMetrics struct {
	CPUUsage    float64 `json:"cpu_usage"`
	MemoryUsage float64 `json:"memory_usage"`
}

// Alert represents an alert
type Alert struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	PodName   string    `json:"pod_name"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	Timestamp time.Time `json:"timestamp"`
}

// SetAlertHandler sets a handler for alerts
func (m *Monitor) SetAlertHandler(handler func(*Alert)) {
	// In a real implementation, this would set up alerting
	// For now, it's a placeholder
}

// GenerateReport generates a monitoring report
func (m *Monitor) GenerateReport(ctx context.Context, duration time.Duration) (*MonitoringReport, error) {
	pods, err := m.manager.ListPods(ctx, map[string]string{"app": "aizc"})
	if err != nil {
		return nil, err
	}

	report := &MonitoringReport{
		GeneratedAt: time.Now(),
		Period:      duration,
		TotalPods:   len(pods.Items),
	}

	for _, pod := range pods.Items {
		status := types.ToPodStatus(&pod)
		report.PodStatuses = append(report.PodStatuses, status)

		if status.Phase == types.PodPhaseRunning {
			report.ActivePods++
		}

		if stats, err := m.GetPodStats(pod.Name); err == nil {
			report.PodStats = append(report.PodStats, stats)
		}
	}

	return report, nil
}

// MonitoringReport represents a monitoring report
type MonitoringReport struct {
	GeneratedAt time.Time         `json:"generated_at"`
	Period      time.Duration     `json:"period"`
	TotalPods   int               `json:"total_pods"`
	ActivePods  int               `json:"active_pods"`
	PodStatuses []*types.PodStatus `json:"pod_statuses"`
	PodStats    []*PodStats       `json:"pod_stats"`
}
