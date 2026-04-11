# FlowEngine - 高性能工作流执行引擎

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Hatchet**: `../../references/hatchet/`
  - 核心文件: `hatchet/pkg/worker/worker.go` - Worker 实现
  - 核心文件: `hatchet/internal/services/dispatcher/dispatcher.go` - 任务分发
  - 核心文件: `hatchet/pkg/client/client.go` - 客户端接口
  - 用途: 高性能分布式工作流执行引擎

### 架构对比

**Hatchet 架构**:
```
Hatchet:
├── Dispatcher (任务分发)
│   ├── Task Queue
│   └── Load Balancer
├── Worker Pool (任务执行)
│   ├── Worker Manager
│   └── Task Executor
└── Event Bus (事件总线)
    └── RabbitMQ
```

**GAAS 适配**:
```
GAAS FlowEngine:
├── Scheduler (调度器) - 参考 Hatchet Dispatcher
│   ├── Task Queue (NATS)
│   └── Smart Routing
├── Worker Pool (执行器) - 参考 Hatchet Worker
│   ├── Dynamic Scaling
│   └── GPU Support (扩展)
└── Event Bus (事件总线)
    └── NATS JetStream (替代 RabbitMQ)
```

### 代码示例

参考 `hatchet/pkg/worker/worker.go:45-120`:
```go
// 我们的 Worker 实现
type Worker struct {
    id         string
    pool       *Pool
    eventBus   *event.Bus      // 使用 NATS 替代 RabbitMQ
    storage    storage.Storage
    functions  map[string]Function
    maxRetries int
}

// 参考 Hatchet 的任务执行逻辑
func (w *Worker) executeTask(ctx context.Context, task *Task) {
    // 类似 Hatchet 的执行流程
    // 1. 获取任务定义
    // 2. 执行函数
    // 3. 处理重试
    // 4. 发布事件
}
```

## 模块职责

FlowEngine 是一个类似 Hatchet 的高性能分布式工作流执行引擎，负责：
1. 工作流定义和版本管理
2. 高性能任务调度和执行 - **参考 hatchet/internal/services/dispatcher/**
3. 分布式 Worker 管理 - **参考 hatchet/pkg/worker/worker.go**
4. 事件驱动的工作流触发
5. 可靠的任务重试和错误处理
6. 实时监控和可观测性

## 核心特性

### 1. 高性能架构
- **事件驱动**: 基于 NATS JetStream 的事件总线
- **并发执行**: 支持大规模并发任务执行
- **水平扩展**: Worker 池可动态扩缩容
- **低延迟**: 毫秒级任务调度延迟

### 2. 可靠性保证
- **At-least-once**: 任务至少执行一次
- **幂等性**: 支持幂等性键防止重复执行
- **自动重试**: 可配置的指数退避重试策略
- **死信队列**: 失败任务自动进入 DLQ

### 3. 灵活的工作流定义
- **DAG 支持**: 有向无环图工作流
- **条件分支**: 基于表达式的条件执行
- **并行执行**: 支持并行步骤
- **子工作流**: 工作流嵌套和复用

## 目录结构

```
flowengine/
├── engine/              # 核心引擎
│   ├── engine.go       # 引擎主入口
│   ├── scheduler.go    # 任务调度器
│   ├── executor.go     # 任务执行器
│   └── coordinator.go  # 分布式协调
├── workflow/            # 工作流定义
│   ├── definition.go   # 工作流定义
│   ├── version.go      # 版本管理
│   ├── parser.go       # DSL 解析器
│   └── validator.go    # 定义验证
├── worker/              # Worker 管理
│   ├── pool.go         # Worker 池
│   ├── worker.go       # Worker 实现
│   ├── registry.go     # Worker 注册
│   └── health.go       # 健康检查
├── task/                # 任务管理
│   ├── task.go         # 任务定义
│   ├── queue.go        # 任务队列
│   ├── state.go        # 状态机
│   └── retry.go        # 重试策略
├── event/               # 事件系统
│   ├── bus.go          # 事件总线
│   ├── publisher.go    # 事件发布
│   ├── subscriber.go   # 事件订阅
│   └── types.go        # 事件类型
├── storage/             # 存储层
│   ├── workflow.go     # 工作流存储
│   ├── execution.go    # 执行记录
│   └── metrics.go      # 指标存储
└── monitor/             # 监控
    ├── metrics.go      # 指标收集
    ├── tracer.go       # 分布式追踪
    └── logger.go       # 日志记录
```

## 架构设计

### 1. 整体架构
```
┌─────────────────────────────────────────────────────────────┐
│                      FlowEngine                              │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌─────────────┐      ┌─────────────┐      ┌─────────────┐ │
│  │   API       │      │  Scheduler  │      │  Executor   │ │
│  │  Gateway    │─────▶│   (调度器)   │─────▶│  (执行器)   │ │
│  └─────────────┘      └─────────────┘      └─────────────┘ │
│         │                     │                     │        │
│         │                     ▼                     ▼        │
│         │              ┌─────────────┐      ┌─────────────┐ │
│         │              │   Event     │      │   Worker    │ │
│         └─────────────▶│    Bus      │◀─────│    Pool     │ │
│                        │  (NATS)     │      │             │ │
│                        └─────────────┘      └─────────────┘ │
│                               │                     │        │
│                               ▼                     ▼        │
│                        ┌─────────────┐      ┌─────────────┐ │
│                        │  Storage    │      │  Monitor    │ │
│                        │ (Postgres)  │      │(Prometheus) │ │
│                        └─────────────┘      └─────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 2. 工作流定义 DSL
```yaml
name: data-pipeline
version: 1.0.0
description: 数据处理流水线

# 触发器
triggers:
  - type: cron
    schedule: "0 */6 * * *"
  - type: event
    event: data.uploaded

