package video

import (
	"fmt"
	"time"
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// VideoFormat 视频格式
type VideoFormat string

const (
	FormatMP4  VideoFormat = "mp4"
	FormatWebM VideoFormat = "webm"
	FormatGIF  VideoFormat = "gif"
	FormatMOV  VideoFormat = "mov"
	FormatAVI  VideoFormat = "avi"
	FormatMKV  VideoFormat = "mkv"
)

// AspectRatio 宽高比
type AspectRatio string

const (
	Ratio169 AspectRatio = "16:9"
	Ratio916 AspectRatio = "9:16"
	Ratio11  AspectRatio = "1:1"
	Ratio43  AspectRatio = "4:3"
	Ratio219 AspectRatio = "21:9"
)

// Quality 视频质量
type Quality string

const (
	QualityLow    Quality = "low"
	QualityMedium Quality = "medium"
	QualityHigh   Quality = "high"
	QualityUltra  Quality = "ultra"
)

// TimeRange 时间范围
type TimeRange struct {
	StartTime float64 `json:"start_time"`
	EndTime   float64 `json:"end_time"`
}

// Duration 返回持续时间
func (t *TimeRange) Duration() float64 {
	return t.EndTime - t.StartTime
}

// VideoInfo 视频信息
type VideoInfo struct {
	ID           string      `json:"id"`
	URL          string      `json:"url"`
	ThumbnailURL string      `json:"thumbnail_url"`
	Duration     float64     `json:"duration"`
	Width        int         `json:"width"`
	Height       int         `json:"height"`
	FPS          int         `json:"fps"`
	Format       VideoFormat `json:"format"`
	Bitrate      int64       `json:"bitrate"`
	FileSize     int64       `json:"file_size"`
	Codec        string      `json:"codec"`
	CreatedAt    time.Time   `json:"created_at"`
}

// Resolution 返回分辨率字符串
func (v *VideoInfo) Resolution() string {
	return fmt.Sprintf("%dx%d", v.Width, v.Height)
}

// AspectRatioCalc 计算宽高比
func (v *VideoInfo) AspectRatioCalc() float64 {
	if v.Height == 0 {
		return 0
	}
	return float64(v.Width) / float64(v.Height)
}
