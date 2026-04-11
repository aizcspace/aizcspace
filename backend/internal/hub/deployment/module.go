// Package deployment provides agent deployment service module
package deployment

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"k8s.io/client-go/kubernetes"
)

// Module represents the deployment module
type Module struct {
	db                *gorm.DB
	repo              *Repository
	service           *Service
	handler           *Handler
	harvestController DeploymentController
	k8sController     DeploymentController
	edgeController    DeploymentController
}

// Config represents module configuration
type Config struct {
	DB                *gorm.DB
	HarvestClient     HarvestClient
	K8sClient         kubernetes.Interface
	K8sNamespace      string
	EdgeClient        EdgeClient
}

// NewModule creates a new deployment module
func NewModule(cfg *Config) (*Module, error) {
	if cfg.DB == nil {
		return nil, fmt.Errorf("database connection is required")
	}

	// Create repository
	repo := NewRepository(cfg.DB)

	// Create controllers
	var harvestController DeploymentController
	if cfg.HarvestClient != nil {
		harvestController = NewHarvestController(cfg.HarvestClient)
	}

	var k8sController DeploymentController
	if cfg.K8sClient != nil {
		namespace := cfg.K8sNamespace
		if namespace == "" {
			namespace = "default"
		}
		k8sController = NewK8sController(cfg.K8sClient, namespace)
	}

	var edgeController DeploymentController
	if cfg.EdgeClient != nil {
		edgeController = NewEdgeController(cfg.EdgeClient)
	}

	// Create service
	service := NewService(repo, harvestController, k8sController, edgeController)

	// Create handler
	handler := NewHandler(service)

	return &Module{
		db:                cfg.DB,
		repo:              repo,
		service:           service,
		handler:           handler,
		harvestController: harvestController,
		k8sController:     k8sController,
		edgeController:    edgeController,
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

// GetControllers returns the deployment controllers
func (m *Module) GetControllers() (harvest, k8s, edge DeploymentController) {
	return m.harvestController, m.k8sController, m.edgeController
}

// Close cleans up module resources
func (m *Module) Close() error {
	// Cleanup if needed
	return nil
}
