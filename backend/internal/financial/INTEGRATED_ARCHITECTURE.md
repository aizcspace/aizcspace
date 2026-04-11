# GAAS Platform - 集成架构设计（工作台记忆 + 工作流 + Agent）

## 现有组件分析

### 1. 工作台记忆系统 (openclaw/memory)

```go
// 核心数据结构
type Memory struct {
    ID        string     // UUID
    UserID    string     // 用户隔离
    Source    string     // "financial", "video", "dev", "aizc"
    SourceID  string     // 工作台实例ID
    Type      MemoryType // session, context, preference, skill, history
    Key       string     // 记忆键
    Value     string     // 记忆值
    Metadata  JSONB      // 元数据
    ExpiresAt *time.Time // 过期时间
}
```

**特点**：
- 按UserID隔离（多用户）
- 按Source区分工作台类型（多工作空间类型）
- 支持多种记忆类型
- 可同步到OpenClaw

### 2. 工作流引擎 (workflow)

```go
// 核心数据结构
type Workflow struct {
    ID          string              // UUID
    Name        string              // 工作流名称
    Version     int                 // 版本
    Nodes       []Node              // 节点定义
    Edges       []Edge              // 连接边
    Variables   map[string]Variable // 变量定义
    Settings    WorkflowSettings    // 执行设置
    CreatedBy   string              // 创建者
}
```

**特点**：
- 可视化工作流编排
- 丰富的节点类型（LLM, Code, RAG, MCP, HTTP等）
- 支持循环、条件、并行
- 可触发执行（手动、定时、Webhook、事件）

## 集成架构设计

### 整体架构

```
┌─────────────────────────────────────────────────────────────────────────────────────────────┐
│                              GAAS Platform - 集成架构                                        │
├─────────────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                             │
│  Level 1: Agent层 (AIZC CLI)                                                                │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │                         AIZC CLI (Ubuntu 24 Desktop)                                │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │                    Agent Config (agent.yaml)                                 │   │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐                     │   │   │
│  │  │  │   Agent      │  │   Memory     │  │   Workflow   │                     │   │   │
│  │  │  │   Profile    │  │   Config     │  │   Config     │                     │   │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘                     │   │   │
│  │  │                                                                              │   │   │
│  │  │  agent:                                                                       │   │   │
│  │  │    name: "金融Agent"                                                         │   │   │
│  │  │    model: "gpt-4"                                                            │   │   │
│  │  │    memory:                                                                    │   │   │
│  │  │      source: "financial"      # 关联工作台记忆                               │   │   │
│  │  │      sync_mode: "bidirectional"  # 双向同步                                  │   │   │
│  │  │    workflow:                                                                  │   │   │
│  │  │      id: "wf-strategy-v1"     # 关联工作流                                   │   │   │
│  │  │      auto_trigger: true       # 自动触发                                     │   │   │
│  │  │    skills:                                                                    │   │   │
│  │  │      - "quant-analysis"                                                      │   │   │
│  │  │      - "risk-management"                                                     │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │                    Agent Runtime                                             │   │   │
│  │  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐                   │   │   │
│  │  │  │  Skill   │  │  Memory  │  │ Workflow │  │  MCP     │                   │   │   │
│  │  │  │  Caller  │  │  Client  │  │  Client  │  │  Client  │                   │   │   │
│  │  │  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘                   │   │   │
│  │  │       │             │             │             │                          │   │   │
│  │  │       └─────────────┴─────────────┴─────────────┘                          │   │   │
│  │  │                     │                                                      │   │   │
│  │  │              ┌──────▼──────┐                                               │   │   │
│  │  │              │ Platform    │                                               │   │   │
│  │  │              │ Client SDK  │                                               │   │   │
│  │  │              └──────┬──────┘                                               │   │   │
│  │  └─────────────────────┼──────────────────────────────────────────────────────┘   │   │
│  └────────────────────────┼──────────────────────────────────────────────────────────┘   │
│                           │ HTTP/gRPC                                                    │
│                           ▼                                                                │
│  Level 2: 平台服务层 (Go Backend)                                                           │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  1. Skill Service (技能服务)                                                  │   │   │
│  │  │     - 技能注册与发现    - 权限管理    - 版本控制                               │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  2. Workbench Memory Service (工作台记忆服务)                                  │   │   │
│  │  │     - 记忆CRUD          - 语义检索    - OpenClaw同步                          │   │   │
│  │  │     - 按User+Source隔离    - 跨工作空间共享                                    │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  3. Workflow Engine (工作流引擎)                                              │   │   │
│  │  │     - 工作流定义        - 执行编排    - 节点执行                               │   │   │
│  │  │     - 触发管理          - 状态追踪    - 历史记录                               │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  4. Agent Config Service (Agent配置服务)                                      │   │   │
│  │  │     - Agent配置管理     - 记忆绑定    - 工作流绑定                             │   │   │
│  │  │     - 技能绑定          - MCP绑定     - 运行时管理                             │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  5. MCP Gateway (MCP网关)                                                     │   │   │
│  │  │     - MCP服务注册       - 工具路由    - 调用代理                               │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  └─────────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                             │
│  Level 3: 数据存储层                                                                        │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │  PostgreSQL    │    Redis      │    MinIO      │   Weaviate   │   NATS               │   │
│  │  (主数据)      │    (缓存)     │    (对象存储)  │   (向量检索)  │   (消息队列)         │   │
│  └─────────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                             │
└─────────────────────────────────────────────────────────────────────────────────────────────┘
```

