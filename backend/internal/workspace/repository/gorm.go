// Package repository provides GORM implementation of workspace repositories
package repository

import (
	"context"
	"errors"
	"time"

	"gaas-platform/backend/internal/workspace/types"

	"gorm.io/gorm"
)

// GormWorkspaceRepository implements WorkspaceRepository using GORM
type GormWorkspaceRepository struct {
	db *gorm.DB
}

// NewGormWorkspaceRepository creates a new GORM workspace repository
func NewGormWorkspaceRepository(db *gorm.DB) *GormWorkspaceRepository {
	return &GormWorkspaceRepository{db: db}
}

// Create creates a new workspace
func (r *GormWorkspaceRepository) Create(ctx context.Context, workspace *types.Workspace) error {
	return r.db.WithContext(ctx).Create(workspace).Error
}

// GetByID retrieves a workspace by ID
func (r *GormWorkspaceRepository) GetByID(ctx context.Context, id string) (*types.Workspace, error) {
	var workspace types.Workspace
	err := r.db.WithContext(ctx).
		Preload("CLIConfigs").
		Preload("RAGConfig.Collections").
		Preload("MCPServers").
		Preload("Skills").
		Preload("Members").
		First(&workspace, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &workspace, nil
}

// GetByOwner retrieves workspaces by owner ID with pagination
func (r *GormWorkspaceRepository) GetByOwner(ctx context.Context, ownerID string, offset, limit int) ([]types.Workspace, int64, error) {
	var workspaces []types.Workspace
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Workspace{}).Where("owner_id = ?", ownerID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&workspaces).Error; err != nil {
		return nil, 0, err
	}

	return workspaces, total, nil
}

// Update updates a workspace
func (r *GormWorkspaceRepository) Update(ctx context.Context, workspace *types.Workspace) error {
	return r.db.WithContext(ctx).Save(workspace).Error
}

// Delete soft deletes a workspace
func (r *GormWorkspaceRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Workspace{}, "id = ?", id).Error
}

// List retrieves all workspaces with pagination
func (r *GormWorkspaceRepository) List(ctx context.Context, offset, limit int) ([]types.Workspace, int64, error) {
	var workspaces []types.Workspace
	var total int64

	db := r.db.WithContext(ctx).Model(&types.Workspace{})

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&workspaces).Error; err != nil {
		return nil, 0, err
	}

	return workspaces, total, nil
}

// AddMember adds a member to a workspace
func (r *GormWorkspaceRepository) AddMember(ctx context.Context, member *types.WorkspaceMember) error {
	return r.db.WithContext(ctx).Create(member).Error
}

// RemoveMember removes a member from a workspace
func (r *GormWorkspaceRepository) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	return r.db.WithContext(ctx).
		Delete(&types.WorkspaceMember{}, "workspace_id = ? AND user_id = ?", workspaceID, userID).Error
}

// UpdateMemberRole updates a member's role
func (r *GormWorkspaceRepository) UpdateMemberRole(ctx context.Context, workspaceID, userID string, role types.WorkspaceRole) error {
	return r.db.WithContext(ctx).
		Model(&types.WorkspaceMember{}).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		Update("role", role).Error
}

// GetMembers retrieves all members of a workspace
func (r *GormWorkspaceRepository) GetMembers(ctx context.Context, workspaceID string) ([]types.WorkspaceMember, error) {
	var members []types.WorkspaceMember
	err := r.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Find(&members).Error
	return members, err
}

// GetMember retrieves a specific member
func (r *GormWorkspaceRepository) GetMember(ctx context.Context, workspaceID, userID string) (*types.WorkspaceMember, error) {
	var member types.WorkspaceMember
	err := r.db.WithContext(ctx).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &member, nil
}

// GormCLIConfigRepository implements CLIConfigRepository using GORM
type GormCLIConfigRepository struct {
	db *gorm.DB
}

// NewGormCLIConfigRepository creates a new GORM CLI config repository
func NewGormCLIConfigRepository(db *gorm.DB) *GormCLIConfigRepository {
	return &GormCLIConfigRepository{db: db}
}

// Create creates a new CLI config
func (r *GormCLIConfigRepository) Create(ctx context.Context, config *types.CLIConfig) error {
	return r.db.WithContext(ctx).Create(config).Error
}

// GetByID retrieves a CLI config by ID
func (r *GormCLIConfigRepository) GetByID(ctx context.Context, id string) (*types.CLIConfig, error) {
	var config types.CLIConfig
	err := r.db.WithContext(ctx).First(&config, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// GetByWorkspace retrieves all CLI configs for a workspace
func (r *GormCLIConfigRepository) GetByWorkspace(ctx context.Context, workspaceID string) ([]types.CLIConfig, error) {
	var configs []types.CLIConfig
	err := r.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("priority DESC, created_at ASC").
		Find(&configs).Error
	return configs, err
}

// Update updates a CLI config
func (r *GormCLIConfigRepository) Update(ctx context.Context, config *types.CLIConfig) error {
	return r.db.WithContext(ctx).Save(config).Error
}

// Delete deletes a CLI config
func (r *GormCLIConfigRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.CLIConfig{}, "id = ?", id).Error
}

// UpdateLastUsed updates the last used timestamp
func (r *GormCLIConfigRepository) UpdateLastUsed(ctx context.Context, id string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&types.CLIConfig{}).
		Where("id = ?", id).
		Update("last_used_at", now).Error
}

