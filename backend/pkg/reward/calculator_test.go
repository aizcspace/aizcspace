package reward

import (
	"context"
	"testing"
	"time"
)

func TestNewCalculator(t *testing.T) {
	config := DefaultConfig()
	calc := NewCalculator(config)

	if calc == nil {
		t.Fatal("NewCalculator returned nil")
	}

	got := calc.GetConfig()
	if got.PlatformFeeRate != 0.2 {
		t.Errorf("expected default PlatformFeeRate 0.2, got %v", got.PlatformFeeRate)
	}
	if got.LockDurationDays != 30 {
		t.Errorf("expected default LockDurationDays 30, got %v", got.LockDurationDays)
	}
}

func TestCalculator_Calculate(t *testing.T) {
	calc := NewCalculator(DefaultConfig())
	ctx := context.Background()

	tests := []struct {
		name    string
		input   CalculationInput
		wantErr bool
	}{
		{
			name: "basic calculation",
			input: CalculationInput{
				EntityID:       "miner-1",
				EntityType:    "miner",
				Amount:        100,
				UnitPrice:     10,
				BonusMultiplier: 1.0,
			},
			wantErr: false,
		},
		{
			name: "with bonus",
			input: CalculationInput{
				EntityID:         "miner-2",
				EntityType:      "miner",
				Amount:          100,
				UnitPrice:       10,
				BonusMultiplier: 1.5,
			},
			wantErr: false,
		},
		{
			name: "missing entity ID",
			input: CalculationInput{
				EntityID: "",
				Amount:   100,
				UnitPrice: 10,
			},
			wantErr: true,
		},
		{
			name: "negative amount",
			input: CalculationInput{
				EntityID: "miner-3",
				Amount:   -1,
				UnitPrice: 10,
			},
			wantErr: true,
		},
		{
			name: "zero amount is valid",
			input: CalculationInput{
				EntityID: "miner-4",
				Amount:   0,
				UnitPrice: 10,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calc.Calculate(ctx, tt.input)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if result == nil {
				t.Fatal("result is nil")
			}

			// Verify gross = base * unitPrice + bonus
			baseAmount := tt.input.Amount * tt.input.UnitPrice
			bonusMult := tt.input.BonusMultiplier
			if bonusMult <= 0 {
				bonusMult = 1.0
			}
			bonusAmount := int64(float64(baseAmount) * (bonusMult - 1.0))
			expectedGross := baseAmount + bonusAmount

			if result.GrossAmount != expectedGross {
				t.Errorf("GrossAmount: expected %d, got %d", expectedGross, result.GrossAmount)
			}

			expectedPlatformFee := int64(float64(expectedGross) * calc.config.PlatformFeeRate)
			if result.PlatformFee != expectedPlatformFee {
				t.Errorf("PlatformFee: expected %d, got %d", expectedPlatformFee, result.PlatformFee)
			}

			expectedNet := expectedGross - expectedPlatformFee
			if result.NetAmount != expectedNet {
				t.Errorf("NetAmount: expected %d, got %d", expectedNet, result.NetAmount)
			}

			// UnlockTime should be in the future
			if !result.UnlockTime.After(time.Now()) {
				t.Error("UnlockTime should be in the future")
			}
		})
	}
}

func TestCalculator_CalculateBatch(t *testing.T) {
	calc := NewCalculator(DefaultConfig())
	ctx := context.Background()

	inputs := []CalculationInput{
		{EntityID: "miner-1", Amount: 100, UnitPrice: 10},
		{EntityID: "miner-2", Amount: 200, UnitPrice: 5},
	}

	results, err := calc.CalculateBatch(ctx, inputs)
	if err != nil {
		t.Fatalf("CalculateBatch failed: %v", err)
	}

	if len(results) != len(inputs) {
		t.Errorf("expected %d results, got %d", len(inputs), len(results))
	}
}

func TestCalculator_UpdateConfig(t *testing.T) {
	calc := NewCalculator(DefaultConfig())

	newConfig := CalculatorConfig{
		PlatformFeeRate:  0.15,
		LockDurationDays: 60,
		MinPayoutAmount:  5000,
		TokenDecimals:   8,
	}

	calc.UpdateConfig(newConfig)
	got := calc.GetConfig()

	if got.PlatformFeeRate != 0.15 {
		t.Errorf("expected PlatformFeeRate 0.15, got %v", got.PlatformFeeRate)
	}
	if got.LockDurationDays != 60 {
		t.Errorf("expected LockDurationDays 60, got %v", got.LockDurationDays)
	}
}
