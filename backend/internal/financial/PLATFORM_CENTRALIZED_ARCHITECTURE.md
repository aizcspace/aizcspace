# GAAS Platform - 集中化管理平台架构设计

## 架构决策：放弃DeerFlow

### 为什么放弃DeerFlow

| DeerFlow特性 | 问题 | 平台需求 |
|-------------|------|---------|
| 单线程状态 | 每个thread独立，无法共享 | 多工作空间需要集中管理 |
| 技能存储 | 文件系统存储，单用户 | 技能需要平台级集中管理 |
| 记忆系统 | 单用户JSON文件 | 需要跨工作空间记忆共享 |
| MCP配置 | 本地配置文件 | 需要平台级MCP服务注册 |
| 工作流 | 单用户执行 | 需要平台级工作流编排 |

### 新架构核心原则

1. **集中化管理**：技能、API、MCP、记忆、工作流全部平台级集中
2. **多工作空间**：每个工作空间通过AIZC CLI接入，共享平台服务
3. **租户隔离**：数据隔离但服务共享
4. **统一入口**：AIZC CLI作为各工作空间的总指挥

## 集中化架构总览

```
┌─────────────────────────────────────────────────────────────────────────────────────────────┐
│                              GAAS Platform - 集中化管理架构                                  │
├─────────────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │                         工作空间层 (Workspace Layer)                                 │   │
│  │                                                                                     │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐           │   │
│  │  │ Workspace A  │  │ Workspace B  │  │ Workspace C  │  │ Workspace N  │           │   │
│  │  │ (金融工作台)  │  │ (开发工作台)  │  │ (视频工作台)  │  │ (其他工作台)  │           │   │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘           │   │
│  │         │                 │                 │                 │                    │   │
│  │         └─────────────────┴─────────────────┴─────────────────┘                    │   │
│  │                                   │                                                │   │
│  │                           AIZC CLI (各工作空间总指挥)                               │   │
│  │                           - 本地Agent执行                                          │   │
│  │                           - 调用平台集中服务                                        │   │
│  │                           - 工作空间级配置                                          │   │
│  └───────────────────────────────────┼────────────────────────────────────────────────┘   │
│                                      │                                                      │
│                                      ▼                                                      │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │                      平台集中服务层 (Platform Central Services)                       │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  1. Central Skill Registry (集中式技能注册中心)                                │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐         │   │   │
│  │  │  │ Platform │ │  User    │ │  Org     │ │  Public  │ │  Private │         │   │   │
│  │  │  │  Skills  │ │  Skills  │ │  Skills  │ │  Skills  │ │  Skills  │         │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘         │   │   │
│  │  │  - 技能元数据管理    - 版本控制    - 权限控制    - 分类标签                 │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  2. API & MCP Gateway (API/MCP统一网关)                                        │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐         │   │   │
│  │  │  │  Model   │ │  MCP     │ │  Tool    │ │  Rate    │ │  Auth    │         │   │   │
│  │  │  │  Router  │ │  Registry│ │  Router  │ │  Limiter │ │  Gateway │         │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘         │   │   │
│  │  │  - 多模型路由    - MCP服务注册    - 工具调用    - 限流计费                 │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  3. Central Memory Service (集中式记忆服务)                                    │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐         │   │   │
│  │  │  │  User    │ │ Workspace│ │  Org     │ │  Global  │ │  Vector  │         │   │   │
│  │  │  │  Memory  │ │  Memory  │ │  Memory  │ │  Knowledge│ │   Store  │         │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘         │   │   │
│  │  │  - 用户级记忆    - 工作空间记忆    - 组织级知识    - 全局知识库             │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  4. Central Workflow Engine (集中式工作流引擎)                                 │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐         │   │   │
│  │  │  │ Workflow │ │  Node    │ │  Task    │ │ Schedule │ │  Event   │         │   │   │
│  │  │  │  Store   │ │  Executor│ │  Queue   │ │  Engine  │ │  Bus     │         │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘         │   │   │
│  │  │  - 工作流定义    - 节点执行    - 任务调度    - 定时触发    - 事件驱动       │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  └─────────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │                         共享基础设施层 (Shared Infrastructure)                       │   │
│  │                                                                                     │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │   │
│  │  │PostgreSQL│ │  Redis   │ │  MinIO   │ │   NATS   │ │Weaviate/ │ │ Prometheus│   │   │
│  │  │ (主数据) │ │ (缓存)   │ │(对象存储)│ │(消息队列)│ │ Qdrant   │ │  Grafana │   │   │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘    │   │
│  └─────────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                             │
└─────────────────────────────────────────────────────────────────────────────────────────────┘
```

