// Package organization provides organization and team management for GAAS Platform
package organization

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Organization represents an organization
type Organization struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug" gorm:"uniqueIndex"`
	Description string    `json:"description"`
	Logo        string    `json:"logo"`
	OwnerID     string    `json:"owner_id" gorm:"index"`
	Status      string    `json:"status" gorm:"default:active"`
	Plan        string    `json:"plan" gorm:"default:free"`
	Settings    string    `json:"settings"` // JSON
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Member represents an organization member
type Member struct {
	ID             string    `json:"id" gorm:"primaryKey"`
	OrganizationID string    `json:"organization_id" gorm:"index"`
	UserID         string    `json:"user_id" gorm:"index"`
	Role           string    `json:"role"` // owner, admin, member
	Status         string    `json:"status" gorm:"default:active"`
	JoinedAt       time.Time `json:"joined_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Invitation represents an organization invitation
type Invitation struct {
	ID             string    `json:"id" gorm:"primaryKey"`
	OrganizationID string    `json:"organization_id"`
	Email          string    `json:"email"`
	Role           string    `json:"role"`
	Token          string    `json:"token" gorm:"uniqueIndex"`
	ExpiresAt      time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
}

// Repository defines organization repository interface
type Repository interface {
	// Organization
	Create(ctx context.Context, org *Organization) error
	GetByID(ctx context.Context, id string) (*Organization, error)
	GetBySlug(ctx context.Context, slug string) (*Organization, error)
	GetByOwner(ctx context.Context, ownerID string) ([]*Organization, error)
	Update(ctx context.Context, org *Organization) error
	Delete(ctx context.Context, id string) error

	// Member
	AddMember(ctx context.Context, member *Member) error
	GetMember(ctx context.Context, orgID, userID string) (*Member, error)
	GetMembers(ctx context.Context, orgID string) ([]*Member, error)
	UpdateMember(ctx context.Context, member *Member) error
	RemoveMember(ctx context.Context, orgID, userID string) error

	// Invitation
	CreateInvitation(ctx context.Context, inv *Invitation) error
	GetInvitationByToken(ctx context.Context, token string) (*Invitation, error)
	DeleteInvitation(ctx context.Context, id string) error
}

// GormRepository implements Repository using GORM
type GormRepository struct {
	db *gorm.DB
}

// NewGormRepository creates a new GormRepository
func NewGormRepository(db *gorm.DB) *Repository {
	repo := &GormRepository{db: db}
	var r Repository = repo
	return &r
}

// Create creates an organization
func (r *GormRepository) Create(ctx context.Context, org *Organization) error {
	return r.db.WithContext(ctx).Create(org).Error
}

// GetByID gets organization by ID
func (r *GormRepository) GetByID(ctx context.Context, id string) (*Organization, error) {
	var org Organization
	err := r.db.WithContext(ctx).First(&org, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

// GetBySlug gets organization by slug
func (r *GormRepository) GetBySlug(ctx context.Context, slug string) (*Organization, error) {
	var org Organization
	err := r.db.WithContext(ctx).First(&org, "slug = ?", slug).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}

// GetByOwner gets organizations by owner
func (r *GormRepository) GetByOwner(ctx context.Context, ownerID string) ([]*Organization, error) {
	var orgs []*Organization
	err := r.db.WithContext(ctx).Where("owner_id = ?", ownerID).Find(&orgs).Error
	return orgs, err
}

// Update updates an organization
func (r *GormRepository) Update(ctx context.Context, org *Organization) error {
	return r.db.WithContext(ctx).Save(org).Error
}

// Delete deletes an organization
func (r *GormRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Organization{}, "id = ?", id).Error
}

// AddMember adds a member to organization
func (r *GormRepository) AddMember(ctx context.Context, member *Member) error {
	return r.db.WithContext(ctx).Create(member).Error
}

// GetMember gets a member
func (r *GormRepository) GetMember(ctx context.Context, orgID, userID string) (*Member, error) {
	var member Member
	err := r.db.WithContext(ctx).First(&member, "organization_id = ? AND user_id = ?", orgID, userID).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// GetMembers gets all members of an organization
func (r *GormRepository) GetMembers(ctx context.Context, orgID string) ([]*Member, error) {
	var members []*Member
	err := r.db.WithContext(ctx).Where("organization_id = ?", orgID).Find(&members).Error
	return members, err
}

// UpdateMember updates a member
func (r *GormRepository) UpdateMember(ctx context.Context, member *Member) error {
	return r.db.WithContext(ctx).Save(member).Error
}

// RemoveMember removes a member
func (r *GormRepository) RemoveMember(ctx context.Context, orgID, userID string) error {
	return r.db.WithContext(ctx).Delete(&Member{}, "organization_id = ? AND user_id = ?", orgID, userID).Error
}

// CreateInvitation creates an invitation
func (r *GormRepository) CreateInvitation(ctx context.Context, inv *Invitation) error {
	return r.db.WithContext(ctx).Create(inv).Error
}

// GetInvitationByToken gets invitation by token
func (r *GormRepository) GetInvitationByToken(ctx context.Context, token string) (*Invitation, error) {
	var inv Invitation
	err := r.db.WithContext(ctx).First(&inv, "token = ?", token).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// DeleteInvitation deletes an invitation
func (r *GormRepository) DeleteInvitation(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Invitation{}, "id = ?", id).Error
}

// Service provides organization business logic
type Service struct {
	repo Repository
}

// NewService creates a new organization service
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// CreateOrganization creates a new organization
func (s *Service) CreateOrganization(ctx context.Context, name, slug, description, ownerID string) (*Organization, error) {
	org := &Organization{
		ID:          generateID(),
		Name:        name,
		Slug:        slug,
		Description: description,
		OwnerID:     ownerID,
		Status:      "active",
		Plan:        "free",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, org); err != nil {
		return nil, err
	}

	// Add owner as member
	member := &Member{
		ID:             generateID(),
		OrganizationID: org.ID,
		UserID:         ownerID,
		Role:           "owner",
		Status:         "active",
		JoinedAt:       time.Now(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	if err := s.repo.AddMember(ctx, member); err != nil {
		return nil, err
	}

	return org, nil
}

// GetOrganization gets organization by ID
func (s *Service) GetOrganization(ctx context.Context, id string) (*Organization, error) {
	return s.repo.GetByID(ctx, id)
}

// GetOrganizationBySlug gets organization by slug
func (s *Service) GetOrganizationBySlug(ctx context.Context, slug string) (*Organization, error) {
	return s.repo.GetBySlug(ctx, slug)
}

// UpdateOrganization updates organization
func (s *Service) UpdateOrganization(ctx context.Context, org *Organization) error {
	org.UpdatedAt = time.Now()
	return s.repo.Update(ctx, org)
}

// DeleteOrganization deletes organization
func (s *Service) DeleteOrganization(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// ListUserOrganizations lists organizations for a user
func (s *Service) ListUserOrganizations(ctx context.Context, userID string) ([]*Organization, error) {
	return s.repo.GetByOwner(ctx, userID)
}

// AddMember adds a member to organization
func (s *Service) AddMember(ctx context.Context, orgID, userID, role string) (*Member, error) {
	member := &Member{
		ID:             generateID(),
		OrganizationID: orgID,
		UserID:         userID,
		Role:           role,
		Status:         "active",
		JoinedAt:       time.Now(),
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.repo.AddMember(ctx, member); err != nil {
		return nil, err
	}

	return member, nil
}

// GetMembers gets all members of an organization
func (s *Service) GetMembers(ctx context.Context, orgID string) ([]*Member, error) {
	return s.repo.GetMembers(ctx, orgID)
}

// UpdateMemberRole updates member role
func (s *Service) UpdateMemberRole(ctx context.Context, orgID, userID, role string) error {
	member, err := s.repo.GetMember(ctx, orgID, userID)
	if err != nil {
		return err
	}

	member.Role = role
	member.UpdatedAt = time.Now()
	return s.repo.UpdateMember(ctx, member)
}

// RemoveMember removes a member from organization
func (s *Service) RemoveMember(ctx context.Context, orgID, userID string) error {
	return s.repo.RemoveMember(ctx, orgID, userID)
}

// CreateInvitation creates an invitation
func (s *Service) CreateInvitation(ctx context.Context, orgID, email, role string) (*Invitation, error) {
	inv := &Invitation{
		ID:             generateID(),
		OrganizationID: orgID,
		Email:          email,
		Role:           role,
		Token:          generateToken(),
		ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
		CreatedAt:      time.Now(),
	}

	if err := s.repo.CreateInvitation(ctx, inv); err != nil {
		return nil, err
	}

	return inv, nil
}

// AcceptInvitation accepts an invitation
func (s *Service) AcceptInvitation(ctx context.Context, token, userID string) error {
	inv, err := s.repo.GetInvitationByToken(ctx, token)
	if err != nil {
		return err
	}

	if time.Now().After(inv.ExpiresAt) {
		return context.DeadlineExceeded
	}

	// Add member
	_, err = s.AddMember(ctx, inv.OrganizationID, userID, inv.Role)
	if err != nil {
		return err
	}

	// Delete invitation
	return s.repo.DeleteInvitation(ctx, inv.ID)
}

// Handler handles organization HTTP requests
type Handler struct {
	service *Service
}

// NewHandler creates a new organization handler
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers organization routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	orgs := router.Group("/organizations")
	{
		orgs.POST("", h.CreateOrganization)
		orgs.GET("", h.ListOrganizations)
		orgs.GET("/:id", h.GetOrganization)
		orgs.PUT("/:id", h.UpdateOrganization)
		orgs.DELETE("/:id", h.DeleteOrganization)

		// Members
		orgs.GET("/:id/members", h.GetMembers)
		orgs.POST("/:id/members", h.AddMember)
		orgs.PUT("/:id/members/:user_id", h.UpdateMemberRole)
		orgs.DELETE("/:id/members/:user_id", h.RemoveMember)

		// Invitations
		orgs.POST("/:id/invitations", h.CreateInvitation)
		orgs.POST("/invitations/accept", h.AcceptInvitation)
	}
}

// CreateOrganizationRequest represents create organization request
type CreateOrganizationRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug" binding:"required"`
	Description string `json:"description"`
}

