// Package deployment provides miner pod deployment with proxy support
package deployment

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// MinerPodProxyConfig holds configuration for miner pod with residential IP proxy
type MinerPodProxyConfig struct {
	MinerID      string
	UserID       string
	UserName     string
	Mode         string // cliproxy, vllm, etc.

	// CLIPROXY configuration
	Providers []ProviderConfig

	// Proxy Gateway configuration
	ProxyGatewayURL string
	ProxyAPIKey     string

	// Resource configuration
	Resources PodResourcesRequest

	// Scaling
	AutoScale   bool
	MinReplicas int32
	MaxReplicas int32
}

// ProviderConfig holds AI provider configuration
type ProviderConfig struct {
	Name      string   `json:"name"`      // openai, anthropic, gemini, etc.
	Enabled   bool     `json:"enabled"`
	Models    []string `json:"models"`
	APIKey    string   `json:"api_key"`
	BaseURL   string   `json:"base_url"`
	RateLimit int      `json:"rate_limit"` // requests per minute
}

// BuildMinerPodWithProxy builds a miner pod specification with proxy configuration
func (m *VMManager) BuildMinerPodWithProxy(ctx context.Context, config *MinerPodProxyConfig) (*corev1.Pod, error) {
	podName := fmt.Sprintf("miner-%s-%s", config.MinerID[:8], generatePodSuffix())

	// Get proxy configuration
	proxyManager := NewProxyConfigManager(m.db, config.ProxyGatewayURL)
	proxyConfig, apiKey, err := proxyManager.GetProxyConfigForPod(ctx, config.MinerID, podName)
	if err != nil {
		return nil, fmt.Errorf("failed to get proxy config: %w", err)
	}

	// Build environment variables
	envVars := []corev1.EnvVar{
		{
			Name:  "MINER_ID",
			Value: config.MinerID,
		},
		{
			Name:  "USER_ID",
			Value: config.UserID,
		},
		{
			Name:  "MINER_NAME",
			Value: config.UserName,
		},
		{
			Name:  "MODE",
			Value: config.Mode,
		},
		// HTTP_PROXY environment variables for residential IP
		{
			Name:  "HTTP_PROXY",
			Value: fmt.Sprintf("http://%s:%d", proxyConfig.GatewayHost, proxyConfig.GatewayPort),
		},
		{
			Name:  "HTTPS_PROXY",
			Value: fmt.Sprintf("http://%s:%d", proxyConfig.GatewayHost, proxyConfig.GatewayPort),
		},
		{
			Name:  "http_proxy",
			Value: fmt.Sprintf("http://%s:%d", proxyConfig.GatewayHost, proxyConfig.GatewayPort),
		},
		{
			Name:  "https_proxy",
			Value: fmt.Sprintf("http://%s:%d", proxyConfig.GatewayHost, proxyConfig.GatewayPort),
		},
		{
			Name:  "MINER_API_KEY",
			Value: apiKey,
		},
		{
			Name:  "PROXY_GATEWAY_URL",
			Value: fmt.Sprintf("http://%s:%d", proxyConfig.GatewayHost, proxyConfig.GatewayPort),
		},
		{
			Name:  "BANDWIDTH_LIMIT_GB",
			Value: fmt.Sprintf("%d", proxyConfig.BandwidthLimitGB),
		},
		{
			Name:  "NO_PROXY",
			Value: "localhost,127.0.0.1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16",
		},
	}

	// Add provider configurations as environment variables
	for _, provider := range config.Providers {
		if !provider.Enabled {
			continue
		}
		envVars = append(envVars, corev1.EnvVar{
			Name:  fmt.Sprintf("%s_API_KEY", provider.Name),
			Value: provider.APIKey,
		})
		if provider.BaseURL != "" {
			envVars = append(envVars, corev1.EnvVar{
				Name:  fmt.Sprintf("%s_BASE_URL", provider.Name),
				Value: provider.BaseURL,
			})
		}
		envVars = append(envVars, corev1.EnvVar{
			Name:  fmt.Sprintf("%s_RATE_LIMIT", provider.Name),
			Value: fmt.Sprintf("%d", provider.RateLimit),
		})
	}

	// Resource configuration
	resources := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(config.Resources.CPURequest),
			corev1.ResourceMemory: resource.MustParse(config.Resources.MemoryRequest),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(config.Resources.CPULimit),
			corev1.ResourceMemory: resource.MustParse(config.Resources.MemoryLimit),
		},
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":       "miner",
				"miner-id":  config.MinerID,
				"user-id":   config.UserID,
				"mode":      config.Mode,
				"managed-by": "gaas-platform",
			},
			Annotations: map[string]string{
				"miner-config":       config.Mode,
				"proxy-enabled":      "true",
				"proxy-gateway":      config.ProxyGatewayURL,
				"bandwidth-limit-gb": fmt.Sprintf("%d", proxyConfig.BandwidthLimitGB),
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "cliproxy",
					Image: "gaas/cliproxy:latest",
					Ports: []corev1.ContainerPort{
						{
							Name:          "http",
							ContainerPort: 8080,
							Protocol:      corev1.ProtocolTCP,
						},
					},
					Env:       envVars,
					Resources: resources,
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
						InitialDelaySeconds: 10,
						PeriodSeconds:       5,
						TimeoutSeconds:      3,
						FailureThreshold:    3,
					},
				},
			},
			RestartPolicy: corev1.RestartPolicyAlways,
			DNSPolicy:     corev1.DNSClusterFirst,
		},
	}

	return pod, nil
}

// BuildMinerDeploymentWithProxy builds a deployment with auto-scaling support
func (m *VMManager) BuildMinerDeploymentWithProxy(ctx context.Context, config *MinerPodProxyConfig) (*appsv1.Deployment, error) {
	pod, err := m.BuildMinerPodWithProxy(ctx, config)
	if err != nil {
		return nil, err
	}

	replicas := int32(1)
	if config.AutoScale {
		replicas = config.MinReplicas
	}

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      pod.Name,
			Namespace: m.namespace,
			Labels:    pod.Labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app":      "miner",
					"miner-id": config.MinerID,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      pod.Labels,
					Annotations: pod.Annotations,
				},
				Spec: pod.Spec,
			},
		},
	}

	// Create HorizontalPodAutoscaler if auto-scaling enabled
	if config.AutoScale {
		hpa := &autoscalingv2.HorizontalPodAutoscaler{
			ObjectMeta: metav1.ObjectMeta{
				Name:      fmt.Sprintf("%s-hpa", pod.Name),
				Namespace: m.namespace,
			},
			Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
				ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
					APIVersion: "apps/v1",
					Kind:       "Deployment",
					Name:       deployment.Name,
				},
				MinReplicas: &config.MinReplicas,
				MaxReplicas: config.MaxReplicas,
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
				},
			},
		}

		// Store HPA reference in deployment annotations
		deployment.Annotations["hpa-name"] = hpa.Name
	}

	return deployment, nil
}

func generatePodSuffix() string {
	return fmt.Sprintf("%d", time.Now().Unix())
}

func int32Ptr(i int32) *int32 {
	return &i
}
