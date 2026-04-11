# OpenClaw 用户 Pod 分配系统

## 概述

OpenClaw 用户 Pod 分配系统是 GAAS Platform 的核心基础设施组件，负责为通过 OpenClaw 插件登录的用户动态分配 Kubernetes Pod，支持多工作空间并行处理任务。

**核心特性**:
- 用户级 Pod 动态分配
- 多工作空间并行处理
- 沙盒环境共享机制
- 自动资源回收
- 负载均衡调度

## 架构设计

```
┌─────────────────────────────────────────────────────────────────┐
│                    OpenClaw Pod 分配系统                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐      ┌─────────────┐      ┌─────────────┐     │
│  │  用户登录    │─────▶│  Pod 分配器  │─────▶│  K8s 集群   │     │
│  │  OpenClaw   │      │  Allocator  │      │  Manager    │     │
│  └─────────────┘      └──────┬──────┘      └─────────────┘     │
│                               │                                  │
│                               ▼                                  │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │                    用户 Pod 池                           │    │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐       │    │
│  │  │ User A  │ │ User B  │ │ User C  │ │  ...    │       │    │
│  │  │  Pod    │ │  Pod    │ │  Pod    │ │         │       │    │
│  │  │ (沙盒)  │ │ (沙盒)  │ │ (沙盒)  │ │         │       │    │
│  │  └────┬────┘ └────┬────┘ └────┬────┘ └─────────┘       │    │
│  │       │           │           │                         │    │
│  └───────┼───────────┼───────────┼─────────────────────────┘    │
│          │           │           │                              │
│          ▼           ▼           ▼                              │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐               │
│  │ 开发工作台  │ │ 金融工作台  │ │ 视频工作台  │               │
│  │ Dev WB      │ │ Finance WB  │ │ Video WB    │               │
│  └─────────────┘ └─────────────┘ └─────────────┘               │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## 核心概念

### 1. 用户 Pod (User Pod)
- 每个登录用户分配一个专属 Pod
- Pod 内包含共享沙盒环境
- 支持多个工作空间并发访问
- 用户注销后 Pod 可回收或保留

### 2. 工作空间 (Workspace)
- 开发工作台 (Dev Workbench)
- 金融工作台 (Finance Workbench)
- 视频工作台 (Video Workbench)
- 电商工作台 (E-commerce Workbench)
- 营销工作台 (Marketing Workbench)

### 3. 沙盒环境 (Sandbox)
- 同一用户的所有工作空间共享一个沙盒
- 沙盒包含：文件系统、环境变量、配置、缓存
- 工作空间间数据隔离但可共享

### 4. Pod 生命周期
```
Pending → Creating → Running → Active → Terminating → Terminated
   │          │          │         │          │
   │          │          │         │          └─ 资源回收
   │          │          │         └─ 用户注销/超时
   │          │          └─ 健康检查通过
   │          └─ 拉取镜像、创建容器
   └─ 等待资源
```

## API 设计

### Pod 分配
```go
// 用户登录时分配 Pod
POST /api/v1/openclaw/pod/allocate
{
    "user_id": "user_123",
    "session_id": "sess_xxx",
    "workspaces": ["dev", "finance", "video"],
    "resource_requirements": {
        "cpu": "2",
        "memory": "4Gi",
        "storage": "10Gi"
    }
}

Response:
{
    "pod_id": "pod_user_123_xxx",
    "pod_ip": "10.0.1.100",
    "status": "running",
    "workspaces": [
        {
            "type": "dev",
            "endpoint": "ws://10.0.1.100:8081",
            "status": "ready"
        },
        {
            "type": "finance",
            "endpoint": "ws://10.0.1.100:8082",
            "status": "ready"
        }
    ],
    "sandbox_path": "/sandbox/user_123",
    "expires_at": "2024-01-01T12:00:00Z"
}
```

### Pod 状态查询
```go
GET /api/v1/openclaw/pod/:user_id/status

Response:
{
    "pod_id": "pod_user_123_xxx",
    "status": "running",
    "health": "healthy",
    "workspaces": {
        "dev": {"status": "active", "tasks": 3},
        "finance": {"status": "idle", "tasks": 0},
        "video": {"status": "active", "tasks": 1}
    },
    "resource_usage": {
        "cpu_percent": 45,
        "memory_percent": 60,
        "storage_used": "2.5Gi"
    },
    "last_activity": "2024-01-01T11:30:00Z"
}
```

### 工作空间任务提交
```go
POST /api/v1/openclaw/pod/:user_id/workspace/:type/task
{
    "task_type": "code_generation",
    "instruction": "实现用户认证模块",
    "context": {
        "language": "go",
        "framework": "gin"
    },
    "priority": "normal"
}

