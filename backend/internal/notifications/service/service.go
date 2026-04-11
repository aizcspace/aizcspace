// Package service provides business logic for notifications
package service

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/notifications/types"
	"gaas-platform/backend/internal/notifications/repository"

	"github.com/google/uuid"
)

// NotificationService implements notification business logic
type NotificationService struct {
	repo repository.NotificationRepository
}

// NewNotificationService creates a new NotificationService
func NewNotificationService(repo repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

// Create creates a new notification for a user
func (s *NotificationService) Create(ctx context.Context, req *types.CreateNotificationRequest) (*types.Notification, error) {
	if req.Priority == "" {
		req.Priority = types.NotificationPriorityNormal
	}
	if req.Category == "" {
		req.Category = "system"
	}
	if req.Data == nil {
		req.Data = make(types.JSONMap)
	}

	n := &types.Notification{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		Type:      req.Type,
		Title:     req.Title,
		Content:   req.Content,
		Priority:  req.Priority,
		Category:  req.Category,
		ActionURL: req.ActionURL,
		Data:      req.Data,
		Read:      false,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, n); err != nil {
		return nil, fmt.Errorf("create notification: %w", err)
	}
	return n, nil
}

// List returns paginated notifications for a user
func (s *NotificationService) List(ctx context.Context, userID string, req *types.ListNotificationsRequest) ([]*types.Notification, int64, error) {
	return s.repo.List(ctx, userID, req)
}

// GetUnreadCount returns the unread notification count for a user
func (s *NotificationService) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	count, err := s.repo.GetUnreadCount(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("get unread count: %w", err)
	}
	return count, nil
}

// MarkRead marks a single notification as read
func (s *NotificationService) MarkRead(ctx context.Context, id string, userID string) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("notification not found: %w", err)
	}
	if n.UserID != userID {
		return fmt.Errorf("forbidden: notification does not belong to user")
	}
	return s.repo.MarkRead(ctx, id, userID)
}

// MarkAllRead marks all notifications for a user as read
func (s *NotificationService) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// Delete deletes a notification (only if owned by the user)
func (s *NotificationService) Delete(ctx context.Context, id string, userID string) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("notification not found: %w", err)
	}
	if n.UserID != userID {
		return fmt.Errorf("forbidden: notification does not belong to user")
	}
	return s.repo.Delete(ctx, id, userID)
}

// GetStats returns notification statistics for a user
func (s *NotificationService) GetStats(ctx context.Context, userID string) (*types.NotificationStats, error) {
	return s.repo.GetStats(ctx, userID)
}

// SendSystemNotification is a helper to send system notifications
func (s *NotificationService) SendSystemNotification(ctx context.Context, userID, title, content string, priority types.NotificationPriority) error {
	req := &types.CreateNotificationRequest{
		UserID:   userID,
		Type:     types.NotificationTypeSystem,
		Title:    title,
		Content:  content,
		Priority: priority,
		Category: "system",
	}
	_, err := s.Create(ctx, req)
	return err
}
