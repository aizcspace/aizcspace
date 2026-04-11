# DeerFlow AI Agent 平台部署配置

## 部署方式

### 1. Docker 部署 (推荐)

```bash
# 进入 DeerFlow 目录
cd /home/anzhe/gaas-platform/references/deer-flow

# 1. 生成配置
make config

# 2. 编辑配置
# .env - 添加API密钥
# config.yaml - 配置模型 (MiniMax-M2.7)

# 3. 拉取沙箱镜像 (只需一次)
make docker-init

# 4. 启动服务
make docker-start

# 5. 验证部署
curl http://localhost:2026/health
```

### 2. 配置 MiniMax 模型

编辑 `config.yaml`:

```yaml
models:
  - name: minimax-m2.7
    display_name: MiniMax-M2.7
    use: langchain_openai:ChatOpenAI
    model: litellm/MiniMax-M2.7
    api_key: $LITELLM_API_KEY
    base_url: http://192.168.15.239:4000/v1
    max_tokens: 8192
    temperature: 0.7

  - name: minimax-m2.7-highspeed
    display_name: MiniMax-M2.7-HighSpeed
    use: langchain_openai:ChatOpenAI
    model: litellm/MiniMax-M2.7-highspeed
    api_key: $LITELLM_API_KEY
    base_url: http://192.168.15.239:4000/v1
    max_tokens: 8192
    temperature: 0.7
```

编辑 `.env`:

```bash
# LiteLLM API Key
LITELLM_API_KEY=sk-49483041aAxa

# 搜索 API (用于深度研究技能)
TAVILY_API_KEY=your-tavily-api-key
INFOQUEST_API_KEY=your-infoquest-api-key

# 其他服务
REDIS_URL=redis://localhost:6379
```

### 3. 内置技能配置

DeerFlow 自带 19 个内置技能:

| 技能 | 说明 | 用途 |
|------|------|------|
| deep_research | 深度研究 | 综合分析、报告生成 |
| ppt_generation | PPT生成 | 自动创建演示文稿 |
| image_generation | 图像生成 | AI绘图 |
| video_generation | 视频生成 | AI视频制作 |
| data_analysis | 数据分析 | 处理和分析数据 |
| code_generation | 代码生成 | 编程辅助 |
| ... | ... | ... |

## GAAS Agent Bridge 适配层

### Go Client 封装

```go
// internal/gateway/deerflow/client.go
package deerflow

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

const (
    DefaultBaseURL = "http://localhost:2026"
    DefaultTimeout = 120 * time.Second
)

type Client struct {
    baseURL    string
    httpClient *http.Client
    apiKey     string
}

func NewClient(baseURL, apiKey string) *Client {
    if baseURL == "" {
        baseURL = DefaultBaseURL
    }
    return &Client{
        baseURL:    baseURL,
        httpClient: &http.Client{Timeout: DefaultTimeout},
        apiKey:     apiKey,
    }
}

// ExecuteSkill 调用 DeerFlow 执行技能
func (c *Client) ExecuteSkill(ctx context.Context, req *SkillRequest) (*SkillResponse, error) {
    url := fmt.Sprintf("%s/api/skills/execute", c.baseURL)

    body := map[string]interface{}{
        "skill":     req.SkillName,
        "input":     req.Input,
        "thread_id": req.ThreadID,
        "model":     req.Model,
    }

    jsonBody, err := json.Marshal(body)
    if err != nil {
        return nil, err
    }

    httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
    if err != nil {
        return nil, err
    }

    httpReq.Header.Set("Content-Type", "application/json")
    if c.apiKey != "" {
        httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
    }

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result SkillResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    return &result, nil
}

// GetSkillList 获取可用技能列表
func (c *Client) GetSkillList(ctx context.Context) ([]Skill, error) {
    url := fmt.Sprintf("%s/api/skills", c.baseURL)

    httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result []Skill
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    return result, nil
}

// StreamResponse 流式获取 Agent 响应
func (c *Client) StreamResponse(ctx context.Context, threadID string) (<-chan StreamEvent, error) {
    url := fmt.Sprintf("%s/api/threads/%s/stream", c.baseURL, threadID)

    httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, err
    }

    events := make(chan StreamEvent)
    go func() {
        defer close(events)
        defer resp.Body.Close()

        decoder := json.NewDecoder(resp.Body)
        for {
            var event StreamEvent
            if err := decoder.Decode(&event); err != nil {
                return
            }
            select {
            case events <- event:
            case <-ctx.Done():
                return
            }
        }
    }()

    return events, nil
}
```

