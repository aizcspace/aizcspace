package workspace

import (
	"time"
)

// WorkspaceHome 工作空间首页
type WorkspaceHome struct {
	ID          string                 `json:"id" db:"id"`
	UserID      string                 `json:"user_id" db:"user_id"`
	Name        string                 `json:"name" db:"name"`
	Description string                 `json:"description" db:"description"`
	Icon        string                 `json:"icon" db:"icon"`
	Color       string                 `json:"color" db:"color"`
	Layout      string                 `json:"layout" db:"layout"` // grid/list
	Widgets     []Widget               `json:"widgets" db:"widgets"`
	Config      map[string]interface{} `json:"config" db:"config"`
	IsDefault   bool                   `json:"is_default" db:"is_default"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
}

// Widget 小部件
type Widget struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"` // recent-projects, quick-access, stats, etc.
	Title    string                 `json:"title"`
	Position Position               `json:"position"`
	Size     Size                   `json:"size"`
	Config   map[string]interface{} `json:"config"`
}

// Position 位置
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Size 尺寸
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// RecentItem 最近访问项
type RecentItem struct {
	ID          string    `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	ItemType    string    `json:"item_type" db:"item_type"` // project, workflow, knowledge, etc.
	ItemID      string    `json:"item_id" db:"item_id"`
	ItemName    string    `json:"item_name" db:"item_name"`
	ItemIcon    string    `json:"item_icon" db:"item_icon"`
	ProjectID   *string   `json:"project_id,omitempty" db:"project_id"`
	AccessedAt  time.Time `json:"accessed_at" db:"accessed_at"`
	AccessCount int       `json:"access_count" db:"access_count"`
}

// QuickAccess 快捷访问
type QuickAccess struct {
	ID        string                 `json:"id" db:"id"`
	UserID    string                 `json:"user_id" db:"user_id"`
	Name      string                 `json:"name" db:"name"`
	Icon      string                 `json:"icon" db:"icon"`
	URL       string                 `json:"url" db:"url"`
	ItemType  string                 `json:"item_type" db:"item_type"`
	ItemID    string                 `json:"item_id" db:"item_id"`
	Order     int                    `json:"order" db:"order_num"`
	Config    map[string]interface{} `json:"config" db:"config"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
}

// CreateWorkspaceHomeRequest 创建工作空间首页请求
type CreateWorkspaceHomeRequest struct {
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	Icon        string                 `json:"icon"`
	Color       string                 `json:"color"`
	Layout      string                 `json:"layout" default:"grid"`
	Widgets     []Widget               `json:"widgets"`
	Config      map[string]interface{} `json:"config"`
	IsDefault   bool                   `json:"is_default"`
}

// UpdateWorkspaceHomeRequest 更新工作空间首页请求
type UpdateWorkspaceHomeRequest struct {
	Name        *string                `json:"name,omitempty"`
	Description *string                `json:"description,omitempty"`
	Icon        *string                `json:"icon,omitempty"`
	Color       *string                `json:"color,omitempty"`
	Layout      *string                `json:"layout,omitempty"`
	Widgets     []Widget               `json:"widgets,omitempty"`
	Config      map[string]interface{} `json:"config,omitempty"`
	IsDefault   *bool                  `json:"is_default,omitempty"`
}

// AddQuickAccessRequest 添加快捷访问请求
type AddQuickAccessRequest struct {
	Name     string                 `json:"name" binding:"required"`
	Icon     string                 `json:"icon"`
	URL      string                 `json:"url" binding:"required"`
	ItemType string                 `json:"item_type" binding:"required"`
	ItemID   string                 `json:"item_id" binding:"required"`
	Order    int                    `json:"order"`
	Config   map[string]interface{} `json:"config"`
}

// RecordAccessRequest 记录访问请求
type RecordAccessRequest struct {
	ItemType  string `json:"item_type" binding:"required"`
	ItemID    string `json:"item_id" binding:"required"`
	ItemName  string `json:"item_name" binding:"required"`
	ItemIcon  string `json:"item_icon"`
	ProjectID string `json:"project_id,omitempty"`
}

// WorkspaceHomeListResponse 工作空间首页列表响应
type WorkspaceHomeListResponse struct {
	Items    []*WorkspaceHome `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

// RecentItemsResponse 最近访问项响应
type RecentItemsResponse struct {
	Items    []*RecentItem `json:"items"`
	Total    int64         `json:"total"`
}

// QuickAccessListResponse 快捷访问列表响应
type QuickAccessListResponse struct {
	Items []*QuickAccess `json:"items"`
	Total int64          `json:"total"`
}
