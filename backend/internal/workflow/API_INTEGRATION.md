# Workflow 模块前端对接文档

## 概述

本文档描述 Workflow 工作流模块的后端 API，供前端开发使用。

## API 基础信息

- **Base URL**: `/api/v1/workflows`
- **Content-Type**: `application/json`
- **认证**: Bearer Token (JWT)

## 数据模型

### Workflow (工作流)

```typescript
interface Workflow {
  id: string;
  name: string;
  description: string;
  version: number;
  nodes: Node[];
  edges: Edge[];
  variables: Record<string, Variable>;
  settings: WorkflowSettings;
  createdAt: string;
  updatedAt: string;
}

interface Node {
  id: string;
  type: NodeType;
  name: string;
  position: { x: number; y: number };
  config: Record<string, any>;
  inputs: Port[];
  outputs: Port[];
}

type NodeType =
  | 'llm'           // LLM 调用节点
  | 'condition'     // 条件分支节点
  | 'loop'          // 循环节点
  | 'http'          // HTTP 请求节点
  | 'code'          // 代码执行节点
  | 'rag'           // RAG 检索节点
  | 'mcp'           // MCP 工具节点
  | 'input'         // 输入节点
  | 'output'        // 输出节点
  | 'transform';    // 数据转换节点

interface Edge {
  id: string;
  source: string;      // 源节点ID
  target: string;      // 目标节点ID
  sourceHandle?: string; // 源端口
  targetHandle?: string; // 目标端口
  condition?: string;   // 条件表达式(用于condition节点)
}

interface Variable {
  name: string;
  type: 'string' | 'number' | 'boolean' | 'array' | 'object';
  default?: any;
  description?: string;
}

interface WorkflowSettings {
  timeout: number;      // 超时时间(秒)
  maxRetries: number;   // 最大重试次数
  parallel: boolean;    // 是否允许并行执行
}
```

### Execution (执行记录)

```typescript
interface Execution {
  id: string;
  workflowId: string;
  status: 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';
  inputs: Record<string, any>;
  outputs: Record<string, any>;
  nodeStates: Record<string, NodeState>;
  startedAt: string;
  completedAt?: string;
  error?: string;
}

interface NodeState {
  status: 'pending' | 'running' | 'completed' | 'failed';
  output?: any;
  error?: string;
  startedAt?: string;
  completedAt?: string;
}
```

## API 端点

### 1. 工作流管理

#### 创建工作流

```http
POST /api/v1/workflows
```

**请求体**:
```json
{
  "name": "AI 客服工作流",
  "description": "自动处理客户咨询",
  "nodes": [
    {
      "id": "input-1",
      "type": "input",
      "name": "用户输入",
      "position": { "x": 100, "y": 100 },
      "config": {},
      "inputs": [],
      "outputs": [{ "name": "query", "type": "string" }]
    },
    {
      "id": "llm-1",
      "type": "llm",
      "name": "AI 回复",
      "position": { "x": 300, "y": 100 },
      "config": {
        "model": "gpt-4",
        "temperature": 0.7,
        "systemPrompt": "你是一个专业的客服助手"
      },
      "inputs": [{ "name": "prompt", "type": "string" }],
      "outputs": [{ "name": "response", "type": "string" }]
    }
  ],
  "edges": [
    {
      "id": "edge-1",
      "source": "input-1",
      "target": "llm-1",
      "sourceHandle": "query",
      "targetHandle": "prompt"
    }
  ],
  "variables": {
    "query": { "name": "query", "type": "string", "description": "用户问题" }
  },
  "settings": {
    "timeout": 60,
    "maxRetries": 3,
    "parallel": false
  }
}
```

**响应**:
```json
{
  "id": "wf-123456",
  "name": "AI 客服工作流",
  "description": "自动处理客户咨询",
  "version": 1,
  "createdAt": "2026-03-25T06:30:00Z",
  "updatedAt": "2026-03-25T06:30:00Z"
}
```

#### 获取工作流列表

```http
GET /api/v1/workflows?page=1&limit=20&search=keyword
```

**查询参数**:
- `page`: 页码 (默认: 1)
- `limit`: 每页数量 (默认: 20, 最大: 100)
- `search`: 搜索关键词
- `sort`: 排序字段 (createdAt, updatedAt, name)
- `order`: 排序方向 (asc, desc)

