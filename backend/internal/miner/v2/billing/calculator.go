// Package billing provides billing calculation utilities
package billing

import (
	"time"
)

// Calculator provides billing calculation utilities
type Calculator struct {
	// Base rates (in cents) - Pod resource pricing model
	BaseCPURate     int64 // per core per month ($5)
	BaseMemoryRate  int64 // per GB per month ($3)
	BaseStorageRate int64 // per GB per month ($0.50)
	BaseIPRate      int64 // per IP per month ($10)
}

// NewCalculator creates a new billing calculator with default rates
func NewCalculator() *Calculator {
	return &Calculator{
		BaseCPURate:     500,   // $5 per core per month
		BaseMemoryRate:  300,   // $3 per GB per month
		BaseStorageRate: 50,    // $0.50 per GB per month
		BaseIPRate:      1000,  // $10 per IP per month
	}
}

// CalculatePodResourcesFee calculates monthly fee based on Pod resources
func (c *Calculator) CalculatePodResourcesFee(resources PodResources) int64 {
	cpuCost := int64(resources.CPU) * c.BaseCPURate
	memoryCost := int64(resources.Memory) * c.BaseMemoryRate
	storageCost := int64(resources.Storage) * c.BaseStorageRate
	ipCost := int64(resources.IPCount) * c.BaseIPRate

	return cpuCost + memoryCost + storageCost + ipCost
}

// CalculateMonthlyFee calculates the monthly fee for a subscription
func (c *Calculator) CalculateMonthlyFee(sub *Subscription) int64 {
	baseFee := sub.MonthlyFee

	// Apply discount if any
	if sub.DiscountPercent > 0 {
		discount := int64(float64(baseFee) * sub.DiscountPercent / 100)
		baseFee -= discount
	}

	return baseFee
}

// CalculatePodMonthlyCost calculates the monthly cost for a Pod based on resources
func (c *Calculator) CalculatePodMonthlyCost(cpu, memoryGB, storageGB, ipCount int) int64 {
	resources := PodResources{
		CPU:     cpu,
		Memory:  memoryGB,
		Storage: storageGB,
		IPCount: ipCount,
	}
	return c.CalculatePodResourcesFee(resources)
}

// CalculateProratedFee calculates a prorated fee for partial month
func (c *Calculator) CalculateProratedFee(monthlyFee int64, startDate time.Time) int64 {
	now := time.Now()

	// Calculate days remaining in month
	nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
	daysInMonth := int(nextMonth.Sub(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())).Hours() / 24)
	daysRemaining := int(nextMonth.Sub(now).Hours() / 24)

	if daysRemaining <= 0 {
		return monthlyFee
	}

	// Calculate daily rate
	dailyRate := float64(monthlyFee) / float64(daysInMonth)
	prorated := int64(dailyRate * float64(daysRemaining))

	return prorated
}

// CalculateOverdueFees calculates late fees for overdue payments
func (c *Calculator) CalculateOverdueFees(monthlyFee int64, daysOverdue int) int64 {
	// 1% per day overdue, max 10%
	lateFeePercent := float64(daysOverdue)
	if lateFeePercent > 10 {
		lateFeePercent = 10
	}

	lateFee := int64(float64(monthlyFee) * lateFeePercent / 100)
	return lateFee
}

// CalculateAnnualSavings calculates savings for annual billing vs monthly
func (c *Calculator) CalculateAnnualSavings(monthlyFee int64, yearlyDiscountPercent float64) int64 {
	monthlyTotal := monthlyFee * 12
	yearlyFee := int64(float64(monthlyTotal) * (100 - yearlyDiscountPercent) / 100)
	return monthlyTotal - yearlyFee
}

// PodResourceUsage holds hourly resource usage metrics
type PodResourceUsage struct {
	CPUHours       float64
	MemoryGBHours  float64
	StorageGBHours float64
	IPHours        float64
}

// CalculateUsageCost calculates cost based on actual usage
func (c *Calculator) CalculateUsageCost(usage *PodResourceUsage) int64 {
	// Convert hourly rates from monthly
	hoursInMonth := 24 * 30 // Approximate

	cpuRatePerHour := float64(c.BaseCPURate) / float64(hoursInMonth)
	memoryRatePerHour := float64(c.BaseMemoryRate) / float64(hoursInMonth)
	storageRatePerHour := float64(c.BaseStorageRate) / float64(hoursInMonth)
	ipRatePerHour := float64(c.BaseIPRate) / float64(hoursInMonth)

	cpuCost := int64(usage.CPUHours * cpuRatePerHour)
	memoryCost := int64(usage.MemoryGBHours * memoryRatePerHour)
	storageCost := int64(usage.StorageGBHours * storageRatePerHour)
	ipCost := int64(usage.IPHours * ipRatePerHour)

	return cpuCost + memoryCost + storageCost + ipCost
}

// BillingSummary provides a summary of billing information
type BillingSummary struct {
	MonthlyFee       int64
	ProratedFee      int64
	DiscountApplied  int64
	LateFees         int64
	TotalDue         int64
	DaysUntilDue     int
}

// GenerateBillingSummary generates a billing summary for a subscription
func (c *Calculator) GenerateBillingSummary(sub *Subscription) *BillingSummary {
	now := time.Now()

	monthlyFee := c.CalculateMonthlyFee(sub)
	proratedFee := c.CalculateProratedFee(monthlyFee, sub.StartDate)

	// Calculate discount
	discount := int64(0)
	if sub.DiscountPercent > 0 {
		discount = int64(float64(sub.MonthlyFee) * sub.DiscountPercent / 100)
	}

	// Calculate late fees if applicable
	lateFees := int64(0)
	if sub.NextBillingDate.Before(now) {
		daysOverdue := int(now.Sub(sub.NextBillingDate).Hours() / 24)
		lateFees = c.CalculateOverdueFees(monthlyFee, daysOverdue)
	}

	// Days until due
	daysUntilDue := 0
	if sub.NextBillingDate.After(now) {
		daysUntilDue = int(sub.NextBillingDate.Sub(now).Hours() / 24)
	}

	totalDue := proratedFee + lateFees

	return &BillingSummary{
		MonthlyFee:      monthlyFee,
		ProratedFee:     proratedFee,
		DiscountApplied: discount,
		LateFees:        lateFees,
		TotalDue:        totalDue,
		DaysUntilDue:    daysUntilDue,
	}
}
