# MCP Protocol - Model Context Protocol 协议实现

> MCP (Model Context Protocol) 协议适配器，支持 Claude Desktop 等 MCP 客户端

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **MCP SDK**: `../../../references/mcp/`
  - 核心文件: `mcp/server/server.py` - MCP 服务器实现
  - 核心文件: `mcp/client/client.py` - MCP 客户端实现
  - 核心文件: `mcp/types.py` - MCP 类型定义
  - 核心文件: `mcp/server/stdio.py` - Stdio 传输层
  - 用途: Model Context Protocol 标准实现

- **MCP TypeScript SDK**: `../../../references/mcp-typescript/`
  - 核心文件: `src/server/index.ts` - TypeScript 服务器
  - 核心文件: `src/client/index.ts` - TypeScript 客户端
  - 核心文件: `src/types.ts` - 类型定义
  - 用途: TypeScript MCP 实现参考

### 辅助参考
- **Claude Desktop**: Anthropic 官方 MCP 客户端
  - 用途: MCP 协议的实际应用场景
  - 配置: `claude_desktop_config.json`

- **MCP Servers**: `../../../references/mcp-servers/`
  - 核心文件: `src/filesystem/index.ts` - 文件系统服务器
  - 核心文件: `src/postgres/index.ts` - PostgreSQL 服务器
  - 用途: MCP 服务器实现示例

### 架构对比

**MCP SDK 架构**:
```
MCP SDK:
├── Server (服务器)
│   ├── Request Handler (请求处理器)
│   ├── Tool Registry (工具注册表)
│   ├── Resource Registry (资源注册表)
│   ├── Prompt Registry (提示注册表)
│   └── Transport Layer (传输层)
│       ├── Stdio Transport (标准输入输出)
│       └── SSE Transport (服务器发送事件)
├── Client (客户端)
│   ├── Connection Manager (连接管理器)
│   ├── Request/Response (请求/响应)
│   ├── Tool Calling (工具调用)
│   └── Resource Reading (资源读取)
├── Protocol (协议)
│   ├── JSON-RPC 2.0 (JSON-RPC 2.0)
│   ├── Initialize (初始化)
│   ├── Sampling (采样)
│   ├── Tools (工具)
│   ├── Resources (资源)
│   └── Prompts (提示)
└── Types (类型)
    ├── Request/Response Types (请求/响应类型)
    ├── Tool Types (工具类型)
    ├── Resource Types (资源类型)
    └── Error Types (错误类型)
```

**GAAS MCP Adapter 适配**:
```
GAAS MCP Adapter:
├── Adapter Implementation - 参考 MCP SDK
│   ├── NewAdapter() (创建适配器)
│   ├── Chat() (聊天) - 映射到 sampling/createMessage
│   ├── Stream() (流式) - 映射到流式采样
│   ├── ListModels() (列出模型) - 映射到 prompts/list
│   └── Close() (关闭)
├── Client Wrapper - 参考 MCP Client
│   ├── MCPClient (MCP 客户端)
│   ├── Initialize() (初始化握手)
│   ├── CreateMessage() (创建消息)
│   ├── ListTools() (列出工具)
│   ├── CallTool() (调用工具)
│   ├── ListResources() (列出资源)
│   └── ReadResource() (读取资源)
├── Transport Layer - 参考 MCP Transport
│   ├── Stdio Transport (标准输入输出传输)
│   │   ├── Process Management (进程管理)
│   │   ├── Stdin/Stdout Pipes (标准输入输出管道)
│   │   └── Line-based Protocol (基于行的协议)
│   └── SSE Transport (SSE 传输)
│       ├── HTTP Client (HTTP 客户端)
│       ├── Event Stream Parser (事件流解析器)
│       └── Reconnection Logic (重连逻辑)
├── Type Conversion - GAAS 扩展
│   ├── Protocol → MCP (协议转 MCP)
│   │   ├── ChatRequest → SamplingRequest
│   │   ├── Message → SamplingMessage
│   │   └── Tool → FunctionDeclaration
│   └── MCP → Protocol (MCP 转协议)
│       ├── SamplingResponse → ChatResponse
│       ├── ContentBlock → Message
│       └── Usage → Usage
├── Server Implementation - GAAS 扩展
│   ├── GAAS MCP Server (GAAS MCP 服务器)
│   ├── Tool Registration (工具注册)
│   │   ├── search_models (搜索模型)
│   │   ├── deploy_model (部署模型)
│   │   └── get_earnings (获取收益)
│   └── Resource Registration (资源注册)
│       ├── gaas://models (模型列表)
│       ├── gaas://miners (矿工列表)
│       └── gaas://workflows (工作流列表)
└── Extensions - GAAS 创新
    ├── GAAS Platform Integration (GAAS 平台集成)
    ├── Multi-tenant Support (多租户支持)
    ├── Authentication (认证)
    └── Rate Limiting (限流)
```

