// Package vphone provides module initialization
package vphone

import (
	"log/slog"

	"gaas-platform/backend/internal/vphone/ai"
	"gaas-platform/backend/internal/vphone/api"
	"gaas-platform/backend/internal/vphone/app"
	"gaas-platform/backend/internal/vphone/automation"
	"gaas-platform/backend/internal/vphone/client"
	"gaas-platform/backend/internal/vphone/device"
	"gaas-platform/backend/internal/vphone/remote"
	"gaas-platform/backend/internal/vphone/repository"
	"gaas-platform/backend/internal/vphone/service"
	"gaas-platform/backend/internal/vphone/stream"
	"gaas-platform/backend/internal/vphone/types"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents vphone module
type Module struct {
	Handler            *api.Handler
	InstanceService    service.InstanceService
	DeviceManager      device.Manager
	AutomationEngine   automation.Engine
	AppManager         app.Manager
	StreamService      stream.WebRTCService
	HarvesterClient    remote.HarvesterClient
}

// NewModule creates a new vphone module
func NewModule(db *gorm.DB, logger *slog.Logger) *Module {
	if logger == nil {
		logger = slog.Default()
	}

	// Auto-migrate types
	db.AutoMigrate(
		&types.Instance{},
		&types.Task{},
		&types.Device{},
		&app.App{},
		&app.InstanceApp{},
		&repository.ScriptModel{},
	)

	// Create repositories
	instanceRepo := repository.NewGormInstanceRepository(db)
	deviceRepo := device.NewGormRepository(db)

	// Create ADB client
	adbClient := client.NewADBClient()

	// Create device manager
	deviceManager := device.NewManager(deviceRepo, logger)

	// Create stream service
	inputHandler := func(instanceID string, input stream.InputEvent) error {
		// TODO: Implement input handling via ADB
		return nil
	}
	streamService := stream.NewWebRTCService(logger, inputHandler)

	// Create automation engine
	automationRepo := repository.NewGormAutomationRepository(db)
	automationEngine := automation.NewEngine(automationRepo, adbClient, logger)

	// Create app manager
	appRepo := repository.NewGormAppRepository(db)
	appManager := app.NewManager(appRepo, adbClient, logger)

	// Create AI agent
	visionModel := ai.NewLiteLLMVisionModel()
	aiAgent := ai.NewAgent(
		visionModel,
		logger,
		func(instanceID string, action ai.Action) error {
			// TODO: Implement action execution
			return nil
		},
		func(instanceID string) ([]byte, error) {
			// TODO: Implement screenshot retrieval
			return nil, nil
		},
	)

	// Create Harvester client (optional - will be nil if not configured)
	var harvesterClient remote.HarvesterClient
	// harvesterClient, _ = remote.NewHarvesterClient("", logger)

	// Create instance service
	instanceService := service.NewInstanceService(instanceRepo, logger)

	// Create handler
	handler := api.NewHandler(instanceService, deviceManager, streamService, automationEngine, appManager, aiAgent)

	return &Module{
		Handler:          handler,
		InstanceService:  instanceService,
		DeviceManager:    deviceManager,
		AutomationEngine: automationEngine,
		AppManager:       appManager,
		StreamService:    streamService,
		HarvesterClient:  harvesterClient,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}

// Start starts the module services
func (m *Module) Start() error {
	// Start device monitoring
	if m.DeviceManager != nil {
		if err := m.DeviceManager.StartMonitoring(nil); err != nil {
			return err
		}
	}
	return nil
}

// Stop stops the module services
func (m *Module) Stop() {
	if m.DeviceManager != nil {
		m.DeviceManager.StopMonitoring()
	}
}


