// Package repository provides forum data access layer
package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"gaas-platform/backend/internal/forum/types"

	"gorm.io/gorm"
)

var (
	ErrPostNotFound    = errors.New("post not found")
	ErrCommentNotFound = errors.New("comment not found")
	ErrCategoryNotFound = errors.New("category not found")
	ErrDuplicateEntry  = errors.New("duplicate entry")
)

// ForumRepository defines forum data access interface
type ForumRepository interface {
	// Post operations
	CreatePost(ctx context.Context, post *types.Post) error
	GetPostByID(ctx context.Context, id string) (*types.Post, error)
	UpdatePost(ctx context.Context, post *types.Post) error
	DeletePost(ctx context.Context, id string) error
	ListPosts(ctx context.Context, req *types.ListPostsRequest) ([]types.Post, int64, error)
	IncrementViewCount(ctx context.Context, postID string) error
	IncrementCommentCount(ctx context.Context, postID string, delta int) error

	// Category operations
	CreateCategory(ctx context.Context, category *types.Category) error
	GetCategoryByID(ctx context.Context, id string) (*types.Category, error)
	ListCategories(ctx context.Context) ([]types.Category, error)
	UpdateCategory(ctx context.Context, category *types.Category) error
	DeleteCategory(ctx context.Context, id string) error

	// Tag operations
	GetOrCreateTags(ctx context.Context, names []string) ([]types.Tag, error)
	ListTags(ctx context.Context, limit int) ([]types.Tag, error)

	// Comment operations
	CreateComment(ctx context.Context, comment *types.Comment) error
	GetCommentByID(ctx context.Context, id string) (*types.Comment, error)
	UpdateComment(ctx context.Context, comment *types.Comment) error
	DeleteComment(ctx context.Context, id string) error
	ListComments(ctx context.Context, req *types.ListCommentsRequest) ([]types.Comment, int64, error)
	ListReplies(ctx context.Context, parentID string) ([]types.Comment, error)

	// User interaction operations
	CreateInteraction(ctx context.Context, interaction *types.UserInteraction) error
	DeleteInteraction(ctx context.Context, userID, targetID, action string) error
	HasInteracted(ctx context.Context, userID, targetID, action string) (bool, error)
	CountInteractions(ctx context.Context, targetID, action string) (int64, error)

	// Follow operations
	CreateFollow(ctx context.Context, follow *types.Follow) error
	DeleteFollow(ctx context.Context, followerID, followingID string) error
	IsFollowing(ctx context.Context, followerID, followingID string) (bool, error)
	ListFollowers(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error)
	ListFollowing(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error)
	CountFollowers(ctx context.Context, userID string) (int64, error)
	CountFollowing(ctx context.Context, userID string) (int64, error)

	// Private message operations
	CreateMessage(ctx context.Context, message *types.PrivateMessage) error
	GetMessageByID(ctx context.Context, id string) (*types.PrivateMessage, error)
	ListMessages(ctx context.Context, userID1, userID2 string, page, pageSize int) ([]types.PrivateMessage, int64, error)
	ListConversations(ctx context.Context, userID string) ([]string, error)
	MarkMessageAsRead(ctx context.Context, messageID string) error
	CountUnreadMessages(ctx context.Context, userID string) (int64, error)

	// Report operations
	CreateReport(ctx context.Context, report *types.Report) error
	GetReportByID(ctx context.Context, id string) (*types.Report, error)
	ListReports(ctx context.Context, status string, page, pageSize int) ([]types.Report, int64, error)
	UpdateReport(ctx context.Context, report *types.Report) error

	// Sensitive word operations
	CreateSensitiveWord(ctx context.Context, word *types.SensitiveWord) error
	ListSensitiveWords(ctx context.Context) ([]types.SensitiveWord, error)
	DeleteSensitiveWord(ctx context.Context, id uint) error

	// User ban operations
	CreateUserBan(ctx context.Context, ban *types.UserBan) error
	GetActiveBan(ctx context.Context, userID string) (*types.UserBan, error)
	UnbanUser(ctx context.Context, banID, unbannedBy string) error

	// Notification operations
	CreateNotification(ctx context.Context, notification *types.Notification) error
	ListNotifications(ctx context.Context, userID string, page, pageSize int) ([]types.Notification, int64, error)
	GetNotificationByID(ctx context.Context, notificationID string) (*types.Notification, error)
	MarkNotificationAsRead(ctx context.Context, notificationID string) error
	MarkAllNotificationsAsRead(ctx context.Context, userID string) error
	CountUnreadNotifications(ctx context.Context, userID string) (int64, error)

	// Search operations
	SearchPosts(ctx context.Context, keyword string, page, pageSize int) ([]types.Post, int64, error)
	SearchComments(ctx context.Context, keyword string, page, pageSize int) ([]types.Comment, int64, error)

	// User stats
	GetUserStats(ctx context.Context, userID string) (*types.UserStatsResponse, error)

	// Content moderation
	CheckSensitiveContent(ctx context.Context, content string) ([]string, error)

	// Mention operations
	CreateMention(ctx context.Context, mention *types.Mention) error
	GetUserIDByName(ctx context.Context, name string) (string, error)
}

