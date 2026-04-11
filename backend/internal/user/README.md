# User Header API 模块

## 概述

User Header API 模块提供用户仪表板头部统计信息，包括项目统计、钱包信息和系统运行时信息。

## API 端点

### GET /api/v1/user/header

获取用户头部统计信息。

#### 请求

```http
GET /api/v1/user/header
Authorization: Bearer <token>  # 可选，用于获取真实用户数据
```

#### 响应

```json
{
  "projects": {
    "total": 10,
    "approvedCount": 5,
    "pendingCount": 3
  },
  "wallet": {
    "balance": 1000.50,
    "currency": "AIZC"
  },
  "system": {
    "gpuAvailable": true,
    "runtime": {
      "status": "running",
      "lastHeartbeat": "2026-03-25T10:00:00Z",
      "cpu": {
        "total": 8,
        "usedPercent": 45.0
      },
      "memory": {
        "totalGB": 16.0,
        "usedGB": 8.0
      },
      "gpu": {
        "total": 4,
        "active": 2,
        "usedPercent": 50.0
      }
    }
  }
}
```

#### 字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| `projects.total` | int64 | 用户项目总数 |
| `projects.approvedCount` | int64 | 已批准的项目数 |
| `projects.pendingCount` | int64 | 待审核的项目数 |
| `wallet.balance` | float64 | 钱包余额 |
| `wallet.currency` | string | 货币类型（AIZC） |
| `system.gpuAvailable` | bool | GPU 是否可用 |
| `system.runtime.status` | string | 运行时状态 |
| `system.runtime.cpu.usedPercent` | float64 | CPU 使用率 |
| `system.runtime.memory.usedGB` | float64 | 内存使用量（GB） |
| `system.runtime.gpu.active` | int | 活跃 GPU 数量 |
| `system.runtime.gpu.usedPercent` | float64 | GPU 使用率 |

## 文件结构

```
internal/user/
├── api/
│   ├── handler.go       # HTTP 处理器
│   └── handler_test.go  # 单元测试
├── service/
│   └── project_service.go  # 项目服务
└── repository/
    └── mock_project_repo.go  # 模拟项目仓库
```

## 测试

运行测试：

```bash
go test ./internal/user/api/... -v
```

## 集成说明

### 在 main.go 中注册路由

```go
import (
    userapi "gaas-platform/backend/internal/user/api"
    userrepo "gaas-platform/backend/internal/user/repository"
    userservice "gaas-platform/backend/internal/user/service"
)

// 初始化服务和处理器
projectRepo := userrepo.NewMockProjectRepository()
projectService := userservice.NewProjectService(projectRepo)
userHandler := userapi.NewHandler(projectService)

// 注册路由
userHandler.RegisterRoutes(v1)
```

## 待办事项

- [ ] 实现真实的项目仓库（连接数据库）
- [ ] 集成钱包服务获取真实余额
- [ ] 集成运行时服务获取真实系统指标
- [ ] 添加缓存层（Redis）优化性能
- [ ] 添加请求限流保护
