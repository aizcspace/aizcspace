# AI Hub 集中管理平台

## 架构定位

GAAS Platform 的**多工作台总指挥中心**，管理所有工作台的共享资源。

```
                    ┌─────────────────────────────────────────┐
                    │              AI Hub 集中管理平台               │
                    ├─────────────────────────────────────────┤
                    │  ┌─────────┐  ┌─────────┐  ┌─────────┐  │
                    │  │  技能库  │  │  记忆库  │  │  MCP库  │  │
                    │  └─────────┘  └─────────┘  └─────────┘  │
                    │  ┌─────────┐  ┌─────────┐  ┌─────────┐  │
                    │  │ 工作流库 │  │  API库  │  │ 工具库  │  │
                    │  └─────────┘  └─────────┘  └─────────┘  │
                    └─────────────────────────────────────────┘
                                        │
            ┌─────────────────────────────┼─────────────────────────────┐
            │                         │                         │
    ┌──────┴──────┐         ┌──────┴──────┐         ┌──────┴──────┐
    │ 金融工作台  │         │  视频工作台  │         │ 开发工作台  │
    │ AIZC CLI    │         │  AIZC CLI    │         │  AIZC CLI    │
    └─────────────┘         └─────────────┘         └─────────────┘
```

## 核心模块

### 1. 技能中心 (Skills)

技能是可复用的 AI 能力单元，支持跨工作台共享。

```go
type Skill struct {
    ID          string   // UUID
    UserID      string   // 创建者
    WorkbenchID string   // 所属工作台
    Name        string   // 技能名称
    Category    string   // 金融/视频/通用
    Type        string   // agent/script/template
    Source      string   // 内置/用户创建/市场
    Config      JSONB    // 配置
    Manifest    JSONB    // 能力描述
    Tags        []string // 标签
    IsPublic    bool     // 是否公开
    Version     int      // 版本号
}
```

**API 端点**:
```
GET    /api/v1/hub/skills                    # 获取用户技能列表
POST   /api/v1/hub/skills                    # 创建技能
GET    /api/v1/hub/skills/public             # 获取公开技能
GET    /api/v1/hub/skills/by-category/:cat   # 按分类获取技能
GET    /api/v1/hub/skills/:id                # 获取技能详情
PUT    /api/v1/hub/skills/:id                # 更新技能
DELETE /api/v1/hub/skills/:id                # 删除技能
POST   /api/v1/hub/skills/:id/publish        # 发布到市场
```

### 2. 记忆中心 (Memory)

集中存储和管理用户的记忆数据，支持跨工作台同步。

```go
type Memory struct {
    ID          string     // UUID
    UserID      string     // 用户隔离
    WorkbenchID string     // 所属工作台
    Source      string     // 来源工作台
    Type        string     // session/context/preference/skill/history
    Key         string     // 记忆键
    Value       string     // 记忆值
    Metadata    JSONB      // 元数据
    ExpiresAt   *time.Time // 过期时间
}
```

**API 端点**:
```
GET    /api/v1/hub/memories                   # 获取用户记忆列表
POST   /api/v1/hub/memories                   # 存储记忆
GET    /api/v1/hub/memories/by-source/:src    # 按来源筛选
GET    /api/v1/hub/memories/by-workbench/:id  # 按工作台筛选
GET    /api/v1/hub/memories/:id               # 获取记忆详情
DELETE /api/v1/hub/memories/:id               # 删除记忆
POST   /api/v1/hub/memories/sync              # 同步记忆到工作台
```

### 3. MCP 中心

管理 MCP (Model Context Protocol) 服务器配置。

```go
type MCPConfig struct {
    ID           string   // UUID
    UserID       string   // 创建者
    WorkbenchID  string   // 所属工作台
    Name         string   // MCP名称
    Type         string   // official/community/private
    Endpoint     string   // 服务端点
    AuthConfig   JSONB    // 认证配置
    Capabilities []string // 能力列表
    Status       string   // active/inactive/testing
    HealthStatus JSONB    // 健康状态
}
```

**API 端点**:
```
GET    /api/v1/hub/mcps                # 获取MCP列表
POST   /api/v1/hub/mcps                # 注册MCP
GET    /api/v1/hub/mcps/active         # 获取活跃MCP
GET    /api/v1/hub/mcps/stats          # 获取MCP统计
GET    /api/v1/hub/mcps/:id            # 获取MCP详情
PUT    /api/v1/hub/mcps/:id            # 更新MCP
DELETE /api/v1/hub/mcps/:id            # 删除MCP
POST   /api/v1/hub/mcps/:id/test       # 测试连接
POST   /api/v1/hub/mcps/:id/activate   # 激活MCP
POST   /api/v1/hub/mcps/:id/deactivate # 停用MCP
GET    /api/v1/hub/mcps/:id/health     # 健康检查历史
PUT    /api/v1/hub/mcps/:id/capabilities # 更新能力
```

