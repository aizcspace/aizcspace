// Package config provides payment configuration for the marketplace.
package config

import (
	"errors"
	"fmt"
	"time"
)

// PaymentConfig holds the configuration for the payment system.
type PaymentConfig struct {
	// PlatformFeeRate is the platform fee rate (e.g., 0.2 for 20%)
	PlatformFeeRate float64 `mapstructure:"platform_fee_rate"`

	// MinPurchaseAmount is the minimum purchase amount in AIZC (smallest unit)
	MinPurchaseAmount int64 `mapstructure:"min_purchase_amount"`

	// MaxPurchaseAmount is the maximum purchase amount in AIZC (smallest unit)
	MaxPurchaseAmount int64 `mapstructure:"max_purchase_amount"`

	// SettlementInterval is the interval for automatic settlement
	SettlementInterval time.Duration `mapstructure:"settlement_interval"`

	// RefundWindow is the time window for refunds (e.g., 24 hours)
	RefundWindow time.Duration `mapstructure:"refund_window"`

	// AptosConfig contains Aptos blockchain configuration
	AptosConfig AptosConfig `mapstructure:"aptos"`

	// PlatformWalletAddress is the platform's wallet address for receiving fees
	PlatformWalletAddress string `mapstructure:"platform_wallet_address"`
}

// AptosConfig holds the configuration for Aptos blockchain interaction.
type AptosConfig struct {
	// NodeURL is the Aptos node URL
	NodeURL string `mapstructure:"node_url"`

	// ChainID is the Aptos chain ID (1 = mainnet, 2 = testnet)
	ChainID int `mapstructure:"chain_id"`

	// AIZCModule is the AIZC token contract module address
	AIZCModule string `mapstructure:"aizc_module"`

	// AIZCResource is the AIZC token resource type
	AIZCResource string `mapstructure:"aizc_resource"`

	// PrivateKey is the platform wallet private key (for transaction signing)
	PrivateKey string `mapstructure:"private_key"`

	// MaxGasAmount is the maximum gas amount for transactions
	MaxGasAmount uint64 `mapstructure:"max_gas_amount"`

	// GasUnitPrice is the gas unit price
	GasUnitPrice uint64 `mapstructure:"gas_unit_price"`

	// TransactionTimeout is the timeout for transaction confirmation
	TransactionTimeout time.Duration `mapstructure:"transaction_timeout"`
}

// DefaultPaymentConfig returns the default payment configuration.
func DefaultPaymentConfig() *PaymentConfig {
	return &PaymentConfig{
		PlatformFeeRate:       0.2, // 20% platform fee
		MinPurchaseAmount:     100, // 100 AIZC (in smallest unit)
		MaxPurchaseAmount:     1000000000,
		SettlementInterval:    24 * time.Hour,
		RefundWindow:          24 * time.Hour,
		PlatformWalletAddress: "",
		AptosConfig: AptosConfig{
			NodeURL:            "https://fullnode.mainnet.aptoslabs.com/v1",
			ChainID:            1, // mainnet
			AIZCModule:         "0x1::aptos_coin::AptosCoin", // Placeholder, replace with actual AIZC module
			AIZCResource:       "0x1::coin::CoinStore",
			MaxGasAmount:       200000,
			GasUnitPrice:       100,
			TransactionTimeout: 60 * time.Second,
		},
	}
}

// Validate validates the payment configuration.
func (c *PaymentConfig) Validate() error {
	if c.PlatformFeeRate < 0 || c.PlatformFeeRate > 1 {
		return errors.New("platform fee rate must be between 0 and 1")
	}

	if c.MinPurchaseAmount <= 0 {
		return errors.New("minimum purchase amount must be greater than 0")
	}

	if c.MaxPurchaseAmount <= c.MinPurchaseAmount {
		return errors.New("maximum purchase amount must be greater than minimum purchase amount")
	}

	if c.SettlementInterval <= 0 {
		return errors.New("settlement interval must be greater than 0")
	}

	if c.RefundWindow <= 0 {
		return errors.New("refund window must be greater than 0")
	}

	if c.PlatformWalletAddress == "" {
		return errors.New("platform wallet address is required")
	}

	if err := c.AptosConfig.Validate(); err != nil {
		return fmt.Errorf("invalid aptos config: %w", err)
	}

	return nil
}

// Validate validates the Aptos configuration.
func (c *AptosConfig) Validate() error {
	if c.NodeURL == "" {
		return errors.New("node URL is required")
	}

	if c.ChainID != 1 && c.ChainID != 2 {
		return errors.New("chain ID must be 1 (mainnet) or 2 (testnet)")
	}

	if c.AIZCModule == "" {
		return errors.New("AIZC module address is required")
	}

	if c.PrivateKey == "" {
		return errors.New("private key is required for platform wallet")
	}

	if c.MaxGasAmount == 0 {
		c.MaxGasAmount = 200000
	}

	if c.GasUnitPrice == 0 {
		c.GasUnitPrice = 100
	}

	if c.TransactionTimeout == 0 {
		c.TransactionTimeout = 60 * time.Second
	}

	return nil
}

// GetPlatformFee calculates the platform fee for a given amount.
func (c *PaymentConfig) GetPlatformFee(amount int64) int64 {
	return int64(float64(amount) * c.PlatformFeeRate)
}

// GetDeveloperFee calculates the developer fee for a given amount.
func (c *PaymentConfig) GetDeveloperFee(amount int64) int64 {
	return amount - c.GetPlatformFee(amount)
}

// IsWithinRefundWindow checks if a transaction is within the refund window.
func (c *PaymentConfig) IsWithinRefundWindow(txTime time.Time) bool {
	return time.Since(txTime) <= c.RefundWindow
}