// GormForumRepository implements ForumRepository using GORM
type GormForumRepository struct {
	db *gorm.DB
}

// NewGormForumRepository creates a new GORM forum repository
func NewGormForumRepository(db *gorm.DB) *GormForumRepository {
	return &GormForumRepository{db: db}
}

// CreatePost creates a new post
func (r *GormForumRepository) CreatePost(ctx context.Context, post *types.Post) error {
	return r.db.WithContext(ctx).Create(post).Error
}

// GetPostByID gets post by ID
func (r *GormForumRepository) GetPostByID(ctx context.Context, id string) (*types.Post, error) {
	var post types.Post
	err := r.db.WithContext(ctx).
		Preload("Tags").
		First(&post, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return &post, nil
}

// UpdatePost updates a post
func (r *GormForumRepository) UpdatePost(ctx context.Context, post *types.Post) error {
	return r.db.WithContext(ctx).Save(post).Error
}

// DeletePost soft deletes a post
func (r *GormForumRepository) DeletePost(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Post{}, "id = ?", id).Error
}

// ListPosts lists posts with filters
func (r *GormForumRepository) ListPosts(ctx context.Context, req *types.ListPostsRequest) ([]types.Post, int64, error) {
	var posts []types.Post
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Post{})

	// Apply filters
	if req.CategoryID != "" {
		query = query.Where("category_id = ?", req.CategoryID)
	}
	if req.AuthorID != "" {
		query = query.Where("author_id = ?", req.AuthorID)
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	} else {
		query = query.Where("status = ?", types.PostStatusPublished)
	}
	if req.Keyword != "" {
		query = query.Where("title ILIKE ? OR content ILIKE ?", "%"+req.Keyword+"%", "%"+req.Keyword+"%")
	}
	if req.Tag != "" {
		query = query.Joins("JOIN post_tags ON post_tags.post_id = forum_posts.id").
			Joins("JOIN forum_tags ON forum_tags.id = post_tags.tag_id").
			Where("forum_tags.name = ?", req.Tag)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	switch req.SortBy {
	case "popular":
		query = query.Order("view_count DESC, created_at DESC")
	case "comments":
		query = query.Order("comment_count DESC, created_at DESC")
	default:
		query = query.Order("is_pinned DESC, created_at DESC")
	}

	// Pagination
	offset := (req.Page - 1) * req.PageSize
	if err := query.Preload("Tags").
		Limit(req.PageSize).
		Offset(offset).
		Find(&posts).Error; err != nil {
		return nil, 0, err
	}

	return posts, total, nil
}

