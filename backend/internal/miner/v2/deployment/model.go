// Package deployment provides model deployment management
package deployment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ModelDeployment represents an AI model deployment
type ModelDeployment struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	MinerID     string    `json:"miner_id" gorm:"index;not null"`
	VMID        string    `json:"vm_id" gorm:"index"` // Associated VM

	// Model information
	ModelName   string    `json:"model_name" gorm:"not null"`
	ModelType   string    `json:"model_type" gorm:"not null"` // llm, embedding, image, audio
	ModelVersion string   `json:"model_version"`
	Image       string    `json:"image" gorm:"not null"` // Docker image

	// Resource requirements
	Resources   ResourceRequirements `json:"resources" gorm:"type:jsonb"`

	// Deployment configuration
	Replicas    int32     `json:"replicas" gorm:"default:1"`
	Port        int32     `json:"port" gorm:"default:8080"`

	// Health check configuration
	HealthCheck ModelHealthCheckConfig `json:"health_check" gorm:"type:jsonb"`

	// Environment variables
	Environment map[string]string `json:"environment" gorm:"type:jsonb"`

	// Status
	Status      string    `json:"status" gorm:"index;default:'pending'"` // pending, deploying, running, failed, stopped

	// Endpoint information
	Endpoint    string    `json:"endpoint"`
	InternalIP  string    `json:"internal_ip"`

	// Statistics
	TotalRequests   int64   `json:"total_requests" gorm:"default:0"`
	SuccessRequests int64   `json:"success_requests" gorm:"default:0"`
	FailedRequests  int64   `json:"failed_requests" gorm:"default:0"`
	AvgLatency      float64 `json:"avg_latency" gorm:"default:0"` // ms

	// Timestamps
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeployedAt  *time.Time `json:"deployed_at,omitempty"`
	StoppedAt   *time.Time `json:"stopped_at,omitempty"`
}

// ResourceRequirements represents resource requirements for a model
type ResourceRequirements struct {
	CPU     string `json:"cpu"`     // "2" or "2000m"
	Memory  string `json:"memory"`  // "4Gi"
	GPU     int    `json:"gpu"`     // GPU count
	GPUType string `json:"gpu_type"` // "nvidia-tesla-t4"
	Storage string `json:"storage"` // "50Gi"
}

// ModelHealthCheckConfig represents health check configuration for model deployments
type ModelHealthCheckConfig struct {
	Path                string `json:"path"`                 // /health
	Port                int32  `json:"port"`                 // 8080
	InitialDelaySeconds int32  `json:"initial_delay_seconds"` // 30
	PeriodSeconds       int32  `json:"period_seconds"`       // 10
	TimeoutSeconds      int32  `json:"timeout_seconds"`      // 5
	FailureThreshold    int32  `json:"failure_threshold"`    // 3
}

// ModelStatus represents model deployment status
type ModelStatus string

const (
	ModelStatusPending   ModelStatus = "pending"
	ModelStatusDeploying ModelStatus = "deploying"
	ModelStatusRunning   ModelStatus = "running"
	ModelStatusFailed    ModelStatus = "failed"
	ModelStatusStopped   ModelStatus = "stopped"
	ModelStatusScaling   ModelStatus = "scaling"
)

// CreateModelDeploymentInput represents input for creating a model deployment
type CreateModelDeploymentInput struct {
	MinerID      string
	VMID         string
	ModelName    string
	ModelType    string
	ModelVersion string
	Image        string
	Resources    ResourceRequirements
	Replicas     int32
	Port         int32
	HealthCheck  *ModelHealthCheckConfig
	Environment  map[string]string
}

// ModelManager manages model deployments
type ModelManager struct {
	db        *gorm.DB
	logger    interface{} // slog.Logger
	k8sClient K8SClient
}

// NewModelManager creates a new model manager
func NewModelManager(db *gorm.DB, k8sClient K8SClient) *ModelManager {
	return &ModelManager{
		db:        db,
		k8sClient: k8sClient,
	}
}

