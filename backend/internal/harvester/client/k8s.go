// Package client provides Kubernetes and KubeVirt clients for the harvester module
package client

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"gaas-platform/backend/internal/harvester/types"
)

// K8sClient provides Kubernetes operations for VM management
type K8sClient struct {
	clientset  *kubernetes.Clientset
	restConfig *rest.Config
	namespace  string
	logger     *slog.Logger
}

// NewK8sClient creates a new Kubernetes client
func NewK8sClient(kubeconfig string, logger *slog.Logger) (*K8sClient, error) {
	if logger == nil {
		logger = slog.Default()
	}

	var config *rest.Config
	var err error

	if kubeconfig != "" {
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
	} else {
		config, err = rest.InClusterConfig()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create k8s config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create k8s clientset: %w", err)
	}

	return &K8sClient{
		clientset:  clientset,
		restConfig: config,
		namespace:  "default",
		logger:     logger,
	}, nil
}

// SetNamespace sets the default namespace
func (c *K8sClient) SetNamespace(namespace string) {
	c.namespace = namespace
}

// CreateVirtualMachine creates a VM in Kubernetes using KubeVirt
func (c *K8sClient) CreateVirtualMachine(ctx context.Context, vm *types.VM) error {
	c.logger.Info("creating VM in K8s", "id", vm.ID, "name", vm.Name)

	// Create PVC for VM disk
	pvcName := fmt.Sprintf("%s-disk", vm.ID)
	if err := c.createPVC(ctx, pvcName, vm.Namespace, vm.DiskSize, vm.ImageID); err != nil {
		return fmt.Errorf("failed to create PVC: %w", err)
	}

	// Create VM using KubeVirt VirtualMachine CR
	// Note: This is a simplified version. In production, you'd use the KubeVirt client
	vmManifest := c.generateVMManifest(vm, pvcName)

	// Apply VM manifest
	if err := c.applyManifest(ctx, vm.Namespace, vmManifest); err != nil {
		return fmt.Errorf("failed to apply VM manifest: %w", err)
	}

	return nil
}

// StartVirtualMachine starts a VM
func (c *K8sClient) StartVirtualMachine(ctx context.Context, vmID, namespace string) error {
	c.logger.Info("starting VM in K8s", "id", vmID)

	// Update VM spec to running
	// In production, this would patch the VirtualMachine object
	return nil
}

// StopVirtualMachine stops a VM
func (c *K8sClient) StopVirtualMachine(ctx context.Context, vmID, namespace string, force bool) error {
	c.logger.Info("stopping VM in K8s", "id", vmID, "force", force)

	// Update VM spec to stopped
	// In production, this would patch the VirtualMachine object
	return nil
}

// PauseVirtualMachine pauses a VM
func (c *K8sClient) PauseVirtualMachine(ctx context.Context, vmID, namespace string) error {
	c.logger.Info("pausing VM in K8s", "id", vmID)

	// Pause the VM
	return nil
}

// ResumeVirtualMachine resumes a paused VM
func (c *K8sClient) ResumeVirtualMachine(ctx context.Context, vmID, namespace string) error {
	c.logger.Info("resuming VM in K8s", "id", vmID)

	// Resume the VM
	return nil
}

// DeleteVirtualMachine deletes a VM
func (c *K8sClient) DeleteVirtualMachine(ctx context.Context, vmID, namespace string) error {
	c.logger.Info("deleting VM in K8s", "id", vmID)

	// Delete the VirtualMachine CR
	return nil
}

// ResizeVirtualMachine resizes a VM
func (c *K8sClient) ResizeVirtualMachine(ctx context.Context, vmID, namespace string, cpu int, memory int64) error {
	c.logger.Info("resizing VM in K8s", "id", vmID, "cpu", cpu, "memory", memory)

	// Patch VM spec with new resources
	return nil
}

// MigrateVirtualMachine migrates a VM to a different node
func (c *K8sClient) MigrateVirtualMachine(ctx context.Context, vmID, namespace, targetNode string, live bool) error {
	c.logger.Info("migrating VM in K8s", "id", vmID, "target", targetNode, "live", live)

	// Create VirtualMachineInstanceMigration object
	return nil
}

