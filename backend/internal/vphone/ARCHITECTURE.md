# 虚拟手机 (VPhone) 架构设计

## 概述

虚拟手机模块为 GAAS Platform 提供完整的 Android 虚拟设备管理能力，支持远程控制、自动化操作、AI Agent 集成和与 Harvester 的 K8S 集成。

## 架构图

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              VPhone 虚拟手机模块                                      │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                           API Layer (Gin)                                    │   │
│  │  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │   │
│  │  │ /instances   │ │ /control     │ │ /stream      │ │ /automation  │        │   │
│  │  │ 实例管理      │ │ 远程控制      │ │ 屏幕流传输    │ │ 自动化任务    │        │   │
│  │  └──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘        │   │
│  │  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │   │
│  │  │ /apps        │ │ /ai          │ │ /gateway     │ │ /monitoring  │        │   │
│  │  │ 应用管理      │ │ AI Agent     │ │ 网关服务      │ │ 监控告警      │        │   │
│  │  └──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘        │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                       ↓                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                          Service Layer                                       │   │
│  │  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐            │   │
│  │  │ InstanceService  │ │ DevicePool       │ │ StreamService    │            │   │
│  │  │ 实例生命周期管理  │ │ 设备池管理        │ │ WebRTC/RTMP流    │            │   │
│  │  └──────────────────┘ └──────────────────┘ └──────────────────┘            │   │
│  │  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐            │   │
│  │  │ ControlService   │ │ AutomationEngine │ │ AIService        │            │   │
│  │  │ 远程控制服务      │ │ 自动化引擎        │ │ AI Agent服务     │            │   │
│  │  └──────────────────┘ └──────────────────┘ └──────────────────┘            │   │
│  │  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐            │   │
│  │  │ AppManager       │ │ ScriptEngine     │ │ BillingService   │            │   │
│  │  │ 应用管理服务      │ │ 脚本引擎          │ │ 计费服务          │            │   │
│  │  └──────────────────┘ └──────────────────┘ └──────────────────┘            │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                       ↓                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                          Client Layer                                        │   │
│  │  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐            │   │
│  │  │ ADBClient        │ │ DockerClient     │ │ WebRTCClient     │            │   │
│  │  │ ADB命令封装       │ │ Docker容器管理    │ │ WebRTC连接管理    │            │   │
│  │  └──────────────────┘ └──────────────────┘ └──────────────────┘            │   │
│  │  ┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐            │   │
│  │  │ MoyuntengClient  │ │ HarvesterClient  │ │ VisionClient     │            │   │
│  │  │ 魔云腾SDK        │ │ Harvester K8S    │ │ AI视觉服务       │            │   │
│  │  └──────────────────┘ └──────────────────┘ └──────────────────┘            │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                       ↓                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                        Infrastructure Layer                                  │   │
│  │  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │   │
│  │  │ PostgreSQL   │ │ Redis        │ │ NATS         │ │ MinIO        │        │   │
│  │  │ 实例数据      │ │ 缓存/会话     │ │ 消息队列      │ │ 截图/录屏存储 │        │   │
│  │  └──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘        │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
│                                       ↓                                             │
│  ┌─────────────────────────────────────────────────────────────────────────────┐   │
│  │                        Device Layer (ARM/K8S)                                │   │
│  │  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │   │
│  │  │ Android VM 1 │ │ Android VM 2 │ │ Android VM N │ │ Harvester    │        │   │
│  │  │ - scrcpy     │ │ - scrcpy     │ │ - scrcpy     │ │ - K8S Pod    │        │   │
│  │  │ - ADB        │ │ - ADB        │ │ - ADB        │ │ - Auto Scale │        │   │
│  │  └──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘        │   │
│  └─────────────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

## 模块结构

