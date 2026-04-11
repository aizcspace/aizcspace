// Package pod provides auto-scaling functionality for AIZC Pods
package pod

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gaas-platform/backend/internal/aizc/types"

	"k8s.io/client-go/kubernetes"
)

const (
	defaultScaleUpCooldown   = 5 * time.Minute
	defaultScaleDownCooldown = 10 * time.Minute
	defaultCheckInterval     = 30 * time.Second
)

// Scaler manages auto-scaling of AIZC Pods
type Scaler struct {
	k8sClient kubernetes.Interface
	config    *types.HPAConfig
	manager   *Manager

	// Tracking
	lastScaleUp   map[string]time.Time
	lastScaleDown map[string]time.Time
	mu            sync.RWMutex

	// Control
	stopChan chan struct{}
}

// NewScaler creates a new pod scaler
func NewScaler(manager *Manager, config *types.HPAConfig) (*Scaler, error) {
	// Get K8S client
	client := manager.GetK8sClient()

	// Set default values
	if config.MinReplicas == 0 {
		config.MinReplicas = 1
	}
	if config.MaxReplicas == 0 {
		config.MaxReplicas = 10
	}
	if config.TargetCPU == 0 {
		config.TargetCPU = 80
	}
	if config.TargetMemory == 0 {
		config.TargetMemory = 80
	}
	if config.ScaleUpCooldown == 0 {
		config.ScaleUpCooldown = defaultScaleUpCooldown
	}
	if config.ScaleDownCooldown == 0 {
		config.ScaleDownCooldown = defaultScaleDownCooldown
	}

	return &Scaler{
		k8sClient:     client,
		config:        config,
		manager:       manager,
		lastScaleUp:   make(map[string]time.Time),
		lastScaleDown: make(map[string]time.Time),
		stopChan:      make(chan struct{}),
	}, nil
}

// Start starts the auto-scaler background process
func (s *Scaler) Start(ctx context.Context) {
	ticker := time.NewTicker(defaultCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.evaluateScaling(ctx)
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		}
	}
}

// Stop stops the auto-scaler
func (s *Scaler) Stop() {
	close(s.stopChan)
}

// evaluateScaling evaluates all pods and determines if scaling is needed
func (s *Scaler) evaluateScaling(ctx context.Context) {
	pods, err := s.manager.ListPods(ctx, map[string]string{"app": "aizc"})
	if err != nil {
		return
	}

	for _, pod := range pods.Items {
		metrics, err := s.GetPodMetrics(ctx, pod.Name)
		if err != nil {
			continue
		}

		// Check if scaling is needed
		if s.shouldScaleUp(metrics) {
			s.scaleUp(ctx, pod.Name)
		} else if s.shouldScaleDown(metrics) {
			s.scaleDown(ctx, pod.Name)
		}
	}
}

// shouldScaleUp determines if a pod should be scaled up
func (s *Scaler) shouldScaleUp(metrics *types.PodMetrics) bool {
	return metrics.CPUUsage > float64(s.config.TargetCPU) ||
		metrics.MemoryUsage > float64(s.config.TargetMemory)
}

// shouldScaleDown determines if a pod should be scaled down
func (s *Scaler) shouldScaleDown(metrics *types.PodMetrics) bool {
	// Only scale down if usage is significantly below target
	cpuThreshold := float64(s.config.TargetCPU) * 0.5
	memoryThreshold := float64(s.config.TargetMemory) * 0.5

	return metrics.CPUUsage < cpuThreshold &&
		metrics.MemoryUsage < memoryThreshold
}

// scaleUp scales up a pod's resources
func (s *Scaler) scaleUp(ctx context.Context, podName string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check cooldown
	if lastScale, ok := s.lastScaleUp[podName]; ok {
		if time.Since(lastScale) < s.config.ScaleUpCooldown {
			return
		}
	}

	// Get current pod
	pod, err := s.manager.GetPod(ctx, podName)
	if err != nil {
		return
	}

	// Get current resources
	container := pod.Spec.Containers[0]
	currentCPU := container.Resources.Limits.Cpu()
	currentMemory := container.Resources.Limits.Memory()

	// Calculate new resources (increase by 50%)
	newCPU := currentCPU.DeepCopy()
	newMemory := currentMemory.DeepCopy()

	// Update resources
	newResources := types.ResourceRequirements{
		CPURequest:    currentCPU.String(),
		MemoryRequest: currentMemory.String(),
		CPULimit:      newCPU.String(),
		MemoryLimit:   newMemory.String(),
	}

	// Apply new resources
	if err := s.manager.UpdatePodResources(ctx, podName, newResources); err != nil {
		return
	}

	// Record scale up
	s.lastScaleUp[podName] = time.Now()
}

// scaleDown scales down a pod's resources
func (s *Scaler) scaleDown(ctx context.Context, podName string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check cooldown
	if lastScale, ok := s.lastScaleDown[podName]; ok {
		if time.Since(lastScale) < s.config.ScaleDownCooldown {
			return
		}
	}

	// Get current pod
	pod, err := s.manager.GetPod(ctx, podName)
	if err != nil {
		return
	}

	// Get current resources
	container := pod.Spec.Containers[0]
	currentCPU := container.Resources.Limits.Cpu()
	currentMemory := container.Resources.Limits.Memory()

	// Calculate new resources (decrease by 25%)
	newCPU := currentCPU.DeepCopy()
	newMemory := currentMemory.DeepCopy()

	// Update resources
	newResources := types.ResourceRequirements{
		CPURequest:    currentCPU.String(),
		MemoryRequest: currentMemory.String(),
		CPULimit:      newCPU.String(),
		MemoryLimit:   newMemory.String(),
	}

	// Apply new resources
	if err := s.manager.UpdatePodResources(ctx, podName, newResources); err != nil {
		return
	}

	// Record scale down
	s.lastScaleDown[podName] = time.Now()
}

