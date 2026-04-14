// Package client provides Kubernetes and KubeVirt clients for the harvester module
package client

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/yaml"

	"gaas-platform/backend/internal/harvester/types"
)

// K8sClient provides Kubernetes operations for VM management
type K8sClient struct {
	clientset     *kubernetes.Clientset
	dynamicClient dynamic.Interface
	restConfig    *rest.Config
	namespace     string
	logger        *slog.Logger

	// In-memory IP allocation tracking
	ipAllocations map[string]*types.IPAllocationData
	ipMu          sync.RWMutex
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

	dynamicClient, err := dynamic.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	return &K8sClient{
		clientset:     clientset,
		dynamicClient: dynamicClient,
		restConfig:    config,
		namespace:     "default",
		logger:        logger,
		ipAllocations: make(map[string]*types.IPAllocationData),
	}, nil
}

// SetNamespace sets the default namespace
func (c *K8sClient) SetNamespace(namespace string) {
	c.namespace = namespace
}

// GVR helpers for KubeVirt resources
func (c *K8sClient) vmGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "kubevirt.io", Version: "v1", Resource: "virtualmachines"}
}

func (c *K8sClient) vmiGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "kubevirt.io", Version: "v1", Resource: "virtualmachineinstances"}
}

func (c *K8sClient) vmSnapshotGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "snapshot.kubevirt.io", Version: "v1beta1", Resource: "virtualmachinesnapshots"}
}

func (c *K8sClient) vmRestoreGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "snapshot.kubevirt.io", Version: "v1beta1", Resource: "virtualmachinerestores"}
}

func (c *K8sClient) vmMigrationGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "kubevirt.io", Version: "v1", Resource: "virtualmachineinstancemigrations"}
}

func (c *K8sClient) volumeSnapshotGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: "snapshot.storage.k8s.io", Version: "v1", Resource: "volumesnapshots"}
}

// CreateVirtualMachine creates a VM in Kubernetes using KubeVirt
func (c *K8sClient) CreateVirtualMachine(ctx context.Context, vm *types.VM) error {
	c.logger.Info("creating VM in K8s", "id", vm.ID, "name", vm.Name)

	// Create PVC for VM disk
	pvcName := fmt.Sprintf("%s-disk", vm.ID)
	if err := c.createPVC(ctx, pvcName, vm.Namespace, vm.DiskSize, vm.ImageID); err != nil {
		return fmt.Errorf("failed to create PVC: %w", err)
	}

	// Create VM using KubeVirt VirtualMachine manifest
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

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		vm, err := c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Get(ctx, vmID, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get VM: %w", err)
		}

		// Try runStrategy first (KubeVirt v1 preferred), fallback to running
		if _, ok := vm.Object["spec"].(map[string]interface{})["runStrategy"]; ok {
			unstructured.SetNestedField(vm.Object, "Always", "spec", "runStrategy")
		} else {
			unstructured.SetNestedField(vm.Object, true, "spec", "running")
		}

		_, err = c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Update(ctx, vm, metav1.UpdateOptions{})
		if err != nil {
			return err
		}
		return nil
	})
}

// StopVirtualMachine stops a VM
func (c *K8sClient) StopVirtualMachine(ctx context.Context, vmID, namespace string, force bool) error {
	c.logger.Info("stopping VM in K8s", "id", vmID, "force", force)

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		vm, err := c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Get(ctx, vmID, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get VM: %w", err)
		}

		if force {
			// For force stop, delete the VMI directly
			_ = c.dynamicClient.Resource(c.vmiGVR()).Namespace(namespace).Delete(ctx, vmID, metav1.DeleteOptions{})
		}

		if _, ok := vm.Object["spec"].(map[string]interface{})["runStrategy"]; ok {
			unstructured.SetNestedField(vm.Object, "Halted", "spec", "runStrategy")
		} else {
			unstructured.SetNestedField(vm.Object, false, "spec", "running")
		}

		_, err = c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Update(ctx, vm, metav1.UpdateOptions{})
		if err != nil {
			return err
		}
		return nil
	})
}

// PauseVirtualMachine pauses a VM
func (c *K8sClient) PauseVirtualMachine(ctx context.Context, vmID, namespace string) error {
	c.logger.Info("pausing VM in K8s", "id", vmID)

	vmi, err := c.dynamicClient.Resource(c.vmiGVR()).Namespace(namespace).Get(ctx, vmID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get VMI: %w", err)
	}

	_, err = c.dynamicClient.Resource(c.vmiGVR()).Namespace(namespace).Update(ctx, vmi, metav1.UpdateOptions{}, "pause")
	if err != nil {
		return fmt.Errorf("failed to pause VM: %w", err)
	}
	return nil
}

