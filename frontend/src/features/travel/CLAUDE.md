# Travel Module - 旅游模块

> 版本: v1.0 | 更新: 2026-03-29

## 模块概述

Travel 模块负责旅游服务：
- ✈️ 酒店预订
- 🎫 景点门票
- 📅 行程管理

## 类型

```typescript
interface Booking {
  id: string;
  type: 'flight' | 'hotel' | 'ticket';
  status: 'confirmed' | 'cancelled';
}
```
