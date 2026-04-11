# AIZC API 规范

## 概述

AIZC前端与后端对接的完整API规范。

## 基础URL

```
https://api.aizcspace.com/api/v1/aizc
WebSocket: wss://api.aizcspace.com/ws/aizc
```

## 认证

所有请求需要携带JWT Token：

```http
Authorization: Bearer <jwt_token>
```

## API端点

### 1. 会话管理

#### 创建会话
```http
POST /api/v1/aizc/sessions
Content-Type: application/json

{
  "workbench_type": "dev",
  "model_preference": "claude-4-opus",
  "metadata": {}
}

Response:
{
  "session_id": "sess_abc123",
  "user_id": "user_xyz789",
  "workbench_type": "dev",
  "selected_model": "claude-4-opus",
  "available_skills": ["code.generate", "code.review", ...],
  "expires_at": 1712345678
}
```

#### 获取会话
```http
GET /api/v1/aizc/sessions/{session_id}
```

#### 刷新会话
```http
POST /api/v1/aizc/sessions/{session_id}/refresh
```

#### 删除会话
```http
DELETE /api/v1/aizc/sessions/{session_id}
```

### 2. 工作台管理

#### 列出工作台
```http
GET /api/v1/aizc/workbenches

Response:
[
  {
    "type": "dev",
    "name": "Development Workbench",
    "description": "Code development environment",
    "version": "3.0.0",
    "capabilities": ["code.generate", "code.review", ...],
    "connected": true
  }
]
```

#### 连接工作台
```http
POST /api/v1/aizc/sessions/{session_id}/workbenches/{workbench_type}/connect

{
  "project_root": "/path/to/project"
}

Response:
{
  "success": true,
  "workbench_type": "dev",
  "connected": true
}
```

#### 断开工作台
```http
POST /api/v1/aizc/sessions/{session_id}/workbenches/{workbench_type}/disconnect
```

#### 获取工作台能力
```http
GET /api/v1/aizc/sessions/{session_id}/workbenches/{workbench_type}/capabilities
```

### 3. 聊天对话

#### 发送消息（非流式）
```http
POST /api/v1/aizc/sessions/{session_id}/chat
Content-Type: application/json

{
  "role": "user",
  "content": "帮我写一个React组件",
  "attachments": []
}

Response:
{
  "id": "msg_123",
  "role": "assistant",
  "content": "好的，这是一个React组件...",
  "timestamp": 1712345678
}
```

#### 获取聊天历史
```http
GET /api/v1/aizc/sessions/{session_id}/chat?limit=50
```

### 4. 任务管理

#### 提交任务
```http
POST /api/v1/aizc/sessions/{session_id}/tasks
Content-Type: application/json

{
  "description": "设计一个用户认证系统",
  "strategy": "auto",
  "params": {}
}

Response:
{
  "task_id": "task_abc123",
  "status": "pending",
  "description": "设计一个用户认证系统",
  "strategy": "auto",
  "created_at": 1712345678
}
```

#### 获取任务
```http
GET /api/v1/aizc/sessions/{session_id}/tasks/{task_id}
```

#### 获取任务结果
```http
GET /api/v1/aizc/sessions/{session_id}/tasks/{task_id}/result
```

#### 列出任务
```http
GET /api/v1/aizc/sessions/{session_id}/tasks?status=running
```

#### 取消任务
```http
POST /api/v1/aizc/sessions/{session_id}/tasks/{task_id}/cancel
```

### 5. 工作台命令

#### 执行命令
```http
POST /api/v1/aizc/sessions/{session_id}/workbenches/{workbench_type}/execute
Content-Type: application/json

{
  "command": "code.generate",
  "payload": {
    "filepath": "src/components/Button.tsx",
    "description": "创建一个按钮组件"
  },
  "workbench_type": "dev",
  "timeout_seconds": 60
}

Response:
{
  "success": true,
  "message": "代码已生成",
  "output": "生成的代码...",
  "files_affected": ["src/components/Button.tsx"]
}
```

### 6. 代码相关（开发工作台）

#### 代码生成
```http
POST /api/v1/aizc/sessions/{session_id}/code/generate
Content-Type: application/json

{
  "description": "创建一个React按钮组件",
  "filepath": "src/components/Button.tsx",
  "language": "typescript"
}

Response:
{
  "code": "import React...",
  "filepath": "src/components/Button.tsx",
  "explanation": "这是一个使用Tailwind的按钮组件..."
}
```

#### 代码审查
```http
POST /api/v1/aizc/sessions/{session_id}/code/review
Content-Type: application/json

{
  "filepath": "src/App.tsx",
  "code": "const App = () => {...}",
  "language": "typescript"
}

Response:
[
  {
    "file": "src/App.tsx",
    "line": 10,
    "severity": "warning",
    "category": "best_practice",
    "message": "建议使用useMemo优化",
    "suggestion": "const value = useMemo(...)"
  }
]
```

#### 代码补全
```http
POST /api/v1/aizc/sessions/{session_id}/code/complete
Content-Type: application/json

{
  "code": "const Button = ({ label }) => {\n  return <",
  "language": "typescript",
  "cursor_position": 42
}

Response:
[
  {
    "text": "button className=\"btn\">{label}</button>",
    "confidence": 0.95,
    "context_before": "const Button = ({ label }) => {\n  return <",
    "context_after": ";\n}"
  }
]
```

