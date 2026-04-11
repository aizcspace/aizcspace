# AIZC Module - AI Agent 模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

AIZC 模块负责 AI Agent 的配置和管理：
- 🤖 Agent 配置
- 🎯 技能设置
- 📊 使用统计

## 目录结构

```
aizc/
├── AizcSettingsPage.tsx
├── components/
│   ├── AgentConfig.tsx
│   ├── SkillList.tsx
│   └── UsageStats.tsx
└── hooks/
    └── useAizc.ts
```

## 类型

```typescript
interface AizcConfig {
  agentId: string;
  name: string;
  model: string;
  temperature: number;
  maxTokens: number;
  skills: string[];
  systemPrompt?: string;
}
```

## API

```typescript
GET  /aizc/config          # 获取配置
PUT  /aizc/config          # 更新配置
GET  /aizc/skills          # 技能列表
POST /aizc/skills/:id/enable  # 启用技能
POST /aizc/skills/:id/disable # 禁用技能
```

**最后更新**: 2026-03-29
