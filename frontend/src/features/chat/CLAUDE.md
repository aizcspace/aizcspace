# Conversational AI Module - 对话AI模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

Conversational AI 模块负责对话式 AI 交互：
- 💬 Chat 界面
- 🤖 AI 模型切换
- 📝 对话历史

## 目录结构

```
chat/
├── ChatPage.tsx              # 聊天主页
├── ChatWindow.tsx            # 聊天窗口
├── components/
│   ├── MessageBubble.tsx     # 消息气泡
│   ├── InputArea.tsx         # 输入区
│   ├── ModelSelector.tsx     # 模型选择
│   └── SessionList.tsx        # 会话列表
└── hooks/
    ├── useChat.ts
    └── useAIChat.ts
```

## 核心类型

```typescript
interface ChatMessage {
  id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  model?: string;
  timestamp: number;
  attachments?: Attachment[];
}

interface ChatSession {
  id: string;
  title: string;
  messages: ChatMessage[];
  model: string;
  createdAt: number;
  updatedAt: number;
}

interface Attachment {
  type: 'image' | 'file' | 'code';
  url: string;
  name: string;
}
```

## 状态管理

```typescript
interface ChatState {
  sessions: ChatSession[];
  currentSession: ChatSession | null;
  isLoading: boolean;
  error: string | null;
}
```

## API

```typescript
// 消息 API
POST /chat/messages        # 发送消息
GET  /chat/sessions        # 会话列表
POST /chat/sessions        # 创建会话
DELETE /chat/sessions/:id   # 删除会话
```

**最后更新**: 2026-03-29
**版本**: v1.0.0