Response:
{
    "task_id": "task_xxx",
    "status": "queued",
    "workspace": "dev",
    "estimated_time": 120
}
```

### Pod 释放
```go
POST /api/v1/openclaw/pod/:user_id/release
{
    "preserve_sandbox": true,  // 保留沙盒数据
    "release_delay": 300       // 延迟5分钟释放
}
```

## 业务逻辑

### 1. Pod 分配策略
```go
func (s *PodService) AllocatePod(ctx context.Context, req *AllocateRequest) (*Pod, error) {
    // 1. 检查用户是否已有活跃 Pod
    existingPod, err := s.repo.GetActivePodByUserID(ctx, req.UserID)
    if err != nil {
        return nil, err
    }

    // 2. 如果存在且健康，复用现有 Pod
    if existingPod != nil && existingPod.IsHealthy() {
        // 添加新的工作空间到现有 Pod
        return s.addWorkspacesToPod(ctx, existingPod, req.Workspaces)
    }

    // 3. 检查资源配额
    if err := s.checkResourceQuota(ctx, req.UserID, req.ResourceRequirements); err != nil {
        return nil, err
    }

    // 4. 选择最优节点
    node := s.scheduler.SelectNode(req.ResourceRequirements)
    if node == nil {
        return nil, ErrNoAvailableNode
    }

    // 5. 创建 Pod
    pod := &Pod{
        ID:        generatePodID(req.UserID),
        UserID:    req.UserID,
        Node:      node,
        Status:    PodStatusPending,
        Workspaces: make(map[string]*Workspace),
        SandboxPath: fmt.Sprintf("/sandbox/%s", req.UserID),
        CreatedAt: time.Now(),
        ExpiresAt: time.Now().Add(24 * time.Hour),
    }

    // 6. 启动工作空间容器
    for _, wsType := range req.Workspaces {
        workspace := s.createWorkspace(pod, wsType)
        pod.Workspaces[wsType] = workspace
    }

    // 7. 保存到数据库
    if err := s.repo.Create(ctx, pod); err != nil {
        return nil, err
    }

    // 8. 异步创建 K8s Pod
    go s.k8sManager.CreatePod(pod)

    return pod, nil
}
```

### 2. 沙盒共享机制
```go
func (s *PodService) SetupSharedSandbox(pod *Pod) error {
    // 1. 创建共享存储卷
    sharedVolume := &v1.Volume{
        Name: "sandbox",
        VolumeSource: v1.VolumeSource{
            PersistentVolumeClaim: &v1.PersistentVolumeClaimVolumeSource{
                ClaimName: fmt.Sprintf("sandbox-%s", pod.UserID),
            },
        },
    }

    // 2. 所有工作空间挂载同一沙盒
    for _, ws := range pod.Workspaces {
        ws.Volumes = append(ws.Volumes, sharedVolume)
        ws.VolumeMounts = append(ws.VolumeMounts, v1.VolumeMount{
            Name:      "sandbox",
            MountPath: "/workspace/sandbox",
        })
    }

    // 3. 初始化沙盒环境
    sandboxConfig := &SandboxConfig{
        UserID:     pod.UserID,
        BaseImage:  "gaas/sandbox-base:latest",
        Tools:      []string{"git", "python", "node", "go"},
        Extensions: s.getUserExtensions(pod.UserID),
    }

    return s.sandboxManager.Initialize(sandboxConfig)
}
```

### 3. 工作空间任务调度
```go
func (s *PodService) ScheduleTask(ctx context.Context, userID string, task *Task) error {
    // 1. 获取用户 Pod
    pod, err := s.repo.GetActivePodByUserID(ctx, userID)
    if err != nil {
        return err
    }

    // 2. 获取对应工作空间
    workspace, ok := pod.Workspaces[task.WorkspaceType]
    if !ok {
        return ErrWorkspaceNotFound
    }

    // 3. 检查工作空间负载
    if workspace.TaskCount >= workspace.MaxConcurrentTasks {
        // 加入等待队列
        return s.taskQueue.Enqueue(ctx, task)
    }

    // 4. 提交任务到工作空间
    task.PodID = pod.ID
    task.Status = TaskStatusRunning
    workspace.TaskCount++

    // 5. 异步执行任务
    go s.executeTask(workspace, task)

    return s.repo.Update(ctx, pod)
}
```

### 4. 资源回收策略
```go
func (s *PodService) CleanupInactivePods(ctx context.Context) error {
    // 1. 查找超时 Pod
    expiredPods, err := s.repo.GetExpiredPods(ctx, time.Now().Add(-30*time.Minute))
    if err != nil {
        return err
    }

    for _, pod := range expiredPods {
        // 2. 检查是否有活跃任务
        hasActiveTasks := false
        for _, ws := range pod.Workspaces {
            if ws.TaskCount > 0 {
                hasActiveTasks = true
                break
            }
        }

        // 3. 如果没有活跃任务，回收 Pod
        if !hasActiveTasks {
            // 保存沙盒快照
            if err := s.sandboxManager.Snapshot(pod.SandboxPath); err != nil {
                s.logger.Error("failed to snapshot sandbox", "error", err)
            }

            // 删除 K8s Pod
            if err := s.k8sManager.DeletePod(pod.ID); err != nil {
                s.logger.Error("failed to delete pod", "error", err)
            }

            // 更新状态
            pod.Status = PodStatusTerminated
            s.repo.Update(ctx, pod)
        }
    }

    return nil
}
```

## 配置

```yaml
openclaw_pod:
  # 资源限制
  resources:
    default_cpu: "2"
    default_memory: "4Gi"
    default_storage: "10Gi"
    max_cpu: "8"
    max_memory: "16Gi"

  # 工作空间配置
  workspaces:
    dev:
      image: "gaas/dev-workspace:latest"
      port: 8081
      tools: ["vscode", "terminal", "git"]
    finance:
      image: "gaas/finance-workspace:latest"
      port: 8082
      tools: ["jupyter", "pandas", "numpy"]
    video:
      image: "gaas/video-workspace:latest"
      port: 8083
      tools: ["ffmpeg", "opencv", "timeline"]
    ecommerce:
      image: "gaas/ecommerce-workspace:latest"
      port: 8084
      tools: ["product-manager", "order-system"]

  # 生命周期配置
  lifecycle:
    max_idle_time: 30m       # 最大空闲时间
    max_session_time: 24h    # 最大会话时间
    grace_period: 5m         # 优雅关闭时间
    preserve_sandbox: true   # 保留沙盒数据

  # 调度配置
  scheduler:
    strategy: "least-loaded"  # 调度策略
    node_selector:
      app: "openclaw"
    tolerations:
      - key: "dedicated"
        operator: "Equal"
        value: "openclaw"
