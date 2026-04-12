// Package proxy provides traffic-based proxy management
package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/gorm"
)

// TrafficManager manages proxy traffic for miners
type TrafficManager struct {
	db       *gorm.DB
	logger   *slog.Logger
	provider ProviderSelector

	mu           sync.RWMutex
	quotas       map[string]*ProxyTrafficQuota // miner_id -> quota
	assignments  map[string]*MinerProxyAssignment // miner_id -> assignment
}

// ProviderSelector selects the best proxy provider
type ProviderSelector interface {
	SelectProvider(ctx context.Context, minerID string) (*ProxyProvider, error)
	GetProxyIP(ctx context.Context, providerID, minerID string) (*ProxyIP, error)
}

// ProxyIP represents a proxy IP from provider
type ProxyIP struct {
	ID       string
	Host     string
	Port     int
	Username string
	Password string
	Country  string
	Region   string
}

// NewTrafficManager creates a new traffic manager
func NewTrafficManager(db *gorm.DB, logger *slog.Logger, selector ProviderSelector) *TrafficManager {
	return &TrafficManager{
		db:          db,
		logger:      logger,
		provider:    selector,
		quotas:      make(map[string]*ProxyTrafficQuota),
		assignments: make(map[string]*MinerProxyAssignment),
	}
}

// Initialize creates necessary tables
func (tm *TrafficManager) Initialize() error {
	return tm.db.AutoMigrate(
		&ProxyProvider{},
		&ProxyTrafficPlan{},
		&ProxyTrafficUsage{},
		&ProxyTrafficBill{},
		&ProxyTrafficQuota{},
		&MinerProxyAssignment{},
	)
}

// ==================== 流量额度管理 ====================

// CreateQuota creates traffic quota for a miner
func (tm *TrafficManager) CreateQuota(ctx context.Context, minerID, planID string) (*ProxyTrafficQuota, error) {
	// Get plan details
	var plan ProxyTrafficPlan
	if err := tm.db.First(&plan, "id = ?", planID).Error; err != nil {
		return nil, fmt.Errorf("plan not found: %w", err)
	}

	// Check if quota already exists
	var existing ProxyTrafficQuota
	if err := tm.db.First(&existing, "miner_id = ?", minerID).Error; err == nil {
		return nil, errors.New("quota already exists for miner")
	}

	now := time.Now()
	periodEnd := now.AddDate(0, 1, 0) // Default monthly

	quota := &ProxyTrafficQuota{
		ID:               generateID(),
		MinerID:          minerID,
		PlanID:           planID,
		TotalQuotaGB:     plan.IncludedTrafficGB,
		UsedQuotaGB:      0,
		RemainingQuotaGB: float64(plan.IncludedTrafficGB),
		BillingCycle:     "monthly",
		PeriodStart:      now,
		PeriodEnd:        periodEnd,
		AllowOverage:     true,
		OveragePricePerGB: plan.OveragePricePerGB,
		MaxOverageGB:     100, // Default 100GB max overage
		Status:           "active",
	}

	if err := tm.db.Create(quota).Error; err != nil {
		return nil, err
	}

	tm.mu.Lock()
	tm.quotas[minerID] = quota
	tm.mu.Unlock()

	tm.logger.Info("traffic quota created", "miner_id", minerID, "quota_gb", plan.IncludedTrafficGB)
	return quota, nil
}

// GetQuota gets traffic quota for a miner
func (tm *TrafficManager) GetQuota(ctx context.Context, minerID string) (*ProxyTrafficQuota, error) {
	tm.mu.RLock()
	if quota, ok := tm.quotas[minerID]; ok {
		tm.mu.RUnlock()
		return quota, nil
	}
	tm.mu.RUnlock()

	var quota ProxyTrafficQuota
	if err := tm.db.First(&quota, "miner_id = ?", minerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no quota found for miner")
		}
		return nil, err
	}

	tm.mu.Lock()
	tm.quotas[minerID] = &quota
	tm.mu.Unlock()

	return &quota, nil
}

