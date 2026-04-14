// Package k8srunner 提供统一的 Kubernetes Pod/VM 生命周期管理
// 用于矿工部署、AI模型服务、视频处理等场景
package k8srunner

import (
	"bytes"
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
)

// RunnerConfig 运行器配置
type RunnerConfig struct {
	Namespace       string
	ImagePullPolicy string
	DefaultCPU      string
	DefaultMemory   string
	DefaultGPU      int
	NodeSelector    map[string]string
	Tolerations     []corev1.Toleration
}

// DefaultConfig 返回默认配置
func DefaultConfig() RunnerConfig {
	return RunnerConfig{
		Namespace:       "default",
		ImagePullPolicy: "IfNotPresent",
		DefaultCPU:      "1",
		DefaultMemory:   "2Gi",
		DefaultGPU:      0,
		NodeSelector:    make(map[string]string),
		Tolerations:     make([]corev1.Toleration, 0),
	}
}

// Runner K8S 运行器
type Runner struct {
	client     kubernetes.Interface
	restConfig *rest.Config
	config     RunnerConfig
}

// NewRunner 创建新的 K8S 运行器
func NewRunner(config RunnerConfig) (*Runner, error) {
	// 尝试使用集群内配置
	restConfig, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to get in-cluster config: %w", err)
	}

	client, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	return &Runner{
		client:     client,
		restConfig: restConfig,
		config:     config,
	}, nil
}

// NewRunnerWithClient 使用现有客户端创建运行器
func NewRunnerWithClient(client kubernetes.Interface, restConfig *rest.Config, config RunnerConfig) *Runner {
	return &Runner{
		client:     client,
		restConfig: restConfig,
		config:     config,
	}
}

// PodSpec Pod 规格
type PodSpec struct {
	Name        string
	Image       string
	Command     []string
	Args        []string
	Env         map[string]string
	CPU         string
	Memory      string
	GPU         int
	GPUType     string
	Ports       []PortMapping
	Volumes     []VolumeMapping
	Labels      map[string]string
	Annotations map[string]string
}

// PortMapping 端口映射
type PortMapping struct {
	Name          string
	ContainerPort int32
	HostPort      int32
	Protocol      string
}

// VolumeMapping 卷映射
type VolumeMapping struct {
	Name      string
	MountPath string
	Size      string
	Type      string // emptyDir, pvc, configMap, secret
}

// PodStatus Pod 状态
type PodStatus struct {
	Name       string
	Namespace  string
	Phase      string
	Ready      bool
	Restarts   int32
	StartTime  *time.Time
	Conditions []PodCondition
	Resources  ResourceUsage
}

// PodCondition Pod 条件
type PodCondition struct {
	Type    string
	Status  string
	Reason  string
	Message string
}

// ResourceUsage 资源使用
type ResourceUsage struct {
	CPU     string
	Memory  string
	Storage string
}

