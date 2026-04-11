# Marketing Repository 模块

## 模块概述

营销数据访问层，提供营销相关数据的 CRUD 操作、查询、索引等功能。

**核心特性**:
- 营销数据 CRUD
- 高级查询
- 数据缓存
- 事务管理
- 数据迁移

## 核心功能

### 1. 数据访问对象
封装营销数据的数据库操作。

**技术实现**:
```go
type MarketingRepository struct {
    db    *gorm.DB
    cache *redis.Client
}

func (r *MarketingRepository) FindCampaigns(ctx context.Context, filter *CampaignFilter) ([]*Campaign, error) {
    var campaigns []*Campaign
    query := r.db.WithContext(ctx)

    if filter.Status != "" {
        query = query.Where("status = ?", filter.Status)
    }

    return campaigns, query.Find(&campaigns).Error
}
```

### 2. 缓存管理
使用 Redis 缓存热点营销数据。

### 3. 查询优化
优化复杂查询性能。

## 技术架构

### 依赖模块
- GORM: ORM 框架
- PostgreSQL: 数据库
- Redis: 缓存

### 被依赖模块
- backend/internal/marketing/*: 所有营销子模块

### 数据流
```
业务层 → Repository → 缓存/数据库 → 数据返回
```

## API 接口

### 内部接口
```go
type MarketingRepository interface {
    CreateCampaign(ctx context.Context, campaign *Campaign) error
    FindCampaigns(ctx context.Context, filter *CampaignFilter) ([]*Campaign, error)
    UpdateCampaign(ctx context.Context, campaign *Campaign) error
    DeleteCampaign(ctx context.Context, id string) error
}
```

## 配置说明

```yaml
repository:
  database:
    host: localhost
    port: 5432
    name: gaas_marketing
  cache:
    ttl: 1h
```

## 部署要求

- 数据库: PostgreSQL 16+
- 缓存: Redis 7+

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
