// Package v2 provides AI TOKEN arbitrage platform (miner center v2)
package v2

import (
	"context"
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
	tokenRepository "gaas-platform/backend/internal/token/repository"
	tokenService "gaas-platform/backend/internal/token/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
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
	RouteConfig      *api.RouteConfig
	SafetyController *SafetyController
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

	// Initialize real token service and adapter
	tokenRepo := tokenRepository.NewGormTokenRepository(cfg.DB)
	ts := tokenService.NewTokenService(tokenRepo, cfg.Logger)

	// Initialize reward service with real token adapter and pricing engine as oracle
	rewardService := reward.NewService(cfg.DB, reward.NewTokenAdapter(ts), pricingEngine)

	// Initialize router
	r, err := router.NewRouter(&cfg.RouterConfig, accountManager, proxyPool, pricingEngine, cfg.Logger)
	if err != nil {
		return nil, err
	}

	// Initialize K8S client (use in-cluster config if available)
	var k8sClient kubernetes.Interface
	if k8sConfig, err := rest.InClusterConfig(); err == nil {
		if client, err := kubernetes.NewForConfig(k8sConfig); err == nil {
			k8sClient = client
		} else {
			cfg.Logger.Warn("failed to create k8s client", "error", err)
		}
	} else {
		cfg.Logger.Warn("not running in k8s cluster, pod management will use database only", "error", err)
	}

	// Initialize TrafficManager
	trafficMgr := proxy.NewTrafficManager(cfg.DB, cfg.Logger, nil)

	// Initialize new MinerPodManager (for POD routes)
	minerPodMgr := deployment.NewMinerPodManager(cfg.DB, cfg.Logger, k8sClient, trafficMgr)
	if err := minerPodMgr.Initialize(); err != nil {
		cfg.Logger.Warn("failed to initialize miner pod manager", "error", err)
	}

	// Initialize old CLIPROXYPodManager (for Bifrost registration handlers)
	cliproxyPodMgr := deployment.NewCLIPROXYPodManager(k8sClient, "gaas-miners", "")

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
	handler := api.NewHandler(accountManager, pricingEngine, modelPricingManager, proxyPool, rewardService, cliproxyPodMgr, registryManager, billingScheduler, userProviderManager, trafficMgr, cfg.DB, &api.Config{})

	// Initialize Harness safety controller
	safetyController := NewSafetyController(cfg.Logger)

	return &Module{
		AccountManager:   accountManager,
		ProxyPool:        proxyPool,
		PricingEngine:    pricingEngine,
		RewardService:    rewardService,
		Router:           r,
		APIHandler:       handler,
		RegistryManager:  registryManager,
		BillingScheduler: billingScheduler,
		SafetyController: safetyController,
		RouteConfig: &api.RouteConfig{
			DB:         cfg.DB,
			PodManager: minerPodMgr,
			TrafficMgr: trafficMgr,
		},
	}, nil
}

// RegisterRoutes registers the miner v2 routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	api.RegisterRoutes(router, m.APIHandler)
	if m.RouteConfig != nil {
		api.RegisterPODRoutes(router, m.RouteConfig)
	}
}

// RegisterAdminRoutes registers admin-only routes for miner v2
func (m *Module) RegisterAdminRoutes(router *gin.RouterGroup) {
	if m.RouteConfig != nil {
		api.RegisterAdminPODRoutes(router, m.RouteConfig)
	}
}

// Start starts the miner v2 background services
func (m *Module) Start() error {
	// OpenHarness: bootstrap safety check
	if err := m.SafetyController.BootstrapCheck(); err != nil {
		return err
	}

	// Start account health checker with safety wrapper
	if err := m.AccountManager.StartHealthChecker(); err != nil {
		m.SafetyController.RecordFailure(context.Background(), "account_health_check_start")
		return err
	}

	// Start proxy pool rotation with safety wrapper
	if err := m.ProxyPool.StartRotation(); err != nil {
		m.SafetyController.RecordFailure(context.Background(), "proxy_pool_start")
		return err
	}

	// Start billing scheduler
	if m.BillingScheduler != nil {
		if err := m.BillingScheduler.Start(); err != nil {
			m.SafetyController.RecordFailure(context.Background(), "billing_scheduler_start")
			return err
		}
	}

	m.SafetyController.RecordSuccess()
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
