// Package service provides forum business logic
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"gaas-platform/backend/internal/forum/repository"
	"gaas-platform/backend/internal/forum/types"
)

var (
	ErrPostNotFound       = errors.New("post not found")
	ErrCommentNotFound    = errors.New("comment not found")
	ErrCategoryNotFound   = errors.New("category not found")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrPostLocked         = errors.New("post is locked")
	ErrUserBanned         = errors.New("user is banned")
	ErrInvalidContent     = errors.New("content contains sensitive words")
	ErrDuplicateLike      = errors.New("already liked")
	ErrDuplicateFavorite  = errors.New("already favorited")
	ErrDuplicateFollow    = errors.New("already following")
	ErrSelfFollow         = errors.New("cannot follow yourself")
	ErrSelfMessage        = errors.New("cannot message yourself")
)

// ForumService defines forum business logic interface
type ForumService interface {
	// Post operations
	CreatePost(ctx context.Context, userID, userName, userAvatar string, req *types.CreatePostRequest) (*types.PostResponse, error)
	GetPost(ctx context.Context, postID, userID string) (*types.PostResponse, error)
	UpdatePost(ctx context.Context, postID, userID string, req *types.UpdatePostRequest) (*types.PostResponse, error)
	DeletePost(ctx context.Context, postID, userID string, isAdmin bool) error
	ListPosts(ctx context.Context, req *types.ListPostsRequest, userID string) (*types.ListPostsResponse, error)

	// Category operations
	CreateCategory(ctx context.Context, req *types.CreateCategoryRequest) (*types.CategoryResponse, error)
	GetCategory(ctx context.Context, categoryID string) (*types.CategoryResponse, error)
	ListCategories(ctx context.Context) ([]types.CategoryResponse, error)
	UpdateCategory(ctx context.Context, categoryID string, req *types.UpdateCategoryRequest) (*types.CategoryResponse, error)
	DeleteCategory(ctx context.Context, categoryID string) error

	// Tag operations
	ListTags(ctx context.Context, limit int) ([]types.TagResponse, error)

	// Comment operations
	CreateComment(ctx context.Context, userID, userName, userAvatar string, req *types.CreateCommentRequest) (*types.CommentResponse, error)
	GetComment(ctx context.Context, commentID string) (*types.CommentResponse, error)
	UpdateComment(ctx context.Context, commentID, userID string, req *types.UpdateCommentRequest) (*types.CommentResponse, error)
	DeleteComment(ctx context.Context, commentID, userID string, isAdmin bool) error
	ListComments(ctx context.Context, req *types.ListCommentsRequest, userID string) (*types.ListCommentsResponse, error)

	// User interaction operations
	LikePost(ctx context.Context, userID, postID string) error
	UnlikePost(ctx context.Context, userID, postID string) error
	LikeComment(ctx context.Context, userID, commentID string) error
	UnlikeComment(ctx context.Context, userID, commentID string) error
	DislikeComment(ctx context.Context, userID, commentID string) error
	UndislikeComment(ctx context.Context, userID, commentID string) error
	FavoritePost(ctx context.Context, userID, postID string) error
	UnfavoritePost(ctx context.Context, userID, postID string) error

	// Follow operations
	FollowUser(ctx context.Context, followerID string, req *types.FollowRequest) error
	UnfollowUser(ctx context.Context, followerID, followingID string) error
	IsFollowing(ctx context.Context, followerID, followingID string) (bool, error)
	ListFollowers(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error)
	ListFollowing(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error)

	// Private message operations
	SendMessage(ctx context.Context, senderID, senderName string, req *types.SendMessageRequest) (*types.MessageResponse, error)
	ListMessages(ctx context.Context, userID1, userID2 string, page, pageSize int) (*ListMessagesResponse, error)
	ListConversations(ctx context.Context, userID string) ([]string, error)
	MarkMessageAsRead(ctx context.Context, messageID, userID string) error
	CountUnreadMessages(ctx context.Context, userID string) (int64, error)

	// Report operations
	CreateReport(ctx context.Context, reporterID string, req *types.ReportRequest) (*types.ReportResponse, error)
	GetReport(ctx context.Context, reportID string) (*types.ReportResponse, error)
	ListReports(ctx context.Context, status string, page, pageSize int) ([]types.ReportResponse, int64, error)
	HandleReport(ctx context.Context, reportID, handlerID, note string, action string) error

	// Moderation operations
	ModerateContent(ctx context.Context, content string) (*types.ModerateContentResponse, error)
	PinPost(ctx context.Context, postID string, isPinned bool) error
	SetEssence(ctx context.Context, postID string, isEssence bool) error
	LockPost(ctx context.Context, postID string, isLocked bool) error
	BanUser(ctx context.Context, userID, reason, bannedBy string, duration *time.Duration) error
	UnbanUser(ctx context.Context, banID, unbannedBy string) error

	// Notification operations
	ListNotifications(ctx context.Context, userID string, page, pageSize int) ([]types.NotificationResponse, int64, error)
	MarkNotificationAsRead(ctx context.Context, notificationID, userID string) error
	MarkAllNotificationsAsRead(ctx context.Context, userID string) error
	CountUnreadNotifications(ctx context.Context, userID string) (int64, error)

	// Search operations
	Search(ctx context.Context, req *types.SearchRequest) (*types.SearchResponse, error)

	// User stats
	GetUserStats(ctx context.Context, userID string) (*types.UserStatsResponse, error)
}

