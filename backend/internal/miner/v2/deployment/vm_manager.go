// Package deployment provides Harvester VM management for miner v2
package deployment

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// VMStatus represents the status of a VM
type VMStatus string

const (
	VMPending     VMStatus = "pending"
	VMProvisioning VMStatus = "provisioning"
	VMRunning     VMStatus = "running"
	VMStopping    VMStatus = "stopping"
	VMStopped     VMStatus = "stopped"
	VMError       VMStatus = "error"
	VMTerminated  VMStatus = "terminated"
)

// VMMode represents the deployment mode
type VMMode string

const (
	VMModeK8S VMMode = "k8s"
	VMModeARM VMMode = "arm"
)

// VirtualMachine represents a Harvester VM instance
type VirtualMachine struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	MinerID     string    `json:"miner_id" gorm:"index;not null"`
	Name        string    `json:"name" gorm:"not null"`
	Mode        VMMode    `json:"mode" gorm:"not null"` // k8s or arm
	Status      VMStatus  `json:"status" gorm:"index;default:'pending'"`

	// Resource configuration
	CPU         int       `json:"cpu" gorm:"default:2"`
	MemoryGB    int       `json:"memory_gb" gorm:"default:4"`
	StorageGB   int       `json:"storage_gb" gorm:"default:50"`
	GPU         int       `json:"gpu" gorm:"default:0"`
	GPUType     string    `json:"gpu_type"`

	// Network configuration
	IPAddress   string    `json:"ip_address"`
	Domain      string    `json:"domain"`
	FRPNodeID   string    `json:"frp_node_id"`

	// K8S specific
	Namespace   string    `json:"namespace"`
	PodName     string    `json:"pod_name"`
	NodeName    string    `json:"node_name"`

	// Health check
	HealthStatus string   `json:"health_status" gorm:"default:'unknown'"`
	LastHealthCheck time.Time `json:"last_health_check"`
	FailedHealthChecks int `json:"failed_health_checks" gorm:"default:0"`

	// Auto-scaling
	AutoScaleEnabled bool  `json:"auto_scale_enabled" gorm:"default:false"`
	MinReplicas      int32 `json:"min_replicas" gorm:"default:1"`
	MaxReplicas      int32 `json:"max_replicas" gorm:"default:3"`
	CurrentReplicas  int32 `json:"current_replicas" gorm:"default:1"`

	// Cost tracking
	MonthlyCost   int64     `json:"monthly_cost"` // in cents
	HourlyRate    float64   `json:"hourly_rate"`
	TotalRuntime  int64     `json:"total_runtime"` // in minutes

	// Timestamps
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	StartedAt     *time.Time `json:"started_at"`
	StoppedAt     *time.Time `json:"stopped_at"`
}

// VMManager manages virtual machines for miners
type VMManager struct {
	db       *gorm.DB
	logger   *slog.Logger
	config   *VMConfig

	mu       sync.RWMutex
	vms      map[string]*VirtualMachine // vmID -> VM
	byMiner  map[string][]*VirtualMachine // minerID -> VMs

	// Sub-components
	k8sClient    K8SClient
	harvesterClient HarvesterClient

	stopCh chan struct{}
}

// VMConfig holds VM manager configuration
type VMConfig struct {
	DefaultNamespace string
	HealthCheckInterval time.Duration
	MaxHealthCheckFailures int
	AutoScaleCheckInterval time.Duration
}

// K8SClient interface for Kubernetes operations
type K8SClient interface {
	CreateDeployment(ctx context.Context, vm *VirtualMachine) error
	DeleteDeployment(ctx context.Context, vmID string) error
	ScaleDeployment(ctx context.Context, vmID string, replicas int32) error
	GetPodStatus(ctx context.Context, vmID string) (string, error)
	GetPodMetrics(ctx context.Context, vmID string) (*PodMetrics, error)
}

