// Package pod provides Pod management for AIZC
package pod

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/aizc/types"
	"gaas-platform/backend/internal/common/k8s"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
)

const (
	defaultNamespace     = "gaas-aizc"
	defaultImage         = "gaas/aizc-runtime:latest"
	defaultCPURequest    = "1"
	defaultMemoryRequest = "2Gi"
	defaultCPULimit      = "4"
	defaultMemoryLimit   = "8Gi"
	defaultDomainSuffix  = "vm.aizcspace.com" // 三级域名后缀
)

// Manager manages AIZC Pod lifecycle
type Manager struct {
	k8sClient   kubernetes.Interface
	k8sManager  *k8s.Manager
	namespace   string
	domainSuffix string
	config      *ManagerConfig
}

// ManagerConfig contains configuration for the pod manager
type ManagerConfig struct {
	Namespace       string
	DefaultImage    string
	ResourceLimits  types.ResourceRequirements
	DefaultEnv      map[string]string
	DomainSuffix    string              // 三级域名后缀，如: gaas-platform.com
	GPUEnabled      bool                // 是否启用 GPU 支持
	DefaultGPUType  types.GPUType       // 默认 GPU 类型
	GPUVendor       string              // GPU 厂商 (nvidia/amd)
}

// NewManager creates a new pod manager
func NewManager() (*Manager, error) {
	mgr, err := k8s.GetManager()
	if err != nil {
		return nil, fmt.Errorf("failed to get k8s manager: %w", err)
	}

	return &Manager{
		k8sClient:    mgr.Client(),
		k8sManager:   mgr,
		namespace:    defaultNamespace,
		domainSuffix: defaultDomainSuffix,
		config:       defaultManagerConfig(),
	}, nil
}

// NewManagerWithConfig creates a new pod manager with custom configuration
func NewManagerWithConfig(config *ManagerConfig) (*Manager, error) {
	mgr, err := k8s.GetManager()
	if err != nil {
		return nil, fmt.Errorf("failed to get k8s manager: %w", err)
	}

	namespace := config.Namespace
	if namespace == "" {
		namespace = defaultNamespace
	}

	domainSuffix := config.DomainSuffix
	if domainSuffix == "" {
		domainSuffix = defaultDomainSuffix
	}

	return &Manager{
		k8sClient:    mgr.Client(),
		k8sManager:   mgr,
		namespace:    namespace,
		domainSuffix: domainSuffix,
		config:       config,
	}, nil
}

// defaultManagerConfig returns default manager configuration
func defaultManagerConfig() *ManagerConfig {
	return &ManagerConfig{
		Namespace:    defaultNamespace,
		DefaultImage: defaultImage,
		ResourceLimits: types.ResourceRequirements{
			CPURequest:    defaultCPURequest,
			MemoryRequest: defaultMemoryRequest,
			CPULimit:      defaultCPULimit,
			MemoryLimit:   defaultMemoryLimit,
		},
		DefaultEnv: map[string]string{
			"LITELLM_URL": "http://litellm-service:4000",
			"RAG_URL":     "http://rag-service:8000",
		},
		DomainSuffix: defaultDomainSuffix,
	}
}

// EnsurePodRunning ensures a user's pod is running, creating it if necessary
func (m *Manager) EnsurePodRunning(ctx context.Context, userID, workspaceID string) (*corev1.Pod, error) {
	podName := fmt.Sprintf("aizc-%s", userID)

	// Try to get existing pod
	pod, err := m.k8sClient.CoreV1().Pods(m.namespace).Get(ctx, podName, metav1.GetOptions{})
	if err == nil {
		// Pod exists, check if it's running
		if pod.Status.Phase == corev1.PodRunning {
			// Check if pod is ready
			for _, condition := range pod.Status.Conditions {
				if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
					return pod, nil
				}
			}
		}

		// Pod exists but not ready, wait for it
		return pod, m.waitForPodReady(ctx, podName)
	}

	// Pod doesn't exist, create it
	return m.CreateUserPod(ctx, userID, workspaceID)
}

// CreateUserPod creates a new AIZC pod for a user with Service and Ingress (three-level domain)
func (m *Manager) CreateUserPod(ctx context.Context, userID, workspaceID string) (*corev1.Pod, error) {
	return m.CreateUserPodWithGPU(ctx, userID, workspaceID, m.config.ResourceLimits.GPU)
}

