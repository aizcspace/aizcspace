# 移动端 API 需求清单

## 分析日期
2026-02-12

## 核心发现

移动端已实现 22 个 TypeScript 文件，但云端仅实现 8 个 Go 文件。
**关键问题**: 移动端期望的所有 API 端点均未实现。

## 必需实现的 API

### 1. 认证 API（高优先级）

```
POST /api/auth/wallet-login
- 输入: { address, signature, message }
- 输出: { token, refreshToken, user }
- 实现: backend/internal/auth/wallet_auth.go

POST /api/auth/refresh-token
- 输入: { refreshToken }
- 输出: { token, refreshToken }
- 实现: backend/internal/auth/token_refresh.go
```

### 2. 用户 API（高优先级）

```
GET /api/users/profile
- 输出: { id, address, balance, createdAt }
- 实现: backend/internal/auth/user_profile.go

GET /api/users/balance
- 输出: { AIZC, AIT, APT }
- 实现: backend/internal/token/balance.go
```

### 3. AI 聊天 API（高优先级）

```
POST /api/ai/chat/completions
- 输入: { model, messages, stream }
- 输出: { id, choices, usage }
- 实现: backend/internal/workspace/chat.go

GET /api/ai/chat/stream (SSE)
- 输入: query params
- 输出: Server-Sent Events
- 实现: backend/internal/workspace/chat_stream.go

GET /api/ai/chat/history
- 输出: { conversations[] }
- 实现: backend/internal/workspace/chat_history.go
```

### 4. 代币 API（中优先级）

```
POST /api/tokens/transfer
- 输入: { to, amount, token }
- 输出: { txHash, status }
- 实现: backend/internal/token/transfer.go

GET /api/tokens/history
- 输出: { transactions[] }
- 实现: backend/internal/token/history.go
```

### 5. 边缘主机 API（中优先级）

```
POST /api/edge-host/register
- 输入: { deviceId, walletAddress, signature }
- 输出: { hostId, token }
- 实现: backend/internal/edge-host/register.go

GET /api/edge-host/status
- 输出: { status, resources, apis }
- 实现: backend/internal/edge-host/status.go

POST /api/edge-host/voiceprint
- 输入: { audio, userId }
- 输出: { voiceprintId, confidence }
- 实现: backend/internal/edge-host/voiceprint.go
```

## 数据库 Schema

### users 表
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    wallet_address VARCHAR(66) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### conversations 表
```sql
CREATE TABLE conversations (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    title VARCHAR(255),
    model VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### messages 表
```sql
CREATE TABLE messages (
    id UUID PRIMARY KEY,
    conversation_id UUID REFERENCES conversations(id),
    role VARCHAR(20),
    content TEXT,
    tokens INT,
    cost DECIMAL(10, 6),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### edge_hosts 表
```sql
CREATE TABLE edge_hosts (
    id UUID PRIMARY KEY,
    owner_id UUID REFERENCES users(id),
    device_id VARCHAR(255) UNIQUE,
    status VARCHAR(20),
    last_seen TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 实施计划

### Phase 1: 核心认证（1周）
- [ ] 实现钱包签名验证
- [ ] 实现 JWT Token 生成和验证
- [ ] 实现用户注册和登录

### Phase 2: AI 聊天（1-2周）
- [ ] 集成 LiteLLM
- [ ] 实现聊天 API
- [ ] 实现 SSE 流式响应
- [ ] 实现聊天历史存储

### Phase 3: 代币操作（1周）
- [ ] 集成 Aptos SDK
- [ ] 实现余额查询
- [ ] 实现代币转账
- [ ] 实现交易历史

### Phase 4: 边缘主机（2周）
- [ ] 实现设备注册
- [ ] 实现状态监控
- [ ] 实现声纹识别
- [ ] 实现 API 共享

## 技术栈要求

- **后端**: Go 1.23+, Gin, GORM
- **数据库**: PostgreSQL 16+
- **缓存**: Redis 7+
- **区块链**: Aptos SDK
- **AI**: LiteLLM

---

**创建时间**: 2026-02-12
**维护者**: GAAS Platform Team
**优先级**: P0（阻塞移动端上线）
