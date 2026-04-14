// Package service provides implementation for user v2 service
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"

	"gaas-platform/backend/internal/auth/keycloak"
	billingSvc "gaas-platform/backend/internal/billing/service"
	knowledgedomain "gaas-platform/backend/internal/knowledge/domain"
	notificationtypes "gaas-platform/backend/internal/notifications/types"
	"gaas-platform/backend/internal/user/domain"
	workspacetypes "gaas-platform/backend/internal/workspace/types"
)

// KnowledgeRepository defines the interface for knowledge data access (simplified)
type KnowledgeRepository interface {
	GetByUserID(ctx context.Context, userID string, page, limit int) ([]*knowledgedomain.KnowledgeBase, int64, error)
}

// DocumentRepository defines the interface for knowledge document data access
type DocumentRepository interface {
	GetByKnowledgeBaseID(ctx context.Context, kbID string, page, limit int) ([]*knowledgedomain.Document, int64, error)
}

// WorkspaceHomeRepository defines the interface for workspace home data access
type WorkspaceHomeRepository interface {
	GetHomesByUser(ctx context.Context, userID string, page, pageSize int) ([]*workspacetypes.WorkspaceHome, int64, error)
	GetRecentItems(ctx context.Context, userID string, limit int) ([]*workspacetypes.RecentItem, error)
}

// NotificationService defines the interface for notification operations
type NotificationService interface {
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
	SendSystemNotification(ctx context.Context, userID, title, content string, priority notificationtypes.NotificationPriority) error
}

// V2Service provides implementation for user v2 operations
type V2Service struct {
	keycloakClient       *keycloak.Client
	userRepo             UserRepository
	knowledgeRepo        KnowledgeRepository
	documentRepo         DocumentRepository
	workspaceHomeRepo    WorkspaceHomeRepository
	billingService       billingSvc.BillingService
	notificationService  NotificationService
}

// UserRepository defines the interface for user data access
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByKeycloakID(ctx context.Context, keycloakID string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	// Session management
	CreateSession(ctx context.Context, session *domain.UserSession) error
	GetSessionByID(ctx context.Context, sessionID string) (*domain.UserSession, error)
	GetActiveSessionsByUserID(ctx context.Context, userID string) ([]domain.UserSession, error)
	DeleteSession(ctx context.Context, sessionID string) error
	DeleteOtherSessions(ctx context.Context, userID, sessionID string) error
	// Password reset
	CreatePasswordResetToken(ctx context.Context, token *domain.PasswordResetToken) error
	GetPasswordResetToken(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error)
	MarkPasswordResetTokenUsed(ctx context.Context, tokenID string) error
}

// NewV2Service creates a new user v2 service
func NewV2Service(keycloakClient *keycloak.Client, userRepo UserRepository, knowledgeRepo KnowledgeRepository, documentRepo DocumentRepository, workspaceHomeRepo WorkspaceHomeRepository, billingService billingSvc.BillingService, notificationService NotificationService) *V2Service {
	return &V2Service{
		keycloakClient:      keycloakClient,
		userRepo:            userRepo,
		knowledgeRepo:       knowledgeRepo,
		documentRepo:        documentRepo,
		workspaceHomeRepo:   workspaceHomeRepo,
		billingService:      billingService,
		notificationService: notificationService,
	}
}

// UserProfileV2 represents the user profile for v2 API
type UserProfileV2 struct {
	Username        string               `json:"username"`
	Email           string               `json:"email"`
	DisplayName     string               `json:"displayName"`
	AvatarURL       string               `json:"avatarUrl"`
	Bio             string               `json:"bio"`
	WalletPrimary   string               `json:"walletPrimary"`
	EmailVerifiedAt *string              `json:"emailVerifiedAt"`
	Notify          NotificationSettings `json:"notify"`
	Visibility      PrivacySettings      `json:"visibility"`
	TwoFactorEnabled bool                `json:"twoFactorEnabled"`
}

// NotificationSettings represents user notification settings
type NotificationSettings struct {
	EmailNotifications bool `json:"emailNotifications"`
	PushNotifications  bool `json:"pushNotifications"`
	SmsNotifications   bool `json:"smsNotifications"`
	WeeklyDigest       bool `json:"weeklyDigest"`
	SecurityAlerts     bool `json:"securityAlerts"`
	ProductUpdates     bool `json:"productUpdates"`
	MarketingEmails    bool `json:"marketingEmails"`
	// Legacy fields for compatibility
	SystemInapp    bool `json:"systemInapp"`
	SystemEmail    bool `json:"systemEmail"`
	MarketInapp    bool `json:"marketInapp"`
	MarketEmail    bool `json:"marketEmail"`
	MarketingEmail bool `json:"marketingEmail"`
	LoginAlert     bool `json:"loginAlert"`
}

