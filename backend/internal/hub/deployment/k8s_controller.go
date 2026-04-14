// Package deployment provides Kubernetes deployment controller
package deployment

import (
	"bufio"
	"context"
	"fmt"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv1 "k8s.io/api/autoscaling/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/apimachinery/pkg/api/errors"
)

// K8sController implements DeploymentController for Kubernetes
type K8sController struct {
	client    kubernetes.Interface
	namespace string
}

// NewK8sController creates a new Kubernetes controller
func NewK8sController(client kubernetes.Interface, namespace string) *K8sController {
	return &K8sController{
		client:    client,
		namespace: namespace,
	}
}

// Start creates a Kubernetes Deployment for the agent
func (c *K8sController) Start(ctx context.Context, deployment *AgentDeployment) error {
	if c.client == nil {
		return fmt.Errorf("kubernetes client not configured")
	}

	// Generate deployment name
	deploymentName := fmt.Sprintf("agent-%s", deployment.ID[:8])

	// Create labels
	labels := map[string]string{
		"app":                "gaas-agent",
		"agent-id":           deployment.AgentID,
		"deployment-id":      deployment.ID,
		"user-id":            deployment.UserID,
		"agent-type":         string(deployment.AgentType),
		"managed-by":         "gaas-hub",
	}

	// Create environment variables
	envVars := c.createEnvVars(deployment)

	// Create volumes
	volumes, volumeMounts := c.createVolumes(deployment)

	// Create container
	container := corev1.Container{
		Name:            "agent",
		Image:           c.getAgentImage(deployment.AgentType),
		ImagePullPolicy: corev1.PullAlways,
		Env:             envVars,
		VolumeMounts:    volumeMounts,
		Resources:       c.createResourceRequirements(deployment.Resources),
		Ports:           c.createContainerPorts(deployment.NetworkConfig),
	}

	// Add health check if enabled
	if deployment.HealthCheck.Enabled {
		container.LivenessProbe = c.createHealthCheck(deployment.HealthCheck)
		container.ReadinessProbe = c.createHealthCheck(deployment.HealthCheck)
	}

	// Create Deployment
	k8sDeployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      deploymentName,
			Namespace: c.namespace,
			Labels:    labels,
			Annotations: map[string]string{
				"deployment-id": deployment.ID,
				"created-at":    time.Now().Format(time.RFC3339),
			},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: int32Ptr(1),
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{container},
					Volumes:    volumes,
					NodeSelector: map[string]string{
						"node-type": "agent",
					},
					RestartPolicy: corev1.RestartPolicyAlways,
				},
			},
		},
	}

	// Create the deployment
	created, err := c.client.AppsV1().Deployments(c.namespace).Create(ctx, k8sDeployment, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create deployment: %w", err)
	}

	// Create Service if HTTP or gRPC is exposed
	if deployment.NetworkConfig.ExposeHTTP || deployment.NetworkConfig.ExposeGRPC {
		if err := c.createService(ctx, deployment, labels); err != nil {
			// Clean up deployment
			c.client.AppsV1().Deployments(c.namespace).Delete(ctx, deploymentName, metav1.DeleteOptions{})
			return fmt.Errorf("failed to create service: %w", err)
		}
	}

	// Update runtime info
	deployment.RuntimeInfo.ContainerID = string(created.UID)
	deployment.RuntimeInfo.NodeName = ""
	deployment.RuntimeInfo.ExternalIP = ""
	deployment.RuntimeInfo.PodIP = ""
	deployment.RuntimeInfo.Image = container.Image

	return nil
}

