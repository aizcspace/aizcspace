# GAAS Platform - 多用户×多工作空间集中化架构

## 架构层级

```
┌─────────────────────────────────────────────────────────────────────────────────────────────┐
│                              GAAS Platform - 完整层级架构                                    │
├─────────────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                             │
│  Level 1: 平台层 (Platform Layer) - 所有用户共享                                            │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │  Platform Admin (平台管理员)                                                         │   │
│  │                                                                                     │   │
│  │  ┌─────────────────────────────────────────────────────────────────────────────┐   │   │
│  │  │  Platform Services (平台级服务)                                               │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐         │   │   │
│  │  │  │  Skill   │  │  API/MCP │  │  Memory  │  │ Workflow │  │  Model   │         │   │   │
│  │  │  │  Registry│  │  Gateway │  │  Service │  │  Engine  │  │  Router  │         │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘         │   │   │
│  │  │                                                                               │   │   │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐         │   │   │
│  │  │  │  Market  │  │   DEX    │  │   RL     │  │ Billing  │  │   Auth   │         │   │   │
│  │  │  │  Data    │  │  Service │  │  Service │  │  Service │  │  Service │         │   │   │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘         │   │   │
│  │  └─────────────────────────────────────────────────────────────────────────────┘   │   │
│  │                                                                                     │   │
│  │  Platform Resources: 平台级技能、公共MCP服务、全局知识库、公共模型路由              │   │
│  └─────────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                             │
│  Level 2: 用户层 (User Layer) - 每个用户独立                                                │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │  User A                                    User B                    User N         │   │
│  │  ┌─────────────────────┐                  ┌─────────────────────┐                  │   │
│  │  │  User A Resources   │                  │  User B Resources   │      ...         │   │
│  │  │                     │                  │                     │                  │   │
│  │  │  ┌───────────────┐  │                  │  ┌───────────────┐  │                  │   │
│  │  │  │ User Skills   │  │                  │  │ User Skills   │  │                  │   │
│  │  │  │ (用户技能)     │  │                  │  │ (用户技能)     │  │                  │   │
│  │  │  └───────────────┘  │                  │  └───────────────┘  │                  │   │
│  │  │                     │                  │                     │                  │   │
│  │  │  ┌───────────────┐  │                  │  ┌───────────────┐  │                  │   │
│  │  │  │ User Memory   │  │                  │  │ User Memory   │  │                  │   │
│  │  │  │ (用户记忆)     │  │                  │  │ (用户记忆)     │  │                  │   │
│  │  │  └───────────────┘  │                  │  └───────────────┘  │                  │   │
│  │  │                     │                  │                     │                  │   │
│  │  │  ┌───────────────┐  │                  │  ┌───────────────┐  │                  │   │
│  │  │  │ User Config   │  │                  │  │ User Config   │  │                  │   │
│  │  │  │ (用户配置)     │  │                  │  │ (用户配置)     │  │                  │   │
│  │  │  └───────────────┘  │                  │  └───────────────┘  │                  │   │
│  │  └─────────────────────┘                  └─────────────────────┘                  │   │
│  └─────────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                             │
│  Level 3: 工作空间层 (Workspace Layer) - 每个用户有多个工作空间                              │
│  ┌─────────────────────────────────────────────────────────────────────────────────────┐   │
│  │  User A's Workspaces:                                                               │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐            │   │
│  │  │ Workspace A1 │  │ Workspace A2 │  │ Workspace A3 │  │ Workspace AN │            │   │
│  │  │ (金融工作台)  │  │ (开发工作台)  │  │ (视频工作台)  │  │ (其他工作台)  │            │   │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘            │   │
│  │         │                 │                 │                 │                     │   │
│  │         └─────────────────┴─────────────────┴─────────────────┘                     │   │
│  │                                   │                                                  │   │
│  │                           AIZC CLI (每个工作空间)                                    │   │
│  │                           - 本地Agent执行                                           │   │
│  │                           - 调用平台服务                                            │   │
│  │                           - 工作空间级记忆                                          │   │
│  └───────────────────────────────────┼──────────────────────────────────────────────────┘   │
│                                      │                                                      │
│  Level 4: 共享基础设施层 (Infrastructure Layer)                                             │
│  ┌───────────────────────────────────┼──────────────────────────────────────────────────┐   │
│  │                                   ▼                                                  │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │   │
│  │  │PostgreSQL│ │  Redis   │ │  MinIO   │ │   NATS   │ │Weaviate/ │ │ Prometheus│   │   │
│  │  │ (主数据) │ │ (缓存)   │ │(对象存储)│ │(消息队列)│ │ Qdrant   │ │  Grafana │   │   │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────┘    │   │
│  │                                                                                     │   │
│  │  数据隔离策略:                                                                       │   │
│  │  - PostgreSQL: tenant_id 字段隔离                                                   │   │
│  │  - Redis: 前缀隔离 (user:{id}:key)                                                   │   │
│  │  - MinIO: bucket per user or path prefix                                            │   │
│  │  - Weaviate: collection per user or metadata filter                                 │   │
│  └─────────────────────────────────────────────────────────────────────────────────────┘   │
│                                                                                             │
└─────────────────────────────────────────────────────────────────────────────────────────────┘
```

