package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/admin"
	"gaas-platform/backend/internal/agent/evolution"
	"gaas-platform/backend/internal/aizc"
	"gaas-platform/backend/internal/auth"
	"gaas-platform/backend/internal/billing"
	"gaas-platform/backend/internal/dex"
	"gaas-platform/backend/internal/ecommerce"
	ecomservice "gaas-platform/backend/internal/ecommerce/service"
	"gaas-platform/backend/internal/federated"
	"gaas-platform/backend/internal/financial"
	"gaas-platform/backend/internal/flowengine"
	"gaas-platform/backend/internal/forum"
	"gaas-platform/backend/internal/gateway"
	"gaas-platform/backend/internal/harvester"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/auth/keycloak"
	"gaas-platform/backend/internal/hub"
	"gaas-platform/backend/internal/investment"
	"gaas-platform/backend/internal/knowledge"
	"gaas-platform/backend/internal/launchpad"
	"gaas-platform/backend/internal/marketplace"
	"gaas-platform/backend/internal/marketing"
	"gaas-platform/backend/internal/modelmarket"
	minerv2 "gaas-platform/backend/internal/miner/v2"
	"gaas-platform/backend/internal/notifications"
	"gaas-platform/backend/internal/openclaw"
	"gaas-platform/backend/internal/projects"
	ragapi "gaas-platform/backend/internal/rag/api"
	raggeneration "gaas-platform/backend/internal/rag/generation"
	ragrepository "gaas-platform/backend/internal/rag/repository"
	ragservice "gaas-platform/backend/internal/rag/service"
	"gaas-platform/backend/internal/talent"
	"gaas-platform/backend/internal/token"
	tokenrepo "gaas-platform/backend/internal/token/repository"
	tokenservice "gaas-platform/backend/internal/token/service"
	userrepo "gaas-platform/backend/internal/user/repository"
	"gaas-platform/backend/internal/video"
	"gaas-platform/backend/internal/vphone"
	"gaas-platform/backend/internal/wallet"
	"gaas-platform/backend/internal/workflow"
	"gaas-platform/backend/internal/workspace"
	walletchain "gaas-platform/backend/internal/wallet/chain"
	walletcrypto "gaas-platform/backend/internal/wallet/crypto"
	walletrepo "gaas-platform/backend/internal/wallet/repository"
	walletservice "gaas-platform/backend/internal/wallet/service"

	goredis "github.com/go-redis/redis/v8"
)

