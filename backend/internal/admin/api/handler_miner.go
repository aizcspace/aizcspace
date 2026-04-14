// Package api provides HTTP handlers for admin module
package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// MinerListResponse represents miner list response
type MinerListResponse struct {
	Miners []MinerInfo `json:"miners"`
	Total  int64       `json:"total"`
}

// MinerInfo represents miner information for admin
type MinerInfo struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	UserEmail          string    `json:"user_email,omitempty"`
	Name               string    `json:"name"`
	Status             string    `json:"status"`
	Mode               string    `json:"mode"`
	Endpoint           string    `json:"endpoint"`
	IPAddress          string    `json:"ip_address"`
	Region             string    `json:"region"`
	SubscriptionStatus string    `json:"subscription_status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	LastOnline         *time.Time `json:"last_online,omitempty"`

	// Statistics
	TotalTasks    int64   `json:"total_tasks"`
	SuccessTasks  int64   `json:"success_tasks"`
	SuccessRate   float64 `json:"success_rate"`
	TotalEarnings float64 `json:"total_earnings"`

	// Hardware
	CPUCores  int    `json:"cpu_cores"`
	MemoryGB  int    `json:"memory_gb"`
	StorageGB int    `json:"storage_gb"`
	GPUCount  int    `json:"gpu_count"`

	// Pod status (for K8S mode)
	PodStatus *MinerPodStatus `json:"pod_status,omitempty"`
}

// MinerPodStatus represents K8S pod status
type MinerPodStatus struct {
	PodName       string `json:"pod_name"`
	Namespace     string `json:"namespace"`
	Phase         string `json:"phase"`
	Ready         string `json:"ready"`
	Restarts      int32  `json:"restarts"`
	ContainerID   string `json:"container_id,omitempty"`
	NodeName      string `json:"node_name,omitempty"`
	ContainerIP   string `json:"container_ip,omitempty"`
	HostIP        string `json:"host_ip,omitempty"`
	StartTime     *time.Time `json:"start_time,omitempty"`
}

// MinerAccountInfo represents miner account information
type MinerAccountInfo struct {
	ID            string    `json:"id"`
	MinerID       string    `json:"miner_id"`
	Provider      string    `json:"provider"`
	AccountType   string    `json:"account_type"`
	Status        string    `json:"status"`
	IsVerified    bool      `json:"is_verified"`
	FailedTests   int       `json:"failed_tests"`
	MaxConcurrency int      `json:"max_concurrency"`
	BasePrice     float64   `json:"base_price"`
	APIEndpoint   string    `json:"api_endpoint"`
	CreatedAt     time.Time `json:"created_at"`
	LastTestAt    *time.Time `json:"last_test_at,omitempty"`
}

// MinerAPIKeyInfo represents API key information
type MinerAPIKeyInfo struct {
	ID          string    `json:"id"`
	MinerID     string    `json:"miner_id"`
	AccountID   string    `json:"account_id,omitempty"`
	Provider    string    `json:"provider"`
	KeyPrefix   string    `json:"key_prefix"`
	Status      string    `json:"status"`
	RateLimit   int       `json:"rate_limit"`
	DailyQuota  int64     `json:"daily_quota"`
	UsedToday   int64     `json:"used_today"`
	TotalUsed   int64     `json:"total_used"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
}

// MinerFilter represents filter for miner list
type MinerFilter struct {
	Status   string `form:"status"`
	Mode     string `form:"mode"`
	Region   string `form:"region"`
	UserID   string `form:"user_id"`
	Search   string `form:"search"`
}

