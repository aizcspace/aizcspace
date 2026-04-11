# GAAS Platform Phase 2 API Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Implement core backend APIs for Projects, Workflow, and Knowledge modules to make the Dashboard and Console features fully functional.

**Architecture:** Build RESTful APIs following DDD principles with clean separation between domain models, repository layer, service layer, and HTTP handlers. Each module is independent with its own database schema and can be tested in isolation.

**Tech Stack:** Go 1.21+, Gin, GORM, PostgreSQL, Redis, JWT (Keycloak), Swagger

---

## Module 1: Projects API (3 days)

### Overview
Projects API manages user projects with GitLab integration. This is the first priority because the Dashboard page depends on it.

### Database Schema

```sql
-- projects table
CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100),
    status VARCHAR(50) DEFAULT 'pending',
    owner_id VARCHAR(255) NOT NULL,
    gitlab_project_id BIGINT,
    gitlab_repo_url VARCHAR(500),
    default_branch VARCHAR(100) DEFAULT 'main',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- project_members table
CREATE TABLE project_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
    keycloak_id VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'member',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(project_id, keycloak_id)
);

-- Create indexes
CREATE INDEX idx_projects_owner ON projects(owner_id);
CREATE INDEX idx_projects_status ON projects(status);
CREATE INDEX idx_project_members_project ON project_members(project_id);
```

### Task 1.1: Create Project Domain Model

**Files:**
- Create: `backend/internal/projects/domain/project.go`
- Create: `backend/internal/projects/domain/member.go`

**Step 1: Write the domain model**

```go
// backend/internal/projects/domain/project.go
package domain

import (
	"time"
	"github.com/google/uuid"
)

type Project struct {
	ID              uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name            string     `json:"name" gorm:"not null"`
	Description     *string    `json:"description"`
	Category        *string    `json:"category"`
	Status          string     `json:"status" gorm:"default:'pending'"`
	OwnerID         string     `json:"owner_id" gorm:"not null;index"`
	GitlabProjectID *int64     `json:"gitlab_project_id"`
	GitlabRepoURL   *string    `json:"gitlab_repo_url"`
	DefaultBranch   string     `json:"default_branch" gorm:"default:'main'"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	Members         []Member   `json:"members,omitempty" gorm:"foreignKey:ProjectID"`
}

type Member struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ProjectID  uuid.UUID `json:"project_id" gorm:"not null;index"`
	KeycloakID string    `json:"keycloak_id" gorm:"not null"`
	Role       string    `json:"role" gorm:"default:'member'"`
	CreatedAt  time.Time `json:"created_at"`
}
```

**Step 2: Commit**

```bash
git add backend/internal/projects/domain/
git commit -m "feat(projects): add project and member domain models"
```

### Task 1.2: Create Project Repository Interface and Implementation

**Files:**
- Create: `backend/internal/projects/repository/repository.go`
- Create: `backend/internal/projects/repository/gorm.go`

**Step 1: Write repository interface**

```go
// backend/internal/projects/repository/repository.go
package repository

import (
	"context"
	"gaas-platform/backend/internal/projects/domain"
	"github.com/google/uuid"
)

type Repository interface {
	// Project operations
	Create(ctx context.Context, project *domain.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	ListByOwner(ctx context.Context, ownerID string, page, limit int) ([]domain.Project, int64, error)
	Update(ctx context.Context, project *domain.Project) error
	Delete(ctx context.Context, id uuid.UUID) error

	// Member operations
	AddMember(ctx context.Context, member *domain.Member) error
	RemoveMember(ctx context.Context, projectID uuid.UUID, keycloakID string) error
	ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.Member, error)
}
```

**Step 2: Write GORM implementation**

```go
// backend/internal/projects/repository/gorm.go
package repository

import (
	"context"
	"gaas-platform/backend/internal/projects/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) Create(ctx context.Context, project *domain.Project) error {
	return r.db.WithContext(ctx).Create(project).Error
}

