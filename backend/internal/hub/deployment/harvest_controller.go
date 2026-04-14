// Package deployment provides Harvest VM deployment controller
package deployment

import (
	"context"
	"fmt"
	"os"
	"time"
)

// HarvestController implements DeploymentController for Harvest VMs
type HarvestController struct {
	client HarvestClient
}

// HarvestClient interface for Harvest integration
type HarvestClient interface {
	CreateVM(ctx context.Context, req *HarvestVMRequest) (*HarvestVM, error)
	DeleteVM(ctx context.Context, vmID string) error
	StartVM(ctx context.Context, vmID string) error
	StopVM(ctx context.Context, vmID string, force bool) error
	GetVM(ctx context.Context, vmID string) (*HarvestVM, error)
	GetVMLogs(ctx context.Context, vmID string, lines int) ([]string, error)
	GetVMMetrics(ctx context.Context, vmID string) (*HarvestVMMetrics, error)
	ListNodes(ctx context.Context, region string) ([]HarvestNode, error)
}

// HarvestVMRequest represents a Harvest VM creation request
type HarvestVMRequest struct {
	Name         string
	CPU          int    // cores
	Memory       int    // MB
	Storage      int    // GB
	Image        string // VM image
	UserData     string // cloud-init user data
	SSHKeyIDs    []string
	NetworkID    string
	NodeID       string
	Region       string
	Labels       map[string]string
}

// HarvestVM represents a Harvest VM
type HarvestVM struct {
	ID           string
	Name         string
	Status       string // running, stopped, creating, deleting
	IP           string
	PrivateIP    string
	NodeID       string
	Region       string
	CPU          int
	Memory       int
	Storage      int
	CreatedAt    time.Time
	StartedAt    *time.Time
	StoppedAt    *time.Time
}

// HarvestVMMetrics represents VM metrics
type HarvestVMMetrics struct {
	CPUUsage     float64
	MemoryUsage  float64
	DiskUsage    float64
	NetworkIn    uint64
	NetworkOut   uint64
	Timestamp    time.Time
}

// HarvestNode represents a Harvest node
type HarvestNode struct {
	ID           string
	Name         string
	Region       string
	Status       string
	CapacityCPU  int
	CapacityMem  int
	UsedCPU      int
	UsedMem      int
	Labels       map[string]string
}

// NewHarvestController creates a new Harvest controller
func NewHarvestController(client HarvestClient) *HarvestController {
	return &HarvestController{client: client}
}

// Start creates and starts a VM for the deployment
func (c *HarvestController) Start(ctx context.Context, deployment *AgentDeployment) error {
	if c.client == nil {
		return fmt.Errorf("harvest client not configured")
	}

	// Generate cloud-init user data
	userData := c.generateUserData(deployment)

	// Create VM request
	req := &HarvestVMRequest{
		Name:    fmt.Sprintf("agent-%s-%s", deployment.Name, deployment.ID[:8]),
		CPU:     parseCPU(deployment.Resources.CPU),
		Memory:  parseMemory(deployment.Resources.Memory),
		Storage: parseStorage(deployment.Resources.Storage),
		Image:   c.getAgentImage(deployment.AgentType),
		UserData: userData,
		NodeID:   deployment.TargetNodeID,
		Region:   deployment.TargetRegion,
		Labels: map[string]string{
			"agent-id":       deployment.AgentID,
			"deployment-id":  deployment.ID,
			"user-id":        deployment.UserID,
			"workspace-id":   deployment.WorkspaceID,
			"workbench":      deployment.Workbench,
			"agent-type":     string(deployment.AgentType),
		},
	}

	// Create VM
	vm, err := c.client.CreateVM(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to create VM: %w", err)
	}

	// Update runtime info
	deployment.RuntimeInfo.ContainerID = vm.ID
	deployment.RuntimeInfo.NodeName = vm.NodeID
	deployment.RuntimeInfo.ExternalIP = vm.IP
	deployment.RuntimeInfo.PodIP = vm.PrivateIP

	return nil
}

