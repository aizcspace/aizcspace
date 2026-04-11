# Restaurant Module - 餐饮模块

> 版本: v1.0 | 更新: 2026-03-29

## 模块概述

Restaurant 模块负责餐饮管理：
- 🍽️ 餐厅列表
- 📦 外卖点餐
- 🛵 配送追踪

## 类型

```typescript
interface Restaurant {
  id: string;
  name: string;
  menu: MenuItem[];
  rating: number;
}
```
