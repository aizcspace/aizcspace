# GAAS Platform 测试策略

## 测试金字塔

```
       /\
      /  \     E2E 测试 (少量)
     /----\
    /      \   集成测试 (中等)
   /--------\
  /          \ 单元测试 (大量)
 /------------\
```

## 测试目录结构

```
tests/
├── unit/                    # 单元测试
│   ├── workspace/
│   ├── token/
│   ├── billing/
│   └── ...
├── integration/             # 集成测试
│   ├── api/
│   ├── database/
│   └── external/
├── e2e/                     # 端到端测试
│   ├── scenarios/
│   └── fixtures/
├── testdata/                # 测试数据
├── mocks/                   # Mock 实现
└── README.md
```

## 测试规范

### 单元测试

```go
// tests/unit/workspace/workspace_test.go
package workspace

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestWorkspaceService_CreateWorkspace(t *testing.T) {
    // Arrange
    mockRepo := new(MockWorkspaceRepository)
    mockEventBus := new(MockEventBus)
    service := NewWorkspaceService(mockRepo, mockEventBus)

    req := &CreateRequest{
        Name:        "Test Workspace",
        Description: "Test Description",
        UserID:      "user-123",
    }

    mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*Workspace")).Return(nil)
    mockEventBus.On("Publish", mock.Anything, mock.AnythingOfType("*events.WorkspaceCreated")).Return(nil)

    // Act
    workspace, err := service.CreateWorkspace(context.Background(), req)

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, workspace)
    assert.Equal(t, "Test Workspace", workspace.Name)
    mockRepo.AssertExpectations(t)
    mockEventBus.AssertExpectations(t)
}
```

### 集成测试

```go
// tests/integration/api/workspace_api_test.go
package api

import (
    "testing"
    "net/http"
    "net/http/httptest"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/suite"
)

type WorkspaceAPITestSuite struct {
    suite.Suite
    router *gin.Engine
    db     *gorm.DB
}

func (s *WorkspaceAPITestSuite) SetupSuite() {
    // 设置测试数据库
    s.db = setupTestDB()
    s.router = setupTestRouter(s.db)
}

func (s *WorkspaceAPITestSuite) TestCreateWorkspace() {
    // Arrange
    body := `{"name": "Test Workspace", "description": "Test"}`
    req := httptest.NewRequest(http.MethodPost, "/api/v1/workspaces", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+getTestToken())

    w := httptest.NewRecorder()

    // Act
    s.router.ServeHTTP(w, req)

    // Assert
    s.Equal(http.StatusCreated, w.Code)
    s.Contains(w.Body.String(), "Test Workspace")
}

func TestWorkspaceAPITestSuite(t *testing.T) {
    suite.Run(t, new(WorkspaceAPITestSuite))
}
```

### E2E 测试

```go
// tests/e2e/scenarios/workspace_flow_test.go
package scenarios

import (
    "testing"
    "github.com/stretchr/testify/suite"
)

type WorkspaceFlowTestSuite struct {
    suite.Suite
    apiClient *APIClient
}

func (s *WorkspaceFlowTestSuite) SetupSuite() {
    s.apiClient = NewAPIClient(getE2EConfig())
}

func (s *WorkspaceFlowTestSuite) TestCompleteWorkspaceFlow() {
    // 1. 创建用户
    user := s.apiClient.CreateUser("test@example.com", "password")
    s.NotNil(user)

    // 2. 登录
    token := s.apiClient.Login("test@example.com", "password")
    s.NotEmpty(token)

    // 3. 创建钱包
    wallet := s.apiClient.CreateWallet(token)
    s.NotNil(wallet)

    // 4. 创建工作空间
    workspace := s.apiClient.CreateWorkspace(token, "E2E Test Workspace")
    s.NotNil(workspace)

    // 5. 添加 CLI 提供商
    provider := s.apiClient.AddCLIProvider(token, workspace.ID, "claude")
    s.NotNil(provider)

    // 6. 发送请求
    response := s.apiClient.SendChatRequest(token, workspace.ID, "Hello")
    s.NotNil(response)

    // 7. 检查用量记录
    usage := s.apiClient.GetUsage(token, workspace.ID)
    s.Greater(usage.TotalTokens, 0)

    // 8. 检查账单
    invoice := s.apiClient.GetLatestInvoice(token)
    s.NotNil(invoice)
}
```

## 测试覆盖率要求

| 模块 | 单元测试 | 集成测试 | E2E 测试 | 总覆盖率 |
|------|---------|---------|---------|---------|
| Core | 80%+ | 60%+ | 30%+ | 70%+ |
| Token | 85%+ | 70%+ | 40%+ | 75%+ |
| Billing | 85%+ | 70%+ | 40%+ | 75%+ |
| Marketplace | 75%+ | 50%+ | 20%+ | 60%+ |
| Workflow | 70%+ | 50%+ | 20%+ | 55%+ |

## 运行测试

```bash
# 运行所有测试
go test ./...

# 运行单元测试
go test ./tests/unit/...

# 运行集成测试
go test ./tests/integration/... -tags=integration

# 运行 E2E 测试
go test ./tests/e2e/... -tags=e2e

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# 运行特定模块测试
go test ./internal/workspace/...
```

## Mock 实现

```go
// tests/mocks/token_service.go
package mocks

type MockTokenService struct {
    mock.Mock
}

func (m *MockTokenService) GetAIZCBalance(ctx context.Context, address string) (*big.Int, error) {
    args := m.Called(ctx, address)
    return args.Get(0).(*big.Int), args.Error(1)
}

func (m *MockTokenService) TransferAIZC(ctx context.Context, from, to string, amount *big.Int) (string, error) {
    args := m.Called(ctx, from, to, amount)
    return args.String(0), args.Error(1)
}

// ... 其他方法
```

## 测试数据

```go
// tests/testdata/workspaces.go
package testdata

func NewTestWorkspace() *domain.Workspace {
    return &domain.Workspace{
        ID:          uuid.New().String(),
        Name:        "Test Workspace",
        Description: "Test Description",
        OwnerID:     "test-user-id",
        Status:      "active",
        CreatedAt:   time.Now(),
    }
}

func NewTestUser() *domain.User {
    return &domain.User{
        ID:        uuid.New().String(),
        Email:     "test@example.com",
        Username:  "testuser",
        Status:    "active",
        Role:      "user",
        CreatedAt: time.Now(),
    }
}
```

## CI/CD 集成

```yaml
# .github/workflows/test.yml
name: Tests

on: [push, pull_request]

jobs:
  unit-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.22'
      - run: go test ./tests/unit/... -v -race -coverprofile=coverage.out
      - uses: codecov/codecov-action@v3
        with:
          file: ./coverage.out

  integration-tests:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: postgres
      redis:
        image: redis:7
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
      - run: go test ./tests/integration/... -tags=integration -v

  e2e-tests:
    runs-on: ubuntu-latest
    needs: [unit-tests, integration-tests]
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
      - run: docker-compose -f docker-compose.test.yml up -d
      - run: go test ./tests/e2e/... -tags=e2e -v
      - run: docker-compose -f docker-compose.test.yml down
```
