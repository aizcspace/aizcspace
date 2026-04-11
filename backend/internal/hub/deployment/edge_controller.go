// Package deployment provides Edge device (ARM64) deployment controller
package deployment

import (
	"context"
	"fmt"
	"time"
)

// EdgeController implements DeploymentController for Edge devices
type EdgeController struct {
	client EdgeClient
}

// EdgeClient interface for Edge device integration
type EdgeClient interface {
	GetNode(ctx context.Context, nodeID string) (*EdgeNode, error)
	ListNodes(ctx context.Context, region string) ([]EdgeNode, error)
	DeployAgent(ctx context.Context, nodeID string, req *EdgeDeploymentRequest) (*EdgeDeployment, error)
	RemoveAgent(ctx context.Context, nodeID string, deploymentID string) error
	StartAgent(ctx context.Context, nodeID string, deploymentID string) error
	StopAgent(ctx context.Context, nodeID string, deploymentID string, force bool) error
	GetAgentStatus(ctx context.Context, nodeID string, deploymentID string) (*EdgeAgentStatus, error)
	GetAgentLogs(ctx context.Context, nodeID string, deploymentID string, lines int) ([]string, error)
	GetAgentMetrics(ctx context.Context, nodeID string, deploymentID string) (*EdgeAgentMetrics, error)
}

// EdgeNode represents an Edge device node
type EdgeNode struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Region          string            `json:"region"`
	Status          string            `json:"status"` // online, offline, busy
	Architecture    string            `json:"architecture"` // arm64, amd64
	OS              string            `json:"os"`
	OSVersion       string            `json:"os_version"`
	IPAddress       string            `json:"ip_address"`
	LastHeartbeat   time.Time         `json:"last_heartbeat"`
	Capacity        EdgeNodeCapacity  `json:"capacity"`
	Used            EdgeNodeCapacity  `json:"used"`
	Labels          map[string]string `json:"labels"`
	Tags            []string          `json:"tags"`
}

// EdgeNodeCapacity represents Edge node capacity
type EdgeNodeCapacity struct {
	CPU         int    `json:"cpu"`         // Number of cores
	Memory      int64  `json:"memory"`      // Memory in bytes
	Storage     int64  `json:"storage"`     // Storage in bytes
	GPU         bool   `json:"gpu"`         // Has GPU
	Containers  int    `json:"containers"`  // Max containers
}

// EdgeDeploymentRequest represents an Edge deployment request
type EdgeDeploymentRequest struct {
	DeploymentID  string            `json:"deployment_id"`
	AgentID       string            `json:"agent_id"`
	AgentType     AgentType         `json:"agent_type"`
	Image         string            `json:"image"`
	Env           map[string]string `json:"env"`
	Resources     ResourceRequirements `json:"resources"`
	NetworkConfig NetworkConfig     `json:"network_config"`
	StorageConfig StorageConfig     `json:"storage_config"`
	HealthCheck   HealthCheckConfig `json:"health_check"`
}

// EdgeDeployment represents an Edge deployment
type EdgeDeployment struct {
	ID            string            `json:"id"`
	ContainerID   string            `json:"container_id"`
	Status        string            `json:"status"`
	NodeID        string            `json:"node_id"`
	CreatedAt     time.Time         `json:"created_at"`
	StartedAt     *time.Time        `json:"started_at,omitempty"`
	FinishedAt    *time.Time        `json:"finished_at,omitempty"`
}

// EdgeAgentStatus represents Edge agent status
type EdgeAgentStatus struct {
	Status      string            `json:"status"`
	ContainerID string            `json:"container_id"`
	PID         int               `json:"pid"`
	IP          string            `json:"ip"`
	Ports       map[string]int    `json:"ports"`
	StartedAt   *time.Time        `json:"started_at,omitempty"`
	Restarts    int               `json:"restarts"`
	LastError   string            `json:"last_error,omitempty"`
}

// EdgeAgentMetrics represents Edge agent metrics
type EdgeAgentMetrics struct {
	CPUUsage      float64 `json:"cpu_usage"`      // Percentage
	MemoryUsage   int64   `json:"memory_usage"`   // Bytes
	MemoryLimit   int64   `json:"memory_limit"`   // Bytes
	NetworkIn     uint64  `json:"network_in"`     // Bytes
	NetworkOut    uint64  `json:"network_out"`    // Bytes
	Timestamp     time.Time `json:"timestamp"`
}

