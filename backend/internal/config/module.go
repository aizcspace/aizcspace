// Package config provides configuration management for GAAS Platform
package config

import (
	"log/slog"
	"os"
	"sync"

	"gorm.io/gorm"
)

// Module represents the config module
type Module struct {
	db     *gorm.DB
	logger *slog.Logger
}

// Config holds global configuration
type Config struct {
	mu sync.RWMutex

	// Server config
	ServerPort string
	ServerHost string

	// Database config
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWT config
	JWTSecret string

	// External services
	BifrostURL string

	// Feature flags
	EnableAIModelMarketplace bool
	EnableBilling            bool
	EnableWorkflow           bool
}

var (
	cfg  *Config
	once sync.Once
)

// GetConfig returns the global config singleton
func GetConfig() *Config {
	once.Do(func() {
		cfg = &Config{
			ServerPort:                 getEnv("SERVER_PORT", "8080"),
			ServerHost:                 getEnv("SERVER_HOST", "0.0.0.0"),
			DBHost:                     getEnv("DB_HOST", "localhost"),
			DBPort:                     getEnv("DB_PORT", "5432"),
			DBUser:                     getEnv("DB_USER", "postgres"),
			DBPassword:                 getEnv("DB_PASSWORD", ""),
			DBName:                     getEnv("DB_NAME", "gaas"),
			JWTSecret:                  getEnv("JWT_SECRET", "default-secret-change-in-production"),
			BifrostURL:                 getEnv("BIFROST_URL", "http://localhost:7080"),
			EnableAIModelMarketplace:   getEnvAsBool("ENABLE_AI_MODEL_MARKETPLACE", true),
			EnableBilling:              getEnvAsBool("ENABLE_BILLING", true),
			EnableWorkflow:             getEnvAsBool("ENABLE_WORKFLOW", true),
		}
	})
	return cfg
}

// GetJWTSecret returns the JWT secret
func GetJWTSecret() string {
	return GetConfig().JWTSecret
}

// GetBifrostURL returns the Bifrost gateway URL
func GetBifrostURL() string {
	return GetConfig().BifrostURL
}

// NewModule creates a new config module
func NewModule(db *gorm.DB, logger *slog.Logger) (*Module, error) {
	// Load config from environment
	_ = GetConfig()

	return &Module{
		db:     db,
		logger: logger,
	}, nil
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsBool gets an environment variable as boolean or returns a default value
func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}

// LoadConfig reloads configuration from environment
func LoadConfig() *Config {
	cfg = nil
	once = sync.Once{}
	return GetConfig()
}