# 输入参数
inputs:
  - name: file_path
    type: string
    required: true
  - name: batch_size
    type: integer
    default: 1000

# 工作流步骤
steps:
  # 1. 数据验证
  - id: validate
    name: 验证数据
    type: function
    function: validate_data
    inputs:
      path: ${{ inputs.file_path }}
    timeout: 5m
    retry:
      max_attempts: 3
      backoff: exponential

  # 2. 数据转换 (并行)
  - id: transform
    name: 转换数据
    type: parallel
    depends_on: [validate]
    branches:
      - id: transform_a
        function: transform_type_a
      - id: transform_b
        function: transform_type_b

  # 3. 条件分支
  - id: check_quality
    name: 质量检查
    type: condition
    depends_on: [transform]
    condition: ${{ steps.transform.output.quality > 0.95 }}
    then:
      - id: load_prod
        function: load_to_production
    else:
      - id: load_staging
        function: load_to_staging

  # 4. 通知
  - id: notify
    name: 发送通知
    type: function
    depends_on: [check_quality]
    function: send_notification
    inputs:
      status: ${{ steps.check_quality.output.status }}
```

### 3. 核心数据结构

```go
// 工作流定义
type WorkflowDefinition struct {
    ID          string                 `json:"id"`
    Name        string                 `json:"name"`
    Version     string                 `json:"version"`
    Description string                 `json:"description"`
    Triggers    []Trigger              `json:"triggers"`
    Inputs      []InputParameter       `json:"inputs"`
    Steps       []Step                 `json:"steps"`
    Outputs     []OutputParameter      `json:"outputs"`
    Metadata    map[string]interface{} `json:"metadata"`
    CreatedAt   time.Time              `json:"created_at"`
    UpdatedAt   time.Time              `json:"updated_at"`
}