// ListMiners returns list of all miners
func (h *Handler) ListMiners(c *gin.Context) {
	var filter MinerFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	offset, limit := parsePagination(c)

	// Build query
	query := h.db.Table("miners")
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Mode != "" {
		query = query.Where("mode = ?", filter.Mode)
	}
	if filter.Region != "" {
		query = query.Where("region = ?", filter.Region)
	}
	if filter.UserID != "" {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Search != "" {
		query = query.Where("name ILIKE ? OR id ILIKE ?", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		slog.Error("failed to count miners", "error", err)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get miners"})
		return
	}

	var miners []MinerInfo
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&miners).Error; err != nil {
		slog.Error("failed to get miners", "error", err)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get miners"})
		return
	}

	// Get pod status for K8S miners
	for i := range miners {
		if miners[i].Mode == "k8s" {
			if status, err := h.getMinerPodStatus(c.Request.Context(), miners[i].ID); err == nil {
				miners[i].PodStatus = status
			}
		}
	}

	c.JSON(http.StatusOK, Response{Data: MinerListResponse{
		Miners: miners,
		Total:  total,
	}})
}

// GetMiner returns miner details
func (h *Handler) GetMiner(c *gin.Context) {
	minerID := c.Param("id")

	var miner MinerInfo
	if err := h.db.Table("miners").Where("id = ?", minerID).First(&miner).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Error: "miner not found"})
		return
	}

	// Get pod status for K8S miners
	if miner.Mode == "k8s" {
		if status, err := h.getMinerPodStatus(c.Request.Context(), miner.ID); err == nil {
			miner.PodStatus = status
		}
	}

	c.JSON(http.StatusOK, Response{Data: miner})
}

// UpdateMinerStatus updates miner status
func (h *Handler) UpdateMinerStatus(c *gin.Context) {
	minerID := c.Param("id")

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	if err := h.db.Table("miners").Where("id = ?", minerID).Update("status", req.Status).Error; err != nil {
		slog.Error("failed to update miner status", "error", err, "miner_id", minerID)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to update status"})
		return
	}

	// Log admin operation
	h.auditService.LogActionSuccess(c.Request.Context(),
		getAdminID(c),
		"update_miner_status",
		"miner",
		minerID,
		map[string]interface{}{"new_status": req.Status},
		getAdminIP(c),
		getUserAgent(c),
	)

	c.JSON(http.StatusOK, Response{Message: "miner status updated"})
}

// ListMinerAccounts returns accounts for a miner
func (h *Handler) ListMinerAccounts(c *gin.Context) {
	minerID := c.Param("id")

	var accounts []MinerAccountInfo
	if err := h.db.Table("miner_accounts").
		Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Find(&accounts).Error; err != nil {
		slog.Error("failed to get miner accounts", "error", err, "miner_id", minerID)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get accounts"})
		return
	}

	c.JSON(http.StatusOK, Response{Data: accounts})
}

// GetMinerAccount returns account details
func (h *Handler) GetMinerAccount(c *gin.Context) {
	accountID := c.Param("id")

	var account MinerAccountInfo
	if err := h.db.Table("miner_accounts").Where("id = ?", accountID).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Error: "account not found"})
		return
	}

	c.JSON(http.StatusOK, Response{Data: account})
}

