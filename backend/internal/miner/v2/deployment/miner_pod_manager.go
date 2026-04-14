// Package deployment provides miner POD management
package deployment

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gaas-platform/backend/internal/miner/v2/proxy"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"gorm.io/gorm"
)

// MinerPod represents a miner POD instance
type MinerPod struct {
	ID                 string    `json:"id" gorm:"primaryKey"`
	MinerID            string    `json:"miner_id" gorm:"index;not null"`
	UserID             string    `json:"user_id" gorm:"index;not null"`
	SubscriptionID     string    `json:"subscription_id"`
	TrafficPlanID      string    `json:"traffic_plan_id"`

	// POD基本信息
	Name               string    `json:"name" gorm:"not null"`
	Status             PodStatus `json:"status" gorm:"index;default:'pending'"`
	PodName            string    `json:"pod_name"`
	Namespace          string    `json:"namespace" gorm:"default:'gaas-miners'"`
	NodeName           string    `json:"node_name"`

	// 资源配置
	CPURequest         string    `json:"cpu_request" gorm:"default:'500m'"`
	CPULimit           string    `json:"cpu_limit" gorm:"default:'2000m'"`
	MemoryRequest      string    `json:"memory_request" gorm:"default:'512Mi'"`
	MemoryLimit        string    `json:"memory_limit" gorm:"default:'2Gi'"`
	StorageGB          int       `json:"storage_gb" gorm:"default:10"`

	// 网络配置
	InternalIP         string    `json:"internal_ip"`
	ExternalIP         string    `json:"external_ip"`
	ServiceEndpoint    string    `json:"service_endpoint"`

	// 代理配置
	ProxyEnabled       bool      `json:"proxy_enabled" gorm:"default:true"`
	ProxyProviderID    string    `json:"proxy_provider_id"`
	ProxySessionID     string    `json:"proxy_session_id"`

	// 自动扩缩容
	AutoScaleEnabled   bool      `json:"auto_scale_enabled" gorm:"default:false"`
	MinReplicas        int32     `json:"min_replicas" gorm:"default:1"`
	MaxReplicas        int32     `json:"max_replicas" gorm:"default:1"`
	CurrentReplicas    int32     `json:"current_replicas" gorm:"default:1"`

	// 计费相关
	CPUCostPerHour     int64     `json:"cpu_cost_per_hour" gorm:"default:0"`
	MemoryCostPerHour  int64     `json:"memory_cost_per_hour" gorm:"default:0"`
	TotalCostPerHour   int64     `json:"total_cost_per_hour" gorm:"default:0"`
	TotalRuntimeMinutes int64    `json:"total_runtime_minutes" gorm:"default:0"`
	CurrentMonthCost   int64     `json:"current_month_cost" gorm:"default:0"`

	// 时间戳
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	StartedAt          *time.Time `json:"started_at"`
	StoppedAt          *time.Time `json:"stopped_at"`
	LastBilledAt       *time.Time `json:"last_billed_at"`
}

// TableName specifies table name
func (MinerPod) TableName() string { return "miner_pods" }

// PodStatus represents POD status
type PodStatus string

const (
	PodPending     PodStatus = "pending"
	PodRunning     PodStatus = "running"
	PodStopped     PodStatus = "stopped"
	PodError       PodStatus = "error"
	PodTerminating PodStatus = "terminating"
	PodTerminated  PodStatus = "terminated"
)

// CreateMinerPodRequest represents request to create a miner POD
type CreateMinerPodRequest struct {
	MinerID           string `json:"miner_id" binding:"required"`
	UserID            string `json:"user_id" binding:"required"`
	SubscriptionID    string `json:"subscription_id" binding:"required"`
	TrafficPlanID     string `json:"traffic_plan_id" binding:"required"`
	Name              string `json:"name"`

	// 资源配置
	CPURequest        string `json:"cpu_request"`   // e.g., "500m", "1"
	CPULimit          string `json:"cpu_limit"`     // e.g., "2000m", "2"
	MemoryRequest     string `json:"memory_request"` // e.g., "512Mi", "1Gi"
	MemoryLimit       string `json:"memory_limit"`   // e.g., "2Gi", "4Gi"
	StorageGB         int    `json:"storage_gb"`

	// 代理配置
	EnableProxy       bool   `json:"enable_proxy"`
	ProxyProviderID   string `json:"proxy_provider_id"`

	// 自动扩缩容
	AutoScaleEnabled  bool  `json:"auto_scale_enabled"`
	MinReplicas       int32 `json:"min_replicas"`
	MaxReplicas       int32 `json:"max_replicas"`
}