```

## 数据库模型

### Pod 表
```sql
CREATE TABLE openclaw_pods (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    node_name VARCHAR(128),
    pod_ip VARCHAR(32),
    status VARCHAR(32) NOT NULL,
    sandbox_path VARCHAR(256),
    resource_cpu VARCHAR(32),
    resource_memory VARCHAR(32),
    resource_storage VARCHAR(32),
    created_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    last_activity TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_status (status),
    INDEX idx_expires_at (expires_at)
);
```

### Workspace 表
```sql
CREATE TABLE openclaw_workspaces (
    id VARCHAR(64) PRIMARY KEY,
    pod_id VARCHAR(64) NOT NULL,
    type VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL,
    endpoint VARCHAR(256),
    task_count INT DEFAULT 0,
    max_concurrent_tasks INT DEFAULT 5,
    created_at TIMESTAMP NOT NULL,
    FOREIGN KEY (pod_id) REFERENCES openclaw_pods(id),
    INDEX idx_pod_id (pod_id),
    INDEX idx_type (type)
);
```

## 集成指南

### 1. 用户登录流程
```go
// 用户通过 OpenClaw 登录
func (h *Handler) Login(c *gin.Context) {
    // 1. 验证用户身份
    user := h.authService.Authenticate(c)

    // 2. 分配 Pod
    pod, err := h.podService.AllocatePod(c, &AllocateRequest{
        UserID:     user.ID,
        Workspaces: []string{"dev", "finance", "video"},
    })
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    // 3. 返回 Pod 信息和工作空间地址
    c.JSON(200, gin.H{
        "user":       user,
        "pod":        pod,
        "workspaces": pod.Workspaces,
    })
}
```

### 2. 前端集成
```typescript
// 连接工作空间 WebSocket
const connectWorkspace = (workspaceType: string) => {
    const ws = new WebSocket(`ws://pod-ip:port/${workspaceType}`);

    ws.onopen = () => {
        console.log(`${workspaceType} workspace connected`);
    };

    ws.onmessage = (event) => {
        const task = JSON.parse(event.data);
        handleTaskUpdate(task);
    };

    return ws;
};

// 并行连接多个工作空间
const workspaces = {
    dev: connectWorkspace('dev'),
    finance: connectWorkspace('finance'),
    video: connectWorkspace('video'),
};
```

## 监控指标

- `openclaw_pods_total` - Pod 总数
- `openclaw_pods_active` - 活跃 Pod 数
- `openclaw_workspace_tasks` - 各工作空间任务数
- `openclaw_pod_startup_time` - Pod 启动时间
- `openclaw_resource_usage` - 资源使用率
- `openclaw_task_queue_size` - 任务队列大小

---

**最后更新**: 2026-03-26
**版本**: v1.0.0