// CreatePod 创建 Pod
func (r *Runner) CreatePod(ctx context.Context, spec PodSpec) (*PodStatus, error) {
	// 设置默认值
	cpu := spec.CPU
	if cpu == "" {
		cpu = r.config.DefaultCPU
	}
	memory := spec.Memory
	if memory == "" {
		memory = r.config.DefaultMemory
	}
	gpu := spec.GPU
	if gpu < 0 {
		gpu = r.config.DefaultGPU
	}

	// 构建容器端口
	containerPorts := make([]corev1.ContainerPort, 0, len(spec.Ports))
	for _, p := range spec.Ports {
		protocol := corev1.ProtocolTCP
		if p.Protocol == "UDP" {
			protocol = corev1.ProtocolUDP
		}
		containerPorts = append(containerPorts, corev1.ContainerPort{
			Name:          p.Name,
			ContainerPort: p.ContainerPort,
			HostPort:      p.HostPort,
			Protocol:      protocol,
		})
	}

	// 构建环境变量
	envVars := make([]corev1.EnvVar, 0, len(spec.Env))
	for k, v := range spec.Env {
		envVars = append(envVars, corev1.EnvVar{
			Name:  k,
			Value: v,
		})
	}

	// 构建资源限制
	resources := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resourceQuantity(cpu),
			corev1.ResourceMemory: resourceQuantity(memory),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resourceQuantity(cpu),
			corev1.ResourceMemory: resourceQuantity(memory),
		},
	}

	// 添加 GPU 资源
	if gpu > 0 {
		gpuResource := "nvidia.com/gpu"
		if spec.GPUType != "" {
			gpuResource = spec.GPUType
		}
		resources.Limits[corev1.ResourceName(gpuResource)] = resourceQuantity(fmt.Sprintf("%d", gpu))
		resources.Requests[corev1.ResourceName(gpuResource)] = resourceQuantity(fmt.Sprintf("%d", gpu))
	}

	// 构建卷和卷挂载
	volumes := make([]corev1.Volume, 0, len(spec.Volumes))
	volumeMounts := make([]corev1.VolumeMount, 0, len(spec.Volumes))

	for i, v := range spec.Volumes {
		volName := v.Name
		if volName == "" {
			volName = fmt.Sprintf("volume-%d", i)
		}

		volumeMounts = append(volumeMounts, corev1.VolumeMount{
			Name:      volName,
			MountPath: v.MountPath,
		})

		switch v.Type {
		case "pvc":
			volumes = append(volumes, corev1.Volume{
				Name: volName,
				VolumeSource: corev1.VolumeSource{
					PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: volName,
					},
				},
			})
		case "configMap":
			volumes = append(volumes, corev1.Volume{
				Name: volName,
				VolumeSource: corev1.VolumeSource{
					ConfigMap: &corev1.ConfigMapVolumeSource{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: volName,
						},
					},
				},
			})
		case "secret":
			volumes = append(volumes, corev1.Volume{
				Name: volName,
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: volName,
					},
				},
			})
		default: // emptyDir
			volumes = append(volumes, corev1.Volume{
				Name: volName,
				VolumeSource: corev1.VolumeSource{
					EmptyDir: &corev1.EmptyDirVolumeSource{},
				},
			})
		}
	}

	// 构建标签
	labels := map[string]string{
		"app":       spec.Name,
		"managed-by": "k8srunner",
	}
	for k, v := range spec.Labels {
		labels[k] = v
	}

	// 构建 Pod
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:        spec.Name,
			Namespace:   r.config.Namespace,
			Labels:      labels,
			Annotations: spec.Annotations,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:            spec.Name,
					Image:           spec.Image,
					Command:         spec.Command,
					Args:            spec.Args,
					Env:             envVars,
					Ports:           containerPorts,
					Resources:       resources,
					VolumeMounts:    volumeMounts,
					ImagePullPolicy: corev1.PullPolicy(r.config.ImagePullPolicy),
				},
			},
			Volumes:       volumes,
			NodeSelector:  r.config.NodeSelector,
			Tolerations:   r.config.Tolerations,
			RestartPolicy: corev1.RestartPolicyAlways,
		},
	}

	// 创建 Pod
	createdPod, err := r.client.CoreV1().Pods(r.config.Namespace).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to create pod: %w", err)
	}

	return r.toPodStatus(createdPod), nil
}

// GetPod 获取 Pod 状态
func (r *Runner) GetPod(ctx context.Context, name string) (*PodStatus, error) {
	pod, err := r.client.CoreV1().Pods(r.config.Namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pod: %w", err)
	}

	return r.toPodStatus(pod), nil
}

// ListPods 列出 Pod
func (r *Runner) ListPods(ctx context.Context, labels map[string]string) ([]*PodStatus, error) {
	selector := ""
	for k, v := range labels {
		if selector != "" {
			selector += ","
		}
		selector += fmt.Sprintf("%s=%s", k, v)
	}

	pods, err := r.client.CoreV1().Pods(r.config.Namespace).List(ctx, metav1.ListOptions{
		LabelSelector: selector,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	result := make([]*PodStatus, 0, len(pods.Items))
	for i := range pods.Items {
		result = append(result, r.toPodStatus(&pods.Items[i]))
	}

	return result, nil
}

// DeletePod 删除 Pod
func (r *Runner) DeletePod(ctx context.Context, name string) error {
	err := r.client.CoreV1().Pods(r.config.Namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete pod: %w", err)
	}
	return nil
}

// RestartPod 重启 Pod
func (r *Runner) RestartPod(ctx context.Context, name string) error {
	// 删除后重新创建
	pod, err := r.client.CoreV1().Pods(r.config.Namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get pod for restart: %w", err)
	}

	// 删除 Pod
	if err := r.DeletePod(ctx, name); err != nil {
		return err
	}

	// 等待删除完成
	time.Sleep(2 * time.Second)

	// 重新创建 (清除某些字段)
	pod.ResourceVersion = ""
	pod.UID = ""
	pod.CreationTimestamp = metav1.Time{}
	pod.Status = corev1.PodStatus{}

	_, err = r.client.CoreV1().Pods(r.config.Namespace).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to recreate pod: %w", err)
	}

	return nil
}

// ScaleDeployment 扩缩容 Deployment
func (r *Runner) ScaleDeployment(ctx context.Context, name string, replicas int32) error {
	deployment, err := r.client.AppsV1().Deployments(r.config.Namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	deployment.Spec.Replicas = &replicas
	_, err = r.client.AppsV1().Deployments(r.config.Namespace).Update(ctx, deployment, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to scale deployment: %w", err)
	}

	return nil
}

// GetPodLogs 获取 Pod 日志
func (r *Runner) GetPodLogs(ctx context.Context, name string, tailLines int64) (string, error) {
	req := r.client.CoreV1().Pods(r.config.Namespace).GetLogs(name, &corev1.PodLogOptions{
		TailLines: &tailLines,
	})

	logs, err := req.Do(ctx).Raw()
	if err != nil {
		return "", fmt.Errorf("failed to get pod logs: %w", err)
	}

	return string(logs), nil
}

// ExecInPod 在 Pod 中执行命令
func (r *Runner) ExecInPod(ctx context.Context, name string, command []string) (string, string, error) {
	if r.restConfig == nil {
		return "", "", fmt.Errorf("rest config is required for exec")
	}

	req := r.client.CoreV1().RESTClient().
		Post().
		Resource("pods").
		Name(name).
		Namespace(r.config.Namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Command: command,
			Stdin:   false,
			Stdout:  true,
			Stderr:  true,
			TTY:     false,
		}, scheme.ParameterCodec)

	executor, err := remotecommand.NewSPDYExecutor(r.restConfig, "POST", req.URL())
	if err != nil {
		return "", "", fmt.Errorf("failed to create SPDY executor: %w", err)
	}

	var stdout, stderr bytes.Buffer
	err = executor.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  nil,
		Stdout: &stdout,
		Stderr: &stderr,
		Tty:    false,
	})
	if err != nil {
		return stdout.String(), stderr.String(), fmt.Errorf("failed to execute command in pod: %w", err)
	}

	return stdout.String(), stderr.String(), nil
}

