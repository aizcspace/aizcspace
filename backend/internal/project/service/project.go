package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	corev1 "k8s.io/api/core/v1"

	"gaas-platform/backend/internal/aizc/pod"
	"gaas-platform/backend/internal/aizc/types"
	"gaas-platform/backend/internal/project"
	"gaas-platform/backend/internal/project/repository"
)

// ProjectService 项目服务接口
type ProjectService interface {
	CreateProject(ctx context.Context, ownerID string, req *project.CreateProjectRequest) (*project.Project, error)
	GetProject(ctx context.Context, id string) (*project.Project, error)
	GetProjectWithMembers(ctx context.Context, id string, userID string) (*project.ProjectWithMembers, error)
	ListProjects(ctx context.Context, userID string, page, pageSize int) (*project.ListProjectsResponse, error)
	ListMyProjects(ctx context.Context, userID string, page, pageSize int) (*project.ListProjectsResponse, error)
	UpdateProject(ctx context.Context, id string, userID string, req *project.UpdateProjectRequest) (*project.Project, error)
	DeleteProject(ctx context.Context, id string, userID string) error

	// 成员管理
	GetMembers(ctx context.Context, projectID string) ([]*project.ProjectMember, error)
	AddMember(ctx context.Context, projectID string, req *project.AddMemberRequest) (*project.ProjectMember, error)
	RemoveMember(ctx context.Context, projectID string, userID string, targetUserID string) error
	GetMyRole(ctx context.Context, projectID string, userID string) (project.MemberRole, error)

	// AIZC工作空间
	GetAizcWorkspace(ctx context.Context, projectID string) (*project.AizcWorkspace, error)
	CreateAizcWorkspace(ctx context.Context, projectID string, req *project.CreateAizcWorkspaceRequest) (*project.AizcWorkspace, error)
	GetAizcBill(ctx context.Context, projectID string) (float64, error)

	// 质押
	GetStakingStatus(ctx context.Context, projectID string) (*StakingStatus, error)
	StakeTokens(ctx context.Context, projectID string, userID string, req *project.StakeRequest) (*project.ProjectStake, error)
}

// StakingStatus 质押状态
type StakingStatus struct {
	Staked       bool                    `json:"staked"`
	TotalAmount  float64                 `json:"total_amount"`
	UserStakes   []*project.ProjectStake `json:"user_stakes,omitempty"`
}

// projectService 项目服务实现
type projectService struct {
	projectRepo     repository.ProjectRepository
	memberRepo      repository.MemberRepository
	gitlabRepo      repository.GitlabRepository
	aizcRepo        repository.AizcRepository
	aizcPodManager  *pod.Manager  // AIZC POD 管理器
}

// NewProjectService 创建项目服务
func NewProjectService(
	projectRepo repository.ProjectRepository,
	memberRepo repository.MemberRepository,
	gitlabRepo repository.GitlabRepository,
	aizcRepo repository.AizcRepository,
	aizcPodManager *pod.Manager,
) ProjectService {
	return &projectService{
		projectRepo:    projectRepo,
		memberRepo:     memberRepo,
		gitlabRepo:     gitlabRepo,
		aizcRepo:       aizcRepo,
		aizcPodManager: aizcPodManager,
	}
}

