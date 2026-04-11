// Package storage provides database models and storage implementations for the workflow module.
package storage

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// JSONB is a custom type for PostgreSQL JSONB columns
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

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("invalid scan source for JSONB")
	}

	return json.Unmarshal(bytes, j)
}

// JSONBArray is a custom type for PostgreSQL JSONB arrays
type JSONBArray []map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONBArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONBArray) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("invalid scan source for JSONBArray")
	}

	return json.Unmarshal(bytes, j)
}

// WorkflowStatus represents the status of a workflow
type WorkflowStatus string

const (
	// WorkflowStatusDraft indicates the workflow is in draft state
	WorkflowStatusDraft WorkflowStatus = "draft"
	// WorkflowStatusActive indicates the workflow is active and can be executed
	WorkflowStatusActive WorkflowStatus = "active"
	// WorkflowStatusArchived indicates the workflow is archived
	WorkflowStatusArchived WorkflowStatus = "archived"
	// WorkflowStatusDeprecated indicates the workflow is deprecated
	WorkflowStatusDeprecated WorkflowStatus = "deprecated"
)

// Workflow represents a workflow definition
type Workflow struct {
	ID          string         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string         `gorm:"type:varchar(255);not null;index" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	Version     int            `gorm:"type:int;not null;default:1" json:"version"`
	Nodes       JSONBArray     `gorm:"type:jsonb" json:"nodes"`
	Edges       JSONBArray     `gorm:"type:jsonb" json:"edges"`
	Variables   JSONB          `gorm:"type:jsonb" json:"variables"`
	Settings    JSONB          `gorm:"type:jsonb" json:"settings"`
	OwnerID     string         `gorm:"type:uuid;not null;index:idx_workflow_owner" json:"owner_id"`
	Status      WorkflowStatus `gorm:"type:varchar(50);not null;default:'draft';index:idx_workflow_status" json:"status"`
	Tags        JSONBArray     `gorm:"type:jsonb" json:"tags"`
	Category    string         `gorm:"type:varchar(100);index" json:"category"`
	IsPublic    bool           `gorm:"type:boolean;default:false;index" json:"is_public"`
	CreatedAt   time.Time      `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"type:timestamp;not null;default:current_timestamp" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	Versions  []WorkflowVersion `gorm:"foreignKey:WorkflowID" json:"versions,omitempty"`
	Runs      []WorkflowRun     `gorm:"foreignKey:WorkflowID" json:"runs,omitempty"`
}

// TableName returns the table name for Workflow
func (Workflow) TableName() string {
	return "workflows"
}

// BeforeCreate hook is called before creating a workflow
func (w *Workflow) BeforeCreate(tx *gorm.DB) error {
	if w.Status == "" {
		w.Status = WorkflowStatusDraft
	}
	if w.Version == 0 {
		w.Version = 1
	}
	return nil
}

// WorkflowVersion represents a version of a workflow
type WorkflowVersion struct {
	ID         string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	WorkflowID string    `gorm:"type:uuid;not null;index:idx_version_workflow" json:"workflow_id"`
	Version    int       `gorm:"type:int;not null" json:"version"`
	Nodes      JSONBArray `gorm:"type:jsonb" json:"nodes"`
	Edges      JSONBArray `gorm:"type:jsonb" json:"edges"`
	Variables  JSONB     `gorm:"type:jsonb" json:"variables"`
	ChangeLog  string    `gorm:"type:text" json:"change_log"`
	CreatedBy  string    `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt  time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`

	// Associations
	Workflow *Workflow `gorm:"foreignKey:WorkflowID" json:"workflow,omitempty"`
}

// TableName returns the table name for WorkflowVersion
func (WorkflowVersion) TableName() string {
	return "workflow_versions"
}

// WorkflowRunStatus represents the status of a workflow run
type WorkflowRunStatus string

const (
	// WorkflowRunStatusPending indicates the run is pending
	WorkflowRunStatusPending WorkflowRunStatus = "pending"
	// WorkflowRunStatusRunning indicates the run is in progress
	WorkflowRunStatusRunning WorkflowRunStatus = "running"
	// WorkflowRunStatusCompleted indicates the run completed successfully
	WorkflowRunStatusCompleted WorkflowRunStatus = "completed"
	// WorkflowRunStatusFailed indicates the run failed
	WorkflowRunStatusFailed WorkflowRunStatus = "failed"
	// WorkflowRunStatusCancelled indicates the run was cancelled
	WorkflowRunStatusCancelled WorkflowRunStatus = "cancelled"
	// WorkflowRunStatusPaused indicates the run is paused
	WorkflowRunStatusPaused WorkflowRunStatus = "paused"
)

