package billing

import (
	"testing"
	"time"
)

func TestNewCalculator(t *testing.T) {
	calc := NewCalculator()

	if calc == nil {
		t.Error("calculator should not be nil")
	}

	// Check default rates
	if calc.BaseCPURate != 1000 {
		t.Errorf("expected CPU rate 1000, got %d", calc.BaseCPURate)
	}

	if calc.BaseMemoryRate != 200 {
		t.Errorf("expected memory rate 200, got %d", calc.BaseMemoryRate)
	}

	if calc.BaseStorageRate != 10 {
		t.Errorf("expected storage rate 10, got %d", calc.BaseStorageRate)
	}

	if calc.BaseGPURate != 10000 {
		t.Errorf("expected GPU rate 10000, got %d", calc.BaseGPURate)
	}
}

func TestCalculateMonthlyFee(t *testing.T) {
	calc := NewCalculator()

	tests := []struct {
		name             string
		monthlyFee       int64
		discountPercent  float64
		expectedFee      int64
	}{
		{
			name:            "no discount",
			monthlyFee:      1000,
			discountPercent: 0,
			expectedFee:     1000,
		},
		{
			name:            "10% discount",
			monthlyFee:      1000,
			discountPercent: 10,
			expectedFee:     900,
		},
		{
			name:            "25% discount",
			monthlyFee:      1000,
			discountPercent: 25,
			expectedFee:     750,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sub := &Subscription{
				MonthlyFee:      test.monthlyFee,
				DiscountPercent: test.discountPercent,
			}

			fee := calc.CalculateMonthlyFee(sub)
			if fee != test.expectedFee {
				t.Errorf("expected fee %d, got %d", test.expectedFee, fee)
			}
		})
	}
}

func TestCalculateVMMonthlyCost(t *testing.T) {
	calc := NewCalculator()

	// Test with 2 CPU, 4GB memory, 50GB storage, 0 GPU
	cost := calc.CalculateVMMonthlyCost(2, 4, 50, 0)

	// Expected: 2*1000 + 4*200 + 50*10 + 0*10000 = 2000 + 800 + 500 = 3300
	expectedCost := int64(3300)
	if cost != expectedCost {
		t.Errorf("expected cost %d, got %d", expectedCost, cost)
	}

	// Test with GPU
	costWithGPU := calc.CalculateVMMonthlyCost(4, 8, 100, 1)

	// Expected: 4*1000 + 8*200 + 100*10 + 1*10000 = 4000 + 1600 + 1000 + 10000 = 16600
	expectedCostWithGPU := int64(16600)
	if costWithGPU != expectedCostWithGPU {
		t.Errorf("expected cost with GPU %d, got %d", expectedCostWithGPU, costWithGPU)
	}
}

func TestCalculateProratedFee(t *testing.T) {
	calc := NewCalculator()

	// Test on the first day of month
	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	monthlyFee := int64(3000) // $30

	prorated := calc.CalculateProratedFee(monthlyFee, startDate)

	// Should be close to full month fee
	if prorated <= 0 {
		t.Error("prorated fee should be positive")
	}

	if prorated > monthlyFee {
		t.Error("prorated fee should not exceed monthly fee")
	}
}

func TestCalculateOverdueFees(t *testing.T) {
	calc := NewCalculator()
	monthlyFee := int64(1000)

	tests := []struct {
		daysOverdue int
		expectedFee int64
	}{
		{0, 0},    // No overdue
		{1, 10},   // 1% of 1000 = 10
		{5, 50},   // 5% of 1000 = 50
		{10, 100}, // 10% of 1000 = 100
		{15, 100}, // Max 10% = 100
	}

	for _, test := range tests {
		fee := calc.CalculateOverdueFees(monthlyFee, test.daysOverdue)
		if fee != test.expectedFee {
			t.Errorf("expected overdue fee %d for %d days, got %d", test.expectedFee, test.daysOverdue, fee)
		}
	}
}

func TestCalculateAnnualSavings(t *testing.T) {
	calc := NewCalculator()
	monthlyFee := int64(1000)

	// 20% yearly discount
	savings := calc.CalculateAnnualSavings(monthlyFee, 20)

	// Expected: 1000 * 12 * 0.2 = 2400
	expectedSavings := int64(2400)
	if savings != expectedSavings {
		t.Errorf("expected savings %d, got %d", expectedSavings, savings)
	}
}

func TestCalculateUsageCost(t *testing.T) {
	calc := NewCalculator()

	usage := &ResourceUsage{
		CPUHours:       720,  // 1 CPU core for 1 month
		MemoryGBHours:  2880, // 4GB for 1 month
		StorageGBHours: 36000, // 50GB for 1 month
		GPUHours:       0,
	}

	cost := calc.CalculateUsageCost(usage)

	// Cost should be positive
	if cost <= 0 {
		t.Error("usage cost should be positive")
	}
}

func TestGenerateBillingSummary(t *testing.T) {
	calc := NewCalculator()

	now := time.Now()
	nextBilling := now.AddDate(0, 1, 0)

	sub := &Subscription{
		MonthlyFee:      1000,
		DiscountPercent: 10,
		StartDate:       now,
		NextBillingDate: nextBilling,
	}

	summary := calc.GenerateBillingSummary(sub)

	if summary.MonthlyFee != 900 { // 1000 - 10%
		t.Errorf("expected monthly fee 900, got %d", summary.MonthlyFee)
	}

	if summary.DiscountApplied != 100 {
		t.Errorf("expected discount 100, got %d", summary.DiscountApplied)
	}

	if summary.LateFees != 0 {
		t.Errorf("expected no late fees, got %d", summary.LateFees)
	}

	if summary.DaysUntilDue <= 0 {
		t.Error("days until due should be positive")
	}
}

func TestBillingSummary(t *testing.T) {
	summary := &BillingSummary{
		MonthlyFee:      1000,
		ProratedFee:     500,
		DiscountApplied: 100,
		LateFees:        50,
		TotalDue:        450,
		DaysUntilDue:    15,
	}

	if summary.TotalDue != 450 {
		t.Errorf("expected total due 450, got %d", summary.TotalDue)
	}

	if summary.DaysUntilDue != 15 {
		t.Errorf("expected days until due 15, got %d", summary.DaysUntilDue)
	}
}
