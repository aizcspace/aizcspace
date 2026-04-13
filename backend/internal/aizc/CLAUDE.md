# AIZC 模块 - AI工作空间Pod管理

## 📋 模块概述

**定位**: AIZC模块是GAAS平台的AI工作空间基础设施层，专注于**K8S Pod生命周期管理**，为每个用户提供独立的AIZC Python运行时环境。

> 🔔 **重要**: AIZC 使用**双模块架构**:
> - **Go模块** (`/home/anzhe/gaas-platform/backend/internal/aizc`) - 本目录，负责K8S Pod管理
> - **Python模块** (`/home/anzhe/aizc`) - AI工作空间运行时，包含6128+文件
>
> 详细架构说明见: [AIZC_ARCHITECTURE.md](./AIZC_ARCHITECTURE.md)

**核心业务**:
1. **Pod生命周期管理** - 创建、删除、重启、监控用户AIZC Pod
2. **Pod自动扩缩容** - 根据负载动态调整Pod资源
3. **健康检查与监控** - 实时监控Pod状态，自动故障恢复
4. **与AIZC Pod通信** - HTTP/gRPC客户端与Python Pod交互

**明确边界**:
- ✅ **AIZC负责**: K8S Pod管理、Pod通信、资源调度
- ❌ **AIZC不负责**: CLI路由(Workspace负责)、RL推理(RL负责)、RAG检索(RAG负责)

## 🏗️ 架构设计

### 依赖关系
```
[API Gateway] → [AIZC] → [K8S Cluster]
                  ↓
            [AIZC Python Pod]
                  ↓
         [RL Module] [RAG Module] [Workspace Module]
```

### 目录结构
```
aizc/
├── api/                    # HTTP接口层 ⭐ 新增
│   ├── handler.go         # HTTP处理器
│   └── router.go          # 路由定义
├── client/                # AIZC Pod客户端
│   ├── client.go          # HTTP/gRPC客户端
│   ├── stream.go          # 流式通信
│   └── health.go          # 健康检查
├── model/                 # 数据模型 ⭐ 新增
│   └── pod.go             # Pod GORM模型
├── pod/                   # Pod管理
│   ├── manager.go         # Pod生命周期管理
│   ├── template.go        # Pod模板
│   ├── scaler.go          # 自动扩缩容
│   └── monitor.go         # Pod监控
├── repository/            # 数据访问 ⭐ 新增
│   └── pod_repository.go  # Pod仓储接口
├── types/                 # 类型定义
│   └── types.go           # 接口类型
└── module.go              # 模块入口
```

## 🔌 接口定义

### HTTP API

| 方法 | 路径 | 描述 | 状态 |
|------|------|------|------|
| GET | /api/v1/aizc/pods | 列出所有Pod | ✅ |
| GET | /api/v1/aizc/pods/:userID | 获取用户Pod状态 | ✅ |
| POST | /api/v1/aizc/pods/:userID | 创建用户Pod | ✅ |
| DELETE | /api/v1/aizc/pods/:userID | 删除用户Pod | ✅ |
| POST | /api/v1/aizc/pods/:userID/restart | 重启用户Pod | ✅ |
| POST | /api/v1/aizc/tasks | 执行任务 | ✅ |
| POST | /api/v1/aizc/tasks/stream | 流式执行任务 | ✅ |
| GET | /api/v1/aizc/health | 健康检查 | ✅ |
| GET | /api/v1/aizc/health/:userID | 检查用户Pod健康 | ✅ |

### 内部接口

```go
// PodManager Pod管理接口
type PodManager interface {
    CreateUserPod(ctx context.Context, userID, workspaceID string) (*v1.Pod, error)
    DeleteUserPod(ctx context.Context, userID string) error
    GetUserPodStatus(ctx context.Context, userID string) (*PodStatus, error)
    RestartPod(ctx context.Context, userID, workspaceID string) (*v1.Pod, error)
    EnsurePodRunning(ctx context.Context, userID, workspaceID string) (*v1.Pod, error)
    ListPods(ctx context.Context, labels map[string]string) (*v1.PodList, error)
}

// AIZCClient AIZC Pod客户端接口
type AIZCClient interface {
    ExecuteTask(ctx context.Context, userID, workspaceID string, req *TaskRequest) (*TaskResponse, error)
    ExecuteTaskStream(ctx context.Context, userID, workspaceID string, req *TaskRequest) (<-chan StreamEvent, error)
    CheckHealth(ctx context.Context, podName string) (*HealthStatus, error)
}
```

