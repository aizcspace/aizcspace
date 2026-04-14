package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"

	"gaas-platform/backend/internal/aizc/pod"
	"gaas-platform/backend/internal/project"
	"gaas-platform/backend/internal/project/service"
)

// Handler API处理器
type Handler struct {
	service        service.ProjectService
	aizcPodManager *pod.Manager
	stateManager   *pod.StateManager
}

// NewHandler 创建API处理器
func NewHandler(service service.ProjectService, aizcPodManager *pod.Manager, stateManager *pod.StateManager) *Handler {
	return &Handler{
		service:        service,
		aizcPodManager: aizcPodManager,
		stateManager:   stateManager,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	// 项目路由
	projects := router.Group("/api/v2/projects")
	{
		projects.GET("", h.ListProjects)
		projects.POST("", h.CreateProject)
		projects.GET("/my-projects", h.ListMyProjects)

		// GitLab相关
		projects.GET("/gitlab/repos", h.ListGitlabRepos)
		projects.GET("/gitlab/repos/:id/branches", h.ListGitlabBranches)
		projects.GET("/gitlab/namespaces", h.ListGitlabNamespaces)

		// 工作台
		projects.GET("/workbenches", h.ListAvailableWorkbenches)
		projects.GET("/workbenches/:type/vphone-requirement", h.GetWorkbenchVPhoneRequirement)

		// 单个项目
		proj := projects.Group("/:id")
		{
			proj.GET("", h.GetProject)
			proj.DELETE("", h.DeleteProject)

			// 运行时
			proj.GET("/runtime", h.GetProjectRuntime)
			proj.POST("/runtime/pause", h.PauseProjectRuntime)
			proj.POST("/runtime/resume", h.ResumeProjectRuntime)
			proj.POST("/runtime/stop", h.StopProjectRuntime)
			proj.POST("/runtime/mode", h.UpdatePodRuntimeMode)

			// 余额
			proj.GET("/balance", h.GetProjectBalance)

			// 成员
			proj.GET("/members", h.GetProjectMembers)
			proj.POST("/members", h.AddProjectMember)
			proj.DELETE("/members/:user_id", h.RemoveProjectMember)

			// 质押
			proj.GET("/staking-status", h.GetStakingStatus)
			proj.POST("/stake/lock", h.StakeTokens)

			// GitLab
			proj.GET("/gitlab/mrs", h.GetGitlabMRs)
			proj.GET("/gitlab/pipelines", h.GetGitlabPipelines)

			// AIZC
			proj.GET("/aizc/workspace", h.GetAizcWorkspace)
			proj.POST("/aizc/workspace", h.CreateAizcWorkspace)
			proj.GET("/aizc/workspace/bill", h.GetAizcBill)
			proj.GET("/aizc/status", h.GetAizcStatus)
			proj.GET("/aizc/config", h.GetAizcConfig)
			proj.POST("/aizc/config", h.UpdateAizcConfig)
			proj.POST("/aizc/restart", h.RestartAizc)
			proj.GET("/aizc/pods", h.GetUserAizcPods)              // 获取用户所有 AIZC PODs (支持 OpenClaw)
			proj.POST("/aizc/task/dispatch", h.DispatchTaskToPods) // 分发任务到多个 PODs
			proj.POST("/aizc/install-mcp", h.InstallMcp)
			proj.POST("/aizc/uninstall-mcp", h.UninstallMcp)
			proj.GET("/aizc/installed-items", h.GetInstalledItems)

			// Pod 休眠/唤醒管理
			proj.POST("/aizc/hibernate", h.HibernatePod)
			proj.POST("/aizc/wake", h.WakePod)
			proj.POST("/aizc/activity", h.RecordPodActivity)

			// 提交
			proj.POST("/submit", h.SubmitProject)
		}
	}
}

// ListProjects 列出项目
func (h *Handler) ListProjects(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	resp, err := h.service.ListProjects(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ListMyProjects 列出我的项目
func (h *Handler) ListMyProjects(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	resp, err := h.service.ListMyProjects(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateProject 创建项目
func (h *Handler) CreateProject(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req project.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p, err := h.service.CreateProject(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, p)
}

// GetProject 获取项目详情
func (h *Handler) GetProject(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	p, err := h.service.GetProjectWithMembers(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, p)
}

// DeleteProject 删除项目
func (h *Handler) DeleteProject(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if err := h.service.DeleteProject(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GetProjectRuntime 获取项目运行时状态
func (h *Handler) GetProjectRuntime(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 获取项目信息
	projectID := c.Param("id")
        _ = projectID
	p, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 获取 POD 状态
	var podStatus = "not_deployed"
	var domain string
	if h.aizcPodManager != nil {
		status, err := h.aizcPodManager.GetUserPodStatus(c.Request.Context(), p.OwnerID)
		if err == nil && status != nil {
			if status.Ready {
				podStatus = "running"
			} else {
				podStatus = string(status.Phase)
			}
		}
		domain = h.aizcPodManager.GetUserDomain(p.OwnerID)
	}

	// 获取 workspace 信息
	workspace, _ := h.service.GetAizcWorkspace(c.Request.Context(), projectID)

	c.JSON(http.StatusOK, gin.H{
		"status":       podStatus,
		"domain":       domain,
		"workspace_id": workspace.ID,
		"version":      "1.0.0",
	})
}

// PauseProjectRuntime 暂停项目运行时（停止 POD）
func (h *Handler) PauseProjectRuntime(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID

	// 获取项目信息
	p, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 停止 POD
	if h.aizcPodManager != nil {
		if err := h.aizcPodManager.StopUserPod(c.Request.Context(), p.OwnerID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "paused"})
}

// ResumeProjectRuntime 恢复项目运行时（启动 POD）
func (h *Handler) ResumeProjectRuntime(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID

	// 获取项目信息
	p, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 获取 workspace
	workspace, err := h.service.GetAizcWorkspace(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 启动 POD
	if h.aizcPodManager != nil {
		if _, err := h.aizcPodManager.StartUserPod(c.Request.Context(), p.OwnerID, workspace.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "running"})
}

// StopProjectRuntime 停止项目运行时（删除 POD）
func (h *Handler) StopProjectRuntime(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID

	// 获取项目信息
	p, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 删除 POD（包括 Service 和 Ingress）
	if h.aizcPodManager != nil {
		if err := h.aizcPodManager.DeleteUserPod(c.Request.Context(), p.OwnerID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "stopped"})
}

// GetProjectBalance 获取项目余额
func (h *Handler) GetProjectBalance(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"balance":  0,
		"currency": "AIZC",
	})
}

// GetProjectMembers 获取项目成员
func (h *Handler) GetProjectMembers(c *gin.Context) {
	projectID := c.Param("id")
        _ = projectID

	members, err := h.service.GetMembers(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": members, "total": len(members)})
}

// AddProjectMember 添加项目成员
func (h *Handler) AddProjectMember(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID

	var req project.AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	member, err := h.service.AddMember(c.Request.Context(), projectID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, member)
}

// RemoveProjectMember 移除项目成员
func (h *Handler) RemoveProjectMember(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID
	targetUserID := c.Param("user_id")

	if err := h.service.RemoveMember(c.Request.Context(), projectID, userID, targetUserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GetStakingStatus 获取质押状态
func (h *Handler) GetStakingStatus(c *gin.Context) {
	projectID := c.Param("id")
        _ = projectID

	status, err := h.service.GetStakingStatus(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// StakeTokens 质押代币
func (h *Handler) StakeTokens(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID

	var req project.StakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	stake, err := h.service.StakeTokens(c.Request.Context(), projectID, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stake)
}

// GetAizcWorkspace 获取AIZC工作空间
func (h *Handler) GetAizcWorkspace(c *gin.Context) {
	projectID := c.Param("id")
        _ = projectID

	workspace, err := h.service.GetAizcWorkspace(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if workspace == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	c.JSON(http.StatusOK, workspace)
}

// CreateAizcWorkspace 创建AIZC工作空间
func (h *Handler) CreateAizcWorkspace(c *gin.Context) {
	projectID := c.Param("id")
        _ = projectID

	var req project.CreateAizcWorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	workspace, err := h.service.CreateAizcWorkspace(c.Request.Context(), projectID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, workspace)
}

// GetAizcBill 获取AIZC账单
func (h *Handler) GetAizcBill(c *gin.Context) {
	projectID := c.Param("id")
        _ = projectID

	amount, err := h.service.GetAizcBill(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"amount":   amount,
		"currency": "AIZC",
		"period":   "monthly",
	})
}

// GetAizcStatus 获取AIZC状态（实际POD状态）
func (h *Handler) GetAizcStatus(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID

	// 获取项目信息
	p, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 获取 POD 状态
	var podStatus = map[string]interface{}{
		"deployed": false,
		"status":   "not_deployed",
	}

	if h.aizcPodManager != nil {
		status, err := h.aizcPodManager.GetUserPodStatus(c.Request.Context(), p.OwnerID)
		if err == nil && status != nil {
			podStatus["deployed"] = true
			podStatus["status"] = status.Phase
			podStatus["ready"] = status.Ready
			podStatus["restarts"] = status.Restarts
			podStatus["pod_ip"] = status.PodIP
			podStatus["domain"] = h.aizcPodManager.GetUserDomain(p.OwnerID)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ready",
		"pod":      podStatus,
		"project_id": projectID,
	})
}

// GetAizcConfig 获取AIZC配置
func (h *Handler) GetAizcConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"model":   "default",
		"timeout": 30,
	})
}

// UpdateAizcConfig 更新AIZC配置
func (h *Handler) UpdateAizcConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// RestartAizc 重启AIZC
func (h *Handler) RestartAizc(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")

	p, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	workspace, err := h.service.GetAizcWorkspace(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if workspace == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	if h.aizcPodManager != nil {
		if _, err := h.aizcPodManager.RestartPod(c.Request.Context(), p.OwnerID, workspace.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "status": "restarting"})
}

// InstallMcp 安装MCP
func (h *Handler) InstallMcp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// UninstallMcp 卸载MCP
func (h *Handler) UninstallMcp(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// GetInstalledItems 获取已安装项
func (h *Handler) GetInstalledItems(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// SubmitProject 提交项目
func (h *Handler) SubmitProject(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
	status := project.ProjectStatusPendingReview
	_, err := h.service.UpdateProject(c.Request.Context(), projectID, userID, &project.UpdateProjectRequest{
		Status: &status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":     true,
		"status": "pending_review",
	})
}

// GitLab相关API（存根）

// ListGitlabRepos 列出GitLab仓库
func (h *Handler) ListGitlabRepos(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// ListGitlabBranches 列出GitLab分支
func (h *Handler) ListGitlabBranches(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// ListGitlabNamespaces 列出GitLab命名空间
func (h *Handler) ListGitlabNamespaces(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// GetGitlabMRs 获取GitLab MRs
func (h *Handler) GetGitlabMRs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// GetGitlabPipelines 获取GitLab流水线
func (h *Handler) GetGitlabPipelines(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []interface{}{}, "total": 0})
}

// getUserID 从上下文中获取用户ID
func getUserID(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(string); ok {
			return id
		}
	}
	// 从header获取（开发用）
	return c.GetHeader("X-User-ID")
}

// GetUserAizcPods 获取用户的所有 AIZC PODs（供 OpenClaw 使用）
// OpenClaw 可以查询用户的所有 PODs，然后在多个 PODs 之间分发任务
func (h *Handler) GetUserAizcPods(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	if h.aizcPodManager == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "aizc pod manager not available"})
		return
	}

	// 获取用户的所有 PODs
	pods, err := h.aizcPodManager.GetRunningUserPods(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 格式化响应
	var podList []map[string]interface{}
	for _, pod := range pods.Items {
		domain := h.aizcPodManager.GetUserDomain(userID)
		podList = append(podList, map[string]interface{}{
			"pod_name":    pod.Name,
			"namespace":   pod.Namespace,
			"status":      string(pod.Status.Phase),
			"pod_ip":      pod.Status.PodIP,
			"domain":      domain,
			"created_at":  pod.CreationTimestamp.Time,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"pods": podList,
		"total": len(podList),
	})
}

// DispatchTaskToPods 分发任务到多个 PODs（供 OpenClaw 使用）
// OpenClaw 可以将任务分发到用户的多个 AIZC PODs 并行执行
func (h *Handler) DispatchTaskToPods(c *gin.Context) {
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
        _ = projectID

	// 获取项目信息
	p, err := h.service.GetProject(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// 解析请求
	var req struct {
		Task        string   `json:"task" binding:"required"`
		TargetPods  []string `json:"target_pods,omitempty"` // 指定目标 PODs，空表示所有
		Parallel    bool     `json:"parallel"`              // 是否并行执行
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取 workspace
	workspace, err := h.service.GetAizcWorkspace(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 如果指定了 target_pods，则只使用指定的 PODs
	// 否则使用用户的所有可用 PODs
	var results []map[string]interface{}

	if h.aizcPodManager != nil {
		ctx := c.Request.Context()
		var targetPods []corev1.Pod

		if len(req.TargetPods) > 0 {
			// 验证指定的 PODs
			for _, podName := range req.TargetPods {
				p, err := h.aizcPodManager.GetPod(ctx, podName)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("pod %s not found", podName)})
					return
				}
				if !h.aizcPodManager.IsPodRunning(ctx, podName) {
					c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("pod %s is not running", podName)})
					return
				}
				targetPods = append(targetPods, *p)
			}
		} else {
			// 获取用户所有运行的 PODs
			podList, err := h.aizcPodManager.GetRunningUserPods(ctx, p.OwnerID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			targetPods = podList.Items
			if len(targetPods) == 0 {
				// fallback: 至少获取用户主 POD
				pod, err := h.aizcPodManager.GetUserPod(ctx, p.OwnerID)
				if err == nil && pod != nil {
					targetPods = append(targetPods, *pod)
				}
			}
		}

		if len(targetPods) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no available pods for task dispatch"})
			return
		}

		for i, pod := range targetPods {
			domain := h.aizcPodManager.GetUserDomain(p.OwnerID)
			if pod.Labels["domain"] != "" {
				domain = pod.Labels["domain"]
			}
			result := map[string]interface{}{
				"pod_name":     pod.Name,
				"pod_ip":       pod.Status.PodIP,
				"node_name":    pod.Spec.NodeName,
				"task":         req.Task,
				"status":       "dispatched",
				"domain":       domain,
				"workspace_id": workspace.ID,
				"index":        i,
			}
			if req.Parallel && len(targetPods) > 1 {
				result["shard_index"] = i
				result["shard_total"] = len(targetPods)
			}
			results = append(results, result)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":       true,
		"results":  results,
		"parallel": req.Parallel,
	})
}

// ListAvailableWorkbenches 列出所有可用工作台
func (h *Handler) ListAvailableWorkbenches(c *gin.Context) {
	workbenches := project.AvailableWorkbenches()

	// 添加虚拟手机需求信息
	type WorkbenchWithVPhone struct {
		project.WorkbenchInfo
		VPhoneRequirement project.VPhoneRequirement `json:"vphone_requirement"`
	}

	workbenchesWithVPhone := make([]WorkbenchWithVPhone, 0, len(workbenches))
	for _, wb := range workbenches {
		workbenchesWithVPhone = append(workbenchesWithVPhone, WorkbenchWithVPhone{
			WorkbenchInfo:     wb,
			VPhoneRequirement: project.GetVPhoneRequirements(wb.Type),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"workbenches": workbenchesWithVPhone,
	})
}

// GetWorkbenchVPhoneRequirement 获取工作台虚拟手机需求
func (h *Handler) GetWorkbenchVPhoneRequirement(c *gin.Context) {
	workbenchType := project.WorkbenchType(c.Param("type"))

	// 验证工作台类型
	valid := false
	for _, wb := range project.AvailableWorkbenches() {
		if wb.Type == workbenchType {
			valid = true
			break
		}
	}

	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid workbench type"})
		return
	}

	req := project.GetVPhoneRequirements(workbenchType)
	c.JSON(http.StatusOK, gin.H{
		"requirement": req,
	})
}

// UpdatePodRuntimeMode 更新Pod运行模式
func (h *Handler) UpdatePodRuntimeMode(c *gin.Context) {
	projectID := c.Param("id")
	_ = projectID
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req project.UpdatePodRuntimeModeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.stateManager != nil {
		podName := fmt.Sprintf("aizc-%s", userID)
		if err := h.stateManager.UpdateRuntimeMode(podName, req.RuntimeMode); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":           true,
		"runtime_mode": req.RuntimeMode,
		"message":      "Runtime mode updated successfully",
	})
}

// HibernatePod 休眠Pod
func (h *Handler) HibernatePod(c *gin.Context) {
	projectID := c.Param("id")
	_ = projectID
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 获取workspace
	workspace, err := h.service.GetAizcWorkspace(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if workspace == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	if h.stateManager != nil {
		podName := fmt.Sprintf("aizc-%s", userID)
		if err := h.stateManager.HibernatePod(c.Request.Context(), podName); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"status":  "hibernating",
		"message": "Pod is being hibernated",
	})
}

// WakePod 唤醒Pod
func (h *Handler) WakePod(c *gin.Context) {
	projectID := c.Param("id")
	_ = projectID
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// 获取workspace
	workspace, err := h.service.GetAizcWorkspace(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if workspace == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	if h.stateManager != nil {
		podName := fmt.Sprintf("aizc-%s", userID)
		if err := h.stateManager.WakePod(c.Request.Context(), podName, userID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"status":  "waking",
		"message": "Pod is being woken up",
	})
}

// RecordPodActivity 记录Pod活跃事件
func (h *Handler) RecordPodActivity(c *gin.Context) {
	projectID := c.Param("id")
	_ = projectID
	userID := getUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var event project.PodActivityEvent
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取workspace
	workspace, err := h.service.GetAizcWorkspace(c.Request.Context(), projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if workspace == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	if h.stateManager != nil {
		podName := fmt.Sprintf("aizc-%s", userID)
		h.stateManager.RecordActivity(podName, event.Type)
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"event":   event.Type,
		"message": "Activity recorded",
	})
}