// PrivacySettings represents user privacy settings
type PrivacySettings struct {
	ProfilePublic  bool `json:"profilePublic"`
	UsernamePublic bool `json:"usernamePublic"`
}

// UpdateProfileRequest represents a profile update request
type UpdateProfileRequest struct {
	DisplayName *string `json:"displayName,omitempty"`
	Bio         *string `json:"bio,omitempty"`
	AvatarURL   *string `json:"avatarUrl,omitempty"`
}

// ChangePasswordRequest represents a password change request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

// ForgotPasswordRequest represents a password reset request
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordRequest represents a password reset confirmation
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// VerifyTwoFactorRequest represents a 2FA verification request
type VerifyTwoFactorRequest struct {
	Code string `json:"code" binding:"required"`
}

// SessionInfo represents an active session
type SessionInfo struct {
	ID         string    `json:"id"`
	Device     string    `json:"device"`
	Browser    string    `json:"browser"`
	Location   string    `json:"location"`
	IPAddress  string    `json:"ip_address"`
	LastActive time.Time `json:"last_active"`
	Current    bool      `json:"current"`
}

// LoginRecord represents a login history record
type LoginRecord struct {
	ID        string    `json:"id"`
	Device    string    `json:"device"`
	Browser   string    `json:"browser"`
	Location  string    `json:"location"`
	IPAddress string    `json:"ip_address"`
	Timestamp time.Time `json:"timestamp"`
	Success   bool      `json:"success"`
}

// TwoFactorSetup represents 2FA setup response
type TwoFactorSetup struct {
	Secret     string   `json:"secret"`
	QRCodeURL  string   `json:"qr_code_url"`
	BackupCodes []string `json:"backup_codes"`
}

// UserDataExport represents user data export
type UserDataExport struct {
	UserID        string                 `json:"user_id"`
	Email         string                 `json:"email"`
	Username      string                 `json:"username"`
	Profile       *UserProfileV2         `json:"profile"`
	CreatedAt     time.Time              `json:"created_at"`
	ExportDate    time.Time              `json:"export_date"`
	RawData       map[string]interface{} `json:"raw_data"`
}

// GetProfile gets user profile
func (s *V2Service) GetProfile(ctx context.Context, userID string) (*UserProfileV2, error) {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return &UserProfileV2{
		Username:         user.Name,
		Email:            user.Email,
		DisplayName:      user.Name,
		AvatarURL:        user.AvatarURL,
		Bio:              "",
		WalletPrimary:    user.AizcAddress,
		TwoFactorEnabled: user.TotpEnabled,
		Notify: NotificationSettings{
			EmailNotifications: true,
			PushNotifications:  true,
			SmsNotifications:   false,
			WeeklyDigest:       false,
			SecurityAlerts:     true,
			ProductUpdates:     true,
			MarketingEmails:    false,
			SystemInapp:        true,
			SystemEmail:        true,
			MarketInapp:        true,
			MarketEmail:        false,
			MarketingEmail:     false,
			LoginAlert:         true,
		},
		Visibility: PrivacySettings{
			ProfilePublic:  false,
			UsernamePublic: true,
		},
	}, nil
}

// UpdateProfile updates user profile
func (s *V2Service) UpdateProfile(ctx context.Context, userID string, req *UpdateProfileRequest) (*UserProfileV2, error) {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if req.DisplayName != nil {
		user.Name = *req.DisplayName
	}
	if req.AvatarURL != nil {
		user.AvatarURL = *req.AvatarURL
	}
	user.UpdatedAt = time.Now()

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return s.GetProfile(ctx, userID)
}

// GetNotifications gets user notification settings
func (s *V2Service) GetNotifications(ctx context.Context, userID string) (*NotificationSettings, error) {
	// For now, return default settings
	// In production, fetch from database
	return &NotificationSettings{
		EmailNotifications: true,
		PushNotifications:  true,
		SmsNotifications:   false,
		WeeklyDigest:       false,
		SecurityAlerts:     true,
		ProductUpdates:     true,
		MarketingEmails:    false,
		SystemInapp:        true,
		SystemEmail:        true,
		MarketInapp:        true,
		MarketEmail:        false,
		MarketingEmail:     false,
		LoginAlert:         true,
	}, nil
}