## 1. 集中式技能注册中心 (Central Skill Registry)

### 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                      Central Skill Registry                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Skill Metadata Schema                            │   │
│  │                                                                      │   │
│  │  type Skill struct {                                                │   │
│  │      ID          string      // 全局唯一ID                          │   │
│  │      Name        string      // 技能名称                            │   │
│  │      Version     string      // 语义化版本                          │   │
│  │      Category    string      // 分类: financial/dev/video/...       │   │
│  │      Scope       SkillScope  // 范围: platform/org/user/workspace   │   │
│  │      OwnerID     string      // 所有者ID                            │   │
│  │      Visibility  Visibility  // 可见性: public/private/org          │   │
│  │      Content     string      // 技能内容 (prompt/template)          │   │
│  │      Tools       []string    // 依赖的工具列表                      │   │
│  │      MCPServers  []string    // 依赖的MCP服务                       │   │
│  │      Config      SkillConfig // 技能配置参数                        │   │
│  │      Stats       SkillStats  // 使用统计                            │   │
│  │      CreatedAt   time.Time                                           │   │
│  │      UpdatedAt   time.Time                                           │   │
│  │  }                                                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Skill Registry API                               │   │
│  │                                                                      │   │
│  │  POST   /api/v1/skills                    // 注册新技能             │   │
│  │  GET    /api/v1/skills                    // 查询技能列表           │   │
│  │  GET    /api/v1/skills/{id}               // 获取技能详情           │   │
│  │  PUT    /api/v1/skills/{id}               // 更新技能               │   │
│  │  DELETE /api/v1/skills/{id}               // 删除技能               │   │
│  │                                                                      │   │
│  │  POST   /api/v1/skills/{id}/enable        // 启用技能               │   │
│  │  POST   /api/v1/skills/{id}/disable       // 禁用技能               │   │
│  │  POST   /api/v1/skills/{id}/install       // 安装技能到工作空间     │   │
│  │  POST   /api/v1/skills/{id}/execute       // 执行技能               │   │
│  │                                                                      │   │
│  │  GET    /api/v1/skills/categories         // 获取分类列表           │   │
│  │  GET    /api/v1/skills/marketplace        // 技能市场               │   │
│  │  POST   /api/v1/skills/{id}/publish       // 发布到市场             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Skill Storage                                    │   │
│  │                                                                      │   │
│  │  PostgreSQL: 技能元数据、权限、统计                                  │   │
│  │  MinIO: 技能内容文件、模板、资源                                     │   │
│  │  Redis: 技能缓存、热门技能列表                                       │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 技能范围层级

```go
// 技能范围枚举
type SkillScope string

const (
    SkillScopePlatform  SkillScope = "platform"   // 平台级技能，所有用户可用
    SkillScopeOrg       SkillScope = "org"        // 组织级技能，组织内可用
    SkillScopeUser      SkillScope = "user"       // 用户级技能，仅创建者可用
    SkillScopeWorkspace SkillScope = "workspace"  // 工作空间级技能
)

// 示例技能
var PlatformSkills = []Skill{
    {
        ID:          "skill-quant-analysis-v1",
        Name:        "量化分析",
        Version:     "1.0.0",
        Category:    "financial",
        Scope:       SkillScopePlatform,
        OwnerID:     "platform",
        Visibility:  VisibilityPublic,
        Content:     "你是量化分析专家...",
        Tools:       []string{"market_data", "technical_indicators", "backtest"},
        MCPServers:  []string{"market-data-mcp"},
    },
    {
        ID:          "skill-code-review-v1",
        Name:        "代码审查",
        Version:     "1.0.0",
        Category:    "dev",
        Scope:       SkillScopePlatform,
        OwnerID:     "platform",
        Visibility:  VisibilityPublic,
        Content:     "你是代码审查专家...",
        Tools:       []string{"read_file", "analyze_code", "suggest_fix"},
        MCPServers:  []string{},
    },
}
```

## 2. API & MCP 统一网关