func (r *GormRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	var project domain.Project
	err := r.db.WithContext(ctx).Preload("Members").First(&project, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

func (r *GormRepository) ListByOwner(ctx context.Context, ownerID string, page, limit int) ([]domain.Project, int64, error) {
	var projects []domain.Project
	var total int64

	offset := (page - 1) * limit

	err := r.db.WithContext(ctx).Model(&domain.Project{}).Where("owner_id = ?", ownerID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("owner_id = ?", ownerID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&projects).Error

	return projects, total, err
}

func (r *GormRepository) Update(ctx context.Context, project *domain.Project) error {
	return r.db.WithContext(ctx).Save(project).Error
}

func (r *GormRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Project{}, "id = ?", id).Error
}

func (r *GormRepository) AddMember(ctx context.Context, member *domain.Member) error {
	return r.db.WithContext(ctx).Create(member).Error
}

func (r *GormRepository) RemoveMember(ctx context.Context, projectID uuid.UUID, keycloakID string) error {
	return r.db.WithContext(ctx).Where("project_id = ? AND keycloak_id = ?", projectID, keycloakID).
		Delete(&domain.Member{}).Error
}

func (r *GormRepository) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.Member, error) {
	var members []domain.Member
	err := r.db.WithContext(ctx).Where("project_id = ?", projectID).Find(&members).Error
	return members, err
}
```

**Step 3: Commit**

```bash
git add backend/internal/projects/repository/
git commit -m "feat(projects): add repository layer with GORM implementation"
```

### Task 1.3: Create Project Service Layer

**Files:**
- Create: `backend/internal/projects/service/service.go`

**Step 1: Write service layer**

```go
// backend/internal/projects/service/service.go
package service

import (
	"context"
	"gaas-platform/backend/internal/projects/domain"
	"gaas-platform/backend/internal/projects/repository"
	"github.com/google/uuid"
)

type Service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateProject(ctx context.Context, req *CreateProjectRequest) (*domain.Project, error) {
	project := &domain.Project{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		OwnerID:         req.OwnerID,
		GitlabProjectID: req.GitlabProjectID,
		GitlabRepoURL:   req.GitlabRepoURL,
		DefaultBranch:   req.DefaultBranch,
	}

	if project.DefaultBranch == "" {
		project.DefaultBranch = "main"
	}

	err := s.repo.Create(ctx, project)
	return project, err
}

type CreateProjectRequest struct {
	Name            string
	Description     *string
	Category        *string
	OwnerID         string
	GitlabProjectID *int64
	GitlabRepoURL   *string
	DefaultBranch   string
}

func (s *Service) GetProject(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListProjects(ctx context.Context, ownerID string, page, limit int) ([]domain.Project, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.ListByOwner(ctx, ownerID, page, limit)
}

func (s *Service) UpdateProject(ctx context.Context, id uuid.UUID, req *UpdateProjectRequest) (*domain.Project, error) {
	project, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		project.Name = req.Name
	}
	if req.Description != nil {
		project.Description = req.Description
	}
	if req.Category != nil {
		project.Category = req.Category
	}
	if req.Status != "" {
		project.Status = req.Status
	}
	if req.GitlabProjectID != nil {
		project.GitlabProjectID = req.GitlabProjectID
	}
	if req.GitlabRepoURL != nil {
		project.GitlabRepoURL = req.GitlabRepoURL
	}
	if req.DefaultBranch != "" {
		project.DefaultBranch = req.DefaultBranch
	}

	err = s.repo.Update(ctx, project)
	return project, err
}

type UpdateProjectRequest struct {
	Name            string
	Description     *string
	Category        *string
	Status          string
	GitlabProjectID *int64
	GitlabRepoURL   *string
	DefaultBranch   string
}

func (s *Service) DeleteProject(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) AddMember(ctx context.Context, projectID uuid.UUID, keycloakID, role string) (*domain.Member, error) {
	member := &domain.Member{
		ProjectID:  projectID,
		KeycloakID: keycloakID,
		Role:       role,
	}
	if member.Role == "" {
		member.Role = "member"
	}
	err := s.repo.AddMember(ctx, member)
	return member, err
}

func (s *Service) RemoveMember(ctx context.Context, projectID uuid.UUID, keycloakID string) error {
	return s.repo.RemoveMember(ctx, projectID, keycloakID)
}

func (s *Service) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.Member, error) {
	return s.repo.ListMembers(ctx, projectID)
}
```

**Step 2: Commit**

```bash
git add backend/internal/projects/service/
git commit -m "feat(projects): add service layer with business logic"
```

### Task 1.4: Create HTTP Handlers

**Files:**
- Create: `backend/internal/projects/api/handler.go`
- Create: `backend/internal/projects/api/dto.go`

**Step 1: Write DTOs**

```go
// backend/internal/projects/api/dto.go
package api

import (
	"gaas-platform/backend/internal/projects/domain"
	"github.com/google/uuid"
)

// Requests
type CreateProjectRequest struct {
	Name            string  `json:"name" binding:"required"`
	Description     *string `json:"description"`
	Category        *string `json:"category"`
	GitlabProjectID *int64  `json:"gitlab_project_id"`
	GitlabRepoURL   *string `json:"gitlab_repo_url"`
	DefaultBranch   string  `json:"default_branch"`
}

