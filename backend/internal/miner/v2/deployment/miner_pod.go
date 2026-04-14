// Package deployment provides Miner Pod management for CLIPROXY mode
package deployment

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
)

// CLIPROXYPodManager manages miner pods for CLIPROXY mode
type CLIPROXYPodManager struct {
	client    kubernetes.Interface
	namespace string
	bifrostURL string
}

// MinerPodConfig represents miner pod configuration
type MinerPodConfig struct {
	MinerID     string            `json:"miner_id"`
	UserID      string            `json:"user_id"`
	Mode        string            `json:"mode"` // cliproxy
	Providers   []ProviderConfig  `json:"providers"`
	BifrostURL  string            `json:"bifrost_url"`
	Resources   PodResources      `json:"resources"`
	AutoScale   bool              `json:"auto_scale"`
	MinReplicas int32             `json:"min_replicas"`
	MaxReplicas int32             `json:"max_replicas"`
}

// ProviderConfig represents AI provider configuration
type ProviderConfig struct {
	Name      string   `json:"name"`       // openai, claude, gemini
	Enabled   bool     `json:"enabled"`
	Models    []string `json:"models"`
	APIKey    string   `json:"api_key"`    // encrypted
	BaseURL   string   `json:"base_url"`
	RateLimit int      `json:"rate_limit"` // requests per minute
}

// PodResources represents pod resource requirements
type PodResources struct {
	CPURequest    string `json:"cpu_request"`
	CPULimit      string `json:"cpu_limit"`
	MemoryRequest string `json:"memory_request"`
	MemoryLimit   string `json:"memory_limit"`
}

// NewCLIPROXYPodManager creates a new CLIPROXY pod manager
func NewCLIPROXYPodManager(client kubernetes.Interface, namespace, bifrostURL string) *CLIPROXYPodManager {
	if namespace == "" {
		namespace = "gaas-miners"
	}
	if bifrostURL == "" {
		bifrostURL = "http://gaas-bifrost-gateway.gaas-platform.svc.cluster.local:8080"
	}
	return &CLIPROXYPodManager{
		client:     client,
		namespace:  namespace,
		bifrostURL: bifrostURL,
	}
}

// CreateMinerPod creates a complete miner pod with ConfigMap, Secret and Deployment
func (m *CLIPROXYPodManager) CreateMinerPod(ctx context.Context, config *MinerPodConfig) error {
	// 1. Create namespace if not exists
	if err := m.ensureNamespace(ctx); err != nil {
		return fmt.Errorf("failed to ensure namespace: %w", err)
	}

	// 2. Create ConfigMap with provider configuration
	if err := m.createConfigMap(ctx, config); err != nil {
		return fmt.Errorf("failed to create configmap: %w", err)
	}

	// 3. Create Secret with API keys
	if err := m.createSecret(ctx, config); err != nil {
		return fmt.Errorf("failed to create secret: %w", err)
	}

	// 4. Create Deployment
	if err := m.createDeployment(ctx, config); err != nil {
		return fmt.Errorf("failed to create deployment: %w", err)
	}

	// 5. Create Service
	if err := m.createService(ctx, config); err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	// 6. Create HPA if auto-scaling enabled
	if config.AutoScale {
		if err := m.createHPA(ctx, config); err != nil {
			return fmt.Errorf("failed to create hpa: %w", err)
		}
	}

	return nil
}

// ensureNamespace ensures the namespace exists
func (m *CLIPROXYPodManager) ensureNamespace(ctx context.Context) error {
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: m.namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "gaas-platform",
				"kubernetes.io/metadata.name":  m.namespace,
			},
		},
	}

	_, err := m.client.CoreV1().Namespaces().Create(ctx, ns, metav1.CreateOptions{})
	if err != nil {
		// Namespace might already exist, which is fine
		return nil
	}
	return nil
}

// createConfigMap creates ConfigMap with provider configuration
func (m *CLIPROXYPodManager) createConfigMap(ctx context.Context, config *MinerPodConfig) error {
	// Build provider config
	providersConfig := m.buildProvidersConfig(config.Providers)

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("miner-%s-config", config.MinerID),
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":      "miner-pod",
				"miner-id": config.MinerID,
				"managed-by": "gaas-platform",
			},
		},
		Data: map[string]string{
			"config.yaml": providersConfig,
		},
	}

	_, err := m.client.CoreV1().ConfigMaps(m.namespace).Create(ctx, configMap, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	return nil
}