// Stop stops the Kubernetes Deployment
func (c *K8sController) Stop(ctx context.Context, deployment *AgentDeployment, force bool) error {
	if c.client == nil {
		return fmt.Errorf("kubernetes client not configured")
	}

	deploymentName := fmt.Sprintf("agent-%s", deployment.ID[:8])

	// Get current deployment
	_, err := c.client.AppsV1().Deployments(c.namespace).Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		// Deployment doesn't exist, nothing to stop
		return nil
	}

	// Scale to 0
	scale := &autoscalingv1.Scale{
		ObjectMeta: metav1.ObjectMeta{
			Name:      deploymentName,
			Namespace: c.namespace,
		},
		Spec: autoscalingv1.ScaleSpec{
			Replicas: 0,
		},
	}

	if _, err := c.client.AppsV1().Deployments(c.namespace).UpdateScale(ctx, deploymentName, scale, metav1.UpdateOptions{}); err != nil {
		if force {
			// Try to delete the deployment
			c.client.AppsV1().Deployments(c.namespace).Delete(ctx, deploymentName, metav1.DeleteOptions{})
			c.client.CoreV1().Services(c.namespace).Delete(ctx, deploymentName, metav1.DeleteOptions{})
		}
		return fmt.Errorf("failed to stop deployment: %w", err)
	}

	return nil
}

// Delete deletes the Kubernetes Deployment
func (c *K8sController) Delete(ctx context.Context, deployment *AgentDeployment) error {
	if c.client == nil {
		return nil // No-op if client not configured
	}

	deploymentName := fmt.Sprintf("agent-%s", deployment.ID[:8])

	// Delete Service first
	c.client.CoreV1().Services(c.namespace).Delete(ctx, deploymentName, metav1.DeleteOptions{})

	// Delete Deployment
	err := c.client.AppsV1().Deployments(c.namespace).Delete(ctx, deploymentName, metav1.DeleteOptions{})
	if err != nil {
		// Ignore not found errors
		if !errors.IsNotFound(err) {
			return fmt.Errorf("failed to delete deployment: %w", err)
		}
	}

	return nil
}

// GetStatus gets the Kubernetes Deployment status
func (c *K8sController) GetStatus(ctx context.Context, deployment *AgentDeployment) (DeploymentStatus, *RuntimeInfo, error) {
	if c.client == nil {
		return DeploymentStatusUnknown, nil, fmt.Errorf("kubernetes client not configured")
	}

	deploymentName := fmt.Sprintf("agent-%s", deployment.ID[:8])

	// Get deployment
	k8sDeployment, err := c.client.AppsV1().Deployments(c.namespace).Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		if errors.IsNotFound(err) {
			return DeploymentStatusDeleted, nil, nil
		}
		return DeploymentStatusUnknown, nil, err
	}

	// Get pods
	labels := map[string]string{
		"app":           "gaas-agent",
		"deployment-id": deployment.ID,
	}
	pods, err := c.client.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: metav1.FormatLabelSelector(&metav1.LabelSelector{
			MatchLabels: labels,
		}),
	})
	if err != nil {
		return DeploymentStatusUnknown, nil, err
	}

	// Determine status
	var status DeploymentStatus
	switch {
	case k8sDeployment.Spec.Replicas != nil && *k8sDeployment.Spec.Replicas == 0:
		status = DeploymentStatusStopped
	case k8sDeployment.Status.ReadyReplicas > 0:
		status = DeploymentStatusRunning
	case k8sDeployment.Status.AvailableReplicas == 0 && k8sDeployment.Status.Replicas > 0:
		status = DeploymentStatusStarting
	default:
		status = DeploymentStatusPending
	}

	// Get runtime info from first pod
	runtimeInfo := &RuntimeInfo{
		ContainerID: string(k8sDeployment.UID),
		Image:       k8sDeployment.Spec.Template.Spec.Containers[0].Image,
		Restarts:    int(k8sDeployment.Status.UnavailableReplicas),
	}

	if len(pods.Items) > 0 {
		pod := pods.Items[0]
		runtimeInfo.PodName = pod.Name
		runtimeInfo.NodeName = pod.Spec.NodeName
		runtimeInfo.PodIP = pod.Status.PodIP

		// Count restarts
		for _, containerStatus := range pod.Status.ContainerStatuses {
			runtimeInfo.Restarts = int(containerStatus.RestartCount)
		}

		// Get external IP from service
		service, err := c.client.CoreV1().Services(c.namespace).Get(ctx, deploymentName, metav1.GetOptions{})
		if err == nil && len(service.Status.LoadBalancer.Ingress) > 0 {
			runtimeInfo.ExternalIP = service.Status.LoadBalancer.Ingress[0].IP
		}
	}

	return status, runtimeInfo, nil
}

