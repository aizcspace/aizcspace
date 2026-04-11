# Shared Module - 共享组件模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Shared 模块包含跨模块共享的组件和工具：
- 🧩 通用组件
- 📦 工具函数
- 🎨 主题配置

## 目录结构

```
shared/
├── components/
│   ├── Button.tsx
│   ├── Card.tsx
│   └── Modal.tsx
├── utils/
│   ├── format.ts
│   └── validation.ts
└── theme/
    └── index.ts
```

## 共享组件

```typescript
// Button
interface ButtonProps {
  variant: 'primary' | 'secondary' | 'ghost';
  size: 'sm' | 'md' | 'lg';
  loading?: boolean;
}
```

**最后更新**: 2026-03-29