## 核心集成点

### 1. Agent配置绑定

```yaml
# ~/.aizc/agents/financial-agent.yaml

agent:
  id: "agent-financial-001"
  name: "金融交易Agent"
  description: "专注于量化交易的AI Agent"

  # 模型配置
  model:
    provider: "openai"
    name: "gpt-4"
    temperature: 0.7

  # 记忆绑定 (关联工作台记忆)
  memory:
    # 绑定到金融工作台的记忆
    source: "financial"
    source_id: "ws-financial-001"

    # 同步模式
    sync_mode: "bidirectional"  # bidirectional/oneway/none

    # 记忆类型过滤
    types: ["context", "preference", "skill"]

    # 自动记忆提取
    auto_extract: true
    extract_prompt: |
      从对话中提取以下信息：
      - 用户交易偏好
      - 策略参数设置
      - 风险承受能力

  # 工作流绑定
  workflow:
    # 默认工作流
    default: "wf-strategy-v1"

    # 自动触发配置
    auto_trigger:
      enabled: true
      events:
        - "market_data_update"
        - "price_alert"

    # 工作流变量映射
    variables:
      symbol: "${user.preference.default_symbol}"
      timeframe: "${user.preference.default_timeframe}"

  # 技能绑定
  skills:
    enabled:
      - "skill-quant-analysis-v1"
      - "skill-risk-management-v1"
      - "skill-trade-execution-v1"

    # 技能参数
    config:
      quant-analysis:
        default_indicators: ["rsi", "macd", "ema"]
      risk-management:
        max_position_size: 0.1

  # MCP服务绑定
  mcp:
    servers:
      - "mcp-market-data"
      - "mcp-trading"
      - "mcp-risk-check"

  # 系统Prompt
  system_prompt: |
    你是金融交易助手，专门帮助用户进行量化交易。

    {{#memory}}
    用户记忆：
    {{#each memories}}
    - {{this.key}}: {{this.value}}
    {{/each}}
    {{/memory}}

    {{#skills}}
    可用技能：
    {{#each skills}}
    - {{this.name}}: {{this.description}}
    {{/each}}
    {{/skills}}
```

### 2. 工作台记忆与工作流集成

