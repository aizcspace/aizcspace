// Package service provides business logic for the talent module
package service

import (
	"context"

	"gaas-platform/backend/internal/talent/repository"
	"gaas-platform/backend/internal/talent/types"
)

// MatchingService handles AI matching business logic
type MatchingService struct {
	repo *repository.Repository
}

// NewMatchingService creates a new matching service
func NewMatchingService(repo *repository.Repository) *MatchingService {
	return &MatchingService{repo: repo}
}

// MatchResult represents a matching result
type MatchResult struct {
	ProjectID  string  `json:"project_id"`
	ResumeID   string  `json:"resume_id"`
	Score      float64 `json:"score"`
	Status     string  `json:"status"`
}

// ListMatches lists all matches for a user
func (s *MatchingService) ListMatches(ctx context.Context, userID string, offset, limit int) ([]*MatchResult, int64, error) {
	// Get all projects owned by the user
	projects, _, err := s.repo.Project.ListByEmployer(ctx, userID, 0, 1000)
	if err != nil {
		return nil, 0, err
	}

	var matches []*MatchResult
	for _, p := range projects {
		apps, _, err := s.repo.Application.ListByProject(ctx, p.ID, offset, limit)
		if err != nil {
			continue
		}
		for _, app := range apps {
			talent, _ := s.repo.Talent.GetByID(ctx, app.TalentID)
			var score float64
			if talent != nil {
				score = talent.CalculateMatchScore(p.RequiredSkills)
			}
			matches = append(matches, &MatchResult{
				ProjectID: p.ID,
				ResumeID:  app.TalentID,
				Score:     score,
				Status:    string(app.Status),
			})
		}
	}
	return matches, int64(len(matches)), nil
}

// AcceptMatch accepts a match and creates a hire record
func (s *MatchingService) AcceptMatch(ctx context.Context, projectID, talentID string) error {
	// Update application status to accepted
	apps, _, err := s.repo.Application.ListByProject(ctx, projectID, 0, 1000)
	if err != nil {
		return err
	}
	for _, app := range apps {
		if app.TalentID == talentID {
			app.Status = types.ApplicationStatusAccepted
			return s.repo.Application.Update(ctx, app)
		}
	}
	return nil
}

// RejectMatch rejects a match
func (s *MatchingService) RejectMatch(ctx context.Context, projectID, talentID string) error {
	apps, _, err := s.repo.Application.ListByProject(ctx, projectID, 0, 1000)
	if err != nil {
		return err
	}
	for _, app := range apps {
		if app.TalentID == talentID {
			app.Status = types.ApplicationStatusRejected
			return s.repo.Application.Update(ctx, app)
		}
	}
	return nil
}

// RecommendTalents finds the best matching talents for a project
func (s *MatchingService) RecommendTalents(ctx context.Context, projectID string, limit int) ([]*types.Talent, error) {
	project, err := s.repo.Project.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	talents, _, err := s.repo.Talent.SearchBySkills(ctx, project.RequiredSkills, 0, limit)
	if err != nil {
		return nil, err
	}

	return talents, nil
}
