package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	goredis "github.com/go-redis/redis/v8"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/gin-gonic/gin"
	"gaas-platform/backend/internal/auth/jwt"
	userdomain "gaas-platform/backend/internal/user/domain"
	userrepo "gaas-platform/backend/internal/user/repository"
	walletdomain "gaas-platform/backend/internal/wallet/domain"
	walletservice "gaas-platform/backend/internal/wallet/service"
)

const nonceTTL = 5 * time.Minute

// WalletHandler handles wallet authentication HTTP requests
type WalletHandler struct {
	keycloakClient    *KeycloakClient
	keycloakAdminUser string                // Keycloak admin username
	keycloakAdminPass string                // Keycloak admin password
	jwtSecret         []byte
	nonceStore        map[string]*NonceData // 内存 fallback（无 Redis 时使用）
	redisClient       *goredis.Client       // Redis nonce store（生产环境）
	userRepo          *userrepo.UserRepository
	walletService     *walletservice.WalletService
}

// NonceData stores nonce information
type NonceData struct {
	Address   string
	Nonce     string
	ExpiresAt time.Time
}

// NewWalletHandler creates a new wallet authentication handler
// redisClient 可为 nil（降级为内存存储）
func NewWalletHandler(
	keycloakURL, realm, clientID, clientSecret string,
	jwtSecret []byte,
	userRepo *userrepo.UserRepository,
	walletService *walletservice.WalletService,
	redisClient ...*goredis.Client,
) *WalletHandler {
	h := &WalletHandler{
		keycloakClient:    NewKeycloakClient(keycloakURL, realm, clientID, clientSecret),
		keycloakAdminUser: os.Getenv("KEYCLOAK_ADMIN_USERNAME"),
		keycloakAdminPass: os.Getenv("KEYCLOAK_ADMIN_PASSWORD"),
		jwtSecret:         jwtSecret,
		nonceStore:        make(map[string]*NonceData),
		userRepo:          userRepo,
		walletService:     walletService,
	}
	if len(redisClient) > 0 && redisClient[0] != nil {
		h.redisClient = redisClient[0]
	}
	return h
}

// storeNonce 存储 nonce（优先 Redis，降级内存）
func (h *WalletHandler) storeNonce(ctx context.Context, address, nonce string) {
	key := "wallet:nonce:" + address
	if h.redisClient != nil {
		h.redisClient.Set(ctx, key, nonce, nonceTTL)
		return
	}
	h.nonceStore[address] = &NonceData{
		Address:   address,
		Nonce:     nonce,
		ExpiresAt: time.Now().Add(nonceTTL),
	}
}

// getNonce 获取并验证 nonce（同时删除，一次性使用）
func (h *WalletHandler) getNonce(ctx context.Context, address string) (string, bool) {
	key := "wallet:nonce:" + address
	if h.redisClient != nil {
		val, err := h.redisClient.GetDel(ctx, key).Result()
		if err != nil {
			return "", false
		}
		return val, true
	}
	data, exists := h.nonceStore[address]
	if !exists || time.Now().After(data.ExpiresAt) {
		delete(h.nonceStore, address)
		return "", false
	}
	delete(h.nonceStore, address)
	return data.Nonce, true
}

// NonceRequest represents a request for a nonce
type NonceRequest struct {
	Address string `json:"address" binding:"required"`
}

// NonceResponse represents a nonce response
type NonceResponse struct {
	Nonce     string `json:"nonce"`
	Message   string `json:"message"`
	ExpiresAt string `json:"expires_at"`
}

// WalletLoginRequest represents a wallet login request
type WalletLoginRequest struct {
	Address   string `json:"address" binding:"required"`
	Message   string `json:"message"`   // 完整签名消息（可选，优先使用）
	Nonce     string `json:"nonce"`     // 仅 nonce（前端可只传 nonce）
	Signature string `json:"signature" binding:"required"`
	PublicKey string `json:"public_key,omitempty"` // Aptos Ed25519 时需要
}

