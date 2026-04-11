package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gaas-platform/backend/internal/project"
)

// MemberRepository 成员仓库接口
type MemberRepository interface {
	Create(ctx context.Context, m *project.ProjectMember) error
	GetByID(ctx context.Context, id string) (*project.ProjectMember, error)
	GetByProject(ctx context.Context, projectID string) ([]*project.ProjectMember, error)
	GetByUserAndProject(ctx context.Context, userID, projectID string) (*project.ProjectMember, error)
	Update(ctx context.Context, m *project.ProjectMember) error
	Delete(ctx context.Context, id string) error
	DeleteByUserAndProject(ctx context.Context, userID, projectID string) error
}

// memberRepository 成员仓库实现
type memberRepository struct {
	db *pgxpool.Pool
}

// NewMemberRepository 创建成员仓库
func NewMemberRepository(db *pgxpool.Pool) MemberRepository {
	return &memberRepository{db: db}
}

// Create 创建成员
func (r *memberRepository) Create(ctx context.Context, m *project.ProjectMember) error {
	query := `
		INSERT INTO project_members (id, project_id, user_id, role, permissions, joined_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		m.ID, m.ProjectID, m.UserID, m.Role, m.Permissions, m.JoinedAt, m.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create member: %w", err)
	}

	return nil
}

// GetByID 根据ID获取成员
func (r *memberRepository) GetByID(ctx context.Context, id string) (*project.ProjectMember, error) {
	query := `
		SELECT id, project_id, user_id, role, permissions, joined_at, updated_at
		FROM project_members
		WHERE id = $1
	`

	m := &project.ProjectMember{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.ProjectID, &m.UserID, &m.Role, &m.Permissions, &m.JoinedAt, &m.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("member not found")
		}
		return nil, fmt.Errorf("failed to get member: %w", err)
	}

	return m, nil
}

// GetByProject 获取项目的所有成员
func (r *memberRepository) GetByProject(ctx context.Context, projectID string) ([]*project.ProjectMember, error) {
	query := `
		SELECT id, project_id, user_id, role, permissions, joined_at, updated_at
		FROM project_members
		WHERE project_id = $1
		ORDER BY joined_at ASC
	`

	rows, err := r.db.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to list members: %w", err)
	}
	defer rows.Close()

	var members []*project.ProjectMember
	for rows.Next() {
		m := &project.ProjectMember{}
		err := rows.Scan(
			&m.ID, &m.ProjectID, &m.UserID, &m.Role, &m.Permissions, &m.JoinedAt, &m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan member: %w", err)
		}
		members = append(members, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return members, nil
}

// GetByUserAndProject 获取用户在项目中的成员信息
func (r *memberRepository) GetByUserAndProject(ctx context.Context, userID, projectID string) (*project.ProjectMember, error) {
	query := `
		SELECT id, project_id, user_id, role, permissions, joined_at, updated_at
		FROM project_members
		WHERE user_id = $1 AND project_id = $2
	`

	m := &project.ProjectMember{}
	err := r.db.QueryRow(ctx, query, userID, projectID).Scan(
		&m.ID, &m.ProjectID, &m.UserID, &m.Role, &m.Permissions, &m.JoinedAt, &m.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // 不是成员
		}
		return nil, fmt.Errorf("failed to get member: %w", err)
	}

	return m, nil
}

// Update 更新成员
func (r *memberRepository) Update(ctx context.Context, m *project.ProjectMember) error {
	query := `
		UPDATE project_members
		SET role = $2, permissions = $3, updated_at = $4
		WHERE id = $1
	`

	m.UpdatedAt = time.Now()
	_, err := r.db.Exec(ctx, query, m.ID, m.Role, m.Permissions, m.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update member: %w", err)
	}

	return nil
}

// Delete 删除成员
func (r *memberRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM project_members WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete member: %w", err)
	}
	return nil
}

// DeleteByUserAndProject 根据用户ID和项目ID删除成员
func (r *memberRepository) DeleteByUserAndProject(ctx context.Context, userID, projectID string) error {
	query := `DELETE FROM project_members WHERE user_id = $1 AND project_id = $2`
	_, err := r.db.Exec(ctx, query, userID, projectID)
	if err != nil {
		return fmt.Errorf("failed to delete member: %w", err)
	}
	return nil
}