// Stop stops the VM
func (c *HarvestController) Stop(ctx context.Context, deployment *AgentDeployment, force bool) error {
	if c.client == nil {
		return fmt.Errorf("harvest client not configured")
	}

	vmID := deployment.RuntimeInfo.ContainerID
	if vmID == "" {
		return fmt.Errorf("VM ID not found")
	}

	if err := c.client.StopVM(ctx, vmID, force); err != nil {
		return fmt.Errorf("failed to stop VM: %w", err)
	}

	return nil
}

// Delete deletes the VM
func (c *HarvestController) Delete(ctx context.Context, deployment *AgentDeployment) error {
	if c.client == nil {
		return nil // No-op if client not configured
	}

	vmID := deployment.RuntimeInfo.ContainerID
	if vmID == "" {
		return nil // Nothing to delete
	}

	if err := c.client.DeleteVM(ctx, vmID); err != nil {
		return fmt.Errorf("failed to delete VM: %w", err)
	}

	return nil
}

// GetStatus gets the VM status
func (c *HarvestController) GetStatus(ctx context.Context, deployment *AgentDeployment) (DeploymentStatus, *RuntimeInfo, error) {
	if c.client == nil {
		return DeploymentStatusUnknown, nil, fmt.Errorf("harvest client not configured")
	}

	vmID := deployment.RuntimeInfo.ContainerID
	if vmID == "" {
		return DeploymentStatusUnknown, nil, fmt.Errorf("VM ID not found")
	}

	vm, err := c.client.GetVM(ctx, vmID)
	if err != nil {
		return DeploymentStatusFailed, nil, err
	}

	// Map VM status to deployment status
	var status DeploymentStatus
	switch vm.Status {
	case "running":
		status = DeploymentStatusRunning
	case "stopped":
		status = DeploymentStatusStopped
	case "creating":
		status = DeploymentStatusCreating
	case "deleting":
		status = DeploymentStatusDeleting
	case "failed":
		status = DeploymentStatusFailed
	default:
		status = DeploymentStatusUnknown
	}

	// Update runtime info
	runtimeInfo := &RuntimeInfo{
		ContainerID: vm.ID,
		NodeName:    vm.NodeID,
		ExternalIP:  vm.IP,
		PodIP:       vm.PrivateIP,
		StartedAt:   vm.StartedAt,
	}

	return status, runtimeInfo, nil
}

// GetLogs gets VM logs
func (c *HarvestController) GetLogs(ctx context.Context, deployment *AgentDeployment, lines int) ([]DeploymentLog, error) {
	if c.client == nil {
		return nil, fmt.Errorf("harvest client not configured")
	}

	vmID := deployment.RuntimeInfo.ContainerID
	if vmID == "" {
		return nil, fmt.Errorf("VM ID not found")
	}

	logLines, err := c.client.GetVMLogs(ctx, vmID, lines)
	if err != nil {
		return nil, err
	}

	// Convert to DeploymentLog format
	logs := make([]DeploymentLog, len(logLines))
	for i, line := range logLines {
		logs[i] = DeploymentLog{
			Timestamp: time.Now(),
			Level:     "info",
			Message:   line,
			Source:    "vm",
		}
	}

	return logs, nil
}

// GetMetrics gets VM metrics
func (c *HarvestController) GetMetrics(ctx context.Context, deployment *AgentDeployment) (map[string]interface{}, error) {
	if c.client == nil {
		return nil, fmt.Errorf("harvest client not configured")
	}

	vmID := deployment.RuntimeInfo.ContainerID
	if vmID == "" {
		return nil, fmt.Errorf("VM ID not found")
	}

	metrics, err := c.client.GetVMMetrics(ctx, vmID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"cpu_usage":     metrics.CPUUsage,
		"memory_usage":  metrics.MemoryUsage,
		"disk_usage":    metrics.DiskUsage,
		"network_in":    metrics.NetworkIn,
		"network_out":   metrics.NetworkOut,
		"timestamp":     metrics.Timestamp,
	}, nil
}