// HarvesterClient interface for Harvester operations
type HarvesterClient interface {
	CreateVM(ctx context.Context, vm *VirtualMachine) error
	DeleteVM(ctx context.Context, vmID string) error
	StartVM(ctx context.Context, vmID string) error
	StopVM(ctx context.Context, vmID string) error
	GetVMStatus(ctx context.Context, vmID string) (string, error)
}

// PodMetrics holds pod resource metrics
type PodMetrics struct {
	CPUUsage    float64
	MemoryUsage float64
	GPUUsage    float64
}

// NewVMManager creates a new VM manager
func NewVMManager(cfg *VMConfig, db *gorm.DB, logger *slog.Logger, k8s K8SClient, harvester HarvesterClient) (*VMManager, error) {
	if cfg.DefaultNamespace == "" {
		cfg.DefaultNamespace = "miner-vms"
	}
	if cfg.HealthCheckInterval == 0 {
		cfg.HealthCheckInterval = 30 * time.Second
	}
	if cfg.MaxHealthCheckFailures == 0 {
		cfg.MaxHealthCheckFailures = 3
	}
	if cfg.AutoScaleCheckInterval == 0 {
		cfg.AutoScaleCheckInterval = 5 * time.Minute
	}

	m := &VMManager{
		db:              db,
		logger:          logger,
		config:          cfg,
		vms:             make(map[string]*VirtualMachine),
		byMiner:         make(map[string][]*VirtualMachine),
		k8sClient:       k8s,
		harvesterClient: harvester,
		stopCh:          make(chan struct{}),
	}

	// Load VMs from database
	if err := m.loadVMs(); err != nil {
		return nil, err
	}

	return m, nil
}

// CreateVMInput represents input for creating a VM
type CreateVMInput struct {
	MinerID     string
	Name        string
	Mode        VMMode
	CPU         int
	MemoryGB    int
	StorageGB   int
	GPU         int
	GPUType     string
	AutoScaleEnabled bool
	MinReplicas int32
	MaxReplicas int32
}