// CreateUserPodWithGPU creates a new AIZC pod with GPU configuration
func (m *Manager) CreateUserPodWithGPU(ctx context.Context, userID, workspaceID string, gpuConfig types.GPUConfig) (*corev1.Pod, error) {
	podName := fmt.Sprintf("aizc-%s", userID)

	// Check if pod already exists
	existingPod, err := m.k8sClient.CoreV1().Pods(m.namespace).Get(ctx, podName, metav1.GetOptions{})
	if err == nil {
		return existingPod, nil
	}

	// Build environment variables
	envVars := m.buildEnvVars(userID, workspaceID)

	// Add GPU environment variables if enabled
	if gpuConfig.Enabled {
		envVars = append(envVars, corev1.EnvVar{
			Name:  "GPU_ENABLED",
			Value: "true",
		})
		envVars = append(envVars, corev1.EnvVar{
			Name:  "GPU_TYPE",
			Value: string(gpuConfig.Type),
		})
		envVars = append(envVars, corev1.EnvVar{
			Name:  "GPU_COUNT",
			Value: fmt.Sprintf("%d", gpuConfig.Count),
		})
		envVars = append(envVars, corev1.EnvVar{
			Name:  "GPU_MEMORY",
			Value: fmt.Sprintf("%d", gpuConfig.MemoryGB),
		})
	}

	// Generate three-level domain: aizc-{userID}.vm.aizcspace.com
	domain := fmt.Sprintf("aizc-%s.%s", userID, m.domainSuffix)

	// Build resource requirements
	resources := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(m.config.ResourceLimits.CPURequest),
			corev1.ResourceMemory: resource.MustParse(m.config.ResourceLimits.MemoryRequest),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(m.config.ResourceLimits.CPULimit),
			corev1.ResourceMemory: resource.MustParse(m.config.ResourceLimits.MemoryLimit),
		},
	}

	// Add GPU resources if enabled
	if gpuConfig.Enabled && gpuConfig.Count > 0 {
		gpuResourceName := corev1.ResourceName(gpuConfig.GetGPUResourceName())
		resources.Limits[gpuResourceName] = resource.MustParse(fmt.Sprintf("%d", gpuConfig.Count))
		resources.Requests[gpuResourceName] = resource.MustParse(fmt.Sprintf("%d", gpuConfig.Count))
	}

	// Build node selector for GPU
	var nodeSelector map[string]string
	if gpuConfig.Enabled && gpuConfig.Type != "" {
		nodeSelector = map[string]string{
			"gpu-type": gpuConfig.Type.GetGPUModelName(),
		}
	}

	// Build tolerations for GPU nodes
	var tolerations []corev1.Toleration
	if gpuConfig.Enabled {
		tolerations = append(tolerations, corev1.Toleration{
			Key:      "nvidia.com/gpu",
			Operator: corev1.TolerationOpExists,
			Effect:   corev1.TaintEffectNoSchedule,
		})
	}

	// Build pod specification
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":                        "aizc",
				"user":                       userID,
				"workspace":                  workspaceID,
				"gaas.io/managed-by":         "aizc-manager",
				"gaas.io/component":          "aizc-runtime",
				"gaas.io/gpu-enabled":        fmt.Sprintf("%v", gpuConfig.Enabled),
				"gaas.io/gpu-type":           string(gpuConfig.Type),
			},
			Annotations: map[string]string{
				"gaas.io/created-at": time.Now().Format(time.RFC3339),
				"gaas.io/domain":     domain,
				"gaas.io/gpu-type":   string(gpuConfig.Type),
				"gaas.io/gpu-count":  fmt.Sprintf("%d", gpuConfig.Count),
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "aizc-runtime",
					Image: m.config.DefaultImage,
					Resources: resources,
					Env: envVars,
					Ports: []corev1.ContainerPort{
						{
							Name:          "http",
							ContainerPort: 8000,
							Protocol:      corev1.ProtocolTCP,
						},
					},
					LivenessProbe: &corev1.Probe{
						ProbeHandler: corev1.ProbeHandler{
							HTTPGet: &corev1.HTTPGetAction{
								Path: "/health",
								Port: intstr.FromInt(8000),
							},
						},
						InitialDelaySeconds: 30,
						PeriodSeconds:       10,
						TimeoutSeconds:      5,
						FailureThreshold:    3,
					},
					ReadinessProbe: &corev1.Probe{
						ProbeHandler: corev1.ProbeHandler{
							HTTPGet: &corev1.HTTPGetAction{
								Path: "/ready",
								Port: intstr.FromInt(8000),
							},
						},
						InitialDelaySeconds: 10,
						PeriodSeconds:       5,
						TimeoutSeconds:      3,
						FailureThreshold:    3,
					},
				},
			},
			RestartPolicy: corev1.RestartPolicyAlways,
			NodeSelector:  nodeSelector,
			Tolerations:   tolerations,
		},
	}

	// Create all resources (Pod + Service + Ingress) with three-level domain
	createdPod, _, _, err := m.k8sManager.CreateAIZCResources(ctx, m.namespace, userID, workspaceID, domain, pod)
	if err != nil {
		return nil, fmt.Errorf("failed to create aizc resources: %w", err)
	}

	// Wait for pod to be ready
	if err := m.waitForPodReady(ctx, podName); err != nil {
		return createdPod, err
	}

	return createdPod, nil
}

