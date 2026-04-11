---
name: agent-design
description: AI Agent 设计模式和最佳实践
trigger:
  - "Agent"
  - "AI Agent"
  - "代理设计"
  - "智能体"
---

# AI Agent 设计 Skill

## 何时使用

设计 AI Agent 架构、实现 Agent 协调系统、开发 Agent 技能时使用本 Skill。

## Agent 架构模式

### 1. 单 Agent 模式

适用于简单任务场景。

```typescript
// agents/SingleAgent.ts
import { OpenAI } from 'openai';

interface AgentConfig {
  model: string;
  systemPrompt: string;
  tools: Tool[];
  maxIterations: number;
}

export class SingleAgent {
  private client: OpenAI;
  private config: AgentConfig;
  private memory: MemoryStore;

  constructor(config: AgentConfig) {
    this.client = new OpenAI();
    this.config = config;
    this.memory = new MemoryStore();
  }

  async execute(input: string): Promise<string> {
    const messages: Message[] = [
      { role: 'system', content: this.config.systemPrompt },
      ...this.memory.getRecent(),
      { role: 'user', content: input },
    ];

    for (let i = 0; i < this.config.maxIterations; i++) {
      const response = await this.client.chat.completions.create({
        model: this.config.model,
        messages,
        tools: this.config.tools.map(t => t.definition),
      });

      const choice = response.choices[0];

      if (choice.finish_reason === 'tool_calls') {
        const toolCall = choice.message.tool_calls![0];
        const result = await this.executeTool(toolCall);
        messages.push(choice.message);
        messages.push({
          role: 'tool',
          tool_call_id: toolCall.id,
          content: JSON.stringify(result),
        });
      } else {
        this.memory.add({ role: 'assistant', content: choice.message.content! });
        return choice.message.content!;
      }
    }

    throw new Error('Max iterations exceeded');
  }

  private async executeTool(toolCall: ToolCall): Promise<unknown> {
    const tool = this.config.tools.find(t => t.name === toolCall.function.name);
    if (!tool) throw new Error(`Unknown tool: ${toolCall.function.name}`);
    const args = JSON.parse(toolCall.function.arguments);
    return await tool.execute(args);
  }
}
```

### 2. 多 Agent 协作模式

适用于复杂任务场景。

```typescript
// agents/MultiAgentSystem.ts
interface AgentRole {
  name: string;
  description: string;
  capabilities: string[];
  systemPrompt: string;
}

interface Task {
  id: string;
  description: string;
  requiredCapabilities: string[];
  dependencies: string[];
}

export class MultiAgentSystem {
  private agents: Map<string, SingleAgent> = new Map();
  private coordinator: CoordinatorAgent;
  private messageBus: MessageBus;

  constructor() {
    this.messageBus = new MessageBus();
    this.coordinator = new CoordinatorAgent(this.messageBus);
  }

  registerAgent(role: AgentRole): void {
    const agent = new SingleAgent({
      model: 'gpt-4',
      systemPrompt: role.systemPrompt,
      tools: this.getToolsForCapabilities(role.capabilities),
      maxIterations: 10,
    });
    this.agents.set(role.name, agent);
  }

  async executeTask(task: Task): Promise<TaskResult> {
    // 1. 分析任务并分解
    const subtasks = await this.coordinator.decompose(task);

    // 2. 分配任务给合适的 Agent
    const assignments = await this.coordinator.assign(subtasks, this.agents);

    // 3. 并行执行
    const results = await Promise.all(
      assignments.map(async ({ agentName, subtask }) => {
        const agent = this.agents.get(agentName)!;
        const result = await agent.execute(subtask.description);
        return { subtaskId: subtask.id, result };
      })
    );

    // 4. 汇总结果
    return await this.coordinator.synthesize(results);
  }
}
```

### 3. ReAct 模式

推理-行动循环模式。

```typescript
// agents/ReActAgent.ts
interface Thought {
  step: number;
  thought: string;
  action: string;
  actionInput: Record<string, unknown>;
  observation: string;
}

export class ReActAgent {
  private thoughts: Thought[] = [];

  async run(query: string): Promise<string> {
    while (true) {
      // 1. 思考
      const thought = await this.think(query);

      // 2. 决定行动
      const action = await this.decideAction(thought);

      if (action.type === 'finish') {
        return action.answer;
      }

      // 3. 执行行动
      const observation = await this.executeAction(action);

      // 4. 记录
      this.thoughts.push({
        step: this.thoughts.length + 1,
        thought,
        action: action.type,
        actionInput: action.input,
        observation,
      });
    }
  }

  private async think(query: string): Promise<string> {
    const prompt = `
Question: ${query}
${this.formatThoughts()}
Thought:
`;
    return await this.llm.complete(prompt);
  }

  private formatThoughts(): string {
    return this.thoughts
      .map(t => `Thought ${t.step}: ${t.thought}\nAction: ${t.action}\nObservation: ${t.observation}`)
      .join('\n');
  }
}
```

## 工具系统设计

### 工具定义

