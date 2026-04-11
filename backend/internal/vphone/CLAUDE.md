# 虚拟手机 (VPhone) 模块

## 概述

虚拟手机模块为 GAAS Platform 提供完整的 Android 虚拟设备管理能力，支持远程控制、自动化操作、AI Agent 集成和与 Harvester 的 K8S 集成。

## 架构

```
backend/internal/vphone/
├── api/                    # API 路由和处理器
│   └── handler.go         # HTTP API 处理器
├── service/               # 业务逻辑层
│   └── instance.go        # 实例服务
├── repository/            # 数据访问层
│   └── instance.go        # 实例仓库
├── types/                 # 类型定义
│   ├── instance.go        # 实例类型
│   └── device.go          # 设备类型
├── client/                # 客户端封装
│   └── adb.go             # ADB 客户端
├── device/                # 设备管理
│   ├── manager.go         # 设备管理器
│   ├── repository.go      # 设备仓库
│   ├── pool.go            # 设备池
│   ├── monitor.go         # 设备监控
│   └── recovery.go        # 自动恢复
├── stream/                # 屏幕流传输
│   ├── webrtc.go          # WebRTC 服务
│   └── input.go           # 输入事件处理
├── automation/            # 自动化
│   └── engine.go          # 自动化引擎
├── ai/                    # AI Agent
│   └── agent.go           # Agent 核心
├── app/                   # 应用管理
│   └── manager.go         # 应用管理器
├── remote/                # Harvester 集成
│   └── harvester.go       # Harvester 客户端
└── module.go              # 模块初始化
```

## 核心功能

### 1. 设备管理 (Device Management)

**文件**: `device/manager.go`, `device/pool.go`, `device/monitor.go`, `device/recovery.go`

**功能**:
- 设备注册/注销
- 设备池管理
- 设备分配/释放
- 设备状态监控
- 自动故障恢复

**使用示例**:
```go
// 创建设备管理器
deviceRepo := device.NewGormRepository(db)
deviceManager := device.NewManager(deviceRepo, logger)

// 注册设备
device := &types.Device{
    ID:         "dev_001",
    Type:       types.DeviceTypeVirtual,
    Name:       "Android VM 1",
    Serial:     "emulator-5554",
    CPU:        4,
    Memory:     4096,
    Storage:    32,
    Resolution: "1080x1920",
    ADBHost:    "10.0.0.1",
    ADBPort:    5555,
}
deviceManager.RegisterDevice(ctx, device)

// 分配设备
requirements := device.DeviceRequirements{
    CPU:    2,
    Memory: 2048,
}
allocatedDevice, err := deviceManager.AllocateDevice(ctx, requirements)

// 释放设备
deviceManager.ReleaseDevice(ctx, allocatedDevice.ID)
```

### 2. 屏幕流传输 (Screen Streaming)

**文件**: `stream/webrtc.go`, `stream/input.go`

**功能**:
- WebRTC 屏幕流传输
- 输入事件转发 (点击、滑动、按键)
- 低延迟传输

**使用示例**:
```go
// 创建流服务
inputHandler := func(instanceID string, input stream.InputEvent) error {
    // 处理输入事件
    return nil
}
streamService := stream.NewWebRTCService(logger, inputHandler)

// 创建会话
session, err := streamService.CreateSession(ctx, instanceID, offer)

// 开始流传输
streamService.StartStream(session.ID)

// 处理输入事件
streamService.HandleInput(session.ID, stream.InputEvent{
    Type:   "click",
    Action: "down",
    X:      500,
    Y:      1000,
})
```

### 3. 自动化操作 (Automation)

**文件**: `automation/engine.go`

**功能**:
- 脚本录制/回放
- 自动化任务执行
- 支持点击、滑动、输入等操作

