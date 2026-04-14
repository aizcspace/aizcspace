// Package routes provides API route registration for GAAS Platform
package routes

import (
	"fmt"
	"os"
	"time"

	"gaas-platform/backend/internal/ad"
	"gaas-platform/backend/internal/admin"
	"gaas-platform/backend/internal/agent/evolution"
	"gaas-platform/backend/internal/aizc"
	"gaas-platform/backend/internal/apikey"
	"gaas-platform/backend/internal/auth"
	"gaas-platform/backend/internal/billing"
	"gaas-platform/backend/internal/community"
	userrepo "gaas-platform/backend/internal/user/repository"
	"gaas-platform/backend/internal/dex"
	"gaas-platform/backend/internal/financial"
	"gaas-platform/backend/internal/forum"
	"gaas-platform/backend/internal/gateway"
	"gaas-platform/backend/internal/hub"
	"gaas-platform/backend/internal/insights"
	"gaas-platform/backend/internal/investment"
	"gaas-platform/backend/internal/knowledge"
	"gaas-platform/backend/internal/marketplace"
	"gaas-platform/backend/internal/miner"
	minerv2 "gaas-platform/backend/internal/miner/v2"
	"gaas-platform/backend/internal/modelmarket"
	"gaas-platform/backend/internal/notifications"
	"gaas-platform/backend/internal/openclaw"
	"gaas-platform/backend/internal/organization"
	"gaas-platform/backend/internal/projects"
	"gaas-platform/backend/internal/rag"
	"gaas-platform/backend/internal/realtime"
	"gaas-platform/backend/internal/talent"
	"gaas-platform/backend/internal/token"
	"gaas-platform/backend/internal/user"
	"gaas-platform/backend/internal/video"
	"gaas-platform/backend/internal/vphone"
	"gaas-platform/backend/internal/wallet"
	"gaas-platform/backend/internal/workflow"
	"gaas-platform/backend/internal/workspace"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log/slog"
)

// Router handles API route registration
type Router struct {
	logger  *slog.Logger
	db     *gorm.DB
	router  *gin.Engine
	hub     *realtime.Hub
}

// NewRouter creates a new router
func NewRouter(db *gorm.DB) *Router {
	return NewRouterWithHub(db, nil)
}

// NewRouterWithHub creates a new router with an optional realtime hub
func NewRouterWithHub(db *gorm.DB, hub *realtime.Hub) *Router {
	return &Router{
		db:     db,
		router:  gin.Default(),
		hub:    hub,
	}
}

