// Package service provides workflow business logic
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/hub/repository"
	"gaas-platform/backend/internal/hub/types"
	workflowmodels "gaas-platform/backend/internal/workflow/models"

	"github.com/google/uuid"
)

// WorkflowEngine defines the minimal interface for workflow execution
type WorkflowEngine interface {
	ExecuteWorkflow(ctx context.Context, workflow *workflowmodels.Workflow, inputs map[string]interface{}) (*workflowmodels.ExecutionResult, error)
}

// WorkflowService provides workflow template business logic
type WorkflowService struct {
	repo   *repository.WorkflowRepository
	engine WorkflowEngine
}

// NewWorkflowService creates a new workflow service
func NewWorkflowService(repo *repository.WorkflowRepository) *WorkflowService {
	return &WorkflowService{repo: repo}
}

// SetEngine sets the workflow engine for execution
func (s *WorkflowService) SetEngine(engine WorkflowEngine) {
	s.engine = engine
}

// Create creates a new workflow template
func (s *WorkflowService) Create(ctx context.Context, req *types.WorkflowCreateRequest, userID string) (*types.WorkflowTemplate, error) {
	// Check if workflow with same name exists
	existing, _ := s.repo.GetByName(ctx, userID, req.Name)
	if existing != nil {
		return nil, fmt.Errorf("workflow with name '%s' already exists", req.Name)
	}

	workflow := &types.WorkflowTemplate{
		ID:          uuid.New().String(),
		UserID:      userID,
		WorkbenchID: req.WorkbenchID,
		Name:        req.Name,
		Category:    req.Category,
		Description: req.Description,
		Graph:       req.Graph,
		Variables:   req.Variables,
		Version:     1,
		IsPublic:    req.IsPublic,
		Status:      types.WorkflowStatusDraft,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to create workflow: %w", err)
	}

	// Create initial version
	version := &types.WorkflowVersion{
		ID:          uuid.New().String(),
		WorkflowID:  workflow.ID,
		Version:     1,
		Graph:       req.Graph,
		Variables:   req.Variables,
		Description: "Initial version",
		CreatedAt:   time.Now(),
	}
	s.repo.CreateVersion(ctx, version)

	return workflow, nil
}

// Get retrieves a workflow template by ID
func (s *WorkflowService) Get(ctx context.Context, id string, userID string) (*types.WorkflowTemplate, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission (owner or public)
	if workflow.UserID != userID && !workflow.IsPublic {
		return nil, fmt.Errorf("permission denied")
	}

	return workflow, nil
}

// List lists workflow templates for a user
func (s *WorkflowService) List(ctx context.Context, userID string, category string, status string) ([]*types.WorkflowTemplate, error) {
	return s.repo.List(ctx, userID, category, status)
}

// ListByWorkbench lists workflow templates for a workbench
func (s *WorkflowService) ListByWorkbench(ctx context.Context, userID string, workbenchID string) ([]*types.WorkflowTemplate, error) {
	return s.repo.ListByWorkbench(ctx, userID, workbenchID)
}

// ListPublic lists public workflow templates
func (s *WorkflowService) ListPublic(ctx context.Context, category string) ([]*types.WorkflowTemplate, error) {
	return s.repo.ListPublic(ctx, category)
}

// Update updates a workflow template
func (s *WorkflowService) Update(ctx context.Context, id string, req *types.WorkflowUpdateRequest, userID string) (*types.WorkflowTemplate, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Can only update draft workflows
	if workflow.Status != types.WorkflowStatusDraft {
		return nil, fmt.Errorf("can only update draft workflows")
	}

	// Update fields
	if req.Name != "" {
		workflow.Name = req.Name
	}
	if req.Category != "" {
		workflow.Category = req.Category
	}
	if req.Description != "" {
		workflow.Description = req.Description
	}
	if req.Graph != nil {
		workflow.Graph = req.Graph
	}
	if req.Variables != nil {
		workflow.Variables = req.Variables
	}
	if req.IsPublic != nil {
		workflow.IsPublic = *req.IsPublic
	}

	workflow.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to update workflow: %w", err)
	}

	return workflow, nil
}

