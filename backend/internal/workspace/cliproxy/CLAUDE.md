# CLIProxy - 云端用户工作区代理

> 自动为每个用户创建独立的 K8s Pod 作为 AI API 代理，提供隔离的工作环境

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **CLIProxyAPI**: `../../../../references/CLIProxyAPI/`
  - 核心文件: `cmd/server/main.go` - 服务器入口
  - 核心文件: `internal/api/server.go` - API 服务器
  - 核心文件: `internal/api/modules/amp/` - AI 模型代理模块
  - 核心文件: `internal/auth/` - 多种认证方式
  - 用途: 云端工作区代理，用户选择云部署时自动创建 Pod

- **Kubernetes client-go**: `../../../../references/kubernetes/`
  - 核心文件: `staging/src/k8s.io/client-go/kubernetes/` - K8S 客户端
  - 核心文件: `staging/src/k8s.io/api/core/v1/` - Pod/Service API
  - 用途: K8S 资源管理、Pod 创建和监控

### 辅助参考
- **Gin**: `../../../../references/gin/`
  - 核心文件: `gin.go` - Web 框架
  - 用途: HTTP API 服务器

### 架构对比

**CLIProxyAPI 架构**:
```
CLIProxyAPI:
├── Server (服务器)
│   ├── HTTP Server (Gin)
│   ├── WebSocket Server
│   └── gRPC Server
├── Modules (模块)
│   ├── AMP (AI Model Proxy)
│   │   ├── OpenAI Adapter
│   │   ├── Claude Adapter
│   │   ├── Gemini Adapter
│   │   └── Router (路由)
│   ├── Auth (认证)
│   │   ├── JWT
│   │   ├── API Key
│   │   └── OAuth2
│   └── Storage (存储)
│       ├── File Storage
│       └── Cache
└── Config (配置)
    ├── YAML Config
    ├── Env Variables
    └── Dynamic Reload
```

**Kubernetes Pod 架构**:
```
Kubernetes:
├── Pod (容器组)
│   ├── Containers (容器)
│   ├── Volumes (卷)
│   ├── Network (网络)
│   └── Resources (资源)
├── Service (服务)
│   ├── ClusterIP
│   ├── NodePort
│   └── LoadBalancer
├── ConfigMap (配置)
│   └── Application Config
└── Lifecycle (生命周期)
    ├── Init Containers
    ├── Liveness Probe
    ├── Readiness Probe
    └── Termination
```

**GAAS CLIProxy 适配**:
```
GAAS CLIProxy:
├── Pod Manager - 参考 K8S client-go
│   ├── Pod Creation (自动创建)
│   ├── Pod Lifecycle (生命周期管理)
│   ├── Resource Limits (资源限制)
│   └── Auto Cleanup (自动清理)
├── Proxy Service - 参考 CLIProxyAPI
│   ├── Multi-Protocol Support
│   │   ├── OpenAI Compatible
│   │   ├── Claude Compatible
│   │   ├── Gemini Compatible
│   │   └── MCP Protocol
│   ├── Smart Routing (智能路由)
│   │   ├── Cost Priority
│   │   ├── Latency Priority
│   │   └── Quality Priority
│   └── Caching (缓存)
│       ├── Response Cache
│       └── Token Cache
├── Isolation - K8S 原生
│   ├── Namespace Isolation
│   ├── Network Policy
│   ├── Resource Quota
│   └── Security Context
└── Monitoring - 扩展
    ├── Metrics Collection
    ├── Health Checks
    ├── Idle Detection
    └── Auto Scaling
```

### 代码示例

