# 类型定义设计文档

## 目录职责

存放 AIZC 模块的所有 TypeScript 类型定义，包括 API 请求/响应类型、组件 Props 类型、状态管理类型等。

## 文件结构

```
types/
├── index.ts           # 统一导出所有类型
├── chat.ts            # 对话相关类型
├── agent.ts           # Agent 相关类型
├── task.ts            # 任务相关类型
├── workflow.ts        # 工作流相关类型
├── knowledge.ts       # 知识库相关类型
├── skill.ts           # 技能相关类型
├── code.ts            # 代码搜索相关类型
├── kg.ts              # 知识图谱相关类型
├── tool.ts            # 工具执行相关类型
├── common.ts          # 通用类型
└── api.ts             # API 通用类型
```

---

## 类型设计规范

### 1. 命名规范

| 类型类别 | 命名格式 | 示例 |
|----------|----------|------|
| 请求类型 | `XxxRequest` | `ChatRequest`, `CreateAgentRequest` |
| 响应类型 | `XxxResponse` | `ChatResponse`, `AgentListResponse` |
| 列表项 | `Xxx` 或 `XxxItem` | `Task`, `WorkflowItem` |
| 详情类型 | `XxxDetail` | `AgentDetail`, `TaskDetail` |
| 查询参数 | `XxxQuery` 或 `XxxParams` | `TaskQuery`, `SearchParams` |
| 状态类型 | `XxxStatus` | `TaskStatus`, `AgentStatus` |
| 配置类型 | `XxxConfig` | `ChatConfig`, `AgentConfig` |
| 选项类型 | `XxxOptions` | `ChatOptions`, `SearchOptions` |

### 2. 导出规范

```typescript
// index.ts 设计草案

// API 类型
export * from './api';

// 业务类型
export * from './chat';
export * from './agent';
export * from './task';
export * from './workflow';
export * from './knowledge';
export * from './skill';
export * from './code';
export * from './kg';
export * from './tool';

// 通用类型
export * from './common';
```

### 3. 组织原则

- 一个业务领域一个文件
- 相关类型放在一起
- 避免循环依赖
- 优先使用接口 (interface) 而非类型别名 (type)

---

## 详细类型设计

### API 通用类型 (api.ts)

```typescript
// API 响应包装
export interface ApiResponse<T = any> {
  data: T;
  message?: string;
  code: number;
  timestamp: number;
}

// API 错误响应
export interface ApiError {
  code: string;
  message: string;
  details?: any;
  status: number;
}

// 分页请求
export interface PaginationQuery {
  page?: number;
  limit?: number;
  offset?: number;
}

// 分页响应
export interface PaginationResponse<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
  hasMore: boolean;
}

// 排序
export interface SortQuery {
  field: string;
  order: 'asc' | 'desc';
}
```

### 对话类型 (chat.ts)

```typescript
// 消息角色
export type MessageRole = 'user' | 'assistant' | 'system';

// 聊天消息
export interface ChatMessage {
  id?: string;
  role: MessageRole;
  text: string;
  timestamp?: string;
  metadata?: MessageMetadata;
}

// 消息元数据
export interface MessageMetadata {
  model?: string;
  tokens?: number;
  latency?: number;
}

// 工具调用
export interface ToolCall {
  id: string;
  name: string;
  arguments: Record<string, any>;
  result?: any;
  error?: string;
  executionTime?: number;
}

// Token 使用情况
export interface TokenUsage {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
}

// 聊天请求
export interface ChatRequest {
  message: string;
  session_id?: string;
  use_rag?: boolean;
  use_hybrid?: boolean;
  auto_call_tools?: boolean;
  model?: string;
  temperature?: number;
  max_tokens?: number;
  semantic_weight?: number;
  full_text_weight?: number;
  full_text_limit?: number;
  rrf_k?: number;
}

// 聊天响应
export interface ChatResponse {
  message: string;
  session_id: string;
  tool_calls?: ToolCall[];
  usage?: TokenUsage;
  references?: Reference[];
}

// 引用来源
export interface Reference {
  source: string;
  content: string;
  score: number;
}

// 聊天会话
export interface ChatSession {
  id: string;
  title: string;
  message_count: number;
  created_at: string;
  updated_at: string;
}

// 聊天配置
export interface ChatConfig {
  defaultModel: string;
  temperature: number;
  maxTokens: number;
  enableRag: boolean;
  enableHybrid: boolean;
  enableAutoTools: boolean;
}

// 聊天选项
export interface ChatOptions {
  useRag: boolean;
  useHybrid: boolean;
  autoCallTools: boolean;
  model?: string;
  temperature?: number;
}
```

