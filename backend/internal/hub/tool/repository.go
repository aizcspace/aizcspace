// Package tool provides Hub tool marketplace repository
package tool

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Repository provides data access for tools
type Repository struct {
	db *gorm.DB
}

// NewRepository creates a new tool repository
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// AutoMigrate runs database migration
func (r *Repository) AutoMigrate() error {
	return r.db.AutoMigrate(&Tool{}, &ToolExecution{})
}

// Create creates a new tool
func (r *Repository) Create(ctx context.Context, tool *Tool) error {
	return r.db.WithContext(ctx).Create(tool).Error
}

// GetByID retrieves a tool by ID
func (r *Repository) GetByID(ctx context.Context, id string) (*Tool, error) {
	var tool Tool
	err := r.db.WithContext(ctx).
		Where("id = ? AND is_deleted = ?", id, false).
		First(&tool).Error
	return &tool, err
}

// GetByName retrieves a tool by name (and optional workbench)
func (r *Repository) GetByName(ctx context.Context, name string, workbench string) (*Tool, error) {
	var tool Tool
	query := r.db.WithContext(ctx).
		Where("name = ? AND is_deleted = ?", name, false)

	if workbench != "" {
		query = query.Where("workbench = ?", workbench)
	}

	err := query.First(&tool).Error
	return &tool, err
}

// Update updates a tool
func (r *Repository) Update(ctx context.Context, tool *Tool) error {
	tool.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(tool).Error
}

// Delete soft deletes a tool
func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&Tool{}).
		Where("id = ?", id).
		Update("is_deleted", true).Error
}

// HardDelete permanently deletes a tool
func (r *Repository) HardDelete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Tool{}).Error
}

// List lists tools with filters
func (r *Repository) List(ctx context.Context, req *ToolListRequest) ([]Tool, int64, error) {
	query := r.db.WithContext(ctx).
		Model(&Tool{}).
		Where("is_deleted = ? AND is_active = ?", false, true)

	// Apply filters
	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
	}
	if req.Visibility != "" {
		query = query.Where("visibility = ?", req.Visibility)
	}
	if req.Workbench != "" {
		query = query.Where("workbench = ? OR visibility = ?", req.Workbench, ToolVisibilityGlobal)
	}
	if req.WorkspaceID != "" {
		query = query.Where("workspace_id = ? OR visibility IN (?)",
			req.WorkspaceID, []ToolVisibility{ToolVisibilityGlobal, ToolVisibilityWorkbench})
	}
	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}
	if len(req.Tags) > 0 {
		// Filter by tags (JSONB contains)
		for _, tag := range req.Tags {
			query = query.Where("tags @> ?", fmt.Sprintf(`["%s"]`, tag))
		}
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Pagination
	offset := (req.Page - 1) * req.PageSize
	if offset < 0 {
		offset = 0
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	var tools []Tool
	err := query.
		Order("usage_count DESC, created_at DESC").
		Offset(offset).
		Limit(req.PageSize).
		Find(&tools).Error

	return tools, total, err
}

// ListByWorkbench lists tools for a specific workbench
func (r *Repository) ListByWorkbench(ctx context.Context, workbench string, userID string) ([]Tool, error) {
	var tools []Tool

	query := r.db.WithContext(ctx).
		Where("is_deleted = ? AND is_active = ?", false, true).
		Where("visibility = ? OR workbench = ? OR owner_id = ?",
			ToolVisibilityGlobal, workbench, userID)

	err := query.
		Order("category, name").
		Find(&tools).Error

	return tools, err
}

// ListByWorkspace lists tools for a specific workspace
func (r *Repository) ListByWorkspace(ctx context.Context, workspaceID string, workbench string) ([]Tool, error) {
	var tools []Tool

	query := r.db.WithContext(ctx).
		Where("is_deleted = ? AND is_active = ?", false, true).
		Where("(visibility = ?) OR (visibility = ? AND workbench = ?) OR (visibility = ? AND workspace_id = ?)",
			ToolVisibilityGlobal, ToolVisibilityWorkbench, workbench, ToolVisibilityWorkspace, workspaceID)

	err := query.
		Order("category, name").
		Find(&tools).Error

	return tools, err
}

// ListByOwner lists tools by owner
func (r *Repository) ListByOwner(ctx context.Context, ownerID string) ([]Tool, error) {
	var tools []Tool
	err := r.db.WithContext(ctx).
		Where("owner_id = ? AND is_deleted = ?", ownerID, false).
		Order("created_at DESC").
		Find(&tools).Error
	return tools, err
}

// Search searches tools by keyword
func (r *Repository) Search(ctx context.Context, keyword string, limit int) ([]Tool, error) {
	if limit <= 0 {
		limit = 20
	}

	var tools []Tool
	searchPattern := "%" + keyword + "%"

	err := r.db.WithContext(ctx).
		Where("is_deleted = ? AND is_active = ?", false, true).
		Where("name ILIKE ? OR description ILIKE ? OR ? = ANY(tags)",
			searchPattern, searchPattern, keyword).
		Order("usage_count DESC").
		Limit(limit).
		Find(&tools).Error

	return tools, err
}

// GetPopularTools gets popular tools
func (r *Repository) GetPopularTools(ctx context.Context, workbench string, limit int) ([]Tool, error) {
	if limit <= 0 {
		limit = 10
	}

	query := r.db.WithContext(ctx).
		Where("is_deleted = ? AND is_active = ?", false, true)

	if workbench != "" {
		query = query.Where("workbench = ? OR visibility = ?", workbench, ToolVisibilityGlobal)
	}

	var tools []Tool
	err := query.
		Order("usage_count DESC, success_rate DESC").
		Limit(limit).
		Find(&tools).Error

	return tools, err
}

// GetCategories gets tool categories with counts
func (r *Repository) GetCategories(ctx context.Context) ([]ToolCategoryInfo, error) {
	var results []struct {
		Category string
		Count    int64
	}

	err := r.db.WithContext(ctx).
		Model(&Tool{}).
		Select("category, COUNT(*) as count").
		Where("is_deleted = ? AND is_active = ?", false, true).
		Group("category").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	categories := []ToolCategoryInfo{
		{Name: "file", DisplayName: "File Operations", Description: "File read, write, edit operations"},
		{Name: "search", DisplayName: "Search", Description: "Search and find operations"},
		{Name: "execute", DisplayName: "Execution", Description: "Command execution tools"},
		{Name: "web", DisplayName: "Web", Description: "Web fetch and search tools"},
		{Name: "code", DisplayName: "Code", Description: "Code quality and analysis tools"},
		{Name: "mcp", DisplayName: "MCP", Description: "MCP server tools"},
		{Name: "workbench", DisplayName: "Workbench", Description: "Workbench specific tools"},
	}

	// Update counts
	categoryMap := make(map[string]int64)
	for _, r := range results {
		categoryMap[r.Category] = r.Count
	}

	for i := range categories {
		categories[i].ToolCount = categoryMap[categories[i].Name]
	}

	return categories, nil
}

// IncrementUsage increments tool usage count
func (r *Repository) IncrementUsage(ctx context.Context, toolID string) error {
	return r.db.WithContext(ctx).
		Model(&Tool{}).
		Where("id = ?", toolID).
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).
		UpdateColumn("last_executed_at", time.Now()).
		Error
}

