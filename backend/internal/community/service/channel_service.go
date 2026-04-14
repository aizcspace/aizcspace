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

// ChannelService provides channel business logic
type ChannelService struct {
	store *store.Store
}

// NewChannelService creates a new channel service
func NewChannelService(store *store.Store) *ChannelService {
	return &ChannelService{store: store}
}

// CreateDefaultChannelsForProject creates default channels for a project
func (s *ChannelService) CreateDefaultChannelsForProject(ctx context.Context, teamID string) ([]*model.Channel, error) {
	channels := []struct {
		name        string
		displayName string
		description string
		purpose     string
	}{
		{"general", "综合讨论", "项目综合讨论区", "general"},
		{"announcements", "公告", "项目公告和更新", "announcements"},
		{"dev", "开发", "技术讨论和代码审查", "dev"},
		{"ai-workflow", "AI 工作流", "AI Agent 自动化工作流", "ai-workflow"},
	}

	var created []*model.Channel
	for _, ch := range channels {
		req := &model.CreateChannelRequest{
			TeamID:      teamID,
			Name:        ch.name,
			DisplayName: ch.displayName,
			Description: ch.description,
			Type:        "public",
			Purpose:     ch.purpose,
		}

		channel, err := s.CreateChannel(ctx, req, "system")
		if err != nil {
			return nil, fmt.Errorf("failed to create channel %s: %w", ch.name, err)
		}

		created = append(created, channel)
	}

	return created, nil
}

