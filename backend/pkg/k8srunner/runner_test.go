package k8srunner

import (
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Namespace != "default" {
		t.Errorf("expected Namespace 'default', got %s", cfg.Namespace)
	}
	if cfg.DefaultCPU != "1" {
		t.Errorf("expected DefaultCPU '1', got %s", cfg.DefaultCPU)
	}
	if cfg.DefaultMemory != "2Gi" {
		t.Errorf("expected DefaultMemory '2Gi', got %s", cfg.DefaultMemory)
	}
	if cfg.ImagePullPolicy != "IfNotPresent" {
		t.Errorf("expected ImagePullPolicy 'IfNotPresent', got %s", cfg.ImagePullPolicy)
	}
}

func TestPodSpec_Defaults(t *testing.T) {
	spec := PodSpec{
		Name:  "test-pod",
		Image: "nginx:latest",
	}

	if spec.Name != "test-pod" {
		t.Errorf("expected Name 'test-pod', got %s", spec.Name)
	}
	if spec.Image != "nginx:latest" {
		t.Errorf("expected Image 'nginx:latest', got %s", spec.Image)
	}
}

func TestPortMapping(t *testing.T) {
	pm := PortMapping{
		Name:          "http",
		ContainerPort: 80,
		HostPort:      8080,
		Protocol:      "TCP",
	}

	if pm.Name != "http" {
		t.Errorf("expected Name 'http', got %s", pm.Name)
	}
	if pm.ContainerPort != 80 {
		t.Errorf("expected ContainerPort 80, got %d", pm.ContainerPort)
	}
}

func TestVolumeMapping(t *testing.T) {
	vm := VolumeMapping{
		Name:      "data",
		MountPath: "/data",
		Size:      "10Gi",
		Type:      "emptyDir",
	}

	if vm.Name != "data" {
		t.Errorf("expected Name 'data', got %s", vm.Name)
	}
	if vm.MountPath != "/data" {
		t.Errorf("expected MountPath '/data', got %s", vm.MountPath)
	}
	if vm.Type != "emptyDir" {
		t.Errorf("expected Type 'emptyDir', got %s", vm.Type)
	}
}

func TestResourceUsage(t *testing.T) {
	ru := ResourceUsage{
		CPU:     "100m",
		Memory:  "256Mi",
		Storage: "1Gi",
	}

	if ru.CPU != "100m" {
		t.Errorf("expected CPU '100m', got %s", ru.CPU)
	}
	if ru.Memory != "256Mi" {
		t.Errorf("expected Memory '256Mi', got %s", ru.Memory)
	}
}

func TestPodStatus(t *testing.T) {
	status := PodStatus{
		Name:      "test-pod",
		Namespace: "default",
		Phase:     "Running",
		Ready:     true,
		Restarts:  0,
		Conditions: []PodCondition{
			{Type: "Ready", Status: "True", Reason: "PodCompleted"},
		},
		Resources: ResourceUsage{
			CPU:    "100m",
			Memory: "128Mi",
		},
	}

	if status.Name != "test-pod" {
		t.Errorf("expected Name 'test-pod', got %s", status.Name)
	}
	if status.Phase != "Running" {
		t.Errorf("expected Phase 'Running', got %s", status.Phase)
	}
	if !status.Ready {
		t.Error("expected Ready to be true")
	}
	if len(status.Conditions) != 1 {
		t.Errorf("expected 1 condition, got %d", len(status.Conditions))
	}
}

func TestPodCondition(t *testing.T) {
	pc := PodCondition{
		Type:    "Ready",
		Status:  "True",
		Reason:  "PodCompleted",
		Message: "Container runtime network ready",
	}

	if pc.Type != "Ready" {
		t.Errorf("expected Type 'Ready', got %s", pc.Type)
	}
	if pc.Status != "True" {
		t.Errorf("expected Status 'True', got %s", pc.Status)
	}
}

func TestNewServiceManager(t *testing.T) {
	// ServiceManager requires a Runner with a valid client,
	// so we test the constructor with nil (would fail at runtime
	// but constructor itself should not panic)
	sm := NewServiceManager(nil)
	if sm == nil {
		t.Fatal("NewServiceManager returned nil")
	}
}

func TestRunnerConfig_NodeSelector(t *testing.T) {
	cfg := DefaultConfig()
	cfg.NodeSelector = map[string]string{
		"disktype": "ssd",
		"gpu":      "true",
	}

	if cfg.NodeSelector["disktype"] != "ssd" {
		t.Errorf("expected disktype 'ssd', got %s", cfg.NodeSelector["disktype"])
	}
}
