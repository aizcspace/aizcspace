# MCP Module - MCP协议模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

MCP 模块负责 Model Context Protocol 协议：
- 🔌 MCP Server 连接
- 🛠️ 工具调用
- 📦 资源管理

## 目录结构

```
mcp/
├── MCPPage.tsx
├── ServerList.tsx
├── components/
│   ├── ServerCard.tsx
│   └── ToolCall.tsx
└── hooks/
    └── useMCP.ts
```

## 类型

```typescript
interface MCPServer {
  id: string;
  name: string;
  status: 'connected' | 'disconnected';
  tools: Tool[];
}

interface Tool {
  name: string;
  description: string;
  inputSchema: JSONSchema;
}
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
