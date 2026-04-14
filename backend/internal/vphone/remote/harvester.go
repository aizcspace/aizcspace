// Package remote provides Harvester integration for virtual phones
package remote

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	autoscalingv1 "k8s.io/api/autoscaling/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// HarvesterClient defines Harvester client interface
type HarvesterClient interface {
	// VM management
	CreateVM(ctx context.Context, spec VMSpec) (*VM, error)
	DeleteVM(ctx context.Context, vmID string) error
	GetVM(ctx context.Context, vmID string) (*VM, error)
	ListVMs(ctx context.Context, namespace string) ([]*VM, error)
	StartVM(ctx context.Context, vmID string) error
	StopVM(ctx context.Context, vmID string) error
	RestartVM(ctx context.Context, vmID string) error

	// Resource management
	GetResourceQuota(ctx context.Context, namespace string) (*ResourceQuota, error)
	UpdateResourceQuota(ctx context.Context, namespace string, quota *ResourceQuota) error

	// Auto-scaling
	EnableAutoScaling(ctx context.Context, namespace string, config AutoScalingConfig) error
	DisableAutoScaling(ctx context.Context, namespace string) error
	GetAutoScalingStatus(ctx context.Context, namespace string) (*AutoScalingStatus, error)
}

// VMSpec represents VM specification
type VMSpec struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	CPU         int               `json:"cpu"`
	Memory      int               `json:"memory"`  // MB
	Storage     int               `json:"storage"` // GB
	Image       string            `json:"image"`
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

