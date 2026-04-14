// Package app provides application management for virtual phones
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"gaas-platform/backend/internal/vphone/client"
)

// Manager defines app manager interface
type Manager interface {
	// App CRUD
	RegisterApp(ctx context.Context, app *App) error
	GetApp(ctx context.Context, appID string) (*App, error)
	GetAppByPackage(ctx context.Context, packageName string) (*App, error)
	ListApps(ctx context.Context, filter AppFilter) ([]*App, error)
	UpdateApp(ctx context.Context, app *App) error
	DeleteApp(ctx context.Context, appID string) error

	// Instance app management
	InstallApp(ctx context.Context, instanceID string, appID string) error
	UninstallApp(ctx context.Context, instanceID string, packageName string) error
	LaunchApp(ctx context.Context, instanceID string, packageName string) error
	StopApp(ctx context.Context, instanceID string, packageName string) error
	ClearAppData(ctx context.Context, instanceID string, packageName string) error
	GetInstalledApps(ctx context.Context, instanceID string) ([]*InstanceApp, error)
	IsAppInstalled(ctx context.Context, instanceID string, packageName string) (bool, error)

	// Permissions
	GrantPermission(ctx context.Context, instanceID string, packageName string, permission string) error
	RevokePermission(ctx context.Context, instanceID string, packageName string, permission string) error
	GetAppPermissions(ctx context.Context, instanceID string, packageName string) ([]string, error)
}

// App represents an application
type App struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	PackageName string    `json:"package_name" gorm:"uniqueIndex"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Version     string    `json:"version"`
	Category    string    `json:"category"`
	IconURL     string    `json:"icon_url"`
	APKURL      string    `json:"apk_url"`
	Size        int64     `json:"size"`
	Metadata    Metadata  `json:"metadata" gorm:"type:jsonb"`
	Status      AppStatus `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Metadata represents app metadata
type Metadata map[string]interface{}

// AppStatus represents app status
type AppStatus string

const (
	AppStatusActive     AppStatus = "active"
	AppStatusDeprecated AppStatus = "deprecated"
	AppStatusRemoved    AppStatus = "removed"
)