### 代码示例

参考 `mcp/server/server.py:100-200`:
```go
// MCP 适配器实现（参考 MCP Server）
package mcp

import (
    "context"
    "github.com/your-org/gaas-platform/backend/internal/protocol"
)

type MCPAdapter struct {
    client *MCPClient
    config *Config
}

// NewAdapter 创建 MCP 适配器（参考 MCP Client）
func NewAdapter(config map[string]interface{}) (protocol.Adapter, error) {
    cfg, err := parseConfig(config)
    if err != nil {
        return nil, err
    }

    // 创建 MCP 客户端（参考 MCP SDK Client）
    client, err := NewMCPClient(cfg)
    if err != nil {
        return nil, err
    }

    return &MCPAdapter{
        client: client,
        config: cfg,
    }, nil
}

// Chat 实现（参考 MCP sampling/createMessage）
func (a *MCPAdapter) Chat(ctx context.Context, req *protocol.ChatRequest) (*protocol.ChatResponse, error) {
    // 1. 转换为 MCP Sampling 请求（参考 MCP Types）
    mcpReq := &SamplingRequest{
        Messages:    convertMessages(req.Messages),
        ModelPreferences: &ModelPreferences{
            Hints: []ModelHint{
                {Name: req.Model},
            },
        },
        SystemPrompt: extractSystemPrompt(req.Messages),
        MaxTokens:    req.MaxTokens,
    }

    // 2. 调用 MCP sampling API（参考 MCP Protocol）
    mcpResp, err := a.client.CreateMessage(ctx, mcpReq)
    if err != nil {
        return nil, err
    }

    // 3. 转换为统一响应格式
    resp := &protocol.ChatResponse{
        ID:    mcpResp.ID,
        Model: mcpResp.Model,
        Choices: []*protocol.Choice{
            {
                Index: 0,
                Message: &protocol.Message{
                    Role:    "assistant",
                    Content: mcpResp.Content.Text,
                },
                FinishReason: string(mcpResp.StopReason),
            },
        },
        Usage: &protocol.Usage{
            PromptTokens:     mcpResp.Usage.InputTokens,
            CompletionTokens: mcpResp.Usage.OutputTokens,
            TotalTokens:      mcpResp.Usage.InputTokens + mcpResp.Usage.OutputTokens,
        },
    }

    return resp, nil
}
```

