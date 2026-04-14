// Package deployment provides Harvester client for VM management
package deployment

import (
	"context"
	"fmt"
	"log/slog"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// DefaultHarvesterClient implements HarvesterClient interface using Kubernetes APIs.
// Harvester is a K8s-native virtualization platform, so VMs are managed as
// Deployments/Pods with start/stop semantics via replica scaling.
type DefaultHarvesterClient struct {
	client    kubernetes.Interface
	namespace string
	logger    *slog.Logger
}

// NewHarvesterClient creates a new Harvester client from an existing Kubernetes client.
func NewHarvesterClient(client kubernetes.Interface, namespace string, logger *slog.Logger) *DefaultHarvesterClient {
	if namespace == "" {
		namespace = "miner-vms"
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &DefaultHarvesterClient{
		client:    client,
		namespace: namespace,
		logger:    logger,
	}
}

// NewHarvesterClientFromConfig creates a new Harvester client from kubeconfig.
// It tries in-cluster config first, then falls back to the provided kubeconfig path.
func NewHarvesterClientFromConfig(kubeconfigPath, namespace string, logger *slog.Logger) (*DefaultHarvesterClient, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
		if kubeconfigPath != "" {
			loadingRules.ExplicitPath = kubeconfigPath
		}
		configOverrides := &clientcmd.ConfigOverrides{}
		kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			loadingRules,
			configOverrides,
		)
		config, err = kubeConfig.ClientConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to load kubeconfig: %w", err)
		}
	}

	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	return NewHarvesterClient(client, namespace, logger), nil
}

// CreateVM creates a new VM in Harvester as a Kubernetes Deployment.
func (c *DefaultHarvesterClient) CreateVM(ctx context.Context, vm *VirtualMachine) error {
	if c.client == nil {
		c.assignMockIP(vm)
		return nil
	}

	replicas := int32(1)
	labels := map[string]string{
		"app":      "harvester-vm",
		"vm-id":    vm.ID,
		"miner-id": vm.MinerID,
		"mode":     string(vm.Mode),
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
					"app":   "harvester-vm",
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
							Name:  "vm",
							Image: c.getVMImage(vm),
							Resources: corev1.ResourceRequirements{
								Requests: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", vm.CPU)),
									corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dGi", vm.MemoryGB)),
								},
								Limits: corev1.ResourceList{
									corev1.ResourceCPU:    resource.MustParse(fmt.Sprintf("%d", vm.CPU)),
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
		gpuResource := corev1.ResourceName("nvidia.com/gpu")
		deployment.Spec.Template.Spec.Containers[0].Resources.Limits[gpuResource] =
			resource.MustParse(fmt.Sprintf("%d", vm.GPU))
		deployment.Spec.Template.Spec.Containers[0].Resources.Requests[gpuResource] =
			resource.MustParse(fmt.Sprintf("%d", vm.GPU))
		deployment.Spec.Template.Spec.NodeSelector = map[string]string{
			"nvidia.com/gpu.present": "true",
		}
	}

	_, err := c.client.AppsV1().Deployments(c.namespace).Create(ctx, deployment, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create harvester vm deployment: %w", err)
	}

	// Create Service for the VM
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vm.ID,
			Namespace: c.namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app":   "harvester-vm",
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
		return fmt.Errorf("failed to create harvester vm service: %w", err)
	}

	c.logger.Info("Harvester VM created", "vm_id", vm.ID, "namespace", c.namespace)
	return nil
}

// assignMockIP assigns a mock IP address for testing when no K8s client is available.
func (c *DefaultHarvesterClient) assignMockIP(vm *VirtualMachine) {
	// Generate a deterministic mock IP based on VM ID
	sum := 0
	for i, ch := range vm.ID {
		sum += int(ch) * (i + 1)
	}
	vm.IPAddress = fmt.Sprintf("10.0.%d.%d", (sum/256)%256, sum%256)
}

// DeleteVM deletes a VM from Harvester.
func (c *DefaultHarvesterClient) DeleteVM(ctx context.Context, vmID string) error {
	if c.client == nil {
		return nil
	}

	// Delete Service first
	err := c.client.CoreV1().Services(c.namespace).Delete(ctx, vmID, metav1.DeleteOptions{})
	if err != nil {
		c.logger.Warn("failed to delete service", "vm_id", vmID, "error", err)
	}

	// Delete Deployment
	err = c.client.AppsV1().Deployments(c.namespace).Delete(ctx, vmID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete harvester vm deployment: %w", err)
	}

	c.logger.Info("Harvester VM deleted", "vm_id", vmID, "namespace", c.namespace)
	return nil
}

// StartVM starts a stopped VM by scaling the Deployment to 1 replica.
func (c *DefaultHarvesterClient) StartVM(ctx context.Context, vmID string) error {
	if c.client == nil {
		return nil
	}

	deployment, err := c.client.AppsV1().Deployments(c.namespace).Get(ctx, vmID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get harvester vm deployment: %w", err)
	}

	replicas := int32(1)
	deployment.Spec.Replicas = &replicas
	_, err = c.client.AppsV1().Deployments(c.namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to start harvester vm: %w", err)
	}

	c.logger.Info("Harvester VM started", "vm_id", vmID)
	return nil
}

// StopVM stops a running VM by scaling the Deployment to 0 replicas.
func (c *DefaultHarvesterClient) StopVM(ctx context.Context, vmID string) error {
	if c.client == nil {
		return nil
	}

	deployment, err := c.client.AppsV1().Deployments(c.namespace).Get(ctx, vmID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get harvester vm deployment: %w", err)
	}

	replicas := int32(0)
	deployment.Spec.Replicas = &replicas
	_, err = c.client.AppsV1().Deployments(c.namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to stop harvester vm: %w", err)
	}

	c.logger.Info("Harvester VM stopped", "vm_id", vmID)
	return nil
}

// GetVMStatus gets the status of a VM from its Deployment and Pods.
func (c *DefaultHarvesterClient) GetVMStatus(ctx context.Context, vmID string) (string, error) {
	if c.client == nil {
		return "Running", nil
	}

	deployment, err := c.client.AppsV1().Deployments(c.namespace).Get(ctx, vmID, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to get harvester vm deployment: %w", err)
	}

	// If replicas is 0, the VM is stopped
	if deployment.Spec.Replicas != nil && *deployment.Spec.Replicas == 0 {
		return "Stopped", nil
	}

	// Check available replicas
	if deployment.Status.AvailableReplicas > 0 {
		return "Running", nil
	}

	// If replicas > 0 but no available replicas, check pod status
	pods, err := c.client.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("vm-id=%s", vmID),
	})
	if err != nil {
		return "", fmt.Errorf("failed to list pods for vm: %w", err)
	}

	if len(pods.Items) == 0 {
		return "Pending", nil
	}

	switch pods.Items[0].Status.Phase {
	case corev1.PodRunning:
		return "Running", nil
	case corev1.PodPending:
		return "Pending", nil
	case corev1.PodSucceeded, corev1.PodFailed:
		return "Stopped", nil
	default:
		return "Pending", nil
	}
}

// getVMImage returns the appropriate VM image based on configuration.
func (c *DefaultHarvesterClient) getVMImage(vm *VirtualMachine) string {
	if vm.GPU > 0 {
		return "gaas/harvester-vm-gpu:latest"
	}
	return "gaas/harvester-vm:latest"
}

// Ensure DefaultHarvesterClient implements HarvesterClient interface
var _ HarvesterClient = (*DefaultHarvesterClient)(nil)