type UpdateProjectRequest struct {
	Name            string  `json:"name"`
	Description     *string `json:"description"`
	Category        *string `json:"category"`
	Status          string  `json:"status"`
	GitlabProjectID *int64  `json:"gitlab_project_id"`
	GitlabRepoURL   *string `json:"gitlab_repo_url"`
	DefaultBranch   string  `json:"default_branch"`
}

type AddMemberRequest struct {
	KeycloakID string `json:"keycloak_id" binding:"required"`
	Role       string `json:"role"`
}

// Responses
type ProjectResponse struct {
	ID              uuid.UUID        `json:"id"`
	Name            string           `json:"name"`
	Description     *string          `json:"description"`
	Category        *string          `json:"category"`
	Status          string           `json:"status"`
	OwnerID         string           `json:"owner_id"`
	GitlabProjectID *int64           `json:"gitlab_project_id"`
	GitlabRepoURL   *string          `json:"gitlab_repo_url"`
	DefaultBranch   string           `json:"default_branch"`
	CreatedAt       string           `json:"created_at"`
	UpdatedAt       string           `json:"updated_at"`
	Members         []MemberResponse `json:"members,omitempty"`
}

type MemberResponse struct {
	ID         uuid.UUID `json:"id"`
	KeycloakID string    `json:"keycloak_id"`
	Role       string    `json:"role"`
	CreatedAt  string    `json:"created_at"`
}