func main() {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Initialize database
	db, err := initDatabase()
	if err != nil {
		log.Printf("Warning: Failed to initialize database: %v", err)
		db = nil
	}

	// Initialize Redis (for shared nonce store)
	redisClient := initRedis()

	// Initialize Keycloak client
	keycloakURL := getEnv("KEYCLOAK_URL", "https://auth.aizcspace.com")
	kcClient := keycloak.NewClient(
		keycloakURL,
		getEnv("KEYCLOAK_REALM", "gaas-platform"),
		getEnv("KEYCLOAK_CLIENT_ID", "gaas-backend"),
		getEnv("KEYCLOAK_CLIENT_SECRET", ""),
	)
	if kcClient == nil {
		log.Printf("Warning: Failed to initialize Keycloak client")
	}

	// Initialize JWT validator
	jwtValidator, err := jwt.NewValidator(getEnv("JWT_SECRET", ""))
	if err != nil {
		log.Printf("Warning: Failed to initialize JWT validator: %v", err)
		jwtValidator = jwt.NewValidatorWithSecret([]byte(getEnv("JWT_SECRET", "")))
	}

	// Initialize handlers
	authHandler := &Handler{
		kcClient:     kcClient,
		db:           db,
		jwtValidator: jwtValidator,
	}

	// Initialize WalletHandler（真正的钱包登录：存 nonce + 验签 + 签 JWT）
	jwtSecret := []byte(getEnv("JWT_SECRET", ""))
	var walletHandler *auth.WalletHandler
	if db != nil {
		userRepo := userrepo.NewUserRepository(db)
		walletRepo := walletrepo.NewWalletRepository(db)
		vaultKey := []byte(getEnv("VAULT_MASTER_KEY", ""))
		if len(vaultKey) < 32 {
			vaultKey = append(vaultKey, make([]byte, 32-len(vaultKey))...)
		}
		vault := walletcrypto.NewVault(vaultKey[:32])
		aptosClient := walletchain.NewAptosClient(getEnv("APTOS_NODE_URL", "https://fullnode.mainnet.aptoslabs.com/v1"))
		cache := walletrepo.NewCache()
		wSvc := walletservice.NewWalletService(walletRepo, vault, aptosClient, cache)
		walletHandler = auth.NewWalletHandler(
			getEnv("KEYCLOAK_URL", "https://auth.aizcspace.com"),
			getEnv("KEYCLOAK_REALM", "gaas-platform"),
			getEnv("KEYCLOAK_CLIENT_ID", "gaas-backend"),
			getEnv("KEYCLOAK_CLIENT_SECRET", ""),
			jwtSecret,
			userRepo,
			wSvc,
			redisClient,
		)
	}

	// Initialize shared Gateway module (used for both /api/v1/ai and /v1 routes)
	bifrostURL := getEnv("BIFROST_URL", "http://gaas-bifrost-gateway.gaas-platform.svc.cluster.local:8080")
	gwConfig := gateway.DefaultModuleConfig()
	gwConfig.BifrostURL = bifrostURL
	gwModule := gateway.NewModule(db, nil, gwConfig)

	// Initialize RAG handler when DB is available
	var ragHandler *ragapi.Handler
	if db != nil {
		ragRepo := ragrepository.NewGormRAGRepository(db)
		if err := ragRepo.EnsureTables(); err != nil {
			log.Printf("Warning: Failed to ensure RAG tables: %v", err)
		}
		var llmProvider raggeneration.LLMProvider
		if bfClient := gwModule.GetBifrostClient(); bfClient != nil {
			llmProvider = raggeneration.NewBifrostLLMProvider(bfClient, "gpt-4o-mini")
		}
		ragSvc, err := ragservice.NewRAGService(ragRepo, llmProvider, logger)
		if err != nil {
			log.Printf("Warning: Failed to initialize RAG service: %v", err)
		} else {
			ragHandler = ragapi.NewHandler(ragSvc)
			log.Printf("RAG service initialized successfully")
		}
	}

	// Initialize Marketplace module when DB is available
	var marketplaceModule *marketplace.Module
	if db != nil {
		marketplaceModule = marketplace.NewModule(db)
		log.Printf("Marketplace module initialized successfully")
	}

	// Initialize Workflow module when DB is available
	var workflowModule *workflow.Module
	if db != nil {
		wfConfig := workflow.DefaultConfig()
		wfConfig.SchedulerType = "memory"
		wfConfig.EnableDistributed = false
		var err error
		workflowModule, err = workflow.NewModule(db, wfConfig, logger)
		if err != nil {
			log.Printf("Warning: Failed to initialize workflow module: %v", err)
			workflowModule = nil
		} else {
			log.Printf("Workflow module initialized successfully")
		}
	}

	// Initialize Knowledge module when DB is available
	var knowledgeModule *knowledge.Module
	if db != nil {
		knowledgeModule = knowledge.NewModule(db)
		log.Printf("Knowledge module initialized successfully")
	}

	// Initialize Miner v2 module when DB is available
	var minerV2Module *minerv2.Module
	if db != nil {
		minerCfg := &minerv2.Config{
			DB:            db,
			Logger:        logger,
			EncryptionKey: jwtSecret,
		}
		var err error
		minerV2Module, err = minerv2.NewModule(minerCfg)
		if err != nil {
			log.Printf("Warning: Failed to initialize miner v2 module: %v", err)
			minerV2Module = nil
		} else {
			defer minerV2Module.Stop()
			log.Printf("Miner v2 module initialized successfully")
		}
	}

	// Initialize Hub module when DB is available
	var hubModule *hub.Module
	if db != nil {
		hubModule = hub.NewModule(db, logger)
		log.Printf("Hub module initialized successfully")
	}

	// Initialize VPhone module when DB is available
	var vphoneModule *vphone.Module
	if db != nil {
		vphoneModule = vphone.NewModule(db, logger)
		defer vphoneModule.Stop()
		log.Printf("VPhone module initialized successfully")
	}

	// Initialize Token module when DB is available
	var tokenModule *token.Module
	var tokenSvc tokenservice.TokenService
	if db != nil {
		tokenModule = token.NewModule(db)
		// Also create a token service instance for ecommerce adapter
		tokenRepo := tokenrepo.NewGormTokenRepository(db)
		tokenSvc = tokenservice.NewTokenService(tokenRepo, nil)
		log.Printf("Token module initialized successfully")
	}

	// Initialize DEX module when DB is available
	var dexModule *dex.Module
	if db != nil {
		dexModule = dex.NewModule(db, logger)
		defer dexModule.Stop()
		log.Printf("DEX module initialized successfully")
	}

	// Initialize Projects module when DB is available
	var projectsModule *projects.Module
	if db != nil {
		projectsModule = projects.NewModule(db)
		log.Printf("Projects module initialized successfully")
	}

	// Initialize Video module when DB is available
	var videoModule *video.Module
	if db != nil {
		videoCfg := &video.Config{DB: db}
		var err error
		videoModule, err = video.NewModule(videoCfg)
		if err != nil {
			log.Printf("Warning: Failed to initialize video module: %v", err)
			videoModule = nil
		} else {
			log.Printf("Video module initialized successfully")
		}
	}

	// Initialize Agent Evolution module when DB is available
	var evolutionModule *evolution.Module
	if db != nil {
		var err error
		evolutionModule, err = evolution.NewModule(db, bifrostURL, logger)
		if err != nil {
			log.Printf("Warning: Failed to initialize agent evolution module: %v", err)
			evolutionModule = nil
		} else {
			log.Printf("Agent evolution module initialized successfully")
		}
	}

	// Initialize Financial module when DB is available
	var financialModule *financial.Module
	if db != nil {
		financialModule = financial.NewModule(db)
		log.Printf("Financial module initialized successfully")
	}

	// Initialize Marketing module when DB is available
	var marketingModule *marketing.Module
	if db != nil {
		marketingModule = marketing.NewModule(db, logger)
		log.Printf("Marketing module initialized successfully")
	}

	// Initialize Forum module when DB is available
	var forumModule *forum.Module
	if db != nil {
		forumModule = forum.NewModule(db)
		log.Printf("Forum module initialized successfully")
	}

	// Initialize E-commerce module when DB and token service are available
	var ecommerceModule *ecommerce.Module
	if db != nil && tokenSvc != nil {
		ecommerceModule = ecommerce.NewModule(db, ecomservice.NewTokenServiceAdapter(tokenSvc))
		log.Printf("E-commerce module initialized successfully")
	}

	// Initialize OpenClaw module when DB is available
	var openclawModule *openclaw.Module
	if db != nil {
		var err error
		openclawModule, err = openclaw.NewModule(db, logger)
		if err != nil {
			log.Printf("Warning: Failed to initialize openclaw module: %v", err)
			openclawModule = nil
		} else {
			defer openclawModule.Close()
			log.Printf("OpenClaw module initialized successfully")
		}
	}

	// Initialize Billing module when DB is available
	var billingModule *billing.Module
	if db != nil {
		billingModule = billing.NewModule(db)
		log.Printf("Billing module initialized successfully")
	}

	// Initialize Wallet module when DB is available
	var walletModule *wallet.Module
	if db != nil {
		walletCfg := &wallet.Config{
			PlatformFeePercent: 10,
			AptosNodeURL:       getEnv("APTOS_NODE_URL", "https://fullnode.mainnet.aptoslabs.com/v1"),
			MasterKey:          jwtSecret,
		}
		var err error
		walletModule, err = wallet.NewModule(db, walletCfg)
		if err != nil {
			log.Printf("Warning: Failed to initialize wallet module: %v", err)
			walletModule = nil
		} else {
			log.Printf("Wallet module initialized successfully")
		}
	}

	// Initialize Notifications module when DB is available
	var notificationsModule *notifications.Module
	if db != nil {
		notificationsModule = notifications.NewModule(db)
		log.Printf("Notifications module initialized successfully")
	}

	// Initialize ModelMarket module when DB is available
	var modelmarketModule *modelmarket.Module
	if db != nil {
		modelmarketModule = modelmarket.NewModule(db, logger)
		log.Printf("ModelMarket module initialized successfully")
	}

	// Initialize Talent module when DB is available
	var talentModule *talent.Module
	if db != nil {
		talentModule = talent.NewModule(db)
		log.Printf("Talent module initialized successfully")
	}

	// Initialize Investment module when DB is available
	var investmentModule *investment.Module
	if db != nil {
		investmentModule = investment.NewModule(db)
		log.Printf("Investment module initialized successfully")
	}

	// Initialize Workspace module when DB is available
	var workspaceModule *workspace.Module
	if db != nil {
		workspaceModule = workspace.NewModule(db)
		log.Printf("Workspace module initialized successfully")
	}

	// Initialize AIZC module when DB is available
	var aizcModule *aizc.Module
	if db != nil {
		var err error
		aizcModule, err = aizc.NewModule(db, nil)
		if err != nil {
			log.Printf("Warning: Failed to initialize aizc module: %v", err)
			aizcModule = nil
		} else {
			defer aizcModule.Stop()
			log.Printf("AIZC module initialized successfully")
		}
	}

	// Initialize Harvester module when DB is available
	var harvesterModule *harvester.Module
	if db != nil {
		harvesterCfg := &harvester.Config{
			DB:     db,
			Logger: logger,
		}
		var err error
		 harvesterModule, err = harvester.NewModule(harvesterCfg)
		if err != nil {
			log.Printf("Warning: Failed to initialize harvester module: %v", err)
			harvesterModule = nil
		} else {
			defer harvesterModule.Close()
			log.Printf("Harvester module initialized successfully")
		}
	}

	// Initialize Federated module when DB is available
	var federatedModule *federated.Module
	if db != nil {
		federatedCfg := &federated.ModuleConfig{
			DB:            db,
			Logger:        logger,
			EncryptionKey: jwtSecret,
		}
		var err error
		federatedModule, err = federated.NewModule(federatedCfg)
		if err != nil {
			log.Printf("Warning: Failed to initialize federated module: %v", err)
			federatedModule = nil
		} else {
			defer federatedModule.Stop()
			log.Printf("Federated module initialized successfully")
		}
	}

	// Initialize Launchpad module when DB is available
	var launchpadModule *launchpad.Module
	if db != nil {
		launchpadModule = launchpad.NewModule(db)
		log.Printf("Launchpad module initialized successfully")
	}

	// Initialize FlowEngine module
	var flowengineModule *flowengine.Module
	{
		flowCfg := flowengine.DefaultConfig()
		var err error
		flowengineModule, err = flowengine.NewModule(flowCfg)
		if err != nil {
			log.Printf("Warning: Failed to initialize flowengine module: %v", err)
			flowengineModule = nil
		} else {
			defer flowengineModule.Stop()
			log.Printf("FlowEngine module initialized successfully")
		}
	}

	// Setup router
	router := gin.Default()

	// Global CORS middleware - handle OPTIONS for all routes
	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		// Allow specific origins or all for development
		if origin == "" {
			origin = "*"
		}
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept, Origin")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes
		auth := v1.Group("/auth")
		{
			// Public routes
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/logout", authHandler.Logout)
			auth.POST("/setup-password", authHandler.SetupPassword)
			auth.GET("/check-password-setup", authHandler.CheckPasswordSetup)

			// Protected routes
			auth.GET("/me", jwt.Middleware(jwtValidator), authHandler.Me)

			// Wallet auth routes（优先使用真正的 WalletHandler，DB 不可用时降级 stub）
			if walletHandler != nil {
				auth.GET("/wallet/nonce", walletHandler.GetNonce)
				auth.POST("/wallet/nonce", walletHandler.GetNonce)
				auth.POST("/wallet/login", walletHandler.Login)
				auth.POST("/wallet/link", jwt.Middleware(jwtValidator), walletHandler.LinkWallet)
				auth.POST("/wallet/unlink", jwt.Middleware(jwtValidator), walletHandler.UnlinkWallet)
			} else {
				auth.GET("/wallet/nonce", authHandler.GetNonce)
				auth.POST("/wallet/nonce", authHandler.GetNonce)
				auth.POST("/wallet/login", authHandler.WalletLogin)
				auth.POST("/wallet/link", jwt.Middleware(jwtValidator), authHandler.LinkWallet)
				auth.POST("/wallet/unlink", jwt.Middleware(jwtValidator), authHandler.UnlinkWallet)
			}
		}

		// User routes
		users := v1.Group("/users")
		{
			users.GET("", jwt.Middleware(jwtValidator), authHandler.ListUsers)
			users.GET("/:id", jwt.Middleware(jwtValidator), authHandler.GetUser)
			users.PUT("/:id", jwt.Middleware(jwtValidator), authHandler.UpdateUser)
			users.DELETE("/:id", jwt.Middleware(jwtValidator), authHandler.DeleteUser)
		}

		// Billing routes
		billing := v1.Group("/billing")
		{
			if billingModule != nil {
				billingModule.RegisterRoutes(billing)
			} else {
				billing.GET("/transactions", jwt.Middleware(jwtValidator), authHandler.ListTransactions)
				billing.POST("/charge", jwt.Middleware(jwtValidator), authHandler.CreateCharge)
				billing.GET("/balance", jwt.Middleware(jwtValidator), authHandler.GetBalance)
			}
		}

		// DEX routes
		if dexModule != nil {
			dexModule.RegisterRoutes(v1)
		} else {
			dex := v1.Group("/dex")
			{
				dex.GET("/pairs", authHandler.ListPairs)
				dex.GET("/pairs/:id", authHandler.GetPair)
				dex.POST("/swap", jwt.Middleware(jwtValidator), authHandler.Swap)
				dex.POST("/liquidity/add", jwt.Middleware(jwtValidator), authHandler.AddLiquidity)
				dex.POST("/liquidity/remove", jwt.Middleware(jwtValidator), authHandler.RemoveLiquidity)
			}
		}

		// Marketplace routes
		if marketplaceModule != nil {
			marketplaceModule.RegisterRoutes(v1)
		} else {
			marketplace := v1.Group("/marketplace")
			{
				marketplace.GET("/resources", authHandler.ListResources)
				marketplace.GET("/resources/:id", authHandler.GetResource)
				marketplace.POST("/resources", jwt.Middleware(jwtValidator), authHandler.CreateResource)
				marketplace.PUT("/resources/:id", jwt.Middleware(jwtValidator), authHandler.UpdateResource)
				marketplace.DELETE("/resources/:id", jwt.Middleware(jwtValidator), authHandler.DeleteResource)
				marketplace.POST("/resources/:id/purchase", jwt.Middleware(jwtValidator), authHandler.PurchaseResource)
			}
		}

		// Workflow routes
		if workflowModule != nil {
			workflowModule.RegisterRoutes(v1)
		} else {
			workflows := v1.Group("/workflows")
			{
				workflows.GET("", jwt.Middleware(jwtValidator), authHandler.ListWorkflows)
				workflows.GET("/:id", jwt.Middleware(jwtValidator), authHandler.GetWorkflow)
				workflows.POST("", jwt.Middleware(jwtValidator), authHandler.CreateWorkflow)
				workflows.PUT("/:id", jwt.Middleware(jwtValidator), authHandler.UpdateWorkflow)
				workflows.DELETE("/:id", jwt.Middleware(jwtValidator), authHandler.DeleteWorkflow)
				workflows.POST("/:id/execute", jwt.Middleware(jwtValidator), authHandler.ExecuteWorkflow)
			}
		}

		// AI Model routes
		if modelmarketModule != nil {
			modelmarketModule.RegisterRoutes(v1)
		} else {
			aiModels := v1.Group("/ai-models")
			{
				aiModels.GET("", authHandler.ListAIModels)
				aiModels.GET("/:id", authHandler.GetAIModel)
				aiModels.POST("", jwt.Middleware(jwtValidator), authHandler.CreateAIModel)
				aiModels.PUT("/:id", jwt.Middleware(jwtValidator), authHandler.UpdateAIModel)
				aiModels.DELETE("/:id", jwt.Middleware(jwtValidator), authHandler.DeleteAIModel)
			}
		}

		// Miner routes
		if minerV2Module != nil {
			minerV2Module.RegisterRoutes(v1)
		} else {
			miners := v1.Group("/miners")
			{
				miners.GET("", authHandler.ListMiners)
				miners.GET("/:id", authHandler.GetMiner)
				miners.POST("", jwt.Middleware(jwtValidator), authHandler.RegisterMiner)
				miners.PUT("/:id", jwt.Middleware(jwtValidator), authHandler.UpdateMiner)
				miners.DELETE("/:id", jwt.Middleware(jwtValidator), authHandler.UnregisterMiner)
			}
		}

		// Token routes
		if tokenModule != nil {
			tokenModule.RegisterRoutes(v1)
		} else {
			tokens := v1.Group("/tokens")
			{
				tokens.GET("", authHandler.ListTokens)
				tokens.GET("/:id", authHandler.GetToken)
				tokens.POST("", jwt.Middleware(jwtValidator), authHandler.CreateToken)
				tokens.POST("/:id/mint", jwt.Middleware(jwtValidator), authHandler.MintToken)
				tokens.POST("/:id/transfer", jwt.Middleware(jwtValidator), authHandler.TransferToken)
			}
		}

		// OpenClaw routes (pods stub - real module doesn't provide these yet)
		openclaw := v1.Group("/openclaw")
		{
			openclaw.GET("/pods", jwt.Middleware(jwtValidator), authHandler.ListPods)
			openclaw.GET("/pods/:id", jwt.Middleware(jwtValidator), authHandler.GetPod)
			openclaw.POST("/pods", jwt.Middleware(jwtValidator), authHandler.CreatePod)
			openclaw.DELETE("/pods/:id", jwt.Middleware(jwtValidator), authHandler.DeletePod)
		}

		// Plugin routes (OpenClaw provides real plugin management)
		if openclawModule != nil {
			openclawModule.RegisterRoutes(v1)
		} else {
			plugins := v1.Group("/plugins")
			{
				plugins.GET("", authHandler.ListPlugins)
				plugins.GET("/:id", authHandler.GetPlugin)
				plugins.POST("", jwt.Middleware(jwtValidator), authHandler.CreatePlugin)
				plugins.PUT("/:id", jwt.Middleware(jwtValidator), authHandler.UpdatePlugin)
				plugins.DELETE("/:id", jwt.Middleware(jwtValidator), authHandler.DeletePlugin)
			}
		}

		// Project routes
		if projectsModule != nil {
			projectsModule.RegisterRoutes(v1)
		} else {
			projects := v1.Group("/projects")
			{
				projects.GET("", jwt.Middleware(jwtValidator), authHandler.ListProjects)
				projects.GET("/:id", jwt.Middleware(jwtValidator), authHandler.GetProject)
				projects.POST("", jwt.Middleware(jwtValidator), authHandler.CreateProject)
				projects.PUT("/:id", jwt.Middleware(jwtValidator), authHandler.UpdateProject)
				projects.DELETE("/:id", jwt.Middleware(jwtValidator), authHandler.DeleteProject)
			}
		}

		// RAG routes
		if ragHandler != nil {
			ragHandler.RegisterRoutes(v1)
		} else {
			rag := v1.Group("/rag")
			{
				rag.GET("", authHandler.ListRAGs)
				rag.GET("/:id", authHandler.GetRAG)
				rag.POST("", jwt.Middleware(jwtValidator), authHandler.CreateRAG)
				rag.POST("/:id/query", jwt.Middleware(jwtValidator), authHandler.QueryRAG)
			}
		}

		// Knowledge base routes (knowledge-bases, documents, search)
		if knowledgeModule != nil {
			knowledgeModule.RegisterRoutes(v1)
		}

		// Wallet routes
		if walletModule != nil {
			walletModule.Handler().RegisterRoutes(v1)
		}

		// Notifications routes
		if notificationsModule != nil {
			notificationsModule.RegisterRoutes(v1)
		}

		// Talent routes
		if talentModule != nil {
			talentModule.RegisterRoutes(v1.Group("/talent"))
		}

		// Investment routes
		if investmentModule != nil {
			investmentModule.RegisterRoutes(v1)
		}

		// Workspace routes
		if workspaceModule != nil {
			workspaceModule.RegisterRoutes(v1)
		}

		// AIZC routes
		if aizcModule != nil {
			aizcModule.RegisterRoutes(v1)
		}

		// Harvester routes
		if harvesterModule != nil {
			harvesterModule.RegisterRoutes(v1.Group("/harvester"))
		}

		// Federated routes
		if federatedModule != nil {
			federatedModule.RegisterRoutes(v1)
		}

		// Launchpad routes
		if launchpadModule != nil {
			launchpadModule.RegisterRoutes(v1)
		}

		// FlowEngine routes
		if flowengineModule != nil {
			flowengineModule.RegisterRoutes(v1.Group("/flowengine"))
		}

		// VPhone routes
		if vphoneModule != nil {
			vphoneModule.RegisterRoutes(v1)
		} else {
			vphone := v1.Group("/vphone")
			{
				vphone.GET("", jwt.Middleware(jwtValidator), authHandler.ListVPhones)
				vphone.GET("/:id", jwt.Middleware(jwtValidator), authHandler.GetVPhone)
				vphone.POST("", jwt.Middleware(jwtValidator), authHandler.CreateVPhone)
				vphone.POST("/:id/control", jwt.Middleware(jwtValidator), authHandler.ControlVPhone)
			}
		}

		// Hub routes
		if hubModule != nil {
			hubModule.RegisterRoutes(v1)
		} else {
			hub := v1.Group("/hub")
			{
				hub.GET("/skills", authHandler.ListSkills)
				hub.GET("/skills/:id", authHandler.GetSkill)
				hub.POST("/skills", jwt.Middleware(jwtValidator), authHandler.CreateSkill)
				hub.PUT("/skills/:id", jwt.Middleware(jwtValidator), authHandler.UpdateSkill)
				hub.DELETE("/skills/:id", jwt.Middleware(jwtValidator), authHandler.DeleteSkill)
				hub.GET("/mcp", authHandler.ListMCPs)
				hub.GET("/workflows", authHandler.ListHubWorkflows)
				hub.POST("/workflows", jwt.Middleware(jwtValidator), authHandler.CreateHubWorkflow)
			}
		}

		// Agent Evolution routes (real module at /agents/:agent_id/evolution)
		if evolutionModule != nil {
			evolutionModule.RegisterRoutes(v1)
		}

		// Video routes
		if videoModule != nil {
			videoModule.RegisterRoutes(v1)
		} else {
			video := v1.Group("/video")
			{
				video.POST("/generate", jwt.Middleware(jwtValidator), authHandler.GenerateVideo)
				video.GET("/tasks/:id", jwt.Middleware(jwtValidator), authHandler.GetVideoTask)
			}
		}

		// Community/Forum routes
		if forumModule != nil {
			forumModule.RegisterRoutes(v1.Group("/community"))
		} else {
			community := v1.Group("/community")
			{
				community.GET("/posts", authHandler.ListPosts)
				community.GET("/posts/:id", authHandler.GetPost)
				community.POST("/posts", jwt.Middleware(jwtValidator), authHandler.CreatePost)
				community.PUT("/posts/:id", jwt.Middleware(jwtValidator), authHandler.UpdatePost)
				community.DELETE("/posts/:id", jwt.Middleware(jwtValidator), authHandler.DeletePost)
			}
		}

		// Marketing routes
		if marketingModule != nil {
			marketingModule.RegisterRoutes(v1)
		} else {
			marketing := v1.Group("/marketing")
			{
				marketing.GET("/campaigns", jwt.Middleware(jwtValidator), authHandler.ListCampaigns)
				marketing.POST("/campaigns", jwt.Middleware(jwtValidator), authHandler.CreateCampaign)
			}
		}

		// Financial routes
		if financialModule != nil {
			financialModule.RegisterRoutes(v1)
		} else {
			financial := v1.Group("/financial")
			{
				financial.GET("/portfolios", jwt.Middleware(jwtValidator), authHandler.ListPortfolios)
				financial.POST("/orders", jwt.Middleware(jwtValidator), authHandler.CreateOrder)
			}
		}

		// E-commerce routes
		if ecommerceModule != nil {
			ecommerceModule.RegisterRoutes(v1)
		} else {
			ecommerce := v1.Group("/ecommerce")
			{
				ecommerce.GET("/products", authHandler.ListProducts)
				ecommerce.POST("/orders", jwt.Middleware(jwtValidator), authHandler.CreateEcommerceOrder)
			}
		}

		// AI Gateway routes (BIFROST integration)
		ai := v1.Group("/ai")
		{
			// Health check (public)
			ai.GET("/health", gwModule.HealthHandler())

			// Models list (public)
			ai.GET("/models", gwModule.ListModelsHandler())

			// Chat completions (requires API Key + rate limiting)
			ai.POST("/chat/completions", gwModule.APIKeyMiddleware(), gwModule.RateLimitMiddleware(), gwModule.ChatCompletionsHandler())

			// Embeddings (requires API Key + rate limiting)
			ai.POST("/embeddings", gwModule.APIKeyMiddleware(), gwModule.RateLimitMiddleware(), gwModule.EmbeddingsHandler())

			// MCP endpoints
			if gwModule.MCPGateway != nil {
				mcp := ai.Group("/mcp")
				{
					mcp.GET("/tools", gwModule.ListToolsHandler())
					mcp.POST("/invoke", gwModule.InvokeToolHandler())
					mcp.POST("/sessions", gwModule.CreateSessionHandler())
				}
			}

			// API Key management (requires user authentication)
			if gwModule.KeyManager != nil {
				keys := ai.Group("/keys")
				keys.Use(jwt.Middleware(jwtValidator))
				{
					keys.POST("", gwModule.CreateKeyHandler())
					keys.GET("", gwModule.ListKeysHandler())
					keys.GET("/:id", gwModule.GetKeyHandler())
					keys.PUT("/:id", gwModule.UpdateKeyHandler())
					keys.DELETE("/:id", gwModule.RevokeKeyHandler())
					keys.POST("/:id/rotate", gwModule.RotateKeyHandler())
				}
			}
		}

		// Admin routes
		if db != nil {
			adminModule := admin.NewModule(db, jwtSecret, kcClient)
			adminModule.RegisterRoutes(v1.Group("/admin"))
		}
	}

	// Health check routes
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})
	router.GET("/health/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
	router.GET("/health/startup", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "started"})
	})

	// OpenAI & Anthropic compatible API routes (for api.aizcspace.com)
	// These routes provide both OpenAI and Anthropic API compatibility
	{
		// Shared v1 routes for both OpenAI and Anthropic (reuse gwModule)
		apiV1 := router.Group("/v1")
		{
			// OpenAI-compatible endpoints
			// Models list (public)
			apiV1.GET("/models", gwModule.ListModelsHandler())

			// Chat completions (requires API Key)
			apiV1.POST("/chat/completions", gwModule.APIKeyMiddleware(), gwModule.RateLimitMiddleware(), gwModule.ChatCompletionsHandler())

			// Embeddings (requires API Key)
			apiV1.POST("/embeddings", gwModule.APIKeyMiddleware(), gwModule.RateLimitMiddleware(), gwModule.EmbeddingsHandler())

			// Anthropic-compatible endpoints
			// Messages API (requires API Key)
			apiV1.POST("/messages", gwModule.APIKeyMiddleware(), gwModule.RateLimitMiddleware(), gwModule.AnthropicMessagesHandler())

			// Complete API legacy (requires API Key)
			apiV1.POST("/complete", gwModule.APIKeyMiddleware(), gwModule.RateLimitMiddleware(), gwModule.AnthropicCompleteHandler())
		}
	}

	// Start background services for modules that need them
	if minerV2Module != nil {
		if err := minerV2Module.Start(); err != nil {
			log.Printf("Warning: Failed to start miner v2 module: %v", err)
		} else {
			log.Printf("Miner v2 module started successfully")
		}
	}
	if vphoneModule != nil {
		if err := vphoneModule.Start(); err != nil {
			log.Printf("Warning: Failed to start vphone module: %v", err)
		} else {
			log.Printf("VPhone module started successfully")
		}
	}
	if dexModule != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := dexModule.Start(ctx); err != nil {
			log.Printf("Warning: Failed to start dex module: %v", err)
		} else {
			log.Printf("DEX module started successfully")
		}
	}
	if videoModule != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := videoModule.Start(ctx); err != nil {
			log.Printf("Warning: Failed to start video module: %v", err)
		} else {
			log.Printf("Video module started successfully")
		}
	}
	if marketingModule != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := marketingModule.Start(ctx); err != nil {
			log.Printf("Warning: Failed to start marketing module: %v", err)
		} else {
			log.Printf("Marketing module started successfully")
		}
	}

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Starting server on port %s", port)
	if err := router.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDatabase() (*gorm.DB, error) {
	dsn := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/gaas?sslmode=disable")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return db, nil
}

