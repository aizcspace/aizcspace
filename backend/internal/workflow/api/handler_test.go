// Package api provides HTTP API tests for the workflow module
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockWorkflowService 模拟工作流服务
type MockWorkflowService struct {
	mock.Mock
}

func (m *MockWorkflowService) CreateWorkflow(ctx interface{}, userID string, req *CreateWorkflowRequest) (*WorkflowResponse, error) {
	args := m.Called(ctx, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkflowResponse), args.Error(1)
}

func (m *MockWorkflowService) GetWorkflow(ctx interface{}, id string) (*WorkflowResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkflowResponse), args.Error(1)
}

func (m *MockWorkflowService) UpdateWorkflow(ctx interface{}, id string, req *UpdateWorkflowRequest) (*WorkflowResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkflowResponse), args.Error(1)
}

func (m *MockWorkflowService) DeleteWorkflow(ctx interface{}, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockWorkflowService) ListWorkflows(ctx interface{}, filter *ListWorkflowsRequest) ([]*WorkflowResponse, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*WorkflowResponse), args.Get(1).(int64), args.Error(2)
}

func (m *MockWorkflowService) ExecuteWorkflow(ctx interface{}, id string, req *ExecuteWorkflowRequest, userID string) (*ExecuteWorkflowResponse, error) {
	args := m.Called(ctx, id, req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ExecuteWorkflowResponse), args.Error(1)
}

func (m *MockWorkflowService) GetRun(ctx interface{}, runID string) (*WorkflowRunResponse, error) {
	args := m.Called(ctx, runID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkflowRunResponse), args.Error(1)
}

func (m *MockWorkflowService) CancelRun(ctx interface{}, runID string, reason string) error {
	args := m.Called(ctx, runID, reason)
	return args.Error(0)
}

func (m *MockWorkflowService) ListRuns(ctx interface{}, workflowID string, filter *ListRunsRequest) ([]*WorkflowRunResponse, int64, error) {
	args := m.Called(ctx, workflowID, filter)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]*WorkflowRunResponse), args.Get(1).(int64), args.Error(2)
}

func (m *MockWorkflowService) GetRunLogs(ctx interface{}, runID string, nodeID string, level string, limit int) ([]*WorkflowLogResponse, error) {
	args := m.Called(ctx, runID, nodeID, level, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*WorkflowLogResponse), args.Error(1)
}

func (m *MockWorkflowService) GenerateWorkflow(ctx interface{}, req *GenerateWorkflowRequest, userID string) (*GenerateWorkflowResponse, error) {
	args := m.Called(ctx, req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GenerateWorkflowResponse), args.Error(1)
}

func (m *MockWorkflowService) ValidateWorkflow(ctx interface{}, req *ValidateWorkflowRequest) (*ValidateWorkflowResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ValidateWorkflowResponse), args.Error(1)
}

func (m *MockWorkflowService) GetNodeTypes() []NodeTypeCategoryResponse {
	args := m.Called()
	return args.Get(0).([]NodeTypeCategoryResponse)
}

func (m *MockWorkflowService) GetNodeTypeSchema(nodeType string) (map[string]interface{}, error) {
	args := m.Called(nodeType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockWorkflowService) CloneWorkflow(ctx interface{}, id string, newName string, ownerID string) (*WorkflowResponse, error) {
	args := m.Called(ctx, id, newName, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkflowResponse), args.Error(1)
}

func (m *MockWorkflowService) CreateSchedule(ctx interface{}, req *CreateScheduleRequest, userID string) (*ScheduleResponse, error) {
	args := m.Called(ctx, req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ScheduleResponse), args.Error(1)
}

func (m *MockWorkflowService) CreateWebhook(ctx interface{}, req *CreateWebhookRequest, userID string) (*WebhookResponse, error) {
	args := m.Called(ctx, req, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WebhookResponse), args.Error(1)
}

func (m *MockWorkflowService) ListSchedules(ctx interface{}, workflowID string, page, pageSize int) ([]*ScheduleResponse, int64, error) {
	args := m.Called(ctx, workflowID, page, pageSize)
	return args.Get(0).([]*ScheduleResponse), args.Get(1).(int64), args.Error(2)
}

func (m *MockWorkflowService) GetSchedule(ctx interface{}, id string) (*ScheduleResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ScheduleResponse), args.Error(1)
}