### Agent 类型 (agent.ts)

```typescript
// Agent 状态
export type AgentStatus =
  | 'idle'
  | 'running'
  | 'paused'
  | 'stopped'
  | 'error';

// Agent 角色
export type AgentRole =
  | 'code'
  | 'debug'
  | 'review'
  | 'orchestrator'
  | 'ask';

// Agent
export interface Agent {
  id: string;
  name: string;
  role: AgentRole;
  status: AgentStatus;
  runtime_id: string;
  url?: string;
  created_at: string;
  updated_at: string;
}

// Agent 详情
export interface AgentDetail extends Agent {
  config: AgentConfig;
  stats: AgentStats;
  logs: AgentLog[];
}

// Agent 配置
export interface AgentConfig {
  model: string;
  temperature: number;
  max_iterations: number;
  permissions: AgentPermissions;
}

// Agent 权限
export interface AgentPermissions {
  read: boolean;
  write: boolean;
  execute: boolean;
  web_search: boolean;
}

// Agent 统计
export interface AgentStats {
  tasks_completed: number;
  tasks_failed: number;
  avg_execution_time: number;
  last_active: string;
}

// Agent 日志
export interface AgentLog {
  timestamp: string;
  level: 'info' | 'warn' | 'error';
  message: string;
}

// 创建 Agent 请求
export interface CreateAgentRequest {
  name: string;
  role: AgentRole;
  workspace_id?: string;
  config?: Partial<AgentConfig>;
}

// Agent 列表查询
export interface AgentQuery extends PaginationQuery {
  status?: AgentStatus;
  role?: AgentRole;
  search?: string;
}
```

### 任务类型 (task.ts)

```typescript
// 任务状态
export type TaskStatus =
  | 'pending'
  | 'running'
  | 'completed'
  | 'failed'
  | 'cancelled'
  | 'paused';

// 任务类型
export type TaskType =
  | 'code_generation'
  | 'code_analysis'
  | 'knowledge_ingest'
  | 'kg_build'
  | 'workflow_run'
  | 'agent_task';

// 任务优先级
export type TaskPriority = 'low' | 'normal' | 'high' | 'urgent';

// 任务
export interface Task {
  id: string;
  name: string;
  type: TaskType;
  status: TaskStatus;
  priority: TaskPriority;
  progress?: number;
  message?: string;
  created_at: string;
  updated_at: string;
  started_at?: string;
  completed_at?: string;
  agent_id?: string;
}

// 任务详情
export interface TaskDetail extends Task {
  payload: any;
  result?: any;
  error?: TaskError;
  logs: TaskLog[];
  subtasks?: Task[];
}

// 任务错误
export interface TaskError {
  code: string;
  message: string;
  stack?: string;
}

// 任务日志
export interface TaskLog {
  timestamp: string;
  level: 'debug' | 'info' | 'warn' | 'error';
  message: string;
  metadata?: any;
}

// 系统状态
export interface SystemStatus {
  status: 'online' | 'offline' | 'degraded';
  version: string;
  uptime: number;
  background_tasks: Task[];
  current_task?: Task;
  resources: ResourceUsage;
}

// 资源使用
export interface ResourceUsage {
  cpu_percent: number;
  memory_percent: number;
  disk_percent: number;
}

// 添加任务请求
export interface EnqueueTaskRequest {
  task_type: TaskType;
  name: string;
  payload: any;
  priority?: TaskPriority;
}

// 任务查询
export interface TaskQuery extends PaginationQuery {
  status?: TaskStatus;
  type?: TaskType;
  agent_id?: string;
}
```

### 工作流类型 (workflow.ts)

