package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"

	"gaas-platform/backend/internal/auth/jwt"
	userdomain "gaas-platform/backend/internal/user/domain"
	userrepo "gaas-platform/backend/internal/user/repository"
	walletdomain "gaas-platform/backend/internal/wallet/domain"
	walletservice "gaas-platform/backend/internal/wallet/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// SyncUserHandler 处理社交登录后的用户同步逻辑
// 职责：Google/GitHub/密码登录成功后，将 Keycloak 用户与平台用户/钱包关联
type SyncUserHandler struct {
	keycloakClient *KeycloakClient
	userRepo       *userrepo.UserRepository
	walletService  *walletservice.WalletService
	jwtSecret      []byte
	tokenExpiry    time.Duration
	logger         *slog.Logger
}

// NewSyncUserHandler 创建 sync-user 处理器
func NewSyncUserHandler(
	keycloakClient *KeycloakClient,
	userRepo *userrepo.UserRepository,
	walletService *walletservice.WalletService,
	jwtSecret []byte,
	logger *slog.Logger,
) *SyncUserHandler {
	return &SyncUserHandler{
		keycloakClient: keycloakClient,
		userRepo:       userRepo,
		walletService:  walletService,
		jwtSecret:      jwtSecret,
		tokenExpiry:    time.Hour * 24,
		logger:         logger,
	}
}

// SyncUserRequest 前端在 OAuth callback 后发送的请求
type SyncUserRequest struct {
	// Keycloak 发放的 access_token
	AccessToken string `json:"access_token" binding:"required"`
}

// SyncUserResponse 返回平台自签发的 JWT，包含 AIZC 钱包地址
type SyncUserResponse struct {
	AccessToken     string `json:"access_token"`
	TokenType       string `json:"token_type"`
	ExpiresIn       int    `json:"expires_in"`
	UserID          string `json:"user_id"`
	Email           string `json:"email"`
	Name            string `json:"name"`
	AizcAddress     string `json:"aizc_address"`
	ArbitrumAddress string `json:"arbitrum_address,omitempty"`
}

