// Package common provides common utilities and middleware for GAAS Platform
package common

import (
	"log/slog"

	"gaas-platform/backend/internal/common/cli"
	"gaas-platform/backend/internal/common/k8s"

	"gorm.io/gorm"
)

// Module represents the common module
type Module struct {
	db     *gorm.DB
	cli    *cli.Manager
	k8s    *k8s.Manager
	logger *slog.Logger
}

// NewModule creates a new common module
func NewModule(db *gorm.DB, logger *slog.Logger) (*Module, error) {
	// Create CLI manager
	cliManager := cli.NewManager()

	// Create K8s manager (uses singleton)
	k8sManager, err := k8s.GetManager()
	if err != nil {
		logger.Warn("Failed to create K8s manager", "error", err)
	}

	return &Module{
		db:     db,
		cli:    cliManager,
		k8s:    k8sManager,
		logger: logger,
	}, nil
}

// GetCLIManager returns the CLI manager
func (m *Module) GetCLIManager() *cli.Manager {
	return m.cli
}

// GetK8sManager returns the K8s manager
func (m *Module) GetK8sManager() *k8s.Manager {
	return m.k8s
}