// ListMessagesResponse represents list messages response
type ListMessagesResponse struct {
	Messages   []types.MessageResponse `json:"messages"`
	Total      int64                   `json:"total"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"page_size"`
	TotalPages int                     `json:"total_pages"`
}

// forumService implements ForumService
type forumService struct {
	repo repository.ForumRepository
}

// NewForumService creates a new forum service
func NewForumService(repo repository.ForumRepository) ForumService {
	return &forumService{repo: repo}
}

// CreatePost creates a new post
func (s *forumService) CreatePost(ctx context.Context, userID, userName, userAvatar string, req *types.CreatePostRequest) (*types.PostResponse, error) {
	// Check if user is banned
	if _, err := s.repo.GetActiveBan(ctx, userID); err == nil {
		return nil, ErrUserBanned
	}

	// Moderate content
	moderation, err := s.ModerateContent(ctx, req.Content)
	if err != nil {
		return nil, err
	}
	if !moderation.IsSafe {
		return nil, fmt.Errorf("%w: %v", ErrInvalidContent, moderation.Violations)
	}

	// Get or create tags
	var tags []types.Tag
	if len(req.Tags) > 0 {
		tags, err = s.repo.GetOrCreateTags(ctx, req.Tags)
		if err != nil {
			return nil, err
		}
	}

	// Create post
	post := &types.Post{
		Title:        req.Title,
		Content:      req.Content,
		Summary:      req.Summary,
		AuthorID:     userID,
		AuthorName:   userName,
		AuthorAvatar: userAvatar,
		CategoryID:   req.CategoryID,
		Tags:         tags,
		Status:       types.PostStatusPublished,
		Type:         req.Type,
	}

	if post.Type == "" {
		post.Type = types.PostTypeNormal
	}

	now := time.Now()
	post.PublishedAt = &now

	if err := s.repo.CreatePost(ctx, post); err != nil {
		return nil, err
	}

	return s.toPostResponse(ctx, post, userID)
}

// GetPost gets a post by ID
func (s *forumService) GetPost(ctx context.Context, postID, userID string) (*types.PostResponse, error) {
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	// Increment view count
	_ = s.repo.IncrementViewCount(ctx, postID)
	post.ViewCount++

	return s.toPostResponse(ctx, post, userID)
}

// UpdatePost updates a post
func (s *forumService) UpdatePost(ctx context.Context, postID, userID string, req *types.UpdatePostRequest) (*types.PostResponse, error) {
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	// Check ownership
	if post.AuthorID != userID {
		return nil, ErrUnauthorized
	}

	// Update fields
	if req.Title != "" {
		post.Title = req.Title
	}
	if req.Content != "" {
		// Moderate content
		moderation, err := s.ModerateContent(ctx, req.Content)
		if err != nil {
			return nil, err
		}
		if !moderation.IsSafe {
			return nil, fmt.Errorf("%w: %v", ErrInvalidContent, moderation.Violations)
		}
		post.Content = req.Content
	}
	if req.Summary != "" {
		post.Summary = req.Summary
	}
	if req.CategoryID != "" {
		post.CategoryID = req.CategoryID
	}
	if len(req.Tags) > 0 {
		tags, err := s.repo.GetOrCreateTags(ctx, req.Tags)
		if err != nil {
			return nil, err
		}
		post.Tags = tags
	}

	post.UpdatedAt = time.Now()

	if err := s.repo.UpdatePost(ctx, post); err != nil {
		return nil, err
	}

	return s.toPostResponse(ctx, post, userID)
}

// DeletePost deletes a post
func (s *forumService) DeletePost(ctx context.Context, postID, userID string, isAdmin bool) error {
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return ErrPostNotFound
		}
		return err
	}

	// Check ownership or admin
	if post.AuthorID != userID && !isAdmin {
		return ErrUnauthorized
	}

	return s.repo.DeletePost(ctx, postID)
}