**响应**:
```json
{
  "items": [
    {
      "id": "wf-123456",
      "name": "AI 客服工作流",
      "description": "自动处理客户咨询",
      "version": 1,
      "createdAt": "2026-03-25T06:30:00Z",
      "updatedAt": "2026-03-25T06:30:00Z"
    }
  ],
  "total": 100,
  "page": 1,
  "limit": 20
}
```

#### 获取工作流详情

```http
GET /api/v1/workflows/:id
```

**响应**: 完整 Workflow 对象

#### 更新工作流

```http
PUT /api/v1/workflows/:id
```

**请求体**: 部分或完整 Workflow 对象

**响应**: 更新后的 Workflow 对象

#### 删除工作流

```http
DELETE /api/v1/workflows/:id
```

**响应**: `204 No Content`

### 2. 工作流执行

#### 执行工作流

```http
POST /api/v1/workflows/:id/run
```

**请求体**:
```json
{
  "inputs": {
    "query": "你好，我想了解产品价格"
  },
  "async": false,       // 是否异步执行
  "callbackUrl": null   // 异步回调地址
}
```

**响应 (同步)**:
```json
{
  "id": "exec-789",
  "workflowId": "wf-123456",
  "status": "completed",
  "inputs": { "query": "你好，我想了解产品价格" },
  "outputs": { "response": "您好！我们的产品价格..." },
  "nodeStates": {
    "input-1": { "status": "completed", "output": "你好，我想了解产品价格" },
    "llm-1": { "status": "completed", "output": "您好！我们的产品价格..." }
  },
  "startedAt": "2026-03-25T06:30:00Z",
  "completedAt": "2026-03-25T06:30:05Z"
}
```

**响应 (异步)**:
```json
{
  "id": "exec-789",
  "workflowId": "wf-123456",
  "status": "pending",
  "inputs": { "query": "你好，我想了解产品价格" },
  "startedAt": "2026-03-25T06:30:00Z"
}
```

#### 获取执行状态

```http
GET /api/v1/workflows/:id/runs/:executionId
```

**响应**: Execution 对象

#### 获取执行历史

```http
GET /api/v1/workflows/:id/runs?page=1&limit=20
```

**响应**:
```json
{
  "items": [/* Execution 数组 */],
  "total": 50,
  "page": 1,
  "limit": 20
}
```

#### 取消执行

```http
POST /api/v1/workflows/:id/runs/:executionId/cancel
```

**响应**: 更新后的 Execution 对象

### 3. AI 自动生成

#### 根据描述生成工作流

```http
POST /api/v1/workflows/generate
```

**请求体**:
```json
{
  "prompt": "创建一个工作流，接收用户问题，使用 RAG 从知识库检索相关信息，然后用 LLM 生成回答",
  "optimize": true  // 是否优化生成的工作流
}
```

**响应**:
```json
{
  "workflow": {
    "name": "RAG 问答工作流",
    "description": "基于知识库的问答系统",
    "nodes": [/* 自动生成的节点 */],
    "edges": [/* 自动生成的连接 */],
    "variables": { /* 自动识别的变量 */ }
  },
  "explanation": "这个工作流包含3个节点：输入节点接收问题，RAG节点检索相关知识，LLM节点生成回答"
}
```

### 4. 节点类型

#### 获取支持的节点类型

```http
GET /api/v1/workflows/node-types
```

**响应**:
```json
{
  "types": [
    {
      "type": "llm",
      "name": "LLM 调用",
      "description": "调用大语言模型生成文本",
      "icon": "brain",
      "category": "ai",
      "inputs": [{ "name": "prompt", "type": "string", "required": true }],
      "outputs": [{ "name": "response", "type": "string" }],
      "configSchema": {
        "model": { "type": "string", "enum": ["gpt-4", "gpt-3.5", "claude"], "default": "gpt-4" },
        "temperature": { "type": "number", "min": 0, "max": 2, "default": 0.7 },
        "systemPrompt": { "type": "string" }
      }
    },
    {
      "type": "condition",
      "name": "条件分支",
      "description": "根据条件选择不同执行路径",
      "icon": "git-branch",
      "category": "logic",
      "inputs": [{ "name": "value", "type": "any", "required": true }],
      "outputs": [
        { "name": "true", "type": "any" },
        { "name": "false", "type": "any" }
      ],
      "configSchema": {
        "condition": { "type": "string", "description": "条件表达式" }
      }
    }
    // ... 其他节点类型
  ]
}
```