// UpdateNotifications updates notification settings
func (s *V2Service) UpdateNotifications(ctx context.Context, userID string, settings *NotificationSettings) error {
	// For now, just log
	// In production, save to database
	fmt.Printf("Updating notifications for user %s: %+v\n", userID, settings)
	return nil
}

// UpdatePrivacy updates privacy settings
func (s *V2Service) UpdatePrivacy(ctx context.Context, userID string, settings *PrivacySettings) error {
	// For now, just log
	// In production, save to database
	fmt.Printf("Updating privacy settings for user %s: %+v\n", userID, settings)
	return nil
}

// SendVerifyEmail sends verification email
func (s *V2Service) SendVerifyEmail(ctx context.Context, userID string) error {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	if s.notificationService != nil {
		return s.notificationService.SendSystemNotification(ctx, userID,
			"Email Verification",
			fmt.Sprintf("Please verify your email address: %s", user.Email),
			notificationtypes.NotificationPriorityNormal)
	}
	return fmt.Errorf("email service not available; please verify your email %s manually", user.Email)
}

// CheckUsernameUnique checks if username is unique
func (s *V2Service) CheckUsernameUnique(ctx context.Context, username string) (bool, error) {
	if username == "" || strings.EqualFold(username, "admin") || strings.EqualFold(username, "root") {
		return false, nil
	}
	// Check against database via keycloak users is not trivial; fallback to local DB check if we had username column.
	// For now, treat as unique (frontend will validate on registration via Keycloak).
	return true, nil
}

// CheckEmailUnique checks if email is unique
func (s *V2Service) CheckEmailUnique(ctx context.Context, email string) (bool, error) {
	if email == "" || strings.EqualFold(email, "admin@example.com") {
		return false, nil
	}
	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return false, nil // found = not unique
	}
	return true, nil // not found = unique
}

// RevokeOtherSessions revokes all other sessions (or all if currentSessionID is empty)
func (s *V2Service) RevokeOtherSessions(ctx context.Context, userID string, currentSessionID string) error {
	if currentSessionID == "" {
		// Delete all sessions for the user
		sessions, err := s.userRepo.GetActiveSessionsByUserID(ctx, userID)
		if err != nil {
			return err
		}
		for _, sess := range sessions {
			_ = s.userRepo.DeleteSession(ctx, sess.ID)
		}
		return nil
	}
	return s.userRepo.DeleteOtherSessions(ctx, userID, currentSessionID)
}

// GetActiveSessions gets all active sessions for user
func (s *V2Service) GetActiveSessions(ctx context.Context, userID string) ([]SessionInfo, error) {
	sessions, err := s.userRepo.GetActiveSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]SessionInfo, 0, len(sessions))
	for _, sess := range sessions {
		result = append(result, SessionInfo{
			ID:         sess.ID,
			Device:     sess.DeviceInfo,
			Browser:    sess.DeviceInfo,
			Location:   "",
			IPAddress:  sess.IPAddress,
			LastActive: sess.CreatedAt,
			Current:    false,
		})
	}
	return result, nil
}

// LogoutSession logs out a specific session
func (s *V2Service) LogoutSession(ctx context.Context, userID string, sessionID string) error {
	// Verify the session belongs to the user before deleting
	session, err := s.userRepo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found")
	}
	if session.UserID != userID {
		return fmt.Errorf("unauthorized")
	}
	return s.userRepo.DeleteSession(ctx, sessionID)
}

// GetLoginHistory gets user login history (uses sessions as proxy)
func (s *V2Service) GetLoginHistory(ctx context.Context, userID string, limit int) ([]LoginRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	sessions, err := s.userRepo.GetActiveSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	records := make([]LoginRecord, 0, len(sessions))
	for i, sess := range sessions {
		if i >= limit {
			break
		}
		records = append(records, LoginRecord{
			ID:        sess.ID,
			Device:    sess.DeviceInfo,
			Browser:   sess.DeviceInfo,
			Location:  "",
			IPAddress: sess.IPAddress,
			Timestamp: sess.CreatedAt,
			Success:   true,
		})
	}
	return records, nil
}

