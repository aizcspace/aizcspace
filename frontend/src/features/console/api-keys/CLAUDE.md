# API Keys Module - API 密钥模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

API Keys 模块管理用户的 API 密钥：
- 🔑 密钥列表
- ➕ 创建密钥
- 📝 密钥详情
- 🗑️ 撤销密钥

## 类型

```typescript
interface APIKey {
  id: string;
  name: string;
  key: string;  // masked
  permissions: string[];
  expiresAt?: number;
  createdAt: number;
  lastUsed?: number;
}
```

## API

```typescript
GET  /api-keys           # 密钥列表
POST /api-keys           # 创建密钥
DELETE /api-keys/:id     # 撤销密钥
```

**最后更新**: 2026-03-29
