# Notifications Module - 通知模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Notifications 模块负责站内通知：
- 🔔 通知列表
- ✅ 已读/未读
- ⚙️ 通知设置

## 类型

```typescript
interface Notification {
  id: string;
  type: 'system' | 'mention' | 'reminder';
  title: string;
  body: string;
  read: boolean;
  createdAt: number;
}
```

## API

```typescript
GET  /notifications       # 通知列表
POST /notifications/:id/read  # 标记已读
PUT  /notifications/settings # 更新设置
```

**最后更新**: 2026-03-29