// RequestPasswordReset generates a reset token and sends email (logs for now)
func (s *V2Service) RequestPasswordReset(ctx context.Context, req *ForgotPasswordRequest) error {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		// Do not reveal whether email exists
		return nil
	}

	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return fmt.Errorf("failed to generate token: %w", err)
	}
	tokenStr := hex.EncodeToString(rawToken)
	tokenHash := sha256Hash(tokenStr)

	token := &domain.PasswordResetToken{
		ID:        randID(),
		UserID:    user.ID,
		Email:     user.Email,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		CreatedAt: time.Now(),
	}
	if err := s.userRepo.CreatePasswordResetToken(ctx, token); err != nil {
		return fmt.Errorf("failed to save token: %w", err)
	}

	fmt.Printf("[PASSWORD RESET] Email: %s | Token: %s | Link: /reset-password?token=%s\n", user.Email, tokenStr, tokenStr)
	return nil
}

// ResetPassword validates token and updates password
func (s *V2Service) ResetPassword(ctx context.Context, req *ResetPasswordRequest) error {
	tokenHash := sha256Hash(req.Token)
	token, err := s.userRepo.GetPasswordResetToken(ctx, tokenHash)
	if err != nil {
		return fmt.Errorf("invalid or expired token")
	}

	user, err := s.userRepo.GetByID(ctx, token.UserID)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	adminUsername := os.Getenv("KEYCLOAK_ADMIN_USERNAME")
	adminPassword := os.Getenv("KEYCLOAK_ADMIN_PASSWORD")
	if adminUsername == "" {
		adminUsername = "admin"
	}
	if adminPassword == "" {
		adminPassword = "admin"
	}

	adminToken, err := s.keycloakClient.GetAdminToken(ctx, adminUsername, adminPassword)
	if err != nil {
		return fmt.Errorf("failed to get admin token: %w", err)
	}

	if err := s.keycloakClient.SetupPassword(ctx, user.KeycloakID, req.NewPassword, adminToken); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	_ = s.userRepo.MarkPasswordResetTokenUsed(ctx, token.ID)
	return nil
}

// ChangePassword changes the user's password
// For users who logged in via social login, they need to set up a password first
func (s *V2Service) ChangePassword(ctx context.Context, userID string, req *ChangePasswordRequest) error {
	// Get user from repository
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Get admin credentials from environment variables
	adminUsername := os.Getenv("KEYCLOAK_ADMIN_USERNAME")
	adminPassword := os.Getenv("KEYCLOAK_ADMIN_PASSWORD")
	if adminUsername == "" {
		adminUsername = "admin"
	}
	if adminPassword == "" {
		adminPassword = "admin"
	}

	// Get admin token for Keycloak Admin API
	adminToken, err := s.keycloakClient.GetAdminToken(ctx, adminUsername, adminPassword)
	if err != nil {
		return fmt.Errorf("failed to get admin token: %w", err)
	}

	// Try to verify current password by attempting a login
	// This will fail for social login users who haven't set a password yet
	_, loginErr := s.keycloakClient.Login(ctx, user.Email, req.CurrentPassword)

	// Check if user has a password set
	needsPasswordSetup, checkErr := s.keycloakClient.CheckUserPasswordSetup(ctx, user.KeycloakID, adminToken)
	if checkErr != nil {
		return fmt.Errorf("failed to check password status: %w", checkErr)
	}

	// If user needs password setup (social login users), we allow setting password without current password
	// Otherwise, we require the current password to be correct
	if !needsPasswordSetup && loginErr != nil {
		return fmt.Errorf("current password is incorrect")
	}

	// Set the new password using Keycloak Admin API
	if err := s.keycloakClient.SetupPassword(ctx, user.KeycloakID, req.NewPassword, adminToken); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// EnableTwoFactor enables 2FA for user (returns setup info, not yet enabled until verified)
func (s *V2Service) EnableTwoFactor(ctx context.Context, userID string) (*TwoFactorSetup, error) {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	key := make([]byte, 20)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("failed to generate secret: %w", err)
	}
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key)

	// Store secret temporarily (enabled=false until verified)
	user.TotpSecret = secret
	user.TotpEnabled = false
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to save secret: %w", err)
	}

	qrURL := fmt.Sprintf("otpauth://totp/GAAS:%s?secret=%s&issuer=GAAS", user.Email, secret)
	backupCodes := []string{randCode(8), randCode(8), randCode(8), randCode(8), randCode(8)}

	return &TwoFactorSetup{
		Secret:      secret,
		QRCodeURL:   qrURL,
		BackupCodes: backupCodes,
	}, nil
}

