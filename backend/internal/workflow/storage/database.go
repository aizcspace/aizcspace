// Package storage provides database connection and initialization
package storage

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config holds database configuration
type Config struct {
	Host            string
	Port            int
	Database        string
	User            string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	LogLevel        logger.LogLevel
}

// DefaultConfig returns default database configuration
func DefaultConfig() *Config {
	return &Config{
		Host:            "localhost",
		Port:            5432,
		Database:        "gaas",
		User:            "postgres",
		Password:        "",
		SSLMode:         "disable",
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
		LogLevel:        logger.Info,
	}
}

// DSN returns the PostgreSQL connection string
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode,
	)
}

// DB wraps gorm.DB with additional functionality
type DB struct {
	*gorm.DB
}

// NewDB creates a new database connection
func NewDB(cfg *Config) (*DB, error) {
	gormLogger := logger.Default.LogMode(cfg.LogLevel)

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger:                                   gormLogger,
		DisableForeignKeyConstraintWhenMigrating: false,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	return &DB{db}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Ping checks database connectivity
func (db *DB) Ping(ctx context.Context) error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Migrate runs all database migrations
func (db *DB) Migrate() error {
	slog.Info("Running database migrations for workflow module")

	if err := AutoMigrate(db.DB); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	slog.Info("Database migrations completed successfully")
	return nil
}

// Seed seeds the database with initial data
func (db *DB) Seed() error {
	slog.Info("Seeding database with workflow templates")

	if err := SeedAll(db.DB); err != nil {
		return fmt.Errorf("failed to seed database: %w", err)
	}

	slog.Info("Database seeding completed successfully")
	return nil
}

// Init initializes the database (migrations + seeding)
func (db *DB) Init() error {
	if err := db.Migrate(); err != nil {
		return err
	}

	if err := db.Seed(); err != nil {
		return err
	}

	return nil
}

// WithTransaction executes a function within a database transaction
func (db *DB) WithTransaction(ctx context.Context, fn func(*gorm.DB) error) error {
	return db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(tx)
	})
}

// HealthCheck performs a health check on the database
func (db *DB) HealthCheck(ctx context.Context) error {
	if err := db.Ping(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Check if we can execute a simple query
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}

	var result int
	if err := sqlDB.QueryRowContext(ctx, "SELECT 1").Scan(&result); err != nil {
		return fmt.Errorf("database query failed: %w", err)
	}

	return nil
}

// Stats returns database connection statistics
func (db *DB) Stats() (map[string]interface{}, error) {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return nil, err
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"max_open_connections":    stats.MaxOpenConnections,
		"open_connections":        stats.OpenConnections,
		"in_use":                  stats.InUse,
		"idle":                    stats.Idle,
		"wait_count":              stats.WaitCount,
		"wait_duration_ms":        stats.WaitDuration.Milliseconds(),
		"max_idle_closed":         stats.MaxIdleClosed,
		"max_lifetime_closed":     stats.MaxLifetimeClosed,
	}, nil
}

// WorkflowStorage provides high-level storage operations for workflows
type WorkflowStorage struct {
	db         *DB
	repository *RepositoryV2
}

// NewWorkflowStorage creates a new WorkflowStorage instance
func NewWorkflowStorage(db *DB) *WorkflowStorage {
	return &WorkflowStorage{
		db:         db,
		repository: NewRepositoryV2(db.DB),
	}
}

// Repository returns the underlying repository
func (s *WorkflowStorage) Repository() *RepositoryV2 {
	return s.repository
}

// DB returns the underlying database connection
func (s *WorkflowStorage) DB() *DB {
	return s.db
}

// CreateWorkflow creates a new workflow with initial version
func (s *WorkflowStorage) CreateWorkflow(ctx context.Context, workflow *Workflow) error {
	return s.db.WithTransaction(ctx, func(tx *gorm.DB) error {
		txRepo := NewRepositoryV2(tx)

		// Create workflow
		if err := txRepo.Workflow.Create(ctx, workflow); err != nil {
			return fmt.Errorf("failed to create workflow: %w", err)
		}

		// Create initial version
		version := &WorkflowVersion{
			WorkflowID: workflow.ID,
			Version:    workflow.Version,
			Nodes:      workflow.Nodes,
			Edges:      workflow.Edges,
			Variables:  workflow.Variables,
			ChangeLog:  "Initial version",
			CreatedBy:  workflow.OwnerID,
		}

		if err := txRepo.WorkflowVersion.Create(ctx, version); err != nil {
			return fmt.Errorf("failed to create workflow version: %w", err)
		}

		return nil
	})
}

// PublishWorkflow publishes a workflow and creates a new version
func (s *WorkflowStorage) PublishWorkflow(ctx context.Context, workflowID string, userID string, changeLog string) error {
	return s.db.WithTransaction(ctx, func(tx *gorm.DB) error {
		txRepo := NewRepositoryV2(tx)

		// Get workflow
		workflow, err := txRepo.Workflow.GetByID(ctx, workflowID)
		if err != nil {
			return fmt.Errorf("failed to get workflow: %w", err)
		}

		// Check if already active
		if workflow.Status == WorkflowStatusActive {
			return ErrInvalidWorkflowStatus
		}

		// Increment version
		workflow.Version++

		// Create new version
		version := &WorkflowVersion{
			WorkflowID: workflow.ID,
			Version:    workflow.Version,
			Nodes:      workflow.Nodes,
			Edges:      workflow.Edges,
			Variables:  workflow.Variables,
			ChangeLog:  changeLog,
			CreatedBy:  userID,
		}

		if err := txRepo.WorkflowVersion.Create(ctx, version); err != nil {
			return fmt.Errorf("failed to create workflow version: %w", err)
		}

		// Publish workflow
		if err := txRepo.Workflow.Publish(ctx, workflowID); err != nil {
			return fmt.Errorf("failed to publish workflow: %w", err)
		}

		return nil
	})
}

