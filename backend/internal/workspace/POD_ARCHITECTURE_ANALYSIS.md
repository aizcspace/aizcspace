# 工作空间 Pod 架构分析

## 📊 架构方案对比

### 方案 1: Pod-per-User (每用户独立 Pod)

**架构图**:
```
┌─────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                        │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  User 1 Pod  │  │  User 2 Pod  │  │  User N Pod  │     │
│  │              │  │              │  │              │     │
│  │  Resources:  │  │  Resources:  │  │  Resources:  │     │
│  │  CPU: 2 core │  │  CPU: 2 core │  │  CPU: 2 core │     │
│  │  Mem: 4GB    │  │  Mem: 4GB    │  │  Mem: 4GB    │     │
│  │  Storage:10GB│  │  Storage:10GB│  │  Storage:10GB│     │
│  │              │  │              │  │              │     │
│  │  ┌────────┐  │  │  ┌────────┐  │  │  ┌────────┐  │     │
│  │  │ AIZC   │  │  │  │ AIZC   │  │  │  │ AIZC   │  │     │
│  │  │Runtime │  │  │  │Runtime │  │  │  │Runtime │  │     │
│  │  └────────┘  │  │  └────────┘  │  │  └────────┘  │     │
│  │  ┌────────┐  │  │  ┌────────┐  │  │  ┌────────┐  │     │
│  │  │  RAG   │  │  │  │  RAG   │  │  │  │  RAG   │  │     │
│  │  └────────┘  │  │  └────────┘  │  │  └────────┘  │     │
│  │  ┌────────┐  │  │  ┌────────┐  │  │  ┌────────┐  │     │
│  │  │  MCP   │  │  │  │  MCP   │  │  │  │  MCP   │  │     │
│  │  └────────┘  │  │  └────────┘  │  │  └────────┘  │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

**优势**:
- ✅ **完全隔离**: 每个用户独立的 Pod，资源、进程、网络完全隔离
- ✅ **安全性高**: 用户之间无法互相访问，防止数据泄露
- ✅ **故障隔离**: 一个用户的 Pod 崩溃不影响其他用户
- ✅ **资源保证**: 每个用户有独立的资源配额，不会被其他用户抢占
- ✅ **自定义配置**: 每个用户可以有不同的环境配置
- ✅ **易于管理**: 每个 Pod 独立管理，易于监控和调试

**劣势**:
- ❌ **资源浪费**: 大量闲置 Pod 占用资源（即使用户不活跃）
- ❌ **成本高**: 每个 Pod 都需要基础资源（最少 1 CPU + 2GB 内存）
- ❌ **启动慢**: 冷启动需要 30-60 秒
- ❌ **扩展性差**: 1000 用户 = 1000 个 Pod，K8S 集群压力大
- ❌ **调度复杂**: 大量 Pod 调度和管理复杂

**适用场景**:
- 企业级用户（付费用户）
- 需要长时间运行的任务
- 对安全性要求极高的场景
- 用户数量可控（< 1000）

### 方案 2: Namespace-per-User (每用户独立命名空间)

**架构图**:
```
┌─────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                        │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │  Namespace: user-1                                      │ │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐            │ │
│  │  │ AIZC Pod │  │ RAG Pod  │  │ MCP Pod  │            │ │
│  │  └──────────┘  └──────────┘  └──────────┘            │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │  Namespace: user-2                                      │ │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐            │ │
│  │  │ AIZC Pod │  │ RAG Pod  │  │ MCP Pod  │            │ │
│  │  └──────────┘  └──────────┘  └──────────┘            │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

**优势**:
- ✅ **逻辑隔离**: 命名空间级别隔离，资源配额独立
- ✅ **灵活扩展**: 可以在命名空间内运行多个 Pod
- ✅ **资源管理**: 可以为每个命名空间设置 ResourceQuota
- ✅ **网络隔离**: 可以使用 NetworkPolicy 隔离网络

**劣势**:
- ❌ **隔离性弱**: 命名空间隔离不如 Pod 隔离强
- ❌ **管理复杂**: 需要管理大量命名空间
- ❌ **资源浪费**: 仍然存在资源浪费问题