// 工作流步骤
type Step struct {
    ID         string            `json:"id"`
    Name       string            `json:"name"`
    Type       StepType          `json:"type"` // function, parallel, condition, loop
    DependsOn  []string          `json:"depends_on"`
    Function   string            `json:"function,omitempty"`
    Inputs     map[string]any    `json:"inputs,omitempty"`
    Condition  string            `json:"condition,omitempty"`
    Branches   []Step            `json:"branches,omitempty"`
    Timeout    time.Duration     `json:"timeout"`
    Retry      *RetryPolicy      `json:"retry,omitempty"`
}

// 工作流执行
type WorkflowExecution struct {
    ID           string                 `json:"id"`
    WorkflowID   string                 `json:"workflow_id"`
    Version      string                 `json:"version"`
    Status       ExecutionStatus        `json:"status"`
    Inputs       map[string]interface{} `json:"inputs"`
    Outputs      map[string]interface{} `json:"outputs"`
    Steps        []StepExecution        `json:"steps"`
    StartedAt    time.Time              `json:"started_at"`
    CompletedAt  *time.Time             `json:"completed_at,omitempty"`
    Error        string                 `json:"error,omitempty"`
}

// 步骤执行
type StepExecution struct {
    ID          string                 `json:"id"`
    StepID      string                 `json:"step_id"`
    Status      ExecutionStatus        `json:"status"`
    Inputs      map[string]interface{} `json:"inputs"`
    Outputs     map[string]interface{} `json:"outputs"`
    Attempts    int                    `json:"attempts"`
    WorkerID    string                 `json:"worker_id"`
    StartedAt   time.Time              `json:"started_at"`
    CompletedAt *time.Time             `json:"completed_at,omitempty"`
    Error       string                 `json:"error,omitempty"`
}

// 执行状态
type ExecutionStatus string
const (
    StatusPending   ExecutionStatus = "pending"
    StatusRunning   ExecutionStatus = "running"
    StatusCompleted ExecutionStatus = "completed"
    StatusFailed    ExecutionStatus = "failed"
    StatusCancelled ExecutionStatus = "cancelled"
)
```

### 4. 调度器实现

```go
// 调度器
type Scheduler struct {
    eventBus    *event.Bus
    storage     storage.Storage
    workerPool  *worker.Pool
    coordinator *Coordinator
}

// 调度工作流
func (s *Scheduler) Schedule(ctx context.Context, execution *WorkflowExecution) error {
    // 1. 构建执行图
    graph, err := s.buildExecutionGraph(execution)
    if err != nil {
        return err
    }

    // 2. 找到可执行的步骤
    readySteps := graph.GetReadySteps()

    // 3. 调度步骤执行
    for _, step := range readySteps {
        task := &Task{
            ID:          uuid.New().String(),
            ExecutionID: execution.ID,
            StepID:      step.ID,
            Inputs:      s.resolveInputs(step, execution),
            CreatedAt:   time.Now(),
        }

        // 发布任务事件
        if err := s.eventBus.Publish(ctx, "task.created", task); err != nil {
            return err
        }
    }

    return nil
}

// 构建执行图
func (s *Scheduler) buildExecutionGraph(execution *WorkflowExecution) (*ExecutionGraph, error) {
    graph := NewExecutionGraph()

    // 添加所有步骤
    for _, step := range execution.Steps {
        graph.AddNode(step.StepID)
    }

    // 添加依赖边
    for _, step := range execution.Steps {
        for _, dep := range step.DependsOn {
            graph.AddEdge(dep, step.StepID)
        }
    }

    // 检测循环依赖
    if graph.HasCycle() {
        return nil, errors.New("circular dependency detected")
    }

    return graph, nil
}
```

### 5. Worker 实现

```go
// Worker
type Worker struct {
    id         string
    pool       *Pool
    eventBus   *event.Bus
    storage    storage.Storage
    functions  map[string]Function
    maxRetries int
}