#### 解释代码
```http
POST /api/v1/aizc/sessions/{session_id}/code/explain
Content-Type: application/json

{
  "code": "const memoizedValue = useMemo(...)",
  "language": "typescript"
}

Response:
{
  "explanation": "useMemo是一个React Hook，用于缓存计算结果...",
  "key_points": ["性能优化", "依赖数组", "缓存机制"]
}
```

### 7. 量化相关（量化工作台）

#### 运行回测
```http
POST /api/v1/aizc/sessions/{session_id}/quant/backtest
Content-Type: application/json

{
  "strategy": "dual_ma",
  "params": {
    "short_window": 5,
    "long_window": 20
  }
}

Response:
{
  "task_id": "task_backtest_123",
  "status": "pending"
}
```

#### 获取回测结果
```http
GET /api/v1/aizc/sessions/{session_id}/quant/backtest/{task_id}
```

### 8. 视频相关（视频工作台）

#### 提交视频处理任务
```http
POST /api/v1/aizc/sessions/{session_id}/video/process
Content-Type: application/json

{
  "operation": "transcode",
  "input_file": "/path/to/video.mp4",
  "params": {
    "format": "mp4",
    "resolution": "1080p"
  }
}
```

### 9. 电商相关（电商工作台）

#### 分析商品
```http
GET /api/v1/aizc/sessions/{session_id}/ecommerce/products/{product_id}/analyze
```

#### 生成商品描述
```http
POST /api/v1/aizc/sessions/{session_id}/ecommerce/generate-description
Content-Type: application/json

{
  "name": "iPhone 15 Pro",
  "category": "电子产品",
  "features": ["钛金属", "A17芯片", "48MP相机"]
}

Response:
{
  "description": "全新iPhone 15 Pro采用钛金属设计...",
  "keywords": ["钛金属", "A17", "Pro"],
  "title_options": ["iPhone 15 Pro 钛金属版", "苹果15 Pro旗舰"]
}
```

### 10. 模型管理

#### 列出可用模型
```http
GET /api/v1/aizc/models

Response:
[
  {
    "id": "claude-4-opus",
    "name": "Claude 4 Opus",
    "provider": "anthropic",
    "capabilities": ["code", "chat", "analysis"],
    "available": true
  }
]
```

#### 获取使用统计
```http
GET /api/v1/aizc/sessions/{session_id}/usage

Response:
{
  "total_tokens": 15000,
  "total_requests": 50,
  "tokens_by_model": {
    "claude-4-opus": 10000,
    "gpt-4": 5000
  }
}
```

## WebSocket协议

### 连接

```
wss://api.aizcspace.com/ws/aizc?session_id={session_id}
```

### 消息格式

#### 客户端发送

**流式聊天消息**
```json
{
  "type": "chat_stream",
  "data": {
    "role": "user",
    "content": "帮我优化这段代码",
    "attachments": [],
    "timestamp": 1712345678
  }
}
```

**流式命令执行**
```json
{
  "type": "execute_stream",
  "data": {
    "workbench_type": "dev",
    "command": "code.generate",
    "payload": {
      "description": "创建一个函数"
    },
    "timeout_seconds": 60
  }
}
```

**订阅任务更新**
```json
{
  "type": "subscribe_task",
  "data": {
    "task_id": "task_abc123"
  }
}
```

**取消流式请求**
```json
{
  "type": "cancel",
  "data": {}
}
```

**心跳**
```json
{
  "type": "ping",
  "data": {}
}
```

#### 服务端响应

**数据块**
```json
{
  "type": "chunk",
  "data": "这是生成的"
}
```

**完成**
```json
{
  "type": "complete",
  "data": "完整的响应内容",
  "message": {
    "id": "msg_123",
    "role": "assistant",
    "content": "完整的响应内容",
    "timestamp": 1712345678
  }
}
```

**错误**
```json
{
  "type": "error",
  "error": "请求超时"
}
```

## 错误码

| 状态码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源不存在 |
| 409 | 会话已过期 |
| 429 | 请求过于频繁 |
| 500 | 服务器内部错误 |
| 503 | 服务不可用 |

## 前端使用示例

```typescript
import { useAIZC, useAIZCCodeAssistant } from '@/features/console/aizc';

// 在组件中使用
function MyWorkbenchComponent() {
  const { 
    isConnected, 
    messages, 
    sendStreamMessage,
    submitTask 
  } = useAIZC({
    workbenchType: 'dev',
    autoConnect: true
  });

  const { generateCode, reviewCode } = useAIZCCodeAssistant({
    workbenchType: 'dev'
  });

  const handleGenerate = async () => {
    const code = await generateCode(
      '创建一个React按钮组件',
      'src/components/Button.tsx',
      'typescript'
    );
  };

  return (
    <div>
      <button onClick={handleGenerate}>
        生成代码
      </button>
    </div>
  );
}
```

## 实现状态

### 前端 ✅ 已完成
- [x] HTTP客户端 (aizcApi.ts)
- [x] WebSocket管理器 (aizcWebSocket.ts)
- [x] React Hooks (useAIZC, useAIZCCodeAssistant)
- [x] AICodeAssistant组件更新

### 后端 ⏳ 待实现
- [ ] 会话管理API
- [ ] 聊天对话API
- [ ] 流式响应WebSocket
- [ ] 任务管理API
- [ ] 工作台命令路由
- [ ] 代码相关API
- [ ] 量化/视频/电商专用API
