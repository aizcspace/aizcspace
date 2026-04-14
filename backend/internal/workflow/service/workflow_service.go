// Package service provides workflow service implementation
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"gaas-platform/backend/internal/workflow/api"
	"gaas-platform/backend/internal/workflow/storage"
)

// WorkflowService implements the api.WorkflowService interface
type WorkflowService struct {
	repo *storage.Repository
}

// NewWorkflowService creates a new workflow service
func NewWorkflowService(repo *storage.Repository) *WorkflowService {
	return &WorkflowService{repo: repo}
}

// Ensure WorkflowService implements the interface
var _ api.WorkflowService = (*WorkflowService)(nil)

// CreateWorkflow creates a new workflow
func (s *WorkflowService) CreateWorkflow(ctx interface{}, userID string, req *api.CreateWorkflowRequest) (*api.WorkflowResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	// Ensure userID is a valid UUID
	if _, err := uuid.Parse(userID); err != nil {
		// Generate a deterministic UUID from the userID string
		userID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(userID)).String()
	}

	// Convert nodes to JSONBArray
	nodes := make(storage.JSONBArray, len(req.Nodes))
	for i, n := range req.Nodes {
		nodes[i] = map[string]interface{}{
			"id":       n.ID,
			"type":     n.Type,
			"name":     n.Name,
			"position": map[string]float64{"x": n.Position.X, "y": n.Position.Y},
			"config":   n.Config,
			"inputs":   n.Inputs,
			"outputs":  n.Outputs,
			"metadata": n.Metadata,
		}
	}

	// Convert edges to JSONBArray
	edges := make(storage.JSONBArray, len(req.Edges))
	for i, e := range req.Edges {
		edges[i] = map[string]interface{}{
			"id":            e.ID,
			"source":        e.Source,
			"target":        e.Target,
			"source_handle": e.SourceHandle,
			"target_handle": e.TargetHandle,
			"condition":     e.Condition,
			"label":         e.Label,
		}
	}

	// Convert variables to JSONB
	variables := make(storage.JSONB)
	for k, v := range req.Variables {
		variables[k] = map[string]interface{}{
			"name":        v.Name,
			"type":        v.Type,
			"default":     v.Default,
			"description": v.Description,
			"required":    v.Required,
		}
	}

	// Convert settings to JSONB
	settings := make(storage.JSONB)
	if req.Settings.MaxConcurrentRuns > 0 {
		settings["max_concurrent_runs"] = req.Settings.MaxConcurrentRuns
	}
	if req.Settings.DefaultTimeout > 0 {
		settings["default_timeout"] = req.Settings.DefaultTimeout
	}
	if req.Settings.AutoRetry {
		settings["auto_retry"] = req.Settings.AutoRetry
	}
	if req.Settings.RetryPolicy.MaxAttempts > 0 {
		settings["retry_policy"] = map[string]interface{}{
			"max_attempts": req.Settings.RetryPolicy.MaxAttempts,
			"backoff":      req.Settings.RetryPolicy.Backoff,
			"delay":        req.Settings.RetryPolicy.Delay,
		}
	}

	// Convert tags to JSONBArray
	tags := make(storage.JSONBArray, len(req.Tags))
	for i, t := range req.Tags {
		tags[i] = map[string]interface{}{"tag": t}
	}

	workflow := &storage.Workflow{
		Name:        req.Name,
		Description: req.Description,
		Nodes:       nodes,
		Edges:       edges,
		Variables:   variables,
		Settings:    settings,
		OwnerID:     userID,
		Status:      storage.WorkflowStatusDraft,
		Tags:        tags,
		Version:     1,
	}

	if err := s.repo.Workflow.Create(execCtx, workflow); err != nil {
		return nil, fmt.Errorf("failed to create workflow: %w", err)
	}

	return s.toWorkflowResponse(workflow), nil
}

// GetWorkflow gets a workflow by ID
func (s *WorkflowService) GetWorkflow(ctx interface{}, id string) (*api.WorkflowResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	workflow, err := s.repo.Workflow.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	return s.toWorkflowResponse(workflow), nil
}

// UpdateWorkflow updates a workflow
func (s *WorkflowService) UpdateWorkflow(ctx interface{}, id string, req *api.UpdateWorkflowRequest) (*api.WorkflowResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	workflow, err := s.repo.Workflow.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	// Update fields
	if req.Name != "" {
		workflow.Name = req.Name
	}
	if req.Description != "" {
		workflow.Description = req.Description
	}
	if len(req.Nodes) > 0 {
		nodes := make(storage.JSONBArray, len(req.Nodes))
		for i, n := range req.Nodes {
			nodes[i] = map[string]interface{}{
				"id":       n.ID,
				"type":     n.Type,
				"name":     n.Name,
				"position": map[string]float64{"x": n.Position.X, "y": n.Position.Y},
				"config":   n.Config,
				"inputs":   n.Inputs,
				"outputs":  n.Outputs,
				"metadata": n.Metadata,
			}
		}
		workflow.Nodes = nodes
	}
	if len(req.Edges) > 0 {
		edges := make(storage.JSONBArray, len(req.Edges))
		for i, e := range req.Edges {
			edges[i] = map[string]interface{}{
				"id":            e.ID,
				"source":        e.Source,
				"target":        e.Target,
				"source_handle": e.SourceHandle,
				"target_handle": e.TargetHandle,
				"condition":     e.Condition,
				"label":         e.Label,
			}
		}
		workflow.Edges = edges
	}
	if len(req.Variables) > 0 {
		variables := make(storage.JSONB)
		for k, v := range req.Variables {
			variables[k] = map[string]interface{}{
				"name":        v.Name,
				"type":        v.Type,
				"default":     v.Default,
				"description": v.Description,
				"required":    v.Required,
			}
		}
		workflow.Variables = variables
	}
	if req.Settings != nil {
		settings := make(storage.JSONB)
		if req.Settings.MaxConcurrentRuns > 0 {
			settings["max_concurrent_runs"] = req.Settings.MaxConcurrentRuns
		}
		if req.Settings.DefaultTimeout > 0 {
			settings["default_timeout"] = req.Settings.DefaultTimeout
		}
		if req.Settings.AutoRetry {
			settings["auto_retry"] = req.Settings.AutoRetry
		}
		if req.Settings.RetryPolicy.MaxAttempts > 0 {
			settings["retry_policy"] = map[string]interface{}{
				"max_attempts": req.Settings.RetryPolicy.MaxAttempts,
				"backoff":      req.Settings.RetryPolicy.Backoff,
				"delay":        req.Settings.RetryPolicy.Delay,
			}
		}
		workflow.Settings = settings
	}
	if len(req.Tags) > 0 {
		tags := make(storage.JSONBArray, len(req.Tags))
		for i, t := range req.Tags {
			tags[i] = map[string]interface{}{"tag": t}
		}
		workflow.Tags = tags
	}

	if err := s.repo.Workflow.Update(execCtx, workflow); err != nil {
		return nil, fmt.Errorf("failed to update workflow: %w", err)
	}

	return s.toWorkflowResponse(workflow), nil
}

