// Package types provides type definitions for AIZC module
package types

import (
	"context"
	"errors"
	"time"

	corev1 "k8s.io/api/core/v1"
)

// Common errors
var (
	ErrPodNotFound        = errors.New("pod not found")
	ErrPodAlreadyExists   = errors.New("pod already exists")
	ErrPodNotRunning      = errors.New("pod is not running")
	ErrClientNotConnected = errors.New("client not connected")
	ErrTaskTimeout        = errors.New("task execution timeout")
	ErrInvalidTaskType    = errors.New("invalid task type")
	ErrNoAvailablePod     = errors.New("no available pod")
	ErrFeedbackNotFound   = errors.New("feedback not found")
	ErrStrategyNotFound   = errors.New("strategy not found")
	ErrInvalidConfig      = errors.New("invalid configuration")
)

// TaskType represents the type of AIZC task
type TaskType string

const (
	TaskTypeInference  TaskType = "inference"
	TaskTypeTraining   TaskType = "training"
	TaskTypeAgent      TaskType = "agent"
	TaskTypeKnowledge  TaskType = "knowledge"
	TaskTypeCLI        TaskType = "cli"
)

// CLIType represents the type of CLI tool
type CLIType string

const (
	CLIClaude    CLIType = "claude"
	CLIGemini    CLIType = "gemini"
	CLIOpenAI    CLIType = "openai"
	CLIOpenCoder CLIType = "opencoder"
	CLIKimi      CLIType = "kimi"
)

// FeedbackType represents the type of feedback
type FeedbackType string

const (
	FeedbackToolUsed      FeedbackType = "tool_used"
	FeedbackToolSkipped   FeedbackType = "tool_skipped"
	FeedbackExecSuccess   FeedbackType = "execution_success"
	FeedbackExecFailure   FeedbackType = "execution_failure"
	FeedbackUserSatisfied FeedbackType = "user_satisfaction"
	FeedbackPerformance   FeedbackType = "performance_metric"
)

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusRunning    JobStatus = "running"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
	JobStatusCancelled  JobStatus = "cancelled"
)

// PodPhase represents the phase of a pod
type PodPhase string

const (
	PodPhasePending   PodPhase = "Pending"
	PodPhaseRunning   PodPhase = "Running"
	PodPhaseSucceeded PodPhase = "Succeeded"
	PodPhaseFailed    PodPhase = "Failed"
	PodPhaseUnknown   PodPhase = "Unknown"
)

// TaskRequest represents a task request to AIZC
type TaskRequest struct {
	ID               string                 `json:"id"`
	Type             TaskType               `json:"type"`
	UserID           string                 `json:"user_id"`
	WorkspaceID      string                 `json:"workspace_id"`
	Description      string                 `json:"description"`
	Context          map[string]interface{} `json:"context,omitempty"`
	Preferences      map[string]interface{} `json:"preferences,omitempty"`
	CLIType          CLIType                `json:"cli_type,omitempty"`
	Strategy         string                 `json:"strategy,omitempty"`           // e.g. auto|parallel|pipeline|competitive|smart
	ModelPreference  string                 `json:"model_preference,omitempty"`   // preferred AI model
	WorkbenchType    string                 `json:"workbench_type,omitempty"`     // dev|quant|video|ecommerce|marketing
	Timeout          time.Duration          `json:"timeout,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
}

// TaskResponse represents a task response from AIZC
type TaskResponse struct {
	TaskID     string                 `json:"task_id"`
	Result     string                 `json:"result"`
	ToolUsed   string                 `json:"tool_used"`
	Confidence float64                `json:"confidence"`
	ModelUsed  string                 `json:"model_used,omitempty"`
	Feedback   map[string]interface{} `json:"feedback,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Duration   time.Duration          `json:"duration"`
	CreatedAt  time.Time              `json:"created_at"`
}

// AIZCTaskRequest represents the request format sent to AIZC Pod
type AIZCTaskRequest struct {
	TaskType        string                 `json:"task_type"`
	Description     string                 `json:"description"`
	Context         map[string]interface{} `json:"context,omitempty"`
	Preferences     map[string]interface{} `json:"preferences,omitempty"`
	Strategy        string                 `json:"strategy,omitempty"`
	ModelPreference string                 `json:"model_preference,omitempty"`
	WorkbenchType   string                 `json:"workbench_type,omitempty"`
	UserID          string                 `json:"user_id"`
	WorkspaceID     string                 `json:"workspace_id"`
}