```typescript
// 工作流
export interface Workflow {
  name: string;
  description: string;
  version: string;
  author?: string;
  tags?: string[];
}

// 工作流详情
export interface WorkflowDetail extends Workflow {
  definition: WorkflowDefinition;
  parameters: WorkflowParameter[];
  metadata: WorkflowMetadata;
}

// 工作流定义
export interface WorkflowDefinition {
  nodes: WorkflowNode[];
  edges: WorkflowEdge[];
}

// 工作流节点
export interface WorkflowNode {
  id: string;
  type: string;
  name: string;
  config: Record<string, any>;
  position?: { x: number; y: number };
}

// 工作流边
export interface WorkflowEdge {
  id: string;
  source: string;
  target: string;
  condition?: string;
}

// 工作流参数
export interface WorkflowParameter {
  name: string;
  type: string;
  required: boolean;
  default?: any;
  description?: string;
}

// 工作流元数据
export interface WorkflowMetadata {
  created_at: string;
  updated_at: string;
  run_count: number;
  last_run?: string;
}

// 工作流执行
export interface WorkflowRun {
  id: string;
  workflow_name: string;
  status: WorkflowRunStatus;
  input: any;
  output?: any;
  started_at: string;
  completed_at?: string;
}

// 工作流执行状态
export type WorkflowRunStatus =
  | 'pending'
  | 'running'
  | 'completed'
  | 'failed'
  | 'cancelled';

// 执行工作流请求
export interface RunWorkflowRequest {
  name: string;
  input_data: any;
  async?: boolean;
}

// 工作流查询
export interface WorkflowQuery extends PaginationQuery {
  tag?: string;
  author?: string;
}
```

### 知识库类型 (knowledge.ts)

```typescript
// 文档
export interface Document {
  id: string;
  title: string;
  content: string;
  collection?: string;
  metadata: DocumentMetadata;
  created_at: string;
  updated_at: string;
}

// 文档元数据
export interface DocumentMetadata {
  source: string;
  author?: string;
  language?: string;
  tags?: string[];
  word_count?: number;
}

// 集合
export interface Collection {
  name: string;
  description?: string;
  document_count: number;
  created_at: string;
}

// 搜索结果
export interface SearchResult {
  document: Document;
  score: number;
  highlights?: string[];
}

// 知识库搜索请求
export interface SearchKBRequest {
  query: string;
  collection?: string;
  limit?: number;
  filters?: Record<string, any>;
}

// 知识库搜索响应
export interface SearchKBResponse {
  results: SearchResult[];
  total: number;
  query_time: number;
}

// 摄取请求
export interface IngestKBRequest {
  path: string;
  collection?: string;
  metadata?: Partial<DocumentMetadata>;
}

// 摄取响应
export interface IngestKBResponse {
  document_id: string;
  status: 'success' | 'failed' | 'processing';
  message?: string;
}

// 知识库统计
export interface KBStats {
  total_documents: number;
  total_collections: number;
  storage_size: number;
  last_ingest?: string;
}
```

### 技能类型 (skill.ts)

```typescript
// 技能
export interface Skill {
  id: string;
  name: string;
  description: string;
  version: string;
  author: string;
  tags: string[];
  icon?: string;
  installed: boolean;
  enabled: boolean;
}

// 技能详情
export interface SkillDetail extends Skill {
  readme: string;
  config_schema: SkillConfigSchema;
  default_config: SkillConfig;
  permissions: string[];
  dependencies: string[];
}

// 技能配置
export interface SkillConfig {
  [key: string]: any;
}

// 技能配置 Schema
export interface SkillConfigSchema {
  type: 'object';
  properties: Record<string, ConfigProperty>;
  required?: string[];
}

// 配置属性
export interface ConfigProperty {
  type: string;
  title: string;
  description?: string;
  default?: any;
}

// 安装技能请求
export interface InstallSkillRequest {
  source: string;  // npm package, git url, or local path
  version?: string;
}

// 配置技能请求
export interface ConfigureSkillRequest {
  config: SkillConfig;
}

// 技能查询
export interface SkillQuery extends PaginationQuery {
  installed?: boolean;
  tag?: string;
  search?: string;
}
```

### 代码搜索类型 (code.ts)

```typescript
// 代码搜索请求
export interface CodeSearchRequest {
  query: string;
  path?: string;
  language?: string;
  limit?: number;
}

// 代码搜索响应
export interface CodeSearchResponse {
  results: CodeResult[];
  total: number;
  query_time: number;
}

// 代码结果
export interface CodeResult {
  path: string;
  line: number;
  column: number;
  content: string;
  language: string;
  score: number;
}

// 语义搜索请求
export interface SemanticSearchRequest {
  query: string;
  language?: string;
  limit?: number;
  threshold?: number;
}

// 符号
export interface Symbol {
  name: string;
  type: 'class' | 'function' | 'variable' | 'interface' | 'type';
  path: string;
  line: number;
  column: number;
  language: string;
}
```

### 知识图谱类型 (kg.ts)

