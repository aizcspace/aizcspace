// Package types provides forum domain types
package types

import (
	"time"

	"gorm.io/gorm"
)

// PostStatus represents post status
type PostStatus string

const (
	PostStatusDraft     PostStatus = "draft"
	PostStatusPublished PostStatus = "published"
	PostStatusPending   PostStatus = "pending"
	PostStatusRejected  PostStatus = "rejected"
	PostStatusDeleted   PostStatus = "deleted"
)

// PostType represents post type
type PostType string

const (
	PostTypeNormal   PostType = "normal"
	PostTypeQuestion PostType = "question"
	PostTypeShare    PostType = "share"
	PostTypeTutorial PostType = "tutorial"
	PostTypeNews     PostType = "news"
)

// Post represents a forum post
type Post struct {
	ID          string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Title       string         `json:"title" gorm:"not null;index"`
	Content     string         `json:"content" gorm:"type:text;not null"`
	Summary     string         `json:"summary" gorm:"type:text"`
	AuthorID    string         `json:"author_id" gorm:"not null;index"`
	AuthorName  string         `json:"author_name"`
	AuthorAvatar string        `json:"author_avatar"`
	CategoryID  string         `json:"category_id" gorm:"index"`
	Tags        []Tag          `json:"tags" gorm:"many2many:post_tags;"`
	Status      PostStatus     `json:"status" gorm:"default:'published'"`
	Type        PostType       `json:"type" gorm:"default:'normal'"`
	IsPinned    bool           `json:"is_pinned" gorm:"default:false;index"`
	IsEssence   bool           `json:"is_essence" gorm:"default:false"`
	IsLocked    bool           `json:"is_locked" gorm:"default:false"`
	ViewCount   int64          `json:"view_count" gorm:"default:0"`
	LikeCount   int64          `json:"like_count" gorm:"default:0"`
	CommentCount int64         `json:"comment_count" gorm:"default:0"`
	FavoriteCount int64        `json:"favorite_count" gorm:"default:0"`
	LastCommentAt *time.Time   `json:"last_comment_at"`
	PublishedAt   *time.Time   `json:"published_at"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name
func (Post) TableName() string {
	return "forum_posts"
}

// Category represents a forum category
type Category struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string    `json:"name" gorm:"not null;uniqueIndex"`
	Description string    `json:"description"`
	Icon        string    `json:"icon"`
	Color       string    `json:"color"`
	SortOrder   int       `json:"sort_order" gorm:"default:0"`
	PostCount   int64     `json:"post_count" gorm:"default:0"`
	ParentID    *string   `json:"parent_id" gorm:"index"`
	IsVisible   bool      `json:"is_visible" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name
func (Category) TableName() string {
	return "forum_categories"
}

// Tag represents a forum tag
type Tag struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name      string    `json:"name" gorm:"not null;uniqueIndex"`
	Color     string    `json:"color"`
	PostCount int64     `json:"post_count" gorm:"default:0"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name
func (Tag) TableName() string {
	return "forum_tags"
}

// CommentStatus represents comment status
type CommentStatus string

const (
	CommentStatusNormal   CommentStatus = "normal"
	CommentStatusPending  CommentStatus = "pending"
	CommentStatusApproved CommentStatus = "approved"
	CommentStatusRejected CommentStatus = "rejected"
	CommentStatusDeleted  CommentStatus = "deleted"
)

// Comment represents a forum comment
type Comment struct {
	ID           string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	PostID       string         `json:"post_id" gorm:"not null;index"`
	ParentID     *string        `json:"parent_id" gorm:"index"`
	AuthorID     string         `json:"author_id" gorm:"not null;index"`
	AuthorName   string         `json:"author_name"`
	AuthorAvatar string         `json:"author_avatar"`
	Content      string         `json:"content" gorm:"type:text;not null"`
	Status       CommentStatus  `json:"status" gorm:"default:'normal'"`
	LikeCount    int64          `json:"like_count" gorm:"default:0"`
	DislikeCount int64          `json:"dislike_count" gorm:"default:0"`
	ReplyCount   int64          `json:"reply_count" gorm:"default:0"`
	IsAccepted   bool           `json:"is_accepted" gorm:"default:false"`
	Mentions     []Mention      `json:"mentions" gorm:"foreignKey:CommentID"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name
func (Comment) TableName() string {
	return "forum_comments"
}

// Mention represents a user mention in comment
type Mention struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	CommentID string    `json:"comment_id" gorm:"not null;index"`
	UserID    string    `json:"user_id" gorm:"not null;index"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name
func (Mention) TableName() string {
	return "forum_mentions"
}

// UserInteraction represents user interactions
type UserInteraction struct {
	ID         uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     string    `json:"user_id" gorm:"not null;index"`
	TargetID   string    `json:"target_id" gorm:"not null;index"`
	TargetType string    `json:"target_type" gorm:"not null;index"` // post, comment, user
	Action     string    `json:"action" gorm:"not null;index"`       // like, favorite, follow
	CreatedAt  time.Time `json:"created_at"`
}

// TableName returns the table name
func (UserInteraction) TableName() string {
	return "forum_user_interactions"
}

// Follow represents user follow relationship
type Follow struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	FollowerID  string    `json:"follower_id" gorm:"not null;index:idx_follow_unique,unique"`
	FollowingID string    `json:"following_id" gorm:"not null;index:idx_follow_unique,unique"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name
func (Follow) TableName() string {
	return "forum_follows"
}

// PrivateMessage represents private message between users
type PrivateMessage struct {
	ID         string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	SenderID   string         `json:"sender_id" gorm:"not null;index"`
	ReceiverID string         `json:"receiver_id" gorm:"not null;index"`
	Content    string         `json:"content" gorm:"type:text;not null"`
	IsRead     bool           `json:"is_read" gorm:"default:false"`
	ReadAt     *time.Time     `json:"read_at"`
	CreatedAt  time.Time      `json:"created_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name
func (PrivateMessage) TableName() string {
	return "forum_private_messages"
}

// Report represents content report
type Report struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ReporterID   string    `json:"reporter_id" gorm:"not null;index"`
	TargetID     string    `json:"target_id" gorm:"not null;index"`
	TargetType   string    `json:"target_type" gorm:"not null"` // post, comment, user
	Reason       string    `json:"reason" gorm:"not null"`
	Description  string    `json:"description"`
	Status       string    `json:"status" gorm:"default:'pending'"` // pending, processing, resolved, rejected
	HandlerID    *string   `json:"handler_id"`
	HandlerNote  string    `json:"handler_note"`
	ResolvedAt   *time.Time `json:"resolved_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName returns the table name
func (Report) TableName() string {
	return "forum_reports"
}

// SensitiveWord represents sensitive word for content filtering
type SensitiveWord struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Word      string    `json:"word" gorm:"not null;uniqueIndex"`
	Level     int       `json:"level" gorm:"default:1"` // 1: warning, 2: block
	Category  string    `json:"category"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name
func (SensitiveWord) TableName() string {
	return "forum_sensitive_words"
}

// UserBan represents user ban record
type UserBan struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID      string    `json:"user_id" gorm:"not null;index"`
	Reason      string    `json:"reason"`
	BannedBy    string    `json:"banned_by"`
	BannedAt    time.Time `json:"banned_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	IsPermanent bool      `json:"is_permanent" gorm:"default:false"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	UnbannedAt  *time.Time `json:"unbanned_at"`
	UnbannedBy  *string   `json:"unbanned_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name
func (UserBan) TableName() string {
	return "forum_user_bans"
}

// Notification represents user notification
type Notification struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID    string    `json:"user_id" gorm:"not null;index"`
	Type      string    `json:"type" gorm:"not null"` // like, comment, follow, mention, system
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	TargetID  string    `json:"target_id"`
	TargetType string   `json:"target_type"`
	IsRead    bool      `json:"is_read" gorm:"default:false"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name
func (Notification) TableName() string {
	return "forum_notifications"
}