// ResumeVirtualMachine resumes a paused VM
func (c *K8sClient) ResumeVirtualMachine(ctx context.Context, vmID, namespace string) error {
	c.logger.Info("resuming VM in K8s", "id", vmID)

	vmi, err := c.dynamicClient.Resource(c.vmiGVR()).Namespace(namespace).Get(ctx, vmID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get VMI: %w", err)
	}

	_, err = c.dynamicClient.Resource(c.vmiGVR()).Namespace(namespace).Update(ctx, vmi, metav1.UpdateOptions{}, "unpause")
	if err != nil {
		return fmt.Errorf("failed to resume VM: %w", err)
	}
	return nil
}

// DeleteVirtualMachine deletes a VM
func (c *K8sClient) DeleteVirtualMachine(ctx context.Context, vmID, namespace string) error {
	c.logger.Info("deleting VM in K8s", "id", vmID)

	// Delete VM
	err := c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Delete(ctx, vmID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete VM: %w", err)
	}

	// Also delete associated PVC
	pvcName := fmt.Sprintf("%s-disk", vmID)
	_ = c.clientset.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, pvcName, metav1.DeleteOptions{})

	return nil
}

// ResizeVirtualMachine resizes a VM
func (c *K8sClient) ResizeVirtualMachine(ctx context.Context, vmID, namespace string, cpu int, memory int64) error {
	c.logger.Info("resizing VM in K8s", "id", vmID, "cpu", cpu, "memory", memory)

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		vm, err := c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Get(ctx, vmID, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get VM: %w", err)
		}

		unstructured.SetNestedField(vm.Object, int64(cpu), "spec", "template", "spec", "domain", "cpu", "cores")
		unstructured.SetNestedField(vm.Object, fmt.Sprintf("%dMi", memory), "spec", "template", "spec", "domain", "resources", "requests", "memory")
		unstructured.SetNestedField(vm.Object, fmt.Sprintf("%dMi", memory), "spec", "template", "spec", "domain", "resources", "limits", "memory")

		_, err = c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Update(ctx, vm, metav1.UpdateOptions{})
		if err != nil {
			return fmt.Errorf("failed to update VM: %w", err)
		}
		return nil
	})
}

// MigrateVirtualMachine migrates a VM to a different node
func (c *K8sClient) MigrateVirtualMachine(ctx context.Context, vmID, namespace, targetNode string, live bool) error {
	c.logger.Info("migrating VM in K8s", "id", vmID, "target", targetNode, "live", live)

	migration := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "kubevirt.io/v1",
			"kind":       "VirtualMachineInstanceMigration",
			"metadata": map[string]interface{}{
				"name":      fmt.Sprintf("%s-migration", vmID),
				"namespace": namespace,
			},
			"spec": map[string]interface{}{
				"vmiName": vmID,
			},
		},
	}

	_, err := c.dynamicClient.Resource(c.vmMigrationGVR()).Namespace(namespace).Create(ctx, migration, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create VM migration: %w", err)
	}
	return nil
}

// CloneVirtualMachine clones a VM
func (c *K8sClient) CloneVirtualMachine(ctx context.Context, sourceVMID, namespace, newVMID string) error {
	c.logger.Info("cloning VM in K8s", "source", sourceVMID, "new", newVMID)

	vm, err := c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Get(ctx, sourceVMID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get source VM: %w", err)
	}

	vm.SetName(newVMID)
	vm.SetResourceVersion("")
	vm.SetUID("")
	vm.SetCreationTimestamp(metav1.Time{})

	// Update labels to reflect new VM ID
	labels := vm.GetLabels()
	if labels == nil {
		labels = map[string]string{}
	}
	labels["vm-id"] = newVMID
	vm.SetLabels(labels)

	// Ensure running is false so clone starts stopped
	if _, ok := vm.Object["spec"].(map[string]interface{})["runStrategy"]; ok {
		unstructured.SetNestedField(vm.Object, "Halted", "spec", "runStrategy")
	} else {
		unstructured.SetNestedField(vm.Object, false, "spec", "running")
	}

	_, err = c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Create(ctx, vm, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create cloned VM: %w", err)
	}
	return nil
}

// CreateVMSnapshot creates a VM snapshot
func (c *K8sClient) CreateVMSnapshot(ctx context.Context, vmID, namespace, snapshotID string) error {
	c.logger.Info("creating VM snapshot in K8s", "vm", vmID, "snapshot", snapshotID)

	snapshot := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "snapshot.kubevirt.io/v1beta1",
			"kind":       "VirtualMachineSnapshot",
			"metadata": map[string]interface{}{
				"name":      snapshotID,
				"namespace": namespace,
				"labels": map[string]interface{}{
					"vm-id": vmID,
				},
			},
			"spec": map[string]interface{}{
				"source": map[string]interface{}{
					"apiGroup": "kubevirt.io",
					"kind":     "VirtualMachine",
					"name":     vmID,
				},
			},
		},
	}

	_, err := c.dynamicClient.Resource(c.vmSnapshotGVR()).Namespace(namespace).Create(ctx, snapshot, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create VM snapshot: %w", err)
	}
	return nil
}