// CreateVM creates a new virtual machine
func (m *VMManager) CreateVM(ctx context.Context, input *CreateVMInput) (*VirtualMachine, error) {
	// Validate input
	if input.MinerID == "" || input.Name == "" {
		return nil, errors.New("miner_id and name are required")
	}
	if input.Mode != VMModeK8S && input.Mode != VMModeARM {
		return nil, errors.New("invalid mode, must be k8s or arm")
	}

	// Set defaults
	if input.CPU == 0 {
		input.CPU = 2
	}
	if input.MemoryGB == 0 {
		input.MemoryGB = 4
	}
	if input.StorageGB == 0 {
		input.StorageGB = 50
	}

	vm := &VirtualMachine{
		ID:               generateVMID(),
		MinerID:          input.MinerID,
		Name:             input.Name,
		Mode:             input.Mode,
		Status:           VMPending,
		CPU:              input.CPU,
		MemoryGB:         input.MemoryGB,
		StorageGB:        input.StorageGB,
		GPU:              input.GPU,
		GPUType:          input.GPUType,
		Namespace:        m.config.DefaultNamespace,
		AutoScaleEnabled: input.AutoScaleEnabled,
		MinReplicas:      input.MinReplicas,
		MaxReplicas:      input.MaxReplicas,
		CurrentReplicas:  1,
		MonthlyCost:      m.calculateMonthlyCost(input),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Save to database
	if err := m.db.Create(vm).Error; err != nil {
		return nil, fmt.Errorf("failed to create VM record: %w", err)
	}

	// Add to in-memory maps
	m.mu.Lock()
	m.vms[vm.ID] = vm
	m.byMiner[vm.MinerID] = append(m.byMiner[vm.MinerID], vm)
	m.mu.Unlock()

	// Start provisioning
	go m.provisionVM(vm)

	m.logger.Info("VM created", "vm_id", vm.ID, "miner_id", vm.MinerID, "mode", vm.Mode)
	return vm, nil
}

// provisionVM provisions the VM based on mode
func (m *VMManager) provisionVM(vm *VirtualMachine) {
	// Create a background context with timeout for provisioning
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Update status
	m.updateVMStatus(vm.ID, VMProvisioning)

	var err error
	if vm.Mode == VMModeK8S {
		err = m.k8sClient.CreateDeployment(ctx, vm)
	} else {
		err = m.harvesterClient.CreateVM(ctx, vm)
	}

	if err != nil {
		m.logger.Error("failed to provision VM", "vm_id", vm.ID, "error", err)
		m.updateVMStatus(vm.ID, VMError)
		return
	}

	// Wait for VM to be ready
	time.Sleep(10 * time.Second)

	// Check health
	if err := m.checkVMHealth(vm); err != nil {
		m.logger.Error("VM health check failed after provisioning", "vm_id", vm.ID, "error", err)
		m.updateVMStatus(vm.ID, VMError)
		return
	}

	now := time.Now()
	vm.StartedAt = &now
	m.updateVMStatus(vm.ID, VMRunning)

	m.logger.Info("VM provisioned successfully", "vm_id", vm.ID)
}

// StartVM starts a stopped VM
func (m *VMManager) StartVM(ctx context.Context, vmID string) error {
	vm, err := m.GetVM(vmID)
	if err != nil {
		return err
	}

	if vm.Status != VMStopped {
		return errors.New("VM is not stopped")
	}

	var startErr error
	if vm.Mode == VMModeK8S {
		startErr = m.k8sClient.ScaleDeployment(ctx, vmID, vm.CurrentReplicas)
	} else {
		startErr = m.harvesterClient.StartVM(ctx, vmID)
	}

	if startErr != nil {
		return fmt.Errorf("failed to start VM: %w", startErr)
	}

	now := time.Now()
	vm.StartedAt = &now
	m.updateVMStatus(vmID, VMRunning)

	return nil
}

// StopVM stops a running VM
func (m *VMManager) StopVM(ctx context.Context, vmID string) error {
	vm, err := m.GetVM(vmID)
	if err != nil {
		return err
	}

	if vm.Status != VMRunning {
		return errors.New("VM is not running")
	}

	m.updateVMStatus(vmID, VMStopping)

	var stopErr error
	if vm.Mode == VMModeK8S {
		stopErr = m.k8sClient.ScaleDeployment(ctx, vmID, 0)
	} else {
		stopErr = m.harvesterClient.StopVM(ctx, vmID)
	}

	if stopErr != nil {
		m.updateVMStatus(vmID, VMError)
		return fmt.Errorf("failed to stop VM: %w", stopErr)
	}

	// Update runtime tracking
	if vm.StartedAt != nil {
		runtime := time.Since(*vm.StartedAt).Minutes()
		vm.TotalRuntime += int64(runtime)
	}

	now := time.Now()
	vm.StoppedAt = &now
	m.updateVMStatus(vmID, VMStopped)

	return nil
}

// DeleteVM deletes a VM
func (m *VMManager) DeleteVM(ctx context.Context, vmID string) error {
	vm, err := m.GetVM(vmID)
	if err != nil {
		return err
	}

	// Stop if running
	if vm.Status == VMRunning {
		if err := m.StopVM(ctx, vmID); err != nil {
			m.logger.Warn("failed to stop VM before deletion", "vm_id", vmID, "error", err)
		}
	}

	// Delete from infrastructure
	var deleteErr error
	if vm.Mode == VMModeK8S {
		deleteErr = m.k8sClient.DeleteDeployment(ctx, vmID)
	} else {
		deleteErr = m.harvesterClient.DeleteVM(ctx, vmID)
	}

	if deleteErr != nil {
		m.logger.Error("failed to delete VM from infrastructure", "vm_id", vmID, "error", deleteErr)
		// Continue to delete from database
	}

	// Delete from database
	if err := m.db.Delete(vm).Error; err != nil {
		return fmt.Errorf("failed to delete VM record: %w", err)
	}

	// Remove from in-memory maps
	m.mu.Lock()
	delete(m.vms, vmID)
	m.removeFromMinerMap(vm.MinerID, vmID)
	m.mu.Unlock()

	m.logger.Info("VM deleted", "vm_id", vmID)
	return nil
}

// ScaleVM scales a VM's replicas
func (m *VMManager) ScaleVM(ctx context.Context, vmID string, replicas int32) error {
	vm, err := m.GetVM(vmID)
	if err != nil {
		return err
	}

	if vm.Mode != VMModeK8S {
		return errors.New("scaling is only supported for K8S mode")
	}

	if replicas < vm.MinReplicas || replicas > vm.MaxReplicas {
		return fmt.Errorf("replicas must be between %d and %d", vm.MinReplicas, vm.MaxReplicas)
	}

	if err := m.k8sClient.ScaleDeployment(ctx, vmID, replicas); err != nil {
		return fmt.Errorf("failed to scale VM: %w", err)
	}

	vm.CurrentReplicas = replicas
	m.db.Model(vm).Update("current_replicas", replicas)

	m.logger.Info("VM scaled", "vm_id", vmID, "replicas", replicas)
	return nil
}

// AutoScale performs auto-scaling based on metrics
func (m *VMManager) AutoScale(ctx context.Context, vmID string) error {
	vm, err := m.GetVM(vmID)
	if err != nil {
		return err
	}

	if !vm.AutoScaleEnabled || vm.Mode != VMModeK8S {
		return nil
	}

	metrics, err := m.k8sClient.GetPodMetrics(ctx, vmID)
	if err != nil {
		return fmt.Errorf("failed to get metrics: %w", err)
	}

	// Simple scaling logic: scale up if CPU > 70%, scale down if CPU < 30%
	var targetReplicas int32
	if metrics.CPUUsage > 0.7 && vm.CurrentReplicas < vm.MaxReplicas {
		targetReplicas = vm.CurrentReplicas + 1
	} else if metrics.CPUUsage < 0.3 && vm.CurrentReplicas > vm.MinReplicas {
		targetReplicas = vm.CurrentReplicas - 1
	} else {
		return nil // No scaling needed
	}

	return m.ScaleVM(ctx, vmID, targetReplicas)
}

// GetVM returns a VM by ID
func (m *VMManager) GetVM(vmID string) (*VirtualMachine, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	vm, ok := m.vms[vmID]
	if !ok {
		return nil, errors.New("VM not found")
	}
	return vm, nil
}

// ListVMs returns all VMs for a miner
func (m *VMManager) ListVMs(minerID string) ([]*VirtualMachine, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if minerID == "" {
		// Return all VMs
		var all []*VirtualMachine
		for _, vm := range m.vms {
			all = append(all, vm)
		}
		return all, nil
	}

	return m.byMiner[minerID], nil
}

// checkVMHealth checks the health of a VM
func (m *VMManager) checkVMHealth(vm *VirtualMachine) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var status string
	var err error
	if vm.Mode == VMModeK8S {
		status, err = m.k8sClient.GetPodStatus(ctx, vm.ID)
	} else {
		status, err = m.harvesterClient.GetVMStatus(ctx, vm.ID)
	}

	vm.LastHealthCheck = time.Now()

	if err != nil {
		vm.FailedHealthChecks++
		vm.HealthStatus = "unhealthy"

		if vm.FailedHealthChecks >= m.config.MaxHealthCheckFailures {
			m.updateVMStatus(vm.ID, VMError)
		}

		m.db.Model(vm).Updates(map[string]interface{}{
			"health_status":          vm.HealthStatus,
			"failed_health_checks":   vm.FailedHealthChecks,
			"last_health_check":      vm.LastHealthCheck,
		})

		return err
	}

	// Reset failed checks on success
	vm.FailedHealthChecks = 0
	vm.HealthStatus = status

	m.db.Model(vm).Updates(map[string]interface{}{
		"health_status":          vm.HealthStatus,
		"failed_health_checks":   0,
		"last_health_check":      vm.LastHealthCheck,
	})

	return nil
}