// UpdateMinerAccount updates miner account
func (h *Handler) UpdateMinerAccount(c *gin.Context) {
	accountID := c.Param("id")

	var req struct {
		Status         string  `json:"status,omitempty"`
		MaxConcurrency int     `json:"max_concurrency,omitempty"`
		BasePrice      float64 `json:"base_price,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.MaxConcurrency > 0 {
		updates["max_concurrency"] = req.MaxConcurrency
	}
	if req.BasePrice > 0 {
		updates["base_price"] = req.BasePrice
	}
	updates["updated_at"] = time.Now()

	if err := h.db.Table("miner_accounts").Where("id = ?", accountID).Updates(updates).Error; err != nil {
		slog.Error("failed to update miner account", "error", err, "account_id", accountID)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to update account"})
		return
	}

	c.JSON(http.StatusOK, Response{Message: "account updated"})
}

// TestMinerAccount tests a miner account
func (h *Handler) TestMinerAccount(c *gin.Context) {
	accountID := c.Param("id")

	// Get account info
	var account MinerAccountInfo
	if err := h.db.Table("miner_accounts").Where("id = ?", accountID).First(&account).Error; err != nil {
		c.JSON(http.StatusNotFound, Response{Error: "account not found"})
		return
	}

	// Perform a basic connectivity test based on provider and API endpoint
	testResult := h.testMinerAccountConnectivity(c.Request.Context(), account)

	// Update last test time and failed tests count
	updates := map[string]interface{}{
		"last_test_at": time.Now(),
	}
	if testResult["status"] == "failed" {
		updates["failed_tests"] = account.FailedTests + 1
	} else {
		updates["failed_tests"] = 0
	}
	if err := h.db.Table("miner_accounts").Where("id = ?", accountID).Updates(updates).Error; err != nil {
		slog.Error("failed to update miner account test status", "error", err, "account_id", accountID)
	}

	c.JSON(http.StatusOK, Response{Data: testResult})
}

// ListMinerAPIKeys returns API keys for a miner
func (h *Handler) ListMinerAPIKeys(c *gin.Context) {
	minerID := c.Param("id")

	// Get API keys from database
	var apiKeys []MinerAPIKeyInfo
	if err := h.db.Table("miner_api_keys").
		Where("miner_id = ?", minerID).
		Order("created_at DESC").
		Find(&apiKeys).Error; err != nil {
		// Try to get from miner_accounts as fallback
		var accounts []struct {
			ID          string    `json:"id"`
			Provider    string    `json:"provider"`
			APIEndpoint string    `json:"api_endpoint"`
			CreatedAt   time.Time `json:"created_at"`
		}
		if err2 := h.db.Table("miner_accounts").
			Where("miner_id = ?", minerID).
			Find(&accounts).Error; err2 != nil {
			c.JSON(http.StatusOK, Response{Data: []MinerAPIKeyInfo{}})
			return
		}

		// Convert accounts to API key format
		for _, acc := range accounts {
			apiKeys = append(apiKeys, MinerAPIKeyInfo{
				ID:        acc.ID,
				MinerID:   minerID,
				AccountID: acc.ID,
				Provider:  acc.Provider,
				KeyPrefix: "sk-..." + acc.ID[:8],
				Status:    "active",
				CreatedAt: acc.CreatedAt,
			})
		}
	}

	c.JSON(http.StatusOK, Response{Data: apiKeys})
}

// CreateMinerAPIKey creates a new API key for a miner
func (h *Handler) CreateMinerAPIKey(c *gin.Context) {
	minerID := c.Param("id")

	var req struct {
		Provider   string `json:"provider" binding:"required"`
		RateLimit  int    `json:"rate_limit"`
		DailyQuota int64  `json:"daily_quota"`
		ExpiresIn  int    `json:"expires_in_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	// Generate API key
	apiKeyID := fmt.Sprintf("mak_%d", time.Now().UnixNano())
	keyPrefix := "sk-" + minerID[:8]

	expiresAt := time.Now().AddDate(0, 0, req.ExpiresIn)
	apiKey := MinerAPIKeyInfo{
		ID:         apiKeyID,
		MinerID:    minerID,
		Provider:   req.Provider,
		KeyPrefix:  keyPrefix,
		Status:     "active",
		RateLimit:  req.RateLimit,
		DailyQuota: req.DailyQuota,
		CreatedAt:  time.Now(),
		ExpiresAt:  &expiresAt,
	}

	// Store in database
	if err := h.db.Table("miner_api_keys").Create(&apiKey).Error; err != nil {
		slog.Error("failed to create miner API key", "error", err, "miner_id", minerID)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to create API key"})
		return
	}

	// Log admin operation
	h.auditService.LogActionSuccess(c.Request.Context(),
		getAdminID(c),
		"create_miner_api_key",
		"miner",
		minerID,
		map[string]interface{}{"provider": req.Provider},
		getAdminIP(c),
		getUserAgent(c),
	)

	c.JSON(http.StatusCreated, Response{Data: apiKey})
}

// RevokeMinerAPIKey revokes an API key
func (h *Handler) RevokeMinerAPIKey(c *gin.Context) {
	keyID := c.Param("id")

	if err := h.db.Table("miner_api_keys").Where("id = ?", keyID).Update("status", "revoked").Error; err != nil {
		slog.Error("failed to revoke miner API key", "error", err, "key_id", keyID)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to revoke API key"})
		return
	}

	// Log admin operation
	h.auditService.LogActionSuccess(c.Request.Context(),
		getAdminID(c),
		"revoke_miner_api_key",
		"miner_api_key",
		keyID,
		map[string]interface{}{"status": "revoked"},
		getAdminIP(c),
		getUserAgent(c),
	)

	c.JSON(http.StatusOK, Response{Message: "API key revoked"})
}

// GetMinerPodLogs returns logs for a miner's pod
func (h *Handler) GetMinerPodLogs(c *gin.Context) {
	minerID := c.Param("id")

	// Get K8S client
	config, err := rest.InClusterConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get k8s config"})
		return
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to create k8s client"})
		return
	}

	// Find pod for miner
	pods, err := clientset.CoreV1().Pods("gaas-miners").List(c.Request.Context(), metav1.ListOptions{
		LabelSelector: fmt.Sprintf("miner-id=%s", minerID),
	})
	if err != nil {
		slog.Error("failed to list pods", "error", err)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get pod logs"})
		return
	}

	if len(pods.Items) == 0 {
		c.JSON(http.StatusNotFound, Response{Error: "no pod found for miner"})
		return
	}

	// Get logs from first pod
	podName := pods.Items[0].Name
	req := clientset.CoreV1().Pods("gaas-miners").GetLogs(podName, &corev1.PodLogOptions{
		TailLines: func() *int64 { i := int64(100); return &i }(),
	})

	logs, err := req.Do(c.Request.Context()).Raw()
	if err != nil {
		slog.Error("failed to get pod logs", "error", err)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get pod logs"})
		return
	}

	c.JSON(http.StatusOK, Response{Data: map[string]interface{}{
		"miner_id": minerID,
		"pod_name": podName,
		"logs":     string(logs),
	}})
}

