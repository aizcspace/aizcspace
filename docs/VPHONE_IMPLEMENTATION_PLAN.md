# 虚拟手机集群管理系统 - 实现计划

## 概述

基于 [VPHONE_CLUSTER_ARCHITECTURE.md](./VPHONE_CLUSTER_ARCHITECTURE.md) 设计文档的实施计划。

## Phase 1: 基础架构 (Week 1-2)

### 1.1 VPhone Gateway 核心

**文件位置**: `backend/internal/vphone/`

```
vphone/
├── cmd/
│   └── gateway/
│       └── main.go           # Gateway 入口
├── cmd/
│   └── agent/
│       └── main.go           # Agent 入口
├── pkg/
│   ├── api/
│   │   ├── http.go           # REST API
│   │   ├── websocket.go      # WebSocket 处理
│   │   └── grpc.go           # gRPC 服务
│   ├── scheduler/
│   │   ├── queue.go          # 任务队列
│   │   └── priority.go       # 优先级调度
│   ├── cluster/
│   │   ├── manager.go        # Agent 集群管理
│   │   └── health.go         # 健康检查
│   ├── device/
│   │   ├── store.go          # 设备存储
│   │   └── controller.go     # 设备控制
│   └── stream/
│       ├── broadcaster.go    # 投屏广播
│       └── encoder.go        # 视频编码
└── proto/
    └── vphone.proto          # Protobuf 定义
```

**关键接口**:

```go
// pkg/api/http.go
func NewHTTPServer(gateway *Gateway) *http.Server {
    router := gin.New()
    
    // 设备管理
    router.GET("/api/v1/vphone/devices", gateway.ListDevices)
    router.POST("/api/v1/vphone/devices", gateway.CreateDevice)
    router.GET("/api/v1/vphone/devices/:id", gateway.GetDevice)
    router.DELETE("/api/v1/vphone/devices/:id", gateway.DeleteDevice)
    
    // 任务管理
    router.POST("/api/v1/vphone/devices/:id/tasks", gateway.CreateTask)
    router.GET("/api/v1/vphone/tasks/:taskId", gateway.GetTask)
    router.DELETE("/api/v1/vphone/tasks/:taskId", gateway.CancelTask)
    
    // 设置
    router.GET("/api/v1/vphone/settings", gateway.GetSettings)
    router.PUT("/api/v1/vphone/settings", gateway.UpdateSettings)
    
    // WebSocket
    router.GET("/api/v1/vphone/devices/:id/stream", gateway.HandleWebSocket)
    
    return &http.Server{Handler: router}
}
```

### 1.2 NATS 消息总线

**Docker Compose**:
```yaml
nats:
  image: nats:2-alpine
  ports:
    - "4222:4222"
    - "8222:8222"
  command: --jetstream --store_dir /data/jetstream
```

**主题规划**:
- `vphone.device.*.status` - 设备状态
- `vphone.task.*.*` - 任务事件
- `vphone.agent.*.heartbeat` - Agent心跳

### 1.3 数据存储

**PostgreSQL 表结构**:

```sql
-- 设备表
CREATE TABLE vphone_devices (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) DEFAULT 'offline',
    resolution VARCHAR(50),
    adb_host VARCHAR(255),
    adb_port INTEGER,
    bound_workbenches TEXT[], -- PostgreSQL 数组
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 任务表
CREATE TABLE vphone_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id VARCHAR(255) REFERENCES vphone_devices(id),
    workbench_id VARCHAR(50),
    user_id VARCHAR(255),
    type VARCHAR(50), -- 'autoglm', 'control'
    instruction TEXT,
    status VARCHAR(50) DEFAULT 'pending',
    result TEXT,
    error TEXT,
    queue_info JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    queued_at TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);

-- 设置表
CREATE TABLE vphone_settings (
    user_id VARCHAR(255) PRIMARY KEY,
    execution JSONB,
    notification JSONB,
    streaming JSONB,
    updated_at TIMESTAMP DEFAULT NOW()
);
```

## Phase 2: Agent 实现 (Week 2-3)

### 2.1 VPhone Agent

**功能**:
- 注册到 Gateway
- 管理本地 ADB 设备
- 执行 AutoGLM 任务
- 提供投屏流

**核心代码**:

```go
// cmd/agent/main.go
package main

import (
    "context"
    "log"
    
    "gaas/backend/internal/vphone/pkg/agent"
)

func main() {
    cfg := agent.Config{
        ID:               getEnv("AGENT_ID", "agent-default"),
        GatewayURL:       getEnv("GATEWAY_URL", "localhost:9090"),
        NATSURL:          getEnv("NATS_URL", "localhost:4222"),
        AdbHost:          getEnv("ADB_HOST", "localhost"),
        AutoGLMServerURL: getEnv("AUTOGLM_SERVER_URL", "http://localhost:8080/v1"),
        DevicePorts:      parsePorts(getEnv("DEVICE_PORTS", "5001,5003,5005")),
    }
    
    a := agent.New(cfg)
    
    if err := a.Start(context.Background()); err != nil {
        log.Fatal(err)
    }
    
    select {}
}
```

