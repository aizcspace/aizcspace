// Package pod provides Pod management for AIZC
package pod

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"gaas-platform/backend/internal/aizc/types"
	"gaas-platform/backend/internal/common/k8s"
	projecttypes "gaas-platform/backend/internal/project"
)

const (
	// 默认休眠超时时间
	defaultHibernateTimeout = 30 * time.Minute
	// 默认检查间隔
	stateCheckInterval = 5 * time.Minute
	// 快照类名
	snapshotClassName = "gaas-snapshot-class"
)

// StateManager Pod状态管理器，负责休眠/恢复
type StateManager struct {
	k8sClient    kubernetes.Interface
	k8sManager   *k8s.Manager
	namespace    string
	podManager   *Manager

	// 活跃跟踪
	activityMap  map[string]*PodActivity // Pod名称 -> 活跃信息
	activityMu   sync.RWMutex

	// 配置
	hibernateTimeout time.Duration
	checkInterval    time.Duration

	// 停止信号
	stopCh chan struct{}
	wg     sync.WaitGroup
}

// PodActivity Pod活跃信息
type PodActivity struct {
	PodName        string
	UserID         string
	ProjectID      string
	LastActiveAt   time.Time
	RuntimeMode    projecttypes.PodRuntimeMode
	IsExternal     bool      // 是否已发布为外部服务
	ExternalCalls  int64     // 外部调用次数
	OpenClawLastPing time.Time // OpenClaw最后心跳
}

// NewStateManager 创建新的状态管理器
func NewStateManager(podManager *Manager) (*StateManager, error) {
	k8sMgr, err := k8s.GetManager()
	if err != nil {
		return nil, fmt.Errorf("failed to get k8s manager: %w", err)
	}

	return &StateManager{
		k8sClient:        k8sMgr.Client(),
		k8sManager:       k8sMgr,
		namespace:        defaultNamespace,
		podManager:       podManager,
		activityMap:      make(map[string]*PodActivity),
		hibernateTimeout: defaultHibernateTimeout,
		checkInterval:    defaultCheckInterval,
		stopCh:           make(chan struct{}),
	}, nil
}

// Start 启动状态管理器
func (sm *StateManager) Start() {
	sm.wg.Add(1)
	go sm.hibernateChecker()
}

// Stop 停止状态管理器
func (sm *StateManager) Stop() {
	close(sm.stopCh)
	sm.wg.Wait()
}

// RegisterPod 注册Pod到活动跟踪
func (sm *StateManager) RegisterPod(podName, userID, projectID string, runtimeMode projecttypes.PodRuntimeMode) {
	sm.activityMu.Lock()
	defer sm.activityMu.Unlock()

	now := time.Now()
	sm.activityMap[podName] = &PodActivity{
		PodName:        podName,
		UserID:         userID,
		ProjectID:      projectID,
		LastActiveAt:   now,
		RuntimeMode:    runtimeMode,
		IsExternal:     false,
		ExternalCalls:  0,
		OpenClawLastPing: now,
	}
}

// UnregisterPod 从活动跟踪中移除Pod
func (sm *StateManager) UnregisterPod(podName string) {
	sm.activityMu.Lock()
	defer sm.activityMu.Unlock()
	delete(sm.activityMap, podName)
}

// RecordActivity 记录Pod活跃事件
func (sm *StateManager) RecordActivity(podName string, eventType string) {
	sm.activityMu.Lock()
	defer sm.activityMu.Unlock()

	activity, exists := sm.activityMap[podName]
	if !exists {
		return
	}

	now := time.Now()
	activity.LastActiveAt = now

	switch eventType {
	case "openclaw_ping":
		activity.OpenClawLastPing = now
	case "external_call":
		activity.ExternalCalls++
		// 如果外部调用超过阈值，自动切换到持续运行模式
		if activity.ExternalCalls > 10 && activity.RuntimeMode == projecttypes.PodRuntimeModeAutoSuspend {
			activity.RuntimeMode = projecttypes.PodRuntimeModeAlwaysOn
		}
	}
}