**使用示例**:
```go
// 创建自动化引擎
automationEngine := automation.NewEngine(repo, adbClient, logger)

// 创建脚本
script := &automation.Script{
    Name: "Login Script",
    Actions: []automation.Action{
        {Type: automation.ActionTypeClick, Params: map[string]interface{}{"x": 500, "y": 800}},
        {Type: automation.ActionTypeType, Params: map[string]interface{}{"text": "username"}},
        {Type: automation.ActionTypeClick, Params: map[string]interface{}{"x": 500, "y": 900}},
    },
}
automationEngine.CreateScript(ctx, script)

// 执行脚本
result, err := automationEngine.ExecuteScript(ctx, instanceID, script.ID, nil)

// 直接执行动作
actions := []automation.Action{
    {Type: automation.ActionTypeClick, Params: map[string]interface{}{"x": 100, "y": 200}},
}
result, err := automationEngine.ExecuteActions(ctx, instanceID, actions)
```

### 4. 应用管理 (App Management)

**文件**: `app/manager.go`

**功能**:
- 应用注册/查询
- 应用安装/卸载
- 应用启动/停止
- 权限管理

**使用示例**:
```go
// 创建应用管理器
appManager := app.NewManager(repo, adbClient, logger)

// 注册应用
app := &app.App{
    PackageName: "com.example.app",
    Name:        "Example App",
    Version:     "1.0.0",
    APKURL:      "https://example.com/app.apk",
}
appManager.RegisterApp(ctx, app)

// 安装应用
appManager.InstallApp(ctx, instanceID, app.ID)

// 启动应用
appManager.LaunchApp(ctx, instanceID, app.PackageName)

// 停止应用
appManager.StopApp(ctx, instanceID, app.PackageName)

// 卸载应用
appManager.UninstallApp(ctx, instanceID, app.PackageName)
```

### 5. AI Agent 集成

**文件**: `ai/agent.go`

**功能**:
- 屏幕视觉理解
- 自然语言指令执行
- 智能决策和操作规划

**使用示例**:
```go
// 创建 AI Agent
aiAgent := ai.NewAgent(visionModel, logger, executeAction, getScreenshot)

// 执行任务
task := ai.Task{
    Type:        ai.TaskTypeNavigation,
    Goal:        "Open settings and enable WiFi",
    MaxAttempts: 10,
    Timeout:     5 * time.Minute,
}
result, err := aiAgent.ExecuteTask(ctx, instanceID, task)

// 自然语言执行
result, err := aiAgent.ExecuteNaturalLanguage(ctx, instanceID, "Send a message to John")

// 分析屏幕
screenshot, _ := getScreenshot(instanceID)
analysis, err := aiAgent.AnalyzeScreen(ctx, screenshot, "Find the login button")
```

### 6. Harvester 集成

**文件**: `remote/harvester.go`

**功能**:
- K8S Pod 部署 Android 容器
- 资源配额管理
- 自动伸缩

**使用示例**:
```go
// 创建 Harvester 客户端
harvesterClient, err := remote.NewHarvesterClient(kubeconfigPath, logger)

// 创建 VM
spec := remote.VMSpec{
    Name:      "android-vm-1",
    Namespace: "vphone",
    CPU:       4,
    Memory:    4096,
    Storage:   32,
    Image:     "android:12.0",
}
vm, err := harvesterClient.CreateVM(ctx, spec)

// 获取 VM 列表
vms, err := harvesterClient.ListVMs(ctx, "vphone")

// 删除 VM
harvesterClient.DeleteVM(ctx, vm.ID)
```

## API 端点

### 实例管理
```
POST   /api/v1/vphone/instances              # 创建实例
GET    /api/v1/vphone/instances              # 列表查询
GET    /api/v1/vphone/instances/:id          # 获取详情
PUT    /api/v1/vphone/instances/:id          # 更新实例
DELETE /api/v1/vphone/instances/:id          # 删除实例
POST   /api/v1/vphone/instances/:id/start    # 启动实例
POST   /api/v1/vphone/instances/:id/stop     # 停止实例
POST   /api/v1/vphone/instances/:id/restart  # 重启实例
```

### 远程控制
```
WS     /api/v1/vphone/instances/:id/stream   # WebSocket 屏幕流
POST   /api/v1/vphone/instances/:id/click    # 点击
POST   /api/v1/vphone/instances/:id/swipe    # 滑动
POST   /api/v1/vphone/instances/:id/type     # 输入文本
POST   /api/v1/vphone/instances/:id/key      # 按键
POST   /api/v1/vphone/instances/:id/screenshot # 截图
```