参考 `kubernetes/staging/src/k8s.io/client-go/kubernetes/clientset.go:1-100`:
```go
// Pod 管理器（参考 K8S client-go + CLIProxyAPI）
package cliproxy

import (
    "context"
    "fmt"
    "sync"
    "time"

    "k8s.io/client-go/kubernetes"
    "k8s.io/client-go/rest"
    corev1 "k8s.io/api/core/v1"
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type PodManager struct {
    k8sClient *kubernetes.Clientset
    namespace string
    config    *Config
    pods      sync.Map // userID -> *UserPod
}

// NewPodManager 创建 Pod 管理器（参考 K8S client-go NewForConfig）
func NewPodManager(config *Config) (*PodManager, error) {
    // 1. 创建 K8s 客户端（参考 client-go InClusterConfig）
    k8sConfig, err := rest.InClusterConfig()
    if err != nil {
        return nil, err
    }

    clientset, err := kubernetes.NewForConfig(k8sConfig)
    if err != nil {
        return nil, err
    }

    manager := &PodManager{
        k8sClient: clientset,
        namespace: config.Namespace,
        config:    config,
    }

    // 2. 启动监控协程（GAAS 扩展）
    go manager.monitorPods()

    return manager, nil
}

// GetOrCreatePod 获取或创建用户的 Pod（参考 CLIProxyAPI）
func (m *PodManager) GetOrCreatePod(ctx context.Context, userID string) (*UserPod, error) {
    // 1. 检查是否已存在
    if pod, ok := m.pods.Load(userID); ok {
        userPod := pod.(*UserPod)
        if userPod.Status == PodStatusRunning {
            // 更新最后访问时间（GAAS 扩展）
            userPod.UpdateLastAccess()
            return userPod, nil
        }
    }

    // 2. 创建新 Pod（参考 K8S Pod API）
    userPod, err := m.createPod(ctx, userID)
    if err != nil {
        return nil, err
    }

    m.pods.Store(userID, userPod)

    return userPod, nil
}

// createPod 创建用户 Pod（参考 K8S client-go Create）
func (m *PodManager) createPod(ctx context.Context, userID string) (*UserPod, error) {
    podName := fmt.Sprintf("cliproxy-%s", userID)

    // 1. 构建 Pod 规格（参考 K8S Pod Spec）
    pod := m.buildPodSpec(userID, podName)

    // 2. 构建 Service（参考 K8S Service Spec）
    service := m.buildServiceSpec(userID, podName)

    // 3. 构建 ConfigMap（参考 CLIProxyAPI Config）
    configMap := m.buildConfigMapSpec(userID, podName)

    // 4. 创建 K8S 资源（参考 client-go Create）
    podsClient := m.k8sClient.CoreV1().Pods(m.namespace)
    _, err := podsClient.Create(ctx, pod, metav1.CreateOptions{})
    if err != nil {
        return nil, fmt.Errorf("failed to create pod: %w", err)
    }

    servicesClient := m.k8sClient.CoreV1().Services(m.namespace)
    _, err = servicesClient.Create(ctx, service, metav1.CreateOptions{})
    if err != nil {
        return nil, fmt.Errorf("failed to create service: %w", err)
    }

    configMapsClient := m.k8sClient.CoreV1().ConfigMaps(m.namespace)
    _, err = configMapsClient.Create(ctx, configMap, metav1.CreateOptions{})
    if err != nil {
        return nil, fmt.Errorf("failed to create configmap: %w", err)
    }

    // 5. 等待 Pod 就绪（参考 K8S Watch API）
    if err := m.waitForPodReady(ctx, podName); err != nil {
        return nil, err
    }

    userPod := &UserPod{
        UserID:       userID,
        PodName:      podName,
        Namespace:    m.namespace,
        Status:       PodStatusRunning,
        CreatedAt:    time.Now(),
        LastAccessAt: time.Now(),
        ProxyURL:     fmt.Sprintf("http://%s.%s.svc.cluster.local:8080", podName, m.namespace),
    }

    return userPod, nil
}

// monitorPods 监控 Pod 状态，自动清理空闲 Pod（GAAS 扩展）
func (m *PodManager) monitorPods() {
    ticker := time.NewTicker(1 * time.Minute)
    defer ticker.Stop()

    for range ticker.C {
        m.pods.Range(func(key, value interface{}) bool {
            userPod := value.(*UserPod)

            // 检查是否空闲超时
            if userPod.IsIdle(m.config.IdleTimeout) {
                slog.Info("stopping idle pod",
                    "user_id", userPod.UserID,
                    "idle_time", time.Since(userPod.LastAccessAt),
                )
                m.StopPod(context.Background(), userPod.UserID)
            }

            return true
        })
    }
}
```

