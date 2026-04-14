// Package api provides HTTP handlers for admin module
package api

import (
	"log/slog"
	"os"
	"strconv"
	"strings"

	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/service"
	"gaas-platform/backend/internal/admin/types"
	"gaas-platform/backend/internal/auth/jwt"
	"gaas-platform/backend/internal/auth/keycloak"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler provides HTTP handlers for admin module
type Handler struct {
	adminService      *service.AdminService
	rbacService       *service.RBACService
	auditService      *service.AuditService
	configService     *service.ConfigService
	aiGatewayService  *service.AIGatewayService
	jwtValidator      *jwt.Validator
	keycloakClient    *keycloak.Client
	db                *gorm.DB
}

// NewHandler creates a new admin handler
func NewHandler(
	adminService *service.AdminService,
	rbacService *service.RBACService,
	auditService *service.AuditService,
	configService *service.ConfigService,
	aiGatewayService *service.AIGatewayService,
	jwtValidator *jwt.Validator,
	keycloakClient *keycloak.Client,
	db *gorm.DB,
) *Handler {
	return &Handler{
		adminService:     adminService,
		rbacService:      rbacService,
		auditService:     auditService,
		configService:    configService,
		aiGatewayService: aiGatewayService,
		jwtValidator:     jwtValidator,
		keycloakClient:   keycloakClient,
		db:               db,
	}
}

// authMiddleware creates a middleware that validates admin token
// Supports both custom admin tokens (backward compatibility) and Keycloak JWT tokens
func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			slog.Info("admin auth failed: no authorization header", "path", c.Request.URL.Path)
			c.JSON(401, Response{Error: "unauthorized"})
			c.Abort()
			return
		}

		// Extract Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			slog.Info("admin auth failed: invalid authorization header format", "path", c.Request.URL.Path)
			c.JSON(401, Response{Error: "invalid authorization header format"})
			c.Abort()
			return
		}

		token := parts[1]
		tokenPrefix := ""
		if len(token) > 20 {
			tokenPrefix = token[:20]
		}

		// 1. Try custom admin token first (backward compatibility)
		adminID, ok := h.adminService.ValidateToken(token)
		if ok {
			slog.Info("admin auth passed: custom admin token", "path", c.Request.URL.Path, "admin_id", adminID)
			c.Set("admin_id", adminID)
			c.Next()
			return
		}

		// 2. Fall back to local JWT validator (HS256 tokens from our own auth)
		if h.jwtValidator != nil {
			claims, err := h.jwtValidator.Validate(token)
			if err == nil && claims != nil {
				slog.Info("admin auth: local JWT validated", "path", c.Request.URL.Path, "email", claims.Email, "roles", claims.Roles)
				// Check if user has admin or super-admin role
				if claims.IsAdmin() || claims.HasRole("super-admin") {
					// Use user_id or subject as admin identifier
					userID := claims.UserID
					if userID == "" {
						userID = claims.Subject
					}
					if userID != "" {
						slog.Info("admin auth passed: JWT with admin role", "path", c.Request.URL.Path, "user_id", userID)
						c.Set("admin_id", userID)
						c.Next()
						return
					}
				}
				// Fallback: if JWT is valid but doesn't have admin role, check admin table
				if h.db != nil {
					adminRepo := repository.NewGormAdminRepository(h.db)
					if claims.Email != "" {
						admin, dbErr := adminRepo.GetByEmail(c.Request.Context(), claims.Email)
						if dbErr == nil && admin != nil && admin.Status == types.AdminStatusActive {
							slog.Info("admin auth passed: JWT user found in admin table by email", "path", c.Request.URL.Path, "admin_id", admin.ID)
							c.Set("admin_id", admin.ID)
							c.Next()
							return
						}
					}
					if claims.Username != "" {
						admin, dbErr := adminRepo.GetByUsername(c.Request.Context(), claims.Username)
						if dbErr == nil && admin != nil && admin.Status == types.AdminStatusActive {
							slog.Info("admin auth passed: JWT user found in admin table by username", "path", c.Request.URL.Path, "admin_id", admin.ID)
							c.Set("admin_id", admin.ID)
							c.Next()
							return
						}
					}
				}
			} else {
				slog.Info("admin auth: local JWT validation failed", "path", c.Request.URL.Path, "error", err, "token_prefix", tokenPrefix)
			}
		}

		// 3. Validate Keycloak token directly via Keycloak userinfo endpoint
		if h.keycloakClient != nil {
			userInfo, err := h.keycloakClient.GetUserInfo(c, token)
			if err == nil && userInfo != nil && userInfo.Sub != "" {
				userID := userInfo.Sub
				// Check admin table or allowed admin emails
				isAdmin := false
				if h.db != nil {
					adminRepo := repository.NewGormAdminRepository(h.db)
					if userInfo.Email != "" {
						admin, dbErr := adminRepo.GetByEmail(c.Request.Context(), userInfo.Email)
						if dbErr == nil && admin != nil && admin.Status == types.AdminStatusActive {
							isAdmin = true
							userID = admin.ID
						}
					}
					if !isAdmin && userInfo.Preferred != "" {
						admin, dbErr := adminRepo.GetByUsername(c.Request.Context(), userInfo.Preferred)
						if dbErr == nil && admin != nil && admin.Status == types.AdminStatusActive {
							isAdmin = true
							userID = admin.ID
						}
					}
				}
				if !isAdmin && userInfo.Email != "" {
					for _, email := range strings.Split(getAdminEmails(), ",") {
						if strings.EqualFold(strings.TrimSpace(email), userInfo.Email) {
							isAdmin = true
							break
						}
					}
				}
				if isAdmin && userID != "" {
					slog.Info("admin auth passed: Keycloak userinfo", "path", c.Request.URL.Path, "user_id", userID)
					c.Set("admin_id", userID)
					c.Next()
					return
				}
			} else {
				slog.Info("admin auth: Keycloak userinfo failed", "path", c.Request.URL.Path, "error", err, "token_prefix", tokenPrefix)
			}
		}

		slog.Info("admin auth failed: all validation methods exhausted", "path", c.Request.URL.Path, "token_prefix", tokenPrefix)
		c.JSON(401, Response{Error: "invalid token"})
		c.Abort()
	}
}

