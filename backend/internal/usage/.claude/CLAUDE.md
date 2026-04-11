# Usage 模块 - 使用量统计

## 模块概述

Usage 模块负责记录和统计平台各种资源的使用量，包括 API 调用、存储空间、计算资源等。为计费系统提供准确的使用数据。

**核心特性**:
- 实时使用量记录
- 多维度统计分析
- 使用量配额管理
- 异常使用检测
- 数据导出和报表

## 核心功能

### 1. 使用量记录
实时记录各类资源使用量。

**技术实现**:
```go
type UsageRecorder struct {
    repo  repository.UsageRepository
    cache *redis.Client
}

func (r *UsageRecorder) Record(ctx context.Context, record *UsageRecord) error {
    // 验证记录
    // 写入数据库
    // 更新缓存统计
    // 检查配额
}
```

### 2. 统计分析
多维度统计和分析使用量。

### 3. 配额管理
管理用户的使用配额。

### 4. 异常检测
检测异常使用模式。

### 5. 报表生成
生成使用量报表。

## 技术架构

### 依赖模块
- domain: 使用量模型
- common: 公共工具

### 被依赖模块
- billing: 计费系统

### 数据流
```
资源使用 → 使用量记录 → 统计聚合 → 配额检查 → 计费触发
```

## API 接口

### HTTP 接口
```
POST   /api/v1/usage/record        记录使用量
GET    /api/v1/usage/stats         查询统计数据
GET    /api/v1/usage/quota         查询配额
POST   /api/v1/usage/quota         设置配额
GET    /api/v1/usage/report        生成报表
```

## 配置说明

```yaml
usage:
  recording:
    batch_size: 100
    flush_interval: 10s
  quota:
    api_calls: 10000
    storage_gb: 100
    compute_hours: 1000
  anomaly_detection:
    enabled: true
    threshold: 2.0
```

## 部署要求

- 端口: 内部服务
- 副本数: 3
- 资源限制: CPU 1 核, 内存 2GB
- 数据库: PostgreSQL (usage_records 表)
- 缓存: Redis (实时统计)

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 使用量记录、统计准确性
- 性能测试: 记录延迟 < 10ms, 吞吐量 > 10000 records/s

## 相关文档

- [Billing 模块](../billing/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
