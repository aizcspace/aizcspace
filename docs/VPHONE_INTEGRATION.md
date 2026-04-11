# VPhone 虚拟手机系统集成文档

## 系统架构

```
┌─────────────────────────────────────────────────────────────────┐
│                          Frontend (React)                        │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │  VPhoneStreamingPage (投屏主页面)                            │ │
│  │  ├── 设备列表                                               │ │
│  │  ├── WebSocket 屏幕流                                       │ │
│  │  ├── 任务队列面板                                           │ │
│  │  └── 工作台共享面板                                         │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                              ↓ HTTP/WebSocket                     │
├─────────────────────────────────────────────────────────────────┤
│                        VPhone Gateway (Go)                       │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │  HTTP API   │  │  WebSocket  │  │   NATS Message Bus      │  │
│  │  /api/v1/*  │  │  /ws/v1/*   │  │                         │  │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
                              ↓ NATS
┌─────────────────────────────────────────────────────────────────┐
│                        VPhone Agent (Go)                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │   Device    │  │    Task     │  │      AutoGLM Client     │  │
│  │   Manager   │  │   Executor  │  │   (autoglm-server)      │  │
│  │   (ADB)     │  │             │  │                         │  │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
                              ↓ ADB
┌─────────────────────────────────────────────────────────────────┐
│                     Android Devices (物理/模拟)                  │
└─────────────────────────────────────────────────────────────────┘
```

## 后端服务 (已完成)

### VPhone Gateway (`backend/internal/vphone/`)

**HTTP API 端点:**
```
GET    /api/v1/devices                 # 获取设备列表
POST   /api/v1/devices                 # 创建设备
GET    /api/v1/devices/{id}            # 获取设备详情
PUT    /api/v1/devices/{id}            # 更新设备
DELETE /api/v1/devices/{id}            # 删除设备
GET    /api/v1/devices/{id}/workbenches    # 获取工作台绑定
PUT    /api/v1/devices/{id}/workbenches    # 更新工作台绑定
GET    /api/v1/devices/{id}/queue      # 获取设备队列状态

GET    /api/v1/tasks                   # 获取任务列表
POST   /api/v1/tasks                   # 创建任务
GET    /api/v1/tasks/{id}              # 获取任务详情
POST   /api/v1/tasks/{id}/cancel       # 取消任务

GET    /api/v1/users/{userId}/settings # 获取用户设置
PUT    /api/v1/users/{userId}/settings # 更新用户设置

WS     /ws/v1/devices/{id}/screen      # WebSocket 屏幕流
```

**启动命令:**
```bash
cd backend/internal/vphone
go run cmd/gateway/main.go
```

**环境变量:**
```bash
export VPHONE_HTTP_PORT=8053
export VPHONE_GRPC_PORT=9090
export VPHONE_WS_PORT=8054
export NATS_URL=nats://localhost:4222
```

### VPhone Agent (`backend/internal/vphone/pkg/agent/`)

**功能模块:**
- `agent.go` - Agent 主结构，处理注册、心跳、任务订阅
- `device_manager.go` - ADB 设备管理 (发现、控制、截图)
- `autoglm_client.go` - AutoGLM 服务客户端
- `task_executor.go` - 任务执行引擎
- `stream_manager.go` - 屏幕流管理

**启动命令:**
```bash
cd backend/internal/vphone
go run cmd/agent/main.go
```

**环境变量:**
```bash
export VPHONE_AGENT_ID=agent-001
export VPHONE_GATEWAY_URL=http://localhost:8053
export NATS_URL=nats://localhost:4222
export AUTOGLM_URL=http://localhost:8080
export ADB_PATH=adb
```

## 前端模块 (已完成)

### 目录结构 (`frontend/src/features/console/vphone/`)

