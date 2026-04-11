# VPhone Gateway - 虚拟手机网关服务

## 概述

VPhone Gateway 是 GAAS Platform 虚拟手机系统的核心网关服务，提供统一的 API 接口、任务调度和设备管理能力。

## 架构

```
┌─────────────────────────────────────────────────────────────────┐
│                        VPhone Gateway                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │   HTTP API  │  │  WebSocket  │  │    gRPC     │             │
│  │   (8053)    │  │   (8054)    │  │   (9090)    │             │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘             │
│         └─────────────────┼─────────────────┘                  │
│                           │                                     │
│                    ┌──────▼──────┐                              │
│                    │   Gateway   │                              │
│                    │   Router    │                              │
│                    └──────┬──────┘                              │
│                           │                                     │
│  ┌────────────────────────┼────────────────────────┐           │
│  │                        │                        │           │
│  ▼                        ▼                        ▼           │
│ ┌────────────┐     ┌────────────┐     ┌────────────┐          │
│ │  Device    │     │  Scheduler │     │  Settings  │          │
│ │   Store    │     │            │     │   Store    │          │
│ └────────────┘     └────────────┘     └────────────┘          │
│                                                          │
│  ┌─────────────────────────────────────────────────┐      │
│  │              NATS Message Bus                   │      │
│  └─────────────────────────────────────────────────┘      │
└───────────────────────────────────────────────────────────┘
                            │
                            ▼
              ┌─────────────────────────┐
              │      VPhone Agents      │
              │  (AutoGLM Integration)  │
              └─────────────────────────┘
```

## 功能特性

### 1. 设备管理
- 设备注册/注销
- 设备状态监控 (Online/Offline/Busy/Idle/Error)
- 工作台绑定管理
- 设备分配/释放

### 2. 任务调度
- 多工作台任务队列
- 优先级调度
- 任务超时控制
- 任务取消/重试

### 3. 实时通信
- WebSocket 屏幕流传输
- 实时任务状态推送
- 设备事件通知

### 4. 用户设置
- 执行超时配置
- 通知偏好设置
- 投屏质量设置

## API 接口

### 设备管理
```
GET    /api/v1/devices              # 获取设备列表
POST   /api/v1/devices              # 创建设备
GET    /api/v1/devices/{id}         # 获取设备详情
PUT    /api/v1/devices/{id}         # 更新设备
DELETE /api/v1/devices/{id}         # 删除设备
PUT    /api/v1/devices/{id}/status  # 更新设备状态
GET    /api/v1/devices/{id}/workbenches      # 获取工作台绑定
PUT    /api/v1/devices/{id}/workbenches      # 更新工作台绑定
```

### 任务管理
```
GET    /api/v1/tasks                # 获取任务列表
POST   /api/v1/tasks                # 创建任务
GET    /api/v1/tasks/{id}           # 获取任务详情
POST   /api/v1/tasks/{id}/cancel    # 取消任务
GET    /api/v1/devices/{id}/queue   # 获取设备队列状态
```

### 用户设置
```
GET    /api/v1/users/{userId}/settings  # 获取用户设置
PUT    /api/v1/users/{userId}/settings  # 更新用户设置
```

### 实时通信
```
WS     /ws/v1/devices/{id}/screen   # WebSocket 屏幕流
```

## 快速开始

### 运行服务

```bash
# 设置环境变量
export VPHONE_HTTP_PORT=8053
export VPHONE_GRPC_PORT=9090
export VPHONE_WS_PORT=8054
export NATS_URL=nats://localhost:4222

# 运行网关
cd backend/internal/vphone
go run cmd/gateway/main.go
```

### 创建设备

```bash
curl -X POST http://localhost:8053/api/v1/devices \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Device",
    "model": "Pixel 6",
    "serial_number": "emulator-5554",
    "resolution": "1080x1920",
    "android_version": "12",
    "bound_workbenches": ["dev", "video", "quant", "ecommerce"]
  }'
```

### 创建任务

```bash
curl -X POST http://localhost:8053/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "dev_xxx",
    "workbench_id": "dev",
    "user_id": "user_xxx",
    "type": "autoglm",
    "instruction": "打开设置并启用WiFi",
    "timeout": 300
  }'
```

## 配置

### 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `VPHONE_HTTP_PORT` | 8053 | HTTP API 端口 |
| `VPHONE_GRPC_PORT` | 9090 | gRPC 端口 |
| `VPHONE_WS_PORT` | 8054 | WebSocket 端口 |
| `NATS_URL` | nats://localhost:4222 | NATS 服务器地址 |

## 开发计划

### Phase 1: 基础架构 (已完成)
- 数据模型定义
- 存储接口实现
- NATS 消息总线
- 任务调度器
- HTTP API 服务

### Phase 2: VPhone Agent
- Agent 注册与心跳
- AutoGLM 服务集成
- 屏幕流捕获与转发
- 任务执行引擎

### Phase 3: 前端实现
- 设备列表页面
- 屏幕镜像显示
- 任务创建与管理
- 实时状态监控

### Phase 4: SDK 开发
- OpenClaw 插件
- AIZC Browser 适配器

### Phase 5: Admin 后台
- 集群管理
- 设备监控
- 任务统计

### Phase 6: 集成测试
- 端到端测试
- 性能测试
- 安全审计

## 技术栈

- **语言**: Go 1.23+
- **Web 框架**: Gorilla Mux
- **WebSocket**: Gorilla WebSocket
- **消息队列**: NATS
- **日志**: slog

## License

MIT License - GAAS Platform Team
