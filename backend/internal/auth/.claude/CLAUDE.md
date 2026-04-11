# Auth 模块 - 认证授权

## 模块概述

Auth 模块负责用户认证和授权管理，集成 Keycloak 实现多域认证，支持 JWT Token、OAuth2、钱包签名等多种认证方式。提供细粒度的权限控制和会话管理。

**核心特性**:
- Keycloak 多域认证
- JWT Token 管理
- 钱包签名认证
- RBAC 权限控制
- 会话管理

## 核心功能

### 1. 用户认证
支持多种认证方式。

**技术实现**:
```go
type AuthService struct {
    keycloak *keycloak.Client
    jwtKey   []byte
}

func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
    // 验证用户凭证
    user, err := s.keycloak.Authenticate(req.Username, req.Password)
    if err != nil {
        return nil, err
    }

    // 生成 JWT Token
    token, err := s.generateJWT(user)
    if err != nil {
        return nil, err
    }

    return &AuthResponse{Token: token, User: user}, nil
}
```

### 2. 钱包签名认证
支持 Aptos 钱包签名登录。

**技术实现**:
```go
func (s *AuthService) LoginWithWallet(ctx context.Context, req *WalletLoginRequest) (*AuthResponse, error) {
    // 验证签名
    valid := s.verifySignature(req.Address, req.Message, req.Signature)
    if !valid {
        return nil, ErrInvalidSignature
    }

    // 查找或创建用户
    user, err := s.findOrCreateUserByWallet(req.Address)
    if err != nil {
        return nil, err
    }

    // 生成 Token
    token, err := s.generateJWT(user)
    return &AuthResponse{Token: token, User: user}, nil
}
```

### 3. 权限验证
基于 RBAC 的权限验证。

### 4. Token 刷新
自动刷新过期的 Token。

### 5. 会话管理
管理用户会话和登出。

## 技术架构

### 依赖模块
- domain: 用户模型
- config: 配置管理
- common: 公共工具

### 被依赖模块
- admin: 管理模块
- api/gateway: API 网关
- 所有需要认证的模块

### 数据流
```
登录请求 → 凭证验证 → 生成 Token → 返回响应
API 请求 → Token 验证 → 权限检查 → 业务逻辑
```

## API 接口

### HTTP 接口
```
POST   /api/v1/auth/login              用户登录
POST   /api/v1/auth/login/wallet       钱包登录
POST   /api/v1/auth/refresh            刷新 Token
POST   /api/v1/auth/logout             登出
GET    /api/v1/auth/me                 获取当前用户
```

### 内部接口
```go
type AuthService interface {
    Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
    LoginWithWallet(ctx context.Context, req *WalletLoginRequest) (*AuthResponse, error)
    VerifyToken(ctx context.Context, token string) (*User, error)
    CheckPermission(ctx context.Context, userID, resource, action string) (bool, error)
}
```

## 配置说明

```yaml
auth:
  # Keycloak 配置
  keycloak:
    url: https://keycloak.example.com
    realm: gaas-platform
    client_id: gaas-backend
    client_secret: ${KEYCLOAK_CLIENT_SECRET}
  # JWT 配置
  jwt:
    secret: ${JWT_SECRET}
    expiry: 24h
    refresh_expiry: 168h
  # 钱包认证配置
  wallet:
    message_template: "Sign this message to login: {nonce}"
    nonce_expiry: 5m
```

## 部署要求

- 端口: 内部服务
- 副本数: 3
- 资源限制: CPU 0.5 核, 内存 1GB
- 数据库: PostgreSQL (users, sessions 表)
- 缓存: Redis (Token 缓存、权限缓存)

## 测试策略

- 单元测试覆盖率: > 85%
- 集成测试: 登录流程、Token 验证、权限检查
- 性能测试: Token 验证 < 10ms
- 安全测试: Token 伪造、重放攻击、权限绕过

## 参考项目

- [Keycloak](https://www.keycloak.org/) - 认证授权参考
- [jwt-go](https://github.com/golang-jwt/jwt) - JWT 实现

## 相关文档

- [管理模块](../admin/.claude/CLAUDE.md)
- [API 网关](../api/gateway/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
