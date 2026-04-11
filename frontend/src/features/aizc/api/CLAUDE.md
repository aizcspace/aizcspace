# API 层设计文档

## 目录职责

API 层负责与后端服务的所有通信，包括 HTTP REST API、WebSocket 连接和类型定义。

## 文件结构

```
api/
├── client.ts              # 核心 API Client (统一入口)
├── chatService.ts         # 对话相关 API
├── agentService.ts        # Agent 管理 API
├── taskService.ts         # 任务管理 API
├── workflowService.ts     # 工作流 API
├── knowledgeService.ts    # 知识库 API
├── skillService.ts        # 技能管理 API
├── codeSearchService.ts   # 代码搜索 API
├── kgService.ts           # 知识图谱 API
├── toolService.ts         # 工具执行 API
├── websocketService.ts    # WebSocket 连接管理
└── interceptors.ts        # 请求/响应拦截器
```

---

## 核心设计原则

### 1. 统一 Client 设计

沿用旧版 AIZC CLI 的统一 Client 模式：

```typescript
// client.ts 设计草案

class ApiClient {
  private baseUrl: string;
  private defaultHeaders: Record<string, string>;
  private requestInterceptors: RequestInterceptor[];
  private responseInterceptors: ResponseInterceptor[];

  // 基础请求方法
  async request<T>(path: string, options?: RequestInit): Promise<T>;
  async get<T>(path: string, params?: Record<string, any>): Promise<T>;
  async post<T>(path: string, data?: any): Promise<T>;
  async put<T>(path: string, data?: any): Promise<T>;
  async delete<T>(path: string): Promise<T>;

  // 拦截器管理
  addRequestInterceptor(interceptor: RequestInterceptor): void;
  addResponseInterceptor(interceptor: ResponseInterceptor): void;

  // 错误处理
  private handleError(error: any): never;
}

// 单例导出
export const apiClient = new ApiClient({
  baseUrl: '/api/v1',
  timeout: 30000,
});
```

### 2. Service 分层设计

每个业务领域一个 Service 文件：

```typescript
// chatService.ts 设计草案

export const chatService = {
  /**
   * 发送对话消息
   */
  async sendMessage(request: ChatRequest): Promise<ChatResponse> {
    return apiClient.post('/chat', request);
  },

  /**
   * 获取对话历史
   */
  async getHistory(sessionId?: string): Promise<ChatMessage[]> {
    return apiClient.get('/chat/history', { sessionId });
  },

  /**
   * 清空对话历史
   */
  async clearHistory(): Promise<void> {
    return apiClient.post('/chat/clear');
  },
};
```

### 3. 类型安全

所有 API 请求和响应都必须有类型定义：

```typescript
// 请求类型
interface ChatRequest {
  message: string;
  use_rag?: boolean;
  use_hybrid?: boolean;
  auto_call_tools?: boolean;
  model?: string;
  temperature?: number;
  session_id?: string;
}

// 响应类型
interface ChatResponse {
  message: string;
  session_id: string;
  tool_calls?: ToolCall[];
  usage?: TokenUsage;
}
```

---

## API 端点设计

### 对话 API (chatService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| POST | /chat | 发送消息 | ChatRequest | ChatResponse |
| GET | /chat/history | 获取历史 | {sessionId} | ChatMessage[] |
| POST | /chat/clear | 清空历史 | - | void |
| GET | /chat/sessions | 获取会话列表 | - | ChatSession[] |

### Agent API (agentService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| GET | /agents | 获取 Agent 列表 | - | Agent[] |
| POST | /agents | 创建 Agent | CreateAgentRequest | Agent |
| GET | /agents/:id | 获取 Agent 详情 | - | AgentDetail |
| POST | /agents/:id/stop | 停止 Agent | - | void |
| POST | /agents/:id/pause | 暂停 Agent | - | void |
| POST | /agents/:id/resume | 恢复 Agent | - | void |
| DELETE | /agents/:id | 删除 Agent | - | void |

### 任务 API (taskService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| GET | /status | 获取系统状态 | - | SystemStatus |
| GET | /tasks | 获取任务列表 | {limit, offset} | Task[] |
| GET | /tasks/:id | 获取任务详情 | - | TaskDetail |
| POST | /tasks/enqueue | 添加任务 | EnqueueTaskRequest | Task |
| POST | /tasks/:id/cancel | 取消任务 | - | void |
| GET | /tasks/history | 获取任务历史 | {limit} | Task[] |