```go
// 工作流执行时自动加载工作台记忆

// WorkflowContext 包含记忆上下文
type WorkflowContext struct {
    WorkflowID  string
    ExecutionID string
    UserID      string
    WorkspaceID string

    // 记忆上下文
    MemoryContext *MemoryContext

    // 变量
    Variables map[string]interface{}
}

// MemoryContext 记忆上下文
type MemoryContext struct {
    // 用户偏好
    Preferences map[string]string

    // 学习到的技能
    LearnedSkills []string

    // 历史上下文
    HistoricalContext []string

    // 会话记忆
    SessionMemory map[string]string
}

// 记忆注入节点
func (n *MemoryInjectionNode) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // 1. 从工作台记忆服务加载记忆
    memoryService := GetMemoryService()

    memories, err := memoryService.Query(ctx, &MemoryQuery{
        UserID:      n.Config.UserID,
        Source:      n.Config.Source,      // "financial"
        SourceID:    n.Config.SourceID,    // 工作台ID
        Types:       n.Config.MemoryTypes, // ["preference", "skill"]
        Query:       n.Config.Query,       // 查询语义
        Limit:       n.Config.Limit,
    })
    if err != nil {
        return nil, err
    }

    // 2. 构建记忆上下文
    memoryContext := buildMemoryContext(memories)

    // 3. 注入到工作流上下文
    output := map[string]interface{}{
        "memory_context": memoryContext,
        "memories": memories,
    }

    // 4. 合并输入
    for k, v := range input {
        output[k] = v
    }

    return output, nil
}

// 记忆提取节点
func (n *MemoryExtractionNode) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // 1. 获取LLM输出
    llmOutput := input["llm_output"].(string)

    // 2. 提取记忆
    extractedMemories := extractMemories(llmOutput, n.Config.ExtractionRules)

    // 3. 存储到工作台记忆
    memoryService := GetMemoryService()

    for _, mem := range extractedMemories {
        _, err := memoryService.Store(ctx, &Memory{
            UserID:   n.Config.UserID,
            Source:   n.Config.Source,
            SourceID: n.Config.SourceID,
            Type:     mem.Type,
            Key:      mem.Key,
            Value:    mem.Value,
            Metadata: mem.Metadata,
        })
        if err != nil {
            log.Printf("Failed to store memory: %v", err)
        }
    }

    return map[string]interface{}{
        "extracted_memories": extractedMemories,
    }, nil
}
```

### 3. Agent与工作流集成

```go
// Agent工作流调用

// AgentWorkflowClient Agent工作流客户端
type AgentWorkflowClient struct {
    workflowService workflow.Service
    memoryService   memory.Service
}

// ExecuteWorkflow 执行工作流
func (c *AgentWorkflowClient) ExecuteWorkflow(
    ctx context.Context,
    agentConfig *AgentConfig,
    trigger string,
    input map[string]interface{},
) (*WorkflowExecution, error) {

    // 1. 获取Agent绑定的工作流
    workflowID := agentConfig.Workflow.Default

    // 2. 加载工作台记忆作为上下文
    memories, err := c.memoryService.Query(ctx, &memory.QueryRequest{
        UserID: agentConfig.UserID,
        Source: agentConfig.Memory.Source,
        Types:  agentConfig.Memory.Types,
    })
    if err != nil {
        return nil, err
    }

    // 3. 构建工作流输入
    workflowInput := map[string]interface{}{
        "trigger": trigger,
        "agent_input": input,
        "memory_context": memories,
        "agent_config": agentConfig,
    }

    // 4. 执行工作流
    execution, err := c.workflowService.Execute(ctx, workflowID, workflowInput)
    if err != nil {
        return nil, err
    }

    // 5. 异步监听执行结果，提取记忆
    go c.watchExecution(ctx, agentConfig, execution.ID)

    return execution, nil
}

// watchExecution 监听执行并提取记忆
func (c *AgentWorkflowClient) watchExecution(
    ctx context.Context,
    agentConfig *AgentConfig,
    executionID string,
) {
    // 监听执行状态
    for {
        execution, err := c.workflowService.GetExecution(ctx, executionID)
        if err != nil {
            log.Printf("Failed to get execution: %v", err)
            return
        }

        if execution.Status == "completed" {
            // 提取记忆
            c.extractAndStoreMemories(ctx, agentConfig, execution)
            return
        }

        if execution.Status == "failed" {
            // 记录失败记忆
            c.storeFailureMemory(ctx, agentConfig, execution)
            return
        }

        time.Sleep(time.Second)
    }
}

// extractAndStoreMemories 提取并存储记忆
func (c *AgentWorkflowClient) extractAndStoreMemories(
    ctx context.Context,
    agentConfig *AgentConfig,
    execution *workflow.Execution,
) {
    if !agentConfig.Memory.AutoExtract {
        return
    }

    // 解析执行输出
    output := execution.Output

    // 提取关键信息作为记忆
    memories := extractMemoriesFromOutput(output, agentConfig.Memory.ExtractPrompt)

    // 存储到工作台记忆
    for _, mem := range memories {
        c.memoryService.Store(ctx, &memory.Memory{
            UserID:   agentConfig.UserID,
            Source:   agentConfig.Memory.Source,
            SourceID: agentConfig.Memory.SourceID,
            Type:     mem.Type,
            Key:      mem.Key,
            Value:    mem.Value,
        })
    }
}
```

### 4. 工作流节点扩展

