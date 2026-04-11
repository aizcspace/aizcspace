# Community 社区模块

## 模块概述

GAAS Platform 社区模块，参考 Mattermost 架构实现，提供 Team -> Channel -> Post 层级的社区功能。

**核心特性**:
- 团队(Team)管理
- 频道(Channel)管理
- 帖子(Post)管理
- 机器人(Bot)系统
- WebSocket实时通信

## 目录结构

```
community/
├── api/                    # HTTP接口
│   └── handler.go          # 请求处理器
├── bot/                    # 机器人管理
│   └── bot.go              # 机器人逻辑
├── model/                  # 数据模型
│   └── model.go            # 领域模型
├── service/                # 业务逻辑
│   ├── team_service.go     # 团队服务
│   ├── channel_service.go  # 频道服务
│   ├── post_service.go     # 帖子服务
│   └── bot_service.go      # 机器人服务
├── store/                  # 数据存储
│   └── store.go            # 存储实现
├── websocket/              # WebSocket服务
│   └── hub.go              # WebSocket Hub
└── community.go            # 模块入口
```

## 核心功能

### 1. 团队管理 (Team)
- 创建/更新/删除团队
- 成员管理
- 权限控制

### 2. 频道管理 (Channel)
- 公开/私有频道
- 主题分类
- 成员加入/离开

### 3. 帖子管理 (Post)
- 发帖/回复/编辑/删除
- 富文本支持
- 附件上传

### 4. 机器人系统 (Bot)
- 机器人注册
- Webhook处理
- 自动化消息

### 5. WebSocket服务
- 实时消息推送
- 在线状态管理
- 打字状态

## API接口

```
# 团队
GET    /api/v1/teams              # 团队列表
POST   /api/v1/teams              # 创建团队
GET    /api/v1/teams/:id          # 团队详情
PUT    /api/v1/teams/:id          # 更新团队
DELETE /api/v1/teams/:id          # 删除团队

# 频道
GET    /api/v1/teams/:id/channels # 频道列表
POST   /api/v1/channels           # 创建频道
GET    /api/v1/channels/:id       # 频道详情

# 帖子
GET    /api/v1/channels/:id/posts # 帖子列表
POST   /api/v1/posts              # 创建帖子
GET    /api/v1/posts/:id          # 帖子详情

# WebSocket
WS     /ws/community              # WebSocket连接
```

## 技术实现

参考 Mattermost 架构设计:
- 分层架构: API -> Service -> Store
- WebSocket Hub 管理连接
- 数据库自动迁移

## 相关文档

- [Forum论坛](../forum/CLAUDE.md)
- [前端社区功能](../../frontend/src/features/community/CLAUDE.md)
- [前端Console社区](../../frontend/src/features/console/community/CLAUDE.md)

---

**最后更新**: 2026-03-30
**维护者**: GAAS Platform Team
**版本**: v1.0.0