// updateVMStatus updates the status of a VM
func (m *VMManager) updateVMStatus(vmID string, status VMStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if vm, ok := m.vms[vmID]; ok {
		vm.Status = status
		vm.UpdatedAt = time.Now()
		m.db.Model(vm).Update("status", status)
	}
}

// removeFromMinerMap removes a VM from the miner map
func (m *VMManager) removeFromMinerMap(minerID, vmID string) {
	vms := m.byMiner[minerID]
	for i, vm := range vms {
		if vm.ID == vmID {
			m.byMiner[minerID] = append(vms[:i], vms[i+1:]...)
			break
		}
	}
}

// loadVMs loads VMs from database
func (m *VMManager) loadVMs() error {
	var vms []VirtualMachine
	if err := m.db.Find(&vms).Error; err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for i := range vms {
		m.vms[vms[i].ID] = &vms[i]
		m.byMiner[vms[i].MinerID] = append(m.byMiner[vms[i].MinerID], &vms[i])
	}

	m.logger.Info("loaded VMs", "count", len(vms))
	return nil
}

// calculateMonthlyCost calculates the monthly cost based on resources
func (m *VMManager) calculateMonthlyCost(input *CreateVMInput) int64 {
	// Base cost per CPU core: $10/month
	cpuCost := int64(input.CPU) * 1000 // $10 = 1000 cents

	// Memory cost: $2/GB/month
	memoryCost := int64(input.MemoryGB) * 200 // $2 = 200 cents

	// Storage cost: $0.10/GB/month
	storageCost := int64(input.StorageGB) * 10 // $0.10 = 10 cents

	// GPU cost: $100/GPU/month
	gpuCost := int64(input.GPU) * 10000 // $100 = 10000 cents

	return cpuCost + memoryCost + storageCost + gpuCost
}

