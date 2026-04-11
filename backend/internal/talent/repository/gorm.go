// Package repository provides GORM-based repository implementations for the talent module
package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"gaas-platform/backend/internal/talent/types"
)

// TalentRepository defines the interface for talent data access
type TalentRepository interface {
	// CRUD operations
	Create(ctx context.Context, talent *types.Talent) error
	GetByID(ctx context.Context, id string) (*types.Talent, error)
	GetByUserID(ctx context.Context, userID string) (*types.Talent, error)
	Update(ctx context.Context, talent *types.Talent) error
	Delete(ctx context.Context, id string) error

	// Search and list
	List(ctx context.Context, offset, limit int) ([]*types.Talent, int64, error)
	ListByStatus(ctx context.Context, status types.TalentStatus, offset, limit int) ([]*types.Talent, int64, error)
	SearchBySkills(ctx context.Context, skills []string, offset, limit int) ([]*types.Talent, int64, error)

	// Experience and education
	AddExperience(ctx context.Context, exp *types.Experience) error
	UpdateExperience(ctx context.Context, exp *types.Experience) error
	DeleteExperience(ctx context.Context, expID string) error
	AddEducation(ctx context.Context, edu *types.Education) error
	UpdateEducation(ctx context.Context, edu *types.Education) error
	DeleteEducation(ctx context.Context, eduID string) error

	// Portfolio
	AddProject(ctx context.Context, project *types.PortfolioProject) error
	UpdateProject(ctx context.Context, project *types.PortfolioProject) error
	DeleteProject(ctx context.Context, projectID string) error

	// Reputation
	UpdateReputationScore(ctx context.Context, talentID string, score float64) error
	IncrementCompletedJobs(ctx context.Context, talentID string) error
	AddEarnings(ctx context.Context, talentID string, amount int64) error
}

// GormTalentRepository implements TalentRepository using GORM
type GormTalentRepository struct {
	db *gorm.DB
}

// NewGormTalentRepository creates a new GORM talent repository
func NewGormTalentRepository(db *gorm.DB) *GormTalentRepository {
	return &GormTalentRepository{db: db}
}

// Create creates a new talent
func (r *GormTalentRepository) Create(ctx context.Context, talent *types.Talent) error {
	return r.db.WithContext(ctx).Create(talent).Error
}

// GetByID gets a talent by ID
func (r *GormTalentRepository) GetByID(ctx context.Context, id string) (*types.Talent, error) {
	var talent types.Talent
	err := r.db.WithContext(ctx).
		Preload("Experiences").
		Preload("Educations").
		Preload("Portfolio").
		First(&talent, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &talent, err
}

// GetByUserID gets a talent by user ID
func (r *GormTalentRepository) GetByUserID(ctx context.Context, userID string) (*types.Talent, error) {
	var talent types.Talent
	err := r.db.WithContext(ctx).
		Preload("Experiences").
		Preload("Educations").
		Preload("Portfolio").
		First(&talent, "user_id = ?", userID).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &talent, err
}

// Update updates a talent
func (r *GormTalentRepository) Update(ctx context.Context, talent *types.Talent) error {
	return r.db.WithContext(ctx).Save(talent).Error
}

// Delete deletes a talent
func (r *GormTalentRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Talent{}, "id = ?", id).Error
}

// List lists all talents with pagination
func (r *GormTalentRepository) List(ctx context.Context, offset, limit int) ([]*types.Talent, int64, error) {
	var talents []*types.Talent
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Talent{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&talents).Error; err != nil {
		return nil, 0, err
	}

	return talents, total, nil
}

// ListByStatus lists talents by status
func (r *GormTalentRepository) ListByStatus(ctx context.Context, status types.TalentStatus, offset, limit int) ([]*types.Talent, int64, error) {
	var talents []*types.Talent
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Talent{}).Where("status = ?", status)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&talents).Error; err != nil {
		return nil, 0, err
	}

	return talents, total, nil
}

