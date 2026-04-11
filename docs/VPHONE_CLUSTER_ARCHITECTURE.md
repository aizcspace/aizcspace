# 虚拟手机集群管理系统 - 架构设计文档

## 1. 概述

### 1.1 核心需求
- **消息集成**: 虚拟手机BOT在消息栏目中显示状态和任务结果
- **执行时间限制**: 在设置中配置超时时间
- **OpenClaw插件**: 感知虚拟手机并发布指令
- **AIZC Coder**: 对虚拟手机下指令
- **集群管理**: 管理员后台管理 N 台虚拟手机网关集群
- **多设备支持**: 单台物理设备(如192.168.15.136)可虚拟出多台手机

### 1.2 设计原则
- **统一入口**: 所有组件通过 VPhone Gateway 访问虚拟手机
- **避免重复**: 复用现有 OpenClaw、AIZC、消息系统的能力
- **插件化**: OpenClaw 和 AIZC 通过插件/SDK方式集成
- **可扩展**: 支持水平扩展，增加更多物理设备

## 2. 系统架构

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                          虚拟手机集群管理系统 (VPhone Cluster)                     │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ┌─────────────────────────────────────────────────────────────────────────┐    │
│  │                        VPhone Gateway (Go)                               │    │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │    │
│  │  │ API Gateway  │  │  Scheduler   │  │   Message    │  │  Settings    │ │    │
│  │  │  - REST API  │  │  - Task Queue│  │  - NATS Bus  │  │  - Config    │ │    │
│  │  │  - WebSocket │  │  - Priority  │  │  - Events    │  │  - Timeout   │ │    │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘ │    │
│  │         └─────────────────┴─────────────────┴─────────────────┘        │    │
│  │                                    │                                      │    │
│  │                           NATS Message Bus                              │    │
│  │                                    │                                      │    │
│  │  ┌──────────────────────────────────────────────────────────────────┐   │    │
│  │  │                    Cluster Manager                                │   │    │
│  │  │  - 多 Agent 管理  - 负载均衡  - 健康检查  - 自动发现              │   │    │
│  │  └──────────────────────────────────────────────────────────────────┘   │    │
│  └─────────────────────────────────────────────────────────────────────────┘    │
│                                    │                                             │
│  ┌─────────────────────────────────┼─────────────────────────────────────────┐  │
│  │                                 │          VPhone Agent Cluster           │  │
│  │                                 │                                         │  │
│  │  ┌────────────────────────┐    │    ┌─────────────────────────────────┐  │  │
│  │  │  VPhone Agent #1       │◄───┼───►│  Physical Device: 192.168.15.136│  │  │
│  │  │  (Gateway Server)      │         │  - Port 5001: Phone 01          │  │  │
│  │  │  - ADB Server          │         │  - Port 5003: Phone 02          │  │  │
│  │  │  - AutoGLM Client      │         │  - Port 5005: Phone 03          │  │  │
│  │  │  - Screen Streamer     │         │  - ...                          │  │  │
│  │  └────────────────────────┘         └─────────────────────────────────┘  │  │
│  │                                                                            │  │
│  │  ┌────────────────────────┐    ┌─────────────────────────────────────┐     │  │
│  │  │  VPhone Agent #2       │    │  Physical Device: 192.168.15.137    │     │  │
│  │  └────────────────────────┘    └─────────────────────────────────────┘     │  │
│  └────────────────────────────────────────────────────────────────────────────┘  │
│                                                                                  │
├─────────────────────────────────────────────────────────────────────────────────┤
│                              客户端集成层                                        │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐                  │
│  │   OpenClaw      │  │  AIZC Coder     │  │  Message BOT    │                  │
│  │   Plugin        │  │  Integration    │  │  Integration    │                  │
│  ├─────────────────┤  ├─────────────────┤  ├─────────────────┤                  │
│  │ - Discover      │  │ - Browser       │  │ - Task Notify   │                  │
│  │ - Submit Task   │  │   Adapter       │  │ - Status Push   │                  │
│  │ - Get Result    │  │ - Send Command  │  │ - Quick Action  │                  │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘                  │
│           │                    │                    │                           │
│           └────────────────────┴────────────────────┘                           │
│                                │                                                │
│                      VPhone Gateway API (gRPC/REST)                             │
└─────────────────────────────────────────────────────────────────────────────────┘
```

## 3. 核心组件设计

### 3.1 VPhone Gateway (中心网关)

**职责**:
- 统一API入口 (REST/WebSocket/gRPC)
- 任务调度与队列管理
- 多Agent集群管理
- 消息总线集成 (NATS)
- 设置管理

**模块**:

```go
// Gateway 主结构
type Gateway struct {
    // API 服务
    HTTPServer   *http.Server    // REST API + WebSocket
    GRPCServer   *grpc.Server    // gRPC for OpenClaw/AIZC
    
    // 核心模块
    Scheduler    *Scheduler      // 任务调度器
    ClusterMgr   *ClusterManager // Agent集群管理
    MessageBus   *nats.Conn      // 消息总线
    SettingsMgr  *SettingsManager // 设置管理
    
    // 存储
    DeviceStore  DeviceStore     // 设备存储
    TaskStore    TaskStore       // 任务存储
}
```

### 3.2 VPhone Agent (设备代理)

每台物理设备运行一个Agent:

```go
// Agent 结构
type Agent struct {
    ID           string              // Agent ID (如: agent-192.168.15.136)
    Host         string              // 物理设备IP
    AdbServer    *AdbServer         // ADB服务器管理
    AutoGLM      *AutoGLMClient     // AutoGLM客户端
    Streamers    map[string]*Streamer // 投屏服务 (key: device_id)
    
    // 管理的虚拟设备
    Devices      map[string]*VirtualDevice // 端口映射的设备
}