// ListPosts lists posts with filters
func (s *forumService) ListPosts(ctx context.Context, req *types.ListPostsRequest, userID string) (*types.ListPostsResponse, error) {
	// Set defaults
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	posts, total, err := s.repo.ListPosts(ctx, req)
	if err != nil {
		return nil, err
	}

	responses := make([]types.PostResponse, len(posts))
	for i, post := range posts {
		resp, _ := s.toPostResponse(ctx, &post, userID)
		responses[i] = *resp
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &types.ListPostsResponse{
		Posts:      responses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// CreateCategory creates a new category
func (s *forumService) CreateCategory(ctx context.Context, req *types.CreateCategoryRequest) (*types.CategoryResponse, error) {
	category := &types.Category{
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		Color:       req.Color,
		SortOrder:   req.SortOrder,
		ParentID:    req.ParentID,
	}

	if err := s.repo.CreateCategory(ctx, category); err != nil {
		return nil, err
	}

	return s.toCategoryResponse(category), nil
}

// GetCategory gets a category by ID
func (s *forumService) GetCategory(ctx context.Context, categoryID string) (*types.CategoryResponse, error) {
	category, err := s.repo.GetCategoryByID(ctx, categoryID)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	return s.toCategoryResponse(category), nil
}

// ListCategories lists all categories
func (s *forumService) ListCategories(ctx context.Context) ([]types.CategoryResponse, error) {
	categories, err := s.repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]types.CategoryResponse, len(categories))
	for i, category := range categories {
		responses[i] = *s.toCategoryResponse(&category)
	}

	return responses, nil
}

// UpdateCategory updates a category
func (s *forumService) UpdateCategory(ctx context.Context, categoryID string, req *types.UpdateCategoryRequest) (*types.CategoryResponse, error) {
	category, err := s.repo.GetCategoryByID(ctx, categoryID)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	if req.Name != "" {
		category.Name = req.Name
	}
	if req.Description != "" {
		category.Description = req.Description
	}
	if req.Icon != "" {
		category.Icon = req.Icon
	}
	if req.Color != "" {
		category.Color = req.Color
	}
	if req.IsVisible != nil {
		category.IsVisible = *req.IsVisible
	}
	category.SortOrder = req.SortOrder
	category.UpdatedAt = time.Now()

	if err := s.repo.UpdateCategory(ctx, category); err != nil {
		return nil, err
	}

	return s.toCategoryResponse(category), nil
}

// DeleteCategory deletes a category
func (s *forumService) DeleteCategory(ctx context.Context, categoryID string) error {
	if _, err := s.repo.GetCategoryByID(ctx, categoryID); err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}

	return s.repo.DeleteCategory(ctx, categoryID)
}

// ListTags lists popular tags
func (s *forumService) ListTags(ctx context.Context, limit int) ([]types.TagResponse, error) {
	if limit <= 0 {
		limit = 20
	}

	tags, err := s.repo.ListTags(ctx, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]types.TagResponse, len(tags))
	for i, tag := range tags {
		responses[i] = *s.toTagResponse(&tag)
	}

	return responses, nil
}

// CreateComment creates a new comment
func (s *forumService) CreateComment(ctx context.Context, userID, userName, userAvatar string, req *types.CreateCommentRequest) (*types.CommentResponse, error) {
	// Check if user is banned
	if _, err := s.repo.GetActiveBan(ctx, userID); err == nil {
		return nil, ErrUserBanned
	}

	// Check if post exists and is not locked
	post, err := s.repo.GetPostByID(ctx, req.PostID)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}

	if post.IsLocked {
		return nil, ErrPostLocked
	}

	// Moderate content
	moderation, err := s.ModerateContent(ctx, req.Content)
	if err != nil {
		return nil, err
	}
	if !moderation.IsSafe {
		return nil, fmt.Errorf("%w: %v", ErrInvalidContent, moderation.Violations)
	}

	// Extract mentions
	mentions := s.extractMentions(req.Content)

	comment := &types.Comment{
		PostID:       req.PostID,
		ParentID:     req.ParentID,
		AuthorID:     userID,
		AuthorName:   userName,
		AuthorAvatar: userAvatar,
		Content:      req.Content,
		Status:       types.CommentStatusNormal,
	}

	if err := s.repo.CreateComment(ctx, comment); err != nil {
		return nil, err
	}

	// Create mention records and notifications
	mentionedUserIDs := make(map[string]bool)
	for _, mentionUserName := range mentions {
		mentionedUserID, err := s.repo.GetUserIDByName(ctx, mentionUserName)
		if err != nil || mentionedUserID == "" || mentionedUserID == userID {
			continue
		}
		if mentionedUserIDs[mentionedUserID] {
			continue
		}
		mentionedUserIDs[mentionedUserID] = true

		mention := &types.Mention{
			CommentID: comment.ID,
			UserID:    mentionedUserID,
			UserName:  mentionUserName,
		}
		_ = s.repo.CreateMention(ctx, mention)

		// Create notification for mentioned user
		notification := &types.Notification{
			UserID:     mentionedUserID,
			Type:       "mention",
			Title:      "You were mentioned in a comment",
			Content:    fmt.Sprintf("%s mentioned you in a comment on \"%s\"", userName, post.Title),
			TargetID:   comment.ID,
			TargetType: "comment",
		}
		_ = s.repo.CreateNotification(ctx, notification)
	}

	// Create notification for post author (if not already mentioned)
	if post.AuthorID != userID && !mentionedUserIDs[post.AuthorID] {
		notification := &types.Notification{
			UserID:     post.AuthorID,
			Type:       "comment",
			Title:      "New comment on your post",
			Content:    fmt.Sprintf("%s commented on your post \"%s\"", userName, post.Title),
			TargetID:   comment.ID,
			TargetType: "comment",
		}
		_ = s.repo.CreateNotification(ctx, notification)
	}

	return s.toCommentResponse(ctx, comment, userID)
}