**适用场景**:
- 需要运行多个服务的用户
- 对隔离性要求较高但成本敏感

### 方案 3: Shared Pod with Isolation (共享 Pod + 隔离)

**架构图**:
```
┌─────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                        │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │  Shared Workspace Pod (Replicas: 3-10)                 │ │
│  │                                                          │ │
│  │  ┌──────────────────────────────────────────────────┐  │ │
│  │  │  User Session Manager                             │  │ │
│  │  │  - User 1 Session (Process Isolation)            │  │ │
│  │  │  - User 2 Session (Process Isolation)            │  │ │
│  │  │  - User N Session (Process Isolation)            │  │ │
│  │  └──────────────────────────────────────────────────┘  │ │
│  │                                                          │ │
│  │  ┌──────────────────────────────────────────────────┐  │ │
│  │  │  Resource Limiter (cgroups)                      │  │ │
│  │  │  - CPU Quota per User                            │  │ │
│  │  │  - Memory Limit per User                         │  │ │
│  │  │  - Disk I/O Limit per User                       │  │ │
│  │  └──────────────────────────────────────────────────┘  │ │
│  │                                                          │ │
│  │  ┌──────────────────────────────────────────────────┐  │ │
│  │  │  Data Isolation (User-specific Volumes)          │  │ │
│  │  │  - /data/user-1/                                 │  │ │
│  │  │  - /data/user-2/                                 │  │ │
│  │  │  - /data/user-n/                                 │  │ │
│  │  └──────────────────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

**优势**:
- ✅ **资源利用率高**: 多个用户共享 Pod 资源，减少浪费
- ✅ **成本低**: 大幅降低基础设施成本（节省 70-80%）
- ✅ **扩展性好**: 支持大量用户（10000+）
- ✅ **启动快**: 无需冷启动，用户会话秒级创建
- ✅ **管理简单**: 只需管理少量 Pod

**劣势**:
- ❌ **隔离性弱**: 进程级隔离，不如 Pod 级隔离安全
- ❌ **故障影响**: 一个 Pod 崩溃影响多个用户
- ❌ **资源竞争**: 用户之间可能存在资源竞争
- ❌ **实现复杂**: 需要实现用户会话管理和资源限制

**适用场景**:
- 免费用户或轻量级用户
- 短时间任务
- 用户数量大（> 1000）
- 成本敏感

### 方案 4: 混合架构 (Hybrid) ⭐ 推荐

**架构图**:
```
┌─────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                        │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │  Premium Users (Pod-per-User)                          │ │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐            │ │
│  │  │ User 1   │  │ User 2   │  │ User N   │            │ │
│  │  │ Pod      │  │ Pod      │  │ Pod      │            │ │
│  │  │ (Paid)   │  │ (Paid)   │  │ (Paid)   │            │ │
│  │  └──────────┘  └──────────┘  └──────────┘            │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │  Free Users (Shared Pod)                               │ │
│  │  ┌──────────────────────────────────────────────────┐  │ │
│  │  │  Shared Workspace Pod (Replicas: 5-20)           │  │ │
│  │  │  - User 100 Session                              │  │ │
│  │  │  - User 101 Session                              │  │ │
│  │  │  - User N Session                                │  │ │
│  │  └──────────────────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────┘ │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

**优势**:
- ✅ **灵活性高**: 根据用户类型选择不同架构
- ✅ **成本优化**: 付费用户独立 Pod，免费用户共享 Pod
- ✅ **用户体验**: 付费用户获得更好的性能和隔离
- ✅ **可扩展**: 支持大量免费用户 + 少量付费用户

**劣势**:
- ❌ **实现复杂**: 需要同时实现两种架构
- ❌ **管理复杂**: 需要管理两种类型的 Pod

**适用场景**:
- 有付费和免费用户的平台
- 需要平衡成本和用户体验
- GAAS 平台的最佳选择 ⭐

## 🎯 GAAS 平台推荐方案

