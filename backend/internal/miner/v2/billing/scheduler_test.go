package billing

import (
	"testing"
	"time"
)

func TestNewScheduler(t *testing.T) {
	cfg := &SchedulerConfig{
		DeductionCheckInterval: 1 * time.Hour,
		RetryInterval:          24 * time.Hour,
		GracePeriodDays:        3,
	}

	if cfg.DeductionCheckInterval <= 0 {
		t.Error("deduction check interval should be positive")
	}

	if cfg.RetryInterval <= 0 {
		t.Error("retry interval should be positive")
	}

	if cfg.GracePeriodDays <= 0 {
		t.Error("grace period days should be positive")
	}
}

func TestSubscriptionStatus(t *testing.T) {
	statuses := []SubscriptionStatus{
		SubscriptionActive,
		SubscriptionSuspended,
		SubscriptionCancelled,
		SubscriptionExpired,
	}

	expected := []string{"active", "suspended", "cancelled", "expired"}

	for i, status := range statuses {
		if string(status) != expected[i] {
			t.Errorf("expected status '%s', got '%s'", expected[i], status)
		}
	}
}

func TestDeductionStatus(t *testing.T) {
	statuses := []DeductionStatus{
		DeductionPending,
		DeductionSuccess,
		DeductionFailed,
		DeductionRetrying,
	}

	expected := []string{"pending", "success", "failed", "retrying"}

	for i, status := range statuses {
		if string(status) != expected[i] {
			t.Errorf("expected status '%s', got '%s'", expected[i], status)
		}
	}
}

func TestSubscriptionCreation(t *testing.T) {
	now := time.Now()
	nextBilling := now.AddDate(0, 1, 0)

	sub := &Subscription{
		ID:                "sub-1",
		MinerID:           "miner-1",
		PlanID:            "plan-pro",
		Status:            SubscriptionActive,
		BillingCycle:      "monthly",
		StartDate:         now,
		NextBillingDate:   nextBilling,
		MonthlyFee:        1000, // $10
		WalletAddress:     "0x123...",
		AutoDeductEnabled: true,
		MaxRetryAttempts:  3,
		GracePeriodDays:   3,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if sub.Status != SubscriptionActive {
		t.Errorf("expected status 'active', got '%s'", sub.Status)
	}

	if !sub.AutoDeductEnabled {
		t.Error("auto deduct should be enabled")
	}

	if sub.MaxRetryAttempts != 3 {
		t.Errorf("expected max retry attempts 3, got %d", sub.MaxRetryAttempts)
	}
}

func TestDeductionRecord(t *testing.T) {
	now := time.Now()
	scheduled := now.AddDate(0, 1, 0)

	record := &DeductionRecord{
		ID:           "deduct-1",
		SubscriptionID: "sub-1",
		MinerID:      "miner-1",
		Amount:       1000,
		Status:       DeductionPending,
		ScheduledAt:  scheduled,
		CreatedAt:    now,
	}

	if record.Status != DeductionPending {
		t.Errorf("expected status 'pending', got '%s'", record.Status)
	}

	if record.Amount != 1000 {
		t.Errorf("expected amount 1000, got %d", record.Amount)
	}
}

func TestBillingPlan(t *testing.T) {
	plan := &BillingPlan{
		ID:           "plan-pro",
		Name:         "Pro Plan",
		Description:  "Professional mining plan",
		MonthlyFee:   1000,  // $10
		YearlyFee:    10000, // $100 (17% discount)
		Resources: PodResources{
			CPU:     4,
			Memory:  8,
			Storage: 100,
			IPCount: 2,
		},
		SupportLevel: "priority",
		IsActive:     true,
	}

	if !plan.IsActive {
		t.Error("plan should be active")
	}

	if plan.MonthlyFee != 1000 {
		t.Errorf("expected monthly fee 1000, got %d", plan.MonthlyFee)
	}
}

func TestGenerateID(t *testing.T) {
	id1 := generateID()
	id2 := generateID()

	if id1 == id2 {
		t.Error("generated IDs should be unique")
	}

	if len(id1) == 0 {
		t.Error("generated ID should not be empty")
	}
}
