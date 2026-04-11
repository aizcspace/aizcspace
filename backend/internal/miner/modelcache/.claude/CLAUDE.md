# Miner ModelCache 模块

## 模块概述

模型缓存服务，为矿工节点提供 AI 模型的本地缓存和分发功能。优化模型加载速度，减少网络带宽消耗。

**核心特性**:
- 模型缓存管理
- P2P 分发
- 增量更新
- 缓存预热
- 空间管理

## 核心功能

### 1. 缓存管理器
管理本地模型缓存。

**技术实现**:
```go
type ModelCache struct {
    cacheDir string
    maxSize  int64
}

func (mc *ModelCache) GetModel(ctx context.Context, modelID string) (string, error) {
    // 检查本地缓存
    if mc.exists(modelID) {
        return mc.getPath(modelID), nil
    }

    // 下载模型
    return mc.download(ctx, modelID)
}
```

### 2. P2P 分发
使用 P2P 网络分发模型文件。

### 3. 增量更新
支持模型的增量更新，减少下载量。

## 技术架构

### 依赖模块
- MinIO: 模型存储
- BitTorrent: P2P 协议

### 被依赖模块
- backend/internal/miner/desktop: 桌面矿工

### 数据流
```
模型请求 → 缓存检查 → P2P 下载 → 本地存储
```

## API 接口

### 内部接口
```go
type ModelCacheService interface {
    GetModel(ctx context.Context, modelID string) (string, error)
    PreloadModel(ctx context.Context, modelID string) error
    ClearCache(ctx context.Context) error
    GetCacheStats(ctx context.Context) (*CacheStats, error)
}
```

## 配置说明

```yaml
modelcache:
  cache_dir: /var/gaas/model-cache
  max_size: 100GB
  p2p_enabled: true
  preload_models:
    - llama-2-7b
    - stable-diffusion-v1.5
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
