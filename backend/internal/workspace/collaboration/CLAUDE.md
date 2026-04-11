# Collaboration - 多用户协作工作区

> 支持多用户实时协作的共享工作区，基于共享 PVC 和并行编辑

## 项目概述

Collaboration 模块提供多用户协作工作区功能，允许多个用户在同一个工作区中实时协作开发。每个协作工作区使用共享的 Kubernetes PVC，支持文件同步、实时编辑、冲突解决等功能。

### 核心价值

- 👥 **多用户协作** - 支持多人同时编辑同一项目
- 🔄 **实时同步** - 文件变更实时同步到所有用户
- 🔒 **权限管理** - 细粒度的文件和目录权限控制
- 💾 **共享存储** - 基于 K8s PVC 的共享文件系统
- 🔀 **冲突解决** - 自动检测和解决编辑冲突
- 📝 **版本控制** - 集成 Git，支持分支和合并

### 参考项目

**OpenHands-Cloud**: `/www/dk_project/dk_app/ai-innovation-hub/frontend-v2/gaas-platform/references/OpenHands-Cloud/`

这是一个成熟的云端协作开发平台：
- **核心文件**:
  - `runtime-api/app/k8s.py` - K8s 资源管理
  - `runtime-api/app/runtimes.py` - 运行时管理
  - `runtime-api/app/database.py` - 数据库操作
  - `runtime-api/app/k8s_resources.py` - K8s 资源定义

## 技术栈

- **语言**: Go 1.23+
- **K8s**: client-go
- **存储**: K8s PVC (ReadWriteMany)
- **实时通信**: WebSocket
- **版本控制**: Git
- **数据库**: PostgreSQL

## 项目结构

```
collaboration/
├── manager.go              # 协作工作区管理器
├── workspace.go            # 工作区操作
├── member.go               # 成员管理
├── permission.go           # 权限控制
├── sync.go                 # 文件同步
├── conflict.go             # 冲突解决
├── types.go                # 类型定义
└── CLAUDE.md               # 本文档
```

## 核心功能

### 1. 协作工作区管理器 ⭐⭐⭐

