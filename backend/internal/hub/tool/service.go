// Package tool provides Hub tool marketplace service
package tool

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Service provides tool marketplace business logic
type Service struct {
	repo        *Repository
	executor    *ExecutionService
	hubBaseURL  string
}

// NewService creates a new tool service
func NewService(repo *Repository, executor *ExecutionService, hubBaseURL string) *Service {
	return &Service{
		repo:       repo,
		executor:   executor,
		hubBaseURL: hubBaseURL,
	}
}

// CreateTool creates a new tool
func (s *Service) CreateTool(ctx context.Context, req *ToolCreateRequest, ownerID string) (*Tool, error) {
	// Check if tool with same name exists (for same workbench)
	existing, _ := s.repo.GetByName(ctx, req.Name, req.Workbench)
	if existing != nil {
		return nil, fmt.Errorf("tool with name '%s' already exists", req.Name)
	}

	tool := &Tool{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Version:     req.Version,
		Category:    req.Category,
		Visibility:  req.Visibility,
		OwnerID:     ownerID,
		Workbench:   req.Workbench,
		WorkspaceID: req.WorkspaceID,

		RequiredPermission: ToolPermissionExecute,
		ConfigSchema:       req.ConfigSchema,
		InputSchema:        req.InputSchema,
		OutputSchema:       req.OutputSchema,

		MCPServerID: req.MCPServerID,
		MCPToolName: req.MCPToolName,

		Timeout:    req.Timeout,
		MaxRetries: req.MaxRetries,
		Tags:       req.Tags,

		IsActive:  true,
		IsDeleted: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, tool); err != nil {
		return nil, fmt.Errorf("failed to create tool: %w", err)
	}

	return tool, nil
}

// GetTool retrieves a tool by ID with permission check
func (s *Service) GetTool(ctx context.Context, toolID string, userID string) (*Tool, error) {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return nil, fmt.Errorf("tool not found: %w", err)
	}

	// Check permission
	if !s.hasPermission(tool, userID, "", "") {
		return nil, fmt.Errorf("permission denied")
	}

	return tool, nil
}

// UpdateTool updates a tool
func (s *Service) UpdateTool(ctx context.Context, toolID string, req *ToolUpdateRequest, userID string) (*Tool, error) {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return nil, fmt.Errorf("tool not found: %w", err)
	}

	// Check ownership or admin permission
	if tool.OwnerID != userID {
		return nil, fmt.Errorf("only owner can update tool")
	}

	// Update fields
	if req.Name != nil {
		tool.Name = *req.Name
	}
	if req.Description != nil {
		tool.Description = *req.Description
	}
	if req.Version != nil {
		tool.Version = *req.Version
	}
	if req.Category != nil {
		tool.Category = *req.Category
	}
	if req.Visibility != nil {
		tool.Visibility = *req.Visibility
	}
	if req.ConfigSchema != nil {
		tool.ConfigSchema = req.ConfigSchema
	}
	if req.InputSchema != nil {
		tool.InputSchema = req.InputSchema
	}
	if req.OutputSchema != nil {
		tool.OutputSchema = req.OutputSchema
	}
	if req.Timeout != nil {
		tool.Timeout = *req.Timeout
	}
	if req.MaxRetries != nil {
		tool.MaxRetries = *req.MaxRetries
	}
	if req.Tags != nil {
		tool.Tags = req.Tags
	}
	if req.IsActive != nil {
		tool.IsActive = *req.IsActive
	}

	tool.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, tool); err != nil {
		return nil, fmt.Errorf("failed to update tool: %w", err)
	}

	return tool, nil
}

// DeleteTool deletes a tool
func (s *Service) DeleteTool(ctx context.Context, toolID string, userID string) error {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return fmt.Errorf("tool not found: %w", err)
	}

	// Check ownership or admin permission
	if tool.OwnerID != userID {
		return fmt.Errorf("only owner can delete tool")
	}

	return s.repo.Delete(ctx, toolID)
}

