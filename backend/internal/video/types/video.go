package video

import (
	"fmt"
	"time"
)

// Video 视频实体
type Video struct {
	ID           string      `json:"id" gorm:"primaryKey"`
	UserID       string      `json:"user_id" gorm:"index"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	URL          string      `json:"url"`
	ThumbnailURL string      `json:"thumbnail_url"`
	Duration     float64     `json:"duration"`
	Width        int         `json:"width"`
	Height       int         `json:"height"`
	FPS          int         `json:"fps"`
	Format       VideoFormat `json:"format"`
	Bitrate      int64       `json:"bitrate"`
	FileSize     int64       `json:"file_size"`
	Status       string      `json:"status"`
	Tags         []string    `json:"tags" gorm:"type:jsonb"`
	Metadata     string      `json:"metadata" gorm:"type:jsonb"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// TableName 表名
func (Video) TableName() string {
	return "videos"
}

// Resolution 返回分辨率
func (v *Video) Resolution() string {
	return fmt.Sprintf("%dx%d", v.Width, v.Height)
}

// VideoProject 视频项目
type VideoProject struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	UserID      string    `json:"user_id" gorm:"index"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Videos      []string  `json:"videos" gorm:"type:jsonb"`
	Settings    string    `json:"settings" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 表名
func (VideoProject) TableName() string {
	return "video_projects"
}

// VideoAsset 视频资源
type VideoAsset struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	UserID      string    `json:"user_id" gorm:"index"`
	ProjectID   string    `json:"project_id" gorm:"index"`
	Type        string    `json:"type"` // video/audio/image/subtitle
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	Thumbnail   string    `json:"thumbnail"`
	Duration    float64   `json:"duration"`
	FileSize    int64     `json:"file_size"`
	Metadata    string    `json:"metadata" gorm:"type:jsonb"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName 表名
func (VideoAsset) TableName() string {
	return "video_assets"
}
