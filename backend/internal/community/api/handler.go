// Package api provides HTTP handlers for community module
package api

import (
	"net/http"
	"strconv"

	"gaas-platform/backend/internal/community/model"
	"gaas-platform/backend/internal/community/service"
	"gaas-platform/backend/internal/community/websocket"

	"github.com/gin-gonic/gin"
)

// Services interface for community services
type Services interface {
	TeamService() *service.TeamService
	ChannelService() *service.ChannelService
	PostService() *service.PostService
	BotService() *service.BotService
}

// Handlers holds all HTTP handlers
type Handlers struct {
	services Services
	hub      *websocket.Hub
}

// NewHandlers creates new API handlers
func NewHandlers(services Services, hub *websocket.Hub) *Handlers {
	return &Handlers{
		services: services,
		hub:      hub,
	}
}

// ==================== Team Handlers ====================

// ListTeams lists teams for the current user
func (h *Handlers) ListTeams(c *gin.Context) {
	userID := c.GetString("userID")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	teams, total, err := h.services.TeamService().ListTeamsByUser(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"teams": teams,
		"total": total,
	})
}

// CreateTeam creates a new team
func (h *Handlers) CreateTeam(c *gin.Context) {
	userID := c.GetString("userID")

	var req model.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	team, err := h.services.TeamService().CreateTeam(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, team)
}

// GetTeam gets a team by ID
func (h *Handlers) GetTeam(c *gin.Context) {
	teamID := c.Param("team_id")

	team, err := h.services.TeamService().GetTeam(c.Request.Context(), teamID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team not found"})
		return
	}

	c.JSON(http.StatusOK, team)
}

// UpdateTeam updates a team
func (h *Handlers) UpdateTeam(c *gin.Context) {
	userID := c.GetString("userID")
	teamID := c.Param("team_id")

	var req model.UpdateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	team, err := h.services.TeamService().UpdateTeam(c.Request.Context(), teamID, &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, team)
}