// DeleteWorkflow deletes a workflow
func (s *WorkflowService) DeleteWorkflow(ctx interface{}, id string) error {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	return s.repo.Workflow.Delete(execCtx, id)
}

// ListWorkflows lists workflows
func (s *WorkflowService) ListWorkflows(ctx interface{}, filter *api.ListWorkflowsRequest) ([]*api.WorkflowResponse, int64, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	// Get userID from context if available
	userID := ""
	if uid, ok := execCtx.Value("userID").(string); ok {
		userID = uid
	}

	storageFilter := storage.WorkflowFilter{
		OwnerID:   userID,
		Search:    filter.Name,
		Page:      filter.Page,
		PageSize:  filter.PageSize,
		SortBy:    filter.SortBy,
		SortOrder: filter.SortOrder,
	}

	if filter.Status != "" {
		storageFilter.Status = storage.WorkflowStatus(filter.Status)
	}

	workflows, total, err := s.repo.Workflow.List(execCtx, storageFilter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list workflows: %w", err)
	}

	responses := make([]*api.WorkflowResponse, len(workflows))
	for i, wf := range workflows {
		responses[i] = s.toWorkflowResponse(wf)
	}

	return responses, total, nil
}

// ExecuteWorkflow executes a workflow
func (s *WorkflowService) ExecuteWorkflow(ctx interface{}, id string, req *api.ExecuteWorkflowRequest, userID string) (*api.ExecuteWorkflowResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	// Ensure userID is a valid UUID
	if _, err := uuid.Parse(userID); err != nil {
		// Generate a deterministic UUID from the userID string
		userID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(userID)).String()
	}

	// Get workflow to verify it exists
	_, err := s.repo.Workflow.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	// Create workflow run
	input := make(storage.JSONB)
	for k, v := range req.Variables {
		input[k] = v
	}

	run := &storage.WorkflowRun{
		WorkflowID:  id,
		Status:      storage.WorkflowRunStatusPending,
		Input:       input,
		CreatedBy:   userID,
		TriggerType: string(storage.WorkflowTriggerTypeManual),
	}

	if req.Mode == "async" {
		run.TriggerType = string(storage.WorkflowTriggerTypeAPI)
	}

	if err := s.repo.WorkflowRun.Create(execCtx, run); err != nil {
		return nil, fmt.Errorf("failed to create workflow run: %w", err)
	}

	// For sync mode, we would execute the workflow here
	// For now, just return the run ID
	return &api.ExecuteWorkflowResponse{
		RunID:     run.ID,
		Status:    string(run.Status),
		Message:   "Workflow execution queued",
		StartedAt: time.Now(),
	}, nil
}

// GetRun gets a workflow run
func (s *WorkflowService) GetRun(ctx interface{}, runID string) (*api.WorkflowRunResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	run, err := s.repo.WorkflowRun.GetByID(execCtx, runID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow run: %w", err)
	}

	return s.toWorkflowRunResponse(run), nil
}

// CancelRun cancels a workflow run
func (s *WorkflowService) CancelRun(ctx interface{}, runID string, reason string) error {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	return s.repo.WorkflowRun.Cancel(execCtx, runID)
}

// ListRuns lists workflow runs
func (s *WorkflowService) ListRuns(ctx interface{}, workflowID string, filter *api.ListRunsRequest) ([]*api.WorkflowRunResponse, int64, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	runs, total, err := s.repo.WorkflowRun.ListByWorkflow(execCtx, workflowID, filter.Page, filter.PageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list workflow runs: %w", err)
	}

	responses := make([]*api.WorkflowRunResponse, len(runs))
	for i, run := range runs {
		responses[i] = s.toWorkflowRunResponse(run)
	}

	return responses, total, nil
}

// GetRunLogs gets run logs synthesized from node run executions
func (s *WorkflowService) GetRunLogs(ctx interface{}, runID string, nodeID string, level string, limit int) ([]*api.WorkflowLogResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	// Verify run exists
	_, err := s.repo.WorkflowRun.GetByID(execCtx, runID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow run: %w", err)
	}

	// Get node runs
	nodeRuns, err := s.repo.NodeRun.ListByRun(execCtx, runID)
	if err != nil {
		return nil, fmt.Errorf("failed to list node runs: %w", err)
	}

	var logs []*api.WorkflowLogResponse
	for _, nr := range nodeRuns {
		if nodeID != "" && nr.NodeID != nodeID {
			continue
		}

		// Add start log
		if nr.StartedAt != nil {
			logs = append(logs, &api.WorkflowLogResponse{
				ID:        nr.ID,
				RunID:     runID,
				NodeID:    nr.NodeID,
				Level:     "info",
				Message:   fmt.Sprintf("Node '%s' (%s) started execution", nr.NodeName, nr.NodeType),
				Timestamp: *nr.StartedAt,
			})
		}

		// Add completion or error log
		if nr.CompletedAt != nil {
			msg := fmt.Sprintf("Node '%s' (%s) completed in %dms", nr.NodeName, nr.NodeType, nr.Duration)
			lvl := "info"
			if nr.Error != "" {
				msg = fmt.Sprintf("Node '%s' (%s) failed: %s", nr.NodeName, nr.NodeType, nr.Error)
				lvl = "error"
			} else if nr.RetryCount > 0 {
				msg = fmt.Sprintf("Node '%s' (%s) completed after %d retries in %dms", nr.NodeName, nr.NodeType, nr.RetryCount, nr.Duration)
			}
			if level != "" && level != lvl {
				// skip if level filter doesn't match
			} else {
				logs = append(logs, &api.WorkflowLogResponse{
					ID:        nr.ID + "_end",
					RunID:     runID,
					NodeID:    nr.NodeID,
					Level:     lvl,
					Message:   msg,
					Metadata:  map[string]interface{}{"status": string(nr.Status), "retry_count": nr.RetryCount},
					Timestamp: *nr.CompletedAt,
				})
			}
		}
	}

	if limit > 0 && len(logs) > limit {
		logs = logs[len(logs)-limit:]
	}

	return logs, nil
}

