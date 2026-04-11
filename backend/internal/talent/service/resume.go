// Package service provides business logic for the talent module
package service

import (
	"context"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"
)

// ResumeService handles resume-related business logic
type ResumeService struct {
	repo *repository.Repository
}

// NewResumeService creates a new resume service
func NewResumeService(repo *repository.Repository) *ResumeService {
	return &ResumeService{repo: repo}
}

// CreateResume creates a new resume
func (s *ResumeService) CreateResume(ctx context.Context, resume *types.Resume) error {
	return s.repo.Talent.Create(ctx, &types.Talent{
		ID:    resume.ID,
		UserID: resume.UserID,
		Title:  resume.Title,
		// Skills and experience would be mapped appropriately
		Status: types.TalentStatusActive,
	})
}

// GetResume retrieves a resume by ID (using Talent as backing store)
func (s *ResumeService) GetResume(ctx context.Context, id string) (*types.Resume, error) {
	talent, err := s.repo.Talent.GetByID(ctx, id)
	if err != nil || talent == nil {
		return nil, err
	}
	return &types.Resume{
		ID:    talent.ID,
		UserID: talent.UserID,
		Title:  talent.Title,
		Status: string(talent.Status),
	}, nil
}

// ListResumes lists all resumes
func (s *ResumeService) ListResumes(ctx context.Context, offset, limit int) ([]*types.Resume, int64, error) {
	talents, total, err := s.repo.Talent.List(ctx, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	resumes := make([]*types.Resume, len(talents))
	for i, t := range talents {
		resumes[i] = &types.Resume{
			ID:     t.ID,
			UserID: t.UserID,
			Title:  t.Title,
			Status: string(t.Status),
		}
	}
	return resumes, total, nil
}

// UpdateResume updates a resume
func (s *ResumeService) UpdateResume(ctx context.Context, resume *types.Resume) error {
	talent, err := s.repo.Talent.GetByID(ctx, resume.ID)
	if err != nil {
		return err
	}
	talent.Title = resume.Title
	return s.repo.Talent.Update(ctx, talent)
}

// DeleteResume deletes a resume
func (s *ResumeService) DeleteResume(ctx context.Context, id string) error {
	return s.repo.Talent.Delete(ctx, id)
}