**实现** (`manager.go`):
```go
package collaboration

import (
	"context"
	"fmt"
	"sync"

	"k8s.io/client-go/kubernetes"
)

type CollaborationManager struct {
	k8sClient  *kubernetes.Clientset
	namespace  string
	workspaces sync.Map // workspaceID -> *CollaborationWorkspace
	config     *Config
}

type Config struct {
	Namespace         string
	StorageClass      string
	DefaultStorageSize string
	MaxMembers        int
	SyncInterval      time.Duration
}

type CollaborationWorkspace struct {
	ID          string
	Name        string
	OwnerID     string
	Members     []*Member
	PVCName     string
	Status      WorkspaceStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	mu          sync.RWMutex
}

type Member struct {
	UserID      string
	Role        MemberRole
	Permissions []Permission
	JoinedAt    time.Time
	LastActive  time.Time
}

type MemberRole string

const (
	RoleOwner       MemberRole = "owner"
	RoleAdmin       MemberRole = "admin"
	RoleDeveloper   MemberRole = "developer"
	RoleViewer      MemberRole = "viewer"
)

type Permission string

const (
	PermissionRead   Permission = "read"
	PermissionWrite  Permission = "write"
	PermissionDelete Permission = "delete"
	PermissionAdmin  Permission = "admin"
)

func NewCollaborationManager(config *Config) (*CollaborationManager, error) {
	k8sConfig, err := rest.InClusterConfig()
	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(k8sConfig)
	if err != nil {
		return nil, err
	}

	manager := &CollaborationManager{
		k8sClient: clientset,
		namespace: config.Namespace,
		config:    config,
	}

	return manager, nil
}

// CreateWorkspace 创建协作工作区
func (m *CollaborationManager) CreateWorkspace(ctx context.Context, req *CreateWorkspaceRequest) (*CollaborationWorkspace, error) {
	workspaceID := generateID()
	pvcName := fmt.Sprintf("collab-%s", workspaceID)

	// 创建共享 PVC
	pvc := m.buildPVCSpec(pvcName, req.StorageSize)
	if err := m.createPVC(ctx, pvc); err != nil {
		return nil, err
	}

	// 创建工作区
	workspace := &CollaborationWorkspace{
		ID:      workspaceID,
		Name:    req.Name,
		OwnerID: req.OwnerID,
		Members: []*Member{
			{
				UserID:      req.OwnerID,
				Role:        RoleOwner,
				Permissions: []Permission{PermissionRead, PermissionWrite, PermissionDelete, PermissionAdmin},
				JoinedAt:    time.Now(),
			},
		},
		PVCName:   pvcName,
		Status:    WorkspaceStatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	m.workspaces.Store(workspaceID, workspace)

	return workspace, nil
}

// AddMember 添加成员
func (m *CollaborationManager) AddMember(ctx context.Context, workspaceID, userID string, role MemberRole) error {
	ws, err := m.getWorkspace(workspaceID)
	if err != nil {
		return err
	}

	ws.mu.Lock()
	defer ws.mu.Unlock()

	// 检查是否已存在
	for _, member := range ws.Members {
		if member.UserID == userID {
			return fmt.Errorf("user already a member")
		}
	}

	// 添加成员
	permissions := m.getPermissionsByRole(role)
	member := &Member{
		UserID:      userID,
		Role:        role,
		Permissions: permissions,
		JoinedAt:    time.Now(),
		LastActive:  time.Now(),
	}

	ws.Members = append(ws.Members, member)
	ws.UpdatedAt = time.Now()

	return nil
}

// RemoveMember 移除成员
func (m *CollaborationManager) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	ws, err := m.getWorkspace(workspaceID)
	if err != nil {
		return err
	}

	ws.mu.Lock()
	defer ws.mu.Unlock()

	// 不能移除 Owner
	for i, member := range ws.Members {
		if member.UserID == userID {
			if member.Role == RoleOwner {
				return fmt.Errorf("cannot remove owner")
			}
			ws.Members = append(ws.Members[:i], ws.Members[i+1:]...)
			ws.UpdatedAt = time.Now()
			return nil
		}
	}

	return fmt.Errorf("member not found")
}

// CreateUserPod 为用户创建访问 Pod
func (m *CollaborationManager) CreateUserPod(ctx context.Context, workspaceID, userID string) (*UserPod, error) {
	ws, err := m.getWorkspace(workspaceID)
	if err != nil {
		return nil, err
	}

	// 检查用户权限
	if !m.hasPermission(ws, userID, PermissionRead) {
		return nil, fmt.Errorf("permission denied")
	}

	podName := fmt.Sprintf("collab-%s-%s", workspaceID, userID)

	// 创建 Pod，挂载共享 PVC
	pod := m.buildUserPodSpec(podName, userID, ws.PVCName)
	if err := m.createPod(ctx, pod); err != nil {
		return nil, err
	}

	userPod := &UserPod{
		PodName:     podName,
		UserID:      userID,
		WorkspaceID: workspaceID,
		Status:      PodStatusRunning,
		CreatedAt:   time.Now(),
	}

	return userPod, nil
}

func (m *CollaborationManager) getPermissionsByRole(role MemberRole) []Permission {
	switch role {
	case RoleOwner:
		return []Permission{PermissionRead, PermissionWrite, PermissionDelete, PermissionAdmin}
	case RoleAdmin:
		return []Permission{PermissionRead, PermissionWrite, PermissionDelete}
	case RoleDeveloper:
		return []Permission{PermissionRead, PermissionWrite}
	case RoleViewer:
		return []Permission{PermissionRead}
	default:
		return []Permission{}
	}
}

func (m *CollaborationManager) hasPermission(ws *CollaborationWorkspace, userID string, perm Permission) bool {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	for _, member := range ws.Members {
		if member.UserID == userID {
			for _, p := range member.Permissions {
				if p == perm {
					return true
				}
			}
		}
	}
	return false
}
```

### 2. 共享 PVC 配置 ⭐⭐⭐