参考 `CLIProxyAPI/internal/config/config.go:1-100`:
```go
// 代理配置（参考 CLIProxyAPI Config）
package cliproxy

type ProxyConfig struct {
    Port      int                    `yaml:"port"`
    UserID    string                 `yaml:"user_id"`
    Models    []ModelConfig          `yaml:"models"`
    Routing   RoutingConfig          `yaml:"routing"`
    Cache     CacheConfig            `yaml:"cache"`
    Auth      AuthConfig             `yaml:"auth"`
}

type ModelConfig struct {
    Name     string            `yaml:"name"`
    Provider string            `yaml:"provider"` // openai, anthropic, google
    APIKey   string            `yaml:"api_key"`
    BaseURL  string            `yaml:"base_url,omitempty"`
    Metadata map[string]string `yaml:"metadata,omitempty"`
}

type RoutingConfig struct {
    Strategy string   `yaml:"strategy"` // cost_priority, latency_priority, quality_priority
    Fallback bool     `yaml:"fallback"`
    Retry    int      `yaml:"retry"`
}

// buildConfigMapSpec 构建 ConfigMap（参考 CLIProxyAPI + K8S ConfigMap）
func (m *PodManager) buildConfigMapSpec(userID, podName string) *corev1.ConfigMap {
    // 1. 从数据库加载用户配置
    userConfig := m.loadUserConfig(userID)

    // 2. 生成代理配置 YAML（参考 CLIProxyAPI Config Format）
    configYAML := fmt.Sprintf(`
port: 8080
user_id: %s
models:
  - name: gpt-4
    provider: openai
    api_key: ${OPENAI_API_KEY}
  - name: claude-3-opus
    provider: anthropic
    api_key: ${ANTHROPIC_API_KEY}
  - name: gemini-pro
    provider: google
    api_key: ${GOOGLE_API_KEY}
routing:
  strategy: cost_priority
  fallback: true
  retry: 3
cache:
  enabled: true
  ttl: 3600
  max_size: 1GB
auth:
  type: jwt
  secret: ${JWT_SECRET}
`, userID)

    // 3. 创建 ConfigMap（参考 K8S ConfigMap Spec）
    return &corev1.ConfigMap{
        ObjectMeta: metav1.ObjectMeta{
            Name:      podName + "-config",
            Namespace: m.namespace,
            Labels: map[string]string{
                "app":     "cliproxy",
                "user-id": userID,
            },
        },
        Data: map[string]string{
            "proxy-config.yaml": configYAML,
        },
    }
}
```

### 核心创新

**相比 CLIProxyAPI 和标准 K8S 部署的扩展**:
1. **自动化 Pod 管理**: 用户无需手动创建，系统自动分配和管理
2. **智能空闲检测**: 自动检测空闲 Pod 并清理，节省资源
3. **动态配置注入**: 从数据库加载用户配置，动态生成 ConfigMap
4. **多租户隔离**: 每个用户独立 Pod，完全隔离
5. **资源配额控制**: 自动限制每个用户的资源使用
6. **健康监控**: 实时监控 Pod 状态和资源使用
7. **成本优化**: 按需创建，空闲自动休眠，降低成本

## 项目概述