// IncrementViewCount increments post view count
func (r *GormForumRepository) IncrementViewCount(ctx context.Context, postID string) error {
	return r.db.WithContext(ctx).
		Model(&types.Post{}).
		Where("id = ?", postID).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

// IncrementCommentCount increments post comment count
func (r *GormForumRepository) IncrementCommentCount(ctx context.Context, postID string, delta int) error {
	return r.db.WithContext(ctx).
		Model(&types.Post{}).
		Where("id = ?", postID).
		UpdateColumn("comment_count", gorm.Expr("comment_count + ?", delta)).Error
}

// CreateCategory creates a new category
func (r *GormForumRepository) CreateCategory(ctx context.Context, category *types.Category) error {
	return r.db.WithContext(ctx).Create(category).Error
}

// GetCategoryByID gets category by ID
func (r *GormForumRepository) GetCategoryByID(ctx context.Context, id string) (*types.Category, error) {
	var category types.Category
	err := r.db.WithContext(ctx).First(&category, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return &category, nil
}

// ListCategories lists all categories
func (r *GormForumRepository) ListCategories(ctx context.Context) ([]types.Category, error) {
	var categories []types.Category
	err := r.db.WithContext(ctx).
		Where("is_visible = ?", true).
		Order("sort_order ASC, created_at ASC").
		Find(&categories).Error
	return categories, err
}

// UpdateCategory updates a category
func (r *GormForumRepository) UpdateCategory(ctx context.Context, category *types.Category) error {
	return r.db.WithContext(ctx).Save(category).Error
}

// DeleteCategory deletes a category
func (r *GormForumRepository) DeleteCategory(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&types.Category{}, "id = ?", id).Error
}

// GetOrCreateTags gets or creates tags by names
func (r *GormForumRepository) GetOrCreateTags(ctx context.Context, names []string) ([]types.Tag, error) {
	var tags []types.Tag

	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		var tag types.Tag
		err := r.db.WithContext(ctx).FirstOrCreate(&tag, types.Tag{Name: name}).Error
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

// ListTags lists popular tags
func (r *GormForumRepository) ListTags(ctx context.Context, limit int) ([]types.Tag, error) {
	var tags []types.Tag
	err := r.db.WithContext(ctx).
		Order("post_count DESC, created_at DESC").
		Limit(limit).
		Find(&tags).Error
	return tags, err
}

// CreateComment creates a new comment
func (r *GormForumRepository) CreateComment(ctx context.Context, comment *types.Comment) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(comment).Error; err != nil {
			return err
		}

		// Update post last comment time
		now := time.Now()
		if err := tx.Model(&types.Post{}).
			Where("id = ?", comment.PostID).
			Updates(map[string]interface{}{
				"last_comment_at": &now,
				"comment_count":   gorm.Expr("comment_count + 1"),
			}).Error; err != nil {
			return err
		}

		// Update parent comment reply count if it's a reply
		if comment.ParentID != nil {
			if err := tx.Model(&types.Comment{}).
				Where("id = ?", *comment.ParentID).
				UpdateColumn("reply_count", gorm.Expr("reply_count + 1")).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetCommentByID gets comment by ID
func (r *GormForumRepository) GetCommentByID(ctx context.Context, id string) (*types.Comment, error) {
	var comment types.Comment
	err := r.db.WithContext(ctx).
		Preload("Mentions").
		First(&comment, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}
	return &comment, nil
}

// UpdateComment updates a comment
func (r *GormForumRepository) UpdateComment(ctx context.Context, comment *types.Comment) error {
	return r.db.WithContext(ctx).Save(comment).Error
}

// DeleteComment soft deletes a comment
func (r *GormForumRepository) DeleteComment(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var comment types.Comment
		if err := tx.First(&comment, "id = ?", id).Error; err != nil {
			return err
		}

		if err := tx.Delete(&types.Comment{}, "id = ?", id).Error; err != nil {
			return err
		}

		// Update post comment count
		if err := tx.Model(&types.Post{}).
			Where("id = ?", comment.PostID).
			UpdateColumn("comment_count", gorm.Expr("comment_count - 1")).Error; err != nil {
			return err
		}

		return nil
	})
}

// ListComments lists comments for a post
func (r *GormForumRepository) ListComments(ctx context.Context, req *types.ListCommentsRequest) ([]types.Comment, int64, error) {
	var comments []types.Comment
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Comment{}).
		Where("post_id = ? AND parent_id IS NULL", req.PostID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	switch req.SortBy {
	case "oldest":
		query = query.Order("created_at ASC")
	case "popular":
		query = query.Order("like_count DESC, created_at DESC")
	default:
		query = query.Order("created_at DESC")
	}

	offset := (req.Page - 1) * req.PageSize
	err := query.Preload("Mentions").
		Limit(req.PageSize).
		Offset(offset).
		Find(&comments).Error

	return comments, total, err
}

// ListReplies lists replies for a comment
func (r *GormForumRepository) ListReplies(ctx context.Context, parentID string) ([]types.Comment, error) {
	var replies []types.Comment
	err := r.db.WithContext(ctx).
		Where("parent_id = ?", parentID).
		Order("created_at ASC").
		Preload("Mentions").
		Find(&replies).Error
	return replies, err
}

// CreateInteraction creates a user interaction
func (r *GormForumRepository) CreateInteraction(ctx context.Context, interaction *types.UserInteraction) error {
	return r.db.WithContext(ctx).Create(interaction).Error
}

// DeleteInteraction deletes a user interaction
func (r *GormForumRepository) DeleteInteraction(ctx context.Context, userID, targetID, action string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND target_id = ? AND action = ?", userID, targetID, action).
		Delete(&types.UserInteraction{}).Error
}

// HasInteracted checks if user has interacted
func (r *GormForumRepository) HasInteracted(ctx context.Context, userID, targetID, action string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.UserInteraction{}).
		Where("user_id = ? AND target_id = ? AND action = ?", userID, targetID, action).
		Count(&count).Error
	return count > 0, err
}

