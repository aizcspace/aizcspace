// Package admin provides admin management for proxy providers and traffic plans
package admin

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"gaas-platform/backend/internal/miner/v2/proxy"

	"gorm.io/gorm"
)

// ProxyProviderService manages proxy providers for admin
type ProxyProviderService struct {
	db     *gorm.DB
	logger *slog.Logger
}

// NewProxyProviderService creates a new proxy provider service
func NewProxyProviderService(db *gorm.DB, logger *slog.Logger) *ProxyProviderService {
	return &ProxyProviderService{
		db:     db,
		logger: logger,
	}
}

// CreateProviderRequest represents request to create a provider
type CreateProviderRequest struct {
	Name              string `json:"name" binding:"required"`              // 服务商名称
	Type              string `json:"type" binding:"required"`              // 类型：brightdata, oxylabs, ipidea
	Host              string `json:"host" binding:"required"`              // 代理主机
	Port              int    `json:"port" binding:"required"`              // 代理端口
	Username          string `json:"username"`                             // 用户名
	Password          string `json:"password"`                             // 密码
	APIKey            string `json:"api_key"`                              // API Key
	APIEndpoint       string `json:"api_endpoint"`                         // API端点
	CostPerGB         int64  `json:"cost_per_gb" binding:"required"`       // 每GB成本（分）
	Priority          int    `json:"priority"`                             // 优先级
	SessionSticky     bool   `json:"session_sticky"`                       // 会话保持
	SessionTTLMinutes int    `json:"session_ttl_minutes"`                  // 会话保持时间
}

// CreateProvider creates a new proxy provider
func (s *ProxyProviderService) CreateProvider(ctx context.Context, req *CreateProviderRequest) (*proxy.ProxyProvider, error) {
	// Encrypt sensitive data
	encryptedPassword := ""
	if req.Password != "" {
		encryptedPassword = base64.StdEncoding.EncodeToString([]byte(req.Password))
	}
	encryptedAPIKey := ""
	if req.APIKey != "" {
		encryptedAPIKey = base64.StdEncoding.EncodeToString([]byte(req.APIKey))
	}

	provider := &proxy.ProxyProvider{
		ID:                generateProviderID(),
		Name:              req.Name,
		Type:              req.Type,
		Host:              req.Host,
		Port:              req.Port,
		Username:          req.Username,
		Password:          encryptedPassword,
		APIKey:            encryptedAPIKey,
		APIEndpoint:       req.APIEndpoint,
		CostPerGB:         req.CostPerGB,
		Status:            "active",
		Priority:          req.Priority,
		SessionSticky:     req.SessionSticky,
		SessionTTLMinutes: req.SessionTTLMinutes,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := s.db.Create(provider).Error; err != nil {
		return nil, fmt.Errorf("failed to create provider: %w", err)
	}

	s.logger.Info("proxy provider created", "provider_id", provider.ID, "name", provider.Name)
	return provider, nil
}

// GetProvider gets a provider by ID
func (s *ProxyProviderService) GetProvider(ctx context.Context, providerID string) (*proxy.ProxyProvider, error) {
	var provider proxy.ProxyProvider
	if err := s.db.First(&provider, "id = ?", providerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("provider not found")
		}
		return nil, err
	}
	return &provider, nil
}

// ListProviders lists all proxy providers
func (s *ProxyProviderService) ListProviders(ctx context.Context, status string) ([]*proxy.ProxyProvider, error) {
	var providers []*proxy.ProxyProvider
	query := s.db.Order("priority ASC, created_at DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Find(&providers).Error; err != nil {
		return nil, err
	}
	return providers, nil
}

// UpdateProvider updates a provider
func (s *ProxyProviderService) UpdateProvider(ctx context.Context, providerID string, req *CreateProviderRequest) (*proxy.ProxyProvider, error) {
	provider, err := s.GetProvider(ctx, providerID)
	if err != nil {
		return nil, err
	}

	// Update fields
	provider.Name = req.Name
	provider.Type = req.Type
	provider.Host = req.Host
	provider.Port = req.Port
	provider.Username = req.Username
	if req.Password != "" {
		provider.Password = base64.StdEncoding.EncodeToString([]byte(req.Password))
	}
	if req.APIKey != "" {
		provider.APIKey = base64.StdEncoding.EncodeToString([]byte(req.APIKey))
	}
	provider.APIEndpoint = req.APIEndpoint
	provider.CostPerGB = req.CostPerGB
	provider.Priority = req.Priority
	provider.SessionSticky = req.SessionSticky
	provider.SessionTTLMinutes = req.SessionTTLMinutes
	provider.UpdatedAt = time.Now()

	if err := s.db.Save(provider).Error; err != nil {
		return nil, err
	}

	s.logger.Info("proxy provider updated", "provider_id", providerID)
	return provider, nil
}