// MinerPodManager manages miner PODs
type MinerPodManager struct {
	db            *gorm.DB
	logger        *slog.Logger
	k8sClient     kubernetes.Interface
	trafficMgr    *proxy.TrafficManager
	namespace     string

	mu            sync.RWMutex
	pods          map[string]*MinerPod // pod_id -> pod
	byMiner       map[string]*MinerPod // miner_id -> pod

	stopCh        chan struct{}
}

// NewMinerPodManager creates a new miner POD manager
func NewMinerPodManager(db *gorm.DB, logger *slog.Logger, k8sClient kubernetes.Interface, trafficMgr *proxy.TrafficManager) *MinerPodManager {
	return &MinerPodManager{
		db:         db,
		logger:     logger,
		k8sClient:  k8sClient,
		trafficMgr: trafficMgr,
		namespace:  "gaas-miners",
		pods:       make(map[string]*MinerPod),
		byMiner:    make(map[string]*MinerPod),
		stopCh:     make(chan struct{}),
	}
}

// Initialize creates necessary tables and loads existing PODs
func (m *MinerPodManager) Initialize() error {
	// Auto migrate tables
	if err := m.db.AutoMigrate(&MinerPod{}); err != nil {
		return err
	}

	// Load existing PODs
	return m.loadPods()
}

// loadPods loads PODs from database
func (m *MinerPodManager) loadPods() error {
	var pods []MinerPod
	if err := m.db.Find(&pods).Error; err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for i := range pods {
		m.pods[pods[i].ID] = &pods[i]
		m.byMiner[pods[i].MinerID] = &pods[i]
	}

	m.logger.Info("loaded miner pods", "count", len(pods))
	return nil
}

// ==================== POD生命周期管理 ====================