// CountInteractions counts interactions for a target
func (r *GormForumRepository) CountInteractions(ctx context.Context, targetID, action string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.UserInteraction{}).
		Where("target_id = ? AND action = ?", targetID, action).
		Count(&count).Error
	return count, err
}

// CreateFollow creates a follow relationship
func (r *GormForumRepository) CreateFollow(ctx context.Context, follow *types.Follow) error {
	return r.db.WithContext(ctx).Create(follow).Error
}

// DeleteFollow removes a follow relationship
func (r *GormForumRepository) DeleteFollow(ctx context.Context, followerID, followingID string) error {
	return r.db.WithContext(ctx).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Delete(&types.Follow{}).Error
}

// IsFollowing checks if user is following another
func (r *GormForumRepository) IsFollowing(ctx context.Context, followerID, followingID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.Follow{}).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Count(&count).Error
	return count > 0, err
}

// ListFollowers lists followers of a user
func (r *GormForumRepository) ListFollowers(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error) {
	var followerIDs []string
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Follow{}).
		Where("following_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Select("follower_id").
		Limit(pageSize).
		Offset(offset).
		Pluck("follower_id", &followerIDs).Error

	return followerIDs, total, err
}

// ListFollowing lists users being followed
func (r *GormForumRepository) ListFollowing(ctx context.Context, userID string, page, pageSize int) ([]string, int64, error) {
	var followingIDs []string
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Follow{}).
		Where("follower_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Select("following_id").
		Limit(pageSize).
		Offset(offset).
		Pluck("following_id", &followingIDs).Error

	return followingIDs, total, err
}

// CountFollowers counts followers
func (r *GormForumRepository) CountFollowers(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.Follow{}).
		Where("following_id = ?", userID).
		Count(&count).Error
	return count, err
}

// CountFollowing counts following
func (r *GormForumRepository) CountFollowing(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.Follow{}).
		Where("follower_id = ?", userID).
		Count(&count).Error
	return count, err
}

// CreateMessage creates a private message
func (r *GormForumRepository) CreateMessage(ctx context.Context, message *types.PrivateMessage) error {
	return r.db.WithContext(ctx).Create(message).Error
}

// GetMessageByID gets message by ID
func (r *GormForumRepository) GetMessageByID(ctx context.Context, id string) (*types.PrivateMessage, error) {
	var message types.PrivateMessage
	err := r.db.WithContext(ctx).First(&message, "id = ?", id).Error
	return &message, err
}

// ListMessages lists messages between two users
func (r *GormForumRepository) ListMessages(ctx context.Context, userID1, userID2 string, page, pageSize int) ([]types.PrivateMessage, int64, error) {
	var messages []types.PrivateMessage
	var total int64

	query := r.db.WithContext(ctx).Model(&types.PrivateMessage{}).
		Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)",
			userID1, userID2, userID2, userID1)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&messages).Error

	return messages, total, err
}