// RegisterRoutes registers admin routes
// Note: router is expected to be v1.Group("/admin") so paths should NOT include /admin prefix
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// Auth routes (no auth required)
	auth := router.Group("/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/logout", h.Logout)
	}

	// Create auth middleware instance
	requireAuth := h.authMiddleware()

	// Admin management (requires admin auth)
	admins := router.Group("/admins", requireAuth)
	{
		admins.POST("", h.CreateAdmin)
		admins.GET("", h.ListAdmins)
		admins.GET("/:id", h.GetAdmin)
		admins.PUT("/:id", h.UpdateAdmin)
		admins.DELETE("/:id", h.DeleteAdmin)
		admins.POST("/:id/lock", h.LockAdmin)
		admins.POST("/:id/unlock", h.UnlockAdmin)
		admins.POST("/:id/reset-password", h.ResetPassword)
	}

	// Current admin
	router.GET("/me", requireAuth, h.GetCurrentAdmin)
	router.PUT("/me/password", requireAuth, h.ChangePassword)

	// RBAC - Permissions
	permissions := router.Group("/permissions", requireAuth)
	{
		permissions.POST("", h.CreatePermission)
		permissions.GET("", h.ListPermissions)
		permissions.GET("/:id", h.GetPermission)
		permissions.PUT("/:id", h.UpdatePermission)
		permissions.DELETE("/:id", h.DeletePermission)
		permissions.GET("/categories", h.GetPermissionCategories)
	}

	// RBAC - Roles
	roles := router.Group("/roles", requireAuth)
	{
		roles.GET("", h.ListRoles)
		roles.GET("/:role/permissions", h.GetRolePermissions)
		roles.POST("/:role/permissions", h.AssignPermission)
		roles.DELETE("/:role/permissions/:permission_id", h.RevokePermission)
	}

	// Audit logs
	audit := router.Group("/audit-logs", requireAuth)
	{
		audit.GET("", h.ListAuditLogs)
		audit.GET("/:id", h.GetAuditLog)
		audit.GET("/stats", h.GetAuditStats)
	}

	// User operations
	router.GET("/user-operations", requireAuth, h.ListUserOperations)
	router.GET("/users/:user_id/operations", requireAuth, h.GetUserOperations)

	// Admin users list
	router.GET("/users", requireAuth, h.ListUsers)

	// System config
	configs := router.Group("/configs", requireAuth)
	{
		configs.POST("", h.CreateConfig)
		configs.GET("", h.ListConfigs)
		configs.GET("/categories", h.GetConfigCategories)
		configs.GET("/all", h.GetAllConfigs)
		configs.GET("/:id", h.GetConfig)
		configs.PUT("/:id", h.UpdateConfig)
		configs.DELETE("/:id", h.DeleteConfig)
		configs.GET("/by-key/:category/:key", h.GetConfigByKey)
		configs.PUT("/by-key/:category/:key", h.UpdateConfigByKey)
	}

	// Project review routes
	router.GET("/projects", requireAuth, h.ListProjects)
	router.GET("/projects/pending", requireAuth, h.ListPendingProjects)
	router.POST("/projects/:id/approve", requireAuth, h.ApproveProject)
	router.POST("/projects/:id/force-approve", requireAuth, h.ForceApproveProject)
	router.POST("/projects/:id/reject", requireAuth, h.RejectProject)

	// Organization routes
	router.GET("/organizations", requireAuth, h.ListOrganizations)
	router.PUT("/organizations/:id/status", requireAuth, h.UpdateOrganizationStatus)

	// Dashboard routes
	router.GET("/users/:user_id/staking", requireAuth, h.GetUserStaking)
	router.GET("/dashboard/overview", requireAuth, h.GetDashboardOverview)
	router.GET("/dashboard/health", requireAuth, h.GetDashboardHealth)
	router.GET("/dashboard/recent-activity", requireAuth, h.GetRecentActivity)

	// V2 admin stubs (frontend expects many /v2/admin/* endpoints)
	h.RegisterV2Stubs(router)

	// Miner management routes (admin API for managing miners)
	miners := router.Group("/miners", requireAuth)
	{
		// Miner management
		miners.GET("", h.ListMiners)
		miners.GET("/stats", h.GetMinerStats)

		// Miner accounts and sub-resources (register BEFORE /:id to avoid conflict)
		miners.GET("/:id/accounts", h.ListMinerAccounts)
		miners.GET("/:id/api-keys", h.ListMinerAPIKeys)
		miners.POST("/:id/api-keys", h.CreateMinerAPIKey)
		miners.GET("/:id/logs", h.GetMinerPodLogs)
		miners.POST("/:id/restart", h.RestartMinerPod)
		miners.POST("/:id/scale", h.ScaleMinerPod)
		miners.PUT("/:id/status", h.UpdateMinerStatus)

		// Specific miner routes (register AFTER all /:id/xxx routes)
		miners.GET("/:id", h.GetMiner)

		// Account management (using query param for miner_id)
		miners.GET("/accounts/:id", h.GetMinerAccount)
		miners.PUT("/accounts/:id", h.UpdateMinerAccount)
		miners.POST("/accounts/:id/test", h.TestMinerAccount)

		// API key management
		miners.DELETE("/api-keys/:id", h.RevokeMinerAPIKey)
	}

	// AI Gateway management routes
	aiGateway := router.Group("/ai-gateway", requireAuth)
	{
		// Dashboard
		aiGateway.GET("/dashboard", h.GetAIGatewayDashboard)

		// Statistics
		aiGateway.GET("/stats", h.GetAIGatewayStats)
		aiGateway.GET("/model-usage", h.GetModelUsage)
		aiGateway.GET("/top-users", h.GetTopUsers)

		// API Keys management
		apiKeys := aiGateway.Group("/api-keys")
		{
			apiKeys.GET("", h.ListAPIKeys)
			apiKeys.GET("/:id", h.GetAPIKey)
			apiKeys.PUT("/:id", h.UpdateAPIKey)
			apiKeys.POST("/:id/revoke", h.RevokeAPIKey)
			apiKeys.POST("/:id/activate", h.ActivateAPIKey)
		}

		// Request logs
		aiGateway.GET("/logs", h.ListAIGatewayLogs)
		aiGateway.GET("/logs/:id", h.GetAIGatewayLog)

		// Provider management
		providers := aiGateway.Group("/providers")
		{
			providers.GET("", h.ListAIProviders)
			providers.GET("/:id", h.GetAIProvider)
			providers.POST("/:id/enable", h.EnableAIProvider)
			providers.POST("/:id/disable", h.DisableAIProvider)
		}
	}
}

// Response represents a standard API response
type Response struct {
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// getAdminID gets admin ID from context (set by auth middleware)
func getAdminID(c *gin.Context) string {
	return c.GetString("admin_id")
}

// getAdminIP gets admin IP from request
func getAdminIP(c *gin.Context) string {
	return c.ClientIP()
}

// getUserAgent gets user agent from request
func getUserAgent(c *gin.Context) string {
	return c.GetHeader("User-Agent")
}

// parsePagination parses pagination parameters from query
func parsePagination(c *gin.Context) (offset, limit int) {
	offsetStr := c.Query("offset")
	limitStr := c.Query("limit")

	offset, _ = strconv.Atoi(offsetStr)
	if offset < 0 {
		offset = 0
	}

	limit, _ = strconv.Atoi(limitStr)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	return offset, limit
}

// getAdminEmails returns allowed admin emails from environment variable
func getAdminEmails() string {
	if emails := os.Getenv("ADMIN_EMAILS"); emails != "" {
		return emails
	}
	return "admin@aizcspace.com"
}
