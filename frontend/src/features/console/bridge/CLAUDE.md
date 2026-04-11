# Bridge Module - 跨链桥模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Bridge 模块负责跨链桥接：
- 🌉 跨链转账
- 📊 桥接历史
- ⚙️ 桥接配置

## 目录结构

```
bridge/
├── BridgePage.tsx
├── BridgeTransfer.tsx
├── components/
│   ├── BridgeSelector.tsx
│   └── TransferStatus.tsx
└── hooks/
    └── useBridge.ts
```

## 类型

```typescript
interface BridgeTransfer {
  id: string;
  fromChain: string;
  toChain: string;
  amount: string;
  status: 'pending' | 'confirmed' | 'failed';
  hash: string;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