### 4. 工作流中心 (Workflows)

管理工作流模板，支持版本控制和跨工作台共享。

```go
type WorkflowTemplate struct {
    ID          string   // UUID
    UserID      string   // 创建者
    WorkbenchID string   // 所属工作台
    Name        string   // 工作流名称
    Category    string   // 金融/视频/通用
    Description string   // 描述
    Graph       JSONB    // 工作流图
    Variables   JSONB    // 变量定义
    Version     int      // 当前版本
    IsPublic    bool     // 是否公开
    Status      string   // draft/published/archived
}

type WorkflowVersion struct {
    ID          string   // UUID
    WorkflowID  string   // 关联工作流
    Version     int      // 版本号
    Graph       JSONB    // 工作流图
    Variables   JSONB    // 变量定义
    Description string   // 版本描述
}

type WorkflowExecution struct {
    ID         string   // UUID
    WorkflowID string   // 关联工作流
    UserID     string   // 执行者
    Input      JSONB    // 输入参数
    Output     JSONB    // 输出结果
    Status     string   // pending/running/success/failed/cancelled
}
```

**API 端点**:
```
GET    /api/v1/hub/workflows                    # 获取工作流列表
POST   /api/v1/hub/workflows                    # 创建工作流
GET    /api/v1/hub/workflows/public             # 获取公开工作流
GET    /api/v1/hub/workflows/stats              # 获取统计信息
GET    /api/v1/hub/workflows/:id                # 获取工作流详情
PUT    /api/v1/hub/workflows/:id                # 更新工作流
DELETE /api/v1/hub/workflows/:id                # 删除工作流
POST   /api/v1/hub/workflows/:id/publish        # 发布工作流
POST   /api/v1/hub/workflows/:id/unpublish     # 取消发布
POST   /api/v1/hub/workflows/:id/clone          # 克隆工作流
POST   /api/v1/hub/workflows/:id/execute        # 执行工作流

# 版本管理
GET    /api/v1/hub/workflows/:id/versions       # 获取版本列表
POST   /api/v1/hub/workflows/:id/versions       # 创建新版本
GET    /api/v1/hub/workflows/:id/versions/:v    # 获取特定版本
POST   /api/v1/hub/workflows/:id/rollback/:v    # 回滚到版本

# 执行记录
GET    /api/v1/hub/workflows/:id/executions     # 获取执行记录
GET    /api/v1/hub/workflows/executions/:eid    # 获取执行详情
```

### 5. 共享协议 (SharePolicy)

定义资源的共享规则。

```go
type SharePolicy struct {
    ID           string   // UUID
    UserID       string   // 资源所有者
    ResourceType string   // skill/memory/mcp/workflow
    ResourceID   string   // 资源ID
    Policy       string   // private/shared/org
    WorkbenchIDs []string // 允许的工作台列表
}
```

## 多工作台隔离

### 用户隔离
- 每个用户独立的资源空间
- user_id 作为资源隔离标识
- 用户只能访问自己的私有资源

### 工作台隔离
- 工作台可以有私有技能/记忆
- 公共资源可跨工作台共享
- 通过 workbench_id 字段标识

### 共享协议
- **private**: 仅资源所有者可访问
- **shared**: 指定工作台可访问
- **org**: 组织内所有工作台可访问

## 目录结构

```
backend/internal/hub/
├── types/
│   └── types.go           # 核心类型定义
├── repository/
│   ├── skill.go           # 技能数据访问
│   ├── memory.go          # 记忆数据访问
│   ├── mcp.go             # MCP数据访问
│   └── workflow.go        # 工作流数据访问
├── service/
│   ├── skill.go           # 技能业务逻辑
│   ├── skill_test.go      # 技能服务测试
│   ├── memory.go          # 记忆业务逻辑
│   ├── memory_test.go     # 记忆服务测试
│   ├── mcp.go             # MCP业务逻辑
│   ├── mcp_test.go        # MCP服务测试
│   ├── workflow.go        # 工作流业务逻辑
│   └── workflow_test.go   # 工作流服务测试
├── api/
│   └── handler.go         # HTTP API处理器
├── tool/                   # 工具市场子模块
│   ├── types.go
│   ├── repository.go
│   ├── service.go
│   ├── execution.go
│   ├── handler.go
│   └── module.go
├── deployment/             # 部署管理子模块
│   ├── types.go
│   ├── repository.go
│   ├── service.go
│   ├── harvest_controller.go
│   ├── k8s_controller.go
│   ├── edge_controller.go
│   ├── handler.go
│   └── module.go
└── module.go              # Hub模块入口
```