// VirtualDevice 单个虚拟手机
type VirtualDevice struct {
    ID           string    // 设备ID (如: 192.168.15.136:5001)
    Port         int       // ADB端口
    Status       string    // online/offline/busy
    ScreenStream *Streamer // 投屏流
    CurrentTask  *Task     // 当前执行的任务
}
```

## 4. API 设计

### 4.1 REST API (供前端使用)

```yaml
# 集群管理 (Admin)
GET    /api/v1/admin/vphone/agents           # 获取Agent列表
POST   /api/v1/admin/vphone/agents           # 注册新Agent
GET    /api/v1/admin/vphone/agents/:id       # Agent详情
DELETE /api/v1/admin/vphone/agents/:id       # 移除Agent
GET    /api/v1/admin/vphone/stats            # 集群统计

# 设备管理
GET    /api/v1/vphone/devices                # 获取设备列表
POST   /api/v1/vphone/devices                # 创建设备 (通过Agent)
GET    /api/v1/vphone/devices/:id            # 设备详情
DELETE /api/v1/vphone/devices/:id            # 删除设备
POST   /api/v1/vphone/devices/:id/connect    # 连接设备
POST   /api/v1/vphone/devices/:id/disconnect # 断开设备

# 投屏
GET    /api/v1/vphone/devices/:id/screenshot # 获取截图
WS     /api/v1/vphone/devices/:id/stream     # WebSocket投屏

# 任务管理
POST   /api/v1/vphone/devices/:id/tasks      # 创建任务
GET    /api/v1/vphone/devices/:id/tasks      # 获取任务列表
GET    /api/v1/vphone/tasks/:taskId          # 任务详情
DELETE /api/v1/vphone/tasks/:taskId          # 取消任务

# 设置
GET    /api/v1/vphone/settings               # 获取设置
PUT    /api/v1/vphone/settings               # 更新设置
```

### 4.2 gRPC API (供OpenClaw/AIZC使用)

```protobuf
service VPhoneService {
    // 设备发现
    rpc ListDevices(ListDevicesRequest) returns (ListDevicesResponse);
    
    // 任务管理
    rpc CreateTask(CreateTaskRequest) returns (Task);
    rpc GetTask(GetTaskRequest) returns (Task);
    rpc CancelTask(CancelTaskRequest) returns (CancelTaskResponse);
    rpc StreamTaskLogs(StreamTaskLogsRequest) returns (stream TaskLog);
    
    // 实时控制
    rpc SendCommand(SendCommandRequest) returns (CommandResponse);
    rpc StreamScreen(StreamScreenRequest) returns (stream ScreenFrame);
}
```

### 4.3 NATS 消息主题

```
# 设备状态
vphone.device.{device_id}.status        # 设备状态变更
vphone.device.{device_id}.connected     # 设备连接
vphone.device.{device_id}.disconnected  # 设备断开