// InstanceApp represents an app installed on an instance
type InstanceApp struct {
	ID          string        `json:"id" gorm:"primaryKey"`
	InstanceID  string        `json:"instance_id" gorm:"index"`
	AppID       string        `json:"app_id"`
	PackageName string        `json:"package_name"`
	Status      InstallStatus `json:"status"`
	Version     string        `json:"version"`
	InstallPath string        `json:"install_path"`
	DataPath    string        `json:"data_path"`
	Permissions []string      `json:"permissions" gorm:"type:text[]"`
	InstalledAt time.Time     `json:"installed_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// InstallStatus represents installation status
type InstallStatus string

const (
	InstallStatusInstalling   InstallStatus = "installing"
	InstallStatusInstalled    InstallStatus = "installed"
	InstallStatusRunning      InstallStatus = "running"
	InstallStatusStopped      InstallStatus = "stopped"
	InstallStatusError        InstallStatus = "error"
	InstallStatusUninstalling InstallStatus = "uninstalling"
)

// AppFilter represents app filter criteria
type AppFilter struct {
	Category string
	Status   *AppStatus
	Search   string
}

// manager implements Manager interface
type manager struct {
	repo           Repository
	adbClient      *client.ADBClient
	logger         *slog.Logger
	serialResolver func(instanceID string) (string, error)
}

// Repository defines app repository interface
type Repository interface {
	CreateApp(ctx context.Context, app *App) error
	GetApp(ctx context.Context, id string) (*App, error)
	GetAppByPackage(ctx context.Context, packageName string) (*App, error)
	ListApps(ctx context.Context, filter AppFilter) ([]*App, error)
	UpdateApp(ctx context.Context, app *App) error
	DeleteApp(ctx context.Context, id string) error

	CreateInstanceApp(ctx context.Context, app *InstanceApp) error
	GetInstanceApp(ctx context.Context, instanceID string, packageName string) (*InstanceApp, error)
	ListInstanceApps(ctx context.Context, instanceID string) ([]*InstanceApp, error)
	UpdateInstanceApp(ctx context.Context, app *InstanceApp) error
	DeleteInstanceApp(ctx context.Context, id string) error
}

// NewManager creates a new app manager
func NewManager(repo Repository, adbClient *client.ADBClient, logger *slog.Logger, serialResolver func(instanceID string) (string, error)) Manager {
	if logger == nil {
		logger = slog.Default()
	}

	return &manager{
		repo:           repo,
		adbClient:      adbClient,
		logger:         logger,
		serialResolver: serialResolver,
	}
}

// RegisterApp registers a new app
func (m *manager) RegisterApp(ctx context.Context, app *App) error {
	if app.ID == "" {
		app.ID = generateAppID()
	}
	if app.Status == "" {
		app.Status = AppStatusActive
	}
	app.CreatedAt = time.Now()
	app.UpdatedAt = time.Now()

	return m.repo.CreateApp(ctx, app)
}

// GetApp gets an app by ID
func (m *manager) GetApp(ctx context.Context, appID string) (*App, error) {
	return m.repo.GetApp(ctx, appID)
}

// GetAppByPackage gets an app by package name
func (m *manager) GetAppByPackage(ctx context.Context, packageName string) (*App, error) {
	return m.repo.GetAppByPackage(ctx, packageName)
}

// ListApps lists apps with filter
func (m *manager) ListApps(ctx context.Context, filter AppFilter) ([]*App, error) {
	return m.repo.ListApps(ctx, filter)
}

// UpdateApp updates an app
func (m *manager) UpdateApp(ctx context.Context, app *App) error {
	app.UpdatedAt = time.Now()
	return m.repo.UpdateApp(ctx, app)
}

// DeleteApp deletes an app
func (m *manager) DeleteApp(ctx context.Context, appID string) error {
	return m.repo.DeleteApp(ctx, appID)
}

// InstallApp installs an app on an instance
func (m *manager) InstallApp(ctx context.Context, instanceID string, appID string) error {
	// Get app info
	app, err := m.repo.GetApp(ctx, appID)
	if err != nil {
		return fmt.Errorf("failed to get app: %w", err)
	}
	if app == nil {
		return errors.New("app not found")
	}

	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return fmt.Errorf("failed to resolve device serial: %w", err)
	}

	// Check if already installed
	existing, _ := m.repo.GetInstanceApp(ctx, instanceID, app.PackageName)
	if existing != nil {
		return fmt.Errorf("app %s is already installed", app.PackageName)
	}

	// Create instance app record
	instanceApp := &InstanceApp{
		ID:          generateInstanceAppID(),
		InstanceID:  instanceID,
		AppID:       appID,
		PackageName: app.PackageName,
		Status:      InstallStatusInstalling,
		InstalledAt: time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := m.repo.CreateInstanceApp(ctx, instanceApp); err != nil {
		return fmt.Errorf("failed to create instance app record: %w", err)
	}

	// Download and install APK
	apkPath := "/tmp/" + app.PackageName + ".apk"
	if app.APKURL != "" {
		resp, err := http.Get(app.APKURL)
		if err != nil {
			instanceApp.Status = InstallStatusError
			m.repo.UpdateInstanceApp(ctx, instanceApp)
			return fmt.Errorf("failed to download APK: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			instanceApp.Status = InstallStatusError
			m.repo.UpdateInstanceApp(ctx, instanceApp)
			return fmt.Errorf("failed to download APK: status %d", resp.StatusCode)
		}

		out, err := os.Create(apkPath)
		if err != nil {
			instanceApp.Status = InstallStatusError
			m.repo.UpdateInstanceApp(ctx, instanceApp)
			return fmt.Errorf("failed to create APK file: %w", err)
		}
		_, err = io.Copy(out, resp.Body)
		out.Close()
		if err != nil {
			instanceApp.Status = InstallStatusError
			m.repo.UpdateInstanceApp(ctx, instanceApp)
			return fmt.Errorf("failed to save APK file: %w", err)
		}
	}

	// Install via ADB
	if err := m.adbClient.InstallApp(serial, apkPath); err != nil {
		instanceApp.Status = InstallStatusError
		m.repo.UpdateInstanceApp(ctx, instanceApp)
		return fmt.Errorf("failed to install app: %w", err)
	}

	// Update status
	instanceApp.Status = InstallStatusInstalled
	instanceApp.UpdatedAt = time.Now()

	if err := m.repo.UpdateInstanceApp(ctx, instanceApp); err != nil {
		m.logger.Error("failed to update instance app status", "error", err)
	}

	m.logger.Info("app installed",
		"instance_id", instanceID,
		"app_id", appID,
		"package_name", app.PackageName,
	)

	return nil
}

// UninstallApp uninstalls an app from an instance
func (m *manager) UninstallApp(ctx context.Context, instanceID string, packageName string) error {
	// Get instance app
	instanceApp, err := m.repo.GetInstanceApp(ctx, instanceID, packageName)
	if err != nil {
		return fmt.Errorf("failed to get instance app: %w", err)
	}
	if instanceApp == nil {
		return errors.New("app not installed on this instance")
	}

	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return fmt.Errorf("failed to resolve device serial: %w", err)
	}

	// Update status
	instanceApp.Status = InstallStatusUninstalling
	instanceApp.UpdatedAt = time.Now()
	m.repo.UpdateInstanceApp(ctx, instanceApp)

	// Uninstall via ADB
	if err := m.adbClient.UninstallApp(serial, packageName); err != nil {
		instanceApp.Status = InstallStatusError
		m.repo.UpdateInstanceApp(ctx, instanceApp)
		return fmt.Errorf("failed to uninstall app: %w", err)
	}

	// Delete record
	if err := m.repo.DeleteInstanceApp(ctx, instanceApp.ID); err != nil {
		m.logger.Error("failed to delete instance app record", "error", err)
	}

	m.logger.Info("app uninstalled",
		"instance_id", instanceID,
		"package_name", packageName,
	)

	return nil
}

// LaunchApp launches an app on an instance
func (m *manager) LaunchApp(ctx context.Context, instanceID string, packageName string) error {
	// Get instance app
	instanceApp, err := m.repo.GetInstanceApp(ctx, instanceID, packageName)
	if err != nil {
		return fmt.Errorf("failed to get instance app: %w", err)
	}
	if instanceApp == nil {
		return errors.New("app not installed on this instance")
	}

	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return fmt.Errorf("failed to resolve device serial: %w", err)
	}

	// Launch via ADB
	if err := m.adbClient.LaunchApp(serial, packageName, ""); err != nil {
		return fmt.Errorf("failed to launch app: %w", err)
	}

	// Update status
	instanceApp.Status = InstallStatusRunning
	instanceApp.UpdatedAt = time.Now()
	m.repo.UpdateInstanceApp(ctx, instanceApp)

	m.logger.Info("app launched",
		"instance_id", instanceID,
		"package_name", packageName,
	)

	return nil
}

// StopApp stops an app on an instance
func (m *manager) StopApp(ctx context.Context, instanceID string, packageName string) error {
	// Get instance app
	instanceApp, err := m.repo.GetInstanceApp(ctx, instanceID, packageName)
	if err != nil {
		return fmt.Errorf("failed to get instance app: %w", err)
	}
	if instanceApp == nil {
		return errors.New("app not installed on this instance")
	}

	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return fmt.Errorf("failed to resolve device serial: %w", err)
	}

	// Stop via ADB
	if err := m.adbClient.StopApp(serial, packageName); err != nil {
		return fmt.Errorf("failed to stop app: %w", err)
	}

	// Update status
	instanceApp.Status = InstallStatusStopped
	instanceApp.UpdatedAt = time.Now()
	m.repo.UpdateInstanceApp(ctx, instanceApp)

	m.logger.Info("app stopped",
		"instance_id", instanceID,
		"package_name", packageName,
	)

	return nil
}

// ClearAppData clears app data on an instance
func (m *manager) ClearAppData(ctx context.Context, instanceID string, packageName string) error {
	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return fmt.Errorf("failed to resolve device serial: %w", err)
	}

	// Clear via ADB
	if err := m.adbClient.ClearAppData(serial, packageName); err != nil {
		return fmt.Errorf("failed to clear app data: %w", err)
	}

	m.logger.Info("app data cleared",
		"instance_id", instanceID,
		"package_name", packageName,
	)

	return nil
}

// GetInstalledApps gets all installed apps on an instance
func (m *manager) GetInstalledApps(ctx context.Context, instanceID string) ([]*InstanceApp, error) {
	return m.repo.ListInstanceApps(ctx, instanceID)
}

// IsAppInstalled checks if an app is installed on an instance
func (m *manager) IsAppInstalled(ctx context.Context, instanceID string, packageName string) (bool, error) {
	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return false, fmt.Errorf("failed to resolve device serial: %w", err)
	}

	return m.adbClient.IsAppInstalled(serial, packageName)
}

// GrantPermission grants a permission to an app
func (m *manager) GrantPermission(ctx context.Context, instanceID string, packageName string, permission string) error {
	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return fmt.Errorf("failed to resolve device serial: %w", err)
	}

	if err := m.adbClient.GrantPermission(serial, packageName, permission); err != nil {
		return fmt.Errorf("failed to grant permission: %w", err)
	}

	return nil
}

// RevokePermission revokes a permission from an app
func (m *manager) RevokePermission(ctx context.Context, instanceID string, packageName string, permission string) error {
	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return fmt.Errorf("failed to resolve device serial: %w", err)
	}

	if err := m.adbClient.RevokePermission(serial, packageName, permission); err != nil {
		return fmt.Errorf("failed to revoke permission: %w", err)
	}

	return nil
}

// GetAppPermissions gets all permissions for an app
func (m *manager) GetAppPermissions(ctx context.Context, instanceID string, packageName string) ([]string, error) {
	serial, err := m.serialResolver(instanceID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve device serial: %w", err)
	}

	perms, err := m.adbClient.GetPermissions(serial, packageName)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	return perms, nil
}

// Helper functions

func generateAppID() string {
	return fmt.Sprintf("app_%d", time.Now().UnixNano())
}

func generateInstanceAppID() string {
	return fmt.Sprintf("ia_%d", time.Now().UnixNano())
}
