# VPhone Repository 模块

## 模块概述

虚拟电话数据访问层，提供通话记录、短信记录、号码信息等数据的 CRUD 操作。

**核心特性**:
- 通话记录存储
- 短信记录存储
- 号码管理
- 数据查询
- 统计分析

## 核心功能

### 1. 数据访问对象
封装电话数据的数据库操作。

**技术实现**:
```go
type VPhoneRepository struct {
    db    *gorm.DB
    cache *redis.Client
}

func (r *VPhoneRepository) SaveCall(ctx context.Context, call *Call) error {
    return r.db.WithContext(ctx).Create(call).Error
}

func (r *VPhoneRepository) FindCallsByNumber(ctx context.Context, number string) ([]*Call, error) {
    var calls []*Call
    err := r.db.WithContext(ctx).Where("from_number = ? OR to_number = ?", number, number).Find(&calls).Error
    return calls, err
}
```

### 2. 查询构建器
提供复杂查询接口。

### 3. 缓存管理
缓存热点数据。

## 技术架构

### 依赖模块
- GORM: ORM 框架
- PostgreSQL: 数据库
- Redis: 缓存

### 被依赖模块
- backend/internal/vphone/service: 电话服务

### 数据流
```
业务层 → Repository → 缓存/数据库 → 数据返回
```

## API 接口

### 内部接口
```go
type VPhoneRepository interface {
    SaveCall(ctx context.Context, call *Call) error
    FindCallsByNumber(ctx context.Context, number string) ([]*Call, error)
    SaveSMS(ctx context.Context, sms *SMS) error
    GetCallStatistics(ctx context.Context, filter *StatFilter) (*Statistics, error)
}
```

## 配置说明

```yaml
repository:
  database:
    host: localhost
    port: 5432
    name: gaas_vphone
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