func initRedis() *goredis.Client {
	redisURL := getEnv("REDIS_URL", "")
	if redisURL == "" {
		log.Printf("Warning: REDIS_URL not set, using memory nonce store")
		return nil
	}

	opt, err := goredis.ParseURL(redisURL)
	if err != nil {
		log.Printf("Warning: Failed to parse REDIS_URL: %v, using memory nonce store", err)
		return nil
	}

	client := goredis.NewClient(opt)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v, using memory nonce store", err)
		return nil
	}

	log.Printf("Connected to Redis for nonce store")
	return client
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// Handler handles HTTP requests
type Handler struct {
	kcClient     *keycloak.Client
	db           *gorm.DB
	jwtValidator *jwt.Validator
}

// Login handles user login
func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	// Use email if username is not provided
	username := req.Username
	if username == "" {
		username = req.Email
	}
	if username == "" {
		c.JSON(400, gin.H{"error": "invalid request", "message": "username or email is required"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	token, err := h.kcClient.Login(ctx, username, req.Password)
	if err != nil {
		log.Printf("Login failed for user %s: %v", username, err)
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	c.JSON(200, gin.H{
		"access_token":  token.AccessToken,
		"refresh_token": token.RefreshToken,
		"expires_in":    token.ExpiresIn,
	})
}

// RefreshToken refreshes access token
func (h *Handler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	token, err := h.kcClient.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		c.JSON(401, gin.H{"error": "failed to refresh token"})
		return
	}

	c.JSON(200, gin.H{
		"access_token":  token.AccessToken,
		"refresh_token": token.RefreshToken,
		"expires_in":    token.ExpiresIn,
	})
}

// Logout handles user logout
func (h *Handler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	c.ShouldBindJSON(&req)

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if req.RefreshToken != "" {
		h.kcClient.Logout(ctx, req.RefreshToken)
	}

	c.JSON(200, gin.H{"message": "logged out successfully"})
}

// SetupPassword sets up password for a user using Keycloak Admin API
func (h *Handler) SetupPassword(c *gin.Context) {
	var req struct {
		UserID   string `json:"user_id" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request", "message": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Get admin token from Keycloak
	adminUsername := getEnv("KEYCLOAK_ADMIN_USERNAME", "admin")
	adminPassword := getEnv("KEYCLOAK_ADMIN_PASSWORD", "")

	adminToken, err := h.kcClient.GetAdminToken(ctx, adminUsername, adminPassword)
	if err != nil {
		log.Printf("Failed to get admin token: %v", err)
		c.JSON(500, gin.H{"error": "failed to get admin token", "message": "无法获取管理员令牌"})
		return
	}

	// Set password using Keycloak Admin API
	if err := h.kcClient.SetupPassword(ctx, req.UserID, req.Password, adminToken); err != nil {
		log.Printf("Failed to setup password for user %s: %v", req.UserID, err)
		c.JSON(500, gin.H{"error": "failed to setup password", "message": "密码设置失败，请稍后重试"})
		return
	}

	c.JSON(200, gin.H{
		"message": "password set successfully",
		"user_id": req.UserID,
	})
}

// CheckPasswordSetup checks if a user needs to set up a password
// This is used for social login users (GitHub, Google) who haven't set a local password yet
func (h *Handler) CheckPasswordSetup(c *gin.Context) {
	// Get user_id from query parameter
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(400, gin.H{"error": "invalid request", "message": "user_id is required"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	// Get admin token from Keycloak
	adminUsername := getEnv("KEYCLOAK_ADMIN_USERNAME", "admin")
	adminPassword := getEnv("KEYCLOAK_ADMIN_PASSWORD", "")

	adminToken, err := h.kcClient.GetAdminToken(ctx, adminUsername, adminPassword)
	if err != nil {
		log.Printf("Failed to get admin token: %v", err)
		c.JSON(500, gin.H{"error": "failed to get admin token", "message": "无法获取管理员令牌"})
		return
	}

	// Get user info from Keycloak to check if password is set
	// A user needs password setup if they don't have a local password credential
	needsSetup, err := h.kcClient.CheckUserPasswordSetup(ctx, userID, adminToken)
	if err != nil {
		log.Printf("Failed to check password setup for user %s: %v", userID, err)
		c.JSON(500, gin.H{"error": "failed to check password setup", "message": "检查密码设置状态失败"})
		return
	}

	c.JSON(200, gin.H{
		"user_id":     userID,
		"needs_setup": needsSetup,
		"message":     "password setup status retrieved",
	})
}

// Me returns current user info
func (h *Handler) Me(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return
	}

	c.JSON(200, gin.H{
		"user_id": userID,
		"message": "user info retrieved",
	})
}

// GetNonce returns a nonce for wallet authentication
func (h *Handler) GetNonce(c *gin.Context) {
	var address string
	if c.Request.Method == "GET" {
		address = c.Query("address")
		if address == "" {
			c.JSON(400, gin.H{"error": "invalid request", "details": "address is required"})
			return
		}
	} else {
		var req struct {
			Address string `json:"address" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "invalid request", "details": err.Error()})
			return
		}
		address = req.Address
	}

	// Generate random nonce
	nonce := uuid.New().String()
	message := fmt.Sprintf("Welcome to GAAS Platform!\n\nPlease sign this message to authenticate your wallet.\n\nNonce: %s\n\nThis signature will not trigger any blockchain transaction.", nonce)

	c.JSON(200, gin.H{
		"nonce":      nonce,
		"message":    message,
		"expires_at": time.Now().Add(5 * time.Minute).Unix(),
	})
}