// CreateOrganization creates a new organization
func (h *Handler) CreateOrganization(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req CreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	org, err := h.service.CreateOrganization(c.Request.Context(), req.Name, req.Slug, req.Description, userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"code": 0, "data": org})
}

// ListOrganizations lists user organizations
func (h *Handler) ListOrganizations(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	orgs, err := h.service.ListUserOrganizations(c.Request.Context(), userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": orgs})
}

// GetOrganization gets organization by ID
func (h *Handler) GetOrganization(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id required"})
		return
	}

	org, err := h.service.GetOrganization(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": org})
}

// UpdateOrganization updates organization
func (h *Handler) UpdateOrganization(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id required"})
		return
	}

	var req Organization
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	org, err := h.service.GetOrganization(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	org.Name = req.Name
	org.Description = req.Description
	org.Logo = req.Logo

	if err := h.service.UpdateOrganization(c.Request.Context(), org); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": org})
}

// DeleteOrganization deletes organization
func (h *Handler) DeleteOrganization(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id required"})
		return
	}

	if err := h.service.DeleteOrganization(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "organization deleted"})
}

// GetMembers gets organization members
func (h *Handler) GetMembers(c *gin.Context) {
	orgID := c.Param("id")
	if orgID == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id required"})
		return
	}

	members, err := h.service.GetMembers(c.Request.Context(), orgID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "data": members})
}

