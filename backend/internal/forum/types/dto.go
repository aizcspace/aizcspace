// Package types provides forum DTOs
package types

import (
	"time"
)

// CreatePostRequest represents create post request
type CreatePostRequest struct {
	Title      string   `json:"title" binding:"required,min=5,max=200"`
	Content    string   `json:"content" binding:"required,min=10"`
	Summary    string   `json:"summary"`
	CategoryID string   `json:"category_id"`
	Tags       []string `json:"tags"`
	Type       PostType `json:"type"`
}

// UpdatePostRequest represents update post request
type UpdatePostRequest struct {
	Title      string   `json:"title" binding:"omitempty,min=5,max=200"`
	Content    string   `json:"content" binding:"omitempty,min=10"`
	Summary    string   `json:"summary"`
	CategoryID string   `json:"category_id"`
	Tags       []string `json:"tags"`
}

// PostResponse represents post response
type PostResponse struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Content       string     `json:"content"`
	Summary       string     `json:"summary"`
	AuthorID      string     `json:"author_id"`
	AuthorName    string     `json:"author_name"`
	AuthorAvatar  string     `json:"author_avatar"`
	CategoryID    string     `json:"category_id"`
	CategoryName  string     `json:"category_name"`
	Tags          []Tag      `json:"tags"`
	Status        PostStatus `json:"status"`
	Type          PostType   `json:"type"`
	IsPinned      bool       `json:"is_pinned"`
	IsEssence     bool       `json:"is_essence"`
	IsLocked      bool       `json:"is_locked"`
	ViewCount     int64      `json:"view_count"`
	LikeCount     int64      `json:"like_count"`
	CommentCount  int64      `json:"comment_count"`
	FavoriteCount int64      `json:"favorite_count"`
	IsLiked       bool       `json:"is_liked"`
	IsFavorited   bool       `json:"is_favorited"`
	LastCommentAt *time.Time `json:"last_comment_at"`
	PublishedAt   *time.Time `json:"published_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ListPostsRequest represents list posts request
type ListPostsRequest struct {
	Page       int      `form:"page" binding:"min=1"`
	PageSize   int      `form:"page_size" binding:"min=1,max=100"`
	CategoryID string   `form:"category_id"`
	Tag        string   `form:"tag"`
	AuthorID   string   `form:"author_id"`
	Type       PostType `form:"type"`
	Status     PostStatus `form:"status"`
	SortBy     string   `form:"sort_by"` // latest, popular, comments
	Keyword    string   `form:"keyword"`
}

// ListPostsResponse represents list posts response
type ListPostsResponse struct {
	Posts      []PostResponse `json:"posts"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// CreateCommentRequest represents create comment request
type CreateCommentRequest struct {
	PostID   string  `json:"post_id" binding:"required"`
	ParentID *string `json:"parent_id"`
	Content  string  `json:"content" binding:"required,min=1,max=5000"`
}

// UpdateCommentRequest represents update comment request
type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=5000"`
}

