# Settings Module - 设置模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Settings 模块负责用户和管理后台的设置功能：
- ⚙️ 通用设置
- 🔔 通知设置
- 🔐 安全设置
- 🎨 界面设置

## 目录结构

```
settings/
├── SettingsPage.tsx         # 设置主页
├── GeneralSettings.tsx      # 通用设置
├── NotificationSettings.tsx  # 通知设置
├── SecuritySettings.tsx      # 安全设置
├── AppearanceSettings.tsx    # 外观设置
├── APIKeysSettings.tsx      # API 密钥
└── ProfileSettings.tsx      # 个人资料
```

## 组件说明

### SettingsPage - 设置主页

**功能**：
- 设置分类导航
- 设置面板切换
- 保存/重置

### GeneralSettings - 通用设置

**功能**：
- 语言设置
- 时区设置
- 日期格式
- 快捷键配置

### NotificationSettings - 通知设置

**功能**：
- 邮件通知
- 推送通知
- 站内消息

### SecuritySettings - 安全设置

**功能**：
- 修改密码
- 两步验证
- 登录设备管理

## 类型

```typescript
interface UserSettings {
  language: 'zh-CN' | 'en-US';
  timezone: string;
  notifications: NotificationSettings;
  appearance: AppearanceSettings;
  security: SecuritySettings;
}

interface NotificationSettings {
  email: boolean;
  push: boolean;
  inApp: boolean;
  frequency: 'immediate' | 'daily' | 'weekly';
}
```

## API

```typescript
// /api/users/:id/settings
GET  /settings        # 获取设置
PUT  /settings        # 更新设置
POST /settings/reset  # 重置设置
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
