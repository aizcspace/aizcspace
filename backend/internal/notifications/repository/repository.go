// Package repository provides data access for notifications
package repository

import (
	"context"
	"time"

	"gaas-platform/backend/internal/notifications/types"

	"gorm.io/gorm"
)

// NotificationRepository defines the data access interface
type NotificationRepository interface {
	Create(ctx context.Context, n *types.Notification) error
	GetByID(ctx context.Context, id string) (*types.Notification, error)
	List(ctx context.Context, userID string, req *types.ListNotificationsRequest) ([]*types.Notification, int64, error)
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
	MarkRead(ctx context.Context, id string, userID string) error
	MarkAllRead(ctx context.Context, userID string) error
	Delete(ctx context.Context, id string, userID string) error
	GetStats(ctx context.Context, userID string) (*types.NotificationStats, error)
}

// GormNotificationRepository implements NotificationRepository using GORM
type GormNotificationRepository struct {
	db *gorm.DB
}

// NewGormNotificationRepository creates a new GORM-based repository
func NewGormNotificationRepository(db *gorm.DB) *GormNotificationRepository {
	return &GormNotificationRepository{db: db}
}

// Create inserts a new notification
func (r *GormNotificationRepository) Create(ctx context.Context, n *types.Notification) error {
	return r.db.WithContext(ctx).Create(n).Error
}

// GetByID fetches a notification by ID
func (r *GormNotificationRepository) GetByID(ctx context.Context, id string) (*types.Notification, error) {
	var n types.Notification
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&n).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// List returns paginated notifications for a user
func (r *GormNotificationRepository) List(ctx context.Context, userID string, req *types.ListNotificationsRequest) ([]*types.Notification, int64, error) {
	query := r.db.WithContext(ctx).Model(&types.Notification{}).Where("user_id = ?", userID)

	if req.Read != nil {
		query = query.Where("read = ?", *req.Read)
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
	}
	if req.Priority != "" {
		query = query.Where("priority = ?", req.Priority)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var result []*types.Notification
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&result).Error
	return result, total, err
}

// GetUnreadCount returns the count of unread notifications for a user
func (r *GormNotificationRepository) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ? AND read = false", userID).Count(&count).Error
	return count, err
}

// MarkRead marks a single notification as read
func (r *GormNotificationRepository) MarkRead(ctx context.Context, id string, userID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]interface{}{
			"read":    true,
			"read_at": now,
		}).Error
}

// MarkAllRead marks all notifications for a user as read
func (r *GormNotificationRepository) MarkAllRead(ctx context.Context, userID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ? AND read = false", userID).
		Updates(map[string]interface{}{
			"read":    true,
			"read_at": now,
		}).Error
}

// Delete removes a notification (only if owned by the user)
func (r *GormNotificationRepository) Delete(ctx context.Context, id string, userID string) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&types.Notification{}).Error
}

// GetStats returns notification statistics for a user
func (r *GormNotificationRepository) GetStats(ctx context.Context, userID string) (*types.NotificationStats, error) {
	var stats types.NotificationStats

	// Total count
	r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ?", userID).Count(&stats.TotalCount)

	// Unread count
	r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ? AND read = false", userID).Count(&stats.UnreadCount)

	// Today count
	today := time.Now().Truncate(24 * time.Hour)
	r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ? AND created_at >= ?", userID, today).Count(&stats.TodayCount)

	// Urgent count (unread urgent)
	r.db.WithContext(ctx).Model(&types.Notification{}).
		Where("user_id = ? AND priority = ? AND read = false", userID, types.NotificationPriorityUrgent).
		Count(&stats.UrgentCount)

	return &stats, nil
}