## 错误处理

### 错误响应格式

```json
{
  "error": {
    "code": "WORKFLOW_NOT_FOUND",
    "message": "工作流不存在",
    "details": {
      "workflowId": "wf-123456"
    }
  }
}
```

### 错误码列表

| 错误码 | HTTP状态 | 说明 |
|--------|----------|------|
| WORKFLOW_NOT_FOUND | 404 | 工作流不存在 |
| WORKFLOW_INVALID | 400 | 工作流定义无效 |
| NODE_TYPE_INVALID | 400 | 节点类型无效 |
| EXECUTION_NOT_FOUND | 404 | 执行记录不存在 |
| EXECUTION_FAILED | 500 | 执行失败 |
| EXECUTION_TIMEOUT | 408 | 执行超时 |
| VALIDATION_ERROR | 400 | 参数验证失败 |
| RATE_LIMITED | 429 | 请求过于频繁 |

## WebSocket 实时更新

连接 WebSocket 接收执行状态实时更新：

```javascript
const ws = new WebSocket('wss://api.example.com/ws/workflows');

ws.onopen = () => {
  // 订阅工作流执行更新
  ws.send(JSON.stringify({
    action: 'subscribe',
    workflowId: 'wf-123456',
    executionId: 'exec-789'
  }));
};

ws.onmessage = (event) => {
  const update = JSON.parse(event.data);
  console.log('执行状态更新:', update);
};
```

### 更新消息格式

```json
{
  "type": "execution.update",
  "workflowId": "wf-123456",
  "executionId": "exec-789",
  "data": {
    "nodeId": "llm-1",
    "status": "completed",
    "output": "生成的回答..."
  },
  "timestamp": "2026-03-25T06:30:05Z"
}
```

## 前端集成示例

### React Hook 示例

```typescript
import { useState, useCallback } from 'react';

interface UseWorkflowOptions {
  workflowId: string;
}

export function useWorkflow({ workflowId }: UseWorkflowOptions) {
  const [workflow, setWorkflow] = useState<Workflow | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  // 获取工作流详情
  const fetchWorkflow = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetch(`/api/v1/workflows/${workflowId}`);
      if (!res.ok) throw new Error('Failed to fetch workflow');
      const data = await res.json();
      setWorkflow(data);
    } catch (err) {
      setError(err as Error);
    } finally {
      setLoading(false);
    }
  }, [workflowId]);

  // 执行工作流
  const executeWorkflow = useCallback(async (inputs: Record<string, any>) => {
    const res = await fetch(`/api/v1/workflows/${workflowId}/run`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ inputs, async: false }),
    });
    if (!res.ok) throw new Error('Execution failed');
    return res.json() as Promise<Execution>;
  }, [workflowId]);

  return { workflow, loading, error, fetchWorkflow, executeWorkflow };
}
```

### 可视化编辑器集成

配合 React Flow 使用：

```typescript
import { useNodesState, useEdgesState } from 'reactflow';

function WorkflowEditor({ workflow }: { workflow: Workflow }) {
  const [nodes, setNodes, onNodesChange] = useNodesState(workflow.nodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(workflow.edges);

  // 保存工作流
  const saveWorkflow = async () => {
    const updatedWorkflow = {
      ...workflow,
      nodes,
      edges,
    };

    await fetch(`/api/v1/workflows/${workflow.id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(updatedWorkflow),
    });
  };

  return (
    <ReactFlow
      nodes={nodes}
      edges={edges}
      onNodesChange={onNodesChange}
      onEdgesChange={onEdgesChange}
      nodeTypes={customNodeTypes}
    />
  );
}
```

## 测试环境

- **开发环境**: `http://localhost:8080/api/v1`
- **测试环境**: `https://api-staging.example.com/api/v1`
- **生产环境**: `https://api.example.com/api/v1`

---

**最后更新**: 2026-03-25
**版本**: v1.0.0
