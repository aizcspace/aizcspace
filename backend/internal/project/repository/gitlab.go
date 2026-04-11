package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gaas-platform/backend/internal/project"
)

// GitlabRepository GitLab仓库接口
type GitlabRepository interface {
	CreateRepo(ctx context.Context, repo *project.GitlabRepository) error
	GetRepoByProject(ctx context.Context, projectID string) (*project.GitlabRepository, error)
	UpdateRepo(ctx context.Context, repo *project.GitlabRepository) error
	DeleteRepo(ctx context.Context, id int64) error

	CreateMR(ctx context.Context, mr *project.GitlabMR) error
	GetMRsByProject(ctx context.Context, projectID string) ([]*project.GitlabMR, error)
	UpdateMR(ctx context.Context, mr *project.GitlabMR) error

	CreatePipeline(ctx context.Context, pipeline *project.GitlabPipeline) error
	GetPipelinesByProject(ctx context.Context, projectID string) ([]*project.GitlabPipeline, error)
	UpdatePipeline(ctx context.Context, pipeline *project.GitlabPipeline) error
}

// gitlabRepository GitLab仓库实现
type gitlabRepository struct {
	db *pgxpool.Pool
}

// NewGitlabRepository 创建GitLab仓库
func NewGitlabRepository(db *pgxpool.Pool) GitlabRepository {
	return &gitlabRepository{db: db}
}

// CreateRepo 创建仓库记录
func (r *gitlabRepository) CreateRepo(ctx context.Context, repo *project.GitlabRepository) error {
	query := `
		INSERT INTO gitlab_repositories (project_id, gitlab_id, name, full_path, url, ssh_url, default_branch, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	return r.db.QueryRow(ctx, query,
		repo.ProjectID, repo.GitlabID, repo.Name, repo.FullPath, repo.URL, repo.SSHURL,
		repo.DefaultBranch, repo.CreatedAt, repo.UpdatedAt,
	).Scan(&repo.ID)
}

// GetRepoByProject 获取项目的仓库
func (r *gitlabRepository) GetRepoByProject(ctx context.Context, projectID string) (*project.GitlabRepository, error) {
	query := `
		SELECT id, project_id, gitlab_id, name, full_path, url, ssh_url, default_branch, created_at, updated_at
		FROM gitlab_repositories
		WHERE project_id = $1
	`

	repo := &project.GitlabRepository{}
	err := r.db.QueryRow(ctx, query, projectID).Scan(
		&repo.ID, &repo.ProjectID, &repo.GitlabID, &repo.Name, &repo.FullPath,
		&repo.URL, &repo.SSHURL, &repo.DefaultBranch, &repo.CreatedAt, &repo.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get repo: %w", err)
	}

	return repo, nil
}

// UpdateRepo 更新仓库
func (r *gitlabRepository) UpdateRepo(ctx context.Context, repo *project.GitlabRepository) error {
	query := `
		UPDATE gitlab_repositories
		SET name = $2, full_path = $3, url = $4, ssh_url = $5, default_branch = $6, updated_at = $7
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		repo.ID, repo.Name, repo.FullPath, repo.URL, repo.SSHURL, repo.DefaultBranch, repo.UpdatedAt,
	)
	return err
}

// DeleteRepo 删除仓库
func (r *gitlabRepository) DeleteRepo(ctx context.Context, id int64) error {
	query := `DELETE FROM gitlab_repositories WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// CreateMR 创建MR记录
func (r *gitlabRepository) CreateMR(ctx context.Context, mr *project.GitlabMR) error {
	query := `
		INSERT INTO gitlab_mrs (project_id, gitlab_iid, title, description, author, source_branch, target_branch, status, url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	return r.db.QueryRow(ctx, query,
		mr.ProjectID, mr.GitlabIID, mr.Title, mr.Description, mr.Author,
		mr.SourceBranch, mr.TargetBranch, mr.Status, mr.URL, mr.CreatedAt, mr.UpdatedAt,
	).Scan(&mr.ID)
}

// GetMRsByProject 获取项目的MR列表
func (r *gitlabRepository) GetMRsByProject(ctx context.Context, projectID string) ([]*project.GitlabMR, error) {
	query := `
		SELECT id, project_id, gitlab_iid, title, description, author, source_branch, target_branch, status, url, created_at, updated_at
		FROM gitlab_mrs
		WHERE project_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mrs []*project.GitlabMR
	for rows.Next() {
		mr := &project.GitlabMR{}
		err := rows.Scan(
			&mr.ID, &mr.ProjectID, &mr.GitlabIID, &mr.Title, &mr.Description, &mr.Author,
			&mr.SourceBranch, &mr.TargetBranch, &mr.Status, &mr.URL, &mr.CreatedAt, &mr.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		mrs = append(mrs, mr)
	}

	return mrs, rows.Err()
}

// UpdateMR 更新MR
func (r *gitlabRepository) UpdateMR(ctx context.Context, mr *project.GitlabMR) error {
	query := `
		UPDATE gitlab_mrs
		SET title = $2, description = $3, status = $4, updated_at = $5
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, mr.ID, mr.Title, mr.Description, mr.Status, mr.UpdatedAt)
	return err
}

// CreatePipeline 创建流水线记录
func (r *gitlabRepository) CreatePipeline(ctx context.Context, pipeline *project.GitlabPipeline) error {
	query := `
		INSERT INTO gitlab_pipelines (project_id, gitlab_id, sha, ref, status, url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	return r.db.QueryRow(ctx, query,
		pipeline.ProjectID, pipeline.GitlabID, pipeline.SHA, pipeline.Ref,
		pipeline.Status, pipeline.URL, pipeline.CreatedAt, pipeline.UpdatedAt,
	).Scan(&pipeline.ID)
}

// GetPipelinesByProject 获取项目的流水线列表
func (r *gitlabRepository) GetPipelinesByProject(ctx context.Context, projectID string) ([]*project.GitlabPipeline, error) {
	query := `
		SELECT id, project_id, gitlab_id, sha, ref, status, url, created_at, updated_at
		FROM gitlab_pipelines
		WHERE project_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pipelines []*project.GitlabPipeline
	for rows.Next() {
		pipeline := &project.GitlabPipeline{}
		err := rows.Scan(
			&pipeline.ID, &pipeline.ProjectID, &pipeline.GitlabID, &pipeline.SHA,
			&pipeline.Ref, &pipeline.Status, &pipeline.URL, &pipeline.CreatedAt, &pipeline.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		pipelines = append(pipelines, pipeline)
	}

	return pipelines, rows.Err()
}

// UpdatePipeline 更新流水线
func (r *gitlabRepository) UpdatePipeline(ctx context.Context, pipeline *project.GitlabPipeline) error {
	query := `
		UPDATE gitlab_pipelines
		SET status = $2, updated_at = $3
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, pipeline.ID, pipeline.Status, pipeline.UpdatedAt)
	return err
}