## 📊 数据模型

### Pod模型 (GORM)

```go
type Pod struct {
    ID          uint      `gorm:"primaryKey"`
    UserID      string    `gorm:"index;size:64;not null"`
    WorkspaceID string    `gorm:"size:64"`
    PodName     string    `gorm:"uniqueIndex;size:128;not null"`
    Namespace   string    `gorm:"size:64;default:'gaas-workspaces'"`
    Status      PodStatus `gorm:"size:32;default:'pending'"`
    Phase       string    `gorm:"size:32"`
    IP          string    `gorm:"size:64"`
    NodeName    string    `gorm:"size:128"`
    CPUUsage    float64
    MemoryUsage float64
    Restarts    int32
    CreatedAt   time.Time
    UpdatedAt   time.Time
    DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type PodStatus string
const (
    PodStatusPending    PodStatus = "pending"
    PodStatusCreating   PodStatus = "creating"
    PodStatusRunning    PodStatus = "running"
    PodStatusFailed     PodStatus = "failed"
    PodStatusDeleting   PodStatus = "deleting"
    PodStatusDeleted    PodStatus = "deleted"
)
```

### 请求/响应类型

```go
// TaskRequest 任务请求
type TaskRequest struct {
    ID          string        `json:"id"`
    Type        string        `json:"type"`
    Description string        `json:"description"`
    Context     string        `json:"context"`
    Preferences map[string]any `json:"preferences"`
    Timeout     time.Duration `json:"timeout"`
    UserID      string        `json:"-"`
    WorkspaceID string        `json:"-"`
}

// TaskResponse 任务响应
type TaskResponse struct {
    ID         string        `json:"id"`
    Result     string        `json:"result"`
    ToolUsed   string        `json:"tool_used"`
    Confidence float64       `json:"confidence"`
    Duration   time.Duration `json:"duration"`
}

// StreamEvent 流式事件
type StreamEvent struct {
    Type    string `json:"type"`    // content/done/error
    Content string `json:"content"`
    Error   string `json:"error,omitempty"`
}
```

## 🚀 部署信息

- **端口**: 8052
- **副本数**: 2
- **资源限制**: CPU 2核, 内存 4GB
- **依赖服务**:
  - K8S Cluster (必需)
  - PostgreSQL (Pod状态存储)
  - Redis (缓存)
- **K8S权限**: 需要ServiceAccount管理Pod资源

## 📚 参考项目

- [Python AIZC Coder](/home/anzhe/aizc) - AI工作空间Python运行时 (6128+文件)
- [references/aizc/](../../../references/aizc/) - AIZC Python项目参考
- [references/hatchet/](../../../references/hatchet/) - 工作流引擎参考

## 🔗 相关文档

- [AIZC 架构说明](./AIZC_ARCHITECTURE.md) - 双模块架构详细说明
- [Python AIZC README](/home/anzhe/aizc/README.md) - Python模块文档
- [Workspace模块](../workspace/CLAUDE.md) - CLI路由和工作空间
- [RL模块](../rl/CLAUDE.md) - 强化学习推理
- [RAG模块](../rag/CLAUDE.md) - 知识库检索

## 🔄 与其他模块的协作

### 与Workspace模块的协作
```
用户CLI请求 → Workspace(路由) → AIZC(Pod通信) → AIZC Python Pod
```
- Workspace负责CLI路由决策
- AIZC负责与Python Pod通信

### 与RL模块的协作
```
AIZC Python Pod → RL推理请求 → RL模块 → 返回工具选择结果
```
- RL模块提供独立的推理服务
- AIZC不直接参与RL推理

### 与RAG模块的协作
```
AIZC Python Pod → RAG检索请求 → RAG模块 → 返回检索结果
```
- RAG模块提供独立的知识库服务
- AIZC不直接参与RAG检索

---

## Multica 借鉴: 从 K8S Pod 管理向 Daemon + 任务队列演进

> 基于 [Multica](../../../references/multica/) 的本地 Daemon + 云端任务队列架构，优化 AIZC 的运行时模型

### 演进方向