// AIZCTaskResponse represents the response format from AIZC Pod
type AIZCTaskResponse struct {
	Result     string                 `json:"result"`
	ToolUsed   string                 `json:"tool_used"`
	Confidence float64                `json:"confidence"`
	Feedback   map[string]interface{} `json:"feedback,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// PodStatus represents the status of an AIZC pod
type PodStatus struct {
	Name        string       `json:"name"`
	Phase       PodPhase     `json:"phase"`
	Ready       bool         `json:"ready"`
	IP          string       `json:"ip"`
	PodIP       string       `json:"pod_ip"`
	Restarts    int32        `json:"restarts"`
	StartTime   *time.Time   `json:"start_time,omitempty"`
	Conditions  []PodCondition `json:"conditions,omitempty"`
	Resources   PodResources `json:"resources"`
	GPUConfig   GPUConfig    `json:"gpu_config,omitempty"`  // GPU 配置信息
}

// PodCondition represents a condition of a pod
type PodCondition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	LastTransitionTime time.Time `json:"last_transition_time"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
}

// PodResources represents resource usage of a pod
type PodResources struct {
	CPUUsage      float64   `json:"cpu_usage"`
	MemoryUsage   float64   `json:"memory_usage"`
	CPULimit      float64   `json:"cpu_limit"`
	MemoryLimit   float64   `json:"memory_limit"`
	GPUUsage      float64   `json:"gpu_usage,omitempty"`       // GPU 使用率
	GPUMemoryUsage float64  `json:"gpu_memory_usage,omitempty"` // GPU 显存使用 (MB)
	GPUType       GPUType   `json:"gpu_type,omitempty"`         // GPU 类型
	GPUCount      int       `json:"gpu_count,omitempty"`        // GPU 数量
}

// PodSpec represents the specification for creating a pod
type PodSpec struct {
	UserID      string               `json:"user_id"`
	WorkspaceID string               `json:"workspace_id"`
	Namespace   string               `json:"namespace"`
	Image       string               `json:"image"`
	Resources   ResourceRequirements `json:"resources"`
	Env         map[string]string    `json:"env,omitempty"`
	Labels      map[string]string    `json:"labels,omitempty"`
	GPUConfig   GPUConfig            `json:"gpu_config,omitempty"` // GPU 配置
}

// GPUType represents the type of GPU
type GPUType string

const (
	GPUTypeNone   GPUType = ""       // 无 GPU
	GPUType3090   GPUType = "3090"   // RTX 3090 (24GB)
	GPUType4090   GPUType = "4090"   // RTX 4090 (24GB)
	GPUType5090   GPUType = "5090"   // RTX 5090 (32GB)
	GPUTypeA100   GPUType = "a100"   // NVIDIA A100 (40GB/80GB)
	GPUTypeH100   GPUType = "h100"   // NVIDIA H100 (80GB)
)

// GPUConfig represents GPU configuration for a pod
type GPUConfig struct {
	Enabled     bool    `json:"enabled"`      // 是否启用 GPU
	Type        GPUType `json:"type"`         // GPU 类型
	Count       int     `json:"count"`        // GPU 数量
	MemoryGB    int     `json:"memory_gb"`    // GPU 显存 (GB)
	Vendor      string  `json:"vendor"`       // GPU 厂商 (nvidia/amd)
}

// ResourceRequirements represents resource requirements for a pod
type ResourceRequirements struct {
	CPURequest    string    `json:"cpu_request"`
	MemoryRequest string    `json:"memory_request"`
	CPULimit      string    `json:"cpu_limit"`
	MemoryLimit   string    `json:"memory_limit"`
	GPU           GPUConfig `json:"gpu,omitempty"`  // GPU 配置
}

// GetGPUResourceName returns the K8S GPU resource name
func (g GPUConfig) GetGPUResourceName() string {
	if g.Vendor == "amd" {
		return "amd.com/gpu"
	}
	return "nvidia.com/gpu"
}

// GetGPUMemory returns GPU memory in GB for the specified type
func GetGPUMemory(gpuType GPUType) int {
	switch gpuType {
	case GPUType3090:
		return 24
	case GPUType4090:
		return 24
	case GPUType5090:
		return 32
	case GPUTypeA100:
		return 80 // 默认返回 80GB 版本
	case GPUTypeH100:
		return 80
	default:
		return 0
	}
}

