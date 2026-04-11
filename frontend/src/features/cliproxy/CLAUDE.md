# Cliproxy Module - 本地代理模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Cliproxy 模块负责本地 AI 代理的连接和管理：
- 🌐 代理配置
- 📊 连接状态
- 🔧 调试工具

## 目录结构

```
cliproxy/
├── index.tsx
├── CliproxyPage.tsx
└── hooks/
    └── useCliproxy.ts
```

## 类型

```typescript
interface ProxyConfig {
  url: string;
  port: number;
  status: 'connected' | 'disconnected' | 'error';
  latency?: number;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