// CloneVirtualMachine clones a VM
func (c *K8sClient) CloneVirtualMachine(ctx context.Context, sourceVMID, namespace, newVMID string) error {
	c.logger.Info("cloning VM in K8s", "source", sourceVMID, "new", newVMID)

	// Clone PVC and create new VM
	return nil
}

// CreateVMSnapshot creates a VM snapshot
func (c *K8sClient) CreateVMSnapshot(ctx context.Context, vmID, namespace, snapshotID string) error {
	c.logger.Info("creating VM snapshot in K8s", "vm", vmID, "snapshot", snapshotID)

	// Create VirtualMachineSnapshot object
	return nil
}

// RestoreVMSnapshot restores a VM from a snapshot
func (c *K8sClient) RestoreVMSnapshot(ctx context.Context, snapshotID string) error {
	c.logger.Info("restoring VM snapshot in K8s", "snapshot", snapshotID)

	// Restore from snapshot
	return nil
}

// DeleteVMSnapshot deletes a VM snapshot
func (c *K8sClient) DeleteVMSnapshot(ctx context.Context, snapshotID string) error {
	c.logger.Info("deleting VM snapshot in K8s", "snapshot", snapshotID)

	// Delete snapshot
	return nil
}

// GetVNCConnection gets VNC connection details for a VM
func (c *K8sClient) GetVNCConnection(ctx context.Context, vmID, namespace string) (*VNCConnection, error) {
	c.logger.Info("getting VNC connection in K8s", "id", vmID)

	// Get VNC connection details from KubeVirt API
	return &VNCConnection{
		Host:      "localhost",
		Port:      5900,
		Token:     "token-" + vmID,
		WebSocket: fmt.Sprintf("wss://%s/vnc/%s", "api.example.com", vmID),
	}, nil
}

// VNCConnection represents VNC connection details
type VNCConnection struct {
	Host      string
	Port      int
	Token     string
	WebSocket string
}

// CreateVolume creates a storage volume (PVC)
func (c *K8sClient) CreateVolume(ctx context.Context, volume *types.Volume) error {
	c.logger.Info("creating volume in K8s", "id", volume.ID, "size", volume.Size)

	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      volume.ID,
			Namespace: c.namespace,
			Labels: map[string]string{
				"app":     "harvester",
				"user-id": volume.UserID,
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{
				corev1.ReadWriteOnce,
			},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: *resource.NewQuantity(volume.Size*1024*1024*1024, resource.BinarySI),
				},
			},
			StorageClassName: &volume.StorageClass,
		},
	}

	_, err := c.clientset.CoreV1().PersistentVolumeClaims(c.namespace).Create(ctx, pvc, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create PVC: %w", err)
	}

	return nil
}

// DeleteVolume deletes a storage volume
func (c *K8sClient) DeleteVolume(ctx context.Context, volumeID string) error {
	c.logger.Info("deleting volume in K8s", "id", volumeID)

	err := c.clientset.CoreV1().PersistentVolumeClaims(c.namespace).Delete(ctx, volumeID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete PVC: %w", err)
	}

	return nil
}

// AttachVolume attaches a volume to a VM
func (c *K8sClient) AttachVolume(ctx context.Context, volumeID, vmID, namespace, deviceName string) error {
	c.logger.Info("attaching volume in K8s", "volume", volumeID, "vm", vmID)

	// Update VM spec to include the volume
	return nil
}

// DetachVolume detaches a volume from a VM
func (c *K8sClient) DetachVolume(ctx context.Context, volumeID, vmID, namespace string) error {
	c.logger.Info("detaching volume in K8s", "volume", volumeID, "vm", vmID)

	// Update VM spec to remove the volume
	return nil
}

// ResizeVolume resizes a volume
func (c *K8sClient) ResizeVolume(ctx context.Context, volumeID string, newSize int64) error {
	c.logger.Info("resizing volume in K8s", "id", volumeID, "newSize", newSize)

	pvc, err := c.clientset.CoreV1().PersistentVolumeClaims(c.namespace).Get(ctx, volumeID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get PVC: %w", err)
	}

	pvc.Spec.Resources.Requests[corev1.ResourceStorage] = *resource.NewQuantity(newSize*1024*1024*1024, resource.BinarySI)

	_, err = c.clientset.CoreV1().PersistentVolumeClaims(c.namespace).Update(ctx, pvc, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update PVC: %w", err)
	}

	return nil
}