// UpdateRuntimeMode 更新Pod运行模式
func (sm *StateManager) UpdateRuntimeMode(podName string, mode projecttypes.PodRuntimeMode) error {
	sm.activityMu.Lock()
	defer sm.activityMu.Unlock()

	activity, exists := sm.activityMap[podName]
	if !exists {
		return fmt.Errorf("pod %s not found in activity tracker", podName)
	}

	activity.RuntimeMode = mode

	// 如果切换到持续运行模式，确保Pod是运行状态
	if mode == projecttypes.PodRuntimeModeAlwaysOn {
		return sm.wakePod(context.Background(), podName, activity.UserID)
	}

	return nil
}

// GetPodStatus 获取Pod运行时状态
func (sm *StateManager) GetPodStatus(podName string) (*projecttypes.PodRuntimeStatus, error) {
	sm.activityMu.RLock()
	defer sm.activityMu.RUnlock()

	activity, exists := sm.activityMap[podName]
	if !exists {
		return nil, fmt.Errorf("pod %s not found", podName)
	}

	// 获取实际Pod状态
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pod, err := sm.podManager.GetPod(ctx, podName)
	if err != nil {
		return nil, err
	}

	status := &projecttypes.PodRuntimeStatus{
		RuntimeMode:   activity.RuntimeMode,
		LastActiveAt:  &activity.LastActiveAt,
		IsExternal:    activity.IsExternal,
	}

	// 映射Pod状态
	switch pod.Status.Phase {
	case corev1.PodRunning:
		status.Status = projecttypes.PodStatusRunning
		status.IP = pod.Status.PodIP
	case corev1.PodPending:
		status.Status = projecttypes.PodStatusStarting
	case corev1.PodSucceeded, corev1.PodFailed:
		status.Status = projecttypes.PodStatusHibernated
	default:
		status.Status = projecttypes.PodStatusSuspended
	}

	// 计算运行时间
	if pod.Status.StartTime != nil {
		status.UptimeSeconds = int64(time.Since(pod.Status.StartTime.Time).Seconds())
	}

	return status, nil
}

// HibernatePod 休眠Pod（保存状态并停止）
func (sm *StateManager) HibernatePod(ctx context.Context, podName string) error {
	fmt.Printf("Starting hibernate process for pod %s\n", podName)

	// 1. 获取Pod信息
	pod, err := sm.podManager.GetPod(ctx, podName)
	if err != nil {
		return fmt.Errorf("failed to get pod: %w", err)
	}

	userID := pod.Labels["user"]
	if userID == "" {
		return fmt.Errorf("pod %s has no user label", podName)
	}

	// 2. 创建PVC快照（保存状态）
	if err := sm.createVolumeSnapshot(ctx, pod); err != nil {
		return fmt.Errorf("failed to create volume snapshot: %w", err)
	}

	// 3. 保存Pod配置到ConfigMap
	if err := sm.savePodState(ctx, pod); err != nil {
		return fmt.Errorf("failed to save pod state: %w", err)
	}

	// 4. 删除Pod（保留Service和Ingress）
	if err := sm.podManager.DeletePod(ctx, podName); err != nil {
		return fmt.Errorf("failed to delete pod: %w", err)
	}

	// 5. 更新活动状态
	sm.activityMu.Lock()
	if activity, exists := sm.activityMap[podName]; exists {
		now := time.Now()
		activity.LastActiveAt = now
	}
	sm.activityMu.Unlock()

	fmt.Printf("Successfully hibernated pod %s\n", podName)
	return nil
}

// WakePod 唤醒Pod（从保存的状态恢复）
func (sm *StateManager) WakePod(ctx context.Context, podName, userID string) error {
	return sm.wakePod(ctx, podName, userID)
}