// NewEdgeController creates a new Edge controller
func NewEdgeController(client EdgeClient) *EdgeController {
	return &EdgeController{client: client}
}

// Start deploys an agent to an Edge device
func (c *EdgeController) Start(ctx context.Context, deployment *AgentDeployment) error {
	if c.client == nil {
		return fmt.Errorf("edge client not configured")
	}

	// Get target node
	node, err := c.client.GetNode(ctx, deployment.TargetNodeID)
	if err != nil {
		return fmt.Errorf("failed to get edge node: %w", err)
	}

	if node.Status != "online" {
		return fmt.Errorf("edge node is not online: %s", node.Status)
	}

	// Prepare deployment request
	req := &EdgeDeploymentRequest{
		DeploymentID:  deployment.ID,
		AgentID:       deployment.AgentID,
		AgentType:     deployment.AgentType,
		Image:         c.getAgentImage(deployment.AgentType),
		Env:           c.convertEnvVars(deployment.EnvVars),
		Resources:     deployment.Resources,
		NetworkConfig: deployment.NetworkConfig,
		StorageConfig: deployment.StorageConfig,
		HealthCheck:   deployment.HealthCheck,
	}

	// Deploy agent
	edgeDep, err := c.client.DeployAgent(ctx, node.ID, req)
	if err != nil {
		return fmt.Errorf("failed to deploy agent to edge: %w", err)
	}

	// Update runtime info
	deployment.RuntimeInfo.ContainerID = edgeDep.ContainerID
	deployment.RuntimeInfo.NodeName = node.Name
	deployment.RuntimeInfo.NodeIP = node.IPAddress
	deployment.RuntimeInfo.StartedAt = edgeDep.StartedAt

	return nil
}

// Stop stops the agent on the Edge device
func (c *EdgeController) Stop(ctx context.Context, deployment *AgentDeployment, force bool) error {
	if c.client == nil {
		return fmt.Errorf("edge client not configured")
	}

	if deployment.TargetNodeID == "" {
		return fmt.Errorf("target node ID not found")
	}

	if err := c.client.StopAgent(ctx, deployment.TargetNodeID, deployment.ID, force); err != nil {
		return fmt.Errorf("failed to stop agent on edge: %w", err)
	}

	return nil
}

// Delete removes the agent from the Edge device
func (c *EdgeController) Delete(ctx context.Context, deployment *AgentDeployment) error {
	if c.client == nil {
		return nil // No-op if client not configured
	}

	if deployment.TargetNodeID == "" {
		return nil // Nothing to delete
	}

	// Try to remove agent, ignore errors if already removed
	c.client.RemoveAgent(ctx, deployment.TargetNodeID, deployment.ID)

	return nil
}

// GetStatus gets the agent status from the Edge device
func (c *EdgeController) GetStatus(ctx context.Context, deployment *AgentDeployment) (DeploymentStatus, *RuntimeInfo, error) {
	if c.client == nil {
		return DeploymentStatusUnknown, nil, fmt.Errorf("edge client not configured")
	}

	if deployment.TargetNodeID == "" {
		return DeploymentStatusUnknown, nil, fmt.Errorf("target node ID not found")
	}

	status, err := c.client.GetAgentStatus(ctx, deployment.TargetNodeID, deployment.ID)
	if err != nil {
		return DeploymentStatusFailed, nil, err
	}

	// Map Edge status to deployment status
	var depStatus DeploymentStatus
	switch status.Status {
	case "running":
		depStatus = DeploymentStatusRunning
	case "stopped":
		depStatus = DeploymentStatusStopped
	case "starting":
		depStatus = DeploymentStatusStarting
	case "failed":
		depStatus = DeploymentStatusFailed
	default:
		depStatus = DeploymentStatusUnknown
	}

	runtimeInfo := &RuntimeInfo{
		ContainerID:   status.ContainerID,
		NodeName:      deployment.RuntimeInfo.NodeName,
		PodIP:         status.IP,
		StartedAt:     status.StartedAt,
		Restarts:      status.Restarts,
		LastRestartAt: nil,
	}

	return depStatus, runtimeInfo, nil
}