// 启动 Worker
func (w *Worker) Start(ctx context.Context) error {
    // 订阅任务事件
    sub, err := w.eventBus.Subscribe(ctx, "task.created")
    if err != nil {
        return err
    }

    // 处理任务
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case msg := <-sub.Messages():
            task := &Task{}
            if err := json.Unmarshal(msg.Data, task); err != nil {
                continue
            }
            w.executeTask(ctx, task)
        }
    }
}

// 执行任务
func (w *Worker) executeTask(ctx context.Context, task *Task) {
    // 1. 获取步骤定义
    step, err := w.storage.GetStep(task.ExecutionID, task.StepID)
    if err != nil {
        w.handleError(task, err)
        return
    }

    // 2. 获取函数
    fn, ok := w.functions[step.Function]
    if !ok {
        w.handleError(task, fmt.Errorf("function not found: %s", step.Function))
        return
    }

    // 3. 执行函数
    result, err := w.executeWithRetry(ctx, fn, task.Inputs, step.Retry)
    if err != nil {
        w.handleError(task, err)
        return
    }

    // 4. 保存结果
    if err := w.storage.SaveStepResult(task.ExecutionID, task.StepID, result); err != nil {
        w.handleError(task, err)
        return
    }

    // 5. 发布完成事件
    w.eventBus.Publish(ctx, "task.completed", task)
}

// 带重试的执行
func (w *Worker) executeWithRetry(ctx context.Context, fn Function, inputs map[string]any, policy *RetryPolicy) (map[string]any, error) {
    var lastErr error
    maxAttempts := 1
    if policy != nil {
        maxAttempts = policy.MaxAttempts
    }

    for attempt := 1; attempt <= maxAttempts; attempt++ {
        result, err := fn.Execute(ctx, inputs)
        if err == nil {
            return result, nil
        }

        lastErr = err

        // 最后一次尝试，不再重试
        if attempt == maxAttempts {
            break
        }

        // 计算退避时间
        backoff := w.calculateBackoff(attempt, policy)
        select {
        case <-ctx.Done():
            return nil, ctx.Err()
        case <-time.After(backoff):
            // 继续重试
        }
    }

    return nil, lastErr
}
```

### 6. 事件总线

```go
// 事件总线 (基于 NATS JetStream)
type Bus struct {
    nc *nats.Conn
    js nats.JetStreamContext
}

// 发布事件
func (b *Bus) Publish(ctx context.Context, subject string, data interface{}) error {
    payload, err := json.Marshal(data)
    if err != nil {
        return err
    }

    _, err = b.js.Publish(subject, payload)
    return err
}

// 订阅事件
func (b *Bus) Subscribe(ctx context.Context, subject string) (*Subscription, error) {
    // 创建持久化订阅
    sub, err := b.js.PullSubscribe(subject, "flowengine-workers", nats.ManualAck())
    if err != nil {
        return nil, err
    }

    return &Subscription{
        sub: sub,
        ch:  make(chan *Message, 100),
    }, nil
}
```

## 性能优化

### 1. 并发控制
```go
// Worker 池配置
type PoolConfig struct {
    MinWorkers     int           // 最小 Worker 数
    MaxWorkers     int           // 最大 Worker 数
    IdleTimeout    time.Duration // 空闲超时
    ScaleUpRate    int           // 扩容速率
    ScaleDownRate  int           // 缩容速率
}

