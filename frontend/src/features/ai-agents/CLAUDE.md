# AI Agents Module - AI代理模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

AI Agents 模块负责 AI Agent 的创建和管理：
- 🤖 Agent 列表
- ⚙️ Agent 配置
- 📊 使用统计

## 目录结构

```
ai-agents/
├── agentsPage.tsx
├── AgentDetail.tsx
├── AgentCreate.tsx
├── components/
│   ├── AgentCard.tsx
│   ├── AgentConfig.tsx
│   └── UsageStats.tsx
└── hooks/
    └── useAgents.ts
```

## 核心类型

```typescript
interface Agent {
  id: string;
  name: string;
  description: string;
  model: string;
  skills: string[];
  status: 'active' | 'paused';
  createdAt: number;
}

interface AgentConfig {
  systemPrompt: string;
  temperature: number;
  maxTokens: number;
  tools: string[];
}
```

## API

```typescript
GET  /agents           # Agent 列表
POST /agents            # 创建 Agent
GET  /agents/:id        # Agent 详情
PUT  /agents/:id         # 更新配置
DELETE /agents/:id       # 删除
POST /agents/:id/invoke  # 调用
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