func (m *MockWorkflowService) UpdateSchedule(ctx interface{}, id string, req *UpdateScheduleRequest) (*ScheduleResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ScheduleResponse), args.Error(1)
}

func (m *MockWorkflowService) DeleteSchedule(ctx interface{}, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockWorkflowService) ListWebhooks(ctx interface{}, workflowID string) ([]*WebhookResponse, error) {
	args := m.Called(ctx, workflowID)
	return args.Get(0).([]*WebhookResponse), args.Error(1)
}

func (m *MockWorkflowService) GetWebhook(ctx interface{}, id string) (*WebhookResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WebhookResponse), args.Error(1)
}

func (m *MockWorkflowService) UpdateWebhook(ctx interface{}, id string, req *UpdateWebhookRequest) (*WebhookResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WebhookResponse), args.Error(1)
}

func (m *MockWorkflowService) DeleteWebhook(ctx interface{}, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockWorkflowService) RegenerateWebhookSecret(ctx interface{}, id string) (string, error) {
	args := m.Called(ctx, id)
	return args.String(0), args.Error(1)
}

func (m *MockWorkflowService) ListTemplates(ctx interface{}, filter *ListTemplatesRequest) ([]*TemplateResponse, int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*TemplateResponse), args.Get(1).(int64), args.Error(2)
}

func (m *MockWorkflowService) GetTemplate(ctx interface{}, id string) (*TemplateResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*TemplateResponse), args.Error(1)
}

func (m *MockWorkflowService) ListWorkflowVersions(ctx interface{}, workflowID string) ([]*WorkflowVersionResponse, int64, error) {
	args := m.Called(ctx, workflowID)
	return args.Get(0).([]*WorkflowVersionResponse), args.Get(1).(int64), args.Error(2)
}

func (m *MockWorkflowService) CreateWorkflowVersion(ctx interface{}, workflowID string, createdBy string, changeLog string) (*WorkflowVersionResponse, error) {
	args := m.Called(ctx, workflowID, createdBy, changeLog)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkflowVersionResponse), args.Error(1)
}

func (m *MockWorkflowService) RestoreWorkflowVersion(ctx interface{}, workflowID string, versionID string) error {
	args := m.Called(ctx, workflowID, versionID)
	return args.Error(0)
}

func (m *MockWorkflowService) PublishWorkflow(ctx interface{}, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockWorkflowService) InstallTemplateAsWorkflow(ctx interface{}, templateID string, userID string) (*WorkflowResponse, error) {
	args := m.Called(ctx, templateID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkflowResponse), args.Error(1)
}

// setupTestRouter 设置测试路由
func setupTestRouter(mockService *MockWorkflowService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewWorkflowHandler(mockService)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ContextKeyUserID), "test-user-id")
		c.Set(string(ContextKeyUserRoles), []string{"user"})
		c.Next()
	})

	v1 := router.Group("/api/v1")
	{
		handler.RegisterRoutes(v1)
	}

	return router
}