// RegisterRoutes registers all API routes
func (r *Router) RegisterRoutes() error {
	// Public routes
	r.router.GET("/health", r.healthCheck)

	// API v1
	v1 := r.router.Group("/api/v1")
	{
		// OpenClaw plugin routes
		if err := r.registerOpenClawRoutes(v1); err != nil {
			return err
		}

		// Knowledge base routes
		if err := r.registerKnowledgeRoutes(v1); err != nil {
			return err
		}

		// Workflow routes
		if err := r.registerWorkflowRoutes(v1); err != nil {
			return err
		}

		// Projects routes
		if err := r.registerProjectsRoutes(v1); err != nil {
			return err
		}

		// User routes
		if err := r.registerUserRoutes(v1); err != nil {
			return err
		}

		// Billing routes
		if err := r.registerBillingRoutes(v1); err != nil {
			return err
		}

		// DEX routes
		if err := r.registerDexRoutes(v1); err != nil {
			return err
		}

		// Miner routes
		if err := r.registerMinerRoutes(v1); err != nil {
			return err
		}

		// RAG routes
		if err := r.registerRagRoutes(v1); err != nil {
			return err
		}

		// Token routes
		if err := r.registerTokenRoutes(v1); err != nil {
			return err
		}

		// Video routes
		if err := r.registerVideoRoutes(v1); err != nil {
			return err
		}

		// VPhone routes
		if err := r.registerVPhoneRoutes(v1); err != nil {
			return err
		}

		// Ad routes
		if err := r.registerAdRoutes(v1); err != nil {
			return err
		}

		// Marketplace routes
		if err := r.registerMarketplaceRoutes(v1); err != nil {
			return err
		}

		// Auth routes
		if err := r.registerAuthRoutes(v1); err != nil {
			return err
		}

		// Gateway routes
		if err := r.registerGatewayRoutes(v1); err != nil {
			return err
		}

		// Admin routes
		if err := r.registerAdminRoutes(v1); err != nil {
			return err
		}

		// Workspace routes
		if err := r.registerWorkspaceRoutes(v1); err != nil {
			return err
		}

		// Talent routes
		if err := r.registerTalentRoutes(v1); err != nil {
			return err
		}

		// Investment routes
		if err := r.registerInvestmentRoutes(v1); err != nil {
			return err
		}

		// Financial routes
		if err := r.registerFinancialRoutes(v1); err != nil {
			return err
		}

		// EventBus routes
		if err := r.registerEventBusRoutes(v1); err != nil {
			return err
		}

		// Notifications routes
		if err := r.registerNotificationsRoutes(v1); err != nil {
			return err
		}

		// P0: Organization routes
		if err := r.registerOrganizationRoutes(v1); err != nil {
			return err
		}

		// P0: API Key routes
		if err := r.registerAPIKeyRoutes(v1); err != nil {
			return err
		}

		// P0: Wallet routes
		if err := r.registerWalletRoutes(v1); err != nil {
			return err
		}

		// P0: AIZC routes
		if err := r.registerAIZCRoutes(v1); err != nil {
			return err
		}

		// P0: Hub routes
		if err := r.registerHubRoutes(v1); err != nil {
			return err
		}

		// P1: Community routes
		if err := r.registerCommunityRoutes(v1); err != nil {
			return err
		}

		// P1: Forum routes
		if err := r.registerForumRoutes(v1); err != nil {
			return err
		}

		// P2: Miner v2 routes
		if err := r.registerMinerV2Routes(v1); err != nil {
			return err
		}

		// P2: Model Market routes
		if err := r.registerModelMarketRoutes(v1); err != nil {
			return err
		}

		// P2: Agent Evolution routes
		if err := r.registerAgentEvolutionRoutes(v1); err != nil {
			return err
		}

		// Insights routes
		if err := r.registerInsightsRoutes(v1); err != nil {
			return err
		}
	}

	return nil
}

// registerOpenClawRoutes registers OpenClaw plugin routes
func (r *Router) registerOpenClawRoutes(group *gin.RouterGroup) error {
	module, err := openclaw.NewModule(r.db, nil)
	if err != nil {
		return err
	}

	openclawGroup := group.Group("/openclaw")
	module.RegisterRoutes(openclawGroup)

	return nil
}

// registerKnowledgeRoutes registers knowledge base routes
func (r *Router) registerKnowledgeRoutes(group *gin.RouterGroup) error {
	// Initialize knowledge module
	module := knowledge.NewModule(r.db)

	kb := group.Group("/knowledge")
	module.Handler.RegisterRoutes(kb)

	return nil
}

// registerWorkflowRoutes registers workflow routes
func (r *Router) registerWorkflowRoutes(group *gin.RouterGroup) error {
	// Initialize workflow module with default config
	cfg := workflow.DefaultConfig()
	module, err := workflow.NewModule(r.db, cfg, nil)
	if err != nil {
		return err
	}

	workflowGroup := group.Group("/workflows")
	module.RegisterRoutes(workflowGroup)

	return nil
}

// registerProjectsRoutes registers projects routes
func (r *Router) registerProjectsRoutes(group *gin.RouterGroup) error {
	// Initialize projects module
	module := projects.NewModule(r.db)

	projectsGroup := group.Group("/projects")
	module.Handler.RegisterRoutes(projectsGroup)

	return nil
}

// registerUserRoutes registers user routes
func (r *Router) registerUserRoutes(group *gin.RouterGroup) error {
	module, err := user.NewModule(r.db, r.logger, nil)
	if err != nil {
		return err
	}

	userGroup := group.Group("/user")
	module.RegisterRoutes(userGroup)

	return nil
}

// registerBillingRoutes registers billing routes
func (r *Router) registerBillingRoutes(group *gin.RouterGroup) error {
	module := billing.NewModule(r.db)

	billingGroup := group.Group("/billing")
	module.RegisterRoutes(billingGroup)

	return nil
}

// registerDexRoutes registers DEX routes
func (r *Router) registerDexRoutes(group *gin.RouterGroup) error {
	module := dex.NewModule(r.db, r.logger)

	dexGroup := group.Group("/dex")
	module.RegisterRoutes(dexGroup)

	return nil
}

