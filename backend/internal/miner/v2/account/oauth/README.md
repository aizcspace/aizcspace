# GAAS Miner OAuth 账号管理系统

基于 SUB2API 项目参考实现的 OAuth 账号管理系统，支持矿工通过 OAuth 方式添加 AI 平台账号（OpenAI、Anthropic、Gemini）。

## 核心特性

- **PKCE 流程**: 完整的 OAuth 2.0 PKCE 实现，确保安全
- **多平台支持**: OpenAI、Anthropic、Gemini
- **Session 管理**: Redis 存储，10分钟过期
- **自动刷新**: 支持 Token 自动刷新
- **前端集成**: 二维码展示、轮询检测、一键复制链接

## 架构

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        OAuth Authentication Flow                             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  矿工点击"Add OAuth Account"                                                │
│       ↓                                                                      │
│  POST /api/v2/miner/accounts/oauth/login-link                               │
│       ↓                                                                      │
│  ┌─────────────────┐    Generate PKCE params    ┌─────────────────┐        │
│  │  OAuth Service  │ ──────────────────────────▶ │  Session Store  │        │
│  │                 │                             │    (Redis)      │        │
│  │  - Code Verifier│                             │  - state        │        │
│  │  - Code Challenge│◄────────────────────────── │  - code_verifier│        │
│  │  - Auth URL     │    Save session (10min)    │  - expires_at   │        │
│  └─────────────────┘                             └─────────────────┘        │
│       ↓                                                                      │
│  Return {auth_url, session_id}                                               │
│       ↓                                                                      │
│  前端展示二维码和登录链接                                                      │
│       ↓                                                                      │
│  矿工在浏览器中完成登录授权                                                    │
│       ↓                                                                      │
│  Provider 重定向到 callback URL with code + state                           │
│       ↓                                                                      │
│  POST /api/v2/miner/accounts/oauth/exchange                                 │
│       ↓                                                                      │
│  ┌─────────────────┐    Exchange code + code_verifier    ┌───────────────┐ │
│  │  OAuth Service  │ ───────────────────────────────────▶ │  Provider     │ │
│  │                 │                                      │  (OpenAI etc) │ │
│  │  Validate state │ ◀─────────────────────────────────── │               │ │
│  │  Verify session │         Return tokens                │               │ │
│  └─────────────────┘                                      └───────────────┘ │
│       ↓                                                                      │
│  Parse ID token → Extract user info (email, plan_type, org_id)               │
│       ↓                                                                      │
│  Encrypt credentials → Save to DB                                            │
│       ↓                                                                      │
│  Return OAuthAccount                                                         │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

## API 端点

### 生成登录链接
```http
POST /api/v2/miner/accounts/oauth/login-link
Content-Type: application/json

{
  "provider": "openai"  // openai, anthropic, gemini
}

Response:
{
  "auth_url": "https://auth.openai.com/oauth/authorize?...",
  "session_id": "abc123",
  "expires_in": 600
}
```

### 交换授权码
```http
POST /api/v2/miner/accounts/oauth/exchange
Content-Type: application/json

{
  "session_id": "abc123",
  "code": "auth_code_from_callback",
  "state": "state_param",
  "redirect_uri": "optional"
}

Response:
{
  "id": "account_id",
  "miner_id": "miner_id",
  "provider": "openai",
  "email": "user@example.com",
  "plan_type": "plus",
  "status": "active"
}
```

### 获取 Session 状态（轮询用）
```http
GET /api/v2/miner/accounts/oauth/session/:session_id

Response:
{
  "session_id": "abc123",
  "status": "pending|completed|expired",
  "provider": "openai",
  "account_id": "account_id"
}
```

### 刷新 Token
```http
POST /api/v2/miner/accounts/oauth/refresh/:account_id

Response: Updated OAuthAccount
```

### 列取 OAuth 账号
```http
GET /api/v2/miner/accounts/oauth/accounts

Response:
{
  "accounts": [...],
  "total": 5
}
```

### 删除 OAuth 账号
```http
DELETE /api/v2/miner/accounts/oauth/accounts/:account_id
```

## 文件结构

