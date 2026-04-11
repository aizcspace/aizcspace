# AIZC Feature Module

## 模块概述

AIZC (AI Innovation Hub CLI) 是 GAAS Platform 的核心 AI 功能模块，提供对话式编程、智能代码生成、知识库管理、工作流编排等功能。

本模块采用**三端统一架构**设计，代码同时支持 Web、Edge-Host (ARM)、Desktop 三种部署形态。

## 参考文档

- [三端架构设计](/home/anzhe/gaas-platform/.claude/CLAUDE.md)
- [旧版前端架构分析](/home/anzhe/gaas-platform/references/FRONTEND_ARCHITECTURE_COMPARISON.md)
- [旧版源码](/home/anzhe/aizc/aizc/aizc/web-react/)

---

## 技术栈

- **框架**: React 19 + TypeScript 5.8
- **构建工具**: Vite 7
- **状态管理**: Zustand (多 Store 设计)
- **样式**: Tailwind CSS 3.4 + shadcn/ui
- **路由**: React Router 7
- **HTTP**: 原生 fetch (统一 API Client)

---

## 目录结构

```
features/aizc/
├── api/                    # API 客户端和服务
│   ├── client.ts          # 核心 API Client (三端统一)
│   ├── chatService.ts     # 对话服务
│   ├── agentService.ts    # Agent 服务
│   ├── taskService.ts     # 任务服务
│   ├── workflowService.ts # 工作流服务
│   ├── knowledgeService.ts# 知识库服务
│   ├── skillService.ts    # 技能服务
│   └── websocketService.ts# WebSocket 服务
│
├── components/            # AIZC 专用组件
│   ├── layout/            # 布局组件
│   │   ├── AizcLayout.tsx      # AIZC 主布局
│   │   ├── AizcSidebar.tsx     # 侧边栏
│   │   ├── AizcHeader.tsx      # 顶部栏
│   │   └── StatusBanner.tsx    # 状态横幅
│   │
│   ├── chat/              # 对话相关组件
│   │   ├── ChatBox.tsx         # 聊天框
│   │   ├── ChatMessage.tsx     # 消息气泡
│   │   ├── ChatInput.tsx       # 输入框
│   │   ├── ChatHistory.tsx     # 会话历史
│   │   ├── ChatOptions.tsx     # 选项面板
│   │   └── ToolCallLog.tsx     # 工具调用日志
│   │
│   ├── tasks/             # 任务相关组件
│   │   ├── TaskCard.tsx        # 任务卡片
│   │   ├── TaskTable.tsx       # 任务列表
│   │   ├── TaskStatusBadge.tsx # 状态标签
│   │   └── TaskProgress.tsx    # 进度条
│   │
│   ├── agents/            # Agent 相关组件
│   │   ├── AgentCard.tsx       # Agent 卡片
│   │   ├── AgentList.tsx       # Agent 列表
│   │   ├── AgentStatus.tsx     # Agent 状态
│   │   ├── AgentCreateDialog.tsx # 创建对话框
│   │   └── AgentDetailModal.tsx  # 详情弹窗
│   │
│   ├── knowledge/         # 知识库组件
│   │   ├── SearchPanel.tsx     # 搜索面板
│   │   ├── SearchResult.tsx    # 搜索结果
│   │   ├── DocumentList.tsx    # 文档列表
│   │   ├── CollectionList.tsx  # 集合列表
│   │   └── IngestDialog.tsx    # 摄取对话框
│   │
│   ├── workflows/         # 工作流组件
│   │   ├── WorkflowList.tsx    # 工作流列表
│   │   ├── WorkflowCard.tsx    # 工作流卡片
│   │   ├── WorkflowEditor.tsx  # 工作流编辑器
│   │   └── WorkflowRunHistory.tsx # 执行历史
│   │
│   ├── skills/            # 技能组件
│   │   ├── SkillList.tsx       # 技能列表
│   │   ├── SkillCard.tsx       # 技能卡片
│   │   ├── SkillDetailModal.tsx # 详情弹窗
│   │   └── InstallSkillDialog.tsx # 安装对话框
│   │
│   └── common/            # 通用组件
│       ├── LoadingSpinner.tsx
│       ├── ErrorAlert.tsx
│       ├── EmptyState.tsx
│       └── StatusBadge.tsx
│
├── pages/                 # 页面组件
│   ├── OverviewPage.tsx   # 概览/任务监控
│   ├── ChatPage.tsx       # AI 对话助手
│   ├── AgentsPage.tsx     # Agent 管理
│   ├── KnowledgePage.tsx  # 知识库管理
│   ├── SkillsPage.tsx     # 技能管理
│   ├── WorkflowsPage.tsx  # 工作流管理
│   ├── WorkflowEditorPage.tsx # 工作流编辑
│   └── SettingsPage.tsx   # 系统设置
│
├── hooks/                 # 自定义 Hooks
│   ├── useChat.ts         # 对话管理
│   ├── useAgents.ts       # Agent 管理
│   ├── useTasks.ts        # 任务管理
│   ├── useWorkflows.ts    # 工作流管理
│   ├── useKnowledge.ts    # 知识库管理
│   ├── useSkills.ts       # 技能管理
│   └── useWebSocket.ts    # WebSocket 连接
│
├── store/                 # 状态管理 (多 Store 设计)
│   ├── aizcStore.ts       # AIZC 主 Store (系统状态)
│   ├── chatStore.ts       # 对话状态
│   ├── agentStore.ts      # Agent 状态
│   ├── taskStore.ts       # 任务状态
│   ├── workflowStore.ts   # 工作流状态
│   └── index.ts           # 统一导出
│
├── types/                 # TypeScript 类型
│   └── index.ts           # 统一类型定义
│
├── utils/                 # 工具函数
│   ├── formatters.ts      # 格式化函数
│   ├── validators.ts      # 验证函数
│   ├── transformers.ts    # 数据转换
│   ├── constants.ts       # 常量定义
│   └── index.ts           # 统一导出
│
└── constants.ts           # 模块常量
```

