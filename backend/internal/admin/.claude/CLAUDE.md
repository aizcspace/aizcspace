# Admin 模块 - 系统管理

## 模块概述

Admin 模块负责平台的系统管理功能，包括用户管理、权限控制、系统配置、审计日志等核心管理功能。提供完整的后台管理 API 接口，支持多租户和细粒度权限控制。

**核心特性**:
- 用户和角色管理
- 权限和访问控制 (RBAC)
- 系统配置管理
- 审计日志和操作记录
- 多租户管理

## 核心功能

### 1. 用户管理
管理平台用户的创建、更新、删除和查询操作。

**技术实现**:
```go
type UserService struct {
    repo repository.UserRepository
    auth *auth.Service
}

func (s *UserService) CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error) {
    // 验证用户信息
    // 加密密码
    // 创建用户记录
    // 分配默认角色
}
```

### 2. 角色权限管理
基于 RBAC 的角色和权限管理系统。

**技术实现**:
```go
type RoleService struct {
    repo repository.RoleRepository
}

func (s *RoleService) AssignPermissions(roleID string, permissions []string) error {
    // 验证权限有效性
    // 更新角色权限
    // 刷新权限缓存
}
```

### 3. 系统配置
管理系统级别的配置参数和功能开关。

### 4. 审计日志
记录所有管理操作的审计日志。

### 5. 多租户管理
管理租户的创建、配置和资源隔离。

## 技术架构

### 依赖模块
- auth: 认证和授权
- domain: 领域模型定义
- config: 配置管理
- common: 公共工具

### 被依赖模块
- api/gateway: API 网关调用管理接口
- frontend/admin: 前端管理界面

### 数据流
```
HTTP 请求 → 权限验证 → 业务逻辑 → 数据持久化 → 审计日志
```

## API 接口

### HTTP 接口
```
POST   /api/v1/admin/users              创建用户
GET    /api/v1/admin/users              查询用户列表
PUT    /api/v1/admin/users/:id          更新用户
DELETE /api/v1/admin/users/:id          删除用户
POST   /api/v1/admin/roles              创建角色
GET    /api/v1/admin/roles              查询角色列表
POST   /api/v1/admin/roles/:id/permissions  分配权限
GET    /api/v1/admin/audit-logs         查询审计日志
```

### 内部接口
```go
type AdminService interface {
    CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error)
    UpdateUser(ctx context.Context, id string, req *UpdateUserRequest) error
    DeleteUser(ctx context.Context, id string) error
    AssignRole(ctx context.Context, userID, roleID string) error
}
```

## 配置说明

```yaml
admin:
  # 超级管理员邮箱
  super_admin_emails:
    - admin@aizcspace.com
  # 默认角色
  default_role: user
  # 审计日志保留天数
  audit_log_retention_days: 90
  # 密码策略
  password_policy:
    min_length: 8
    require_uppercase: true
    require_number: true
```

## 部署要求

- 端口: 内部服务，通过 Gateway 访问
- 副本数: 2
- 资源限制: CPU 0.5 核, 内存 1GB
- 数据库: PostgreSQL (users, roles, permissions, audit_logs 表)
- 缓存: Redis (权限缓存)

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 用户 CRUD、权限验证、审计日志
- 性能测试: 权限检查响应时间 < 50ms
- 安全测试: SQL 注入、XSS、权限绕过

## 参考项目

- [Keycloak](https://www.keycloak.org/) - 认证授权参考
- [Casbin](https://casbin.org/) - RBAC 实现参考

## 相关文档

- [认证模块](../auth/.claude/CLAUDE.md)
- [API 网关](../api/gateway/.claude/CLAUDE.md)
- [前端管理界面](../../../frontend/src/features/console/admin/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