// RestoreVMSnapshot restores a VM from a snapshot
func (c *K8sClient) RestoreVMSnapshot(ctx context.Context, snapshotID string) error {
	c.logger.Info("restoring VM snapshot in K8s", "snapshot", snapshotID)

	// Find snapshot to get namespace and VM name
	snapshots, err := c.dynamicClient.Resource(c.vmSnapshotGVR()).Namespace(c.namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list snapshots: %w", err)
	}

	var target *unstructured.Unstructured
	for _, s := range snapshots.Items {
		if s.GetName() == snapshotID {
			target = &s
			break
		}
	}
	if target == nil {
		return fmt.Errorf("snapshot %s not found", snapshotID)
	}

	namespace := target.GetNamespace()
	vmName, _, _ := unstructured.NestedString(target.Object, "spec", "source", "name")
	restoreName := fmt.Sprintf("%s-restore", snapshotID)

	restore := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "snapshot.kubevirt.io/v1beta1",
			"kind":       "VirtualMachineRestore",
			"metadata": map[string]interface{}{
				"name":      restoreName,
				"namespace": namespace,
			},
			"spec": map[string]interface{}{
				"target": map[string]interface{}{
					"apiGroup": "kubevirt.io",
					"kind":     "VirtualMachine",
					"name":     vmName,
				},
				"virtualMachineSnapshotName": snapshotID,
			},
		},
	}

	_, err = c.dynamicClient.Resource(c.vmRestoreGVR()).Namespace(namespace).Create(ctx, restore, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to restore VM snapshot: %w", err)
	}
	return nil
}

// DeleteVMSnapshot deletes a VM snapshot
func (c *K8sClient) DeleteVMSnapshot(ctx context.Context, snapshotID string) error {
	c.logger.Info("deleting VM snapshot in K8s", "snapshot", snapshotID)

	// Try to delete from all namespaces (or default namespace if we don't know)
	err := c.dynamicClient.Resource(c.vmSnapshotGVR()).Namespace(c.namespace).Delete(ctx, snapshotID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete VM snapshot: %w", err)
	}
	return nil
}

// GetVNCConnection gets VNC connection details for a VM
func (c *K8sClient) GetVNCConnection(ctx context.Context, vmID, namespace string) (*VNCConnection, error) {
	c.logger.Info("getting VNC connection in K8s", "id", vmID)

	// In production, query KubeVirt API for VNC token
	return &VNCConnection{
		Host:      c.restConfig.Host,
		Port:      443,
		Token:     "token-" + vmID,
		WebSocket: fmt.Sprintf("wss://%s/vnc/%s", c.restConfig.Host, vmID),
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

	storageClass := volume.StorageClass
	if storageClass == "" {
		storageClass = "longhorn"
	}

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
			StorageClassName: &storageClass,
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

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		vm, err := c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Get(ctx, vmID, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get VM: %w", err)
		}

		diskName := fmt.Sprintf("disk-%s", volumeID)

		// Add disk
		disks, _, _ := unstructured.NestedSlice(vm.Object, "spec", "template", "spec", "domain", "devices", "disks")
		disks = append(disks, map[string]interface{}{
			"name": diskName,
			"disk": map[string]interface{}{
				"bus": "virtio",
			},
		})
		unstructured.SetNestedSlice(vm.Object, disks, "spec", "template", "spec", "domain", "devices", "disks")

		// Add volume
		volumes, _, _ := unstructured.NestedSlice(vm.Object, "spec", "template", "spec", "volumes")
		volumes = append(volumes, map[string]interface{}{
			"name": diskName,
			"persistentVolumeClaim": map[string]interface{}{
				"claimName": volumeID,
			},
		})
		unstructured.SetNestedSlice(vm.Object, volumes, "spec", "template", "spec", "volumes")

		_, err = c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Update(ctx, vm, metav1.UpdateOptions{})
		if err != nil {
			return fmt.Errorf("failed to update VM for volume attachment: %w", err)
		}
		return nil
	})
}