// 内部唤醒实现
func (sm *StateManager) wakePod(ctx context.Context, podName, userID string) error {
	fmt.Printf("Starting wake process for pod %s\n", podName)

	// 1. 检查Pod是否已存在
	_, err := sm.podManager.GetPod(ctx, podName)
	if err == nil {
		// Pod已存在，可能是运行中或正在启动
		fmt.Printf("Pod %s already exists, skipping wake\n", podName)
		return nil
	}

	// 2. 从ConfigMap恢复Pod配置
	savedState, err := sm.loadPodState(ctx, podName)
	if err != nil {
		// 如果没有保存的状态，使用默认配置创建新Pod
		fmt.Printf("No saved state for pod %s, creating new pod\n", podName)
		workspaceID := sm.getWorkspaceIDFromPodName(podName)
		_, err := sm.podManager.CreateUserPod(ctx, userID, workspaceID)
		return err
	}

	// 3. 从快照恢复PVC
	if err := sm.restoreVolumeFromSnapshot(ctx, podName, savedState); err != nil {
		return fmt.Errorf("failed to restore volume: %w", err)
	}

	// 4. 重建Pod
	if err := sm.recreatePod(ctx, savedState); err != nil {
		return fmt.Errorf("failed to recreate pod: %w", err)
	}

	// 5. 更新活动状态
	sm.activityMu.Lock()
	if activity, exists := sm.activityMap[podName]; exists {
		now := time.Now()
		activity.LastActiveAt = now
	}
	sm.activityMu.Unlock()

	fmt.Printf("Successfully woke up pod %s\n", podName)
	return nil
}

// hibernateChecker 休眠检查循环
func (sm *StateManager) hibernateChecker() {
	defer sm.wg.Done()

	ticker := time.NewTicker(sm.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sm.checkAndHibernate()
		case <-sm.stopCh:
			return
		}
	}
}

// checkAndHibernate 检查并休眠超时的Pod
func (sm *StateManager) checkAndHibernate() {
	sm.activityMu.RLock()
	activities := make([]*PodActivity, 0, len(sm.activityMap))
	for _, activity := range sm.activityMap {
		activities = append(activities, activity)
	}
	sm.activityMu.RUnlock()

	now := time.Now()
	for _, activity := range activities {
		// 持续运行模式不自动休眠
		if activity.RuntimeMode == projecttypes.PodRuntimeModeAlwaysOn {
			continue
		}

		// 外部服务不自动休眠
		if activity.IsExternal {
			continue
		}

		// 检查是否超时
		sinceLastActive := now.Sub(activity.LastActiveAt)
		sinceOpenClawPing := now.Sub(activity.OpenClawLastPing)

		// 使用较长的超时时间（30分钟无活动）
		if sinceLastActive > sm.hibernateTimeout && sinceOpenClawPing > sm.hibernateTimeout {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			if err := sm.HibernatePod(ctx, activity.PodName); err != nil {
				fmt.Printf("Failed to hibernate pod %s: %v\n", activity.PodName, err)
			}
			cancel()
		}
	}
}

// createVolumeSnapshot 创建PVC快照
func (sm *StateManager) createVolumeSnapshot(ctx context.Context, pod *corev1.Pod) error {
	// TODO: 实现PVC快照逻辑
	// 使用 VolumeSnapshot API 创建快照
	// 需要安装 CSI snapshotter
	fmt.Printf("Creating volume snapshot for pod %s\n", pod.Name)
	return nil
}

// savePodState 保存Pod状态到ConfigMap
func (sm *StateManager) savePodState(ctx context.Context, pod *corev1.Pod) error {
	state := &SavedPodState{
		PodName:     pod.Name,
		UserID:      pod.Labels["user"],
		WorkspaceID: pod.Labels["workspace"],
	}

	// Serialize resources if present
	if len(pod.Spec.Containers) > 0 {
		state.Resources = pod.Spec.Containers[0].Resources
		state.Env = pod.Spec.Containers[0].Env
	}

	stateJSON, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal pod state: %w", err)
	}

	cmName := fmt.Sprintf("aizc-state-%s", pod.Name)
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cmName,
			Namespace: sm.namespace,
			Labels: map[string]string{
				"app":       "aizc",
				"pod-name":  pod.Name,
				"user":      pod.Labels["user"],
				"managed-by": "aizc-state-manager",
			},
		},
		Data: map[string]string{
			"state.json": string(stateJSON),
		},
	}

	// Delete existing ConfigMap if present
	_ = sm.k8sClient.CoreV1().ConfigMaps(sm.namespace).Delete(ctx, cmName, metav1.DeleteOptions{})

	_, err = sm.k8sClient.CoreV1().ConfigMaps(sm.namespace).Create(ctx, cm, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create configmap %s: %w", cmName, err)
	}

	fmt.Printf("Saved state for pod %s to ConfigMap %s\n", pod.Name, cmName)
	return nil
}