```typescript
// tools/types.ts
interface ToolDefinition {
  type: 'function';
  function: {
    name: string;
    description: string;
    parameters: {
      type: 'object';
      properties: Record<string, unknown>;
      required: string[];
    };
  };
}

interface Tool {
  name: string;
  definition: ToolDefinition;
  execute: (args: Record<string, unknown>) => Promise<unknown>;
}

// 工具实现示例
export const searchTool: Tool = {
  name: 'search',
  definition: {
    type: 'function',
    function: {
      name: 'search',
      description: 'Search for information',
      parameters: {
        type: 'object',
        properties: {
          query: { type: 'string', description: 'Search query' },
          limit: { type: 'number', description: 'Max results' },
        },
        required: ['query'],
      },
    },
  },
  async execute(args) {
    const { query, limit = 5 } = args;
    return await searchAPI.search(query, limit);
  },
};
```

### 工具注册

```typescript
// tools/ToolRegistry.ts
export class ToolRegistry {
  private tools: Map<string, Tool> = new Map();

  register(tool: Tool): void {
    this.tools.set(tool.name, tool);
  }

  registerMultiple(tools: Tool[]): void {
    tools.forEach(t => this.register(t));
  }

  get(name: string): Tool | undefined {
    return this.tools.get(name);
  }

  getAll(): Tool[] {
    return Array.from(this.tools.values());
  }

  getDefinitions(): ToolDefinition[] {
    return this.getAll().map(t => t.definition);
  }
}

// 初始化
export const toolRegistry = new ToolRegistry();
toolRegistry.registerMultiple([
  searchTool,
  calculatorTool,
  fileReadTool,
  fileWriteTool,
]);
```

## 记忆系统设计

### 短期记忆

```typescript
// memory/ShortTermMemory.ts
export class ShortTermMemory {
  private messages: Message[] = [];
  private maxSize: number;

  constructor(maxSize = 10) {
    this.maxSize = maxSize;
  }

  add(message: Message): void {
    this.messages.push(message);
    if (this.messages.length > this.maxSize) {
      this.messages.shift();
    }
  }

  getRecent(count = 5): Message[] {
    return this.messages.slice(-count);
  }

  getAll(): Message[] {
    return [...this.messages];
  }

  clear(): void {
    this.messages = [];
  }
}
```

### 长期记忆

```typescript
// memory/LongTermMemory.ts
export class LongTermMemory {
  private vectorStore: VectorStore;
  private kvStore: KeyValueStore;

  constructor(vectorStore: VectorStore, kvStore: KeyValueStore) {
    this.vectorStore = vectorStore;
    this.kvStore = kvStore;
  }

  // 存储事实
  async storeFact(fact: string, metadata?: Record<string, unknown>): Promise<void> {
    const embedding = await this.embed(fact);
    await this.vectorStore.upsert({
      id: generateId(),
      text: fact,
      embedding,
      metadata,
    });
  }

  // 检索相关记忆
  async recall(query: string, topK = 5): Promise<Memory[]> {
    const embedding = await this.embed(query);
    return await this.vectorStore.search(embedding, topK);
  }

  // 存储关键信息
  async storeKey(key: string, value: unknown): Promise<void> {
    await this.kvStore.set(key, JSON.stringify(value));
  }

  async retrieveKey(key: string): Promise<unknown | null> {
    const value = await this.kvStore.get(key);
    return value ? JSON.parse(value) : null;
  }

  private async embed(text: string): Promise<number[]> {
    // 调用嵌入模型
    return await embeddingModel.embed(text);
  }
}
```

## Agent 与 GAAS 平台集成

### Hub 集成

```typescript
// integration/HubAgent.ts
export class HubAgent {
  private agent: SingleAgent;
  private skillRegistry: SkillRegistry;
  private memory: LongTermMemory;

  constructor(config: HubConfig) {
    this.skillRegistry = new SkillRegistry();
    this.memory = new LongTermMemory(config.vectorStore, config.kvStore);

    this.agent = new SingleAgent({
      model: config.model,
      systemPrompt: this.buildSystemPrompt(),
      tools: this.buildTools(),
      maxIterations: 20,
    });
  }

  private buildSystemPrompt(): string {
    return `
You are a GAAS Platform AI assistant with access to various skills and tools.
Available skills: ${this.skillRegistry.list().join(', ')}

When helping users:
1. Understand their intent
2. Select appropriate skills
3. Execute with proper context
4. Learn from interactions

Always be helpful, accurate, and efficient.
`;
  }

  private buildTools(): Tool[] {
    return [
      this.createSkillTool(),
      this.createMemoryTool(),
      this.createWorkflowTool(),
    ];
  }

  async handleUserMessage(message: string, context: UserContext): Promise<AgentResponse> {
    // 1. 检索相关记忆
    const memories = await this.memory.recall(message);

    // 2. 构建上下文
    const enrichedMessage = `
User: ${message}
Context: ${JSON.stringify(context)}
Relevant memories: ${memories.map(m => m.text).join('\n')}
`;

    // 3. 执行 Agent
    const response = await this.agent.execute(enrichedMessage);

    // 4. 存储交互
    await this.memory.storeFact(`User asked: ${message}, Agent replied: ${response}`);

    return { text: response, actions: this.parseActions(response) };
  }
}
```

## 最佳实践

1. **Agent 设计**
   - 单一职责原则
   - 明确的工具边界
   - 可解释的思考过程

2. **工具设计**
   - 幂等性
   - 清晰的输入输出
   - 完善的错误处理

3. **记忆管理**
   - 分层存储策略
   - 定期记忆整理
   - 隐私保护

4. **安全性**
   - 工具权限控制
   - 沙箱执行环境
   - 输入验证

## 相关技能

- `/skill mcp-integration` - MCP 协议集成
- `/skill skill-development` - Skill 开发指南
