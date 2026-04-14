// Package user provides user module for GAAS Platform
package user

import (
	"log/slog"

	"gaas-platform/backend/internal/apikey"
	"gaas-platform/backend/internal/auth/keycloak"
	billingRepo "gaas-platform/backend/internal/billing/repository"
	billingService "gaas-platform/backend/internal/billing/service"
	knowledgerepo "gaas-platform/backend/internal/knowledge/repository"
	notificationRepo "gaas-platform/backend/internal/notifications/repository"
	notificationService "gaas-platform/backend/internal/notifications/service"
	"gaas-platform/backend/internal/user/api"
	"gaas-platform/backend/internal/user/repository"
	"gaas-platform/backend/internal/user/service"
	workspacerepo "gaas-platform/backend/internal/workspace/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents the user module
type Module struct {
	db         *gorm.DB
	service    *service.V2Service
	handler    *api.V2Handler
	logger     *slog.Logger
}

// NewModule creates a new user module
func NewModule(db *gorm.DB, logger *slog.Logger, keycloakClient *keycloak.Client) (*Module, error) {
	// Create repositories
	userRepo := repository.NewUserRepository(db)
	knowledgeRepo := knowledgerepo.NewGormKnowledgeBaseRepository(db)
	docRepo := knowledgerepo.NewGormDocumentRepository(db)
	workspaceRepo := workspacerepo.NewGormWorkspaceRepository(db)
	billingRepository := billingRepo.NewGormBillingRepository(db)

	// Create services
	billingSvc := billingService.NewBillingService(billingRepository, logger)
	notifRepo := notificationRepo.NewGormNotificationRepository(db)
	notifSvc := notificationService.NewNotificationService(notifRepo)
	svc := service.NewV2Service(keycloakClient, userRepo, knowledgeRepo, docRepo, workspaceRepo, billingSvc, notifSvc)

	// Create API key service
	apiKeyRepo := apikey.NewGormRepository(db)
	apiKeySvc := apikey.NewService(apiKeyRepo)

	// Create handler
	handler := api.NewV2Handler(svc, apiKeySvc)

	return &Module{
		db:      db,
		service: svc,
		handler: handler,
		logger:  logger,
	}, nil
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.handler.RegisterV2Routes(router)
}

// GetService returns the user service
func (m *Module) GetService() *service.V2Service {
	return m.service
}
