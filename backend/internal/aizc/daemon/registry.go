package daemon

import (
	"context"
	"time"
)

// Info represents a registered Daemon
type Info struct {
	ID             string
	UserID         string
	Hostname       string
	OS             string
	Version        string
	LastHeartbeat  time.Time
	Capabilities   []string // e.g. "bash", "docker", "python"
	Workdir        string
	Status         string   // online / offline / busy
	IP             string
}

// Registry manages Daemon registrations and heartbeats
type Registry interface {
	// Register adds a new Daemon to the registry
	Register(ctx context.Context, daemon *Info) error

	// Heartbeat updates the last-seen timestamp for a Daemon
	Heartbeat(ctx context.Context, daemonID string) error

	// Unregister removes a Daemon from the registry
	Unregister(ctx context.Context, daemonID string) error

	// ListOnlineDaemons returns all Daemons currently online for a user
	ListOnlineDaemons(ctx context.Context, userID string) ([]*Info, error)

	// GetDaemon retrieves a Daemon by ID
	GetDaemon(ctx context.Context, daemonID string) (*Info, error)

	// SetDaemonStatus updates the operational status of a Daemon
	SetDaemonStatus(ctx context.Context, daemonID string, status string) error
}
