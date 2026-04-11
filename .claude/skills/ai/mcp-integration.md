---
name: mcp-integration
description: MCP (Model Context Protocol) 协议集成指南
trigger:
  - "MCP"
  - "Model Context Protocol"
  - "MCP Server"
  - "MCP Client"
---

# MCP 集成 Skill

## 何时使用

集成 MCP Server、开发 MCP Client、实现跨系统 Agent 通信时使用本 Skill。

## MCP 概述

MCP (Model Context Protocol) 是 Anthropic 提出的开放协议，用于标准化 AI 模型与外部系统的交互。

### 核心概念

```
MCP Architecture:
├── MCP Server
│   ├── Resources (资源)
│   ├── Tools (工具)
│   └── Prompts (提示模板)
├── MCP Client
│   ├── Connection (连接管理)
│   ├── Discovery (能力发现)
│   └── Invocation (调用执行)
└── Transport (传输层)
    ├── stdio
    ├── HTTP/SSE
    └── WebSocket
```

## MCP Server 开发

### 基础 Server

```typescript
// mcp/server.ts
import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import {
  CallToolRequestSchema,
  ListResourcesRequestSchema,
  ListToolsRequestSchema,
  ReadResourceRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';

export class GASMCPServer {
  private server: Server;
  private resources: Map<string, Resource> = new Map();
  private tools: Map<string, Tool> = new Map();

  constructor() {
    this.server = new Server(
      {
        name: 'gaas-mcp-server',
        version: '1.0.0',
      },
      {
        capabilities: {
          resources: {},
          tools: {},
        },
      }
    );

    this.setupHandlers();
  }

  private setupHandlers(): void {
    // 资源列表
    this.server.setRequestHandler(ListResourcesRequestSchema, async () => {
      return {
        resources: Array.from(this.resources.values()).map(r => ({
          uri: r.uri,
          name: r.name,
          mimeType: r.mimeType,
          description: r.description,
        })),
      };
    });

    // 读取资源
    this.server.setRequestHandler(ReadResourceRequestSchema, async (request) => {
      const resource = this.resources.get(request.params.uri);
      if (!resource) {
        throw new Error(`Resource not found: ${request.params.uri}`);
      }
      return await resource.read();
    });

    // 工具列表
    this.server.setRequestHandler(ListToolsRequestSchema, async () => {
      return {
        tools: Array.from(this.tools.values()).map(t => t.definition),
      };
    });

    // 调用工具
    this.server.setRequestHandler(CallToolRequestSchema, async (request) => {
      const tool = this.tools.get(request.params.name);
      if (!tool) {
        throw new Error(`Tool not found: ${request.params.name}`);
      }
      return await tool.execute(request.params.arguments);
    });
  }

  registerResource(resource: Resource): void {
    this.resources.set(resource.uri, resource);
  }

  registerTool(tool: Tool): void {
    this.tools.set(tool.name, tool);
  }

  async start(): Promise<void> {
    const transport = new StdioServerTransport();
    await this.server.connect(transport);
    console.error('GAAS MCP Server running on stdio');
  }
}
```

### 资源定义

```typescript
// mcp/resources/types.ts
interface Resource {
  uri: string;
  name: string;
  mimeType: string;
  description?: string;
  read: () => Promise<ResourceContents>;
}

interface ResourceContents {
  uri: string;
  mimeType: string;
  text?: string;
  blob?: string;
}

// 知识库资源
export class KnowledgeResource implements Resource {
  uri = 'gaas://knowledge/{id}';
  name = 'GAAS Knowledge Base';
  mimeType = 'application/json';
  description = 'Access GAAS platform knowledge base entries';

  constructor(private knowledgeService: KnowledgeService) {}

  async read(): Promise<ResourceContents> {
    const entries = await this.knowledgeService.getAll();
    return {
      uri: this.uri,
      mimeType: 'application/json',
      text: JSON.stringify(entries),
    };
  }
}

// 用户配置资源
export class UserConfigResource implements Resource {
  uri = 'gaas://config/user';
  name = 'User Configuration';
  mimeType = 'application/json';
  description = 'Current user configuration and preferences';

  constructor(private configService: ConfigService) {}

  async read(): Promise<ResourceContents> {
    const config = await this.configService.getUserConfig();
    return {
      uri: this.uri,
      mimeType: 'application/json',
      text: JSON.stringify(config),
    };
  }
}
```

### 工具定义

