# Hooks 设计文档

## 目录职责

存放 AIZC 模块的自定义 React Hooks，封装业务逻辑和状态管理。

## 文件结构

```
hooks/
├── useChat.ts              # 对话管理 Hook
├── useAgents.ts            # Agent 管理 Hook
├── useTasks.ts             # 任务管理 Hook
├── useWorkflows.ts         # 工作流管理 Hook
├── useKnowledge.ts         # 知识库管理 Hook
├── useSkills.ts            # 技能管理 Hook
├── useWebSocket.ts         # WebSocket 连接 Hook
└── index.ts                # 统一导出
```

---

## Hook 设计

### 1. useChat - 对话管理

**功能描述**: 管理对话状态、发送消息、处理响应。

**设计草案**:

```typescript
// useChat.ts 设计草案

import { useState, useCallback } from 'react';
import { chatService } from '../api/chatService';
import { useChatStore } from '../store/chatStore';

interface UseChatReturn {
  // 状态
  messages: ChatMessage[];
  sessions: ChatSession[];
  currentSessionId: string | null;
  isLoading: boolean;
  toolCalls: ToolCall[];
  options: ChatOptions;

  // 操作
  sendMessage: (content: string) => Promise<void>;
  setCurrentSession: (sessionId: string) => void;
  createSession: () => Promise<void>;
  clearMessages: () => void;
  updateOptions: (options: Partial<ChatOptions>) => void;
}

/**
 * 对话管理 Hook
 *
 * 使用示例:
 * const { messages, sendMessage, isLoading } = useChat();
 */
export function useChat(): UseChatReturn {
  const store = useChatStore();

  const sendMessage = useCallback(async (content: string) => {
    // 添加用户消息
    const userMessage: ChatMessage = {
      id: Date.now().toString(),
      role: 'user',
      text: content,
      timestamp: new Date().toISOString(),
    };
    store.addMessage(userMessage);
    store.setLoading(true);

    try {
      // 调用 API
      const response = await chatService.sendMessage({
        message: content,
        session_id: store.currentSessionId || undefined,
        ...store.options,
      });

      // 添加助手消息
      const assistantMessage: ChatMessage = {
        id: (Date.now() + 1).toString(),
        role: 'assistant',
        text: response.message,
        timestamp: new Date().toISOString(),
        metadata: {
          model: response.usage?.model,
          tokens: response.usage?.total_tokens,
        },
      };
      store.addMessage(assistantMessage);

      // 更新工具调用
      if (response.tool_calls) {
        store.setToolCalls(response.tool_calls);
      }

      // 更新会话 ID
      if (response.session_id) {
        store.setCurrentSessionId(response.session_id);
      }
    } catch (error) {
      toast.error('发送消息失败');
    } finally {
      store.setLoading(false);
    }
  }, []);

  return {
    messages: store.messages,
    sessions: store.sessions,
    currentSessionId: store.currentSessionId,
    isLoading: store.isLoading,
    toolCalls: store.toolCalls,
    options: store.options,
    sendMessage,
    setCurrentSession: store.setCurrentSessionId,
    createSession: store.createSession,
    clearMessages: store.clearMessages,
    updateOptions: store.updateOptions,
  };
}
```

---

### 2. useAgents - Agent 管理

**功能描述**: 管理 Agent 列表、创建、控制 Agent。

**设计草案**:

```typescript
// useAgents.ts 设计草案

import { useState, useEffect, useCallback } from 'react';
import { agentService } from '../api/agentService';

interface UseAgentsReturn {
  agents: Agent[];
  loading: boolean;
  error: Error | null;
  createAgent: (request: CreateAgentRequest) => Promise<void>;
  controlAgent: (id: string, action: 'stop' | 'pause' | 'resume') => Promise<void>;
  refresh: () => Promise<void>;
}

/**
 * Agent 管理 Hook
 */
export function useAgents(): UseAgentsReturn {
  const [agents, setAgents] = useState<Agent[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const data = await agentService.getAgents();
      setAgents(data);
    } catch (err) {
      setError(err as Error);
    } finally {
      setLoading(false);
    }
  }, []);

  const createAgent = useCallback(async (request: CreateAgentRequest) => {
    setLoading(true);
    try {
      const agent = await agentService.createAgent(request);
      setAgents((prev) => [...prev, agent]);
      toast.success('Agent 创建成功');
    } catch (err) {
      toast.error('创建失败');
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  const controlAgent = useCallback(async (
    id: string,
    action: 'stop' | 'pause' | 'resume'
  ) => {
    try {
      await agentService.controlAgent(id, action);
      toast.success(`Agent ${action === 'stop' ? '停止' : action === 'pause' ? '暂停' : '恢复'}成功`);
      await refresh();
    } catch (err) {
      toast.error('操作失败');
    }
  }, [refresh]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return {
    agents,
    loading,
    error,
    createAgent,
    controlAgent,
    refresh,
  };
}
```

---

### 3. useTasks - 任务管理

**功能描述**: 管理任务列表、获取任务状态。

**设计草案**:

```typescript
// useTasks.ts 设计草案

interface UseTasksReturn {
  backgroundTasks: Task[];
  taskHistory: Task[];
  currentTask: Task | null;
  loading: boolean;
  refresh: () => Promise<void>;
  cancelTask: (taskId: string) => Promise<void>;
}

/**
 * 任务管理 Hook
 */
export function useTasks(): UseTasksReturn {
  const [backgroundTasks, setBackgroundTasks] = useState<Task[]>([]);
  const [taskHistory, setTaskHistory] = useState<Task[]>([]);
  const [currentTask, setCurrentTask] = useState<Task | null>(null);
  const [loading, setLoading] = useState(false);

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const status = await taskService.getStatus();
      setBackgroundTasks(status.background_tasks);
      setCurrentTask(status.current_task || null);

      const history = await taskService.getTasks(20);
      setTaskHistory(history);
    } finally {
      setLoading(false);
    }
  }, []);

  const cancelTask = useCallback(async (taskId: string) => {
    await taskService.cancelTask(taskId);
    toast.success('任务已取消');
    await refresh();
  }, [refresh]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  return {
    backgroundTasks,
    taskHistory,
    currentTask,
    loading,
    refresh,
    cancelTask,
  };
}
```

---

### 4. useWorkflows - 工作流管理

**功能描述**: 管理工作流列表和执行。

**设计草案**:

```typescript
// useWorkflows.ts 设计草案

interface UseWorkflowsReturn {
  workflows: Workflow[];
  runs: WorkflowRun[];
  loading: boolean;
  runWorkflow: (name: string, input: any) => Promise<void>;
}

/**
 * 工作流管理 Hook
 */
export function useWorkflows(): UseWorkflowsReturn {
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [runs, setRuns] = useState<WorkflowRun[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    loadWorkflows();
    loadRuns();
  }, []);

  const loadWorkflows = async () => {
    const data = await workflowService.getWorkflows();
    setWorkflows(data);
  };

  const loadRuns = async () => {
    const data = await workflowService.getWorkflowRuns();
    setRuns(data);
  };

  const runWorkflow = async (name: string, input: any) => {
    setLoading(true);
    try {
      await workflowService.runWorkflow({ name, input_data: input });
      toast.success('工作流已启动');
      await loadRuns();
    } finally {
      setLoading(false);
    }
  };

  return {
    workflows,
    runs,
    loading,
    runWorkflow,
  };
}
```

---

### 5. useKnowledge - 知识库管理

**功能描述**: 管理知识库搜索、文档摄取。

**设计草案**:

```typescript
// useKnowledge.ts 设计草案

interface UseKnowledgeReturn {
  collections: Collection[];
  documents: Document[];
  searchResults: SearchResult[];
  loading: boolean;
  search: (query: string, options?: SearchOptions) => Promise<void>;
  ingest: (request: IngestRequest) => Promise<void>;
}

/**
 * 知识库管理 Hook
 */
export function useKnowledge(): UseKnowledgeReturn {
  const [collections, setCollections] = useState<Collection[]>([]);
  const [documents, setDocuments] = useState<Document[]>([]);
  const [searchResults, setSearchResults] = useState<SearchResult[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    loadCollections();
    loadDocuments();
  }, []);

  const loadCollections = async () => {
    const data = await knowledgeService.getCollections();
    setCollections(data);
  };

  const loadDocuments = async () => {
    const data = await knowledgeService.getDocuments();
    setDocuments(data);
  };

  const search = async (query: string, options?: SearchOptions) => {
    setLoading(true);
    try {
      const results = await knowledgeService.search({
        query,
        ...options,
      });
      setSearchResults(results.results);
    } finally {
      setLoading(false);
    }
  };

  const ingest = async (request: IngestRequest) => {
    setLoading(true);
    try {
      await knowledgeService.ingest(request);
      toast.success('文档摄取成功');
      await loadDocuments();
    } finally {
      setLoading(false);
    }
  };

  return {
    collections,
    documents,
    searchResults,
    loading,
    search,
    ingest,
  };
}
```

---

### 6. useWebSocket - WebSocket 连接

**功能描述**: 管理 WebSocket 连接和事件监听。

**设计草案**:

```typescript
// useWebSocket.ts 设计草案

import { useEffect, useRef, useCallback } from 'react';

interface UseWebSocketReturn {
  connected: boolean;
  send: (event: string, data: any) => void;
  on: (event: string, handler: (data: any) => void) => void;
  off: (event: string, handler: (data: any) => void) => void;
}

/**
 * WebSocket Hook
 */
export function useWebSocket(url: string): UseWebSocketReturn {
  const wsRef = useRef<WebSocket | null>(null);
  const [connected, setConnected] = useState(false);
  const handlersRef = useRef<Map<string, Set<Function>>>(new Map());

  useEffect(() => {
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => setConnected(true);
    ws.onclose = () => setConnected(false);
    ws.onmessage = (event) => {
      const { type, data } = JSON.parse(event.data);
      const handlers = handlersRef.current.get(type);
      handlers?.forEach((handler) => handler(data));
    };

    return () => ws.close();
  }, [url]);

  const send = useCallback((event: string, data: any) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: event, data }));
    }
  }, []);

  const on = useCallback((event: string, handler: (data: any) => void) => {
    if (!handlersRef.current.has(event)) {
      handlersRef.current.set(event, new Set());
    }
    handlersRef.current.get(event)!.add(handler);
  }, []);

  const off = useCallback((event: string, handler: (data: any) => void) => {
    handlersRef.current.get(event)?.delete(handler);
  }, []);

  return { connected, send, on, off };
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { useChat } from './useChat';
export { useAgents } from './useAgents';
export { useTasks } from './useTasks';
export { useWorkflows } from './useWorkflows';
export { useKnowledge } from './useKnowledge';
export { useSkills } from './useSkills';
export { useWebSocket } from './useWebSocket';
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