// WaitForPodReady 等待 Pod 就绪
func (r *Runner) WaitForPodReady(ctx context.Context, name string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for pod to be ready")
		case <-ticker.C:
			pod, err := r.client.CoreV1().Pods(r.config.Namespace).Get(ctx, name, metav1.GetOptions{})
			if err != nil {
				return err
			}

			// 检查是否就绪
			for _, condition := range pod.Status.Conditions {
				if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
					return nil
				}
			}
		}
	}
}

// 内部方法: 转换 Pod 状态
func (r *Runner) toPodStatus(pod *corev1.Pod) *PodStatus {
	status := &PodStatus{
		Name:      pod.Name,
		Namespace: pod.Namespace,
		Phase:     string(pod.Status.Phase),
		Conditions: make([]PodCondition, 0, len(pod.Status.Conditions)),
	}

	if pod.Status.StartTime != nil {
		status.StartTime = &pod.Status.StartTime.Time
	}

	// 检查就绪状态
	for _, condition := range pod.Status.Conditions {
		status.Conditions = append(status.Conditions, PodCondition{
			Type:    string(condition.Type),
			Status:  string(condition.Status),
			Reason:  condition.Reason,
			Message: condition.Message,
		})

		if condition.Type == corev1.PodReady {
			status.Ready = condition.Status == corev1.ConditionTrue
		}
	}

	// 获取重启次数
	for _, containerStatus := range pod.Status.ContainerStatuses {
		status.Restarts += containerStatus.RestartCount
	}

	// 获取资源使用 (简化版，实际需要 metrics-server)
	if len(pod.Spec.Containers) > 0 {
		container := pod.Spec.Containers[0]
		status.Resources.CPU = container.Resources.Requests.Cpu().String()
		status.Resources.Memory = container.Resources.Requests.Memory().String()
	}

	return status
}

// 辅助函数
func resourceQuantity(s string) resource.Quantity {
	return resource.MustParse(s)
}

// ServiceManager 服务管理器
type ServiceManager struct {
	runner *Runner
}

// NewServiceManager 创建服务管理器
func NewServiceManager(runner *Runner) *ServiceManager {
	return &ServiceManager{runner: runner}
}

// ExposeService 暴露服务
func (s *ServiceManager) ExposeService(ctx context.Context, name string, ports []PortMapping) error {
	servicePorts := make([]corev1.ServicePort, 0, len(ports))
	for _, p := range ports {
		protocol := corev1.ProtocolTCP
		if p.Protocol == "UDP" {
			protocol = corev1.ProtocolUDP
		}
		servicePorts = append(servicePorts, corev1.ServicePort{
			Name:       p.Name,
			Port:       p.ContainerPort,
			TargetPort: intstr.FromInt(int(p.ContainerPort)),
			Protocol:   protocol,
		})
	}

	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: s.runner.config.Namespace,
			Labels: map[string]string{
				"app":       name,
				"managed-by": "k8srunner",
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app": name,
			},
			Ports:    servicePorts,
			Type:     corev1.ServiceTypeClusterIP,
		},
	}

	_, err := s.runner.client.CoreV1().Services(s.runner.config.Namespace).Create(ctx, service, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	return nil
}

// DeleteService 删除服务
func (s *ServiceManager) DeleteService(ctx context.Context, name string) error {
	err := s.runner.client.CoreV1().Services(s.runner.config.Namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete service: %w", err)
	}
	return nil
}