# 任务事件
vphone.task.{task_id}.created           # 任务创建
vphone.task.{task_id}.started           # 任务开始
vphone.task.{task_id}.completed         # 任务完成
vphone.task.{task_id}.failed            # 任务失败
vphone.task.{task_id}.cancelled         # 任务取消
vphone.task.{task_id}.log               # 任务日志

# 集群事件
vphone.agent.{agent_id}.joined          # Agent加入
vphone.agent.{agent_id}.left            # Agent离开
vphone.agent.{agent_id}.heartbeat       # Agent心跳
```

## 5. 集成设计

### 5.1 OpenClaw 插件集成

**方式**: OpenClaw Plugin 通过 gRPC 调用 VPhone Gateway

```go
// OpenClaw VPhone Plugin
package vphone

import (
    "github.com/openclaw/sdk/plugin"
    vphonepb "gaas/vphone/api"
)

type VPhonePlugin struct {
    client vphonepb.VPhoneServiceClient
}

// 插件能力声明
func (p *VPhonePlugin) Capabilities() []plugin.Capability {
    return []plugin.Capability{
        {
            Name:        "vphone.control",
            Description: "Control virtual phones",
            Actions:     []string{"tap", "swipe", "input", "screenshot"},
        },
        {
            Name:        "vphone.task",
            Description: "Execute AutoGLM tasks on virtual phones",
            Actions:     []string{"create_task", "get_task", "cancel_task"},
        },
    }
}

// 发现可用设备
func (p *VPhonePlugin) DiscoverDevices(ctx context.Context) ([]Device, error) {
    resp, err := p.client.ListDevices(ctx, &vphonepb.ListDevicesRequest{})
    // ...
}

// 提交任务
func (p *VPhonePlugin) SubmitTask(ctx context.Context, deviceID string, instruction string) (*Task, error) {
    return p.client.CreateTask(ctx, &vphonepb.CreateTaskRequest{
        DeviceId:    deviceID,
        Instruction: instruction,
        Source:      "openclaw",  // 标识来源
    })
}
```

**OpenClaw 配置**:
```json
{
  "plugins": {
    "vphone": {
      "enabled": true,
      "gateway_endpoint": "grpc://vphone-gateway:9090",
      "auto_discover": true,
      "default_timeout": 300
    }
  }
}
```

### 5.2 AIZC Coder 集成

**方式**: 扩展现有的 MobileBrowserAdapter，通过 SDK 调用 VPhone Gateway

```python
# aizc/core/vphone/__init__.py
"""
VPhone Integration for AIZC
通过 VPhone Gateway 控制虚拟手机集群
"""

from typing import Optional, List, Callable
import asyncio
import grpc
from dataclasses import dataclass

from . import vphone_pb2, vphone_pb2_grpc
from aizc.core.observability import logger


@dataclass
class VPhoneConfig:
    """VPhone 配置"""
    gateway_endpoint: str = "vphone-gateway:9090"
    default_timeout: int = 300  # 秒
    auto_retry: bool = True
    max_retries: int = 3


