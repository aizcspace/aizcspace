# Support Module - 支持模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Support 模块负责客户支持：
- 🎫 工单管理
- 💬 在线客服
- 📚 帮助文档

## 目录结构

```
support/
├── SupportPage.tsx
├── TicketDetail.tsx
├── components/
│   ├── TicketCard.tsx
│   └── ChatWindow.tsx
└── hooks/
    └── useSupport.ts
```

## 类型

```typescript
interface Ticket {
  id: string;
  subject: string;
  status: 'open' | 'in_progress' | 'resolved';
  priority: 'low' | 'medium' | 'high';
  createdAt: number;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