```
backend/internal/vphone/
├── api/                    # API 路由和处理器
│   ├── handler.go         # 主处理器
│   ├── instance.go        # 实例管理 API
│   ├── control.go         # 远程控制 API
│   ├── stream.go          # 屏幕流 API
│   ├── automation.go      # 自动化 API
│   ├── app.go             # 应用管理 API
│   └── ai.go              # AI Agent API
├── service/               # 业务逻辑层
│   ├── instance.go        # 实例服务
│   ├── device_pool.go     # 设备池服务
│   ├── control.go         # 远程控制服务
│   ├── stream.go          # 流服务
│   ├── automation.go      # 自动化服务
│   ├── script.go          # 脚本引擎
│   ├── ai.go              # AI Agent服务
│   ├── app.go             # 应用管理服务
│   └── billing.go         # 计费服务
├── client/                # 客户端封装
│   ├── adb.go             # ADB 客户端
│   ├── docker.go          # Docker 客户端
│   ├── webrtc.go          # WebRTC 客户端
│   ├── moyunteng.go       # 魔云腾 SDK
│   ├── harvester.go       # Harvester K8S 客户端
│   └── vision.go          # AI 视觉客户端
├── device/                # 设备管理
│   ├── manager.go         # 设备管理器
│   ├── pool.go            # 设备池
│   ├── monitor.go         # 设备监控
│   └── recovery.go        # 自动恢复
├── automation/            # 自动化
│   ├── engine.go          # 自动化引擎
│   ├── recorder.go        # 脚本录制
│   ├── player.go          # 脚本回放
│   └── scheduler.go       # 任务调度
├── stream/                # 屏幕流传输
│   ├── webrtc.go          # WebRTC 服务
│   ├── rtmp.go            # RTMP 服务
│   ├── input.go           # 输入事件处理
│   └── encoder.go         # 视频编码
├── ai/                    # AI Agent
│   ├── agent.go           # Agent 核心
│   ├── vision.go          # 视觉理解
│   ├── decision.go        # 决策引擎
│   ├── action.go          # 动作执行
│   └── learning.go        # 学习优化
├── app/                   # 应用管理
│   ├── manager.go         # 应用管理器
│   ├── store.go           # 应用商店
│   ├── installer.go       # 安装器
│   └── permission.go      # 权限管理
├── types/                 # 类型定义
│   ├── instance.go        # 实例类型
│   ├── device.go          # 设备类型
│   ├── control.go         # 控制类型
│   ├── stream.go          # 流类型
│   ├── automation.go      # 自动化类型
│   ├── ai.go              # AI 类型
│   └── app.go             # 应用类型
├── repository/            # 数据访问层
│   ├── instance.go        # 实例仓库
│   ├── device.go          # 设备仓库
│   ├── task.go            # 任务仓库
│   └── app.go             # 应用仓库
├── monitoring/            # 监控告警
│   ├── metrics.go         # 指标收集
│   ├── health.go          # 健康检查
│   └── alert.go           # 告警系统
├── gateway/               # 网关服务 (已有)
│   ├── service/           # 网关业务逻辑
│   ├── repository/        # 网关数据访问
│   └── types/             # 网关类型
└── module.go              # 模块初始化
```

## 核心功能模块

### 1. 设备管理 (Device Management)

**职责**: 管理 Android 虚拟设备的生命周期

**核心组件**:
- `DeviceManager`: 设备生命周期管理
- `DevicePool`: 设备池管理，预分配和复用
- `DeviceMonitor`: 设备状态监控
- `AutoRecovery`: 自动故障恢复

**设备状态流转**:
```
Pending → Creating → Ready → Running → Stopped → Deleted
   ↑         ↓          ↓        ↓         ↓
   └─────────┴──────────┴────────┴─────────┘ (Error)
```

### 2. 屏幕流传输 (Screen Streaming)

**职责**: 提供低延迟的屏幕流传输和输入事件转发

**技术方案**:
- **WebRTC**: 主要传输协议，P2P 低延迟
- **RTMP**: 备选方案，兼容性好
- **scrcpy**: Android 屏幕镜像技术

**功能**:
- 实时屏幕流传输
- 触摸事件转发
- 按键映射
- 剪贴板同步
- 文件传输

