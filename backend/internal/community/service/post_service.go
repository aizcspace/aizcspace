// Package service provides business logic for community module
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gaas-platform/backend/internal/community/model"
	"gaas-platform/backend/internal/community/store"
)

// PostService provides post business logic
type PostService struct {
	store *store.Store
}

// NewPostService creates a new post service
func NewPostService(store *store.Store) *PostService {
	return &PostService{store: store}
}

// CreatePost creates a new post
func (s *PostService) CreatePost(ctx context.Context, req *model.CreatePostRequest, userID string) (*model.Post, error) {
	// Verify user can access channel
	channel, err := s.store.GetChannelByID(ctx, req.ChannelID)
	if err != nil {
		return nil, errors.New("channel not found")
	}
	if channel.Type == "public" || channel.Type == "open" {
		if _, err := s.store.GetTeamMember(ctx, channel.TeamID, userID); err != nil {
			return nil, errors.New("not a team member")
		}
	} else {
		if _, err := s.store.GetChannelMember(ctx, req.ChannelID, userID); err != nil {
			return nil, errors.New("not a channel member")
		}
	}

	// Validate message
	if strings.TrimSpace(req.Message) == "" {
		return nil, errors.New("message cannot be empty")
	}

	now := time.Now().Unix()

	post := &model.Post{
		ChannelID: req.ChannelID,
		Message:   req.Message,
		Type:      "default",
		RootID:    req.RootID,
		ParentID:  req.ParentID,
		UserID:    userID,
		Props:     req.Props,
		CreateAt:  now,
		UpdateAt:  now,
	}

	post.TeamID = channel.TeamID

	// If this is a reply, set root ID
	if req.ParentID != "" {
		parent, err := s.store.GetPostByID(ctx, req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("parent post not found: %w", err)
		}
		if parent.RootID != "" {
			post.RootID = parent.RootID
		} else {
			post.RootID = parent.ID
		}
	}

	if err := s.store.CreatePost(ctx, post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return post, nil
}

// CreateBotPost creates a post from a bot
func (s *PostService) CreateBotPost(ctx context.Context, channelID, botID, message string, props map[string]interface{}) (*model.Post, error) {
	now := time.Now().Unix()

	// Get channel for team ID
	channel, err := s.store.GetChannelByID(ctx, channelID)
	if err != nil {
		return nil, err
	}

	post := &model.Post{
		ChannelID: channelID,
		TeamID:    channel.TeamID,
		Message:   message,
		Type:      "bot",
		BotID:     botID,
		Props:     props,
		CreateAt:  now,
		UpdateAt:  now,
	}

	if err := s.store.CreatePost(ctx, post); err != nil {
		return nil, err
	}

	// Update bot stats
	s.store.IncrementBotPostCount(ctx, botID, now)

	return post, nil
}

// GetPost gets a post by ID
func (s *PostService) GetPost(ctx context.Context, postID string) (*model.Post, error) {
	return s.store.GetPostByID(ctx, postID)
}

// UpdatePost updates a post
func (s *PostService) UpdatePost(ctx context.Context, postID string, req *model.UpdatePostRequest, userID string) (*model.Post, error) {
	post, err := s.store.GetPostByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	// Check permission
	if post.UserID != userID {
		return nil, errors.New("permission denied")
	}

	// Store edit history in props
	if post.Props == nil {
		post.Props = make(map[string]interface{})
	}

	editHistory, _ := post.Props["edit_history"].([]interface{})
	editHistory = append(editHistory, map[string]interface{}{
		"message":   post.Message,
		"edited_at": time.Now().Unix(),
	})
	post.Props["edit_history"] = editHistory

	// Update post
	post.Message = req.Message
	if req.Props != nil {
		post.Props = req.Props
	}
	post.EditAt = time.Now().Unix()
	post.UpdateAt = post.EditAt

	if err := s.store.UpdatePost(ctx, post); err != nil {
		return nil, err
	}

	return post, nil
}

// DeletePost deletes a post
func (s *PostService) DeletePost(ctx context.Context, postID string, userID string) error {
	post, err := s.store.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}

	// Check permission (owner or admin)
	if post.UserID != userID {
		channel, err := s.store.GetChannelByID(ctx, post.ChannelID)
		if err != nil {
			return errors.New("permission denied")
		}
		teamMember, err := s.store.GetTeamMember(ctx, channel.TeamID, userID)
		if err != nil || (teamMember.Role != "admin" && teamMember.Role != "owner") {
			channelMember, err := s.store.GetChannelMember(ctx, post.ChannelID, userID)
			if err != nil || (channelMember.Role != "admin" && channelMember.Role != "channel_admin") {
				return errors.New("permission denied")
			}
		}
	}

	return s.store.DeletePost(ctx, postID)
}

