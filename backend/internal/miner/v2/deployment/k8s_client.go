// Package deployment provides Kubernetes client for VM management
package deployment

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// DefaultK8SClient implements K8SClient interface
type DefaultK8SClient struct {
	client    kubernetes.Interface
	namespace string
}

// NewK8SClient creates a new Kubernetes client
func NewK8SClient(namespace string) (*DefaultK8SClient, error) {
	// Try in-cluster config first
	config, err := rest.InClusterConfig()
	if err != nil {
		// Fall back to local kubeconfig for development
		// For now, return client with nil (will use mock methods)
		return &DefaultK8SClient{
			client:    nil,
			namespace: namespace,
		}, nil
	}

	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create k8s client: %w", err)
	}

	return &DefaultK8SClient{
		client:    client,
		namespace: namespace,
	}, nil
}

// CreateDeployment creates a Kubernetes Deployment for the VM
func (c *DefaultK8SClient) CreateDeployment(ctx context.Context, vm *VirtualMachine) error {
	replicas := vm.CurrentReplicas
	if replicas == 0 {
		replicas = 1
	}

	labels := map[string]string{
		"app":       "miner-vm",
		"vm-id":     vm.ID,
		"miner-id":  vm.MinerID,
		"mode":      string(vm.Mode),
	}

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vm.ID,
			Namespace: c.namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app":   "miner-vm",
					"vm-id": vm.ID,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "miner-vm",
							Image: c.getVMImage(vm),
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%dm", vm.CPU*1000)),
									corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dGi", vm.MemoryGB)),
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%dm", vm.CPU*1000)),
									corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dGi", vm.MemoryGB)),
								},
							},
							Ports: []corev1.ContainerPort{
								{
									Name:          "http",
									ContainerPort: 8080,
									Protocol:      corev1.ProtocolTCP,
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
							},
							Env: []corev1.EnvVar{
								{
									Name:  "VM_ID",
									Value: vm.ID,
								},
								{
									Name:  "MINER_ID",
									Value: vm.MinerID,
								},
								{
									Name:  "MODE",
									Value: string(vm.Mode),
								},
							},
						},
					},
				},
			},
		},
	}

	// Add GPU resources if specified
	if vm.GPU > 0 {
		gpuResource := "nvidia.com/gpu"
		deployment.Spec.Template.Spec.Containers[0].Resources.Limits[corev1.ResourceName(gpuResource)] =
			resource.MustParse(fmt.Sprintf("%d", vm.GPU))
		deployment.Spec.Template.Spec.Containers[0].Resources.Requests[corev1.ResourceName(gpuResource)] =
			resource.MustParse(fmt.Sprintf("%d", vm.GPU))

		// Add node selector for GPU nodes
		deployment.Spec.Template.Spec.NodeSelector = map[string]string{
			"nvidia.com/gpu.present": "true",
		}
	}

	_, err := c.client.AppsV1().Deployments(c.namespace).Create(ctx, deployment, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create deployment: %w", err)
	}

	// Create Service
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vm.ID,
			Namespace: c.namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app":   "miner-vm",
				"vm-id": vm.ID,
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Port:       80,
					TargetPort: intstr.FromInt(8080),
					Protocol:   corev1.ProtocolTCP,
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}

	_, err = c.client.CoreV1().Services(c.namespace).Create(ctx, service, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	return nil
}

// DeleteDeployment deletes a Kubernetes Deployment
func (c *DefaultK8SClient) DeleteDeployment(ctx context.Context, vmID string) error {
	// Delete Service first
	err := c.client.CoreV1().Services(c.namespace).Delete(ctx, vmID, metav1.DeleteOptions{})
	if err != nil {
		// Log but don't fail if service doesn't exist
		fmt.Printf("Warning: failed to delete service: %v\n", err)
	}

	// Delete Deployment
	err = c.client.AppsV1().Deployments(c.namespace).Delete(ctx, vmID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete deployment: %w", err)
	}

	return nil
}

// ScaleDeployment scales a Kubernetes Deployment
func (c *DefaultK8SClient) ScaleDeployment(ctx context.Context, vmID string, replicas int32) error {
	deployment, err := c.client.AppsV1().Deployments(c.namespace).Get(ctx, vmID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	deployment.Spec.Replicas = &replicas
	_, err = c.client.AppsV1().Deployments(c.namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to scale deployment: %w", err)
	}

	return nil
}

// GetPodStatus gets the status of a pod
func (c *DefaultK8SClient) GetPodStatus(ctx context.Context, vmID string) (string, error) {
	// Find pods with the VM label
	pods, err := c.client.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("vm-id=%s", vmID),
	})
	if err != nil {
		return "", fmt.Errorf("failed to list pods: %w", err)
	}

	if len(pods.Items) == 0 {
		return "", fmt.Errorf("no pods found for VM %s", vmID)
	}

	// Return status of the first pod
	return string(pods.Items[0].Status.Phase), nil
}

// GetPodMetrics gets resource metrics for a pod
func (c *DefaultK8SClient) GetPodMetrics(ctx context.Context, vmID string) (*PodMetrics, error) {
	// In a real implementation, this would use the metrics-server API
	// For now, return mock metrics
	return &PodMetrics{
		CPUUsage:    0.5, // 50%
		MemoryUsage: 0.4, // 40%
		GPUUsage:    0.0,
	}, nil
}

// getVMImage returns the appropriate VM image based on configuration
func (c *DefaultK8SClient) getVMImage(vm *VirtualMachine) string {
	// Use different images based on GPU requirements
	if vm.GPU > 0 {
		return "gaas/miner-vm-gpu:latest"
	}
	return "gaas/miner-vm:latest"
}

// MockK8SClient is a mock implementation for testing
type MockK8SClient struct{}

func (m *MockK8SClient) CreateDeployment(ctx context.Context, vm *VirtualMachine) error {
	fmt.Printf("[MOCK] Creating deployment for VM %s\n", vm.ID)
	return nil
}

func (m *MockK8SClient) DeleteDeployment(ctx context.Context, vmID string) error {
	fmt.Printf("[MOCK] Deleting deployment for VM %s\n", vmID)
	return nil
}

func (m *MockK8SClient) ScaleDeployment(ctx context.Context, vmID string, replicas int32) error {
	fmt.Printf("[MOCK] Scaling deployment for VM %s to %d replicas\n", vmID, replicas)
	return nil
}

func (m *MockK8SClient) GetPodStatus(ctx context.Context, vmID string) (string, error) {
	return "Running", nil
}

func (m *MockK8SClient) GetPodMetrics(ctx context.Context, vmID string) (*PodMetrics, error) {
	return &PodMetrics{
		CPUUsage:    0.45,
		MemoryUsage: 0.35,
		GPUUsage:    0.0,
	}, nil
}

// Ensure MockK8SClient implements K8SClient interface
var _ K8SClient = (*MockK8SClient)(nil)
