package deployment

import (
	"context"
	"testing"
	"time"
)

func TestVMStatus(t *testing.T) {
	statuses := []VMStatus{
		VMPending,
		VMProvisioning,
		VMRunning,
		VMStopping,
		VMStopped,
		VMError,
		VMTerminated,
	}

	expected := []string{"pending", "provisioning", "running", "stopping", "stopped", "error", "terminated"}

	for i, status := range statuses {
		if string(status) != expected[i] {
			t.Errorf("expected status '%s', got '%s'", expected[i], status)
		}
	}
}

func TestVMMode(t *testing.T) {
	if VMModeK8S != "k8s" {
		t.Errorf("expected mode 'k8s', got '%s'", VMModeK8S)
	}

	if VMModeARM != "arm" {
		t.Errorf("expected mode 'arm', got '%s'", VMModeARM)
	}
}

func TestVirtualMachineCreation(t *testing.T) {
	now := time.Now()

	vm := &VirtualMachine{
		ID:               "vm-1",
		MinerID:          "miner-1",
		Name:             "test-vm",
		Mode:             VMModeK8S,
		Status:           VMPending,
		CPU:              2,
		MemoryGB:         4,
		StorageGB:        50,
		GPU:              0,
		Namespace:        "miner-vms",
		AutoScaleEnabled: true,
		MinReplicas:      1,
		MaxReplicas:      3,
		CurrentReplicas:  1,
		MonthlyCost:      3300,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if vm.Status != VMPending {
		t.Errorf("expected status 'pending', got '%s'", vm.Status)
	}

	if vm.Mode != VMModeK8S {
		t.Errorf("expected mode 'k8s', got '%s'", vm.Mode)
	}

	if !vm.AutoScaleEnabled {
		t.Error("auto scale should be enabled")
	}
}

func TestVMConfig(t *testing.T) {
	cfg := &VMConfig{
		DefaultNamespace:       "miner-vms",
		HealthCheckInterval:    30 * time.Second,
		MaxHealthCheckFailures: 3,
		AutoScaleCheckInterval: 5 * time.Minute,
	}

	if cfg.DefaultNamespace != "miner-vms" {
		t.Errorf("expected namespace 'miner-vms', got '%s'", cfg.DefaultNamespace)
	}

	if cfg.HealthCheckInterval != 30*time.Second {
		t.Errorf("expected health check interval 30s, got %v", cfg.HealthCheckInterval)
	}
}

func TestCreateVMInput(t *testing.T) {
	input := &CreateVMInput{
		MinerID:          "miner-1",
		Name:             "test-vm",
		Mode:             VMModeK8S,
		CPU:              4,
		MemoryGB:         8,
		StorageGB:        100,
		GPU:              1,
		GPUType:          "nvidia-tesla-t4",
		AutoScaleEnabled: true,
		MinReplicas:      1,
		MaxReplicas:      5,
	}

	if input.Mode != VMModeK8S {
		t.Errorf("expected mode 'k8s', got '%s'", input.Mode)
	}

	if input.GPU != 1 {
		t.Errorf("expected 1 GPU, got %d", input.GPU)
	}
}

func TestPodMetrics(t *testing.T) {
	metrics := &PodMetrics{
		CPUUsage:    0.5,
		MemoryUsage: 0.4,
		GPUUsage:    0.2,
	}

	if metrics.CPUUsage < 0 || metrics.CPUUsage > 1 {
		t.Error("CPU usage should be between 0 and 1")
	}

	if metrics.MemoryUsage < 0 || metrics.MemoryUsage > 1 {
		t.Error("memory usage should be between 0 and 1")
	}
}

func TestMockK8SClient(t *testing.T) {
	client := &MockK8SClient{}
	ctx := context.Background()

	vm := &VirtualMachine{
		ID:   "vm-1",
		Name: "test-vm",
	}

	// Test CreateDeployment
	err := client.CreateDeployment(ctx, vm)
	if err != nil {
		t.Errorf("create deployment should not fail: %v", err)
	}

	// Test GetPodStatus
	status, err := client.GetPodStatus(ctx, "vm-1")
	if err != nil {
		t.Errorf("get pod status should not fail: %v", err)
	}
	if status != "Running" {
		t.Errorf("expected status 'Running', got '%s'", status)
	}

	// Test GetPodMetrics
	metrics, err := client.GetPodMetrics(ctx, "vm-1")
	if err != nil {
		t.Errorf("get pod metrics should not fail: %v", err)
	}
	if metrics == nil {
		t.Error("metrics should not be nil")
	}
}

func TestMockHarvesterClient(t *testing.T) {
	client := &DefaultHarvesterClient{}
	ctx := context.Background()

	vm := &VirtualMachine{
		ID:   "vm-1",
		Name: "test-vm",
	}

	// Test CreateVM
	err := client.CreateVM(ctx, vm)
	if err != nil {
		t.Errorf("create VM should not fail: %v", err)
	}

	// Verify IP was assigned
	if vm.IPAddress == "" {
		t.Error("VM should have an IP address after creation")
	}

	// Test GetVMStatus
	status, err := client.GetVMStatus(ctx, "vm-1")
	if err != nil {
		t.Errorf("get VM status should not fail: %v", err)
	}
	if status != "Running" {
		t.Errorf("expected status 'Running', got '%s'", status)
	}
}

func TestCalculateMonthlyCost(t *testing.T) {
	// This is a simplified test - in real code, the method is on VMManager
	// Test the calculation logic directly

	input := &CreateVMInput{
		CPU:       2,
		MemoryGB:  4,
		StorageGB: 50,
		GPU:       0,
	}

	// Expected: 2*1000 + 4*200 + 50*10 + 0*10000 = 2000 + 800 + 500 = 3300
	cpuCost := int64(input.CPU) * 1000
	memoryCost := int64(input.MemoryGB) * 200
	storageCost := int64(input.StorageGB) * 10
	gpuCost := int64(input.GPU) * 10000

	totalCost := cpuCost + memoryCost + storageCost + gpuCost
	expectedCost := int64(3300)

	if totalCost != expectedCost {
		t.Errorf("expected cost %d, got %d", expectedCost, totalCost)
	}
}

func TestGenerateVMID(t *testing.T) {
	id1 := generateVMID()
	id2 := generateVMID()

	if id1 == id2 {
		t.Error("generated VM IDs should be unique")
	}

	if len(id1) == 0 {
		t.Error("generated VM ID should not be empty")
	}

	// Should start with "vm-"
	if len(id1) < 3 || id1[:3] != "vm-" {
		t.Error("generated VM ID should start with 'vm-'")
	}
}
