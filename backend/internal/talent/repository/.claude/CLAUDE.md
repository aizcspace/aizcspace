# Talent Repository 模块

## 模块概述

人才数据访问层，提供人才信息的 CRUD 操作、查询、索引等功能。封装数据库操作，为上层业务逻辑提供统一的数据访问接口。

**核心特性**:
- 人才信息 CRUD
- 高级查询和过滤
- 全文搜索
- 数据缓存
- 事务管理

## 核心功能

### 1. 数据访问对象 (DAO)
封装人才表的数据库操作，提供类型安全的查询接口。

**技术实现**:
```go
type TalentRepository struct {
    db    *gorm.DB
    cache *redis.Client
}

func (r *TalentRepository) Create(ctx context.Context, talent *Talent) error {
    return r.db.WithContext(ctx).Create(talent).Error
}

func (r *TalentRepository) FindByID(ctx context.Context, id string) (*Talent, error) {
    // 先查缓存
    if cached, err := r.cache.Get(ctx, "talent:"+id).Result(); err == nil {
        var talent Talent
        json.Unmarshal([]byte(cached), &talent)
        return &talent, nil
    }

    // 查数据库
    var talent Talent
    err := r.db.WithContext(ctx).First(&talent, "id = ?", id).Error
    return &talent, err
}
```

### 2. 查询构建器
提供链式查询接口，支持复杂的过滤、排序、分页等操作。

### 3. 缓存管理
使用 Redis 缓存热点数据，减少数据库查询压力。

## 技术架构

### 依赖模块
- GORM: ORM 框架
- PostgreSQL: 关系数据库
- Redis: 缓存

### 被依赖模块
- backend/internal/talent/scoring: 人才评分
- backend/internal/talent/monitoring: 人才监控
- backend/internal/talent/recruitment: 人才招聘

### 数据流
```
业务层 → Repository → 缓存/数据库 → 数据返回
```

## API 接口

### 内部接口
```go
type TalentRepository interface {
    Create(ctx context.Context, talent *Talent) error
    Update(ctx context.Context, talent *Talent) error
    Delete(ctx context.Context, id string) error
    FindByID(ctx context.Context, id string) (*Talent, error)
    FindBySkills(ctx context.Context, skills []string) ([]*Talent, error)
    Search(ctx context.Context, query string) ([]*Talent, error)
    List(ctx context.Context, filter *TalentFilter) ([]*Talent, int64, error)
}
```

## 配置说明

```yaml
repository:
  database:
    host: localhost
    port: 5432
    name: gaas_talent
    user: postgres
    password: ${DB_PASSWORD}
  cache:
    host: localhost
    port: 6379
    ttl: 1h
```

## 部署要求

- 数据库: PostgreSQL 16+
- 缓存: Redis 7+
- 连接池: 最大 100 连接

## 测试策略

- 单元测试覆盖率: > 90%
- 集成测试: 使用测试数据库
- 性能测试: 查询响应时间 < 50ms

## 相关文档

- [Talent Scoring 模块](../scoring/.claude/CLAUDE.md)
- [Talent Monitoring 模块](../monitoring/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
