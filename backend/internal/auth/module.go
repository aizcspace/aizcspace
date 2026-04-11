// Package auth provides module initialization
package auth

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	goredis "github.com/go-redis/redis/v8"
	"gorm.io/gorm"

	"gaas-platform/backend/internal/auth/jwt"
	userrepo "gaas-platform/backend/internal/user/repository"
	walletservice "gaas-platform/backend/internal/wallet/service"
)

// Module represents auth module
type Module struct {
	Handler              *Handler
	WalletHandler        *WalletHandler
	SyncUserHandler      *SyncUserHandler
	SocialBindingHandler *SocialBindingHandler
	Validator            *jwt.Validator
	keycloakClient       *KeycloakClient
}

// NewModule creates a new auth module
func NewModule(
	db *gorm.DB,
	keycloakURL, realm, clientID, clientSecret string,
	jwtSecret []byte,
	userRepo *userrepo.UserRepository,
	walletSvc *walletservice.WalletService,
	logger *slog.Logger,
	redisClient ...*goredis.Client,
) *Module {
	validator := jwt.NewValidatorWithSecret(jwtSecret)
	keycloakClient := NewKeycloakClient(keycloakURL, realm, clientID, clientSecret)

	handler := NewHandler(keycloakURL, realm, clientID, clientSecret, jwtSecret, userRepo)

	// 传递 Redis 客户端（如果提供）
	var rdb *goredis.Client
	if len(redisClient) > 0 {
		rdb = redisClient[0]
	}
	walletHandler := NewWalletHandler(keycloakURL, realm, clientID, clientSecret, jwtSecret, userRepo, walletSvc, rdb)

	syncUserHandler := NewSyncUserHandler(keycloakClient, userRepo, walletSvc, jwtSecret, logger)
	socialBindingHandler := NewSocialBindingHandler(keycloakClient)

	return &Module{
		Handler:              handler,
		WalletHandler:        walletHandler,
		SyncUserHandler:      syncUserHandler,
		SocialBindingHandler: socialBindingHandler,
		Validator:            validator,
		keycloakClient:       keycloakClient,
	}
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	if m.Handler != nil && m.WalletHandler != nil && m.Validator != nil {
		RegisterRoutes(router, m.Handler, m.Validator)
		RegisterWalletRoutes(router, m.WalletHandler, m.Validator)
	}
	if m.SyncUserHandler != nil {
		RegisterSyncUserRoutes(router, m.SyncUserHandler)
	}
	if m.SocialBindingHandler != nil && m.Validator != nil && m.keycloakClient != nil {
		RegisterSocialBindingRoutes(router, m.keycloakClient, m.Validator)
	}
}
