// Package service provides system configuration services
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/types"
)

// ConfigService provides system configuration functionality
type ConfigService struct {
	configRepo repository.SystemConfigRepository
}

// NewConfigService creates a new config service
func NewConfigService(configRepo repository.SystemConfigRepository) *ConfigService {
	return &ConfigService{
		configRepo: configRepo,
	}
}

// CreateConfigRequest contains config creation parameters
type CreateConfigRequest struct {
	Category    string `json:"category" binding:"required,max=32"`
	Key         string `json:"key" binding:"required,max=64"`
	Value       string `json:"value"`
	Description string `json:"description" binding:"max=512"`
}

// CreateConfig creates a new system config
func (s *ConfigService) CreateConfig(ctx context.Context, updatedBy string, req *CreateConfigRequest) (*types.SystemConfig, error) {
	// Check if config already exists
	existing, err := s.configRepo.GetByKey(ctx, req.Category, req.Key)
	if err != nil {
		return nil, fmt.Errorf("failed to check config: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("config already exists for category %s and key %s", req.Category, req.Key)
	}

	config := &types.SystemConfig{
		ID:          generateID("cfg"),
		Category:    req.Category,
		Key:         req.Key,
		Value:       req.Value,
		Description: req.Description,
		UpdatedBy:   updatedBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.configRepo.Create(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to create config: %w", err)
	}

	return config, nil
}

// GetConfig retrieves a config by ID
func (s *ConfigService) GetConfig(ctx context.Context, id string) (*types.SystemConfig, error) {
	config, err := s.configRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	if config == nil {
		return nil, fmt.Errorf("config not found")
	}
	return config, nil
}

// GetConfigByKey retrieves a config by category and key
func (s *ConfigService) GetConfigByKey(ctx context.Context, category, key string) (*types.SystemConfig, error) {
	config, err := s.configRepo.GetByKey(ctx, category, key)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	if config == nil {
		return nil, fmt.Errorf("config not found")
	}
	return config, nil
}

// GetConfigValue retrieves a config value by category and key
func (s *ConfigService) GetConfigValue(ctx context.Context, category, key string, defaultValue string) string {
	config, err := s.configRepo.GetByKey(ctx, category, key)
	if err != nil || config == nil {
		return defaultValue
	}
	return config.Value
}

// GetConfigValueAsInt retrieves a config value as int
func (s *ConfigService) GetConfigValueAsInt(ctx context.Context, category, key string, defaultValue int) int {
	value := s.GetConfigValue(ctx, category, key, "")
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

// GetConfigValueAsBool retrieves a config value as bool
func (s *ConfigService) GetConfigValueAsBool(ctx context.Context, category, key string, defaultValue bool) bool {
	value := s.GetConfigValue(ctx, category, key, "")
	if value == "" {
		return defaultValue
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return boolValue
}

// GetConfigValueAsJSON retrieves a config value as JSON
func (s *ConfigService) GetConfigValueAsJSON(ctx context.Context, category, key string, target interface{}) error {
	config, err := s.configRepo.GetByKey(ctx, category, key)
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}
	if config == nil {
		return fmt.Errorf("config not found")
	}

	if err := json.Unmarshal([]byte(config.Value), target); err != nil {
		return fmt.Errorf("failed to unmarshal config value: %w", err)
	}

	return nil
}

// ListConfigs lists configs by category with pagination
func (s *ConfigService) ListConfigs(ctx context.Context, category string, offset, limit int) ([]types.SystemConfig, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.configRepo.List(ctx, category, offset, limit)
}

// ListAllConfigs lists all configs
func (s *ConfigService) ListAllConfigs(ctx context.Context) ([]types.SystemConfig, error) {
	return s.configRepo.ListAll(ctx)
}

// UpdateConfigRequest contains config update parameters
type UpdateConfigRequest struct {
	Value       *string `json:"value,omitempty"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=512"`
}

// UpdateConfig updates a system config
func (s *ConfigService) UpdateConfig(ctx context.Context, id string, updatedBy string, req *UpdateConfigRequest) (*types.SystemConfig, error) {
	config, err := s.configRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	if config == nil {
		return nil, fmt.Errorf("config not found")
	}

	if req.Value != nil {
		config.Value = *req.Value
	}
	if req.Description != nil {
		config.Description = *req.Description
	}

	config.UpdatedBy = updatedBy
	config.UpdatedAt = time.Now()

	if err := s.configRepo.Update(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to update config: %w", err)
	}

	return config, nil
}

// UpdateConfigByKey updates a system config by category and key
func (s *ConfigService) UpdateConfigByKey(ctx context.Context, category, key string, updatedBy string, value string) (*types.SystemConfig, error) {
	config, err := s.configRepo.GetByKey(ctx, category, key)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	if config == nil {
		return nil, fmt.Errorf("config not found")
	}

	config.Value = value
	config.UpdatedBy = updatedBy
	config.UpdatedAt = time.Now()

	if err := s.configRepo.Update(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to update config: %w", err)
	}

	return config, nil
}

// DeleteConfig deletes a system config
func (s *ConfigService) DeleteConfig(ctx context.Context, id string) error {
	config, err := s.configRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}
	if config == nil {
		return fmt.Errorf("config not found")
	}

	if err := s.configRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}

	return nil
}

// ConfigCategory represents config category constants
type ConfigCategory string

const (
	// General system settings
	ConfigCategoryGeneral ConfigCategory = "general"
	// Security settings
	ConfigCategorySecurity ConfigCategory = "security"
	// Email settings
	ConfigCategoryEmail ConfigCategory = "email"
	// SMS settings
	ConfigCategorySMS ConfigCategory = "sms"
	// Storage settings
	ConfigCategoryStorage ConfigCategory = "storage"
	// AI service settings
	ConfigCategoryAI ConfigCategory = "ai"
	// Billing settings
	ConfigCategoryBilling ConfigCategory = "billing"
	// Feature flags
	ConfigCategoryFeature ConfigCategory = "feature"
)

// GetConfigCategories returns all config categories
func (s *ConfigService) GetConfigCategories() []string {
	return []string{
		string(ConfigCategoryGeneral),
		string(ConfigCategorySecurity),
		string(ConfigCategoryEmail),
		string(ConfigCategorySMS),
		string(ConfigCategoryStorage),
		string(ConfigCategoryAI),
		string(ConfigCategoryBilling),
		string(ConfigCategoryFeature),
	}
}

// DefaultConfigs contains default system configurations
var DefaultConfigs = []CreateConfigRequest{
	// General settings
	{Category: "general", Key: "site_name", Value: "GAAS Platform", Description: "网站名称"},
	{Category: "general", Key: "site_logo", Value: "/logo.png", Description: "网站Logo"},
	{Category: "general", Key: "site_description", Value: "AI Application Service Platform", Description: "网站描述"},

	// Security settings
	{Category: "security", Key: "password_min_length", Value: "8", Description: "密码最小长度"},
	{Category: "security", Key: "password_require_uppercase", Value: "true", Description: "密码需要大写字母"},
	{Category: "security", Key: "password_require_number", Value: "true", Description: "密码需要数字"},
	{Category: "security", Key: "password_require_special", Value: "false", Description: "密码需要特殊字符"},
	{Category: "security", Key: "session_timeout", Value: "3600", Description: "会话超时时间(秒)"},
	{Category: "security", Key: "max_login_attempts", Value: "5", Description: "最大登录尝试次数"},
	{Category: "security", Key: "lock_duration", Value: "1800", Description: "账户锁定时间(秒)"},

	// Email settings
	{Category: "email", Key: "smtp_host", Value: "", Description: "SMTP服务器地址"},
	{Category: "email", Key: "smtp_port", Value: "587", Description: "SMTP服务器端口"},
	{Category: "email", Key: "smtp_username", Value: "", Description: "SMTP用户名"},
	{Category: "email", Key: "smtp_password", Value: "", Description: "SMTP密码"},
	{Category: "email", Key: "from_address", Value: "noreply@gaas.platform", Description: "发件人地址"},
	{Category: "email", Key: "from_name", Value: "GAAS Platform", Description: "发件人名称"},

	// Storage settings
	{Category: "storage", Key: "max_upload_size", Value: "104857600", Description: "最大上传文件大小(字节)"},
	{Category: "storage", Key: "allowed_extensions", Value: "jpg,jpeg,png,gif,pdf,doc,docx", Description: "允许的文件扩展名"},

	// AI settings
	{Category: "ai", Key: "default_model", Value: "gpt-4", Description: "默认AI模型"},
	{Category: "ai", Key: "max_tokens", Value: "4096", Description: "最大Token数"},
	{Category: "ai", Key: "temperature", Value: "0.7", Description: "生成温度"},

	// Billing settings
	{Category: "billing", Key: "currency", Value: "AIZC", Description: "默认货币"},
	{Category: "billing", Key: "min_recharge", Value: "100", Description: "最小充值金额"},
	{Category: "billing", Key: "withdrawal_fee", Value: "2.5", Description: "提现手续费率(%)"},

	// Feature flags
	{Category: "feature", Key: "enable_registration", Value: "true", Description: "启用用户注册"},
	{Category: "feature", Key: "enable_marketplace", Value: "true", Description: "启用市场功能"},
	{Category: "feature", Key: "enable_ai_chat", Value: "true", Description: "启用AI聊天"},
	{Category: "feature", Key: "enable_billing", Value: "true", Description: "启用计费功能"},
}

// InitDefaultConfigs initializes default system configurations
func (s *ConfigService) InitDefaultConfigs(ctx context.Context, updatedBy string) error {
	for _, cfg := range DefaultConfigs {
		// Check if config already exists
		existing, err := s.configRepo.GetByKey(ctx, cfg.Category, cfg.Key)
		if err != nil {
			continue
		}
		if existing != nil {
			continue
		}

		// Create default config
		config := &types.SystemConfig{
			ID:          generateID("cfg"),
			Category:    cfg.Category,
			Key:         cfg.Key,
			Value:       cfg.Value,
			Description: cfg.Description,
			UpdatedBy:   updatedBy,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		_ = s.configRepo.Create(ctx, config)
	}

	return nil
}

// GetConfigMap returns all configs as a map
func (s *ConfigService) GetConfigMap(ctx context.Context) (map[string]map[string]string, error) {
	configs, err := s.configRepo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list configs: %w", err)
	}

	result := make(map[string]map[string]string)
	for _, config := range configs {
		if result[config.Category] == nil {
			result[config.Category] = make(map[string]string)
		}
		result[config.Category][config.Key] = config.Value
	}

	return result, nil
}