参考 `mcp/client/client.py:50-150`:
```go
// MCP 客户端实现（参考 MCP Client）
type MCPClient struct {
    transport Transport
    nextID    int64
}

func NewMCPClient(config *Config) (*MCPClient, error) {
    var transport Transport
    var err error

    // 根据配置选择传输层（参考 MCP Transport）
    switch config.Transport {
    case "stdio":
        transport, err = NewStdioTransport(config.Command, config.Args, config.Env)
    case "sse":
        transport, err = NewSSETransport(config.ServerURL)
    default:
        return nil, fmt.Errorf("unsupported transport: %s", config.Transport)
    }

    if err != nil {
        return nil, err
    }

    client := &MCPClient{
        transport: transport,
    }

    // 初始化连接（参考 MCP Initialize Protocol）
    if err := client.initialize(context.Background()); err != nil {
        return nil, err
    }

    return client, nil
}

// initialize 初始化 MCP 连接（参考 MCP Initialize）
func (c *MCPClient) initialize(ctx context.Context) error {
    req := &JSONRPCRequest{
        JSONRPC: "2.0",
        ID:      c.nextID,
        Method:  "initialize",
        Params: map[string]interface{}{
            "protocolVersion": "2024-11-05",
            "capabilities": map[string]interface{}{
                "sampling": map[string]interface{}{},
            },
            "clientInfo": map[string]interface{}{
                "name":    "gaas-platform",
                "version": "1.0.0",
            },
        },
    }
    c.nextID++

    resp, err := c.call(ctx, req)
    if err != nil {
        return err
    }

    if resp.Error != nil {
        return fmt.Errorf("initialize failed: %s", resp.Error.Message)
    }

    return nil
}
```

参考 `mcp/server/stdio.py:100-200`:
```go
// Stdio 传输层实现（参考 MCP Stdio Transport）
type StdioTransport struct {
    cmd    *exec.Cmd
    stdin  io.WriteCloser
    stdout io.ReadCloser
    stderr io.ReadCloser
    mu     sync.Mutex
    reader *bufio.Reader
}

func NewStdioTransport(command string, args []string, env map[string]string) (*StdioTransport, error) {
    // 1. 创建子进程（参考 MCP Stdio）
    cmd := exec.Command(command, args...)

    // 2. 设置环境变量
    if env != nil {
        for k, v := range env {
            cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
        }
    }

    // 3. 创建管道（参考 MCP Stdio Pipes）
    stdin, err := cmd.StdinPipe()
    if err != nil {
        return nil, err
    }

    stdout, err := cmd.StdoutPipe()
    if err != nil {
        return nil, err
    }

    stderr, err := cmd.StderrPipe()
    if err != nil {
        return nil, err
    }

    // 4. 启动进程
    if err := cmd.Start(); err != nil {
        return nil, err
    }

    transport := &StdioTransport{
        cmd:    cmd,
        stdin:  stdin,
        stdout: stdout,
        stderr: stderr,
        reader: bufio.NewReader(stdout),
    }

    // 5. 启动 stderr 读取协程
    go transport.readStderr()

    return transport, nil
}

// Send 发送请求并接收响应（参考 MCP Line-based Protocol）
func (t *StdioTransport) Send(ctx context.Context, data []byte) ([]byte, error) {
    t.mu.Lock()
    defer t.mu.Unlock()

    // 1. 写入请求（每行一个 JSON-RPC 消息）
    if _, err := t.stdin.Write(data); err != nil {
        return nil, err
    }
    if _, err := t.stdin.Write([]byte("\n")); err != nil {
        return nil, err
    }

    // 2. 读取响应（一行）
    line, err := t.reader.ReadBytes('\n')
    if err != nil {
        return nil, err
    }

    return line, nil
}
```

### 核心创新

**相比 MCP SDK 的扩展**:
1. **统一协议接口**: 实现 GAAS 统一的 Adapter 接口，可与 OpenAI、Google AI 等协议无缝切换
2. **GAAS 平台集成**: 提供 GAAS 特有的工具和资源（模型搜索、矿工管理、工作流等）
3. **多租户支持**: 支持多用户隔离的 MCP 服务器
4. **认证和授权**: 集成 GAAS 认证系统，保护 MCP 资源
5. **双向通信**: 既可作为 MCP 客户端调用外部服务器，也可作为 MCP 服务器提供服务
6. **Go 原生实现**: 使用 Go 语言实现，性能更高，部署更简单
7. **错误映射**: 将 MCP JSON-RPC 错误映射为统一错误类型

## 项目概述

MCP Protocol 是 GAAS Platform 对 Model Context Protocol 的实现，允许平台作为 MCP 服务器提供 AI 服务。MCP 是 Anthropic 开发的开放协议，用于在 AI 应用和外部数据源/工具之间建立标准化连接。