// ListConversations lists conversation partners for a user
func (r *GormForumRepository) ListConversations(ctx context.Context, userID string) ([]string, error) {
	var senderIDs, receiverIDs []string

	// Get unique senders
	r.db.WithContext(ctx).Model(&types.PrivateMessage{}).
		Where("receiver_id = ?", userID).
		Distinct("sender_id").
		Pluck("sender_id", &senderIDs)

	// Get unique receivers
	r.db.WithContext(ctx).Model(&types.PrivateMessage{}).
		Where("sender_id = ?", userID).
		Distinct("receiver_id").
		Pluck("receiver_id", &receiverIDs)

	// Merge and deduplicate
	conversationMap := make(map[string]bool)
	for _, id := range senderIDs {
		conversationMap[id] = true
	}
	for _, id := range receiverIDs {
		conversationMap[id] = true
	}

	var conversations []string
	for id := range conversationMap {
		if id != userID {
			conversations = append(conversations, id)
		}
	}

	return conversations, nil
}

// MarkMessageAsRead marks a message as read
func (r *GormForumRepository) MarkMessageAsRead(ctx context.Context, messageID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.PrivateMessage{}).
		Where("id = ?", messageID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// CountUnreadMessages counts unread messages
func (r *GormForumRepository) CountUnreadMessages(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.PrivateMessage{}).
		Where("receiver_id = ? AND is_read = ?", userID, false).
		Count(&count).Error
	return count, err
}

// CreateReport creates a report
func (r *GormForumRepository) CreateReport(ctx context.Context, report *types.Report) error {
	return r.db.WithContext(ctx).Create(report).Error
}

// GetReportByID gets report by ID
func (r *GormForumRepository) GetReportByID(ctx context.Context, id string) (*types.Report, error) {
	var report types.Report
	err := r.db.WithContext(ctx).First(&report, "id = ?", id).Error
	return &report, err
}

// ListReports lists reports with status filter
func (r *GormForumRepository) ListReports(ctx context.Context, status string, page, pageSize int) ([]types.Report, int64, error) {
	var reports []types.Report
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Report{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&reports).Error

	return reports, total, err
}

// UpdateReport updates a report
func (r *GormForumRepository) UpdateReport(ctx context.Context, report *types.Report) error {
	return r.db.WithContext(ctx).Save(report).Error
}

// CreateSensitiveWord creates a sensitive word
func (r *GormForumRepository) CreateSensitiveWord(ctx context.Context, word *types.SensitiveWord) error {
	return r.db.WithContext(ctx).Create(word).Error
}

// ListSensitiveWords lists all sensitive words
func (r *GormForumRepository) ListSensitiveWords(ctx context.Context) ([]types.SensitiveWord, error) {
	var words []types.SensitiveWord
	err := r.db.WithContext(ctx).Find(&words).Error
	return words, err
}

// DeleteSensitiveWord deletes a sensitive word
func (r *GormForumRepository) DeleteSensitiveWord(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&types.SensitiveWord{}, id).Error
}

// CreateUserBan creates a user ban
func (r *GormForumRepository) CreateUserBan(ctx context.Context, ban *types.UserBan) error {
	return r.db.WithContext(ctx).Create(ban).Error
}

// GetActiveBan gets active ban for a user
func (r *GormForumRepository) GetActiveBan(ctx context.Context, userID string) (*types.UserBan, error) {
	var ban types.UserBan
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_active = ?", userID, true).
		First(&ban).Error
	if err != nil {
		return nil, err
	}
	return &ban, nil
}

// UnbanUser unbans a user
func (r *GormForumRepository) UnbanUser(ctx context.Context, banID, unbannedBy string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.UserBan{}).
		Where("id = ?", banID).
		Updates(map[string]interface{}{
			"is_active":    false,
			"unbanned_at":  &now,
			"unbanned_by":  unbannedBy,
		}).Error
}

// CreateNotification creates a notification
func (r *GormForumRepository) CreateNotification(ctx context.Context, notification *types.Notification) error {
	return r.db.WithContext(ctx).Create(notification).Error
}

// ListNotifications lists notifications for a user
func (r *GormForumRepository) ListNotifications(ctx context.Context, userID string, page, pageSize int) ([]types.Notification, int64, error) {
	var notifications []types.Notification
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&notifications).Error

	return notifications, total, err
}