## 数据隔离与共享模型

### 1. 技能隔离模型

```go
// 技能范围层级
type SkillScope int

const (
    SkillScopePlatform  SkillScope = iota  // 平台级 - 所有用户可用
    SkillScopeOrg                           // 组织级 - 组织内可用
    SkillScopeUser                          // 用户级 - 仅创建者可用
    SkillScopeWorkspace                     // 工作空间级 - 仅特定工作空间可用
)

// 技能数据结构
type Skill struct {
    ID          string     `json:"id" gorm:"primaryKey"`
    Name        string     `json:"name"`
    Version     string     `json:"version"`

    // 范围信息
    Scope       SkillScope `json:"scope"`           // 技能范围层级
    PlatformID  string     `json:"platform_id"`     // 平台ID (平台级技能)
    OrgID       string     `json:"org_id"`          // 组织ID (组织级技能)
    UserID      string     `json:"user_id"`         // 用户ID (用户级技能)
    WorkspaceID string     `json:"workspace_id"`    // 工作空间ID (工作空间级技能)

    // 可见性
    Visibility  Visibility `json:"visibility"`      // public/private/org

    // 内容
    Category    string     `json:"category"`        // 分类: financial/dev/video
    Description string     `json:"description"`
    Content     string     `json:"content"`         // 技能内容 (prompt)

    // 依赖
    Tools       []string   `json:"tools" gorm:"serializer:json"`
    MCPServers  []string   `json:"mcp_servers" gorm:"serializer:json"`

    // 统计
    UsageCount  int        `json:"usage_count"`
    Rating      float64    `json:"rating"`

    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
}

// 技能查询 (带权限检查)
func (s *SkillService) ListSkills(ctx context.Context, req *ListSkillsRequest) ([]*Skill, error) {
    userID := GetUserID(ctx)
    workspaceID := req.WorkspaceID

    query := s.db.Model(&Skill{})

    // 权限过滤: 用户可以看到
    // 1. 平台级技能
    // 2. 同组织的组织级技能
    // 3. 自己的用户级技能
    // 4. 指定工作空间的工作空间级技能 (如果用户有权限)
    query = query.Where("scope = ? OR (scope = ? AND org_id = ?) OR (scope = ? AND user_id = ?) OR (scope = ? AND workspace_id = ?)",
        SkillScopePlatform,
        SkillScopeOrg, GetUserOrgID(ctx),
        SkillScopeUser, userID,
        SkillScopeWorkspace, workspaceID,
    )

    // 其他过滤条件
    if req.Category != "" {
        query = query.Where("category = ?", req.Category)
    }

    var skills []*Skill
    if err := query.Find(&skills).Error; err != nil {
        return nil, err
    }

    return skills, nil
}
```

### 2. 记忆隔离模型