### 3. 自动化操作 (Automation)

**职责**: 提供自动化测试和运营能力

**核心组件**:
- `AutomationEngine`: 自动化引擎核心
- `ScriptRecorder`: 脚本录制器
- `ScriptPlayer`: 脚本播放器
- `TaskScheduler`: 任务调度器

**支持的自动化类型**:
- 点击、滑动、输入等基本操作
- 应用启动、停止、安装、卸载
- 断言和验证
- 条件分支和循环
- 数据驱动测试

### 4. 应用管理 (App Management)

**职责**: 管理虚拟手机上的应用

**核心组件**:
- `AppManager`: 应用管理器
- `AppStore`: 应用商店集成
- `AppInstaller`: 应用安装器
- `PermissionManager`: 权限管理

**功能**:
- APK 安装/卸载
- 应用启动/停止
- 数据清除
- 权限授予/撤销
- 应用配置管理

### 5. AI Agent 集成

**职责**: 提供 AI 驱动的智能操作能力

**核心组件**:
- `AIAgent`: Agent 核心
- `VisionEngine`: 视觉理解引擎
- `DecisionEngine`: 决策引擎
- `ActionExecutor`: 动作执行器
- `LearningEngine`: 学习优化引擎

**能力**:
- 屏幕视觉理解 (UI 元素识别)
- 自然语言指令执行
- 智能决策和操作规划
- 从历史操作学习优化

### 6. Harvester 集成

**职责**: 与 Harvester 集成，实现 K8S 部署和资源调度

**核心组件**:
- `HarvesterClient`: Harvester API 客户端
- `K8SProvisioner`: K8S 资源 provisioner
- `AutoScaler`: 自动伸缩器
- `ResourceScheduler`: 资源调度器

**功能**:
- K8S Pod 部署 Android 容器
- 资源配额管理
- 自动伸缩
- 负载均衡

## 数据模型

### Instance (虚拟手机实例)

```go
type Instance struct {
    ID              string          `json:"id" gorm:"primaryKey"`
    UserID          string          `json:"user_id" gorm:"index"`
    Name            string          `json:"name"`
    Status          InstanceStatus  `json:"status"`
    DeviceType      string          `json:"device_type"`      // android
    AndroidVersion  string          `json:"android_version"`  // 12, 13, 14
    CPU             int             `json:"cpu"`              // cores
    Memory          int             `json:"memory"`           // MB
    Storage         int             `json:"storage"`          // GB
    Resolution      string          `json:"resolution"`       // 1080x1920

    // 连接信息
    Endpoint        string          `json:"endpoint"`         // WebRTC/ADB endpoint
    ContainerID     string          `json:"container_id"`     // Docker/K8S container ID
    PodName         string          `json:"pod_name"`         // K8S pod name
    NodeName        string          `json:"node_name"`        // K8S node name

    // 配置
    Config          InstanceConfig  `json:"config" gorm:"embedded"`

    // 统计
    Stats           InstanceStats   `json:"stats" gorm:"embedded"`

    // 时间戳
    StartedAt       *time.Time      `json:"started_at,omitempty"`
    StoppedAt       *time.Time      `json:"stopped_at,omitempty"`
    ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
    CreatedAt       time.Time       `json:"created_at"`
    UpdatedAt       time.Time       `json:"updated_at"`
}
```

### Device (物理/虚拟设备)

```go
type Device struct {
    ID              string          `json:"id" gorm:"primaryKey"`
    Type            DeviceType      `json:"type"`             // physical, virtual
    Status          DeviceStatus    `json:"status"`           // available, busy, maintenance, offline

    // 硬件信息
    CPU             int             `json:"cpu"`
    Memory          int             `json:"memory"`
    Storage         int             `json:"storage"`
    Resolution      string          `json:"resolution"`

    // 连接信息
    ADBHost         string          `json:"adb_host"`
    ADBPort         int             `json:"adb_port"`
    Serial          string          `json:"serial"`

    // K8S 信息
    NodeName        string          `json:"node_name"`
    PodName         string          `json:"pod_name"`
    Namespace       string          `json:"namespace"`

    // 当前分配的实例
    InstanceID      *string         `json:"instance_id,omitempty"`

    // 健康状态
    Health          DeviceHealth    `json:"health" gorm:"embedded"`

    LastSeenAt      time.Time       `json:"last_seen_at"`
    CreatedAt       time.Time       `json:"created_at"`
    UpdatedAt       time.Time       `json:"updated_at"`
}
```

