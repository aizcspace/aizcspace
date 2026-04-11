# Inventory Module - 库存模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Inventory 模块负责库存管理：
- 📦 库存列表
- 🔄 进出库记录
- ⚠️ 库存预警

## 目录结构

```
inventory/
├── InventoryPage.tsx
├── StockAdjust.tsx
├── components/
│   ├── StockTable.tsx
│   └── AlertBadge.tsx
└── hooks/
    └── useInventory.ts
```

## 类型

```typescript
interface InventoryItem {
  id: string;
  name: string;
  quantity: number;
  minStock: number;
  status: 'in_stock' | 'low_stock' | 'out_of_stock';
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