// registerMinerRoutes registers miner routes
func (r *Router) registerMinerRoutes(group *gin.RouterGroup) error {
	module := miner.NewModule(r.db)

	minerGroup := group.Group("/miner")
	module.RegisterRoutes(minerGroup)

	return nil
}

// registerRagRoutes registers RAG routes
func (r *Router) registerRagRoutes(group *gin.RouterGroup) error {
	module, err := rag.NewModule(r.db)
	if err != nil {
		return err
	}

	ragGroup := group.Group("/rag")
	module.RegisterRoutes(ragGroup)

	return nil
}

// registerTokenRoutes registers token routes
func (r *Router) registerTokenRoutes(group *gin.RouterGroup) error {
	module := token.NewModule(r.db)

	tokenGroup := group.Group("/token")
	module.RegisterRoutes(tokenGroup)

	return nil
}

// registerVideoRoutes registers video routes
func (r *Router) registerVideoRoutes(group *gin.RouterGroup) error {
	cfg := &video.Config{
		DB:                   r.db,
		MaxGenerationWorkers: 5,
		MaxEnhancementWorkers: 5,
	}
	module, err := video.NewModule(cfg)
	if err != nil {
		return err
	}

	videoGroup := group.Group("/video")
	module.RegisterRoutes(videoGroup)

	return nil
}

// registerVPhoneRoutes registers vphone routes
func (r *Router) registerVPhoneRoutes(group *gin.RouterGroup) error {
	module := vphone.NewModule(r.db, r.logger)

	vphoneGroup := group.Group("/vphone")
	module.RegisterRoutes(vphoneGroup)

	return nil
}

// registerAdRoutes registers ad routes
func (r *Router) registerAdRoutes(group *gin.RouterGroup) error {
	module := ad.NewModule(r.db)

	adGroup := group.Group("/ad")
	module.RegisterRoutes(adGroup)

	return nil
}

// registerMarketplaceRoutes registers marketplace routes
func (r *Router) registerMarketplaceRoutes(group *gin.RouterGroup) error {
	module := marketplace.NewModule(r.db)

	marketplaceGroup := group.Group("/marketplace")
	module.RegisterRoutes(marketplaceGroup)

	return nil
}

// registerAuthRoutes registers auth routes
func (r *Router) registerAuthRoutes(group *gin.RouterGroup) error {
	// 创建 userRepo（只需要 db）并自动迁移 users 表
	uRepo := userrepo.NewUserRepository(r.db)
	if err := uRepo.AutoMigrate(); err != nil {
		return fmt.Errorf("failed to migrate users table: %w", err)
	}

	// Load auth config from environment variables
	keycloakURL := os.Getenv("KEYCLOAK_URL")
	if keycloakURL == "" {
		keycloakURL = "http://localhost:8080"
	}
	keycloakRealm := os.Getenv("KEYCLOAK_REALM")
	if keycloakRealm == "" {
		keycloakRealm = "gaas-platform"
	}
	keycloakClientID := os.Getenv("KEYCLOAK_CLIENT_ID")
	if keycloakClientID == "" {
		keycloakClientID = "gaas-backend"
	}
	keycloakClientSecret := os.Getenv("KEYCLOAK_CLIENT_SECRET")
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-change-in-production"
	}

	// walletSvc 暂时传 nil，sync-user 会优雅降级（跳过钱包创建）
	logger := slog.Default()
	module := auth.NewModule(r.db, keycloakURL, keycloakRealm, keycloakClientID, keycloakClientSecret, []byte(jwtSecret), uRepo, nil, logger)

	authGroup := group.Group("/auth")
	module.RegisterRoutes(authGroup)

	return nil
}

