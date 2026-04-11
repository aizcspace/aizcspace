// Package service provides MCP business logic
package service

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"gaas-platform/backend/internal/hub/repository"
	"gaas-platform/backend/internal/hub/types"

	"github.com/google/uuid"
)

// MCPService provides MCP server business logic
type MCPService struct {
	repo repository.IMCPRepository
}

// NewMCPService creates a new MCP service
func NewMCPService(repo repository.IMCPRepository) *MCPService {
	return &MCPService{repo: repo}
}

// Register registers a new MCP server
func (s *MCPService) Register(ctx context.Context, req *types.MCPRegisterRequest, userID string) (*types.MCPConfig, error) {
	// Validate endpoint
	if req.Endpoint == "" {
		return nil, fmt.Errorf("endpoint is required")
	}

	mcp := &types.MCPConfig{
		ID:           uuid.New().String(),
		UserID:       userID,
		WorkbenchID:  req.WorkbenchID,
		Name:         req.Name,
		Type:         req.Type,
		Endpoint:     req.Endpoint,
		AuthConfig:   req.AuthConfig,
		Capabilities: req.Capabilities,
		Status:       types.MCPStatusInactive,
		HealthStatus: types.JSONB{"last_check": nil, "status": "unknown"},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, mcp); err != nil {
		return nil, fmt.Errorf("failed to register MCP: %w", err)
	}

	return mcp, nil
}

// Get retrieves an MCP config by ID
func (s *MCPService) Get(ctx context.Context, id string, userID string) (*types.MCPConfig, error) {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	return mcp, nil
}

// List lists MCP configs for a user
func (s *MCPService) List(ctx context.Context, userID string, workbenchID string) ([]*types.MCPConfig, error) {
	return s.repo.List(ctx, userID, workbenchID)
}

// ListByType lists MCP configs by type
func (s *MCPService) ListByType(ctx context.Context, mcpType string) ([]*types.MCPConfig, error) {
	return s.repo.ListByType(ctx, mcpType)
}

// ListActive lists all active MCP configs
func (s *MCPService) ListActive(ctx context.Context) ([]*types.MCPConfig, error) {
	return s.repo.ListActive(ctx)
}

// Update updates an MCP config
func (s *MCPService) Update(ctx context.Context, id string, req *types.MCPUpdateRequest, userID string) (*types.MCPConfig, error) {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Update fields
	if req.Name != "" {
		mcp.Name = req.Name
	}
	if req.Endpoint != "" {
		mcp.Endpoint = req.Endpoint
	}
	if req.Type != "" {
		mcp.Type = req.Type
	}
	if req.AuthConfig != nil {
		mcp.AuthConfig = req.AuthConfig
	}
	if req.Capabilities != nil {
		mcp.Capabilities = req.Capabilities
	}

	mcp.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, mcp); err != nil {
		return nil, fmt.Errorf("failed to update MCP: %w", err)
	}

	return mcp, nil
}

// Delete deletes an MCP config
func (s *MCPService) Delete(ctx context.Context, id string, userID string) error {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	return s.repo.Delete(ctx, id)
}

// TestConnection tests the connection to an MCP server
func (s *MCPService) TestConnection(ctx context.Context, id string, userID string) (*types.MCPTestResult, error) {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Perform health check
	result := s.performHealthCheck(ctx, mcp)

	// Update health status
	healthStatus := types.JSONB{
		"last_check":   time.Now(),
		"status":       map[bool]string{true: "healthy", false: "unhealthy"}[result.Success],
		"response_time": result.ResponseTime,
		"message":      result.Message,
	}
	s.repo.UpdateHealthStatus(ctx, id, healthStatus)

	// Create health check record
	check := &types.MCPHealthCheck{
		ID:           uuid.New().String(),
		MCPID:        id,
		Status:       map[bool]string{true: "success", false: "failed"}[result.Success],
		ResponseTime: result.ResponseTime,
		Message:      result.Message,
		CreatedAt:    time.Now(),
	}
	s.repo.CreateHealthCheck(ctx, check)

	return result, nil
}

// Activate activates an MCP server
func (s *MCPService) Activate(ctx context.Context, id string, userID string) error {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	// Test connection before activating
	result := s.performHealthCheck(ctx, mcp)
	if !result.Success {
		return fmt.Errorf("cannot activate MCP: connection test failed - %s", result.Message)
	}

	return s.repo.UpdateStatus(ctx, id, types.MCPStatusActive)
}

// Deactivate deactivates an MCP server
func (s *MCPService) Deactivate(ctx context.Context, id string, userID string) error {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	return s.repo.UpdateStatus(ctx, id, types.MCPStatusInactive)
}

// GetCapabilities retrieves MCP capabilities
func (s *MCPService) GetCapabilities(ctx context.Context, id string, userID string) ([]string, error) {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	return mcp.Capabilities, nil
}

// UpdateCapabilities updates MCP capabilities
func (s *MCPService) UpdateCapabilities(ctx context.Context, id string, capabilities []string, userID string) error {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	mcp.Capabilities = capabilities
	mcp.UpdatedAt = time.Now()

	return s.repo.Update(ctx, mcp)
}

// GetHealthHistory gets health check history
func (s *MCPService) GetHealthHistory(ctx context.Context, id string, userID string, limit int) ([]*types.MCPHealthCheck, error) {
	mcp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("MCP not found: %w", err)
	}

	// Check permission
	if mcp.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	return s.repo.ListHealthChecks(ctx, id, limit)
}

// GetStats gets MCP statistics
func (s *MCPService) GetStats(ctx context.Context, userID string) (*types.MCPStats, error) {
	mcps, err := s.repo.List(ctx, userID, "")
	if err != nil {
		return nil, err
	}

	stats := &types.MCPStats{
		Total:     len(mcps),
		ByStatus:  make(map[string]int),
		ByType:    make(map[string]int),
	}

	for _, mcp := range mcps {
		stats.ByStatus[mcp.Status]++
		stats.ByType[mcp.Type]++
		if mcp.Status == types.MCPStatusActive {
			stats.Active++
		}
	}

	return stats, nil
}

// performHealthCheck performs a health check on an MCP server
func (s *MCPService) performHealthCheck(ctx context.Context, mcp *types.MCPConfig) *types.MCPTestResult {
	start := time.Now()
	result := &types.MCPTestResult{
		Success: false,
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Try to connect to MCP endpoint
	req, err := http.NewRequestWithContext(ctx, "GET", mcp.Endpoint, nil)
	if err != nil {
		result.Message = fmt.Sprintf("failed to create request: %v", err)
		return result
	}

	// Add auth header if configured
	if mcp.AuthConfig != nil {
		if token, ok := mcp.AuthConfig["token"].(string); ok && token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if apiKey, ok := mcp.AuthConfig["api_key"].(string); ok && apiKey != "" {
			req.Header.Set("X-API-Key", apiKey)
		}
	}

	resp, err := client.Do(req)
	result.ResponseTime = time.Since(start).Milliseconds()

	if err != nil {
		result.Message = fmt.Sprintf("connection failed: %v", err)
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		result.Success = true
		result.Message = "connection successful"
	} else {
		result.Message = fmt.Sprintf("unexpected status code: %d", resp.StatusCode)
	}

	return result
}

// AutoMigrate runs database migration
func (s *MCPService) AutoMigrate() error {
	return s.repo.AutoMigrate()
}
