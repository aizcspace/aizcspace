// Package repository provides data access layer for workspace module
package repository

import (
	"context"

	"gaas-platform/backend/internal/workspace/types"
)

// WorkspaceRepository defines workspace home data access interface (used by service)
type WorkspaceRepository interface {
	// Home operations
	CreateHome(ctx context.Context, home *types.WorkspaceHome) error
	GetHomeByID(ctx context.Context, id string) (*types.WorkspaceHome, error)
	GetHomesByUser(ctx context.Context, userID string, page, pageSize int) ([]*types.WorkspaceHome, int64, error)
	GetDefaultHome(ctx context.Context, userID string) (*types.WorkspaceHome, error)
	UpdateHome(ctx context.Context, home *types.WorkspaceHome) error
	DeleteHome(ctx context.Context, id string) error

	// Recent items
	GetRecentItems(ctx context.Context, userID string, limit int) ([]*types.RecentItem, error)
	RecordAccess(ctx context.Context, item *types.RecentItem) error

	// Quick access
	GetQuickAccess(ctx context.Context, userID string) ([]*types.QuickAccess, error)
	AddQuickAccess(ctx context.Context, qa *types.QuickAccess) error
	UpdateQuickAccess(ctx context.Context, qa *types.QuickAccess) error
	DeleteQuickAccess(ctx context.Context, id string) error
	ReorderQuickAccess(ctx context.Context, userID string, ids []string) error
}

// FullWorkspaceRepository defines complete workspace data access interface
type FullWorkspaceRepository interface {
	// Workspace operations
	Create(ctx context.Context, workspace *types.Workspace) error
	GetByID(ctx context.Context, id string) (*types.Workspace, error)
	GetByOwner(ctx context.Context, ownerID string, offset, limit int) ([]types.Workspace, int64, error)
	Update(ctx context.Context, workspace *types.Workspace) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, offset, limit int) ([]types.Workspace, int64, error)

	// Member operations
	AddMember(ctx context.Context, member *types.WorkspaceMember) error
	RemoveMember(ctx context.Context, workspaceID, userID string) error
	UpdateMemberRole(ctx context.Context, workspaceID, userID string, role types.WorkspaceRole) error
	GetMembers(ctx context.Context, workspaceID string) ([]types.WorkspaceMember, error)
	GetMember(ctx context.Context, workspaceID, userID string) (*types.WorkspaceMember, error)
}

// CLIConfigRepository defines CLI config data access interface
type CLIConfigRepository interface {
	Create(ctx context.Context, config *types.CLIConfig) error
	GetByID(ctx context.Context, id string) (*types.CLIConfig, error)
	GetByWorkspace(ctx context.Context, workspaceID string) ([]types.CLIConfig, error)
	Update(ctx context.Context, config *types.CLIConfig) error
	Delete(ctx context.Context, id string) error
	UpdateLastUsed(ctx context.Context, id string) error
}

// RAGConfigRepository defines RAG config data access interface
type RAGConfigRepository interface {
	Create(ctx context.Context, config *types.RAGConfig) error
	GetByID(ctx context.Context, id string) (*types.RAGConfig, error)
	GetByWorkspace(ctx context.Context, workspaceID string) (*types.RAGConfig, error)
	Update(ctx context.Context, config *types.RAGConfig) error
	Delete(ctx context.Context, id string) error

	// Collection operations
	CreateCollection(ctx context.Context, collection *types.Collection) error
	GetCollection(ctx context.Context, id string) (*types.Collection, error)
	GetCollections(ctx context.Context, ragConfigID string) ([]types.Collection, error)
	UpdateCollection(ctx context.Context, collection *types.Collection) error
	DeleteCollection(ctx context.Context, id string) error
}

// MCPServerRepository defines MCP server data access interface
type MCPServerRepository interface {
	Create(ctx context.Context, server *types.MCPServer) error
	GetByID(ctx context.Context, id string) (*types.MCPServer, error)
	GetByWorkspace(ctx context.Context, workspaceID string) ([]types.MCPServer, error)
	Update(ctx context.Context, server *types.MCPServer) error
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id string, status types.MCPStatus) error
	UpdateLastConnected(ctx context.Context, id string) error
}

// SkillRepository defines skill data access interface
type SkillRepository interface {
	Create(ctx context.Context, skill *types.Skill) error
	GetByID(ctx context.Context, id string) (*types.Skill, error)
	GetByWorkspace(ctx context.Context, workspaceID string) ([]types.Skill, error)
	Update(ctx context.Context, skill *types.Skill) error
	Delete(ctx context.Context, id string) error
	UpdateLastUsed(ctx context.Context, id string) error
}