```
oauth/
├── types.go       # 类型定义 (Provider, Session, TokenResponse, etc.)
├── pkce.go        # PKCE 工具函数
├── session.go     # Session 管理器 (Redis)
├── service.go     # 核心业务逻辑
├── handler.go     # HTTP 处理器
└── README.md      # 本文档
```

## 配置

```go
// OAuth 服务配置
config := &oauth.Config{
    Providers: oauth.DefaultProviderConfigs(), // 使用默认配置
    SessionTTL: 10 * time.Minute,              // Session 过期时间
    EncryptionKey: []byte("your-32-byte-key"), // AES-256 密钥
}

// Session Manager
sessionManager, err := oauth.NewSessionManager(
    "localhost:6379", // Redis 地址
    "",              // Redis 密码
    0,               // Redis DB
    10*time.Minute,  // TTL
)

// OAuth Service
service, err := oauth.NewService(db, sessionManager, config)

// Handler
handler := oauth.NewHandler(service)
handler.RegisterRoutes(router)
```

## Provider 配置

### OpenAI
```go
{
    Name:         "openai",
    ClientID:     "app_EMoamEEZ73f0CkXaXp7hrann", // Codex CLI client ID
    AuthorizeURL: "https://auth.openai.com/oauth/authorize",
    TokenURL:     "https://auth.openai.com/oauth/token",
    Scopes:       "openid email profile offline_access model.read model.request organization.read",
    RedirectURI:  "http://localhost:1455/auth/callback",
}
```

### Anthropic (预留)
```go
{
    Name:         "anthropic",
    ClientID:     "anthropic-client-id",
    AuthorizeURL: "https://console.anthropic.com/oauth/authorize",
    TokenURL:     "https://console.anthropic.com/oauth/token",
    Scopes:       "openid email profile",
}
```

### Gemini (预留)
```go
{
    Name:         "gemini",
    ClientID:     "gemini-client-id",
    AuthorizeURL: "https://accounts.google.com/o/oauth2/v2/auth",
    TokenURL:     "https://oauth2.googleapis.com/token",
    Scopes:       "openid email profile https://www.googleapis.com/auth/cloud-vision",
}
```

## 前端集成

```tsx
// 在 MinerAccountsPage 中使用
import { OAuthLoginButton } from '../components/OAuthLoginButton';

function MinerAccountsPage() {
  return (
    <div>
      <div className="flex justify-between items-center">
        <h1>My Accounts</h1>
        <OAuthLoginButton
          onSuccess={(account) => {
            // 刷新账号列表
            fetchAccounts();
          }}
        />
      </div>
      {/* 账号列表 */}
    </div>
  );
}
```

## 安全考虑

1. **PKCE 流程**: 防止 authorization code 被截获
2. **State 验证**: 防止 CSRF 攻击
3. **Session 过期**: 10分钟自动过期
4. **Token 加密**: Credentials 使用 AES-256-GCM 加密存储
5. **HTTPS 强制**: 生产环境必须使用 HTTPS

## 与 SUB2API 的对比

| 特性 | SUB2API | GAAS OAuth |
|------|---------|------------|
| Session 存储 | 内存 (30min TTL) | Redis (可配置 TTL) |
| Token 加密 | 数据库加密 | AES-256-GCM |
| Provider 支持 | OpenAI, Sora, Gemini | OpenAI, Anthropic, Gemini |
| 前端交互 | 直接跳转 | 二维码 + 轮询 |
| 账号绑定 | 用户 ID | Miner ID + User ID |

## 后续优化

1. **自动刷新**: 定时任务检查即将过期的 token
2. **多组织支持**: OpenAI 多组织切换
3. **WebSocket**: 实时推送 OAuth 完成事件
4. **审计日志**: 记录所有 OAuth 操作
5. **Token 轮换**: 支持强制刷新所有 token

## 参考

- [SUB2API OAuth 实现](../references/sub2api/backend/internal/pkg/openai/oauth.go)
- [OAuth 2.0 PKCE](https://tools.ietf.org/html/rfc7636)
- [OpenAI OAuth 文档](https://platform.openai.com/docs/authentication)