### AutomationTask (自动化任务)

```go
type AutomationTask struct {
    ID              string          `json:"id" gorm:"primaryKey"`
    InstanceID      string          `json:"instance_id" gorm:"index"`
    UserID          string          `json:"user_id" gorm:"index"`

    Type            TaskType        `json:"type"`             // script, ai_task
    Status          TaskStatus      `json:"status"`           // pending, running, completed, failed, cancelled

    // 脚本/任务配置
    ScriptID        *string         `json:"script_id,omitempty"`
    ScriptContent   *string         `json:"script_content,omitempty"`
    AITask          *AITaskConfig   `json:"ai_task,omitempty" gorm:"embedded"`

    // 执行配置
    ScheduleAt      *time.Time      `json:"schedule_at,omitempty"`
    MaxRetries      int             `json:"max_retries"`
    RetryCount      int             `json:"retry_count"`

    // 执行结果
    Result          *TaskResult     `json:"result,omitempty" gorm:"embedded"`
    ErrorMessage    string          `json:"error_message,omitempty"`

    StartedAt       *time.Time      `json:"started_at,omitempty"`
    CompletedAt     *time.Time      `json:"completed_at,omitempty"`
    CreatedAt       time.Time       `json:"created_at"`
    UpdatedAt       time.Time       `json:"updated_at"`
}
```

### App (应用)

```go
type App struct {
    ID              string          `json:"id" gorm:"primaryKey"`
    PackageName     string          `json:"package_name" gorm:"uniqueIndex"`
    Name            string          `json:"name"`
    Version         string          `json:"version"`
    Description     string          `json:"description"`

    // 应用信息
    Category        string          `json:"category"`
    IconURL         string          `json:"icon_url"`
    APKURL          string          `json:"apk_url"`
    Size            int64           `json:"size"`

    // 元数据
    Metadata        JSONB           `json:"metadata" gorm:"type:jsonb"`

    // 状态
    Status          AppStatus       `json:"status"`           // active, deprecated

    CreatedAt       time.Time       `json:"created_at"`
    UpdatedAt       time.Time       `json:"updated_at"`
}

// InstanceApp 实例上的应用安装记录
type InstanceApp struct {
    ID              string          `json:"id" gorm:"primaryKey"`
    InstanceID      string          `json:"instance_id" gorm:"index"`
    AppID           string          `json:"app_id"`

    Status          InstallStatus   `json:"status"`           // installed, running, stopped
    InstallPath     string          `json:"install_path"`
    DataPath        string          `json:"data_path"`

    Permissions     []string        `json:"permissions" gorm:"type:text[]"`

    InstalledAt     time.Time       `json:"installed_at"`
    UpdatedAt       time.Time       `json:"updated_at"`
}
```

## API 设计

### 实例管理 API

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

### 远程控制 API

```
WS     /api/v1/vphone/instances/:id/stream   # WebSocket 屏幕流
POST   /api/v1/vphone/instances/:id/click    # 点击
POST   /api/v1/vphone/instances/:id/swipe    # 滑动
POST   /api/v1/vphone/instances/:id/type     # 输入文本
POST   /api/v1/vphone/instances/:id/key      # 按键
POST   /api/v1/vphone/instances/:id/screenshot # 截图
```

### 自动化 API