```go
// 记忆范围层级
type MemoryScope int

const (
    MemoryScopeGlobal    MemoryScope = iota  // 全局知识 - 所有用户共享
    MemoryScopeOrg                            // 组织知识 - 组织内共享
    MemoryScopeUser                           // 用户记忆 - 跨工作空间
    MemoryScopeWorkspace                      // 工作空间记忆 - 仅特定工作空间
)

// 记忆数据结构
type Memory struct {
    ID          string                 `json:"id" gorm:"primaryKey"`
    Type        MemoryType             `json:"type"`           // fact/context/preference

    // 范围信息
    Scope       MemoryScope            `json:"scope"`
    PlatformID  string                 `json:"platform_id"`
    OrgID       string                 `json:"org_id"`
    UserID      string                 `json:"user_id"`
    WorkspaceID string                 `json:"workspace_id"`

    // 内容
    Content     string                 `json:"content"`
    Embedding   pgvector.Vector        `json:"embedding" gorm:"type:vector(1536)"`

    // 元数据
    Metadata    map[string]interface{} `json:"metadata" gorm:"serializer:json"`
    Confidence  float64                `json:"confidence"`

    // 时间
    ExpiresAt   *time.Time             `json:"expires_at"`
    CreatedAt   time.Time              `json:"created_at"`
    UpdatedAt   time.Time              `json:"updated_at"`
}

// 记忆查询 (层级聚合)
func (s *MemoryService) QueryMemory(ctx context.Context, req *MemoryQueryRequest) (*MemoryQueryResult, error) {
    userID := GetUserID(ctx)
    workspaceID := req.WorkspaceID
    orgID := GetUserOrgID(ctx)

    // 构建查询 - 按优先级排序
    // 1. 工作空间级记忆 (最相关)
    // 2. 用户级记忆
    // 3. 组织级记忆
    // 4. 全局知识

    query := s.db.Model(&Memory{})

    // 向量相似度搜索
    query = query.Select("*, embedding <=> ? as distance", pgvector.NewVector(req.Embedding))

    // 范围过滤
    query = query.Where("(scope = ? AND workspace_id = ?) OR (scope = ? AND user_id = ?) OR (scope = ? AND org_id = ?) OR (scope = ?)",
        MemoryScopeWorkspace, workspaceID,
        MemoryScopeUser, userID,
        MemoryScopeOrg, orgID,
        MemoryScopeGlobal,
    )

    // 其他过滤
    if req.Type != "" {
        query = query.Where("type = ?", req.Type)
    }

    query = query.Order("distance").Limit(req.Limit)

    var memories []*Memory
    if err := query.Find(&memories).Error; err != nil {
        return nil, err
    }

    return &MemoryQueryResult{Memories: memories}, nil
}

// 构建上下文 (多层级聚合)
func (s *MemoryService) BuildContext(ctx context.Context, req *BuildContextRequest) (*ContextResult, error) {
    // 1. 查询各层级记忆
    workspaceMemories, _ := s.queryScopeMemory(ctx, MemoryScopeWorkspace, req.WorkspaceID, req.Query)
    userMemories, _ := s.queryScopeMemory(ctx, MemoryScopeUser, req.UserID, req.Query)
    orgMemories, _ := s.queryScopeMemory(ctx, MemoryScopeOrg, req.OrgID, req.Query)
    globalMemories, _ := s.queryScopeMemory(ctx, MemoryScopeGlobal, "", req.Query)

    // 2. 按优先级合并
    context := &ContextResult{
        WorkspaceContext: formatMemories(workspaceMemories),
        UserContext:      formatMemories(userMemories),
        OrgContext:       formatMemories(orgMemories),
        GlobalContext:    formatMemories(globalMemories),
    }

    return context, nil
}
```

### 3. MCP服务隔离模型