### 2.2 与现有 AutoGLM 集成

**复用现有代码**:
- 使用 `/home/anzhe/docker/autoglm/phone_bot.py` 作为参考
- 封装为 Go 包 `pkg/autoglm/client.go`

```go
// pkg/autoglm/client.go
package autoglm

type Client struct {
    baseURL string
    model   string
}

func (c *Client) ExecuteTask(deviceID, instruction string, timeout int) (*TaskResult, error) {
    // 调用现有的 phone_bot.py 或直接调用 llama.cpp API
}

func (c *Client) Screenshot(deviceID string) ([]byte, error) {
    // adb shell screencap
}

func (c *Client) Tap(deviceID string, x, y int) error {
    // adb shell input tap
}
```

## Phase 3: 前端实现 (Week 3-4)

### 3.1 投屏页面

**已完成**: `frontend/src/features/console/vphone/pages/VPhoneStreamingPage.tsx`

**需要补充**:
- WebSocket 连接管理
- 截图显示优化
- 任务队列面板

### 3.2 设置页面

**文件**: `frontend/src/features/console/vphone/pages/VPhoneSettingsPage.tsx`

```typescript
export function VPhoneSettingsPage() {
  const { settings, updateSettings } = useVPhoneSettings();
  
  return (
    <div className="space-y-6">
      <ExecutionSettingsCard 
        settings={settings.execution}
        onChange={(s) => updateSettings({ execution: s })}
      />
      <NotificationSettingsCard
        settings={settings.notification}
        onChange={(s) => updateSettings({ notification: s })}
      />
      <StreamingSettingsCard
        settings={settings.streaming}
        onChange={(s) => updateSettings({ streaming: s })}
      />
    </div>
  );
}
```

### 3.3 消息集成

**修改**: `frontend/src/features/console/notifications/`

添加 VPhone 消息类型处理:
```typescript
// notifications/types.ts
export type NotificationCategory = 
  | 'system' 
  | 'billing' 
  | 'project'
  | 'vphone';  // 新增

// notifications/components/VPhoneNotificationCard.tsx
export function VPhoneNotificationCard({ notification }: Props) {
  const data = notification.data as VPhoneNotificationData;
  
  return (
    <Card>
      <CardContent>
        {data.screenshot && (
          <img src={data.screenshot} alt="Result" />
        )}
        <Button onClick={() => navigate(`/console/vphone?task=${data.task_id}`)}>
          查看详情
        </Button>
      </CardContent>
    </Card>
  );
}
```

## Phase 4: SDK 开发 (Week 4-5)

### 4.1 OpenClaw 插件

**文件**: `openclaw-plugins/vphone/`

```go
// openclaw-plugins/vphone/plugin.go
package vphone

import (
    "github.com/openclaw/sdk/plugin"
    vphonepb "gaas/backend/internal/vphone/proto"
)

type VPhonePlugin struct {
    client vphonepb.VPhoneServiceClient
}

func (p *VPhonePlugin) Capabilities() []plugin.Capability {
    return []plugin.Capability{
        {
            Name:        "vphone.control",
            Description: "Control virtual phones",
            Actions:     []string{"tap", "swipe", "screenshot", "execute"},
        },
    }
}

func (p *VPhonePlugin) ExecuteAction(action string, params map[string]interface{}) (interface{}, error) {
    switch action {
    case "execute":
        return p.client.CreateTask(context.Background(), &vphonepb.CreateTaskRequest{
            DeviceId:    params["device_id"].(string),
            Instruction: params["instruction"].(string),
            Source:      "openclaw",
        })
    // ...
    }
}
```

### 4.2 AIZC SDK

**文件**: `aizc/aizc/core/vphone/`

```python
# aizc/aizc/core/vphone/__init__.py
from .client import VPhoneClient, VPhoneConfig
from .adapter import VPhoneBrowserAdapter

__all__ = ['VPhoneClient', 'VPhoneConfig', 'VPhoneBrowserAdapter']
```

**适配器实现** (复用现有 MobileBrowserAdapter 接口):
```python
# aizc/aizc/core/vphone/adapter.py
from aizc.core.browser.mobile_adapter import MobileBrowserAdapter

class VPhoneBrowserAdapter(MobileBrowserAdapter):
    """
    VPhone 浏览器适配器
    
    复用 MobileBrowserAdapter 的接口
    但底层调用 VPhone Gateway
    """
    
    def __init__(self, client: VPhoneClient, device_id: str):
        self.client = client
        self.device_id = device_id
        self.controller = None  # 不使用本地 controller
    
    async def start(self) -> bool:
        """检查远程设备是否可用"""
        device = await self.client.get_device(self.device_id)
        return device and device.status == "online"
    
    async def goto(self, url: str, **kwargs) -> bool:
        """执行导航任务"""
        task = await self.client.execute_task(
            self.device_id,
            f"打开浏览器并访问 {url}"
        )
        return task.status == "completed"
    
    async def tap(self, x: int, y: int) -> bool:
        """发送点击命令"""
        result = await self.client.send_command(
            self.device_id,
            "tap",
            {"x": x, "y": y}
        )
        return result.success
    
    # ... 其他方法
```