// GenerateWorkflow generates a workflow from a prompt using template matching or simple heuristic generation
func (s *WorkflowService) GenerateWorkflow(ctx interface{}, req *api.GenerateWorkflowRequest, userID string) (*api.GenerateWorkflowResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	// Ensure userID is a valid UUID
	if _, err := uuid.Parse(userID); err != nil {
		userID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(userID)).String()
	}

	promptLower := strings.ToLower(req.Prompt)
	var matchedTemplate *storage.WorkflowTemplate

	// Try to find a matching template by keywords
	templates, _, err := s.repo.Template.List(execCtx, storage.TemplateFilter{Page: 1, PageSize: 100})
	if err == nil {
		for _, t := range templates {
			if t.IsBuiltin && strings.Contains(promptLower, strings.ToLower(t.Category)) {
				matchedTemplate = t
				break
			}
			if strings.Contains(promptLower, strings.ToLower(t.Name)) {
				matchedTemplate = t
				break
			}
		}
	}

	var nodes []api.NodeDTO
	var edges []api.EdgeDTO

	if matchedTemplate != nil && len(matchedTemplate.Nodes) > 0 {
		// Use template nodes/edges
		for i, n := range matchedTemplate.Nodes {
			node := api.NodeDTO{
				ID:   getString(n, "id"),
				Type: getString(n, "type"),
				Name: getString(n, "name"),
			}
			if pos, ok := n["position"].(map[string]interface{}); ok {
				if x, ok := pos["x"].(float64); ok {
					node.Position.X = x
				}
				if y, ok := pos["y"].(float64); ok {
					node.Position.Y = y
				}
			}
			if cfg, ok := n["config"].(map[string]interface{}); ok {
				node.Config = cfg
			}
			nodes = append(nodes, node)
			_ = i
		}
		for _, e := range matchedTemplate.Edges {
			edges = append(edges, api.EdgeDTO{
				ID:           getString(e, "id"),
				Source:       getString(e, "source"),
				Target:       getString(e, "target"),
				SourceHandle: getString(e, "source_handle"),
				TargetHandle: getString(e, "target_handle"),
			})
		}
	} else {
		// Generate a simple start -> LLM -> end workflow
		maxNodes := req.MaxNodes
		if maxNodes < 3 {
			maxNodes = 3
		}

		nodeY := 100.0
		nodeSpacing := 250.0

		// Start node
		nodes = append(nodes, api.NodeDTO{
			ID:       "start",
			Type:     "start",
			Name:     "Start",
			Position: api.PositionDTO{X: 100, Y: nodeY},
		})

		// LLM node
		llmConfig := map[string]interface{}{
			"model":    "gpt-4o",
			"prompt":   req.Prompt,
			"temperature": 0.7,
		}
		nodes = append(nodes, api.NodeDTO{
			ID:       "llm-1",
			Type:     "llm",
			Name:     "AI Processing",
			Position: api.PositionDTO{X: 100 + nodeSpacing, Y: nodeY},
			Config:   llmConfig,
		})

		// Optional conditional nodes based on prompt keywords
		currentX := 100 + nodeSpacing*2
		if strings.Contains(promptLower, "condition") || strings.Contains(promptLower, "if") || strings.Contains(promptLower, "branch") {
			nodes = append(nodes, api.NodeDTO{
				ID:       "condition-1",
				Type:     "condition",
				Name:     "Decision",
				Position: api.PositionDTO{X: currentX, Y: nodeY - 80},
				Config: map[string]interface{}{
					"expression": "{{result}} != null",
				},
			})
			edges = append(edges, api.EdgeDTO{ID: "e1", Source: "llm-1", Target: "condition-1"})
			edges = append(edges, api.EdgeDTO{ID: "e2a", Source: "condition-1", Target: "end", Label: "true"})
			currentX += nodeSpacing
		} else {
			edges = append(edges, api.EdgeDTO{ID: "e1", Source: "llm-1", Target: "end"})
		}

		// End node
		nodes = append(nodes, api.NodeDTO{
			ID:       "end",
			Type:     "end",
			Name:     "End",
			Position: api.PositionDTO{X: currentX, Y: nodeY},
		})

		// Connect start to LLM
		edges = append([]api.EdgeDTO{{ID: "e0", Source: "start", Target: "llm-1"}}, edges...)
	}

	if len(nodes) > req.MaxNodes && req.MaxNodes > 0 {
		nodes = nodes[:req.MaxNodes]
	}

	wfName := req.Name
	if wfName == "" {
		wfName = "Generated: " + strings.TrimSpace(req.Prompt)
		if len(wfName) > 80 {
			wfName = wfName[:77] + "..."
		}
	}

	createReq := &api.CreateWorkflowRequest{
		Name:        wfName,
		Description: "AI-generated workflow from prompt: " + req.Prompt,
		Nodes:       nodes,
		Edges:       edges,
		Tags:        append([]string{"ai-generated"}, req.Tags...),
	}

	wf, err := s.CreateWorkflow(execCtx, userID, createReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create generated workflow: %w", err)
	}

	confidence := 0.75
	explanation := "Generated a simple workflow with start, LLM processing, and end nodes based on your prompt."
	if matchedTemplate != nil {
		confidence = 0.9
		explanation = fmt.Sprintf("Matched template '%s' and adapted it to your prompt.", matchedTemplate.Name)
	}

	return &api.GenerateWorkflowResponse{
		Workflow:    *wf,
		GeneratedBy: "heuristic",
		Confidence:  confidence,
		Explanation: explanation,
	}, nil
}

