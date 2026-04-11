# Marketing Module - 营销模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Marketing 模块负责营销活动：
- 🎯 活动列表
- 📧 邮件营销
- 📱 推送通知

## 目录结构

```
marketing/
├── MarketingPage.tsx
├── CampaignDetail.tsx
├── components/
│   ├── CampaignCard.tsx
│   └── EmailPreview.tsx
└── hooks/
    └── useMarketing.ts
```

## 类型

```typescript
interface Campaign {
  id: string;
  name: string;
  type: 'email' | 'push' | 'in_app';
  sent: number;
  openRate: number;
  status: 'draft' | 'scheduled' | 'sent';
}
```

**最后更新**: 2026-03-29