---

## 三端架构支持

### 环境检测

```typescript
// 检测当前运行环境
const isDesktop = typeof window !== 'undefined' && (window as any).__TAURI__ !== undefined;
const isEdgeHost = typeof window !== 'undefined' && (window as any).__EDGE_HOST__ !== undefined;
const isWeb = !isDesktop && !isEdgeHost;
```

### API Client 环境适配

```typescript
// api/client.ts
class ApiClient {
  private baseUrl: string;

  constructor() {
    if (isDesktop) {
      // Desktop: 连接本地后端服务
      this.baseUrl = 'http://localhost:8080/api/v1';
    } else if (isEdgeHost) {
      // Edge-Host: 相对路径，同域部署
      this.baseUrl = '/api/v1';
    } else {
      // Web: 使用配置的环境变量
      this.baseUrl = import.meta.env.VITE_API_URL || '/api/v1';
    }
  }
}
```

### 功能差异

| 功能 | Web | Edge-Host | Desktop |
|------|-----|-----------|---------|
| 完整 UI | ✅ | ⚠️ 精简 | ✅ |
| 任务监控 | ✅ | ✅ | ✅ |
| AI 对话 | ✅ | ⚠️ 基础 | ✅ |
| 知识库 | ✅ | ⚠️ 本地 | ✅ |
| 工作流 | ✅ | ❌ | ✅ |
| 技能管理 | ✅ | ⚠️ 查看 | ✅ |
| Agent 管理 | ✅ | ✅ | ✅ |
| 系统设置 | ✅ | ✅ | ✅ |

---

## 核心功能

### 1. 对话助手 (Chat)

**功能描述**: 与 AIZC Agent 进行对话，支持代码生成、问题解答、工具自动调用。

