# Auth Module - 认证模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Auth 模块负责用户认证：
- 🔐 登录/注册
- 🎫 OAuth 第三方登录
- 📱 验证码
- 🔑 JWT Token 管理

## 目录结构

```
auth/
├── AuthPage.tsx
├── LoginForm.tsx
├── RegisterForm.tsx
└── hooks/
    └── useAuth.ts
```

## 类型

```typescript
interface AuthState {
  user: User | null;
  token: string | null;
  isLoading: boolean;
}

interface LoginCredentials {
  email: string;
  password: string;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