```typescript
// mcp/tools/types.ts
interface Tool {
  name: string;
  definition: ToolDefinition;
  execute: (args: Record<string, unknown>) => Promise<ToolResult>;
}

interface ToolDefinition {
  name: string;
  description: string;
  inputSchema: {
    type: 'object';
    properties: Record<string, unknown>;
    required?: string[];
  };
}

interface ToolResult {
  content: Array<{
    type: 'text' | 'image' | 'resource';
    text?: string;
    data?: string;
    mimeType?: string;
    resource?: ResourceContents;
  }>;
  isError?: boolean;
}

// 搜索工具
export class SearchTool implements Tool {
  name = 'gaas_search';
  definition: ToolDefinition = {
    name: 'gaas_search',
    description: 'Search across GAAS platform resources',
    inputSchema: {
      type: 'object',
      properties: {
        query: {
          type: 'string',
          description: 'Search query',
        },
        type: {
          type: 'string',
          enum: ['model', 'skill', 'api', 'talent'],
          description: 'Resource type to search',
        },
        limit: {
          type: 'number',
          description: 'Maximum results',
          default: 10,
        },
      },
      required: ['query'],
    },
  };

  constructor(private searchService: SearchService) {}

  async execute(args: Record<string, unknown>): Promise<ToolResult> {
    const { query, type, limit = 10 } = args;
    const results = await this.searchService.search({
      query: query as string,
      type: type as string,
      limit: limit as number,
    });

    return {
      content: [
        {
          type: 'text',
          text: JSON.stringify(results, null, 2),
        },
      ],
    };
  }
}

// 执行工作流工具
export class ExecuteWorkflowTool implements Tool {
  name = 'gaas_execute_workflow';
  definition: ToolDefinition = {
    name: 'gaas_execute_workflow',
    description: 'Execute a GAAS workflow',
    inputSchema: {
      type: 'object',
      properties: {
        workflowId: {
          type: 'string',
          description: 'Workflow ID to execute',
        },
        inputs: {
          type: 'object',
          description: 'Workflow inputs',
        },
      },
      required: ['workflowId'],
    },
  };

  constructor(private workflowService: WorkflowService) {}

  async execute(args: Record<string, unknown>): Promise<ToolResult> {
    const { workflowId, inputs = {} } = args;
    const result = await this.workflowService.execute({
      workflowId: workflowId as string,
      inputs: inputs as Record<string, unknown>,
    });

    return {
      content: [
        {
          type: 'text',
          text: `Workflow executed successfully. Result: ${JSON.stringify(result)}`,
        },
      ],
    };
  }
}
```

## MCP Client 开发

### 基础 Client

```typescript
// mcp/client.ts
import { Client } from '@modelcontextprotocol/sdk/client/index.js';
import { StdioClientTransport } from '@modelcontextprotocol/sdk/client/stdio.js';
import { StreamableHTTPClientTransport } from '@modelcontextprotocol/sdk/client/streamableHttp.js';

export class GAASMCPClient {
  private client: Client;
  private transport: StdioClientTransport | StreamableHTTPClientTransport;

  constructor(config: ClientConfig) {
    this.client = new Client(
      {
        name: 'gaas-mcp-client',
        version: '1.0.0',
      },
      {
        capabilities: {},
      }
    );

    if (config.transport === 'stdio') {
      this.transport = new StdioClientTransport({
        command: config.command,
        args: config.args,
      });
    } else {
      this.transport = new StreamableHTTPClientTransport(
        new URL(config.url!)
      );
    }
  }

  async connect(): Promise<void> {
    await this.client.connect(this.transport);
  }

  async listResources(): Promise<Resource[]> {
    return await this.client.listResources();
  }

  async readResource(uri: string): Promise<ResourceContents> {
    return await this.client.readResource({ uri });
  }

  async listTools(): Promise<ToolDefinition[]> {
    return await this.client.listTools();
  }

  async callTool(name: string, args: Record<string, unknown>): Promise<ToolResult> {
    return await this.client.callTool({
      name,
      arguments: args,
    });
  }

  async disconnect(): Promise<void> {
    await this.client.close();
  }
}
```

### 多 Server 管理

```typescript
// mcp/client-manager.ts
export class MCPClientManager {
  private clients: Map<string, GAASMCPClient> = new Map();
  private toolMappings: Map<string, string> = new Map(); // toolName -> serverName

  async addServer(name: string, config: ClientConfig): Promise<void> {
    const client = new GAASMCPClient(config);
    await client.connect();

    // 发现工具并建立映射
    const tools = await client.listTools();
    for (const tool of tools) {
      this.toolMappings.set(tool.name, name);
    }

    this.clients.set(name, client);
  }

  async callTool(
    toolName: string,
    args: Record<string, unknown>
  ): Promise<ToolResult> {
    const serverName = this.toolMappings.get(toolName);
    if (!serverName) {
      throw new Error(`Tool not found: ${toolName}`);
    }

    const client = this.clients.get(serverName);
    if (!client) {
      throw new Error(`Server not connected: ${serverName}`);
    }

    return await client.callTool(toolName, args);
  }

  async getAllTools(): Promise<ToolDefinition[]> {
    const allTools: ToolDefinition[] = [];
    for (const client of this.clients.values()) {
      const tools = await client.listTools();
      allTools.push(...tools);
    }
    return allTools;
  }

  async disconnectAll(): Promise<void> {
    for (const client of this.clients.values()) {
      await client.disconnect();
    }
    this.clients.clear();
    this.toolMappings.clear();
  }
}
```