### 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         API & MCP Gateway                                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Gateway Architecture                             │   │
│  │                                                                      │   │
│  │                    ┌─────────────────┐                              │   │
│  │                    │   API Gateway   │                              │   │
│  │                    │   (Port 8080)   │                              │   │
│  │                    └────────┬────────┘                              │   │
│  │                             │                                       │   │
│  │        ┌────────────────────┼────────────────────┐                 │   │
│  │        ▼                    ▼                    ▼                 │   │
│  │  ┌──────────┐      ┌──────────────┐      ┌──────────────┐         │   │
│  │  │  Model   │      │  MCP Server  │      │  Tool        │         │   │
│  │  │  Router  │      │  Registry    │      │  Registry    │         │   │
│  │  └────┬─────┘      └──────┬───────┘      └──────┬───────┘         │   │
│  │       │                   │                     │                  │   │
│  │       ▼                   ▼                     ▼                  │   │
│  │  ┌──────────┐      ┌──────────────┐      ┌──────────────┐         │   │
│  │  │ OpenAI   │      │  Market Data │      │  Web Search  │         │   │
│  │  │ Anthropic│      │  Trading     │      │  Code Exec   │         │   │
│  │  │ Google   │      │  Database    │      │  File Ops    │         │   │
│  │  │ DeepSeek │      │  ...         │      │  ...         │         │   │
│  │  └──────────┘      └──────────────┘      └──────────────┘         │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     MCP Server Registry                              │   │
│  │                                                                      │   │
│  │  type MCPServer struct {                                            │   │
│  │      ID          string                                             │   │
│  │      Name        string                                             │   │
│  │      Description string                                             │   │
│  │      Type        string  // stdio/sse/http                          │   │
│  │      Config      MCPServerConfig                                    │   │
│  │      Status      string  // active/inactive/error                   │   │
│  │      Scope       Scope   // platform/org/user                       │   │
│  │      OwnerID     string                                             │   │
│  │      Tools       []MCPTool                                          │   │
│  │  }                                                                  │   │
│  │                                                                      │   │
│  │  // 平台级MCP服务                                                     │   │
│  │  var PlatformMCPServers = []MCPServer{                              │   │
│  │      {                                                              │   │
│  │          ID:          "mcp-market-data",                            │   │
│  │          Name:        "Market Data MCP",                            │   │
│  │          Description: "统一市场数据服务",                            │   │
│  │          Type:        "http",                                       │   │
│  │          Config:      MCPServerConfig{                              │   │
│  │              URL:     "http://market-data:8080/mcp",                │   │
│  │          },                                                         │   │
│  │          Scope:       ScopePlatform,                                │   │
│  │          Tools:       []MCPTool{                                    │   │
│  │              {Name: "get_price", Description: "获取价格"},          │   │
│  │              {Name: "get_klines", Description: "获取K线"},          │   │
│  │              {Name: "get_orderbook", Description: "获取订单簿"},    │   │
│  │          },                                                         │   │
│  │      },                                                             │   │
│  │      {                                                              │   │
│  │          ID:          "mcp-trading",                                │   │
│  │          Name:        "Trading MCP",                                │   │
│  │          Description: "交易执行服务",                                │   │
│  │          Type:        "http",                                       │   │
│  │          Config:      MCPServerConfig{                              │   │
│  │              URL:     "http://dex-service:8080/mcp",                │   │
│  │          },                                                         │   │
│  │          Scope:       ScopePlatform,                                │   │
│  │      },                                                             │   │
│  │  }                                                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Model Router                                     │   │
│  │                                                                      │   │
│  │  // 多模型路由配置                                                    │   │
│  │  type ModelRoute struct {                                           │   │
│  │      ModelID     string                                             │   │
│  │      Provider    string  // openai/anthropic/google/deepseek        │   │
│  │      BaseURL     string                                             │   │
│  │      APIKey      string                                             │   │
│  │      Priority    int                                                │   │
│  │      Capabilities ModelCapabilities                                 │   │
│  │      RateLimit   RateLimitConfig                                    │   │
│  │  }                                                                  │   │
│  │                                                                      │   │
│  │  // 智能路由策略                                                      │   │
│  │  func RouteModel(request ModelRequest) (*ModelRoute, error) {       │   │
│  │      // 1. 根据模型名称精确匹配                                        │   │
│  │      // 2. 根据能力需求匹配 (vision/function_calling/etc)           │   │
│  │      // 3. 根据成本优先级匹配                                          │   │
│  │      // 4. 根据负载均衡匹配                                            │   │
│  │  }                                                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 3. 集中式记忆服务

