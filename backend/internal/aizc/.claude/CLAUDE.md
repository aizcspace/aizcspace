# AIZC 模块 - AI 工作空间核心

## 模块概述

AIZC (AI Zero Code) 模块是平台的 AI 工作空间核心，负责 AI 模型训练、推理、Agent 编排和知识库管理。集成了强化学习、RAG、CLI 路由等多个 AI 功能。

**核心特性**:
- AI 模型训练和推理
- Agent 系统和编排
- RAG 知识库集成
- CLI 路由器 (Claude/Cursor/Windsurf)
- 多租户 RL 推理服务

## 核心功能

### 1. 模型训练服务
提供模型预训练和微调能力。

**技术实现**:
```go
type TrainingService struct {
    jobQueue *nats.JetStream
    storage  *minio.Client
}

func (s *TrainingService) StartTraining(ctx context.Context, req *TrainingRequest) (*TrainingJob, error) {
    // 验证训练参数
    // 创建训练任务
    // 分配计算资源
    // 提交到任务队列
}
```

### 2. 推理服务
多租户 RL 推理服务，支持实时推理。

**技术实现**:
```go
type InferenceService struct {
    modelCache map[string]*Model
    rlEngine   *rl.Engine
}

func (s *InferenceService) Predict(ctx context.Context, modelID string, input []float64) ([]float64, error) {
    // 加载模型
    // 执行推理
    // 返回结果
}
```

### 3. Agent 编排
智能 Agent 的创建、配置和编排。

### 4. CLI 路由器
路由 Claude Code、Cursor、Windsurf 等 CLI 工具。

### 5. 知识库管理
RAG 知识库的自动摄取和检索。

## 技术架构

### 依赖模块
- rag: RAG 检索增强
- rl: 强化学习引擎
- workspace: 工作空间管理
- storage: 模型存储

### 被依赖模块
- frontend/dev-workbench: 开发工作台
- api/gateway: API 网关

### 数据流
```
训练请求 → 任务队列 → 训练 Worker → 模型存储 → 推理服务
```

## API 接口

### HTTP 接口
```
POST   /api/v1/aizc/training/jobs       创建训练任务
GET    /api/v1/aizc/training/jobs/:id   查询训练状态
POST   /api/v1/aizc/inference           执行推理
POST   /api/v1/aizc/agents              创建 Agent
GET    /api/v1/aizc/agents/:id          查询 Agent
POST   /api/v1/aizc/knowledge/ingest    摄取知识
```

### 内部接口
```go
type AIZCService interface {
    StartTraining(ctx context.Context, req *TrainingRequest) (*TrainingJob, error)
    Predict(ctx context.Context, modelID string, input interface{}) (interface{}, error)
    CreateAgent(ctx context.Context, config *AgentConfig) (*Agent, error)
}
```

## 配置说明

```yaml
aizc:
  # 训练配置
  training:
    max_concurrent_jobs: 10
    default_gpu_count: 1
    checkpoint_interval: 1000
  # 推理配置
  inference:
    model_cache_size: 10
    batch_size: 32
    timeout: 30s
  # Agent 配置
  agent:
    max_agents_per_user: 5
    default_llm: claude-3-opus
```

## 部署要求

- 端口: 8052 (推理服务)
- 副本数: 3 (推理), 1 (训练调度)
- 资源限制: CPU 2 核, 内存 4GB, GPU 可选
- 存储: MinIO (模型文件)
- 队列: NATS JetStream (训练任务)

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 训练流程、推理准确性、Agent 编排
- 性能测试: 推理延迟 < 100ms, 吞吐量 > 100 QPS
- 负载测试: 并发训练任务、多租户隔离

## 参考项目

- [references/r2r/](../../../references/r2r/) - RAG 引擎参考
- [references/ElegantRL/](../../../references/ElegantRL/) - 强化学习参考
- [references/dify/](../../../references/dify/) - AI 应用开发参考

## 相关文档

- [RAG 模块](../rag/.claude/CLAUDE.md)
- [RL 模块](../rl/.claude/CLAUDE.md)
- [工作空间模块](../workspace/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
