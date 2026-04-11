# Store 模块 - 数据存储

## 模块概述

Store 模块提供统一的数据存储抽象层，支持多种存储后端（PostgreSQL、Redis、MinIO）。封装数据访问逻辑，提供缓存和持久化功能。

**核心特性**:
- 多存储后端支持
- 统一访问接口
- 缓存策略
- 事务管理
- 连接池管理

## 核心功能

### 1. 数据库访问
提供数据库访问封装。

**技术实现**:
```go
type Store struct {
    db    *sql.DB
    cache *redis.Client
}

func (s *Store) Get(ctx context.Context, key string) (interface{}, error) {
    // 先查缓存
    if val, err := s.cache.Get(ctx, key).Result(); err == nil {
        return val, nil
    }

    // 查数据库
    val, err := s.queryDB(ctx, key)
    if err != nil {
        return nil, err
    }

    // 写入缓存
    s.cache.Set(ctx, key, val, time.Hour)
    return val, nil
}
```

### 2. 缓存管理
管理 Redis 缓存。

### 3. 对象存储
管理 MinIO 对象存储。

### 4. 事务支持
提供事务管理。

### 5. 连接池
管理数据库连接池。

## 技术架构

### 依赖模块
- config: 配置管理
- common: 公共工具

### 被依赖模块
- 所有需要数据存储的模块

### 数据流
```
业务逻辑 → Store 抽象层 → 缓存/数据库/对象存储
```

## API 接口

### 内部接口
```go
type Store interface {
    Get(ctx context.Context, key string) (interface{}, error)
    Set(ctx context.Context, key string, value interface{}) error
    Delete(ctx context.Context, key string) error
    Query(ctx context.Context, query string, args ...interface{}) ([]interface{}, error)
}
```

## 配置说明

```yaml
store:
  database:
    host: localhost
    port: 5432
    name: gaas_platform
    max_connections: 100
  redis:
    host: localhost
    port: 6379
    pool_size: 50
  minio:
    endpoint: localhost:9000
    bucket: gaas-storage
```

## 部署要求

- 端口: 内部模块
- 副本数: 与应用共享
- 资源限制: CPU 0.5 核, 内存 1GB

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 数据库操作、缓存功能
- 性能测试: 查询延迟 < 50ms

## 相关文档

- [Config 模块](../config/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