### 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                      Central Memory Service                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Memory Hierarchy                                 │   │
│  │                                                                      │   │
│  │  Level 1: User Memory (用户级记忆)                                    │   │
│  │  - 用户偏好、习惯、历史交互                                           │   │
│  │  - 跨工作空间共享                                                     │   │
│  │                                                                      │   │
│  │  Level 2: Workspace Memory (工作空间级记忆)                           │   │
│  │  - 工作空间特定上下文                                                 │   │
│  │  - 项目状态、任务进度                                                 │   │
│  │                                                                      │   │
│  │  Level 3: Organization Memory (组织级记忆)                            │   │
│  │  - 团队知识、共享经验                                                 │   │
│  │  - 组织最佳实践                                                       │   │
│  │                                                                      │   │
│  │  Level 4: Global Knowledge (全局知识)                                 │   │
│  │  - 平台级知识库                                                       │   │
│  │  - 公共文档、FAQ                                                      │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Memory Data Model                                │   │
│  │                                                                      │   │
│  │  type Memory struct {                                               │   │
│  │      ID          string                                             │   │
│  │      Type        MemoryType  // fact/context/preference/summary     │   │
│  │      Scope       MemoryScope // user/workspace/org/global           │   │
│  │      OwnerID     string                                             │   │
│  │      WorkspaceID string                                             │   │
│  │      Content     string                                             │   │
│  │      Embedding   []float32                                          │   │
│  │      Metadata    map[string]interface{}                             │   │
│  │      Confidence  float64                                            │   │
│  │      ExpiresAt   *time.Time                                         │   │
│  │      CreatedAt   time.Time                                          │   │
│  │      UpdatedAt   time.Time                                          │   │
│  │  }                                                                  │   │
│  │                                                                      │   │
│  │  type MemoryQuery struct {                                          │   │
│  │      Scope       MemoryScope                                        │   │
│  │      OwnerID     string                                             │   │
│  │      WorkspaceID string                                             │   │
│  │      Query       string                                             │   │
│  │      Embedding   []float32                                          │   │
│  │      Filters     map[string]interface{}                             │   │
│  │      Limit       int                                                │   │
│  │  }                                                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Memory Service API                               │   │
│  │                                                                      │   │
│  │  // 记忆存储                                                          │   │
│  │  POST   /api/v1/memory/store          // 存储记忆                    │   │
│  │                                                                      │   │
│  │  // 记忆检索                                                          │   │
│  │  POST   /api/v1/memory/query          // 语义查询                    │   │
│  │  GET    /api/v1/memory/{id}           // 获取记忆详情                │   │
│  │  POST   /api/v1/memory/search         // 关键词搜索                  │   │
│  │                                                                      │   │
│  │  // 记忆管理                                                          │   │
│  │  PUT    /api/v1/memory/{id}           // 更新记忆                    │   │
│  │  DELETE /api/v1/memory/{id}           // 删除记忆                    │   │
│  │  POST   /api/v1/memory/consolidate    // 记忆整合                    │   │
│  │                                                                      │   │
│  │  // 上下文构建                                                        │   │
│  │  POST   /api/v1/memory/context        // 构建上下文                  │   │
│  │  POST   /api/v1/memory/summarize      // 生成摘要                    │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Memory Storage                                   │   │
│  │                                                                      │   │
│  │  PostgreSQL: 记忆元数据、文本内容                                     │   │
│  │  Weaviate/Qdrant: 向量存储、语义检索                                  │   │
│  │  Redis: 热点记忆缓存                                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 4. 集中式工作流引擎