```typescript
// 实体类型
export type EntityType =
  | 'class'
  | 'function'
  | 'module'
  | 'variable'
  | 'interface';

// 实体
export interface Entity {
  id: string;
  name: string;
  type: EntityType;
  properties: Record<string, any>;
}

// 实体详情
export interface EntityDetail extends Entity {
  definition?: string;
  documentation?: string;
  relationships: Relationship[];
}

// 关系
export interface Relationship {
  id: string;
  source: string;
  target: string;
  type: string;
  properties?: Record<string, any>;
}

// 关系类型
export type RelationshipType =
  | 'calls'
  | 'imports'
  | 'extends'
  | 'implements'
  | 'contains';

// 知识图谱查询
export interface KGQueryRequest {
  query: string;
  limit?: number;
  entity_types?: EntityType[];
}

// 知识图谱查询响应
export interface KGQueryResponse {
  entities: Entity[];
  relationships: Relationship[];
  query_time: number;
}

// 知识图谱统计
export interface KGStats {
  entity_count: number;
  relationship_count: number;
  entity_types: Record<EntityType, number>;
  last_updated?: string;
}
```

### 工具类型 (tool.ts)

```typescript
// 工具
export interface Tool {
  name: string;
  description: string;
  parameters: ToolParameter[];
}

// 工具参数
export interface ToolParameter {
  name: string;
  type: string;
  description: string;
  required: boolean;
  default?: any;
}

// 读取文件请求
export interface ReadFileRequest {
  path: string;
  offset?: number;
  limit?: number;
}

// 读取文件响应
export interface ReadFileResponse {
  path: string;
  content: string;
  size: number;
  encoding: string;
}

// 写入文件请求
export interface WriteFileRequest {
  path: string;
  content: string;
  create_dirs?: boolean;
}

// 列出文件请求
export interface ListFilesRequest {
  directory?: string;
  pattern?: string;
  recursive?: boolean;
}

// 列出文件响应
export interface ListFilesResponse {
  path: string;
  files: FileInfo[];
}

// 文件信息
export interface FileInfo {
  name: string;
  path: string;
  type: 'file' | 'directory';
  size?: number;
  modified_at?: string;
}

// 执行命令请求
export interface RunCommandRequest {
  command: string;
  timeout?: number;
  cwd?: string;
}

// 执行命令响应
export interface RunCommandResponse {
  stdout: string;
  stderr: string;
  exit_code: number;
  execution_time: number;
}

// Grep 搜索请求
export interface GrepRequest {
  pattern: string;
  path?: string;
  include?: string[];
  exclude?: string[];
}

// Grep 搜索响应
export interface GrepResponse {
  matches: GrepMatch[];
}

// Grep 匹配
export interface GrepMatch {
  path: string;
  line: number;
  column: number;
  content: string;
}
```

### 通用类型 (common.ts)

```typescript
// 可选项
export interface Option<T = string> {
  label: string;
  value: T;
  disabled?: boolean;
}

// 树节点
export interface TreeNode<T = any> {
  id: string;
  label: string;
  children?: TreeNode<T>[];
  data?: T;
  expanded?: boolean;
  selected?: boolean;
  disabled?: boolean;
}

// 下拉选项
export interface SelectOption {
  value: string;
  label: string;
  description?: string;
}

// 标签
export interface Tag {
  id: string;
  name: string;
  color?: string;
}

// 文件上传
export interface UploadFile {
  name: string;
  size: number;
  type: string;
  url?: string;
}

// 时间范围
export interface TimeRange {
  start: string;
  end: string;
}

// 键值对
export interface KeyValue {
  key: string;
  value: string;
}
```

---

## 类型使用示例

### 在组件中使用

```typescript
import type { ChatMessage, ChatRequest } from '../types';

interface ChatBoxProps {
  messages: ChatMessage[];
  onSend: (request: ChatRequest) => void;
}
```

### 在 API 中使用

```typescript
import type { ApiResponse, ChatResponse } from '../types';

async function sendMessage(
  request: ChatRequest
): Promise<ApiResponse<ChatResponse>> {
  // ...
}
```

### 在 Store 中使用

```typescript
import type { Task, TaskStatus } from '../types';

interface TaskState {
  tasks: Task[];
  statusFilter: TaskStatus | null;
}
```

---

## 注意事项

1. **接口优于类型别名**: 优先使用 `interface` 而非 `type`
2. **可选属性**: 使用 `?` 标记可选属性
3. **只读属性**: 使用 `readonly` 标记不可变属性
4. **文档注释**: 为复杂类型添加 JSDoc 注释
5. **避免 any**: 尽量避免使用 `any` 类型
6. **联合类型**: 使用联合类型定义枚举值
7. **泛型**: 合理使用泛型提高复用性

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