### 核心价值

- 🔌 **标准协议** - 遵循 MCP 官方规范
- 🛠️ **工具支持** - 支持 MCP Tools 和 Resources
- 📦 **资源管理** - 提供文件、数据库等资源访问
- 🔄 **实时更新** - 支持资源变更通知
- 🎯 **Claude 集成** - 完美集成 Claude Desktop

### 参考资源

- **MCP 官方文档**: https://modelcontextprotocol.io/
- **MCP 规范**: https://spec.modelcontextprotocol.io/
- **Claude Desktop**: https://claude.ai/download

## 技术栈

- **语言**: Go 1.23+
- **协议**: JSON-RPC 2.0 over stdio/HTTP
- **传输**: stdio, SSE (Server-Sent Events)
- **序列化**: encoding/json

## 项目结构

```
mcp/
├── adapter.go              # MCP 适配器实现
├── client.go               # MCP 客户端
├── server.go               # MCP 服务器
├── types.go                # MCP 类型定义
├── transport.go            # 传输层实现
├── tools.go                # 工具管理
├── resources.go            # 资源管理
└── CLAUDE.md               # 本文档
```

## 核心功能

### 1. MCP 适配器 ⭐⭐⭐

**功能描述**: 实现 protocol.Adapter 接口，提供 MCP 协议支持

**实现** (`adapter.go`):
```go
package mcp

import (
	"context"
	"github.com/your-org/gaas-platform/backend/internal/protocol"
)

type MCPAdapter struct {
	client *MCPClient
	config *Config
}

type Config struct {
	ServerURL string
	Transport string // stdio, sse
	Command   string // for stdio transport
	Args      []string
	Env       map[string]string
}

func NewAdapter(config map[string]interface{}) (protocol.Adapter, error) {
	cfg, err := parseConfig(config)
	if err != nil {
		return nil, err
	}

	client, err := NewMCPClient(cfg)
	if err != nil {
		return nil, err
	}

	return &MCPAdapter{
		client: client,
		config: cfg,
	}, nil
}

func (a *MCPAdapter) Chat(ctx context.Context, req *protocol.ChatRequest) (*protocol.ChatResponse, error) {
	// 1. 转换为 MCP 请求格式
	mcpReq := &SamplingRequest{
		Messages:    convertMessages(req.Messages),
		ModelPreferences: &ModelPreferences{
			Hints: []ModelHint{
				{Name: req.Model},
			},
		},
		SystemPrompt: extractSystemPrompt(req.Messages),
		MaxTokens:    req.MaxTokens,
	}

	// 2. 调用 MCP sampling API
	mcpResp, err := a.client.CreateMessage(ctx, mcpReq)
	if err != nil {
		return nil, err
	}

	// 3. 转换为统一响应格式
	resp := &protocol.ChatResponse{
		ID:    mcpResp.ID,
		Model: mcpResp.Model,
		Choices: []*protocol.Choice{
			{
				Index: 0,
				Message: &protocol.Message{
					Role:    "assistant",
					Content: mcpResp.Content.Text,
				},
				FinishReason: string(mcpResp.StopReason),
			},
		},
		Usage: &protocol.Usage{
			PromptTokens:     mcpResp.Usage.InputTokens,
			CompletionTokens: mcpResp.Usage.OutputTokens,
			TotalTokens:      mcpResp.Usage.InputTokens + mcpResp.Usage.OutputTokens,
		},
	}

	return resp, nil
}

func (a *MCPAdapter) Stream(ctx context.Context, req *protocol.ChatRequest) (protocol.ChatStream, error) {
	// MCP 支持流式响应
	mcpReq := &SamplingRequest{
		Messages: convertMessages(req.Messages),
		// ...
	}

	stream, err := a.client.CreateMessageStream(ctx, mcpReq)
	if err != nil {
		return nil, err
	}

	return &MCPStream{
		stream: stream,
	}, nil
}

func (a *MCPAdapter) ListModels(ctx context.Context) ([]*protocol.Model, error) {
	// MCP 通过 prompts/list 获取可用模型
	prompts, err := a.client.ListPrompts(ctx)
	if err != nil {
		return nil, err
	}

	models := make([]*protocol.Model, 0, len(prompts))
	for _, prompt := range prompts {
		models = append(models, &protocol.Model{
			ID:          prompt.Name,
			Name:        prompt.Name,
			Description: prompt.Description,
			Provider:    "mcp",
		})
	}

	return models, nil
}

func (a *MCPAdapter) Name() string {
	return "mcp"
}

func (a *MCPAdapter) Close() error {
	return a.client.Close()
}
```

