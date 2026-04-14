package project

import (
	"time"

	"gaas-platform/backend/internal/aizc/types"
)

// Project 项目模型
type Project struct {
	ID              string                 `json:"id" db:"id"`
	Name            string                 `json:"name" db:"name"`
	Description     string                 `json:"description" db:"description"`
	OwnerID         string                 `json:"owner_id" db:"owner_id"`
	Status          ProjectStatus          `json:"status" db:"status"`
	Visibility      ProjectVisibility      `json:"visibility" db:"visibility"`
	WorkbenchType   WorkbenchType          `json:"workbench_type" db:"workbench_type"`     // 关联的前端工作台类型
	GitlabRepoID    *string                `json:"gitlab_repo_id,omitempty" db:"gitlab_repo_id"`
	GitlabURL       *string                `json:"gitlab_url,omitempty" db:"gitlab_url"`
	AizcWorkspaceID *string                `json:"aizc_workspace_id,omitempty" db:"aizc_workspace_id"`
	StakedAmount    float64                `json:"staked_amount" db:"staked_amount"`
	Metadata        map[string]interface{} `json:"metadata" db:"metadata"`
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at" db:"updated_at"`
}

// ProjectStatus 项目状态
type ProjectStatus string

const (
	ProjectStatusDraft          ProjectStatus = "draft"
	ProjectStatusActive         ProjectStatus = "active"
	ProjectStatusPaused         ProjectStatus = "paused"
	ProjectStatusArchived       ProjectStatus = "archived"
	ProjectStatusDeleted        ProjectStatus = "deleted"
	ProjectStatusPendingReview  ProjectStatus = "pending_review"
)

// ProjectVisibility 项目可见性
type ProjectVisibility string

const (
	ProjectVisibilityPrivate ProjectVisibility = "private"
	ProjectVisibilityPublic  ProjectVisibility = "public"
	ProjectVisibilityInternal ProjectVisibility = "internal"
)

// WorkbenchType 工作台类型
type WorkbenchType string

const (
	WorkbenchTypeDev       WorkbenchType = "dev"       // 开发工作台
	WorkbenchTypeVideo     WorkbenchType = "video"     // 视频工作台
	WorkbenchTypeQuant     WorkbenchType = "quant"     // 量化工作台
	WorkbenchTypeEcommerce WorkbenchType = "ecommerce" // 电商工作台
)

// PodRuntimeMode Pod运行模式
type PodRuntimeMode string

const (
	PodRuntimeModeAlwaysOn    PodRuntimeMode = "always_on"    // 持续运行模式
	PodRuntimeModeAutoSuspend PodRuntimeMode = "auto_suspend" // 自动省费模式
)

// PodStatus Pod状态
type PodStatus string

const (
	PodStatusRunning    PodStatus = "running"     // 运行中
	PodStatusSuspended  PodStatus = "suspended"   // 已暂停（保留IP和存储）
	PodStatusHibernated PodStatus = "hibernated"  // 已休眠（保存状态后停止）
	PodStatusStarting   PodStatus = "starting"    // 启动中
	PodStatusStopping   PodStatus = "stopping"    // 停止中
	PodStatusError      PodStatus = "error"       // 错误状态
)

