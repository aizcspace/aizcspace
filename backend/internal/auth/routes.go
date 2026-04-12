package auth

import (
	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/auth/jwt"
)

// RegisterRoutes registers authentication routes
func RegisterRoutes(router *gin.RouterGroup, handler *Handler, validator *jwt.Validator) {
	auth := router.Group("/auth")
	{
		// Public routes
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
		auth.POST("/refresh", handler.RefreshToken)
		auth.POST("/logout", handler.Logout)
		auth.POST("/setup-password", handler.SetupPassword)
		auth.GET("/check-password-setup", handler.CheckPasswordSetup)

		// Protected routes
		auth.GET("/me", jwt.Middleware(validator), handler.Me)
	}
}

// RegisterSyncUserRoutes 注册用户同步路由（社交登录后调用）
func RegisterSyncUserRoutes(router *gin.RouterGroup, syncHandler *SyncUserHandler) {
	router.POST("/auth/sync-user", syncHandler.SyncUser)
}

// RegisterWalletRoutes registers wallet authentication routes
func RegisterWalletRoutes(router *gin.RouterGroup, walletHandler *WalletHandler, validator *jwt.Validator) {
	wallet := router.Group("/auth/wallet")
	{
		// Public routes
		wallet.GET("/nonce", walletHandler.GetNonce)
		wallet.POST("/nonce", walletHandler.GetNonce)
		wallet.POST("/login", walletHandler.Login)
		wallet.POST("/create-user", walletHandler.CreateWalletUser)

		// Protected routes
		wallet.POST("/link", jwt.Middleware(validator), walletHandler.LinkWallet)
		wallet.POST("/unlink", jwt.Middleware(validator), walletHandler.UnlinkWallet)
	}
}

// RegisterSocialBindingRoutes registers social account binding routes
func RegisterSocialBindingRoutes(router *gin.RouterGroup, keycloakClient *KeycloakClient, validator *jwt.Validator) {
	socialHandler := NewSocialBindingHandler(keycloakClient)

	social := router.Group("/auth/social")
	{
		// Protected routes - require authentication
		social.GET("/identities", jwt.Middleware(validator), socialHandler.GetSocialIdentities)
		social.POST("/link", jwt.Middleware(validator), socialHandler.LinkSocialAccount)
		social.POST("/unlink", jwt.Middleware(validator), socialHandler.UnlinkSocialAccount)

		// Public routes
		social.GET("/check", socialHandler.CheckSocialAccount)
		social.GET("/auth-url", socialHandler.GetSocialAuthURL)
	}
}