### 2. MCP 客户端 ⭐⭐⭐

**功能描述**: 实现 MCP 客户端，支持 stdio 和 SSE 传输

**实现** (`client.go`):
```go
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

type MCPClient struct {
	transport Transport
	nextID    int64
}

func NewMCPClient(config *Config) (*MCPClient, error) {
	var transport Transport
	var err error

	switch config.Transport {
	case "stdio":
		transport, err = NewStdioTransport(config.Command, config.Args, config.Env)
	case "sse":
		transport, err = NewSSETransport(config.ServerURL)
	default:
		return nil, fmt.Errorf("unsupported transport: %s", config.Transport)
	}

	if err != nil {
		return nil, err
	}

	client := &MCPClient{
		transport: transport,
	}

	// 初始化连接
	if err := client.initialize(context.Background()); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *MCPClient) initialize(ctx context.Context) error {
	req := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      c.nextID,
		Method:  "initialize",
		Params: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"sampling": map[string]interface{}{},
			},
			"clientInfo": map[string]interface{}{
				"name":    "gaas-platform",
				"version": "1.0.0",
			},
		},
	}
	c.nextID++

	resp, err := c.call(ctx, req)
	if err != nil {
		return err
	}

	if resp.Error != nil {
		return fmt.Errorf("initialize failed: %s", resp.Error.Message)
	}

	return nil
}

func (c *MCPClient) CreateMessage(ctx context.Context, req *SamplingRequest) (*SamplingResponse, error) {
	rpcReq := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      c.nextID,
		Method:  "sampling/createMessage",
		Params:  req,
	}
	c.nextID++

	rpcResp, err := c.call(ctx, rpcReq)
	if err != nil {
		return nil, err
	}

	if rpcResp.Error != nil {
		return nil, fmt.Errorf("createMessage failed: %s", rpcResp.Error.Message)
	}

	var resp SamplingResponse
	if err := json.Unmarshal(rpcResp.Result, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *MCPClient) CreateMessageStream(ctx context.Context, req *SamplingRequest) (*MCPMessageStream, error) {
	// 实现流式响应
	return &MCPMessageStream{
		// ...
	}, nil
}

func (c *MCPClient) ListTools(ctx context.Context) ([]*Tool, error) {
	rpcReq := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      c.nextID,
		Method:  "tools/list",
	}
	c.nextID++

	rpcResp, err := c.call(ctx, rpcReq)
	if err != nil {
		return nil, err
	}

	var result struct {
		Tools []*Tool `json:"tools"`
	}
	if err := json.Unmarshal(rpcResp.Result, &result); err != nil {
		return nil, err
	}

	return result.Tools, nil
}

func (c *MCPClient) CallTool(ctx context.Context, name string, arguments map[string]interface{}) (*ToolResult, error) {
	rpcReq := &JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      c.nextID,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      name,
			"arguments": arguments,
		},
	}
	c.nextID++

	rpcResp, err := c.call(ctx, rpcReq)
	if err != nil {
		return nil, err
	}

	var result ToolResult
	if err := json.Unmarshal(rpcResp.Result, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *MCPClient) call(ctx context.Context, req *JSONRPCRequest) (*JSONRPCResponse, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	respData, err := c.transport.Send(ctx, data)
	if err != nil {
		return nil, err
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal(respData, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (c *MCPClient) Close() error {
	return c.transport.Close()
}
```