// registerGatewayRoutes registers AI Gateway routes
// Provides AI model access with virtual API Key authentication
func (r *Router) registerGatewayRoutes(group *gin.RouterGroup) error {
	// Load BIFROST_URL from environment variable, fallback to internal service
	bifrostURL := os.Getenv("BIFROST_URL")
	if bifrostURL == "" {
		bifrostURL = "http://gaas-bifrost-gateway.gaas-platform.svc.cluster.local:8080"
	}

	module := gateway.NewModule(r.db, nil, &gateway.ModuleConfig{BifrostURL: bifrostURL})

	// AI Gateway routes under /ai prefix
	ai := group.Group("/ai")
	{
		// Health check (public)
		ai.GET("/health", module.HealthHandler())

		// Models list (public)
		ai.GET("/models", module.ListModelsHandler())

		// Chat completions (requires API Key + rate limiting)
		ai.POST("/chat/completions", module.APIKeyMiddleware(), module.RateLimitMiddleware(), module.ChatCompletionsHandler())

		// Embeddings (requires API Key + rate limiting)
		ai.POST("/embeddings", module.APIKeyMiddleware(), module.RateLimitMiddleware(), module.EmbeddingsHandler())

		// MCP endpoints
		if module.MCPGateway != nil {
			mcp := ai.Group("/mcp")
			{
				mcp.GET("/tools", module.ListToolsHandler())
				mcp.POST("/invoke", module.InvokeToolHandler())
				mcp.POST("/sessions", module.CreateSessionHandler())
			}
		}

		// API Key management (requires user authentication)
		if module.KeyManager != nil {
			keys := ai.Group("/keys")
			keys.Use(module.AuthMiddleware())
			{
				keys.POST("", module.CreateKeyHandler())
				keys.GET("", module.ListKeysHandler())
				keys.GET("/:id", module.GetKeyHandler())
				keys.PUT("/:id", module.UpdateKeyHandler())
				keys.DELETE("/:id", module.RevokeKeyHandler())
				keys.POST("/:id/rotate", module.RotateKeyHandler())
			}
		}
	}

	return nil
}

// registerWorkspaceRoutes registers workspace routes
func (r *Router) registerWorkspaceRoutes(group *gin.RouterGroup) error {
	module := workspace.NewModule(r.db)

	workspaceGroup := group.Group("/workspace")
	module.RegisterRoutes(workspaceGroup)

	return nil
}

// registerTalentRoutes registers talent routes
func (r *Router) registerTalentRoutes(group *gin.RouterGroup) error {
	module := talent.NewModule(r.db)

	talentGroup := group.Group("/talent")
	module.RegisterRoutes(talentGroup)

	return nil
}

// registerInvestmentRoutes registers investment routes
func (r *Router) registerInvestmentRoutes(group *gin.RouterGroup) error {
	module := investment.NewModule(r.db)

	investmentGroup := group.Group("/investment")
	module.RegisterRoutes(investmentGroup)

	return nil
}

// registerFinancialRoutes registers financial routes
func (r *Router) registerFinancialRoutes(group *gin.RouterGroup) error {
	module := financial.NewModule(r.db)

	financialGroup := group.Group("/financial")
	module.RegisterRoutes(financialGroup)

	return nil
}

// registerEventBusRoutes registers eventbus routes
func (r *Router) registerEventBusRoutes(group *gin.RouterGroup) error {
	// EventBus is internal, no HTTP routes needed
	// module, err := eventbus.NewModule(r.db, "")
	// if err != nil {
	//     return err
	// }
	// module.RegisterRoutes(group)

	return nil
}

// registerAdminRoutes registers admin routes
func (r *Router) registerAdminRoutes(group *gin.RouterGroup) error {
	module := admin.NewModule(r.db, []byte("default-secret"), nil)
	module.RegisterRoutes(group)
	return nil
}

// healthCheck handles health check
func (r *Router) healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
		"time":   time.Now(),
	})
}

// GetRouter returns the gin router
func (r *Router) GetRouter() *gin.Engine {
	return r.router
}

// registerNotificationsRoutes registers notification routes
func (r *Router) registerNotificationsRoutes(group *gin.RouterGroup) error {
	module := notifications.NewModule(r.db)
	module.RegisterRoutes(group)
	return nil
}

// registerOrganizationRoutes registers organization management routes
func (r *Router) registerOrganizationRoutes(group *gin.RouterGroup) error {
	module := organization.NewModule(r.db)
	orgGroup := group.Group("/organizations")
	module.RegisterRoutes(orgGroup)
	return nil
}

// registerAPIKeyRoutes registers API key management routes
func (r *Router) registerAPIKeyRoutes(group *gin.RouterGroup) error {
	module := apikey.NewModule(r.db)
	apiKeyGroup := group.Group("/api-keys")
	module.RegisterRoutes(apiKeyGroup)
	return nil
}