### 推荐: **混合架构 (Hybrid)**

**用户分层**:

| 用户类型 | 架构方案 | 资源配置 | 价格 |
|---------|---------|---------|------|
| **免费用户** | Shared Pod | 0.5 CPU, 1GB Memory | 免费 |
| **基础版** | Shared Pod (优先级高) | 1 CPU, 2GB Memory | $9.99/月 |
| **专业版** | Pod-per-User | 2 CPU, 4GB Memory | $29.99/月 |
| **企业版** | Pod-per-User + GPU | 4 CPU, 8GB Memory, 1 GPU | $99.99/月 |

### 实施方案

#### 1. 免费用户 - Shared Pod

**配置**:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: workspace-shared
  namespace: gaas
spec:
  replicas: 10  # 根据负载自动扩缩容
  selector:
    matchLabels:
      app: workspace-shared
  template:
    metadata:
      labels:
        app: workspace-shared
    spec:
      containers:
      - name: workspace
        image: gaas/workspace:latest
        resources:
          requests:
            cpu: "4"
            memory: "16Gi"
          limits:
            cpu: "8"
            memory: "32Gi"
        env:
        - name: MODE
          value: "shared"
        - name: MAX_USERS_PER_POD
          value: "50"  # 每个 Pod 最多 50 个用户
        - name: CPU_QUOTA_PER_USER
          value: "0.5"  # 每个用户 0.5 CPU
        - name: MEMORY_LIMIT_PER_USER
          value: "1Gi"  # 每个用户 1GB 内存
```

**用户会话管理**:
```go
// 用户会话管理器
type SessionManager struct {
    sessions map[string]*UserSession
    mu       sync.RWMutex
    maxUsers int
}

type UserSession struct {
    UserID      string
    ProcessID   int
    CPUQuota    float64
    MemoryLimit int64
    CreatedAt   time.Time
    LastActive  time.Time
}

// 创建用户会话
func (sm *SessionManager) CreateSession(userID string) (*UserSession, error) {
    sm.mu.Lock()
    defer sm.mu.Unlock()

    // 检查是否已达到最大用户数
    if len(sm.sessions) >= sm.maxUsers {
        return nil, errors.New("pod is full")
    }

    // 创建新会话
    session := &UserSession{
        UserID:      userID,
        CPUQuota:    0.5,
        MemoryLimit: 1 * 1024 * 1024 * 1024, // 1GB
        CreatedAt:   time.Now(),
        LastActive:  time.Now(),
    }

    // 启动用户进程（使用 cgroups 限制资源）
    pid, err := sm.startUserProcess(session)
    if err != nil {
        return nil, err
    }
    session.ProcessID = pid

    sm.sessions[userID] = session
    return session, nil
}

// 启动用户进程（使用 cgroups 限制资源）
func (sm *SessionManager) startUserProcess(session *UserSession) (int, error) {
    // 创建 cgroup
    cgroupPath := fmt.Sprintf("/sys/fs/cgroup/user-%s", session.UserID)

    // 设置 CPU 配额
    cpuQuotaFile := filepath.Join(cgroupPath, "cpu.cfs_quota_us")
    cpuQuota := int(session.CPUQuota * 100000) // 100ms period
    if err := os.WriteFile(cpuQuotaFile, []byte(fmt.Sprintf("%d", cpuQuota)), 0644); err != nil {
        return 0, err
    }

    // 设置内存限制
    memoryLimitFile := filepath.Join(cgroupPath, "memory.limit_in_bytes")
    if err := os.WriteFile(memoryLimitFile, []byte(fmt.Sprintf("%d", session.MemoryLimit)), 0644); err != nil {
        return 0, err
    }

    // 启动进程
    cmd := exec.Command("/usr/local/bin/aizc-runtime", "--user", session.UserID)
    if err := cmd.Start(); err != nil {
        return 0, err
    }

    // 将进程加入 cgroup
    procsFile := filepath.Join(cgroupPath, "cgroup.procs")
    if err := os.WriteFile(procsFile, []byte(fmt.Sprintf("%d", cmd.Process.Pid)), 0644); err != nil {
        cmd.Process.Kill()
        return 0, err
    }

    return cmd.Process.Pid, nil
}