```go
// MCP服务范围
type MCPScope int

const (
    MCPScopePlatform MCPScope = iota  // 平台级MCP - 所有用户可用
    MCPScopeOrg                        // 组织级MCP - 组织内可用
    MCPScopeUser                       // 用户级MCP - 仅创建者可用
    MCPScopeWorkspace                  // 工作空间级MCP - 仅特定工作空间
)

// MCP服务数据结构
type MCPServer struct {
    ID          string         `json:"id" gorm:"primaryKey"`
    Name        string         `json:"name"`
    Description string         `json:"description"`

    // 范围信息
    Scope       MCPScope       `json:"scope"`
    PlatformID  string         `json:"platform_id"`
    OrgID       string         `json:"org_id"`
    UserID      string         `json:"user_id"`
    WorkspaceID string         `json:"workspace_id"`

    // 配置
    Type        string         `json:"type"`  // stdio/sse/http
    Config      MCPServerConfig `json:"config" gorm:"serializer:json"`

    // 工具列表
    Tools       []MCPTool      `json:"tools" gorm:"serializer:json"`

    // 状态
    Status      string         `json:"status"`  // active/inactive/error

    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
}

// 获取用户可用的MCP服务 (工作空间上下文)
func (s *MCPServerService) ListAvailableServers(ctx context.Context, workspaceID string) ([]*MCPServer, error) {
    userID := GetUserID(ctx)
    orgID := GetUserOrgID(ctx)

    query := s.db.Model(&MCPServer{}).Where("status = ?", "active")

    // 范围过滤
    query = query.Where("scope = ? OR (scope = ? AND org_id = ?) OR (scope = ? AND user_id = ?) OR (scope = ? AND workspace_id = ?)",
        MCPScopePlatform,
        MCPScopeOrg, orgID,
        MCPScopeUser, userID,
        MCPScopeWorkspace, workspaceID,
    )

    var servers []*MCPServer
    if err := query.Find(&servers).Error; err != nil {
        return nil, err
    }

    return servers, nil
}
```

### 4. 工作流隔离模型

```go
// 工作流范围
type WorkflowScope int

const (
    WorkflowScopePlatform WorkflowScope = iota  // 平台级工作流模板
    WorkflowScopeOrg                             // 组织级工作流
    WorkflowScopeUser                            // 用户级工作流
    WorkflowScopeWorkspace                       // 工作空间级工作流
)

// 工作流数据结构
type Workflow struct {
    ID          string                 `json:"id" gorm:"primaryKey"`
    Name        string                 `json:"name"`
    Description string                 `json:"description"`

    // 范围信息
    Scope       WorkflowScope          `json:"scope"`
    PlatformID  string                 `json:"platform_id"`
    OrgID       string                 `json:"org_id"`
    UserID      string                 `json:"user_id"`
    WorkspaceID string                 `json:"workspace_id"`

    // 工作流定义
    Nodes       []WorkflowNode         `json:"nodes" gorm:"serializer:json"`
    Edges       []WorkflowEdge         `json:"edges" gorm:"serializer:json"`
    Variables   map[string]interface{} `json:"variables" gorm:"serializer:json"`

    // 触发器
    Triggers    []WorkflowTrigger      `json:"triggers" gorm:"serializer:json"`

    // 状态
    Status      string                 `json:"status"`  // active/inactive/draft
    Version     int                    `json:"version"`

    CreatedAt   time.Time              `json:"created_at"`
    UpdatedAt   time.Time              `json:"updated_at"`
}

// 执行实例 (绑定到具体工作空间)
type WorkflowExecution struct {
    ID          string                 `json:"id" gorm:"primaryKey"`
    WorkflowID  string                 `json:"workflow_id"`

    // 执行上下文
    UserID      string                 `json:"user_id"`
    WorkspaceID string                 `json:"workspace_id"`
    OrgID       string                 `json:"org_id"`

    // 执行状态
    Status      string                 `json:"status"`  // pending/running/completed/failed
    Input       map[string]interface{} `json:"input" gorm:"serializer:json"`
    Output      map[string]interface{} `json:"output" gorm:"serializer:json"`
    NodeStates  map[string]NodeState   `json:"node_states" gorm:"serializer:json"`

    // 时间
    StartedAt   time.Time              `json:"started_at"`
    EndedAt     *time.Time             `json:"ended_at"`

    CreatedAt   time.Time              `json:"created_at"`
}
```

## AIZC CLI 多用户×多工作空间配置