// buildProvidersConfig builds the YAML configuration for providers
func (m *CLIPROXYPodManager) buildProvidersConfig(providers []ProviderConfig) string {
	config := fmt.Sprintf(`server:
  port: 8080
  host: "0.0.0.0"

# Bifrost AI Gateway configuration
bifrost:
  enabled: true
  url: "%s"
  timeout: 120s

# Supported AI providers
providers:
`, m.bifrostURL)

	for _, p := range providers {
		if !p.Enabled {
			continue
		}
		config += fmt.Sprintf(`  %s:
    enabled: true
    name: "%s"
    models:
`, p.Name, p.Name)
		for _, model := range p.Models {
			config += fmt.Sprintf("      - \"%s\"\n", model)
		}
		if p.RateLimit > 0 {
			config += fmt.Sprintf(`    rate_limit:
      requests_per_min: %d
`, p.RateLimit)
		}
	}

	config += `
# Routing strategy
routing:
  strategy: "weighted_score"
  weights:
    latency: 0.3
    cost: 0.2
    reliability: 0.3
    availability: 0.2

# Cache configuration
cache:
  enabled: true
  ttl: 300
  max_size: 1000

# Metrics configuration
metrics:
  enabled: true
  port: 9090
  path: "/metrics"
`
	return config
}

// createSecret creates Secret with API keys
func (m *CLIPROXYPodManager) createSecret(ctx context.Context, config *MinerPodConfig) error {
	stringData := make(map[string]string)

	// Add provider API keys
	for _, p := range config.Providers {
		if p.APIKey != "" && p.Enabled {
			key := fmt.Sprintf("%s-api-key", p.Name)
			stringData[key] = p.APIKey
		}
	}

	// Add Bifrost API key (generated)
	stringData["bifrost-api-key"] = m.generateBifrostKey(config.MinerID)

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("miner-%s-credentials", config.MinerID),
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":      "miner-pod",
				"miner-id": config.MinerID,
				"managed-by": "gaas-platform",
			},
		},
		Type:       corev1.SecretTypeOpaque,
		StringData: stringData,
	}

	_, err := m.client.CoreV1().Secrets(m.namespace).Create(ctx, secret, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	return nil
}

