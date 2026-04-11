# Personal Module - 个人中心模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Personal 模块负责个人中心：
- 👤 个人信息
- ⚙️ 偏好设置
- 📊 使用统计

## 目录结构

```
personal/
├── PersonalPage.tsx
├── ProfileEdit.tsx
├── components/
│   ├── ProfileCard.tsx
│   ├── ActivityChart.tsx
│   └── PreferencesForm.tsx
└── hooks/
    └── usePersonal.ts
```

## 类型

```typescript
interface UserProfile {
  id: string;
  username: string;
  email: string;
  avatar?: string;
  bio?: string;
  preferences: Preferences;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