// VM represents a virtual machine
type VM struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Status    VMStatus          `json:"status"`
	CPU       int               `json:"cpu"`
	Memory    int               `json:"memory"`
	Storage   int               `json:"storage"`
	Image     string            `json:"image"`
	IP        string            `json:"ip,omitempty"`
	NodeName  string            `json:"node_name,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// VMStatus represents VM status
type VMStatus string

const (
	VMStatusPending     VMStatus = "Pending"
	VMStatusRunning     VMStatus = "Running"
	VMStatusStopped     VMStatus = "Stopped"
	VMStatusTerminating VMStatus = "Terminating"
	VMStatusError       VMStatus = "Error"
)

// ResourceQuota represents resource quota
type ResourceQuota struct {
	CPU         int `json:"cpu"`
	Memory      int `json:"memory"`  // MB
	Storage     int `json:"storage"` // GB
	VMCount     int `json:"vm_count"`
	UsedCPU     int `json:"used_cpu"`
	UsedMemory  int `json:"used_memory"`
	UsedStorage int `json:"used_storage"`
	UsedVMCount int `json:"used_vm_count"`
}

// AutoScalingConfig represents auto-scaling configuration
type AutoScalingConfig struct {
	Enabled           bool          `json:"enabled"`
	MinVMs            int           `json:"min_vms"`
	MaxVMs            int           `json:"max_vms"`
	TargetCPUUtil     int           `json:"target_cpu_utilization"`    // percentage
	TargetMemUtil     int           `json:"target_memory_utilization"` // percentage
	ScaleUpCooldown   time.Duration `json:"scale_up_cooldown"`
	ScaleDownCooldown time.Duration `json:"scale_down_cooldown"`
}

// AutoScalingStatus represents auto-scaling status
type AutoScalingStatus struct {
	Enabled       bool       `json:"enabled"`
	CurrentVMs    int        `json:"current_vms"`
	DesiredVMs    int        `json:"desired_vms"`
	LastScaleUp   *time.Time `json:"last_scale_up,omitempty"`
	LastScaleDown *time.Time `json:"last_scale_down,omitempty"`
}

// harvesterClient implements HarvesterClient interface
type harvesterClient struct {
	client *kubernetes.Clientset
	config *rest.Config
	logger *slog.Logger
}

// NewHarvesterClient creates a new Harvester client
func NewHarvesterClient(kubeconfigPath string, logger *slog.Logger) (HarvesterClient, error) {
	if logger == nil {
		logger = slog.Default()
	}

	// Load kubeconfig
	config, err := rest.InClusterConfig()
	if err != nil {
		// Try loading from kubeconfig file
		config, err = buildConfigFromFlags(kubeconfigPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load kubeconfig: %w", err)
		}
	}

	// Create Kubernetes client
	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes client: %w", err)
	}

	return &harvesterClient{
		client: client,
		config: config,
		logger: logger,
	}, nil
}

// buildConfigFromFlags builds config from kubeconfig file
func buildConfigFromFlags(kubeconfigPath string) (*rest.Config, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	if kubeconfigPath != "" {
		loadingRules.ExplicitPath = kubeconfigPath
	}
	configOverrides := &clientcmd.ConfigOverrides{}
	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		configOverrides,
	)
	return kubeConfig.ClientConfig()
}

// CreateVM creates a new VM
func (c *harvesterClient) CreateVM(ctx context.Context, spec VMSpec) (*VM, error) {
	// Create VM as a Pod with Android container
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:        spec.Name,
			Namespace:   spec.Namespace,
			Labels:      spec.Labels,
			Annotations: spec.Annotations,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "android",
					Image: spec.Image,
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:    *resourceQuantity(spec.CPU),
							corev1.ResourceMemory: *resourceQuantity(spec.Memory * 1024 * 1024),
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:    *resourceQuantity(spec.CPU),
							corev1.ResourceMemory: *resourceQuantity(spec.Memory * 1024 * 1024),
						},
					},
				},
			},
		},
	}

	createdPod, err := c.client.CoreV1().Pods(spec.Namespace).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create pod: %w", err)
	}

	vm := &VM{
		ID:        string(createdPod.UID),
		Name:      createdPod.Name,
		Namespace: createdPod.Namespace,
		Status:    VMStatusPending,
		CPU:       spec.CPU,
		Memory:    spec.Memory,
		Storage:   spec.Storage,
		Image:     spec.Image,
		Labels:    createdPod.Labels,
		CreatedAt: createdPod.CreationTimestamp.Time,
		UpdatedAt: time.Now(),
	}

	c.logger.Info("VM created", "vm_id", vm.ID, "name", vm.Name)

	return vm, nil
}

// DeleteVM deletes a VM
func (c *harvesterClient) DeleteVM(ctx context.Context, vmID string) error {
	// Parse namespace and name from vmID
	// Format: namespace/name
	namespace, name := parseVMID(vmID)

	err := c.client.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete pod: %w", err)
	}

	c.logger.Info("VM deleted", "vm_id", vmID)

	return nil
}

// GetVM gets a VM by ID
func (c *harvesterClient) GetVM(ctx context.Context, vmID string) (*VM, error) {
	namespace, name := parseVMID(vmID)

	pod, err := c.client.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pod: %w", err)
	}

	return c.podToVM(pod), nil
}

// ListVMs lists all VMs in a namespace
func (c *harvesterClient) ListVMs(ctx context.Context, namespace string) ([]*VM, error) {
	pods, err := c.client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: "app=android-vm",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	vms := make([]*VM, 0, len(pods.Items))
	for i := range pods.Items {
		vms = append(vms, c.podToVM(&pods.Items[i]))
	}

	return vms, nil
}

// StartVM starts a VM
func (c *harvesterClient) StartVM(ctx context.Context, vmID string) error {
	// In Kubernetes, pods are automatically started when created
	// This method can be used to scale up a deployment if using deployments
	c.logger.Info("StartVM called (no-op for pods)", "vm_id", vmID)
	return nil
}

// StopVM stops a VM
func (c *harvesterClient) StopVM(ctx context.Context, vmID string) error {
	// Delete the pod to stop the VM
	return c.DeleteVM(ctx, vmID)
}

// RestartVM restarts a VM
func (c *harvesterClient) RestartVM(ctx context.Context, vmID string) error {
	// Get current VM
	vm, err := c.GetVM(ctx, vmID)
	if err != nil {
		return err
	}

	// Delete and recreate
	if err := c.DeleteVM(ctx, vmID); err != nil {
		return err
	}

	// Wait for deletion
	time.Sleep(5 * time.Second)

	// Recreate
	_, err = c.CreateVM(ctx, VMSpec{
		Name:      vm.Name,
		Namespace: vm.Namespace,
		CPU:       vm.CPU,
		Memory:    vm.Memory,
		Storage:   vm.Storage,
		Image:     vm.Image,
		Labels:    vm.Labels,
	})

	return err
}

// GetResourceQuota gets resource quota for a namespace
func (c *harvesterClient) GetResourceQuota(ctx context.Context, namespace string) (*ResourceQuota, error) {
	quota, err := c.client.CoreV1().ResourceQuotas(namespace).Get(ctx, "vphone-quota", metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get resource quota: %w", err)
	}

	rq := &ResourceQuota{}
	if hard := quota.Spec.Hard; hard != nil {
		rq.CPU = int(hard.Cpu().MilliValue() / 1000)
		rq.Memory = int(hard.Memory().Value() / (1024 * 1024))
		rq.Storage = int(hard.Storage().Value() / (1024 * 1024 * 1024))
	}
	if used := quota.Status.Used; used != nil {
		rq.UsedCPU = int(used.Cpu().MilliValue() / 1000)
		rq.UsedMemory = int(used.Memory().Value() / (1024 * 1024))
		rq.UsedStorage = int(used.Storage().Value() / (1024 * 1024 * 1024))
	}

	return rq, nil
}

// UpdateResourceQuota updates resource quota for a namespace
func (c *harvesterClient) UpdateResourceQuota(ctx context.Context, namespace string, quota *ResourceQuota) error {
	rq := &corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "vphone-quota",
			Namespace: namespace,
		},
		Spec: corev1.ResourceQuotaSpec{
			Hard: corev1.ResourceList{
				corev1.ResourceCPU:              *resource.NewQuantity(int64(quota.CPU), resource.DecimalSI),
				corev1.ResourceMemory:           *resource.NewQuantity(int64(quota.Memory)*1024*1024, resource.BinarySI),
				corev1.ResourceStorage:          *resource.NewQuantity(int64(quota.Storage)*1024*1024*1024, resource.BinarySI),
				corev1.ResourcePods:             *resource.NewQuantity(int64(quota.VMCount), resource.DecimalSI),
			},
		},
	}

	_, err := c.client.CoreV1().ResourceQuotas(namespace).Update(ctx, rq, metav1.UpdateOptions{})
	if err != nil {
		// Try create if not exists
		_, createErr := c.client.CoreV1().ResourceQuotas(namespace).Create(ctx, rq, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to update resource quota: %w", err)
		}
	}

	c.logger.Info("ResourceQuota updated", "namespace", namespace)
	return nil
}

// EnableAutoScaling enables auto-scaling for a namespace using HPA
func (c *harvesterClient) EnableAutoScaling(ctx context.Context, namespace string, config AutoScalingConfig) error {
	hpa := &autoscalingv1.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "vphone-autoscaler",
			Namespace: namespace,
		},
		Spec: autoscalingv1.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv1.CrossVersionObjectReference{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       "vphone-android",
			},
			MinReplicas:                    int32Ptr(int32(config.MinVMs)),
			MaxReplicas:                    int32(config.MaxVMs),
			TargetCPUUtilizationPercentage: int32Ptr(int32(config.TargetCPUUtil)),
		},
	}

	_, err := c.client.AutoscalingV1().HorizontalPodAutoscalers(namespace).Update(ctx, hpa, metav1.UpdateOptions{})
	if err != nil {
		_, createErr := c.client.AutoscalingV1().HorizontalPodAutoscalers(namespace).Create(ctx, hpa, metav1.CreateOptions{})
		if createErr != nil {
			return fmt.Errorf("failed to enable auto-scaling: %w", err)
		}
	}

	c.logger.Info("Auto-scaling enabled", "namespace", namespace)
	return nil
}

// DisableAutoScaling disables auto-scaling for a namespace
func (c *harvesterClient) DisableAutoScaling(ctx context.Context, namespace string) error {
	err := c.client.AutoscalingV1().HorizontalPodAutoscalers(namespace).Delete(ctx, "vphone-autoscaler", metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to disable auto-scaling: %w", err)
	}
	c.logger.Info("Auto-scaling disabled", "namespace", namespace)
	return nil
}

// GetAutoScalingStatus gets auto-scaling status for a namespace
func (c *harvesterClient) GetAutoScalingStatus(ctx context.Context, namespace string) (*AutoScalingStatus, error) {
	hpa, err := c.client.AutoscalingV1().HorizontalPodAutoscalers(namespace).Get(ctx, "vphone-autoscaler", metav1.GetOptions{})
	if err != nil {
		return &AutoScalingStatus{
			Enabled:    false,
			CurrentVMs: 0,
			DesiredVMs: 0,
		}, nil
	}

	status := &AutoScalingStatus{
		Enabled:    hpa != nil,
		CurrentVMs: int(hpa.Status.CurrentReplicas),
		DesiredVMs: int(hpa.Status.DesiredReplicas),
	}

	if hpa.Status.LastScaleTime != nil {
		t := hpa.Status.LastScaleTime.Time
		status.LastScaleUp = &t
	}

	return status, nil
}

func int32Ptr(v int32) *int32 {
	return &v
}

// podToVM converts a Pod to VM
func (c *harvesterClient) podToVM(pod *corev1.Pod) *VM {
	vm := &VM{
		ID:        string(pod.UID),
		Name:      pod.Name,
		Namespace: pod.Namespace,
		Labels:    pod.Labels,
		CreatedAt: pod.CreationTimestamp.Time,
		UpdatedAt: time.Now(),
	}

	// Map pod status to VM status
	switch pod.Status.Phase {
	case corev1.PodPending:
		vm.Status = VMStatusPending
	case corev1.PodRunning:
		vm.Status = VMStatusRunning
	case corev1.PodSucceeded, corev1.PodFailed:
		vm.Status = VMStatusStopped
	default:
		vm.Status = VMStatusPending
	}

	// Get IP
	if pod.Status.PodIP != "" {
		vm.IP = pod.Status.PodIP
	}

	// Get node name
	if pod.Spec.NodeName != "" {
		vm.NodeName = pod.Spec.NodeName
	}

	// Get resources from first container
	if len(pod.Spec.Containers) > 0 {
		container := pod.Spec.Containers[0]
		if limits := container.Resources.Limits; limits != nil {
			vm.CPU = int(limits.Cpu().MilliValue() / 1000)
			vm.Memory = int(limits.Memory().Value() / (1024 * 1024))
		}
		vm.Image = container.Image
	}

	return vm
}

// Helper functions

func parseVMID(vmID string) (namespace, name string) {
	parts := strings.SplitN(vmID, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "default", vmID
}

func resourceQuantity(value int) *resource.Quantity {
	q := resource.NewQuantity(int64(value), resource.BinarySI)
	return q
}
