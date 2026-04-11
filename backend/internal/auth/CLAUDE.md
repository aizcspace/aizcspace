# Auth - 认证模块

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 统一认证，Keycloak集成

**核心业务**:
1. Token管理
2. 会话追踪
3. 权限控制

## 📁 目录结构

```
auth/
├── api/                    # HTTP接口
│   ├── handlers.go         # HTTP处理
│   └── handlers_test.go    # 测试
│
├── jwt/                    # JWT验证
│   ├── claims.go           # Claims定义
│   ├── token.go            # Token生成/验证
│   ├── middleware.go      # Gin中间件
│   └── middleware_test.go # 测试
│
├── keycloak/               # Keycloak集成
│   ├── client.go          # Keycloak客户端
│   └── config.go          # 配置
│
├── handler.go              # HTTP处理(兼容层)
├── wallet_handler.go        # 钱包认证
├── module.go               # 模块初始化
└── routes.go              # 路由注册
```

## 📡 API

```yaml
POST   /auth/login          # 登录
POST   /auth/logout         # 登出
POST   /auth/refresh         # 刷新
GET    /auth/me              # 当前用户
POST   /auth/wallet/nonce    # 获取nonce
POST   /auth/wallet/login    # 钱包登录
POST   /auth/wallet/link     # 绑定钱包
POST   /auth/wallet/unlink   # 解绑钱包
```

## 开发任务

- [x] Token管理
- [x] 会话追踪
- [x] 权限控制
- [x] Keycloak集成
- [ ] SSO集成
- [ ] MFA
