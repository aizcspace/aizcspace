# Insurance Module - 保险模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Insurance 模块负责保险管理：
- 📋 保险产品
- 💳 保单管理
- 📊 理赔记录

## 类型

```typescript
interface Insurance {
  id: string;
  type: 'life' | 'health' | 'car';
  premium: number;
  coverage: number;
  status: 'active' | 'expired';
}
```
