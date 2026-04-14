// Package service provides business logic for community module
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gaas-platform/backend/internal/community/model"
	"gaas-platform/backend/internal/community/store"
)

// TeamService provides team business logic
type TeamService struct {
	store *store.Store
}

// NewTeamService creates a new team service
func NewTeamService(store *store.Store) *TeamService {
	return &TeamService{store: store}
}

// CreateTeam creates a new team
func (s *TeamService) CreateTeam(ctx context.Context, req *model.CreateTeamRequest, creatorID string) (*model.Team, error) {
	// Check if team name already exists
	existing, err := s.store.GetTeamByName(ctx, req.Name)
	if err == nil && existing != nil {
		return nil, errors.New("team name already exists")
	}

	// Create team
	team := &model.Team{
		Name:           req.Name,
		DisplayName:    req.DisplayName,
		Description:    req.Description,
		Type:           req.Type,
		ProjectID:      req.ProjectID,
		OrganizationID: req.OrganizationID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.store.CreateTeam(ctx, team); err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	// Add creator as admin
	member := &model.TeamMember{
		TeamID:    team.ID,
		UserID:    creatorID,
		Role:      "admin",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.AddTeamMember(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add team member: %w", err)
	}

	return team, nil
}

// CreateTeamForProject creates a team for a project (auto-created)
func (s *TeamService) CreateTeamForProject(ctx context.Context, projectID, projectName, projectSlug, description, orgID string) (*model.Team, error) {
	// Check if team already exists for this project
	existing, _ := s.store.GetTeamByProjectID(ctx, projectID)
	if existing != nil {
		return existing, nil
	}

	req := &model.CreateTeamRequest{
		Name:           fmt.Sprintf("project-%s", projectSlug),
		DisplayName:    projectName,
		Description:    description,
		Type:           "invite", // Project teams are invite-only by default
		ProjectID:      projectID,
		OrganizationID: orgID,
	}

	// Use project ID as creator (system)
	return s.CreateTeam(ctx, req, "system")
}

// GetTeam gets a team by ID
func (s *TeamService) GetTeam(ctx context.Context, teamID string) (*model.Team, error) {
	return s.store.GetTeamByID(ctx, teamID)
}

// GetTeamByProject gets a team by project ID
func (s *TeamService) GetTeamByProject(ctx context.Context, projectID string) (*model.Team, error) {
	return s.store.GetTeamByProjectID(ctx, projectID)
}

// UpdateTeam updates a team
func (s *TeamService) UpdateTeam(ctx context.Context, teamID string, req *model.UpdateTeamRequest, userID string) (*model.Team, error) {
	// Check permission
	if !s.IsTeamAdmin(ctx, teamID, userID) {
		return nil, errors.New("permission denied")
	}

	team, err := s.store.GetTeamByID(ctx, teamID)
	if err != nil {
		return nil, err
	}

	if req.DisplayName != "" {
		team.DisplayName = req.DisplayName
	}
	if req.Description != "" {
		team.Description = req.Description
	}
	if req.Type != "" {
		team.Type = req.Type
	}

	team.UpdatedAt = time.Now()

	if err := s.store.UpdateTeam(ctx, team); err != nil {
		return nil, err
	}

	return team, nil
}

// DeleteTeam deletes a team
func (s *TeamService) DeleteTeam(ctx context.Context, teamID string, userID string) error {
	// Check permission
	if !s.IsTeamAdmin(ctx, teamID, userID) {
		return errors.New("permission denied")
	}

	return s.store.DeleteTeam(ctx, teamID)
}

// ListTeams lists teams for an organization
func (s *TeamService) ListTeams(ctx context.Context, orgID string, page, pageSize int) ([]*model.Team, int64, error) {
	return s.store.ListTeams(ctx, orgID, page, pageSize)
}

// ListTeamsByUser lists teams a user is a member of
func (s *TeamService) ListTeamsByUser(ctx context.Context, userID string, page, pageSize int) ([]*model.Team, int64, error) {
	return s.store.ListTeamsByUser(ctx, userID, page, pageSize)
}

// AddTeamMember adds a member to a team
func (s *TeamService) AddTeamMember(ctx context.Context, teamID, userID, role string, addedBy string) error {
	// Check permission
	if !s.IsTeamAdmin(ctx, teamID, addedBy) {
		return errors.New("permission denied")
	}

	// Check if already member
	_, err := s.store.GetTeamMember(ctx, teamID, userID)
	if err == nil {
		return errors.New("user is already a member")
	}

	member := &model.TeamMember{
		TeamID:    teamID,
		UserID:    userID,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return s.store.AddTeamMember(ctx, member)
}

// RemoveTeamMember removes a member from a team
func (s *TeamService) RemoveTeamMember(ctx context.Context, teamID, userID string, removedBy string) error {
	// Check permission (can't remove self if admin)
	if userID == removedBy {
		return errors.New("cannot remove yourself")
	}

	if !s.IsTeamAdmin(ctx, teamID, removedBy) {
		return errors.New("permission denied")
	}

	return s.store.RemoveTeamMember(ctx, teamID, userID)
}

// IsTeamMember checks if a user is a team member
func (s *TeamService) IsTeamMember(ctx context.Context, teamID, userID string) bool {
	_, err := s.store.GetTeamMember(ctx, teamID, userID)
	return err == nil
}

// IsTeamAdmin checks if a user is a team admin
func (s *TeamService) IsTeamAdmin(ctx context.Context, teamID, userID string) bool {
	member, err := s.store.GetTeamMember(ctx, teamID, userID)
	if err != nil {
		return false
	}
	return member.Role == "admin"
}

// ListTeamMembers lists members of a team
func (s *TeamService) ListTeamMembers(ctx context.Context, teamID string, page, pageSize int) ([]*model.TeamMember, int64, error) {
	return s.store.ListTeamMembers(ctx, teamID, page, pageSize)
}

// GetTeamStats gets team statistics
func (s *TeamService) GetTeamStats(ctx context.Context, teamID string) (*model.TeamStats, error) {
	team, err := s.store.GetTeamByID(ctx, teamID)
	if err != nil {
		return nil, err
	}

	lastActivityAt, _ := s.store.GetLastPostTimeByTeam(ctx, teamID)

	return &model.TeamStats{
		TeamID:         team.ID,
		MemberCount:    team.MemberCount,
		ChannelCount:   team.ChannelCount,
		LastActivityAt: lastActivityAt,
	}, nil
}
