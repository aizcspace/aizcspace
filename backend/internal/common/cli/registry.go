package cli

import (
	"context"
	"sync"
)

// Registry 工具注册表
type Registry struct {
	tools map[string]Tool
	mu    sync.RWMutex
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

func (r *Registry) Register(tool Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tools[tool.Name()] = tool
	return nil
}

func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, ok := r.tools[name]
	return tool, ok
}

func (r *Registry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// AuthManager 认证管理器
type AuthManager struct {
	configs map[string]*AuthConfig
	mu      sync.RWMutex
}

func NewAuthManager() *AuthManager {
	return &AuthManager{
		configs: make(map[string]*AuthConfig),
	}
}

func (am *AuthManager) Store(toolName string, config *AuthConfig) error {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.configs[toolName] = config
	return nil
}

func (am *AuthManager) Get(toolName string) (*AuthConfig, bool) {
	am.mu.RLock()
	defer am.mu.RUnlock()
	config, ok := am.configs[toolName]
	return config, ok
}

// Router 智能路由器
type Router struct {
	strategy string
}

func NewRouter() *Router {
	return &Router{
		strategy: "priority",
	}
}

func (r *Router) SelectTool(ctx context.Context, req *Request, tools map[string]Tool) (Tool, error) {
	// 1. 检查用户指定的工具
	if req.PreferredTool != "" {
		if tool, ok := tools[req.PreferredTool]; ok {
			if tool.Health(ctx) == nil {
				return tool, nil
			}
		}
	}

	// 2. 按优先级选择健康的工具
	for _, tool := range tools {
		if tool.Health(ctx) == nil {
			return tool, nil
		}
	}

	return nil, ErrNoAvailableTool
}