// DeleteProvider deletes a provider (soft delete by setting inactive)
func (s *ProxyProviderService) DeleteProvider(ctx context.Context, providerID string) error {
	result := s.db.Model(&proxy.ProxyProvider{}).
		Where("id = ?", providerID).
		Update("status", "inactive")
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("provider not found")
	}
	s.logger.Info("proxy provider deleted", "provider_id", providerID)
	return nil
}

// ProviderTestResult represents test result
type ProviderTestResult struct {
	ProviderID   string    `json:"provider_id"`
	Success      bool      `json:"success"`
	LatencyMs    int       `json:"latency_ms"`
	TestIP       string    `json:"test_ip"`
	TestCountry  string    `json:"test_country"`
	ErrorMessage string    `json:"error_message,omitempty"`
	TestedAt     time.Time `json:"tested_at"`
}

// TestProvider tests provider connectivity
func (s *ProxyProviderService) TestProvider(ctx context.Context, providerID string) (*ProviderTestResult, error) {
	provider, err := s.GetProvider(ctx, providerID)
	if err != nil {
		return nil, err
	}

	result := &ProviderTestResult{
		ProviderID: providerID,
		TestedAt:   time.Now(),
	}

	start := time.Now()

	if provider.APIEndpoint != "" {
		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, provider.APIEndpoint, nil)
		if err != nil {
			result.ErrorMessage = fmt.Sprintf("failed to create request: %v", err)
			return result, nil
		}
		if provider.APIKey != "" {
			apiKey, _ := base64.StdEncoding.DecodeString(provider.APIKey)
			req.Header.Set("Authorization", "Bearer "+string(apiKey))
		}

		resp, err := client.Do(req)
		if err != nil {
			result.ErrorMessage = fmt.Sprintf("connection failed: %v", err)
			return result, nil
		}
		defer resp.Body.Close()

		result.LatencyMs = int(time.Since(start).Milliseconds())
		result.Success = resp.StatusCode >= 200 && resp.StatusCode < 300
		if !result.Success {
			result.ErrorMessage = fmt.Sprintf("unexpected status code: %d", resp.StatusCode)
		}
	} else if provider.Host != "" && provider.Port > 0 {
		addr := net.JoinHostPort(provider.Host, strconv.Itoa(provider.Port))
		conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
		if err != nil {
			result.ErrorMessage = fmt.Sprintf("tcp connection failed: %v", err)
			return result, nil
		}
		conn.Close()

		result.LatencyMs = int(time.Since(start).Milliseconds())
		result.Success = true
	} else {
		result.ErrorMessage = "no API endpoint or host configured for testing"
	}

	return result, nil
}

// CreateTrafficPlanRequest represents request to create a traffic plan
type CreateTrafficPlanRequest struct {
	Name              string `json:"name" binding:"required"`              // 套餐名称
	Description       string `json:"description"`                          // 套餐描述
	MonthlyFee        int64  `json:"monthly_fee" binding:"required"`       // 月费（分）
	IncludedTrafficGB int64  `json:"included_traffic_gb" binding:"required"` // 包含流量（GB）
	OveragePricePerGB int64  `json:"overage_price_per_gb" binding:"required"` // 超出流量单价
	MaxConcurrentIPs  int    `json:"max_concurrent_ips"`                   // 最大并发IP数
	MaxBandwidthMbps  int    `json:"max_bandwidth_mbps"`                   // 最大带宽
	IsDefault         bool   `json:"is_default"`                           // 是否默认
	SortOrder         int    `json:"sort_order"`                           // 排序顺序
}

// CreateTrafficPlan creates a new traffic plan
func (s *ProxyProviderService) CreateTrafficPlan(ctx context.Context, req *CreateTrafficPlanRequest) (*proxy.ProxyTrafficPlan, error) {
	// If this is default, unset other defaults
	if req.IsDefault {
		s.db.Model(&proxy.ProxyTrafficPlan{}).Update("is_default", false)
	}

	plan := &proxy.ProxyTrafficPlan{
		ID:                generatePlanID(),
		Name:              req.Name,
		Description:       req.Description,
		MonthlyFee:        req.MonthlyFee,
		IncludedTrafficGB: req.IncludedTrafficGB,
		OveragePricePerGB: req.OveragePricePerGB,
		MaxConcurrentIPs:  req.MaxConcurrentIPs,
		MaxBandwidthMbps:  req.MaxBandwidthMbps,
		Status:            "active",
		IsDefault:         req.IsDefault,
		SortOrder:         req.SortOrder,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := s.db.Create(plan).Error; err != nil {
		return nil, fmt.Errorf("failed to create traffic plan: %w", err)
	}

	s.logger.Info("traffic plan created", "plan_id", plan.ID, "name", plan.Name)
	return plan, nil
}

// GetTrafficPlan gets a traffic plan by ID
func (s *ProxyProviderService) GetTrafficPlan(ctx context.Context, planID string) (*proxy.ProxyTrafficPlan, error) {
	var plan proxy.ProxyTrafficPlan
	if err := s.db.First(&plan, "id = ?", planID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("traffic plan not found")
		}
		return nil, err
	}
	return &plan, nil
}

