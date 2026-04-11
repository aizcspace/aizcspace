// Package service provides audit log services
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/admin/repository"
	"gaas-platform/backend/internal/admin/types"
)

// AuditService provides audit log functionality
type AuditService struct {
	auditLogRepo       repository.AuditLogRepository
	userOperationRepo  repository.UserOperationRepository
}

// NewAuditService creates a new audit service
func NewAuditService(
	auditLogRepo repository.AuditLogRepository,
	userOperationRepo repository.UserOperationRepository,
) *AuditService {
	return &AuditService{
		auditLogRepo:      auditLogRepo,
		userOperationRepo: userOperationRepo,
	}
}

// LogAction logs an admin action
func (s *AuditService) LogAction(ctx context.Context, adminID, action, targetType, targetID string, detail map[string]interface{}, ip, userAgent, status, errorMsg string) error {
	auditLog := &types.AuditLog{
		ID:         generateUint64ID(),
		AdminID:    adminID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
		IPAddress:  ip,
		UserAgent:  userAgent,
		Status:     status,
		ErrorMsg:   errorMsg,
		CreatedAt:  time.Now(),
	}

	if err := s.auditLogRepo.Create(ctx, auditLog); err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	return nil
}

// LogActionSuccess logs a successful admin action
func (s *AuditService) LogActionSuccess(ctx context.Context, adminID, action, targetType, targetID string, detail map[string]interface{}, ip, userAgent string) error {
	return s.LogAction(ctx, adminID, action, targetType, targetID, detail, ip, userAgent, "success", "")
}

// LogActionFailure logs a failed admin action
func (s *AuditService) LogActionFailure(ctx context.Context, adminID, action, targetType, targetID string, detail map[string]interface{}, ip, userAgent, errorMsg string) error {
	return s.LogAction(ctx, adminID, action, targetType, targetID, detail, ip, userAgent, "failed", errorMsg)
}

// GetAuditLog retrieves an audit log by ID
func (s *AuditService) GetAuditLog(ctx context.Context, id uint64) (*types.AuditLog, error) {
	log, err := s.auditLogRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get audit log: %w", err)
	}
	if log == nil {
		return nil, fmt.Errorf("audit log not found")
	}
	return log, nil
}

// ListAuditLogsRequest contains audit log listing parameters
type ListAuditLogsRequest struct {
	AdminID    string     `json:"admin_id"`
	Action     string     `json:"action"`
	TargetType string     `json:"target_type"`
	TargetID   string     `json:"target_id"`
	Status     string     `json:"status"`
	StartTime  *time.Time `json:"start_time"`
	EndTime    *time.Time `json:"end_time"`
	Offset     int        `json:"offset"`
	Limit      int        `json:"limit"`
}

// ListAuditLogs lists audit logs with filters
func (s *AuditService) ListAuditLogs(ctx context.Context, req *ListAuditLogsRequest) ([]types.AuditLog, int64, error) {
	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 20
	}

	filters := repository.AuditLogFilters{
		AdminID:    req.AdminID,
		Action:     req.Action,
		TargetType: req.TargetType,
		TargetID:   req.TargetID,
		Status:     req.Status,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	}

	return s.auditLogRepo.List(ctx, filters, req.Offset, req.Limit)
}

// ListAdminLogs lists audit logs for a specific admin
func (s *AuditService) ListAdminLogs(ctx context.Context, adminID string, offset, limit int) ([]types.AuditLog, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.auditLogRepo.ListByAdmin(ctx, adminID, offset, limit)
}

// ListTargetLogs lists audit logs for a specific target
func (s *AuditService) ListTargetLogs(ctx context.Context, targetType, targetID string, offset, limit int) ([]types.AuditLog, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.auditLogRepo.ListByTarget(ctx, targetType, targetID, offset, limit)
}

// LogUserOperation logs a user operation by admin
func (s *AuditService) LogUserOperation(ctx context.Context, adminID, userID, operation, reason string, beforeState, afterState types.UserState) error {
	operationLog := &types.UserOperation{
		ID:          generateUint64ID(),
		AdminID:     adminID,
		UserID:      userID,
		Operation:   operation,
		Reason:      reason,
		BeforeState: beforeState,
		AfterState:  afterState,
		CreatedAt:   time.Now(),
	}

	if err := s.userOperationRepo.Create(ctx, operationLog); err != nil {
		return fmt.Errorf("failed to create user operation log: %w", err)
	}

	return nil
}