## 使用示例

### 创建技能
```go
import (
    "gaas-platform/backend/internal/hub"
    "gaas-platform/backend/internal/hub/types"
)

// 初始化模块
hubModule := hub.NewModule(db, logger)

// 注册路由
hubModule.RegisterRoutes(apiRouter)
```

### 使用服务层
```go
import (
    "context"
    "gaas-platform/backend/internal/hub/service"
    "gaas-platform/backend/internal/hub/types"
)

// 创建服务
skillService := service.NewSkillService(skillRepo)

// 创建技能
skill := &types.Skill{
    Name:     "Data Analysis",
    Category: "financial",
    Type:     "template",
    Config: types.JSONB{
        "model": "gpt-4",
        "temperature": 0.7,
    },
}
err := skillService.Create(context.Background(), skill)
```

### 调用 API
```bash
# 创建技能
curl -X POST http://api.example.com/api/v1/hub/skills \
  -H "Content-Type: application/json" \
  -H "X-User-ID: user1" \
  -d '{
    "name": "Data Analysis",
    "category": "financial",
    "type": "template",
    "config": {"model": "gpt-4"}
  }'

# 获取记忆列表
curl http://api.example.com/api/v1/hub/memories \
  -H "X-User-ID: user1"

# 注册 MCP
curl -X POST http://api.example.com/api/v1/hub/mcps \
  -H "Content-Type: application/json" \
  -H "X-User-ID: user1" \
  -d '{
    "name": "File System MCP",
    "type": "official",
    "endpoint": "https://mcp.example.com/filesystem",
    "capabilities": ["read_file", "write_file"]
  }'

# 创建工作流
curl -X POST http://api.example.com/api/v1/hub/workflows \
  -H "Content-Type: application/json" \
  -H "X-User-ID: user1" \
  -d '{
    "name": "Data Pipeline",
    "category": "general",
    "description": "ETL workflow",
    "graph": {"nodes": [...], "edges": [...]},
    "variables": {"input": "string", "output": "string"}
  }'
```

## 开发指南

### 添加新功能

1. 在 `types/types.go` 中定义类型
2. 在 `repository/` 中实现数据访问层
3. 在 `service/` 中实现业务逻辑层
4. 在 `api/handler.go` 中添加 HTTP 端点
5. 在 `module.go` 中初始化和注册
6. 添加单元测试

### 类型常量

```go
// 技能分类
SkillCategoryFinancial  = "financial"
SkillCategoryVideo      = "video"
SkillCategoryEcommerce  = "ecommerce"
SkillCategoryMarketing  = "marketing"
SkillCategoryGeneral    = "general"

// 技能类型
SkillTypeAgent     = "agent"
SkillTypeScript    = "script"
SkillTypeTemplate  = "template"

// 记忆类型
MemoryTypeSession    = "session"
MemoryTypeContext    = "context"
MemoryTypePreference = "preference"
MemoryTypeSkill      = "skill"
MemoryTypeHistory    = "history"

// MCP 类型
MCPTypeOfficial   = "official"
MCPTypeCommunity  = "community"
MCPTypePrivate    = "private"

// MCP 状态
MCPStatusActive    = "active"
MCPStatusInactive  = "inactive"
MCPStatusTesting   = "testing"

// 工作流状态
WorkflowStatusDraft     = "draft"
WorkflowStatusPublished = "published"
WorkflowStatusArchived  = "archived"

// 工作流执行状态
WorkflowExecutionStatusPending   = "pending"
WorkflowExecutionStatusRunning   = "running"
WorkflowExecutionStatusSuccess   = "success"
WorkflowExecutionStatusFailed    = "failed"
WorkflowExecutionStatusCancelled = "cancelled"
```

## 测试

运行单元测试：
```bash
cd backend/internal/hub
go test ./service/... -v
```

## 部署配置

```yaml
# Hub 服务配置
hub:
  port: 7080
  workbenches:
    - financial
    - video
    - ecommerce
    - marketing
    - dev
```

---

**维护者**: GAAS Platform Team
**版本**: v1.0
**最后更新**: 2026-03-28