// GetGPUModelName returns the GPU model name for K8S node selector
func (g GPUType) GetGPUModelName() string {
	switch g {
	case GPUType3090:
		return "nvidia-rtx-3090"
	case GPUType4090:
		return "nvidia-rtx-4090"
	case GPUType5090:
		return "nvidia-rtx-5090"
	case GPUTypeA100:
		return "nvidia-a100"
	case GPUTypeH100:
		return "nvidia-h100"
	default:
		return ""
	}
}

// Feedback represents a feedback record
type Feedback struct {
	ID        string                 `json:"id"`
	Type      FeedbackType           `json:"type"`
	TaskID    string                 `json:"task_id"`
	UserID    string                 `json:"user_id"`
	ToolName  string                 `json:"tool_name"`
	Score     float64                `json:"score"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// Strategy represents an execution strategy
type Strategy struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	TaskType    TaskType               `json:"task_type"`
	UserID      string                 `json:"user_id,omitempty"`
	Preferences map[string]float64     `json:"preferences"`
	Rules       []StrategyRule         `json:"rules"`
	Version     int                    `json:"version"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// StrategyRule represents a rule in a strategy
type StrategyRule struct {
	Condition string  `json:"condition"`
	Action    string  `json:"action"`
	Weight    float64 `json:"weight"`
}

// FineTuneConfig represents configuration for fine-tuning
type FineTuneConfig struct {
	BaseModel     string            `json:"base_model"`
	TrainingData  []TrainingExample `json:"training_data"`
	Epochs        int               `json:"epochs"`
	BatchSize     int               `json:"batch_size"`
	LearningRate  float64           `json:"learning_rate"`
	MaxSeqLength  int               `json:"max_seq_length"`
	WarmupSteps   int               `json:"warmup_steps"`
	SaveSteps     int               `json:"save_steps"`
}

// TrainingExample represents a training example
type TrainingExample struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

// FineTuneJob represents a fine-tuning job
type FineTuneJob struct {
	ID         string         `json:"id"`
	UserID     string         `json:"user_id"`
	Config     FineTuneConfig `json:"config"`
	Status     JobStatus      `json:"status"`
	Progress   float64        `json:"progress"`
	ModelPath  string         `json:"model_path,omitempty"`
	Error      string         `json:"error,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	StartedAt  *time.Time     `json:"started_at,omitempty"`
	FinishedAt *time.Time     `json:"finished_at,omitempty"`
}

// HPAConfig represents Horizontal Pod Autoscaler configuration
type HPAConfig struct {
	MinReplicas         int32         `json:"min_replicas"`
	MaxReplicas         int32         `json:"max_replicas"`
	TargetCPU           int32         `json:"target_cpu"`
	TargetMemory        int32         `json:"target_memory"`
	ScaleUpCooldown     time.Duration `json:"scale_up_cooldown"`
	ScaleDownCooldown   time.Duration `json:"scale_down_cooldown"`
}

// CLIAdapter defines the interface for CLI adapters
type CLIAdapter interface {
	Name() string
	Execute(ctx context.Context, task *TaskRequest) (*TaskResponse, error)
	CheckAvailability() bool
	GetCapabilities() []string
}

// PodMetrics represents metrics for a pod
type PodMetrics struct {
	PodName     string    `json:"pod_name"`
	CPUUsage    float64   `json:"cpu_usage"`
	MemoryUsage float64   `json:"memory_usage"`
	Timestamp   time.Time `json:"timestamp"`
}

// StreamEvent represents a streaming event
type StreamEvent struct {
	Type    string `json:"type"`
	Data    string `json:"data"`
	TaskID  string `json:"task_id"`
	Done    bool   `json:"done"`
}

// HealthStatus represents the health status of a component
type HealthStatus struct {
	Status    string    `json:"status"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// ToPodStatus converts a K8S Pod to PodStatus
func ToPodStatus(pod *corev1.Pod) *PodStatus {
	status := &PodStatus{
		Name:   pod.Name,
		Phase:  PodPhase(pod.Status.Phase),
		IP:     pod.Status.PodIP,
	}

	if pod.Status.StartTime != nil {
		status.StartTime = &pod.Status.StartTime.Time
	}

	// Check if pod is ready
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady {
			status.Ready = condition.Status == corev1.ConditionTrue
		}
		status.Conditions = append(status.Conditions, PodCondition{
			Type:               string(condition.Type),
			Status:             string(condition.Status),
			LastTransitionTime: condition.LastTransitionTime.Time,
			Reason:             condition.Reason,
			Message:            condition.Message,
		})
	}

	return status
}