// 清理不活跃会话
func (sm *SessionManager) CleanupInactiveSessions(timeout time.Duration) {
    sm.mu.Lock()
    defer sm.mu.Unlock()

    now := time.Now()
    for userID, session := range sm.sessions {
        if now.Sub(session.LastActive) > timeout {
            // 终止进程
            if err := syscall.Kill(session.ProcessID, syscall.SIGTERM); err != nil {
                log.Printf("Failed to kill process %d: %v", session.ProcessID, err)
            }

            // 删除会话
            delete(sm.sessions, userID)
            log.Printf("Cleaned up inactive session for user %s", userID)
        }
    }
}
```

#### 2. 付费用户 - Pod-per-User

**配置**:
```go
// 为付费用户创建独立 Pod
func (wm *WorkspaceManager) CreateUserPod(userID string, tier string) error {
    // 根据用户等级确定资源配置
    var resources corev1.ResourceRequirements
    switch tier {
    case "basic":
        resources = corev1.ResourceRequirements{
            Requests: corev1.ResourceList{
                corev1.ResourceCPU:    resource.MustParse("1"),
                corev1.ResourceMemory: resource.MustParse("2Gi"),
            },
            Limits: corev1.ResourceList{
                corev1.ResourceCPU:    resource.MustParse("2"),
                corev1.ResourceMemory: resource.MustParse("4Gi"),
            },
        }
    case "pro":
        resources = corev1.ResourceRequirements{
            Requests: corev1.ResourceList{
                corev1.ResourceCPU:    resource.MustParse("2"),
                corev1.ResourceMemory: resource.MustParse("4Gi"),
            },
            Limits: corev1.ResourceList{
                corev1.ResourceCPU:    resource.MustParse("4"),
                corev1.ResourceMemory: resource.MustParse("8Gi"),
            },
        }
    case "enterprise":
        resources = corev1.ResourceRequirements{
            Requests: corev1.ResourceList{
                corev1.ResourceCPU:    resource.MustParse("4"),
                corev1.ResourceMemory: resource.MustParse("8Gi"),
                "nvidia.com/gpu":      resource.MustParse("1"),
            },
            Limits: corev1.ResourceList{
                corev1.ResourceCPU:    resource.MustParse("8"),
                corev1.ResourceMemory: resource.MustParse("16Gi"),
                "nvidia.com/gpu":      resource.MustParse("1"),
            },
        }
    }

    // 创建 Pod
    pod := &corev1.Pod{
        ObjectMeta: metav1.ObjectMeta{
            Name:      fmt.Sprintf("workspace-%s", userID),
            Namespace: "gaas",
            Labels: map[string]string{
                "app":  "workspace",
                "user": userID,
                "tier": tier,
            },
        },
        Spec: corev1.PodSpec{
            Containers: []corev1.Container{
                {
                    Name:      "workspace",
                    Image:     "gaas/workspace:latest",
                    Resources: resources,
                    Env: []corev1.EnvVar{
                        {Name: "USER_ID", Value: userID},
                        {Name: "MODE", Value: "dedicated"},
                    },
                    VolumeMounts: []corev1.VolumeMount{
                        {
                            Name:      "user-data",
                            MountPath: "/data",
                        },
                    },
                },
            },
            Volumes: []corev1.Volume{
                {
                    Name: "user-data",
                    VolumeSource: corev1.VolumeSource{
                        PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
                            ClaimName: fmt.Sprintf("workspace-%s-pvc", userID),
                        },
                    },
                },
            },
        },
    }

    _, err := wm.k8sClient.CoreV1().Pods("gaas").Create(context.Background(), pod, metav1.CreateOptions{})
    return err
}
```

### 智能调度策略

```go
// 根据用户类型和负载智能调度
func (wm *WorkspaceManager) ScheduleWorkspace(userID string) (string, error) {
    // 1. 获取用户信息
    user, err := wm.getUserInfo(userID)
    if err != nil {
        return "", err
    }

    // 2. 根据用户等级决定调度策略
    if user.Tier == "free" {
        // 免费用户：查找负载最低的共享 Pod
        return wm.findBestSharedPod()
    } else {
        // 付费用户：创建或唤醒独立 Pod
        return wm.getOrCreateUserPod(userID, user.Tier)
    }
}