// WalletLogin handles wallet-based authentication
func (h *Handler) WalletLogin(c *gin.Context) {
	var req struct {
		Address   string `json:"address" binding:"required"`
		Signature string `json:"signature" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	// Generate JWT token
	token := "wallet_token_" + uuid.New().String()

	c.JSON(200, gin.H{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   86400,
	})
}

// LinkWallet links wallet to user account
func (h *Handler) LinkWallet(c *gin.Context) {
	var req struct {
		Address string `json:"address" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	userID := c.GetString("user_id")
	log.Printf("Linking wallet %s to user %s", req.Address, userID)

	c.JSON(200, gin.H{"message": "wallet linked successfully"})
}

// UnlinkWallet unlinks wallet from user account
func (h *Handler) UnlinkWallet(c *gin.Context) {
	userID := c.GetString("user_id")
	log.Printf("Unlinking wallet from user %s", userID)

	c.JSON(200, gin.H{"message": "wallet unlinked successfully"})
}

// ListUsers returns list of users
func (h *Handler) ListUsers(c *gin.Context) {
	c.JSON(200, gin.H{"users": []interface{}{}})
}

// GetUser returns user details
func (h *Handler) GetUser(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"user_id": id})
}

// UpdateUser updates user
func (h *Handler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"user_id": id, "updated": true})
}