func TestCreateWorkflow(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	tests := []struct {
		name       string
		request    CreateWorkflowRequest
		mockSetup  func()
		expectCode int
		expectResp func(t *testing.T, resp *httptest.ResponseRecorder)
	}{
		{
			name: "success",
			request: CreateWorkflowRequest{
				Name:        "Test Workflow",
				Description: "Test Description",
				Nodes: []NodeDTO{
					{ID: "node-1", Type: "start", Name: "Start"},
					{ID: "node-2", Type: "end", Name: "End"},
				},
				Edges: []EdgeDTO{
					{ID: "edge-1", Source: "node-1", Target: "node-2"},
				},
			},
			mockSetup: func() {
				mockService.On("CreateWorkflow", mock.Anything, "test-user-id", mock.AnythingOfType("*api.CreateWorkflowRequest")).
					Return(&WorkflowResponse{
						ID:          "wf-123",
						Name:        "Test Workflow",
						Description: "Test Description",
						Version:     1,
						Status:      "active",
						Nodes: []NodeDTO{
							{ID: "node-1", Type: "start", Name: "Start"},
							{ID: "node-2", Type: "end", Name: "End"},
						},
						Edges: []EdgeDTO{
							{ID: "edge-1", Source: "node-1", Target: "node-2"},
						},
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
						CreatedBy: "test-user-id",
					}, nil).Once()
			},
			expectCode: http.StatusCreated,
			expectResp: func(t *testing.T, resp *httptest.ResponseRecorder) {
				var result Response
				err := json.Unmarshal(resp.Body.Bytes(), &result)
				assert.NoError(t, err)
				assert.Equal(t, CodeSuccess, result.Code)
				assert.Equal(t, "success", result.Message)

				data, _ := json.Marshal(result.Data)
				var workflow WorkflowResponse
				json.Unmarshal(data, &workflow)
				assert.Equal(t, "wf-123", workflow.ID)
				assert.Equal(t, "Test Workflow", workflow.Name)
			},
		},
		{
			name: "invalid request - missing name",
			request: CreateWorkflowRequest{
				Description: "Test Description",
				Nodes: []NodeDTO{
					{ID: "node-1", Type: "start", Name: "Start"},
					{ID: "node-2", Type: "end", Name: "End"},
				},
				Edges: []EdgeDTO{
					{ID: "edge-1", Source: "node-1", Target: "node-2"},
				},
			},
			mockSetup:  func() {},
			expectCode: http.StatusBadRequest,
			expectResp: func(t *testing.T, resp *httptest.ResponseRecorder) {
				var result Response
				err := json.Unmarshal(resp.Body.Bytes(), &result)
				assert.NoError(t, err)
				assert.Equal(t, CodeBadRequest, result.Code)
			},
		},
		{
			name: "service error",
			request: CreateWorkflowRequest{
				Name: "Test Workflow",
				Nodes: []NodeDTO{
					{ID: "node-1", Type: "start", Name: "Start"},
					{ID: "node-2", Type: "end", Name: "End"},
				},
				Edges: []EdgeDTO{
					{ID: "edge-1", Source: "node-1", Target: "node-2"},
				},
			},
			mockSetup: func() {
				mockService.On("CreateWorkflow", mock.Anything, "test-user-id", mock.AnythingOfType("*api.CreateWorkflowRequest")).
					Return(nil, errors.New("database error")).Once()
			},
			expectCode: http.StatusInternalServerError,
			expectResp: func(t *testing.T, resp *httptest.ResponseRecorder) {
				var result Response
				err := json.Unmarshal(resp.Body.Bytes(), &result)
				assert.NoError(t, err)
				assert.Equal(t, CodeInternalError, result.Code)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			body, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/workflows", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectCode, resp.Code)
			tt.expectResp(t, resp)

			mockService.AssertExpectations(t)
		})
	}
}