```
vphone/
├── components/
│   ├── VPhoneCreateDialog.tsx      # 创建设备对话框
│   ├── VPhoneOperationPanel.tsx    # 操作面板 (嵌入工作台)
│   ├── VPhoneControlCard.tsx       # 控制卡片
│   ├── VPhoneConfigPanel.tsx       # 配置面板
│   ├── VPhoneTaskPanel.tsx         # 任务队列面板
│   └── VPhoneWorkbenchPanel.tsx    # 工作台共享面板
├── pages/
│   └── VPhoneStreamingPage.tsx     # 投屏主页面
├── services/
│   ├── vphoneApi.ts                # API 服务
│   └── autoglm.ts                  # AutoGLM 服务
├── store/
│   └── vphoneStore.ts              # Zustand 状态管理
├── hooks/
│   └── useVPhone.ts                # React Hooks
├── types/
│   └── index.ts                    # TypeScript 类型
└── index.ts                        # 模块导出
```

### API 服务对接

前端 `vphoneApi.ts` 已与后端 Gateway 对接:
- API Base: `/api/v1`
- WebSocket: `/ws/v1/devices/{id}/screen`

### 使用示例

**创建设备:**
```typescript
import { vphoneApi } from '@/features/console/vphone/services/vphoneApi';

const device = await vphoneApi.createDevice({
  name: '手机-01',
  serial_number: 'emulator-5554',
  model: 'Pixel 6',
  resolution: '1080x1920',
  android_version: '12',
  bound_workbenches: ['dev', 'video', 'quant', 'ecommerce'],
});
```

**创建任务:**
```typescript
const task = await vphoneApi.createTask(
  deviceId,
  'dev',  // 工作台
  {
    type: 'autoglm',
    instruction: '打开设置并启用WiFi',
    priority: 1,
    timeout: 300,
  }
);
```

**WebSocket 连接:**
```typescript
const wsUrl = vphoneApi.getWebSocketUrl(deviceId);
const ws = new WebSocket(wsUrl);

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);
  if (message.type === 'frame') {
    // 显示屏幕帧
    setFrameData(message.data.image);
  }
};
```

## 工作台集成

### 开发工作台
```tsx
// features/console/dev-workbench/components/project/ProjectPanel.tsx
import { VPhoneOperationPanel } from '@/features/console/vphone/components/VPhoneOperationPanel';

<VPhoneOperationPanel 
  phone={selectedPhone} 
  isZh={true}
  onClose={() => setShowVPhone(false)}
/>
```

### 视频/量化/电商工作台
同样的方式嵌入 `VPhoneOperationPanel` 组件。

## 多工作台共享机制

1. **设备绑定**: 每个设备可以绑定多个工作台
2. **任务队列**: 每个设备有独立的任务队列，支持多工作台排队
3. **当前占用**: 设备显示当前正在使用的工作台
4. **抢占机制**: 任务完成后自动释放，下一个任务开始执行

## 开发状态

### Phase 1: Gateway 基础架构 ✅ (已完成)
- [x] 数据模型定义
- [x] 存储接口实现
- [x] NATS 消息总线
- [x] 任务调度器
- [x] HTTP API 服务

### Phase 2: VPhone Agent ✅ (已完成)
- [x] Agent 注册与心跳
- [x] AutoGLM 服务集成
- [x] 屏幕流捕获与转发
- [x] 任务执行引擎
- [x] ADB 设备管理

### Phase 3: 前端实现 ✅ (已完成)
- [x] 设备列表页面
- [x] 屏幕镜像显示 (WebSocket)
- [x] 任务创建与管理
- [x] 实时状态监控
- [x] 工作台共享面板

### Phase 4: 集成测试 ⏳ (待完成)
- [ ] 端到端测试
- [ ] 性能测试
- [ ] 多工作台并发测试
- [ ] 安全审计

## 注意事项

1. **不要重复开发**: 前端已集成到工作台，直接使用 `VPhoneOperationPanel`
2. **API 路径**: 前端使用 `/api/v1/*`，与后端 Gateway 匹配
3. **WebSocket**: 屏幕流使用二进制帧传输 JPEG 图片
4. **NATS**: 确保 NATS 服务器运行，用于 Gateway 与 Agent 通信

## 下一步

1. 启动 NATS 服务器
2. 启动 VPhone Gateway
3. 启动 VPhone Agent (连接 ADB 设备)
4. 在前端创建设备并测试