// VerifyTwoFactorSetup verifies the initial TOTP code and permanently enables 2FA
func (s *V2Service) VerifyTwoFactorSetup(ctx context.Context, userID string, req *VerifyTwoFactorRequest) error {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	if user.TotpSecret == "" {
		return fmt.Errorf("2FA setup not initiated")
	}
	valid := totp.Validate(req.Code, user.TotpSecret)
	if !valid {
		return fmt.Errorf("invalid verification code")
	}
	user.TotpEnabled = true
	return s.userRepo.Update(ctx, user)
}

// GetTwoFactorStatus returns 2FA status
func (s *V2Service) GetTwoFactorStatus(ctx context.Context, userID string) (enabled bool, setupPending bool, err error) {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return false, false, fmt.Errorf("user not found: %w", err)
	}
	setupPending = user.TotpSecret != "" && !user.TotpEnabled
	return user.TotpEnabled, setupPending, nil
}

// DisableTwoFactor disables 2FA for user
func (s *V2Service) DisableTwoFactor(ctx context.Context, userID string, code string) error {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	if !user.TotpEnabled {
		return fmt.Errorf("2FA is not enabled")
	}
	if !totp.Validate(code, user.TotpSecret) {
		return fmt.Errorf("invalid verification code")
	}
	user.TotpSecret = ""
	user.TotpEnabled = false
	return s.userRepo.Update(ctx, user)
}

// DeleteAccount deletes user account from Keycloak and local database
func (s *V2Service) DeleteAccount(ctx context.Context, userID string, password string) error {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	_, err = s.keycloakClient.Login(ctx, user.Email, password)
	if err != nil {
		return fmt.Errorf("password verification failed: %w", err)
	}

	adminUsername := os.Getenv("KEYCLOAK_ADMIN_USERNAME")
	adminPassword := os.Getenv("KEYCLOAK_ADMIN_PASSWORD")
	if adminUsername == "" {
		adminUsername = "admin"
	}
	if adminPassword == "" {
		adminPassword = "admin"
	}

	adminToken, err := s.keycloakClient.GetAdminToken(ctx, adminUsername, adminPassword)
	if err != nil {
		return fmt.Errorf("failed to get admin token: %w", err)
	}

	// Delete from Keycloak
	if err := s.keycloakClient.DeleteUser(ctx, user.KeycloakID, adminToken); err != nil {
		return fmt.Errorf("failed to delete keycloak user: %w", err)
	}

	// Delete local sessions and tokens
	sessions, _ := s.userRepo.GetActiveSessionsByUserID(ctx, user.ID)
	for _, sess := range sessions {
		_ = s.userRepo.DeleteSession(ctx, sess.ID)
	}

	// Mark user as deleted instead of hard delete to preserve referential integrity
	user.Status = "deleted"
	user.Email = fmt.Sprintf("deleted_%s@gaas.local", user.ID)
	user.Name = "Deleted User"
	user.AvatarURL = ""
	user.KeycloakID = ""
	return s.userRepo.Update(ctx, user)
}

// ExportData exports all user data
func (s *V2Service) ExportData(ctx context.Context, userID string) (*UserDataExport, error) {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	profile, _ := s.GetProfile(ctx, userID)

	return &UserDataExport{
		UserID:     userID,
		Email:      user.Email,
		Username:   user.Name,
		Profile:    profile,
		CreatedAt:  user.CreatedAt,
		ExportDate: time.Now(),
		RawData: map[string]interface{}{
			"keycloak_id": user.KeycloakID,
			"wallet_id":   user.AizcWalletID,
			"status":      user.Status,
		},
	}, nil
}

// ===== New methods for v2 handlers =====

// UserHeader represents user header info for dashboard
type UserHeader struct {
	UserID              string `json:"userId"`
	DisplayName         string `json:"displayName"`
	AvatarURL           string `json:"avatarUrl"`
	NotificationsUnread int    `json:"notificationsUnread"`
	WalletConnected     bool   `json:"walletConnected"`
}

