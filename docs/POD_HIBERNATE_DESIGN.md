# AIZC Pod 智能休眠与恢复设计方案

## 概述

为了解决用户不使用 Pod 时的计费问题，我们设计了一套智能休眠与恢复机制。用户可以选择两种运行模式：

1. **持续运行模式** - Pod 保持运行状态，随时可用
2. **自动省费模式** - 不使用的时候自动保存状态并停止 Pod，使用时快速恢复

## 核心组件

### 1. StateManager (状态管理器)

位置: `backend/internal/aizc/pod/state_manager.go`

负责 Pod 的休眠/恢复管理、活动跟踪和自动休眠调度。

**主要功能:**
- Pod 活动跟踪 (RegisterPod, UnregisterPod, RecordActivity)
- 自动休眠检查 (hibernateChecker)
- Pod 休眠 (HibernatePod)
- Pod 唤醒 (WakePod)
- 运行模式管理 (UpdateRuntimeMode)

### 2. Pod 状态机

```
Running ──(无活动30分钟)──► Suspended ──(保存状态)──► Hibernated
   ▲                           │                         │
   │                           │                         │
   └──(用户活动/外部调用)────────┴─────────────────────────┘
```

**状态说明:**
- `Running` - Pod 正在运行
- `Suspended` - Pod 已暂停（保留 IP 和存储）
- `Hibernated` - Pod 已休眠（保存状态后停止，释放资源）
- `Starting` - Pod 正在启动/恢复中
- `Stopping` - Pod 正在停止中
- `Error` - Pod 错误状态

### 3. 触发机制

#### 3.1 OpenClaw 心跳触发

当用户通过 OpenClaw 插件连接时，系统记录心跳时间。

```go
func (sm *StateManager) HandleOpenClawPing(userID string) error {
    // 1. 记录心跳
    activity.OpenClawLastPing = now
    
    // 2. 如果 Pod 已休眠，唤醒它
    if podIsHibernated {
        return sm.WakePod(ctx, podName, userID)
    }
}
```

**超时设置:** 30 分钟无心跳自动进入休眠

#### 3.2 前端工作台触发

当用户在前端工作台进行操作时触发。

```go
func (sm *StateManager) HandleWorkbenchAccess(projectID, userID string) error {
    // 1. 检查 Pod 状态
    pod, err := sm.podManager.GetPod(ctx, podName)
    
    // 2. 如果 Pod 不存在，唤醒它
    if err != nil {
        return sm.WakePod(ctx, podName, userID)
    }
    
    // 3. 记录活动
    sm.RecordActivity(podName, "workbench_access")
}
```

#### 3.3 外部 API 调用触发

当外部用户调用已发布的服务时触发。

```go
func (sm *StateManager) HandleExternalAPICall(userID string) error {
    // 1. 记录外部调用
    sm.RecordActivity(podName, "external_call")
    activity.ExternalCalls++
    
    // 2. 如果外部调用超过阈值，自动切换到持续运行模式
    if activity.ExternalCalls > 10 {
        activity.RuntimeMode = PodRuntimeModeAlwaysOn
    }
    
    // 3. 确保 Pod 是运行状态
    return sm.WakePod(ctx, podName, userID)
}
```

## 休眠流程

```
1. 检查条件
   └─ 运行模式为 auto_suspend
   └─ 不是外部服务
   └─ 超过 30 分钟无活动

2. 保存状态
   ├─ 创建 PVC 快照 (VolumeSnapshot)
   ├─ 保存 Pod 配置到 ConfigMap
   └─ 保存元数据到数据库

3. 停止 Pod
   ├─ 删除 Pod (保留 Service 和 Ingress)
   └─ 释放计算资源

4. 更新状态
   └─ 数据库记录休眠时间
   └─ 停止计费计时
```

## 恢复流程

```
1. 接收唤醒请求
   └─ OpenClaw 心跳 / 工作台访问 / 外部调用

2. 检查状态
   └─ 如果 Pod 已存在，直接返回
   └─ 如果 Pod 不存在，继续恢复

3. 恢复 Pod
   ├─ 从 ConfigMap 读取配置
   ├─ 从快照恢复 PVC (如需要)
   ├─ 重建 Pod
   └─ 等待 Pod Ready

4. 更新状态
   ├─ 更新最后活跃时间
   ├─ 更新 Pod IP
   └─ 开始计费计时
```

## API 设计

### 获取可用工作台列表
```
GET /api/v2/projects/workbenches

Response:
{
  "workbenches": [
    {
      "type": "dev",
      "name": "开发工作台",
      "description": "代码开发、调试、部署一体化环境",
      "icon": "code",
      "route": "/console/dev-workbench"
    },
    ...
  ]
}
```

### 创建项目（选择工作台）
```
POST /api/v2/projects

Request:
{
  "name": "我的项目",
  "description": "项目描述",
  "visibility": "private",
  "workbench_type": "dev",  // 新增: 选择工作台
  "gpu_config": {
    "enabled": true,
    "type": "4090",
    "count": 1
  }
}
```

