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

**版本**: v2.0.0
**更新**: 2026-03-29
**维护者**: GAAS Platform Team