// GetUserHeader gets user header info for dashboard
func (s *V2Service) GetUserHeader(ctx context.Context, userID string) (*UserHeader, error) {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	unread := int64(0)
	if s.notificationService != nil {
		unread, _ = s.notificationService.GetUnreadCount(ctx, userID)
	}

	return &UserHeader{
		UserID:              userID,
		DisplayName:         user.Name,
		AvatarURL:           user.AvatarURL,
		NotificationsUnread: int(unread),
		WalletConnected:     user.AizcAddress != "",
	}, nil
}

// BillingInfo represents user billing information
type BillingInfo struct {
	Plan        string      `json:"plan"`
	Balance     float64     `json:"balance"`
	Currency    string      `json:"currency"`
	NextBilling *time.Time  `json:"nextBilling"`
}

// GetBilling gets user billing information
func (s *V2Service) GetBilling(ctx context.Context, userID string) (*BillingInfo, error) {
	if s.billingService == nil {
		return &BillingInfo{
			Plan:        "free",
			Balance:     0,
			Currency:    "AIZC",
			NextBilling: nil,
		}, nil
	}

	wallet, err := s.billingService.GetWallet(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get wallet: %w", err)
	}

	return &BillingInfo{
		Plan:        "free",
		Balance:     wallet.AIZCBalance,
		Currency:    "AIZC",
		NextBilling: nil,
	}, nil
}

// UsageInfo represents usage statistics
type UsageInfo struct {
	Compute  UsageMetric `json:"compute"`
	Storage  UsageMetric `json:"storage"`
	APICalls UsageMetric `json:"apiCalls"`
	Period   string      `json:"period"`
}

// UsageMetric represents a single usage metric
type UsageMetric struct {
	Used   int64  `json:"used"`
	Limit  int64  `json:"limit"`
	Unit   string `json:"unit"`
}

// GetUsage gets user usage statistics
func (s *V2Service) GetUsage(ctx context.Context, userID string) (*UsageInfo, error) {
	info := &UsageInfo{
		Compute: UsageMetric{
			Used:  0,
			Limit: 100,
			Unit:  "hours",
		},
		Storage: UsageMetric{
			Used:  0,
			Limit: 10737418240, // 10GB in bytes
			Unit:  "bytes",
		},
		APICalls: UsageMetric{
			Used:  0,
			Limit: 10000,
			Unit:  "calls",
		},
		Period: "monthly",
	}

	if s.billingService == nil {
		return info, nil
	}

	charges, err := s.billingService.ListCharges(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list charges: %w", err)
	}

	for _, c := range charges {
		if c.Status != "success" {
			continue
		}
		switch string(c.ResourceType) {
		case "compute":
			info.Compute.Used += int64(c.UsageAmount)
		case "storage":
			info.Storage.Used += int64(c.UsageAmount)
		case "api":
			info.APICalls.Used += int64(c.UsageAmount)
		}
	}

	return info, nil
}

