# Miner Desktop 模块

## 模块概述

桌面矿工客户端管理服务，提供桌面端挖矿软件的分发、配置、监控等功能。支持 Windows、macOS、Linux 多平台。

**核心特性**:
- 多平台支持
- 自动更新
- 配置管理
- 性能监控
- 收益统计

## 核心功能

### 1. 客户端管理
管理桌面矿工客户端的版本和分发。

**技术实现**:
```go
type DesktopMiner struct {
    version  string
    platform string
    config   *MinerConfig
}

func (dm *DesktopMiner) CheckUpdate(ctx context.Context) (*UpdateInfo, error) {
    latest := dm.getLatestVersion()
    if latest > dm.version {
        return &UpdateInfo{Version: latest, DownloadURL: dm.getDownloadURL(latest)}, nil
    }
    return nil, nil
}
```

### 2. 配置同步
同步挖矿配置到桌面客户端。

### 3. 性能监控
监控桌面矿工的算力和收益。

## 技术架构

### 依赖模块
- backend/internal/miner/modelcache: 模型缓存

### 被依赖模块
- frontend/src/features/console/miner: 矿工前端

### 数据流
```
客户端请求 → 版本检查 → 配置下发 → 性能上报
```

## API 接口

### HTTP 接口
```
GET  /api/v1/miner/desktop/version
GET  /api/v1/miner/desktop/config
POST /api/v1/miner/desktop/metrics
```

## 配置说明

```yaml
desktop:
  latest_version: 1.0.0
  update_url: https://cdn.example.com/miner
  min_cpu_cores: 4
  min_memory: 8GB
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
