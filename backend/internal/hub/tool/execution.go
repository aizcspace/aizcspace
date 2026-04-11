// Package tool provides tool execution service
package tool

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/google/uuid"
)

// ExecutionService handles tool execution
type ExecutionService struct {
	harvestClient HarvestClient
	k8sClient     K8sClient
	localExecutor LocalExecutor
}

// NewExecutionService creates a new execution service
func NewExecutionService(harvest HarvestClient, k8s K8sClient, local LocalExecutor) *ExecutionService {
	return &ExecutionService{
		harvestClient: harvest,
		k8sClient:     k8s,
		localExecutor: local,
	}
}

// Execute executes a tool
func (s *ExecutionService) Execute(
	ctx context.Context,
	tool *Tool,
	params JSONB,
	userID string,
	workspaceID string,
	workbench string,
) (*ToolExecuteResponse, error) {
	startTime := time.Now()

	// Determine execution target
	target := s.determineExecutionTarget(tool, params)

	var result JSONB
	var status ExecutionStatus
	var errMsg string

	switch target {
	case "local":
		result, status, errMsg = s.executeLocal(ctx, tool, params)
	case "harvest":
		result, status, errMsg = s.executeOnHarvest(ctx, tool, params, userID)
	case "kubernetes":
		result, status, errMsg = s.executeOnK8s(ctx, tool, params, userID)
	default:
		result, status, errMsg = s.executeLocal(ctx, tool, params)
	}

	duration := int(time.Since(startTime).Milliseconds())

	return &ToolExecuteResponse{
		ExecutionID: uuid.New().String(),
		Status:      status,
		Result:      result,
		Error:       errMsg,
		DurationMs:  duration,
	}, nil
}

// determineExecutionTarget determines where to execute the tool
func (s *ExecutionService) determineExecutionTarget(tool *Tool, params JSONB) string {
	// Check if params specify a target
	if target, ok := params["_target"].(string); ok {
		return target
	}

	// MCP tools typically run on harvest
	if tool.MCPServerID != "" {
		return "harvest"
	}

	// Workbench specific tools may need harvest
	if tool.Category == ToolCategoryWorkbench {
		return "harvest"
	}

	// Default to local
	return "local"
}

// executeLocal executes a tool locally
func (s *ExecutionService) executeLocal(
	ctx context.Context,
	tool *Tool,
	params JSONB,
) (JSONB, ExecutionStatus, string) {
	// Get tool implementation
	impl := s.localExecutor.GetImplementation(tool.ID)
	if impl == nil {
		// Try to execute by category
		return s.executeByCategory(ctx, tool, params)
	}

	// Execute implementation
	result, err := impl(ctx, params)
	if err != nil {
		return nil, ExecutionStatusFailed, err.Error()
	}

	return result, ExecutionStatusSuccess, ""
}

// executeByCategory executes a tool based on its category
func (s *ExecutionService) executeByCategory(
	ctx context.Context,
	tool *Tool,
	params JSONB,
) (JSONB, ExecutionStatus, string) {
	switch tool.Category {
	case ToolCategoryFile:
		return s.executeFileTool(ctx, tool, params)
	case ToolCategorySearch:
		return s.executeSearchTool(ctx, tool, params)
	case ToolCategoryExecute:
		return s.executeExecTool(ctx, tool, params)
	case ToolCategoryWeb:
		return s.executeWebTool(ctx, tool, params)
	case ToolCategoryCode:
		return s.executeCodeTool(ctx, tool, params)
	default:
		return nil, ExecutionStatusFailed, fmt.Sprintf("unsupported tool category: %s", tool.Category)
	}
}

// executeFileTool executes file operation tools
func (s *ExecutionService) executeFileTool(
	ctx context.Context,
	tool *Tool,
	params JSONB,
) (JSONB, ExecutionStatus, string) {
	operation := tool.Name
	path, _ := params["path"].(string)

	switch operation {
	case "read":
		content, err := s.localExecutor.ReadFile(path)
		if err != nil {
			return nil, ExecutionStatusFailed, err.Error()
		}
		return JSONB{"content": content}, ExecutionStatusSuccess, ""

	case "write":
		content, _ := params["content"].(string)
		err := s.localExecutor.WriteFile(path, content)
		if err != nil {
			return nil, ExecutionStatusFailed, err.Error()
		}
		return JSONB{"success": true}, ExecutionStatusSuccess, ""

	case "edit":
		oldStr, _ := params["old_string"].(string)
		newStr, _ := params["new_string"].(string)
		err := s.localExecutor.EditFile(path, oldStr, newStr)
		if err != nil {
			return nil, ExecutionStatusFailed, err.Error()
		}
		return JSONB{"success": true}, ExecutionStatusSuccess, ""

	default:
		return nil, ExecutionStatusFailed, fmt.Sprintf("unknown file operation: %s", operation)
	}
}

