# Go 示例代码

## 基础客户端

```go
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client GAAS API客户端
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient 创建新的API客户端
func NewClient(apiKey string, baseURL ...string) *Client {
	url := "https://api.gaas.platform/v1"
	if len(baseURL) > 0 {
		url = baseURL[0]
	}

	return &Client{
		baseURL: url,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Response API响应结构
type Response struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"request_id"`
	Timestamp time.Time       `json:"timestamp"`
}

// request 发送HTTP请求
func (c *Client) request(ctx context.Context, method, endpoint string, body interface{}) (*Response, error) {
	url := c.baseURL + endpoint

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("API error %d: %s", result.Code, result.Message)
	}

	return &result, nil
}

// ==================== 认证 ====================

// LoginRequest 登录请求
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int       `json:"expires_in"`
	TokenType    string    `json:"token_type"`
	User         User      `json:"user"`
}

// Login 用户登录
func (c *Client) Login(ctx context.Context, email, password string) (*LoginResponse, error) {
	req := LoginRequest{Email: email, Password: password}
	resp, err := c.request(ctx, "POST", "/auth/login", req)
	if err != nil {
		return nil, err
	}

	var result LoginResponse
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, err
	}

	// 更新API Key
	c.apiKey = result.AccessToken

	return &result, nil
}

// ==================== 用户 ====================

// User 用户对象
type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Username      string    `json:"username"`
	Avatar        string    `json:"avatar"`
	WalletAddress string    `json:"wallet_address"`
	Role          string    `json:"role"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// GetCurrentUser 获取当前用户信息
func (c *Client) GetCurrentUser(ctx context.Context) (*User, error) {
	resp, err := c.request(ctx, "GET", "/users/me", nil)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp.Data, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// ==================== 工作空间 ====================

// WorkspaceSettings 工作空间设置
type WorkspaceSettings struct {
	DefaultModel         string `json:"default_model"`
	RAGEnabled           bool   `json:"rag_enabled"`
	MCPEnabled           bool   `json:"mcp_enabled"`
	MaxTokensPerRequest  int    `json:"max_tokens_per_request"`
}

// Workspace 工作空间对象
type Workspace struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	OwnerID      string            `json:"owner_id"`
	Settings     WorkspaceSettings `json:"settings"`
	Status       string            `json:"status"`
	MemberCount  int               `json:"member_count"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// CreateWorkspaceRequest 创建工作空间请求
type CreateWorkspaceRequest struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Settings    *WorkspaceSettings `json:"settings,omitempty"`
}

// CreateWorkspace 创建工作空间
func (c *Client) CreateWorkspace(ctx context.Context, req CreateWorkspaceRequest) (*Workspace, error) {
	resp, err := c.request(ctx, "POST", "/workspaces", req)
	if err != nil {
		return nil, err
	}

	var workspace Workspace
	if err := json.Unmarshal(resp.Data, &workspace); err != nil {
		return nil, err
	}

	return &workspace, nil
}

// ListWorkspaces 获取工作空间列表
func (c *Client) ListWorkspaces(ctx context.Context, limit int) ([]Workspace, error) {
	endpoint := fmt.Sprintf("/workspaces?limit=%d", limit)
	resp, err := c.request(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var workspaces []Workspace
	if err := json.Unmarshal(resp.Data, &workspaces); err != nil {
		return nil, err
	}

	return workspaces, nil
}

// ==================== 工作流 ====================

// WorkflowNode 工作流节点
type WorkflowNode struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Position map[string]float64     `json:"position"`
	Data     map[string]interface{} `json:"data"`
}

// WorkflowEdge 工作流边
type WorkflowEdge struct {
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"source_handle,omitempty"`
	TargetHandle string `json:"target_handle,omitempty"`
}

// Workflow 工作流对象
type Workflow struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	WorkspaceID string         `json:"workspace_id"`
	Nodes       []WorkflowNode `json:"nodes"`
	Edges       []WorkflowEdge `json:"edges"`
	Status      string         `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// CreateWorkflowRequest 创建工作流请求
type CreateWorkflowRequest struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	WorkspaceID string         `json:"workspace_id"`
	Nodes       []WorkflowNode `json:"nodes"`
	Edges       []WorkflowEdge `json:"edges"`
}