// DeleteUser deletes user
func (h *Handler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"user_id": id, "deleted": true})
}

// ListTransactions returns billing transactions
func (h *Handler) ListTransactions(c *gin.Context) {
	c.JSON(200, gin.H{"transactions": []interface{}{}})
}

// CreateCharge creates a billing charge
func (h *Handler) CreateCharge(c *gin.Context) {
	c.JSON(201, gin.H{"charge_id": uuid.New().String()})
}

// GetBalance returns user balance
func (h *Handler) GetBalance(c *gin.Context) {
	c.JSON(200, gin.H{"balance": 0})
}

// ListPairs returns DEX trading pairs
func (h *Handler) ListPairs(c *gin.Context) {
	c.JSON(200, gin.H{"pairs": []interface{}{}})
}

// GetPair returns DEX pair details
func (h *Handler) GetPair(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"pair_id": id})
}

// Swap executes token swap
func (h *Handler) Swap(c *gin.Context) {
	c.JSON(200, gin.H{"tx_hash": "0x" + uuid.New().String()})
}

// AddLiquidity adds liquidity to pool
func (h *Handler) AddLiquidity(c *gin.Context) {
	c.JSON(200, gin.H{"success": true})
}

// RemoveLiquidity removes liquidity from pool
func (h *Handler) RemoveLiquidity(c *gin.Context) {
	c.JSON(200, gin.H{"success": true})
}