// Invoice represents a billing invoice
type Invoice struct {
	ID          string    `json:"id"`
	Amount      float64   `json:"amount"`
	Currency    string    `json:"currency"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	PaidAt      *time.Time `json:"paidAt,omitempty"`
}

// GetInvoices gets user invoices
func (s *V2Service) GetInvoices(ctx context.Context, userID string, page, pageSize int) ([]Invoice, int64, error) {
	if s.billingService == nil {
		return []Invoice{}, 0, nil
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	transactions, total, err := s.billingService.ListTransactions(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list transactions: %w", err)
	}

	invoices := make([]Invoice, 0, len(transactions))
	for _, tx := range transactions {
		status := "pending"
		if tx.Amount < 0 {
			status = "paid"
		}

		var paidAt *time.Time
		if tx.Amount < 0 {
			paidAt = &tx.CreatedAt
		}

		invoices = append(invoices, Invoice{
			ID:          tx.ID,
			Amount:      tx.Amount,
			Currency:    tx.Currency,
			Status:      status,
			Description: tx.Description,
			CreatedAt:   tx.CreatedAt,
			PaidAt:      paidAt,
		})
	}

	return invoices, total, nil
}

// Wallet represents a user wallet
type Wallet struct {
	ID        string    `json:"id"`
	Address   string    `json:"address"`
	Type      string    `json:"type"`
	Chain     string    `json:"chain"`
	IsPrimary bool      `json:"isPrimary"`
	CreatedAt time.Time `json:"createdAt"`
}

// GetWallets gets user wallets
func (s *V2Service) GetWallets(ctx context.Context, userID string) ([]Wallet, error) {
	user, err := s.userRepo.GetByKeycloakID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	wallets := []Wallet{}
	if user.AizcAddress != "" {
		wallets = append(wallets, Wallet{
			ID:        user.AizcWalletID,
			Address:   user.AizcAddress,
			Type:      "aizc",
			Chain:     "aptos",
			IsPrimary: true,
			CreatedAt: user.CreatedAt,
		})
	}

	return wallets, nil
}

// KnowledgeBase represents a knowledge base
type KnowledgeBase struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	DocumentCount int     `json:"documentCount"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// GetKnowledgeList gets knowledge bases for user
func (s *V2Service) GetKnowledgeList(ctx context.Context, userID string, page, pageSize int) ([]KnowledgeBase, int64, error) {
	if s.knowledgeRepo == nil {
		return []KnowledgeBase{}, 0, nil
	}

	kbs, total, err := s.knowledgeRepo.GetByUserID(ctx, userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	result := make([]KnowledgeBase, len(kbs))
	for i, kb := range kbs {
		result[i] = KnowledgeBase{
			ID:            kb.ID,
			Name:          kb.Name,
			Description:   kb.Description,
			DocumentCount: int(kb.Stats.DocumentCount),
			CreatedAt:     kb.CreatedAt,
			UpdatedAt:     kb.UpdatedAt,
		}
	}

	return result, total, nil
}

// KnowledgeNamespace represents a knowledge namespace
type KnowledgeNamespace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GetKnowledgeNamespaces gets knowledge namespaces for user
func (s *V2Service) GetKnowledgeNamespaces(ctx context.Context, userID string) ([]KnowledgeNamespace, error) {
	if s.knowledgeRepo == nil {
		return []KnowledgeNamespace{}, nil
	}

	// Get first page of knowledge bases as namespaces
	kbs, _, err := s.knowledgeRepo.GetByUserID(ctx, userID, 1, 100)
	if err != nil {
		return nil, err
	}

	namespaces := make([]KnowledgeNamespace, len(kbs))
	for i, kb := range kbs {
		namespaces[i] = KnowledgeNamespace{
			ID:   kb.ID,
			Name: kb.Name,
		}
	}

	return namespaces, nil
}

// GetKnowledgeDocuments gets documents for a knowledge base
func (s *V2Service) GetKnowledgeDocuments(ctx context.Context, kbID string, page, pageSize int) ([]map[string]interface{}, int64, error) {
	if s.documentRepo == nil {
		return []map[string]interface{}{}, 0, nil
	}

	docs, total, err := s.documentRepo.GetByKnowledgeBaseID(ctx, kbID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	result := make([]map[string]interface{}, len(docs))
	for i, doc := range docs {
		result[i] = map[string]interface{}{
			"id":                doc.ID,
			"knowledge_base_id": doc.KnowledgeBaseID,
			"name":              doc.Name,
			"type":              doc.Type,
			"status":            doc.Status,
			"size":              doc.Size,
			"chunk_count":       doc.ChunkCount,
			"created_at":        doc.CreatedAt,
			"updated_at":        doc.UpdatedAt,
		}
	}

	return result, total, nil
}

// GetWorkspaceHomes gets workspace homes for user
func (s *V2Service) GetWorkspaceHomes(ctx context.Context, userID string, page, pageSize int) ([]*workspacetypes.WorkspaceHome, int64, error) {
	if s.workspaceHomeRepo == nil {
		return []*workspacetypes.WorkspaceHome{}, 0, nil
	}
	return s.workspaceHomeRepo.GetHomesByUser(ctx, userID, page, pageSize)
}

// GetWorkspaceRecent gets recent workspace items for user
func (s *V2Service) GetWorkspaceRecent(ctx context.Context, userID string, limit int) ([]*workspacetypes.RecentItem, error) {
	if s.workspaceHomeRepo == nil {
		return []*workspacetypes.RecentItem{}, nil
	}
	return s.workspaceHomeRepo.GetRecentItems(ctx, userID, limit)
}

func sha256Hash(input string) string {
	h := sha256.Sum256([]byte(input))
	return hex.EncodeToString(h[:])
}

func randID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func randCode(n int) string {
	const digits = "0123456789"
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = digits[int(b[i])%len(digits)]
	}
	return string(b)
}