// GetComment gets a comment by ID
func (s *forumService) GetComment(ctx context.Context, commentID string) (*types.CommentResponse, error) {
	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}

	return s.toCommentResponse(ctx, comment, "")
}

// UpdateComment updates a comment
func (s *forumService) UpdateComment(ctx context.Context, commentID, userID string, req *types.UpdateCommentRequest) (*types.CommentResponse, error) {
	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}

	// Check ownership
	if comment.AuthorID != userID {
		return nil, ErrUnauthorized
	}

	// Moderate content
	moderation, err := s.ModerateContent(ctx, req.Content)
	if err != nil {
		return nil, err
	}
	if !moderation.IsSafe {
		return nil, fmt.Errorf("%w: %v", ErrInvalidContent, moderation.Violations)
	}

	comment.Content = req.Content
	comment.UpdatedAt = time.Now()

	if err := s.repo.UpdateComment(ctx, comment); err != nil {
		return nil, err
	}

	return s.toCommentResponse(ctx, comment, userID)
}

// DeleteComment deletes a comment
func (s *forumService) DeleteComment(ctx context.Context, commentID, userID string, isAdmin bool) error {
	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			return ErrCommentNotFound
		}
		return err
	}

	// Check ownership or admin
	if comment.AuthorID != userID && !isAdmin {
		return ErrUnauthorized
	}

	return s.repo.DeleteComment(ctx, commentID)
}

// ListComments lists comments for a post
func (s *forumService) ListComments(ctx context.Context, req *types.ListCommentsRequest, userID string) (*types.ListCommentsResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	comments, total, err := s.repo.ListComments(ctx, req)
	if err != nil {
		return nil, err
	}

	responses := make([]types.CommentResponse, len(comments))
	for i, comment := range comments {
		resp, _ := s.toCommentResponse(ctx, &comment, userID)

		// Load replies
		replies, _ := s.repo.ListReplies(ctx, comment.ID)
		replyResponses := make([]types.CommentResponse, len(replies))
		for j, reply := range replies {
			replyResp, _ := s.toCommentResponse(ctx, &reply, userID)
			replyResponses[j] = *replyResp
		}
		resp.Replies = replyResponses

		responses[i] = *resp
	}

	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	return &types.ListCommentsResponse{
		Comments:   responses,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// LikePost likes a post
func (s *forumService) LikePost(ctx context.Context, userID, postID string) error {
	// Check if already liked
	if liked, _ := s.repo.HasInteracted(ctx, userID, postID, "like"); liked {
		return ErrDuplicateLike
	}

	interaction := &types.UserInteraction{
		UserID:     userID,
		TargetID:   postID,
		TargetType: "post",
		Action:     "like",
	}

	if err := s.repo.CreateInteraction(ctx, interaction); err != nil {
		return err
	}

	// Update post like count
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}
	post.LikeCount++
	return s.repo.UpdatePost(ctx, post)
}

// UnlikePost unlikes a post
func (s *forumService) UnlikePost(ctx context.Context, userID, postID string) error {
	if err := s.repo.DeleteInteraction(ctx, userID, postID, "like"); err != nil {
		return err
	}

	// Update post like count
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}
	if post.LikeCount > 0 {
		post.LikeCount--
		return s.repo.UpdatePost(ctx, post)
	}

	return nil
}

// LikeComment likes a comment
func (s *forumService) LikeComment(ctx context.Context, userID, commentID string) error {
	if liked, _ := s.repo.HasInteracted(ctx, userID, commentID, "like"); liked {
		return ErrDuplicateLike
	}

	interaction := &types.UserInteraction{
		UserID:     userID,
		TargetID:   commentID,
		TargetType: "comment",
		Action:     "like",
	}

	if err := s.repo.CreateInteraction(ctx, interaction); err != nil {
		return err
	}

	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	comment.LikeCount++
	return s.repo.UpdateComment(ctx, comment)
}

