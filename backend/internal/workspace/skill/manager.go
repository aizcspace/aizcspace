// Package skill provides skill management for workspace
package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/agent/subagent"
	"gaas-platform/backend/internal/workspace/repository"
	"gaas-platform/backend/internal/workspace/types"
)

// Manager provides skill management functionality
type Manager struct {
	skillRepo       repository.SkillRepository
	subAgentManager *subagent.Manager
}

// NewManager creates a new skill manager
func NewManager(skillRepo repository.SkillRepository) *Manager {
	return NewManagerWithSubAgents(skillRepo, nil)
}

// NewManagerWithSubAgents creates a new skill manager with sub-agent support
func NewManagerWithSubAgents(skillRepo repository.SkillRepository, subAgentManager *subagent.Manager) *Manager {
	return &Manager{
		skillRepo:       skillRepo,
		subAgentManager: subAgentManager,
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

// ExecuteSkill executes a skill using the sub-agent system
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

	// Execute via sub-agent system if available
	if m.subAgentManager != nil {
		result, err := m.executeViaSubAgent(ctx, skill, req.Parameters)
		duration := time.Since(startTime).Milliseconds()
		if err != nil {
			return &ExecuteSkillResponse{
				Result:    nil,
				Error:     err.Error(),
				Duration:  duration,
				Timestamp: time.Now(),
			}, nil
		}
		return &ExecuteSkillResponse{
			Result:    result,
			Duration:  duration,
			Timestamp: time.Now(),
		}, nil
	}

	// Fallback: return skill metadata as result when no execution engine is available
	duration := time.Since(startTime).Milliseconds()
	return &ExecuteSkillResponse{
		Result: map[string]interface{}{
			"skill_name": skill.Name,
			"entry_point": skill.EntryPoint,
			"language":    skill.Language,
			"parameters":  req.Parameters,
			"note":        "Sub-agent engine not configured; execution simulated",
		},
		Duration:  duration,
		Timestamp: time.Now(),
	}, nil
}

// executeViaSubAgent routes skill execution to the appropriate sub-agent
func (m *Manager) executeViaSubAgent(ctx context.Context, skill *types.Skill, parameters map[string]interface{}) (interface{}, error) {
	// Map skill name to sub-agent type
	agentType := mapSkillToSubAgentType(skill.Name)

	// Build task description from skill entry point and parameters
	description := fmt.Sprintf("Execute skill '%s' (%s) with entry point %s",
		skill.Name, skill.Language, skill.EntryPoint)

	input := make(map[string]interface{})
	for k, v := range parameters {
		input[k] = v
	}
	input["skill_name"] = skill.Name
	input["entry_point"] = skill.EntryPoint
	input["language"] = skill.Language

	task := subagent.NewTask(agentType, description, input).
		WithTimeout(time.Duration(skill.Config.Timeout) * time.Second)

	result, err := m.subAgentManager.Execute(ctx, task)
	if err != nil {
		return nil, err
	}

	if !result.IsSuccess() {
		return nil, fmt.Errorf("sub-agent execution failed: %s", result.Error)
	}

	// Try to parse output as JSON, otherwise return as string
	var parsed interface{}
	if err := json.Unmarshal([]byte(result.Output), &parsed); err != nil {
		parsed = result.Output
	}

	return map[string]interface{}{
		"output":    parsed,
		"data":      result.Data,
		"artifacts": result.Artifacts,
		"duration":  result.Duration.Milliseconds(),
	}, nil
}

// mapSkillToSubAgentType maps a skill name to a sub-agent type
func mapSkillToSubAgentType(skillName string) string {
	switch skillName {
	case "code_analysis":
		return subagent.SubAgentTypeAnalysis
	case "code_generation":
		return subagent.SubAgentTypeCode
	case "documentation":
		return subagent.SubAgentTypeDoc
	case "refactoring":
		return subagent.SubAgentTypeCode
	case "testing":
		return subagent.SubAgentTypeTest
	default:
		// For custom skills, default to code agent
		return subagent.SubAgentTypeCode
	}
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