// Delete deletes a workflow template
func (s *WorkflowService) Delete(ctx context.Context, id string, userID string) error {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID {
		return fmt.Errorf("permission denied")
	}

	return s.repo.Delete(ctx, id)
}

// Publish publishes a workflow template to marketplace
func (s *WorkflowService) Publish(ctx context.Context, id string, userID string) (*types.WorkflowTemplate, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Validate workflow before publishing
	if err := s.validateWorkflow(workflow); err != nil {
		return nil, fmt.Errorf("workflow validation failed: %w", err)
	}

	workflow.Status = types.WorkflowStatusPublished
	workflow.IsPublic = true
	workflow.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to publish workflow: %w", err)
	}

	return workflow, nil
}

// Unpublish unpublishes a workflow template
func (s *WorkflowService) Unpublish(ctx context.Context, id string, userID string) (*types.WorkflowTemplate, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	workflow.Status = types.WorkflowStatusArchived
	workflow.IsPublic = false
	workflow.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to unpublish workflow: %w", err)
	}

	return workflow, nil
}

// CreateVersion creates a new version of a workflow
func (s *WorkflowService) CreateVersion(ctx context.Context, id string, req *types.WorkflowVersionRequest, userID string) (*types.WorkflowVersion, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Increment version
	newVersion := workflow.Version + 1

	// Update workflow
	workflow.Version = newVersion
	workflow.Graph = req.Graph
	workflow.Variables = req.Variables
	workflow.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to update workflow: %w", err)
	}

	// Create version record
	version := &types.WorkflowVersion{
		ID:          uuid.New().String(),
		WorkflowID:  id,
		Version:     newVersion,
		Graph:       req.Graph,
		Variables:   req.Variables,
		Description: req.Description,
		CreatedAt:   time.Now(),
	}

	if err := s.repo.CreateVersion(ctx, version); err != nil {
		return nil, fmt.Errorf("failed to create version: %w", err)
	}

	return version, nil
}

// GetVersion retrieves a specific version of a workflow
func (s *WorkflowService) GetVersion(ctx context.Context, id string, version int, userID string) (*types.WorkflowVersion, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID && !workflow.IsPublic {
		return nil, fmt.Errorf("permission denied")
	}

	return s.repo.GetVersion(ctx, id, version)
}

// ListVersions lists all versions of a workflow
func (s *WorkflowService) ListVersions(ctx context.Context, id string, userID string) ([]*types.WorkflowVersion, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID && !workflow.IsPublic {
		return nil, fmt.Errorf("permission denied")
	}

	return s.repo.ListVersions(ctx, id)
}

// Rollback rolls back to a specific version
func (s *WorkflowService) Rollback(ctx context.Context, id string, version int, userID string) (*types.WorkflowTemplate, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	// Get the version to rollback to
	v, err := s.repo.GetVersion(ctx, id, version)
	if err != nil {
		return nil, fmt.Errorf("version not found: %w", err)
	}

	// Update workflow with version data
	workflow.Graph = v.Graph
	workflow.Variables = v.Variables
	workflow.Version = workflow.Version + 1 // Still increment version
	workflow.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to rollback workflow: %w", err)
	}

	// Create new version record for rollback
	newVersion := &types.WorkflowVersion{
		ID:          uuid.New().String(),
		WorkflowID:  id,
		Version:     workflow.Version,
		Graph:       v.Graph,
		Variables:   v.Variables,
		Description: fmt.Sprintf("Rollback to version %d", version),
		CreatedAt:   time.Now(),
	}
	s.repo.CreateVersion(ctx, newVersion)

	return workflow, nil
}

