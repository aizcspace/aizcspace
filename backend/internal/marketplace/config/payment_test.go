package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDefaultPaymentConfig(t *testing.T) {
	cfg := DefaultPaymentConfig()

	assert.NotNil(t, cfg)
	assert.Equal(t, 0.2, cfg.PlatformFeeRate)
	assert.Equal(t, int64(100), cfg.MinPurchaseAmount)
	assert.Equal(t, int64(1000000000), cfg.MaxPurchaseAmount)
	assert.Equal(t, 24*time.Hour, cfg.SettlementInterval)
	assert.Equal(t, 24*time.Hour, cfg.RefundWindow)
	assert.Equal(t, "", cfg.PlatformWalletAddress)

	// Aptos config defaults
	assert.Equal(t, "https://fullnode.mainnet.aptoslabs.com/v1", cfg.AptosConfig.NodeURL)
	assert.Equal(t, 1, cfg.AptosConfig.ChainID)
	assert.Equal(t, uint64(200000), cfg.AptosConfig.MaxGasAmount)
	assert.Equal(t, uint64(100), cfg.AptosConfig.GasUnitPrice)
	assert.Equal(t, 60*time.Second, cfg.AptosConfig.TransactionTimeout)
}

func TestPaymentConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *PaymentConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.PlatformWalletAddress = "0x1234567890abcdef"
				cfg.AptosConfig.PrivateKey = "0xprivatekey"
				return cfg
			}(),
			wantErr: false,
		},
		{
			name: "invalid platform fee rate - negative",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.PlatformFeeRate = -0.1
				return cfg
			}(),
			wantErr: true,
			errMsg:  "platform fee rate must be between 0 and 1",
		},
		{
			name: "invalid platform fee rate - greater than 1",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.PlatformFeeRate = 1.5
				return cfg
			}(),
			wantErr: true,
			errMsg:  "platform fee rate must be between 0 and 1",
		},
		{
			name: "invalid min purchase amount",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.MinPurchaseAmount = 0
				return cfg
			}(),
			wantErr: true,
			errMsg:  "minimum purchase amount must be greater than 0",
		},
		{
			name: "invalid max purchase amount",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.MinPurchaseAmount = 1000
				cfg.MaxPurchaseAmount = 100
				return cfg
			}(),
			wantErr: true,
			errMsg:  "maximum purchase amount must be greater than minimum purchase amount",
		},
		{
			name: "invalid settlement interval",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.SettlementInterval = 0
				return cfg
			}(),
			wantErr: true,
			errMsg:  "settlement interval must be greater than 0",
		},
		{
			name: "invalid refund window",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.RefundWindow = 0
				return cfg
			}(),
			wantErr: true,
			errMsg:  "refund window must be greater than 0",
		},
		{
			name: "missing platform wallet address",
			cfg: func() *PaymentConfig {
				cfg := DefaultPaymentConfig()
				cfg.PlatformWalletAddress = ""
				return cfg
			}(),
			wantErr: true,
			errMsg:  "platform wallet address is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAptosConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     AptosConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			cfg: AptosConfig{
				NodeURL:    "https://fullnode.mainnet.aptoslabs.com/v1",
				ChainID:    1,
				AIZCModule: "0x1::aptos_coin::AptosCoin",
				PrivateKey: "0xprivatekey",
			},
			wantErr: false,
		},
		{
			name: "valid testnet config",
			cfg: AptosConfig{
				NodeURL:    "https://fullnode.testnet.aptoslabs.com/v1",
				ChainID:    2,
				AIZCModule: "0x1::aptos_coin::AptosCoin",
				PrivateKey: "0xprivatekey",
			},
			wantErr: false,
		},
		{
			name: "missing node URL",
			cfg: AptosConfig{
				NodeURL:    "",
				ChainID:    1,
				AIZCModule: "0x1::aptos_coin::AptosCoin",
				PrivateKey: "0xprivatekey",
			},
			wantErr: true,
			errMsg:  "node URL is required",
		},
		{
			name: "invalid chain ID",
			cfg: AptosConfig{
				NodeURL:    "https://fullnode.mainnet.aptoslabs.com/v1",
				ChainID:    3,
				AIZCModule: "0x1::aptos_coin::AptosCoin",
				PrivateKey: "0xprivatekey",
			},
			wantErr: true,
			errMsg:  "chain ID must be 1 (mainnet) or 2 (testnet)",
		},
		{
			name: "missing AIZC module",
			cfg: AptosConfig{
				NodeURL:    "https://fullnode.mainnet.aptoslabs.com/v1",
				ChainID:    1,
				AIZCModule: "",
				PrivateKey: "0xprivatekey",
			},
			wantErr: true,
			errMsg:  "AIZC module address is required",
		},
		{
			name: "missing private key",
			cfg: AptosConfig{
				NodeURL:    "https://fullnode.mainnet.aptoslabs.com/v1",
				ChainID:    1,
				AIZCModule: "0x1::aptos_coin::AptosCoin",
				PrivateKey: "",
			},
			wantErr: true,
			errMsg:  "private key is required for platform wallet",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPaymentConfig_GetPlatformFee(t *testing.T) {
	cfg := DefaultPaymentConfig()
	cfg.PlatformFeeRate = 0.2 // 20%

	tests := []struct {
		name   string
		amount int64
		want   int64
	}{
		{
			name:   "1000 AIZC",
			amount: 1000,
			want:   200,
		},
		{
			name:   "5000 AIZC",
			amount: 5000,
			want:   1000,
		},
		{
			name:   "100 AIZC",
			amount: 100,
			want:   20,
		},
		{
			name:   "0 AIZC",
			amount: 0,
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cfg.GetPlatformFee(tt.amount)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPaymentConfig_GetDeveloperFee(t *testing.T) {
	cfg := DefaultPaymentConfig()
	cfg.PlatformFeeRate = 0.2 // 20%

	tests := []struct {
		name   string
		amount int64
		want   int64
	}{
		{
			name:   "1000 AIZC",
			amount: 1000,
			want:   800, // 1000 - 200
		},
		{
			name:   "5000 AIZC",
			amount: 5000,
			want:   4000, // 5000 - 1000
		},
		{
			name:   "100 AIZC",
			amount: 100,
			want:   80, // 100 - 20
		},
		{
			name:   "0 AIZC",
			amount: 0,
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cfg.GetDeveloperFee(tt.amount)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPaymentConfig_IsWithinRefundWindow(t *testing.T) {
	cfg := DefaultPaymentConfig()
	cfg.RefundWindow = 24 * time.Hour

	now := time.Now()

	tests := []struct {
		name   string
		txTime time.Time
		want   bool
	}{
		{
			name:   "within window - 1 hour ago",
			txTime: now.Add(-1 * time.Hour),
			want:   true,
		},
		{
			name:   "within window - 23 hours ago",
			txTime: now.Add(-23 * time.Hour),
			want:   true,
		},
		{
			name:   "outside window - 25 hours ago",
			txTime: now.Add(-25 * time.Hour),
			want:   false,
		},
		{
			name:   "outside window - 48 hours ago",
			txTime: now.Add(-48 * time.Hour),
			want:   false,
		},
		{
			name:   "edge case - exactly 24 hours ago",
			txTime: now.Add(-24 * time.Hour).Add(1 * time.Second), // Slightly more than 24h to be within window
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cfg.IsWithinRefundWindow(tt.txTime)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAptosConfig_Validate_Defaults(t *testing.T) {
	cfg := AptosConfig{
		NodeURL:    "https://fullnode.mainnet.aptoslabs.com/v1",
		ChainID:    1,
		AIZCModule: "0x1::aptos_coin::AptosCoin",
		PrivateKey: "0xprivatekey",
		// MaxGasAmount and GasUnitPrice are 0
	}

	err := cfg.Validate()
	assert.NoError(t, err)

	// Check defaults were set
	assert.Equal(t, uint64(200000), cfg.MaxGasAmount)
	assert.Equal(t, uint64(100), cfg.GasUnitPrice)
	assert.Equal(t, 60*time.Second, cfg.TransactionTimeout)
}