**实现** (`workspace.go`):
```go
package collaboration

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (m *CollaborationManager) buildPVCSpec(name, size string) *corev1.PersistentVolumeClaim {
	return &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":  "collaboration",
				"type": "shared-workspace",
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{
				corev1.ReadWriteMany, // 关键：支持多 Pod 同时读写
			},
			StorageClassName: &m.config.StorageClass,
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse(size),
				},
			},
		},
	}
}

func (m *CollaborationManager) buildUserPodSpec(podName, userID, pvcName string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":          "collaboration",
				"user-id":      userID,
				"workspace-id": extractWorkspaceID(podName),
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "workspace",
					Image: "gaas/collaboration-workspace:latest",
					Env: []corev1.EnvVar{
						{Name: "USER_ID", Value: userID},
						{Name: "WORKSPACE_PATH", Value: "/workspace"},
					},
					VolumeMounts: []corev1.VolumeMount{
						{
							Name:      "workspace",
							MountPath: "/workspace",
						},
					},
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse("500m"),
							corev1.ResourceMemory: resource.MustParse("1Gi"),
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse("2000m"),
							corev1.ResourceMemory: resource.MustParse("4Gi"),
						},
					},
				},
			},
			Volumes: []corev1.Volume{
				{
					Name: "workspace",
					VolumeSource: corev1.VolumeSource{
						PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
							ClaimName: pvcName,
						},
					},
				},
			},
		},
	}
}
```

### 3. 文件同步 ⭐⭐

**实现** (`sync.go`):
```go
package collaboration

import (
	"context"
	"time"
)

type FileSyncManager struct {
	workspaceID string
	subscribers map[string]chan *FileEvent
	mu          sync.RWMutex
}

type FileEvent struct {
	Type      FileEventType
	Path      string
	UserID    string
	Content   []byte
	Timestamp time.Time
}

type FileEventType string

const (
	FileEventCreate FileEventType = "create"
	FileEventUpdate FileEventType = "update"
	FileEventDelete FileEventType = "delete"
	FileEventRename FileEventType = "rename"
)

func NewFileSyncManager(workspaceID string) *FileSyncManager {
	return &FileSyncManager{
		workspaceID: workspaceID,
		subscribers: make(map[string]chan *FileEvent),
	}
}

// Subscribe 订阅文件变更事件
func (m *FileSyncManager) Subscribe(userID string) <-chan *FileEvent {
	m.mu.Lock()
	defer m.mu.Unlock()

	ch := make(chan *FileEvent, 100)
	m.subscribers[userID] = ch
	return ch
}

// Unsubscribe 取消订阅
func (m *FileSyncManager) Unsubscribe(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if ch, ok := m.subscribers[userID]; ok {
		close(ch)
		delete(m.subscribers, userID)
	}
}

// Broadcast 广播文件变更事件
func (m *FileSyncManager) Broadcast(event *FileEvent) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for userID, ch := range m.subscribers {
		// 不发送给事件发起者
		if userID == event.UserID {
			continue
		}

		select {
		case ch <- event:
		default:
			// 通道满，跳过
		}
	}
}

// WatchFiles 监控文件变更
func (m *FileSyncManager) WatchFiles(ctx context.Context, workspacePath string) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	if err := watcher.Add(workspacePath); err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case event := <-watcher.Events:
			fileEvent := m.convertEvent(event)
			m.Broadcast(fileEvent)
		case err := <-watcher.Errors:
			log.Error("file watcher error", "error", err)
		}
	}
}
```

### 4. 冲突解决 ⭐⭐

**实现** (`conflict.go`):
```go
package collaboration

import (
	"crypto/sha256"
	"encoding/hex"
)

type ConflictResolver struct {
	strategy ConflictStrategy
}

type ConflictStrategy string

const (
	StrategyLastWrite    ConflictStrategy = "last_write"
	StrategyMerge        ConflictStrategy = "merge"
	StrategyManual       ConflictStrategy = "manual"
)

type FileConflict struct {
	Path          string
	LocalVersion  *FileVersion
	RemoteVersion *FileVersion
	ResolvedVersion *FileVersion
}

type FileVersion struct {
	Content   []byte
	Hash      string
	UserID    string
	Timestamp time.Time
}

func NewConflictResolver(strategy ConflictStrategy) *ConflictResolver {
	return &ConflictResolver{
		strategy: strategy,
	}
}

// DetectConflict 检测文件冲突
func (r *ConflictResolver) DetectConflict(local, remote *FileVersion) bool {
	return local.Hash != remote.Hash
}

// ResolveConflict 解决冲突
func (r *ConflictResolver) ResolveConflict(conflict *FileConflict) (*FileVersion, error) {
	switch r.strategy {
	case StrategyLastWrite:
		return r.resolveLastWrite(conflict)
	case StrategyMerge:
		return r.resolveMerge(conflict)
	case StrategyManual:
		return nil, fmt.Errorf("manual resolution required")
	default:
		return nil, fmt.Errorf("unknown strategy: %s", r.strategy)
	}
}

func (r *ConflictResolver) resolveLastWrite(conflict *FileConflict) (*FileVersion, error) {
	if conflict.LocalVersion.Timestamp.After(conflict.RemoteVersion.Timestamp) {
		return conflict.LocalVersion, nil
	}
	return conflict.RemoteVersion, nil
}

func (r *ConflictResolver) resolveMerge(conflict *FileConflict) (*FileVersion, error) {
	// 使用三路合并算法
	merged, err := threeWayMerge(
		conflict.LocalVersion.Content,
		conflict.RemoteVersion.Content,
		findCommonAncestor(conflict.LocalVersion, conflict.RemoteVersion),
	)
	if err != nil {
		return nil, err
	}

	return &FileVersion{
		Content:   merged,
		Hash:      calculateHash(merged),
		Timestamp: time.Now(),
	}, nil
}

func calculateHash(content []byte) string {
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:])
}
```