// Clone clones a workflow template
func (s *WorkflowService) Clone(ctx context.Context, id string, req *types.WorkflowCloneRequest, userID string) (*types.WorkflowTemplate, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission (can clone public workflows)
	if workflow.UserID != userID && !workflow.IsPublic {
		return nil, fmt.Errorf("permission denied")
	}

	// Create new workflow based on existing
	newWorkflow := &types.WorkflowTemplate{
		ID:          uuid.New().String(),
		UserID:      userID,
		WorkbenchID: req.WorkbenchID,
		Name:        req.Name,
		Category:    workflow.Category,
		Description: req.Description,
		Graph:       workflow.Graph,
		Variables:   workflow.Variables,
		Version:     1,
		IsPublic:    false,
		Status:      types.WorkflowStatusDraft,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(ctx, newWorkflow); err != nil {
		return nil, fmt.Errorf("failed to clone workflow: %w", err)
	}

	// Create initial version
	version := &types.WorkflowVersion{
		ID:          uuid.New().String(),
		WorkflowID:  newWorkflow.ID,
		Version:     1,
		Graph:       workflow.Graph,
		Variables:   workflow.Variables,
		Description: fmt.Sprintf("Cloned from workflow %s", id),
		CreatedAt:   time.Now(),
	}
	s.repo.CreateVersion(ctx, version)

	return newWorkflow, nil
}

// Execute executes a workflow
func (s *WorkflowService) Execute(ctx context.Context, id string, req *types.WorkflowExecuteRequest, userID string) (*types.WorkflowExecution, error) {
	workflow, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workflow not found: %w", err)
	}

	// Check permission
	if workflow.UserID != userID && !workflow.IsPublic {
		return nil, fmt.Errorf("permission denied")
	}

	// Can only execute published workflows
	if workflow.Status != types.WorkflowStatusPublished {
		return nil, fmt.Errorf("can only execute published workflows")
	}

	execution := &types.WorkflowExecution{
		ID:         uuid.New().String(),
		WorkflowID: id,
		UserID:     userID,
		Input:      req.Input,
		Status:     types.WorkflowExecutionStatusPending,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.repo.CreateExecution(ctx, execution); err != nil {
		return nil, fmt.Errorf("failed to create execution: %w", err)
	}

	// Trigger actual workflow execution if engine is available
	if s.engine != nil {
		wfModel := convertHubTemplateToWorkflow(workflow)
		now := time.Now()
		execution.StartedAt = &now
		execution.Status = types.WorkflowExecutionStatusRunning
		_ = s.repo.UpdateExecution(ctx, execution)

		result, err := s.engine.ExecuteWorkflow(ctx, wfModel, req.Input)
		endedAt := time.Now()
		execution.EndedAt = &endedAt

		if err != nil {
			execution.Status = types.WorkflowExecutionStatusFailed
			execution.Error = err.Error()
		} else {
			execution.Status = types.WorkflowExecutionStatusSuccess
			if result != nil {
				if outputMap, ok := result.Output.(map[string]interface{}); ok {
					execution.Output = types.JSONB(outputMap)
				} else if result.Output != nil {
					// Try JSON round-trip for other types
					if data, err := json.Marshal(result.Output); err == nil {
						var m map[string]interface{}
						if err := json.Unmarshal(data, &m); err == nil {
							execution.Output = types.JSONB(m)
						}
					}
				}
			}
		}
		_ = s.repo.UpdateExecution(ctx, execution)
	}

	return execution, nil
}

// convertHubTemplateToWorkflow converts a Hub workflow template to workflow engine model
func convertHubTemplateToWorkflow(template *types.WorkflowTemplate) *workflowmodels.Workflow {
	wf := workflowmodels.NewWorkflow(template.Name, template.Description)
	wf.ID = template.ID
	wf.CreatedBy = template.UserID

	// Extract nodes from graph
	if template.Graph != nil {
		if nodesVal, ok := template.Graph["nodes"]; ok {
			if nodesJSON, err := json.Marshal(nodesVal); err == nil {
				_ = json.Unmarshal(nodesJSON, &wf.Nodes)
			}
		}
		// Extract edges from graph
		if edgesVal, ok := template.Graph["edges"]; ok {
			if edgesJSON, err := json.Marshal(edgesVal); err == nil {
				_ = json.Unmarshal(edgesJSON, &wf.Edges)
			}
		}
	}

	// Extract variables
	if template.Variables != nil {
		vars := make(map[string]workflowmodels.Variable)
		for k, v := range template.Variables {
			if vm, ok := v.(map[string]interface{}); ok {
				var variable workflowmodels.Variable
				if data, err := json.Marshal(vm); err == nil {
					_ = json.Unmarshal(data, &variable)
				} else {
					variable = workflowmodels.Variable{Name: k}
				}
				vars[k] = variable
			} else {
				vars[k] = workflowmodels.Variable{Name: k}
			}
		}
		wf.Variables = vars
	}

	return wf
}

// GetExecution retrieves a workflow execution
func (s *WorkflowService) GetExecution(ctx context.Context, executionID string, userID string) (*types.WorkflowExecution, error) {
	execution, err := s.repo.GetExecution(ctx, executionID)
	if err != nil {
		return nil, fmt.Errorf("execution not found: %w", err)
	}

	// Check permission
	if execution.UserID != userID {
		return nil, fmt.Errorf("permission denied")
	}

	return execution, nil
}

// ListExecutions lists workflow executions
func (s *WorkflowService) ListExecutions(ctx context.Context, workflowID string, userID string, limit int) ([]*types.WorkflowExecution, error) {
	return s.repo.ListExecutions(ctx, workflowID, userID, limit)
}

// GetStats gets workflow statistics
func (s *WorkflowService) GetStats(ctx context.Context, userID string) (*types.WorkflowStats, error) {
	workflows, err := s.repo.List(ctx, userID, "", "")
	if err != nil {
		return nil, err
	}

	stats := &types.WorkflowStats{
		Total:    len(workflows),
		ByStatus: make(map[string]int),
		ByCategory: make(map[string]int),
	}

	for _, w := range workflows {
		stats.ByStatus[w.Status]++
		stats.ByCategory[w.Category]++
		if w.IsPublic {
			stats.Public++
		}
	}

	return stats, nil
}

// validateWorkflow validates a workflow before publishing
func (s *WorkflowService) validateWorkflow(workflow *types.WorkflowTemplate) error {
	if workflow.Name == "" {
		return fmt.Errorf("workflow name is required")
	}
	if workflow.Graph == nil || len(workflow.Graph) == 0 {
		return fmt.Errorf("workflow graph is required")
	}

	// Extract and validate nodes
	nodesVal, ok := workflow.Graph["nodes"]
	if !ok {
		return fmt.Errorf("workflow graph must contain nodes")
	}
	nodesRaw, ok := nodesVal.([]interface{})
	if !ok {
		return fmt.Errorf("workflow nodes must be an array")
	}
	if len(nodesRaw) == 0 {
		return fmt.Errorf("workflow must contain at least one node")
	}

	nodeIDs := make(map[string]bool)
	nodeTypes := make(map[string]string)
	validNodeTypes := map[string]bool{
		string(workflowmodels.NodeTypeTask): true,
		string(workflowmodels.NodeTypeLLM): true,
		string(workflowmodels.NodeTypeLLMTools): true,
		string(workflowmodels.NodeTypeCondition): true,
		string(workflowmodels.NodeTypeSwitch): true,
		string(workflowmodels.NodeTypeLoop): true,
		string(workflowmodels.NodeTypeHTTP): true,
		string(workflowmodels.NodeTypeHTTPGet): true,
		string(workflowmodels.NodeTypeHTTPPost): true,
		string(workflowmodels.NodeTypeCode): true,
		string(workflowmodels.NodeTypeRAGSearch): true,
		string(workflowmodels.NodeTypeRAG): true,
		string(workflowmodels.NodeTypeMCP): true,
		string(workflowmodels.NodeTypeTransform): true,
		string(workflowmodels.NodeTypeFilter): true,
		string(workflowmodels.NodeTypeInput): true,
		string(workflowmodels.NodeTypeOutput): true,
		string(workflowmodels.NodeTypeDelay): true,
		string(workflowmodels.NodeTypeRetry): true,
		string(workflowmodels.NodeTypeParallel): true,
		string(workflowmodels.NodeTypeSubflow): true,
		string(workflowmodels.NodeTypeDBQuery): true,
		string(workflowmodels.NodeTypeVectorDB): true,
		string(workflowmodels.NodeTypePinecone): true,
		string(workflowmodels.NodeTypeNotifyEmail): true,
		string(workflowmodels.NodeTypeNotifySMS): true,
		string(workflowmodels.NodeTypeKafka): true,
		string(workflowmodels.NodeTypeBrowser): true,
		string(workflowmodels.NodeTypeParseHTML): true,
		string(workflowmodels.NodeTypeParseJSON): true,
		string(workflowmodels.NodeTypeSkill): true,
		string(workflowmodels.NodeTypeTriggerCron): true,
		string(workflowmodels.NodeTypeTriggerWebhook): true,
		string(workflowmodels.NodeTypeAutoResearch): true,
	}

	hasInput := false
	hasOutput := false

	for i, n := range nodesRaw {
		node, ok := n.(map[string]interface{})
		if !ok {
			return fmt.Errorf("node at index %d is not a valid object", i)
		}
		idVal, ok := node["id"]
		if !ok {
			return fmt.Errorf("node at index %d is missing id", i)
		}
		nodeID, ok := idVal.(string)
		if !ok || nodeID == "" {
			return fmt.Errorf("node at index %d has invalid id", i)
		}
		if nodeIDs[nodeID] {
			return fmt.Errorf("duplicate node id: %s", nodeID)
		}
		nodeIDs[nodeID] = true

		typeVal, ok := node["type"]
		if !ok {
			return fmt.Errorf("node %s is missing type", nodeID)
		}
		nodeType, ok := typeVal.(string)
		if !ok || nodeType == "" {
			return fmt.Errorf("node %s has invalid type", nodeID)
		}
		if !validNodeTypes[nodeType] {
			return fmt.Errorf("node %s has unsupported type: %s", nodeID, nodeType)
		}
		nodeTypes[nodeID] = nodeType

		if nodeType == string(workflowmodels.NodeTypeInput) {
			hasInput = true
		}
		if nodeType == string(workflowmodels.NodeTypeOutput) {
			hasOutput = true
		}
	}

	if !hasInput {
		return fmt.Errorf("workflow must contain at least one input node")
	}
	if !hasOutput {
		return fmt.Errorf("workflow must contain at least one output node")
	}

	// Extract and validate edges
	edgesVal, ok := workflow.Graph["edges"]
	if !ok {
		return fmt.Errorf("workflow graph must contain edges")
	}
	edgesRaw, ok := edgesVal.([]interface{})
	if !ok {
		return fmt.Errorf("workflow edges must be an array")
	}

	adj := make(map[string][]string)
	inDegree := make(map[string]int)
	for id := range nodeIDs {
		inDegree[id] = 0
	}

	for i, e := range edgesRaw {
		edge, ok := e.(map[string]interface{})
		if !ok {
			return fmt.Errorf("edge at index %d is not a valid object", i)
		}
		srcVal, ok := edge["source"]
		if !ok {
			return fmt.Errorf("edge at index %d is missing source", i)
		}
		src, ok := srcVal.(string)
		if !ok || src == "" {
			return fmt.Errorf("edge at index %d has invalid source", i)
		}
		targetVal, ok := edge["target"]
		if !ok {
			return fmt.Errorf("edge at index %d is missing target", i)
		}
		target, ok := targetVal.(string)
		if !ok || target == "" {
			return fmt.Errorf("edge at index %d has invalid target", i)
		}
		if !nodeIDs[src] {
			return fmt.Errorf("edge at index %d references unknown source node: %s", i, src)
		}
		if !nodeIDs[target] {
			return fmt.Errorf("edge at index %d references unknown target node: %s", i, target)
		}
		if src == target {
			return fmt.Errorf("edge at index %d connects node %s to itself", i, src)
		}
		adj[src] = append(adj[src], target)
		inDegree[target]++
	}

	// Cycle detection using Kahn's algorithm
	queue := make([]string, 0)
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	visitedCount := 0
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		visitedCount++
		for _, neighbor := range adj[curr] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if visitedCount != len(nodeIDs) {
		return fmt.Errorf("workflow graph contains cycles")
	}

	return nil
}

// AutoMigrate runs database migration
func (s *WorkflowService) AutoMigrate() error {
	return s.repo.AutoMigrate()
}
