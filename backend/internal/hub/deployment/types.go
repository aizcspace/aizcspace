// Package deployment provides agent deployment service types and models
package deployment

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// AgentDeployment represents an agent deployment
type AgentDeployment struct {
	ID          string            `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string            `json:"name" gorm:"not null;index"`
	Description string            `json:"description"`
	Version     string            `json:"version" gorm:"not null;default:'1.0.0'"`

	// Agent configuration
	AgentID     string            `json:"agent_id" gorm:"index;not null"`
	AgentType   AgentType         `json:"agent_type" gorm:"index;not null"`
	AgentConfig JSONB             `json:"agent_config,omitempty" gorm:"type:jsonb;default:'{}'"`

	// Deployment target
	TargetType   DeploymentTarget `json:"target_type" gorm:"index;not null"`
	TargetNodeID string           `json:"target_node_id,omitempty"`
	TargetRegion string           `json:"target_region,omitempty"`

	// Resource requirements
	Resources ResourceRequirements `json:"resources,omitempty" gorm:"type:jsonb;default:'{}'"`

	// Environment variables
	EnvVars JSONB `json:"env_vars,omitempty" gorm:"type:jsonb;default:'{}'"`

	// Networking
	NetworkConfig NetworkConfig `json:"network_config,omitempty" gorm:"type:jsonb;default:'{}'"`

	// Storage
	StorageConfig StorageConfig `json:"storage_config,omitempty" gorm:"type:jsonb;default:'{}'"`

	// Health check
	HealthCheck HealthCheckConfig `json:"health_check,omitempty" gorm:"type:jsonb;default:'{}'"`

	// Status
	Status      DeploymentStatus `json:"status" gorm:"index;not null;default:'pending'"`
	StatusMessage string         `json:"status_message,omitempty"`

	// Runtime info
	RuntimeInfo RuntimeInfo `json:"runtime_info,omitempty" gorm:"type:jsonb;default:'{}'"`

	// Ownership
	UserID      string `json:"user_id" gorm:"index;not null"`
	WorkspaceID string `json:"workspace_id,omitempty" gorm:"index"`
	Workbench   string `json:"workbench,omitempty" gorm:"index"`

	// Scheduling
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	StoppedAt   *time.Time `json:"stopped_at,omitempty"`

	// Metadata
	Tags      StringArray `json:"tags,omitempty" gorm:"type:jsonb;default:'[]'"`
	IsActive  bool        `json:"is_active" gorm:"default:true;index"`
	IsDeleted bool        `json:"is_deleted" gorm:"default:false;index"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName specifies the table name
func (AgentDeployment) TableName() string {
	return "hub_agent_deployments"
}

// AgentType represents agent types
type AgentType string

const (
	AgentTypeAIZC     AgentType = "aizc"      // AIZC agent
	AgentTypeMCP      AgentType = "mcp"       // MCP server agent
	AgentTypeCustom   AgentType = "custom"    // Custom agent
	AgentTypeWorkflow AgentType = "workflow"  // Workflow agent
)

// DeploymentTarget represents deployment target types
type DeploymentTarget string

const (
	DeploymentTargetHarvest DeploymentTarget = "harvest" // Harvest VM
	DeploymentTargetK8s     DeploymentTarget = "k8s"     // Kubernetes
	DeploymentTargetEdge    DeploymentTarget = "edge"    // Edge device (ARM64)
	DeploymentTargetLocal   DeploymentTarget = "local"   // Local deployment
)

// DeploymentStatus represents deployment status
type DeploymentStatus string

const (
	DeploymentStatusPending     DeploymentStatus = "pending"      // Waiting to be scheduled
	DeploymentStatusScheduling  DeploymentStatus = "scheduling"   // Finding suitable node
	DeploymentStatusCreating    DeploymentStatus = "creating"     // Creating resources
	DeploymentStatusStarting    DeploymentStatus = "starting"     // Starting agent
	DeploymentStatusRunning     DeploymentStatus = "running"      // Agent is running
	DeploymentStatusStopping    DeploymentStatus = "stopping"     // Stopping agent
	DeploymentStatusStopped     DeploymentStatus = "stopped"      // Agent is stopped
	DeploymentStatusRestarting  DeploymentStatus = "restarting"   // Restarting agent
	DeploymentStatusFailed      DeploymentStatus = "failed"       // Deployment failed
	DeploymentStatusDeleting    DeploymentStatus = "deleting"     // Deleting resources
	DeploymentStatusDeleted     DeploymentStatus = "deleted"      // Resources deleted
	DeploymentStatusUnknown     DeploymentStatus = "unknown"      // Unknown status
)

// ResourceRequirements represents resource requirements
type ResourceRequirements struct {
	CPU         string            `json:"cpu,omitempty" example:"1000m"`           // CPU request (millicores)
	Memory      string            `json:"memory,omitempty" example:"2Gi"`          // Memory request
	CPU_LIMIT   string            `json:"cpu_limit,omitempty" example:"2000m"`     // CPU limit
	MemoryLimit string            `json:"memory_limit,omitempty" example:"4Gi"`    // Memory limit
	GPU         *GPURequirements  `json:"gpu,omitempty"`                           // GPU requirements
	Storage     string            `json:"storage,omitempty" example:"10Gi"`        // Storage request
}

// GPURequirements represents GPU requirements
type GPURequirements struct {
	Count         int    `json:"count,omitempty" example:"1"`
	Type          string `json:"type,omitempty" example:"nvidia-tesla-t4"`
	Memory        string `json:"memory,omitempty" example:"16Gi"`
}

// NetworkConfig represents network configuration
type NetworkConfig struct {
	ExposeHTTP    bool              `json:"expose_http,omitempty"`           // Expose HTTP endpoint
	HTTPPort      int               `json:"http_port,omitempty" example:"8080"`
	ExposeGRPC    bool              `json:"expose_grpc,omitempty"`           // Expose gRPC endpoint
	GRPCPort      int               `json:"grpc_port,omitempty" example:"50051"`
	Domain        string            `json:"domain,omitempty"`                // Custom domain
	IngressClass  string            `json:"ingress_class,omitempty"`         // Ingress class for K8s
	Annotations   map[string]string `json:"annotations,omitempty"`           // Network annotations
}

// StorageConfig represents storage configuration
type StorageConfig struct {
	Volumes []VolumeConfig `json:"volumes,omitempty"`
}

// VolumeConfig represents volume configuration
type VolumeConfig struct {
	Name       string `json:"name"`
	Type       string `json:"type" example:"pvc|hostPath|emptyDir|configMap|secret"`
	Size       string `json:"size,omitempty" example:"10Gi"`
	MountPath  string `json:"mount_path"`
	Source     string `json:"source,omitempty"` // Source for configMap/secret
	ReadOnly   bool   `json:"read_only,omitempty"`
}

// HealthCheckConfig represents health check configuration
type HealthCheckConfig struct {
	Enabled             bool   `json:"enabled,omitempty"`
	Path                string `json:"path,omitempty" example:"/health"`
	Port                int    `json:"port,omitempty" example:"8080"`
	InitialDelaySeconds int    `json:"initial_delay_seconds,omitempty" example:"30"`
	PeriodSeconds       int    `json:"period_seconds,omitempty" example:"10"`
	TimeoutSeconds      int    `json:"timeout_seconds,omitempty" example:"5"`
	FailureThreshold    int    `json:"failure_threshold,omitempty" example:"3"`
}

// RuntimeInfo represents runtime information
type RuntimeInfo struct {
	PodName       string            `json:"pod_name,omitempty"`
	NodeName      string            `json:"node_name,omitempty"`
	NodeIP        string            `json:"node_ip,omitempty"`
	PodIP         string            `json:"pod_ip,omitempty"`
	ExternalIP    string            `json:"external_ip,omitempty"`
	ContainerID   string            `json:"container_id,omitempty"`
	Image         string            `json:"image,omitempty"`
	Restarts      int               `json:"restarts,omitempty"`
	LastRestartAt *time.Time        `json:"last_restart_at,omitempty"`
	StartedAt     *time.Time        `json:"started_at,omitempty"`
	LogsURL       string            `json:"logs_url,omitempty"`
	MetricsURL    string            `json:"metrics_url,omitempty"`
	ConsoleURL    string            `json:"console_url,omitempty"`
}

// DeploymentEvent represents a deployment event
type DeploymentEvent struct {
	ID           string           `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	DeploymentID string           `json:"deployment_id" gorm:"index;not null"`
	EventType    DeploymentEventType `json:"event_type" gorm:"index;not null"`
	Message      string           `json:"message"`
	Metadata     JSONB            `json:"metadata,omitempty" gorm:"type:jsonb;default:'{}'"`
	CreatedAt    time.Time        `json:"created_at"`
}

// TableName specifies the table name
func (DeploymentEvent) TableName() string {
	return "hub_deployment_events"
}

// DeploymentEventType represents deployment event types
type DeploymentEventType string

const (
	DeploymentEventCreated     DeploymentEventType = "created"
	DeploymentEventScheduled   DeploymentEventType = "scheduled"
	DeploymentEventStarted     DeploymentEventType = "started"
	DeploymentEventStopped     DeploymentEventType = "stopped"
	DeploymentEventRestarted   DeploymentEventType = "restarted"
	DeploymentEventFailed      DeploymentEventType = "failed"
	DeploymentEventHealthCheck DeploymentEventType = "health_check"
	DeploymentEventDeleted     DeploymentEventType = "deleted"
)

// JSONB is a custom type for JSONB columns
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// StringArray is a custom type for string arrays
type StringArray []string

// Value implements the driver.Valuer interface
func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(a)
}

// Scan implements the sql.Scanner interface
func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, a)
}

// CreateDeploymentRequest represents a deployment creation request
type CreateDeploymentRequest struct {
	Name        string               `json:"name" binding:"required"`
	Description string               `json:"description"`
	Version     string               `json:"version" binding:"required"`

	AgentID     string               `json:"agent_id" binding:"required"`
	AgentType   AgentType            `json:"agent_type" binding:"required"`
	AgentConfig JSONB                `json:"agent_config,omitempty"`

	TargetType   DeploymentTarget   `json:"target_type" binding:"required"`
	TargetNodeID string             `json:"target_node_id,omitempty"`
	TargetRegion string             `json:"target_region,omitempty"`

	Resources     ResourceRequirements `json:"resources,omitempty"`
	EnvVars       JSONB                `json:"env_vars,omitempty"`
	NetworkConfig NetworkConfig        `json:"network_config,omitempty"`
	StorageConfig StorageConfig        `json:"storage_config,omitempty"`
	HealthCheck   HealthCheckConfig    `json:"health_check,omitempty"`

	WorkspaceID string               `json:"workspace_id,omitempty"`
	Workbench   string               `json:"workbench,omitempty"`

	ScheduledAt *time.Time           `json:"scheduled_at,omitempty"`
	Tags        StringArray          `json:"tags,omitempty"`
}

// UpdateDeploymentRequest represents a deployment update request
type UpdateDeploymentRequest struct {
	Name        *string              `json:"name,omitempty"`
	Description *string              `json:"description,omitempty"`
	Version     *string              `json:"version,omitempty"`

	AgentConfig   JSONB              `json:"agent_config,omitempty"`
	Resources     *ResourceRequirements `json:"resources,omitempty"`
	EnvVars       JSONB              `json:"env_vars,omitempty"`
	NetworkConfig *NetworkConfig     `json:"network_config,omitempty"`
	StorageConfig *StorageConfig     `json:"storage_config,omitempty"`
	HealthCheck   *HealthCheckConfig `json:"health_check,omitempty"`

	Tags        StringArray          `json:"tags,omitempty"`
}

// ListDeploymentsRequest represents a deployment list request
type ListDeploymentsRequest struct {
	UserID      string            `json:"user_id,omitempty" form:"user_id"`
	WorkspaceID string            `json:"workspace_id,omitempty" form:"workspace_id"`
	Workbench   string            `json:"workbench,omitempty" form:"workbench"`
	AgentID     string            `json:"agent_id,omitempty" form:"agent_id"`
	AgentType   AgentType         `json:"agent_type,omitempty" form:"agent_type"`
	TargetType  DeploymentTarget  `json:"target_type,omitempty" form:"target_type"`
	Status      DeploymentStatus  `json:"status,omitempty" form:"status"`
	Search      string            `json:"search,omitempty" form:"search"`
	Page        int               `json:"page,omitempty" form:"page,default=1"`
	PageSize    int               `json:"page_size,omitempty" form:"page_size,default=20"`
}

// ListDeploymentsResponse represents a deployment list response
type ListDeploymentsResponse struct {
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Items []AgentDeployment  `json:"items"`
}

// DeploymentActionRequest represents a deployment action request
type DeploymentActionRequest struct {
	Action  string `json:"action" binding:"required" example:"start|stop|restart|delete"`
	Force   bool   `json:"force,omitempty"`
	Timeout int    `json:"timeout,omitempty" example:"60"`
}

// DeploymentActionResponse represents a deployment action response
type DeploymentActionResponse struct {
	DeploymentID string           `json:"deployment_id"`
	Action       string           `json:"action"`
	Status       DeploymentStatus `json:"status"`
	Message      string           `json:"message,omitempty"`
}

// DeploymentLog represents a deployment log entry
type DeploymentLog struct {
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level" example:"info|warn|error"`
	Message   string    `json:"message"`
	Source    string    `json:"source,omitempty"`
}

// GetLogsResponse represents get logs response
type GetLogsResponse struct {
	DeploymentID string          `json:"deployment_id"`
	Logs         []DeploymentLog `json:"logs"`
	HasMore      bool            `json:"has_more"`
	NextCursor   string          `json:"next_cursor,omitempty"`
}

// GetMetricsResponse represents get metrics response
type GetMetricsResponse struct {
	DeploymentID string                 `json:"deployment_id"`
	Metrics      map[string]interface{} `json:"metrics"`
	Timestamp    time.Time              `json:"timestamp"`
}

// NodeInfo represents node information for scheduling
type NodeInfo struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Type         DeploymentTarget  `json:"type"`
	Region       string            `json:"region"`
	Status       string            `json:"status"`
	Capacity     ResourceCapacity  `json:"capacity"`
	Allocatable  ResourceCapacity  `json:"allocatable"`
	Labels       map[string]string `json:"labels"`
	Tags         []string          `json:"tags"`
	Taints       []string          `json:"taints"`
}

// ResourceCapacity represents resource capacity
type ResourceCapacity struct {
	CPU         string `json:"cpu"`
	Memory      string `json:"memory"`
	GPU         int    `json:"gpu"`
	Storage     string `json:"storage"`
	Pods        int    `json:"pods"`
}
