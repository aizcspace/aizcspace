# Miner 模块 - 矿工管理

## 模块概述

Miner 模块提供矿工节点管理功能，支持桌面矿工客户端和模型缓存服务。管理矿工的注册、任务分配和收益结算。

**核心特性**:
- 矿工注册和管理
- 任务分配调度
- 模型缓存服务
- 收益计算和结算
- 性能监控

## 核心功能

### 1. 矿工注册
管理矿工节点的注册。

**技术实现**:
```go
type MinerService struct {
    repo repository.MinerRepository
}

func (s *MinerService) RegisterMiner(ctx context.Context, req *RegisterMinerRequest) (*Miner, error) {
    // 验证矿工信息
    // 检测硬件配置
    // 创建矿工记录
    // 分配初始任务
}
```

### 2. 任务调度
分配计算任务给矿工。

### 3. 模型缓存
缓存常用 AI 模型。

### 4. 收益结算
计算和结算矿工收益。

### 5. 性能监控
监控矿工节点性能。

## 技术架构

### 依赖模块
- token: 代币结算
- domain: 矿工模型

### 被依赖模块
- frontend/miner: 矿工控制台

### 数据流
```
矿工注册 → 任务分配 → 任务执行 → 结果提交 → 收益结算
```

## API 接口

### HTTP 接口
```
POST   /api/v1/miner/register      注册矿工
GET    /api/v1/miner/tasks         获取任务
POST   /api/v1/miner/tasks/:id/submit  提交结果
GET    /api/v1/miner/earnings      查询收益
```

## 配置说明

```yaml
miner:
  task_timeout: 3600s
  min_hardware:
    cpu_cores: 4
    memory_gb: 8
    gpu_memory_gb: 4
  reward_rate: "0.1"  # AIZC per task
```

## 部署要求

- 端口: 8059
- 副本数: 2
- 资源限制: CPU 1 核, 内存 2GB

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 矿工注册、任务调度、收益结算

## 相关文档

- [桌面矿工](./desktop/.claude/CLAUDE.md)
- [模型缓存](./modelcache/.claude/CLAUDE.md)
- [前端矿工控制台](../../../frontend/src/features/console/miner/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