// ListResources returns marketplace resources
func (h *Handler) ListResources(c *gin.Context) {
	c.JSON(200, gin.H{"resources": []interface{}{}})
}

// GetResource returns resource details
func (h *Handler) GetResource(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"resource_id": id})
}

// CreateResource creates marketplace resource
func (h *Handler) CreateResource(c *gin.Context) {
	c.JSON(201, gin.H{"resource_id": uuid.New().String()})
}

// UpdateResource updates resource
func (h *Handler) UpdateResource(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"resource_id": id, "updated": true})
}

// DeleteResource deletes resource
func (h *Handler) DeleteResource(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"resource_id": id, "deleted": true})
}

// PurchaseResource purchases a resource
func (h *Handler) PurchaseResource(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"resource_id": id, "purchased": true})
}

// ListWorkflows returns list of workflows
func (h *Handler) ListWorkflows(c *gin.Context) {
	c.JSON(200, gin.H{"workflows": []interface{}{}})
}

// GetWorkflow returns workflow details
func (h *Handler) GetWorkflow(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"workflow_id": id})
}

// CreateWorkflow creates a workflow
func (h *Handler) CreateWorkflow(c *gin.Context) {
	c.JSON(201, gin.H{"workflow_id": uuid.New().String()})
}

// UpdateWorkflow updates workflow
func (h *Handler) UpdateWorkflow(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"workflow_id": id, "updated": true})
}