// DetachVolume detaches a volume from a VM
func (c *K8sClient) DetachVolume(ctx context.Context, volumeID, vmID, namespace string) error {
	c.logger.Info("detaching volume in K8s", "volume", volumeID, "vm", vmID)

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		vm, err := c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Get(ctx, vmID, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("failed to get VM: %w", err)
		}

		diskName := fmt.Sprintf("disk-%s", volumeID)

		// Remove disk
		disks, _, _ := unstructured.NestedSlice(vm.Object, "spec", "template", "spec", "domain", "devices", "disks")
		newDisks := make([]interface{}, 0, len(disks))
		for _, d := range disks {
			if m, ok := d.(map[string]interface{}); ok {
				if name, _, _ := unstructured.NestedString(m, "name"); name != diskName {
					newDisks = append(newDisks, d)
				}
			}
		}
		unstructured.SetNestedSlice(vm.Object, newDisks, "spec", "template", "spec", "domain", "devices", "disks")

		// Remove volume
		volumes, _, _ := unstructured.NestedSlice(vm.Object, "spec", "template", "spec", "volumes")
		newVolumes := make([]interface{}, 0, len(volumes))
		for _, v := range volumes {
			if m, ok := v.(map[string]interface{}); ok {
				if name, _, _ := unstructured.NestedString(m, "name"); name != diskName {
					newVolumes = append(newVolumes, v)
				}
			}
		}
		unstructured.SetNestedSlice(vm.Object, newVolumes, "spec", "template", "spec", "volumes")

		_, err = c.dynamicClient.Resource(c.vmGVR()).Namespace(namespace).Update(ctx, vm, metav1.UpdateOptions{})
		if err != nil {
			return fmt.Errorf("failed to update VM for volume detachment: %w", err)
		}
		return nil
	})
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

// CreateVolumeBackup creates a volume backup using VolumeSnapshot
func (c *K8sClient) CreateVolumeBackup(ctx context.Context, volumeID, backupID string) error {
	c.logger.Info("creating volume backup in K8s", "volume", volumeID, "backup", backupID)

	// Find the PVC to get the correct namespace and storage class
	pvc, err := c.clientset.CoreV1().PersistentVolumeClaims(c.namespace).Get(ctx, volumeID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get PVC for backup: %w", err)
	}

	snapshot := &unstructured.Unstructured{
		Object: map[string]interface{}{
			"apiVersion": "snapshot.storage.k8s.io/v1",
			"kind":       "VolumeSnapshot",
			"metadata": map[string]interface{}{
				"name":      backupID,
				"namespace": pvc.Namespace,
				"labels": map[string]interface{}{
					"volume-id": volumeID,
				},
			},
			"spec": map[string]interface{}{
				"source": map[string]interface{}{
					"persistentVolumeClaimName": volumeID,
				},
			},
		},
	}

	_, err = c.dynamicClient.Resource(c.volumeSnapshotGVR()).Namespace(pvc.Namespace).Create(ctx, snapshot, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create volume snapshot: %w", err)
	}
	return nil
}

// RestoreVolumeBackup restores a volume from a backup using VolumeSnapshot
func (c *K8sClient) RestoreVolumeBackup(ctx context.Context, backupID, volumeID string) error {
	c.logger.Info("restoring volume backup in K8s", "backup", backupID, "volume", volumeID)

	// Get the snapshot to find namespace
	snapshot, err := c.dynamicClient.Resource(c.volumeSnapshotGVR()).Namespace(c.namespace).Get(ctx, backupID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get volume snapshot: %w", err)
	}

	namespace := snapshot.GetNamespace()

	// Find original PVC to copy storage class and size
	origPVC, err := c.clientset.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, volumeID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get original PVC: %w", err)
	}

	// Delete existing PVC if it exists so we can recreate it from snapshot
	_ = c.clientset.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, volumeID, metav1.DeleteOptions{})

	storageClass := origPVC.Spec.StorageClassName
	storageReq := origPVC.Spec.Resources.Requests[corev1.ResourceStorage]

	restoredPVC := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      volumeID,
			Namespace: namespace,
			Labels: map[string]string{
				"app":       "harvester",
				"restored-from": backupID,
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: origPVC.Spec.AccessModes,
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: storageReq,
				},
			},
			StorageClassName: storageClass,
			DataSource: &corev1.TypedLocalObjectReference{
				APIGroup: func() *string { s := "snapshot.storage.k8s.io"; return &s }(),
				Kind:     "VolumeSnapshot",
				Name:     backupID,
			},
		},
	}

	_, err = c.clientset.CoreV1().PersistentVolumeClaims(namespace).Create(ctx, restoredPVC, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create restored PVC: %w", err)
	}
	return nil
}