// WorkflowRun represents an execution of a workflow
type WorkflowRun struct {
	ID           string            `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	WorkflowID   string            `gorm:"type:uuid;not null;index:idx_run_workflow" json:"workflow_id"`
	Status       WorkflowRunStatus `gorm:"type:varchar(50);not null;default:'pending';index:idx_run_status" json:"status"`
	Input        JSONB             `gorm:"type:jsonb" json:"input"`
	Output       JSONB             `gorm:"type:jsonb" json:"output"`
	Error        string            `gorm:"type:text" json:"error"`
	StartedAt    *time.Time        `gorm:"type:timestamp" json:"started_at"`
	CompletedAt  *time.Time        `gorm:"type:timestamp" json:"completed_at"`
	CreatedBy    string            `gorm:"type:uuid;not null;index:idx_run_creator" json:"created_by"`
	CreatedAt    time.Time         `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
	UpdatedAt    time.Time         `gorm:"type:timestamp;not null;default:current_timestamp" json:"updated_at"`
	Duration     int64             `gorm:"type:bigint" json:"duration"` // Duration in milliseconds
	TriggerType  string            `gorm:"type:varchar(50)" json:"trigger_type"`
	TriggerInfo  JSONB             `gorm:"type:jsonb" json:"trigger_info"`

	// Associations
	Workflow *Workflow `gorm:"foreignKey:WorkflowID" json:"workflow,omitempty"`
	NodeRuns []NodeRun `gorm:"foreignKey:RunID" json:"node_runs,omitempty"`
}

// TableName returns the table name for WorkflowRun
func (WorkflowRun) TableName() string {
	return "workflow_runs"
}

// NodeRunStatus represents the status of a node run
type NodeRunStatus string

const (
	// NodeRunStatusPending indicates the node run is pending
	NodeRunStatusPending NodeRunStatus = "pending"
	// NodeRunStatusRunning indicates the node run is in progress
	NodeRunStatusRunning NodeRunStatus = "running"
	// NodeRunStatusCompleted indicates the node run completed successfully
	NodeRunStatusCompleted NodeRunStatus = "completed"
	// NodeRunStatusFailed indicates the node run failed
	NodeRunStatusFailed NodeRunStatus = "failed"
	// NodeRunStatusSkipped indicates the node run was skipped
	NodeRunStatusSkipped NodeRunStatus = "skipped"
	// NodeRunStatusCancelled indicates the node run was cancelled
	NodeRunStatusCancelled NodeRunStatus = "cancelled"
)

// NodeRun represents the execution of a single node in a workflow
type NodeRun struct {
	ID           string        `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	RunID        string        `gorm:"type:uuid;not null;index:idx_node_run_run" json:"run_id"`
	NodeID       string        `gorm:"type:varchar(255);not null" json:"node_id"`
	NodeType     string        `gorm:"type:varchar(100);not null" json:"node_type"`
	NodeName     string        `gorm:"type:varchar(255)" json:"node_name"`
	Status       NodeRunStatus `gorm:"type:varchar(50);not null;default:'pending';index:idx_node_run_status" json:"status"`
	Input        JSONB         `gorm:"type:jsonb" json:"input"`
	Output       JSONB         `gorm:"type:jsonb" json:"output"`
	Error        string        `gorm:"type:text" json:"error"`
	StartedAt    *time.Time    `gorm:"type:timestamp" json:"started_at"`
	CompletedAt  *time.Time    `gorm:"type:timestamp" json:"completed_at"`
	RetryCount   int           `gorm:"type:int;default:0" json:"retry_count"`
	MaxRetries   int           `gorm:"type:int;default:3" json:"max_retries"`
	ExecutionOrder int         `gorm:"type:int" json:"execution_order"`
	Dependencies JSONBArray    `gorm:"type:jsonb" json:"dependencies"`
	Duration     int64         `gorm:"type:bigint" json:"duration"` // Duration in milliseconds
	CreatedAt    time.Time     `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
	UpdatedAt    time.Time     `gorm:"type:timestamp;not null;default:current_timestamp" json:"updated_at"`

	// Associations
	WorkflowRun *WorkflowRun `gorm:"foreignKey:RunID" json:"workflow_run,omitempty"`
}