```yaml
# ~/.aizc/config.yaml

# 用户身份
user:
  id: "user-123"
  org_id: "org-456"
  api_key: "$USER_API_KEY"

# 平台连接
platform:
  endpoint: "https://api.gaas-platform.com"

# 当前工作空间 (可通过 aizc workspace switch 切换)
current_workspace:
  id: "ws-financial-001"
  name: "金融工作台"
  type: "financial"

# 用户所有工作空间
workspaces:
  - id: "ws-financial-001"
    name: "金融工作台"
    type: "financial"
    enabled_skills:
      - "skill-quant-analysis-v1"
      - "skill-risk-management-v1"
      - "skill-trade-execution-v1"
    enabled_mcp_servers:
      - "mcp-market-data"
      - "mcp-trading"

  - id: "ws-dev-001"
    name: "开发工作台"
    type: "dev"
    enabled_skills:
      - "skill-code-review-v1"
      - "skill-debug-v1"
    enabled_mcp_servers:
      - "mcp-github"
      - "mcp-postgres"

  - id: "ws-video-001"
    name: "视频工作台"
    type: "video"
    enabled_skills:
      - "skill-video-edit-v1"
      - "skill-subtitle-v1"
    enabled_mcp_servers:
      - "mcp-ffmpeg"

# 从平台动态获取的配置 (缓存)
cache:
  skills_ttl: 300
  mcp_servers_ttl: 300
  memory_ttl: 60
```

## 服务API设计

### 统一上下文传递

每个API请求都需要传递用户和工作空间上下文：

```go
// 请求上下文
type RequestContext struct {
    UserID      string `header:"X-User-ID"`
    OrgID       string `header:"X-Org-ID"`
    WorkspaceID string `header:"X-Workspace-ID"`
    APIKey      string `header:"X-API-Key"`
}

// 中间件注入上下文
func ContextMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        ctx := &RequestContext{
            UserID:      c.GetHeader("X-User-ID"),
            OrgID:       c.GetHeader("X-Org-ID"),
            WorkspaceID: c.GetHeader("X-Workspace-ID"),
            APIKey:      c.GetHeader("X-API-Key"),
        }

        // 验证API Key并获取用户信息
        user, err := authService.ValidateAPIKey(ctx.APIKey)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
            return
        }

        ctx.UserID = user.ID
        ctx.OrgID = user.OrgID

        c.Set("ctx", ctx)
        c.Next()
    }
}
```

### 技能服务API

```go
// 获取当前工作空间可用的技能
GET /api/v1/workspaces/{workspace_id}/skills
Response:
{
    "skills": [
        {
            "id": "skill-quant-analysis-v1",
            "name": "量化分析",
            "scope": "platform",
            "category": "financial",
            "enabled": true
        },
        {
            "id": "skill-user-custom-v1",
            "name": "我的自定义技能",
            "scope": "user",
            "category": "financial",
            "enabled": true
        }
    ]
}

// 在工作空间中启用/禁用技能
POST /api/v1/workspaces/{workspace_id}/skills/{skill_id}/enable
POST /api/v1/workspaces/{workspace_id}/skills/{skill_id}/disable

// 执行技能 (在工作空间上下文中)
POST /api/v1/workspaces/{workspace_id}/skills/{skill_id}/execute
Body:
{
    "input": {
        "symbol": "BTC/USDT",
        "timeframe": "1h"
    },
    "context": {
        "portfolio": {...},
        "market_data": {...}
    }
}
```

### 记忆服务API

```go
// 存储记忆 (自动根据scope存储到对应层级)
POST /api/v1/workspaces/{workspace_id}/memory/store
Body:
{
    "type": "fact",
    "scope": "workspace",  // workspace/user/org
    "content": "用户偏好使用RSI指标",
    "metadata": {
        "category": "preference",
        "confidence": 0.95
    }
}

// 查询记忆 (自动聚合多层级)
POST /api/v1/workspaces/{workspace_id}/memory/query
Body:
{
    "query": "用户喜欢什么指标",
    "scopes": ["workspace", "user", "org"],  // 要查询的层级
    "limit": 10
}
Response:
{
    "memories": [
        {
            "scope": "workspace",
            "content": "工作空间偏好使用技术分析",
            "relevance": 0.92
        },
        {
            "scope": "user",
            "content": "用户偏好使用RSI指标",
            "relevance": 0.88
        }
    ]
}

// 构建完整上下文
POST /api/v1/workspaces/{workspace_id}/memory/context
Body:
{
    "query": "当前市场分析",
    "include_scopes": ["workspace", "user", "org", "global"]
}
Response:
{
    "context": {
        "workspace": "工作空间当前进行BTC/USDT交易",
        "user": "用户偏好趋势跟踪策略",
        "org": "组织风险承受能力高",
        "global": "当前市场处于牛市"
    }
}
```