### 设备管理
```
POST   /api/v1/vphone/devices                # 注册设备
GET    /api/v1/vphone/devices                # 设备列表
GET    /api/v1/vphone/devices/:id            # 设备详情
DELETE /api/v1/vphone/devices/:id            # 注销设备
POST   /api/v1/vphone/devices/:id/allocate   # 分配设备
POST   /api/v1/vphone/devices/:id/release    # 释放设备
```

### 自动化
```
POST   /api/v1/vphone/automation/scripts     # 创建脚本
GET    /api/v1/vphone/automation/scripts     # 脚本列表
GET    /api/v1/vphone/automation/scripts/:id # 脚本详情
DELETE /api/v1/vphone/automation/scripts/:id # 删除脚本
POST   /api/v1/vphone/automation/execute     # 执行脚本
GET    /api/v1/vphone/automation/executions  # 执行列表
GET    /api/v1/vphone/automation/executions/:id # 执行详情
POST   /api/v1/vphone/automation/executions/:id/stop # 停止执行
```

### AI Agent
```
POST   /api/v1/vphone/ai/tasks               # 创建 AI 任务
POST   /api/v1/vphone/ai/vision              # 视觉识别
POST   /api/v1/vphone/ai/natural-language    # 自然语言执行
```

### 应用管理
```
GET    /api/v1/vphone/apps                   # 应用列表
POST   /api/v1/vphone/apps                   # 注册应用
GET    /api/v1/vphone/apps/:id               # 应用详情
PUT    /api/v1/vphone/apps/:id               # 更新应用
DELETE /api/v1/vphone/apps/:id               # 删除应用
GET    /api/v1/vphone/instances/:id/apps     # 实例应用列表
POST   /api/v1/vphone/instances/:id/apps     # 安装应用
DELETE /api/v1/vphone/instances/:id/apps/:package_name # 卸载应用
POST   /api/v1/vphone/instances/:id/apps/:package_name/launch # 启动应用
POST   /api/v1/vphone/instances/:id/apps/:package_name/stop   # 停止应用
```

## 模块初始化

```go
// 创建模块
module := vphone.NewModule(db, logger)

// 注册路由
module.RegisterRoutes(router)

// 启动服务
module.Start()

// 停止服务
defer module.Stop()
```

## 配置

### 环境变量
```bash
# ADB 配置
ADB_PATH=/usr/bin/adb
ADB_TIMEOUT=30

# WebRTC 配置
WEBRTC_STUN_SERVER=stun:stun.l.google.com:19302
WEBRTC_TURN_SERVER=turn:turn.example.com:3478

# Harvester/K8S 配置
KUBECONFIG_PATH=/path/to/kubeconfig
K8S_NAMESPACE=vphone

# AI 配置
AI_VISION_MODEL=claude-3-opus
AI_API_KEY=your-api-key
```

## 测试

### 单元测试
```bash
cd backend/internal/vphone
go test ./...
```

### 集成测试
```bash
# 启动测试环境
docker-compose up -d android-emulator

# 运行集成测试
go test -tags=integration ./...
```

## 依赖

### Go 依赖
```go
import (
    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
    "gorm.io/gorm"
    "k8s.io/client-go/kubernetes"
)
```

### 外部依赖
- Android Debug Bridge (ADB)
- scrcpy (屏幕镜像)
- Kubernetes cluster (可选，用于 Harvester 集成)
- WebRTC 支持

## 性能指标

- 屏幕流延迟: < 100ms (局域网), < 300ms (公网)
- 点击响应: < 50ms
- 截图获取: < 200ms
- 并发设备数: 100+ (单节点), 1000+ (集群)

## 安全

- 设备隔离: 每个实例独立容器/VM
- 网络隔离: 独立的网络命名空间
- 数据加密: WebRTC DTLS 加密传输
- 访问控制: JWT 认证 + RBAC 授权
- 审计日志: 所有操作记录

## 待办事项

- [ ] 完善 WebRTC 信令服务器
- [ ] 实现脚本录制器
- [ ] 添加更多 AI 视觉模型支持
- [ ] 实现自动伸缩策略
- [ ] 添加更多单元测试
- [ ] 优化屏幕流编码性能

---

**最后更新**: 2026-03-28
**维护者**: GAAS Platform Team
**版本**: v2.0.0
