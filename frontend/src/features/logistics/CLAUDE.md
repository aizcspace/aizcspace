# Logistics Module - 物流模块

> 版本: v1.0 | 更新: 2026-03-29

## 模块概述

Logistics 模块负责物流跟踪：
- 🚚 物流追踪
- 📍 位置更新
- 📦 签收状态

## 类型

```typescript
interface Shipment {
  id: string;
  carrier: string;
  trackingNumber: string;
  status: 'transit' | 'delivered';
  events: TrackingEvent[];
}
```