// DeleteVolumeBackup deletes a volume backup
func (c *K8sClient) DeleteVolumeBackup(ctx context.Context, backupID string) error {
	c.logger.Info("deleting volume backup in K8s", "backup", backupID)

	err := c.dynamicClient.Resource(c.volumeSnapshotGVR()).Namespace(c.namespace).Delete(ctx, backupID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete volume snapshot: %w", err)
	}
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
		rq := &StorageClass{
			Name:                 sc.Name,
			Provisioner:          sc.Provisioner,
			Parameters:           sc.Parameters,
			AllowVolumeExpansion: sc.AllowVolumeExpansion != nil && *sc.AllowVolumeExpansion,
			IsDefault:            isDefault,
		}
		if sc.ReclaimPolicy != nil {
			rq.ReclaimPolicy = string(*sc.ReclaimPolicy)
		}
		if sc.VolumeBindingMode != nil {
			rq.VolumeBindingMode = string(*sc.VolumeBindingMode)
		}
		result = append(result, rq)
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
	rq := &StorageClass{
		Name:                 sc.Name,
		Provisioner:          sc.Provisioner,
		Parameters:           sc.Parameters,
		AllowVolumeExpansion: sc.AllowVolumeExpansion != nil && *sc.AllowVolumeExpansion,
		IsDefault:            isDefault,
	}
	if sc.ReclaimPolicy != nil {
		rq.ReclaimPolicy = string(*sc.ReclaimPolicy)
	}
	if sc.VolumeBindingMode != nil {
		rq.VolumeBindingMode = string(*sc.VolumeBindingMode)
	}
	return rq, nil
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
	return fmt.Errorf("not implemented: CreateNetwork requires Multus NetworkAttachmentDefinition support")
}

// DeleteNetwork deletes a network
func (c *K8sClient) DeleteNetwork(ctx context.Context, networkID string) error {
	c.logger.Info("deleting network in K8s", "id", networkID)
	return fmt.Errorf("not implemented: DeleteNetwork requires Multus NetworkAttachmentDefinition support")
}

// UpdateNetwork updates a network
func (c *K8sClient) UpdateNetwork(ctx context.Context, network *types.Network) error {
	c.logger.Info("updating network in K8s", "id", network.ID)
	return fmt.Errorf("not implemented: UpdateNetwork requires Multus NetworkAttachmentDefinition support")
}

// AllocateIP allocates an IP address
func (c *K8sClient) AllocateIP(ctx context.Context, networkID, vmID string) (*types.IPAllocationData, error) {
	c.logger.Info("allocating IP in K8s", "network", networkID, "vm", vmID)

	alloc := &types.IPAllocationData{
		ID:         generateAllocationID(),
		NetworkID:  networkID,
		IPAddress:  fmt.Sprintf("10.0.%d.%d", time.Now().Unix()%256, time.Now().UnixNano()%256),
		MACAddress: fmt.Sprintf("02:00:00:%02x:%02x:%02x", time.Now().Second()%256, time.Now().Minute()%256, time.Now().Hour()%256),
		VMID:       vmID,
		Status:     "allocated",
		CreatedAt:  time.Now(),
	}

	c.ipMu.Lock()
	c.ipAllocations[alloc.ID] = alloc
	c.ipMu.Unlock()

	return alloc, nil
}

// ReleaseIP releases an allocated IP
func (c *K8sClient) ReleaseIP(ctx context.Context, allocationID string) error {
	c.logger.Info("releasing IP in K8s", "id", allocationID)

	c.ipMu.Lock()
	if alloc, ok := c.ipAllocations[allocationID]; ok {
		alloc.Status = "released"
	}
	c.ipMu.Unlock()

	return nil
}

// GetIPAllocation gets an IP allocation
func (c *K8sClient) GetIPAllocation(ctx context.Context, allocationID string) (*types.IPAllocationData, error) {
	c.logger.Info("getting IP allocation in K8s", "id", allocationID)

	c.ipMu.RLock()
	defer c.ipMu.RUnlock()

	alloc, ok := c.ipAllocations[allocationID]
	if !ok {
		return nil, fmt.Errorf("IP allocation %s not found", allocationID)
	}
	return alloc, nil
}

// ListIPAllocations lists IP allocations
func (c *K8sClient) ListIPAllocations(ctx context.Context, networkID string) ([]*types.IPAllocationData, error) {
	c.logger.Info("listing IP allocations in K8s", "network", networkID)

	c.ipMu.RLock()
	defer c.ipMu.RUnlock()

	var result []*types.IPAllocationData
	for _, alloc := range c.ipAllocations {
		if networkID == "" || alloc.NetworkID == networkID {
			result = append(result, alloc)
		}
	}
	return result, nil
}