// UnlikeComment unlikes a comment
func (s *forumService) UnlikeComment(ctx context.Context, userID, commentID string) error {
	if err := s.repo.DeleteInteraction(ctx, userID, commentID, "like"); err != nil {
		return err
	}

	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment.LikeCount > 0 {
		comment.LikeCount--
		return s.repo.UpdateComment(ctx, comment)
	}

	return nil
}

// DislikeComment dislikes a comment
func (s *forumService) DislikeComment(ctx context.Context, userID, commentID string) error {
	if disliked, _ := s.repo.HasInteracted(ctx, userID, commentID, "dislike"); disliked {
		return ErrDuplicateLike
	}

	interaction := &types.UserInteraction{
		UserID:     userID,
		TargetID:   commentID,
		TargetType: "comment",
		Action:     "dislike",
	}

	if err := s.repo.CreateInteraction(ctx, interaction); err != nil {
		return err
	}

	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	comment.DislikeCount++
	return s.repo.UpdateComment(ctx, comment)
}

// UndislikeComment undislikes a comment
func (s *forumService) UndislikeComment(ctx context.Context, userID, commentID string) error {
	if err := s.repo.DeleteInteraction(ctx, userID, commentID, "dislike"); err != nil {
		return err
	}

	comment, err := s.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	if comment.DislikeCount > 0 {
		comment.DislikeCount--
		return s.repo.UpdateComment(ctx, comment)
	}

	return nil
}

// FavoritePost favorites a post
func (s *forumService) FavoritePost(ctx context.Context, userID, postID string) error {
	if favorited, _ := s.repo.HasInteracted(ctx, userID, postID, "favorite"); favorited {
		return ErrDuplicateFavorite
	}

	interaction := &types.UserInteraction{
		UserID:     userID,
		TargetID:   postID,
		TargetType: "post",
		Action:     "favorite",
	}

	if err := s.repo.CreateInteraction(ctx, interaction); err != nil {
		return err
	}

	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}
	post.FavoriteCount++
	return s.repo.UpdatePost(ctx, post)
}

// UnfavoritePost unfavorites a post
func (s *forumService) UnfavoritePost(ctx context.Context, userID, postID string) error {
	if err := s.repo.DeleteInteraction(ctx, userID, postID, "favorite"); err != nil {
		return err
	}

	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}
	if post.FavoriteCount > 0 {
		post.FavoriteCount--
		return s.repo.UpdatePost(ctx, post)
	}

	return nil
}

// FollowUser follows a user
func (s *forumService) FollowUser(ctx context.Context, followerID string, req *types.FollowRequest) error {
	if followerID == req.UserID {
		return ErrSelfFollow
	}

	if following, _ := s.repo.IsFollowing(ctx, followerID, req.UserID); following {
		return ErrDuplicateFollow
	}

	follow := &types.Follow{
		FollowerID:  followerID,
		FollowingID: req.UserID,
	}

	if err := s.repo.CreateFollow(ctx, follow); err != nil {
		return err
	}

	// Create notification
	notification := &types.Notification{
		UserID:     req.UserID,
		Type:       "follow",
		Title:      "New follower",
		Content:    "Someone started following you",
		TargetID:   followerID,
		TargetType: "user",
	}
	_ = s.repo.CreateNotification(ctx, notification)

	return nil
}

// UnfollowUser unfollows a user
func (s *forumService) UnfollowUser(ctx context.Context, followerID, followingID string) error {
	return s.repo.DeleteFollow(ctx, followerID, followingID)
}

// IsFollowing checks if user is following another
func (s *forumService) IsFollowing(ctx context.Context, followerID, followingID string) (bool, error) {
	return s.repo.IsFollowing(ctx, followerID, followingID)
}

// ListFollowers lists followers
func (s *forumService) ListFollowers(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	return s.repo.ListFollowers(ctx, userID, page, pageSize)
}

// ListFollowing lists following
func (s *forumService) ListFollowing(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	return s.repo.ListFollowing(ctx, userID, page, pageSize)
}

// SendMessage sends a private message
func (s *forumService) SendMessage(ctx context.Context, senderID, senderName string, req *types.SendMessageRequest) (*types.MessageResponse, error) {
	if senderID == req.ReceiverID {
		return nil, ErrSelfMessage
	}

	// Check if user is banned
	if _, err := s.repo.GetActiveBan(ctx, senderID); err == nil {
		return nil, ErrUserBanned
	}

	message := &types.PrivateMessage{
		SenderID:   senderID,
		ReceiverID: req.ReceiverID,
		Content:    req.Content,
	}

	if err := s.repo.CreateMessage(ctx, message); err != nil {
		return nil, err
	}

	// Create notification
	notification := &types.Notification{
		UserID:     req.ReceiverID,
		Type:       "message",
		Title:      "New message",
		Content:    fmt.Sprintf("You have a new message from %s", senderName),
		TargetID:   message.ID,
		TargetType: "message",
	}
	_ = s.repo.CreateNotification(ctx, notification)

	return &types.MessageResponse{
		ID:         message.ID,
		SenderID:   message.SenderID,
		SenderName: senderName,
		ReceiverID: message.ReceiverID,
		Content:    message.Content,
		IsRead:     message.IsRead,
		ReadAt:     message.ReadAt,
		CreatedAt:  message.CreatedAt,
	}, nil
}