// GetLogs gets logs from the Kubernetes Deployment
func (c *K8sController) GetLogs(ctx context.Context, deployment *AgentDeployment, lines int) ([]DeploymentLog, error) {
	if c.client == nil {
		return nil, fmt.Errorf("kubernetes client not configured")
	}

	// Get pods
	labels := map[string]string{
		"app":           "gaas-agent",
		"deployment-id": deployment.ID,
	}
	pods, err := c.client.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: metav1.FormatLabelSelector(&metav1.LabelSelector{
			MatchLabels: labels,
		}),
	})
	if err != nil {
		return nil, err
	}

	if len(pods.Items) == 0 {
		return []DeploymentLog{}, nil
	}

	// Get logs from first pod
	podName := pods.Items[0].Name
	req := c.client.CoreV1().Pods(c.namespace).GetLogs(podName, &corev1.PodLogOptions{
		Container: "agent",
		TailLines: int64Ptr(int64(lines)),
	})

	logStream, err := req.Stream(ctx)
	if err != nil {
		return nil, err
	}
	defer logStream.Close()

	// Read and parse logs line by line
	scanner := bufio.NewScanner(logStream)
	var deploymentLogs []DeploymentLog
	now := time.Now()

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		logEntry := DeploymentLog{
			Timestamp: now,
			Level:     "info",
			Message:   line,
			Source:    podName,
		}

		// Try to detect log level from line content
		upper := strings.ToUpper(line)
		if strings.Contains(upper, "ERROR") || strings.Contains(upper, "FATAL") || strings.Contains(upper, "PANIC") {
			logEntry.Level = "error"
		} else if strings.Contains(upper, "WARN") || strings.Contains(upper, "WARNING") {
			logEntry.Level = "warn"
		} else if strings.Contains(upper, "DEBUG") {
			logEntry.Level = "debug"
		}

		// Try to parse timestamp if line starts with one
		if idx := strings.Index(line, " "); idx > 0 {
			potentialTime := line[:idx]
			if t, err := time.Parse(time.RFC3339, potentialTime); err == nil {
				logEntry.Timestamp = t
				logEntry.Message = strings.TrimSpace(line[idx:])
			} else if t, err := time.Parse("2006-01-02T15:04:05Z", potentialTime); err == nil {
				logEntry.Timestamp = t
				logEntry.Message = strings.TrimSpace(line[idx:])
			} else if t, err := time.Parse("2006/01/02 15:04:05", potentialTime+line[idx:idx+20]); err == nil && len(line) > idx+20 {
				logEntry.Timestamp = t
				logEntry.Message = strings.TrimSpace(line[idx+20:])
			}
		}

		deploymentLogs = append(deploymentLogs, logEntry)
		if len(deploymentLogs) >= lines {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read logs: %w", err)
	}

	return deploymentLogs, nil
}

// GetMetrics gets metrics from the Kubernetes Deployment
func (c *K8sController) GetMetrics(ctx context.Context, deployment *AgentDeployment) (map[string]interface{}, error) {
	if c.client == nil {
		return nil, fmt.Errorf("kubernetes client not configured")
	}

	// Get pods
	labels := map[string]string{
		"app":           "gaas-agent",
		"deployment-id": deployment.ID,
	}
	pods, err := c.client.CoreV1().Pods(c.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: metav1.FormatLabelSelector(&metav1.LabelSelector{
			MatchLabels: labels,
		}),
	})
	if err != nil {
		return nil, err
	}

	if len(pods.Items) == 0 {
		return map[string]interface{}{}, nil
	}

	pod := pods.Items[0]

	// Build basic metrics
	metrics := map[string]interface{}{
		"pod_name":       pod.Name,
		"node_name":      pod.Spec.NodeName,
		"phase":          pod.Status.Phase,
		"ready_containers": 0,
	}

	// Count ready containers
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.ContainersReady && condition.Status == corev1.ConditionTrue {
			metrics["ready_containers"] = len(pod.Spec.Containers)
		}
	}

	// Note: Actual resource metrics would require metrics-server
	// This is a simplified implementation

	return metrics, nil
}