```
POST   /api/v1/vphone/automation/tasks       # 创建任务
GET    /api/v1/vphone/automation/tasks       # 任务列表
GET    /api/v1/vphone/automation/tasks/:id   # 任务详情
PUT    /api/v1/vphone/automation/tasks/:id/cancel # 取消任务

POST   /api/v1/vphone/automation/scripts     # 创建脚本
GET    /api/v1/vphone/automation/scripts     # 脚本列表
POST   /api/v1/vphone/automation/scripts/:id/record # 开始录制
POST   /api/v1/vphone/automation/scripts/:id/stop   # 停止录制
POST   /api/v1/vphone/automation/scripts/:id/play   # 播放脚本
```

### AI Agent API

```
POST   /api/v1/vphone/ai/tasks               # 创建 AI 任务
GET    /api/v1/vphone/ai/tasks/:id           # 获取任务状态
POST   /api/v1/vphone/ai/vision              # 视觉识别
POST   /api/v1/vphone/ai/action              # 执行 AI 动作
```

### 应用管理 API

```
GET    /api/v1/vphone/apps                   # 应用列表
GET    /api/v1/vphone/apps/:id               # 应用详情
POST   /api/v1/vphone/instances/:id/apps     # 安装应用
DELETE /api/v1/vphone/instances/:id/apps/:app_id # 卸载应用
POST   /api/v1/vphone/instances/:id/apps/:app_id/launch   # 启动应用
POST   /api/v1/vphone/instances/:id/apps/:app_id/stop     # 停止应用
POST   /api/v1/vphone/instances/:id/apps/:app_id/clear    # 清除数据
```

## 技术选型

### 屏幕流传输
- **WebRTC**: 首选方案，低延迟 P2P 传输
- **scrcpy**: Android 屏幕镜像，高效编码
- **H.264/VP8**: 视频编码格式

### 自动化框架
- **ADB**: Android Debug Bridge，底层控制
- **uiautomator**: UI 自动化测试框架
- **Appium**: 跨平台自动化测试 (可选)

### AI 视觉
- **Claude/GPT-4V**: 多模态大模型，视觉理解
- **YOLO/Detectron2**: 目标检测，UI 元素定位
- **OCR**: 文字识别 (Tesseract/PaddleOCR)

### K8S 集成
- **client-go**: K8S Go 客户端
- **Harvester**: 轻量级虚拟化管理平台
- **containerd**: 容器运行时

## 性能指标

### 屏幕流延迟
- 目标: < 100ms (局域网)
- 目标: < 300ms (公网，WebRTC)

### 自动化执行
- 点击响应: < 50ms
- 截图获取: < 200ms
- 脚本执行: 100 steps/sec

### 并发能力
- 单节点: 100+ 虚拟设备
- 集群: 1000+ 虚拟设备

## 安全考虑

1. **设备隔离**: 每个实例独立容器/VM
2. **网络隔离**: 独立的网络命名空间
3. **数据加密**: WebRTC DTLS 加密传输
4. **访问控制**: JWT 认证 + RBAC 授权
5. **审计日志**: 所有操作记录

## 部署架构

```
┌─────────────────────────────────────────────────────────┐
│                     K8S Cluster                          │
│  ┌─────────────────────────────────────────────────┐   │
│  │              VPhone Control Plane                │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌───────────┐  │   │
│  │  │ API Server  │ │ Scheduler   │ │ Monitor   │  │   │
│  │  └─────────────┘ └─────────────┘ └───────────┘  │   │
│  └─────────────────────────────────────────────────┘   │
│                         │                               │
│  ┌──────────────────────┼──────────────────────────┐   │
│  │              ARM Node Pool (Harvester)           │   │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌────────┐ │   │
│  │  │ VM-1    │ │ VM-2    │ │ VM-3    │ │ ...    │ │   │
│  │  │ Android │ │ Android │ │ Android │ │ Android│ │   │
│  │  └─────────┘ └─────────┘ └─────────┘ └────────┘ │   │
│  └─────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

---

**最后更新**: 2026-03-28
**维护者**: GAAS Platform Team
**版本**: v2.0.0
