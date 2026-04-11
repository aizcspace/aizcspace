// Package billing provides auto-deduction functionality
package billing

import (
	"errors"
	"fmt"
)

// AutoDeductor handles automatic deduction of subscription fees
type AutoDeductor struct {
	paymentService PaymentService
}

// NewAutoDeductor creates a new auto-deductor
func NewAutoDeductor(payment PaymentService) *AutoDeductor {
	return &AutoDeductor{
		paymentService: payment,
	}
}

// Deduct attempts to deduct the specified amount from the wallet
func (d *AutoDeductor) Deduct(walletAddress string, amount int64) error {
	if walletAddress == "" {
		return errors.New("wallet address not configured")
	}

	if amount <= 0 {
		return errors.New("invalid amount")
	}

	// Check balance first
	balance, err := d.paymentService.GetBalance(walletAddress)
	if err != nil {
		return fmt.Errorf("failed to check balance: %w", err)
	}

	if balance < amount {
		return fmt.Errorf("insufficient balance: %d < %d", balance, amount)
	}

	// Perform deduction
	if err := d.paymentService.Charge(walletAddress, amount); err != nil {
		return fmt.Errorf("charge failed: %w", err)
	}

	return nil
}

// MockPaymentService is a mock implementation for testing
type MockPaymentService struct {
	balances map[string]int64
}

// NewMockPaymentService creates a new mock payment service
func NewMockPaymentService() *MockPaymentService {
	return &MockPaymentService{
		balances: make(map[string]int64),
	}
}

// Charge charges the wallet
func (m *MockPaymentService) Charge(walletAddress string, amount int64) error {
	balance, ok := m.balances[walletAddress]
	if !ok {
		return errors.New("wallet not found")
	}

	if balance < amount {
		return errors.New("insufficient balance")
	}

	m.balances[walletAddress] = balance - amount
	return nil
}

// GetBalance returns the wallet balance
func (m *MockPaymentService) GetBalance(walletAddress string) (int64, error) {
	balance, ok := m.balances[walletAddress]
	if !ok {
		return 0, errors.New("wallet not found")
	}
	return balance, nil
}

// SetBalance sets the balance for a wallet (for testing)
func (m *MockPaymentService) SetBalance(walletAddress string, balance int64) {
	m.balances[walletAddress] = balance
}

// Ensure MockPaymentService implements PaymentService interface
var _ PaymentService = (*MockPaymentService)(nil)
