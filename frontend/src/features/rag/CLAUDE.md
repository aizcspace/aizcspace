# RAG Module - 知识库模块

> 版本: v1.0 | 更新: 2026-03-29 | 状态: 🔄 开发中

## 模块概述

RAG 模块负责知识库检索增强生成：
- 📚 知识库管理
- 🔍 文档检索
- 🤖 AI 问答

## 目录结构

```
rag/
├── RagPage.tsx                # RAG 主页
├── KnowledgeBase.tsx           # 知识库管理
├── ChatPage.tsx               # 问答界面
├── components/
│   ├── DocumentList.tsx
│   ├── ChatBubble.tsx
│   └── SourceCard.tsx
└── hooks/
    └── useRag.ts
```

## 类型

```typescript
interface KnowledgeBase {
  id: string;
  name: string;
  documents: Document[];
  chunkCount: number;
}

interface ChatMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  sources?: Source[];
}
```

**最后更新**: 2026-03-29