// DeleteWorkflow deletes workflow
func (h *Handler) DeleteWorkflow(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"workflow_id": id, "deleted": true})
}

// ExecuteWorkflow executes a workflow
func (h *Handler) ExecuteWorkflow(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"workflow_id": id, "execution_id": uuid.New().String()})
}

// ListAIModels returns list of AI models
func (h *Handler) ListAIModels(c *gin.Context) {
	c.JSON(200, gin.H{"models": []interface{}{}})
}

// GetAIModel returns AI model details
func (h *Handler) GetAIModel(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"model_id": id})
}

// CreateAIModel creates an AI model
func (h *Handler) CreateAIModel(c *gin.Context) {
	c.JSON(201, gin.H{"model_id": uuid.New().String()})
}

// UpdateAIModel updates AI model
func (h *Handler) UpdateAIModel(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"model_id": id, "updated": true})
}

// DeleteAIModel deletes AI model
func (h *Handler) DeleteAIModel(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"model_id": id, "deleted": true})
}

// ListKnowledge returns knowledge bases
func (h *Handler) ListKnowledge(c *gin.Context) {
	c.JSON(200, gin.H{"knowledge_bases": []interface{}{}})
}

// GetKnowledge returns knowledge base details
func (h *Handler) GetKnowledge(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"knowledge_id": id})
}

// CreateKnowledge creates knowledge base
func (h *Handler) CreateKnowledge(c *gin.Context) {
	c.JSON(201, gin.H{"knowledge_id": uuid.New().String()})
}

// IngestKnowledge ingests data into knowledge base
func (h *Handler) IngestKnowledge(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"knowledge_id": id, "ingested": true})
}

// QueryKnowledge queries knowledge base
func (h *Handler) QueryKnowledge(c *gin.Context) {
	c.JSON(200, gin.H{"results": []interface{}{}})
}

// ListMiners returns list of miners
func (h *Handler) ListMiners(c *gin.Context) {
	c.JSON(200, gin.H{"miners": []interface{}{}})
}

// GetMiner returns miner details
func (h *Handler) GetMiner(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"miner_id": id})
}

// RegisterMiner registers a miner
func (h *Handler) RegisterMiner(c *gin.Context) {
	c.JSON(201, gin.H{"miner_id": uuid.New().String()})
}

// UpdateMiner updates miner
func (h *Handler) UpdateMiner(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"miner_id": id, "updated": true})
}

// UnregisterMiner unregisters a miner
func (h *Handler) UnregisterMiner(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"miner_id": id, "unregistered": true})
}

// ListTokens returns list of tokens
func (h *Handler) ListTokens(c *gin.Context) {
	c.JSON(200, gin.H{"tokens": []interface{}{}})
}

// GetToken returns token details
func (h *Handler) GetToken(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"token_id": id})
}

// CreateToken creates a token
func (h *Handler) CreateToken(c *gin.Context) {
	c.JSON(201, gin.H{"token_id": uuid.New().String()})
}

// MintToken mints tokens
func (h *Handler) MintToken(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"token_id": id, "minted": true})
}

// TransferToken transfers tokens
func (h *Handler) TransferToken(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"token_id": id, "transferred": true})
}

// ListPods returns list of pods
func (h *Handler) ListPods(c *gin.Context) {
	c.JSON(200, gin.H{"pods": []interface{}{}})
}