// GetUserOperation retrieves a user operation by ID
func (s *AuditService) GetUserOperation(ctx context.Context, id uint64) (*types.UserOperation, error) {
	operation, err := s.userOperationRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user operation: %w", err)
	}
	if operation == nil {
		return nil, fmt.Errorf("user operation not found")
	}
	return operation, nil
}

// ListUserOperations lists user operations for a specific user
func (s *AuditService) ListUserOperations(ctx context.Context, userID string, offset, limit int) ([]types.UserOperation, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.userOperationRepo.ListByUser(ctx, userID, offset, limit)
}

// ListAdminOperations lists user operations performed by a specific admin
func (s *AuditService) ListAdminOperations(ctx context.Context, adminID string, offset, limit int) ([]types.UserOperation, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.userOperationRepo.ListByAdmin(ctx, adminID, offset, limit)
}

// AuditLogStats represents audit log statistics
type AuditLogStats struct {
	TotalCount    int64            `json:"total_count"`
	SuccessCount  int64            `json:"success_count"`
	FailedCount   int64            `json:"failed_count"`
	Actions       map[string]int64 `json:"actions"`
	TargetTypes   map[string]int64 `json:"target_types"`
	DailyStats    []DailyStat      `json:"daily_stats"`
}

// DailyStat represents daily statistics
type DailyStat struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// GetStats retrieves audit log statistics
func (s *AuditService) GetStats(ctx context.Context, startTime, endTime time.Time) (*AuditLogStats, error) {
	// Get logs in time range
	filters := repository.AuditLogFilters{
		StartTime: &startTime,
		EndTime:   &endTime,
	}

	logs, total, err := s.auditLogRepo.List(ctx, filters, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf("failed to get audit logs: %w", err)
	}

	stats := &AuditLogStats{
		TotalCount:  total,
		Actions:     make(map[string]int64),
		TargetTypes: make(map[string]int64),
		DailyStats:  []DailyStat{},
	}

	dailyMap := make(map[string]int64)

	for _, log := range logs {
		if log.Status == "success" {
			stats.SuccessCount++
		} else {
			stats.FailedCount++
		}

		stats.Actions[log.Action]++
		stats.TargetTypes[log.TargetType]++

		date := log.CreatedAt.Format("YYYY-MM-DD")
		dailyMap[date]++
	}

	// Convert daily map to slice
	for date, count := range dailyMap {
		stats.DailyStats = append(stats.DailyStats, DailyStat{
			Date:  date,
			Count: count,
		})
	}

	return stats, nil
}

// ExportAuditLogs exports audit logs to JSON
func (s *AuditService) ExportAuditLogs(ctx context.Context, startTime, endTime time.Time) ([]byte, error) {
	filters := repository.AuditLogFilters{
		StartTime: &startTime,
		EndTime:   &endTime,
	}

	logs, _, err := s.auditLogRepo.List(ctx, filters, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf("failed to get audit logs: %w", err)
	}

	data, err := json.MarshalIndent(logs, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal audit logs: %w", err)
	}

	return data, nil
}

// Common action constants
const (
	ActionCreate  = "create"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionRead    = "read"
	ActionLogin   = "login"
	ActionLogout  = "logout"
	ActionApprove = "approve"
	ActionReject  = "reject"
	ActionEnable  = "enable"
	ActionDisable = "disable"
	ActionLock    = "lock"
	ActionUnlock  = "unlock"
)

// Common target type constants
const (
	TargetTypeUser        = "user"
	TargetTypeAdmin       = "admin"
	TargetTypePermission  = "permission"
	TargetTypeRole        = "role"
	TargetTypeConfig      = "config"
	TargetTypeSystem      = "system"
	TargetTypeFinance     = "finance"
	TargetTypeTransaction = "transaction"
	TargetTypeContent     = "content"
)