// ListTools lists tools with filters and permission check
func (s *Service) ListTools(ctx context.Context, req *ToolListRequest) (*ToolListResponse, error) {
	tools, total, err := s.repo.List(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list tools: %w", err)
	}

	// Filter by permission
	var filtered []Tool
	for _, tool := range tools {
		if s.hasPermission(&tool, req.UserID, req.WorkspaceID, req.Workbench) {
			filtered = append(filtered, tool)
		}
	}

	return &ToolListResponse{
		Total: total,
		Page:  req.Page,
		Items: filtered,
	}, nil
}

// SearchTools searches tools by keyword
func (s *Service) SearchTools(ctx context.Context, keyword string, userID string, limit int) ([]Tool, error) {
	tools, err := s.repo.Search(ctx, keyword, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search tools: %w", err)
	}

	// Filter by permission
	var filtered []Tool
	for _, tool := range tools {
		if s.hasPermission(&tool, userID, "", "") {
			filtered = append(filtered, tool)
		}
	}

	return filtered, nil
}

// GetWorkbenchTools gets tools available for a workbench
func (s *Service) GetWorkbenchTools(ctx context.Context, workbench string, userID string, workspaceID string) ([]Tool, error) {
	tools, err := s.repo.ListByWorkbench(ctx, workbench, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list workbench tools: %w", err)
	}

	return tools, nil
}

// GetPopularTools gets popular tools
func (s *Service) GetPopularTools(ctx context.Context, workbench string, limit int) ([]Tool, error) {
	return s.repo.GetPopularTools(ctx, workbench, limit)
}

// GetCategories gets tool categories
func (s *Service) GetCategories(ctx context.Context) ([]ToolCategoryInfo, error) {
	return s.repo.GetCategories(ctx)
}

// ExecuteTool executes a tool
func (s *Service) ExecuteTool(ctx context.Context, req *ToolExecuteRequest, userID string) (*ToolExecuteResponse, error) {
	// Get tool
	tool, err := s.repo.GetByID(ctx, req.ToolID)
	if err != nil {
		return nil, fmt.Errorf("tool not found: %w", err)
	}

	// Check permission
	if !s.hasPermission(tool, userID, req.WorkspaceID, req.Workbench) {
		return nil, fmt.Errorf("permission denied")
	}

	// Check required permission level
	if tool.RequiredPermission == ToolPermissionAdmin || tool.RequiredPermission == ToolPermissionManage {
		return nil, fmt.Errorf("tool requires higher permission level")
	}

	// Execute
	result, _ := s.executor.Execute(ctx, tool, req.Params, userID, req.WorkspaceID, req.Workbench)
	if err != nil {
		return nil, err
	}

	// Update usage stats asynchronously
	go func() {
		bgCtx := context.Background()
		s.repo.IncrementUsage(bgCtx, tool.ID)
	}()

	return result, nil
}

// ExecuteToolAsync executes a tool asynchronously
func (s *Service) ExecuteToolAsync(ctx context.Context, req *ToolExecuteRequest, userID string) (string, error) {
	// Get tool
	tool, err := s.repo.GetByID(ctx, req.ToolID)
	if err != nil {
		return "", fmt.Errorf("tool not found: %w", err)
	}

	// Check permission
	if !s.hasPermission(tool, userID, req.WorkspaceID, req.Workbench) {
		return "", fmt.Errorf("permission denied")
	}

	// Create execution record
	executionID := uuid.New().String()
	execution := &ToolExecution{
		ID:          executionID,
		ToolID:      tool.ID,
		UserID:      userID,
		WorkspaceID: req.WorkspaceID,
		Workbench:   req.Workbench,
		InputParams: req.Params,
		Status:      ExecutionStatusPending,
		StartedAt:   time.Now(),
	}

	if err := s.repo.CreateExecution(ctx, execution); err != nil {
		return "", fmt.Errorf("failed to create execution record: %w", err)
	}

	// Execute asynchronously
	go func() {
		bgCtx := context.Background()
		result, _ := s.executor.Execute(bgCtx, tool, req.Params, userID, req.WorkspaceID, req.Workbench)

		// Update execution record
		execution.Status = result.Status
		execution.OutputResult = result.Result
		execution.ErrorMessage = result.Error
		execution.DurationMs = result.DurationMs
		execution.CompletedAt = func() *time.Time { t := time.Now(); return &t }()

		s.repo.UpdateExecution(bgCtx, execution)

		// Update tool stats
		s.repo.UpdateStats(bgCtx, tool.ID, result.Status == ExecutionStatusSuccess, result.DurationMs)
	}()

	return executionID, nil
}

