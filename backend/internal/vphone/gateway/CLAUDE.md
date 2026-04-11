# 虚拟手机网关服务 (VPhone Gateway)

## 概述

虚拟手机网关是连接电商工作台、营销工作台与云虚拟手机资源的桥梁，提供虚拟手机的租用、管理和自动化运营能力。

## 核心功能

### 1. 租用管理 (GatewayService)
- 虚拟手机租用和释放
- 自动续费
- 配额管理
- 成本计算

### 2. 任务调度 (TaskService)
- 自动化任务队列
- 批量任务分发
- 任务状态监控
- 失败重试

### 3. AI 控制 (AIService)
- 视觉识别界面元素
- 自然语言指令执行
- 智能决策和操作

### 4. 计费系统 (BillingService)
- AIZC 结算
- 计费套餐管理
- 账单生成

## 目录结构

```
gateway/
├── module.go           # 模块初始化和路由注册
├── handler.go          # HTTP API 处理器
├── service/
│   ├── gateway.go      # 租用管理服务
│   ├── task.go         # 任务调度服务
│   ├── ai.go           # AI 自动化服务
│   └── billing.go      # 计费服务
├── repository/
│   └── repository.go   # 数据访问层
└── types/
    └── types.go        # 类型定义
```

## API 端点

### 租用管理
```
POST   /api/v1/vphone/gateway/rent          租用虚拟手机
POST   /api/v1/vphone/gateway/release       释放虚拟手机
GET    /api/v1/vphone/gateway/instances     查询租用列表
GET    /api/v1/vphone/gateway/instances/:id 查询实例详情
POST   /api/v1/vphone/gateway/instances/:id/renew 续费
```

### 任务管理
```
POST   /api/v1/vphone/gateway/tasks         创建任务
POST   /api/v1/vphone/gateway/batch-tasks   批量创建任务
GET    /api/v1/vphone/gateway/tasks         查询任务列表
GET    /api/v1/vphone/gateway/tasks/:id     查询任务详情
PUT    /api/v1/vphone/gateway/tasks/:id/cancel 取消任务
```

### AI 控制
```
POST   /api/v1/vphone/gateway/ai-action     执行 AI 操作
POST   /api/v1/vphone/gateway/ai-vision     视觉识别
```

### 计费
```
GET    /api/v1/vphone/gateway/billing/plans     计费套餐
GET    /api/v1/vphone/gateway/billing/records   计费记录
GET    /api/v1/vphone/gateway/billing/total     总消费
POST   /api/v1/vphone/gateway/billing/invoice   生成账单
```

## 使用示例

### 租用虚拟手机
```go
module, _ := gateway.NewModule(db, walletSvc, nil)

instances, err := module.gatewaySvc.RentInstances(ctx, &types.RentRequest{
    UserID:   "user_123",
    Count:    5,
    Duration: 24,
    Apps:     []string{"taobao", "douyin"},
    Scenario: "ecommerce",
    AutoRenew: true,
    EnableAI:  true,
})
```

### 创建自动化任务
```go
task, err := module.taskSvc.CreateTask(ctx, &types.CreateTaskRequest{
    UserID:     "user_123",
    InstanceID: "vp_001",
    Type:       types.TaskTypeAutoPublish,
    Config: types.JSONB{
        "platform": "douyin",
        "content": map[string]interface{}{
            "title": "新品上市",
            "description": "...",
        },
    },
})
```

### 执行 AI 操作
```go
err := module.aiSvc.ExecuteTask(ctx, "vp_001", "在抖音上发布视频", 10)
```

## 配置

```go
config := &service.Config{
    HourlyRate:          0.5,   // AIZC/小时
    DailyRate:           10,    // AIZC/天
    MonthlyRate:         200,   // AIZC/月
    AppSetupRate:        1,     // AIZC/应用
    AIRate:              2,     // AIZC/小时 (AI服务)
    MaxInstancesPerUser: 100,
    AutoRenewThreshold:  24,    // 提前24小时续费
}
```

## 数据模型

### Instance (租用实例)
```go
type Instance struct {
    ID         string     // 实例ID
    UserID     string     // 用户ID
    Status     RentStatus // active/expired/released
    Scenario   string     // 使用场景
    Apps       JSONB      // 已安装应用
    RentedAt   time.Time  // 租用时间
    ExpiresAt  time.Time  // 过期时间
    AutoRenew  bool       // 自动续费
    EnableAI   bool       // 启用AI
    HourlyRate float64    // 小时费率
}
```

### Task (自动化任务)
```go
type Task struct {
    ID          string     // 任务ID
    UserID      string     // 用户ID
    InstanceID  string     // 实例ID
    Type        TaskType   // 任务类型
    Status      TaskStatus // pending/running/completed/failed
    Config      JSONB      // 任务配置
    ScheduleAt  *time.Time // 计划执行时间
    RetryCount  int        // 重试次数
}
```

## 任务类型

- `auto_publish` - 自动发布内容
- `auto_follow` - 自动关注用户
- `auto_like` - 自动点赞
- `auto_comment` - 自动评论
- `auto_reply` - 自动回复
- `data_collect` - 数据采集
- `ai_operation` - AI 操作

## 集成方式

### 在 Router 中注册
```go
func (r *Router) registerVPhoneGatewayRoutes(group *gin.RouterGroup) error {
    module, err := gateway.NewModule(r.db, r.walletSvc, nil)
    if err != nil {
        return err
    }
    module.RegisterRoutes(group)
    return nil
}
```

---

**最后更新**: 2026-03-26
**版本**: v1.0.0