// createDeployment creates the miner pod deployment
func (m *CLIPROXYPodManager) createDeployment(ctx context.Context, config *MinerPodConfig) error {
	replicas := int32(1)
	if config.MinReplicas > 0 {
		replicas = config.MinReplicas
	}

	labels := map[string]string{
		"app":       "miner-pod",
		"miner-id":  config.MinerID,
		"user-id":   config.UserID,
		"mode":      config.Mode,
		"managed-by": "gaas-platform",
	}

	// Set default resources
	cpuRequest := "100m"
	cpuLimit := "500m"
	memRequest := "128Mi"
	memLimit := "512Mi"

	if config.Resources.CPURequest != "" {
		cpuRequest = config.Resources.CPURequest
	}
	if config.Resources.CPULimit != "" {
		cpuLimit = config.Resources.CPULimit
	}
	if config.Resources.MemoryRequest != "" {
		memRequest = config.Resources.MemoryRequest
	}
	if config.Resources.MemoryLimit != "" {
		memLimit = config.Resources.MemoryLimit
	}

	// Build environment variables
	envVars := []corev1.EnvVar{
		{
			Name:  "POD_ID",
			Value: fmt.Sprintf("miner-pod-%s", config.MinerID),
		},
		{
			Name:  "MINER_ID",
			Value: config.MinerID,
		},
		{
			Name:  "MINER_TYPE",
			Value: config.Mode,
		},
		{
			Name:  "CONCURRENCY",
			Value: "10",
		},
		{
			Name:  "BIFROST_GATEWAY_URL",
			Value: m.bifrostURL,
		},
		{
			Name: "BIFROST_API_KEY",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: fmt.Sprintf("miner-%s-credentials", config.MinerID),
					},
					Key: "bifrost-api-key",
				},
			},
		},
	}

	// Add provider API keys as env vars
	for _, p := range config.Providers {
		if p.APIKey != "" && p.Enabled {
			envName := fmt.Sprintf("%s_API_KEY", strings.ToUpper(p.Name))
			envVars = append(envVars, corev1.EnvVar{
				Name: envName,
				ValueFrom: &corev1.EnvVarSource{
					SecretKeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: fmt.Sprintf("miner-%s-credentials", config.MinerID),
						},
						Key: fmt.Sprintf("%s-api-key", p.Name),
					},
				},
			})
		}
	}

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("miner-pod-%s", config.MinerID),
			Namespace: m.namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app":      "miner-pod",
					"miner-id": config.MinerID,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
					Annotations: map[string]string{
						"prometheus.io/scrape": "true",
						"prometheus.io/port":   "8080",
						"prometheus.io/path":   "/metrics",
					},
				},
				Spec: corev1.PodSpec{
					ServiceAccountName: "gaas-miner-pod",
					Containers: []corev1.Container{
						{
							Name:  "miner-proxy",
							Image: "registry.aizcspace.com/gaas/cliproxy:latest",
							Ports: []corev1.ContainerPort{
								{
									Name:          "http",
									ContainerPort: 8080,
									Protocol:      corev1.ProtocolTCP,
								},
								{
									Name:          "metrics",
									ContainerPort: 9090,
									Protocol:      corev1.ProtocolTCP,
								},
							},
							Env: envVars,
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse(cpuRequest),
									corev1.ResourceMemory: resource.MustParse(memRequest),
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse(cpuLimit),
									corev1.ResourceMemory: resource.MustParse(memLimit),
								},
							},
							LivenessProbe: &corev1.Probe{
								ProbeHandler: corev1.ProbeHandler{
									HTTPGet: &corev1.HTTPGetAction{
										Path: "/health",
										Port: intstr.FromInt(8080),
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
										Port: intstr.FromInt(8080),
									},
								},
								InitialDelaySeconds: 5,
								PeriodSeconds:       5,
								TimeoutSeconds:      3,
								FailureThreshold:    3,
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "config",
									MountPath: "/etc/miner",
									ReadOnly:  true,
								},
								{
									Name:      "tmp",
									MountPath: "/tmp",
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "config",
							VolumeSource: corev1.VolumeSource{
								ConfigMap: &corev1.ConfigMapVolumeSource{
									LocalObjectReference: corev1.LocalObjectReference{
										Name: fmt.Sprintf("miner-%s-config", config.MinerID),
									},
								},
							},
						},
						{
							Name: "tmp",
							VolumeSource: corev1.VolumeSource{
								EmptyDir: &corev1.EmptyDirVolumeSource{},
							},
						},
					},
				},
			},
		},
	}

	_, err := m.client.AppsV1().Deployments(m.namespace).Create(ctx, deployment, metav1.CreateOptions{})
	return err
}

// createService creates the service for the miner pod
func (m *CLIPROXYPodManager) createService(ctx context.Context, config *MinerPodConfig) error {
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("miner-pod-%s-service", config.MinerID),
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":      "miner-pod",
				"miner-id": config.MinerID,
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app":      "miner-pod",
				"miner-id": config.MinerID,
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Port:       80,
					TargetPort: intstr.FromInt(8080),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       "metrics",
					Port:       9090,
					TargetPort: intstr.FromInt(9090),
					Protocol:   corev1.ProtocolTCP,
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}

	_, err := m.client.CoreV1().Services(m.namespace).Create(ctx, service, metav1.CreateOptions{})
	return err
}

// createHPA creates HorizontalPodAutoscaler for auto-scaling
func (m *CLIPROXYPodManager) createHPA(ctx context.Context, config *MinerPodConfig) error {
	minReplicas := config.MinReplicas
	maxReplicas := config.MaxReplicas

	if minReplicas == 0 {
		minReplicas = 1
	}
	if maxReplicas == 0 {
		maxReplicas = 5
	}

	hpa := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("miner-pod-%s-hpa", config.MinerID),
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":      "miner-pod",
				"miner-id": config.MinerID,
			},
		},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       fmt.Sprintf("miner-pod-%s", config.MinerID),
			},
			MinReplicas: &minReplicas,
			MaxReplicas: maxReplicas,
			Metrics: []autoscalingv2.MetricSpec{
				{
					Type: autoscalingv2.ResourceMetricSourceType,
					Resource: &autoscalingv2.ResourceMetricSource{
						Name: corev1.ResourceCPU,
						Target: autoscalingv2.MetricTarget{
							Type:               autoscalingv2.UtilizationMetricType,
							AverageUtilization: int32Ptr(70),
						},
					},
				},
				{
					Type: autoscalingv2.ResourceMetricSourceType,
					Resource: &autoscalingv2.ResourceMetricSource{
						Name: corev1.ResourceMemory,
						Target: autoscalingv2.MetricTarget{
							Type:               autoscalingv2.UtilizationMetricType,
							AverageUtilization: int32Ptr(80),
						},
					},
				},
			},
		},
	}

	_, err := m.client.AutoscalingV2().HorizontalPodAutoscalers(m.namespace).Create(ctx, hpa, metav1.CreateOptions{})
	return err
}