// ValidateWorkflow validates a workflow
func (s *WorkflowService) ValidateWorkflow(ctx interface{}, req *api.ValidateWorkflowRequest) (*api.ValidateWorkflowResponse, error) {
	// Basic validation
	errors := []api.ValidationErrorDTO{}
	warnings := []api.ValidationErrorDTO{}

	// Check for start node
	hasStart := false
	hasEnd := false
	nodeIDs := make(map[string]bool)

	for _, node := range req.Nodes {
		nodeIDs[node.ID] = true
		if node.Type == "start" {
			hasStart = true
		}
		if node.Type == "end" {
			hasEnd = true
		}
		if node.ID == "" {
			errors = append(errors, api.ValidationErrorDTO{
				Type:     "missing_id",
				NodeID:   node.ID,
				Message:  "Node ID is required",
				Severity: "error",
			})
		}
	}

	if !hasStart {
		errors = append(errors, api.ValidationErrorDTO{
			Type:     "missing_start",
			Message:  "Workflow must have a start node",
			Severity: "error",
		})
	}

	if !hasEnd {
		errors = append(errors, api.ValidationErrorDTO{
			Type:     "missing_end",
			Message:  "Workflow must have an end node",
			Severity: "error",
		})
	}

	// Validate edges
	for _, edge := range req.Edges {
		if !nodeIDs[edge.Source] {
			errors = append(errors, api.ValidationErrorDTO{
				Type:     "invalid_edge",
				Field:    "source",
				NodeID:   edge.ID,
				Message:  fmt.Sprintf("Edge references non-existent source node: %s", edge.Source),
				Severity: "error",
			})
		}
		if !nodeIDs[edge.Target] {
			errors = append(errors, api.ValidationErrorDTO{
				Type:     "invalid_edge",
				Field:    "target",
				NodeID:   edge.ID,
				Message:  fmt.Sprintf("Edge references non-existent target node: %s", edge.Target),
				Severity: "error",
			})
		}
	}

	return &api.ValidateWorkflowResponse{
		Valid:    len(errors) == 0,
		Errors:   errors,
		Warnings: warnings,
	}, nil
}

// GetNodeTypes returns available node types
func (s *WorkflowService) GetNodeTypes() []api.NodeTypeCategoryResponse {
	return []api.NodeTypeCategoryResponse{
		{
			Key:         "input_output",
			LabelZh:     "输入/输出",
			LabelEn:     "Input/Output",
			Description: "Input and output nodes for workflow data flow",
			NodeTypes: []api.NodeTypeResponse{
				{
					Key:         "start",
					Type:        "start",
					LabelZh:     "开始",
					LabelEn:     "Start",
					Category:    "input_output",
					Description: "Workflow entry point",
					Icon:        "Play",
				},
				{
					Key:         "end",
					Type:        "end",
					LabelZh:     "结束",
					LabelEn:     "End",
					Category:    "input_output",
					Description: "Workflow exit point",
					Icon:        "Stop",
				},
				{
					Key:         "input",
					Type:        "input",
					LabelZh:     "输入",
					LabelEn:     "Input",
					Category:    "input_output",
					Description: "Input data node",
					Icon:        "Input",
				},
				{
					Key:         "output",
					Type:        "output",
					LabelZh:     "输出",
					LabelEn:     "Output",
					Category:    "input_output",
					Description: "Output data node",
					Icon:        "Output",
				},
			},
		},
		{
			Key:         "ai",
			LabelZh:     "AI",
			LabelEn:     "AI",
			Description: "AI-powered processing nodes",
			NodeTypes: []api.NodeTypeResponse{
				{
					Key:         "llm",
					Type:        "llm",
					LabelZh:     "LLM",
					LabelEn:     "LLM",
					Category:    "ai",
					Description: "Large Language Model call",
					Icon:        "Brain",
				},
				{
					Key:         "rag",
					Type:        "rag",
					LabelZh:     "RAG检索",
					LabelEn:     "RAG Retrieval",
					Category:    "ai",
					Description: "Retrieval-Augmented Generation",
					Icon:        "Search",
				},
				{
					Key:         "mcp",
					Type:        "mcp",
					LabelZh:     "MCP工具",
					LabelEn:     "MCP Tool",
					Category:    "ai",
					Description: "Model Context Protocol tool",
					Icon:        "Tool",
				},
			},
		},
		{
			Key:         "control",
			LabelZh:     "控制流",
			LabelEn:     "Control Flow",
			Description: "Control flow nodes for conditional execution",
			NodeTypes: []api.NodeTypeResponse{
				{
					Key:         "condition",
					Type:        "condition",
					LabelZh:     "条件分支",
					LabelEn:     "Condition",
					Category:    "control",
					Description: "Conditional branching",
					Icon:        "GitBranch",
				},
				{
					Key:         "loop",
					Type:        "loop",
					LabelZh:     "循环",
					LabelEn:     "Loop",
					Category:    "control",
					Description: "Loop iteration",
					Icon:        "Repeat",
				},
				{
					Key:         "delay",
					Type:        "delay",
					LabelZh:     "延迟",
					LabelEn:     "Delay",
					Category:    "control",
					Description: "Delay execution",
					Icon:        "Clock",
				},
				{
					Key:         "parallel",
					Type:        "parallel",
					LabelZh:     "并行",
					LabelEn:     "Parallel",
					Category:    "control",
					Description: "Parallel execution",
					Icon:        "Split",
				},
			},
		},
		{
			Key:         "data",
			LabelZh:     "数据处理",
			LabelEn:     "Data Processing",
			Description: "Data transformation and processing nodes",
			NodeTypes: []api.NodeTypeResponse{
				{
					Key:         "transform",
					Type:        "transform",
					LabelZh:     "数据转换",
					LabelEn:     "Transform",
					Category:    "data",
					Description: "Data transformation",
					Icon:        "Transform",
				},
				{
					Key:         "code",
					Type:        "code",
					LabelZh:     "代码执行",
					LabelEn:     "Code",
					Category:    "data",
					Description: "Execute custom code",
					Icon:        "Code",
				},
				{
					Key:         "variable",
					Type:        "variable",
					LabelZh:     "变量赋值",
					LabelEn:     "Variable",
					Category:    "data",
					Description: "Variable assignment",
					Icon:        "Variable",
				},
			},
		},
		{
			Key:         "integration",
			LabelZh:     "集成",
			LabelEn:     "Integration",
			Description: "External service integration nodes",
			NodeTypes: []api.NodeTypeResponse{
				{
					Key:         "http",
					Type:        "http",
					LabelZh:     "HTTP请求",
					LabelEn:     "HTTP",
					Category:    "integration",
					Description: "HTTP request",
					Icon:        "Globe",
				},
				{
					Key:         "webhook",
					Type:        "webhook",
					LabelZh:     "Webhook",
					LabelEn:     "Webhook",
					Category:    "integration",
					Description: "Webhook trigger",
					Icon:        "Webhook",
				},
				{
					Key:         "email",
					Type:        "email",
					LabelZh:     "邮件",
					LabelEn:     "Email",
					Category:    "integration",
					Description: "Send email",
					Icon:        "Mail",
				},
				{
					Key:         "notification",
					Type:        "notification",
					LabelZh:     "通知",
					LabelEn:     "Notification",
					Category:    "integration",
					Description: "Send notification",
					Icon:        "Bell",
				},
			},
		},
	}
}