// AddMemberRequest represents add member request
type AddMemberRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required"`
}

// AddMember adds a member to organization
func (h *Handler) AddMember(c *gin.Context) {
	orgID := c.Param("id")
	if orgID == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id required"})
		return
	}

	var req AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	member, err := h.service.AddMember(c.Request.Context(), orgID, req.UserID, req.Role)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"code": 0, "data": member})
}

// UpdateMemberRoleRequest represents update member role request
type UpdateMemberRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

// UpdateMemberRole updates member role
func (h *Handler) UpdateMemberRole(c *gin.Context) {
	orgID := c.Param("id")
	userID := c.Param("user_id")
	if orgID == "" || userID == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id and user id required"})
		return
	}

	var req UpdateMemberRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.UpdateMemberRole(c.Request.Context(), orgID, userID, req.Role); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "member role updated"})
}

// RemoveMember removes a member from organization
func (h *Handler) RemoveMember(c *gin.Context) {
	orgID := c.Param("id")
	userID := c.Param("user_id")
	if orgID == "" || userID == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id and user id required"})
		return
	}

	if err := h.service.RemoveMember(c.Request.Context(), orgID, userID); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "member removed"})
}

// CreateInvitationRequest represents create invitation request
type CreateInvitationRequest struct {
	Email string `json:"email" binding:"required,email"`
	Role  string `json:"role" binding:"required"`
}

// CreateInvitation creates an invitation
func (h *Handler) CreateInvitation(c *gin.Context) {
	orgID := c.Param("id")
	if orgID == "" {
		c.JSON(400, gin.H{"code": 400, "message": "organization id required"})
		return
	}

	var req CreateInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	inv, err := h.service.CreateInvitation(c.Request.Context(), orgID, req.Email, req.Role)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(201, gin.H{"code": 0, "data": inv})
}

// AcceptInvitationRequest represents accept invitation request
type AcceptInvitationRequest struct {
	Token string `json:"token" binding:"required"`
}

// AcceptInvitation accepts an invitation
func (h *Handler) AcceptInvitation(c *gin.Context) {
	userID := c.GetString("userID")
	if userID == "" {
		c.JSON(401, gin.H{"code": 401, "message": "unauthorized"})
		return
	}

	var req AcceptInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if err := h.service.AcceptInvitation(c.Request.Context(), req.Token, userID); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 0, "message": "invitation accepted"})
}

// Module represents the organization module
type Module struct {
	db      *gorm.DB
	repo    Repository
	service *Service
	handler *Handler
}

// NewModule creates a new organization module
func NewModule(db *gorm.DB) *Module {
	// Auto-migrate
	db.AutoMigrate(&Organization{}, &Member{}, &Invitation{})

	// Initialize
	repo := NewGormRepository(db)
	service := NewService(*repo)
	handler := NewHandler(service)

	return &Module{
		db:      db,
		repo:    *repo,
		service: service,
		handler: handler,
	}
}

// RegisterRoutes registers organization routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// generateID generates a unique ID
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// generateToken generates a random token
func generateToken() string {
	return randomString(32)
}

// randomString generates a random string
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}