CLIProxy 是 GAAS Platform 的云端工作区代理服务，为每个用户自动创建和管理独立的 Kubernetes Pod。每个 Pod 运行一个 AI API 代理服务器，支持多种 AI 协议（OpenAI、Claude、Gemini 等），为用户提供隔离、安全的 AI 服务访问环境。

### 核心价值

- 🔒 **资源隔离** - 每个用户独立的 Pod，互不影响
- 🚀 **自动管理** - 自动创建、启动、停止、销毁 Pod
- 🔄 **智能路由** - 自动选择最优 AI 模型和服务
- 💰 **成本优化** - 按需创建，空闲自动休眠
- 🛠️ **多协议支持** - 支持 OpenAI、Claude、Gemini、MCP 等

## 技术栈

- **语言**: Go 1.23+
- **K8s**: client-go
- **HTTP**: Gin
- **数据库**: PostgreSQL
- **缓存**: Redis
- **存储**: MinIO (S3)

## 项目结构

```
cliproxy/
├── manager.go              # Pod 管理器
├── pod.go                  # Pod 操作
├── proxy.go                # 代理服务配置
├── lifecycle.go            # 生命周期管理
├── monitor.go              # 监控和健康检查
├── types.go                # 类型定义
└── CLAUDE.md               # 本文档
```

## 核心功能

### 1. Pod 管理器 ⭐⭐⭐

**功能描述**: 管理用户 Pod 的创建、启动、停止、销毁

**实现** (`manager.go`):
```go
package cliproxy

import (
	"context"
	"fmt"
	"sync"
	"time"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type PodManager struct {
	k8sClient *kubernetes.Clientset
	namespace string
	config    *Config
	pods      sync.Map // userID -> *UserPod
}

type Config struct {
	Namespace       string
	ImageRegistry   string
	ProxyImage      string
	ProxyVersion    string
	ResourceLimits  ResourceLimits
	IdleTimeout     time.Duration
	MaxPodsPerUser  int
}

type ResourceLimits struct {
	CPURequest    string
	CPULimit      string
	MemoryRequest string
	MemoryLimit   string
}

func NewPodManager(config *Config) (*PodManager, error) {
	// 创建 K8s 客户端
	k8sConfig, err := rest.InClusterConfig()
	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		return nil, err
	}

	manager := &PodManager{
		k8sClient: clientset,
		namespace: config.Namespace,
		config:    config,
	}

	// 启动监控协程
	go manager.monitorPods()

	return manager, nil
}

// GetOrCreatePod 获取或创建用户的 Pod
func (m *PodManager) GetOrCreatePod(ctx context.Context, userID string) (*UserPod, error) {
	// 检查是否已存在
	if pod, ok := m.pods.Load(userID); ok {
		userPod := pod.(*UserPod)
		if userPod.Status == PodStatusRunning {
			return userPod, nil
		}
	}

	// 创建新 Pod
	userPod, err := m.createPod(ctx, userID)
	if err != nil {
		return nil, err
	}

	m.pods.Store(userID, userPod)

	return userPod, nil
}

// createPod 创建用户 Pod
func (m *PodManager) createPod(ctx context.Context, userID string) (*UserPod, error) {
	podName := fmt.Sprintf("cliproxy-%s", userID)

	// 创建 Pod 定义
	pod := m.buildPodSpec(userID, podName)

	// 创建 Service
	service := m.buildServiceSpec(userID, podName)

	// 创建 ConfigMap（存储代理配置）
	configMap := m.buildConfigMapSpec(userID, podName)

	// 应用到 K8s
	if err := m.applyResources(ctx, pod, service, configMap); err != nil {
		return nil, err
	}

	// 等待 Pod 就绪
	if err := m.waitForPodReady(ctx, podName); err != nil {
		return nil, err
	}

	userPod := &UserPod{
		UserID:    userID,
		PodName:   podName,
		Namespace: m.namespace,
		Status:    PodStatusRunning,
		CreatedAt: time.Now(),
		LastAccessAt: time.Now(),
		ProxyURL:  fmt.Sprintf("http://%s.%s.svc.cluster.local:8080", podName, m.namespace),
	}

	return userPod, nil
}

// StopPod 停止用户 Pod
func (m *PodManager) StopPod(ctx context.Context, userID string) error {
	pod, ok := m.pods.Load(userID)
	if !ok {
		return fmt.Errorf("pod not found for user %s", userID)
	}

	userPod := pod.(*UserPod)
	userPod.Status = PodStatusStopped

	// 删除 K8s 资源
	return m.deleteResources(ctx, userPod.PodName)
}

// monitorPods 监控 Pod 状态，自动清理空闲 Pod
func (m *PodManager) monitorPods() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.pods.Range(func(key, value interface{}) bool {
			userPod := value.(*UserPod)

			// 检查是否空闲超时
			if time.Since(userPod.LastAccessAt) > m.config.IdleTimeout {
				m.StopPod(context.Background(), userPod.UserID)
			}

			return true
		})
	}
}
```