// GetLogs gets logs from the Edge agent
func (c *EdgeController) GetLogs(ctx context.Context, deployment *AgentDeployment, lines int) ([]DeploymentLog, error) {
	if c.client == nil {
		return nil, fmt.Errorf("edge client not configured")
	}

	if deployment.TargetNodeID == "" {
		return nil, fmt.Errorf("target node ID not found")
	}

	logLines, err := c.client.GetAgentLogs(ctx, deployment.TargetNodeID, deployment.ID, lines)
	if err != nil {
		return nil, err
	}

	// Convert to DeploymentLog
	logs := make([]DeploymentLog, len(logLines))
	for i, line := range logLines {
		logs[i] = DeploymentLog{
			Timestamp: time.Now(),
			Level:     "info",
			Message:   line,
			Source:    "edge",
		}
	}

	return logs, nil
}

// GetMetrics gets metrics from the Edge agent
func (c *EdgeController) GetMetrics(ctx context.Context, deployment *AgentDeployment) (map[string]interface{}, error) {
	if c.client == nil {
		return nil, fmt.Errorf("edge client not configured")
	}

	if deployment.TargetNodeID == "" {
		return nil, fmt.Errorf("target node ID not found")
	}

	metrics, err := c.client.GetAgentMetrics(ctx, deployment.TargetNodeID, deployment.ID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"cpu_usage":      metrics.CPUUsage,
		"memory_usage":   metrics.MemoryUsage,
		"memory_limit":   metrics.MemoryLimit,
		"network_in":     metrics.NetworkIn,
		"network_out":    metrics.NetworkOut,
		"timestamp":      metrics.Timestamp,
	}, nil
}

// GetNodes gets available Edge nodes
func (c *EdgeController) GetNodes(ctx context.Context, region string) ([]NodeInfo, error) {
	if c.client == nil {
		return nil, fmt.Errorf("edge client not configured")
	}

	nodes, err := c.client.ListNodes(ctx, region)
	if err != nil {
		return nil, err
	}

	nodeInfos := make([]NodeInfo, len(nodes))
	for i, node := range nodes {
		nodeInfos[i] = NodeInfo{
			ID:       node.ID,
			Name:     node.Name,
			Type:     DeploymentTargetEdge,
			Region:   node.Region,
			Status:   node.Status,
			Capacity: ResourceCapacity{
				CPU:    fmt.Sprintf("%d", node.Capacity.CPU),
				Memory: fmt.Sprintf("%d", node.Capacity.Memory),
				GPU:    func() int { if node.Capacity.GPU { return 1 }; return 0 }(),
			},
			Allocatable: ResourceCapacity{
				CPU:    fmt.Sprintf("%d", node.Capacity.CPU-int(node.Used.CPU)),
				Memory: fmt.Sprintf("%d", node.Capacity.Memory-node.Used.Memory),
				GPU:    func() int { if node.Capacity.GPU { return 1 }; return 0 }(),
			},
			Labels: node.Labels,
			Tags:   node.Tags,
		}
	}

	return nodeInfos, nil
}

// getAgentImage returns the agent image for Edge (ARM64 compatible)
func (c *EdgeController) getAgentImage(agentType AgentType) string {
	// Edge images should be ARM64 compatible
	switch agentType {
	case AgentTypeAIZC:
		return "gaas/aizc-agent:arm64-latest"
	case AgentTypeMCP:
		return "gaas/mcp-agent:arm64-latest"
	case AgentTypeWorkflow:
		return "gaas/workflow-agent:arm64-latest"
	case AgentTypeCustom:
		return "gaas/custom-agent:arm64-latest"
	default:
		return "gaas/agent:arm64-latest"
	}
}

// convertEnvVars converts JSONB env vars to map[string]string
func (c *EdgeController) convertEnvVars(envVars JSONB) map[string]string {
	result := make(map[string]string)
	for key, value := range envVars {
		if strValue, ok := value.(string); ok {
			result[key] = strValue
		} else {
			result[key] = fmt.Sprintf("%v", value)
		}
	}
	return result
}