// ListMessages lists messages between two users
func (s *forumService) ListMessages(ctx context.Context, userID1, userID2 string, page, pageSize int) (*ListMessagesResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	messages, total, err := s.repo.ListMessages(ctx, userID1, userID2, page, pageSize)
	if err != nil {
		return nil, err
	}

	responses := make([]types.MessageResponse, len(messages))
	for i, msg := range messages {
		responses[i] = types.MessageResponse{
			ID:         msg.ID,
			SenderID:   msg.SenderID,
			ReceiverID: msg.ReceiverID,
			Content:    msg.Content,
			IsRead:     msg.IsRead,
			ReadAt:     msg.ReadAt,
			CreatedAt:  msg.CreatedAt,
		}
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &ListMessagesResponse{
		Messages:   responses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// ListConversations lists conversation partners
func (s *forumService) ListConversations(ctx context.Context, userID string) ([]string, error) {
	return s.repo.ListConversations(ctx, userID)
}

// MarkMessageAsRead marks a message as read
func (s *forumService) MarkMessageAsRead(ctx context.Context, messageID, userID string) error {
	message, err := s.repo.GetMessageByID(ctx, messageID)
	if err != nil {
		return err
	}

	// Check ownership
	if message.ReceiverID != userID {
		return ErrUnauthorized
	}

	return s.repo.MarkMessageAsRead(ctx, messageID)
}

// CountUnreadMessages counts unread messages
func (s *forumService) CountUnreadMessages(ctx context.Context, userID string) (int64, error) {
	return s.repo.CountUnreadMessages(ctx, userID)
}

// CreateReport creates a report
func (s *forumService) CreateReport(ctx context.Context, reporterID string, req *types.ReportRequest) (*types.ReportResponse, error) {
	report := &types.Report{
		ReporterID:  reporterID,
		TargetID:    req.TargetID,
		TargetType:  req.TargetType,
		Reason:      req.Reason,
		Description: req.Description,
		Status:      "pending",
	}

	if err := s.repo.CreateReport(ctx, report); err != nil {
		return nil, err
	}

	return s.toReportResponse(report), nil
}

// GetReport gets a report
func (s *forumService) GetReport(ctx context.Context, reportID string) (*types.ReportResponse, error) {
	report, err := s.repo.GetReportByID(ctx, reportID)
	if err != nil {
		return nil, err
	}

	return s.toReportResponse(report), nil
}

// ListReports lists reports
func (s *forumService) ListReports(ctx context.Context, status string, page, pageSize int) ([]types.ReportResponse, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	reports, total, err := s.repo.ListReports(ctx, status, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]types.ReportResponse, len(reports))
	for i, report := range reports {
		responses[i] = *s.toReportResponse(&report)
	}

	return responses, total, nil
}

// HandleReport handles a report
func (s *forumService) HandleReport(ctx context.Context, reportID, handlerID, note string, action string) error {
	report, err := s.repo.GetReportByID(ctx, reportID)
	if err != nil {
		return err
	}

	report.Status = "resolved"
	report.HandlerID = &handlerID
	report.HandlerNote = note
	now := time.Now()
	report.ResolvedAt = &now

	// Perform action
	switch action {
	case "ban_user":
		// Ban the content author
		var authorID string
		if report.TargetType == "post" {
			post, err := s.repo.GetPostByID(ctx, report.TargetID)
			if err == nil && post != nil {
				authorID = post.AuthorID
			}
		} else if report.TargetType == "comment" {
			comment, err := s.repo.GetCommentByID(ctx, report.TargetID)
			if err == nil && comment != nil {
				authorID = comment.AuthorID
			}
		}
		if authorID != "" {
			_ = s.BanUser(ctx, authorID, "Banned due to report #"+report.ID, handlerID, nil)
		}
	case "delete_content":
		// Delete the reported content
		if report.TargetType == "post" {
			_ = s.repo.DeletePost(ctx, report.TargetID)
		} else if report.TargetType == "comment" {
			_ = s.repo.DeleteComment(ctx, report.TargetID)
		}
	}

	return s.repo.UpdateReport(ctx, report)
}

// ModerateContent moderates content for sensitive words
func (s *forumService) ModerateContent(ctx context.Context, content string) (*types.ModerateContentResponse, error) {
	violations, err := s.repo.CheckSensitiveContent(ctx, content)
	if err != nil {
		return nil, err
	}

	isSafe := len(violations) == 0
	score := 1.0
	if !isSafe {
		score = 1.0 - float64(len(violations))*0.1
		if score < 0 {
			score = 0
		}
	}

	return &types.ModerateContentResponse{
		IsSafe:     isSafe,
		Score:      score,
		Violations: violations,
	}, nil
}

// PinPost pins or unpins a post
func (s *forumService) PinPost(ctx context.Context, postID string, isPinned bool) error {
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}

	post.IsPinned = isPinned
	return s.repo.UpdatePost(ctx, post)
}

// SetEssence sets or unsets essence status
func (s *forumService) SetEssence(ctx context.Context, postID string, isEssence bool) error {
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}

	post.IsEssence = isEssence
	return s.repo.UpdatePost(ctx, post)
}

