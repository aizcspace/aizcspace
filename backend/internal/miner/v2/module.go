// Package v2 provides AI TOKEN arbitrage platform (miner center v2)
package v2

import (
	"log/slog"

	"gaas-platform/backend/internal/miner/v2/account"
	"gaas-platform/backend/internal/miner/v2/api"
	"gaas-platform/backend/internal/miner/v2/billing"
	"gaas-platform/backend/internal/miner/v2/deployment"
	"gaas-platform/backend/internal/miner/v2/pricing"
	"gaas-platform/backend/internal/miner/v2/proxy"
	"gaas-platform/backend/internal/miner/v2/registry"
	"gaas-platform/backend/internal/miner/v2/reward"
	"gaas-platform/backend/internal/miner/v2/router"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the miner v2 module
type Module struct {
	AccountManager   *account.Manager
	ProxyPool        *proxy.Pool
	PricingEngine    *pricing.Engine
	RewardService    *reward.Service
	Router           *router.Router
	APIHandler       *api.Handler
	RegistryManager  *registry.Manager
	BillingScheduler *billing.Scheduler
}

// Config holds the miner v2 configuration
type Config struct {
	DB              *gorm.DB
	Logger          *slog.Logger
	EncryptionKey   []byte // AES-256 key for token encryption
	
	ProxyConfig     proxy.PoolConfig
	ProxyManagerConfig proxy.ManagerConfig
	AccountConfig   account.Config
	RouterConfig    router.Config
}

// NewModule creates a new miner v2 module
func NewModule(cfg *Config) (*Module, error) {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	// Initialize account manager
	cfg.AccountConfig.EncryptionKey = cfg.EncryptionKey
	accountManager, err := account.NewManager(&cfg.AccountConfig, cfg.DB, cfg.Logger)
	if err != nil {
		return nil, err
	}

	// Initialize pricing engine
	pricingEngine := pricing.NewEngine(cfg.DB)

	// Initialize proxy pool
	proxyPool, err := proxy.NewPool(&cfg.ProxyConfig, cfg.Logger, cfg.DB)
	if err != nil {
		return nil, err
	}

	// Initialize reward service
	rewardService := reward.NewService(cfg.DB, nil, nil) // TODO: wire token and oracle services

	// Initialize router
	r, err := router.NewRouter(&cfg.RouterConfig, accountManager, proxyPool, cfg.Logger)
	if err != nil {
		return nil, err
	}

	// Initialize MinerPodManager (will use in-cluster config when running in K8S)
	// For now, pass nil - it will be initialized properly in production
	var minerPodMgr api.MinerPodManagerInterface

	// Initialize ModelPricingManager
	modelPricingManager := pricing.NewModelPricingManager(cfg.DB, cfg.Logger)

	// Initialize Registry Manager
	registryManager, err := registry.NewManager(cfg.DB, cfg.Logger, nil)
	if err != nil {
		return nil, err
	}

	// Initialize Billing Scheduler (without payment service and notifier for now)
	billingScheduler, err := billing.NewScheduler(&billing.SchedulerConfig{}, cfg.DB, cfg.Logger, nil, nil)
	if err != nil {
		return nil, err
	}

	// Initialize UserProviderManager
	userProviderManager := deployment.NewUserProviderManager(cfg.DB, "", "", cfg.Logger)

	// Initialize API handler with all dependencies
	handler := api.NewHandler(accountManager, pricingEngine, modelPricingManager, proxyPool, rewardService, minerPodMgr, registryManager, billingScheduler, userProviderManager)

	return &Module{
		AccountManager:   accountManager,
		ProxyPool:        proxyPool,
		PricingEngine:    pricingEngine,
		RewardService:    rewardService,
		Router:           r,
		APIHandler:       handler,
		RegistryManager:  registryManager,
		BillingScheduler: billingScheduler,
	}, nil
}

// RegisterRoutes registers the miner v2 routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	api.RegisterRoutes(router, m.APIHandler)
}

// Start starts the miner v2 background services
func (m *Module) Start() error {
	// Start account health checker
	if err := m.AccountManager.StartHealthChecker(); err != nil {
		return err
	}

	// Start proxy pool rotation
	if err := m.ProxyPool.StartRotation(); err != nil {
		return err
	}

	// Start billing scheduler
	if m.BillingScheduler != nil {
		if err := m.BillingScheduler.Start(); err != nil {
			return err
		}
	}

	return nil
}

// Stop stops the miner v2 background services
func (m *Module) Stop() {
	m.AccountManager.StopHealthChecker()
	m.ProxyPool.StopRotation()
	if m.BillingScheduler != nil {
		m.BillingScheduler.Stop()
	}
}
