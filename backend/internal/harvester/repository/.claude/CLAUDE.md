# Harvester Repository 模块

## 模块概述

Harvester 数据访问层，提供虚拟机元数据、配置信息等数据的 CRUD 操作。

**核心特性**:
- 虚拟机元数据存储
- 配置信息管理
- 使用记录统计
- 数据查询
- 缓存管理

## 核心功能

### 1. 数据访问对象
封装虚拟机数据的数据库操作。

**技术实现**:
```go
type HarvesterRepository struct {
    db    *gorm.DB
    cache *redis.Client
}

func (r *HarvesterRepository) SaveVM(ctx context.Context, vm *VMMetadata) error {
    return r.db.WithContext(ctx).Create(vm).Error
}

func (r *HarvesterRepository) FindVMsByUser(ctx context.Context, userID string) ([]*VMMetadata, error) {
    var vms []*VMMetadata
    err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&vms).Error
    return vms, err
}
```

### 2. 使用统计
记录虚拟机使用时长和资源消耗。

### 3. 配置管理
存储虚拟机配置模板。

## 技术架构

### 依赖模块
- GORM: ORM 框架
- PostgreSQL: 数据库
- Redis: 缓存

### 被依赖模块
- backend/internal/harvester/service: Harvester 服务

### 数据流
```
业务层 → Repository → 缓存/数据库 → 数据返回
```

## API 接口

### 内部接口
```go
type HarvesterRepository interface {
    SaveVM(ctx context.Context, vm *VMMetadata) error
    FindVMsByUser(ctx context.Context, userID string) ([]*VMMetadata, error)
    UpdateVMStatus(ctx context.Context, vmID, status string) error
    GetUsageStats(ctx context.Context, userID string) (*UsageStats, error)
}
```

## 配置说明

```yaml
repository:
  database:
    host: localhost
    port: 5432
    name: gaas_harvester
  cache:
    ttl: 1h
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