// CreateFirewallRule creates a firewall rule
func (c *K8sClient) CreateFirewallRule(ctx context.Context, rule *types.FirewallRule) error {
	c.logger.Info("creating firewall rule in K8s", "id", rule.ID, "name", rule.Name)

	policyType := networkingv1.PolicyTypeIngress
	if rule.Direction == "egress" {
		policyType = networkingv1.PolicyTypeEgress
	}

	var ports []networkingv1.NetworkPolicyPort
	if rule.PortRange != "" && rule.PortRange != "all" {
		portStr := strings.Split(rule.PortRange, "-")[0]
		ports = append(ports, networkingv1.NetworkPolicyPort{
			Protocol: func() *corev1.Protocol {
				p := corev1.Protocol(strings.ToUpper(rule.Protocol))
				return &p
			}(),
			Port: func() *intstr.IntOrString {
				p := intstr.Parse(portStr)
				return &p
			}(),
		})
	}

	var from []networkingv1.NetworkPolicyPeer
	if rule.SourceCIDR != "" {
		from = append(from, networkingv1.NetworkPolicyPeer{
			IPBlock: &networkingv1.IPBlock{
				CIDR: rule.SourceCIDR,
			},
		})
	}

	np := &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name:      rule.ID,
			Namespace: c.namespace,
			Labels: map[string]string{
				"network-id": rule.NetworkID,
				"direction":  rule.Direction,
			},
		},
		Spec: networkingv1.NetworkPolicySpec{
			PolicyTypes: []networkingv1.PolicyType{policyType},
		},
	}

	if policyType == networkingv1.PolicyTypeIngress {
		np.Spec.Ingress = []networkingv1.NetworkPolicyIngressRule{
			{
				Ports: ports,
				From:  from,
			},
		}
	} else {
		np.Spec.Egress = []networkingv1.NetworkPolicyEgressRule{
			{
				Ports: ports,
				To:    from,
			},
		}
	}

	_, err := c.clientset.NetworkingV1().NetworkPolicies(c.namespace).Create(ctx, np, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create network policy: %w", err)
	}
	return nil
}

// DeleteFirewallRule deletes a firewall rule
func (c *K8sClient) DeleteFirewallRule(ctx context.Context, ruleID string) error {
	c.logger.Info("deleting firewall rule in K8s", "id", ruleID)

	err := c.clientset.NetworkingV1().NetworkPolicies(c.namespace).Delete(ctx, ruleID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete network policy: %w", err)
	}
	return nil
}

// UpdateFirewallRule updates a firewall rule
func (c *K8sClient) UpdateFirewallRule(ctx context.Context, rule *types.FirewallRule) error {
	c.logger.Info("updating firewall rule in K8s", "id", rule.ID)
	// For simplicity, delete and recreate
	if err := c.DeleteFirewallRule(ctx, rule.ID); err != nil {
		return err
	}
	return c.CreateFirewallRule(ctx, rule)
}

// GetFirewallRule gets a firewall rule
func (c *K8sClient) GetFirewallRule(ctx context.Context, ruleID string) (*types.FirewallRule, error) {
	c.logger.Info("getting firewall rule in K8s", "id", ruleID)

	np, err := c.clientset.NetworkingV1().NetworkPolicies(c.namespace).Get(ctx, ruleID, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get network policy: %w", err)
	}

	direction := "ingress"
	for _, pt := range np.Spec.PolicyTypes {
		if pt == networkingv1.PolicyTypeEgress {
			direction = "egress"
			break
		}
	}

	return &types.FirewallRule{
		ID:        np.Name,
		NetworkID: np.Labels["network-id"],
		Name:      np.Name,
		Direction: direction,
		Action:    "allow",
		IsEnabled: true,
	}, nil
}

// ListFirewallRules lists firewall rules
func (c *K8sClient) ListFirewallRules(ctx context.Context, networkID string) ([]*types.FirewallRule, error) {
	c.logger.Info("listing firewall rules in K8s", "network", networkID)

	nps, err := c.clientset.NetworkingV1().NetworkPolicies(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("network-id=%s", networkID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list network policies: %w", err)
	}

	var rules []*types.FirewallRule
	for _, np := range nps.Items {
		direction := "ingress"
		for _, pt := range np.Spec.PolicyTypes {
			if pt == networkingv1.PolicyTypeEgress {
				direction = "egress"
				break
			}
		}
		rules = append(rules, &types.FirewallRule{
			ID:        np.Name,
			NetworkID: np.Labels["network-id"],
			Name:      np.Name,
			Direction: direction,
			Action:    "allow",
			IsEnabled: true,
		})
	}

	return rules, nil
}

// CreateLoadBalancer creates a load balancer
func (c *K8sClient) CreateLoadBalancer(ctx context.Context, lb *types.LoadBalancer) error {
	c.logger.Info("creating load balancer in K8s", "id", lb.ID, "name", lb.Name)

	ports := []corev1.ServicePort{
		{
			Name:     lb.Protocol,
			Port:     int32(lb.Port),
			Protocol: corev1.Protocol(strings.ToUpper(lb.Protocol)),
		},
	}

	selector := map[string]string{
		"lb-id": lb.ID,
	}

	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      lb.ID,
			Namespace: c.namespace,
			Labels: map[string]string{
				"user-id":   lb.UserID,
				"network-id": lb.NetworkID,
			},
		},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceTypeLoadBalancer,
			Selector: selector,
			Ports:    ports,
		},
	}

	_, err := c.clientset.CoreV1().Services(c.namespace).Create(ctx, svc, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create load balancer service: %w", err)
	}
	return nil
}

