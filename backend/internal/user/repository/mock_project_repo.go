// Package repository provides data access implementations for user module
package repository

import (
	"context"
)

// MockProjectRepository is a mock implementation of ProjectRepository for development/testing
type MockProjectRepository struct {
	projects map[string][]MockProject // ownerID -> projects
}

// MockProject represents a mock project
type MockProject struct {
	ID      string
	OwnerID string
	Status  string
	Name    string
}

// NewMockProjectRepository creates a new mock project repository
func NewMockProjectRepository() *MockProjectRepository {
	repo := &MockProjectRepository{
		projects: make(map[string][]MockProject),
	}

	// Add some mock data
	repo.projects["user_123"] = []MockProject{
		{ID: "proj_1", OwnerID: "user_123", Status: "approved", Name: "Project 1"},
		{ID: "proj_2", OwnerID: "user_123", Status: "approved", Name: "Project 2"},
		{ID: "proj_3", OwnerID: "user_123", Status: "approved", Name: "Project 3"},
		{ID: "proj_4", OwnerID: "user_123", Status: "approved", Name: "Project 4"},
		{ID: "proj_5", OwnerID: "user_123", Status: "approved", Name: "Project 5"},
		{ID: "proj_6", OwnerID: "user_123", Status: "pending", Name: "Project 6"},
		{ID: "proj_7", OwnerID: "user_123", Status: "pending", Name: "Project 7"},
		{ID: "proj_8", OwnerID: "user_123", Status: "pending", Name: "Project 8"},
		{ID: "proj_9", OwnerID: "user_123", Status: "draft", Name: "Project 9"},
		{ID: "proj_10", OwnerID: "user_123", Status: "draft", Name: "Project 10"},
	}

	return repo
}

// CountByOwner returns the total count of projects owned by a user
func (r *MockProjectRepository) CountByOwner(ctx context.Context, ownerID string) (int64, error) {
	projects, exists := r.projects[ownerID]
	if !exists {
		return 0, nil
	}
	return int64(len(projects)), nil
}

// CountByOwnerAndStatus returns the count of projects by owner and status
func (r *MockProjectRepository) CountByOwnerAndStatus(ctx context.Context, ownerID string, status string) (int64, error) {
	projects, exists := r.projects[ownerID]
	if !exists {
		return 0, nil
	}

	var count int64
	for _, project := range projects {
		if project.Status == status {
			count++
		}
	}
	return count, nil
}