当前 AIZC 模块以 **K8S Pod 生命周期管理** 为核心，但面对以下挑战：
- 用户本地开发环境无法保证 K8S 集群可用
- Edge-Host 场景需要离线/弱网执行能力
- 长任务会话中断后难以恢复
- 云端 Pod 成本较高，不适合高频短任务

Multica 的 **Daemon 运行时模型** 提供了更优的解决方案：

```
旧模式: 用户请求 → AIZC(Pod管理) → 创建K8S Pod → 在Pod内执行 → 销毁Pod
新模式: 用户请求 → 云端Task Queue → Daemon ClaimTask → 本地执行 → 消息流上报
```

### 关键设计借鉴

#### 1. 云端任务队列 (Task Queue)

取代部分 Pod 管理职责，作为 AIZC 任务调度中心：

```go
// backend/internal/aizc/task/queue.go
type TaskQueue interface {
    Enqueue(ctx context.Context, task *Task) error
    ClaimTask(ctx context.Context, daemonID string) (*Task, error)
    CompleteTask(ctx context.Context, taskID string, result *TaskResult) error
    FailTask(ctx context.Context, taskID string, errMsg string) error
}

type Task struct {
    ID            string
    UserID        string
    WorkspaceID   string
    SessionID     string
    Type          string   // chat / skill / workflow
    Payload       []byte
    Status        string   // pending / claimed / running / completed / failed
    DaemonID      string
    CreatedAt     time.Time
    ClaimedAt     *time.Time
    CompletedAt   *time.Time
}
```

#### 2. Daemon 连接管理

在 backend 中增加 Daemon 注册与心跳管理，与 Pod 管理共存（渐进迁移）：

```go
// backend/internal/aizc/daemon/registry.go
type DaemonRegistry interface {
    Register(ctx context.Context, daemon *DaemonInfo) error
    Heartbeat(ctx context.Context, daemonID string) error
    ListOnlineDaemons(ctx context.Context, userID string) ([]*DaemonInfo, error)
    GetDaemon(ctx context.Context, daemonID string) (*DaemonInfo, error)
}

type DaemonInfo struct {
    ID          string
    UserID      string
    Hostname    string
    OS          string
    Version     string
    LastHeartbeat time.Time
    Capabilities []string  // e.g. "bash", "docker", "python"
}
```

#### 3. 会话恢复 (PriorSessionID)

支持 Daemon 断线重连后恢复未完成的会话：

```go
// backend/internal/aizc/session/resume.go
func (s *SessionManager) ResumeSession(ctx context.Context, sessionID string, daemonID string) (*SessionState, error) {
    // 查询会话历史
    // 恢复上下文到新的 Daemon
    // 继续执行未完成的任务
}
```

#### 4. 消息流上报与 WS 推送

Daemon 执行过程中将消息流批量上报，backend 通过 WebSocket Hub 推送到前端：

```go
// backend/internal/aizc/stream/reporter.go
type MessageType string
const (
    MsgText       MessageType = "text"
    MsgThinking   MessageType = "thinking"
    MsgToolUse    MessageType = "tool_use"
    MsgToolResult MessageType = "tool_result"
    MsgError      MessageType = "error"
)

type TaskMessage struct {
    TaskID    string      `json:"task_id"`
    Type      MessageType `json:"type"`
    Content   string      `json:"content"`
    Metadata  map[string]any `json:"metadata,omitempty"`
    Timestamp time.Time   `json:"timestamp"`
}
```

### 渐进迁移策略

| 阶段 | 目标 | 行动 |
|------|------|------|
| 阶段 1 | 共存 | 保留 PodManager，新增 TaskQueue + DaemonRegistry |
| 阶段 2 | 分流 | 本地/边缘请求路由到 Daemon，云端无 GPU 请求路由到 Pod |
| 阶段 3 | 主导 | Daemon 成为 AIZC Coder 主要运行时，Pod 退化为云端 GPU 专属 |

### 参考文件

- `references/multica/server/internal/handler/daemon.go` - 任务生命周期
- `references/multica/server/internal/daemon/daemon.go` - Daemon 轮询与心跳
- `references/multica/server/internal/realtime/hub.go` - WS 推送
- `references/multica/server/internal/events/bus.go` - 后端事件总线

---

**版本**: v2.1.0
**更新**: 2026-04-13
**维护者**: GAAS Platform Team