// GormRAGConfigRepository implements RAGConfigRepository using GORM
type GormRAGConfigRepository struct {
	db *gorm.DB
}

// NewGormRAGConfigRepository creates a new GORM RAG config repository
func NewGormRAGConfigRepository(db *gorm.DB) *GormRAGConfigRepository {
	return &GormRAGConfigRepository{db: db}
}

// Create creates a new RAG config
func (r *GormRAGConfigRepository) Create(ctx context.Context, config *types.RAGConfig) error {
	return r.db.WithContext(ctx).Create(config).Error
}

// GetByID retrieves a RAG config by ID
func (r *GormRAGConfigRepository) GetByID(ctx context.Context, id string) (*types.RAGConfig, error) {
	var config types.RAGConfig
	err := r.db.WithContext(ctx).Preload("Collections").First(&config, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// GetByWorkspace retrieves RAG config for a workspace
func (r *GormRAGConfigRepository) GetByWorkspace(ctx context.Context, workspaceID string) (*types.RAGConfig, error) {
	var config types.RAGConfig
	err := r.db.WithContext(ctx).
		Preload("Collections").
		Where("workspace_id = ?", workspaceID).
		First(&config).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// Update updates a RAG config
func (r *GormRAGConfigRepository) Update(ctx context.Context, config *types.RAGConfig) error {
	return r.db.WithContext(ctx).Save(config).Error
}

// Delete deletes a RAG config
func (r *GormRAGConfigRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.RAGConfig{}, "id = ?", id).Error
}

// CreateCollection creates a new collection
func (r *GormRAGConfigRepository) CreateCollection(ctx context.Context, collection *types.Collection) error {
	return r.db.WithContext(ctx).Create(collection).Error
}

// GetCollection retrieves a collection by ID
func (r *GormRAGConfigRepository) GetCollection(ctx context.Context, id string) (*types.Collection, error) {
	var collection types.Collection
	err := r.db.WithContext(ctx).First(&collection, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &collection, nil
}

// GetCollections retrieves all collections for a RAG config
func (r *GormRAGConfigRepository) GetCollections(ctx context.Context, ragConfigID string) ([]types.Collection, error) {
	var collections []types.Collection
	err := r.db.WithContext(ctx).
		Where("rag_config_id = ?", ragConfigID).
		Find(&collections).Error
	return collections, err
}

// UpdateCollection updates a collection
func (r *GormRAGConfigRepository) UpdateCollection(ctx context.Context, collection *types.Collection) error {
	return r.db.WithContext(ctx).Save(collection).Error
}

// DeleteCollection deletes a collection
func (r *GormRAGConfigRepository) DeleteCollection(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Collection{}, "id = ?", id).Error
}

// GormMCPServerRepository implements MCPServerRepository using GORM
type GormMCPServerRepository struct {
	db *gorm.DB
}

// NewGormMCPServerRepository creates a new GORM MCP server repository
func NewGormMCPServerRepository(db *gorm.DB) *GormMCPServerRepository {
	return &GormMCPServerRepository{db: db}
}

// Create creates a new MCP server
func (r *GormMCPServerRepository) Create(ctx context.Context, server *types.MCPServer) error {
	return r.db.WithContext(ctx).Create(server).Error
}

// GetByID retrieves an MCP server by ID
func (r *GormMCPServerRepository) GetByID(ctx context.Context, id string) (*types.MCPServer, error) {
	var server types.MCPServer
	err := r.db.WithContext(ctx).First(&server, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &server, nil
}

// GetByWorkspace retrieves all MCP servers for a workspace
func (r *GormMCPServerRepository) GetByWorkspace(ctx context.Context, workspaceID string) ([]types.MCPServer, error) {
	var servers []types.MCPServer
	err := r.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("created_at DESC").
		Find(&servers).Error
	return servers, err
}

// Update updates an MCP server
func (r *GormMCPServerRepository) Update(ctx context.Context, server *types.MCPServer) error {
	return r.db.WithContext(ctx).Save(server).Error
}

// Delete deletes an MCP server
func (r *GormMCPServerRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.MCPServer{}, "id = ?", id).Error
}

// UpdateStatus updates an MCP server's status
func (r *GormMCPServerRepository) UpdateStatus(ctx context.Context, id string, status types.MCPStatus) error {
	return r.db.WithContext(ctx).
		Model(&types.MCPServer{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// UpdateLastConnected updates the last connected timestamp
func (r *GormMCPServerRepository) UpdateLastConnected(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&types.MCPServer{}).
		Where("id = ?", id).
		Update("last_connected_at", gorm.Expr("NOW()")).Error
}

// GormSkillRepository implements SkillRepository using GORM
type GormSkillRepository struct {
	db *gorm.DB
}

// NewGormSkillRepository creates a new GORM skill repository
func NewGormSkillRepository(db *gorm.DB) *GormSkillRepository {
	return &GormSkillRepository{db: db}
}

// Create creates a new skill
func (r *GormSkillRepository) Create(ctx context.Context, skill *types.Skill) error {
	return r.db.WithContext(ctx).Create(skill).Error
}

// GetByID retrieves a skill by ID
func (r *GormSkillRepository) GetByID(ctx context.Context, id string) (*types.Skill, error) {
	var skill types.Skill
	err := r.db.WithContext(ctx).First(&skill, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &skill, nil
}

// GetByWorkspace retrieves all skills for a workspace
func (r *GormSkillRepository) GetByWorkspace(ctx context.Context, workspaceID string) ([]types.Skill, error) {
	var skills []types.Skill
	err := r.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("created_at DESC").
		Find(&skills).Error
	return skills, err
}

// Update updates a skill
func (r *GormSkillRepository) Update(ctx context.Context, skill *types.Skill) error {
	return r.db.WithContext(ctx).Save(skill).Error
}

// Delete deletes a skill
func (r *GormSkillRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Skill{}, "id = ?", id).Error
}

// UpdateLastUsed updates the last used timestamp
func (r *GormSkillRepository) UpdateLastUsed(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&types.Skill{}).
		Where("id = ?", id).
		Update("last_used_at", gorm.Expr("NOW()")).Error
}

// CreateHome creates a new workspace home
func (r *GormWorkspaceRepository) CreateHome(ctx context.Context, home *types.WorkspaceHome) error {
	return r.db.WithContext(ctx).Create(home).Error
}

// GetHomeByID retrieves a workspace home by ID
func (r *GormWorkspaceRepository) GetHomeByID(ctx context.Context, id string) (*types.WorkspaceHome, error) {
	var home types.WorkspaceHome
	err := r.db.WithContext(ctx).First(&home, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &home, nil
}

// GetHomesByUser retrieves homes by user ID with pagination
func (r *GormWorkspaceRepository) GetHomesByUser(ctx context.Context, userID string, page, pageSize int) ([]*types.WorkspaceHome, int64, error) {
	var homes []*types.WorkspaceHome
	var total int64

	db := r.db.WithContext(ctx).Model(&types.WorkspaceHome{}).Where("user_id = ?", userID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&homes).Error; err != nil {
		return nil, 0, err
	}

	return homes, total, nil
}

// GetDefaultHome retrieves the default home for a user
func (r *GormWorkspaceRepository) GetDefaultHome(ctx context.Context, userID string) (*types.WorkspaceHome, error) {
	var home types.WorkspaceHome
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_default = ?", userID, true).
		First(&home).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &home, nil
}

// UpdateHome updates a workspace home
func (r *GormWorkspaceRepository) UpdateHome(ctx context.Context, home *types.WorkspaceHome) error {
	return r.db.WithContext(ctx).Save(home).Error
}

// DeleteHome deletes a workspace home
func (r *GormWorkspaceRepository) DeleteHome(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.WorkspaceHome{}, "id = ?", id).Error
}

// GetRecentItems retrieves recent items for a user
func (r *GormWorkspaceRepository) GetRecentItems(ctx context.Context, userID string, limit int) ([]*types.RecentItem, error) {
	var items []*types.RecentItem
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("accessed_at DESC").
		Limit(limit).
		Find(&items).Error
	return items, err
}

// RecordAccess records an access event
func (r *GormWorkspaceRepository) RecordAccess(ctx context.Context, item *types.RecentItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

// GetQuickAccess retrieves quick access items for a user
func (r *GormWorkspaceRepository) GetQuickAccess(ctx context.Context, userID string) ([]*types.QuickAccess, error) {
	var items []*types.QuickAccess
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("order_num ASC").
		Find(&items).Error
	return items, err
}

// AddQuickAccess adds a quick access item
func (r *GormWorkspaceRepository) AddQuickAccess(ctx context.Context, qa *types.QuickAccess) error {
	return r.db.WithContext(ctx).Create(qa).Error
}

// UpdateQuickAccess updates a quick access item
func (r *GormWorkspaceRepository) UpdateQuickAccess(ctx context.Context, qa *types.QuickAccess) error {
	return r.db.WithContext(ctx).Save(qa).Error
}

// DeleteQuickAccess deletes a quick access item
func (r *GormWorkspaceRepository) DeleteQuickAccess(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.QuickAccess{}, "id = ?", id).Error
}

// ReorderQuickAccess reorders quick access items
func (r *GormWorkspaceRepository) ReorderQuickAccess(ctx context.Context, userID string, ids []string) error {
	for i, id := range ids {
		if err := r.db.WithContext(ctx).
			Model(&types.QuickAccess{}).
			Where("id = ? AND user_id = ?", id, userID).
			Update("order_num", i).Error; err != nil {
			return err
		}
	}
	return nil
}