// CreateProject 创建项目（自动创建 AIZC Workspace 并部署 POD）
func (s *projectService) CreateProject(ctx context.Context, ownerID string, req *project.CreateProjectRequest) (*project.Project, error) {
	p := &project.Project{
		ID:            uuid.New().String(),
		Name:          req.Name,
		Description:   req.Description,
		OwnerID:       ownerID,
		Status:        project.ProjectStatusDraft,
		Visibility:    req.Visibility,
		WorkbenchType: req.WorkbenchType, // 设置工作台类型
		StakedAmount:  0,
		Metadata:      req.Metadata,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// 如果指定了GitLab仓库
	if req.GitlabRepoID != nil {
		p.GitlabRepoID = req.GitlabRepoID
	}

	if err := s.projectRepo.Create(ctx, p); err != nil {
		return nil, err
	}

	// 自动添加所有者为成员
	ownerMember := &project.ProjectMember{
		ID:          uuid.New().String(),
		ProjectID:   p.ID,
		UserID:      ownerID,
		Role:        project.MemberRoleOwner,
		Permissions: []string{"*"},
		JoinedAt:    time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.memberRepo.Create(ctx, ownerMember); err != nil {
		return nil, err
	}

	// 自动创建 AIZC Workspace 并部署 POD（异步执行，不阻塞项目创建）
	go s.autoCreateAizcWorkspaceAndPod(context.Background(), p.ID, ownerID, req.GPUConfig, project.PodRuntimeModeAutoSuspend)

	return p, nil
}

// autoCreateAizcWorkspaceAndPod 自动创建 AIZC Workspace 并部署 POD
func (s *projectService) autoCreateAizcWorkspaceAndPod(ctx context.Context, projectID, ownerID string, gpuConfig *types.GPUConfig, runtimeMode project.PodRuntimeMode) {
	// 1. 创建 AIZC Workspace 数据库记录
	workspaceReq := &project.CreateAizcWorkspaceRequest{
		Config: map[string]interface{}{
			"auto_deploy": true,
			"created_by":  "system",
		},
		GPUConfig:   gpuConfig,
		RuntimeMode: runtimeMode,
	}

	workspace, err := s.createAizcWorkspaceInternal(ctx, projectID, workspaceReq, gpuConfig, runtimeMode)
	if err != nil {
		fmt.Printf("Failed to auto-create AIZC workspace for project %s: %v\n", projectID, err)
		return
	}

	// 2. 部署 K8S POD（如果 POD 管理器已配置）
	if s.aizcPodManager != nil {
		// 根据 GPU 配置创建 Pod
		var pod *corev1.Pod
		if gpuConfig != nil && gpuConfig.Enabled {
			pod, err = s.aizcPodManager.CreateUserPodWithGPU(ctx, ownerID, workspace.ID, *gpuConfig)
		} else {
			pod, err = s.aizcPodManager.CreateUserPod(ctx, ownerID, workspace.ID)
		}
		if err != nil {
			fmt.Printf("Failed to deploy AIZC pod for project %s: %v\n", projectID, err)
			// 更新 workspace 状态为 failed
			workspace.Status = project.PodStatusError
			s.aizcRepo.UpdateWorkspace(ctx, workspace)
			return
		}

		// 3. 更新 workspace 状态为 running
		now := time.Now()
		workspace.Status = project.PodStatusRunning
		workspace.IP = pod.Status.PodIP
		workspace.LastActiveAt = &now
		if err := s.aizcRepo.UpdateWorkspace(ctx, workspace); err != nil {
			fmt.Printf("Failed to update workspace status for project %s: %v\n", projectID, err)
		}

		fmt.Printf("Successfully created AIZC workspace and deployed POD for project %s\n", projectID)
	}
}

// createAizcWorkspaceInternal 内部方法：创建 AIZC Workspace
func (s *projectService) createAizcWorkspaceInternal(ctx context.Context, projectID string, req *project.CreateAizcWorkspaceRequest, gpuConfig *types.GPUConfig, runtimeMode project.PodRuntimeMode) (*project.AizcWorkspace, error) {
	// 检查是否已存在
	existing, err := s.aizcRepo.GetWorkspaceByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil // 已存在，返回已有记录
	}

	workspace := &project.AizcWorkspace{
		ID:          uuid.New().String(),
		ProjectID:   projectID,
		Status:      project.PodStatusStarting,
		RuntimeMode: runtimeMode,
		Config:      req.Config,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 设置 GPU 配置
	if gpuConfig != nil {
		workspace.GPUEnabled = gpuConfig.Enabled
		workspace.GPUType = string(gpuConfig.Type)
		workspace.GPUCount = gpuConfig.Count
		workspace.GPUMemoryGB = gpuConfig.MemoryGB
	}

	if err := s.aizcRepo.CreateWorkspace(ctx, workspace); err != nil {
		return nil, err
	}

	return workspace, nil
}

// GetProject 获取项目
func (s *projectService) GetProject(ctx context.Context, id string) (*project.Project, error) {
	return s.projectRepo.GetByID(ctx, id)
}

// GetProjectWithMembers 获取项目及成员信息
func (s *projectService) GetProjectWithMembers(ctx context.Context, id string, userID string) (*project.ProjectWithMembers, error) {
	p, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	members, err := s.memberRepo.GetByProject(ctx, id)
	if err != nil {
		return nil, err
	}

	// 获取当前用户的角色
	var myRole project.MemberRole
	for _, m := range members {
		if m.UserID == userID {
			myRole = m.Role
			break
		}
	}

	return &project.ProjectWithMembers{
		Project: p,
		Members: members,
		MyRole:  myRole,
	}, nil
}

// ListProjects 列出用户参与的项目
func (s *projectService) ListProjects(ctx context.Context, userID string, page, pageSize int) (*project.ListProjectsResponse, error) {
	projects, total, err := s.projectRepo.GetByMember(ctx, userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	return &project.ListProjectsResponse{
		Items:    projects,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// ListMyProjects 列出我拥有的项目
func (s *projectService) ListMyProjects(ctx context.Context, userID string, page, pageSize int) (*project.ListProjectsResponse, error) {
	projects, total, err := s.projectRepo.GetByOwner(ctx, userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	return &project.ListProjectsResponse{
		Items:    projects,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// UpdateProject 更新项目
func (s *projectService) UpdateProject(ctx context.Context, id string, userID string, req *project.UpdateProjectRequest) (*project.Project, error) {
	// 检查权限
	if err := s.checkPermission(ctx, id, userID, "write"); err != nil {
		return nil, err
	}

	p, err := s.projectRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	if req.Visibility != nil {
		p.Visibility = *req.Visibility
	}
	if req.Metadata != nil {
		p.Metadata = req.Metadata
	}

	p.UpdatedAt = time.Now()
	if err := s.projectRepo.Update(ctx, p); err != nil {
		return nil, err
	}

	return p, nil
}

// DeleteProject 删除项目
func (s *projectService) DeleteProject(ctx context.Context, id string, userID string) error {
	// 检查权限（只有所有者可以删除）
	if err := s.checkPermission(ctx, id, userID, "admin"); err != nil {
		return err
	}

	return s.projectRepo.Delete(ctx, id)
}

// GetMembers 获取项目成员
func (s *projectService) GetMembers(ctx context.Context, projectID string) ([]*project.ProjectMember, error) {
	return s.memberRepo.GetByProject(ctx, projectID)
}

// AddMember 添加成员
func (s *projectService) AddMember(ctx context.Context, projectID string, req *project.AddMemberRequest) (*project.ProjectMember, error) {
	// 检查用户是否已是成员
	existing, err := s.memberRepo.GetByUserAndProject(ctx, req.UserID, projectID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("user is already a member of this project")
	}

	m := &project.ProjectMember{
		ID:        uuid.New().String(),
		ProjectID: projectID,
		UserID:    req.UserID,
		Role:      req.Role,
		Permissions: req.Permissions,
		JoinedAt:  time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.memberRepo.Create(ctx, m); err != nil {
		return nil, err
	}

	return m, nil
}

// RemoveMember 移除成员
func (s *projectService) RemoveMember(ctx context.Context, projectID string, userID string, targetUserID string) error {
	// 检查权限
	if err := s.checkPermission(ctx, projectID, userID, "admin"); err != nil {
		return err
	}

	// 不能移除自己
	if userID == targetUserID {
		return fmt.Errorf("cannot remove yourself from project")
	}

	return s.memberRepo.DeleteByUserAndProject(ctx, targetUserID, projectID)
}

// GetMyRole 获取我的角色
func (s *projectService) GetMyRole(ctx context.Context, projectID string, userID string) (project.MemberRole, error) {
	member, err := s.memberRepo.GetByUserAndProject(ctx, userID, projectID)
	if err != nil {
		return "", err
	}
	if member == nil {
		return "", fmt.Errorf("you are not a member of this project")
	}
	return member.Role, nil
}

// GetAizcWorkspace 获取AIZC工作空间
func (s *projectService) GetAizcWorkspace(ctx context.Context, projectID string) (*project.AizcWorkspace, error) {
	return s.aizcRepo.GetWorkspaceByProject(ctx, projectID)
}

// CreateAizcWorkspace 创建AIZC工作空间（并自动部署 POD）
func (s *projectService) CreateAizcWorkspace(ctx context.Context, projectID string, req *project.CreateAizcWorkspaceRequest) (*project.AizcWorkspace, error) {
	// 默认使用自动省费模式
	runtimeMode := req.RuntimeMode
	if runtimeMode == "" {
		runtimeMode = project.PodRuntimeModeAutoSuspend
	}

	// 使用内部方法创建 workspace
	workspace, err := s.createAizcWorkspaceInternal(ctx, projectID, req, req.GPUConfig, runtimeMode)
	if err != nil {
		return nil, err
	}

	// 如果已经存在，直接返回
	if workspace.Status != project.PodStatusStarting {
		return workspace, nil
	}

	// 异步部署 K8S POD
	go func() {
		// 获取项目信息以获取 ownerID
		proj, err := s.projectRepo.GetByID(context.Background(), projectID)
		if err != nil {
			fmt.Printf("Failed to get project %s for POD deployment: %v\n", projectID, err)
			return
		}

		if s.aizcPodManager != nil {
			var pod *corev1.Pod
			if req.GPUConfig != nil && req.GPUConfig.Enabled {
				pod, err = s.aizcPodManager.CreateUserPodWithGPU(context.Background(), proj.OwnerID, workspace.ID, *req.GPUConfig)
			} else {
				pod, err = s.aizcPodManager.CreateUserPod(context.Background(), proj.OwnerID, workspace.ID)
			}
			if err != nil {
				fmt.Printf("Failed to deploy AIZC pod for project %s: %v\n", projectID, err)
				// 更新 workspace 状态为 failed
				workspace.Status = project.PodStatusError
				s.aizcRepo.UpdateWorkspace(context.Background(), workspace)
				return
			}

			// 更新 workspace 状态为 running
			now := time.Now()
			workspace.Status = project.PodStatusRunning
			workspace.IP = pod.Status.PodIP
			workspace.LastActiveAt = &now
			if err := s.aizcRepo.UpdateWorkspace(context.Background(), workspace); err != nil {
				fmt.Printf("Failed to update workspace status for project %s: %v\n", projectID, err)
			}

			fmt.Printf("Successfully deployed AIZC POD for project %s\n", projectID)
		}
	}()

	return workspace, nil
}

// GetAizcBill 获取AIZC账单
func (s *projectService) GetAizcBill(ctx context.Context, projectID string) (float64, error) {
	workspace, err := s.aizcRepo.GetWorkspaceByProject(ctx, projectID)
	if err != nil {
		return 0, err
	}
	if workspace == nil {
		return 0, nil
	}
	return workspace.BillAmount, nil
}

// GetStakingStatus 获取质押状态
func (s *projectService) GetStakingStatus(ctx context.Context, projectID string) (*StakingStatus, error) {
	stakes, err := s.aizcRepo.GetStakesByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	totalAmount := 0.0
	for _, stake := range stakes {
		totalAmount += stake.Amount
	}

	return &StakingStatus{
		Staked:      totalAmount > 0,
		TotalAmount: totalAmount,
		UserStakes:  stakes,
	}, nil
}

// StakeTokens 质押代币
func (s *projectService) StakeTokens(ctx context.Context, projectID string, userID string, req *project.StakeRequest) (*project.ProjectStake, error) {
	// 检查权限
	if err := s.checkPermission(ctx, projectID, userID, "write"); err != nil {
		return nil, err
	}

	unlockAt := time.Now().AddDate(0, 0, req.LockPeriod)
	createdAt := time.Now()

	// Generate a deterministic pending transaction hash for tracking
	// When blockchain integration is complete, this will be replaced with the actual on-chain tx hash
	txPayload := fmt.Sprintf("stake:%s:%s:%.8f:%d:%d", projectID, userID, req.Amount, req.LockPeriod, createdAt.UnixNano())
	txHash := "0x" + hex.EncodeToString(sha256.New().Sum([]byte(txPayload)))

	stake := &project.ProjectStake{
		ID:         uuid.New().String(),
		ProjectID:  projectID,
		UserID:     userID,
		Amount:     req.Amount,
		LockPeriod: req.LockPeriod,
		UnlockAt:   &unlockAt,
		Status:     "locked",
		TxHash:     txHash,
		CreatedAt:  createdAt,
	}

	if err := s.aizcRepo.CreateStake(ctx, stake); err != nil {
		return nil, err
	}

	// 更新项目质押总额
	p, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	p.StakedAmount += req.Amount
	if err := s.projectRepo.Update(ctx, p); err != nil {
		return nil, err
	}

	return stake, nil
}

// checkPermission 检查权限
func (s *projectService) checkPermission(ctx context.Context, projectID, userID, action string) error {
	member, err := s.memberRepo.GetByUserAndProject(ctx, userID, projectID)
	if err != nil {
		return err
	}
	if member == nil {
		return fmt.Errorf("you are not a member of this project")
	}

	switch action {
	case "admin":
		if member.Role != project.MemberRoleOwner && member.Role != project.MemberRoleAdmin {
			return fmt.Errorf("you don't have admin permission")
		}
	case "write":
		if member.Role != project.MemberRoleOwner && member.Role != project.MemberRoleAdmin && member.Role != project.MemberRoleDeveloper {
			return fmt.Errorf("you don't have write permission")
		}
	}

	return nil
}
