// Package community provides the community module for GAAS Platform
// Following Mattermost architecture with Team -> Channel -> Post hierarchy
package community

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/community/api"
	"gaas-platform/backend/internal/community/service"
	"gaas-platform/backend/internal/community/store"
	"gaas-platform/backend/internal/community/websocket"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the community module
type Module struct {
	DB          *gorm.DB
	Store       *store.Store
	Services    *Services
	Hub         *websocket.Hub
	APIHandlers *api.Handlers
}

// Services holds all community services
type Services struct {
	TS *service.TeamService
	CS *service.ChannelService
	PS *service.PostService
	BS *service.BotService
}

// TeamService returns the team service
func (s *Services) TeamService() *service.TeamService {
	return s.TS
}

// ChannelService returns the channel service
func (s *Services) ChannelService() *service.ChannelService {
	return s.CS
}

// PostService returns the post service
func (s *Services) PostService() *service.PostService {
	return s.PS
}

// BotService returns the bot service
func (s *Services) BotService() *service.BotService {
	return s.BS
}

// NewModule creates a new community module
func NewModule(db *gorm.DB) (*Module, error) {
	// Initialize store
	s := store.NewStore(db)

	// Run migrations
	if err := s.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Initialize services
	services := &Services{
		TS: service.NewTeamService(s),
		CS: service.NewChannelService(s),
		PS: service.NewPostService(s),
		BS: service.NewBotService(s),
	}

	// Initialize WebSocket hub
	hub := websocket.NewHub(services.PS, services.BS)
	go hub.Run()

	// Initialize API handlers
	handlers := api.NewHandlers(services, hub)

	return &Module{
		DB:          db,
		Store:       s,
		Services:    services,
		Hub:         hub,
		APIHandlers: handlers,
	}, nil
}

// RegisterRoutes registers all community routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	// WebSocket endpoint
	router.GET("/ws", m.APIHandlers.HandleWebSocket)

	// Team routes
	teams := router.Group("/teams")
	{
		teams.GET("", m.APIHandlers.ListTeams)
		teams.POST("", m.APIHandlers.CreateTeam)
		teams.GET("/:team_id", m.APIHandlers.GetTeam)
		teams.PUT("/:team_id", m.APIHandlers.UpdateTeam)
		teams.DELETE("/:team_id", m.APIHandlers.DeleteTeam)

		// Team members
		teams.POST("/:team_id/members", m.APIHandlers.AddTeamMember)
		teams.DELETE("/:team_id/members/:user_id", m.APIHandlers.RemoveTeamMember)
		teams.GET("/:team_id/members", m.APIHandlers.ListTeamMembers)
		teams.GET("/:team_id/stats", m.APIHandlers.GetTeamStats)

		// Channels
		teams.GET("/:team_id/channels", m.APIHandlers.ListChannelsByTeam)
	}

	// Channel routes
	channels := router.Group("/channels")
	{
		channels.POST("", m.APIHandlers.CreateChannel)
		channels.GET("/:channel_id", m.APIHandlers.GetChannel)
		channels.PUT("/:channel_id", m.APIHandlers.UpdateChannel)
		channels.DELETE("/:channel_id", m.APIHandlers.DeleteChannel)

		// Channel members
		channels.POST("/:channel_id/members", m.APIHandlers.AddChannelMember)
		channels.DELETE("/:channel_id/members/:user_id", m.APIHandlers.RemoveChannelMember)
		channels.GET("/:channel_id/members", m.APIHandlers.ListChannelMembers)

		// Posts
		channels.GET("/:channel_id/posts", m.APIHandlers.ListPosts)
		channels.POST("/:channel_id/posts", m.APIHandlers.CreatePost)

		// Unread
		channels.GET("/:channel_id/unread", m.APIHandlers.GetUnreadCount)
		channels.POST("/:channel_id/read", m.APIHandlers.MarkChannelAsRead)
	}

	// Post routes
	posts := router.Group("/posts")
	{
		posts.GET("/:post_id", m.APIHandlers.GetPost)
		posts.PUT("/:post_id", m.APIHandlers.UpdatePost)
		posts.DELETE("/:post_id", m.APIHandlers.DeletePost)
		posts.POST("/:post_id/reply", m.APIHandlers.ReplyToPost)

		// Thread
		posts.GET("/:post_id/thread", m.APIHandlers.GetThread)

		// Reactions
		posts.POST("/:post_id/reactions", m.APIHandlers.AddReaction)
		posts.DELETE("/:post_id/reactions/:emoji_name", m.APIHandlers.RemoveReaction)
	}

	// Bot routes
	bots := router.Group("/bots")
	{
		bots.GET("", m.APIHandlers.ListBots)
		bots.POST("", m.APIHandlers.CreateBot)
		bots.GET("/:bot_id", m.APIHandlers.GetBot)
		bots.PUT("/:bot_id", m.APIHandlers.UpdateBot)
		bots.DELETE("/:bot_id", m.APIHandlers.DeleteBot)
		bots.POST("/:bot_id/regenerate-token", m.APIHandlers.RegenerateBotToken)

		// Bot posting
		bots.POST("/:bot_id/post", m.APIHandlers.BotPost)
	}

	// Webhook routes (public, token-based auth)
	webhooks := router.Group("/webhooks")
	{
		webhooks.POST("/incoming/:token", m.APIHandlers.HandleIncomingWebhook)
	}

	// Slash command routes
	commands := router.Group("/commands")
	{
		commands.POST("/:trigger", m.APIHandlers.HandleSlashCommand)
	}

	// Search
	router.GET("/search", m.APIHandlers.SearchPosts)

	// User channels
	router.GET("/users/me/channels", m.APIHandlers.ListUserChannels)
	router.GET("/users/me/teams", m.APIHandlers.ListUserTeams)
}

// CreateTeamForProject creates a team for a GAAS project
// This is called when a new project is created
func (m *Module) CreateTeamForProject(ctx context.Context, projectID, projectName, projectSlug, description, orgID string) error {
	// Check if team already exists
	existing, _ := m.Store.GetTeamByProjectID(ctx, projectID)
	if existing != nil {
		return nil // Team already exists
	}

	// Create team
	team, err := m.Services.TS.CreateTeamForProject(ctx, projectID, projectName, projectSlug, description, orgID)
	if err != nil {
		return fmt.Errorf("failed to create team: %w", err)
	}

	// Create default channels
	_, err = m.Services.CS.CreateDefaultChannelsForProject(ctx, team.ID)
	if err != nil {
		return fmt.Errorf("failed to create default channels: %w", err)
	}

	return nil
}

// GetHub returns the WebSocket hub for external use
func (m *Module) GetHub() *websocket.Hub {
	return m.Hub
}

// GetServices returns the services for external use
func (m *Module) GetServices() *Services {
	return m.Services
}