```go
// 新增工作流节点类型

// AgentNode 调用Agent的节点
type AgentNode struct {
    Config AgentNodeConfig
}

type AgentNodeConfig struct {
    AgentID     string                 `json:"agent_id"`
    InputMapping map[string]string     `json:"input_mapping"`  // 输入映射
    OutputMapping map[string]string    `json:"output_mapping"` // 输出映射
    MemorySync   bool                  `json:"memory_sync"`    // 是否同步记忆
}

func (n *AgentNode) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // 1. 获取Agent配置
    agentConfig, err := GetAgentConfig(n.Config.AgentID)
    if err != nil {
        return nil, err
    }

    // 2. 构建Agent输入
    agentInput := make(map[string]interface{})
    for key, path := range n.Config.InputMapping {
        agentInput[key] = getValueByPath(input, path)
    }

    // 3. 调用Agent
    agentClient := GetAgentClient()
    response, err := agentClient.Invoke(ctx, agentConfig, agentInput)
    if err != nil {
        return nil, err
    }

    // 4. 映射输出
    output := make(map[string]interface{})
    for key, path := range n.Config.OutputMapping {
        output[key] = getValueByPath(response, path)
    }

    // 5. 同步记忆
    if n.Config.MemorySync {
        syncMemories(ctx, agentConfig, response)
    }

    return output, nil
}

// MemoryQueryNode 记忆查询节点
type MemoryQueryNode struct {
    Config MemoryQueryNodeConfig
}

type MemoryQueryNodeConfig struct {
    Source    string   `json:"source"`     // 工作台类型
    SourceID  string   `json:"source_id"`  // 工作台ID
    Types     []string `json:"types"`      // 记忆类型
    Query     string   `json:"query"`      // 查询内容（支持模板）
    Limit     int      `json:"limit"`
}

func (n *MemoryQueryNode) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // 解析查询模板
    query := renderTemplate(n.Config.Query, input)

    // 查询记忆
    memoryService := GetMemoryService()
    memories, err := memoryService.Query(ctx, &memory.QueryRequest{
        Source:   n.Config.Source,
        SourceID: n.Config.SourceID,
        Types:    n.Config.Types,
        Query:    query,
        Limit:    n.Config.Limit,
    })
    if err != nil {
        return nil, err
    }

    return map[string]interface{}{
        "memories": memories,
        "count":    len(memories),
    }, nil
}

// MemoryStoreNode 记忆存储节点
type MemoryStoreNode struct {
    Config MemoryStoreNodeConfig
}

type MemoryStoreNodeConfig struct {
    Source   string            `json:"source"`
    SourceID string            `json:"source_id"`
    Type     string            `json:"type"`
    Key      string            `json:"key"`      // 支持模板
    Value    string            `json:"value"`    // 支持模板
    Metadata map[string]string `json:"metadata"` // 支持模板
}

func (n *MemoryStoreNode) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // 解析模板
    key := renderTemplate(n.Config.Key, input)
    value := renderTemplate(n.Config.Value, input)

    metadata := make(map[string]interface{})
    for k, v := range n.Config.Metadata {
        metadata[k] = renderTemplate(v, input)
    }

    // 存储记忆
    memoryService := GetMemoryService()
    memory, err := memoryService.Store(ctx, &memory.Memory{
        Source:   n.Config.Source,
        SourceID: n.Config.SourceID,
        Type:     memory.MemoryType(n.Config.Type),
        Key:      key,
        Value:    value,
        Metadata: metadata,
    })
    if err != nil {
        return nil, err
    }

    return map[string]interface{}{
        "memory_id": memory.ID,
        "stored":    true,
    }, nil
}
```

## API设计

### Agent配置API

```go
// Agent配置管理

// 创建Agent配置
POST /api/v1/agents
Body:
{
    "name": "金融交易Agent",
    "description": "专注于量化交易的AI Agent",
    "model": {
        "provider": "openai",
        "name": "gpt-4"
    },
    "memory": {
        "source": "financial",
        "source_id": "ws-financial-001",
        "sync_mode": "bidirectional",
        "types": ["context", "preference", "skill"]
    },
    "workflow": {
        "default": "wf-strategy-v1",
        "auto_trigger": {
            "enabled": true,
            "events": ["market_data_update"]
        }
    },
    "skills": ["quant-analysis", "risk-management"],
    "mcp_servers": ["mcp-market-data", "mcp-trading"]
}

// 获取Agent配置
GET /api/v1/agents/{agent_id}

// 更新Agent配置
PUT /api/v1/agents/{agent_id}

// 绑定工作流到Agent
POST /api/v1/agents/{agent_id}/workflows
Body:
{
    "workflow_id": "wf-strategy-v2",
    "is_default": false,
    "trigger_config": {
        "enabled": true,
        "schedule": "0 */5 * * * *"  // 每5分钟
    }
}

// 绑定记忆到Agent
POST /api/v1/agents/{agent_id}/memory
Body:
{
    "source": "financial",
    "source_id": "ws-financial-001",
    "sync_mode": "bidirectional",
    "auto_extract": true
}
```