type ListProjectsResponse struct {
	Items []ProjectResponse `json:"items"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
	Total int64             `json:"total"`
}

// Mappers
func ToProjectResponse(p *domain.Project) ProjectResponse {
	resp := ProjectResponse{
		ID:              p.ID,
		Name:            p.Name,
		Description:     p.Description,
		Category:        p.Category,
		Status:          p.Status,
		OwnerID:         p.OwnerID,
		GitlabProjectID: p.GitlabProjectID,
		GitlabRepoURL:   p.GitlabRepoURL,
		DefaultBranch:   p.DefaultBranch,
		CreatedAt:       p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:       p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if len(p.Members) > 0 {
		resp.Members = make([]MemberResponse, len(p.Members))
		for i, m := range p.Members {
			resp.Members[i] = ToMemberResponse(&m)
		}
	}

	return resp
}

func ToMemberResponse(m *domain.Member) MemberResponse {
	return MemberResponse{
		ID:         m.ID,
		KeycloakID: m.KeycloakID,
		Role:       m.Role,
		CreatedAt:  m.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
```

**Step 2: Write handler**

```go
// backend/internal/projects/api/handler.go
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/projects/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	projects := router.Group("/projects")
	{
		projects.GET("", h.ListProjects)
		projects.POST("", h.CreateProject)
		projects.GET("/:id", h.GetProject)
		projects.PUT("/:id", h.UpdateProject)
		projects.DELETE("/:id", h.DeleteProject)

		// Members
		projects.GET("/:id/members", h.ListMembers)
		projects.POST("/:id/members", h.AddMember)
		projects.DELETE("/:id/members/:keycloakId", h.RemoveMember)
	}
}

func (h *Handler) CreateProject(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context (set by auth middleware)
	ownerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	project, err := h.service.CreateProject(c.Request.Context(), &service.CreateProjectRequest{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		OwnerID:         ownerID.(string),
		GitlabProjectID: req.GitlabProjectID,
		GitlabRepoURL:   req.GitlabRepoURL,
		DefaultBranch:   req.DefaultBranch,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ToProjectResponse(project))
}

func (h *Handler) GetProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	project, err := h.service.GetProject(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	c.JSON(http.StatusOK, ToProjectResponse(project))
}

func (h *Handler) ListProjects(c *gin.Context) {
	ownerID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	projects, total, err := h.service.ListProjects(c.Request.Context(), ownerID.(string), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]ProjectResponse, len(projects))
	for i, p := range projects {
		items[i] = ToProjectResponse(&p)
	}

	c.JSON(http.StatusOK, ListProjectsResponse{
		Items: items,
		Page:  page,
		Limit: limit,
		Total: total,
	})
}

func (h *Handler) UpdateProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	var req UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := h.service.UpdateProject(c.Request.Context(), id, &service.UpdateProjectRequest{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		Status:          req.Status,
		GitlabProjectID: req.GitlabProjectID,
		GitlabRepoURL:   req.GitlabRepoURL,
		DefaultBranch:   req.DefaultBranch,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ToProjectResponse(project))
}

func (h *Handler) DeleteProject(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	if err := h.service.DeleteProject(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *Handler) ListMembers(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	members, err := h.service.ListMembers(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]MemberResponse, len(members))
	for i, m := range members {
		items[i] = ToMemberResponse(&m)
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *Handler) AddMember(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	var req AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	member, err := h.service.AddMember(c.Request.Context(), id, req.KeycloakID, req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ToMemberResponse(member))
}

func (h *Handler) RemoveMember(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid project id"})
		return
	}

	keycloakID := c.Param("keycloakId")
	if err := h.service.RemoveMember(c.Request.Context(), id, keycloakID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
```

**Step 3: Commit**

```bash
git add backend/internal/projects/api/
git commit -m "feat(projects): add HTTP handlers and DTOs"
```

### Task 1.5: Register Routes in Main Server

**Files:**
- Modify: `backend/cmd/server/main.go`

**Step 1: Add imports and register routes**

```go
// Add to imports
import (
	// ... existing imports
	"gaas-platform/backend/internal/projects/api"
	"gaas-platform/backend/internal/projects/repository"
	"gaas-platform/backend/internal/projects/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// In main function, add after keycloak client initialization:
func main() {
	// ... existing code

	// Initialize database
	db, err := gorm.Open(postgres.Open(getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/gaas?sslmode=disable")), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate project models
	db.AutoMigrate(&domain.Project{}, &domain.Member{})

	// Initialize project module
	projectRepo := repository.NewGormRepository(db)
	projectService := service.NewService(projectRepo)
	projectHandler := api.NewHandler(projectService)

	// Register routes
	v1 := router.Group("/api/v1")
	{
		// ... existing routes
		projectHandler.RegisterRoutes(v1)
	}
}
```

**Step 2: Commit**

```bash
git add backend/cmd/server/main.go
git commit -m "feat(projects): register project routes in main server"
```

### Task 1.6: Create User Header API

**Files:**
- Create: `backend/internal/user/api/handler.go`

**Step 1: Write handler**

```go
// backend/internal/user/api/handler.go
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	projectService interface {
		CountByOwner(ctx context.Context, ownerID string) (int64, error)
	}
}

func NewHandler(projectService interface {
	CountByOwner(ctx context.Context, ownerID string) (int64, error)
}) *Handler {
	return &Handler{projectService: projectService}
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/user/header", h.GetUserHeader)
}

func (h *Handler) GetUserHeader(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Get project counts
	total, _ := h.projectService.CountByOwner(c.Request.Context(), userID.(string))

	c.JSON(http.StatusOK, gin.H{
		"projects": gin.H{
			"total": total,
		},
		"wallet": gin.H{
			"balance":  0,
			"currency": "AIZC",
		},
		"system": gin.H{
			"gpuAvailable": true,
		},
	})
}
```

**Step 2: Add CountByOwner to repository**

```go
// Add to backend/internal/projects/repository/gorm.go
func (r *GormRepository) CountByOwner(ctx context.Context, ownerID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Project{}).Where("owner_id = ?", ownerID).Count(&count).Error
	return count, err
}
```

**Step 3: Commit**

```bash
git add backend/internal/user/
git commit -m "feat(user): add user header API for dashboard"
```

---

## Module 2: Workflow API (7 days)

### Overview
Workflow API manages workflow definitions and executions. This is a core differentiating feature of GAAS Platform.

### Database Schema

```sql
-- workflows table
CREATE TABLE workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    owner_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) DEFAULT 'draft',
    nodes JSONB NOT NULL DEFAULT '[]',
    edges JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- workflow_executions table
CREATE TABLE workflow_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID REFERENCES workflows(id) ON DELETE CASCADE,
    status VARCHAR(50) DEFAULT 'pending',
    input JSONB,
    output JSONB,
    error_message TEXT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- execution_logs table
CREATE TABLE execution_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    execution_id UUID REFERENCES workflow_executions(id) ON DELETE CASCADE,
    node_id VARCHAR(255) NOT NULL,
    level VARCHAR(20) NOT NULL,
    message TEXT NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_workflows_owner ON workflows(owner_id);
CREATE INDEX idx_workflow_executions_workflow ON workflow_executions(workflow_id);
CREATE INDEX idx_execution_logs_execution ON execution_logs(execution_id);
```

### Task 2.1: Create Workflow Domain Models

**Files:**
- Create: `backend/internal/workflow/domain/workflow.go`
- Create: `backend/internal/workflow/domain/execution.go`

**Step 1: Write domain models**

```go
// backend/internal/workflow/domain/workflow.go
package domain

import (
	"time"
	"github.com/google/uuid"
)

type Workflow struct {
	ID          uuid.UUID       `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name        string          `json:"name" gorm:"not null"`
	Description *string         `json:"description"`
	OwnerID     string          `json:"owner_id" gorm:"not null;index"`
	Status      string          `json:"status" gorm:"default:'draft'"` // draft, active, archived
	Nodes       []WorkflowNode  `json:"nodes" gorm:"foreignKey:WorkflowID"`
	Edges       []WorkflowEdge  `json:"edges" gorm:"foreignKey:WorkflowID"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type WorkflowNode struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	WorkflowID uuid.UUID `json:"workflow_id" gorm:"not null;index"`
	NodeID     string    `json:"node_id" gorm:"not null"` // React Flow node ID
	Type       string    `json:"type" gorm:"not null"`    // llm, code, condition, etc.
	PositionX  float64   `json:"position_x"`
	PositionY  float64   `json:"position_y"`
	Data       string    `json:"data" gorm:"type:jsonb"` // Node configuration
}

type WorkflowEdge struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	WorkflowID uuid.UUID `json:"workflow_id" gorm:"not null;index"`
	EdgeID     string    `json:"edge_id" gorm:"not null"`
	Source     string    `json:"source" gorm:"not null"`
	Target     string    `json:"target" gorm:"not null"`
	Label      *string   `json:"label"`
}
```

```go
// backend/internal/workflow/domain/execution.go
package domain

import (
	"time"
	"github.com/google/uuid"
)

type ExecutionStatus string

const (
	ExecutionPending   ExecutionStatus = "pending"
	ExecutionRunning   ExecutionStatus = "running"
	ExecutionCompleted ExecutionStatus = "completed"
	ExecutionFailed    ExecutionStatus = "failed"
	ExecutionStopped   ExecutionStatus = "stopped"
)

type WorkflowExecution struct {
	ID            uuid.UUID       `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	WorkflowID    uuid.UUID       `json:"workflow_id" gorm:"not null;index"`
	Status        ExecutionStatus `json:"status" gorm:"default:'pending'"`
	Input         *string         `json:"input" gorm:"type:jsonb"`
	Output        *string         `json:"output" gorm:"type:jsonb"`
	ErrorMessage  *string         `json:"error_message"`
	StartedAt     *time.Time      `json:"started_at"`
	CompletedAt   *time.Time      `json:"completed_at"`
	CreatedAt     time.Time       `json:"created_at"`
	Logs          []ExecutionLog  `json:"logs,omitempty" gorm:"foreignKey:ExecutionID"`
}