// 动态扩缩容
func (p *Pool) AutoScale(ctx context.Context) {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            metrics := p.GetMetrics()

            // 队列积压，扩容
            if metrics.QueueDepth > 100 && p.Size() < p.config.MaxWorkers {
                p.ScaleUp(p.config.ScaleUpRate)
            }

            // 空闲过多，缩容
            if metrics.IdleWorkers > 10 && p.Size() > p.config.MinWorkers {
                p.ScaleDown(p.config.ScaleDownRate)
            }
        }
    }
}
```

### 2. 批量处理
```go
// 批量获取任务
func (w *Worker) FetchTasks(ctx context.Context, batchSize int) ([]*Task, error) {
    msgs, err := w.subscription.Fetch(batchSize, nats.MaxWait(1*time.Second))
    if err != nil {
        return nil, err
    }

    tasks := make([]*Task, 0, len(msgs))
    for _, msg := range msgs {
        task := &Task{}
        if err := json.Unmarshal(msg.Data, task); err != nil {
            continue
        }
        tasks = append(tasks, task)
    }

    return tasks, nil
}
```

### 3. 连接池
```go
// 数据库连接池
type Storage struct {
    db *sql.DB
}

func NewStorage(dsn string) (*Storage, error) {
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, err
    }

    // 配置连接池
    db.SetMaxOpenConns(100)
    db.SetMaxIdleConns(10)
    db.SetConnMaxLifetime(time.Hour)

    return &Storage{db: db}, nil
}
```

## 监控和可观测性

### 1. 指标收集
```go
// 关键指标
var (
    workflowExecutions = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "flowengine_workflow_executions_total",
            Help: "Total number of workflow executions",
        },
        []string{"workflow", "status"},
    )

    taskDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "flowengine_task_duration_seconds",
            Help:    "Task execution duration",
            Buckets: prometheus.ExponentialBuckets(0.001, 2, 15),
        },
        []string{"workflow", "step"},
    )

    workerPoolSize = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "flowengine_worker_pool_size",
            Help: "Current worker pool size",
        },
    )
)
```

### 2. 分布式追踪
```go
// OpenTelemetry 集成
func (w *Worker) executeTask(ctx context.Context, task *Task) {
    ctx, span := tracer.Start(ctx, "execute_task",
        trace.WithAttributes(
            attribute.String("task.id", task.ID),
            attribute.String("workflow.id", task.ExecutionID),
            attribute.String("step.id", task.StepID),
        ),
    )
    defer span.End()

    // 执行任务...
}
```

## 开发要点

1. **高性能**
   - 使用 NATS JetStream 作为消息队列
   - Worker 池动态扩缩容
   - 批量处理任务
   - 连接池优化

2. **可靠性**
   - At-least-once 语义
   - 自动重试机制
   - 死信队列
   - 幂等性保证

3. **可扩展性**
   - 水平扩展 Worker
   - 分布式协调
   - 插件化函数注册
   - 灵活的 DSL

4. **可观测性**
   - Prometheus 指标
   - OpenTelemetry 追踪
   - 结构化日志
   - 实时监控面板

## 与 Hatchet 的对比

| 特性 | FlowEngine | Hatchet |
|------|-----------|---------|
| 消息队列 | NATS JetStream | RabbitMQ |
| 存储 | PostgreSQL | PostgreSQL |
| 语言 | Go | Go |
| DSL | YAML | Code-first |
| 事件驱动 | ✅ | ✅ |
| 分布式追踪 | OpenTelemetry | OpenTelemetry |
| 水平扩展 | ✅ | ✅ |
| 子工作流 | ✅ | ✅ |

## 使用示例

```go
// 1. 创建引擎
engine := flowengine.New(&flowengine.Config{
    NATSURL:     "nats://localhost:4222",
    PostgresURL: "postgres://localhost:5432/flowengine",
    RedisURL:    "redis://localhost:6379",
})

// 2. 注册函数
engine.RegisterFunction("validate_data", func(ctx context.Context, inputs map[string]any) (map[string]any, error) {
    // 验证逻辑
    return map[string]any{"valid": true}, nil
})

// 3. 部署工作流
workflow, err := engine.DeployWorkflow(ctx, workflowDef)

// 4. 触发执行
execution, err := engine.TriggerWorkflow(ctx, workflow.ID, map[string]any{
    "file_path": "/data/input.csv",
})

// 5. 查询状态
status, err := engine.GetExecutionStatus(ctx, execution.ID)
```