class VPhoneClient:
    """
    VPhone 客户端
    
    供 AIZC Coder 使用，发送指令到虚拟手机
    复用现有 MobileBrowserAdapter 的接口设计
    """
    
    def __init__(self, config: VPhoneConfig = None):
        self.config = config or VPhoneConfig()
        self.channel = grpc.insecure_channel(self.config.gateway_endpoint)
        self.stub = vphone_pb2_grpc.VPhoneServiceStub(self.channel)
        self._stream_handlers: List[Callable] = []
    
    # ========== 设备管理 ==========
    
    async def list_devices(self, status: str = None) -> List[Device]:
        """获取可用设备列表"""
        request = vphone_pb2.ListDevicesRequest(status=status)
        response = await self.stub.ListDevices(request)
        return [Device.from_proto(d) for d in response.devices]
    
    async def get_device(self, device_id: str) -> Optional[Device]:
        """获取设备详情"""
        request = vphone_pb2.GetDeviceRequest(device_id=device_id)
        response = await self.stub.GetDevice(request)
        return Device.from_proto(response.device) if response.device else None
    
    # ========== 任务管理 ==========
    
    async def execute_task(
        self, 
        device_id: str, 
        instruction: str,
        timeout: int = None,
        callback: Callable = None
    ) -> Task:
        """
        执行自然语言任务 (AutoGLM)
        
        Args:
            device_id: 设备ID
            instruction: 自然语言指令
            timeout: 超时时间(秒)
            callback: 状态回调函数
        """
        timeout = timeout or self.config.default_timeout
        
        request = vphone_pb2.CreateTaskRequest(
            device_id=device_id,
            instruction=instruction,
            timeout_seconds=timeout,
            source="aizc",  # 标识来源
        )
        
        task = await self.stub.CreateTask(request)
        
        if callback:
            # 启动后台任务监听状态
            asyncio.create_task(self._watch_task(task.id, callback))
        
        return Task.from_proto(task)
    
    async def send_command(
        self,
        device_id: str,
        command: str,  # tap, swipe, input, key, etc.
        params: dict
    ) -> CommandResult:
        """发送控制命令"""
        request = vphone_pb2.SendCommandRequest(
            device_id=device_id,
            command=command,
            params=params,
            source="aizc",
        )
        response = await self.stub.SendCommand(request)
        return CommandResult.from_proto(response)
    
    # ========== 投屏 ==========
    
    async def stream_screen(
        self,
        device_id: str,
        callback: Callable[[ScreenFrame], None]
    ):
        """订阅投屏流"""
        request = vphone_pb2.StreamScreenRequest(device_id=device_id)
        async for frame in self.stub.StreamScreen(request):
            callback(ScreenFrame.from_proto(frame))
    
    async def _watch_task(self, task_id: str, callback: Callable):
        """后台监听任务状态"""
        request = vphone_pb2.StreamTaskLogsRequest(task_id=task_id)
        async for log in self.stub.StreamTaskLogs(request):
            callback(log)


# 兼容现有 MobileBrowserAdapter 的工厂函数
async def get_vphone_browser(
    device_id: str = None,
    config: VPhoneConfig = None
) -> VPhoneBrowserAdapter:
    """
    获取 VPhone 浏览器适配器
    
    兼容现有的 get_mobile_browser() 接口
    但使用 VPhone Gateway 作为后端
    """
    client = VPhoneClient(config)
    
    if device_id is None:
        # 自动选择可用设备
        devices = await client.list_devices(status="online")
        if not devices:
            raise RuntimeError("No available virtual phone devices")
        device_id = devices[0].id
    
    return VPhoneBrowserAdapter(client, device_id)


class VPhoneBrowserAdapter:
    """
    VPhone 浏览器适配器
    
    完全兼容 MobileBrowserAdapter 的接口
    但底层通过 VPhone Gateway 控制远程设备
    """
    
    def __init__(self, client: VPhoneClient, device_id: str):
        self.client = client
        self.device_id = device_id
        self.platform = "android"
    
    async def start(self) -> bool:
        """检查设备是否可用"""
        device = await self.client.get_device(self.device_id)
        return device is not None and device.status == "online"
    
    async def stop(self):
        """清理资源"""
        pass
    
    async def goto(self, url: str, wait_until: str = "networkidle") -> bool:
        """导航到URL"""
        result = await self.client.execute_task(
            self.device_id,
            f"打开浏览器并访问 {url}"
        )
        return result.status == "completed"
    
    async def screenshot(self, filename: str = None, **kwargs) -> dict:
        """截图"""
        # 通过命令获取截图
        result = await self.client.send_command(
            self.device_id,
            "screenshot",
            {"filename": filename}
        )
        return result.data
    
    async def tap(self, x: int, y: int) -> bool:
        """点击坐标"""
        result = await self.client.send_command(
            self.device_id,
            "tap",
            {"x": x, "y": y}
        )
        return result.success
    
    async def swipe(self, start_x: int, start_y: int, end_x: int, end_y: int, duration: int = 500) -> bool:
        """滑动"""
        result = await self.client.send_command(
            self.device_id,
            "swipe",
            {
                "start_x": start_x,
                "start_y": start_y,
                "end_x": end_x,
                "end_y": end_y,
                "duration": duration
            }
        )
        return result.success
    
    # ... 其他兼容方法
