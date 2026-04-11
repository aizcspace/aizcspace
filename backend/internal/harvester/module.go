// Package harvester provides Harvester HCI integration for VM management
package harvester

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/harvester/client"
	"gaas-platform/backend/internal/harvester/repository"
	"gaas-platform/backend/internal/harvester/service"
	"gaas-platform/backend/internal/harvester/types"
)

// Module represents the harvester module
type Module struct {
	db          *gorm.DB
	logger      *slog.Logger
	vmService   *service.VMService
	handler     *Handler
}

// Config holds the harvester module configuration
type Config struct {
	DB          *gorm.DB
	Logger      *slog.Logger
	KubeConfig  string // Path to kubeconfig file
	Namespace   string // Default namespace for VMs
}

// NewModule creates a new harvester module
func NewModule(cfg *Config) (*Module, error) {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.Namespace == "" {
		cfg.Namespace = "default"
	}

	// Auto-migrate database tables
	if err := cfg.DB.AutoMigrate(
		&types.VM{},
		&types.Volume{},
		&types.Network{},
		&types.Image{},
	); err != nil {
		return nil, err
	}

	// Create repositories
	vmRepo := repository.NewGormVMRepository(cfg.DB)
	volumeRepo := repository.NewGormVolumeRepository(cfg.DB)
	networkRepo := repository.NewGormNetworkRepository(cfg.DB)
	imageRepo := repository.NewGormImageRepository(cfg.DB)

	repo := &repository.Repository{
		VM:      vmRepo,
		Volume:  volumeRepo,
		Network: networkRepo,
		Image:   imageRepo,
	}

	// Create K8s client
	k8sClient, err := client.NewK8sClient(cfg.KubeConfig, cfg.Logger)
	if err != nil {
		cfg.Logger.Warn("failed to create k8s client, harvester will run in mock mode", "error", err)
		k8sClient = nil
	}

	// Create services
	svc := service.NewService(repo, k8sClient, cfg.Logger)

	// Create handler
	handler := NewHandler(svc, cfg.Logger)

	return &Module{
		db:         cfg.DB,
		logger:     cfg.Logger,
		vmService:  svc.VM,
		handler:    handler,
	}, nil
}

// RegisterRoutes registers harvester routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterRoutes(router)
}

// GetVMService returns the VM service
func (m *Module) GetVMService() *service.VMService {
	return m.vmService
}

// Close closes the module and cleans up resources
func (m *Module) Close() error {
	// Cleanup if needed
	return nil
}