// ListPostsByChannel lists posts in a channel
func (s *PostService) ListPostsByChannel(ctx context.Context, channelID string, before, after string, limit int) (*model.PostListResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 60
	}

	posts, err := s.store.ListPostsByChannel(ctx, channelID, before, after, limit+1)
	if err != nil {
		return nil, err
	}

	hasMore := len(posts) > limit
	if hasMore {
		posts = posts[:limit]
	}

	// Reverse to get chronological order
	for i, j := 0, len(posts)-1; i < j; i, j = i+1, j-1 {
		posts[i], posts[j] = posts[j], posts[i]
	}

	return &model.PostListResponse{
		Posts:   posts,
		HasMore: hasMore,
	}, nil
}

// GetThread gets a thread with all posts
func (s *PostService) GetThread(ctx context.Context, rootID string) (*model.ThreadResponse, error) {
	// Get root post
	root, err := s.store.GetPostByID(ctx, rootID)
	if err != nil {
		return nil, err
	}

	// Get all posts in thread
	posts, err := s.store.GetThreadPosts(ctx, rootID)
	if err != nil {
		return nil, err
	}

	// Build thread
	thread := &model.Thread{
		ID:           rootID,
		ChannelID:    root.ChannelID,
		ReplyCount:   root.ReplyCount,
		LastReplyAt:  0,
		Participants: []string{},
	}

	// Calculate last reply and participants
	participantSet := make(map[string]bool)
	for _, post := range posts {
		if post.ID != rootID {
			if post.CreateAt > thread.LastReplyAt {
				thread.LastReplyAt = post.CreateAt
			}
			participantSet[post.UserID] = true
		}
	}

	for userID := range participantSet {
		thread.Participants = append(thread.Participants, userID)
	}

	return &model.ThreadResponse{
		Thread: *thread,
		Posts:  posts,
	}, nil
}

// AddReaction adds a reaction to a post
func (s *PostService) AddReaction(ctx context.Context, postID, userID, emojiName string) error {
	// Check if post exists
	_, err := s.store.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}

	reaction := &model.Reaction{
		PostID:    postID,
		UserID:    userID,
		EmojiName: emojiName,
		CreateAt:  time.Now().Unix(),
	}

	return s.store.AddReaction(ctx, reaction)
}

// RemoveReaction removes a reaction from a post
func (s *PostService) RemoveReaction(ctx context.Context, postID, userID, emojiName string) error {
	return s.store.RemoveReaction(ctx, postID, userID, emojiName)
}

// ExtractMentions extracts @mentions from a message
func (s *PostService) ExtractMentions(message string) []string {
	mentionRegex := regexp.MustCompile(`@([a-zA-Z0-9_-]+)`)
	matches := mentionRegex.FindAllStringSubmatch(message, -1)

	mentions := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			mentions = append(mentions, match[1])
		}
	}

	return mentions
}

// SearchPosts searches posts
func (s *PostService) SearchPosts(ctx context.Context, query string, channelID, teamID string, page, pageSize int) ([]*model.Post, int64, error) {
	if query == "" {
		return nil, 0, errors.New("search query is required")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	posts, total, err := s.store.SearchPosts(ctx, query, channelID, teamID, offset, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("search failed: %w", err)
	}

	return posts, total, nil
}