### 3. MCP 类型定义 ⭐⭐⭐

**功能描述**: 定义 MCP 协议的数据类型

**实现** (`types.go`):
```go
package mcp

import "encoding/json"

// JSON-RPC 2.0 类型
type JSONRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// MCP Sampling 类型
type SamplingRequest struct {
	Messages         []*SamplingMessage `json:"messages"`
	ModelPreferences *ModelPreferences  `json:"modelPreferences,omitempty"`
	SystemPrompt     string             `json:"systemPrompt,omitempty"`
	IncludeContext   string             `json:"includeContext,omitempty"`
	Temperature      float32            `json:"temperature,omitempty"`
	MaxTokens        int                `json:"maxTokens"`
	StopSequences    []string           `json:"stopSequences,omitempty"`
	Metadata         map[string]string  `json:"metadata,omitempty"`
}

type SamplingMessage struct {
	Role    string         `json:"role"` // user, assistant
	Content MessageContent `json:"content"`
}

type MessageContent struct {
	Type string `json:"type"` // text, image
	Text string `json:"text,omitempty"`
	Data string `json:"data,omitempty"` // base64 for image
	MimeType string `json:"mimeType,omitempty"`
}

type ModelPreferences struct {
	Hints            []ModelHint `json:"hints,omitempty"`
	CostPriority     float32     `json:"costPriority,omitempty"`
	SpeedPriority    float32     `json:"speedPriority,omitempty"`
	IntelligencePriority float32 `json:"intelligencePriority,omitempty"`
}

type ModelHint struct {
	Name string `json:"name,omitempty"`
}

type SamplingResponse struct {
	ID         string      `json:"id"`
	Model      string      `json:"model"`
	Role       string      `json:"role"`
	Content    ContentBlock `json:"content"`
	StopReason StopReason  `json:"stopReason"`
	Usage      Usage       `json:"usage"`
}

type ContentBlock struct {
	Type string `json:"type"` // text
	Text string `json:"text"`
}

type StopReason string

const (
	StopReasonEndTurn      StopReason = "endTurn"
	StopReasonMaxTokens    StopReason = "maxTokens"
	StopReasonStopSequence StopReason = "stopSequence"
)

type Usage struct {
	InputTokens  int `json:"inputTokens"`
	OutputTokens int `json:"outputTokens"`
}

// MCP Tools 类型
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

type ToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// MCP Resources 类型
type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

type ResourceContents struct {
	URI      string         `json:"uri"`
	MimeType string         `json:"mimeType,omitempty"`
	Text     string         `json:"text,omitempty"`
	Blob     string         `json:"blob,omitempty"` // base64
}

// MCP Prompts 类型
type Prompt struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}
```

### 4. 传输层实现 ⭐⭐

**功能描述**: 实现 stdio 和 SSE 传输

**Stdio 传输** (`transport.go`):
```go
package mcp

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

type Transport interface {
	Send(ctx context.Context, data []byte) ([]byte, error)
	Close() error
}

type StdioTransport struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	stderr io.ReadCloser
	mu     sync.Mutex
	reader *bufio.Reader
}

func NewStdioTransport(command string, args []string, env map[string]string) (*StdioTransport, error) {
	cmd := exec.Command(command, args...)

	// 设置环境变量
	if env != nil {
		for k, v := range env {
			cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
		}
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	transport := &StdioTransport{
		cmd:    cmd,
		stdin:  stdin,
		stdout: stdout,
		stderr: stderr,
		reader: bufio.NewReader(stdout),
	}

	// 启动 stderr 读取协程
	go transport.readStderr()

	return transport, nil
}

func (t *StdioTransport) Send(ctx context.Context, data []byte) ([]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// 写入请求
	if _, err := t.stdin.Write(data); err != nil {
		return nil, err
	}
	if _, err := t.stdin.Write([]byte("\n")); err != nil {
		return nil, err
	}

	// 读取响应
	line, err := t.reader.ReadBytes('\n')
	if err != nil {
		return nil, err
	}

	return line, nil
}

func (t *StdioTransport) readStderr() {
	scanner := bufio.NewScanner(t.stderr)
	for scanner.Scan() {
		// 记录 stderr 输出
		fmt.Printf("[MCP stderr] %s\n", scanner.Text())
	}
}

func (t *StdioTransport) Close() error {
	t.stdin.Close()
	t.stdout.Close()
	t.stderr.Close()
	return t.cmd.Wait()
}
```