// 查找负载最低的共享 Pod
func (wm *WorkspaceManager) findBestSharedPod() (string, error) {
    pods, err := wm.k8sClient.CoreV1().Pods("gaas").List(context.Background(), metav1.ListOptions{
        LabelSelector: "app=workspace-shared",
    })
    if err != nil {
        return "", err
    }

    var bestPod string
    minLoad := math.MaxInt32

    for _, pod := range pods.Items {
        // 获取 Pod 当前用户数
        userCount, err := wm.getPodUserCount(pod.Name)
        if err != nil {
            continue
        }

        // 检查是否已满
        if userCount >= 50 {
            continue
        }

        // 选择负载最低的 Pod
        if userCount < minLoad {
            minLoad = userCount
            bestPod = pod.Name
        }
    }

    if bestPod == "" {
        return "", errors.New("no available shared pod")
    }

    return bestPod, nil
}
```

## 📊 成本对比分析

### 场景: 10000 用户（9000 免费 + 1000 付费）

#### 方案 1: 全部 Pod-per-User

```
成本计算:
- 10000 个 Pod
- 每个 Pod: 2 CPU + 4GB Memory
- 总资源: 20000 CPU + 40000GB Memory
- 云服务商成本: ~$50000/月
```

#### 方案 2: 全部 Shared Pod

```
成本计算:
- 200 个共享 Pod (每个 Pod 50 用户)
- 每个 Pod: 4 CPU + 16GB Memory
- 总资源: 800 CPU + 3200GB Memory
- 云服务商成本: ~$2000/月
- 节省: 96%
```

#### 方案 3: 混合架构 (推荐)

```
成本计算:
免费用户 (9000):
- 180 个共享 Pod (每个 Pod 50 用户)
- 每个 Pod: 4 CPU + 16GB Memory
- 资源: 720 CPU + 2880GB Memory
- 成本: ~$1800/月

付费用户 (1000):
- 1000 个独立 Pod
- 平均每个 Pod: 2 CPU + 4GB Memory
- 资源: 2000 CPU + 4000GB Memory
- 成本: ~$5000/月

总成本: ~$6800/月
节省: 86% (相比全部 Pod-per-User)
```

## 🚀 实施路线图

### Phase 1: 基础架构 (1-2 周)

- [ ] 实现共享 Pod 架构
- [ ] 实现用户会话管理
- [ ] 实现资源限制 (cgroups)
- [ ] 实现数据隔离

### Phase 2: 独立 Pod 架构 (1-2 周)

- [ ] 实现 Pod-per-User 创建
- [ ] 实现 Pod 生命周期管理
- [ ] 实现自动休眠和唤醒
- [ ] 实现资源监控

### Phase 3: 智能调度 (1 周)

- [ ] 实现用户分层
- [ ] 实现智能调度策略
- [ ] 实现负载均衡
- [ ] 实现自动扩缩容

### Phase 4: 优化和监控 (1 周)

- [ ] 性能优化
- [ ] 监控和告警
- [ ] 成本分析
- [ ] 文档完善

## 📝 总结

### 最终推荐: **混合架构**

**理由**:
1. **成本优化**: 节省 86% 成本
2. **用户体验**: 付费用户获得更好的性能和隔离
3. **可扩展**: 支持大量用户
4. **灵活性**: 根据用户需求灵活调整

**实施优先级**:
1. 先实现共享 Pod 架构（支持免费用户）
2. 再实现独立 Pod 架构（支持付费用户）
3. 最后实现智能调度和自动扩缩容

**预期效果**:
- 支持 10000+ 用户
- 成本降低 86%
- 付费用户体验优秀
- 免费用户体验良好