### 工作流 API (workflowService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| GET | /workflows | 获取工作流列表 | - | Workflow[] |
| GET | /workflows/:name | 获取工作流详情 | - | WorkflowDetail |
| POST | /workflows/run | 执行工作流 | RunWorkflowRequest | WorkflowRun |
| GET | /workflows/runs | 获取执行历史 | - | WorkflowRun[] |
| GET | /workflows/runs/:id | 获取执行详情 | - | WorkflowRunDetail |

### 知识库 API (knowledgeService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| POST | /kb/search | 搜索知识 | SearchKBRequest | SearchKBResponse |
| POST | /kb/ingest | 摄取文档 | IngestKBRequest | IngestKBResponse |
| GET | /kb/collections | 获取集合列表 | - | Collection[] |
| GET | /kb/stats | 获取统计信息 | - | KBStats |
| DELETE | /kb/documents/:id | 删除文档 | - | void |

### 技能 API (skillService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| GET | /skills | 获取技能列表 | - | Skill[] |
| GET | /skills/:id | 获取技能详情 | - | SkillDetail |
| POST | /skills/install | 安装技能 | InstallSkillRequest | Skill |
| POST | /skills/:id/uninstall | 卸载技能 | - | void |
| POST | /skills/:id/configure | 配置技能 | ConfigureSkillRequest | Skill |

### 代码搜索 API (codeSearchService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| POST | /code/search | 代码搜索 | CodeSearchRequest | CodeSearchResponse |
| POST | /code/semantic | 语义搜索 | SemanticSearchRequest | CodeSearchResponse |
| GET | /code/symbols | 获取符号列表 | {path} | Symbol[] |

### 知识图谱 API (kgService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| GET | /kg/stats | 获取统计 | - | KGStats |
| POST | /kg/query | 查询图谱 | KGQueryRequest | KGQueryResponse |
| GET | /kg/entities | 获取实体列表 | {type, limit} | Entity[] |
| GET | /kg/entities/:id | 获取实体详情 | - | EntityDetail |
| GET | /kg/relationships | 获取关系列表 | {source, target} | Relationship[] |

### 工具 API (toolService)

| 方法 | 端点 | 描述 | 请求类型 | 响应类型 |
|------|------|------|----------|----------|
| POST | /tools/read_file | 读取文件 | ReadFileRequest | ReadFileResponse |
| POST | /tools/write_file | 写入文件 | WriteFileRequest | WriteFileResponse |
| POST | /tools/list_files | 列出文件 | ListFilesRequest | ListFilesResponse |
| POST | /tools/run_command | 执行命令 | RunCommandRequest | RunCommandResponse |
| POST | /tools/grep | 代码搜索 | GrepRequest | GrepResponse |

---

## WebSocket 设计

### 连接管理

```typescript
// websocketService.ts 设计草案

interface WebSocketManager {
  // 连接管理
  connect(): void;
  disconnect(): void;
  reconnect(): void;

  // 事件订阅
  on(event: string, handler: EventHandler): void;
  off(event: string, handler: EventHandler): void;

  // 消息发送
  send(event: string, data: any): void;

  // 特定事件订阅
  onTaskUpdate(handler: (task: Task) => void): void;
  onAgentStatus(handler: (agent: Agent) => void): void;
  onChatMessage(handler: (message: ChatMessage) => void): void;
  onSystemLog(handler: (log: SystemLog) => void): void;
}
```

### 事件类型

| 事件名 | 方向 | 描述 | 数据类型 |
|--------|------|------|----------|
| task.update | Server -> Client | 任务状态更新 | Task |
| agent.status | Server -> Client | Agent 状态变更 | Agent |
| chat.message | Server -> Client | 聊天消息 | ChatMessage |
| chat.typing | Server -> Client | 正在输入 | {session_id} |
| system.log | Server -> Client | 系统日志 | SystemLog |
| ping | Client -> Server | 心跳 | - |
| pong | Server -> Client | 心跳响应 | - |

---

## 拦截器设计