### 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                     Central Workflow Engine                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Workflow Architecture                            │   │
│  │                                                                      │   │
│  │  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐          │   │
│  │  │   Workflow   │───▶│   Node       │───▶│   Task       │          │   │
│  │  │   Definition │    │   Executor   │    │   Scheduler  │          │   │
│  │  └──────────────┘    └──────────────┘    └──────────────┘          │   │
│  │         │                   │                   │                   │   │
│  │         ▼                   ▼                   ▼                   │   │
│  │  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐          │   │
│  │  │   Event      │    │   Skill      │    │   Worker     │          │   │
│  │  │   Bus        │    │   Caller     │    │   Pool       │          │   │
│  │  └──────────────┘    └──────────────┘    └──────────────┘          │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Workflow Definition                              │   │
│  │                                                                      │   │
│  │  type Workflow struct {                                             │   │
│  │      ID          string                                             │   │
│  │      Name        string                                             │   │
│  │      Description string                                             │   │
│  │      Scope       WorkflowScope  // platform/org/user/workspace      │   │
│  │      OwnerID     string                                             │   │
│  │      WorkspaceID string                                             │   │
│  │      Nodes       []WorkflowNode                                     │   │
│  │      Edges       []WorkflowEdge                                     │   │
│  │      Variables   map[string]interface{}                             │   │
│  │      Triggers    []WorkflowTrigger                                  │   │
│  │      Status      string                                             │   │
│  │      Version     int                                                │   │
│  │      CreatedAt   time.Time                                          │   │
│  │      UpdatedAt   time.Time                                          │   │
│  │  }                                                                  │   │
│  │                                                                      │   │
│  │  type WorkflowNode struct {                                         │   │
│  │      ID       string                                                │   │
│  │      Type     NodeType  // skill/condition/loop/delay/parallel      │   │
│  │      Config   NodeConfig                                            │   │
│  │      Position Position                                            │   │
│  │  }                                                                  │   │
│  │                                                                      │   │
│  │  type NodeType string                                               │   │
│  │  const (                                                            │   │
│  │      NodeTypeSkill      NodeType = "skill"      // 调用技能         │   │
│  │      NodeTypeCondition  NodeType = "condition"  // 条件判断         │   │
│  │      NodeTypeLoop       NodeType = "loop"       // 循环             │   │
│  │      NodeTypeParallel   NodeType = "parallel"   // 并行             │   │
│  │      NodeTypeDelay      NodeType = "delay"      // 延迟             │   │
│  │      NodeTypeEvent      NodeType = "event"      // 事件等待         │   │
│  │      NodeTypeSubflow    NodeType = "subflow"    // 子工作流         │   │
│  │  )                                                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Workflow Engine API                              │   │
│  │                                                                      │   │
│  │  // 工作流定义                                                        │   │
│  │  POST   /api/v1/workflows              // 创建工作流                 │   │
│  │  GET    /api/v1/workflows              // 查询工作流                 │   │
│  │  GET    /api/v1/workflows/{id}         // 获取工作流详情             │   │
│  │  PUT    /api/v1/workflows/{id}         // 更新工作流                 │   │
│  │  DELETE /api/v1/workflows/{id}         // 删除工作流                 │   │
│  │                                                                      │   │
│  │  // 工作流执行                                                        │   │
│  │  POST   /api/v1/workflows/{id}/execute // 执行工作流                 │   │
│  │  POST   /api/v1/workflows/{id}/trigger // 触发工作流                 │   │
│  │  POST   /api/v1/workflows/{id}/schedule// 定时调度                   │   │
│  │                                                                      │   │
│  │  // 执行管理                                                          │   │
│  │  GET    /api/v1/executions             // 查询执行记录               │   │
│  │  GET    /api/v1/executions/{id}        // 获取执行详情               │   │
│  │  POST   /api/v1/executions/{id}/cancel // 取消执行                   │   │
│  │  GET    /api/v1/executions/{id}/logs   // 获取执行日志               │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 5. AIZC CLI 集成

