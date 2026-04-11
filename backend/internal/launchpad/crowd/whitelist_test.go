package crowd

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupWhitelistTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&WhitelistEntry{}, &KYCRecord{}, &WhitelistBatch{})

	return db
}

// MockKYCContractClient 模拟KYC合约客户端
type MockKYCContractClient struct {
	validAddresses map[string]bool
	addressLevels  map[string]KYCLevel
}

func (m *MockKYCContractClient) IsKYCValid(ctx context.Context, address string) (bool, error) {
	return m.validAddresses[strings.ToLower(address)], nil
}

func (m *MockKYCContractClient) GetKYCLevel(ctx context.Context, address string) (KYCLevel, error) {
	return m.addressLevels[strings.ToLower(address)], nil
}

func (m *MockKYCContractClient) GetKYCInfo(ctx context.Context, address string) (*KYCInfo, error) {
	return &KYCInfo{
		Level:      m.addressLevels[strings.ToLower(address)],
		Status:     KYCStatusApproved,
		VerifiedAt: time.Now().Add(-30 * 24 * time.Hour),
		ExpiresAt:  time.Now().Add(335 * 24 * time.Hour),
	}, nil
}

func TestWhitelistService_AddToWhitelist(t *testing.T) {
	db := setupWhitelistTestDB()
	kycClient := &MockKYCContractClient{
		validAddresses: map[string]bool{
			"0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef": true,
		},
		addressLevels: map[string]KYCLevel{
			"0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef": KYCLevelAdvanced,
		},
	}
	service := NewWhitelistService(db, nil, kycClient)

	ctx := context.Background()

	tests := []struct {
		name    string
		req     *AddWhitelistRequest
		wantErr bool
		errType error
	}{
		{
			name: "成功添加到白名单",
			req: &AddWhitelistRequest{
				ProjectID:     "project-1",
				SaleID:        "sale-1",
				UserID:        "user-1",
				Address:       "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				MaxAllocation: 1000000,
				KYCLevel:      KYCLevelBasic,
			},
			wantErr: false,
		},
		{
			name: "无效地址",
			req: &AddWhitelistRequest{
				ProjectID: "project-1",
				SaleID:    "sale-1",
				UserID:    "user-1",
				Address:   "invalid_address",
			},
			wantErr: true,
			errType: ErrInvalidAddress,
		},
		{
			name: "重复添加",
			req: &AddWhitelistRequest{
				ProjectID: "project-1",
				SaleID:    "sale-1",
				UserID:    "user-1",
				Address:   "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			},
			wantErr: true,
			errType: ErrAlreadyWhitelisted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := service.AddToWhitelist(ctx, tt.req, "admin")
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errType != nil {
					assert.Equal(t, tt.errType, err)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, entry)
				assert.Equal(t, strings.ToLower(tt.req.Address), entry.Address)
				assert.Equal(t, tt.req.MaxAllocation, entry.MaxAllocation)
				assert.True(t, entry.IsActive)
			}
		})
	}
}

func TestWhitelistService_IsWhitelisted(t *testing.T) {
	db := setupWhitelistTestDB()
	service := NewWhitelistService(db, nil, nil)

	ctx := context.Background()

	// 添加测试数据
	entry := &WhitelistEntry{
		ProjectID: "project-1",
		SaleID:    "sale-1",
		UserID:    "user-1",
		Address:   "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		IsActive:  true,
	}
	db.Create(entry)

	tests := []struct {
		name     string
		address  string
		expected bool
	}{
		{
			name:     "在白名单中",
			address:  "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			expected: true,
		},
		{
			name:     "不在白名单中",
			address:  "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.IsWhitelisted(ctx, "project-1", "sale-1", tt.address)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestWhitelistService_isValidAddress(t *testing.T) {
	service := NewWhitelistService(nil, nil, nil)

	tests := []struct {
		name    string
		address string
		valid   bool
	}{
		{
			name:    "有效地址",
			address: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			valid:   true,
		},
		{
			name:    "缺少0x前缀",
			address: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			valid:   false,
		},
		{
			name:    "长度不正确",
			address: "0x1234567890abcdef",
			valid:   false,
		},
		{
			name:    "包含无效字符",
			address: "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdzz",
			valid:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.isValidAddress(tt.address)
			assert.Equal(t, tt.valid, result)
		})
	}
}

func BenchmarkWhitelistService_IsWhitelisted(b *testing.B) {
	db := setupWhitelistTestDB()
	service := NewWhitelistService(db, nil, nil)

	ctx := context.Background()

	// 添加测试数据
	for i := 0; i < 1000; i++ {
		entry := &WhitelistEntry{
			ProjectID: fmt.Sprintf("project-%d", i%10),
			SaleID:    fmt.Sprintf("sale-%d", i%5),
			UserID:    fmt.Sprintf("user-%d", i),
			Address:   fmt.Sprintf("0x%064d", i),
			IsActive:  true,
		}
		db.Create(entry)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.IsWhitelisted(ctx, "project-1", "sale-1", "0x0000000000000000000000000000000000000000000000000000000000000001")
	}
}