// GetNodeTypeSchema returns the schema for a node type
func (s *WorkflowService) GetNodeTypeSchema(nodeType string) (map[string]interface{}, error) {
	schemas := map[string]map[string]interface{}{
		"start": {
			"type": "object",
			"properties": map[string]interface{}{
				"variables": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"name":  map[string]string{"type": "string"},
							"type":  map[string]string{"type": "string"},
							"value": map[string]string{"type": "any"},
						},
					},
				},
			},
		},
		"end": {
			"type": "object",
			"properties": map[string]interface{}{
				"output": map[string]interface{}{
					"type": "object",
					"description": "Output data mapping",
				},
			},
		},
		"llm": {
			"type": "object",
			"properties": map[string]interface{}{
				"model": map[string]string{
					"type":        "string",
					"description": "Model identifier",
					"default":     "gpt-4o-mini",
				},
				"prompt": map[string]string{
					"type":        "string",
					"description": "Prompt template",
				},
				"temperature": map[string]interface{}{
					"type":    "number",
					"default": 0.7,
					"minimum": 0,
					"maximum": 2,
				},
				"max_tokens": map[string]interface{}{
					"type":    "integer",
					"default": 1024,
				},
			},
			"required": []string{"model", "prompt"},
		},
		"condition": {
			"type": "object",
			"properties": map[string]interface{}{
				"condition": map[string]string{
					"type":        "string",
					"description": "JavaScript condition expression",
				},
			},
			"required": []string{"condition"},
		},
		"http": {
			"type": "object",
			"properties": map[string]interface{}{
				"method": map[string]interface{}{
					"type":    "string",
					"enum":    []string{"GET", "POST", "PUT", "DELETE", "PATCH"},
					"default": "GET",
				},
				"url": map[string]string{
					"type":        "string",
					"description": "Request URL",
				},
				"headers": map[string]interface{}{
					"type": "object",
				},
				"body": map[string]interface{}{
					"type": "object",
				},
			},
			"required": []string{"url"},
		},
		"code": {
			"type": "object",
			"properties": map[string]interface{}{
				"language": map[string]interface{}{
					"type":    "string",
					"enum":    []string{"javascript", "python"},
					"default": "javascript",
				},
				"code": map[string]string{
					"type":        "string",
					"description": "Code to execute",
				},
			},
			"required": []string{"code"},
		},
	}

	schema, ok := schemas[nodeType]
	if !ok {
		return nil, fmt.Errorf("unknown node type: %s", nodeType)
	}

	return schema, nil
}

// Helper method to convert storage model to response
func (s *WorkflowService) toWorkflowResponse(wf *storage.Workflow) *api.WorkflowResponse {
	// Convert nodes
	nodes := make([]api.NodeDTO, len(wf.Nodes))
	for i, n := range wf.Nodes {
		node := api.NodeDTO{
			ID:   getString(n, "id"),
			Type: getString(n, "type"),
			Name: getString(n, "name"),
		}
		if pos, ok := n["position"].(map[string]interface{}); ok {
			if x, ok := pos["x"].(float64); ok {
				node.Position.X = x
			}
			if y, ok := pos["y"].(float64); ok {
				node.Position.Y = y
			}
		}
		if cfg, ok := n["config"].(map[string]interface{}); ok {
			node.Config = cfg
		}
		nodes[i] = node
	}

	// Convert edges
	edges := make([]api.EdgeDTO, len(wf.Edges))
	for i, e := range wf.Edges {
		edges[i] = api.EdgeDTO{
			ID:           getString(e, "id"),
			Source:       getString(e, "source"),
			Target:       getString(e, "target"),
			SourceHandle: getString(e, "source_handle"),
			TargetHandle: getString(e, "target_handle"),
			Condition:    getString(e, "condition"),
			Label:        getString(e, "label"),
		}
	}

	// Convert variables
	variables := make(map[string]api.VariableDTO)
	for k, v := range wf.Variables {
		if vm, ok := v.(map[string]interface{}); ok {
			variables[k] = api.VariableDTO{
				Name:        getString(vm, "name"),
				Type:        getString(vm, "type"),
				Default:     vm["default"],
				Description: getString(vm, "description"),
				Required:    getBool(vm, "required"),
			}
		}
	}

	// Convert tags
	tags := []string{}
	for _, t := range wf.Tags {
		if tag, ok := t["tag"].(string); ok {
			tags = append(tags, tag)
		}
	}

	// Convert settings
	settings := api.WorkflowSettingsDTO{}
	if wf.Settings != nil {
		if mc, ok := wf.Settings["max_concurrent_runs"].(float64); ok {
			settings.MaxConcurrentRuns = int(mc)
		}
		if dt, ok := wf.Settings["default_timeout"].(float64); ok {
			settings.DefaultTimeout = time.Duration(dt)
		}
		if ar, ok := wf.Settings["auto_retry"].(bool); ok {
			settings.AutoRetry = ar
		}
	}

	return &api.WorkflowResponse{
		ID:          wf.ID,
		Name:        wf.Name,
		Description: wf.Description,
		Version:     wf.Version,
		Status:      string(wf.Status),
		Nodes:       nodes,
		Edges:       edges,
		Variables:   variables,
		Tags:        tags,
		Settings:    settings,
		CreatedAt:   wf.CreatedAt,
		UpdatedAt:   wf.UpdatedAt,
		CreatedBy:   wf.OwnerID,
	}
}