// GetNodes gets available Kubernetes nodes
func (c *K8sController) GetNodes(ctx context.Context, region string) ([]NodeInfo, error) {
	if c.client == nil {
		return nil, fmt.Errorf("kubernetes client not configured")
	}

	nodes, err := c.client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	nodeInfos := make([]NodeInfo, 0, len(nodes.Items))
	for _, node := range nodes.Items {
		// Filter by region if specified
		if region != "" {
			nodeRegion := node.Labels["topology.kubernetes.io/region"]
			if nodeRegion != region {
				continue
			}
		}

		// Get capacity
		capacity := node.Status.Capacity
		allocatable := node.Status.Allocatable

		nodeInfos = append(nodeInfos, NodeInfo{
			ID:     string(node.UID),
			Name:   node.Name,
			Type:   DeploymentTargetK8s,
			Region: node.Labels["topology.kubernetes.io/region"],
			Status: string(node.Status.Conditions[len(node.Status.Conditions)-1].Type),
			Capacity: ResourceCapacity{
				CPU:    capacity.Cpu().String(),
				Memory: capacity.Memory().String(),
				Pods:   int(capacity.Pods().Value()),
			},
			Allocatable: ResourceCapacity{
				CPU:    allocatable.Cpu().String(),
				Memory: allocatable.Memory().String(),
				Pods:   int(allocatable.Pods().Value()),
			},
			Labels: node.Labels,
			Taints: []string{},
		})
	}

	return nodeInfos, nil
}

// createService creates a Kubernetes Service for the deployment
func (c *K8sController) createService(ctx context.Context, deployment *AgentDeployment, labels map[string]string) error {
	serviceName := fmt.Sprintf("agent-%s", deployment.ID[:8])

	ports := []corev1.ServicePort{}

	if deployment.NetworkConfig.ExposeHTTP && deployment.NetworkConfig.HTTPPort > 0 {
		ports = append(ports, corev1.ServicePort{
			Name:       "http",
			Port:       int32(deployment.NetworkConfig.HTTPPort),
			TargetPort: intstr.FromInt(deployment.NetworkConfig.HTTPPort),
			Protocol:   corev1.ProtocolTCP,
		})
	}

	if deployment.NetworkConfig.ExposeGRPC && deployment.NetworkConfig.GRPCPort > 0 {
		ports = append(ports, corev1.ServicePort{
			Name:       "grpc",
			Port:       int32(deployment.NetworkConfig.GRPCPort),
			TargetPort: intstr.FromInt(deployment.NetworkConfig.GRPCPort),
			Protocol:   corev1.ProtocolTCP,
		})
	}

	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      serviceName,
			Namespace: c.namespace,
			Labels:    labels,
			Annotations: map[string]string{
				"deployment-id": deployment.ID,
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: labels,
			Ports:    ports,
			Type:     corev1.ServiceTypeLoadBalancer,
		},
	}

	_, err := c.client.CoreV1().Services(c.namespace).Create(ctx, service, metav1.CreateOptions{})
	return err
}

// createEnvVars creates environment variables from deployment config
func (c *K8sController) createEnvVars(deployment *AgentDeployment) []corev1.EnvVar {
	envVars := []corev1.EnvVar{
		{Name: "AGENT_ID", Value: deployment.AgentID},
		{Name: "DEPLOYMENT_ID", Value: deployment.ID},
		{Name: "USER_ID", Value: deployment.UserID},
		{Name: "WORKSPACE_ID", Value: deployment.WorkspaceID},
		{Name: "WORKBENCH", Value: deployment.Workbench},
		{Name: "AGENT_TYPE", Value: string(deployment.AgentType)},
	}

	// Add custom env vars
	for key, value := range deployment.EnvVars {
		if strValue, ok := value.(string); ok {
			envVars = append(envVars, corev1.EnvVar{
				Name:  key,
				Value: strValue,
			})
		}
	}

	return envVars
}