## 使用示例

### 1. 创建协作工作区

```go
manager, _ := collaboration.NewCollaborationManager(&collaboration.Config{
	Namespace:          "gaas-collaboration",
	StorageClass:       "nfs",
	DefaultStorageSize: "10Gi",
	MaxMembers:         10,
})

// 创建工作区
workspace, err := manager.CreateWorkspace(ctx, &CreateWorkspaceRequest{
	Name:        "My Project",
	OwnerID:     "user-123",
	StorageSize: "20Gi",
})
```

### 2. 添加协作成员

```go
// 添加开发者
err := manager.AddMember(ctx, workspace.ID, "user-456", collaboration.RoleDeveloper)

// 添加查看者
err = manager.AddMember(ctx, workspace.ID, "user-789", collaboration.RoleViewer)
```

### 3. 创建用户访问 Pod

```go
// 为每个成员创建 Pod
userPod, err := manager.CreateUserPod(ctx, workspace.ID, "user-456")

// 用户通过 Pod 访问共享文件系统
fmt.Printf("Pod: %s\n", userPod.PodName)
```

### 4. 文件同步

```go
syncManager := collaboration.NewFileSyncManager(workspace.ID)

// 订阅文件变更
events := syncManager.Subscribe("user-456")

go func() {
	for event := range events {
		fmt.Printf("File %s: %s by %s\n", event.Type, event.Path, event.UserID)
	}
}()

// 监控文件变更
go syncManager.WatchFiles(ctx, "/workspace")
```

## 开发要点

### 1. 存储类选择

```yaml
# NFS StorageClass (推荐用于协作)
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: nfs
provisioner: nfs.csi.k8s.io
parameters:
  server: nfs-server.example.com
  share: /exports
mountOptions:
  - hard
  - nfsvers=4.1
```

### 2. 并发控制

```go
// 使用文件锁防止并发写入冲突
type FileLock struct {
	locks sync.Map // path -> *sync.RWMutex
}

func (l *FileLock) Lock(path string) {
	mu, _ := l.locks.LoadOrStore(path, &sync.RWMutex{})
	mu.(*sync.RWMutex).Lock()
}

func (l *FileLock) Unlock(path string) {
	if mu, ok := l.locks.Load(path); ok {
		mu.(*sync.RWMutex).Unlock()
	}
}
```

### 3. 实时通信

```go
// 使用 WebSocket 推送文件变更
func (h *Handler) HandleWebSocket(c *gin.Context) {
	conn, _ := upgrader.Upgrade(c.Writer, c.Request, nil)
	defer conn.Close()

	userID := c.GetString("user_id")
	workspaceID := c.Param("workspace_id")

	events := syncManager.Subscribe(userID)
	defer syncManager.Unsubscribe(userID)

	for event := range events {
		conn.WriteJSON(event)
	}
}
```

## 常用命令

```bash
# 查看协作工作区 PVC
kubectl get pvc -n gaas-collaboration -l type=shared-workspace

# 查看工作区成员 Pod
kubectl get pods -n gaas-collaboration -l workspace-id=ws-123

# 检查 PVC 使用情况
kubectl exec -it -n gaas-collaboration collab-ws-123-user-456 -- df -h /workspace

# 备份工作区数据
kubectl exec -n gaas-collaboration collab-ws-123-user-456 -- tar czf - /workspace | gzip > backup.tar.gz
```

---

**最后更新**: 2026-01-24
**维护者**: GAAS Platform Team
**参考项目**: OpenHands-Cloud