### 工作台记忆API

```go
// 工作台记忆管理

// 查询工作台记忆
GET /api/v1/workbenches/{source}/memories?source_id={id}&type={type}

// 存储工作台记忆
POST /api/v1/workbenches/{source}/memories
Body:
{
    "source_id": "ws-financial-001",
    "type": "preference",
    "key": "default_symbol",
    "value": "BTC/USDT",
    "metadata": {"category": "trading"}
}

// 语义搜索工作台记忆
POST /api/v1/workbenches/{source}/memories/search
Body:
{
    "source_id": "ws-financial-001",
    "query": "用户喜欢的交易策略",
    "types": ["preference", "skill"],
    "limit": 10
}

// 同步工作台记忆到OpenClaw
POST /api/v1/workbenches/{source}/memories/sync
Body:
{
    "source_id": "ws-financial-001",
    "direction": "to_openclaw"  // to_openclaw / from_openclaw / bidirectional
}
```

### 工作流执行API

```go
// Agent触发工作流执行

// 手动触发
POST /api/v1/agents/{agent_id}/workflows/{workflow_id}/execute
Body:
{
    "input": {
        "symbol": "BTC/USDT",
        "timeframe": "1h"
    },
    "use_memory": true,  // 是否加载工作台记忆
    "sync_memory": true  // 执行后是否同步记忆
}

// 事件触发
POST /api/v1/agents/{agent_id}/events
Body:
{
    "event_type": "market_data_update",
    "payload": {
        "symbol": "BTC/USDT",
        "price": 65000
    }
}
// 自动触发绑定的工作流

// 获取Agent执行历史
GET /api/v1/agents/{agent_id}/executions
```

## 数据流

### Agent执行工作流的数据流

```
1. 用户请求 → AIZC CLI Agent
   "分析BTC/USDT市场"

2. Agent加载配置
   - 读取agent.yaml
   - 获取绑定的workflow_id
   - 获取memory配置

3. Agent调用平台API
   POST /api/v1/agents/{id}/workflows/{wf_id}/execute
   {
       "input": {"symbol": "BTC/USDT"},
       "use_memory": true
   }

4. 平台执行工作流
   a. 加载工作台记忆
      - 查询openclaw/memory
      - 构建memory_context

   b. 执行工作流节点
      - Start → MemoryQuery → LLM → MemoryStore → End

   c. 提取并存储记忆
      - 从LLM输出提取
      - 存储到openclaw/memory

5. 返回执行结果给Agent
   {
       "execution_id": "exec-xxx",
       "status": "completed",
       "output": {...},
       "memories_stored": 3
   }

6. Agent响应用户
   "根据您的偏好（趋势跟踪），建议..."
```

## 实施建议

### Phase 1: Agent配置服务
1. 创建Agent配置数据模型
2. 实现Agent CRUD API
3. 实现Agent与Workflow绑定
4. 实现Agent与Memory绑定

### Phase 2: 工作流节点扩展
1. 实现AgentNode
2. 实现MemoryQueryNode
3. 实现MemoryStoreNode
4. 注册到工作流引擎

### Phase 3: AIZC CLI适配
1. 读取Agent配置
2. 调用平台API执行工作流
3. 同步工作台记忆
4. 本地Agent运行时集成

### Phase 4: 金融工作台集成
1. 创建金融专用Agent配置
2. 配置金融工作流模板
3. 集成金融工作台记忆
4. 测试端到端流程

## 总结

这个集成架构的核心优势：

1. **统一工作台记忆**：所有工作台的Agent共享同一个记忆服务，按User+Source隔离
2. **Agent可配置工作流**：每个Agent可以绑定多个工作流，支持自动触发
3. **双向记忆同步**：Agent执行过程中自动加载记忆、提取新记忆
4. **工作流节点扩展**：新增Agent、MemoryQuery、MemoryStore等节点
5. **多层级集成**：Agent层(AIZC CLI) → 平台服务层(Go) → 数据层
