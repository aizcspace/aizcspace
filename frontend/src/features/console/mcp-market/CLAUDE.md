# MCP Market Module - MCP 市场模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

MCP Market 模块负责 MCP Server 的展示和管理：
- 🛠️ MCP Server 列表
- ⭐ 评分评论
- 📦 一键安装

## 目录结构

```
mcp-market/
├── MCPMarketPage.tsx
├── MCPServerDetail.tsx
├── components/
│   ├── ServerCard.tsx
│   └── InstallButton.tsx
└── hooks/
    └── useMCPMarket.ts
```

## 类型

```typescript
interface MCPServer {
  id: string;
  name: string;
  description: string;
  author: string;
  downloads: number;
  rating: number;
  category: string;
  tags: string[];
  manifest: MCPManifest;
}

interface MCPManifest {
  tools: ToolDefinition[];
  resources: ResourceDefinition[];
  prompts: PromptDefinition[];
}
```

## API

```typescript
GET /mcp-servers           # 服务器列表
GET /mcp-servers/:id       # 服务器详情
POST /mcp-servers/:id/install # 安装
```

**最后更新**: 2026-03-29