// UpdateStats updates tool statistics
func (r *Repository) UpdateStats(ctx context.Context, toolID string, success bool, durationMs int) error {
	tool, err := r.GetByID(ctx, toolID)
	if err != nil {
		return err
	}

	// Update success rate
	newUsageCount := tool.UsageCount + 1
	newSuccessRate := (tool.SuccessRate*float64(tool.UsageCount) + boolToFloat(success)) / float64(newUsageCount)

	// Update average execution time
	newAvgExecTime := (tool.AvgExecTime*float64(tool.UsageCount) + float64(durationMs)) / float64(newUsageCount)

	return r.db.WithContext(ctx).
		Model(&Tool{}).
		Where("id = ?", toolID).
		Updates(map[string]interface{}{
			"usage_count":   newUsageCount,
			"success_rate":  newSuccessRate,
			"avg_exec_time": newAvgExecTime,
			"last_executed_at": time.Now(),
		}).Error
}

// Execution Repository Methods

// CreateExecution creates a new execution record
func (r *Repository) CreateExecution(ctx context.Context, execution *ToolExecution) error {
	return r.db.WithContext(ctx).Create(execution).Error
}

// GetExecution retrieves an execution by ID
func (r *Repository) GetExecution(ctx context.Context, id string) (*ToolExecution, error) {
	var execution ToolExecution
	err := r.db.WithContext(ctx).First(&execution, "id = ?", id).Error
	return &execution, err
}

// UpdateExecution updates an execution
func (r *Repository) UpdateExecution(ctx context.Context, execution *ToolExecution) error {
	return r.db.WithContext(ctx).Save(execution).Error
}

// ListExecutions lists execution history
func (r *Repository) ListExecutions(ctx context.Context, toolID string, userID string, limit int) ([]ToolExecution, error) {
	if limit <= 0 {
		limit = 100
	}

	query := r.db.WithContext(ctx).Model(&ToolExecution{})

	if toolID != "" {
		query = query.Where("tool_id = ?", toolID)
	}
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	var executions []ToolExecution
	err := query.
		Order("created_at DESC").
		Limit(limit).
		Find(&executions).Error

	return executions, err
}

// GetExecutionStats gets execution statistics for a tool
func (r *Repository) GetExecutionStats(ctx context.Context, toolID string, days int) (*ToolStats, error) {
	if days <= 0 {
		days = 30
	}

	var stats ToolStats
	stats.ToolID = toolID

	// Get total usage count
	var countResult struct {
		Count       int64
		SuccessCount int64
		AvgDuration float64
	}

	err := r.db.WithContext(ctx).
		Model(&ToolExecution{}).
		Select("COUNT(*) as count, SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_count, AVG(duration_ms) as avg_duration").
		Where("tool_id = ?", toolID).
		Scan(&countResult).Error

	if err != nil {
		return nil, err
	}

	stats.UsageCount = countResult.Count
	if countResult.Count > 0 {
		stats.SuccessRate = float64(countResult.SuccessCount) / float64(countResult.Count)
		stats.AvgExecTime = countResult.AvgDuration
	}

	// Get daily usage
	since := time.Now().AddDate(0, 0, -days)
	var dailyStats []struct {
		Date  string
		Count int64
	}

	err = r.db.WithContext(ctx).
		Model(&ToolExecution{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("tool_id = ? AND created_at >= ?", toolID, since).
		Group("DATE(created_at)").
		Scan(&dailyStats).Error

	if err != nil {
		return nil, err
	}

	for _, d := range dailyStats {
		stats.DailyUsage = append(stats.DailyUsage, DailyStat{
			Date:  d.Date,
			Count: d.Count,
		})
	}

	return &stats, nil
}

// Helper functions
func boolToFloat(b bool) float64 {
	if b {
		return 1.0
	}
	return 0.0
}