// ExecuteWorkflow creates a new workflow run
func (s *WorkflowStorage) ExecuteWorkflow(ctx context.Context, workflowID string, input JSONB, createdBy string, triggerType string) (*WorkflowRun, error) {
	run := &WorkflowRun{
		WorkflowID:  workflowID,
		Status:      WorkflowRunStatusPending,
		Input:       input,
		CreatedBy:   createdBy,
		TriggerType: triggerType,
	}

	if err := s.repository.WorkflowRun.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to create workflow run: %w", err)
	}

	return run, nil
}

// GetWorkflowRunWithNodes retrieves a workflow run with all node runs
func (s *WorkflowStorage) GetWorkflowRunWithNodes(ctx context.Context, runID string) (*WorkflowRun, error) {
	return s.repository.WorkflowRun.GetByIDWithNodes(ctx, runID)
}

// ListWorkflowRuns retrieves paginated workflow runs
func (s *WorkflowStorage) ListWorkflowRuns(ctx context.Context, filter RunFilter) ([]*WorkflowRun, int64, error) {
	return s.repository.WorkflowRun.List(ctx, filter)
}

// CloneWorkflow creates a copy of an existing workflow
func (s *WorkflowStorage) CloneWorkflow(ctx context.Context, workflowID string, newName string, ownerID string) (*Workflow, error) {
	return s.repository.Workflow.Clone(ctx, workflowID, newName, ownerID)
}

// CreateFromTemplate creates a new workflow from a template
func (s *WorkflowStorage) CreateFromTemplate(ctx context.Context, templateID string, name string, description string, ownerID string) (*Workflow, error) {
	// Get template
	template, err := s.repository.Template.GetByID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	// Create workflow from template
	workflow := &Workflow{
		Name:        name,
		Description: description,
		Version:     1,
		Nodes:       template.Nodes,
		Edges:       template.Edges,
		Variables:   template.Variables,
		OwnerID:     ownerID,
		Status:      WorkflowStatusDraft,
		Tags:        template.Tags,
		Category:    template.Category,
		IsPublic:    false,
	}

	if err := s.CreateWorkflow(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to create workflow from template: %w", err)
	}

	// Increment template usage count
	if err := s.repository.Template.IncrementUsage(ctx, templateID); err != nil {
		slog.Warn("Failed to increment template usage", "error", err)
	}

	return workflow, nil
}

// GetWorkflowStats returns statistics for a workflow
func (s *WorkflowStorage) GetWorkflowStats(ctx context.Context, workflowID string) (map[string]interface{}, error) {
	var stats struct {
		TotalRuns     int64
		SuccessRuns   int64
		FailedRuns    int64
		PendingRuns   int64
		AvgDuration   float64
		LastRunAt     *time.Time
	}

	// Get total runs
	if err := s.db.Model(&WorkflowRun{}).
		Where("workflow_id = ?", workflowID).
		Count(&stats.TotalRuns).Error; err != nil {
		return nil, err
	}

	// Get success runs
	if err := s.db.Model(&WorkflowRun{}).
		Where("workflow_id = ? AND status = ?", workflowID, WorkflowRunStatusCompleted).
		Count(&stats.SuccessRuns).Error; err != nil {
		return nil, err
	}

	// Get failed runs
	if err := s.db.Model(&WorkflowRun{}).
		Where("workflow_id = ? AND status = ?", workflowID, WorkflowRunStatusFailed).
		Count(&stats.FailedRuns).Error; err != nil {
		return nil, err
	}

	// Get pending runs
	if err := s.db.Model(&WorkflowRun{}).
		Where("workflow_id = ? AND status IN ?", workflowID, []WorkflowRunStatus{WorkflowRunStatusPending, WorkflowRunStatusRunning}).
		Count(&stats.PendingRuns).Error; err != nil {
		return nil, err
	}

	// Get average duration
	if err := s.db.Model(&WorkflowRun{}).
		Where("workflow_id = ? AND duration > 0", workflowID).
		Select("AVG(duration)").
		Scan(&stats.AvgDuration).Error; err != nil {
		return nil, err
	}

	// Get last run time
	if err := s.db.Model(&WorkflowRun{}).
		Where("workflow_id = ?", workflowID).
		Order("created_at DESC").
		Limit(1).
		Select("created_at").
		Scan(&stats.LastRunAt).Error; err != nil {
		return nil, err
	}

	successRate := float64(0)
	if stats.TotalRuns > 0 {
		successRate = float64(stats.SuccessRuns) / float64(stats.TotalRuns) * 100
	}

	return map[string]interface{}{
		"total_runs":   stats.TotalRuns,
		"success_runs": stats.SuccessRuns,
		"failed_runs":  stats.FailedRuns,
		"pending_runs": stats.PendingRuns,
		"success_rate": successRate,
		"avg_duration_ms": stats.AvgDuration,
		"last_run_at":  stats.LastRunAt,
	}, nil
}
