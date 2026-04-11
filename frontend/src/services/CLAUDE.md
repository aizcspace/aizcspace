# Services Module - API 服务模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: ✅

## 模块概述

API 客户端服务：
- 🌐 HTTP 客户端
- 🔐 认证头
- 📊 响应处理

## 目录结构

```
services/
├── api/
│   ├── client.ts      # Axios 实例
│   ├── auth.ts        # 认证 API
│   ├── user.ts        # 用户 API
│   └── ...
└── index.ts
```

## API 客户端

```typescript
// services/api/client.ts
const client = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  timeout: 30000,
});

// 请求拦截器：自动添加 JWT
client.interceptors.request.use((config) => {
  const token = getAuthToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});
```

## API 模块

| 服务 | 说明 |
|------|------|
| auth | 登录/注册 |
| user | 用户信息 |
| wallet | 钱包操作 |

**最后更新**: 2026-03-29