// CreatePod creates a new miner POD
func (m *MinerPodManager) CreatePod(ctx context.Context, req *CreateMinerPodRequest) (*MinerPod, error) {
	// Check if miner already has a pod
	if existing, err := m.GetPodByMiner(req.MinerID); err == nil && existing != nil {
		return nil, errors.New("miner already has a POD, please delete the existing one first")
	}

	// Set defaults
	cpuRequest := req.CPURequest
	if cpuRequest == "" {
		cpuRequest = "500m"
	}
	cpuLimit := req.CPULimit
	if cpuLimit == "" {
		cpuLimit = "2000m"
	}
	memoryRequest := req.MemoryRequest
	if memoryRequest == "" {
		memoryRequest = "512Mi"
	}
	memoryLimit := req.MemoryLimit
	if memoryLimit == "" {
		memoryLimit = "2Gi"
	}
	storageGB := req.StorageGB
	if storageGB == 0 {
		storageGB = 10
	}

	name := req.Name
	if name == "" {
		name = fmt.Sprintf("miner-%s", req.MinerID[:8])
	}

	// Calculate costs (based on CPU and memory)
	cpuCostPerHour := m.calculateCPUCost(cpuLimit)
	memoryCostPerHour := m.calculateMemoryCost(memoryLimit)
	totalCostPerHour := cpuCostPerHour + memoryCostPerHour

	pod := &MinerPod{
		ID:                generatePodID(),
		MinerID:           req.MinerID,
		UserID:            req.UserID,
		SubscriptionID:    req.SubscriptionID,
		TrafficPlanID:     req.TrafficPlanID,
		Name:              name,
		Status:            PodPending,
		Namespace:         m.namespace,
		CPURequest:        cpuRequest,
		CPULimit:          cpuLimit,
		MemoryRequest:     memoryRequest,
		MemoryLimit:       memoryLimit,
		StorageGB:         storageGB,
		ProxyEnabled:      req.EnableProxy,
		ProxyProviderID:   req.ProxyProviderID,
		AutoScaleEnabled:  req.AutoScaleEnabled,
		MinReplicas:       req.MinReplicas,
		MaxReplicas:       req.MaxReplicas,
		CurrentReplicas:   1,
		CPUCostPerHour:    cpuCostPerHour,
		MemoryCostPerHour: memoryCostPerHour,
		TotalCostPerHour:  totalCostPerHour,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// Save to database
	if err := m.db.Create(pod).Error; err != nil {
		return nil, fmt.Errorf("failed to create POD record: %w", err)
	}

	// Add to in-memory cache
	m.mu.Lock()
	m.pods[pod.ID] = pod
	m.byMiner[pod.MinerID] = pod
	m.mu.Unlock()

	// Start provisioning
	go m.provisionPod(pod)

	m.logger.Info("miner pod created", "pod_id", pod.ID, "miner_id", pod.MinerID, "cpu", cpuLimit, "memory", memoryLimit)
	return pod, nil
}

// provisionPod provisions the POD in Kubernetes
func (m *MinerPodManager) provisionPod(pod *MinerPod) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Update status
	m.updatePodStatus(pod.ID, PodPending)

	// Build and create K8S POD
	if err := m.createK8SPod(ctx, pod); err != nil {
		m.logger.Error("failed to create K8S pod", "pod_id", pod.ID, "error", err)
		m.updatePodStatus(pod.ID, PodError)
		return
	}

	// Wait for POD to be ready
	time.Sleep(5 * time.Second)

	// Check POD status
	if err := m.checkPodStatus(ctx, pod); err != nil {
		m.logger.Error("pod health check failed", "pod_id", pod.ID, "error", err)
		m.updatePodStatus(pod.ID, PodError)
		return
	}

	now := time.Now()
	pod.StartedAt = &now
	m.updatePodStatus(pod.ID, PodRunning)

	m.logger.Info("miner pod provisioned successfully", "pod_id", pod.ID, "miner_id", pod.MinerID)
}

