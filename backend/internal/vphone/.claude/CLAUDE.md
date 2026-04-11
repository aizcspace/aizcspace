# 虚拟手机后端服务

## 模块概述

虚拟手机管理的后端服务,处理虚拟手机实例管理、任务调度、状态同步等核心逻辑。

**核心功能**:
- 虚拟手机实例管理
- 任务队列和调度
- 实时状态同步
- 操作日志记录
- 资源监控

## 技术栈

- **语言**: Go 1.21+
- **框架**: Gin / Echo
- **数据库**: PostgreSQL + Redis
- **实时通信**: WebSocket
- **消息队列**: RabbitMQ

## 目录结构

```
vphone/
├── api/              # API 路由和处理器
├── models/           # 数据模型
├── services/         # 业务逻辑
├── repository/       # 数据访问层
├── scheduler/        # 任务调度器
├── websocket/        # WebSocket 服务
└── utils/            # 工具函数
```

## API 端点

### 虚拟手机管理
- `POST /api/vphone/instances` - 创建虚拟手机实例
- `GET /api/vphone/instances` - 获取实例列表
- `GET /api/vphone/instances/:id` - 获取实例详情
- `DELETE /api/vphone/instances/:id` - 删除实例

### 任务管理
- `POST /api/vphone/tasks` - 创建任务
- `GET /api/vphone/tasks` - 获取任务列表
- `PUT /api/vphone/tasks/:id/cancel` - 取消任务

### 实时控制
- `WS /api/vphone/ws/:id` - WebSocket 连接
- 支持实时屏幕流、触摸事件、按键事件

## 与边缘服务器通信

- 使用 gRPC 与边缘服务器通信
- 心跳检测和健康检查
- 任务分发和结果回传
- 实时状态同步

## 开发规范

- 遵循 Go 代码规范
- 使用依赖注入
- 完善的错误处理
- 单元测试覆盖率 > 80%
- WebSocket 连接管理和重连机制
