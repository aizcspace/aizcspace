// Package domain contains domain models for video workbench
package domain

import (
	"time"
)

// VideoProject represents a video project
type VideoProject struct {
	ID          string                 `json:"id" gorm:"primaryKey"`
	UserID      string                 `json:"user_id" gorm:"index"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Status      ProjectStatus          `json:"status"`
	Type        ProjectType            `json:"type"`
	Config      map[string]interface{} `json:"config" gorm:"serializer:json"`
	OutputURL   string                 `json:"output_url"`
	Duration    int                    `json:"duration"` // seconds
	Resolution  string                 `json:"resolution"`
	FileSize    int64                  `json:"file_size"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
}

// ProjectStatus represents project status
type ProjectStatus string

const (
	ProjectStatusDraft     ProjectStatus = "draft"
	ProjectStatusQueued    ProjectStatus = "queued"
	ProjectStatusRendering ProjectStatus = "rendering"
	ProjectStatusCompleted ProjectStatus = "completed"
	ProjectStatusFailed    ProjectStatus = "failed"
	ProjectStatusCancelled ProjectStatus = "cancelled"
)

// ProjectType represents project type
type ProjectType string

const (
	ProjectTypeTextToVideo  ProjectType = "text_to_video"
	ProjectTypeImageToVideo ProjectType = "image_to_video"
	ProjectTypeVideoToVideo ProjectType = "video_to_video"
	ProjectTypeStyleTransfer ProjectType = "style_transfer"
)

// RenderTask represents a video rendering task
type RenderTask struct {
	ID          string            `json:"id" gorm:"primaryKey"`
	ProjectID   string            `json:"project_id" gorm:"index"`
	UserID      string            `json:"user_id" gorm:"index"`
	Status      TaskStatus        `json:"status"`
	Priority    int               `json:"priority"` // 1-10, higher is more urgent
	Type        TaskType          `json:"type"`
	Config      map[string]interface{} `json:"config" gorm:"serializer:json"`
	Progress    int               `json:"progress"` // 0-100
	VMID        string            `json:"vm_id"`    // Harvester VM ID
	NodeName    string            `json:"node_name"`
	ErrorMessage string           `json:"error_message"`
	StartedAt   *time.Time        `json:"started_at,omitempty"`
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// TaskStatus represents task status
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusQueued     TaskStatus = "queued"
	TaskStatusRunning    TaskStatus = "running"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// TaskType represents task type
type TaskType string

const (
	TaskTypeRender    TaskType = "render"
	TaskTypePreview   TaskType = "preview"
	TaskTypeExport    TaskType = "export"
	TaskTypeAIProcess TaskType = "ai_process"
)

// Asset represents a media asset (video, image, audio)
type Asset struct {
	ID          string      `json:"id" gorm:"primaryKey"`
	UserID      string      `json:"user_id" gorm:"index"`
	ProjectID   string      `json:"project_id" gorm:"index"`
	Name        string      `json:"name"`
	Type        AssetType   `json:"type"`
	URL         string      `json:"url"`
	ThumbnailURL string     `json:"thumbnail_url"`
	Duration    int         `json:"duration"` // seconds, for video/audio
	FileSize    int64       `json:"file_size"`
	Width       int         `json:"width"`
	Height      int         `json:"height"`
	Format      string      `json:"format"`
	Tags        []string    `json:"tags" gorm:"type:text[]"`
	Metadata    map[string]interface{} `json:"metadata" gorm:"serializer:json"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// AssetType represents asset type
type AssetType string

const (
	AssetTypeVideo  AssetType = "video"
	AssetTypeImage  AssetType = "image"
	AssetTypeAudio  AssetType = "audio"
	AssetTypeFont   AssetType = "font"
	AssetTypeEffect AssetType = "effect"
)

// AIGenerationRequest represents an AI video generation request
type AIGenerationRequest struct {
	ID          string                 `json:"id" gorm:"primaryKey"`
	UserID      string                 `json:"user_id" gorm:"index"`
	ProjectID   string                 `json:"project_id" gorm:"index"`
	Type        AIGenerationType       `json:"type"`
	Prompt      string                 `json:"prompt"`
	NegativePrompt string              `json:"negative_prompt"`
	Params      map[string]interface{} `json:"params" gorm:"serializer:json"`
	Status      AIRequestStatus        `json:"status"`
	ResultURL   string                 `json:"result_url"`
	ErrorMessage string                `json:"error_message"`
	Cost        int64                  `json:"cost"` // AIZC tokens consumed
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
}

// AIGenerationType represents AI generation type
type AIGenerationType string

const (
	AIGenerationTypeTextToVideo  AIGenerationType = "text_to_video"
	AIGenerationTypeImageToVideo AIGenerationType = "image_to_video"
	AIGenerationTypeStyleTransfer AIGenerationType = "style_transfer"
	AIGenerationTypeUpscale      AIGenerationType = "upscale"
	AIGenerationTypeInpaint      AIGenerationType = "inpaint"
)

// AIRequestStatus represents AI request status
type AIRequestStatus string

const (
	AIRequestStatusPending    AIRequestStatus = "pending"
	AIRequestStatusProcessing AIRequestStatus = "processing"
	AIRequestStatusCompleted  AIRequestStatus = "completed"
	AIRequestStatusFailed     AIRequestStatus = "failed"
)

// VideoScene represents a scene in a video project
type VideoScene struct {
	ID          string                 `json:"id" gorm:"primaryKey"`
	ProjectID   string                 `json:"project_id" gorm:"index"`
	Name        string                 `json:"name"`
	Order       int                    `json:"order"`
	Duration    int                    `json:"duration"` // seconds
	Config      map[string]interface{} `json:"config" gorm:"serializer:json"`
	Assets      []string               `json:"assets" gorm:"type:text[]"` // Asset IDs
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// RenderQueueStats represents render queue statistics
type RenderQueueStats struct {
	PendingCount   int64 `json:"pending_count"`
	RunningCount   int64 `json:"running_count"`
	CompletedCount int64 `json:"completed_count"`
	FailedCount    int64 `json:"failed_count"`
	AvgRenderTime  int64 `json:"avg_render_time"` // seconds
}

// TableName returns the table name for VideoProject
func (VideoProject) TableName() string {
	return "video_projects"
}

// TableName returns the table name for RenderTask
func (RenderTask) TableName() string {
	return "render_tasks"
}

// TableName returns the table name for Asset
func (Asset) TableName() string {
	return "video_assets"
}

// TableName returns the table name for AIGenerationRequest
func (AIGenerationRequest) TableName() string {
	return "ai_generation_requests"
}

// TableName returns the table name for VideoScene
func (VideoScene) TableName() string {
	return "video_scenes"
}

// IsTerminal checks if the project status is terminal
func (s ProjectStatus) IsTerminal() bool {
	return s == ProjectStatusCompleted || s == ProjectStatusFailed || s == ProjectStatusCancelled
}

// CanStart checks if the project can be started
func (p *VideoProject) CanStart() bool {
	return p.Status == ProjectStatusDraft || p.Status == ProjectStatusFailed
}

// CanCancel checks if the project can be cancelled
func (p *VideoProject) CanCancel() bool {
	return p.Status == ProjectStatusQueued || p.Status == ProjectStatusRendering
}

// IsTerminal checks if the task status is terminal
func (s TaskStatus) IsTerminal() bool {
	return s == TaskStatusCompleted || s == TaskStatusFailed || s == TaskStatusCancelled
}
