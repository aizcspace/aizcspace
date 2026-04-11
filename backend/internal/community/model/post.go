// Package model provides community domain models
package model

import (
	"gorm.io/gorm"
)

// Post represents a message/post in a channel
type Post struct {
	ID        string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ChannelID string `json:"channel_id" gorm:"not null;index;size:26"`
	TeamID    string `json:"team_id" gorm:"not null;index;size:26"`

	// Content
	Message string `json:"message" gorm:"type:text;not null"`
	Type    string `json:"type" gorm:"default:'default';size:16"` // default/system/bot/command

	// Thread relationship
	RootID   string `json:"root_id,omitempty" gorm:"index;size:26"`   // Root post of thread
	ParentID string `json:"parent_id,omitempty" gorm:"index;size:26"` // Direct parent

	// Author
	UserID string `json:"user_id" gorm:"not null;index;size:26"`
	Author *User  `json:"author,omitempty" gorm:"-"` // Not stored, populated from API

	// Bot specific
	BotID string `json:"bot_id,omitempty" gorm:"index;size:26"`

	// Extended properties
	Props map[string]interface{} `json:"props,omitempty" gorm:"type:jsonb"`

	// Stats
	ReplyCount int `json:"reply_count" gorm:"default:0"`

	// Relations
	Reactions []Reaction `json:"reactions,omitempty" gorm:"foreignKey:PostID"`
	Files     []File     `json:"files,omitempty" gorm:"foreignKey:PostID"`

	// Audit
	CreateAt int64          `json:"create_at" gorm:"not null;index"`
	UpdateAt int64          `json:"update_at"`
	EditAt   int64          `json:"edit_at" gorm:"default:0"`
	DeleteAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName returns the table name
func (Post) TableName() string {
	return "community_posts"
}

// Reaction represents a reaction to a post
type Reaction struct {
	ID        uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	PostID    string `json:"post_id" gorm:"not null;index:idx_post_emoji_user,unique;size:26"`
	UserID    string `json:"user_id" gorm:"not null;index:idx_post_emoji_user,unique;size:26"`
	EmojiName string `json:"emoji_name" gorm:"not null;index:idx_post_emoji_user,unique;size:64"` // :thumbsup: :heart:
	CreateAt  int64  `json:"create_at"`
}

// TableName returns the table name
func (Reaction) TableName() string {
	return "community_reactions"
}

// File represents a file attachment to a post
type File struct {
	ID       string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	PostID   string `json:"post_id" gorm:"not null;index;size:26"`
	UserID   string `json:"user_id" gorm:"not null;size:26"`

	// File info
	Name         string `json:"name" gorm:"not null;size:256"`
	Extension    string `json:"extension" gorm:"size:32"`
	Size         int64  `json:"size"`
	MimeType     string `json:"mime_type" gorm:"size:128"`

	// Storage
	Path string `json:"path" gorm:"not null"`
	URL  string `json:"url" gorm:"not null"`

	// Image specific
	Width          int    `json:"width,omitempty"`
	Height         int    `json:"height,omitempty"`
	HasPreviewImage bool  `json:"has_preview_image" gorm:"default:false"`
	MiniPreview    string `json:"mini_preview,omitempty"` // Base64 thumbnail

	// Audit
	CreateAt int64 `json:"create_at"`
}

// TableName returns the table name
func (File) TableName() string {
	return "community_files"
}

// Thread represents a thread of posts
type Thread struct {
	ID        string `json:"id" gorm:"primaryKey;size:26"` // Same as root post ID
	ChannelID string `json:"channel_id" gorm:"not null;index;size:26"`

	// Stats
	ReplyCount   int   `json:"reply_count" gorm:"default:0"`
	LastReplyAt  int64 `json:"last_reply_at"`
	Participants []string `json:"participants" gorm:"type:jsonb"` // User IDs

	// Following
	IsFollowing   bool `json:"is_following" gorm:"default:false"`
	UnreadReplies int  `json:"unread_replies" gorm:"default:0"`
	LastViewedAt  int64 `json:"last_viewed_at"`

	// Audit
	CreateAt int64 `json:"create_at"`
	UpdateAt int64 `json:"update_at"`
}

// TableName returns the table name
func (Thread) TableName() string {
	return "community_threads"
}

// User represents a user in the community (reference to auth user)
type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`

	// Profile
	Nickname  string `json:"nickname,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Avatar    string `json:"avatar,omitempty"`

	// Status
	Status string `json:"status"` // online/away/dnd/offline

	// Bot flag
	IsBot bool `json:"is_bot"`
}

// CreatePostRequest represents a request to create a post
type CreatePostRequest struct {
	ChannelID string `json:"channel_id" binding:"required"`
	Message   string `json:"message" binding:"required,min=1,max=65535"`
	RootID    string `json:"root_id,omitempty"`
	ParentID  string `json:"parent_id,omitempty"`
	Props     map[string]interface{} `json:"props,omitempty"`
}

// UpdatePostRequest represents a request to update a post
type UpdatePostRequest struct {
	Message string `json:"message" binding:"required,min=1,max=65535"`
	Props   map[string]interface{} `json:"props,omitempty"`
}

// PostListResponse represents a list of posts with metadata
type PostListResponse struct {
	Posts         []*Post `json:"posts"`
	Total         int64   `json:"total"`
	HasMore       bool    `json:"has_more"`
	NextCursor    string  `json:"next_cursor,omitempty"`
	PrevCursor    string  `json:"prev_cursor,omitempty"`
}

// ThreadResponse represents a thread with posts
type ThreadResponse struct {
	Thread
	Posts []*Post `json:"posts"`
}