// SearchBySkills searches talents by skills
func (r *GormTalentRepository) SearchBySkills(ctx context.Context, skills []string, offset, limit int) ([]*types.Talent, int64, error) {
	var talents []*types.Talent
	var total int64

	// Use PostgreSQL array overlap operator
	query := r.db.WithContext(ctx).Model(&types.Talent{}).
		Where("primary_skills && ?", skills)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("reputation_score DESC").Offset(offset).Limit(limit).Find(&talents).Error; err != nil {
		return nil, 0, err
	}

	return talents, total, nil
}

// AddExperience adds work experience
func (r *GormTalentRepository) AddExperience(ctx context.Context, exp *types.Experience) error {
	return r.db.WithContext(ctx).Create(exp).Error
}

// UpdateExperience updates work experience
func (r *GormTalentRepository) UpdateExperience(ctx context.Context, exp *types.Experience) error {
	return r.db.WithContext(ctx).Save(exp).Error
}

// DeleteExperience deletes work experience
func (r *GormTalentRepository) DeleteExperience(ctx context.Context, expID string) error {
	return r.db.WithContext(ctx).Delete(&types.Experience{}, "id = ?", expID).Error
}

// AddEducation adds education
func (r *GormTalentRepository) AddEducation(ctx context.Context, edu *types.Education) error {
	return r.db.WithContext(ctx).Create(edu).Error
}

// UpdateEducation updates education
func (r *GormTalentRepository) UpdateEducation(ctx context.Context, edu *types.Education) error {
	return r.db.WithContext(ctx).Save(edu).Error
}

// DeleteEducation deletes education
func (r *GormTalentRepository) DeleteEducation(ctx context.Context, eduID string) error {
	return r.db.WithContext(ctx).Delete(&types.Education{}, "id = ?", eduID).Error
}

// AddProject adds a portfolio project
func (r *GormTalentRepository) AddProject(ctx context.Context, project *types.PortfolioProject) error {
	return r.db.WithContext(ctx).Create(project).Error
}

// UpdateProject updates a portfolio project
func (r *GormTalentRepository) UpdateProject(ctx context.Context, project *types.PortfolioProject) error {
	return r.db.WithContext(ctx).Save(project).Error
}

// DeleteProject deletes a portfolio project
func (r *GormTalentRepository) DeleteProject(ctx context.Context, projectID string) error {
	return r.db.WithContext(ctx).Delete(&types.PortfolioProject{}, "id = ?", projectID).Error
}

// UpdateReputationScore updates the reputation score
func (r *GormTalentRepository) UpdateReputationScore(ctx context.Context, talentID string, score float64) error {
	return r.db.WithContext(ctx).Model(&types.Talent{}).
		Where("id = ?", talentID).
		Update("reputation_score", score).Error
}

// IncrementCompletedJobs increments the completed jobs count
func (r *GormTalentRepository) IncrementCompletedJobs(ctx context.Context, talentID string) error {
	return r.db.WithContext(ctx).Model(&types.Talent{}).
		Where("id = ?", talentID).
		UpdateColumn("completed_jobs", gorm.Expr("completed_jobs + 1")).Error
}

// AddEarnings adds to total earnings
func (r *GormTalentRepository) AddEarnings(ctx context.Context, talentID string, amount int64) error {
	return r.db.WithContext(ctx).Model(&types.Talent{}).
		Where("id = ?", talentID).
		UpdateColumn("total_earnings", gorm.Expr("total_earnings + ?", amount)).Error
}

// ProjectRepository defines the interface for project data access
type ProjectRepository interface {
	Create(ctx context.Context, project *types.Project) error
	GetByID(ctx context.Context, id string) (*types.Project, error)
	Update(ctx context.Context, project *types.Project) error
	Delete(ctx context.Context, id string) error

	List(ctx context.Context, offset, limit int) ([]*types.Project, int64, error)
	ListByEmployer(ctx context.Context, employerID string, offset, limit int) ([]*types.Project, int64, error)
	ListByStatus(ctx context.Context, status types.ProjectStatus, offset, limit int) ([]*types.Project, int64, error)
	SearchBySkills(ctx context.Context, skills []string, offset, limit int) ([]*types.Project, int64, error)
}

