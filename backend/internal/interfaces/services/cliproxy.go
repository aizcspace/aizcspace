package interfaces

import "context"

// CLIProxyService CLI Proxy 服务接口
// 定义 workspace, workflow 等模块与 cliproxy 模块的交互契约
type CLIProxyService interface {
	// ValidateProvider 验证提供商配置
	ValidateProvider(ctx context.Context, providerID string) error

	// GetProvider 获取提供商信息
	GetProvider(ctx context.Context, providerID string) (*ProviderInfo, error)

	// ListProviders 列出用户的所有提供商
	ListProviders(ctx context.Context, userID string) ([]*ProviderInfo, error)

	// RouteRequest 路由 AI 请求到合适的提供商
	RouteRequest(ctx context.Context, req *RouteRequest) (*RouteResponse, error)

	// GetQuotaStatus 获取配额使用情况
	GetQuotaStatus(ctx context.Context, userID string, providerID string) (*QuotaStatus, error)
}

// ProviderInfo 提供商信息
type ProviderInfo struct {
	ID       string
	Name     string
	Type     string // claude, openai, gemini, etc.
	Status   string // active, inactive, error
	Priority int
	Weight   int
	Models   []string
}

// RouteRequest 路由请求
type RouteRequest struct {
	UserID      string
	WorkspaceID string
	Model       string
	Request     map[string]interface{}
}

// RouteResponse 路由响应
type RouteResponse struct {
	ProviderID   string
	ProviderName string
	Endpoint     string
	Headers      map[string]string
}

// QuotaStatus 配额状态
type QuotaStatus struct {
	Used      int64
	Limit     int64
	Remaining int64
	ResetAt   int64
}