// createK8SPod creates the K8S POD
func (m *MinerPodManager) createK8SPod(ctx context.Context, pod *MinerPod) error {
	podName := fmt.Sprintf("miner-%s", pod.MinerID[:8])
	pod.PodName = podName

	// Build environment variables
	envVars := []corev1.EnvVar{
		{Name: "MINER_ID", Value: pod.MinerID},
		{Name: "USER_ID", Value: pod.UserID},
		{Name: "POD_ID", Value: pod.ID},
		{Name: "SUBSCRIPTION_ID", Value: pod.SubscriptionID},
	}

	// Add proxy configuration if enabled
	if pod.ProxyEnabled && m.trafficMgr != nil {
		assignment, err := m.trafficMgr.AssignProxy(ctx, pod.MinerID)
		if err != nil {
			m.logger.Warn("failed to assign proxy", "pod_id", pod.ID, "error", err)
		} else {
			pod.ProxySessionID = assignment.SessionID
			envVars = append(envVars,
				corev1.EnvVar{Name: "HTTP_PROXY", Value: fmt.Sprintf("http://%s:%d", assignment.ProxyIP, assignment.ProxyPort)},
				corev1.EnvVar{Name: "HTTPS_PROXY", Value: fmt.Sprintf("http://%s:%d", assignment.ProxyIP, assignment.ProxyPort)},
				corev1.EnvVar{Name: "PROXY_USERNAME", Value: assignment.ProxyUsername},
				corev1.EnvVar{Name: "PROXY_PASSWORD", Value: base64.StdEncoding.EncodeToString([]byte(assignment.ProxyPassword))},
			)
		}
	}

	// Build resource requirements
	resources := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(pod.CPURequest),
			corev1.ResourceMemory: resource.MustParse(pod.MemoryRequest),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:    resource.MustParse(pod.CPULimit),
			corev1.ResourceMemory: resource.MustParse(pod.MemoryLimit),
		},
	}

	// Create POD spec
	k8sPod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":        "miner",
				"miner-id":   pod.MinerID,
				"user-id":    pod.UserID,
				"pod-id":     pod.ID,
				"managed-by": "gaas-platform",
			},
			Annotations: map[string]string{
				"pod-config":       "miner-v2",
				"proxy-enabled":    fmt.Sprintf("%v", pod.ProxyEnabled),
				"subscription-id":  pod.SubscriptionID,
				"traffic-plan-id":  pod.TrafficPlanID,
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:  "miner",
					Image: "gaas/miner:latest",
					Ports: []corev1.ContainerPort{
						{Name: "http", ContainerPort: 8080},
						{Name: "grpc", ContainerPort: 9090},
					},
					Env:       envVars,
					Resources: resources,
					LivenessProbe: &corev1.Probe{
						ProbeHandler: corev1.ProbeHandler{
							HTTPGet: &corev1.HTTPGetAction{
								Path: "/health",
								Port: intstr.FromInt(8080),
							},
						},
						InitialDelaySeconds: 30,
						PeriodSeconds:       10,
					},
					ReadinessProbe: &corev1.Probe{
						ProbeHandler: corev1.ProbeHandler{
							HTTPGet: &corev1.HTTPGetAction{
								Path: "/ready",
								Port: intstr.FromInt(8080),
							},
						},
						InitialDelaySeconds: 10,
						PeriodSeconds:       5,
					},
				},
			},
			RestartPolicy: corev1.RestartPolicyAlways,
		},
	}

	// Create the POD
	_, err := m.k8sClient.CoreV1().Pods(m.namespace).Create(ctx, k8sPod, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create K8S pod: %w", err)
	}

	// Create Service
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-service", podName),
			Namespace: m.namespace,
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app":      "miner",
				"miner-id": pod.MinerID,
			},
			Ports: []corev1.ServicePort{
				{Name: "http", Port: 80, TargetPort: intstr.FromInt(8080)},
				{Name: "grpc", Port: 9090, TargetPort: intstr.FromInt(9090)},
			},
			Type: corev1.ServiceTypeClusterIP,
		},
	}

	_, err = m.k8sClient.CoreV1().Services(m.namespace).Create(ctx, service, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create K8S service: %w", err)
	}

	return nil
}

// DeletePod deletes a miner POD
func (m *MinerPodManager) DeletePod(ctx context.Context, podID string) error {
	pod, err := m.GetPod(podID)
	if err != nil {
		return err
	}

	m.updatePodStatus(podID, PodTerminating)

	// Delete K8S resources
	if pod.PodName != "" {
		// Delete POD
		m.k8sClient.CoreV1().Pods(m.namespace).Delete(ctx, pod.PodName, metav1.DeleteOptions{})
		// Delete Service
		m.k8sClient.CoreV1().Services(m.namespace).Delete(ctx, fmt.Sprintf("%s-service", pod.PodName), metav1.DeleteOptions{})
	}

	// Release proxy if assigned
	if pod.ProxyEnabled && m.trafficMgr != nil {
		m.trafficMgr.ReleaseProxy(ctx, pod.MinerID)
	}

	// Update database
	now := time.Now()
	pod.StoppedAt = &now
	pod.Status = PodTerminated
	pod.UpdatedAt = now

	if err := m.db.Save(pod).Error; err != nil {
		return err
	}

	// Remove from cache
	m.mu.Lock()
	delete(m.pods, podID)
	delete(m.byMiner, pod.MinerID)
	m.mu.Unlock()

	m.logger.Info("miner pod deleted", "pod_id", podID, "miner_id", pod.MinerID)
	return nil
}

// StartPod starts a stopped POD
func (m *MinerPodManager) StartPod(ctx context.Context, podID string) error {
	pod, err := m.GetPod(podID)
	if err != nil {
		return err
	}

	if pod.Status != PodStopped {
		return errors.New("POD is not stopped")
	}

	// Re-provision the POD
	go m.provisionPod(pod)

	return nil
}