```

**AIZC 使用示例**:
```python
# 在 AIZC Coder 中使用
from aizc.core.vphone import get_vphone_browser

async def main():
    # 获取浏览器适配器 (自动连接到 VPhone Gateway)
    browser = await get_vphone_browser()
    
    # 使用与现有代码完全兼容的接口
    await browser.start()
    await browser.goto("https://www.example.com")
    await browser.tap(500, 800)
    await browser.screenshot("result.png")
    await browser.stop()
```

### 5.3 消息BOT集成

**设计**: 通过 NATS 消息总线，将虚拟手机事件推送到消息系统

```go
// 消息事件处理器
package messagenotifier

import (
    "github.com/nats-io/nats.go"
    "gaas/backend/internal/notifications"
)

type VPhoneMessageNotifier struct {
    nc              *nats.Conn
    notificationSvc notifications.Service
}

func (n *VPhoneMessageNotifier) Start() {
    // 订阅任务事件
    n.nc.Subscribe("vphone.task.*.completed", n.handleTaskCompleted)
    n.nc.Subscribe("vphone.task.*.failed", n.handleTaskFailed)
    n.nc.Subscribe("vphone.device.*.status", n.handleDeviceStatus)
}

func (n *VPhoneMessageNotifier) handleTaskCompleted(msg *nats.Msg) {
    var event TaskCompletedEvent
    json.Unmarshal(msg.Data, &event)
    
    // 创建通知
    n.notificationSvc.CreateNotification(notifications.Notification{
        UserID:   event.UserID,
        Type:     "success",
        Title:    "虚拟手机任务完成",
        Content:  fmt.Sprintf("设备 %s 的任务已完成: %s", event.DeviceID, event.Instruction),
        Category: "vphone",
        Data: map[string]interface{}{
            "device_id": event.DeviceID,
            "task_id":   event.TaskID,
            "result":    event.Result,
            "screenshot": event.Screenshot,
        },
        ActionURL: fmt.Sprintf("/console/vphone?task=%s", event.TaskID),
    })
}

func (n *VPhoneMessageNotifier) handleTaskFailed(msg *nats.Msg) {
    // 创建失败通知...
}

func (n *VPhoneMessageNotifier) handleDeviceStatus(msg *nats.Msg) {
    // 创建设备状态通知...
}
```

**前端消息集成** (通知中心添加 VPhone 筛选):
```typescript
// 在通知中心添加 VPhone 消息类型
const NOTIFICATION_CATEGORIES = [
  { id: 'all', label: '全部' },
  { id: 'system', label: '系统' },
  { id: 'billing', label: '计费' },
  { id: 'vphone', label: '虚拟手机' },  // 新增
];