// DeleteUserPod deletes a user's AIZC pod and associated resources (Service + Ingress)
func (m *Manager) DeleteUserPod(ctx context.Context, userID string) error {
	// Use k8sManager to delete all resources (Pod + Service + Ingress)
	return m.k8sManager.DeleteAIZCResources(ctx, m.namespace, userID)
}

// DeletePod deletes a pod by name
func (m *Manager) DeletePod(ctx context.Context, podName string) error {
	// Set grace period to 30 seconds
	gracePeriod := int64(30)
	deleteOptions := metav1.DeleteOptions{
		GracePeriodSeconds: &gracePeriod,
	}

	return m.k8sClient.CoreV1().Pods(m.namespace).Delete(ctx, podName, deleteOptions)
}

// GetPod gets a pod by name
func (m *Manager) GetPod(ctx context.Context, podName string) (*corev1.Pod, error) {
	return m.k8sClient.CoreV1().Pods(m.namespace).Get(ctx, podName, metav1.GetOptions{})
}

// GetUserPod gets a user's pod
func (m *Manager) GetUserPod(ctx context.Context, userID string) (*corev1.Pod, error) {
	podName := fmt.Sprintf("aizc-%s", userID)
	return m.GetPod(ctx, podName)
}

// ListPods lists all AIZC pods
func (m *Manager) ListPods(ctx context.Context, labels map[string]string) (*corev1.PodList, error) {
	listOptions := metav1.ListOptions{}
	if len(labels) > 0 {
		selector := ""
		for k, v := range labels {
			if selector != "" {
				selector += ","
			}
			selector += fmt.Sprintf("%s=%s", k, v)
		}
		listOptions.LabelSelector = selector
	}

	return m.k8sClient.CoreV1().Pods(m.namespace).List(ctx, listOptions)
}

// GetPodStatus gets the status of a pod
func (m *Manager) GetPodStatus(ctx context.Context, podName string) (*types.PodStatus, error) {
	pod, err := m.GetPod(ctx, podName)
        _ = pod // pod is fetched to verify existence before deletion
	if err != nil {
		return nil, err
	}

	return types.ToPodStatus(pod), nil
}

// GetUserPodStatus gets the status of a user's pod
func (m *Manager) GetUserPodStatus(ctx context.Context, userID string) (*types.PodStatus, error) {
	podName := fmt.Sprintf("aizc-%s", userID)
	return m.GetPodStatus(ctx, podName)
}

// IsPodRunning checks if a pod is running
func (m *Manager) IsPodRunning(ctx context.Context, podName string) bool {
	status, err := m.GetPodStatus(ctx, podName)
	if err != nil {
		return false
	}
	return status.Ready && status.Phase == types.PodPhaseRunning
}

// IsUserPodRunning checks if a user's pod is running
func (m *Manager) IsUserPodRunning(ctx context.Context, userID string) bool {
	podName := fmt.Sprintf("aizc-%s", userID)
	return m.IsPodRunning(ctx, podName)
}

// RestartPod restarts a pod by deleting and recreating it
func (m *Manager) RestartPod(ctx context.Context, userID, workspaceID string) (*corev1.Pod, error) {
	// Delete existing pod
	if err := m.DeleteUserPod(ctx, userID); err != nil {
		// Pod might not exist, that's ok
		if !isNotFoundError(err) {
			return nil, fmt.Errorf("failed to delete pod: %w", err)
		}
	}

	// Wait for pod to be deleted
	time.Sleep(2 * time.Second)

	// Create new pod
	return m.CreateUserPod(ctx, userID, workspaceID)
}

// UpdatePodResources updates the resource limits of a pod
func (m *Manager) UpdatePodResources(ctx context.Context, podName string, resources types.ResourceRequirements) error {
	// Get existing pod
	pod, err := m.GetPod(ctx, podName)
        _ = pod // pod is fetched to verify existence before deletion
	if err != nil {
		return err
	}

	// Update resources
	pod.Spec.Containers[0].Resources = corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(resources.CPURequest),
			corev1.ResourceMemory: resource.MustParse(resources.MemoryRequest),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(resources.CPULimit),
			corev1.ResourceMemory: resource.MustParse(resources.MemoryLimit),
		},
	}

	// Update pod
	_, err = m.k8sClient.CoreV1().Pods(m.namespace).Update(ctx, pod, metav1.UpdateOptions{})
	return err
}