// DeleteMinerPod deletes a miner pod and all associated resources
func (m *CLIPROXYPodManager) DeleteMinerPod(ctx context.Context, minerID string) error {
	// Delete HPA
	m.client.AutoscalingV2().HorizontalPodAutoscalers(m.namespace).Delete(ctx, fmt.Sprintf("miner-pod-%s-hpa", minerID), metav1.DeleteOptions{})

	// Delete Service
	m.client.CoreV1().Services(m.namespace).Delete(ctx, fmt.Sprintf("miner-pod-%s-service", minerID), metav1.DeleteOptions{})

	// Delete Deployment
	m.client.AppsV1().Deployments(m.namespace).Delete(ctx, fmt.Sprintf("miner-pod-%s", minerID), metav1.DeleteOptions{})

	// Delete Secret
	m.client.CoreV1().Secrets(m.namespace).Delete(ctx, fmt.Sprintf("miner-%s-credentials", minerID), metav1.DeleteOptions{})

	// Delete ConfigMap
	m.client.CoreV1().ConfigMaps(m.namespace).Delete(ctx, fmt.Sprintf("miner-%s-config", minerID), metav1.DeleteOptions{})

	return nil
}

// GetMinerPodStatus returns the status of a miner pod
func (m *CLIPROXYPodManager) GetMinerPodStatus(ctx context.Context, minerID string) (*MinerPodStatus, error) {
	deployment, err := m.client.AppsV1().Deployments(m.namespace).Get(ctx, fmt.Sprintf("miner-pod-%s", minerID), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	// Get pod status
	pods, err := m.client.CoreV1().Pods(m.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("miner-id=%s", minerID),
	})
	if err != nil {
		return nil, err
	}

	status := &MinerPodStatus{
		MinerID:       minerID,
		Replicas:      *deployment.Spec.Replicas,
		ReadyReplicas: deployment.Status.ReadyReplicas,
	}

	if len(pods.Items) > 0 {
		status.PodStatus = string(pods.Items[0].Status.Phase)
		if len(pods.Items[0].Status.ContainerStatuses) > 0 {
			status.ContainerReady = pods.Items[0].Status.ContainerStatuses[0].Ready
		}
	}

	return status, nil
}

// MinerPodStatus represents the status of a miner pod
type MinerPodStatus struct {
	MinerID        string `json:"miner_id"`
	Replicas       int32  `json:"replicas"`
	ReadyReplicas  int32  `json:"ready_replicas"`
	PodStatus      string `json:"pod_status"`
	ContainerReady bool   `json:"container_ready"`
}

// ListMinerPods lists all miner pods in the namespace
func (m *CLIPROXYPodManager) ListMinerPods(ctx context.Context) ([]*MinerPodStatus, error) {
	deployments, err := m.client.AppsV1().Deployments(m.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: "app=miner-pod",
	})
	if err != nil {
		return nil, err
	}

	statuses := make([]*MinerPodStatus, 0, len(deployments.Items))
	for _, dep := range deployments.Items {
		minerID := dep.Labels["miner-id"]
		if minerID == "" {
			continue
		}

		status, err := m.GetMinerPodStatus(ctx, minerID)
		if err != nil {
			continue
		}
		statuses = append(statuses, status)
	}

	return statuses, nil
}

// ScaleMinerPod scales a miner pod deployment to the specified number of replicas
func (m *CLIPROXYPodManager) ScaleMinerPod(ctx context.Context, minerID string, replicas int32) error {
	deployment, err := m.client.AppsV1().Deployments(m.namespace).Get(ctx, fmt.Sprintf("miner-pod-%s", minerID), metav1.GetOptions{})
	if err != nil {
		return err
	}

	deployment.Spec.Replicas = &replicas
	_, err = m.client.AppsV1().Deployments(m.namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	return err
}

// generateBifrostKey generates a unique Bifrost API key for the miner
func (m *CLIPROXYPodManager) generateBifrostKey(minerID string) string {
	data := fmt.Sprintf("%s:%s:%d", minerID, m.bifrostURL, time.Now().Unix())
	hash := sha256.Sum256([]byte(data))
	return base64.URLEncoding.EncodeToString(hash[:])[:32]
}

func int32Ptr(i int32) *int32 {
	return &i
}
