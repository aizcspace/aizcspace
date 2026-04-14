// Package tool provides Hub tool marketplace module
package tool

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the tool marketplace module
type Module struct {
	db              *gorm.DB
	repo            *Repository
	service         *Service
	executionSvc    *ExecutionService
	handler         *Handler
	harvestClient   HarvestClient
	k8sClient       K8sClient
	localExecutor   LocalExecutor
}

// Config represents module configuration
type Config struct {
	DB            *gorm.DB
	HubBaseURL    string
	HarvestClient HarvestClient
	K8sClient     K8sClient
	LocalExecutor LocalExecutor
}

// NewModule creates a new tool marketplace module
func NewModule(cfg *Config) (*Module, error) {
	if cfg.DB == nil {
		return nil, fmt.Errorf("database connection is required")
	}

	// Create repository
	repo := NewRepository(cfg.DB)

	// Create execution service
	executionSvc := NewExecutionService(cfg.HarvestClient, cfg.K8sClient, cfg.LocalExecutor)

	// Create service
	service := NewService(repo, executionSvc, cfg.HubBaseURL)

	// Create handler
	handler := NewHandler(service)

	return &Module{
		db:           cfg.DB,
		repo:         repo,
		service:      service,
		executionSvc: executionSvc,
		handler:      handler,
	}, nil
}

// AutoMigrate runs database migrations
func (m *Module) AutoMigrate() error {
	return m.repo.AutoMigrate()
}

// RegisterRoutes registers HTTP routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	m.handler.RegisterRoutes(router, authMiddleware)
}

// GetService returns the service instance
func (m *Module) GetService() *Service {
	return m.service
}

// GetRepository returns the repository instance
func (m *Module) GetRepository() *Repository {
	return m.repo
}

// GetExecutionService returns the execution service instance
func (m *Module) GetExecutionService() *ExecutionService {
	return m.executionSvc
}

// Close cleans up module resources
func (m *Module) Close() error {
	// Cleanup if needed
	return nil
}

// DefaultLocalExecutor provides a default local executor implementation
// This is a placeholder - actual implementation should be provided
func DefaultLocalExecutor() LocalExecutor {
	return &defaultLocalExecutor{}
}

type defaultLocalExecutor struct{}

func (e *defaultLocalExecutor) GetImplementation(toolID string) ToolImplementation {
	return nil
}

func (e *defaultLocalExecutor) ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (e *defaultLocalExecutor) WriteFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

func (e *defaultLocalExecutor) EditFile(path string, oldStr string, newStr string) error {
	content, err := e.ReadFile(path)
	if err != nil {
		return err
	}
	content = strings.Replace(content, oldStr, newStr, -1)
	return e.WriteFile(path, content)
}

func (e *defaultLocalExecutor) FetchURL(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "GAAS-Hub-Tool/1.0")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (e *defaultLocalExecutor) SearchWeb(ctx context.Context, query string) ([]SearchResult, error) {
	// Default implementation returns empty results
	// A real implementation would integrate with a search API
	return []SearchResult{}, nil
}
