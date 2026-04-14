// Package service provides business logic for community module
package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gaas-platform/backend/internal/community/model"
	"gaas-platform/backend/internal/community/store"
	"gaas-platform/backend/internal/gateway/bifrost"
)

// BotService provides bot business logic
type BotService struct {
	store *store.Store
}

// NewBotService creates a new bot service
func NewBotService(store *store.Store) *BotService {
	return &BotService{store: store}
}

// CreateBot creates a new bot account
func (s *BotService) CreateBot(ctx context.Context, req *model.CreateBotRequest, ownerID string) (*model.Bot, error) {
	// Validate bot type
	validTypes := map[string]bool{
		"internal":     true,
		"webhook":      true,
		"slash_command": true,
		"ai_agent":     true,
	}
	if !validTypes[req.Type] {
		return nil, errors.New("invalid bot type")
	}

	// Check if username is available
	existing, _ := s.store.GetBotByUsername(ctx, req.Username)
	if existing != nil {
		return nil, errors.New("bot username already exists")
	}

	// Generate access token for webhook/ai_agent types
	var accessToken string
	if req.Type == "webhook" || req.Type == "ai_agent" {
		accessToken = generateSecureToken()
	}

	bot := &model.Bot{
		Username:        req.Username,
		DisplayName:     req.DisplayName,
		Description:     req.Description,
		OwnerID:         ownerID,
		TeamID:          req.TeamID,
		Type:            req.Type,
		AIAgentID:       req.AIAgentID,
		Skills:          req.Skills,
		IconURL:         req.IconURL,
		DefaultChannelID: req.DefaultChannelID,
		WebhookURL:      req.WebhookURL,
		AccessToken:     accessToken,
		Permissions:     req.Permissions,
		IsActive:        true,
		CreateAt:        time.Now(),
		UpdateAt:        time.Now(),
	}

	if err := s.store.CreateBot(ctx, bot); err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	return bot, nil
}

// GetBot gets a bot by ID
func (s *BotService) GetBot(ctx context.Context, botID string) (*model.Bot, error) {
	return s.store.GetBotByID(ctx, botID)
}

// GetBotByUsername gets a bot by username
func (s *BotService) GetBotByUsername(ctx context.Context, username string) (*model.Bot, error) {
	return s.store.GetBotByUsername(ctx, username)
}

// ListBots lists bots for a team
func (s *BotService) ListBots(ctx context.Context, teamID string) ([]*model.Bot, error) {
	return s.store.ListBotsByTeam(ctx, teamID)
}

// UpdateBot updates a bot
func (s *BotService) UpdateBot(ctx context.Context, botID string, req *model.UpdateBotRequest, userID string) (*model.Bot, error) {
	bot, err := s.store.GetBotByID(ctx, botID)
	if err != nil {
		return nil, err
	}

	// Check permission (owner only)
	if bot.OwnerID != userID {
		return nil, errors.New("permission denied")
	}

	if req.DisplayName != "" {
		bot.DisplayName = req.DisplayName
	}
	if req.Description != "" {
		bot.Description = req.Description
	}
	if req.IconURL != "" {
		bot.IconURL = req.IconURL
	}
	if req.DefaultChannelID != "" {
		bot.DefaultChannelID = req.DefaultChannelID
	}
	if req.WebhookURL != "" {
		bot.WebhookURL = req.WebhookURL
	}
	if len(req.Skills) > 0 {
		bot.Skills = req.Skills
	}
	if len(req.Permissions) > 0 {
		bot.Permissions = req.Permissions
	}

	bot.UpdateAt = time.Now()

	if err := s.store.UpdateBot(ctx, bot); err != nil {
		return nil, err
	}

	return bot, nil
}

// DeleteBot deletes a bot
func (s *BotService) DeleteBot(ctx context.Context, botID string, userID string) error {
	bot, err := s.store.GetBotByID(ctx, botID)
	if err != nil {
		return err
	}

	// Check permission (owner only)
	if bot.OwnerID != userID {
		return errors.New("permission denied")
	}

	return s.store.DeleteBot(ctx, botID)
}

