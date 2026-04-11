# Workflow API

GAAS Platform Workflow 模块的 HTTP API 层实现。

## 目录结构

```
api/
├── doc.go              # 包文档
├── dto.go              # 请求/响应 DTO
├── handler.go          # HTTP 处理器
├── handler_test.go     # 处理器测试
├── middleware.go       # 认证和权限中间件
├── middleware_test.go  # 中间件测试
├── node_types.go       # 节点类型定义
├── openapi.yaml        # OpenAPI/Swagger 文档
├── routes.go           # 路由定义
└── README.md           # 本文档
```

## 功能特性

### API 端点

#### 工作流管理
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/workflows | 创建工作流 |
| GET | /api/v1/workflows | 获取工作流列表 |
| GET | /api/v1/workflows/:id | 获取工作流详情 |
| PUT | /api/v1/workflows/:id | 更新工作流 |
| DELETE | /api/v1/workflows/:id | 删除工作流 |
| POST | /api/v1/workflows/:id/execute | 执行工作流 |
| GET | /api/v1/workflows/:id/runs | 获取执行历史 |

#### 执行管理
| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/v1/runs/:id | 获取执行详情 |
| POST | /api/v1/runs/:id/cancel | 取消执行 |
| GET | /api/v1/runs/:id/logs | 获取执行日志 |
| GET | /api/v1/runs/:id/stream | 流式获取执行结果（SSE） |

#### AI 生成
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/workflows/generate | AI 生成工作流 |
| POST | /api/v1/workflows/validate | 验证工作流 |

#### 节点类型
| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/v1/nodes/types | 获取支持的节点类型 |
| GET | /api/v1/nodes/:type/schema | 获取节点配置 Schema |

#### 管理员接口
| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/v1/admin/workflows | 获取所有工作流 |
| GET | /api/v1/admin/runs | 获取所有执行记录 |
| GET | /api/v1/admin/stats | 获取系统统计 |

### 中间件

| 中间件 | 功能 |
|--------|------|
| AuthMiddleware | JWT/Keycloak 认证 |
| RequireRole | 角色权限检查 |
| RateLimitMiddleware | 请求限流 |
| CORSMiddleware | 跨域处理 |
| LoggerMiddleware | 请求日志 |
| RecoveryMiddleware | 错误恢复 |
| RequestIDMiddleware | 请求ID生成 |
| WorkspaceMiddleware | 工作空间上下文 |
| ValidationMiddleware | 请求验证 |
| TimeoutMiddleware | 请求超时控制 |

### 节点类型

与前端 `nodeCatalog.ts` 中的节点类型对应：

- **r2r**: RAG和检索节点（search, rag, index, ingest, embedding）
- **api**: API集成节点（http, slack, github, openai）
- **mcp**: MCP工具节点（browser, repo, shell）
- **control**: 控制流节点（start, end, if, switch, parallel, delay, retry, cron, webhook）
- **common**: 通用节点（db, storage, llm, transform, script, var, notify, subflow）
- **skill**: Skill执行节点

## 使用示例

### 基本使用

```go
package main

import (
    "github.com/gaas-platform/backend/internal/workflow/api"
)

func main() {
    // 创建工作流服务（需要实现 WorkflowService 接口）
    service := NewMyWorkflowService()

    // 创建处理器
    handler := api.NewWorkflowHandler(service)

    // 配置路由
    config := api.DefaultRouterConfig()
    config.JWTSecret = "your-secret"
    config.AllowedOrigins = []string{"https://yourdomain.com"}

    router := api.SetupRouter(handler, config)

    // 启动服务器
    router.Run(":8080")
}
```

### 使用自定义服务

```go
// 实现 WorkflowService 接口
type MyWorkflowService struct {
    db *sql.DB
}

func (s *MyWorkflowService) CreateWorkflow(ctx interface{}, userID string, req *api.CreateWorkflowRequest) (*api.WorkflowResponse, error) {
    // 实现创建工作流逻辑
}

// 其他方法实现...

// 使用
service := &MyWorkflowService{db: db}
handler := api.NewWorkflowHandler(service)
router := api.SetupRouter(handler, nil)
```

### 测试

```go
// 使用 Mock 服务进行测试
mockService := new(MockWorkflowService)
handler := api.NewWorkflowHandler(mockService)

// 设置预期
mockService.On("CreateWorkflow", mock.Anything, "user-1", mock.Anything).
    Return(&api.WorkflowResponse{ID: "wf-1"}, nil)

// 测试请求
// ...
```

## API 响应格式

### 成功响应

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "wf-123",
    "name": "My Workflow"
  }
}
```

### 分页响应

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {"id": "wf-1", "name": "Workflow 1"},
    {"id": "wf-2", "name": "Workflow 2"}
  ],
  "meta": {
    "page": 1,
    "page_size": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

### 错误响应

```json
{
  "code": 400,
  "message": "invalid request parameters"
}
```

## 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| WORKFLOW_JWT_SECRET | JWT 密钥 | your-secret-key |
| WORKFLOW_RATE_LIMIT | 限流速率 (req/s) | 100 |
| WORKFLOW_RATE_BURST | 限流突发值 | 200 |
| WORKFLOW_CORS_ORIGINS | 允许的CORS来源 | * |
| WORKFLOW_TIMEOUT | 请求超时时间 | 30s |

## 依赖

- github.com/gin-gonic/gin - Web 框架
- github.com/google/uuid - UUID 生成
- golang.org/x/time/rate - 限流器
- github.com/stretchr/testify - 测试框架

## 生成 OpenAPI 文档

```bash
# 使用 swagger 工具生成文档
swagger generate spec -o ./api/swagger.json

# 或者使用 swag 工具
swag init -g handler.go -d ./api -o ./api/docs
```

## 测试

```bash
# 运行所有测试
cd /home/anzhe/gaas-platform/backend/internal/workflow/api
go test -v ./...

# 运行特定测试
go test -v -run TestCreateWorkflow

# 生成测试覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 许可证

MIT License