// TableName returns the table name for NodeRun
func (NodeRun) TableName() string {
	return "node_runs"
}

// WorkflowTemplate represents a built-in or custom workflow template
type WorkflowTemplate struct {
	ID          string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string    `gorm:"type:varchar(255);not null;index" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Category    string    `gorm:"type:varchar(100);not null;index:idx_template_category" json:"category"`
	Nodes       JSONBArray `gorm:"type:jsonb" json:"nodes"`
	Edges       JSONBArray `gorm:"type:jsonb" json:"edges"`
	Variables   JSONB     `gorm:"type:jsonb" json:"variables"`
	Icon        string    `gorm:"type:varchar(255)" json:"icon"`
	IsBuiltin   bool      `gorm:"type:boolean;default:false;index" json:"is_builtin"`
	IsPublic    bool      `gorm:"type:boolean;default:true" json:"is_public"`
	Tags        JSONBArray `gorm:"type:jsonb" json:"tags"`
	AuthorID    string    `gorm:"type:uuid" json:"author_id"`
	UsageCount  int       `gorm:"type:int;default:0" json:"usage_count"`
	Rating      float64   `gorm:"type:decimal(3,2);default:0" json:"rating"`
	CreatedAt   time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
	UpdatedAt   time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName returns the table name for WorkflowTemplate
func (WorkflowTemplate) TableName() string {
	return "workflow_templates"
}

// WorkflowCategory represents predefined workflow categories
type WorkflowCategory string

const (
	// WorkflowCategoryAI represents AI-related workflows
	WorkflowCategoryAI WorkflowCategory = "ai"
	// WorkflowCategoryAutomation represents automation workflows
	WorkflowCategoryAutomation WorkflowCategory = "automation"
	// WorkflowCategoryData represents data processing workflows
	WorkflowCategoryData WorkflowCategory = "data"
	// WorkflowCategoryIntegration represents integration workflows
	WorkflowCategoryIntegration WorkflowCategory = "integration"
	// WorkflowCategoryMarketing represents marketing workflows
	WorkflowCategoryMarketing WorkflowCategory = "marketing"
	// WorkflowCategoryDev represents development workflows
	WorkflowCategoryDev WorkflowCategory = "development"
	// WorkflowCategoryBusiness represents business workflows
	WorkflowCategoryBusiness WorkflowCategory = "business"
)

// NodeType represents the type of a workflow node
type NodeType string

const (
	// NodeTypeStart is the start node
	NodeTypeStart NodeType = "start"
	// NodeTypeEnd is the end node
	NodeTypeEnd NodeType = "end"
	// NodeTypeLLM is an LLM call node
	NodeTypeLLM NodeType = "llm"
	// NodeTypeCondition is a conditional branch node
	NodeTypeCondition NodeType = "condition"
	// NodeTypeLoop is a loop node
	NodeTypeLoop NodeType = "loop"
	// NodeTypeHTTP is an HTTP request node
	NodeTypeHTTP NodeType = "http"
	// NodeTypeCode is a code execution node
	NodeTypeCode NodeType = "code"
	// NodeTypeRAG is a RAG retrieval node
	NodeTypeRAG NodeType = "rag"
	// NodeTypeMCP is an MCP tool node
	NodeTypeMCP NodeType = "mcp"
	// NodeTypeInput is an input node
	NodeTypeInput NodeType = "input"
	// NodeTypeOutput is an output node
	NodeTypeOutput NodeType = "output"
	// NodeTypeTransform is a data transformation node
	NodeTypeTransform NodeType = "transform"
	// NodeTypeDelay is a delay node
	NodeTypeDelay NodeType = "delay"
	// NodeTypeParallel is a parallel execution node
	NodeTypeParallel NodeType = "parallel"
	// NodeTypeSubflow is a subflow node
	NodeTypeSubflow NodeType = "subflow"
	// NodeTypeVariable is a variable assignment node
	NodeTypeVariable NodeType = "variable"
	// NodeTypeWebhook is a webhook node
	NodeTypeWebhook NodeType = "webhook"
	// NodeTypeEmail is an email sending node
	NodeTypeEmail NodeType = "email"
	// NodeTypeNotification is a notification node
	NodeTypeNotification NodeType = "notification"
)

// WorkflowTriggerType represents the trigger type for workflow execution
type WorkflowTriggerType string

const (
	// WorkflowTriggerTypeManual is manual trigger
	WorkflowTriggerTypeManual WorkflowTriggerType = "manual"
	// WorkflowTriggerTypeWebhook is webhook trigger
	WorkflowTriggerTypeWebhook WorkflowTriggerType = "webhook"
	// WorkflowTriggerTypeSchedule is scheduled trigger
	WorkflowTriggerTypeSchedule WorkflowTriggerType = "schedule"
	// WorkflowTriggerTypeEvent is event-based trigger
	WorkflowTriggerTypeEvent WorkflowTriggerType = "event"
	// WorkflowTriggerTypeAPI is API trigger
	WorkflowTriggerTypeAPI WorkflowTriggerType = "api"
)

// WorkflowSchedule represents a scheduled workflow execution
type WorkflowSchedule struct {
	ID           string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	WorkflowID   string    `gorm:"type:uuid;not null;index:idx_schedule_workflow" json:"workflow_id"`
	Name         string    `gorm:"type:varchar(255);not null" json:"name"`
	Description  string    `gorm:"type:text" json:"description"`
	CronExpression string  `gorm:"type:varchar(100);not null" json:"cron_expression"`
	Timezone     string    `gorm:"type:varchar(50);default:'UTC'" json:"timezone"`
	Input        JSONB     `gorm:"type:jsonb" json:"input"`
	IsActive     bool      `gorm:"type:boolean;default:true;index" json:"is_active"`
	LastRunAt    *time.Time `gorm:"type:timestamp" json:"last_run_at"`
	NextRunAt    *time.Time `gorm:"type:timestamp" json:"next_run_at"`
	RunCount     int       `gorm:"type:int;default:0" json:"run_count"`
	CreatedBy    string    `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt    time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
	UpdatedAt    time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	Workflow *Workflow `gorm:"foreignKey:WorkflowID" json:"workflow,omitempty"`
}