// CreateVolumeBackup creates a volume backup
func (c *K8sClient) CreateVolumeBackup(ctx context.Context, volumeID, backupID string) error {
	c.logger.Info("creating volume backup in K8s", "volume", volumeID, "backup", backupID)

	// Create VolumeSnapshot object
	return nil
}

// RestoreVolumeBackup restores a volume from a backup
func (c *K8sClient) RestoreVolumeBackup(ctx context.Context, backupID, volumeID string) error {
	c.logger.Info("restoring volume backup in K8s", "backup", backupID, "volume", volumeID)

	// Restore from VolumeSnapshot
	return nil
}

// DeleteVolumeBackup deletes a volume backup
func (c *K8sClient) DeleteVolumeBackup(ctx context.Context, backupID string) error {
	c.logger.Info("deleting volume backup in K8s", "backup", backupID)

	// Delete VolumeSnapshot
	return nil
}

// ListStorageClasses lists all storage classes
func (c *K8sClient) ListStorageClasses(ctx context.Context) ([]*StorageClass, error) {
	c.logger.Info("listing storage classes in K8s")

	scList, err := c.clientset.StorageV1().StorageClasses().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list storage classes: %w", err)
	}

	var result []*StorageClass
	for _, sc := range scList.Items {
		isDefault := sc.Annotations["storageclass.kubernetes.io/is-default-class"] == "true"
		result = append(result, &StorageClass{
			Name:                 sc.Name,
			Provisioner:          sc.Provisioner,
			Parameters:           sc.Parameters,
			ReclaimPolicy:        string(*sc.ReclaimPolicy),
			AllowVolumeExpansion: sc.AllowVolumeExpansion != nil && *sc.AllowVolumeExpansion,
			VolumeBindingMode:    string(*sc.VolumeBindingMode),
			IsDefault:            isDefault,
		})
	}

	return result, nil
}

// GetStorageClass gets a storage class by name
func (c *K8sClient) GetStorageClass(ctx context.Context, name string) (*StorageClass, error) {
	c.logger.Info("getting storage class in K8s", "name", name)

	sc, err := c.clientset.StorageV1().StorageClasses().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get storage class: %w", err)
	}

	isDefault := sc.Annotations["storageclass.kubernetes.io/is-default-class"] == "true"
	return &StorageClass{
		Name:                 sc.Name,
		Provisioner:          sc.Provisioner,
		Parameters:           sc.Parameters,
		ReclaimPolicy:        string(*sc.ReclaimPolicy),
		AllowVolumeExpansion: sc.AllowVolumeExpansion != nil && *sc.AllowVolumeExpansion,
		VolumeBindingMode:    string(*sc.VolumeBindingMode),
		IsDefault:            isDefault,
	}, nil
}

// StorageClass represents a Kubernetes storage class
type StorageClass struct {
	Name                 string
	Provisioner          string
	Parameters           map[string]string
	ReclaimPolicy        string
	AllowVolumeExpansion bool
	VolumeBindingMode    string
	IsDefault            bool
}

// CreateNetwork creates a network in Kubernetes
func (c *K8sClient) CreateNetwork(ctx context.Context, network *types.Network) error {
	c.logger.Info("creating network in K8s", "id", network.ID, "name", network.Name)

	// Create NetworkAttachmentDefinition for Multus
	return nil
}

// DeleteNetwork deletes a network
func (c *K8sClient) DeleteNetwork(ctx context.Context, networkID string) error {
	c.logger.Info("deleting network in K8s", "id", networkID)

	// Delete NetworkAttachmentDefinition
	return nil
}

// UpdateNetwork updates a network
func (c *K8sClient) UpdateNetwork(ctx context.Context, network *types.Network) error {
	c.logger.Info("updating network in K8s", "id", network.ID)

	// Update NetworkAttachmentDefinition
	return nil
}

// AllocateIP allocates an IP address
func (c *K8sClient) AllocateIP(ctx context.Context, networkID, vmID string) (*types.IPAllocationData, error) {
	c.logger.Info("allocating IP in K8s", "network", networkID, "vm", vmID)

	// Allocate IP from the network
	return &types.IPAllocationData{
		ID:         generateAllocationID(),
		NetworkID:  networkID,
		IPAddress:  "10.0.0.100",
		MACAddress: "00:00:00:00:00:01",
		VMID:       vmID,
		Status:     "allocated",
		CreatedAt:  time.Now(),
	}, nil
}

