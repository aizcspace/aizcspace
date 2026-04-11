---
name: skill-development
description: GAAS Skill 开发规范和指南
trigger:
  - "Skill"
  - "技能开发"
  - "创建 Skill"
  - "Skill 开发"
---

# Skill 开发 Skill

## 何时使用

开发 GAAS 平台 Skill、设计 Skill 架构、实现 Skill 功能时使用本 Skill。

## Skill 概述

Skill 是 GAAS 平台中可复用的能力单元，可以在不同 Agent 和场景中使用。

### Skill 类型

```
Skill Types:
├── System Skill
│   ├── file_operations    # 文件读写
│   ├── http_request       # HTTP 请求
│   ├── database_query     # 数据库查询
│   └── process_control    # 进程控制
├── Domain Skill
│   ├── code_generation    # 代码生成
│   ├── data_analysis      # 数据分析
│   ├── document_process   # 文档处理
│   └── image_process      # 图像处理
├── Integration Skill
│   ├── github_api         # GitHub API
│   ├── slack_notify       # Slack 通知
│   ├── email_send         # 邮件发送
│   └── calendar_sync      # 日历同步
└── Custom Skill
    └── user_defined       # 用户自定义
```

## Skill 结构

### 基础 Skill

```typescript
// skills/types.ts
interface Skill {
  id: string;
  name: string;
  description: string;
  version: string;
  category: SkillCategory;
  author: string;
  inputs: SkillInput[];
  outputs: SkillOutput[];
  config: SkillConfig;
  execute: (context: ExecutionContext) => Promise<SkillResult>;
}

interface SkillInput {
  name: string;
  type: 'string' | 'number' | 'boolean' | 'object' | 'array';
  description: string;
  required: boolean;
  default?: unknown;
}

interface SkillOutput {
  name: string;
  type: 'string' | 'number' | 'boolean' | 'object' | 'array';
  description: string;
}

interface SkillConfig {
  timeout: number;
  retryCount: number;
  environment: Record<string, string>;
}

interface ExecutionContext {
  inputs: Record<string, unknown>;
  config: SkillConfig;
  memory: MemoryStore;
  logger: Logger;
}

interface SkillResult {
  success: boolean;
  outputs: Record<string, unknown>;
  error?: string;
  metadata: {
    executionTime: number;
    retryCount: number;
    logs: LogEntry[];
  };
}
```

### Skill 实现示例

```typescript
// skills/FileReadSkill.ts
export class FileReadSkill implements Skill {
  id = 'file-read';
  name = 'File Read';
  description = 'Read content from a file';
  version = '1.0.0';
  category = SkillCategory.System;
  author = 'gaas-platform';

  inputs: SkillInput[] = [
    {
      name: 'path',
      type: 'string',
      description: 'File path to read',
      required: true,
    },
    {
      name: 'encoding',
      type: 'string',
      description: 'File encoding',
      required: false,
      default: 'utf-8',
    },
  ];

  outputs: SkillOutput[] = [
    {
      name: 'content',
      type: 'string',
      description: 'File content',
    },
    {
      name: 'size',
      type: 'number',
      description: 'File size in bytes',
    },
  ];

  config: SkillConfig = {
    timeout: 5000,
    retryCount: 0,
    environment: {},
  };

  async execute(context: ExecutionContext): Promise<SkillResult> {
    const startTime = Date.now();
    const logs: LogEntry[] = [];

    try {
      const { path, encoding = 'utf-8' } = context.inputs;

      context.logger.info(`Reading file: ${path}`);
      logs.push({ level: 'info', message: `Reading file: ${path}`, timestamp: new Date() });

      const content = await fs.promises.readFile(path as string, encoding as BufferEncoding);
      const stats = await fs.promises.stat(path as string);

      context.logger.info(`File read successfully: ${path}`);
      logs.push({ level: 'info', message: `File read successfully`, timestamp: new Date() });

      return {
        success: true,
        outputs: {
          content: content.toString(),
          size: stats.size,
        },
        metadata: {
          executionTime: Date.now() - startTime,
          retryCount: 0,
          logs,
        },
      };
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Unknown error';
      context.logger.error(`Failed to read file: ${errorMessage}`);
      logs.push({ level: 'error', message: errorMessage, timestamp: new Date() });

      return {
        success: false,
        outputs: {},
        error: errorMessage,
        metadata: {
          executionTime: Date.now() - startTime,
          retryCount: 0,
          logs,
        },
      };
    }
  }
}
```

## Skill Registry

### 注册中心