### 会话管理

```go
// internal/gateway/deerflow/session.go
package deerflow

import (
    "context"
    "sync"
    "time"
)

type SessionManager struct {
    sessions map[string]*Session
    mu       sync.RWMutex
    ttl      time.Duration
}

type Session struct {
    ID        string
    UserID    string
    ThreadID  string
    SkillName string
    CreatedAt time.Time
    UpdatedAt time.Time
}

func NewSessionManager(ttl time.Duration) *SessionManager {
    return &SessionManager{
        sessions: make(map[string]*Session),
        ttl:      ttl,
    }
}

func (sm *SessionManager) Create(ctx context.Context, userID, skillName string) (*Session, error) {
    sm.mu.Lock()
    defer sm.mu.Unlock()

    session := &Session{
        ID:        generateSessionID(),
        UserID:    userID,
        SkillName: skillName,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    sm.sessions[session.ID] = session
    return session, nil
}

func (sm *SessionManager) Get(ctx context.Context, sessionID string) (*Session, error) {
    sm.mu.RLock()
    defer sm.mu.RUnlock()

    session, exists := sm.sessions[sessionID]
    if !exists {
        return nil, ErrSessionNotFound
    }

    if time.Since(session.UpdatedAt) > sm.ttl {
        return nil, ErrSessionExpired
    }

    return session, nil
}

func (sm *SessionManager) UpdateThreadID(ctx context.Context, sessionID, threadID string) error {
    sm.mu.Lock()
    defer sm.mu.Unlock()

    session, exists := sm.sessions[sessionID]
    if !exists {
        return ErrSessionNotFound
    }

    session.ThreadID = threadID
    session.UpdatedAt = time.Now()
    return nil
}
```

### 计费对接

```go
// internal/gateway/deerflow/billing.go
package deerflow

import (
    "context"
    "gaas-platform/internal/billing"
)

type BillingBridge struct {
    tokenService billing.TokenService
}

func NewBillingBridge(ts billing.TokenService) *BillingBridge {
    return &BillingBridge{tokenService: ts}
}

func (bb *BillingBridge) BeforeSkillExecution(ctx context.Context, userID string, skillName string) error {
    // 检查用户 AIZC 余额
    cost := bb.calculateSkillCost(skillName)
    return bb.tokenService.CheckBalance(ctx, userID, cost)
}

func (bb *BillingBridge) AfterSkillExecution(ctx context.Context, userID string, usage Usage) error {
    // 扣除 AIZC 费用
    cost := bb.calculateUsageCost(usage)
    return bb.tokenService.Deduct(ctx, userID, cost)
}

func (bb *BillingBridge) calculateSkillCost(skillName string) float64 {
    // 不同技能的基础费用
    costs := map[string]float64{
        "deep_research":    10.0,
        "ppt_generation":   5.0,
        "image_generation": 2.0,
        "video_generation": 5.0,
        "code_generation":  1.0,
        "default":          1.0,
    }

    if cost, exists := costs[skillName]; exists {
        return cost
    }
    return costs["default"]
}

func (bb *BillingBridge) calculateUsageCost(usage Usage) float64 {
    // 基于 token 使用量计算费用
    inputCost := float64(usage.PromptTokens) * 0.0001 / 1000
    outputCost := float64(usage.CompletionTokens) * 0.0002 / 1000
    return inputCost + outputCost
}
```

## 部署检查清单

- [ ] Docker 镜像构建成功
- [ ] 配置文件正确加载 (config.yaml, .env)
- [ ] MiniMax 模型可用
- [ ] 内置技能加载成功
- [ ] API 调用测试成功
- [ ] GAAS Agent Bridge 集成完成
- [ ] 计费对接测试通过

## 端口配置

| 服务 | 端口 | 说明 |
|------|------|------|
| DeerFlow HTTP API | 2026 | 主 API 服务 |
| Web UI | 2026/ui | 管理界面 |

## 日志查看

```bash
# Docker 日志
docker logs -f deer-flow-app-1

# 本地日志
tail -f logs/deerflow.log
```

## 故障排查

### 常见问题

1. **模型连接失败**
   - 检查 LiteLLM 网关是否运行
   - 验证 API key 是否正确
   - 检查 base_url 配置

2. **技能执行失败**
   - 检查沙箱镜像是否已拉取
   - 验证依赖服务 (Redis, etc.)
   - 查看详细错误日志

3. **计费对接失败**
   - 验证 tokenService 是否正常
   - 检查用户余额计算逻辑
   - 确认扣除记录