// GormProjectRepository implements ProjectRepository using GORM
type GormProjectRepository struct {
	db *gorm.DB
}

// NewGormProjectRepository creates a new GORM project repository
func NewGormProjectRepository(db *gorm.DB) *GormProjectRepository {
	return &GormProjectRepository{db: db}
}

// Create creates a new project
func (r *GormProjectRepository) Create(ctx context.Context, project *types.Project) error {
	return r.db.WithContext(ctx).Create(project).Error
}

// GetByID gets a project by ID
func (r *GormProjectRepository) GetByID(ctx context.Context, id string) (*types.Project, error) {
	var project types.Project
	err := r.db.WithContext(ctx).
		Preload("Applications").
		First(&project, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &project, err
}

// Update updates a project
func (r *GormProjectRepository) Update(ctx context.Context, project *types.Project) error {
	return r.db.WithContext(ctx).Save(project).Error
}

// Delete deletes a project
func (r *GormProjectRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Project{}, "id = ?", id).Error
}

// List lists all projects with pagination
func (r *GormProjectRepository) List(ctx context.Context, offset, limit int) ([]*types.Project, int64, error) {
	var projects []*types.Project
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Project{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&projects).Error; err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

// ListByEmployer lists projects by employer
func (r *GormProjectRepository) ListByEmployer(ctx context.Context, employerID string, offset, limit int) ([]*types.Project, int64, error) {
	var projects []*types.Project
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Project{}).Where("employer_id = ?", employerID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&projects).Error; err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

// ListByStatus lists projects by status
func (r *GormProjectRepository) ListByStatus(ctx context.Context, status types.ProjectStatus, offset, limit int) ([]*types.Project, int64, error) {
	var projects []*types.Project
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Project{}).Where("status = ?", status)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&projects).Error; err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

// SearchBySkills searches projects by required skills
func (r *GormProjectRepository) SearchBySkills(ctx context.Context, skills []string, offset, limit int) ([]*types.Project, int64, error) {
	var projects []*types.Project
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Project{}).
		Where("required_skills && ?", skills)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&projects).Error; err != nil {
		return nil, 0, err
	}

	return projects, total, nil
}

// ApplicationRepository defines the interface for application data access
type ApplicationRepository interface {
	Create(ctx context.Context, app *types.Application) error
	GetByID(ctx context.Context, id string) (*types.Application, error)
	Update(ctx context.Context, app *types.Application) error
	Delete(ctx context.Context, id string) error

	ListByProject(ctx context.Context, projectID string, offset, limit int) ([]*types.Application, int64, error)
	ListByTalent(ctx context.Context, talentID string, offset, limit int) ([]*types.Application, int64, error)
	GetByProjectAndTalent(ctx context.Context, projectID, talentID string) (*types.Application, error)
	UpdateStatus(ctx context.Context, id string, status types.ApplicationStatus, reason string) error
}

// GormApplicationRepository implements ApplicationRepository using GORM
type GormApplicationRepository struct {
	db *gorm.DB
}

// NewGormApplicationRepository creates a new GORM application repository
func NewGormApplicationRepository(db *gorm.DB) *GormApplicationRepository {
	return &GormApplicationRepository{db: db}
}

// Create creates a new application
func (r *GormApplicationRepository) Create(ctx context.Context, app *types.Application) error {
	return r.db.WithContext(ctx).Create(app).Error
}

// GetByID gets an application by ID
func (r *GormApplicationRepository) GetByID(ctx context.Context, id string) (*types.Application, error) {
	var app types.Application
	err := r.db.WithContext(ctx).First(&app, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &app, err
}

// Update updates an application
func (r *GormApplicationRepository) Update(ctx context.Context, app *types.Application) error {
	return r.db.WithContext(ctx).Save(app).Error
}

// Delete deletes an application
func (r *GormApplicationRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Application{}, "id = ?", id).Error
}

// ListByProject lists applications by project
func (r *GormApplicationRepository) ListByProject(ctx context.Context, projectID string, offset, limit int) ([]*types.Application, int64, error) {
	var apps []*types.Application
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Application{}).Where("project_id = ?", projectID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&apps).Error; err != nil {
		return nil, 0, err
	}

	return apps, total, nil
}