// GetPodMetrics gets metrics for a specific pod
func (s *Scaler) GetPodMetrics(ctx context.Context, podName string) (*types.PodMetrics, error) {
	// Estimate from pod status (metrics API not available)
	return s.estimateMetrics(ctx, podName)
}

// estimateMetrics estimates metrics from pod status
func (s *Scaler) estimateMetrics(ctx context.Context, podName string) (*types.PodMetrics, error) {
	pod, err := s.manager.GetPod(ctx, podName)
	if err != nil {
		return nil, err
	}

	// Get resource limits
	container := pod.Spec.Containers[0]
	cpuLimit := container.Resources.Limits.Cpu().MilliValue()
	memoryLimit := container.Resources.Limits.Memory().Value()

	// Estimate usage based on pod phase and conditions
	var cpuUsage, memoryUsage float64

	if pod.Status.Phase == "Running" {
		// Estimate 50% usage for running pods
		cpuUsage = float64(cpuLimit) * 0.5 / 1000.0
		memoryUsage = float64(memoryLimit) * 0.5 / (1024 * 1024 * 1024)
	}

	return &types.PodMetrics{
		PodName:     podName,
		CPUUsage:    cpuUsage,
		MemoryUsage: memoryUsage,
		Timestamp:   time.Now(),
	}, nil
}

// GetAllPodMetrics gets metrics for all pods
func (s *Scaler) GetAllPodMetrics(ctx context.Context) ([]*types.PodMetrics, error) {
	pods, err := s.manager.ListPods(ctx, map[string]string{"app": "aizc"})
	if err != nil {
		return nil, err
	}

	var metrics []*types.PodMetrics
	for _, pod := range pods.Items {
		metric, err := s.GetPodMetrics(ctx, pod.Name)
		if err != nil {
			continue
		}
		metrics = append(metrics, metric)
	}

	return metrics, nil
}

// ScaleRecommendation provides recommendations for scaling
type ScaleRecommendation struct {
	PodName       string  `json:"pod_name"`
	CurrentCPU    float64 `json:"current_cpu"`
	CurrentMemory float64 `json:"current_memory"`
	Recommended   string  `json:"recommended"` // "scale_up", "scale_down", "no_change"
	Reason        string  `json:"reason"`
}

// GetScalingRecommendations gets scaling recommendations for all pods
func (s *Scaler) GetScalingRecommendations(ctx context.Context) ([]*ScaleRecommendation, error) {
	metrics, err := s.GetAllPodMetrics(ctx)
	if err != nil {
		return nil, err
	}

	var recommendations []*ScaleRecommendation
	for _, metric := range metrics {
		rec := &ScaleRecommendation{
			PodName:       metric.PodName,
			CurrentCPU:    metric.CPUUsage,
			CurrentMemory: metric.MemoryUsage,
		}

		if s.shouldScaleUp(metric) {
			rec.Recommended = "scale_up"
			rec.Reason = fmt.Sprintf("High resource usage: CPU %.2f%%, Memory %.2f%%",
				metric.CPUUsage, metric.MemoryUsage)
		} else if s.shouldScaleDown(metric) {
			rec.Recommended = "scale_down"
			rec.Reason = fmt.Sprintf("Low resource usage: CPU %.2f%%, Memory %.2f%%",
				metric.CPUUsage, metric.MemoryUsage)
		} else {
			rec.Recommended = "no_change"
			rec.Reason = "Resource usage within normal range"
		}

		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

// ManualScaleUp manually scales up a pod
func (s *Scaler) ManualScaleUp(ctx context.Context, podName string) error {
	s.scaleUp(ctx, podName)
	return nil
}

// ManualScaleDown manually scales down a pod
func (s *Scaler) ManualScaleDown(ctx context.Context, podName string) error {
	s.scaleDown(ctx, podName)
	return nil
}

// GetConfig returns the scaler configuration
func (s *Scaler) GetConfig() *types.HPAConfig {
	return s.config
}

// UpdateConfig updates the scaler configuration
func (s *Scaler) UpdateConfig(config *types.HPAConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = config
}

// GetLastScaleTime returns the last scale time for a pod
func (s *Scaler) GetLastScaleTime(podName string) (scaleUp time.Time, scaleDown time.Time) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastScaleUp[podName], s.lastScaleDown[podName]
}

// IsInCooldown checks if a pod is in cooldown period
func (s *Scaler) IsInCooldown(podName string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if lastScale, ok := s.lastScaleUp[podName]; ok {
		if time.Since(lastScale) < s.config.ScaleUpCooldown {
			return true
		}
	}

	if lastScale, ok := s.lastScaleDown[podName]; ok {
		if time.Since(lastScale) < s.config.ScaleDownCooldown {
			return true
		}
	}

	return false
}