// CreateChannel creates a new channel
func (s *ChannelService) CreateChannel(ctx context.Context, req *model.CreateChannelRequest, creatorID string) (*model.Channel, error) {
	// Check if channel name already exists in team
	existing, _ := s.store.GetChannelByName(ctx, req.TeamID, req.Name)
	if existing != nil {
		return nil, errors.New("channel name already exists in this team")
	}

	// Create channel
	channel := &model.Channel{
		TeamID:      req.TeamID,
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		Type:        req.Type,
		Purpose:     req.Purpose,
		CategoryID:  req.CategoryID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.store.CreateChannel(ctx, channel); err != nil {
		return nil, fmt.Errorf("failed to create channel: %w", err)
	}

	// Add creator as admin
	member := &model.ChannelMember{
		ChannelID:    channel.ID,
		UserID:       creatorID,
		Role:         "admin",
		LastViewedAt: time.Now().Unix(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.store.AddChannelMember(ctx, member); err != nil {
		return nil, fmt.Errorf("failed to add channel member: %w", err)
	}

	return channel, nil
}

// GetChannel gets a channel by ID
func (s *ChannelService) GetChannel(ctx context.Context, channelID string) (*model.Channel, error) {
	return s.store.GetChannelByID(ctx, channelID)
}

// UpdateChannel updates a channel
func (s *ChannelService) UpdateChannel(ctx context.Context, channelID string, req *model.UpdateChannelRequest, userID string) (*model.Channel, error) {
	// Check permission
	if !s.IsChannelAdmin(ctx, channelID, userID) {
		return nil, errors.New("permission denied")
	}

	channel, err := s.store.GetChannelByID(ctx, channelID)
	if err != nil {
		return nil, err
	}

	if req.DisplayName != "" {
		channel.DisplayName = req.DisplayName
	}
	if req.Description != "" {
		channel.Description = req.Description
	}
	if req.Purpose != "" {
		channel.Purpose = req.Purpose
	}

	channel.UpdatedAt = time.Now()

	if err := s.store.UpdateChannel(ctx, channel); err != nil {
		return nil, err
	}

	return channel, nil
}

// DeleteChannel deletes a channel
func (s *ChannelService) DeleteChannel(ctx context.Context, channelID string, userID string) error {
	// Check permission
	if !s.IsChannelAdmin(ctx, channelID, userID) {
		return errors.New("permission denied")
	}

	return s.store.DeleteChannel(ctx, channelID)
}

// ListChannelsByTeam lists channels for a team
func (s *ChannelService) ListChannelsByTeam(ctx context.Context, teamID string) ([]*model.Channel, error) {
	return s.store.ListChannelsByTeam(ctx, teamID)
}

// ListChannelsByUser lists channels a user is a member of
func (s *ChannelService) ListChannelsByUser(ctx context.Context, userID string) ([]*model.Channel, error) {
	return s.store.ListChannelsByUser(ctx, userID)
}

// AddChannelMember adds a member to a channel
func (s *ChannelService) AddChannelMember(ctx context.Context, channelID, userID, role string, addedBy string) error {
	// Check permission
	if !s.IsChannelAdmin(ctx, channelID, addedBy) {
		return errors.New("permission denied")
	}

	// Check if already member
	_, err := s.store.GetChannelMember(ctx, channelID, userID)
	if err == nil {
		return errors.New("user is already a member")
	}

	member := &model.ChannelMember{
		ChannelID:    channelID,
		UserID:       userID,
		Role:         role,
		LastViewedAt: time.Now().Unix(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	return s.store.AddChannelMember(ctx, member)
}

// RemoveChannelMember removes a member from a channel
func (s *ChannelService) RemoveChannelMember(ctx context.Context, channelID, userID string, removedBy string) error {
	// Check permission
	if userID != removedBy && !s.IsChannelAdmin(ctx, channelID, removedBy) {
		return errors.New("permission denied")
	}

	return s.store.RemoveChannelMember(ctx, channelID, userID)
}

// MarkChannelAsRead marks a channel as read for a user
func (s *ChannelService) MarkChannelAsRead(ctx context.Context, channelID, userID string) error {
	member, err := s.store.GetChannelMember(ctx, channelID, userID)
	if err != nil {
		return err
	}

	member.LastViewedAt = time.Now().Unix()
	member.MentionCount = 0

	return s.store.UpdateChannelMember(ctx, member)
}

// GetUnreadCount gets unread count for a channel
func (s *ChannelService) GetUnreadCount(ctx context.Context, channelID, userID string) (int, int, error) {
	member, err := s.store.GetChannelMember(ctx, channelID, userID)
	if err != nil {
		return 0, 0, err
	}

	// Get total messages since last view
	// This is a simplified calculation - in production, query post count
	channel, err := s.store.GetChannelByID(ctx, channelID)
	if err != nil {
		return 0, 0, err
	}

	unread := channel.TotalMsgCount - int64(member.MsgCount)
	if unread < 0 {
		unread = 0
	}

	return int(unread), member.MentionCount, nil
}

// IsChannelMember checks if a user is a channel member
func (s *ChannelService) IsChannelMember(ctx context.Context, channelID, userID string) bool {
	_, err := s.store.GetChannelMember(ctx, channelID, userID)
	return err == nil
}

// IsChannelAdmin checks if a user is a channel admin
func (s *ChannelService) IsChannelAdmin(ctx context.Context, channelID, userID string) bool {
	member, err := s.store.GetChannelMember(ctx, channelID, userID)
	if err != nil {
		return false
	}
	return member.Role == "admin"
}

// ListChannelMembers lists members of a channel
func (s *ChannelService) ListChannelMembers(ctx context.Context, channelID string, page, pageSize int) ([]*model.ChannelMember, int64, error) {
	return s.store.ListChannelMembers(ctx, channelID, page, pageSize)
}

// CanUserAccessChannel checks if a user can access a channel
func (s *ChannelService) CanUserAccessChannel(ctx context.Context, channelID, userID string) bool {
	channel, err := s.store.GetChannelByID(ctx, channelID)
	if err != nil {
		return false
	}

	// Public channels are accessible to all team members
	if channel.Type == "public" {
		// Check if user is team member
		_, err := s.store.GetTeamMember(ctx, channel.TeamID, userID)
		return err == nil
	}

	// Private channels require membership
	return s.IsChannelMember(ctx, channelID, userID)
}
