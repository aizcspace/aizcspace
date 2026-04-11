# Protocol OpenAI 模块

## 模块概述

OpenAI API 协议适配器，提供与 OpenAI GPT 模型的集成接口。支持聊天补全、函数调用、流式响应等功能。

**核心特性**:
- OpenAI API 集成
- 聊天补全
- 函数调用
- 流式响应
- 嵌入向量生成

## 核心功能

### 1. API 客户端
封装 OpenAI API 调用。

**技术实现**:
```go
type OpenAIClient struct {
    apiKey  string
    baseURL string
}

func (c *OpenAIClient) CreateChatCompletion(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
    return c.post("/chat/completions", req)
}
```

### 2. 函数调用
支持 OpenAI 函数调用功能。

### 3. 流式处理
实现流式响应处理。

## 技术架构

### 依赖模块
- OpenAI Go SDK

### 被依赖模块
- backend/internal/workspace: 工作空间服务

### 数据流
```
用户请求 → 协议转换 → OpenAI API → 响应解析 → 返回结果
```

## API 接口

### 内部接口
```go
type OpenAIProtocol interface {
    CreateChatCompletion(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
    StreamChatCompletion(ctx context.Context, req *ChatRequest) (<-chan *StreamChunk, error)
    CreateEmbedding(ctx context.Context, text string) ([]float64, error)
}
```

## 配置说明

```yaml
openai:
  api_key: ${OPENAI_API_KEY}
  model: gpt-4
  max_tokens: 4096
  temperature: 0.7
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
