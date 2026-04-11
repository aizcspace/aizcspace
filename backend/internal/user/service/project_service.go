// Package service provides business logic for user-related operations
package service

import (
	"context"
)

// UserService provides user-related operations
type UserService struct {
	projectRepo ProjectRepository
}

// ProjectRepository defines the interface for project data access
type ProjectRepository interface {
	CountByOwner(ctx context.Context, ownerID string) (int64, error)
	CountByOwnerAndStatus(ctx context.Context, ownerID string, status string) (int64, error)
}

// NewUserService creates a new user service
func NewUserService(projectRepo ProjectRepository) *UserService {
	return &UserService{
		projectRepo: projectRepo,
	}
}

// CountByOwner returns the total count of projects owned by a user
func (s *UserService) CountByOwner(ctx interface{}, ownerID string) (int64, error) {
	// Type assert context
	c, ok := ctx.(context.Context)
	if !ok {
		c = context.Background()
	}
	return s.projectRepo.CountByOwner(c, ownerID)
}

// CountByOwnerAndStatus returns the count of projects by owner and status
func (s *UserService) CountByOwnerAndStatus(ctx interface{}, ownerID string, status string) (int64, error) {
	// Type assert context
	c, ok := ctx.(context.Context)
	if !ok {
		c = context.Background()
	}
	return s.projectRepo.CountByOwnerAndStatus(c, ownerID, status)
}
