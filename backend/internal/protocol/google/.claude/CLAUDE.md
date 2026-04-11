# Protocol Google 模块

## 模块概述

Google AI 协议适配器，提供与 Google Generative AI (Gemini) 的集成接口。支持文本生成、多模态输入、流式响应等功能。

**核心特性**:
- Gemini API 集成
- 多模态支持 (文本、图片、视频)
- 流式响应
- 函数调用
- 安全设置

## 核心功能

### 1. API 客户端
封装 Google Generative AI API 调用。

**技术实现**:
```go
type GoogleClient struct {
    apiKey string
    model  string
}

func (c *GoogleClient) GenerateContent(ctx context.Context, prompt string) (*Response, error) {
    req := &GenerateContentRequest{
        Contents: []Content{{Parts: []Part{{Text: prompt}}}},
    }
    return c.post("/generateContent", req)
}
```

### 2. 流式处理
支持流式响应，实时返回生成内容。

### 3. 多模态处理
处理文本、图片、视频等多种输入类型。

## 技术架构

### 依赖模块
- Google Generative AI SDK

### 被依赖模块
- backend/internal/workspace: 工作空间服务

### 数据流
```
用户请求 → 协议转换 → Google API → 响应解析 → 返回结果
```

## API 接口

### 内部接口
```go
type GoogleProtocol interface {
    GenerateContent(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error)
    StreamContent(ctx context.Context, req *GenerateRequest) (<-chan *StreamChunk, error)
    CountTokens(ctx context.Context, text string) (int, error)
}
```

## 配置说明

```yaml
google:
  api_key: ${GOOGLE_API_KEY}
  model: gemini-pro
  max_tokens: 8192
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
