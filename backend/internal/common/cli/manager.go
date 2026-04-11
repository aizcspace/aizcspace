package cli

import (
	"context"
	"sync"
)

// Tool CLI 工具接口
type Tool interface {
	Name() string
	Version() string
	Authenticate(ctx context.Context, config *AuthConfig) error
	Execute(ctx context.Context, req *Request) (*Response, error)
	Health(ctx context.Context) error
}

// Manager 统一 CLI 工具管理器
type Manager struct {
	tools    map[string]Tool
	registry *Registry
	authMgr  *AuthManager
	router   *Router
	mu       sync.RWMutex
}

// NewManager 创建管理器
func NewManager() *Manager {
	return &Manager{
		tools:    make(map[string]Tool),
		registry: NewRegistry(),
		authMgr:  NewAuthManager(),
		router:   NewRouter(),
	}
}

// RegisterTool 注册工具
func (m *Manager) RegisterTool(tool Tool) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.tools[tool.Name()] = tool
	return m.registry.Register(tool)
}

// Execute 执行请求
func (m *Manager) Execute(ctx context.Context, req *Request) (*Response, error) {
	// 智能路由选择工具
	tool, err := m.router.SelectTool(ctx, req, m.tools)
	if err != nil {
		return nil, err
	}

	// 执行请求
	return tool.Execute(ctx, req)
}

// Response 响应
type Response struct {
	Content string
	Tokens  int
}

// AuthConfig 认证配置
type AuthConfig struct {
	Type   string
	Token  string
	APIKey string
}