### 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         AIZC CLI Integration                                │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     AIZC CLI Architecture                            │   │
│  │                                                                      │   │
│  │  ┌─────────────────────────────────────────────────────────────┐    │   │
│  │  │                    AIZC CLI (Ubuntu 24)                      │    │   │
│  │  │                                                              │    │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │    │   │
│  │  │  │   Config     │  │   Agent      │  │   Tool       │      │    │   │
│  │  │  │   Manager    │  │   Runtime    │  │   Executor   │      │    │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘      │    │   │
│  │  │                                                              │    │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │    │   │
│  │  │  │   Skill      │  │   Memory     │  │   Workflow   │      │    │   │
│  │  │  │   Client     │  │   Client     │  │   Client     │      │    │   │
│  │  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘      │    │   │
│  │  │         │                 │                 │               │    │   │
│  │  │         └─────────────────┴─────────────────┘               │    │   │
│  │  │                           │                                 │    │   │
│  │  │                    ┌──────▼──────┐                          │    │   │
│  │  │                    │  Platform   │                          │    │   │
│  │  │                    │   Client    │                          │    │   │
│  │  │                    └──────┬──────┘                          │    │   │
│  │  └───────────────────────────┼──────────────────────────────────┘    │   │
│  │                              │ HTTP/gRPC                              │   │
│  └──────────────────────────────┼────────────────────────────────────────┘   │
│                                 │                                             │
│  ┌──────────────────────────────┼────────────────────────────────────────┐   │
│  │                              ▼                                        │   │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │   │
│  │  │              Platform Central Services (Go Backend)              │  │   │
│  │  │                                                                  │  │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐         │  │   │
│  │  │  │ Skill        │  │ API/MCP      │  │ Memory       │         │  │   │
│  │  │  │ Service      │  │ Gateway      │  │ Service      │         │  │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘         │  │   │
│  │  │                                                                  │  │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐         │  │   │
│  │  │  │ Workflow     │  │ Auth         │  │ Billing      │         │  │   │
│  │  │  │ Engine       │  │ Service      │  │ Service      │         │  │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘         │  │   │
│  │  └─────────────────────────────────────────────────────────────────┘  │   │
│  └────────────────────────────────────────────────────────────────────────┘   │
│                                                                                │
└────────────────────────────────────────────────────────────────────────────────┘
```

### AIZC CLI 配置

```yaml
# ~/.aizc/config.yaml

# 平台连接配置
platform:
  endpoint: "https://api.gaas-platform.com"
  api_key: "$PLATFORM_API_KEY"
  workspace_id: "ws-financial-001"

# 集中服务配置
services:
  skill_registry:
    endpoint: "${platform.endpoint}/api/v1/skills"
    cache_ttl: 300

  api_gateway:
    endpoint: "${platform.endpoint}/api/v1/gateway"
    timeout: 30

  memory_service:
    endpoint: "${platform.endpoint}/api/v1/memory"
    embedding_model: "bge-m3"

  workflow_engine:
    endpoint: "${platform.endpoint}/api/v1/workflows"
    poll_interval: 5

# 本地Agent配置
agent:
  default_model: "gpt-4"
  max_turns: 50
  temperature: 0.7

  # 启用的技能列表 (从平台获取)
  enabled_skills:
    - "skill-quant-analysis-v1"
    - "skill-risk-management-v1"
    - "skill-trade-execution-v1"

  # MCP服务配置 (从平台获取)
  mcp_servers:
    - "mcp-market-data"
    - "mcp-trading"
    - "mcp-risk-check"

# 记忆配置
memory:
  enabled: true
  scope: "workspace"  # user/workspace/org
  consolidation_interval: "1h"
```

## 6. 金融工作台适配

### 金融工作台架构

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    Financial Workbench (基于集中平台)                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Financial Workbench                             │   │
│  │                        (Ubuntu 24 Desktop)                          │   │
│  │                                                                      │   │
│  │  ┌─────────────────────────────────────────────────────────────┐    │   │
│  │  │                    AIZC CLI (总指挥)                         │    │   │
│  │  │                                                              │    │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │    │   │
│  │  │  │   Strategy   │  │   Market     │  │   Risk       │      │    │   │
│  │  │  │   Agent      │  │   Agent      │  │   Agent      │      │    │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘      │    │   │
│  │  │                                                              │    │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │    │   │
│  │  │  │   Trade      │  │   Backtest   │  │   Portfolio  │      │    │   │
│  │  │  │   Agent      │  │   Agent      │  │   Agent      │      │    │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘      │    │   │
│  │  │                                                              │    │   │
│  │  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │    │   │
│  │  │  │   ML         │  │   RL         │  │   Factor     │      │    │   │
│  │  │  │   Agent      │  │   Agent      │  │   Agent      │      │    │   │
│  │  │  └──────────────┘  └──────────────┘  └──────────────┘      │    │   │
│  │  └─────────────────────────────────────────────────────────────┘    │   │
│  │                                                                      │   │
│  │  ┌─────────────────────────────────────────────────────────────┐    │   │
│  │  │              Strategy Workflow Orchestrator                  │    │   │
│  │  │                                                              │    │   │
│  │  │  Monitor → Analyze → Signal → Risk Check → Execute          │    │   │
│  │  │                                                              │    │   │
│  │  │  - 调用平台工作流引擎                                         │    │   │
│  │  │  - 本地节点执行                                               │    │   │
│  │  │  - 与平台服务交互                                             │    │   │
│  │  └─────────────────────────────────────────────────────────────┘    │   │
│  │                                                                      │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Platform Services (集中)                         │   │
│  │                                                                      │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ Skill:       │  │ MCP:         │  │ Memory:      │             │   │
│  │  │ - quant      │  │ - market-data│  │ - market     │             │   │
│  │  │ - risk       │  │ - trading    │  │ - strategy   │             │   │
│  │  │ - trade      │  │ - risk-check │  │ - portfolio  │             │   │
│  │  │ - backtest   │  │              │  │              │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  │                                                                      │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ Workflow:    │  │ Model:       │  │ Shared:      │             │   │
│  │  │ - strategy   │  │ - gpt-4      │  │ - marketdata │             │   │
│  │  │ - backtest   │  │ - claude-3   │  │ - dex        │             │   │
│  │  │ - portfolio  │  │ - deepseek   │  │ - rl         │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 金融专用技能

```yaml
# 平台级金融技能配置

