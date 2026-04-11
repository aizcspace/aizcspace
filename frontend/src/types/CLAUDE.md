# Types Module - 类型定义模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: ✅

## 模块概述

全局 TypeScript 类型：
- 📝 接口定义
- 🔧 类型工具

## 目录结构

```
types/
├── global.d.ts
├── api.ts
└── ...
```

## 全局类型

```typescript
// types/global.d.ts
declare namespace JSX {
  interface IntrinsicElements {
    // 自定义元素
  }
}
```

**最后更新**: 2026-03-29