type ExecutionLog struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ExecutionID uuid.UUID `json:"execution_id" gorm:"not null;index"`
	NodeID      string    `json:"node_id" gorm:"not null"`
	Level       string    `json:"level" gorm:"not null"` // info, warn, error
	Message     string    `json:"message" gorm:"not null"`
	Metadata    *string   `json:"metadata" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
}
```

**Step 2: Commit**

```bash
git add backend/internal/workflow/domain/
git commit -m "feat(workflow): add workflow and execution domain models"
```

### Task 2.2-2.7: [Similar structure for repository, service, handlers]

[Continue with similar detailed steps for Workflow CRUD, Execution engine, and Knowledge API...]

---

## Testing Strategy

### Unit Tests
Each module should have corresponding test files:
- `*_test.go` for each `*.go` file
- Use testify/assert for assertions
- Mock external dependencies

### Integration Tests
- Test database operations with testcontainers
- Test HTTP endpoints with httptest
- Test service layer with real repositories

### API Testing
Use the api-tester skill to verify endpoints:
```bash
# Test projects API
GET http://localhost:8084/api/v1/projects
Authorization: Bearer <token>

# Create project
POST http://localhost:8084/api/v1/projects
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "Test Project",
  "description": "A test project"
}
```

---

## Deployment Checklist

- [ ] Database migrations applied
- [ ] Environment variables configured
- [ ] API documentation generated (Swagger)
- [ ] Health check endpoints working
- [ ] Authentication middleware active
- [ ] Rate limiting configured
- [ ] Logging configured
- [ ] Monitoring alerts set up

---

**Estimated Timeline:**
- Week 1: Projects API (3 days) + Workflow CRUD (2 days)
- Week 2: Workflow Execution (3 days) + Knowledge API (2 days)

**Next Steps:**
1. Start with Task 1.1 (Project Domain Model)
2. Use subagent-driven-development for parallel task execution
3. Run verification after each module