// GetNotificationByID gets a notification by ID
func (r *GormForumRepository) GetNotificationByID(ctx context.Context, notificationID string) (*types.Notification, error) {
	var notification types.Notification
	if err := r.db.WithContext(ctx).Where("id = ?", notificationID).First(&notification).Error; err != nil {
		return nil, err
	}
	return &notification, nil
}

// MarkNotificationAsRead marks a notification as read
func (r *GormForumRepository) MarkNotificationAsRead(ctx context.Context, notificationID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("id = ?", notificationID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// MarkAllNotificationsAsRead marks all notifications as read for a user
func (r *GormForumRepository) MarkAllNotificationsAsRead(ctx context.Context, userID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": &now,
		}).Error
}

// CountUnreadNotifications counts unread notifications
func (r *GormForumRepository) CountUnreadNotifications(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Count(&count).Error
	return count, err
}

// SearchPosts searches posts by keyword
func (r *GormForumRepository) SearchPosts(ctx context.Context, keyword string, page, pageSize int) ([]types.Post, int64, error) {
	var posts []types.Post
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Post{}).
		Where("status = ?", types.PostStatusPublished).
		Where("title ILIKE ? OR content ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Preload("Tags").
		Limit(pageSize).
		Offset(offset).
		Find(&posts).Error

	return posts, total, err
}

// SearchComments searches comments by keyword
func (r *GormForumRepository) SearchComments(ctx context.Context, keyword string, page, pageSize int) ([]types.Comment, int64, error) {
	var comments []types.Comment
	var total int64

	query := r.db.WithContext(ctx).Model(&types.Comment{}).
		Where("content ILIKE ?", "%"+keyword+"%")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&comments).Error

	return comments, total, err
}

// GetUserStats gets user statistics
func (r *GormForumRepository) GetUserStats(ctx context.Context, userID string) (*types.UserStatsResponse, error) {
	stats := &types.UserStatsResponse{UserID: userID}

	// Post count
	r.db.WithContext(ctx).Model(&types.Post{}).
		Where("author_id = ? AND status = ?", userID, types.PostStatusPublished).
		Count(&stats.PostCount)

	// Comment count
	r.db.WithContext(ctx).Model(&types.Comment{}).
		Where("author_id = ?", userID).
		Count(&stats.CommentCount)

	// Like received (on posts)
	r.db.WithContext(ctx).Model(&types.Post{}).
		Where("author_id = ?", userID).
		Select("COALESCE(SUM(like_count), 0)").
		Scan(&stats.LikeReceived)

	// Follower count
	stats.FollowerCount, _ = r.CountFollowers(ctx, userID)

	// Following count
	stats.FollowingCount, _ = r.CountFollowing(ctx, userID)

	// Reputation points (simple calculation)
	stats.ReputationPoints = stats.PostCount*10 + stats.CommentCount*2 + stats.LikeReceived

	return stats, nil
}

// CheckSensitiveContent checks content against sensitive words
func (r *GormForumRepository) CheckSensitiveContent(ctx context.Context, content string) ([]string, error) {
	var words []types.SensitiveWord
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&words).Error; err != nil {
		return nil, err
	}

	var violations []string
	contentLower := strings.ToLower(content)
	for _, word := range words {
		if strings.Contains(contentLower, strings.ToLower(word.Word)) {
			violations = append(violations, word.Word)
		}
	}

	return violations, nil
}

// CreateMention creates a mention record
func (r *GormForumRepository) CreateMention(ctx context.Context, mention *types.Mention) error {
	return r.db.WithContext(ctx).Create(mention).Error
}

// GetUserIDByName gets user ID by name from the users table
func (r *GormForumRepository) GetUserIDByName(ctx context.Context, name string) (string, error) {
	type userRecord struct {
		ID string
	}
	var user userRecord
	err := r.db.WithContext(ctx).Table("users").Where("name = ?", name).Select("id").Scan(&user).Error
	if err != nil {
		return "", err
	}
	if user.ID == "" {
		return "", gorm.ErrRecordNotFound
	}
	return user.ID, nil
}