// executeSearchTool executes search tools
func (s *ExecutionService) executeSearchTool(
	ctx context.Context,
	tool *Tool,
	params JSONB,
) (JSONB, ExecutionStatus, string) {
	operation := tool.Name

	switch operation {
	case "grep":
		pattern, _ := params["pattern"].(string)
		path, _ := params["path"].(string)

		cmd := exec.CommandContext(ctx, "grep", "-r", "-n", pattern, path)
		output, err := cmd.CombinedOutput()
		if err != nil && cmd.ProcessState.ExitCode() != 1 {
			return nil, ExecutionStatusFailed, err.Error()
		}
		return JSONB{"matches": string(output)}, ExecutionStatusSuccess, ""

	case "glob":
		pattern, _ := params["pattern"].(string)

		cmd := exec.CommandContext(ctx, "find", ".", "-name", pattern, "-type", "f")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return nil, ExecutionStatusFailed, err.Error()
		}
		return JSONB{"files": string(output)}, ExecutionStatusSuccess, ""

	default:
		return nil, ExecutionStatusFailed, fmt.Sprintf("unknown search operation: %s", operation)
	}
}

// executeExecTool executes execution tools
func (s *ExecutionService) executeExecTool(
	ctx context.Context,
	tool *Tool,
	params JSONB,
) (JSONB, ExecutionStatus, string) {
	command, _ := params["command"].(string)
	cwd, _ := params["cwd"].(string)
	timeout := tool.Timeout
	if timeout == 0 {
		timeout = 60
	}

	// Create context with timeout
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(execCtx, "bash", "-c", command)
	if cwd != "" {
		cmd.Dir = cwd
	}

	output, err := cmd.CombinedOutput()

	if execCtx.Err() == context.DeadlineExceeded {
		return JSONB{"output": string(output)}, ExecutionStatusTimeout, "execution timeout"
	}

	if err != nil {
		return JSONB{"output": string(output)}, ExecutionStatusFailed, err.Error()
	}

	return JSONB{
		"output":   string(output),
		"exitCode": cmd.ProcessState.ExitCode(),
	}, ExecutionStatusSuccess, ""
}

// executeWebTool executes web tools
func (s *ExecutionService) executeWebTool(
	ctx context.Context,
	tool *Tool,
	params JSONB,
) (JSONB, ExecutionStatus, string) {
	operation := tool.Name

	switch operation {
	case "web_fetch":
		url, _ := params["url"].(string)
		content, err := s.localExecutor.FetchURL(ctx, url)
		if err != nil {
			return nil, ExecutionStatusFailed, err.Error()
		}
		return JSONB{"content": content}, ExecutionStatusSuccess, ""

	case "web_search":
		query, _ := params["query"].(string)
		results, err := s.localExecutor.SearchWeb(ctx, query)
		if err != nil {
			return nil, ExecutionStatusFailed, err.Error()
		}
		return JSONB{"results": results}, ExecutionStatusSuccess, ""

	default:
		return nil, ExecutionStatusFailed, fmt.Sprintf("unknown web operation: %s", operation)
	}
}

// executeCodeTool executes code quality tools
func (s *ExecutionService) executeCodeTool(
	ctx context.Context,
	tool *Tool,
	params JSONB,
) (JSONB, ExecutionStatus, string) {
	operation := tool.Name
	path, _ := params["path"].(string)

	switch operation {
	case "ruff_lint":
		cmd := exec.CommandContext(ctx, "ruff", "check", path)
		output, err := cmd.CombinedOutput()
		return JSONB{"output": string(output)}, ExecutionStatusSuccess, err.Error()

	case "black_format":
		cmd := exec.CommandContext(ctx, "black", "--check", path)
		output, err := cmd.CombinedOutput()
		return JSONB{"output": string(output)}, ExecutionStatusSuccess, err.Error()

	case "mypy_check":
		cmd := exec.CommandContext(ctx, "mypy", path)
		output, err := cmd.CombinedOutput()
		return JSONB{"output": string(output)}, ExecutionStatusSuccess, err.Error()

	default:
		return nil, ExecutionStatusFailed, fmt.Sprintf("unknown code operation: %s", operation)
	}
}

