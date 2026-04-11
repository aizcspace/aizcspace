# Collaboration 模块

## 模块概述

实时协作服务，支持多用户同时编辑代码、共享终端、语音通话等功能。基于 WebSocket 和 WebRTC 实现低延迟的实时通信。

**核心特性**:
- 实时代码协同编辑
- 共享终端会话
- 语音/视频通话
- 光标位置同步
- 操作冲突解决

## 核心功能

### 1. 协同编辑引擎
使用 CRDT (Conflict-free Replicated Data Type) 算法实现无冲突的多人协同编辑。

**技术实现**:
```go
type CollaborationSession struct {
    sessionID string
    users     map[string]*User
    document  *CRDTDocument
    broadcast chan *Operation
}

func (s *CollaborationSession) ApplyOperation(op *Operation) error {
    s.document.Apply(op)
    s.broadcast <- op
    return nil
}
```

### 2. WebSocket 管理器
管理所有活跃的 WebSocket 连接，处理消息广播和用户状态同步。

### 3. WebRTC 信令服务
提供 WebRTC 连接建立所需的信令服务，支持 P2P 音视频通话。

## 技术架构

### 依赖模块
- gorilla/websocket: WebSocket 库
- pion/webrtc: WebRTC 库
- Redis: 会话状态存储

### 被依赖模块
- frontend/src/features/console/dev-workbench: 开发工作台前端

### 数据流
```
用户 A → WebSocket → CollaborationSession → 广播 → 用户 B/C/D
```

## API 接口

### WebSocket 接口
```
WS /api/v1/collab/connect
```

### HTTP 接口
```
POST /api/v1/collab/session/create
GET  /api/v1/collab/session/:id
POST /api/v1/collab/session/:id/invite
```

### 内部接口
```go
type CollaborationService interface {
    CreateSession(ctx context.Context, req *CreateSessionRequest) (*Session, error)
    JoinSession(ctx context.Context, sessionID, userID string) error
    LeaveSession(ctx context.Context, sessionID, userID string) error
    BroadcastOperation(ctx context.Context, sessionID string, op *Operation) error
}
```

## 配置说明

```yaml
collaboration:
  max_users_per_session: 10
  session_timeout: 1h
  websocket:
    read_buffer_size: 1024
    write_buffer_size: 1024
  webrtc:
    ice_servers:
      - urls: stun:stun.l.google.com:19302
```

## 部署要求

- 端口: 8091 (HTTP), 8092 (WebSocket)
- 副本数: 3
- 资源限制: CPU 2 核, 内存 4GB

## 测试策略

- 单元测试覆盖率: > 80%
- 集成测试: 模拟多用户协同编辑
- 性能测试: 支持 100 并发会话

## 参考项目

- [dify](../../../references/dify/) - 实时协作参考

## 相关文档

- [CLIProxy 模块](../cliproxy/.claude/CLAUDE.md)
- [ContextGen 模块](../contextgen/.claude/CLAUDE.md)

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
