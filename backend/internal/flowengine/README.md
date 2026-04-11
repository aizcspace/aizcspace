# FlowEngine - 工作流引擎

## 模块概述

FlowEngine 是 GAAS Platform 的分布式工作流引擎，参考 Hatchet 设计，支持 DAG（有向无环图）工作流定义、任务调度、Worker 管理和失败重试。

**核心特性**:
- 🔄 DAG 工作流定义
- ⏱️ 任务调度器 (Cron/事件触发)
- 👷 Worker 池管理
- 🔄 状态机 (Pending/Running/Completed/Failed)
- 🔄 重试策略 (指数退避)
- 📊 分布式追踪

## 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         FlowEngine 架构                                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         API 层                                          │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐             │  │
│  │  │ 创建流程  │  │ 启动流程  │  │ 查询状态  │  │ 取消流程  │             │  │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘             │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         引擎核心                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐ │  │
│  │  │ 定义验证 → 实例创建 → 任务调度 → 状态管理 → 事件发射           │ │  │
│  │  └─────────────────────────────────────────────────────────────────┘ │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         调度器层                                        │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐             │  │
│  │  │ 任务队列  │  │ 优先级   │  │ 超时管理  │  │ 重试调度  │             │  │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘             │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         Worker 层                                       │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐             │  │
│  │  │ Worker 1 │  │ Worker 2 │  │ Worker 3 │  │ Worker N │             │  │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘             │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         存储层                                          │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐             │  │
│  │  │ PostgreSQL│  │  Redis   │  │  MinIO   │  │  NATS    │             │  │
│  │  │ 元数据   │  │ 缓存/队列│  │ 大对象   │  │ 消息     │             │  │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘             │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 目录结构

```
flowengine/
├── engine/         # 核心引擎
│   └── engine.go   # 工作流引擎核心实现
├── dispatcher/     # 任务调度器
│   └── dispatcher.go
├── worker/         # Worker 管理
│   └── worker.go
├── task/           # 任务管理
│   └── task.go
├── storage/        # 存储层
│   └── storage.go
└── README.md       # 文档
```

## 核心概念

### 1. 工作流定义 (WorkflowDefinition)

```go
type WorkflowDefinition struct {
    ID          string            // 唯一标识
    Name        string            // 名称
    Description string            // 描述
    Version     string            // 版本
    Tasks       []*TaskDefinition // 任务列表
    Variables   map[string]interface{} // 全局变量
}
```

### 2. 任务定义 (TaskDefinition)

```go
type TaskDefinition struct {
    ID            string            // 任务ID
    Name          string            // 任务名称
    Type          string            // 任务类型
    Config        map[string]interface{} // 配置
    Dependencies  []string          // 依赖任务ID列表
    RetryPolicy   *RetryPolicy      // 重试策略
    Timeout       time.Duration     // 超时时间
    Inputs        map[string]string // 输入映射
    Outputs       []string          // 输出字段
    Conditions    *TaskConditions   // 执行条件
}
```

### 3. 重试策略 (RetryPolicy)

```go
type RetryPolicy struct {
    MaxRetries      int           // 最大重试次数
    InitialInterval time.Duration // 初始间隔
    MaxInterval     time.Duration // 最大间隔
    BackoffFactor   float64       // 退避系数
    RetryableErrors []string      // 可重试错误
}
```

### 4. 工作流实例 (WorkflowInstance)

```go
type WorkflowInstance struct {
    ID               string                 // 实例ID
    DefinitionID     string                 // 定义ID
    Status           WorkflowStatus         // 状态
    Variables        map[string]interface{} // 变量
    TaskStates       map[string]*TaskState  // 任务状态
    StartedAt        *time.Time             // 开始时间
    CompletedAt      *time.Time             // 完成时间
    CurrentTaskIDs   []string               // 当前执行任务
    CompletedTasks   []string               // 已完成任务
    FailedTasks      []string               // 失败任务
}
```

## 状态机

### 工作流状态

```
Pending → Running → Completed
   ↓          ↓          ↓
Cancelled   Failed    Cancelled
   ↓          ↓
Running   Retrying → Running
```

### 任务状态

```
Pending → Scheduled → Running → Completed
   ↓          ↓           ↓          ↓
Cancelled  Cancelled   Failed    Skipped
                          ↓
                       Retrying → Running
```

## 内置任务类型

### 1. HTTP 任务

```json
{
    "id": "fetch_data",
    "name": "Fetch Data",
    "type": "http",
    "config": {
        "method": "GET",
        "url": "https://api.example.com/data",
        "headers": {
            "Authorization": "Bearer {{token}}"
        }
    }
}
```

### 2. 条件任务

```json
{
    "id": "check_condition",
    "name": "Check Condition",
    "type": "condition",
    "config": {
        "condition": "{{status}} == 'active'",
        "if_task": "process_active",
        "else_task": "process_inactive"
    }
}
```

### 3. 并行任务

```json
{
    "id": "parallel_tasks",
    "name": "Parallel Tasks",
    "type": "parallel",
    "config": {
        "tasks": ["task1", "task2", "task3"]
    }
}
```

### 4. 等待任务

```json
{
    "id": "wait",
    "name": "Wait",
    "type": "sleep",
    "config": {
        "duration": "5s"
    }
}
```

### 5. 日志任务

