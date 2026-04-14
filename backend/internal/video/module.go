// Package video provides AI-powered video generation, editing, subtitle, and enhancement services.
//
// The video module is organized into several sub-packages:
//
// - generation: AI video generation (text-to-video, image-to-video, AnimateDiff)
// - editing: AI video editing (smart clip, scene replace, inpainting, face swap)
// - subtitle: AI subtitle generation (ASR, translation, lip sync)
// - enhancement: Video enhancement (upscale, style transfer, denoise)
// - storage: Video storage and CDN management
// - workflow: Pipeline orchestration for video processing
// - types: Shared type definitions
// - api: HTTP API handlers
//
// Example usage:
//
//	import "gaas-platform/backend/internal/video"
//
//	// Create a video generator
//	generator := video.NewVideoGenerator(userID, config, registry, storage)
//	generator.Run(ctx)
//
//	// Submit a generation task
//	task := &generation.GenerationTask{
//		GenerationType: generation.TypeTextToVideo,
//		Config: generation.GenerationConfig{
//			Prompt: "A cinematic scene of...",
//			Width:  1920,
//			Height: 1080,
//		},
//	}
//	generator.SubmitTask(task)
//
package video

import (
	"context"
	"log"
	"log/slog"
	"os"

	"gaas-platform/backend/internal/harvester/client"
	"gaas-platform/backend/internal/video/api"
	"gaas-platform/backend/internal/video/domain"
	"gaas-platform/backend/internal/video/editing"
	"gaas-platform/backend/internal/video/enhancement"
	"gaas-platform/backend/internal/video/generation"
	"gaas-platform/backend/internal/video/handler"
	"gaas-platform/backend/internal/video/repository"
	"gaas-platform/backend/internal/video/scheduler"
	"gaas-platform/backend/internal/video/service"
	"gaas-platform/backend/internal/video/storage"
	"gaas-platform/backend/internal/video/subtitle"
	videotypes "gaas-platform/backend/internal/video/types"
	"gaas-platform/backend/internal/video/workflow"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module 视频模块
type Module struct {
	DB                *gorm.DB
	GenerationService *generation.VideoGenerationService
	Editor            *editing.VideoEditor
	SubtitleEngine    *subtitle.SubtitleEngine
	EnhancementEngine *enhancement.EnhancementEngine
	StorageManager    *storage.StorageManager
	WorkflowEngine    *workflow.WorkflowEngine
	Handler           *api.Handler
	NewHandler        *handler.Handler
	Scheduler         *scheduler.Scheduler
}

// Config 模块配置
type Config struct {
	DB                     *gorm.DB
	MaxGenerationWorkers   int
	MaxEnhancementWorkers  int
	StorageConfig          storage.StorageConfig
	ModelRegistry          *generation.ModelRegistry
	HarvesterClient        *client.K8sClient
	NATSURL                string
}

// NewModule 创建视频模块
func NewModule(cfg *Config) (*Module, error) {
	// 创建工作流引擎
	workflowEngine := workflow.NewWorkflowEngine(10)
	workflowEngine.CreatePresetPipelines()

	// 创建生成服务
	genService := generation.NewVideoGenerationService(
		cfg.ModelRegistry,
		nil, // storage manager
		cfg.MaxGenerationWorkers,
	)

	// 创建其他服务
	editor := &editing.VideoEditor{}
	subEngine := &subtitle.SubtitleEngine{}
	enhEngine := &enhancement.EnhancementEngine{}
	storageManager := &storage.StorageManager{}

	// 创建API处理器
	handlerAPI := api.NewHandler(genService, editor, subEngine, enhEngine, storageManager, workflowEngine)

	// Initialize new domain-driven services
	repo := repository.NewRepository(cfg.DB)

	projectSvc := service.NewProjectService(repo.Project, repo.Task, repo.Asset, repo.Scene)
	assetSvc := service.NewAssetService(repo.Asset)

	// Get DeerFlow URL from environment
	deerflowURL := os.Getenv("DEERFLOW_URL")
	if deerflowURL == "" {
		deerflowURL = "http://localhost:2026"
	}
	aiSvc := service.NewAIService(repo.AIGeneration, repo.Project, deerflowURL)
	renderSvc := service.NewRenderService(repo.Task, repo.Project, nil)
	sceneSvc := service.NewSceneService(repo.Scene, repo.Project, repo.Asset)

	// Initialize Harvester client for VM management
	var harvesterClient *client.K8sClient
	if cfg.HarvesterClient != nil {
		harvesterClient = cfg.HarvesterClient
	} else if kubeconfig := os.Getenv("KUBECONFIG"); kubeconfig != "" {
		var err error
		harvesterClient, err = client.NewK8sClient(kubeconfig, slog.Default())
		if err != nil {
			log.Printf("Warning: failed to create Harvester client: %v", err)
		}
	}

	// Initialize scheduler
	var sched *scheduler.Scheduler
	if harvesterClient != nil {
		schedConfig := scheduler.DefaultSchedulerConfig()
		if cfg.NATSURL != "" {
			schedConfig.NATSURL = cfg.NATSURL
		} else if natsURL := os.Getenv("NATS_URL"); natsURL != "" {
			schedConfig.NATSURL = natsURL
		}

		var err error
		sched, err = scheduler.NewScheduler(repo.Task, repo.Project, renderSvc, harvesterClient, schedConfig, nil)
		if err != nil {
			log.Printf("Warning: failed to create scheduler: %v", err)
		}
	}

	// Initialize new handler
	newHandler := handler.NewHandler(projectSvc, assetSvc, aiSvc, renderSvc, sceneSvc, sched)

	module := &Module{
		DB:                cfg.DB,
		GenerationService: genService,
		Editor:            editor,
		SubtitleEngine:    subEngine,
		EnhancementEngine: enhEngine,
		StorageManager:    storageManager,
		WorkflowEngine:    workflowEngine,
		Handler:           handlerAPI,
		NewHandler:        newHandler,
		Scheduler:         sched,
	}

	return module, nil
}

// Start 启动模块
func (m *Module) Start(ctx context.Context) error {
	// 启动工作流引擎
	m.WorkflowEngine.Start(ctx)

	// 启动生成服务
	m.GenerationService.Start(ctx)

	// Start scheduler if available
	if m.Scheduler != nil {
		if err := m.Scheduler.Start(ctx); err != nil {
			return err
		}
	}

	return nil
}

// RegisterRoutes 注册路由
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
	m.NewHandler.RegisterRoutes(router)
}

// AutoMigrate 自动迁移数据库
func (m *Module) AutoMigrate() error {
	return m.DB.AutoMigrate(
		&videotypes.Task{},
		&videotypes.Video{},
		&videotypes.VideoProject{},
		&videotypes.VideoAsset{},
		&domain.VideoProject{},
		&domain.RenderTask{},
		&domain.Asset{},
		&domain.AIGenerationRequest{},
		&domain.VideoScene{},
	)
}

// Version 返回模块版本
func (m *Module) Version() string {
	return "v1.0.0"
}

// Name 返回模块名称
func (m *Module) Name() string {
	return "video"
}