// VPhone 消息特殊处理
function VPhoneNotificationCard({ notification }: { notification: Notification }) {
  const data = notification.data as {
    device_id: string;
    task_id: string;
    screenshot?: string;
    result?: string;
  };
  
  return (
    <Card>
      <CardHeader>
        <div className="flex items-center gap-2">
          <Smartphone className="w-4 h-4 text-primary" />
          <span>{notification.title}</span>
        </div>
      </CardHeader>
      <CardContent>
        <p>{notification.content}</p>
        {data.screenshot && (
          <img src={data.screenshot} alt="Result" className="mt-2 rounded" />
        )}
        <div className="flex gap-2 mt-2">
          <Button size="sm" onClick={() => navigate(`/console/vphone?task=${data.task_id}`)}>
            查看详情
          </Button>
          <Button size="sm" variant="outline" onClick={() => retryTask(data.task_id)}>
            重试
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
```

## 6. 设置系统

### 6.1 设置模型

```go
// VPhoneSettings 虚拟手机设置
type VPhoneSettings struct {
    UserID string `json:"user_id"`
    
    // 执行限制
    Execution ExecutionSettings `json:"execution"`
    
    // 通知设置
    Notification NotificationSettings `json:"notification"`
    
    // 投屏设置
    Streaming StreamingSettings `json:"streaming"`
}

type ExecutionSettings struct {
    // 全局超时 (秒)
    DefaultTimeout int `json:"default_timeout" default:"300"`
    
    // 最大重试次数
    MaxRetries int `json:"max_retries" default:"3"`
    
    // 自动重试
    AutoRetry bool `json:"auto_retry" default:"true"`
    
    // 工作台超时覆盖
    WorkbenchTimeouts map[string]int `json:"workbench_timeouts"`
    // {
    //   "dev": 600,       // 开发任务最长10分钟
    //   "video": 300,     // 视频任务5分钟
    //   "quant": 120,     // 量化任务2分钟
    //   "ecommerce": 180  // 电商任务3分钟
    // }
}

type NotificationSettings struct {
    // 任务完成通知
    OnTaskCompleted bool `json:"on_task_completed" default:"true"`
    
    // 任务失败通知
    OnTaskFailed bool `json:"on_task_failed" default:"true"`
    
    // 设备离线通知
    OnDeviceOffline bool `json:"on_device_offline" default:"true"`
    
    // 包含截图
    IncludeScreenshot bool `json:"include_screenshot" default:"true"`
    
    // 通知渠道
    Channels []string `json:"channels" default:"["in_app", "email"]"`
}

type StreamingSettings struct {
    // 默认画质
    DefaultQuality int `json:"default_quality" default:"80"`
    
    // 默认帧率
    DefaultFPS int `json:"default_fps" default:"15"`
    
    // 自动降低画质
    AutoAdjustQuality bool `json:"auto_adjust_quality" default:"true"`
    
    // 带宽限制 (KB/s)
    BandwidthLimit int `json:"bandwidth_limit" default:"0"`
}
```

### 6.2 设置页面

```typescript
// VPhoneSettingsPage.tsx
export function VPhoneSettingsPage() {
  const { settings, updateSettings } = useVPhoneSettings();
  
  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Clock className="w-5 h-5" />
            执行限制
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <Label>默认超时时间 (秒)</Label>
              <Input
                type="number"
                value={settings.execution.default_timeout}
                onChange={(e) => updateSettings({
                  execution: { ...settings.execution, default_timeout: parseInt(e.target.value) }
                })}
              />
            </div>
            <div>
              <Label>最大重试次数</Label>
              <Input
                type="number"
                value={settings.execution.max_retries}
                onChange={(e) => updateSettings({
                  execution: { ...settings.execution, max_retries: parseInt(e.target.value) }
                })}
              />
            </div>
          </div>
          
          <div className="flex items-center gap-2">
            <Switch
              checked={settings.execution.auto_retry}
              onCheckedChange={(v) => updateSettings({
                execution: { ...settings.execution, auto_retry: v }
              })}
            />
            <Label>任务失败时自动重试</Label>
          </div>
          
          {/* 工作台特定设置 */}
          <div className="border-t pt-4">
            <Label className="mb-2 block">工作台超时设置 (秒)</Label>
            <div className="grid grid-cols-2 gap-4">
              {WORKBENCHES.map((wb) => (
                <div key={wb.id}>
                  <Label>{wb.name}</Label>
                  <Input
                    type="number"
                    value={settings.execution.workbench_timeouts?.[wb.id] || settings.execution.default_timeout}
                    onChange={(e) => updateSettings({
                      execution: {
                        ...settings.execution,
                        workbench_timeouts: {
                          ...settings.execution.workbench_timeouts,
                          [wb.id]: parseInt(e.target.value)
                        }
                      }
                    })}
                  />
                </div>
              ))}
            </div>
          </div>
        </CardContent>
      </Card>
      
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Bell className="w-5 h-5" />
            通知设置
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            {[
              { key: 'on_task_completed', label: '任务完成时通知' },
              { key: 'on_task_failed', label: '任务失败时通知' },
              { key: 'on_device_offline', label: '设备离线时通知' },
              { key: 'include_screenshot', label: '通知包含结果截图' },
            ].map(({ key, label }) => (
              <div key={key} className="flex items-center gap-2">
                <Switch
                  checked={settings.notification[key]}
                  onCheckedChange={(v) => updateSettings({
                    notification: { ...settings.notification, [key]: v }
                  })}
                />
                <Label>{label}</Label>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>
      
      {/* 投屏设置 */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Monitor className="w-5 h-5" />
            投屏设置
          </CardTitle>
        </CardHeader>
        <CardContent>
          {/* ... */}
        </CardContent>
      </Card>
    </div>
  );
}
```

## 7. 管理员后台设计

### 7.1 网关管理页面

```typescript
// AdminVPhoneGatewaysPage.tsx
export function AdminVPhoneGatewaysPage() {
  const { agents, stats } = useAdminVPhoneAgents();
  
  return (
    <div className="space-y-6">
      {/* 集群概览 */}
      <div className="grid grid-cols-4 gap-4">
        <Card>
          <CardContent className="pt-6">
            <div className="text-2xl font-bold">{stats.total_agents}</div>
            <div className="text-muted-foreground">Agent 数量</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="text-2xl font-bold">{stats.total_devices}</div>
            <div className="text-muted-foreground">虚拟设备总数</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="text-2xl font-bold">{stats.online_devices}</div>
            <div className="text-muted-foreground">在线设备</div>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-6">
            <div className="text-2xl font-bold">{stats.busy_devices}</div>
            <div className="text-muted-foreground">忙碌设备</div>
          </CardContent>
        </Card>
      </div>
      
      {/* Agent 列表 */}
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle>VPhone Agents</CardTitle>
            <Button onClick={() => setShowRegisterDialog(true)}>
              <Plus className="w-4 h-4 mr-2" />
              注册 Agent
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Agent ID</TableHead>
                <TableHead>主机</TableHead>
                <TableHead>设备数</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>负载</TableHead>
                <TableHead>最后心跳</TableHead>
                <TableHead>操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {agents.map((agent) => (
                <TableRow key={agent.id}>
                  <TableCell>{agent.id}</TableCell>
                  <TableCell>{agent.host}</TableCell>
                  <TableCell>{agent.device_count}</TableCell>
                  <TableCell>
                    <Badge variant={agent.status === 'online' ? 'success' : 'destructive'}>
                      {agent.status}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <Progress value={agent.load_percent} className="w-20" />
                  </TableCell>
                  <TableCell>{formatTime(agent.last_heartbeat)}</TableCell>
                  <TableCell>
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="sm">
                          <MoreVertical className="w-4 h-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent>
                        <DropdownMenuItem onClick={() => viewAgentDetail(agent.id)}>
                          查看详情
                        </DropdownMenuItem>
                        <DropdownMenuItem onClick={() => viewAgentLogs(agent.id)}>
                          查看日志
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem 
                          className="text-destructive"
                          onClick={() => unregisterAgent(agent.id)}
                        >
                          移除 Agent
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
```

### 7.2 Agent 详情页

```typescript
// AdminVPhoneAgentDetailPage.tsx
export function AdminVPhoneAgentDetailPage({ agentId }: { agentId: string }) {
  const { agent } = useAdminVPhoneAgent(agentId);
  
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">{agent.id}</h1>
          <p className="text-muted-foreground">{agent.host}</p>
        </div>
        <div className="flex gap-2">
          <Button variant="outline" onClick={() => restartAgent(agentId)}>
            <RotateCcw className="w-4 h-4 mr-2" />
            重启 Agent
          </Button>
          <Button variant="destructive" onClick={() => unregisterAgent(agentId)}>
            移除
          </Button>
        </div>
      </div>
      
      {/* 设备管理 */}
      <Card>
        <CardHeader>
          <CardTitle>管理的设备</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-4 gap-4">
            {agent.devices.map((device) => (
              <Card key={device.id} className="cursor-pointer hover:border-primary">
                <CardContent className="pt-6">
                  <div className="flex items-center justify-between mb-2">
                    <Smartphone className="w-8 h-8 text-primary" />
                    <Badge>{device.status}</Badge>
                  </div>
                  <div className="font-medium">{device.id}</div>
                  <div className="text-sm text-muted-foreground">
                    {device.current_task ? `任务: ${device.current_task.id}` : '空闲'}
                  </div>
                </CardContent>
              </Card>
            ))}
          </div>
        </CardContent>
      </Card>
      
      {/* 实时监控 */}
      <Card>
        <CardHeader>
          <CardTitle>实时监控</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="h-64">
            {/* CPU/内存/网络使用图表 */}
            <AgentMetricsCharts agentId={agentId} />
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
```

## 8. 避免重复开发的策略

### 8.1 复用清单

| 功能 | 现有组件 | 复用方式 |
|------|---------|---------|
| 移动设备控制 | AIZC MobileBrowserAdapter | 扩展为 VPhoneBrowserAdapter |
| 任务调度 | OpenClaw Task System | 复用 Task 模型，添加 VPhone 能力 |
| 消息通知 | Notification Center | 订阅 NATS 事件，自动创建通知 |
| 设置系统 | Settings Framework | 复用设置存储和 UI 组件 |
| Agent管理 | Miner Agent 管理 | 复用 Agent 心跳和集群管理逻辑 |
| WebSocket | 现有 WS 基础设施 | 复用连接管理、认证机制 |
| gRPC | Backend gRPC 服务 | 复用 Proto 定义、拦截器 |

### 8.2 共享库

```
shared/
├── vphone-sdk/           # 供 OpenClaw/AIZC 使用的 SDK
│   ├── go/              # Go SDK
│   ├── python/          # Python SDK
│   └── proto/           # Protobuf 定义
├── vphone-types/        # 共享类型定义
│   ├── device.go
│   ├── task.go
│   └── settings.go
└── vphone-utils/        # 工具函数
    ├── adb.go
    ├── screenshot.go
    └── stream.go
```

## 9. 部署架构

```yaml
# docker-compose.cluster.yml
version: '3.8'

services:
  # NATS 消息总线
  nats:
    image: nats:2-alpine
    ports:
      - "4222:4222"    # 客户端端口
      - "8222:8222"    # 监控端口
    volumes:
      - nats-data:/data/jetstream
    command: --jetstream --store_dir /data/jetstream

  # VPhone Gateway
  vphone-gateway:
    image: registry.aizcspace.com/gaas/vphone-gateway:v1.0
    ports:
      - "8053:8053"    # REST API
      - "8054:8054"    # WebSocket
      - "9090:9090"    # gRPC
    environment:
      - NATS_URL=nats://nats:4222
      - DB_URL=postgres://postgres:password@postgres:5432/vphone
      - REDIS_URL=redis://redis:6379
    depends_on:
      - nats
      - postgres
      - redis

  # VPhone Agent #1 (物理设备 192.168.15.136)
  vphone-agent-1:
    image: registry.aizcspace.com/gaas/vphone-agent:v1.0
    network_mode: host  # 需要访问 ADB 端口
    environment:
      - AGENT_ID=agent-192.168.15.136
      - GATEWAY_URL=vphone-gateway:9090
      - NATS_URL=nats://nats:4222
      - ADB_HOST=192.168.15.136
      - AUTOGLM_SERVER_URL=http://localhost:8080/v1
      - DEVICE_PORTS=5001,5003,5005,5007,5009,5011
    volumes:
      - /home/anzhe/docker/autoglm:/app/autoglm:ro

  # 更多 Agent...
  vphone-agent-2:
    image: registry.aizcspace.com/gaas/vphone-agent:v1.0
    network_mode: host
    environment:
      - AGENT_ID=agent-192.168.15.137
      - GATEWAY_URL=vphone-gateway:9090
      - NATS_URL=nats://nats:4222
      - ADB_HOST=192.168.15.137
      - DEVICE_PORTS=5001,5003,5005,5007

volumes:
  nats-data:
  postgres-data:
```

## 10. 总结

### 10.1 关键设计点

1. **统一入口**: 所有组件通过 VPhone Gateway 访问设备
2. **消息驱动**: 使用 NATS 作为消息总线，实现松耦合
3. **插件兼容**: OpenClaw/AIZC 通过 SDK 集成，保持接口兼容
4. **集群管理**: 支持水平扩展，动态添加物理设备
5. **复用优先**: 最大化复用现有系统的能力

### 10.2 开发顺序建议

1. **Phase 1**: VPhone Gateway + Agent 基础框架
2. **Phase 2**: 投屏和基础控制功能
3. **Phase 3**: 消息集成和设置系统
4. **Phase 4**: OpenClaw/AIZC SDK
5. **Phase 5**: 管理员后台集群管理

### 10.3 需要新开发的模块

- VPhone Gateway (Go)
- VPhone Agent (Go/Python)
- VPhone SDK (Go/Python)
- 管理员后台页面 (React)
- 消息事件处理器

### 10.4 可复用的模块

- AIZC MobileBrowserAdapter (扩展)
- OpenClaw Plugin Framework
- Notification Center
- Settings System
- Miner Agent Management (类似逻辑)