// StartHealthChecks starts the health check background job
func (m *VMManager) StartHealthChecks() error {
	ticker := time.NewTicker(m.config.HealthCheckInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				m.performHealthChecks()
			case <-m.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
	m.logger.Info("VM health checks started", "interval", m.config.HealthCheckInterval)
	return nil
}

// StartAutoScaling starts the auto-scaling background job
func (m *VMManager) StartAutoScaling() error {
	ticker := time.NewTicker(m.config.AutoScaleCheckInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				m.performAutoScaling()
			case <-m.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
	m.logger.Info("VM auto-scaling started", "interval", m.config.AutoScaleCheckInterval)
	return nil
}

// performHealthChecks performs health checks on all running VMs
func (m *VMManager) performHealthChecks() {
	m.mu.RLock()
	vms := make([]*VirtualMachine, 0, len(m.vms))
	for _, vm := range m.vms {
		if vm.Status == VMRunning {
			vms = append(vms, vm)
		}
	}
	m.mu.RUnlock()

	for _, vm := range vms {
		if err := m.checkVMHealth(vm); err != nil {
			m.logger.Warn("VM health check failed", "vm_id", vm.ID, "error", err)
		}
	}
}

// performAutoScaling performs auto-scaling for all VMs
func (m *VMManager) performAutoScaling() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	m.mu.RLock()
	vms := make([]*VirtualMachine, 0, len(m.vms))
	for _, vm := range m.vms {
		if vm.Status == VMRunning && vm.AutoScaleEnabled {
			vms = append(vms, vm)
		}
	}
	m.mu.RUnlock()

	for _, vm := range vms {
		if err := m.AutoScale(ctx, vm.ID); err != nil {
			m.logger.Warn("auto-scaling failed", "vm_id", vm.ID, "error", err)
		}
	}
}

// Stop stops all background jobs
func (m *VMManager) Stop() {
	close(m.stopCh)
}

// generateVMID generates a unique VM ID
func generateVMID() string {
	return fmt.Sprintf("vm-%d-%s", time.Now().Unix(), randomString(8))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