**参考实现**: [旧版 ChatPage.tsx](/home/anzhe/aizc/aizc/aizc/web-react/src/pages/ChatPage.tsx)

**关键特性**:
- RAG 检索增强 (`useRag`)
- 混合检索 (`useHybrid`) - 语义 + 全文
- 自动工具调用 (`autoCallTools`)
- 工具调用日志实时展示
- 模型参数配置 (model, temperature)

**状态设计**:
```typescript
// store/chatStore.ts
interface ChatState {
  messages: ChatMessage[];
  sessions: ChatSession[];
  currentSessionId: string | null;
  isLoading: boolean;
  toolCalls: ToolCall[];
  options: ChatOptions;

  // Actions
  addMessage: (message: ChatMessage) => void;
  sendMessage: (content: string) => Promise<void>;
  clearMessages: () => void;
  setLoading: (loading: boolean) => void;
  setToolCalls: (calls: ToolCall[]) => void;
  updateOptions: (options: Partial<ChatOptions>) => void;
  createSession: () => Promise<void>;
  setCurrentSessionId: (id: string | null) => void;
}
```

### 2. 任务监控 (Tasks)

**功能描述**: 实时监控后台任务执行状态，查看任务历史。

**参考实现**: [旧版 OverviewPage.tsx](/home/anzhe/aizc/aizc/aizc/web-react/src/pages/OverviewPage.tsx)

**关键特性**:
- 后台任务实时列表 (Background Tasks)
- 任务历史记录 (Task History)
- 状态自动刷新 (5秒间隔)
- 任务取消操作

**状态设计**:
```typescript
// store/taskStore.ts
interface TaskState {
  backgroundTasks: Task[];
  taskHistory: Task[];
  currentTask: Task | null;

  // Actions
  setBackgroundTasks: (tasks: Task[]) => void;
  setTaskHistory: (tasks: Task[]) => void;
  setCurrentTask: (task: Task | null) => void;
  addTask: (task: Task) => void;
  updateTask: (id: string, updates: Partial<Task>) => void;
}
```

### 3. Agent 管理 (Agents)

**功能描述**: 管理 AI Agent 实例，查看 Agent 状态，控制 Agent 启停。

**关键特性**:
- Agent 列表展示
- Agent 状态监控 (idle, running, paused, stopped, error)
- Agent 创建/停止/暂停/恢复
- Runtime 连接信息

**状态设计**:
```typescript
// store/agentStore.ts
interface AgentState {
  agents: Agent[];
  selectedAgentId: string | null;

  // Actions
  setAgents: (agents: Agent[]) => void;
  addAgent: (agent: Agent) => void;
  updateAgent: (id: string, updates: Partial<Agent>) => void;
  removeAgent: (id: string) => void;
  setSelectedAgentId: (id: string | null) => void;
}
```

### 4. 知识库 (Knowledge)

**功能描述**: RAG 知识库管理，支持文档摄取、语义搜索。

**参考实现**: [旧版 Knowledge.tsx](/home/anzhe/aizc/aizc/aizc/web-react/src/pages/Knowledge.tsx)

**关键特性**:
- 文档摄取 (文本/文件/URL)
- 语义搜索
- 集合管理
- 搜索参数配置

### 5. 工作流 (Workflows)

**功能描述**: 工作流管理和执行。

**参考实现**: [旧版 Workflows.tsx](/home/anzhe/aizc/aizc/aizc/web-react/src/pages/Workflows.tsx)

**关键特性**:
- 工作流列表
- 工作流执行
- 执行历史
- 工作流模板

### 6. 技能管理 (Skills)

**功能描述**: Skill 市场和管理。

**参考实现**: [旧版 Skills.tsx](/home/anzhe/aizc/aizc/aizc/web-react/src/pages/Skills.tsx)

