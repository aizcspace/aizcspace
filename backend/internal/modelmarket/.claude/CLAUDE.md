# ModelMarket 模块 - AI 模型市场

## 模块概述

ModelMarket 模块提供 AI 模型的发布、交易和管理平台。支持模型上传、版本管理、性能评估和在线推理。

**核心特性**:
- 模型发布和版本管理
- 模型性能评估
- 在线推理服务
- 模型交易和授权
- 使用量统计

## 核心功能

### 1. 模型发布
发布 AI 模型到市场。

**技术实现**:
```go
type ModelMarketService struct {
    storage *minio.Client
    repo    repository.ModelRepository
}

func (s *ModelMarketService) PublishModel(ctx context.Context, req *PublishModelRequest) (*Model, error) {
    // 上传模型文件
    // 验证模型格式
    // 创建模型记录
    // 生成模型 API
}
```

### 2. 模型推理
提供模型在线推理服务。

### 3. 性能评估
评估模型的性能指标。

### 4. 版本管理
管理模型的多个版本。

### 5. 交易管理
处理模型的购买和授权。

## 技术架构

### 依赖模块
- marketplace: 市场基础设施
- token: 代币支付
- storage: 模型存储

### 被依赖模块
- frontend/ai-model-market: 模型市场界面

### 数据流
```
模型上传 → 验证 → 发布 → 推理服务 → 使用统计 → 收益结算
```

## API 接口

### HTTP 接口
```
POST   /api/v1/models              发布模型
GET    /api/v1/models              查询模型列表
GET    /api/v1/models/:id          查询模型详情
POST   /api/v1/models/:id/infer    模型推理
POST   /api/v1/models/:id/buy      购买模型
GET    /api/v1/models/:id/versions 查询版本列表
```

## 配置说明

```yaml
modelmarket:
  storage:
    max_model_size: 10GB
    supported_formats:
      - onnx
      - pytorch
      - tensorflow
  inference:
    timeout: 30s
    max_batch_size: 32
  pricing:
    platform_fee: 0.1  # 10%
```

## 部署要求

- 端口: 8058
- 副本数: 3
- 资源限制: CPU 2 核, 内存 4GB, GPU 可选
- 存储: MinIO (模型文件)

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 模型发布、推理服务
- 性能测试: 推理延迟 < 200ms

## 相关文档

- [Marketplace 模块](../marketplace/.claude/CLAUDE.md)
- [前端模型市场界面](../../../frontend/src/features/console/ai-model-market/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