// LockPost locks or unlocks a post
func (s *forumService) LockPost(ctx context.Context, postID string, isLocked bool) error {
	post, err := s.repo.GetPostByID(ctx, postID)
	if err != nil {
		return err
	}

	post.IsLocked = isLocked
	return s.repo.UpdatePost(ctx, post)
}

// BanUser bans a user
func (s *forumService) BanUser(ctx context.Context, userID, reason, bannedBy string, duration *time.Duration) error {
	ban := &types.UserBan{
		UserID:      userID,
		Reason:      reason,
		BannedBy:    bannedBy,
		BannedAt:    time.Now(),
		IsPermanent: duration == nil,
	}

	if duration != nil {
		expiresAt := time.Now().Add(*duration)
		ban.ExpiresAt = &expiresAt
	}

	return s.repo.CreateUserBan(ctx, ban)
}

// UnbanUser unbans a user
func (s *forumService) UnbanUser(ctx context.Context, banID, unbannedBy string) error {
	return s.repo.UnbanUser(ctx, banID, unbannedBy)
}

// ListNotifications lists notifications
func (s *forumService) ListNotifications(ctx context.Context, userID string, page, pageSize int) ([]types.NotificationResponse, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	notifications, total, err := s.repo.ListNotifications(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]types.NotificationResponse, len(notifications))
	for i, notification := range notifications {
		responses[i] = *s.toNotificationResponse(&notification)
	}

	return responses, total, nil
}

// MarkNotificationAsRead marks a notification as read
func (s *forumService) MarkNotificationAsRead(ctx context.Context, notificationID, userID string) error {
	notification, err := s.repo.GetNotificationByID(ctx, notificationID)
	if err != nil {
		return err
	}
	if notification.UserID != userID {
		return errors.New("notification does not belong to user")
	}
	return s.repo.MarkNotificationAsRead(ctx, notificationID)
}

// MarkAllNotificationsAsRead marks all notifications as read
func (s *forumService) MarkAllNotificationsAsRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllNotificationsAsRead(ctx, userID)
}

// CountUnreadNotifications counts unread notifications
func (s *forumService) CountUnreadNotifications(ctx context.Context, userID string) (int64, error) {
	return s.repo.CountUnreadNotifications(ctx, userID)
}