## 使用示例

### 1. 配置 MCP 适配器

```go
config := map[string]interface{}{
	"transport": "stdio",
	"command":   "npx",
	"args":      []string{"-y", "@modelcontextprotocol/server-filesystem", "/path/to/data"},
	"env": map[string]string{
		"NODE_ENV": "production",
	},
}

adapter, err := protocol.Get("mcp", config)
if err != nil {
	log.Fatal(err)
}
defer adapter.Close()
```

### 2. 使用 MCP Tools

```go
// 列出可用工具
tools, err := mcpClient.ListTools(ctx)
for _, tool := range tools {
	fmt.Printf("Tool: %s - %s\n", tool.Name, tool.Description)
}

// 调用工具
result, err := mcpClient.CallTool(ctx, "read_file", map[string]interface{}{
	"path": "/path/to/file.txt",
})
```

### 3. 访问 MCP Resources

```go
// 列出资源
resources, err := mcpClient.ListResources(ctx)

// 读取资源内容
contents, err := mcpClient.ReadResource(ctx, "file:///path/to/file.txt")
```

## 开发要点

### 1. MCP 服务器配置

在 Claude Desktop 中配置 MCP 服务器 (`claude_desktop_config.json`):
```json
{
  "mcpServers": {
    "gaas-platform": {
      "command": "gaas-mcp-server",
      "args": ["--config", "/path/to/config.yaml"],
      "env": {
        "API_KEY": "your-api-key"
      }
    }
  }
}
```

### 2. 实现自定义 MCP 服务器

```go
package main

import (
	"context"
	"github.com/your-org/gaas-platform/backend/internal/protocol/mcp"
)

func main() {
	server := mcp.NewServer(&mcp.ServerConfig{
		Name:    "gaas-platform",
		Version: "1.0.0",
	})

	// 注册工具
	server.RegisterTool(&mcp.Tool{
		Name:        "search_models",
		Description: "Search AI models in GAAS platform",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "Search query",
				},
			},
			"required": []string{"query"},
		},
	}, handleSearchModels)

	// 注册资源
	server.RegisterResource(&mcp.Resource{
		URI:         "gaas://models",
		Name:        "AI Models",
		Description: "List of available AI models",
		MimeType:    "application/json",
	}, handleListModels)

	// 启动服务器
	if err := server.Start(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

### 3. 错误处理

```go
// MCP 错误码
const (
	ParseError     = -32700
	InvalidRequest = -32600
	MethodNotFound = -32601
	InvalidParams  = -32602
	InternalError  = -32603
)

func handleError(err error) *JSONRPCError {
	switch {
	case errors.Is(err, ErrInvalidParams):
		return &JSONRPCError{
			Code:    InvalidParams,
			Message: "Invalid params",
			Data:    err.Error(),
		}
	case errors.Is(err, ErrMethodNotFound):
		return &JSONRPCError{
			Code:    MethodNotFound,
			Message: "Method not found",
		}
	default:
		return &JSONRPCError{
			Code:    InternalError,
			Message: "Internal error",
			Data:    err.Error(),
		}
	}
}
```

## 常用命令

```bash
# 测试 MCP 服务器
npx @modelcontextprotocol/inspector gaas-mcp-server

# 运行测试
go test ./internal/protocol/mcp/...

# 验证 MCP 配置
claude-desktop --validate-mcp-config
```

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**MCP 版本**: 2024-11-05