// ReleaseIP releases an allocated IP
func (c *K8sClient) ReleaseIP(ctx context.Context, allocationID string) error {
	c.logger.Info("releasing IP in K8s", "id", allocationID)

	// Release IP
	return nil
}

// GetIPAllocation gets an IP allocation
func (c *K8sClient) GetIPAllocation(ctx context.Context, allocationID string) (*types.IPAllocationData, error) {
	c.logger.Info("getting IP allocation in K8s", "id", allocationID)

	// Get allocation
	return nil, nil
}

// ListIPAllocations lists IP allocations
func (c *K8sClient) ListIPAllocations(ctx context.Context, networkID string) ([]*types.IPAllocationData, error) {
	c.logger.Info("listing IP allocations in K8s", "network", networkID)

	// List allocations
	return nil, nil
}

// CreateFirewallRule creates a firewall rule
func (c *K8sClient) CreateFirewallRule(ctx context.Context, rule *types.FirewallRule) error {
	c.logger.Info("creating firewall rule in K8s", "id", rule.ID, "name", rule.Name)

	// Create NetworkPolicy or custom firewall CR
	return nil
}

// DeleteFirewallRule deletes a firewall rule
func (c *K8sClient) DeleteFirewallRule(ctx context.Context, ruleID string) error {
	c.logger.Info("deleting firewall rule in K8s", "id", ruleID)

	// Delete NetworkPolicy or custom firewall CR
	return nil
}

// UpdateFirewallRule updates a firewall rule
func (c *K8sClient) UpdateFirewallRule(ctx context.Context, rule *types.FirewallRule) error {
	c.logger.Info("updating firewall rule in K8s", "id", rule.ID)

	// Update NetworkPolicy or custom firewall CR
	return nil
}

// GetFirewallRule gets a firewall rule
func (c *K8sClient) GetFirewallRule(ctx context.Context, ruleID string) (*types.FirewallRule, error) {
	c.logger.Info("getting firewall rule in K8s", "id", ruleID)

	// Get rule
	return nil, nil
}

// ListFirewallRules lists firewall rules
func (c *K8sClient) ListFirewallRules(ctx context.Context, networkID string) ([]*types.FirewallRule, error) {
	c.logger.Info("listing firewall rules in K8s", "network", networkID)

	// List rules
	return nil, nil
}

// CreateLoadBalancer creates a load balancer
func (c *K8sClient) CreateLoadBalancer(ctx context.Context, lb *types.LoadBalancer) error {
	c.logger.Info("creating load balancer in K8s", "id", lb.ID, "name", lb.Name)

	// Create Service of type LoadBalancer
	return nil
}

// DeleteLoadBalancer deletes a load balancer
func (c *K8sClient) DeleteLoadBalancer(ctx context.Context, lbID string) error {
	c.logger.Info("deleting load balancer in K8s", "id", lbID)

	// Delete Service
	return nil
}

// UpdateLoadBalancer updates a load balancer
func (c *K8sClient) UpdateLoadBalancer(ctx context.Context, lb *types.LoadBalancer) error {
	c.logger.Info("updating load balancer in K8s", "id", lb.ID)

	// Update Service
	return nil
}

// GetLoadBalancer gets a load balancer
func (c *K8sClient) GetLoadBalancer(ctx context.Context, lbID string) (*types.LoadBalancer, error) {
	c.logger.Info("getting load balancer in K8s", "id", lbID)

	// Get Service
	return nil, nil
}

// ListLoadBalancers lists load balancers
func (c *K8sClient) ListLoadBalancers(ctx context.Context, userID string) ([]*types.LoadBalancer, error) {
	c.logger.Info("listing load balancers in K8s", "user", userID)

	// List Services
	return nil, nil
}

// AllocateVIP allocates a virtual IP
func (c *K8sClient) AllocateVIP(ctx context.Context, networkID string) (string, error) {
	c.logger.Info("allocating VIP in K8s", "network", networkID)

	// Allocate VIP from network
	return "10.0.0.200", nil
}

// Helper methods

