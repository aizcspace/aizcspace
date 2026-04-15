// Package vphone provides module initialization
package vphone

import (
	"context"
	"fmt"
	"log/slog"
	"time"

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

	// Helper to resolve device serial from instance ID
	serialResolver := func(instanceID string) (string, error) {
		return deviceManager.GetSerialByInstanceID(context.Background(), instanceID)
	}

	// Create stream service
	inputHandler := func(instanceID string, input stream.InputEvent) error {
		serial, err := serialResolver(instanceID)
		if err != nil {
			return err
		}
		switch input.Type {
		case "touch", "click":
			return adbClient.Tap(serial, int(input.X), int(input.Y))
		case "swipe":
			return adbClient.Swipe(serial, int(input.X), int(input.Y), int(input.X2), int(input.Y2), 300)
		case "type":
			return adbClient.InputText(serial, input.Text)
		case "key":
			return adbClient.PressKey(serial, input.KeyCode)
		default:
			return nil
		}
	}
	streamService := stream.NewWebRTCService(logger, inputHandler)

	// Create automation engine
	automationRepo := repository.NewGormAutomationRepository(db)
	automationEngine := automation.NewEngine(automationRepo, adbClient, logger, serialResolver)

	// Create app manager
	appRepo := repository.NewGormAppRepository(db)
	appManager := app.NewManager(appRepo, adbClient, logger, serialResolver)

	// Create AI agent
	visionModel := ai.NewLiteLLMVisionModel()
	aiAgent := ai.NewAgent(
		visionModel,
		logger,
		func(instanceID string, action ai.Action) error {
			serial, err := serialResolver(instanceID)
			if err != nil {
				return err
			}
			switch action.Type {
			case "click":
				x, _ := action.Params["x"].(float64)
				y, _ := action.Params["y"].(float64)
				return adbClient.Tap(serial, int(x), int(y))
			case "swipe":
				x1, _ := action.Params["x1"].(float64)
				y1, _ := action.Params["y1"].(float64)
				x2, _ := action.Params["x2"].(float64)
				y2, _ := action.Params["y2"].(float64)
				duration, _ := action.Params["duration"].(float64)
				return adbClient.Swipe(serial, int(x1), int(y1), int(x2), int(y2), int(duration))
			case "type":
				text, _ := action.Params["text"].(string)
				return adbClient.InputText(serial, text)
			case "wait":
				duration, _ := action.Params["duration"].(float64)
				time.Sleep(time.Duration(duration) * time.Millisecond)
				return nil
			default:
				return fmt.Errorf("unsupported action type: %s", action.Type)
			}
		},
		func(instanceID string) ([]byte, error) {
			serial, err := serialResolver(instanceID)
			if err != nil {
				return nil, err
			}
			return adbClient.Screenshot(serial)
		},
	)

	// Create Harvester client (optional - will be nil if not configured)
	var harvesterClient remote.HarvesterClient
	// harvesterClient, _ = remote.NewHarvesterClient("", logger)

	// Create container client (Docker / Moyunteng)
	containerClient := client.NewDockerClient("")

	// Create instance service
	instanceService := service.NewInstanceService(instanceRepo, containerClient, logger)

	// Create handler
	handler := api.NewHandler(instanceService, deviceManager, streamService, automationEngine, appManager, aiAgent, adbClient)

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
		if err := m.DeviceManager.StartMonitoring(context.Background()); err != nil {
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