// DeleteLoadBalancer deletes a load balancer
func (c *K8sClient) DeleteLoadBalancer(ctx context.Context, lbID string) error {
	c.logger.Info("deleting load balancer in K8s", "id", lbID)

	err := c.clientset.CoreV1().Services(c.namespace).Delete(ctx, lbID, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete load balancer service: %w", err)
	}
	return nil
}

// UpdateLoadBalancer updates a load balancer
func (c *K8sClient) UpdateLoadBalancer(ctx context.Context, lb *types.LoadBalancer) error {
	c.logger.Info("updating load balancer in K8s", "id", lb.ID)

	svc, err := c.clientset.CoreV1().Services(c.namespace).Get(ctx, lb.ID, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get load balancer service: %w", err)
	}

	svc.Spec.Ports = []corev1.ServicePort{
		{
			Name:     lb.Protocol,
			Port:     int32(lb.Port),
			Protocol: corev1.Protocol(strings.ToUpper(lb.Protocol)),
		},
	}

	_, err = c.clientset.CoreV1().Services(c.namespace).Update(ctx, svc, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update load balancer service: %w", err)
	}
	return nil
}

// GetLoadBalancer gets a load balancer
func (c *K8sClient) GetLoadBalancer(ctx context.Context, lbID string) (*types.LoadBalancer, error) {
	c.logger.Info("getting load balancer in K8s", "id", lbID)

	svc, err := c.clientset.CoreV1().Services(c.namespace).Get(ctx, lbID, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get load balancer service: %w", err)
	}

	var vip string
	if len(svc.Status.LoadBalancer.Ingress) > 0 {
		vip = svc.Status.LoadBalancer.Ingress[0].IP
	}

	port := 80
	protocol := "tcp"
	if len(svc.Spec.Ports) > 0 {
		port = int(svc.Spec.Ports[0].Port)
		protocol = strings.ToLower(string(svc.Spec.Ports[0].Protocol))
	}

	return &types.LoadBalancer{
		ID:        svc.Name,
		UserID:    svc.Labels["user-id"],
		Name:      svc.Name,
		NetworkID: svc.Labels["network-id"],
		VIP:       vip,
		Port:      port,
		Protocol:  protocol,
		IsEnabled: true,
	}, nil
}