// Helper method to convert storage run to response
func (s *WorkflowService) toWorkflowRunResponse(run *storage.WorkflowRun) *api.WorkflowRunResponse {
	resp := &api.WorkflowRunResponse{
		ID:          run.ID,
		WorkflowID:  run.WorkflowID,
		Status:      string(run.Status),
		Variables:   run.Input,
		Outputs:     run.Output,
		StartedAt:   run.CreatedAt,
		TriggeredBy: run.CreatedBy,
	}

	if run.StartedAt != nil {
		resp.StartedAt = *run.StartedAt
	}
	if run.CompletedAt != nil {
		resp.CompletedAt = run.CompletedAt
	}
	if run.Duration > 0 {
		resp.Duration = time.Duration(run.Duration) * time.Millisecond
	}

	return resp
}

// Helper functions
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getBool(m map[string]interface{}, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

// Helper function to convert interface to JSON string
func toJSONString(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// ListSchedules lists workflow schedules
func (s *WorkflowService) ListSchedules(ctx interface{}, workflowID string, page, pageSize int) ([]*api.ScheduleResponse, int64, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	filter := storage.ScheduleFilter{
		WorkflowID: workflowID,
		Page:       page,
		PageSize:   pageSize,
	}

	schedules, total, err := s.repo.Schedule.List(execCtx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list schedules: %w", err)
	}

	responses := make([]*api.ScheduleResponse, len(schedules))
	for i, sch := range schedules {
		responses[i] = s.toScheduleResponse(sch)
	}

	return responses, total, nil
}

// CreateSchedule creates a new workflow schedule
func (s *WorkflowService) CreateSchedule(ctx interface{}, req *api.CreateScheduleRequest, userID string) (*api.ScheduleResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	schedule := &storage.WorkflowSchedule{
		WorkflowID:     req.WorkflowID,
		Name:           req.Name,
		Description:    req.Description,
		CronExpression: req.CronExpression,
		Timezone:       req.Timezone,
		IsActive:       req.IsActive,
		CreatedBy:      userID,
	}

	if req.Input != nil {
		schedule.Input = storage.JSONB(req.Input)
	}

	if err := s.repo.Schedule.Create(execCtx, schedule); err != nil {
		return nil, fmt.Errorf("failed to create schedule: %w", err)
	}

	return s.toScheduleResponse(schedule), nil
}

// GetSchedule gets a schedule by ID
func (s *WorkflowService) GetSchedule(ctx interface{}, id string) (*api.ScheduleResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	schedule, err := s.repo.Schedule.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	return s.toScheduleResponse(schedule), nil
}

// UpdateSchedule updates a schedule
func (s *WorkflowService) UpdateSchedule(ctx interface{}, id string, req *api.UpdateScheduleRequest) (*api.ScheduleResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	schedule, err := s.repo.Schedule.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	if req.Name != "" {
		schedule.Name = req.Name
	}
	if req.Description != "" {
		schedule.Description = req.Description
	}
	if req.CronExpression != "" {
		schedule.CronExpression = req.CronExpression
	}
	if req.Timezone != "" {
		schedule.Timezone = req.Timezone
	}
	if req.Input != nil {
		schedule.Input = storage.JSONB(req.Input)
	}
	schedule.IsActive = req.IsActive

	if err := s.repo.Schedule.Update(execCtx, schedule); err != nil {
		return nil, fmt.Errorf("failed to update schedule: %w", err)
	}

	return s.toScheduleResponse(schedule), nil
}

// DeleteSchedule deletes a schedule
func (s *WorkflowService) DeleteSchedule(ctx interface{}, id string) error {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	return s.repo.Schedule.Delete(execCtx, id)
}

// ListWebhooks lists webhooks for a workflow
func (s *WorkflowService) ListWebhooks(ctx interface{}, workflowID string) ([]*api.WebhookResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	webhooks, err := s.repo.Webhook.GetByWorkflow(execCtx, workflowID)
	if err != nil {
		return nil, fmt.Errorf("failed to list webhooks: %w", err)
	}

	responses := make([]*api.WebhookResponse, len(webhooks))
	for i, wh := range webhooks {
		responses[i] = s.toWebhookResponse(wh)
	}

	return responses, nil
}

// CreateWebhook creates a new webhook
func (s *WorkflowService) CreateWebhook(ctx interface{}, req *api.CreateWebhookRequest, userID string) (*api.WebhookResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	// Generate a random secret
	secret := uuid.New().String()

	webhook := &storage.WorkflowWebhook{
		WorkflowID:  req.WorkflowID,
		Name:        req.Name,
		Description: req.Description,
		Secret:      secret,
		IsActive:    req.IsActive,
		AuthType:    req.AuthType,
		CreatedBy:   userID,
	}

	if err := s.repo.Webhook.Create(execCtx, webhook); err != nil {
		return nil, fmt.Errorf("failed to create webhook: %w", err)
	}

	return s.toWebhookResponse(webhook), nil
}

// GetWebhook gets a webhook by ID
func (s *WorkflowService) GetWebhook(ctx interface{}, id string) (*api.WebhookResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	webhook, err := s.repo.Webhook.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get webhook: %w", err)
	}

	return s.toWebhookResponse(webhook), nil
}

// UpdateWebhook updates a webhook
func (s *WorkflowService) UpdateWebhook(ctx interface{}, id string, req *api.UpdateWebhookRequest) (*api.WebhookResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	webhook, err := s.repo.Webhook.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get webhook: %w", err)
	}

	if req.Name != "" {
		webhook.Name = req.Name
	}
	if req.Description != "" {
		webhook.Description = req.Description
	}
	webhook.IsActive = req.IsActive

	if err := s.repo.Webhook.Update(execCtx, webhook); err != nil {
		return nil, fmt.Errorf("failed to update webhook: %w", err)
	}

	return s.toWebhookResponse(webhook), nil
}

