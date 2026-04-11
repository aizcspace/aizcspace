# Orders Module - 订单模块

> 版本: v1.0 | 更新: 2026-03-29

## 模块概述

Orders 模块负责订单管理：
- 📋 订单列表
- 📦 订单详情
- 💳 支付状态

## 类型

```typescript
interface Order {
  id: string;
  items: OrderItem[];
  total: number;
  status: 'pending' | 'paid' | 'shipped' | 'delivered';
}
```