// ListLoadBalancers lists load balancers
func (c *K8sClient) ListLoadBalancers(ctx context.Context, userID string) ([]*types.LoadBalancer, error) {
	c.logger.Info("listing load balancers in K8s", "user", userID)

	svcs, err := c.clientset.CoreV1().Services(c.namespace).List(ctx, metav1.ListOptions{
		FieldSelector: "type=LoadBalancer",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list load balancer services: %w", err)
	}

	var lbs []*types.LoadBalancer
	for _, svc := range svcs.Items {
		if userID != "" && svc.Labels["user-id"] != userID {
			continue
		}

		var vip string
		if len(svc.Status.LoadBalancer.Ingress) > 0 {
			vip = svc.Status.LoadBalancer.Ingress[0].IP
		}

		port := 80
		protocol := "tcp"
		if len(svc.Spec.Ports) > 0 {
			port = int(svc.Spec.Ports[0].Port)
			protocol = strings.ToLower(string(svc.Spec.Ports[0].Protocol))
		}

		lbs = append(lbs, &types.LoadBalancer{
			ID:        svc.Name,
			UserID:    svc.Labels["user-id"],
			Name:      svc.Name,
			NetworkID: svc.Labels["network-id"],
			VIP:       vip,
			Port:      port,
			Protocol:  protocol,
			IsEnabled: true,
		})
	}

	return lbs, nil
}

// AllocateVIP allocates a virtual IP
func (c *K8sClient) AllocateVIP(ctx context.Context, networkID string) (string, error) {
	c.logger.Info("allocating VIP in K8s", "network", networkID)
	// Simple counter-based VIP allocation in the 10.0.0.x range
	c.ipMu.Lock()
	defer c.ipMu.Unlock()
	offset := len(c.ipAllocations)%254 + 1
	return fmt.Sprintf("10.0.0.%d", offset), nil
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
  labels:
    vm-id: %s
    user-id: %s
spec:
  running: true
  template:
    metadata:
      labels:
        vm-id: %s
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
`, vm.ID, vm.Namespace, vm.ID, vm.UserID, vm.ID, vm.CPU, vm.Memory, pvcName, vm.Name)
}

func (c *K8sClient) applyManifest(ctx context.Context, namespace string, manifest string) error {
	// Parse YAML manifest
	jsonBytes, err := yaml.YAMLToJSON([]byte(strings.TrimSpace(manifest)))
	if err != nil {
		return fmt.Errorf("failed to convert YAML to JSON: %w", err)
	}

	obj := &unstructured.Unstructured{}
	if err := obj.UnmarshalJSON(jsonBytes); err != nil {
		return fmt.Errorf("failed to unmarshal manifest: %w", err)
	}

	if namespace != "" {
		obj.SetNamespace(namespace)
	}

	gvk := obj.GetObjectKind().GroupVersionKind()
	gvr, err := kindToGVR(gvk.Kind, gvk.Group, gvk.Version)
	if err != nil {
		return err
	}

	_, err = c.dynamicClient.Resource(gvr).Namespace(obj.GetNamespace()).Create(ctx, obj, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create resource %s/%s: %w", gvk.Kind, obj.GetName(), err)
	}

	c.logger.Info("manifest applied", "kind", gvk.Kind, "name", obj.GetName(), "namespace", obj.GetNamespace())
	return nil
}

func kindToGVR(kind, group, version string) (schema.GroupVersionResource, error) {
	resourceName := strings.ToLower(kind) + "s"

	switch kind {
	case "VirtualMachine":
		return schema.GroupVersionResource{Group: group, Version: version, Resource: "virtualmachines"}, nil
	case "VirtualMachineInstance":
		return schema.GroupVersionResource{Group: group, Version: version, Resource: "virtualmachineinstances"}, nil
	case "VirtualMachineSnapshot":
		return schema.GroupVersionResource{Group: group, Version: version, Resource: "virtualmachinesnapshots"}, nil
	case "VirtualMachineRestore":
		return schema.GroupVersionResource{Group: group, Version: version, Resource: "virtualmachinerestores"}, nil
	case "VirtualMachineInstanceMigration":
		return schema.GroupVersionResource{Group: group, Version: version, Resource: "virtualmachineinstancemigrations"}, nil
	case "PersistentVolumeClaim":
		return schema.GroupVersionResource{Group: "", Version: "v1", Resource: "persistentvolumeclaims"}, nil
	case "Service":
		return schema.GroupVersionResource{Group: "", Version: "v1", Resource: "services"}, nil
	case "Deployment":
		return schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}, nil
	case "Pod":
		return schema.GroupVersionResource{Group: "", Version: "v1", Resource: "pods"}, nil
	case "ConfigMap":
		return schema.GroupVersionResource{Group: "", Version: "v1", Resource: "configmaps"}, nil
	case "Secret":
		return schema.GroupVersionResource{Group: "", Version: "v1", Resource: "secrets"}, nil
	case "NetworkPolicy":
		return schema.GroupVersionResource{Group: "networking.k8s.io", Version: "v1", Resource: "networkpolicies"}, nil
	case "Ingress":
		return schema.GroupVersionResource{Group: "networking.k8s.io", Version: "v1", Resource: "ingresses"}, nil
	}

	return schema.GroupVersionResource{Group: group, Version: version, Resource: resourceName}, nil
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

	snapshots, err := c.dynamicClient.Resource(c.vmSnapshotGVR()).Namespace(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("vm-id=%s", vmID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list VM snapshots: %w", err)
	}

	var result []*SnapshotInfo
	for _, s := range snapshots.Items {
		status, _, _ := unstructured.NestedString(s.Object, "status", "phase")
		if status == "" {
			status = "unknown"
		}
		result = append(result, &SnapshotInfo{
			ID:     s.GetName(),
			VMID:   vmID,
			Name:   s.GetName(),
			Status: status,
		})
	}

	return result, nil
}

// VMMetricsData represents VM metrics from KubeVirt
type VMMetricsData struct {
	CPUUsage         float64
	CPUTime          int64
	MemoryUsage      float64
	MemoryUsed       int64
	MemoryTotal      int64
	DiskReadBytes    int64
	DiskWriteBytes   int64
	DiskReadIOPS     int64
	DiskWriteIOPS    int64
	NetworkRxBytes   int64
	NetworkTxBytes   int64
	NetworkRxPackets int64
	NetworkTxPackets int64
}

// GetVMMetrics gets VM metrics from KubeVirt
func (c *K8sClient) GetVMMetrics(ctx context.Context, vmID string) (*VMMetricsData, error) {
	c.logger.Info("getting VM metrics from K8s", "id", vmID)

	// In production, this would query KubeVirt metrics API or Prometheus
	// For now, return mock data
	return &VMMetricsData{
		CPUUsage:         25.5,
		CPUTime:          1000000000,
		MemoryUsage:      40.0,
		MemoryUsed:       2147483648,
		MemoryTotal:      4294967296,
		DiskReadBytes:    10485760,
		DiskWriteBytes:   5242880,
		DiskReadIOPS:     100,
		DiskWriteIOPS:    50,
		NetworkRxBytes:   1048576,
		NetworkTxBytes:   2097152,
		NetworkRxPackets: 1000,
		NetworkTxPackets: 2000,
	}, nil
}