// createResourceRequirements creates resource requirements
func (c *K8sController) createResourceRequirements(resources ResourceRequirements) corev1.ResourceRequirements {
	reqs := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{},
		Limits:   corev1.ResourceList{},
	}

	if resources.CPU != "" {
		reqs.Requests[corev1.ResourceCPU] = resource.MustParse(resources.CPU)
	}
	if resources.Memory != "" {
		reqs.Requests[corev1.ResourceMemory] = resource.MustParse(resources.Memory)
	}
	if resources.CPU_LIMIT != "" {
		reqs.Limits[corev1.ResourceCPU] = resource.MustParse(resources.CPU_LIMIT)
	} else if resources.CPU != "" {
		reqs.Limits[corev1.ResourceCPU] = resource.MustParse(resources.CPU)
	}
	if resources.MemoryLimit != "" {
		reqs.Limits[corev1.ResourceMemory] = resource.MustParse(resources.MemoryLimit)
	} else if resources.Memory != "" {
		reqs.Limits[corev1.ResourceMemory] = resource.MustParse(resources.Memory)
	}
	if resources.GPU != nil && resources.GPU.Count > 0 {
		reqs.Requests["nvidia.com/gpu"] = resource.MustParse(fmt.Sprintf("%d", resources.GPU.Count))
		reqs.Limits["nvidia.com/gpu"] = resource.MustParse(fmt.Sprintf("%d", resources.GPU.Count))
	}

	return reqs
}

// createContainerPorts creates container ports
func (c *K8sController) createContainerPorts(config NetworkConfig) []corev1.ContainerPort {
	ports := []corev1.ContainerPort{}

	if config.ExposeHTTP && config.HTTPPort > 0 {
		ports = append(ports, corev1.ContainerPort{
			Name:          "http",
			ContainerPort: int32(config.HTTPPort),
			Protocol:      corev1.ProtocolTCP,
		})
	}

	if config.ExposeGRPC && config.GRPCPort > 0 {
		ports = append(ports, corev1.ContainerPort{
			Name:          "grpc",
			ContainerPort: int32(config.GRPCPort),
			Protocol:      corev1.ProtocolTCP,
		})
	}

	return ports
}

// createHealthCheck creates health check probe
func (c *K8sController) createHealthCheck(config HealthCheckConfig) *corev1.Probe {
	probe := &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			HTTPGet: &corev1.HTTPGetAction{
				Path: config.Path,
				Port: intstr.FromInt(config.Port),
			},
		},
		InitialDelaySeconds: int32(config.InitialDelaySeconds),
		PeriodSeconds:       int32(config.PeriodSeconds),
		TimeoutSeconds:      int32(config.TimeoutSeconds),
		FailureThreshold:    int32(config.FailureThreshold),
	}

	return probe
}

// createVolumes creates volumes
func (c *K8sController) createVolumes(deployment *AgentDeployment) ([]corev1.Volume, []corev1.VolumeMount) {
	volumes := []corev1.Volume{}
	mounts := []corev1.VolumeMount{}

	for _, vol := range deployment.StorageConfig.Volumes {
		volumeName := fmt.Sprintf("vol-%s", vol.Name)

		switch vol.Type {
		case "pvc":
			volumes = append(volumes, corev1.Volume{
				Name: volumeName,
				VolumeSource: corev1.VolumeSource{
					PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: vol.Name,
						ReadOnly:  vol.ReadOnly,
					},
				},
			})
		case "emptyDir":
			volumes = append(volumes, corev1.Volume{
				Name: volumeName,
				VolumeSource: corev1.VolumeSource{
					EmptyDir: &corev1.EmptyDirVolumeSource{},
				},
			})
		case "configMap":
			volumes = append(volumes, corev1.Volume{
				Name: volumeName,
				VolumeSource: corev1.VolumeSource{
					ConfigMap: &corev1.ConfigMapVolumeSource{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: vol.Source,
						},
					},
				},
			})
		case "secret":
			volumes = append(volumes, corev1.Volume{
				Name: volumeName,
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: vol.Source,
					},
				},
			})
		}

		mounts = append(mounts, corev1.VolumeMount{
			Name:      volumeName,
			MountPath: vol.MountPath,
			ReadOnly:  vol.ReadOnly,
		})
	}

	return volumes, mounts
}

// getAgentImage returns the agent Docker image
func (c *K8sController) getAgentImage(agentType AgentType) string {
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

// Helper functions
func int32Ptr(i int32) *int32 {
	return &i
}

func int64Ptr(i int64) *int64 {
	return &i
}