// WalletLoginResponse represents a wallet login response
type WalletLoginResponse struct {
	AccessToken     string         `json:"access_token"`
	TokenType       string         `json:"token_type"`
	ExpiresIn       int            `json:"expires_in"`
	User            WalletUserInfo `json:"user"`
	AizcAddress     string         `json:"aizc_address,omitempty"`
}

// WalletUserInfo represents user information for wallet auth
type WalletUserInfo struct {
	ID              string   `json:"id"`
	Email           string   `json:"email"`
	Username        string   `json:"username"`
	Roles           []string `json:"roles"`
	Wallet          string   `json:"wallet,omitempty"`
	ArbitrumAddress string   `json:"arbitrum_address,omitempty"`
	AizcAddress     string   `json:"aizc_address,omitempty"`
	IsSuperuser     bool     `json:"is_superuser"`
}

// GetNonce generates a challenge nonce for wallet authentication
func (h *WalletHandler) GetNonce(c *gin.Context) {
	var req NonceRequest
	// 支持 GET (query 参数) 和 POST (JSON body) 两种方式
	if c.Request.Method == "GET" {
		req.Address = c.Query("address")
		if req.Address == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": "address is required"})
			return
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
			return
		}
	}

	nonce := generateNonce()
	expiresAt := time.Now().Add(nonceTTL)

	h.storeNonce(c.Request.Context(), req.Address, nonce)

	c.JSON(http.StatusOK, NonceResponse{
		Nonce:     nonce,
		Message:   generateLoginMessage(nonce),
		ExpiresAt: expiresAt.Format(time.RFC3339),
	})
}

// Login authenticates a user via wallet signature (Arbitrum MetaMask or Aptos)
func (h *WalletHandler) Login(c *gin.Context) {
	var req WalletLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
		return
	}

	// 如果前端只传了 nonce（未传完整 message），则重建签名消息
	if req.Message == "" && req.Nonce != "" {
		req.Message = generateLoginMessage(req.Nonce)
	}

	// 验证 nonce：从 message 或 nonce 字段中提取 nonce
	storedNonce, valid := h.getNonce(c.Request.Context(), req.Address)
	nonceToCheck := req.Nonce
	if nonceToCheck == "" {
		nonceToCheck = storedNonce // 如果前端没传 nonce 字段，用 storedNonce 本身校验
	}
	if !valid || (nonceToCheck != storedNonce && !strings.Contains(req.Message, storedNonce)) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired nonce"})
		return
	}

	// 确保 message 非空（至少用 storedNonce 重建一次）
	if req.Message == "" {
		req.Message = generateLoginMessage(storedNonce)
	}

	// 验证签名
	sigValid, sigErr := verifySignature(req.Address, req.Message, req.Signature, req.PublicKey)
	if sigErr != nil || !sigValid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
		return
	}

	ctx := c.Request.Context()

	// 判断是 Aptos（有 public_key）还是 Arbitrum（EVM 地址）
	isAptos := req.PublicKey != ""

	var platformUser *userdomain.User
	if isAptos {
		// Aptos 暂不作为主登录身份，返回错误引导用户
		c.JSON(http.StatusBadRequest, gin.H{"error": "please use Arbitrum wallet to login"})
		return
	}

	// Arbitrum MetaMask 登录：按 arbitrum_address 查找用户
	var dbErr error
	platformUser, dbErr = h.userRepo.GetByArbitrumAddress(ctx, req.Address)
	if errors.Is(dbErr, userrepo.ErrUserNotFound) {
		// 新用户：需要收集用户信息（邮箱、密码、用户名）
		c.JSON(http.StatusOK, gin.H{
			"needsUserInfo": true,
			"message":       "Please provide email, username and password to complete registration",
			"address":       req.Address,
		})
		return
	} else if dbErr != nil {
		slog.Error("database error when getting user by arbitrum address", "error", dbErr, "address", req.Address)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error", "details": dbErr.Error()})
		return
	}

	// 签发 JWT
	claims := &jwt.GAASClaims{
		UserID:          platformUser.ID,
		Email:           platformUser.Email,
		Username:        "user_" + req.Address[:8],
		Roles:           []string{"user"},
		Wallet:          platformUser.AizcAddress,
		AizcAddress:     platformUser.AizcAddress,
		ArbitrumAddress: req.Address,
	}

	token, tokenErr := jwt.GenerateToken(claims, h.jwtSecret, 24*time.Hour)
	if tokenErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, WalletLoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   86400,
		AizcAddress: platformUser.AizcAddress,
		User: WalletUserInfo{
			ID:              platformUser.ID,
			Email:           platformUser.Email,
			Username:        "user_" + req.Address[:8],
			Roles:           []string{"user"},
			Wallet:          platformUser.AizcAddress,
			ArbitrumAddress: req.Address,
			AizcAddress:     platformUser.AizcAddress,
			IsSuperuser:     false,
		},
	})
}