// GetExecutionStatus gets execution status
func (s *Service) GetExecutionStatus(ctx context.Context, executionID string, userID string) (*ToolExecution, error) {
	execution, err := s.repo.GetExecution(ctx, executionID)
	if err != nil {
		return nil, fmt.Errorf("execution not found: %w", err)
	}

	// Check ownership
	if execution.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	return execution, nil
}

// GrantPermission grants permission to a user
func (s *Service) GrantPermission(ctx context.Context, toolID string, targetUserID string, permission ToolPermission, ownerID string) error {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return fmt.Errorf("tool not found: %w", err)
	}

	// Only owner or admin can grant permission
	if tool.OwnerID != ownerID {
		return fmt.Errorf("only owner can grant permission")
	}

	tool.AllowedUsers = appendUnique(tool.AllowedUsers, targetUserID)
	return s.repo.Update(ctx, tool)
}

// RevokePermission revokes permission from a user
func (s *Service) RevokePermission(ctx context.Context, toolID string, targetUserID string, ownerID string) error {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return fmt.Errorf("tool not found: %w", err)
	}

	// Only owner or admin can revoke permission
	if tool.OwnerID != ownerID {
		return fmt.Errorf("only owner can revoke permission")
	}

	tool.AllowedUsers = removeFromSlice(tool.AllowedUsers, targetUserID)
	return s.repo.Update(ctx, tool)
}

// GetToolStats gets tool statistics
func (s *Service) GetToolStats(ctx context.Context, toolID string, userID string, days int) (*ToolStats, error) {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return nil, fmt.Errorf("tool not found: %w", err)
	}

	// Check permission
	if !s.hasPermission(tool, userID, "", "") {
		return nil, fmt.Errorf("permission denied")
	}

	return s.repo.GetExecutionStats(ctx, toolID, days)
}

// PublishTool publishes a tool to marketplace
func (s *Service) PublishTool(ctx context.Context, toolID string, ownerID string) error {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return fmt.Errorf("tool not found: %w", err)
	}

	if tool.OwnerID != ownerID {
		return fmt.Errorf("only owner can publish tool")
	}

	// Change visibility to global
	tool.Visibility = ToolVisibilityGlobal
	tool.UpdatedAt = time.Now()

	return s.repo.Update(ctx, tool)
}

// UnpublishTool unpublishes a tool from marketplace
func (s *Service) UnpublishTool(ctx context.Context, toolID string, ownerID string) error {
	tool, err := s.repo.GetByID(ctx, toolID)
	if err != nil {
		return fmt.Errorf("tool not found: %w", err)
	}

	if tool.OwnerID != ownerID {
		return fmt.Errorf("only owner can unpublish tool")
	}

	// Change visibility to private
	tool.Visibility = ToolVisibilityPrivate
	tool.UpdatedAt = time.Now()

	return s.repo.Update(ctx, tool)
}

// hasPermission checks if user has permission to use tool
func (s *Service) hasPermission(tool *Tool, userID string, workspaceID string, workbench string) bool {
	// Owner always has permission
	if tool.OwnerID == userID {
		return true
	}

	// Check visibility
	switch tool.Visibility {
	case ToolVisibilityGlobal:
		return true
	case ToolVisibilityWorkbench:
		return workbench == tool.Workbench || workbench == ""
	case ToolVisibilityWorkspace:
		return workspaceID == tool.WorkspaceID
	case ToolVisibilityPrivate:
		// Check if user is in allowed list
		for _, u := range tool.AllowedUsers {
			if u == userID {
				return true
			}
		}
		return false
	}

	return false
}

// Helper functions
func appendUnique(slice []string, item string) []string {
	for _, s := range slice {
		if s == item {
			return slice
		}
	}
	return append(slice, item)
}

func removeFromSlice(slice []string, item string) []string {
	var result []string
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}