### 2. Pod 规格构建 ⭐⭐⭐

**功能描述**: 构建 Pod、Service、ConfigMap 的 K8s 规格

**实现** (`pod.go`):
```go
package cliproxy

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func (m *PodManager) buildPodSpec(userID, podName string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":     "cliproxy",
				"user-id": userID,
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "proxy",
					Image: fmt.Sprintf("%s/%s:%s", m.config.ImageRegistry, m.config.ProxyImage, m.config.ProxyVersion),
					Ports: []corev1.ContainerPort{
						{
							Name:          "http",
							ContainerPort: 8080,
							Protocol:      corev1.ProtocolTCP,
						},
					},
					Env: []corev1.EnvVar{
						{
							Name:  "USER_ID",
							Value: userID,
						},
						{
							Name:  "CONFIG_PATH",
							Value: "/config/proxy-config.yaml",
						},
					},
					VolumeMounts: []corev1.VolumeMount{
						{
							Name:      "config",
							MountPath: "/config",
						},
						{
							Name:      "data",
							MountPath: "/data",
						},
					},
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse(m.config.ResourceLimits.CPURequest),
							corev1.ResourceMemory: resource.MustParse(m.config.ResourceLimits.MemoryRequest),
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse(m.config.ResourceLimits.CPULimit),
							corev1.ResourceMemory: resource.MustParse(m.config.ResourceLimits.MemoryLimit),
						},
					},
					LivenessProbe: &corev1.Probe{
						ProbeHandler: corev1.ProbeHandler{
							HTTPGet: &corev1.HTTPGetAction{
								Path: "/health",
								Port: intstr.FromInt(8080),
							},
						},
						InitialDelaySeconds: 30,
						PeriodSeconds:       10,
					},
					ReadinessProbe: &corev1.Probe{
						ProbeHandler: corev1.ProbeHandler{
							HTTPGet: &corev1.HTTPGetAction{
								Path: "/ready",
								Port: intstr.FromInt(8080),
							},
						},
						InitialDelaySeconds: 10,
						PeriodSeconds:       5,
					},
				},
			},
			Volumes: []corev1.Volume{
				{
					Name: "config",
					VolumeSource: corev1.VolumeSource{
						ConfigMap: &corev1.ConfigMapVolumeSource{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: podName + "-config",
							},
						},
					},
				},
				{
					Name: "data",
					VolumeSource: corev1.VolumeSource{
						EmptyDir: &corev1.EmptyDirVolumeSource{},
					},
				},
			},
			RestartPolicy: corev1.RestartPolicyAlways,
		},
	}
}

func (m *PodManager) buildServiceSpec(userID, podName string) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":     "cliproxy",
				"user-id": userID,
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app":     "cliproxy",
				"user-id": userID,
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "http",
					Port:       8080,
					TargetPort: intstr.FromInt(8080),
					Protocol:   corev1.ProtocolTCP,
				},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}
}

func (m *PodManager) buildConfigMapSpec(userID, podName string) *corev1.ConfigMap {
	// 从数据库加载用户配置
	userConfig := m.loadUserConfig(userID)

	configYAML := fmt.Sprintf(`