// RestartMinerPod restarts a miner's pod
func (h *Handler) RestartMinerPod(c *gin.Context) {
	minerID := c.Param("id")

	// Get K8S client
	config, err := rest.InClusterConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get k8s config"})
		return
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to create k8s client"})
		return
	}

	// Find and delete pod for miner (it will be recreated)
	pods, err := clientset.CoreV1().Pods("gaas-miners").List(c.Request.Context(), metav1.ListOptions{
		LabelSelector: fmt.Sprintf("miner-id=%s", minerID),
	})
	if err != nil {
		slog.Error("failed to list pods", "error", err)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to restart pod"})
		return
	}

	if len(pods.Items) == 0 {
		c.JSON(http.StatusNotFound, Response{Error: "no pod found for miner"})
		return
	}

	// Delete pod to force recreation
	for _, pod := range pods.Items {
		if err := clientset.CoreV1().Pods("gaas-miners").Delete(c.Request.Context(), pod.Name, metav1.DeleteOptions{}); err != nil {
			slog.Error("failed to delete pod", "error", err, "pod", pod.Name)
		}
	}

	// Log admin operation
	h.auditService.LogActionSuccess(c.Request.Context(),
		getAdminID(c),
		"restart_miner_pod",
		"miner",
		minerID,
		map[string]interface{}{"pod_count": len(pods.Items)},
		getAdminIP(c),
		getUserAgent(c),
	)

	c.JSON(http.StatusOK, Response{Message: "pod restart initiated"})
}

