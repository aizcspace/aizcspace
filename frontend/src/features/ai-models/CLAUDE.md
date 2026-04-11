# AI Models Module - AI模型管理模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

AI Models 模块负责平台 AI 模型的管理和配置：
- 🤖 模型列表
- ⚙️ 模型配置
- 📊 使用统计

## 目录结构

```
ai-models/
├── AIModelsPage.tsx
├── ModelConfig.tsx
├── components/
│   ├── ModelCard.tsx
│   ├── ConfigForm.tsx
│   └── UsageChart.tsx
└── hooks/
    └── useAIModels.ts
```

## 类型

```typescript
interface AIModel {
  id: string;
  name: string;
  provider: string;
  contextWindow: number;
  pricing: Pricing;
  status: 'active' | 'deprecated';
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