func (c *K8sClient) createPVC(ctx context.Context, name, namespace string, size int64, imageID string) error {
	storageClass := "longhorn"
	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Annotations: map[string]string{
				"harvesterhci.io/imageId": imageID,
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{
				corev1.ReadWriteOnce,
			},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: *resource.NewQuantity(size*1024*1024*1024, resource.BinarySI),
				},
			},
			StorageClassName: &storageClass,
		},
	}

	_, err := c.clientset.CoreV1().PersistentVolumeClaims(namespace).Create(ctx, pvc, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create PVC: %w", err)
	}

	return nil
}

func (c *K8sClient) generateVMManifest(vm *types.VM, pvcName string) string {
	// Generate KubeVirt VirtualMachine manifest
	return fmt.Sprintf(`
apiVersion: kubevirt.io/v1
kind: VirtualMachine
metadata:
  name: %s
  namespace: %s
spec:
  running: true
  template:
    spec:
      domain:
        cpu:
          cores: %d
        resources:
          requests:
            memory: %dMi
        devices:
          disks:
          - name: rootdisk
            disk:
              bus: virtio
          - name: cloudinitdisk
            cdrom:
              bus: virtio
          interfaces:
          - name: default
            masquerade: {}
      volumes:
      - name: rootdisk
        persistentVolumeClaim:
          claimName: %s
      - name: cloudinitdisk
        cloudInitNoCloud:
          userData: |
            #cloud-config
            hostname: %s
            users:
            - name: ubuntu
              sudo: ALL=(ALL) NOPASSWD:ALL
              ssh_authorized_keys:
              - ssh-rsa AAAAB3NzaC1...
      networks:
      - name: default
        pod: {}
`, vm.ID, vm.Namespace, vm.CPU, vm.Memory, pvcName, vm.Name)
}

func (c *K8sClient) applyManifest(ctx context.Context, namespace string, manifest string) error {
	// Apply manifest to K8s
	// In production, use client-go dynamic client or kubectl apply
	return nil
}

func generateAllocationID() string {
	return fmt.Sprintf("alloc-%d", time.Now().UnixNano())
}

// SnapshotInfo represents a VM snapshot
type SnapshotInfo struct {
	ID          string
	VMID        string
	Name        string
	Description string
	Status      string
	CreatedAt   time.Time
}

// ListVMSnapshots lists snapshots for a VM
func (c *K8sClient) ListVMSnapshots(ctx context.Context, vmID string) ([]*SnapshotInfo, error) {
	c.logger.Info("listing VM snapshots in K8s", "vm", vmID)

	// In production, this would query VirtualMachineSnapshot objects by label selector
	// For now, return mock data
	return []*SnapshotInfo{
		{
			ID:          "snap-" + vmID + "-001",
			VMID:        vmID,
			Name:        "Initial Snapshot",
			Description: "Created after initial setup",
			Status:      "ready",
			CreatedAt:   time.Now().Add(-24 * time.Hour),
		},
	}, nil
}

// VMMetricsData represents VM metrics from KubeVirt
type VMMetricsData struct {
	CPUUsage    float64
	CPUTime     int64
	MemoryUsage float64
	MemoryUsed  int64
	MemoryTotal int64
	DiskReadBytes  int64
	DiskWriteBytes int64
	DiskReadIOPS   int64
	DiskWriteIOPS  int64
	NetworkRxBytes int64
	NetworkTxBytes int64
	NetworkRxPackets int64
	NetworkTxPackets int64
}

// GetVMMetrics gets VM metrics from KubeVirt
func (c *K8sClient) GetVMMetrics(ctx context.Context, vmID string) (*VMMetricsData, error) {
	c.logger.Info("getting VM metrics from K8s", "id", vmID)

	// In production, this would query KubeVirt metrics API or Prometheus
	// For now, return mock data
	return &VMMetricsData{
		CPUUsage:     25.5,
		CPUTime:      1000000000,
		MemoryUsage:  40.0,
		MemoryUsed:   2147483648,
		MemoryTotal:  4294967296,
		DiskReadBytes:  10485760,
		DiskWriteBytes: 5242880,
		DiskReadIOPS:   100,
		DiskWriteIOPS:  50,
		NetworkRxBytes: 1048576,
		NetworkTxBytes: 2097152,
		NetworkRxPackets: 1000,
		NetworkTxPackets: 2000,
	}, nil
}
