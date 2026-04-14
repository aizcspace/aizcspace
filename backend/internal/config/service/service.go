// Package config provides configuration service
package service

import (
	"errors"
	"fmt"
	"strconv"
	"sync"

	"gaas-platform/backend/internal/config"
)

// ConfigService provides configuration management
type ConfigService struct {
	mu     sync.RWMutex
	config *config.Config
}

// NewConfigService creates a new config service
func NewConfigService() *ConfigService {
	return &ConfigService{
		config: config.GetConfig(),
	}
}

// SetConfig sets the configuration to validate
func (s *ConfigService) SetConfig(cfg *config.Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = cfg
}

// Validate validates the configuration
func (s *ConfigService) Validate() error {
	s.mu.RLock()
	cfg := s.config
	s.mu.RUnlock()

	if cfg == nil {
		cfg = config.GetConfig()
	}

	var errs []error

	// Validate server port
	if cfg.ServerPort != "" {
		port, err := strconv.Atoi(cfg.ServerPort)
		if err != nil || port < 1 || port > 65535 {
			errs = append(errs, fmt.Errorf("invalid server port: %s", cfg.ServerPort))
		}
	} else {
		errs = append(errs, errors.New("server port is required"))
	}

	// Validate database config
	if cfg.DBHost == "" {
		errs = append(errs, errors.New("database host is required"))
	}
	if cfg.DBPort != "" {
		port, err := strconv.Atoi(cfg.DBPort)
		if err != nil || port < 1 || port > 65535 {
			errs = append(errs, fmt.Errorf("invalid database port: %s", cfg.DBPort))
		}
	}
	if cfg.DBUser == "" {
		errs = append(errs, errors.New("database user is required"))
	}
	if cfg.DBName == "" {
		errs = append(errs, errors.New("database name is required"))
	}

	// Validate JWT secret
	if cfg.JWTSecret == "" || cfg.JWTSecret == "default-secret-change-in-production" {
		errs = append(errs, errors.New("JWT secret must be set and should not use the default value in production"))
	}
	if len(cfg.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT secret should be at least 32 characters long"))
	}

	// Validate Bifrost URL
	if cfg.BifrostURL == "" {
		errs = append(errs, errors.New("Bifrost URL is required"))
	}

	if len(errs) > 0 {
		return fmt.Errorf("configuration validation failed with %d error(s): %v", len(errs), errs)
	}

	return nil
}