// GetNodes gets available Harvest nodes
func (c *HarvestController) GetNodes(ctx context.Context, region string) ([]NodeInfo, error) {
	if c.client == nil {
		return nil, fmt.Errorf("harvest client not configured")
	}

	nodes, err := c.client.ListNodes(ctx, region)
	if err != nil {
		return nil, err
	}

	// Convert to NodeInfo
	nodeInfos := make([]NodeInfo, len(nodes))
	for i, node := range nodes {
		nodeInfos[i] = NodeInfo{
			ID:     node.ID,
			Name:   node.Name,
			Type:   DeploymentTargetHarvest,
			Region: node.Region,
			Status: node.Status,
			Capacity: ResourceCapacity{
				CPU:    fmt.Sprintf("%d", node.CapacityCPU),
				Memory: fmt.Sprintf("%dMi", node.CapacityMem),
			},
			Allocatable: ResourceCapacity{
				CPU:    fmt.Sprintf("%d", node.CapacityCPU-node.UsedCPU),
				Memory: fmt.Sprintf("%dMi", node.CapacityMem-node.UsedMem),
			},
			Labels: node.Labels,
		}
	}

	return nodeInfos, nil
}

// generateUserData generates cloud-init user data for the agent
func (c *HarvestController) generateUserData(deployment *AgentDeployment) string {
	// Generate cloud-init configuration
	userData := fmt.Sprintf(`#cloud-config
hostname: agent-%s
manage_etc_hosts: true

users:
  - name: agent
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash

packages:
  - docker.io
  - curl
  - jq

runcmd:
  - systemctl start docker
  - systemctl enable docker
  - |
    docker run -d \
      --name agent-%s \
      --restart always \
      --log-driver json-file \
      --log-opt max-size=100m \
      --log-opt max-file=5 \
      -e AGENT_ID=%s \
      -e DEPLOYMENT_ID=%s \
      -e USER_ID=%s \
      -e WORKSPACE_ID=%s \
      -e WORKBENCH=%s \
      -e HUB_BASE_URL=%s \
      -p %d:8080 \
      %s
`,
		deployment.ID[:8],
		deployment.ID[:8],
		deployment.AgentID,
		deployment.ID,
		deployment.UserID,
		deployment.WorkspaceID,
		deployment.Workbench,
		getHubURL(),
		deployment.NetworkConfig.HTTPPort,
		c.getAgentImage(deployment.AgentType),
	)

	return userData
}

// getAgentImage returns the appropriate Docker image for the agent type
func (c *HarvestController) getAgentImage(agentType AgentType) string {
	switch agentType {
	case AgentTypeAIZC:
		return "gaas/aizc-agent:latest"
	case AgentTypeMCP:
		return "gaas/mcp-agent:latest"
	case AgentTypeWorkflow:
		return "gaas/workflow-agent:latest"
	case AgentTypeCustom:
		return "gaas/custom-agent:latest"
	default:
		return "gaas/agent:latest"
	}
}

// getHubURL returns the Hub URL from environment or default
func getHubURL() string {
	if url := os.Getenv("GAAS_HUB_URL"); url != "" {
		return url
	}
	return "https://hub.gaas-platform.com"
}

// parseCPU parses CPU string to cores (e.g., "1000m" -> 1)
func parseCPU(cpu string) int {
	if cpu == "" {
		return 1
	}
	// Simple parsing, assumes format like "1000m" or "1"
	var cores int
	fmt.Sscanf(cpu, "%dm", &cores)
	if cores == 0 {
		fmt.Sscanf(cpu, "%d", &cores)
	}
	if cores == 0 {
		return 1
	}
	return cores / 1000
}

// parseMemory parses memory string to MB (e.g., "2Gi" -> 2048)
func parseMemory(mem string) int {
	if mem == "" {
		return 2048
	}
	var value int
	var unit string
	fmt.Sscanf(mem, "%d%s", &value, &unit)

	switch unit {
	case "Gi", "GiB":
		return value * 1024
	case "Mi", "MiB":
		return value
	case "Ki", "KiB":
		return value / 1024
	default:
		return value / (1024 * 1024) // Assume bytes
	}
}

// parseStorage parses storage string to GB (e.g., "10Gi" -> 10)
func parseStorage(storage string) int {
	if storage == "" {
		return 10
	}
	var value int
	var unit string
	fmt.Sscanf(storage, "%d%s", &value, &unit)

	switch unit {
	case "Gi", "GiB":
		return value
	case "Ti", "TiB":
		return value * 1024
	case "Mi", "MiB":
		return value / 1024
	default:
		return value / (1024 * 1024 * 1024) // Assume bytes
	}
}
