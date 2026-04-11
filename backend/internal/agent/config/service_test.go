// Package config provides tests for agent configuration service
package config

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type AgentConfigServiceTestSuite struct {
	suite.Suite
	db      *gorm.DB
	service *Service
	ctx     context.Context
}

func (s *AgentConfigServiceTestSuite) SetupSuite() {
	var err error
	s.db, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	s.Require().NoError(err)

	s.service = NewService(s.db)
	s.ctx = context.Background()

	// Run migration
	err = s.service.AutoMigrate()
	s.Require().NoError(err)
}

func (s *AgentConfigServiceTestSuite) TearDownSuite() {
	sqlDB, err := s.db.DB()
	if err == nil {
		sqlDB.Close()
	}
}

func (s *AgentConfigServiceTestSuite) SetupTest() {
	// Clean up before each test - use DELETE with ORDER BY to avoid foreign key issues
	s.db.Exec("DELETE FROM agent_workflow_bindings")
	s.db.Exec("DELETE FROM agent_configs WHERE 1=1")
}

func TestAgentConfigServiceSuite(t *testing.T) {
	suite.Run(t, new(AgentConfigServiceTestSuite))
}

func (s *AgentConfigServiceTestSuite) TestCreateAgent() {
	config := NewAgentConfig("user-123", "Test Agent")
	config.Description = "Test Description"
	config.Model.Provider = "openai"
	config.Model.Name = "gpt-4"
	config.Memory.Source = "financial"
	config.Memory.SourceID = "ws-financial-001"
	config.Workflow.Default = "wf-strategy-v1"

	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)
	s.NotNil(created)
	s.NotEmpty(created.ID)
	s.Equal("user-123", created.UserID)
	s.Equal("Test Agent", created.Name)
	s.Equal(AgentStatusActive, created.Status)
}

func (s *AgentConfigServiceTestSuite) TestGetAgent() {
	// Create agent first
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Get agent
	retrieved, err := s.service.Get(s.ctx, created.ID)
	s.NoError(err)
	s.NotNil(retrieved)
	s.Equal(created.ID, retrieved.ID)
	s.Equal("Test Agent", retrieved.Name)
}

func (s *AgentConfigServiceTestSuite) TestGetAgentNotFound() {
	_, err := s.service.Get(s.ctx, "non-existent-id")
	s.Error(err)
	s.Contains(err.Error(), "not found")
}

func (s *AgentConfigServiceTestSuite) TestGetByUser() {
	// Create multiple agents for the same user
	for i := 0; i < 3; i++ {
		config := NewAgentConfig("user-123", "Test Agent")
		config.Name = "Test Agent"
		_, err := s.service.Create(s.ctx, config)
		s.NoError(err)
	}

	// Create agent for different user
	config := NewAgentConfig("user-456", "Other Agent")
	_, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Get agents for user-123
	configs, err := s.service.GetByUser(s.ctx, "user-123")
	s.NoError(err)
	s.Len(configs, 3)
}

func (s *AgentConfigServiceTestSuite) TestUpdateAgent() {
	// Create agent
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Update agent
	updates := map[string]interface{}{
		"name":        "Updated Agent",
		"description": "Updated Description",
	}

	updated, err := s.service.Update(s.ctx, created.ID, updates)
	s.NoError(err)
	s.Equal("Updated Agent", updated.Name)
	s.Equal("Updated Description", updated.Description)
}

func (s *AgentConfigServiceTestSuite) TestDeleteAgent() {
	// Create agent
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Delete agent
	err = s.service.Delete(s.ctx, created.ID)
	s.NoError(err)

	// Verify deletion
	_, err = s.service.Get(s.ctx, created.ID)
	s.Error(err)
}

func (s *AgentConfigServiceTestSuite) TestBindWorkflow() {
	// Create agent
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Bind workflow
	triggerConfig := TriggerConfig{
		Enabled:  true,
		Type:     "event",
		Events:   []string{"market_data_update"},
	}

	binding, err := s.service.BindWorkflow(s.ctx, created.ID, "wf-123", true, triggerConfig)
	s.NoError(err)
	s.NotNil(binding)
	s.Equal(created.ID, binding.AgentID)
	s.Equal("wf-123", binding.WorkflowID)
	s.True(binding.IsDefault)
	s.Equal(triggerConfig, binding.TriggerConfig)
}