## Phase 5: 管理员后台 (Week 5-6)

### 5.1 Admin API

**扩展**: `backend/internal/admin/vphone.go`

```go
package admin

func (s *AdminServer) ListVPhoneAgents(ctx context.Context, req *pb.ListAgentsRequest) (*pb.ListAgentsResponse, error) {
    agents, err := s.vphoneSvc.ListAgents(ctx)
    if err != nil {
        return nil, err
    }
    
    return &pb.ListAgentsResponse{
        Agents: convertAgents(agents),
    }, nil
}

func (s *AdminServer) GetVPhoneAgentStats(ctx context.Context, req *pb.StatsRequest) (*pb.AgentStatsResponse, error) {
    stats, err := s.vphoneSvc.GetClusterStats(ctx)
    if err != nil {
        return nil, err
    }
    
    return &pb.AgentStatsResponse{
        TotalAgents:   stats.TotalAgents,
        TotalDevices:  stats.TotalDevices,
        OnlineDevices: stats.OnlineDevices,
        BusyDevices:   stats.BusyDevices,
    }, nil
}
```

### 5.2 Admin UI

**文件**: `frontend/src/features/admin/vphone/`

```
admin/vphone/
├── pages/
│   ├── AgentsListPage.tsx      # Agent 列表
│   ├── AgentDetailPage.tsx     # Agent 详情
│   └── ClusterStatsPage.tsx    # 集群统计
├── components/
│   ├── AgentCard.tsx
│   ├── DeviceGrid.tsx
│   └── MetricsCharts.tsx
└── hooks/
    ├── useAdminAgents.ts
    └── useAdminStats.ts
```

## Phase 6: 集成测试 (Week 6)

### 6.1 测试计划

| 模块 | 测试内容 | 工具 |
|-----|---------|------|
| Gateway | API 测试、WebSocket 测试 | Postman, k6 |
| Agent | 设备管理、任务执行 | Go test |
| 投屏 | 帧率、延迟 | Chrome DevTools |
| SDK | OpenClaw/AIZC 集成 | 集成测试 |
| 集群 | 多 Agent 负载均衡 | Docker Compose |

### 6.2 测试环境

```yaml
# docker-compose.test.yml
version: '3.8'

services:
  nats:
    image: nats:2-alpine
    command: --jetstream

  postgres:
    image: postgres:15
    environment:
      POSTGRES_PASSWORD: test
      POSTGRES_DB: vphone_test

  gateway:
    build: ./backend
    environment:
      - ENV=test
      - NATS_URL=nats://nats:4222
      - DB_URL=postgres://postgres:test@postgres:5432/vphone_test
    depends_on:
      - nats
      - postgres

  agent-mock:
    build: ./backend/cmd/agent
    environment:
      - AGENT_ID=agent-mock
      - GATEWAY_URL=gateway:9090
      - NATS_URL=nats://nats:4222
      - MOCK_MODE=true  # 模拟模式，不连接真实设备
```

## 依赖关系图

```
Phase 1: 基础架构
├── NATS (独立部署)
├── PostgreSQL (复用现有)
├── Redis (复用现有)
└── Gateway API

Phase 2: Agent
└── 依赖 Phase 1

Phase 3: 前端
├── 依赖 Gateway API
└── 复用现有组件

Phase 4: SDK
├── 依赖 Gateway gRPC
└── 复用现有接口

Phase 5: Admin
├── 依赖所有前几阶段
└── 复用 Admin 框架
```

## 风险与缓解

| 风险 | 影响 | 缓解措施 |
|-----|-----|---------|
| WebSocket 性能问题 | 投屏延迟高 | 使用 MJPEG 替代 WebRTC，降低画质 |
| Agent 网络问题 | 跨机房连接失败 | 支持 Agent 主动连接 Gateway |
| AutoGLM 兼容性 | 现有 phone_bot.py 无法复用 | 保留 Python Agent 实现，Go Agent 调用 |
| NATS 单点故障 | 消息丢失 | 配置 NATS 集群模式 |

## 成功标准

- [ ] 单 Gateway 支持 10+ Agent
- [ ] 每个 Agent 管理 10+ 虚拟设备
- [ ] WebSocket 投屏延迟 < 200ms
- [ ] OpenClaw/AIZC 成功提交任务
- [ ] 消息通知实时推送
- [ ] 管理员可查看集群状态