// buildEnvVars builds environment variables for a pod
func (m *Manager) buildEnvVars(userID, workspaceID string) []corev1.EnvVar {
	envVars := []corev1.EnvVar{
		{
			Name:  "USER_ID",
			Value: userID,
		},
		{
			Name:  "WORKSPACE_ID",
			Value: workspaceID,
		},
		{
			Name:  "POD_NAME",
			Value: fmt.Sprintf("aizc-%s", userID),
		},
		{
			Name:  "NAMESPACE",
			Value: m.namespace,
		},
	}

	// Add default environment variables
	for k, v := range m.config.DefaultEnv {
		envVars = append(envVars, corev1.EnvVar{
			Name:  k,
			Value: v,
		})
	}

	return envVars
}

// waitForPodReady waits for a pod to become ready
func (m *Manager) waitForPodReady(ctx context.Context, podName string) error {
	timeout := 5 * time.Minute
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for pod %s to be ready", podName)
		case <-ticker.C:
			pod, err := m.GetPod(ctx, podName)
        _ = pod // pod is fetched to verify existence before deletion
			if err != nil {
				continue
			}

			if pod.Status.Phase == corev1.PodRunning {
				for _, condition := range pod.Status.Conditions {
					if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
						return nil
					}
				}
			}

			// Check for failed state
			if pod.Status.Phase == corev1.PodFailed {
				return fmt.Errorf("pod %s failed", podName)
			}
		}
	}
}

// isNotFoundError checks if an error is a "not found" error
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	return err.Error() == "not found" ||
		fmt.Sprintf("%T", err) == "*errors.StatusError"
}

// GetNamespace returns the namespace used by the manager
func (m *Manager) GetNamespace() string {
	return m.namespace
}

// GetK8sClient returns the Kubernetes client
func (m *Manager) GetK8sClient() kubernetes.Interface {
	return m.k8sClient
}

// GetUserDomain returns the three-level domain for a user's AIZC pod
func (m *Manager) GetUserDomain(userID string) string {
	return fmt.Sprintf("aizc-%s.%s", userID, m.domainSuffix)
}

// StopUserPod stops a user's AIZC pod by scaling to 0 replicas
func (m *Manager) StopUserPod(ctx context.Context, userID string) error {
	podName := fmt.Sprintf("aizc-%s", userID)

	// Get the pod
	pod, err := m.GetPod(ctx, podName)
        _ = pod // pod is fetched to verify existence before deletion
	if err != nil {
		return fmt.Errorf("pod not found: %w", err)
	}

	// Delete the pod (Service and Ingress remain for quick restart)
	return m.DeletePod(ctx, podName)
}

// StartUserPod starts a user's AIZC pod (recreates if not exists)
func (m *Manager) StartUserPod(ctx context.Context, userID, workspaceID string) (*corev1.Pod, error) {
	return m.EnsurePodRunning(ctx, userID, workspaceID)
}

// GetRunningUserPods returns all running AIZC pods for a user
func (m *Manager) GetRunningUserPods(ctx context.Context, userID string) (*corev1.PodList, error) {
	_ = fmt.Sprintf("app=aizc,user=%s", userID)
	return m.ListPods(ctx, map[string]string{
		"app":  "aizc",
		"user": userID,
	})
}

// ListAllUserPods returns all AIZC pods with their domains
func (m *Manager) ListAllUserPods(ctx context.Context) ([]UserPodInfo, error) {
	pods, err := m.ListPods(ctx, map[string]string{"app": "aizc"})
	if err != nil {
		return nil, err
	}

	var podInfos []UserPodInfo
	for _, pod := range pods.Items {
		userID := pod.Labels["user"]
		workspaceID := pod.Labels["workspace"]

		info := UserPodInfo{
			PodName:     pod.Name,
			UserID:      userID,
			WorkspaceID: workspaceID,
			Namespace:   pod.Namespace,
			Status:      string(pod.Status.Phase),
			Domain:      m.GetUserDomain(userID),
			CreatedAt:   pod.CreationTimestamp.Time,
		}

		// Check if ready
		for _, condition := range pod.Status.Conditions {
			if condition.Type == corev1.PodReady {
				info.Ready = condition.Status == corev1.ConditionTrue
				break
			}
		}

		podInfos = append(podInfos, info)
	}

	return podInfos, nil
}

// UserPodInfo contains information about a user's AIZC pod
type UserPodInfo struct {
	PodName     string    `json:"pod_name"`
	UserID      string    `json:"user_id"`
	WorkspaceID string    `json:"workspace_id"`
	Namespace   string    `json:"namespace"`
	Status      string    `json:"status"`
	Ready       bool      `json:"ready"`
	Domain      string    `json:"domain"`
	CreatedAt   time.Time `json:"created_at"`
}