func (s *AgentConfigServiceTestSuite) TestGetDefaultWorkflow() {
	// Create agent
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Bind workflow as default
	_, err = s.service.BindWorkflow(s.ctx, created.ID, "wf-123", true, TriggerConfig{})
	s.NoError(err)

	// Get default workflow
	defaultBinding, err := s.service.GetDefaultWorkflow(s.ctx, created.ID)
	s.NoError(err)
	s.NotNil(defaultBinding)
	s.Equal("wf-123", defaultBinding.WorkflowID)
	s.True(defaultBinding.IsDefault)
}

func (s *AgentConfigServiceTestSuite) TestUpdateMemoryBinding() {
	// Create agent
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Update memory binding
	memoryBinding := MemoryBinding{
		Source:        "financial",
		SourceID:      "ws-financial-002",
		SyncMode:      SyncModeBidirectional,
		Types:         []string{"context", "preference"},
		AutoExtract:   true,
		ExtractPrompt: "Extract trading preferences",
	}

	updated, err := s.service.UpdateMemoryBinding(s.ctx, created.ID, memoryBinding)
	s.NoError(err)
	s.Equal("financial", updated.Memory.Source)
	s.Equal("ws-financial-002", updated.Memory.SourceID)
	s.Equal(SyncModeBidirectional, updated.Memory.SyncMode)
}

func (s *AgentConfigServiceTestSuite) TestUpdateSkills() {
	// Create agent
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	// Update skills
	skills := []SkillBinding{
		{
			SkillID:  "skill-1",
			Name:     "Quant Analysis",
			Enabled:  true,
			Priority: 1,
		},
		{
			SkillID:  "skill-2",
			Name:     "Risk Management",
			Enabled:  true,
			Priority: 2,
		},
	}

	updated, err := s.service.UpdateSkills(s.ctx, created.ID, skills)
	s.NoError(err)
	s.Len(updated.Skills, 2)
	s.Equal("skill-1", updated.Skills[0].SkillID)
	s.Equal("skill-2", updated.Skills[1].SkillID)
}

func (s *AgentConfigServiceTestSuite) TestUpdateStatus() {
	// Create agent
	config := NewAgentConfig("user-123", "Test Agent")
	created, err := s.service.Create(s.ctx, config)
	s.NoError(err)

	s.Equal(AgentStatusActive, created.Status)

	// Update status
	updated, err := s.service.UpdateStatus(s.ctx, created.ID, AgentStatusInactive)
	s.NoError(err)
	s.Equal(AgentStatusInactive, updated.Status)
}

func TestNewAgentConfig(t *testing.T) {
	config := NewAgentConfig("user-123", "Test Agent")

	assert.NotEmpty(t, config.ID)
	assert.Equal(t, "user-123", config.UserID)
	assert.Equal(t, "Test Agent", config.Name)
	assert.Equal(t, AgentStatusActive, config.Status)
	assert.Equal(t, "openai", config.Model.Provider)
	assert.Equal(t, "gpt-4", config.Model.Name)
	assert.Equal(t, SyncModeBidirectional, config.Memory.SyncMode)
	assert.NotNil(t, config.Skills)
	assert.NotNil(t, config.MCPServers)
	assert.NotNil(t, config.Metadata)
}

func TestAgentStatusConstants(t *testing.T) {
	assert.Equal(t, AgentStatus("active"), AgentStatusActive)
	assert.Equal(t, AgentStatus("inactive"), AgentStatusInactive)
	assert.Equal(t, AgentStatus("error"), AgentStatusError)
}

func TestSyncModeConstants(t *testing.T) {
	assert.Equal(t, SyncMode("bidirectional"), SyncModeBidirectional)
	assert.Equal(t, SyncMode("oneway"), SyncModeOneway)
	assert.Equal(t, SyncMode("none"), SyncModeNone)
}
