// Package skill provides skill management for workspace
package skill

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/types"
)

// Manager provides skill management functionality
type Manager struct {
	skillRepo repository.SkillRepository
}

// NewManager creates a new skill manager
func NewManager(skillRepo repository.SkillRepository) *Manager {
	return &Manager{
		skillRepo: skillRepo,
	}
}

// CreateSkillRequest contains skill creation parameters
type CreateSkillRequest struct {
	WorkspaceID string              `json:"workspace_id" binding:"required"`
	Name        string              `json:"name" binding:"required,max=128"`
	Description string              `json:"description" binding:"max=512"`
	Type        types.SkillType     `json:"type" binding:"required"`
	EntryPoint  string              `json:"entry_point" binding:"required,max=256"`
	Language    string              `json:"language" binding:"required,max=32"`
	Config      types.SkillConfig   `json:"config"`
}

// CreateSkill creates a new skill
func (m *Manager) CreateSkill(ctx context.Context, req *CreateSkillRequest) (*types.Skill, error) {
	// Apply defaults
	if req.Config.Timeout == 0 {
		req.Config.Timeout = 30
	}
	if req.Config.MaxRetries == 0 {
		req.Config.MaxRetries = 3
	}

	skill := &types.Skill{
		ID:          generateID("skill"),
		WorkspaceID: req.WorkspaceID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		EntryPoint:  req.EntryPoint,
		Language:    req.Language,
		Config:      req.Config,
		Enabled:     true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := m.skillRepo.Create(ctx, skill); err != nil {
		return nil, fmt.Errorf("failed to create skill: %w", err)
	}

	return skill, nil
}

// GetSkill retrieves a skill by ID
func (m *Manager) GetSkill(ctx context.Context, id string) (*types.Skill, error) {
	skill, err := m.skillRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get skill: %w", err)
	}
	if skill == nil {
		return nil, fmt.Errorf("skill not found")
	}
	return skill, nil
}

// GetSkills retrieves all skills for a workspace
func (m *Manager) GetSkills(ctx context.Context, workspaceID string) ([]types.Skill, error) {
	return m.skillRepo.GetByWorkspace(ctx, workspaceID)
}

// UpdateSkillRequest contains skill update parameters
type UpdateSkillRequest struct {
	Name        *string            `json:"name,omitempty"`
	Description *string            `json:"description,omitempty"`
	EntryPoint  *string            `json:"entry_point,omitempty"`
	Language    *string            `json:"language,omitempty"`
	Config      *types.SkillConfig `json:"config,omitempty"`
	Enabled     *bool              `json:"enabled,omitempty"`
}

// UpdateSkill updates a skill
func (m *Manager) UpdateSkill(ctx context.Context, id string, req *UpdateSkillRequest) (*types.Skill, error) {
	skill, err := m.skillRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get skill: %w", err)
	}
	if skill == nil {
		return nil, fmt.Errorf("skill not found")
	}

	if req.Name != nil {
		skill.Name = *req.Name
	}
	if req.Description != nil {
		skill.Description = *req.Description
	}
	if req.EntryPoint != nil {
		skill.EntryPoint = *req.EntryPoint
	}
	if req.Language != nil {
		skill.Language = *req.Language
	}
	if req.Config != nil {
		skill.Config = *req.Config
	}
	if req.Enabled != nil {
		skill.Enabled = *req.Enabled
	}

	skill.UpdatedAt = time.Now()

	if err := m.skillRepo.Update(ctx, skill); err != nil {
		return nil, fmt.Errorf("failed to update skill: %w", err)
	}

	return skill, nil
}

// DeleteSkill deletes a skill
func (m *Manager) DeleteSkill(ctx context.Context, id string) error {
	return m.skillRepo.Delete(ctx, id)
}

// ExecuteSkillRequest contains skill execution parameters
type ExecuteSkillRequest struct {
	SkillID    string                 `json:"skill_id" binding:"required"`
	Parameters map[string]interface{} `json:"parameters"`
}