```typescript
// skills/SkillRegistry.ts
export class SkillRegistry {
  private skills: Map<string, Skill> = new Map();
  private categories: Map<SkillCategory, Set<string>> = new Map();

  register(skill: Skill): void {
    if (this.skills.has(skill.id)) {
      throw new Error(`Skill already registered: ${skill.id}`);
    }

    this.skills.set(skill.id, skill);

    // 按分类索引
    if (!this.categories.has(skill.category)) {
      this.categories.set(skill.category, new Set());
    }
    this.categories.get(skill.category)!.add(skill.id);
  }

  unregister(skillId: string): void {
    const skill = this.skills.get(skillId);
    if (skill) {
      this.categories.get(skill.category)?.delete(skillId);
      this.skills.delete(skillId);
    }
  }

  get(skillId: string): Skill | undefined {
    return this.skills.get(skillId);
  }

  getAll(): Skill[] {
    return Array.from(this.skills.values());
  }

  getByCategory(category: SkillCategory): Skill[] {
    const ids = this.categories.get(category) || new Set();
    return Array.from(ids).map(id => this.skills.get(id)!).filter(Boolean);
  }

  search(query: string): Skill[] {
    const lowerQuery = query.toLowerCase();
    return this.getAll().filter(
      skill =>
        skill.name.toLowerCase().includes(lowerQuery) ||
        skill.description.toLowerCase().includes(lowerQuery)
    );
  }

  validateInputs(skillId: string, inputs: Record<string, unknown>): ValidationResult {
    const skill = this.skills.get(skillId);
    if (!skill) {
      return { valid: false, errors: [`Skill not found: ${skillId}`] };
    }

    const errors: string[] = [];

    for (const input of skill.inputs) {
      if (input.required && !(input.name in inputs)) {
        errors.push(`Required input missing: ${input.name}`);
        continue;
      }

      if (input.name in inputs) {
        const value = inputs[input.name];
        if (!this.validateType(value, input.type)) {
          errors.push(`Invalid type for ${input.name}: expected ${input.type}`);
        }
      }
    }

    return { valid: errors.length === 0, errors };
  }

  private validateType(value: unknown, type: string): boolean {
    switch (type) {
      case 'string':
        return typeof value === 'string';
      case 'number':
        return typeof value === 'number';
      case 'boolean':
        return typeof value === 'boolean';
      case 'object':
        return typeof value === 'object' && value !== null && !Array.isArray(value);
      case 'array':
        return Array.isArray(value);
      default:
        return false;
    }
  }
}
```

## Skill 执行器

### 执行引擎

```typescript
// skills/SkillExecutor.ts
export class SkillExecutor {
  private registry: SkillRegistry;
  private memory: MemoryStore;
  private logger: Logger;

  constructor(registry: SkillRegistry, memory: MemoryStore, logger: Logger) {
    this.registry = registry;
    this.memory = memory;
    this.logger = logger;
  }

  async execute(skillId: string, inputs: Record<string, unknown>): Promise<SkillResult> {
    const skill = this.registry.get(skillId);
    if (!skill) {
      throw new Error(`Skill not found: ${skillId}`);
    }

    // 验证输入
    const validation = this.registry.validateInputs(skillId, inputs);
    if (!validation.valid) {
      return {
        success: false,
        outputs: {},
        error: `Validation failed: ${validation.errors.join(', ')}`,
        metadata: {
          executionTime: 0,
          retryCount: 0,
          logs: [],
        },
      };
    }

    // 填充默认值
    const finalInputs = this.fillDefaults(skill, inputs);

    // 创建执行上下文
    const context: ExecutionContext = {
      inputs: finalInputs,
      config: skill.config,
      memory: this.memory,
      logger: this.logger,
    };

    // 执行 Skill
    return await this.executeWithRetry(skill, context);
  }

  private async executeWithRetry(
    skill: Skill,
    context: ExecutionContext,
    attempt = 0
  ): Promise<SkillResult> {
    try {
      const result = await Promise.race([
        skill.execute(context),
        this.createTimeoutPromise(skill.config.timeout),
      ]);

      // 存储执行结果到记忆
      await this.memory.store(`skill:${skill.id}:last_result`, result);

      return result;
    } catch (error) {
      if (attempt < skill.config.retryCount) {
        this.logger.warn(`Skill ${skill.id} failed, retrying (${attempt + 1}/${skill.config.retryCount})`);
        await this.delay(1000 * (attempt + 1)); // 指数退避
        return this.executeWithRetry(skill, context, attempt + 1);
      }

      throw error;
    }
  }

  private fillDefaults(skill: Skill, inputs: Record<string, unknown>): Record<string, unknown> {
    const result = { ...inputs };
    for (const input of skill.inputs) {
      if (!(input.name in result) && input.default !== undefined) {
        result[input.name] = input.default;
      }
    }
    return result;
  }

  private createTimeoutPromise(timeout: number): Promise<never> {
    return new Promise((_, reject) => {
      setTimeout(() => reject(new Error(`Skill execution timeout after ${timeout}ms`)), timeout);
    });
  }

  private delay(ms: number): Promise<void> {
    return new Promise(resolve => setTimeout(resolve, ms));
  }
}
```

