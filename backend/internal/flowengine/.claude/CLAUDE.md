# FlowEngine 模块 - 工作流引擎

## 模块概述

FlowEngine 模块提供分布式工作流编排引擎，支持可视化工作流设计、任务调度、失败重试和监控告警。基于 Hatchet 改造，提供高性能的工作流执行能力。

**核心特性**:
- 可视化工作流编排
- 分布式任务调度
- 失败重试机制
- 实时监控告警
- Worker 管理

## 核心功能

### 1. 工作流定义
定义和管理工作流。

**技术实现**:
```go
type WorkflowEngine struct {
    scheduler *Scheduler
    workers   *WorkerPool
}

func (e *WorkflowEngine) CreateWorkflow(ctx context.Context, def *WorkflowDefinition) (*Workflow, error) {
    // 验证工作流定义
    if err := e.validateWorkflow(def); err != nil {
        return nil, err
    }

    // 创建工作流
    workflow := &Workflow{
        Name:       def.Name,
        Steps:      def.Steps,
        Triggers:   def.Triggers,
        Status:     WorkflowStatusActive,
    }

    return e.repo.Create(workflow)
}
```

### 2. 任务调度
调度工作流任务到 Worker。

**技术实现**:
```go
func (s *Scheduler) Schedule(ctx context.Context, task *Task) error {
    // 选择合适的 Worker
    worker := s.selectWorker(task)

    // 分配任务
    return worker.Execute(task)
}
```

### 3. 失败重试
自动重试失败的任务。

### 4. 监控告警
监控工作流执行状态并告警。

### 5. Worker 管理
管理工作流执行的 Worker 节点。

## 技术架构

### 依赖模块
- domain: 工作流模型
- common: 公共工具

### 被依赖模块
- frontend/workflows: 工作流界面
- aizc: AI 工作流

### 数据流
```
工作流定义 → 触发器 → 任务调度 → Worker 执行 → 结果收集 → 监控告警
```

## API 接口

### HTTP 接口
```
POST   /api/v1/workflows               创建工作流
GET    /api/v1/workflows               查询工作流列表
POST   /api/v1/workflows/:id/trigger   触发工作流
GET    /api/v1/workflows/:id/runs      查询执行历史
GET    /api/v1/workflows/:id/metrics   查询执行指标
```

### 内部接口
```go
type FlowEngine interface {
    CreateWorkflow(ctx context.Context, def *WorkflowDefinition) (*Workflow, error)
    TriggerWorkflow(ctx context.Context, workflowID string, input map[string]interface{}) (*Run, error)
    GetWorkflowStatus(ctx context.Context, runID string) (*RunStatus, error)
}
```

## 配置说明

```yaml
flowengine:
  # 调度器配置
  scheduler:
    max_concurrent_workflows: 100
    task_timeout: 3600s
  # 重试配置
  retry:
    max_attempts: 3
    backoff: exponential
    initial_interval: 1s
  # Worker 配置
  worker:
    pool_size: 10
    heartbeat_interval: 30s
```

## 部署要求

- 端口: 8056
- 副本数: 3
- 资源限制: CPU 2 核, 内存 4GB
- 数据库: PostgreSQL (workflows, runs 表)
- 消息队列: NATS JetStream

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 工作流执行、失败重试、监控告警
- 性能测试: 调度延迟 < 100ms, 吞吐量 > 1000 workflows/s
- 可靠性测试: Worker 故障恢复

## 参考项目

- [references/hatchet/](../../../references/hatchet/) - 工作流引擎参考 ⭐
  - hatchet-engine/ - 调度引擎实现
  - hatchet-worker/ - Worker 管理
- [references/n8n/](../../../references/n8n/) - 可视化工作流参考

## 相关文档

- [前端工作流界面](../../../frontend/src/features/console/workflows/.claude/CLAUDE.md)
- [AIZC 模块](../aizc/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