// RegenerateToken regenerates the access token for a bot
func (s *BotService) RegenerateToken(ctx context.Context, botID string, userID string) (string, error) {
	bot, err := s.store.GetBotByID(ctx, botID)
	if err != nil {
		return "", err
	}

	// Check permission (owner only)
	if bot.OwnerID != userID {
		return "", errors.New("permission denied")
	}

	// Only webhook and ai_agent types have tokens
	if bot.Type != "webhook" && bot.Type != "ai_agent" {
		return "", errors.New("bot type does not support token regeneration")
	}

	newToken := generateSecureToken()
	bot.AccessToken = newToken
	bot.UpdateAt = time.Now()

	if err := s.store.UpdateBot(ctx, bot); err != nil {
		return "", err
	}

	return newToken, nil
}

// AuthenticateBot authenticates a bot by token
func (s *BotService) AuthenticateBot(ctx context.Context, token string) (*model.Bot, error) {
	if token == "" {
		return nil, errors.New("token is required")
	}

	bot, err := s.store.GetBotByToken(ctx, token)
	if err != nil {
		return nil, errors.New("invalid token")
	}

	if !bot.IsActive {
		return nil, errors.New("bot is deactivated")
	}

	return bot, nil
}

// PostAsBot creates a post as a bot
func (s *BotService) PostAsBot(ctx context.Context, botID string, channelID string, message string, props map[string]interface{}) (*model.Post, error) {
	bot, err := s.store.GetBotByID(ctx, botID)
	if err != nil {
		return nil, err
	}

	if !bot.IsActive {
		return nil, errors.New("bot is deactivated")
	}

	// Check if bot can post to this channel
	if bot.DefaultChannelID != "" && bot.DefaultChannelID != channelID {
		channel, err := s.store.GetChannelByID(ctx, channelID)
		if err != nil {
			return nil, errors.New("channel not found")
		}

		// For private channels, owner must be a member
		if channel.Type == "private" {
			if _, err := s.store.GetChannelMember(ctx, channelID, bot.OwnerID); err != nil {
				return nil, errors.New("bot owner is not a member of this private channel")
			}
		} else {
			// For public channels, owner must be a team member
			if _, err := s.store.GetTeamMember(ctx, channel.TeamID, bot.OwnerID); err != nil {
				return nil, errors.New("bot owner is not a member of this team")
			}
		}
	}

	postService := NewPostService(s.store)
	return postService.CreateBotPost(ctx, channelID, botID, message, props)
}

// HandleMention handles when a bot is mentioned in a message
func (s *BotService) HandleMention(ctx context.Context, post *model.Post, botUsername string) error {
	bot, err := s.store.GetBotByUsername(ctx, botUsername)
	if err != nil {
		return nil // Bot not found, ignore
	}

	if !bot.IsActive {
		return nil // Bot inactive, ignore
	}

	// For AI Agent bots, trigger AI response
	if bot.Type == "ai_agent" && bot.AIAgentID != "" {
		return s.triggerAIAgent(ctx, bot, post)
	}

	// For webhook bots, send webhook notification
	if bot.Type == "webhook" && bot.WebhookURL != "" {
		return s.sendWebhookNotification(ctx, bot, post)
	}

	return nil
}

// triggerAIAgent triggers an AI agent to respond to a mention
func (s *BotService) triggerAIAgent(ctx context.Context, bot *model.Bot, post *model.Post) error {
	client := bifrost.DefaultClient()

	// Build system prompt from bot description and skills
	systemPrompt := "You are a helpful assistant."
	if bot.DisplayName != "" {
		systemPrompt = fmt.Sprintf("You are %s, a helpful AI assistant in a community chat.", bot.DisplayName)
	}
	if bot.Description != "" {
		systemPrompt += "\n" + bot.Description
	}
	if len(bot.Skills) > 0 {
		systemPrompt += fmt.Sprintf("\nYour skills: %s.", strings.Join(bot.Skills, ", "))
	}
	systemPrompt += "\nKeep responses concise and friendly."

	req := &bifrost.ChatCompletionRequest{
		Model:    "gpt-4o-mini",
		Messages: []bifrost.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: post.Message},
		},
		MaxTokens:   300,
		Temperature: 0.7,
		User:        post.UserID,
	}

	resp, err := client.CreateChatCompletion(ctx, req)
	if err != nil {
		_, _ = s.PostAsBot(ctx, bot.ID, post.ChannelID,
			fmt.Sprintf("@%s Sorry, I encountered an error while processing your request.", post.UserID),
			nil,
		)
		return fmt.Errorf("bifrost chat completion failed: %w", err)
	}

	content := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
	}
	if content == "" {
		content = fmt.Sprintf("@%s I'm not sure how to respond to that.", post.UserID)
	}

	_, err = s.PostAsBot(ctx, bot.ID, post.ChannelID, content, nil)
	return err
}