func TestGetWorkflow(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	tests := []struct {
		name       string
		workflowID string
		mockSetup  func()
		expectCode int
	}{
		{
			name:       "success",
			workflowID: "wf-123",
			mockSetup: func() {
				mockService.On("GetWorkflow", mock.Anything, "wf-123").
					Return(&WorkflowResponse{
						ID:   "wf-123",
						Name: "Test Workflow",
					}, nil).Once()
			},
			expectCode: http.StatusOK,
		},
		{
			name:       "not found",
			workflowID: "wf-notfound",
			mockSetup: func() {
				mockService.On("GetWorkflow", mock.Anything, "wf-notfound").
					Return(nil, errors.New("workflow not found")).Once()
			},
			expectCode: http.StatusNotFound,
		},
		{
			name:       "missing id",
			workflowID: "",
			mockSetup:  func() {},
			expectCode: http.StatusMovedPermanently, // 301 redirect for trailing slash
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req, _ := http.NewRequest(http.MethodGet, "/api/v1/workflows/"+tt.workflowID, nil)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectCode, resp.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestDeleteWorkflow(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	tests := []struct {
		name       string
		workflowID string
		mockSetup  func()
		expectCode int
	}{
		{
			name:       "success",
			workflowID: "wf-123",
			mockSetup: func() {
				mockService.On("DeleteWorkflow", mock.Anything, "wf-123").
					Return(nil).Once()
			},
			expectCode: http.StatusNoContent,
		},
		{
			name:       "not found",
			workflowID: "wf-notfound",
			mockSetup: func() {
				mockService.On("DeleteWorkflow", mock.Anything, "wf-notfound").
					Return(errors.New("workflow not found")).Once()
			},
			expectCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req, _ := http.NewRequest(http.MethodDelete, "/api/v1/workflows/"+tt.workflowID, nil)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectCode, resp.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestExecuteWorkflow(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	tests := []struct {
		name       string
		workflowID string
		request    ExecuteWorkflowRequest
		mockSetup  func()
		expectCode int
	}{
		{
			name:       "success - async mode",
			workflowID: "wf-123",
			request: ExecuteWorkflowRequest{
				Mode: "async",
				Variables: map[string]interface{}{
					"input": "test",
				},
			},
			mockSetup: func() {
				mockService.On("ExecuteWorkflow", mock.Anything, "wf-123", mock.AnythingOfType("*api.ExecuteWorkflowRequest"), "test-user-id").
					Return(&ExecuteWorkflowResponse{
						RunID:     "run-456",
						Status:    "running",
						Message:   "Workflow execution started",
						StartedAt: time.Now(),
					}, nil).Once()
			},
			expectCode: http.StatusAccepted,
		},
		{
			name:       "workflow not found",
			workflowID: "wf-notfound",
			request: ExecuteWorkflowRequest{
				Mode: "async",
			},
			mockSetup: func() {
				mockService.On("ExecuteWorkflow", mock.Anything, "wf-notfound", mock.AnythingOfType("*api.ExecuteWorkflowRequest"), "test-user-id").
					Return(nil, errors.New("workflow not found")).Once()
			},
			expectCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			body, _ := json.Marshal(tt.request)
			req, _ := http.NewRequest(http.MethodPost, "/api/v1/workflows/"+tt.workflowID+"/execute", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			assert.Equal(t, tt.expectCode, resp.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestGenerateWorkflow(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	request := GenerateWorkflowRequest{
		Prompt: "Create a workflow that fetches data from an API and sends it to Slack",
		Name:   "API to Slack Workflow",
		Tags:   []string{"automation", "slack"},
	}

	mockService.On("GenerateWorkflow", mock.Anything, mock.AnythingOfType("*api.GenerateWorkflowRequest"), "test-user-id").
		Return(&GenerateWorkflowResponse{
			Workflow: WorkflowResponse{
				ID:   "wf-generated",
				Name: "API to Slack Workflow",
				Nodes: []NodeDTO{
					{ID: "node-1", Type: "api.http.get", Name: "Fetch Data"},
					{ID: "node-2", Type: "api.slack.chatPost", Name: "Send to Slack"},
				},
				Edges: []EdgeDTO{
					{ID: "edge-1", Source: "node-1", Target: "node-2"},
				},
			},
			GeneratedBy: "llm",
			Confidence:  0.95,
			Explanation: "This workflow fetches data from an API and sends it to a Slack channel",
		}, nil).Once()

	body, _ := json.Marshal(request)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/workflows/generate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusCreated, resp.Code)

	var result Response
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, CodeSuccess, result.Code)

	data, _ := json.Marshal(result.Data)
	var genResp GenerateWorkflowResponse
	json.Unmarshal(data, &genResp)
	assert.Equal(t, "wf-generated", genResp.Workflow.ID)
	assert.Equal(t, 0.95, genResp.Confidence)

	mockService.AssertExpectations(t)
}

func TestValidateWorkflow(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	request := ValidateWorkflowRequest{
		Nodes: []NodeDTO{
			{ID: "node-1", Type: "start", Name: "Start"},
			{ID: "node-2", Type: "end", Name: "End"},
		},
		Edges: []EdgeDTO{
			{ID: "edge-1", Source: "node-1", Target: "node-2"},
		},
	}

	mockService.On("ValidateWorkflow", mock.Anything, mock.AnythingOfType("*api.ValidateWorkflowRequest")).
		Return(&ValidateWorkflowResponse{
			Valid:    true,
			Errors:   []ValidationErrorDTO{},
			Warnings: []ValidationErrorDTO{},
		}, nil).Once()

	body, _ := json.Marshal(request)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/workflows/validate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var result Response
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, CodeSuccess, result.Code)

	data, _ := json.Marshal(result.Data)
	var valResp ValidateWorkflowResponse
	json.Unmarshal(data, &valResp)
	assert.True(t, valResp.Valid)

	mockService.AssertExpectations(t)
}

func TestGetNodeTypes(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	mockService.On("GetNodeTypes").Return([]NodeTypeCategoryResponse{
		{
			Key:     "r2r",
			LabelZh: "R2R节点",
			LabelEn: "R2R Nodes",
			NodeTypes: []NodeTypeResponse{
				{
					Key:     "r2r.search",
					Type:    "r2r.search",
					LabelZh: "R2R · 检索",
					LabelEn: "R2R · Search",
					Icon:    "task",
				},
			},
		},
	}).Once()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/nodes/types", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var result Response
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, CodeSuccess, result.Code)

	data, _ := json.Marshal(result.Data)
	var categories []NodeTypeCategoryResponse
	json.Unmarshal(data, &categories)
	assert.Len(t, categories, 1)
	assert.Equal(t, "r2r", categories[0].Key)

	mockService.AssertExpectations(t)
}

func TestListWorkflows(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	mockService.On("ListWorkflows", mock.Anything, mock.AnythingOfType("*api.ListWorkflowsRequest")).
		Return([]*WorkflowResponse{
			{ID: "wf-1", Name: "Workflow 1"},
			{ID: "wf-2", Name: "Workflow 2"},
		}, int64(2), nil).Once()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/workflows?page=1&page_size=20", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var result PagedResponse
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, CodeSuccess, result.Code)
	assert.Equal(t, int64(2), result.Meta.Total)

	mockService.AssertExpectations(t)
}

func TestGetRun(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	mockService.On("GetRun", mock.Anything, "run-123").
		Return(&WorkflowRunResponse{
			ID:         "run-123",
			WorkflowID: "wf-123",
			Status:     "completed",
			StartedAt:  time.Now(),
		}, nil).Once()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/runs/run-123", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var result Response
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, CodeSuccess, result.Code)

	mockService.AssertExpectations(t)
}

func TestCancelRun(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	mockService.On("CancelRun", mock.Anything, "run-123", "user cancelled").
		Return(nil).Once()

	body, _ := json.Marshal(CancelRunRequest{Reason: "user cancelled"})
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/runs/run-123/cancel", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var result Response
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, CodeSuccess, result.Code)

	mockService.AssertExpectations(t)
}

func TestGetRunLogs(t *testing.T) {
	mockService := new(MockWorkflowService)
	router := setupTestRouter(mockService)

	mockService.On("GetRunLogs", mock.Anything, "run-123", "", "", 100).
		Return([]*WorkflowLogResponse{
			{
				ID:        "log-1",
				RunID:     "run-123",
				Level:     "info",
				Message:   "Workflow started",
				Timestamp: time.Now(),
			},
		}, nil).Once()

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/runs/run-123/logs", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	var result Response
	err := json.Unmarshal(resp.Body.Bytes(), &result)
	assert.NoError(t, err)
	assert.Equal(t, CodeSuccess, result.Code)

	mockService.AssertExpectations(t)
}