// loadPodState 从ConfigMap加载Pod状态
func (sm *StateManager) loadPodState(ctx context.Context, podName string) (*SavedPodState, error) {
	cmName := fmt.Sprintf("aizc-state-%s", podName)
	cm, err := sm.k8sClient.CoreV1().ConfigMaps(sm.namespace).Get(ctx, cmName, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get configmap %s: %w", cmName, err)
	}

	stateJSON, ok := cm.Data["state.json"]
	if !ok {
		return nil, fmt.Errorf("configmap %s missing state.json key", cmName)
	}

	var state SavedPodState
	if err := json.Unmarshal([]byte(stateJSON), &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal pod state: %w", err)
	}

	return &state, nil
}

// restoreVolumeFromSnapshot 从快照恢复PVC
func (sm *StateManager) restoreVolumeFromSnapshot(ctx context.Context, podName string, state *SavedPodState) error {
	// TODO: 实现PVC恢复逻辑 (requires CSI snapshotter)
	fmt.Printf("Restoring volume for pod %s from snapshot\n", podName)
	return nil
}

// recreatePod 重建Pod
func (sm *StateManager) recreatePod(ctx context.Context, state *SavedPodState) error {
	fmt.Printf("Recreating pod %s for user %s workspace %s\n", state.PodName, state.UserID, state.WorkspaceID)
	_, err := sm.podManager.CreateUserPod(ctx, state.UserID, state.WorkspaceID)
	return err
}

// getWorkspaceIDFromPodName 从Pod名称获取WorkspaceID
func (sm *StateManager) getWorkspaceIDFromPodName(podName string) string {
	// Pod命名格式: aizc-{userID}
	// WorkspaceID存储在activity中
	sm.activityMu.RLock()
	defer sm.activityMu.RUnlock()

	if activity, exists := sm.activityMap[podName]; exists {
		return activity.ProjectID
	}
	return ""
}

// SavedPodState 保存的Pod状态
type SavedPodState struct {
	PodName     string
	UserID      string
	WorkspaceID string
	GPUConfig   types.GPUConfig
	Resources   corev1.ResourceRequirements
	Env         []corev1.EnvVar
	SnapshotName string
}

// HandleOpenClawPing 处理OpenClaw心跳
func (sm *StateManager) HandleOpenClawPing(userID string) error {
	podName := fmt.Sprintf("aizc-%s", userID)

	sm.activityMu.Lock()
	activity, exists := sm.activityMap[podName]
	if !exists {
		sm.activityMu.Unlock()
		// Pod未注册，可能是已休眠，需要唤醒
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		return sm.WakePod(ctx, podName, userID)
	}

	activity.OpenClawLastPing = time.Now()
	runtimeMode := activity.RuntimeMode
	sm.activityMu.Unlock()

	// 如果Pod在休眠状态，需要唤醒
	if runtimeMode == projecttypes.PodRuntimeModeAutoSuspend {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// 检查Pod是否存在
		_, err := sm.podManager.GetPod(ctx, podName)
		if err != nil {
			// Pod不存在，唤醒它
			return sm.WakePod(ctx, podName, userID)
		}
	}

	return nil
}

// HandleWorkbenchAccess 处理工作台访问
func (sm *StateManager) HandleWorkbenchAccess(projectID, userID string) error {
	podName := fmt.Sprintf("aizc-%s", userID)

	// 检查Pod是否需要唤醒
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err := sm.podManager.GetPod(ctx, podName)
	if err != nil {
		// Pod不存在或已停止，唤醒它
		return sm.WakePod(ctx, podName, userID)
	}

	// 记录活动
	sm.RecordActivity(podName, "workbench_access")

	return nil
}

// HandleExternalAPICall 处理外部API调用
func (sm *StateManager) HandleExternalAPICall(userID string) error {
	podName := fmt.Sprintf("aizc-%s", userID)

	// 记录外部调用活动
	sm.RecordActivity(podName, "external_call")

	// 检查Pod状态
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := sm.podManager.GetPod(ctx, podName)
	if err != nil {
		// Pod不存在，需要唤醒
		return sm.WakePod(ctx, podName, userID)
	}

	return nil
}