// TableName returns the table name for WorkflowSchedule
func (WorkflowSchedule) TableName() string {
	return "workflow_schedules"
}

// WorkflowWebhook represents a webhook configuration for workflow triggering
type WorkflowWebhook struct {
	ID          string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	WorkflowID  string    `gorm:"type:uuid;not null;index:idx_webhook_workflow" json:"workflow_id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Secret      string    `gorm:"type:varchar(255)" json:"-"` // Webhook secret for signature verification
	IsActive    bool      `gorm:"type:boolean;default:true;index" json:"is_active"`
	AuthType    string    `gorm:"type:varchar(50);default:'none'" json:"auth_type"` // none, secret, jwt, api_key
	AllowedIPs  JSONBArray `gorm:"type:jsonb" json:"allowed_ips"`
	RunCount    int       `gorm:"type:int;default:0" json:"run_count"`
	LastRunAt   *time.Time `gorm:"type:timestamp" json:"last_run_at"`
	CreatedBy   string    `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt   time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
	UpdatedAt   time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	Workflow *Workflow `gorm:"foreignKey:WorkflowID" json:"workflow,omitempty"`
}

// TableName returns the table name for WorkflowWebhook
func (WorkflowWebhook) TableName() string {
	return "workflow_webhooks"
}

// WorkflowVariable represents a workflow-level variable definition
type WorkflowVariable struct {
	ID          string    `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	WorkflowID  string    `gorm:"type:uuid;not null;index:idx_variable_workflow" json:"workflow_id"`
	Name        string    `gorm:"type:varchar(255);not null" json:"name"`
	Type        string    `gorm:"type:varchar(50);not null" json:"type"` // string, number, boolean, object, array
	DefaultValue JSONB    `gorm:"type:jsonb" json:"default_value"`
	Required    bool      `gorm:"type:boolean;default:false" json:"required"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"created_at"`
	UpdatedAt   time.Time `gorm:"type:timestamp;not null;default:current_timestamp" json:"updated_at"`

	// Associations
	Workflow *Workflow `gorm:"foreignKey:WorkflowID" json:"workflow,omitempty"`
}

// TableName returns the table name for WorkflowVariable
func (WorkflowVariable) TableName() string {
	return "workflow_variables"
}

// AutoMigrate performs database migration for all workflow models
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&Workflow{},
		&WorkflowVersion{},
		&WorkflowRun{},
		&NodeRun{},
		&WorkflowTemplate{},
		&WorkflowSchedule{},
		&WorkflowWebhook{},
		&WorkflowVariable{},
	)
}