// executeOnHarvest executes a tool on Harvest VM
func (s *ExecutionService) executeOnHarvest(
	ctx context.Context,
	tool *Tool,
	params JSONB,
	userID string,
) (JSONB, ExecutionStatus, string) {
	if s.harvestClient == nil {
		return nil, ExecutionStatusFailed, "harvest client not configured"
	}

	// Create execution request
	req := &HarvestExecutionRequest{
		ToolID:      tool.ID,
		ToolName:    tool.Name,
		Category:    string(tool.Category),
		Params:      params,
		UserID:      userID,
		MCPServerID: tool.MCPServerID,
		MCPToolName: tool.MCPToolName,
		Timeout:     tool.Timeout,
	}

	// Send to harvest
	result, err := s.harvestClient.ExecuteTool(ctx, req)
	if err != nil {
		return nil, ExecutionStatusFailed, err.Error()
	}

	return result.Output, ExecutionStatus(result.Status), result.Error
}

// executeOnK8s executes a tool on Kubernetes
func (s *ExecutionService) executeOnK8s(
	ctx context.Context,
	tool *Tool,
	params JSONB,
	userID string,
) (JSONB, ExecutionStatus, string) {
	if s.k8sClient == nil {
		return nil, ExecutionStatusFailed, "kubernetes client not configured"
	}

	// Create job
	job := &K8sJob{
		Name:        fmt.Sprintf("tool-%s-%s", tool.ID, uuid.New().String()[:8]),
		ToolID:      tool.ID,
		ToolName:    tool.Name,
		Params:      params,
		UserID:      userID,
		MCPServerID: tool.MCPServerID,
		MCPToolName: tool.MCPToolName,
		Timeout:     tool.Timeout,
	}

	// Submit job
	result, err := s.k8sClient.ExecuteJob(ctx, job)
	if err != nil {
		return nil, ExecutionStatusFailed, err.Error()
	}

	return result.Output, ExecutionStatus(result.Status), result.Error
}

// Client interfaces

// HarvestClient interface for Harvest integration
type HarvestClient interface {
	ExecuteTool(ctx context.Context, req *HarvestExecutionRequest) (*HarvestExecutionResult, error)
}

// K8sClient interface for Kubernetes integration
type K8sClient interface {
	ExecuteJob(ctx context.Context, job *K8sJob) (*K8sJobResult, error)
}

// LocalExecutor interface for local execution
type LocalExecutor interface {
	GetImplementation(toolID string) ToolImplementation
	ReadFile(path string) (string, error)
	WriteFile(path string, content string) error
	EditFile(path string, oldStr string, newStr string) error
	FetchURL(ctx context.Context, url string) (string, error)
	SearchWeb(ctx context.Context, query string) ([]SearchResult, error)
}

// ToolImplementation is a function that implements a tool
type ToolImplementation func(ctx context.Context, params JSONB) (JSONB, error)

// HarvestExecutionRequest represents a harvest execution request
type HarvestExecutionRequest struct {
	ToolID      string `json:"tool_id"`
	ToolName    string `json:"tool_name"`
	Category    string `json:"category"`
	Params      JSONB  `json:"params"`
	UserID      string `json:"user_id"`
	MCPServerID string `json:"mcp_server_id,omitempty"`
	MCPToolName string `json:"mcp_tool_name,omitempty"`
	Timeout     int    `json:"timeout"`
}

// HarvestExecutionResult represents a harvest execution result
type HarvestExecutionResult struct {
	Output   JSONB  `json:"output"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
	Duration int    `json:"duration_ms"`
}

// K8sJob represents a Kubernetes job
type K8sJob struct {
	Name        string `json:"name"`
	ToolID      string `json:"tool_id"`
	ToolName    string `json:"tool_name"`
	Params      JSONB  `json:"params"`
	UserID      string `json:"user_id"`
	MCPServerID string `json:"mcp_server_id,omitempty"`
	MCPToolName string `json:"mcp_tool_name,omitempty"`
	Timeout     int    `json:"timeout"`
}

// K8sJobResult represents a Kubernetes job result
type K8sJobResult struct {
	Output   JSONB  `json:"output"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
	Duration int    `json:"duration_ms"`
}

// SearchResult represents a web search result
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}