// UpdateQuotaUsage updates traffic usage for a miner
func (tm *TrafficManager) UpdateQuotaUsage(ctx context.Context, minerID string, usageGB float64) error {
	quota, err := tm.GetQuota(ctx, minerID)
	if err != nil {
		return err
	}

	quota.UsedQuotaGB += usageGB
	quota.RemainingQuotaGB = float64(quota.TotalQuotaGB) - quota.UsedQuotaGB

	// Check if quota exhausted
	if quota.RemainingQuotaGB <= 0 && !quota.AllowOverage {
		quota.Status = "exhausted"
	}

	quota.UpdatedAt = time.Now()

	if err := tm.db.Save(quota).Error; err != nil {
		return err
	}

	tm.mu.Lock()
	tm.quotas[minerID] = quota
	tm.mu.Unlock()

	return nil
}

// ResetQuota resets traffic quota for new billing period
func (tm *TrafficManager) ResetQuota(ctx context.Context, minerID string) error {
	quota, err := tm.GetQuota(ctx, minerID)
	if err != nil {
		return err
	}

	now := time.Now()
	quota.UsedQuotaGB = 0
	quota.RemainingQuotaGB = float64(quota.TotalQuotaGB)
	quota.PeriodStart = now
	quota.PeriodEnd = now.AddDate(0, 1, 0)
	quota.Status = "active"
	quota.UpdatedAt = now

	if err := tm.db.Save(quota).Error; err != nil {
		return err
	}

	tm.mu.Lock()
	tm.quotas[minerID] = quota
	tm.mu.Unlock()

	tm.logger.Info("traffic quota reset", "miner_id", minerID, "period", quota.PeriodStart.Format("2006-01"))
	return nil
}

// CheckQuota checks if miner has available quota
func (tm *TrafficManager) CheckQuota(ctx context.Context, minerID string, estimatedGB float64) (bool, error) {
	quota, err := tm.GetQuota(ctx, minerID)
	if err != nil {
		return false, err
	}

	if quota.Status == "suspended" {
		return false, errors.New("miner quota is suspended")
	}

	// Check if period expired and needs reset
	if time.Now().After(quota.PeriodEnd) {
		if err := tm.ResetQuota(ctx, minerID); err != nil {
			return false, err
		}
		quota, _ = tm.GetQuota(ctx, minerID)
	}

	// Check remaining quota
	if quota.RemainingQuotaGB >= estimatedGB {
		return true, nil
	}

	// Check overage allowed
	if quota.AllowOverage {
		overQuota := quota.UsedQuotaGB - float64(quota.TotalQuotaGB)
		if overQuota+estimatedGB <= float64(quota.MaxOverageGB) {
			return true, nil
		}
	}

	return false, errors.New("insufficient traffic quota")
}

// ==================== 流量使用记录 ====================

// RecordUsage records a traffic usage entry
func (tm *TrafficManager) RecordUsage(ctx context.Context, usage *ProxyTrafficUsage) error {
	if usage.ID == "" {
		usage.ID = generateID()
	}
	usage.TotalBytes = usage.RequestSizeBytes + usage.ResponseSizeBytes
	usage.TotalGB = float64(usage.TotalBytes) / (1024 * 1024 * 1024)
	usage.CreatedAt = time.Now()

	// Save to database
	if err := tm.db.Create(usage).Error; err != nil {
		return err
	}

	// Update quota
	if err := tm.UpdateQuotaUsage(ctx, usage.MinerID, usage.TotalGB); err != nil {
		tm.logger.Error("failed to update quota", "error", err, "miner_id", usage.MinerID)
	}

	return nil
}

// GetUsageHistory gets traffic usage history for a miner
func (tm *TrafficManager) GetUsageHistory(ctx context.Context, minerID string, start, end time.Time) ([]*ProxyTrafficUsage, error) {
	var usages []*ProxyTrafficUsage
	err := tm.db.Where("miner_id = ? AND created_at BETWEEN ? AND ?", minerID, start, end).
		Order("created_at DESC").
		Find(&usages).Error
	return usages, err
}