// CommentResponse represents comment response
type CommentResponse struct {
	ID           string          `json:"id"`
	PostID       string          `json:"post_id"`
	ParentID     *string         `json:"parent_id"`
	AuthorID     string          `json:"author_id"`
	AuthorName   string          `json:"author_name"`
	AuthorAvatar string          `json:"author_avatar"`
	Content      string          `json:"content"`
	Status       CommentStatus   `json:"status"`
	LikeCount    int64           `json:"like_count"`
	DislikeCount int64           `json:"dislike_count"`
	ReplyCount   int64           `json:"reply_count"`
	IsAccepted   bool            `json:"is_accepted"`
	IsLiked      bool            `json:"is_liked"`
	IsDisliked   bool            `json:"is_disliked"`
	Replies      []CommentResponse `json:"replies,omitempty"`
	Mentions     []Mention       `json:"mentions"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// ListCommentsRequest represents list comments request
type ListCommentsRequest struct {
	Page     int    `form:"page" binding:"min=1"`
	PageSize int    `form:"page_size" binding:"min=1,max=100"`
	PostID   string `form:"post_id" binding:"required"`
	SortBy   string `form:"sort_by"` // latest, oldest, popular
}

// ListCommentsResponse represents list comments response
type ListCommentsResponse struct {
	Comments   []CommentResponse `json:"comments"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// CategoryResponse represents category response
type CategoryResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Icon        string    `json:"icon"`
	Color       string    `json:"color"`
	SortOrder   int       `json:"sort_order"`
	PostCount   int64     `json:"post_count"`
	ParentID    *string   `json:"parent_id"`
	IsVisible   bool      `json:"is_visible"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateCategoryRequest represents create category request
type CreateCategoryRequest struct {
	Name        string  `json:"name" binding:"required,max=50"`
	Description string  `json:"description" binding:"max=500"`
	Icon        string  `json:"icon"`
	Color       string  `json:"color"`
	SortOrder   int     `json:"sort_order"`
	ParentID    *string `json:"parent_id"`
}

// UpdateCategoryRequest represents update category request
type UpdateCategoryRequest struct {
	Name        string  `json:"name" binding:"omitempty,max=50"`
	Description string  `json:"description" binding:"max=500"`
	Icon        string  `json:"icon"`
	Color       string  `json:"color"`
	SortOrder   int     `json:"sort_order"`
	IsVisible   *bool   `json:"is_visible"`
}

// TagResponse represents tag response
type TagResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	PostCount int64     `json:"post_count"`
	CreatedAt time.Time `json:"created_at"`
}

// UserStatsResponse represents user stats response
type UserStatsResponse struct {
	UserID           string `json:"user_id"`
	PostCount        int64  `json:"post_count"`
	CommentCount     int64  `json:"comment_count"`
	LikeReceived     int64  `json:"like_received"`
	FollowerCount    int64  `json:"follower_count"`
	FollowingCount   int64  `json:"following_count"`
	ReputationPoints int64  `json:"reputation_points"`
}

// FollowRequest represents follow request
type FollowRequest struct {
	UserID string `json:"user_id" binding:"required"`
}

// SendMessageRequest represents send private message request
type SendMessageRequest struct {
	ReceiverID string `json:"receiver_id" binding:"required"`
	Content    string `json:"content" binding:"required,min=1,max=2000"`
}

// MessageResponse represents private message response
type MessageResponse struct {
	ID         string     `json:"id"`
	SenderID   string     `json:"sender_id"`
	SenderName string     `json:"sender_name"`
	ReceiverID string     `json:"receiver_id"`
	Content    string     `json:"content"`
	IsRead     bool       `json:"is_read"`
	ReadAt     *time.Time `json:"read_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ListMessagesRequest represents list messages request
type ListMessagesRequest struct {
	Page     int    `form:"page" binding:"min=1"`
	PageSize int    `form:"page_size" binding:"min=1,max=100"`
	UserID   string `form:"user_id"`
}

// ReportRequest represents report request
type ReportRequest struct {
	TargetID    string `json:"target_id" binding:"required"`
	TargetType  string `json:"target_type" binding:"required,oneof=post comment user"`
	Reason      string `json:"reason" binding:"required"`
	Description string `json:"description" binding:"max=1000"`
}

// ReportResponse represents report response
type ReportResponse struct {
	ID           string     `json:"id"`
	ReporterID   string     `json:"reporter_id"`
	TargetID     string     `json:"target_id"`
	TargetType   string     `json:"target_type"`
	Reason       string     `json:"reason"`
	Description  string     `json:"description"`
	Status       string     `json:"status"`
	HandlerID    *string    `json:"handler_id"`
	HandlerNote  string     `json:"handler_note"`
	ResolvedAt   *time.Time `json:"resolved_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

// NotificationResponse represents notification response
type NotificationResponse struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Title      string     `json:"title"`
	Content    string     `json:"content"`
	TargetID   string     `json:"target_id"`
	TargetType string     `json:"target_type"`
	IsRead     bool       `json:"is_read"`
	ReadAt     *time.Time `json:"read_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// SearchRequest represents search request
type SearchRequest struct {
	Keyword  string `form:"keyword" binding:"required,min=2"`
	Type     string `form:"type"` // post, comment, user, all
	Page     int    `form:"page" binding:"min=1"`
	PageSize int    `form:"page_size" binding:"min=1,max=50"`
}

// SearchResponse represents search response
type SearchResponse struct {
	Posts    []PostResponse `json:"posts,omitempty"`
	Comments []CommentResponse `json:"comments,omitempty"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// ModerateContentRequest represents content moderation request
type ModerateContentRequest struct {
	Content string `json:"content" binding:"required"`
}

// ModerateContentResponse represents content moderation response
type ModerateContentResponse struct {
	IsSafe      bool     `json:"is_safe"`
	Score       float64  `json:"score"`
	Violations  []string `json:"violations,omitempty"`
	Suggestions string   `json:"suggestions,omitempty"`
}

// PinPostRequest represents pin post request
type PinPostRequest struct {
	IsPinned bool `json:"is_pinned"`
}

// EssencePostRequest represents essence post request
type EssencePostRequest struct {
	IsEssence bool `json:"is_essence"`
}

// LockPostRequest represents lock post request
type LockPostRequest struct {
	IsLocked bool `json:"is_locked"`
}
