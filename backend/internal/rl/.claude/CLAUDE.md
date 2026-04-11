# RL 模块 - 强化学习引擎

## 模块概述

RL 模块提供强化学习训练和推理能力，支持多种 RL 算法（PPO、SAC、TD3 等）。为 AI 应用提供决策优化和策略学习功能。

**核心特性**:
- 多种 RL 算法支持
- 分布式训练
- 在线和离线学习
- 策略评估和优化
- 环境模拟

## 核心功能

### 1. RL 训练
训练强化学习模型。

**技术实现**:
```go
type RLTrainer struct {
    algorithm Algorithm
    env       Environment
    policy    Policy
}

func (t *RLTrainer) Train(ctx context.Context, config *TrainConfig) (*Model, error) {
    // 初始化环境
    // 收集经验
    // 更新策略
    // 评估性能
}
```

### 2. 策略推理
使用训练好的策略进行推理。

### 3. 环境管理
管理 RL 训练环境。

### 4. 经验回放
存储和采样训练经验。

### 5. 分布式训练
支持多 Worker 并行训练。

## 技术架构

### 依赖模块
- domain: RL 模型定义
- common: 公共工具

### 被依赖模块
- aizc: AI 核心功能

### 数据流
```
环境交互 → 经验收集 → 策略更新 → 性能评估 → 模型保存
```

## API 接口

### HTTP 接口
```
POST   /api/v1/rl/train        开始训练
GET    /api/v1/rl/train/:id    查询训练状态
POST   /api/v1/rl/infer        策略推理
GET    /api/v1/rl/models       查询模型列表
```

## 配置说明

```yaml
rl:
  algorithms:
    - ppo
    - sac
    - td3
  training:
    max_episodes: 1000
    batch_size: 256
    learning_rate: 0.0003
  distributed:
    num_workers: 4
```

## 部署要求

- 端口: 8057
- 副本数: 1 (训练), 3 (推理)
- 资源限制: CPU 4 核, 内存 8GB, GPU 可选

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 训练流程、推理准确性
- 性能测试: 训练速度、推理延迟

## 参考项目

- [references/ElegantRL/](../../../references/ElegantRL/) - 强化学习框架参考
- [references/FinRL-Meta/](../../../references/FinRL-Meta/) - 金融 RL 参考

## 相关文档

- [AIZC 模块](../aizc/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