// GetUsageSummary gets traffic usage summary for a miner
func (tm *TrafficManager) GetUsageSummary(ctx context.Context, minerID string, period string) (*UsageSummary, error) {
	var start time.Time
	switch period {
	case "24h":
		start = time.Now().Add(-24 * time.Hour)
	case "7d":
		start = time.Now().Add(-7 * 24 * time.Hour)
	case "30d":
		start = time.Now().Add(-30 * 24 * time.Hour)
	case "this_month":
		now := time.Now()
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	default:
		start = time.Now().Add(-24 * time.Hour)
	}

	var summary UsageSummary
	err := tm.db.Model(&ProxyTrafficUsage{}).
		Where("miner_id = ? AND created_at >= ?", minerID, start).
		Select(
			"COUNT(*) as total_requests",
			"COALESCE(SUM(total_bytes), 0) as total_bytes",
			"COALESCE(SUM(total_gb), 0) as total_gb",
			"COALESCE(AVG(duration_ms), 0) as avg_latency_ms",
		).
		Scan(&summary).Error

	if err != nil {
		return nil, err
	}

	summary.MinerID = minerID
	summary.Period = period
	summary.StartTime = start
	summary.EndTime = time.Now()

	return &summary, nil
}

// UsageSummary represents usage summary
type UsageSummary struct {
	MinerID       string    `json:"miner_id"`
	Period        string    `json:"period"`
	TotalRequests int64     `json:"total_requests"`
	TotalBytes    int64     `json:"total_bytes"`
	TotalGB       float64   `json:"total_gb"`
	AvgLatencyMs  float64   `json:"avg_latency_ms"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
}

// ==================== 代理分配管理 ====================

// AssignProxy assigns a proxy IP to a miner
func (tm *TrafficManager) AssignProxy(ctx context.Context, minerID string) (*MinerProxyAssignment, error) {
	// Check quota first
	if ok, err := tm.CheckQuota(ctx, minerID, 0.1); !ok {
		return nil, fmt.Errorf("quota check failed: %w", err)
	}

	// Select provider
	provider, err := tm.provider.SelectProvider(ctx, minerID)
	if err != nil {
		return nil, fmt.Errorf("failed to select provider: %w", err)
	}

	// Get proxy IP
	proxyIP, err := tm.provider.GetProxyIP(ctx, provider.ID, minerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get proxy IP: %w", err)
	}

	// Create assignment
	assignment := &MinerProxyAssignment{
		ID:            generateID(),
		MinerID:       minerID,
		ProviderID:    provider.ID,
		SessionID:     generateSessionID(),
		ProxyIP:       proxyIP.Host,
		ProxyPort:     proxyIP.Port,
		ProxyUsername: proxyIP.Username,
		ProxyPassword: proxyIP.Password,
		Country:       proxyIP.Country,
		Region:        proxyIP.Region,
		AssignedAt:    time.Now(),
		ExpiresAt:     time.Now().Add(time.Duration(provider.SessionTTLMinutes) * time.Minute),
		Status:        "active",
	}

	if err := tm.db.Create(assignment).Error; err != nil {
		return nil, err
	}

	tm.mu.Lock()
	tm.assignments[minerID] = assignment
	tm.mu.Unlock()

	tm.logger.Info("proxy assigned", "miner_id", minerID, "proxy_ip", proxyIP.Host, "provider", provider.Name)
	return assignment, nil
}

// GetAssignment gets current proxy assignment for a miner
func (tm *TrafficManager) GetAssignment(ctx context.Context, minerID string) (*MinerProxyAssignment, error) {
	tm.mu.RLock()
	if assignment, ok := tm.assignments[minerID]; ok && assignment.Status == "active" {
		if time.Now().Before(assignment.ExpiresAt) {
			tm.mu.RUnlock()
			return assignment, nil
		}
	}
	tm.mu.RUnlock()

	// Get from database
	var assignment MinerProxyAssignment
	err := tm.db.Where("miner_id = ? AND status = ?", minerID, "active").
		Order("assigned_at DESC").
		First(&assignment).Error
	if err != nil {
		return nil, err
	}

	// Check if expired
	if time.Now().After(assignment.ExpiresAt) {
		assignment.Status = "expired"
		tm.db.Save(&assignment)
		return nil, errors.New("proxy assignment expired")
	}

	tm.mu.Lock()
	tm.assignments[minerID] = &assignment
	tm.mu.Unlock()

	return &assignment, nil
}

// ReleaseProxy releases proxy assignment for a miner
func (tm *TrafficManager) ReleaseProxy(ctx context.Context, minerID string) error {
	tm.mu.Lock()
	delete(tm.assignments, minerID)
	tm.mu.Unlock()

	// Update database
	result := tm.db.Model(&MinerProxyAssignment{}).
		Where("miner_id = ? AND status = ?", minerID, "active").
		Updates(map[string]interface{}{
			"status":     "revoked",
			"updated_at": time.Now(),
		})

	if result.Error != nil {
		return result.Error
	}

	tm.logger.Info("proxy released", "miner_id", minerID)
	return nil
}

// ==================== 账单管理 ====================

// GenerateBill generates monthly traffic bill for a miner
func (tm *TrafficManager) GenerateBill(ctx context.Context, minerID, billingPeriod string) (*ProxyTrafficBill, error) {
	// Check if bill already exists
	var existing ProxyTrafficBill
	if err := tm.db.First(&existing, "miner_id = ? AND billing_period = ?", minerID, billingPeriod).Error; err == nil {
		return &existing, nil // Bill already exists
	}

	// Get quota and subscription info
	quota, err := tm.GetQuota(ctx, minerID)
	if err != nil {
		return nil, err
	}

	// Calculate usage
	var totalUsageGB float64
	tm.db.Model(&ProxyTrafficUsage{}).
		Where("miner_id = ? AND DATE_FORMAT(created_at, '%Y-%m') = ?", minerID, billingPeriod).
		Select("COALESCE(SUM(total_gb), 0)").
		Scan(&totalUsageGB)

	// Get plan info
	var plan ProxyTrafficPlan
	tm.db.First(&plan, "id = ?", quota.PlanID)

	// Calculate fees
	includedGB := plan.IncludedTrafficGB
	overageGB := totalUsageGB - float64(includedGB)
	if overageGB < 0 {
		overageGB = 0
	}

	overageFee := int64(overageGB * float64(plan.OveragePricePerGB))

	bill := &ProxyTrafficBill{
		ID:                generateID(),
		MinerID:           minerID,
		SubscriptionID:    quota.SubscriptionID,
		BillingPeriod:     billingPeriod,
		IncludedTrafficGB: includedGB,
		UsedTrafficGB:     totalUsageGB,
		OverageTrafficGB:  overageGB,
		BaseFee:           plan.MonthlyFee,
		OverageFee:        overageFee,
		TotalFee:          plan.MonthlyFee + overageFee,
		Status:            "pending",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := tm.db.Create(bill).Error; err != nil {
		return nil, err
	}

	tm.logger.Info("bill generated", "miner_id", minerID, "period", billingPeriod, "total_fee", bill.TotalFee)
	return bill, nil
}

// GetBill gets bill for a miner
func (tm *TrafficManager) GetBill(ctx context.Context, minerID, billingPeriod string) (*ProxyTrafficBill, error) {
	var bill ProxyTrafficBill
	err := tm.db.First(&bill, "miner_id = ? AND billing_period = ?", minerID, billingPeriod).Error
	return &bill, err
}

// ListBills lists bills for a miner
func (tm *TrafficManager) ListBills(ctx context.Context, minerID string) ([]*ProxyTrafficBill, error) {
	var bills []*ProxyTrafficBill
	err := tm.db.Where("miner_id = ?", minerID).
		Order("billing_period DESC").
		Find(&bills).Error
	return bills, err
}

// MarkBillPaid marks a bill as paid
func (tm *TrafficManager) MarkBillPaid(ctx context.Context, billID, txHash string) error {
	now := time.Now()
	return tm.db.Model(&ProxyTrafficBill{}).
		Where("id = ?", billID).
		Updates(map[string]interface{}{
			"status":            "paid",
			"paid_at":           now,
			"payment_tx_hash":   txHash,
			"updated_at":        now,
		}).Error
}

// ==================== Helper functions ====================

func generateID() string {
	return fmt.Sprintf("trf-%d", time.Now().UnixNano())
}

func generateSessionID() string {
	return fmt.Sprintf("sess-%d", time.Now().Unix())
}

// ToJSON serializes to JSON
func (u *ProxyTrafficUsage) ToJSON() string {
	b, _ := json.Marshal(u)
	return string(b)
}
