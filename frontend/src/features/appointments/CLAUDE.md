# Appointments Module - 预约模块

> 版本: v1.0 | 更新: 2026-03-29

## 模块概述

Appointments 模块负责预约管理：
- 📅 预约列表
- ⏰ 时间槽管理
- ✅ 确认/取消

## 类型

```typescript
interface Appointment {
  id: string;
  title: string;
  startTime: number;
  endTime: number;
  status: 'scheduled' | 'cancelled' | 'completed';
}
```