## Skill 组合

### 工作流 Skill

```typescript
// skills/WorkflowSkill.ts
interface WorkflowStep {
  id: string;
  skillId: string;
  inputs: Record<string, string>; // 输入映射
  outputs: Record<string, string>; // 输出映射
  condition?: string; // 执行条件
}

interface Workflow {
  id: string;
  name: string;
  steps: WorkflowStep[];
  connections: Array<{ from: string; to: string }>;
}

export class WorkflowSkill implements Skill {
  id = 'workflow-executor';
  name = 'Workflow Executor';
  description = 'Execute a workflow of multiple skills';
  version = '1.0.0';
  category = SkillCategory.System;
  author = 'gaas-platform';

  inputs: SkillInput[] = [
    {
      name: 'workflowId',
      type: 'string',
      description: 'Workflow ID to execute',
      required: true,
    },
    {
      name: 'initialInputs',
      type: 'object',
      description: 'Initial inputs for the workflow',
      required: false,
      default: {},
    },
  ];

  outputs: SkillOutput[] = [
    {
      name: 'results',
      type: 'object',
      description: 'Results from all steps',
    },
  ];

  config: SkillConfig = {
    timeout: 60000,
    retryCount: 1,
    environment: {},
  };

  constructor(
    private workflowStore: WorkflowStore,
    private executor: SkillExecutor
  ) {}

  async execute(context: ExecutionContext): Promise<SkillResult> {
    const { workflowId, initialInputs = {} } = context.inputs;
    const workflow = await this.workflowStore.get(workflowId as string);

    if (!workflow) {
      return {
        success: false,
        outputs: {},
        error: `Workflow not found: ${workflowId}`,
        metadata: { executionTime: 0, retryCount: 0, logs: [] },
      };
    }

    const results: Record<string, unknown> = { ...initialInputs };
    const executionOrder = this.topologicalSort(workflow);

    for (const stepId of executionOrder) {
      const step = workflow.steps.find(s => s.id === stepId)!;

      // 准备输入
      const stepInputs: Record<string, unknown> = {};
      for (const [inputName, source] of Object.entries(step.inputs)) {
        stepInputs[inputName] = this.resolveValue(source, results);
      }

      // 执行 Skill
      const result = await this.executor.execute(step.skillId, stepInputs);

      if (!result.success) {
        return {
          success: false,
          outputs: results,
          error: `Step ${stepId} failed: ${result.error}`,
          metadata: { executionTime: 0, retryCount: 0, logs: [] },
        };
      }

      // 存储输出
      for (const [outputName, key] of Object.entries(step.outputs)) {
        results[key] = result.outputs[outputName];
      }
    }

    return {
      success: true,
      outputs: { results },
      metadata: { executionTime: 0, retryCount: 0, logs: [] },
    };
  }

  private topologicalSort(workflow: Workflow): string[] {
    // 拓扑排序实现
    const graph = new Map<string, string[]>();
    const inDegree = new Map<string, number>();

    for (const step of workflow.steps) {
      graph.set(step.id, []);
      inDegree.set(step.id, 0);
    }

    for (const conn of workflow.connections) {
      graph.get(conn.from)!.push(conn.to);
      inDegree.set(conn.to, inDegree.get(conn.to)! + 1);
    }

    const queue: string[] = [];
    for (const [id, degree] of inDegree.entries()) {
      if (degree === 0) queue.push(id);
    }

    const result: string[] = [];
    while (queue.length > 0) {
      const id = queue.shift()!;
      result.push(id);

      for (const neighbor of graph.get(id)!) {
        inDegree.set(neighbor, inDegree.get(neighbor)! - 1);
        if (inDegree.get(neighbor) === 0) {
          queue.push(neighbor);
        }
      }
    }

    return result;
  }

  private resolveValue(source: string, results: Record<string, unknown>): unknown {
    if (source.startsWith('${') && source.endsWith('}')) {
      const key = source.slice(2, -1);
      return results[key];
    }
    return source;
  }
}
```

## 最佳实践

1. **Skill 设计**
   - 单一职责
   - 明确的输入输出
   - 完善的错误处理

2. **命名规范**
   - ID: kebab-case
   - 名称: 英文，清晰描述功能
   - 分类: 选择合适的分类

3. **版本管理**
   - 遵循 SemVer
   - 向后兼容
   - 清晰的变更日志

4. **文档**
   - 详细的描述
   - 输入输出示例
   - 使用场景

## 相关技能

- `/skill agent-design` - Agent 设计模式
- `/skill mcp-integration` - MCP 协议集成