### 请求拦截器

```typescript
// interceptors.ts 设计草案

// 认证拦截器
const authInterceptor: RequestInterceptor = {
  onRequest(config) {
    const token = getAuthToken();
    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`;
    }
    return config;
  },
};

// 日志拦截器
const logInterceptor: RequestInterceptor = {
  onRequest(config) {
    console.log(`[API] ${config.method} ${config.url}`);
    return config;
  },
};
```

### 响应拦截器

```typescript
// 错误处理拦截器
const errorInterceptor: ResponseInterceptor = {
  onResponse(response) {
    return response;
  },
  onError(error) {
    if (error.status === 401) {
      // 处理未认证
      redirectToLogin();
    }
    throw error;
  },
};

// 数据转换拦截器
const transformInterceptor: ResponseInterceptor = {
  onResponse(response) {
    // 统一处理响应格式
    if (response.data) {
      return response.data;
    }
    return response;
  },
};
```

---

## 错误处理设计

### 错误类型

```typescript
// 错误类型定义

enum ApiErrorCode {
  NETWORK_ERROR = 'NETWORK_ERROR',
  TIMEOUT_ERROR = 'TIMEOUT_ERROR',
  UNAUTHORIZED = 'UNAUTHORIZED',
  FORBIDDEN = 'FORBIDDEN',
  NOT_FOUND = 'NOT_FOUND',
  VALIDATION_ERROR = 'VALIDATION_ERROR',
  SERVER_ERROR = 'SERVER_ERROR',
  UNKNOWN_ERROR = 'UNKNOWN_ERROR',
}

interface ApiError {
  code: ApiErrorCode;
  message: string;
  details?: any;
  status?: number;
}
```

### 错误处理策略

| 错误码 | 处理策略 | 用户提示 |
|--------|----------|----------|
| NETWORK_ERROR | 重试3次 | "网络连接失败，请检查网络" |
| TIMEOUT_ERROR | 重试1次 | "请求超时，请稍后重试" |
| UNAUTHORIZED | 跳转登录 | "登录已过期，请重新登录" |
| FORBIDDEN | 显示权限提示 | "没有权限执行此操作" |
| NOT_FOUND | 显示404页面 | "请求的资源不存在" |
| VALIDATION_ERROR | 显示表单错误 | 显示具体验证错误 |
| SERVER_ERROR | 重试1次 | "服务器错误，请稍后重试" |

---

## 类型定义规范

### 命名规范

- 请求类型: `XxxRequest`
- 响应类型: `XxxResponse`
- 列表项类型: `XxxItem` 或 `Xxx`
- 详情类型: `XxxDetail`
- 查询参数: `XxxQuery` 或 `XxxParams`

### 文件组织

类型定义放在 `types/` 目录，按业务领域分组：

```
types/
├── index.ts           # 统一导出
├── chat.ts            # 对话相关
├── agent.ts           # Agent 相关
├── task.ts            # 任务相关
├── workflow.ts        # 工作流相关
├── knowledge.ts       # 知识库相关
├── skill.ts           # 技能相关
├── code.ts            # 代码搜索相关
├── kg.ts              # 知识图谱相关
└── common.ts          # 通用类型
```

---

## 使用示例

### 在组件中使用

```typescript
// 使用 Service
import { chatService } from '../api/chatService';

function ChatComponent() {
  const handleSend = async (message: string) => {
    try {
      const response = await chatService.sendMessage({
        message,
        use_rag: true,
      });
      // 处理响应
    } catch (error) {
      // 处理错误
    }
  };
}

// 使用 WebSocket
import { websocketService } from '../api/websocketService';

function TaskMonitor() {
  useEffect(() => {
    websocketService.onTaskUpdate((task) => {
      // 更新任务状态
    });

    return () => {
      websocketService.off('task.update');
    };
  }, []);
}
```

---

## 注意事项

1. **类型安全**: 所有 API 调用必须有类型定义
2. **错误处理**: 统一错误处理，不要忽略错误
3. **取消请求**: 组件卸载时取消未完成的请求
4. **缓存策略**: 合理使用缓存，避免重复请求
5. **重试机制**: 网络错误自动重试
6. **超时设置**: 根据接口设置合理的超时时间

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