skills:
  # 量化分析技能
  - id: "skill-quant-analysis-v1"
    name: "量化分析"
    category: "financial"
    scope: "platform"
    description: "技术分析、指标计算、信号生成"
    content: |
      你是量化分析专家。使用以下工具进行分析：
      - get_market_data: 获取市场数据
      - calculate_indicators: 计算技术指标
      - generate_signals: 生成交易信号
    tools:
      - "get_market_data"
      - "calculate_indicators"
      - "generate_signals"
    mcp_servers:
      - "mcp-market-data"

  # 风险管理技能
  - id: "skill-risk-management-v1"
    name: "风险管理"
    category: "financial"
    scope: "platform"
    description: "风险评估、仓位管理、止损设置"
    content: |
      你是风险管理专家。使用以下工具：
      - assess_risk: 评估交易风险
      - calculate_position_size: 计算仓位大小
      - set_stop_loss: 设置止损
    tools:
      - "assess_risk"
      - "calculate_position_size"
      - "set_stop_loss"
    mcp_servers:
      - "mcp-risk-check"

  # 交易执行技能
  - id: "skill-trade-execution-v1"
    name: "交易执行"
    category: "financial"
    scope: "platform"
    description: "订单执行、滑点控制、成交分析"
    content: |
      你是交易执行专家。使用以下工具：
      - execute_order: 执行订单
      - check_order_status: 检查订单状态
      - analyze_fill: 分析成交情况
    tools:
      - "execute_order"
      - "check_order_status"
      - "analyze_fill"
    mcp_servers:
      - "mcp-trading"

  # 回测技能
  - id: "skill-backtest-v1"
    name: "策略回测"
    category: "financial"
    scope: "platform"
    description: "策略回测、绩效分析、参数优化"
    content: |
      你是回测专家。使用以下工具：
      - run_backtest: 运行回测
      - analyze_performance: 分析绩效
      - optimize_parameters: 优化参数
    tools:
      - "run_backtest"
      - "analyze_performance"
      - "optimize_parameters"
    mcp_servers:
      - "mcp-market-data"
      - "mcp-backtest-engine"
```

## 实施计划

### Phase 1: 集中服务搭建
1. 搭建Skill Registry服务
2. 搭建API/MCP Gateway
3. 搭建Memory Service
4. 搭建Workflow Engine

### Phase 2: AIZC CLI适配
1. 开发Platform Client SDK
2. 适配多工作空间架构
3. 集成集中服务调用

### Phase 3: 金融工作台适配
1. 开发金融专用技能
2. 配置金融MCP服务
3. 迁移现有工作流

### Phase 4: 多工作空间支持
1. 工作空间隔离实现
2. 跨工作空间协作
3. 权限和计费系统

## 总结

新架构特点：
1. **集中化管理**：技能、API、MCP、记忆、工作流全部平台级集中
2. **多工作空间**：每个工作空间通过AIZC CLI接入，共享平台服务
3. **租户隔离**：数据隔离但服务共享，降低成本
4. **统一入口**：AIZC CLI作为各工作空间的总指挥
5. **灵活扩展**：支持平台级、组织级、用户级、工作空间级多级配置