// StopPod stops a running POD
func (m *MinerPodManager) StopPod(ctx context.Context, podID string) error {
	pod, err := m.GetPod(podID)
	if err != nil {
		return err
	}

	if pod.Status != PodRunning {
		return errors.New("POD is not running")
	}

	m.updatePodStatus(podID, PodStopped)

	// Scale down K8S deployment
	if pod.PodName != "" {
		m.k8sClient.CoreV1().Pods(m.namespace).Delete(ctx, pod.PodName, metav1.DeleteOptions{})
	}

	// Update runtime tracking
	if pod.StartedAt != nil {
		runtime := time.Since(*pod.StartedAt).Minutes()
		pod.TotalRuntimeMinutes += int64(runtime)
	}

	now := time.Now()
	pod.StoppedAt = &now
	pod.UpdatedAt = now

	return m.db.Save(pod).Error
}

// ScalePod scales a miner POD to the requested number of replicas.
// If auto-scaling is enabled and a K8S Deployment exists, it updates the Deployment replicas.
func (m *MinerPodManager) ScalePod(ctx context.Context, podID string, replicas int32) (*MinerPod, error) {
	pod, err := m.GetPod(podID)
	if err != nil {
		return nil, err
	}

	if replicas < pod.MinReplicas {
		return nil, fmt.Errorf("replicas %d below minimum %d", replicas, pod.MinReplicas)
	}
	if replicas > pod.MaxReplicas {
		return nil, fmt.Errorf("replicas %d above maximum %d", replicas, pod.MaxReplicas)
	}

	// Attempt to scale the K8S Deployment if auto-scale is enabled.
	if pod.AutoScaleEnabled && pod.PodName != "" {
		deploymentName := pod.PodName
		deploy, err := m.k8sClient.AppsV1().Deployments(m.namespace).Get(ctx, deploymentName, metav1.GetOptions{})
		if err == nil && deploy != nil {
			deploy.Spec.Replicas = &replicas
			_, updateErr := m.k8sClient.AppsV1().Deployments(m.namespace).Update(ctx, deploy, metav1.UpdateOptions{})
			if updateErr != nil {
				m.logger.Warn("failed to scale K8S deployment", "deployment", deploymentName, "error", updateErr)
			} else {
				m.logger.Info("scaled K8S deployment", "deployment", deploymentName, "replicas", replicas)
			}
		}
	}

	pod.CurrentReplicas = replicas
	pod.UpdatedAt = time.Now()
	if err := m.db.Save(pod).Error; err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.pods[podID] = pod
	m.mu.Unlock()

	return pod, nil
}

// ==================== 查询方法 ====================

// GetPod gets a POD by ID
func (m *MinerPodManager) GetPod(podID string) (*MinerPod, error) {
	m.mu.RLock()
	if pod, ok := m.pods[podID]; ok {
		m.mu.RUnlock()
		return pod, nil
	}
	m.mu.RUnlock()

	var pod MinerPod
	if err := m.db.First(&pod, "id = ?", podID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("POD not found")
		}
		return nil, err
	}

	m.mu.Lock()
	m.pods[pod.ID] = &pod
	m.mu.Unlock()

	return &pod, nil
}

// GetPodByMiner gets a POD by miner ID
func (m *MinerPodManager) GetPodByMiner(minerID string) (*MinerPod, error) {
	m.mu.RLock()
	if pod, ok := m.byMiner[minerID]; ok {
		m.mu.RUnlock()
		return pod, nil
	}
	m.mu.RUnlock()

	var pod MinerPod
	if err := m.db.First(&pod, "miner_id = ?", minerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("POD not found")
		}
		return nil, err
	}

	m.mu.Lock()
	m.pods[pod.ID] = &pod
	m.byMiner[minerID] = &pod
	m.mu.Unlock()

	return &pod, nil
}

// ListPods lists all PODs (for admin)
func (m *MinerPodManager) ListPods(status string) ([]*MinerPod, error) {
	var pods []*MinerPod
	query := m.db.Order("created_at DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Find(&pods).Error; err != nil {
		return nil, err
	}
	return pods, nil
}

// ListPodsByMiner lists PODs for a miner
func (m *MinerPodManager) ListPodsByMiner(minerID string) ([]*MinerPod, error) {
	var pods []*MinerPod
	err := m.db.Where("miner_id = ?", minerID).Order("created_at DESC").Find(&pods).Error
	return pods, err
}