// Search searches posts and comments
func (s *forumService) Search(ctx context.Context, req *types.SearchRequest) (*types.SearchResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	response := &types.SearchResponse{
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	switch req.Type {
	case "post", "all":
		posts, total, err := s.repo.SearchPosts(ctx, req.Keyword, req.Page, req.PageSize)
		if err != nil {
			return nil, err
		}

		postResponses := make([]types.PostResponse, len(posts))
		for i, post := range posts {
			resp, _ := s.toPostResponse(ctx, &post, "")
			postResponses[i] = *resp
		}
		response.Posts = postResponses
		response.Total = total

	case "comment":
		comments, total, err := s.repo.SearchComments(ctx, req.Keyword, req.Page, req.PageSize)
		if err != nil {
			return nil, err
		}

		commentResponses := make([]types.CommentResponse, len(comments))
		for i, comment := range comments {
			resp, _ := s.toCommentResponse(ctx, &comment, "")
			commentResponses[i] = *resp
		}
		response.Comments = commentResponses
		response.Total = total
	}

	return response, nil
}

// GetUserStats gets user statistics
func (s *forumService) GetUserStats(ctx context.Context, userID string) (*types.UserStatsResponse, error) {
	return s.repo.GetUserStats(ctx, userID)
}

// Helper methods

func (s *forumService) toPostResponse(ctx context.Context, post *types.Post, userID string) (*types.PostResponse, error) {
	// Get category name
	categoryName := ""
	if post.CategoryID != "" {
		category, err := s.repo.GetCategoryByID(ctx, post.CategoryID)
		if err == nil {
			categoryName = category.Name
		}
	}

	// Check if user liked/favorited
	isLiked := false
	isFavorited := false
	if userID != "" {
		isLiked, _ = s.repo.HasInteracted(ctx, userID, post.ID, "like")
		isFavorited, _ = s.repo.HasInteracted(ctx, userID, post.ID, "favorite")
	}

	return &types.PostResponse{
		ID:            post.ID,
		Title:         post.Title,
		Content:       post.Content,
		Summary:       post.Summary,
		AuthorID:      post.AuthorID,
		AuthorName:    post.AuthorName,
		AuthorAvatar:  post.AuthorAvatar,
		CategoryID:    post.CategoryID,
		CategoryName:  categoryName,
		Tags:          post.Tags,
		Status:        post.Status,
		Type:          post.Type,
		IsPinned:      post.IsPinned,
		IsEssence:     post.IsEssence,
		IsLocked:      post.IsLocked,
		ViewCount:     post.ViewCount,
		LikeCount:     post.LikeCount,
		CommentCount:  post.CommentCount,
		FavoriteCount: post.FavoriteCount,
		IsLiked:       isLiked,
		IsFavorited:   isFavorited,
		LastCommentAt: post.LastCommentAt,
		PublishedAt:   post.PublishedAt,
		CreatedAt:     post.CreatedAt,
		UpdatedAt:     post.UpdatedAt,
	}, nil
}

func (s *forumService) toCategoryResponse(category *types.Category) *types.CategoryResponse {
	return &types.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		Icon:        category.Icon,
		Color:       category.Color,
		SortOrder:   category.SortOrder,
		PostCount:   category.PostCount,
		ParentID:    category.ParentID,
		IsVisible:   category.IsVisible,
		CreatedAt:   category.CreatedAt,
	}
}

func (s *forumService) toTagResponse(tag *types.Tag) *types.TagResponse {
	return &types.TagResponse{
		ID:        tag.ID,
		Name:      tag.Name,
		Color:     tag.Color,
		PostCount: tag.PostCount,
		CreatedAt: tag.CreatedAt,
	}
}

func (s *forumService) toCommentResponse(ctx context.Context, comment *types.Comment, userID string) (*types.CommentResponse, error) {
	isLiked := false
	isDisliked := false
	if userID != "" {
		isLiked, _ = s.repo.HasInteracted(ctx, userID, comment.ID, "like")
		isDisliked, _ = s.repo.HasInteracted(ctx, userID, comment.ID, "dislike")
	}

	return &types.CommentResponse{
		ID:           comment.ID,
		PostID:       comment.PostID,
		ParentID:     comment.ParentID,
		AuthorID:     comment.AuthorID,
		AuthorName:   comment.AuthorName,
		AuthorAvatar: comment.AuthorAvatar,
		Content:      comment.Content,
		Status:       comment.Status,
		LikeCount:    comment.LikeCount,
		DislikeCount: comment.DislikeCount,
		ReplyCount:   comment.ReplyCount,
		IsAccepted:   comment.IsAccepted,
		IsLiked:      isLiked,
		IsDisliked:   isDisliked,
		Mentions:     comment.Mentions,
		CreatedAt:    comment.CreatedAt,
		UpdatedAt:    comment.UpdatedAt,
	}, nil
}

func (s *forumService) toReportResponse(report *types.Report) *types.ReportResponse {
	return &types.ReportResponse{
		ID:          report.ID,
		ReporterID:  report.ReporterID,
		TargetID:    report.TargetID,
		TargetType:  report.TargetType,
		Reason:      report.Reason,
		Description: report.Description,
		Status:      report.Status,
		HandlerID:   report.HandlerID,
		HandlerNote: report.HandlerNote,
		ResolvedAt:  report.ResolvedAt,
		CreatedAt:   report.CreatedAt,
	}
}

func (s *forumService) toNotificationResponse(notification *types.Notification) *types.NotificationResponse {
	return &types.NotificationResponse{
		ID:         notification.ID,
		Type:       notification.Type,
		Title:      notification.Title,
		Content:    notification.Content,
		TargetID:   notification.TargetID,
		TargetType: notification.TargetType,
		IsRead:     notification.IsRead,
		ReadAt:     notification.ReadAt,
		CreatedAt:  notification.CreatedAt,
	}
}

func (s *forumService) extractMentions(content string) []string {
	// Extract @mentions using regex
	re := regexp.MustCompile(`@(\w+)`)
	matches := re.FindAllStringSubmatch(content, -1)

	var mentions []string
	for _, match := range matches {
		if len(match) > 1 {
			mentions = append(mentions, match[1])
		}
	}

	return mentions
}