// DeleteTeam deletes a team
func (h *Handlers) DeleteTeam(c *gin.Context) {
	userID := c.GetString("userID")
	teamID := c.Param("team_id")

	if err := h.services.TeamService().DeleteTeam(c.Request.Context(), teamID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// AddTeamMember adds a member to a team
func (h *Handlers) AddTeamMember(c *gin.Context) {
	userID := c.GetString("userID")
	teamID := c.Param("team_id")

	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Role   string `json:"role" default:"member"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.services.TeamService().AddTeamMember(c.Request.Context(), teamID, req.UserID, req.Role, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "member added"})
}

// RemoveTeamMember removes a member from a team
func (h *Handlers) RemoveTeamMember(c *gin.Context) {
	userID := c.GetString("userID")
	teamID := c.Param("team_id")
	memberID := c.Param("user_id")

	if err := h.services.TeamService().RemoveTeamMember(c.Request.Context(), teamID, memberID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// ListTeamMembers lists members of a team
func (h *Handlers) ListTeamMembers(c *gin.Context) {
	teamID := c.Param("team_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	members, total, err := h.services.TeamService().ListTeamMembers(c.Request.Context(), teamID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"members": members,
		"total":   total,
		"page":    page,
		"page_size": pageSize,
	})
}

// GetTeamStats gets team statistics
func (h *Handlers) GetTeamStats(c *gin.Context) {
	teamID := c.Param("team_id")

	stats, err := h.services.TeamService().GetTeamStats(c.Request.Context(), teamID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ==================== Channel Handlers ====================

// ListChannelsByTeam lists channels for a team
func (h *Handlers) ListChannelsByTeam(c *gin.Context) {
	teamID := c.Param("team_id")

	channels, err := h.services.ChannelService().ListChannelsByTeam(c.Request.Context(), teamID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"channels": channels})
}

// CreateChannel creates a new channel
func (h *Handlers) CreateChannel(c *gin.Context) {
	userID := c.GetString("userID")

	var req model.CreateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	channel, err := h.services.ChannelService().CreateChannel(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, channel)
}

// GetChannel gets a channel by ID
func (h *Handlers) GetChannel(c *gin.Context) {
	channelID := c.Param("channel_id")

	channel, err := h.services.ChannelService().GetChannel(c.Request.Context(), channelID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}

	c.JSON(http.StatusOK, channel)
}

// UpdateChannel updates a channel
func (h *Handlers) UpdateChannel(c *gin.Context) {
	userID := c.GetString("userID")
	channelID := c.Param("channel_id")

	var req model.UpdateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	channel, err := h.services.ChannelService().UpdateChannel(c.Request.Context(), channelID, &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.hub.BroadcastChannelUpdated(channel)
	c.JSON(http.StatusOK, channel)
}

// DeleteChannel deletes a channel
func (h *Handlers) DeleteChannel(c *gin.Context) {
	userID := c.GetString("userID")
	channelID := c.Param("channel_id")

	if err := h.services.ChannelService().DeleteChannel(c.Request.Context(), channelID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// AddChannelMember adds a member to a channel
func (h *Handlers) AddChannelMember(c *gin.Context) {
	userID := c.GetString("userID")
	channelID := c.Param("channel_id")

	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Role   string `json:"role" default:"member"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.services.ChannelService().AddChannelMember(c.Request.Context(), channelID, req.UserID, req.Role, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "member added"})
}

// RemoveChannelMember removes a member from a channel
func (h *Handlers) RemoveChannelMember(c *gin.Context) {
	userID := c.GetString("userID")
	channelID := c.Param("channel_id")
	memberID := c.Param("user_id")

	if err := h.services.ChannelService().RemoveChannelMember(c.Request.Context(), channelID, memberID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// ListChannelMembers lists members of a channel
func (h *Handlers) ListChannelMembers(c *gin.Context) {
	channelID := c.Param("channel_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	members, total, err := h.services.ChannelService().ListChannelMembers(c.Request.Context(), channelID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"members":   members,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetUnreadCount gets unread count for a channel
func (h *Handlers) GetUnreadCount(c *gin.Context) {
	userID := c.GetString("userID")
	channelID := c.Param("channel_id")

	unread, mentions, err := h.services.ChannelService().GetUnreadCount(c.Request.Context(), channelID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"unread_count":  unread,
		"mention_count": mentions,
	})
}

// MarkChannelAsRead marks a channel as read
func (h *Handlers) MarkChannelAsRead(c *gin.Context) {
	userID := c.GetString("userID")
	channelID := c.Param("channel_id")

	if err := h.services.ChannelService().MarkChannelAsRead(c.Request.Context(), channelID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "channel marked as read"})
}

// ==================== Post Handlers ====================

// ListPosts lists posts in a channel
func (h *Handlers) ListPosts(c *gin.Context) {
	channelID := c.Param("channel_id")
	before := c.Query("before")
	after := c.Query("after")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "60"))

	response, err := h.services.PostService().ListPostsByChannel(c.Request.Context(), channelID, before, after, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// CreatePost creates a new post
func (h *Handlers) CreatePost(c *gin.Context) {
	userID := c.GetString("userID")
	channelID := c.Param("channel_id")

	var req model.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.ChannelID = channelID

	post, err := h.services.PostService().CreatePost(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Broadcast to channel
	h.hub.BroadcastPost(post)

	// Check for bot mentions
	mentions := h.services.BotService().ExtractBotMentions(post.Message)
	for _, username := range mentions {
		go h.services.BotService().HandleMention(c.Request.Context(), post, username)
	}

	c.JSON(http.StatusCreated, post)
}

// GetPost gets a post by ID
func (h *Handlers) GetPost(c *gin.Context) {
	postID := c.Param("post_id")

	post, err := h.services.PostService().GetPost(c.Request.Context(), postID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}

	c.JSON(http.StatusOK, post)
}

// UpdatePost updates a post
func (h *Handlers) UpdatePost(c *gin.Context) {
	userID := c.GetString("userID")
	postID := c.Param("post_id")

	var req model.UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := h.services.PostService().UpdatePost(c.Request.Context(), postID, &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.hub.BroadcastPostEdited(post)
	c.JSON(http.StatusOK, post)
}

// DeletePost deletes a post
func (h *Handlers) DeletePost(c *gin.Context) {
	userID := c.GetString("userID")
	postID := c.Param("post_id")

	post, _ := h.services.PostService().GetPost(c.Request.Context(), postID)
	if err := h.services.PostService().DeletePost(c.Request.Context(), postID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.hub.BroadcastPostDeleted(postID, post.ChannelID)
	c.JSON(http.StatusNoContent, nil)
}

// ReplyToPost replies to a post
func (h *Handlers) ReplyToPost(c *gin.Context) {
	userID := c.GetString("userID")
	parentID := c.Param("post_id")

	var req model.CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.ParentID = parentID

	post, err := h.services.PostService().CreatePost(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.hub.BroadcastPost(post)
	h.hub.BroadcastThreadUpdated(post.RootID, 0) // Reply count will be calculated

	c.JSON(http.StatusCreated, post)
}

// GetThread gets a thread with all posts
func (h *Handlers) GetThread(c *gin.Context) {
	rootID := c.Param("post_id")

	response, err := h.services.PostService().GetThread(c.Request.Context(), rootID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// AddReaction adds a reaction to a post
func (h *Handlers) AddReaction(c *gin.Context) {
	userID := c.GetString("userID")
	postID := c.Param("post_id")

	var req struct {
		EmojiName string `json:"emoji_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.services.PostService().AddReaction(c.Request.Context(), postID, userID, req.EmojiName); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "reaction added"})
}

// RemoveReaction removes a reaction from a post
func (h *Handlers) RemoveReaction(c *gin.Context) {
	userID := c.GetString("userID")
	postID := c.Param("post_id")
	emojiName := c.Param("emoji_name")

	if err := h.services.PostService().RemoveReaction(c.Request.Context(), postID, userID, emojiName); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// ==================== Bot Handlers ====================

// ListBots lists bots for a team
func (h *Handlers) ListBots(c *gin.Context) {
	teamID := c.Query("team_id")
	if teamID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "team_id is required"})
		return
	}

	bots, err := h.services.BotService().ListBots(c.Request.Context(), teamID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"bots": bots})
}

// CreateBot creates a new bot
func (h *Handlers) CreateBot(c *gin.Context) {
	userID := c.GetString("userID")

	var req model.CreateBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bot, err := h.services.BotService().CreateBot(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, bot)
}

// GetBot gets a bot by ID
func (h *Handlers) GetBot(c *gin.Context) {
	botID := c.Param("bot_id")

	bot, err := h.services.BotService().GetBot(c.Request.Context(), botID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "bot not found"})
		return
	}

	c.JSON(http.StatusOK, bot)
}

// UpdateBot updates a bot
func (h *Handlers) UpdateBot(c *gin.Context) {
	userID := c.GetString("userID")
	botID := c.Param("bot_id")

	var req model.UpdateBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bot, err := h.services.BotService().UpdateBot(c.Request.Context(), botID, &req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bot)
}

// DeleteBot deletes a bot
func (h *Handlers) DeleteBot(c *gin.Context) {
	userID := c.GetString("userID")
	botID := c.Param("bot_id")

	if err := h.services.BotService().DeleteBot(c.Request.Context(), botID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// RegenerateBotToken regenerates a bot's access token
func (h *Handlers) RegenerateBotToken(c *gin.Context) {
	userID := c.GetString("userID")
	botID := c.Param("bot_id")

	token, err := h.services.BotService().RegenerateToken(c.Request.Context(), botID, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"access_token": token})
}

// BotPost creates a post as a bot
func (h *Handlers) BotPost(c *gin.Context) {
	botID := c.Param("bot_id")

	var req struct {
		ChannelID string                 `json:"channel_id" binding:"required"`
		Message   string                 `json:"message" binding:"required"`
		Props     map[string]interface{} `json:"props,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := h.services.BotService().PostAsBot(c.Request.Context(), botID, req.ChannelID, req.Message, req.Props)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.hub.BroadcastPost(post)
	c.JSON(http.StatusCreated, post)
}

// ==================== WebSocket Handler ====================

// HandleWebSocket handles WebSocket connections
func (h *Handlers) HandleWebSocket(c *gin.Context) {
	h.hub.HandleWebSocket(c)
}

// ==================== Webhook Handlers ====================

// HandleIncomingWebhook handles incoming webhook requests
func (h *Handlers) HandleIncomingWebhook(c *gin.Context) {
	token := c.Param("token")

	bot, err := h.services.BotService().AuthenticateBot(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	var req struct {
		ChannelID string                 `json:"channel_id" binding:"required"`
		Message   string                 `json:"message" binding:"required"`
		Props     map[string]interface{} `json:"props,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := h.services.BotService().PostAsBot(c.Request.Context(), bot.ID, req.ChannelID, req.Message, req.Props)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.hub.BroadcastPost(post)
	c.JSON(http.StatusOK, post)
}

// ==================== Slash Command Handlers ====================

// HandleSlashCommand handles slash command requests
func (h *Handlers) HandleSlashCommand(c *gin.Context) {
	var req model.SlashCommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trigger := c.Param("trigger")
	if trigger != "" && req.Command == "" {
		req.Command = "/" + trigger
	}

	resp, err := h.services.BotService().ExecuteSlashCommand(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ==================== Search Handlers ====================

// SearchPosts searches posts
func (h *Handlers) SearchPosts(c *gin.Context) {
	query := c.Query("q")
	channelID := c.Query("channel_id")
	teamID := c.Query("team_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	posts, total, err := h.services.PostService().SearchPosts(c.Request.Context(), query, channelID, teamID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"posts": posts,
		"total": total,
	})
}

// ==================== User Handlers ====================

// ListUserChannels lists channels for the current user
func (h *Handlers) ListUserChannels(c *gin.Context) {
	userID := c.GetString("userID")

	channels, err := h.services.ChannelService().ListChannelsByUser(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"channels": channels})
}

// ListUserTeams lists teams for the current user
func (h *Handlers) ListUserTeams(c *gin.Context) {
	userID := c.GetString("userID")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	teams, total, err := h.services.TeamService().ListTeamsByUser(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"teams": teams,
		"total": total,
	})
}