// CreateDeployment creates a new model deployment
func (m *ModelManager) CreateDeployment(ctx context.Context, input *CreateModelDeploymentInput) (*ModelDeployment, error) {
	// Validate input
	if input.MinerID == "" || input.ModelName == "" || input.Image == "" {
		return nil, errors.New("miner_id, model_name, and image are required")
	}

	// Set defaults
	if input.Replicas == 0 {
		input.Replicas = 1
	}
	if input.Port == 0 {
		input.Port = 8080
	}

	healthCheck := ModelHealthCheckConfig{
		Path:                "/health",
		Port:                input.Port,
		InitialDelaySeconds: 30,
		PeriodSeconds:       10,
		TimeoutSeconds:      5,
		FailureThreshold:    3,
	}
	if input.HealthCheck != nil {
		healthCheck = *input.HealthCheck
	}

	deployment := &ModelDeployment{
		ID:           generateModelID(),
		MinerID:      input.MinerID,
		VMID:         input.VMID,
		ModelName:    input.ModelName,
		ModelType:    input.ModelType,
		ModelVersion: input.ModelVersion,
		Image:        input.Image,
		Resources:    input.Resources,
		Replicas:     input.Replicas,
		Port:         input.Port,
		HealthCheck:  healthCheck,
		Environment:  input.Environment,
		Status:       string(ModelStatusPending),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Save to database
	if err := m.db.Create(deployment).Error; err != nil {
		return nil, fmt.Errorf("failed to create deployment record: %w", err)
	}

	// Start deployment
	go m.deployModel(deployment)

	return deployment, nil
}

// deployModel performs the actual deployment
func (m *ModelManager) deployModel(deployment *ModelDeployment) {
	ctx := context.Background()

	// Update status to deploying
	m.updateStatus(deployment.ID, ModelStatusDeploying)

	// Create K8S deployment
	vm := &VirtualMachine{
		ID:              deployment.ID,
		MinerID:         deployment.MinerID,
		Name:            deployment.ModelName,
		Mode:            VMModeK8S,
		Status:          VMRunning,
		CPU:             parseCPU(deployment.Resources.CPU),
		MemoryGB:        parseMemory(deployment.Resources.Memory),
		GPU:             deployment.Resources.GPU,
		GPUType:         deployment.Resources.GPUType,
		CurrentReplicas: deployment.Replicas,
	}

	if err := m.k8sClient.CreateDeployment(ctx, vm); err != nil {
		m.updateStatus(deployment.ID, ModelStatusFailed)
		return
	}

	// Wait for deployment to be ready
	time.Sleep(10 * time.Second)

	// Check health
	status, err := m.k8sClient.GetPodStatus(ctx, deployment.ID)
	if err != nil || status != "Running" {
		m.updateStatus(deployment.ID, ModelStatusFailed)
		return
	}

	// Update endpoint
	endpoint := fmt.Sprintf("http://%s-service:80", deployment.ID)
	deployment.Endpoint = endpoint
	deployment.InternalIP = fmt.Sprintf("10.0.0.%d", time.Now().Unix()%250+1)

	now := time.Now()
	deployment.DeployedAt = &now
	m.updateStatus(deployment.ID, ModelStatusRunning)

	// Update database
	m.db.Model(deployment).Updates(map[string]interface{}{
		"endpoint":   endpoint,
		"internal_ip": deployment.InternalIP,
		"deployed_at": now,
	})
}

// GetDeployment returns a model deployment by ID
func (m *ModelManager) GetDeployment(deploymentID string) (*ModelDeployment, error) {
	var deployment ModelDeployment
	if err := m.db.Where("id = ?", deploymentID).First(&deployment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("deployment not found")
		}
		return nil, err
	}
	return &deployment, nil
}

// ListDeployments returns all deployments for a miner
func (m *ModelManager) ListDeployments(minerID string) ([]ModelDeployment, error) {
	var deployments []ModelDeployment
	err := m.db.Where("miner_id = ?", minerID).Order("created_at DESC").Find(&deployments).Error
	if err != nil {
		return nil, err
	}
	return deployments, nil
}

// ListDeploymentsByModel returns all deployments for a specific model
func (m *ModelManager) ListDeploymentsByModel(modelName string) ([]ModelDeployment, error) {
	var deployments []ModelDeployment
	err := m.db.Where("model_name = ? AND status = ?", modelName, string(ModelStatusRunning)).Find(&deployments).Error
	if err != nil {
		return nil, err
	}
	return deployments, nil
}