// SyncUser 社交登录用户同步接口
// POST /api/v1/auth/sync-user
//
// 流程：
//  1. 用 Keycloak access_token 调 /userinfo 获取用户信息
//  2. 按 keycloak_id 查 users 表
//  3. 不存在 → 创建用户 → 自动分配 AIZC 托管钱包
//  4. 返回平台自签发的 JWT（含 aizc_address）
func (h *SyncUserHandler) SyncUser(c *gin.Context) {
	var req SyncUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "access_token is required"})
		return
	}

	ctx := c.Request.Context()

	// 1. 用 Keycloak token 获取用户信息
	userInfo, err := h.keycloakClient.GetUserInfo(req.AccessToken)
	if err != nil {
		h.logger.Error("failed to get keycloak userinfo", "error", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid access token"})
		return
	}

	keycloakID := userInfo.Sub
	email := userInfo.Email
	name := userInfo.PreferredUsername
	avatarURL := ""

	// 2. 查找或创建平台用户
	user, err := h.findOrCreateUser(ctx, keycloakID, email, name, avatarURL)
	if err != nil {
		h.logger.Error("failed to find or create user", "keycloak_id", keycloakID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sync user"})
		return
	}

	// 3. 确保用户有 AIZC 钱包
	if err := h.ensureAizcWallet(ctx, user); err != nil {
		h.logger.Error("failed to ensure aizc wallet", "user_id", user.ID, "error", err)
		// 钱包创建失败不阻断登录，记录日志即可
	}

	// 4. 签发平台 JWT
	username := deriveUsername(email, name)
	claims := &jwt.GAASClaims{
		UserID:          user.ID,
		Email:           user.Email,
		Username:        username,
		Roles:           []string{"user"},
		AizcAddress:     user.AizcAddress,
		ArbitrumAddress: user.ArbitrumAddress,
		Wallet:          user.AizcAddress, // 兼容旧字段
	}

	token, err := jwt.GenerateToken(claims, h.jwtSecret, h.tokenExpiry)
	if err != nil {
		h.logger.Error("failed to generate jwt", "user_id", user.ID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	h.logger.Info("user synced successfully",
		"user_id", user.ID,
		"keycloak_id", keycloakID,
		"aizc_address", user.AizcAddress,
	)

	c.JSON(http.StatusOK, SyncUserResponse{
		AccessToken:     token,
		TokenType:       "Bearer",
		ExpiresIn:       int(h.tokenExpiry.Seconds()),
		UserID:          user.ID,
		Email:           user.Email,
		Name:            user.Name,
		AizcAddress:     user.AizcAddress,
		ArbitrumAddress: user.ArbitrumAddress,
	})
}

// findOrCreateUser 查找或创建平台用户
func (h *SyncUserHandler) findOrCreateUser(ctx context.Context, keycloakID, email, name, avatarURL string) (*userdomain.User, error) {
	// 先按 keycloak_id 查
	user, err := h.userRepo.GetByKeycloakID(ctx, keycloakID)
	if err == nil {
		// 用户存在，更新基本信息
		if name != "" && user.Name != name {
			user.Name = name
		}
		if avatarURL != "" && user.AvatarURL != avatarURL {
			user.AvatarURL = avatarURL
		}
		_ = h.userRepo.Update(ctx, user)
		return user, nil
	}

	if !errors.Is(err, userrepo.ErrUserNotFound) {
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 用户不存在，检查邮箱是否已被其他方式注册
	if email != "" {
		existingByEmail, emailErr := h.userRepo.GetByEmail(ctx, email)
		if emailErr == nil {
			// 邮箱已存在（可能是密码注册的用户），关联 keycloak_id
			existingByEmail.KeycloakID = keycloakID
			if avatarURL != "" {
				existingByEmail.AvatarURL = avatarURL
			}
			if err2 := h.userRepo.Update(ctx, existingByEmail); err2 != nil {
				return nil, fmt.Errorf("failed to link keycloak id: %w", err2)
			}
			return existingByEmail, nil
		}
	}

	// 全新用户，创建
	newUser := &userdomain.User{
		ID:         uuid.New().String(),
		KeycloakID: keycloakID,
		Email:      email,
		Name:       name,
		AvatarURL:  avatarURL,
		Status:     "active",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := h.userRepo.Create(ctx, newUser); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return newUser, nil
}

// ensureAizcWallet 确保用户有 AIZC 私链托管钱包
func (h *SyncUserHandler) ensureAizcWallet(ctx context.Context, user *userdomain.User) error {
	if user.HasAizcWallet() {
		return nil
	}

	if h.walletService == nil {
		h.logger.Warn("wallet service not configured, skipping aizc wallet creation")
		return nil
	}

	wallet, err := h.walletService.Create(ctx, user.ID, walletdomain.ChainAptos)
	if err != nil {
		// 若已存在（并发创建），忽略错误直接查
		existing, getErr := h.walletService.GetByUserID(ctx, user.ID)
		if getErr == nil && existing != nil {
			user.AizcWalletID = existing.ID
			user.AizcAddress = existing.Address
			return h.userRepo.Update(ctx, user)
		}
		return fmt.Errorf("failed to create aizc wallet: %w", err)
	}

	user.AizcWalletID = wallet.ID
	user.AizcAddress = wallet.Address
	return h.userRepo.Update(ctx, user)
}

// deriveUsername 从 email 或 name 派生用户名
func deriveUsername(email, name string) string {
	if name != "" {
		// 将名字转为 ASCII 字母数字，空格替换为下划线
		var b strings.Builder
		for _, r := range strings.ToLower(name) {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			} else if r == ' ' {
				b.WriteRune('_')
			}
		}
		if b.Len() > 0 {
			return b.String()
		}
	}
	if email != "" {
		parts := strings.SplitN(email, "@", 2)
		if len(parts) > 0 && parts[0] != "" {
			return parts[0]
		}
	}
	return "user"
}
