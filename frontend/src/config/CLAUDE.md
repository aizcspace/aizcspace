# Config Module - 配置文件模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: ✅

## 模块概述

配置文件：
- 🔧 环境变量
- ⚙️ 应用配置

## 主要配置

```typescript
// config.ts
export const config = {
  apiUrl: import.meta.env.VITE_API_URL,
  wsUrl: import.meta.env.VITE_WS_URL,
};
```

**最后更新**: 2026-03-29