// ScaleDeployment scales a deployment to the specified number of replicas
func (m *ModelManager) ScaleDeployment(ctx context.Context, deploymentID string, replicas int32) error {
	deployment, err := m.GetDeployment(deploymentID)
	if err != nil {
		return err
	}

	if deployment.Status != string(ModelStatusRunning) {
		return errors.New("deployment is not running")
	}

	m.updateStatus(deploymentID, ModelStatusScaling)

	if err := m.k8sClient.ScaleDeployment(ctx, deploymentID, replicas); err != nil {
		m.updateStatus(deploymentID, ModelStatus(deployment.Status))
		return fmt.Errorf("failed to scale deployment: %w", err)
	}

	deployment.Replicas = replicas
	deployment.UpdatedAt = time.Now()
	m.updateStatus(deploymentID, ModelStatusRunning)

	return m.db.Model(deployment).Update("replicas", replicas).Error
}

// StopDeployment stops a running deployment
func (m *ModelManager) StopDeployment(ctx context.Context, deploymentID string) error {
	deployment, err := m.GetDeployment(deploymentID)
	if err != nil {
		return err
	}

	if deployment.Status != string(ModelStatusRunning) {
		return errors.New("deployment is not running")
	}

	// Scale to 0
	if err := m.k8sClient.ScaleDeployment(ctx, deploymentID, 0); err != nil {
		return fmt.Errorf("failed to stop deployment: %w", err)
	}

	now := time.Now()
	deployment.StoppedAt = &now
	m.updateStatus(deploymentID, ModelStatusStopped)

	return m.db.Model(deployment).Updates(map[string]interface{}{
		"stopped_at": now,
	}).Error
}

// DeleteDeployment deletes a deployment
func (m *ModelManager) DeleteDeployment(ctx context.Context, deploymentID string) error {
	deployment, err := m.GetDeployment(deploymentID)
	if err != nil {
		return err
	}

	// Delete from K8S
	if err := m.k8sClient.DeleteDeployment(ctx, deploymentID); err != nil {
		// Log but continue
		fmt.Printf("Warning: failed to delete K8S deployment: %v\n", err)
	}

	// Delete from database
	return m.db.Delete(deployment).Error
}

// UpdateDeploymentStats updates deployment statistics
func (m *ModelManager) UpdateDeploymentStats(deploymentID string, success bool, latency float64) error {
	updates := map[string]interface{}{
		"total_requests": gorm.Expr("total_requests + 1"),
	}

	if success {
		updates["success_requests"] = gorm.Expr("success_requests + 1")
	} else {
		updates["failed_requests"] = gorm.Expr("failed_requests + 1")
	}

	// Update average latency
	updates["avg_latency"] = gorm.Expr("(avg_latency * total_requests + ?) / (total_requests + 1)", latency)

	return m.db.Model(&ModelDeployment{}).Where("id = ?", deploymentID).Updates(updates).Error
}

// updateStatus updates the status of a deployment
func (m *ModelManager) updateStatus(deploymentID string, status ModelStatus) {
	m.db.Model(&ModelDeployment{}).Where("id = ?", deploymentID).Updates(map[string]interface{}{
		"status":     string(status),
		"updated_at": time.Now(),
	})
}

// parseCPU parses CPU string to int (e.g., "2000m" -> 2)
func parseCPU(cpu string) int {
	if len(cpu) > 1 && cpu[len(cpu)-1] == 'm' {
		var m int
		fmt.Sscanf(cpu, "%dm", &m)
		return m / 1000
	}
	var cores int
	fmt.Sscanf(cpu, "%d", &cores)
	return cores
}

// parseMemory parses memory string to int (e.g., "4Gi" -> 4)
func parseMemory(mem string) int {
	if len(mem) > 2 && mem[len(mem)-2:] == "Gi" {
		var gb int
		fmt.Sscanf(mem, "%dGi", &gb)
		return gb
	}
	if len(mem) > 2 && mem[len(mem)-2:] == "Mi" {
		var mb int
		fmt.Sscanf(mem, "%dMi", &mb)
		return mb / 1024
	}
	return 4 // default
}

// generateModelID generates a unique model deployment ID
func generateModelID() string {
	return fmt.Sprintf("model-%d-%s", time.Now().Unix(), randomHex(8))
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