port: 8080
user_id: %s
models:
  - name: gpt-4
    provider: openai
    api_key: ${OPENAI_API_KEY}
  - name: claude-3
    provider: anthropic
    api_key: ${ANTHROPIC_API_KEY}
  - name: gemini-pro
    provider: google
    api_key: ${GOOGLE_API_KEY}
routing:
  strategy: cost_priority
  fallback: true
cache:
  enabled: true
  ttl: 3600
`, userID)

	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName + "-config",
			Namespace: m.namespace,
		},
		Data: map[string]string{
			"proxy-config.yaml": configYAML,
		},
	}
}
```

### 3. 代理服务配置 ⭐⭐

**功能描述**: 配置代理服务的路由、认证、缓存等

**参考**: `references/CLIProxyAPI/internal/config/config.go`

```go
package cliproxy

type ProxyConfig struct {
	Port      int                    `yaml:"port"`
	UserID    string                 `yaml:"user_id"`
	Models    []ModelConfig          `yaml:"models"`
	Routing   RoutingConfig          `yaml:"routing"`
	Cache     CacheConfig            `yaml:"cache"`
	Auth      AuthConfig             `yaml:"auth"`
}

type ModelConfig struct {
	Name     string            `yaml:"name"`
	Provider string            `yaml:"provider"`
	APIKey   string            `yaml:"api_key"`
	BaseURL  string            `yaml:"base_url,omitempty"`
	Metadata map[string]string `yaml:"metadata,omitempty"`
}

type RoutingConfig struct {
	Strategy string   `yaml:"strategy"` // cost_priority, latency_priority, quality_priority
	Fallback bool     `yaml:"fallback"`
	Retry    int      `yaml:"retry"`
}

type CacheConfig struct {
	Enabled bool   `yaml:"enabled"`
	TTL     int    `yaml:"ttl"`
	MaxSize string `yaml:"max_size"`
}

type AuthConfig struct {
	Type   string `yaml:"type"` // jwt, api_key
	Secret string `yaml:"secret"`
}
```

### 4. 生命周期管理 ⭐⭐

**功能描述**: 管理 Pod 的完整生命周期

```go
package cliproxy

type PodStatus string

const (
	PodStatusPending  PodStatus = "pending"
	PodStatusRunning  PodStatus = "running"
	PodStatusStopped  PodStatus = "stopped"
	PodStatusFailed   PodStatus = "failed"
)

type UserPod struct {
	UserID       string
	PodName      string
	Namespace    string
	Status       PodStatus
	ProxyURL     string
	CreatedAt    time.Time
	LastAccessAt time.Time
	Metrics      *PodMetrics
}

type PodMetrics struct {
	RequestCount  int64
	TokensUsed    int64
	ErrorCount    int64
	AvgLatency    time.Duration
	CPUUsage      float64
	MemoryUsage   int64
}

// UpdateLastAccess 更新最后访问时间
func (p *UserPod) UpdateLastAccess() {
	p.LastAccessAt = time.Now()
}

// IsIdle 检查是否空闲
func (p *UserPod) IsIdle(timeout time.Duration) bool {
	return time.Since(p.LastAccessAt) > timeout
}

// GetMetrics 获取 Pod 指标
func (m *PodManager) GetMetrics(ctx context.Context, userID string) (*PodMetrics, error) {
	pod, ok := m.pods.Load(userID)
	if !ok {
		return nil, fmt.Errorf("pod not found")
	}

	userPod := pod.(*UserPod)
	return userPod.Metrics, nil
}
```

## 使用示例

### 1. 创建用户 Pod