// CreateWorkflow 创建工作流
func (c *Client) CreateWorkflow(ctx context.Context, req CreateWorkflowRequest) (*Workflow, error) {
	resp, err := c.request(ctx, "POST", "/workflows", req)
	if err != nil {
		return nil, err
	}

	var workflow Workflow
	if err := json.Unmarshal(resp.Data, &workflow); err != nil {
		return nil, err
	}

	return &workflow, nil
}

// ExecuteWorkflow 执行工作流
func (c *Client) ExecuteWorkflow(ctx context.Context, workflowID string, inputs map[string]interface{}) (map[string]interface{}, error) {
	req := map[string]interface{}{
		"inputs": inputs,
		"sync":   false,
	}

	resp, err := c.request(ctx, "POST", fmt.Sprintf("/workflows/%s/execute", workflowID), req)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// ==================== 代币 ====================

// TokenBalance 代币余额
type TokenBalance struct {
	Symbol    string `json:"symbol"`
	Balance   string `json:"balance"`
	Staked    string `json:"staked"`
	Available string `json:"available"`
	USDValue  string `json:"usd_value"`
}

// GetTokenBalance 获取代币余额
func (c *Client) GetTokenBalance(ctx context.Context, symbol string) (*TokenBalance, error) {
	resp, err := c.request(ctx, "GET", fmt.Sprintf("/tokens/%s/balance", symbol), nil)
	if err != nil {
		return nil, err
	}

	var balance TokenBalance
	if err := json.Unmarshal(resp.Data, &balance); err != nil {
		return nil, err
	}

	return &balance, nil
}

// TransferRequest 转账请求
type TransferRequest struct {
	ToAddress string `json:"to_address"`
	Amount    string `json:"amount"`
	Memo      string `json:"memo,omitempty"`
}

// TransferToken 转账代币
func (c *Client) TransferToken(ctx context.Context, symbol string, req TransferRequest) (map[string]interface{}, error) {
	// 这里需要添加钱包签名
	resp, err := c.request(ctx, "POST", fmt.Sprintf("/tokens/%s/transfer", symbol), req)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// ==================== 矿工 ====================

// MinerHardware 矿工硬件配置
type MinerHardware struct {
	CPU     string `json:"cpu"`
	Memory  string `json:"memory"`
	GPU     string `json:"gpu"`
	Storage string `json:"storage"`
	Network string `json:"network"`
}

// Miner 矿工对象
type Miner struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	OwnerID          string        `json:"owner_id"`
	Hardware         MinerHardware `json:"hardware"`
	Status           string        `json:"status"`
	ReputationScore  float64       `json:"reputation_score"`
	TotalEarnings    string        `json:"total_earnings"`
	RegisteredAt     time.Time     `json:"registered_at"`
}

// RegisterMinerRequest 注册矿工请求
type RegisterMinerRequest struct {
	Name     string        `json:"name"`
	Hardware MinerHardware `json:"hardware"`
}

// RegisterMiner 注册矿工
func (c *Client) RegisterMiner(ctx context.Context, req RegisterMinerRequest) (*Miner, error) {
	resp, err := c.request(ctx, "POST", "/miners", req)
	if err != nil {
		return nil, err
	}

	var miner Miner
	if err := json.Unmarshal(resp.Data, &miner); err != nil {
		return nil, err
	}

	return &miner, nil
}

// ==================== 知识库 ====================

// QueryKnowledgeBaseRequest 查询知识库请求
type QueryKnowledgeBaseRequest struct {
	Query    string            `json:"query"`
	TopK     int               `json:"top_k"`
	Filters  map[string]interface{} `json:"filters,omitempty"`
}

// QueryResult 查询结果
type QueryResult struct {
	Content string                 `json:"content"`
	Score   float64                `json:"score"`
	Document map[string]interface{} `json:"document"`
}

// QueryKnowledgeBase 查询知识库
func (c *Client) QueryKnowledgeBase(ctx context.Context, kbID string, req QueryKnowledgeBaseRequest) ([]QueryResult, error) {
	resp, err := c.request(ctx, "POST", fmt.Sprintf("/knowledge/bases/%s/query", kbID), req)
	if err != nil {
		return nil, err
	}

	var data struct {
		Results []QueryResult `json:"results"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		return nil, err
	}

	return data.Results, nil
}

// ==================== 主函数 ====================

func main() {
	ctx := context.Background()

	// 创建客户端
	client := NewClient("")

	// 登录
	loginResp, err := client.Login(ctx, "user@example.com", "SecurePass123!")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Logged in as: %s\\n", loginResp.User.Username)

	// 获取当前用户
	user, err := client.GetCurrentUser(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("User ID: %s\\n", user.ID)

	// 创建工作空间
	workspace, err := client.CreateWorkspace(ctx, CreateWorkspaceRequest{
		Name:        "My AI Workspace",
		Description: "For AI development",
		Settings: &WorkspaceSettings{
			DefaultModel: "claude-sonnet-4.5",
			RAGEnabled:   true,
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Created workspace: %s\\n", workspace.ID)

	// 创建工作流
	workflow, err := client.CreateWorkflow(ctx, CreateWorkflowRequest{
		Name:        "Data Pipeline",
		Description: "Process data",
		WorkspaceID: workspace.ID,
		Nodes: []WorkflowNode{
			{
				ID:       "node_1",
				Type:     "trigger",
				Position: map[string]float64{"x": 100, "y": 100},
				Data:     map[string]interface{}{"label": "Start"},
			},
			{
				ID:       "node_2",
				Type:     "llm",
				Position: map[string]float64{"x": 300, "y": 100},
				Data: map[string]interface{}{
					"model":  "claude-sonnet-4.5",
					"prompt": "Process: {{input.data}}",
				},
			},
		},
		Edges: []WorkflowEdge{
			{Source: "node_1", Target: "node_2"},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Created workflow: %s\\n", workflow.ID)

	// 获取代币余额
	balance, err := client.GetTokenBalance(ctx, "AIZC")
	if err != nil {
		panic(err)
	}
	fmt.Printf("AIZC Balance: %s\\n", balance.Balance)
}
```

## 高级用法

### 分页处理

```go
// Paginator 分页器
type Paginator struct {
	HasMore    bool   `json:"has_more"`
	NextCursor string `json:"next_cursor"`
	Total      int    `json:"total"`
}

// ListAllWorkspaces 获取所有工作空间（自动分页）
func (c *Client) ListAllWorkspaces(ctx context.Context) ([]Workspace, error) {
	var allWorkspaces []Workspace
	cursor := ""

	for {
		endpoint := "/workspaces?limit=100"
		if cursor != "" {
			endpoint = fmt.Sprintf("%s&cursor=%s", endpoint, cursor)
		}

		resp, err := c.request(ctx, "GET", endpoint, nil)
		if err != nil {
			return nil, err
		}

		var data struct {
			Workspaces []Workspace `json:"data"`
			Pagination Paginator  `json:"pagination"`
		}
		if err := json.Unmarshal(resp.Data, &data); err != nil {
			return nil, err
		}

		allWorkspaces = append(allWorkspaces, data.Workspaces...)

		if !data.Pagination.HasMore {
			break
		}
		cursor = data.Pagination.NextCursor
	}

	return allWorkspaces, nil
}
```

### Webhook验证

```go
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
)

// VerifyWebhookSignature 验证Webhook签名
func VerifyWebhookSignature(payload []byte, signature string, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(signature), []byte("sha256="+expected))
}

// WebhookHandler Webhook处理函数
func WebhookHandler(secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		signature := r.Header.Get("X-GAAS-Signature")

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		if !VerifyWebhookSignature(body, signature, secret) {
			http.Error(w, "Invalid signature", http.StatusUnauthorized)
			return
		}

		var event struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(body, &event); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		switch event.Type {
		case "workflow.executed":
			handleWorkflowExecuted(event.Data)
		case "order.filled":
			handleOrderFilled(event.Data)
		default:
			// 忽略未知事件
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

func handleWorkflowExecuted(data json.RawMessage) {
	// 处理工作流完成事件
}

func handleOrderFilled(data json.RawMessage) {
	// 处理订单成交事件
}
```

### 错误处理

```go
// APIError API错误
type APIError struct {
	Code      int
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s (request: %s)", e.Code, e.Message, e.RequestID)
}

// IsUnauthorized 检查是否未授权
func (e *APIError) IsUnauthorized() bool {
	return e.Code == 401
}

// IsRateLimited 检查是否被限流
func (e *APIError) IsRateLimited() bool {
	return e.Code == 429
}

// Retryable 检查是否可重试
func (e *APIError) Retryable() bool {
	return e.Code == 429 || e.Code >= 500
}

// WithRetry 带重试的请求
func (c *Client) WithRetry(ctx context.Context, maxRetries int, fn func() error) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// 检查是否是API错误
		if apiErr, ok := err.(*APIError); ok {
			if !apiErr.Retryable() {
				return err
			}
		}

		// 指数退避
		backoff := time.Duration(i+1) * time.Second
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			continue
		}
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}
```
