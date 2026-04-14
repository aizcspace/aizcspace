// Package store provides data access layer for community module
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gaas-platform/backend/internal/community/model"

	"gorm.io/gorm"
)

// Common errors
var (
	ErrNotFound = errors.New("not found")
	ErrExists   = errors.New("already exists")
)

// Store provides data access methods
type Store struct {
	db *gorm.DB
}

// NewStore creates a new store
func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

// AutoMigrate runs database migrations
func (s *Store) AutoMigrate() error {
	return s.db.AutoMigrate(
		&model.Team{},
		&model.TeamMember{},
		&model.Channel{},
		&model.ChannelMember{},
		&model.ChannelCategory{},
		&model.Post{},
		&model.Reaction{},
		&model.File{},
		&model.Thread{},
		&model.Bot{},
		&model.SlashCommand{},
		&model.IncomingWebhook{},
		&model.OutgoingWebhook{},
	)
}

// ==================== Team Store ====================

// CreateTeam creates a new team
func (s *Store) CreateTeam(ctx context.Context, team *model.Team) error {
	return s.db.WithContext(ctx).Create(team).Error
}

// GetTeamByID gets a team by ID
func (s *Store) GetTeamByID(ctx context.Context, id string) (*model.Team, error) {
	var team model.Team
	if err := s.db.WithContext(ctx).First(&team, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &team, nil
}

// GetTeamByName gets a team by name
func (s *Store) GetTeamByName(ctx context.Context, name string) (*model.Team, error) {
	var team model.Team
	if err := s.db.WithContext(ctx).First(&team, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &team, nil
}

// GetTeamByProjectID gets a team by project ID
func (s *Store) GetTeamByProjectID(ctx context.Context, projectID string) (*model.Team, error) {
	var team model.Team
	if err := s.db.WithContext(ctx).First(&team, "project_id = ?", projectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &team, nil
}

// UpdateTeam updates a team
func (s *Store) UpdateTeam(ctx context.Context, team *model.Team) error {
	return s.db.WithContext(ctx).Save(team).Error
}

// DeleteTeam soft deletes a team
func (s *Store) DeleteTeam(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&model.Team{}, "id = ?", id).Error
}

// ListTeams lists teams for an organization
func (s *Store) ListTeams(ctx context.Context, orgID string, page, pageSize int) ([]*model.Team, int64, error) {
	var teams []*model.Team
	var total int64

	db := s.db.WithContext(ctx).Model(&model.Team{}).Where("organization_id = ?", orgID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset((page - 1) * pageSize).Limit(pageSize).Find(&teams).Error; err != nil {
		return nil, 0, err
	}

	return teams, total, nil
}

// ListTeamsByUser lists teams a user is a member of
func (s *Store) ListTeamsByUser(ctx context.Context, userID string, page, pageSize int) ([]*model.Team, int64, error) {
	var teams []*model.Team
	var total int64

	db := s.db.WithContext(ctx).Model(&model.Team{}).
		Joins("JOIN community_team_members ON community_team_members.team_id = community_teams.id").
		Where("community_team_members.user_id = ?", userID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset((page - 1) * pageSize).Limit(pageSize).Find(&teams).Error; err != nil {
		return nil, 0, err
	}

	return teams, total, nil
}

// AddTeamMember adds a member to a team
func (s *Store) AddTeamMember(ctx context.Context, member *model.TeamMember) error {
	return s.db.WithContext(ctx).Create(member).Error
}

// GetTeamMember gets a team member
func (s *Store) GetTeamMember(ctx context.Context, teamID, userID string) (*model.TeamMember, error) {
	var member model.TeamMember
	if err := s.db.WithContext(ctx).Where("team_id = ? AND user_id = ?", teamID, userID).First(&member).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &member, nil
}

// UpdateTeamMember updates a team member
func (s *Store) UpdateTeamMember(ctx context.Context, member *model.TeamMember) error {
	return s.db.WithContext(ctx).Save(member).Error
}

// RemoveTeamMember removes a member from a team
func (s *Store) RemoveTeamMember(ctx context.Context, teamID, userID string) error {
	return s.db.WithContext(ctx).Where("team_id = ? AND user_id = ?", teamID, userID).Delete(&model.TeamMember{}).Error
}

// ListTeamMembers lists members of a team
func (s *Store) ListTeamMembers(ctx context.Context, teamID string, page, pageSize int) ([]*model.TeamMember, int64, error) {
	var members []*model.TeamMember
	var total int64

	db := s.db.WithContext(ctx).Where("team_id = ?", teamID)
	if err := db.Model(&model.TeamMember{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset((page - 1) * pageSize).Limit(pageSize).Find(&members).Error; err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

// ==================== Channel Store ====================

// CreateChannel creates a new channel
func (s *Store) CreateChannel(ctx context.Context, channel *model.Channel) error {
	return s.db.WithContext(ctx).Create(channel).Error
}

// GetChannelByID gets a channel by ID
func (s *Store) GetChannelByID(ctx context.Context, id string) (*model.Channel, error) {
	var channel model.Channel
	if err := s.db.WithContext(ctx).First(&channel, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &channel, nil
}

// GetChannelByName gets a channel by name within a team
func (s *Store) GetChannelByName(ctx context.Context, teamID, name string) (*model.Channel, error) {
	var channel model.Channel
	if err := s.db.WithContext(ctx).Where("team_id = ? AND name = ?", teamID, name).First(&channel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &channel, nil
}

// UpdateChannel updates a channel
func (s *Store) UpdateChannel(ctx context.Context, channel *model.Channel) error {
	return s.db.WithContext(ctx).Save(channel).Error
}

// DeleteChannel soft deletes a channel
func (s *Store) DeleteChannel(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&model.Channel{}, "id = ?", id).Error
}

// ListChannelsByTeam lists channels for a team
func (s *Store) ListChannelsByTeam(ctx context.Context, teamID string) ([]*model.Channel, error) {
	var channels []*model.Channel
	if err := s.db.WithContext(ctx).Where("team_id = ?", teamID).Find(&channels).Error; err != nil {
		return nil, err
	}
	return channels, nil
}

// ListChannelsByUser lists channels a user is a member of
func (s *Store) ListChannelsByUser(ctx context.Context, userID string) ([]*model.Channel, error) {
	var channels []*model.Channel
	if err := s.db.WithContext(ctx).
		Joins("JOIN community_channel_members ON community_channel_members.channel_id = community_channels.id").
		Where("community_channel_members.user_id = ?", userID).
		Find(&channels).Error; err != nil {
		return nil, err
	}
	return channels, nil
}

// AddChannelMember adds a member to a channel
func (s *Store) AddChannelMember(ctx context.Context, member *model.ChannelMember) error {
	return s.db.WithContext(ctx).Create(member).Error
}

// GetChannelMember gets a channel member
func (s *Store) GetChannelMember(ctx context.Context, channelID, userID string) (*model.ChannelMember, error) {
	var member model.ChannelMember
	if err := s.db.WithContext(ctx).Where("channel_id = ? AND user_id = ?", channelID, userID).First(&member).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &member, nil
}

// UpdateChannelMember updates a channel member
func (s *Store) UpdateChannelMember(ctx context.Context, member *model.ChannelMember) error {
	return s.db.WithContext(ctx).Save(member).Error
}

// RemoveChannelMember removes a member from a channel
func (s *Store) RemoveChannelMember(ctx context.Context, channelID, userID string) error {
	return s.db.WithContext(ctx).Where("channel_id = ? AND user_id = ?", channelID, userID).Delete(&model.ChannelMember{}).Error
}

// ListChannelMembers lists members of a channel
func (s *Store) ListChannelMembers(ctx context.Context, channelID string, page, pageSize int) ([]*model.ChannelMember, int64, error) {
	var members []*model.ChannelMember
	var total int64

	db := s.db.WithContext(ctx).Where("channel_id = ?", channelID)
	if err := db.Model(&model.ChannelMember{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Offset((page - 1) * pageSize).Limit(pageSize).Find(&members).Error; err != nil {
		return nil, 0, err
	}

	return members, total, nil
}

// ==================== Post Store ====================

// CreatePost creates a new post
func (s *Store) CreatePost(ctx context.Context, post *model.Post) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create post
		if err := tx.Create(post).Error; err != nil {
			return err
		}

		// Update channel last post time and count
		if err := tx.Model(&model.Channel{}).Where("id = ?", post.ChannelID).
			Updates(map[string]interface{}{
				"last_post_at":    post.CreateAt,
				"total_msg_count": gorm.Expr("total_msg_count + 1"),
			}).Error; err != nil {
			return err
		}

		// If this is a reply, update root post reply count
		if post.RootID != "" {
			if err := tx.Model(&model.Post{}).Where("id = ?", post.RootID).
				UpdateColumn("reply_count", gorm.Expr("reply_count + 1")).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetPostByID gets a post by ID
func (s *Store) GetPostByID(ctx context.Context, id string) (*model.Post, error) {
	var post model.Post
	if err := s.db.WithContext(ctx).Preload("Reactions").First(&post, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &post, nil
}

// UpdatePost updates a post
func (s *Store) UpdatePost(ctx context.Context, post *model.Post) error {
	return s.db.WithContext(ctx).Save(post).Error
}

// DeletePost soft deletes a post
func (s *Store) DeletePost(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&model.Post{}, "id = ?", id).Error
}

// ListPostsByChannel lists posts in a channel
func (s *Store) ListPostsByChannel(ctx context.Context, channelID string, before, after string, limit int) ([]*model.Post, error) {
	var posts []*model.Post
	db := s.db.WithContext(ctx).Where("channel_id = ? AND root_id = ''", channelID)

	if before != "" {
		db = db.Where("create_at < (SELECT create_at FROM community_posts WHERE id = ?)", before)
	}
	if after != "" {
		db = db.Where("create_at > (SELECT create_at FROM community_posts WHERE id = ?)", after)
	}

	if err := db.Order("create_at DESC").Limit(limit).Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

// GetThreadPosts gets all posts in a thread
func (s *Store) GetThreadPosts(ctx context.Context, rootID string) ([]*model.Post, error) {
	var posts []*model.Post
	if err := s.db.WithContext(ctx).
		Where("root_id = ? OR id = ?", rootID, rootID).
		Order("create_at ASC").
		Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

// SearchPosts searches posts by query string with optional channel and team filters
func (s *Store) SearchPosts(ctx context.Context, query string, channelID, teamID string, offset, limit int) ([]*model.Post, int64, error) {
	var posts []*model.Post
	var total int64

	db := s.db.WithContext(ctx).Model(&model.Post{}).Where("message ILIKE ?", "%"+query+"%")

	if channelID != "" {
		db = db.Where("channel_id = ?", channelID)
	}
	if teamID != "" {
		// Join with channels to filter by team
		db = db.Joins("JOIN community_channels ON community_channels.id = community_posts.channel_id").
			Where("community_channels.team_id = ?", teamID)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Order("create_at DESC").Offset(offset).Limit(limit).Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// AddReaction adds a reaction to a post
func (s *Store) AddReaction(ctx context.Context, reaction *model.Reaction) error {
	return s.db.WithContext(ctx).Create(reaction).Error
}

// RemoveReaction removes a reaction from a post
func (s *Store) RemoveReaction(ctx context.Context, postID, userID, emojiName string) error {
	return s.db.WithContext(ctx).Where("post_id = ? AND user_id = ? AND emoji_name = ?", postID, userID, emojiName).Delete(&model.Reaction{}).Error
}

// ==================== Bot Store ====================

// CreateBot creates a new bot
func (s *Store) CreateBot(ctx context.Context, bot *model.Bot) error {
	return s.db.WithContext(ctx).Create(bot).Error
}

// GetBotByID gets a bot by ID
func (s *Store) GetBotByID(ctx context.Context, id string) (*model.Bot, error) {
	var bot model.Bot
	if err := s.db.WithContext(ctx).First(&bot, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &bot, nil
}

// GetBotByUsername gets a bot by username
func (s *Store) GetBotByUsername(ctx context.Context, username string) (*model.Bot, error) {
	var bot model.Bot
	if err := s.db.WithContext(ctx).First(&bot, "username = ?", username).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &bot, nil
}

// GetBotByToken gets a bot by access token
func (s *Store) GetBotByToken(ctx context.Context, token string) (*model.Bot, error) {
	var bot model.Bot
	if err := s.db.WithContext(ctx).First(&bot, "access_token = ?", token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &bot, nil
}

// UpdateBot updates a bot
func (s *Store) UpdateBot(ctx context.Context, bot *model.Bot) error {
	return s.db.WithContext(ctx).Save(bot).Error
}

// DeleteBot deletes a bot
func (s *Store) DeleteBot(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&model.Bot{}, "id = ?", id).Error
}

// ListBotsByTeam lists bots for a team (via team membership)
func (s *Store) ListBotsByTeam(ctx context.Context, teamID string) ([]*model.Bot, error) {
	// This would require a team_bots table or similar
	// For now, return bots owned by team members
	var bots []*model.Bot
	if err := s.db.WithContext(ctx).
		Joins("JOIN community_team_members ON community_team_members.user_id = community_bots.owner_id").
		Where("community_team_members.team_id = ?", teamID).
		Find(&bots).Error; err != nil {
		return nil, err
	}
	return bots, nil
}

// IncrementBotPostCount increments a bot's post count
func (s *Store) IncrementBotPostCount(ctx context.Context, botID string, timestamp int64) error {
	return s.db.WithContext(ctx).Model(&model.Bot{}).Where("id = ?", botID).
		Updates(map[string]interface{}{
			"post_count":   gorm.Expr("post_count + 1"),
			"last_post_at": timestamp,
		}).Error
}

// ==================== Webhook Store ====================

// CreateIncomingWebhook creates an incoming webhook
func (s *Store) CreateIncomingWebhook(ctx context.Context, webhook *model.IncomingWebhook) error {
	return s.db.WithContext(ctx).Create(webhook).Error
}

// GetIncomingWebhookByID gets an incoming webhook by ID
func (s *Store) GetIncomingWebhookByID(ctx context.Context, id string) (*model.IncomingWebhook, error) {
	var webhook model.IncomingWebhook
	if err := s.db.WithContext(ctx).First(&webhook, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &webhook, nil
}

// GetIncomingWebhookByToken gets an incoming webhook by token
func (s *Store) GetIncomingWebhookByToken(ctx context.Context, token string) (*model.IncomingWebhook, error) {
	var webhook model.IncomingWebhook
	if err := s.db.WithContext(ctx).First(&webhook, "token = ?", token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &webhook, nil
}

// DeleteIncomingWebhook deletes an incoming webhook
func (s *Store) DeleteIncomingWebhook(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&model.IncomingWebhook{}, "id = ?", id).Error
}

// CreateSlashCommand creates a slash command
func (s *Store) CreateSlashCommand(ctx context.Context, cmd *model.SlashCommand) error {
	return s.db.WithContext(ctx).Create(cmd).Error
}

// GetSlashCommandByTrigger gets a slash command by trigger
func (s *Store) GetSlashCommandByTrigger(ctx context.Context, teamID, trigger string) (*model.SlashCommand, error) {
	var cmd model.SlashCommand
	if err := s.db.WithContext(ctx).Where("team_id = ? AND trigger = ?", teamID, trigger).First(&cmd).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &cmd, nil
}

// DeleteSlashCommand deletes a slash command
func (s *Store) DeleteSlashCommand(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&model.SlashCommand{}, "id = ?", id).Error
}

// GetLastPostTimeByTeam gets the last post creation time for a team
func (s *Store) GetLastPostTimeByTeam(ctx context.Context, teamID string) (int64, error) {
	var result struct {
		LastPostAt int64
	}
	err := s.db.WithContext(ctx).
		Model(&model.Post{}).
		Select("COALESCE(MAX(create_at), 0) as last_post_at").
		Where("team_id = ?", teamID).
		Scan(&result).Error
	return result.LastPostAt, err
}

// GenerateToken generates a unique token
func GenerateToken() string {
	// Simple token generation - in production use crypto/rand
	return fmt.Sprintf("token-%d", time.Now().UnixNano())
}