**关键特性**:
- Skill 列表 (卡片布局)
- Skill 启用/禁用 (开关)
- Skill 创建/编辑/删除
- 分类统计 (数据处理/通信/分析/自动化)

---

## API 设计

### API Client

沿用旧版的统一 Client 设计，支持三端环境:

```typescript
// api/client.ts
class ApiClient {
  private baseUrl: string;

  constructor() {
    // 根据环境自动选择 baseUrl
    if (isDesktop) {
      this.baseUrl = 'http://localhost:8080/api/v1';
    } else if (isEdgeHost) {
      this.baseUrl = '/api/v1';
    } else {
      this.baseUrl = import.meta.env.VITE_API_URL || '/api/v1';
    }
  }

  private async request<T>(path: string, options?: RequestInit): Promise<T>;

  // HTTP 方法
  async get<T>(path: string, options?: { params?: any }): Promise<T>;
  async post<T>(path: string, data?: any): Promise<T>;
  async put<T>(path: string, data?: any): Promise<T>;
  async delete<T>(path: string): Promise<T>;

  // 功能 API
  async chat(request: ChatRequest): Promise<ChatResponse>;
  async getStatus(): Promise<StatusResponse>;
  async getTasks(limit?: number): Promise<TasksResponse>;
  async getAgents(): Promise<Agent[]>;
  async searchKB(query: string, collection?: string, limit?: number);
  async getWorkflows(): Promise<WorkflowsResponse>;
  async runWorkflow(name: string, inputData: any);
}

export const apiClient = new ApiClient();
```

### 类型定义

```typescript
// types/index.ts

// 聊天
export interface ChatMessage {
  id: string;
  role: 'user' | 'assistant';
  text: string;
  timestamp: string;
  metadata?: {
    model?: string;
    tokens?: number;
  };
}

export interface ChatRequest {
  message: string;
  session_id?: string;
  use_rag?: boolean;
  use_hybrid?: boolean;
  auto_call_tools?: boolean;
  model?: string;
  temperature?: number;
}

export interface ChatResponse {
  message: string;
  session_id?: string;
  tool_calls?: ToolCall[];
  usage?: {
    model: string;
    total_tokens: number;
  };
}

export interface ToolCall {
  name: string;
  arguments?: Record<string, any>;
  result?: any;
}

// 任务
export interface Task {
  id: string;
  name: string;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'cancelled' | 'paused';
  progress?: number;
  message?: string;
  created_at?: string;
  updated_at?: string;
}

export interface StatusResponse {
  status: string;
  background_tasks?: Task[];
  current_task?: Task;
}

export interface TasksResponse {
  history?: Task[];
}

// Agent
export interface Agent {
  id: string;
  role: 'code' | 'debug' | 'review' | 'orchestrator' | 'ask';
  status: 'idle' | 'running' | 'paused' | 'stopped' | 'error';
  runtime_id: string;
  url?: string;
  created_at?: string;
}

// 工作流
export interface Workflow {
  id: string;
  name: string;
  description: string;
  status: 'active' | 'inactive';
  steps?: WorkflowStep[];
  created_at?: string;
}

export interface WorkflowStep {
  id: string;
  type: string;
  config: Record<string, any>;
  order: number;
}

export interface WorkflowsResponse {
  workflows: Workflow[];
}

// 技能
export interface Skill {
  id: string;
  name: string;
  description: string;
  category: 'data-processing' | 'communication' | 'analysis' | 'automation';
  enabled: boolean;
  config?: Record<string, any>;
}

// 知识库
export interface KnowledgeDocument {
  id: string;
  title: string;
  content?: string;
  type: 'text' | 'pdf' | 'url';
  status: 'ready' | 'processing' | 'error';
  created_at: string;
}

export interface SearchResult {
  document: KnowledgeDocument;
  score: number;
  snippet?: string;
}
```

---

## 状态管理

### 多 Store 设计

按功能拆分 Store，避免单一 Store 臃肿:

```typescript
// store/aizcStore.ts - 系统级状态
interface AizcState {
  systemStatus: SystemStatus | null;
  isInitialized: boolean;
  config: {
    defaultModel: string;
    temperature: number;
    maxTokens: number;
    enableRag: boolean;
    enableHybrid: boolean;
    enableAutoTools: boolean;
  };

  setSystemStatus: (status: SystemStatus | null) => void;
  setInitialized: (value: boolean) => void;
  updateConfig: (config: Partial<AizcState['config']>) => void;
}

// store/chatStore.ts - 对话状态
interface ChatState {
  messages: ChatMessage[];
  sessions: ChatSession[];
  currentSessionId: string | null;
  isLoading: boolean;
  toolCalls: ToolCall[];
  options: ChatOptions;

  addMessage: (message: ChatMessage) => void;
  clearMessages: () => void;
  setLoading: (loading: boolean) => void;
  setToolCalls: (calls: ToolCall[]) => void;
  updateOptions: (options: Partial<ChatOptions>) => void;
  setCurrentSessionId: (id: string | null) => void;
  createSession: () => Promise<void>;
}

// store/agentStore.ts - Agent 状态
interface AgentState {
  agents: Agent[];
  selectedAgentId: string | null;

  setAgents: (agents: Agent[]) => void;
  addAgent: (agent: Agent) => void;
  updateAgent: (id: string, updates: Partial<Agent>) => void;
  removeAgent: (id: string) => void;
  setSelectedAgentId: (id: string | null) => void;
}

// store/taskStore.ts - 任务状态
interface TaskState {
  backgroundTasks: Task[];
  taskHistory: Task[];
  currentTask: Task | null;

  setBackgroundTasks: (tasks: Task[]) => void;
  setTaskHistory: (tasks: Task[]) => void;
  setCurrentTask: (task: Task | null) => void;
  addTask: (task: Task) => void;
  updateTask: (id: string, updates: Partial<Task>) => void;
}

// store/workflowStore.ts - 工作流状态
interface WorkflowState {
  nodes: Node[];
  edges: Edge[];
  selectedNode: Node | null;

  setNodes: (nodes: Node[]) => void;
  setEdges: (edges: Edge[]) => void;
  addNode: (node: Node) => void;
  updateNode: (id: string, data: any) => void;
  removeNode: (id: string) => void;
  addEdge: (edge: Edge) => void;
  setSelectedNode: (node: Node | null) => void;
}
```

### Store 使用规范

```typescript
// ✅ 好的做法 - 只订阅需要的字段
const messages = useChatStore((state) => state.messages);

// ❌ 避免 - 订阅整个 store
const store = useChatStore(); // 会导致不必要的重渲染
```

---

## 路由配置

```typescript
// 在 App.tsx 或路由配置文件中
import { Route } from 'react-router-dom';
import { AizcLayout } from './components/layout/AizcLayout';
import {
  OverviewPage,
  ChatPage,
  AgentsPage,
  KnowledgePage,
  SkillsPage,
  WorkflowsPage,
  WorkflowEditorPage,
  SettingsPage,
} from './pages';

<Route path="/aizc" element={<AizcLayout />}>
  <Route index element={<OverviewPage />} />
  <Route path="chat" element={<ChatPage />} />
  <Route path="agents" element={<AgentsPage />} />
  <Route path="knowledge" element={<KnowledgePage />} />
  <Route path="skills" element={<SkillsPage />} />
  <Route path="workflows" element={<WorkflowsPage />} />
  <Route path="workflows/new" element={<WorkflowEditorPage />} />
  <Route path="workflows/:name" element={<WorkflowEditorPage />} />
  <Route path="settings" element={<SettingsPage />} />
</Route>
```

---

## UI 设计规范

### 布局

沿用旧版的工具型布局风格:

```
┌─────────────────────────────────────┐
│           AizcHeader                │
├──────────┬──────────────────────────┤
│          │                          │
│ Sidebar  │       Main Content       │
│          │                          │
│ - 概览    │    ┌─────────────────┐   │
│ - AI对话  │    │   StatusBanner  │   │
│ - Agents │    ├─────────────────┤   │
│ - 知识库  │    │                 │   │
│ - 技能    │    │   Page Content  │   │
│ - 工作流  │    │                 │   │
│ - 设置    │    │                 │   │
└──────────┴──────────────────────────┘
```

### 颜色方案

保持旧版的灰色系工具风格:

```css
/* 主色调 */
--bg-primary: #f3f4f6;      /* gray-100 */
--bg-secondary: #ffffff;     /* white */
--bg-sidebar: #f9fafb;       /* gray-50 */

/* 文字 */
--text-primary: #111827;     /* gray-900 */
--text-secondary: #6b7280;   /* gray-500 */
--text-muted: #9ca3af;       /* gray-400 */

/* 强调色 */
--accent-primary: #3b82f6;   /* blue-500 */
--accent-success: #10b981;   /* green-500 */
--accent-warning: #f59e0b;   /* yellow-500 */
--accent-error: #ef4444;     /* red-500 */
```

### 组件风格

使用 shadcn/ui 组件，但保持简洁的工具型外观:

- **Card**: 白色背景，轻微阴影
- **Table**: 简洁的表格，灰色表头
- **Button**: 圆角，蓝色主按钮
- **Input**: 灰色边框，聚焦时蓝色
- **Badge**: 状态标签，圆角

---

## 开发指南

### 创建新页面

1. 在 `pages/` 目录下创建页面组件
2. 在 `components/` 下创建页面专用组件
3. 在 `hooks/` 下创建页面专用 hooks
4. 更新路由配置

### 添加 API 方法

1. 在 `api/client.ts` 中添加方法
2. 在 `types/index.ts` 中添加类型
3. 在对应的 service 文件中添加业务方法

### 状态管理

1. 优先使用功能相关的 Store
2. 跨功能的状态使用全局 Store
3. 避免 Store 之间的循环依赖

---

## 迁移进度

### 已设计

- [x] api/client.ts - 核心 API Client 设计
- [x] types/index.ts - 类型定义
- [x] store/* - 状态管理设计
- [x] components/*/CLAUDE.md - 组件设计文档
- [x] pages/CLAUDE.md - 页面设计文档
- [x] hooks/CLAUDE.md - Hooks 设计文档
- [x] utils/CLAUDE.md - 工具函数设计文档

### 待实现

- [ ] api/client.ts - 实际代码
- [ ] types/index.ts - 实际类型
- [ ] store/* - 实际 Store 实现
- [ ] components/* - 实际组件
- [ ] pages/* - 实际页面
- [ ] hooks/* - 实际 Hooks

---

## 注意事项

1. **保持工具型风格**: AIZC 是开发工具，保持简洁实用的界面风格
2. **沿用 API Client**: 旧版的统一 Client 设计很好，保持使用
3. **状态拆分**: 按功能拆分 Store，避免单一 Store 臃肿
4. **类型安全**: 所有 API 请求和响应都要有类型定义
5. **错误处理**: 统一的错误处理和用户提示
6. **WebSocket**: 实时状态更新使用 WebSocket
7. **三端兼容**: 代码要考虑 Web/Edge-Host/Desktop 三端兼容性

---

## 相关链接

- [三端架构设计](/home/anzhe/gaas-platform/.claude/CLAUDE.md)
- [旧版源码](/home/anzhe/aizc/aizc/aizc/web-react/)
- [前端架构对比](/home/anzhe/gaas-platform/references/FRONTEND_ARCHITECTURE_COMPARISON.md)
- [shadcn/ui 文档](https://ui.shadcn.com/)
- [Zustand 文档](https://docs.pmnd.rs/zustand/)

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
**版本**: v2.0.0