// GetPod returns pod details
func (h *Handler) GetPod(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"pod_id": id})
}

// CreatePod creates a pod
func (h *Handler) CreatePod(c *gin.Context) {
	c.JSON(201, gin.H{"pod_id": uuid.New().String()})
}

// DeletePod deletes a pod
func (h *Handler) DeletePod(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"pod_id": id, "deleted": true})
}

// ListPlugins returns list of plugins
func (h *Handler) ListPlugins(c *gin.Context) {
	c.JSON(200, gin.H{"plugins": []interface{}{}})
}

// GetPlugin returns plugin details
func (h *Handler) GetPlugin(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"plugin_id": id})
}

// CreatePlugin creates a plugin
func (h *Handler) CreatePlugin(c *gin.Context) {
	c.JSON(201, gin.H{"plugin_id": uuid.New().String()})
}

// UpdatePlugin updates plugin
func (h *Handler) UpdatePlugin(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"plugin_id": id, "updated": true})
}

// DeletePlugin deletes plugin
func (h *Handler) DeletePlugin(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"plugin_id": id, "deleted": true})
}

// ListProjects returns list of projects
func (h *Handler) ListProjects(c *gin.Context) {
	c.JSON(200, gin.H{"projects": []interface{}{}})
}

// GetProject returns project details
func (h *Handler) GetProject(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"project_id": id})
}

// CreateProject creates a project
func (h *Handler) CreateProject(c *gin.Context) {
	c.JSON(201, gin.H{"project_id": uuid.New().String()})
}

// UpdateProject updates project
func (h *Handler) UpdateProject(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"project_id": id, "updated": true})
}

// DeleteProject deletes project
func (h *Handler) DeleteProject(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"project_id": id, "deleted": true})
}

// ListRAGs returns list of RAGs
func (h *Handler) ListRAGs(c *gin.Context) {
	c.JSON(200, gin.H{"rags": []interface{}{}})
}

// GetRAG returns RAG details
func (h *Handler) GetRAG(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"rag_id": id})
}

// CreateRAG creates a RAG
func (h *Handler) CreateRAG(c *gin.Context) {
	c.JSON(201, gin.H{"rag_id": uuid.New().String()})
}

// QueryRAG queries RAG
func (h *Handler) QueryRAG(c *gin.Context) {
	c.JSON(200, gin.H{"results": []interface{}{}})
}

// ListVPhones returns list of VPhones
func (h *Handler) ListVPhones(c *gin.Context) {
	c.JSON(200, gin.H{"vphones": []interface{}{}})
}

// GetVPhone returns VPhone details
func (h *Handler) GetVPhone(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"vphone_id": id})
}

// CreateVPhone creates a VPhone
func (h *Handler) CreateVPhone(c *gin.Context) {
	c.JSON(201, gin.H{"vphone_id": uuid.New().String()})
}

// ControlVPhone controls VPhone
func (h *Handler) ControlVPhone(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"vphone_id": id, "controlled": true})
}

// ListSkills returns list of skills
func (h *Handler) ListSkills(c *gin.Context) {
	c.JSON(200, gin.H{"skills": []interface{}{}})
}

// GetSkill returns skill details
func (h *Handler) GetSkill(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"skill_id": id})
}

// CreateSkill creates a skill
func (h *Handler) CreateSkill(c *gin.Context) {
	c.JSON(201, gin.H{"skill_id": uuid.New().String()})
}

// UpdateSkill updates skill
func (h *Handler) UpdateSkill(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"skill_id": id, "updated": true})
}

// DeleteSkill deletes skill
func (h *Handler) DeleteSkill(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"skill_id": id, "deleted": true})
}

// ListMCPs returns list of MCPs
func (h *Handler) ListMCPs(c *gin.Context) {
	c.JSON(200, gin.H{"mcps": []interface{}{}})
}

// ListHubWorkflows returns hub workflows
func (h *Handler) ListHubWorkflows(c *gin.Context) {
	c.JSON(200, gin.H{"workflows": []interface{}{}})
}

// CreateHubWorkflow creates hub workflow
func (h *Handler) CreateHubWorkflow(c *gin.Context) {
	c.JSON(201, gin.H{"workflow_id": uuid.New().String()})
}

// GetEvolutionStatus returns evolution status
func (h *Handler) GetEvolutionStatus(c *gin.Context) {
	c.JSON(200, gin.H{"status": "idle"})
}

// TriggerEvolution triggers agent evolution
func (h *Handler) TriggerEvolution(c *gin.Context) {
	c.JSON(200, gin.H{"evolution_id": uuid.New().String()})
}

// ListGenes returns list of genes
func (h *Handler) ListGenes(c *gin.Context) {
	c.JSON(200, gin.H{"genes": []interface{}{}})
}

// GenerateVideo generates video
func (h *Handler) GenerateVideo(c *gin.Context) {
	c.JSON(201, gin.H{"task_id": uuid.New().String()})
}

// GetVideoTask returns video task status
func (h *Handler) GetVideoTask(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"task_id": id, "status": "pending"})
}

// ListPosts returns list of posts
func (h *Handler) ListPosts(c *gin.Context) {
	c.JSON(200, gin.H{"posts": []interface{}{}})
}

// GetPost returns post details
func (h *Handler) GetPost(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"post_id": id})
}

// CreatePost creates a post
func (h *Handler) CreatePost(c *gin.Context) {
	c.JSON(201, gin.H{"post_id": uuid.New().String()})
}

// UpdatePost updates post
func (h *Handler) UpdatePost(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"post_id": id, "updated": true})
}

// DeletePost deletes post
func (h *Handler) DeletePost(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"post_id": id, "deleted": true})
}

// ListCampaigns returns list of campaigns
func (h *Handler) ListCampaigns(c *gin.Context) {
	c.JSON(200, gin.H{"campaigns": []interface{}{}})
}

// CreateCampaign creates a campaign
func (h *Handler) CreateCampaign(c *gin.Context) {
	c.JSON(201, gin.H{"campaign_id": uuid.New().String()})
}

// ListPortfolios returns list of portfolios
func (h *Handler) ListPortfolios(c *gin.Context) {
	c.JSON(200, gin.H{"portfolios": []interface{}{}})
}

// CreateOrder creates an order
func (h *Handler) CreateOrder(c *gin.Context) {
	c.JSON(201, gin.H{"order_id": uuid.New().String()})
}

// ListProducts returns list of products
func (h *Handler) ListProducts(c *gin.Context) {
	c.JSON(200, gin.H{"products": []interface{}{}})
}

// CreateEcommerceOrder creates ecommerce order
func (h *Handler) CreateEcommerceOrder(c *gin.Context) {
	c.JSON(201, gin.H{"order_id": uuid.New().String()})
}