// ScaleMinerPod scales a miner's pod
func (h *Handler) ScaleMinerPod(c *gin.Context) {
	minerID := c.Param("id")

	var req struct {
		Replicas int32 `json:"replicas" binding:"required,min=1,max=10"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Error: err.Error()})
		return
	}

	// Get K8S client
	config, err := rest.InClusterConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to get k8s config"})
		return
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to create k8s client"})
		return
	}

	// Scale deployment
	deploymentName := fmt.Sprintf("miner-%s", minerID)
	scale, err := clientset.AppsV1().Deployments("gaas-miners").GetScale(c.Request.Context(), deploymentName, metav1.GetOptions{})
	if err != nil {
		slog.Error("failed to get deployment scale", "error", err)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to scale pod"})
		return
	}

	scale.Spec.Replicas = req.Replicas
	_, err = clientset.AppsV1().Deployments("gaas-miners").UpdateScale(c.Request.Context(), deploymentName, scale, metav1.UpdateOptions{})
	if err != nil {
		slog.Error("failed to update deployment scale", "error", err)
		c.JSON(http.StatusInternalServerError, Response{Error: "failed to scale pod"})
		return
	}

	// Log admin operation
	h.auditService.LogActionSuccess(c.Request.Context(),
		getAdminID(c),
		"scale_miner_pod",
		"miner",
		minerID,
		map[string]interface{}{"replicas": req.Replicas},
		getAdminIP(c),
		getUserAgent(c),
	)

	c.JSON(http.StatusOK, Response{Message: fmt.Sprintf("pod scaled to %d replicas", req.Replicas)})
}

// GetMinerStats returns miner statistics
func (h *Handler) GetMinerStats(c *gin.Context) {
	// Get overall statistics
	var stats struct {
		TotalMiners        int64   `json:"total_miners"`
		OnlineMiners       int64   `json:"online_miners"`
		ActiveMiners       int64   `json:"active_miners"`
		SuspendedMiners    int64   `json:"suspended_miners"`
		TotalTasks         int64   `json:"total_tasks"`
		TotalEarnings      float64 `json:"total_earnings"`
		AverageSuccessRate float64 `json:"average_success_rate"`
	}

	if err := h.db.Table("miners").Count(&stats.TotalMiners).Error; err != nil {
		slog.Error("failed to count total miners", "error", err)
	}

	if err := h.db.Table("miners").Where("status = ?", "online").Count(&stats.OnlineMiners).Error; err != nil {
		slog.Error("failed to count online miners", "error", err)
	}

	if err := h.db.Table("miners").Where("status = ?", "active").Count(&stats.ActiveMiners).Error; err != nil {
		slog.Error("failed to count active miners", "error", err)
	}

	if err := h.db.Table("miners").Where("status = ?", "suspended").Count(&stats.SuspendedMiners).Error; err != nil {
		slog.Error("failed to count suspended miners", "error", err)
	}

	h.db.Table("miners").Select("COALESCE(SUM(total_tasks), 0)").Scan(&stats.TotalTasks)
	h.db.Table("miners").Select("COALESCE(SUM(total_earnings), 0)").Scan(&stats.TotalEarnings)
	h.db.Table("miners").Select("COALESCE(AVG(success_rate), 0)").Scan(&stats.AverageSuccessRate)

	c.JSON(http.StatusOK, Response{Data: stats})
}

// testMinerAccountConnectivity performs a basic connectivity test for a miner account
func (h *Handler) testMinerAccountConnectivity(ctx context.Context, account MinerAccountInfo) map[string]interface{} {
	result := map[string]interface{}{
		"account_id": account.ID,
		"provider":   account.Provider,
		"timestamp":  time.Now(),
	}

	if account.APIEndpoint == "" {
		result["status"] = "failed"
		result["message"] = "API endpoint not configured"
		return result
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, account.APIEndpoint, nil)
	if err != nil {
		result["status"] = "failed"
		result["message"] = fmt.Sprintf("Failed to create request: %v", err)
		return result
	}

	resp, err := client.Do(req)
	if err != nil {
		result["status"] = "failed"
		result["message"] = fmt.Sprintf("Connection failed: %v", err)
		return result
	}
	defer resp.Body.Close()

	result["status"] = "success"
	result["http_status"] = resp.StatusCode
	result["message"] = "Account test completed successfully"
	return result
}

// getMinerPodStatus gets pod status for a miner
func (h *Handler) getMinerPodStatus(ctx context.Context, minerID string) (*MinerPodStatus, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	pods, err := clientset.CoreV1().Pods("gaas-miners").List(ctx, metav1.ListOptions{
		LabelSelector: fmt.Sprintf("miner-id=%s", minerID),
	})
	if err != nil {
		return nil, err
	}

	if len(pods.Items) == 0 {
		return nil, fmt.Errorf("no pod found")
	}

	pod := pods.Items[0]
	status := &MinerPodStatus{
		PodName:   pod.Name,
		Namespace: pod.Namespace,
		Phase:     string(pod.Status.Phase),
		NodeName:  pod.Spec.NodeName,
	}

	if pod.Status.ContainerStatuses != nil && len(pod.Status.ContainerStatuses) > 0 {
		container := pod.Status.ContainerStatuses[0]
		status.Ready = fmt.Sprintf("%t", container.Ready)
		status.Restarts = container.RestartCount
		if container.ContainerID != "" {
			status.ContainerID = container.ContainerID
		}
	}

	if pod.Status.PodIP != "" {
		status.ContainerIP = pod.Status.PodIP
	}
	if pod.Status.HostIP != "" {
		status.HostIP = pod.Status.HostIP
	}
	if pod.Status.StartTime != nil {
		status.StartTime = &pod.Status.StartTime.Time
	}

	return status, nil
}