```go
manager, err := cliproxy.NewPodManager(&cliproxy.Config{
	Namespace:      "gaas-workspace",
	ImageRegistry:  "registry.gaas.ai",
	ProxyImage:     "cliproxy",
	ProxyVersion:   "v1.0.0",
	ResourceLimits: cliproxy.ResourceLimits{
		CPURequest:    "500m",
		CPULimit:      "2000m",
		MemoryRequest: "512Mi",
		MemoryLimit:   "2Gi",
	},
	IdleTimeout:    30 * time.Minute,
	MaxPodsPerUser: 1,
})

// 为用户创建 Pod
userPod, err := manager.GetOrCreatePod(ctx, "user-123")
if err != nil {
	log.Fatal(err)
}

fmt.Printf("Proxy URL: %s\n", userPod.ProxyURL)
```

### 2. 使用代理服务

```go
// 用户通过代理 URL 访问 AI 服务
proxyURL := userPod.ProxyURL

// 调用 OpenAI 兼容接口
resp, err := http.Post(
	proxyURL+"/v1/chat/completions",
	"application/json",
	bytes.NewBuffer(requestBody),
)
```

### 3. 监控 Pod 状态

```go
// 获取 Pod 指标
metrics, err := manager.GetMetrics(ctx, "user-123")
fmt.Printf("Requests: %d, Tokens: %d, Errors: %d\n",
	metrics.RequestCount,
	metrics.TokensUsed,
	metrics.ErrorCount,
)
```

## 开发要点

### 1. 资源配额管理

```go
// 设置命名空间资源配额
resourceQuota := &corev1.ResourceQuota{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "workspace-quota",
		Namespace: namespace,
	},
	Spec: corev1.ResourceQuotaSpec{
		Hard: corev1.ResourceList{
			corev1.ResourcePods:   resource.MustParse("100"),
			corev1.ResourceCPU:    resource.MustParse("200"),
			corev1.ResourceMemory: resource.MustParse("200Gi"),
		},
	},
}
```

### 2. 网络策略

```go
// 限制 Pod 只能访问特定服务
networkPolicy := &networkingv1.NetworkPolicy{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "cliproxy-policy",
		Namespace: namespace,
	},
	Spec: networkingv1.NetworkPolicySpec{
		PodSelector: metav1.LabelSelector{
			MatchLabels: map[string]string{
				"app": "cliproxy",
			},
		},
		PolicyTypes: []networkingv1.PolicyType{
			networkingv1.PolicyTypeEgress,
		},
		Egress: []networkingv1.NetworkPolicyEgressRule{
			{
				To: []networkingv1.NetworkPolicyPeer{
					{
						PodSelector: &metav1.LabelSelector{
							MatchLabels: map[string]string{
								"app": "ai-service",
							},
						},
					},
				},
			},
		},
	},
}
```

### 3. 持久化存储

```go
// 为用户数据创建 PVC
pvc := &corev1.PersistentVolumeClaim{
	ObjectMeta: metav1.ObjectMeta{
		Name:      fmt.Sprintf("cliproxy-%s-data", userID),
		Namespace: namespace,
	},
	Spec: corev1.PersistentVolumeClaimSpec{
		AccessModes: []corev1.PersistentVolumeAccessMode{
			corev1.ReadWriteOnce,
		},
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceStorage: resource.MustParse("10Gi"),
			},
		},
	},
}
```

## 常用命令

```bash
# 查看用户 Pod
kubectl get pods -n gaas-workspace -l app=cliproxy

# 查看 Pod 日志
kubectl logs -n gaas-workspace cliproxy-user-123

# 进入 Pod
kubectl exec -it -n gaas-workspace cliproxy-user-123 -- /bin/sh

# 查看资源使用
kubectl top pods -n gaas-workspace -l app=cliproxy

# 删除用户 Pod
kubectl delete pod -n gaas-workspace cliproxy-user-123
```

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**参考项目**: CLIProxyAPI