### 更新 Pod 运行模式
```
POST /api/v2/projects/:id/runtime/mode

Request:
{
  "runtime_mode": "auto_suspend"  // 或 "always_on"
}
```

### 手动休眠 Pod
```
POST /api/v2/projects/:id/aizc/hibernate

Response:
{
  "ok": true,
  "status": "hibernating",
  "message": "Pod is being hibernated"
}
```

### 手动唤醒 Pod
```
POST /api/v2/projects/:id/aizc/wake

Response:
{
  "ok": true,
  "status": "waking",
  "message": "Pod is being woken up"
}
```

### 上报 Pod 活动
```
POST /api/v2/projects/:id/aizc/activity

Request:
{
  "type": "openclaw",  // openclaw, workbench, external_api
  "source": "vscode-extension",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

## 前端集成

### 1. 创建项目页面

```tsx
// 选择工作台
<WorkbenchSelector
  value={selectedWorkbench}
  onChange={setSelectedWorkbench}
  options={availableWorkbenches}
/>

// 选择运行模式
<RuntimeModeSelector
  value={runtimeMode}
  onChange={setRuntimeMode}
/>

// 显示预估费用
<CostEstimator
  gpuConfig={gpuConfig}
  runtimeMode={runtimeMode}
/>
```

### 2. 工作台页面

```tsx
// 项目工作台组件
function ProjectWorkbench({ project }) {
  const { status, wakePod } = usePodStatus(project.id)
  
  useEffect(() => {
    // 进入页面时唤醒 Pod
    if (status === 'hibernated') {
      wakePod()
    }
    
    // 定期上报活动
    const interval = setInterval(() => {
      reportActivity('workbench')
    }, 60000)
    
    return () => clearInterval(interval)
  }, [])
  
  if (status === 'hibernated') {
    return <WakePodDialog onWake={wakePod} />
  }
  
  return <WorkbenchContent />
}
```

### 3. OpenClaw 集成

```typescript
// OpenClaw 插件心跳
class OpenClawExtension {
  async connect(projectId: string) {
    // 连接时发送心跳
    await this.sendHeartbeat(projectId)
    
    // 定期心跳
    this.heartbeatInterval = setInterval(() => {
      this.sendHeartbeat(projectId)
    }, 60000) // 每分钟
  }
  
  async sendHeartbeat(projectId: string) {
    await fetch(`/api/v2/projects/${projectId}/aizc/activity`, {
      method: 'POST',
      body: JSON.stringify({
        type: 'openclaw',
        source: 'vscode-extension',
        timestamp: new Date().toISOString()
      })
    })
  }
}
```

## 计费系统对接

### 计费规则

1. **持续运行模式**
   - 按 Pod 实际运行时间计费
   - 每小时结算一次

2. **自动省费模式**
   - 仅对 `Running` 状态的 Pod 计费
   - `Suspended` 和 `Hibernated` 状态不计费
   - 休眠和唤醒操作不收费

### 数据库字段

```sql
-- AIZC 工作空间表
ALTER TABLE aizc_workspaces ADD COLUMN (
    runtime_mode VARCHAR(32) DEFAULT 'auto_suspend',
    last_active_at TIMESTAMP,
    hibernate_at TIMESTAMP
);

-- 项目表
ALTER TABLE projects ADD COLUMN workbench_type VARCHAR(32) DEFAULT 'dev';
```

## 安全考虑

1. **唤醒权限验证**
   - 只有项目成员可以唤醒 Pod
   - 外部调用需要 API Key 验证

2. **数据持久化**
   - PVC 快照加密存储
   - ConfigMap 中的敏感信息加密

3. **资源限制**
   - 单个用户最多 N 个运行中的 Pod
   - 唤醒操作频率限制（防止滥用）

## 性能优化

1. **快速恢复**
   - 使用 PVC 快照快速恢复数据
   - 预热镜像加速 Pod 启动
   - 预分配 IP 地址避免 DNS 延迟

2. **智能预加载**
   - 预测用户行为，提前唤醒 Pod
   - 工作日早上自动预热常用项目

3. **存储优化**
   - 增量快照减少存储占用
   - 定期清理旧的快照

## 监控指标

```
# Pod 休眠次数
pod_hibernate_total{user_id, project_id}

# Pod 唤醒次数
pod_wake_total{user_id, project_id, trigger_type}

# 唤醒延迟
pod_wake_latency_seconds{user_id, project_id}

# 休眠节省费用
hibernate_savings_aizc{user_id, project_id}

# 当前休眠中的 Pod 数量
hibernated_pods_count
```

## 后续优化

1. **智能休眠策略**
   - 基于用户历史行为预测休眠时间
   - 机器学习优化休眠阈值

2. **多区域支持**
   - 跨区域快照备份
   - 就近恢复减少延迟

3. **共享缓存**
   - 相同镜像的 Pod 共享缓存层
   - 减少存储和启动时间
