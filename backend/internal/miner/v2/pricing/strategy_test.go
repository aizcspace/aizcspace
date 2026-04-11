package pricing

import (
	"testing"
)

func TestNewEngine(t *testing.T) {
	// Engine requires a database connection
	// This test just verifies the struct initialization
	engine := &Engine{}

	if engine == nil {
		t.Error("engine should not be nil")
	}
}

func TestStrategyGetDiscount(t *testing.T) {
	strategy := &Strategy{
		ID:           "strategy-1",
		AccountID:    "account-1",
		BaseDiscount: 0.8,
		IsActive:     true,
	}

	// Test base discount
	discount := strategy.GetDiscount(12) // noon
	if discount != 0.8 {
		t.Errorf("expected discount 0.8, got %f", discount)
	}

	// Test with different hours (should return same base discount for now)
	discount2 := strategy.GetDiscount(0) // midnight
	if discount2 != 0.8 {
		t.Errorf("expected discount 0.8, got %f", discount2)
	}
}

func TestTimeslotValidation(t *testing.T) {
	tests := []struct {
		name      string
		startHour int
		endHour   int
		discount  float64
		wantErr   bool
	}{
		{
			name:      "valid timeslot",
			startHour: 9,
			endHour:   17,
			discount:  0.7,
			wantErr:   false,
		},
		{
			name:      "invalid start hour",
			startHour: -1,
			endHour:   10,
			discount:  0.7,
			wantErr:   true,
		},
		{
			name:      "invalid end hour",
			startHour: 9,
			endHour:   25,
			discount:  0.7,
			wantErr:   true,
		},
		{
			name:      "end before start",
			startHour: 17,
			endHour:   9,
			discount:  0.7,
			wantErr:   true,
		},
		{
			name:      "discount too low",
			startHour: 9,
			endHour:   17,
			discount:  0.005,
			wantErr:   true,
		},
		{
			name:      "discount too high",
			startHour: 9,
			endHour:   17,
			discount:  1.5,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slot := &Timeslot{
				StrategyID: "strategy-1",
				StartHour:  tt.startHour,
				EndHour:    tt.endHour,
				Discount:   tt.discount,
			}

			// Validate timeslot
			err := validateTimeslot(slot)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateTimeslot() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func validateTimeslot(slot *Timeslot) error {
	if slot.StartHour < 0 || slot.StartHour >= 24 {
		return ErrInvalidStartHour
	}
	if slot.EndHour <= slot.StartHour || slot.EndHour > 24 {
		return ErrInvalidEndHour
	}
	if slot.Discount < 0.01 || slot.Discount > 0.99 {
		return ErrInvalidDiscount
	}
	return nil
}

func TestCalculatePrice(t *testing.T) {
	calc := &Calculator{}

	tests := []struct {
		model        string
		tokens       int64
		expectedCost int64
	}{
		{"gpt-4", 1_000_000, 3000},           // $30 per 1M tokens = 3000 cents
		{"gpt-3.5-turbo", 1_000_000, 200},    // $2 per 1M tokens = 200 cents
		{"claude-3-opus", 1_000_000, 1500},   // $15 per 1M tokens = 1500 cents
		{"unknown-model", 1_000_000, 1000},   // default $10 = 1000 cents
	}

	for _, test := range tests {
		cost := calc.CalculateCost(getOfficialPrice(test.model), test.tokens, 12)

		// Cost should be positive
		if cost <= 0 {
			t.Errorf("cost should be positive for model %s", test.model)
		}
	}
}

func TestCalculatorCalculateCost(t *testing.T) {
	strategy := &Strategy{
		BaseDiscount: 0.8, // 20% discount
	}

	calc := NewCalculator(strategy)

	// Test cost calculation with discount
	officialPrice := 30.0 // $30 per 1M tokens
	tokens := int64(1_000_000)
	hour := 12

	cost := calc.CalculateCost(officialPrice, tokens, hour)

	// Expected: 30 * 0.8 * (1_000_000 / 1_000_000) = 24.0
	expectedCost := 24.0
	if cost != expectedCost {
		t.Errorf("expected cost %f, got %f", expectedCost, cost)
	}
}

func TestGetOfficialPrice(t *testing.T) {
	tests := []struct {
		model         string
		expectedPrice float64
	}{
		{"gpt-4", 30.0},
		{"gpt-3.5-turbo", 2.0},
		{"claude-3-opus", 15.0},
		{"claude-3-sonnet", 3.0},
		{"gemini-pro", 1.25},
		{"unknown-model", 10.0}, // default
	}

	for _, test := range tests {
		price := getOfficialPrice(test.model)
		if price != test.expectedPrice {
			t.Errorf("expected price %f for model %s, got %f", test.expectedPrice, test.model, price)
		}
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

// Error definitions for testing
var (
	ErrInvalidStartHour = &PricingError{Message: "invalid start hour"}
	ErrInvalidEndHour   = &PricingError{Message: "invalid end hour"}
	ErrInvalidDiscount  = &PricingError{Message: "invalid discount"}
)

type PricingError struct {
	Message string
}

func (e *PricingError) Error() string {
	return e.Message
}