// ListByTalent lists applications by talent
func (r *GormApplicationRepository) ListByTalent(ctx context.Context, talentID string, offset, limit int) ([]*types.Application, int64, error) {
	var apps []*types.Application
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Application{}).Where("talent_id = ?", talentID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&apps).Error; err != nil {
		return nil, 0, err
	}

	return apps, total, nil
}

// GetByProjectAndTalent gets an application by project and talent
func (r *GormApplicationRepository) GetByProjectAndTalent(ctx context.Context, projectID, talentID string) (*types.Application, error) {
	var app types.Application
	err := r.db.WithContext(ctx).
		Where("project_id = ? AND talent_id = ?", projectID, talentID).
		First(&app).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &app, err
}

// UpdateStatus updates application status
func (r *GormApplicationRepository) UpdateStatus(ctx context.Context, id string, status types.ApplicationStatus, reason string) error {
	updates := map[string]interface{}{
		"status":        status,
		"status_reason": reason,
	}
	if status == types.ApplicationStatusAccepted || status == types.ApplicationStatusRejected {
		now := time.Now()
		updates["reviewed_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&types.Application{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// ContractRepository defines the interface for contract data access
type ContractRepository interface {
	Create(ctx context.Context, contract *types.Contract) error
	GetByID(ctx context.Context, id string) (*types.Contract, error)
	Update(ctx context.Context, contract *types.Contract) error
	Delete(ctx context.Context, id string) error

	ListByEmployer(ctx context.Context, employerID string, offset, limit int) ([]*types.Contract, int64, error)
	ListByTalent(ctx context.Context, talentID string, offset, limit int) ([]*types.Contract, int64, error)
	ListByStatus(ctx context.Context, status types.ContractStatus, offset, limit int) ([]*types.Contract, int64, error)
	UpdateStatus(ctx context.Context, id string, status types.ContractStatus) error
}

// GormContractRepository implements ContractRepository using GORM
type GormContractRepository struct {
	db *gorm.DB
}

// NewGormContractRepository creates a new GORM contract repository
func NewGormContractRepository(db *gorm.DB) *GormContractRepository {
	return &GormContractRepository{db: db}
}

// Create creates a new contract
func (r *GormContractRepository) Create(ctx context.Context, contract *types.Contract) error {
	return r.db.WithContext(ctx).Create(contract).Error
}

// GetByID gets a contract by ID
func (r *GormContractRepository) GetByID(ctx context.Context, id string) (*types.Contract, error) {
	var contract types.Contract
	err := r.db.WithContext(ctx).
		Preload("Milestones").
		First(&contract, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &contract, err
}

// Update updates a contract
func (r *GormContractRepository) Update(ctx context.Context, contract *types.Contract) error {
	return r.db.WithContext(ctx).Save(contract).Error
}

// Delete deletes a contract
func (r *GormContractRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Contract{}, "id = ?", id).Error
}

// ListByEmployer lists contracts by employer
func (r *GormContractRepository) ListByEmployer(ctx context.Context, employerID string, offset, limit int) ([]*types.Contract, int64, error) {
	var contracts []*types.Contract
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Contract{}).Where("employer_id = ?", employerID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&contracts).Error; err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

// ListByTalent lists contracts by talent
func (r *GormContractRepository) ListByTalent(ctx context.Context, talentID string, offset, limit int) ([]*types.Contract, int64, error) {
	var contracts []*types.Contract
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Contract{}).Where("talent_id = ?", talentID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&contracts).Error; err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

// ListByStatus lists contracts by status
func (r *GormContractRepository) ListByStatus(ctx context.Context, status types.ContractStatus, offset, limit int) ([]*types.Contract, int64, error) {
	var contracts []*types.Contract
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Contract{}).Where("status = ?", status)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&contracts).Error; err != nil {
		return nil, 0, err
	}

	return contracts, total, nil
}

// UpdateStatus updates contract status
func (r *GormContractRepository) UpdateStatus(ctx context.Context, id string, status types.ContractStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}

	if status == types.ContractStatusActive {
		now := time.Now()
		updates["employer_signed_at"] = &now
		updates["talent_signed_at"] = &now
	} else if status == types.ContractStatusCompleted {
		now := time.Now()
		updates["completed_at"] = &now
	} else if status == types.ContractStatusCancelled {
		now := time.Now()
		updates["cancelled_at"] = &now
	}

	return r.db.WithContext(ctx).Model(&types.Contract{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// MilestoneRepository defines the interface for milestone data access
type MilestoneRepository interface {
	Create(ctx context.Context, milestone *types.Milestone) error
	GetByID(ctx context.Context, id string) (*types.Milestone, error)
	Update(ctx context.Context, milestone *types.Milestone) error
	Delete(ctx context.Context, id string) error

	ListByContract(ctx context.Context, contractID string) ([]*types.Milestone, error)
	UpdateStatus(ctx context.Context, id string, status types.MilestoneStatus) error
}

// GormMilestoneRepository implements MilestoneRepository using GORM
type GormMilestoneRepository struct {
	db *gorm.DB
}

// NewGormMilestoneRepository creates a new GORM milestone repository
func NewGormMilestoneRepository(db *gorm.DB) *GormMilestoneRepository {
	return &GormMilestoneRepository{db: db}
}

// Create creates a new milestone
func (r *GormMilestoneRepository) Create(ctx context.Context, milestone *types.Milestone) error {
	return r.db.WithContext(ctx).Create(milestone).Error
}

// GetByID gets a milestone by ID
func (r *GormMilestoneRepository) GetByID(ctx context.Context, id string) (*types.Milestone, error) {
	var milestone types.Milestone
	err := r.db.WithContext(ctx).First(&milestone, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &milestone, err
}

// Update updates a milestone
func (r *GormMilestoneRepository) Update(ctx context.Context, milestone *types.Milestone) error {
	return r.db.WithContext(ctx).Save(milestone).Error
}

// Delete deletes a milestone
func (r *GormMilestoneRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Milestone{}, "id = ?", id).Error
}

// ListByContract lists milestones by contract
func (r *GormMilestoneRepository) ListByContract(ctx context.Context, contractID string) ([]*types.Milestone, error) {
	var milestones []*types.Milestone
	err := r.db.WithContext(ctx).
		Where("contract_id = ?", contractID).
		Order("created_at ASC").
		Find(&milestones).Error
	return milestones, err
}

// UpdateStatus updates milestone status
func (r *GormMilestoneRepository) UpdateStatus(ctx context.Context, id string, status types.MilestoneStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}

	now := time.Now()
	switch status {
	case types.MilestoneStatusSubmitted:
		updates["submitted_at"] = &now
	case types.MilestoneStatusApproved, types.MilestoneStatusRejected:
		updates["reviewed_at"] = &now
	case types.MilestoneStatusPaid:
		updates["paid_at"] = &now
		updates["completed_at"] = &now
	}

	return r.db.WithContext(ctx).Model(&types.Milestone{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// Repository combines all repositories
type Repository struct {
	db          *gorm.DB
	Talent      TalentRepository
	Project     ProjectRepository
	Application ApplicationRepository
	Contract    ContractRepository
	Milestone   MilestoneRepository
}

// New creates a new repository with all GORM implementations
func New(db *gorm.DB) *Repository {
	return &Repository{
		db:          db,
		Talent:      NewGormTalentRepository(db),
		Project:     NewGormProjectRepository(db),
		Application: NewGormApplicationRepository(db),
		Contract:    NewGormContractRepository(db),
		Milestone:   NewGormMilestoneRepository(db),
	}
}

// EnsureTables creates the necessary tables if they don't exist
func (r *Repository) EnsureTables() error {
	return r.db.AutoMigrate(
		&types.Talent{},
		&types.Experience{},
		&types.Education{},
		&types.PortfolioProject{},
		&types.Application{},
		&types.Contract{},
		&types.Milestone{},
	)
}

// Transaction executes a function within a database transaction
func (r *Repository) Transaction(ctx context.Context, fn func(*Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := New(tx)
		return fn(txRepo)
	})
}
