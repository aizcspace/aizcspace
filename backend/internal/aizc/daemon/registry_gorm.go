package daemon

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/aizc/model"

	"gorm.io/gorm"
)

// DefaultHeartbeatTimeout is the duration after which a daemon is considered offline
const DefaultHeartbeatTimeout = 2 * time.Minute

// GormRegistry implements Registry using GORM and PostgreSQL
type GormRegistry struct {
	db                *gorm.DB
	heartbeatTimeout  time.Duration
}

// NewGormRegistry creates a new GORM-based daemon registry
func NewGormRegistry(db *gorm.DB) *GormRegistry {
	return &GormRegistry{
		db:               db,
		heartbeatTimeout: DefaultHeartbeatTimeout,
	}
}

// WithHeartbeatTimeout sets a custom heartbeat timeout
func (r *GormRegistry) WithHeartbeatTimeout(d time.Duration) *GormRegistry {
	r.heartbeatTimeout = d
	return r
}

// Register adds a new Daemon to the registry
func (r *GormRegistry) Register(ctx context.Context, daemon *Info) error {
	now := time.Now()
	m := &model.Daemon{
		DaemonID:      daemon.ID,
		UserID:        daemon.UserID,
		Hostname:      daemon.Hostname,
		OS:            daemon.OS,
		Version:       daemon.Version,
		IP:            daemon.IP,
		Workdir:       daemon.Workdir,
		Status:        model.DaemonStatus(daemon.Status),
		LastHeartbeat: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	m.SetCapabilities(daemon.Capabilities)

	return r.db.WithContext(ctx).
		Where("daemon_id = ?", daemon.ID).
		Assign(m).
		FirstOrCreate(m).Error
}

// Heartbeat updates the last-seen timestamp for a Daemon
func (r *GormRegistry) Heartbeat(ctx context.Context, daemonID string) error {
	now := time.Now()
	result := r.db.WithContext(ctx).Model(&model.Daemon{}).
		Where("daemon_id = ?", daemonID).
		Updates(map[string]interface{}{
			"last_heartbeat": now,
			"status":         model.DaemonStatusOnline,
			"updated_at":     now,
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("daemon not found: %s", daemonID)
	}
	return nil
}

// Unregister removes a Daemon from the registry
func (r *GormRegistry) Unregister(ctx context.Context, daemonID string) error {
	return r.db.WithContext(ctx).
		Where("daemon_id = ?", daemonID).
		Delete(&model.Daemon{}).Error
}

// ListOnlineDaemons returns all Daemons currently online for a user
func (r *GormRegistry) ListOnlineDaemons(ctx context.Context, userID string) ([]*Info, error) {
	cutoff := time.Now().Add(-r.heartbeatTimeout)
	var models []model.Daemon
	query := r.db.WithContext(ctx).
		Where("last_heartbeat >= ? AND status != ?", cutoff, model.DaemonStatusOffline)
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.Find(&models).Error; err != nil {
		return nil, err
	}

	infos := make([]*Info, len(models))
	for i := range models {
		infos[i] = fromModel(&models[i])
	}
	return infos, nil
}

// GetDaemon retrieves a Daemon by ID
func (r *GormRegistry) GetDaemon(ctx context.Context, daemonID string) (*Info, error) {
	var m model.Daemon
	if err := r.db.WithContext(ctx).Where("daemon_id = ?", daemonID).First(&m).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("daemon not found: %s", daemonID)
		}
		return nil, err
	}
	return fromModel(&m), nil
}

// SetDaemonStatus updates the operational status of a Daemon
func (r *GormRegistry) SetDaemonStatus(ctx context.Context, daemonID string, status string) error {
	result := r.db.WithContext(ctx).Model(&model.Daemon{}).
		Where("daemon_id = ?", daemonID).
		Updates(map[string]interface{}{
			"status":     model.DaemonStatus(status),
			"updated_at": time.Now(),
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("daemon not found: %s", daemonID)
	}
	return nil
}

// MarkStaleDaemonsOffline updates daemons that haven't sent heartbeats within the timeout
func (r *GormRegistry) MarkStaleDaemonsOffline(ctx context.Context) (int64, error) {
	cutoff := time.Now().Add(-r.heartbeatTimeout)
	result := r.db.WithContext(ctx).Model(&model.Daemon{}).
		Where("last_heartbeat < ? AND status != ?", cutoff, model.DaemonStatusOffline).
		Updates(map[string]interface{}{
			"status":     model.DaemonStatusOffline,
			"updated_at": time.Now(),
		})
	return result.RowsAffected, result.Error
}

// fromModel converts GORM model to domain Info
func fromModel(m *model.Daemon) *Info {
	return &Info{
		ID:             m.DaemonID,
		UserID:         m.UserID,
		Hostname:       m.Hostname,
		OS:             m.OS,
		Version:        m.Version,
		IP:             m.IP,
		Workdir:        m.Workdir,
		Status:         string(m.Status),
		Capabilities:   m.GetCapabilities(),
		LastHeartbeat:  m.LastHeartbeat,
	}
}