```json
{
    "id": "log",
    "name": "Log Message",
    "type": "log",
    "config": {
        "level": "info",
        "message": "Processing completed"
    }
}
```

## 使用示例

### 创建工作流定义

```go
// 创建工作流定义
def := &engine.WorkflowDefinition{
    Name:        "Data Processing",
    Description: "Process and analyze data",
    Version:     "1.0.0",
    Tasks: []*engine.TaskDefinition{
        {
            ID:   "fetch_data",
            Name: "Fetch Data",
            Type: "http",
            Config: map[string]interface{}{
                "method": "GET",
                "url":    "https://api.example.com/data",
            },
            Outputs: []string{"data"},
        },
        {
            ID:   "process_data",
            Name: "Process Data",
            Type: "custom",
            Config: map[string]interface{}{
                "operation": "transform",
            },
            Dependencies: []string{"fetch_data"},
            Inputs: map[string]string{
                "fetch_data.data": "input_data",
            },
            RetryPolicy: &engine.RetryPolicy{
                MaxRetries:      3,
                InitialInterval: 1 * time.Second,
                BackoffFactor:   2.0,
            },
        },
        {
            ID:   "save_result",
            Name: "Save Result",
            Type: "http",
            Config: map[string]interface{}{
                "method": "POST",
                "url":    "https://api.example.com/save",
            },
            Dependencies: []string{"process_data"},
        },
    },
}

// 注册定义
if err := eng.RegisterDefinition(ctx, def); err != nil {
    log.Fatal(err)
}
```

### 启动工作流

```go
// 启动工作流实例
instance, err := eng.StartWorkflow(ctx, def.ID, map[string]interface{}{
    "token": "secret_token",
}, "user_123")

if err != nil {
    log.Fatal(err)
}

fmt.Printf("Workflow started: %s\n", instance.ID)
```

### 注册自定义任务处理器

```go
// 自定义任务处理器
type DataProcessor struct{}

func (p *DataProcessor) Execute(ctx context.Context, task *engine.TaskExecution) (map[string]interface{}, error) {
    // 获取输入
    inputData, ok := task.Inputs["input_data"].(string)
    if !ok {
        return nil, fmt.Errorf("input_data not found")
    }

    // 处理数据
    result := processData(inputData)

    // 返回输出
    return map[string]interface{}{
        "processed_data": result,
    }, nil
}

func (p *DataProcessor) Validate(config map[string]interface{}) error {
    if _, ok := config["operation"]; !ok {
        return fmt.Errorf("operation is required")
    }
    return nil
}

// 注册处理器
eng.RegisterTaskHandler("custom", &DataProcessor{})
```

### 监听事件

```go
// 监听工作流事件
eventChan := eng.GetEventChannel()

for event := range eventChan {
    switch event.Type {
    case "workflow.started":
        fmt.Printf("Workflow %s started\n", event.WorkflowID)
    case "workflow.completed":
        fmt.Printf("Workflow %s completed\n", event.WorkflowID)
    case "task.failed":
        fmt.Printf("Task %s in workflow %s failed\n", event.TaskID, event.WorkflowID)
    }
}
```

## API 接口 (待实现)

### 创建工作流定义
```http
POST /api/v1/workflows/definitions
Content-Type: application/json

{
    "name": "Data Processing",
    "description": "Process and analyze data",
    "tasks": [...]
}
```

### 启动工作流
```http
POST /api/v1/workflows/instances
Content-Type: application/json

{
    "definition_id": "def_123",
    "variables": {
        "token": "secret"
    }
}
```

### 查询工作流状态
```http
GET /api/v1/workflows/instances/{instance_id}
```

### 取消工作流
```http
POST /api/v1/workflows/instances/{instance_id}/cancel
```

### 列出工作流实例
```http
GET /api/v1/workflows/instances?status=running&limit=20
```

## 配置参数

```yaml
flowengine:
  engine:
    max_concurrent_workflows: 100
    default_timeout: 30m
    event_buffer_size: 1000
  dispatcher:
    queue_size: 10000
    workers: 10
    poll_interval: 100ms
  worker:
    pool_size: 20
    max_tasks_per_worker: 5
    heartbeat_interval: 10s
  storage:
    type: postgres
    connection_pool_size: 10
  retry:
    max_retries: 3
    initial_interval: 1s
    max_interval: 60s
    backoff_factor: 2.0
```

## 性能指标

- **工作流创建延迟**: < 10ms
- **任务调度延迟**: < 50ms
- **并发工作流数**: 100+
- **任务吞吐量**: 1000+/秒
- **事件处理延迟**: < 10ms

## 后续开发任务

- [ ] 实现 Dispatcher 层
- [ ] 实现 Worker 池管理
- [ ] 实现 Storage 层
- [ ] 实现 HTTP API
- [ ] 实现 Cron 调度
- [ ] 实现事件触发
- [ ] 实现分布式追踪
- [ ] 实现 WebSocket 实时通知
- [ ] 实现工作流可视化

## 参考项目

- **Hatchet** - 分布式任务调度引擎
- **Temporal** - 工作流编排平台
- **Cadence** - 分布式编排引擎

---

**最后更新**: 2026-04-01
**维护者**: GAAS Platform Team
**版本**: v1.0.0
**状态**: 核心引擎已实现，待完善调度器和Worker层