// DeleteWebhook deletes a webhook
func (s *WorkflowService) DeleteWebhook(ctx interface{}, id string) error {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	return s.repo.Webhook.Delete(execCtx, id)
}

// RegenerateWebhookSecret regenerates the webhook secret
func (s *WorkflowService) RegenerateWebhookSecret(ctx interface{}, id string) (string, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	webhook, err := s.repo.Webhook.GetByID(execCtx, id)
	if err != nil {
		return "", fmt.Errorf("failed to get webhook: %w", err)
	}

	newSecret := uuid.New().String()
	webhook.Secret = newSecret

	if err := s.repo.Webhook.Update(execCtx, webhook); err != nil {
		return "", fmt.Errorf("failed to update webhook: %w", err)
	}

	return newSecret, nil
}

// ListTemplates lists workflow templates
func (s *WorkflowService) ListTemplates(ctx interface{}, filter *api.ListTemplatesRequest) ([]*api.TemplateResponse, int64, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	storageFilter := storage.TemplateFilter{
		Category:  filter.Category,
		Search:    filter.Search,
		Page:      filter.Page,
		PageSize:  filter.PageSize,
		SortBy:    filter.SortBy,
		SortOrder: filter.SortOrder,
	}

	if filter.IsBuiltin != nil {
		storageFilter.IsBuiltin = filter.IsBuiltin
	}
	if filter.IsPublic != nil {
		storageFilter.IsPublic = filter.IsPublic
	}

	templates, total, err := s.repo.Template.List(execCtx, storageFilter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list templates: %w", err)
	}

	responses := make([]*api.TemplateResponse, len(templates))
	for i, tpl := range templates {
		responses[i] = s.toTemplateResponse(tpl)
	}

	return responses, total, nil
}

// GetTemplate gets a workflow template by ID
func (s *WorkflowService) GetTemplate(ctx interface{}, id string) (*api.TemplateResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	tpl, err := s.repo.Template.GetByID(execCtx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	return s.toTemplateResponse(tpl), nil
}

// ListWorkflowVersions lists all versions of a workflow
func (s *WorkflowService) ListWorkflowVersions(ctx interface{}, workflowID string) ([]*api.WorkflowVersionResponse, int64, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	versions, err := s.repo.WorkflowVersion.ListByWorkflow(execCtx, workflowID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list workflow versions: %w", err)
	}

	responses := make([]*api.WorkflowVersionResponse, len(versions))
	for i, v := range versions {
		responses[i] = s.toVersionResponse(v)
	}

	return responses, int64(len(versions)), nil
}

// CreateWorkflowVersion creates a new version snapshot of a workflow
func (s *WorkflowService) CreateWorkflowVersion(ctx interface{}, workflowID string, createdBy string, changeLog string) (*api.WorkflowVersionResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	if _, err := uuid.Parse(createdBy); err != nil {
		createdBy = uuid.NewSHA1(uuid.NameSpaceOID, []byte(createdBy)).String()
	}

	wf, err := s.repo.Workflow.GetByID(execCtx, workflowID)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow: %w", err)
	}

	version := &storage.WorkflowVersion{
		WorkflowID: workflowID,
		Version:    wf.Version + 1,
		Nodes:      wf.Nodes,
		Edges:      wf.Edges,
		Variables:  wf.Variables,
		ChangeLog:  changeLog,
		CreatedBy:  createdBy,
		CreatedAt:  time.Now(),
	}

	if err := s.repo.WorkflowVersion.Create(execCtx, version); err != nil {
		return nil, fmt.Errorf("failed to create version: %w", err)
	}

	if err := s.repo.Workflow.IncrementVersion(execCtx, workflowID); err != nil {
		return nil, fmt.Errorf("failed to increment workflow version: %w", err)
	}

	return s.toVersionResponse(version), nil
}

// RestoreWorkflowVersion restores a workflow to a specific version
func (s *WorkflowService) RestoreWorkflowVersion(ctx interface{}, workflowID string, versionID string) error {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	v, err := s.repo.WorkflowVersion.GetByID(execCtx, versionID)
	if err != nil {
		return fmt.Errorf("failed to get version: %w", err)
	}

	if v.WorkflowID != workflowID {
		return fmt.Errorf("version does not belong to workflow")
	}

	wf, err := s.repo.Workflow.GetByID(execCtx, workflowID)
	if err != nil {
		return fmt.Errorf("failed to get workflow: %w", err)
	}

	wf.Nodes = v.Nodes
	wf.Edges = v.Edges
	wf.Variables = v.Variables
	wf.Version = v.Version
	wf.UpdatedAt = time.Now()

	if err := s.repo.Workflow.Update(execCtx, wf); err != nil {
		return fmt.Errorf("failed to restore workflow version: %w", err)
	}

	return nil
}

// PublishWorkflow publishes a workflow (changes status from draft to active)
func (s *WorkflowService) PublishWorkflow(ctx interface{}, id string) error {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	return s.repo.Workflow.Publish(execCtx, id)
}

// CloneWorkflow clones a workflow
func (s *WorkflowService) CloneWorkflow(ctx interface{}, id string, newName string, ownerID string) (*api.WorkflowResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	if _, err := uuid.Parse(ownerID); err != nil {
		ownerID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(ownerID)).String()
	}

	cloned, err := s.repo.Workflow.Clone(execCtx, id, newName, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to clone workflow: %w", err)
	}

	return s.toWorkflowResponse(cloned), nil
}