### MCP服务API

```go
// 获取工作空间可用的MCP服务
GET /api/v1/workspaces/{workspace_id}/mcp-servers
Response:
{
    "servers": [
        {
            "id": "mcp-market-data",
            "name": "市场数据MCP",
            "scope": "platform",
            "tools": [
                {"name": "get_price", "description": "获取价格"},
                {"name": "get_klines", "description": "获取K线"}
            ]
        }
    ]
}

// 调用MCP工具
POST /api/v1/workspaces/{workspace_id}/mcp/{server_id}/call
Body:
{
    "tool": "get_price",
    "params": {
        "symbol": "BTC/USDT"
    }
}
```

### 工作流服务API

```go
// 获取工作空间的工作流
GET /api/v1/workspaces/{workspace_id}/workflows

// 在工作空间中创建工作流
POST /api/v1/workspaces/{workspace_id}/workflows
Body:
{
    "name": "趋势跟踪策略",
    "nodes": [...],
    "edges": [...]
}

// 执行工作流
POST /api/v1/workspaces/{workspace_id}/workflows/{workflow_id}/execute
Body:
{
    "input": {
        "symbol": "BTC/USDT"
    }
}

// 获取工作空间执行历史
GET /api/v1/workspaces/{workspace_id}/executions
```

## 数据库设计

### 多租户数据隔离

```sql
-- 所有表都包含租户字段
CREATE TABLE skills (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    scope VARCHAR(50) NOT NULL,  -- platform/org/user/workspace

    -- 租户字段
    platform_id VARCHAR(255),
    org_id VARCHAR(255),
    user_id VARCHAR(255),
    workspace_id VARCHAR(255),

    -- 内容
    category VARCHAR(100),
    content TEXT,
    tools JSONB,
    mcp_servers JSONB,

    -- 统计
    usage_count INT DEFAULT 0,
    rating DECIMAL(3,2),

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- 索引
    INDEX idx_scope_platform (scope, platform_id),
    INDEX idx_scope_org (scope, org_id),
    INDEX idx_scope_user (scope, user_id),
    INDEX idx_scope_workspace (scope, workspace_id),
    INDEX idx_category (category)
);

CREATE TABLE memories (
    id VARCHAR(255) PRIMARY KEY,
    type VARCHAR(50) NOT NULL,  -- fact/context/preference
    scope VARCHAR(50) NOT NULL,

    -- 租户字段
    platform_id VARCHAR(255),
    org_id VARCHAR(255),
    user_id VARCHAR(255),
    workspace_id VARCHAR(255),

    content TEXT NOT NULL,
    embedding VECTOR(1536),
    metadata JSONB,
    confidence DECIMAL(3,2),

    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- 索引
    INDEX idx_scope_workspace (scope, workspace_id),
    INDEX idx_scope_user (scope, user_id),
    INDEX idx_embedding USING ivfflat (embedding vector_cosine_ops)
);

CREATE TABLE workflow_executions (
    id VARCHAR(255) PRIMARY KEY,
    workflow_id VARCHAR(255) NOT NULL,

    -- 执行上下文 (租户信息)
    user_id VARCHAR(255) NOT NULL,
    workspace_id VARCHAR(255) NOT NULL,
    org_id VARCHAR(255),

    status VARCHAR(50) NOT NULL,
    input JSONB,
    output JSONB,
    node_states JSONB,

    started_at TIMESTAMP,
    ended_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- 索引
    INDEX idx_workspace (workspace_id),
    INDEX idx_user (user_id),
    INDEX idx_status (status)
);
```

## 总结

新架构特点：

1. **四层架构**: 平台层 → 用户层 → 工作空间层 → 基础设施层
2. **多维度隔离**: 平台/组织/用户/工作空间四级范围
3. **数据隔离**: 通过scope字段和租户ID实现软隔离
4. **资源共享**: 平台级服务所有用户共享，降低成本
5. **灵活配置**: 每个工作空间可独立配置启用的技能和MCP
6. **统一上下文**: API统一传递user/workspace/org上下文
7. **层级记忆**: 工作空间级 → 用户级 → 组织级 → 全局级