// ListTrafficPlans lists all traffic plans
func (s *ProxyProviderService) ListTrafficPlans(ctx context.Context, status string) ([]*proxy.ProxyTrafficPlan, error) {
	var plans []*proxy.ProxyTrafficPlan
	query := s.db.Order("sort_order ASC, created_at DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Find(&plans).Error; err != nil {
		return nil, err
	}
	return plans, nil
}

// UpdateTrafficPlan updates a traffic plan
func (s *ProxyProviderService) UpdateTrafficPlan(ctx context.Context, planID string, req *CreateTrafficPlanRequest) (*proxy.ProxyTrafficPlan, error) {
	plan, err := s.GetTrafficPlan(ctx, planID)
	if err != nil {
		return nil, err
	}

	// If this is default, unset other defaults
	if req.IsDefault && !plan.IsDefault {
		s.db.Model(&proxy.ProxyTrafficPlan{}).Update("is_default", false)
	}

	// Update fields
	plan.Name = req.Name
	plan.Description = req.Description
	plan.MonthlyFee = req.MonthlyFee
	plan.IncludedTrafficGB = req.IncludedTrafficGB
	plan.OveragePricePerGB = req.OveragePricePerGB
	plan.MaxConcurrentIPs = req.MaxConcurrentIPs
	plan.MaxBandwidthMbps = req.MaxBandwidthMbps
	plan.IsDefault = req.IsDefault
	plan.SortOrder = req.SortOrder
	plan.UpdatedAt = time.Now()

	if err := s.db.Save(plan).Error; err != nil {
		return nil, err
	}

	s.logger.Info("traffic plan updated", "plan_id", planID)
	return plan, nil
}

// DeleteTrafficPlan deletes a traffic plan
func (s *ProxyProviderService) DeleteTrafficPlan(ctx context.Context, planID string) error {
	result := s.db.Model(&proxy.ProxyTrafficPlan{}).
		Where("id = ?", planID).
		Update("status", "inactive")
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("traffic plan not found")
	}
	s.logger.Info("traffic plan deleted", "plan_id", planID)
	return nil
}

// TrafficStats represents traffic statistics
type TrafficStats struct {
	TotalMiners      int64              `json:"total_miners"`
	ActiveMiners     int64              `json:"active_miners"`
	TotalTrafficGB   float64            `json:"total_traffic_gb"`
	TotalRevenue     int64              `json:"total_revenue"` // 分
	ProviderUsage    []ProviderUsage    `json:"provider_usage"`
	PlanDistribution []PlanDistribution `json:"plan_distribution"`
}

// ProviderUsage represents usage per provider
type ProviderUsage struct {
	ProviderID   string  `json:"provider_id"`
	ProviderName string  `json:"provider_name"`
	TrafficGB    float64 `json:"traffic_gb"`
	Requests     int64   `json:"requests"`
}

// PlanDistribution represents distribution per plan
type PlanDistribution struct {
	PlanID       string `json:"plan_id"`
	PlanName     string `json:"plan_name"`
	MinerCount   int64  `json:"miner_count"`
	TotalRevenue int64  `json:"total_revenue"`
}

// GetTrafficStats gets traffic statistics for admin dashboard
func (s *ProxyProviderService) GetTrafficStats(ctx context.Context, startDate, endDate time.Time) (*TrafficStats, error) {
	stats := &TrafficStats{}

	// Total miners
	s.db.Model(&proxy.ProxyTrafficQuota{}).Count(&stats.TotalMiners)
	s.db.Model(&proxy.ProxyTrafficQuota{}).Where("status = ?", "active").Count(&stats.ActiveMiners)

	// Total traffic
	s.db.Model(&proxy.ProxyTrafficUsage{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Select("COALESCE(SUM(total_gb), 0)").
		Scan(&stats.TotalTrafficGB)

	// Total revenue from bills
	s.db.Model(&proxy.ProxyTrafficBill{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("status = ?", "paid").
		Select("COALESCE(SUM(total_fee), 0)").
		Scan(&stats.TotalRevenue)

	return stats, nil
}

func generateProviderID() string {
	return fmt.Sprintf("pvd-%d", time.Now().Unix())
}

func generatePlanID() string {
	return fmt.Sprintf("plan-%d", time.Now().Unix())
}