// sendWebhookNotification sends a webhook payload for a bot mention
func (s *BotService) sendWebhookNotification(ctx context.Context, bot *model.Bot, post *model.Post) error {
	payload := map[string]interface{}{
		"event":      "bot_mention",
		"bot_id":     bot.ID,
		"bot_name":   bot.DisplayName,
		"post_id":    post.ID,
		"channel_id": post.ChannelID,
		"user_id":    post.UserID,
		"message":    post.Message,
		"timestamp":  time.Now().Unix(),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, bot.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if bot.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+bot.AccessToken)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("webhook delivery failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned error status: %d", resp.StatusCode)
	}
	return nil
}

// IsBotMentioned checks if a bot is mentioned in a message
func (s *BotService) IsBotMentioned(message string, botUsername string) bool {
	mention := "@" + botUsername
	return strings.Contains(message, mention)
}

// ExtractBotMentions extracts all bot mentions from a message
func (s *BotService) ExtractBotMentions(message string) []string {
	var mentions []string
	words := strings.Fields(message)

	for _, word := range words {
		if strings.HasPrefix(word, "@") {
			username := strings.TrimPrefix(word, "@")
			// Remove any punctuation
			username = strings.TrimRight(username, ".,!?;:()")
			mentions = append(mentions, username)
		}
	}

	return mentions
}

// GetBotStats gets statistics for a bot
func (s *BotService) GetBotStats(ctx context.Context, botID string) (*model.BotStats, error) {
	bot, err := s.store.GetBotByID(ctx, botID)
	if err != nil {
		return nil, err
	}

	_, mentionTotal, err := s.store.SearchPosts(ctx, "@"+bot.Username, "", "", 0, 1)
	if err != nil {
		mentionTotal = 0
	}

	return &model.BotStats{
		BotID:        bot.ID,
		PostCount:    bot.PostCount,
		LastPostAt:   bot.LastPostAt,
		MentionCount: mentionTotal,
	}, nil
}

// GetSlashCommandByTrigger gets a slash command by trigger and team
func (s *BotService) GetSlashCommandByTrigger(ctx context.Context, teamID, trigger string) (*model.SlashCommand, error) {
	return s.store.GetSlashCommandByTrigger(ctx, teamID, trigger)
}

// ExecuteSlashCommand executes a slash command and returns a response
func (s *BotService) ExecuteSlashCommand(ctx context.Context, req *model.SlashCommandRequest) (*model.SlashCommandResponse, error) {
	// Handle built-in commands
	switch req.Command {
	case "/shrug":
		return &model.SlashCommandResponse{
			ResponseType: "in_channel",
			Text:         req.Text + " ¯\\_(ツ)_/¯",
		}, nil
	case "/tableflip":
		return &model.SlashCommandResponse{
			ResponseType: "in_channel",
			Text:         "(╯°□°）╯︵ ┻━┻ " + req.Text,
		}, nil
	case "/me":
		return &model.SlashCommandResponse{
			ResponseType: "in_channel",
			Text:         "*" + req.Text + "*",
		}, nil
	case "/echo":
		return &model.SlashCommandResponse{
			ResponseType: "in_channel",
			Text:         req.Text,
		}, nil
	}

	// Try to find custom command
	cmd, err := s.store.GetSlashCommandByTrigger(ctx, req.TeamID, req.Command)
	if err != nil {
		return &model.SlashCommandResponse{
			ResponseType: "ephemeral",
			Text:         fmt.Sprintf("Unknown command: %s", req.Command),
		}, nil
	}

	return &model.SlashCommandResponse{
		ResponseType: "ephemeral",
		Text:         fmt.Sprintf("Command '%s' registered. Callback: %s. Args: %s", cmd.Trigger, cmd.CallbackURL, req.Text),
	}, nil
}

// generateSecureToken generates a secure random token
func generateSecureToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