// registerWalletRoutes registers wallet routes
func (r *Router) registerWalletRoutes(group *gin.RouterGroup) error {
	module, err := wallet.NewModule(r.db, nil)
	if err != nil {
		return fmt.Errorf("failed to initialize wallet module: %w", err)
	}
	walletGroup := group.Group("/wallet")
	module.Handler().RegisterRoutes(walletGroup)
	return nil
}

// registerAIZCRoutes registers AIZC workspace routes
func (r *Router) registerAIZCRoutes(group *gin.RouterGroup) error {
	module, err := aizc.NewModule(r.db, r.hub)
	if err != nil {
		// AIZC requires K8S client; log warning but do not block server startup
		slog.Warn("aizc module disabled: failed to initialize", "error", err)
		return nil
	}
	aizcGroup := group.Group("/aizc")
	module.RegisterRoutes(aizcGroup)
	return nil
}

// registerHubRoutes registers Hub centralized management routes
func (r *Router) registerHubRoutes(group *gin.RouterGroup) error {
	// Initialize workflow module for Hub integration
	workflowCfg := workflow.DefaultConfig()
	workflowModule, err := workflow.NewModule(r.db, workflowCfg, r.logger)
	if err != nil {
		return fmt.Errorf("failed to initialize workflow module for hub: %w", err)
	}

	module := hub.NewModuleWithEngine(r.db, r.logger, workflowModule.GetEngine())
	hubGroup := group.Group("/hub")
	module.Handler.RegisterRoutes(hubGroup)
	return nil
}

// registerCommunityRoutes registers community (Mattermost-style) routes
func (r *Router) registerCommunityRoutes(group *gin.RouterGroup) error {
	module, err := community.NewModule(r.db)
	if err != nil {
		return fmt.Errorf("failed to initialize community module: %w", err)
	}
	communityGroup := group.Group("/community")
	module.RegisterRoutes(communityGroup)
	return nil
}

// registerForumRoutes registers forum routes
func (r *Router) registerForumRoutes(group *gin.RouterGroup) error {
	module := forum.NewModule(r.db)
	forumGroup := group.Group("/forum")
	module.RegisterRoutes(forumGroup)
	return nil
}

// registerMinerV2Routes registers miner v2 (AI TOKEN arbitrage) routes
func (r *Router) registerMinerV2Routes(group *gin.RouterGroup) error {
	encKey := []byte(os.Getenv("MINER_ENCRYPTION_KEY"))
	if len(encKey) == 0 {
		// Use a default key for development; production must set the env var
		encKey = make([]byte, 32)
	}
	cfg := &minerv2.Config{
		DB:            r.db,
		Logger:        r.logger,
		EncryptionKey: encKey,
	}
	module, err := minerv2.NewModule(cfg)
	if err != nil {
		slog.Warn("miner v2 module disabled: failed to initialize", "error", err)
		return nil
	}
	minerV2Group := group.Group("/v2/miner")
	module.RegisterRoutes(minerV2Group)

	adminMinerV2Group := group.Group("/admin/miner")
	module.RegisterAdminRoutes(adminMinerV2Group)
	return nil
}

// registerModelMarketRoutes registers AI model market routes
func (r *Router) registerModelMarketRoutes(group *gin.RouterGroup) error {
	module := modelmarket.NewModule(r.db, r.logger)
	modelMarketGroup := group.Group("/modelmarket")
	module.RegisterRoutes(modelMarketGroup)
	return nil
}

// registerAgentEvolutionRoutes registers agent evolution (GEP) routes
func (r *Router) registerAgentEvolutionRoutes(group *gin.RouterGroup) error {
	bifrostURL := os.Getenv("BIFROST_URL")
	module, err := evolution.NewModule(r.db, bifrostURL, r.logger)
	if err != nil {
		return fmt.Errorf("failed to initialize agent evolution module: %w", err)
	}
	module.RegisterRoutes(group)
	return nil
}

// registerInsightsRoutes registers AIZC insights routes
func (r *Router) registerInsightsRoutes(group *gin.RouterGroup) error {
	h := insights.NewHandler(r.db)
	insightsGroup := group.Group("/insights")
	h.RegisterRoutes(insightsGroup)
	return nil
}