## GAAS 平台 MCP 集成

### Hub MCP Server

```typescript
// hub/mcp-server.ts
export class HubMCPServer extends GASMCPServer {
  constructor(private hub: HubService) {
    super();
    this.registerHubResources();
    this.registerHubTools();
  }

  private registerHubResources(): void {
    // 技能库资源
    this.registerResource({
      uri: 'gaas://hub/skills',
      name: 'Hub Skills',
      mimeType: 'application/json',
      description: 'All available skills in Hub',
      read: async () => {
        const skills = await this.hub.getSkills();
        return {
          uri: 'gaas://hub/skills',
          mimeType: 'application/json',
          text: JSON.stringify(skills),
        };
      },
    });

    // 记忆库资源
    this.registerResource({
      uri: 'gaas://hub/memories',
      name: 'Hub Memories',
      mimeType: 'application/json',
      description: 'User memories in Hub',
      read: async () => {
        const memories = await this.hub.getMemories();
        return {
          uri: 'gaas://hub/memories',
          mimeType: 'application/json',
          text: JSON.stringify(memories),
        };
      },
    });
  }

  private registerHubTools(): void {
    // 执行技能
    this.registerTool({
      name: 'hub_execute_skill',
      definition: {
        name: 'hub_execute_skill',
        description: 'Execute a skill from Hub',
        inputSchema: {
          type: 'object',
          properties: {
            skillId: { type: 'string' },
            inputs: { type: 'object' },
          },
          required: ['skillId'],
        },
      },
      execute: async (args) => {
        const result = await this.hub.executeSkill(
          args.skillId as string,
          args.inputs as Record<string, unknown>
        );
        return {
          content: [{ type: 'text', text: JSON.stringify(result) }],
        };
      },
    });

    // 存储记忆
    this.registerTool({
      name: 'hub_store_memory',
      definition: {
        name: 'hub_store_memory',
        description: 'Store a memory in Hub',
        inputSchema: {
          type: 'object',
          properties: {
            content: { type: 'string' },
            type: { type: 'string', enum: ['fact', 'preference', 'context'] },
            tags: { type: 'array', items: { type: 'string' } },
          },
          required: ['content'],
        },
      },
      execute: async (args) => {
        await this.hub.storeMemory({
          content: args.content as string,
          type: (args.type as string) || 'fact',
          tags: (args.tags as string[]) || [],
        });
        return {
          content: [{ type: 'text', text: 'Memory stored successfully' }],
        };
      },
    });
  }
}
```

### 与 Agent 集成

```typescript
// agent/mcp-adapter.ts
export class MCPAgentAdapter {
  private mcpManager: MCPClientManager;

  constructor() {
    this.mcpManager = new MCPClientManager();
  }

  async initialize(): Promise<void> {
    // 连接到 GAAS Hub MCP Server
    await this.mcpManager.addServer('hub', {
      transport: 'http',
      url: process.env.HUB_MCP_URL || 'http://localhost:8080/mcp',
    });

    // 可以添加更多 MCP Servers
    // await this.mcpManager.addServer('external', {...});
  }

  async getToolsForAgent(): Promise<Tool[]> {
    const mcpTools = await this.mcpManager.getAllTools();

    return mcpTools.map((mcpTool) => ({
      name: mcpTool.name,
      definition: {
        type: 'function',
        function: {
          name: mcpTool.name,
          description: mcpTool.description,
          parameters: mcpTool.inputSchema,
        },
      },
      execute: async (args: Record<string, unknown>) => {
        const result = await this.mcpManager.callTool(mcpTool.name, args);
        return this.convertResult(result);
      },
    }));
  }

  private convertResult(mcpResult: ToolResult): unknown {
    if (mcpResult.isError) {
      throw new Error(mcpResult.content[0]?.text || 'Tool execution failed');
    }
    const textContent = mcpResult.content.find((c) => c.type === 'text');
    return textContent?.text || '';
  }
}
```

## 最佳实践

1. **Server 设计**
   - 清晰的资源 URI 命名
   - 完整的工具描述
   - 适当的错误处理

2. **Client 使用**
   - 连接池管理
   - 超时控制
   - 优雅降级

3. **安全性**
   - 认证授权
   - 输入验证
   - 权限控制

4. **性能优化**
   - 资源缓存
   - 批量操作
   - 异步处理

## 相关技能

- `/skill agent-design` - Agent 设计模式
- `/skill skill-development` - Skill 开发指南