// ==================== POD日志 ====================

// GetPodLogs gets logs for a POD
func (m *MinerPodManager) GetPodLogs(ctx context.Context, podID string, tailLines int64, sinceTime *time.Time) ([]string, error) {
	pod, err := m.GetPod(podID)
	if err != nil {
		return nil, err
	}

	if pod.PodName == "" {
		return nil, errors.New("POD not yet provisioned")
	}

	// Get logs from K8S
	opts := &corev1.PodLogOptions{
		TailLines: &tailLines,
	}
	if sinceTime != nil {
		sinceSeconds := int64(time.Since(*sinceTime).Seconds())
		opts.SinceSeconds = &sinceSeconds
	}

	req := m.k8sClient.CoreV1().Pods(m.namespace).GetLogs(pod.PodName, opts)
	logs, err := req.Do(ctx).Raw()
	if err != nil {
		return nil, fmt.Errorf("failed to get logs: %w", err)
	}

	// Parse logs (split by newline)
	logLines := []string{}
	current := ""
	for _, b := range logs {
		if b == '\n' {
			logLines = append(logLines, current)
			current = ""
		} else {
			current += string(b)
		}
	}
	if current != "" {
		logLines = append(logLines, current)
	}

	return logLines, nil
}

// StreamPodLogs streams logs for a POD
func (m *MinerPodManager) StreamPodLogs(ctx context.Context, podID string, logChan chan<- string) error {
	pod, err := m.GetPod(podID)
	if err != nil {
		return err
	}

	if pod.PodName == "" {
		return errors.New("POD not yet provisioned")
	}

	tailLines := int64(100)
	opts := &corev1.PodLogOptions{
		TailLines: &tailLines,
		Follow:    true,
	}

	req := m.k8sClient.CoreV1().Pods(m.namespace).GetLogs(pod.PodName, opts)
	stream, err := req.Stream(ctx)
	if err != nil {
		return fmt.Errorf("failed to stream logs: %w", err)
	}
	defer stream.Close()

	buf := make([]byte, 4096)
	for {
		n, err := stream.Read(buf)
		if err != nil {
			close(logChan)
			return nil
		}
		if n > 0 {
			logChan <- string(buf[:n])
		}
	}
}

// ==================== 辅助方法 ====================

func (m *MinerPodManager) updatePodStatus(podID string, status PodStatus) {
	m.mu.Lock()
	if pod, ok := m.pods[podID]; ok {
		pod.Status = status
		pod.UpdatedAt = time.Now()
		m.db.Model(pod).Update("status", status)
	}
	m.mu.Unlock()
}

func (m *MinerPodManager) checkPodStatus(ctx context.Context, pod *MinerPod) error {
	if pod.PodName == "" {
		return errors.New("POD name not set")
	}

	k8sPod, err := m.k8sClient.CoreV1().Pods(m.namespace).Get(ctx, pod.PodName, metav1.GetOptions{})
	if err != nil {
		return err
	}

	if k8sPod.Status.Phase != corev1.PodRunning {
		return fmt.Errorf("POD is not running: %s", k8sPod.Status.Phase)
	}

	// Get internal IP
	if k8sPod.Status.PodIP != "" {
		pod.InternalIP = k8sPod.Status.PodIP
	}
	if k8sPod.Spec.NodeName != "" {
		pod.NodeName = k8sPod.Spec.NodeName
	}

	return nil
}

func (m *MinerPodManager) calculateCPUCost(cpuLimit string) int64 {
	// Simple cost calculation: 1 core = 50 cents/hour
	// Parse CPU limit (e.g., "2000m" = 2 cores, "2" = 2 cores)
	// This is a simplified version
	return 50 // 50 cents per hour per core
}

func (m *MinerPodManager) calculateMemoryCost(memoryLimit string) int64 {
	// Simple cost calculation: 1 GB = 20 cents/hour
	return 20 // 20 cents per hour per GB
}

func generatePodID() string {
	return fmt.Sprintf("pod-%d", time.Now().Unix())
}
