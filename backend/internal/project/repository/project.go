package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gaas-platform/backend/internal/project"
)

// ProjectRepository 项目仓库接口
type ProjectRepository interface {
	Create(ctx context.Context, p *project.Project) error
	GetByID(ctx context.Context, id string) (*project.Project, error)
	GetByOwner(ctx context.Context, ownerID string, page, pageSize int) ([]*project.Project, int64, error)
	GetByMember(ctx context.Context, userID string, page, pageSize int) ([]*project.Project, int64, error)
	Update(ctx context.Context, p *project.Project) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter *ProjectFilter) ([]*project.Project, int64, error)
}

// ProjectFilter 项目过滤条件
type ProjectFilter struct {
	OwnerID    string
	Status     project.ProjectStatus
	Visibility project.ProjectVisibility
	Search     string
	Page       int
	PageSize   int
}

// projectRepository 项目仓库实现
type projectRepository struct {
	db *pgxpool.Pool
}

// NewProjectRepository 创建项目仓库
func NewProjectRepository(db *pgxpool.Pool) ProjectRepository {
	return &projectRepository{db: db}
}

// Create 创建项目
func (r *projectRepository) Create(ctx context.Context, p *project.Project) error {
	metadataJSON, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO projects (id, name, description, owner_id, status, visibility, workbench_type,
							  gitlab_repo_id, gitlab_url, aizc_workspace_id, staked_amount,
							  metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err = r.db.Exec(ctx, query,
		p.ID, p.Name, p.Description, p.OwnerID, p.Status, p.Visibility, p.WorkbenchType,
		p.GitlabRepoID, p.GitlabURL, p.AizcWorkspaceID, p.StakedAmount,
		metadataJSON, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	return nil
}

// GetByID 根据ID获取项目
func (r *projectRepository) GetByID(ctx context.Context, id string) (*project.Project, error) {
	query := `
		SELECT id, name, description, owner_id, status, visibility, workbench_type,
			   gitlab_repo_id, gitlab_url, aizc_workspace_id, staked_amount,
			   metadata, created_at, updated_at
		FROM projects
		WHERE id = $1 AND status != 'deleted'
	`

	p := &project.Project{}
	var metadataJSON []byte

	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.Status, &p.Visibility, &p.WorkbenchType,
		&p.GitlabRepoID, &p.GitlabURL, &p.AizcWorkspaceID, &p.StakedAmount,
		&metadataJSON, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("project not found")
		}
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	if len(metadataJSON) > 0 {
		json.Unmarshal(metadataJSON, &p.Metadata)
	}

	return p, nil
}

// GetByOwner 获取所有者的项目
func (r *projectRepository) GetByOwner(ctx context.Context, ownerID string, page, pageSize int) ([]*project.Project, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// 获取总数
	var total int64
	countQuery := `SELECT COUNT(*) FROM projects WHERE owner_id = $1 AND status != 'deleted'`
	if err := r.db.QueryRow(ctx, countQuery, ownerID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count projects: %w", err)
	}

	// 获取列表
	query := `
		SELECT id, name, description, owner_id, status, visibility,
			   gitlab_repo_id, gitlab_url, aizc_workspace_id, staked_amount,
			   metadata, created_at, updated_at
		FROM projects
		WHERE owner_id = $1 AND status != 'deleted'
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, ownerID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list projects: %w", err)
	}
	defer rows.Close()

	return r.scanProjects(rows, total)
}

// GetByMember 获取成员参与的项目
func (r *projectRepository) GetByMember(ctx context.Context, userID string, page, pageSize int) ([]*project.Project, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// 获取总数
	var total int64
	countQuery := `
		SELECT COUNT(DISTINCT p.id)
		FROM projects p
		JOIN project_members pm ON p.id = pm.project_id
		WHERE pm.user_id = $1 AND p.status != 'deleted'
	`
	if err := r.db.QueryRow(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count projects: %w", err)
	}

	// 获取列表
	query := `
		SELECT p.id, p.name, p.description, p.owner_id, p.status, p.visibility,
			   p.gitlab_repo_id, p.gitlab_url, p.aizc_workspace_id, p.staked_amount,
			   p.metadata, p.created_at, p.updated_at
		FROM projects p
		JOIN project_members pm ON p.id = pm.project_id
		WHERE pm.user_id = $1 AND p.status != 'deleted'
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, userID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list projects: %w", err)
	}
	defer rows.Close()

	return r.scanProjects(rows, total)
}

// Update 更新项目
func (r *projectRepository) Update(ctx context.Context, p *project.Project) error {
	metadataJSON, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE projects
		SET name = $2, description = $3, status = $4, visibility = $5, workbench_type = $6,
			gitlab_repo_id = $7, gitlab_url = $8, aizc_workspace_id = $9,
			staked_amount = $10, metadata = $11, updated_at = $12
		WHERE id = $1
	`

	p.UpdatedAt = time.Now()
	_, err = r.db.Exec(ctx, query,
		p.ID, p.Name, p.Description, p.Status, p.Visibility, p.WorkbenchType,
		p.GitlabRepoID, p.GitlabURL, p.AizcWorkspaceID, p.StakedAmount,
		metadataJSON, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}

	return nil
}

// Delete 删除项目（软删除）
func (r *projectRepository) Delete(ctx context.Context, id string) error {
	query := `
		UPDATE projects
		SET status = 'deleted', updated_at = $2
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, time.Now())
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}
	return nil
}

// List 列表查询
func (r *projectRepository) List(ctx context.Context, filter *ProjectFilter) ([]*project.Project, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	offset := (filter.Page - 1) * filter.PageSize

	// 构建查询条件
	whereClause := "WHERE status != 'deleted'"
	args := []interface{}{}
	argIdx := 1

	if filter.OwnerID != "" {
		whereClause += fmt.Sprintf(" AND owner_id = $%d", argIdx)
		args = append(args, filter.OwnerID)
		argIdx++
	}

	if filter.Status != "" {
		whereClause += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, filter.Status)
		argIdx++
	}

	if filter.Visibility != "" {
		whereClause += fmt.Sprintf(" AND visibility = $%d", argIdx)
		args = append(args, filter.Visibility)
		argIdx++
	}

	if filter.Search != "" {
		whereClause += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	// 获取总数
	var total int64
	countQuery := "SELECT COUNT(*) FROM projects " + whereClause
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count projects: %w", err)
	}

	// 获取列表
	query := fmt.Sprintf(`
		SELECT id, name, description, owner_id, status, visibility, workbench_type,
			   gitlab_repo_id, gitlab_url, aizc_workspace_id, staked_amount,
			   metadata, created_at, updated_at
		FROM projects
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.PageSize, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list projects: %w", err)
	}
	defer rows.Close()

	return r.scanProjects(rows, total)
}

// scanProjects 扫描项目列表
func (r *projectRepository) scanProjects(rows pgx.Rows, total int64) ([]*project.Project, int64, error) {
	var projects []*project.Project

	for rows.Next() {
		p := &project.Project{}
		var metadataJSON []byte

		err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.Status, &p.Visibility, &p.WorkbenchType,
			&p.GitlabRepoID, &p.GitlabURL, &p.AizcWorkspaceID, &p.StakedAmount,
			&metadataJSON, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan project: %w", err)
		}

		if len(metadataJSON) > 0 {
			json.Unmarshal(metadataJSON, &p.Metadata)
		}

		projects = append(projects, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows error: %w", err)
	}

	return projects, total, nil
}
