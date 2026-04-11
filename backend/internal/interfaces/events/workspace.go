package events

// WorkspaceCreated 工作空间创建事件
type WorkspaceCreated struct {
	BaseEvent
	WorkspaceID string
	UserID      string
	Name        string
	Description string
}

// WorkspaceUpdated 工作空间更新事件
type WorkspaceUpdated struct {
	BaseEvent
	WorkspaceID string
	UserID      string
	Name        string
	Description string
}

// WorkspaceDeleted 工作空间删除事件
type WorkspaceDeleted struct {
	BaseEvent
	WorkspaceID string
	UserID      string
}

// CLIProviderAdded CLI 提供商添加事件
type CLIProviderAdded struct {
	BaseEvent
	WorkspaceID string
	UserID      string
	ProviderID  string
	ProviderType string
}

// CLIProviderRemoved CLI 提供商移除事件
type CLIProviderRemoved struct {
	BaseEvent
	WorkspaceID string
	UserID      string
	ProviderID  string
}

// WorkspaceMemberAdded 成员添加事件
type WorkspaceMemberAdded struct {
	BaseEvent
	WorkspaceID string
	UserID      string
	MemberID    string
	Role        string
}

// WorkspaceMemberRemoved 成员移除事件
type WorkspaceMemberRemoved struct {
	BaseEvent
	WorkspaceID string
	UserID      string
	MemberID    string
}
