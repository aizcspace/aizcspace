// Package config provides agent configuration service
package config

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service provides agent configuration management
type Service struct {
	db *gorm.DB
}

// NewService creates a new agent config service
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// AutoMigrate runs database migration
func (s *Service) AutoMigrate() error {
	return s.db.AutoMigrate(&AgentConfig{}, &AgentWorkflowBinding{})
}

// Create creates a new agent configuration
func (s *Service) Create(ctx context.Context, config *AgentConfig) (*AgentConfig, error) {
	// Generate UUID if not provided
	if config.ID == "" {
		config.ID = uuid.New().String()
	}
	config.CreatedAt = time.Now()
	config.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Create(config).Error; err != nil {
		return nil, fmt.Errorf("failed to create agent config: %w", err)
	}

	return config, nil
}

// Get retrieves an agent configuration by ID
func (s *Service) Get(ctx context.Context, id string) (*AgentConfig, error) {
	var config AgentConfig
	if err := s.db.WithContext(ctx).First(&config, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("agent config not found: %s", id)
		}
		return nil, err
	}
	return &config, nil
}

// GetByUser retrieves all agent configurations for a user
func (s *Service) GetByUser(ctx context.Context, userID string) ([]*AgentConfig, error) {
	var configs []*AgentConfig
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}

// Update updates an agent configuration
func (s *Service) Update(ctx context.Context, id string, updates map[string]interface{}) (*AgentConfig, error) {
	updates["updated_at"] = time.Now()

	if err := s.db.WithContext(ctx).
		Model(&AgentConfig{}).
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update agent config: %w", err)
	}

	return s.Get(ctx, id)
}

// UpdateFull updates the entire agent configuration
func (s *Service) UpdateFull(ctx context.Context, config *AgentConfig) (*AgentConfig, error) {
	config.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(config).Error; err != nil {
		return nil, fmt.Errorf("failed to update agent config: %w", err)
	}

	return config, nil
}

// Delete deletes an agent configuration
func (s *Service) Delete(ctx context.Context, id string) error {
	// Delete workflow bindings first
	if err := s.db.WithContext(ctx).
		Where("agent_id = ?", id).
		Delete(&AgentWorkflowBinding{}).Error; err != nil {
		return err
	}

	// Delete agent config
	if err := s.db.WithContext(ctx).
		Delete(&AgentConfig{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete agent config: %w", err)
	}

	return nil
}

// BindWorkflow binds a workflow to an agent
func (s *Service) BindWorkflow(ctx context.Context, agentID, workflowID string, isDefault bool, triggerConfig TriggerConfig) (*AgentWorkflowBinding, error) {
	// Check if agent exists
	if _, err := s.Get(ctx, agentID); err != nil {
		return nil, err
	}

	// If setting as default, unset other defaults
	if isDefault {
		if err := s.db.WithContext(ctx).
			Model(&AgentWorkflowBinding{}).
			Where("agent_id = ?", agentID).
			Update("is_default", false).Error; err != nil {
			return nil, err
		}
	}

	binding := &AgentWorkflowBinding{
		AgentID:       agentID,
		WorkflowID:    workflowID,
		IsDefault:     isDefault,
		TriggerConfig: triggerConfig,
		CreatedAt:     time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(binding).Error; err != nil {
		return nil, fmt.Errorf("failed to bind workflow: %w", err)
	}

	return binding, nil
}

// UnbindWorkflow unbinds a workflow from an agent
func (s *Service) UnbindWorkflow(ctx context.Context, bindingID string) error {
	if err := s.db.WithContext(ctx).
		Delete(&AgentWorkflowBinding{}, "id = ?", bindingID).Error; err != nil {
		return fmt.Errorf("failed to unbind workflow: %w", err)
	}
	return nil
}

// GetWorkflowBindings gets all workflow bindings for an agent
func (s *Service) GetWorkflowBindings(ctx context.Context, agentID string) ([]*AgentWorkflowBinding, error) {
	var bindings []*AgentWorkflowBinding
	if err := s.db.WithContext(ctx).
		Where("agent_id = ?", agentID).
		Find(&bindings).Error; err != nil {
		return nil, err
	}
	return bindings, nil
}

// GetDefaultWorkflow gets the default workflow for an agent
func (s *Service) GetDefaultWorkflow(ctx context.Context, agentID string) (*AgentWorkflowBinding, error) {
	var binding AgentWorkflowBinding
	if err := s.db.WithContext(ctx).
		Where("agent_id = ? AND is_default = ?", agentID, true).
		First(&binding).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("no default workflow for agent: %s", agentID)
		}
		return nil, err
	}
	return &binding, nil
}

// UpdateMemoryBinding updates memory binding for an agent
func (s *Service) UpdateMemoryBinding(ctx context.Context, agentID string, binding MemoryBinding) (*AgentConfig, error) {
	config, err := s.Get(ctx, agentID)
	if err != nil {
		return nil, err
	}

	config.Memory = binding
	config.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(config).Error; err != nil {
		return nil, fmt.Errorf("failed to update memory binding: %w", err)
	}

	return config, nil
}

// UpdateWorkflowBinding updates workflow binding for an agent
func (s *Service) UpdateWorkflowBinding(ctx context.Context, agentID string, binding WorkflowBinding) (*AgentConfig, error) {
	config, err := s.Get(ctx, agentID)
	if err != nil {
		return nil, err
	}

	config.Workflow = binding
	config.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(config).Error; err != nil {
		return nil, fmt.Errorf("failed to update workflow binding: %w", err)
	}

	return config, nil
}

// UpdateSkills updates skill bindings for an agent
func (s *Service) UpdateSkills(ctx context.Context, agentID string, skills []SkillBinding) (*AgentConfig, error) {
	config, err := s.Get(ctx, agentID)
	if err != nil {
		return nil, err
	}

	config.Skills = skills
	config.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(config).Error; err != nil {
		return nil, fmt.Errorf("failed to update skills: %w", err)
	}

	return config, nil
}

// UpdateMCPServers updates MCP server bindings for an agent
func (s *Service) UpdateMCPServers(ctx context.Context, agentID string, servers []string) (*AgentConfig, error) {
	config, err := s.Get(ctx, agentID)
	if err != nil {
		return nil, err
	}

	config.MCPServers = servers
	config.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(config).Error; err != nil {
		return nil, fmt.Errorf("failed to update MCP servers: %w", err)
	}

	return config, nil
}

// UpdateStatus updates agent status
func (s *Service) UpdateStatus(ctx context.Context, agentID string, status AgentStatus) (*AgentConfig, error) {
	return s.Update(ctx, agentID, map[string]interface{}{
		"status": status,
	})
}