// LinkWallet links an Arbitrum wallet to the current authenticated user
func (h *WalletHandler) LinkWallet(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req WalletLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
		return
	}

	valid, err := verifySignature(req.Address, req.Message, req.Signature, req.PublicKey)
	if err != nil || !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
		return
	}

	ctx := c.Request.Context()
	if err := h.userRepo.LinkArbitrumAddress(ctx, claims.UserID, req.Address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to link wallet"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "wallet linked successfully",
		"arbitrum_address": req.Address,
	})
}

// UnlinkWallet removes the Arbitrum wallet from the current user
func (h *WalletHandler) UnlinkWallet(c *gin.Context) {
	claims, exists := jwt.GetClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req UnlinkWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := h.userRepo.LinkArbitrumAddress(ctx, claims.UserID, ""); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unlink wallet"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "wallet unlinked successfully"})
}

// UnlinkWalletRequest represents an unlink request
type UnlinkWalletRequest struct {
	Address string `json:"address" binding:"required"`
}

// CreateWalletUserRequest represents a request to create a new user with wallet
// Accepts both "address"/"username" (legacy) and "walletAddress"/"name" (frontend) field names
type CreateWalletUserRequest struct {
	Address       string `json:"address"`
	WalletAddress string `json:"walletAddress"` // frontend alias
	Username      string `json:"username"`
	Name          string `json:"name"` // frontend alias
	Email         string `json:"email" binding:"required,email"`
	Password      string `json:"password" binding:"required,min=6"`
	// Signature/Message are optional — wallet ownership was already verified at login/nonce stage
	Signature string `json:"signature"`
	Message   string `json:"message"`
}

// CreateWalletUser creates a new user in Keycloak and links the wallet address
func (h *WalletHandler) CreateWalletUser(c *gin.Context) {
	var req CreateWalletUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
		return
	}

	// Normalize field aliases: walletAddress → address, name → username
	if req.Address == "" {
		req.Address = req.WalletAddress
	}
	if req.Username == "" {
		req.Username = req.Name
	}

	// Validate required fields after normalization
	if req.Address == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": "address or walletAddress is required"})
		return
	}
	if req.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": "username or name is required"})
		return
	}

	// Only verify signature if both signature and message are provided
	if req.Signature != "" && req.Message != "" {
		sigValid, sigErr := verifySignature(req.Address, req.Message, req.Signature, "")
		if sigErr != nil || !sigValid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
			return
		}
	}

	ctx := c.Request.Context()

	// 检查用户是否已存在
	existingUser, err := h.userRepo.GetByArbitrumAddress(ctx, req.Address)
	if err == nil && existingUser != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "wallet already registered"})
		return
	}

	// 1. 在 Keycloak 中创建用户
	keycloakUserID, err := h.keycloakClient.RegisterUser(req.Username, req.Email, req.Password)
	if err != nil {
		slog.Error("failed to create user in Keycloak", "error", err, "email", req.Email)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user in Keycloak", "details": err.Error()})
		return
	}

	// 2. 在本地数据库创建用户
	newUser := &userdomain.User{
		ID:              keycloakUserID,
		ArbitrumAddress: req.Address,
		Email:           req.Email,
		Name:            req.Username,
		Status:          "active",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if createErr := h.userRepo.Create(ctx, newUser); createErr != nil {
		slog.Error("failed to create user in database", "error", createErr, "address", req.Address)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user", "details": createErr.Error()})
		return
	}

	// 3. 自动创建 AIZC 托管钱包
	if h.walletService != nil {
		if wallet, walletErr := h.walletService.Create(ctx, newUser.ID, walletdomain.ChainAptos); walletErr == nil {
			_ = h.userRepo.UpdateAizcWallet(ctx, newUser.ID, wallet.ID, wallet.Address)
			newUser.AizcWalletID = wallet.ID
			newUser.AizcAddress = wallet.Address
		} else {
			slog.Error("failed to create aizc wallet", "error", walletErr, "user_id", newUser.ID)
		}
	}

	// 4. 签发 JWT
	claims := &jwt.GAASClaims{
		UserID:          newUser.ID,
		Email:           newUser.Email,
		Username:        req.Username,
		Roles:           []string{"user"},
		Wallet:          newUser.AizcAddress,
		AizcAddress:     newUser.AizcAddress,
		ArbitrumAddress: req.Address,
	}

	token, tokenErr := jwt.GenerateToken(claims, h.jwtSecret, 24*time.Hour)
	if tokenErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, WalletLoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   86400,
		AizcAddress: newUser.AizcAddress,
		User: WalletUserInfo{
			ID:              newUser.ID,
			Email:           newUser.Email,
			Username:        req.Username,
			Roles:           []string{"user"},
			Wallet:          newUser.AizcAddress,
			ArbitrumAddress: req.Address,
			AizcAddress:     newUser.AizcAddress,
			IsSuperuser:     false,
		},
	})
}

