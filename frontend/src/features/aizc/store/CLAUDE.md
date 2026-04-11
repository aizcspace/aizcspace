# Store 设计文档

## 目录职责

存放 AIZC 模块的 Zustand 状态管理 store，按功能拆分多个 store 避免单一 store 臃肿。

## 文件结构

```
store/
├── aizcStore.ts            # AIZC 主 Store (系统状态)
├── chatStore.ts            # 对话状态
├── agentStore.ts           # Agent 状态
├── taskStore.ts            # 任务状态
├── workflowStore.ts        # 工作流状态
└── index.ts                # 统一导出
```

---

## Store 设计

### 1. aizcStore - AIZC 主 Store

**功能描述**: 系统级状态，包括系统状态、配置等。

**设计草案**:

```typescript
// aizcStore.ts 设计草案

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

interface AizcState {
  // 系统状态
  systemStatus: SystemStatus | null;
  isInitialized: boolean;

  // 配置
  config: {
    defaultModel: string;
    temperature: number;
    maxTokens: number;
    enableRag: boolean;
    enableHybrid: boolean;
    enableAutoTools: boolean;
  };

  // 动作
  setSystemStatus: (status: SystemStatus | null) => void;
  setInitialized: (value: boolean) => void;
  updateConfig: (config: Partial<AizcState['config']>) => void;
}

/**
 * AIZC 主 Store
 */
export const useAizcStore = create<AizcState>()(
  devtools(
    persist(
      (set) => ({
        // 初始状态
        systemStatus: null,
        isInitialized: false,
        config: {
          defaultModel: 'claude-3-sonnet',
          temperature: 0.7,
          maxTokens: 4096,
          enableRag: true,
          enableHybrid: true,
          enableAutoTools: true,
        },

        // 动作
        setSystemStatus: (status) => set({ systemStatus: status }),
        setInitialized: (value) => set({ isInitialized: value }),
        updateConfig: (config) =>
          set((state) => ({
            config: { ...state.config, ...config },
          })),
      }),
      {
        name: 'aizc-store',
        partialize: (state) => ({ config: state.config }),
      }
    ),
    { name: 'AizcStore' }
  )
);
```

---

### 2. chatStore - 对话状态

**功能描述**: 对话相关状态，包括消息、会话、选项等。

**设计草案**:

```typescript
// chatStore.ts 设计草案

interface ChatState {
  // 状态
  messages: ChatMessage[];
  sessions: ChatSession[];
  currentSessionId: string | null;
  isLoading: boolean;
  toolCalls: ToolCall[];
  options: ChatOptions;

  // 动作
  addMessage: (message: ChatMessage) => void;
  clearMessages: () => void;
  setLoading: (loading: boolean) => void;
  setToolCalls: (calls: ToolCall[]) => void;
  updateOptions: (options: Partial<ChatOptions>) => void;
  setCurrentSessionId: (id: string | null) => void;
  createSession: () => Promise<void>;
}

/**
 * 对话 Store
 */
export const useChatStore = create<ChatState>()(
  devtools(
    (set, get) => ({
      // 初始状态
      messages: [],
      sessions: [],
      currentSessionId: null,
      isLoading: false,
      toolCalls: [],
      options: {
        useRag: true,
        useHybrid: true,
        autoCallTools: true,
        model: 'claude-3-sonnet',
        temperature: 0.7,
      },

      // 动作
      addMessage: (message) =>
        set((state) => ({
          messages: [...state.messages, message],
        })),

      clearMessages: () => set({ messages: [], toolCalls: [] }),

      setLoading: (loading) => set({ isLoading: loading }),

      setToolCalls: (calls) => set({ toolCalls: calls }),

      updateOptions: (options) =>
        set((state) => ({
          options: { ...state.options, ...options },
        })),

      setCurrentSessionId: (id) => set({ currentSessionId: id }),

      createSession: async () => {
        // 调用 API 创建会话
        const session = await chatService.createSession();
        set((state) => ({
          sessions: [session, ...state.sessions],
          currentSessionId: session.id,
          messages: [],
        }));
      },
    }),
    { name: 'ChatStore' }
  )
);
```

---

### 3. agentStore - Agent 状态

**功能描述**: Agent 相关状态。

**设计草案**:

```typescript
// agentStore.ts 设计草案

interface AgentState {
  agents: Agent[];
  selectedAgentId: string | null;

  setAgents: (agents: Agent[]) => void;
  addAgent: (agent: Agent) => void;
  updateAgent: (id: string, updates: Partial<Agent>) => void;
  removeAgent: (id: string) => void;
  setSelectedAgentId: (id: string | null) => void;
}

/**
 * Agent Store
 */
export const useAgentStore = create<AgentState>()(
  devtools(
    (set) => ({
      agents: [],
      selectedAgentId: null,

      setAgents: (agents) => set({ agents }),

      addAgent: (agent) =>
        set((state) => ({
          agents: [...state.agents, agent],
        })),

      updateAgent: (id, updates) =>
        set((state) => ({
          agents: state.agents.map((a) =>
            a.id === id ? { ...a, ...updates } : a
          ),
        })),

      removeAgent: (id) =>
        set((state) => ({
          agents: state.agents.filter((a) => a.id !== id),
        })),

      setSelectedAgentId: (id) => set({ selectedAgentId: id }),
    }),
    { name: 'AgentStore' }
  )
);
```

---

### 4. taskStore - 任务状态

**功能描述**: 任务相关状态。

**设计草案**:

```typescript
// taskStore.ts 设计草案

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

/**
 * 任务 Store
 */
export const useTaskStore = create<TaskState>()(
  devtools(
    (set) => ({
      backgroundTasks: [],
      taskHistory: [],
      currentTask: null,

      setBackgroundTasks: (tasks) => set({ backgroundTasks: tasks }),
      setTaskHistory: (tasks) => set({ taskHistory: tasks }),
      setCurrentTask: (task) => set({ currentTask: task }),

      addTask: (task) =>
        set((state) => ({
          backgroundTasks: [task, ...state.backgroundTasks],
        })),

      updateTask: (id, updates) =>
        set((state) => ({
          backgroundTasks: state.backgroundTasks.map((t) =>
            t.id === id ? { ...t, ...updates } : t
          ),
        })),
    }),
    { name: 'TaskStore' }
  )
);
```

---

### 5. workflowStore - 工作流状态

**功能描述**: 工作流编辑器状态。

**设计草案**:

```typescript
// workflowStore.ts 设计草案

import { Node, Edge } from 'reactflow';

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

/**
 * 工作流 Store
 */
export const useWorkflowStore = create<WorkflowState>()(
  devtools(
    (set) => ({
      nodes: [],
      edges: [],
      selectedNode: null,

      setNodes: (nodes) => set({ nodes }),
      setEdges: (edges) => set({ edges }),

      addNode: (node) =>
        set((state) => ({
          nodes: [...state.nodes, node],
        })),

      updateNode: (id, data) =>
        set((state) => ({
          nodes: state.nodes.map((n) =>
            n.id === id ? { ...n, data: { ...n.data, ...data } } : n
          ),
        })),

      removeNode: (id) =>
        set((state) => ({
          nodes: state.nodes.filter((n) => n.id !== id),
          edges: state.edges.filter(
            (e) => e.source !== id && e.target !== id
          ),
        })),

      addEdge: (edge) =>
        set((state) => ({
          edges: [...state.edges, edge],
        })),

      setSelectedNode: (node) => set({ selectedNode: node }),
    }),
    { name: 'WorkflowStore' }
  )
);
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { useAizcStore } from './aizcStore';
export { useChatStore } from './chatStore';
export { useAgentStore } from './agentStore';
export { useTaskStore } from './taskStore';
export { useWorkflowStore } from './workflowStore';
```

---

## Store 使用规范

### 1. 选择正确的 Store

```typescript
// 系统级状态 -> aizcStore
const { systemStatus } = useAizcStore();

// 对话状态 -> chatStore
const { messages } = useChatStore();

// Agent 状态 -> agentStore
const { agents } = useAgentStore();
```

### 2. 只选择需要的字段

```typescript
// ✅ 好的做法 - 只订阅需要的字段
const messages = useChatStore((state) => state.messages);

// ❌ 避免 - 订阅整个 store
const store = useChatStore(); // 会导致不必要的重渲染
```

### 3. 使用中间件

```typescript
// 开发环境启用 Redux DevTools
devtools({ name: 'StoreName' })

// 需要持久化的状态使用 persist
persist({
  name: 'store-name',
  partialize: (state) => ({ ... }), // 只持久化部分状态
})
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
