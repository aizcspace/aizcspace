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

// AizcRepository AIZC仓库接口
type AizcRepository interface {
	CreateWorkspace(ctx context.Context, workspace *project.AizcWorkspace) error
	GetWorkspaceByProject(ctx context.Context, projectID string) (*project.AizcWorkspace, error)
	UpdateWorkspace(ctx context.Context, workspace *project.AizcWorkspace) error
	DeleteWorkspace(ctx context.Context, id string) error

	CreateStake(ctx context.Context, stake *project.ProjectStake) error
	GetStakesByProject(ctx context.Context, projectID string) ([]*project.ProjectStake, error)
	GetStakeByID(ctx context.Context, id string) (*project.ProjectStake, error)
	UpdateStake(ctx context.Context, stake *project.ProjectStake) error
}

// aizcRepository AIZC仓库实现
type aizcRepository struct {
	db *pgxpool.Pool
}

// NewAizcRepository 创建AIZC仓库
func NewAizcRepository(db *pgxpool.Pool) AizcRepository {
	return &aizcRepository{db: db}
}

// CreateWorkspace 创建工作空间
func (r *aizcRepository) CreateWorkspace(ctx context.Context, workspace *project.AizcWorkspace) error {
	configJSON, _ := json.Marshal(workspace.Config)

	query := `
		INSERT INTO aizc_workspaces (id, project_id, workspace_id, status, config, bill_amount, ip, domain,
			gpu_enabled, gpu_type, gpu_count, gpu_memory_gb, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err := r.db.Exec(ctx, query,
		workspace.ID, workspace.ProjectID, workspace.WorkspaceID, workspace.Status,
		configJSON, workspace.BillAmount, workspace.IP, workspace.Domain,
		workspace.GPUEnabled, workspace.GPUType, workspace.GPUCount, workspace.GPUMemoryGB,
		workspace.CreatedAt, workspace.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create workspace: %w", err)
	}

	return nil
}

// GetWorkspaceByProject 获取项目的工作空间
func (r *aizcRepository) GetWorkspaceByProject(ctx context.Context, projectID string) (*project.AizcWorkspace, error) {
	query := `
		SELECT id, project_id, workspace_id, status, config, bill_amount, ip, domain,
			gpu_enabled, gpu_type, gpu_count, gpu_memory_gb, created_at, updated_at
		FROM aizc_workspaces
		WHERE project_id = $1
	`

	workspace := &project.AizcWorkspace{}
	var configJSON []byte

	err := r.db.QueryRow(ctx, query, projectID).Scan(
		&workspace.ID, &workspace.ProjectID, &workspace.WorkspaceID, &workspace.Status,
		&configJSON, &workspace.BillAmount, &workspace.IP, &workspace.Domain,
		&workspace.GPUEnabled, &workspace.GPUType, &workspace.GPUCount, &workspace.GPUMemoryGB,
		&workspace.CreatedAt, &workspace.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get workspace: %w", err)
	}

	if len(configJSON) > 0 {
		json.Unmarshal(configJSON, &workspace.Config)
	}

	return workspace, nil
}

// UpdateWorkspace 更新工作空间
func (r *aizcRepository) UpdateWorkspace(ctx context.Context, workspace *project.AizcWorkspace) error {
	configJSON, _ := json.Marshal(workspace.Config)
	workspace.UpdatedAt = time.Now()

	query := `
		UPDATE aizc_workspaces
		SET workspace_id = $2, status = $3, config = $4, bill_amount = $5, ip = $6, domain = $7,
			gpu_enabled = $8, gpu_type = $9, gpu_count = $10, gpu_memory_gb = $11, updated_at = $12
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query,
		workspace.ID, workspace.WorkspaceID, workspace.Status, configJSON,
		workspace.BillAmount, workspace.IP, workspace.Domain,
		workspace.GPUEnabled, workspace.GPUType, workspace.GPUCount, workspace.GPUMemoryGB,
		workspace.UpdatedAt,
	)
	return err
}

// DeleteWorkspace 删除工作空间
func (r *aizcRepository) DeleteWorkspace(ctx context.Context, id string) error {
	query := `DELETE FROM aizc_workspaces WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// CreateStake 创建质押
func (r *aizcRepository) CreateStake(ctx context.Context, stake *project.ProjectStake) error {
	query := `
		INSERT INTO project_stakes (id, project_id, user_id, amount, lock_period, unlock_at, status, tx_hash, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.Exec(ctx, query,
		stake.ID, stake.ProjectID, stake.UserID, stake.Amount, stake.LockPeriod,
		stake.UnlockAt, stake.Status, stake.TxHash, stake.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create stake: %w", err)
	}

	return nil
}

// GetStakesByProject 获取项目的质押列表
func (r *aizcRepository) GetStakesByProject(ctx context.Context, projectID string) ([]*project.ProjectStake, error) {
	query := `
		SELECT id, project_id, user_id, amount, lock_period, unlock_at, status, tx_hash, created_at
		FROM project_stakes
		WHERE project_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stakes []*project.ProjectStake
	for rows.Next() {
		stake := &project.ProjectStake{}
		err := rows.Scan(
			&stake.ID, &stake.ProjectID, &stake.UserID, &stake.Amount, &stake.LockPeriod,
			&stake.UnlockAt, &stake.Status, &stake.TxHash, &stake.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		stakes = append(stakes, stake)
	}

	return stakes, rows.Err()
}

// GetStakeByID 根据ID获取质押
func (r *aizcRepository) GetStakeByID(ctx context.Context, id string) (*project.ProjectStake, error) {
	query := `
		SELECT id, project_id, user_id, amount, lock_period, unlock_at, status, tx_hash, created_at
		FROM project_stakes
		WHERE id = $1
	`

	stake := &project.ProjectStake{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&stake.ID, &stake.ProjectID, &stake.UserID, &stake.Amount, &stake.LockPeriod,
		&stake.UnlockAt, &stake.Status, &stake.TxHash, &stake.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("stake not found")
		}
		return nil, err
	}

	return stake, nil
}

// UpdateStake 更新质押
func (r *aizcRepository) UpdateStake(ctx context.Context, stake *project.ProjectStake) error {
	query := `
		UPDATE project_stakes
		SET status = $2, unlock_at = $3
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, stake.ID, stake.Status, stake.UnlockAt)
	return err
}