// InstallTemplateAsWorkflow creates a new workflow from a template
func (s *WorkflowService) InstallTemplateAsWorkflow(ctx interface{}, templateID string, userID string) (*api.WorkflowResponse, error) {
	execCtx, ok := ctx.(context.Context)
	if !ok {
		execCtx = context.Background()
	}

	if _, err := uuid.Parse(userID); err != nil {
		userID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(userID)).String()
	}

	tpl, err := s.repo.Template.GetByID(execCtx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	wf := &storage.Workflow{
		Name:        tpl.Name,
		Description: tpl.Description,
		Version:     1,
		Nodes:       tpl.Nodes,
		Edges:       tpl.Edges,
		Variables:   tpl.Variables,
		OwnerID:     userID,
		Status:      storage.WorkflowStatusDraft,
		Category:    tpl.Category,
		Tags:        tpl.Tags,
		IsPublic:    false,
	}

	if err := s.repo.Workflow.Create(execCtx, wf); err != nil {
		return nil, fmt.Errorf("failed to create workflow from template: %w", err)
	}

	if err := s.repo.Template.IncrementUsage(execCtx, templateID); err != nil {
		// Non-fatal: log and continue
		_ = err
	}

	return s.toWorkflowResponse(wf), nil
}

func (s *WorkflowService) toVersionResponse(v *storage.WorkflowVersion) *api.WorkflowVersionResponse {
	resp := &api.WorkflowVersionResponse{
		ID:         v.ID,
		WorkflowID: v.WorkflowID,
		Version:    v.Version,
		ChangeLog:  v.ChangeLog,
		CreatedBy:  v.CreatedBy,
		CreatedAt:  v.CreatedAt,
	}

	if v.Nodes != nil {
		nodes := make([]api.NodeDTO, len(v.Nodes))
		for i, n := range v.Nodes {
			node := api.NodeDTO{
				ID:   getString(n, "id"),
				Type: getString(n, "type"),
				Name: getString(n, "name"),
			}
			if pos, ok := n["position"].(map[string]interface{}); ok {
				if x, ok := pos["x"].(float64); ok {
					node.Position.X = x
				}
				if y, ok := pos["y"].(float64); ok {
					node.Position.Y = y
				}
			}
			if cfg, ok := n["config"].(map[string]interface{}); ok {
				node.Config = cfg
			}
			nodes[i] = node
		}
		resp.Nodes = nodes
	}

	if v.Edges != nil {
		edges := make([]api.EdgeDTO, len(v.Edges))
		for i, e := range v.Edges {
			edges[i] = api.EdgeDTO{
				ID:           getString(e, "id"),
				Source:       getString(e, "source"),
				Target:       getString(e, "target"),
				SourceHandle: getString(e, "source_handle"),
				TargetHandle: getString(e, "target_handle"),
			}
		}
		resp.Edges = edges
	}

	if v.Variables != nil {
		resp.Variables = map[string]interface{}(v.Variables)
	}

	return resp
}

// Helper method to convert storage schedule to response
func (s *WorkflowService) toScheduleResponse(sch *storage.WorkflowSchedule) *api.ScheduleResponse {
	resp := &api.ScheduleResponse{
		ID:             sch.ID,
		WorkflowID:     sch.WorkflowID,
		Name:           sch.Name,
		Description:    sch.Description,
		CronExpression: sch.CronExpression,
		Timezone:       sch.Timezone,
		IsActive:       sch.IsActive,
		RunCount:       sch.RunCount,
		CreatedBy:      sch.CreatedBy,
		CreatedAt:      sch.CreatedAt,
		UpdatedAt:      sch.UpdatedAt,
	}

	if sch.Input != nil {
		resp.Input = map[string]interface{}(sch.Input)
	}
	if sch.LastRunAt != nil {
		resp.LastRunAt = sch.LastRunAt
	}
	if sch.NextRunAt != nil {
		resp.NextRunAt = sch.NextRunAt
	}

	return resp
}

// Helper method to convert storage webhook to response
func (s *WorkflowService) toWebhookResponse(wh *storage.WorkflowWebhook) *api.WebhookResponse {
	resp := &api.WebhookResponse{
		ID:          wh.ID,
		WorkflowID:  wh.WorkflowID,
		Name:        wh.Name,
		Description: wh.Description,
		IsActive:    wh.IsActive,
		AuthType:    wh.AuthType,
		RunCount:    wh.RunCount,
		CreatedBy:   wh.CreatedBy,
		CreatedAt:   wh.CreatedAt,
		UpdatedAt:   wh.UpdatedAt,
	}

	if wh.LastRunAt != nil {
		resp.LastRunAt = wh.LastRunAt
	}

	return resp
}

// Helper method to convert storage template to response
func (s *WorkflowService) toTemplateResponse(tpl *storage.WorkflowTemplate) *api.TemplateResponse {
	// Convert nodes
	nodes := make([]api.NodeDTO, len(tpl.Nodes))
	for i, n := range tpl.Nodes {
		node := api.NodeDTO{
			ID:   getString(n, "id"),
			Type: getString(n, "type"),
			Name: getString(n, "name"),
		}
		if pos, ok := n["position"].(map[string]interface{}); ok {
			if x, ok := pos["x"].(float64); ok {
				node.Position.X = x
			}
			if y, ok := pos["y"].(float64); ok {
				node.Position.Y = y
			}
		}
		if cfg, ok := n["config"].(map[string]interface{}); ok {
			node.Config = cfg
		}
		nodes[i] = node
	}

	// Convert edges
	edges := make([]api.EdgeDTO, len(tpl.Edges))
	for i, e := range tpl.Edges {
		edges[i] = api.EdgeDTO{
			ID:           getString(e, "id"),
			Source:       getString(e, "source"),
			Target:       getString(e, "target"),
			SourceHandle: getString(e, "source_handle"),
			TargetHandle: getString(e, "target_handle"),
			Condition:    getString(e, "condition"),
			Label:        getString(e, "label"),
		}
	}

	// Convert tags
	tags := []string{}
	for _, t := range tpl.Tags {
		if tag, ok := t["tag"].(string); ok {
			tags = append(tags, tag)
		}
	}

	return &api.TemplateResponse{
		ID:          tpl.ID,
		Name:        tpl.Name,
		Description: tpl.Description,
		Category:    tpl.Category,
		Nodes:       nodes,
		Edges:       edges,
		Icon:        tpl.Icon,
		IsBuiltin:   tpl.IsBuiltin,
		IsPublic:    tpl.IsPublic,
		Tags:        tags,
		AuthorID:    tpl.AuthorID,
		UsageCount:  tpl.UsageCount,
		Rating:      tpl.Rating,
		CreatedAt:   tpl.CreatedAt,
		UpdatedAt:   tpl.UpdatedAt,
	}
}