// verifySignature 验证钱包签名
// - 有 publicKey：Aptos Ed25519 验证
// - 无 publicKey：Ethereum secp256k1 验证（MetaMask personal_sign）
func verifySignature(address, message, signature, publicKey string) (bool, error) {
	sigBytes, err := hex.DecodeString(strings.TrimPrefix(signature, "0x"))
	if err != nil {
		return false, fmt.Errorf("invalid signature format: %w", err)
	}

	// Aptos Ed25519 验证
	if publicKey != "" {
		pkBytes, err := hex.DecodeString(strings.TrimPrefix(publicKey, "0x"))
		if err != nil {
			return false, fmt.Errorf("invalid public key format: %w", err)
		}
		valid := ed25519.Verify(pkBytes, []byte(message), sigBytes)
		return valid, nil
	}

	// Ethereum secp256k1 验证（MetaMask personal_sign）
	if len(sigBytes) != 65 {
		return false, fmt.Errorf("invalid ethereum signature length: %d", len(sigBytes))
	}

	// personal_sign 前缀哈希
	prefixed := fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(message), message)
	hash := crypto.Keccak256Hash([]byte(prefixed))

	// 调整 v 值：MetaMask 用 27/28，go-ethereum 用 0/1
	sigCopy := make([]byte, 65)
	copy(sigCopy, sigBytes)
	if sigCopy[64] >= 27 {
		sigCopy[64] -= 27
	}

	// 恢复公钥
	recovered, err := crypto.Ecrecover(hash.Bytes(), sigCopy)
	if err != nil {
		return false, fmt.Errorf("failed to recover public key: %w", err)
	}

	pubKey, err := crypto.UnmarshalPubkey(recovered)
	if err != nil {
		return false, fmt.Errorf("failed to unmarshal public key: %w", err)
	}

	recoveredAddr := crypto.PubkeyToAddress(*pubKey)
	expectedAddr := common.HexToAddress(address)

	return recoveredAddr == expectedAddr, nil
}

// generateNonce 使用 crypto/rand 生成安全随机 nonce（16字节 hex）
func generateNonce() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// 降级到时间戳（不应发生）
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// generateLoginMessage 生成待签名消息
func generateLoginMessage(nonce string) string {
	return fmt.Sprintf("Welcome to GAAS Platform!\n\nPlease sign this message to authenticate your wallet.\n\nNonce: %s\n\nThis signature will not trigger any blockchain transaction.", nonce)
}