// ProjectMember 项目成员
type ProjectMember struct {
	ID        string    `json:"id" db:"id"`
	ProjectID string    `json:"project_id" db:"project_id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Role      MemberRole `json:"role" db:"role"`
	Permissions []string `json:"permissions" db:"permissions"`
	JoinedAt  time.Time `json:"joined_at" db:"joined_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// MemberRole 成员角色
type MemberRole string

const (
	MemberRoleOwner     MemberRole = "owner"
	MemberRoleAdmin     MemberRole = "admin"
	MemberRoleDeveloper MemberRole = "developer"
	MemberRoleViewer    MemberRole = "viewer"
)

// GitlabRepository GitLab仓库
type GitlabRepository struct {
	ID          int64     `json:"id" db:"id"`
	ProjectID   string    `json:"project_id" db:"project_id"`
	GitlabID    int64     `json:"gitlab_id" db:"gitlab_id"`
	Name        string    `json:"name" db:"name"`
	FullPath    string    `json:"full_path" db:"full_path"`
	URL         string    `json:"url" db:"url"`
	SSHURL      string    `json:"ssh_url" db:"ssh_url"`
	DefaultBranch string `json:"default_branch" db:"default_branch"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// GitlabMR GitLab合并请求
type GitlabMR struct {
	ID          int64     `json:"id" db:"id"`
	ProjectID   string    `json:"project_id" db:"project_id"`
	GitlabIID   int64     `json:"gitlab_iid" db:"gitlab_iid"`
	Title       string    `json:"title" db:"title"`
	Description string    `json:"description" db:"description"`
	Author      string    `json:"author" db:"author"`
	SourceBranch string   `json:"source_branch" db:"source_branch"`
	TargetBranch string   `json:"target_branch" db:"target_branch"`
	Status      string    `json:"status" db:"status"`
	URL         string    `json:"url" db:"url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// GitlabPipeline GitLab流水线
type GitlabPipeline struct {
	ID          int64     `json:"id" db:"id"`
	ProjectID   string    `json:"project_id" db:"project_id"`
	GitlabID    int64     `json:"gitlab_id" db:"gitlab_id"`
	SHA         string    `json:"sha" db:"sha"`
	Ref         string    `json:"ref" db:"ref"`
	Status      string    `json:"status" db:"status"`
	URL         string    `json:"url" db:"url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// AizcWorkspace AIZC工作空间
type AizcWorkspace struct {
	ID            string         `json:"id" db:"id"`
	ProjectID     string         `json:"project_id" db:"project_id"`
	WorkspaceID   string         `json:"workspace_id" db:"workspace_id"`
	Status        PodStatus      `json:"status" db:"status"`                      // Pod状态
	RuntimeMode   PodRuntimeMode `json:"runtime_mode" db:"runtime_mode"`          // 运行模式
	Config        map[string]interface{} `json:"config" db:"config"`
	BillAmount    float64        `json:"bill_amount" db:"bill_amount"`
	IP            string         `json:"ip" db:"ip"`                              // Pod IP地址
	Domain        string         `json:"domain" db:"domain"`                      // 三级域名
	GPUEnabled    bool           `json:"gpu_enabled" db:"gpu_enabled"`            // 是否启用GPU
	GPUType       string         `json:"gpu_type" db:"gpu_type"`                  // GPU类型
	GPUCount      int            `json:"gpu_count" db:"gpu_count"`                // GPU数量
	GPUMemoryGB   int            `json:"gpu_memory_gb" db:"gpu_memory_gb"`        // GPU显存(GB)
	LastActiveAt  *time.Time     `json:"last_active_at,omitempty" db:"last_active_at"` // 最后活跃时间
	HibernateAt   *time.Time     `json:"hibernate_at,omitempty" db:"hibernate_at"`     // 休眠时间
	CreatedAt     time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at" db:"updated_at"`
}

// ProjectStake 项目质押
type ProjectStake struct {
	ID          string    `json:"id" db:"id"`
	ProjectID   string    `json:"project_id" db:"project_id"`
	UserID      string    `json:"user_id" db:"user_id"`
	Amount      float64   `json:"amount" db:"amount"`
	LockPeriod  int       `json:"lock_period" db:"lock_period"` // 天
	UnlockAt    *time.Time `json:"unlock_at,omitempty" db:"unlock_at"`
	Status      string    `json:"status" db:"status"`
	TxHash      string    `json:"tx_hash" db:"tx_hash"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// CreateProjectRequest 创建项目请求
type CreateProjectRequest struct {
	Name          string            `json:"name" binding:"required"`
	Description   string            `json:"description"`
	Visibility    ProjectVisibility `json:"visibility" default:"private"`
	WorkbenchType WorkbenchType     `json:"workbench_type" binding:"required"` // 前端工作台类型
	GitlabRepoID  *string           `json:"gitlab_repo_id,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	GPUConfig     *types.GPUConfig  `json:"gpu_config,omitempty"` // GPU配置
	VPhoneConfig  *WorkbenchVPhoneConfig `json:"vphone_config,omitempty"` // 虚拟手机配置
}

// UpdateProjectRequest 更新项目请求
type UpdateProjectRequest struct {
	Name        *string                `json:"name,omitempty"`
	Description *string                `json:"description,omitempty"`
	Status      *ProjectStatus         `json:"status,omitempty"`
	Visibility  *ProjectVisibility     `json:"visibility,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// AddMemberRequest 添加成员请求
type AddMemberRequest struct {
	UserID      string   `json:"user_id" binding:"required"`
	Role        MemberRole `json:"role" binding:"required"`
	Permissions []string `json:"permissions,omitempty"`
}

// CreateAizcWorkspaceRequest 创建AIZC工作空间请求
type CreateAizcWorkspaceRequest struct {
	Config      map[string]interface{} `json:"config,omitempty"`
	GPUConfig   *types.GPUConfig       `json:"gpu_config,omitempty"`   // GPU配置
	RuntimeMode PodRuntimeMode         `json:"runtime_mode,omitempty"` // 运行模式
}

// StakeRequest 质押请求
type StakeRequest struct {
	Amount     float64 `json:"amount" binding:"required,gt=0"`
	LockPeriod int     `json:"lock_period" binding:"required,gt=0"` // 天
}

// ListProjectsResponse 项目列表响应
type ListProjectsResponse struct {
	Items      []*Project `json:"items"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
}

// ProjectWithMembers 带成员的项目
type ProjectWithMembers struct {
	*Project
	Members []*ProjectMember `json:"members"`
	MyRole  MemberRole       `json:"my_role"`
}

// UpdatePodRuntimeModeRequest 更新Pod运行模式请求
type UpdatePodRuntimeModeRequest struct {
	RuntimeMode PodRuntimeMode `json:"runtime_mode" binding:"required"`
}

// PodActivityEvent Pod活跃事件
type PodActivityEvent struct {
	Type      string    `json:"type"`       // 事件类型: openclaw, workbench, external_api
	Source    string    `json:"source"`     // 事件来源
	UserID    string    `json:"user_id"`    // 触发用户ID
	Timestamp time.Time `json:"timestamp"`  // 事件时间
}

// PodRuntimeStatus Pod运行时状态
type PodRuntimeStatus struct {
	Status        PodStatus      `json:"status"`
	RuntimeMode   PodRuntimeMode `json:"runtime_mode"`
	IP            string         `json:"ip,omitempty"`
	Domain        string         `json:"domain,omitempty"`
	LastActiveAt  *time.Time     `json:"last_active_at,omitempty"`
	HibernateAt   *time.Time     `json:"hibernate_at,omitempty"`
	UptimeSeconds int64          `json:"uptime_seconds,omitempty"`
	IsExternal    bool           `json:"is_external"` // 是否已发布为外部服务
}

// WorkbenchInfo 工作台信息
type WorkbenchInfo struct {
	Type        WorkbenchType `json:"type"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Icon        string        `json:"icon"`
	Route       string        `json:"route"` // 前端路由路径
}

// AvailableWorkbenches 获取所有可用工作台
func AvailableWorkbenches() []WorkbenchInfo {
	return []WorkbenchInfo{
		{
			Type:        WorkbenchTypeDev,
			Name:        "开发工作台",
			Description: "代码开发、调试、部署一体化环境",
			Icon:        "code",
			Route:       "/console/dev-workbench",
		},
		{
			Type:        WorkbenchTypeVideo,
			Name:        "视频工作台",
			Description: "视频编辑、处理、渲染专业工具",
			Icon:        "video",
			Route:       "/console/video-workbench",
		},
		{
			Type:        WorkbenchTypeQuant,
			Name:        "量化工作台",
			Description: "量化策略研究、回测、交易执行",
			Icon:        "chart",
			Route:       "/console/quant-workbench",
		},
		{
			Type:        WorkbenchTypeEcommerce,
			Name:        "电商工作台",
			Description: "电商运营、数据分析、自动化工具",
			Icon:        "shopping",
			Route:       "/console/ecommerce-workbench",
		},
	}
}

// ==================== 虚拟手机相关类型 ====================

// VPhoneAllocationStrategy 虚拟手机分配策略
type VPhoneAllocationStrategy string

const (
	VPhoneStrategyRoundRobin   VPhoneAllocationStrategy = "round_robin"    // 轮询
	VPhoneStrategyLeastUsed    VPhoneAllocationStrategy = "least_used"     // 最少使用
	VPhoneStrategyPlatformBind VPhoneAllocationStrategy = "platform_bind"  // 平台绑定
	VPhoneStrategyDedicated    VPhoneAllocationStrategy = "dedicated"      // 专属分配
)

// VPhoneStatus 虚拟手机状态
type VPhoneStatus string

const (
	VPhoneStatusIdle       VPhoneStatus = "idle"       // 空闲
	VPhoneStatusInUse      VPhoneStatus = "in_use"     // 使用中
	VPhoneStatusReserved   VPhoneStatus = "reserved"   // 已预留
	VPhoneStatusOffline    VPhoneStatus = "offline"    // 离线
	VPhoneStatusError      VPhoneStatus = "error"      // 错误
)

// WorkbenchVPhoneConfig 工作台虚拟手机配置
type WorkbenchVPhoneConfig struct {
	Enabled          bool                     `json:"enabled" db:"enabled"`                     // 是否启用
	Count            int                      `json:"count" db:"count"`                         // 数量
	Strategy         VPhoneAllocationStrategy `json:"strategy" db:"strategy"`                     // 分配策略
	PlatformBindings []VPhonePlatformBinding  `json:"platform_bindings,omitempty" db:"bindings"` // 平台绑定
}

// VPhonePlatformBinding 虚拟手机平台绑定
type VPhonePlatformBinding struct {
	PhoneIndex int    `json:"phone_index"` // 手机索引
	Platform   string `json:"platform"`    // 平台名称
	AccountID  string `json:"account_id"`  // 账号ID
}

// VirtualPhone 虚拟手机
type VirtualPhone struct {
	ID           string       `json:"id" db:"id"`
	ProjectID    string       `json:"project_id" db:"project_id"`
	UserID       string       `json:"user_id" db:"user_id"`
	Status       VPhoneStatus `json:"status" db:"status"`
	PhoneIndex   int          `json:"phone_index" db:"phone_index"`   // 序号
	Platform     string       `json:"platform" db:"platform"`         // 当前绑定平台
	IP           string       `json:"ip" db:"ip"`                     // IP地址
	DeviceModel  string       `json:"device_model" db:"device_model"` // 设备型号
	LastUsedAt   *time.Time   `json:"last_used_at,omitempty" db:"last_used_at"`
	CreatedAt    time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at" db:"updated_at"`
}

// VPhoneRequirement 工作台虚拟手机需求
type VPhoneRequirement struct {
	WorkbenchType WorkbenchType `json:"workbench_type"`
	MinCount      int           `json:"min_count"`      // 最低配置
	Recommended   int           `json:"recommended"`    // 推荐配置
	MaxCount      int           `json:"max_count"`      // 最大配置
	Required      bool          `json:"required"`       // 是否必需
	UseCases      []string      `json:"use_cases"`      // 使用场景
}

// GetVPhoneRequirements 获取工作台虚拟手机需求
func GetVPhoneRequirements(workbenchType WorkbenchType) VPhoneRequirement {
	switch workbenchType {
	case WorkbenchTypeDev:
		return VPhoneRequirement{
			WorkbenchType: WorkbenchTypeDev,
			MinCount:      0,
			Recommended:   1,
			MaxCount:      2,
			Required:      false,
			UseCases:      []string{"2FA验证", "APP测试", "推送通知测试"},
		}
	case WorkbenchTypeVideo:
		return VPhoneRequirement{
			WorkbenchType: WorkbenchTypeVideo,
			MinCount:      1,
			Recommended:   2,
			MaxCount:      3,
			Required:      true,
			UseCases:      []string{"短视频平台运营", "扫码上传", "直播控制", "评论管理"},
		}
	case WorkbenchTypeQuant:
		return VPhoneRequirement{
			WorkbenchType: WorkbenchTypeQuant,
			MinCount:      2,
			Recommended:   3,
			MaxCount:      5,
			Required:      true,
			UseCases:      []string{"交易所APP操作", "资金密码验证", "2FA验证", "多账户隔离"},
		}
	case WorkbenchTypeEcommerce:
		return VPhoneRequirement{
			WorkbenchType: WorkbenchTypeEcommerce,
			MinCount:      2,
			Recommended:   4,
			MaxCount:      8,
			Required:      true,
			UseCases:      []string{"店铺管理", "扫码登录", "客服沟通", "订单处理", "多店铺运营"},
		}
	default:
		return VPhoneRequirement{
			WorkbenchType: workbenchType,
			MinCount:      0,
			Recommended:   0,
			MaxCount:      0,
			Required:      false,
		}
	}
}