// ExecuteSkillResponse represents skill execution response
type ExecuteSkillResponse struct {
	Result    interface{} `json:"result"`
	Error     string      `json:"error,omitempty"`
	Duration  int64       `json:"duration_ms"`
	Timestamp time.Time   `json:"timestamp"`
}

// ExecuteSkill executes a skill (placeholder - would integrate with actual execution engine)
func (m *Manager) ExecuteSkill(ctx context.Context, req *ExecuteSkillRequest) (*ExecuteSkillResponse, error) {
	startTime := time.Now()

	skill, err := m.skillRepo.GetByID(ctx, req.SkillID)
	if err != nil {
		return nil, fmt.Errorf("failed to get skill: %w", err)
	}
	if skill == nil {
		return nil, fmt.Errorf("skill not found")
	}
	if !skill.Enabled {
		return nil, fmt.Errorf("skill is disabled")
	}

	// Update last used
	if err := m.skillRepo.UpdateLastUsed(ctx, req.SkillID); err != nil {
		// Log but don't fail
		fmt.Printf("failed to update last used: %v\n", err)
	}

	// This is a placeholder implementation
	// In a real implementation, this would:
	// 1. Load the skill code from the entry point
	// 2. Execute it with the provided parameters
	// 3. Handle timeouts and retries
	// 4. Return the result

	duration := time.Since(startTime).Milliseconds()

	return &ExecuteSkillResponse{
		Result:    fmt.Sprintf("Skill %s executed (placeholder)", skill.Name),
		Duration:  duration,
		Timestamp: time.Now(),
	}, nil
}

// GetBuiltinSkills returns a list of built-in skills available for all workspaces
func (m *Manager) GetBuiltinSkills() []SkillTemplate {
	return []SkillTemplate{
		{
			Name:        "code_analysis",
			Description: "Analyze code for issues and improvements",
			Type:        types.SkillTypeBuiltin,
			Language:    "python",
			EntryPoint:  "builtin.code_analysis",
		},
		{
			Name:        "code_generation",
			Description: "Generate code based on requirements",
			Type:        types.SkillTypeBuiltin,
			Language:    "python",
			EntryPoint:  "builtin.code_generation",
		},
		{
			Name:        "documentation",
			Description: "Generate documentation from code",
			Type:        types.SkillTypeBuiltin,
			Language:    "python",
			EntryPoint:  "builtin.documentation",
		},
		{
			Name:        "refactoring",
			Description: "Refactor code to improve quality",
			Type:        types.SkillTypeBuiltin,
			Language:    "python",
			EntryPoint:  "builtin.refactoring",
		},
		{
			Name:        "testing",
			Description: "Generate and run tests",
			Type:        types.SkillTypeBuiltin,
			Language:    "python",
			EntryPoint:  "builtin.testing",
		},
	}
}

// SkillTemplate represents a skill template
type SkillTemplate struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        types.SkillType `json:"type"`
	Language    string          `json:"language"`
	EntryPoint  string          `json:"entry_point"`
}

// InstallBuiltinSkill installs a built-in skill to a workspace
func (m *Manager) InstallBuiltinSkill(ctx context.Context, workspaceID string, templateName string) (*types.Skill, error) {
	templates := m.GetBuiltinSkills()
	var selectedTemplate *SkillTemplate
	for _, t := range templates {
		if t.Name == templateName {
			selectedTemplate = &t
			break
		}
	}

	if selectedTemplate == nil {
		return nil, fmt.Errorf("builtin skill template not found: %s", templateName)
	}

	skill := &types.Skill{
		ID:          generateID("skill"),
		WorkspaceID: workspaceID,
		Name:        selectedTemplate.Name,
		Description: selectedTemplate.Description,
		Type:        selectedTemplate.Type,
		EntryPoint:  selectedTemplate.EntryPoint,
		Language:    selectedTemplate.Language,
		Config: types.SkillConfig{
			Timeout:    30,
			MaxRetries: 3,
		},
		Enabled:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := m.skillRepo.Create(ctx, skill); err != nil {
		return nil, fmt.Errorf("failed to install skill: %w", err)
	}

	return skill, nil
}

// generateID generates a unique ID with prefix
func generateID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}
