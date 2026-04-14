package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var testDBCounter int64

// MockVestingContractClient 模拟Vesting合约客户端
type MockVestingContractClient struct {
	mock.Mock
}

func (m *MockVestingContractClient) CreateVesting(ctx context.Context, req *CreateVestingRequest) (uint64, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(uint64), args.Error(1)
}

func (m *MockVestingContractClient) ReleaseTokens(ctx context.Context, scheduleID uint64, beneficiary string) (string, error) {
	args := m.Called(ctx, scheduleID, beneficiary)
	return args.String(0), args.Error(1)
}

func (m *MockVestingContractClient) RevokeVesting(ctx context.Context, scheduleID uint64, revoker string) error {
	args := m.Called(ctx, scheduleID, revoker)
	return args.Error(0)
}

func (m *MockVestingContractClient) GetReleasableAmount(ctx context.Context, scheduleID uint64) (int64, error) {
	args := m.Called(ctx, scheduleID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockVestingContractClient) GetVestingProgress(ctx context.Context, scheduleID uint64) (*VestingProgress, error) {
	args := m.Called(ctx, scheduleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*VestingProgress), args.Error(1)
}

func setupTestDB() *gorm.DB {
	testDBCounter++
	dbName := fmt.Sprintf("file:memdb%d?mode=memory&cache=shared", testDBCounter)
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// 自动迁移
	db.AutoMigrate(&VestingSchedule{}, &VestingRelease{})

	return db
}

func TestVestingService_CreateSchedule(t *testing.T) {
	db := setupTestDB()
	mockClient := new(MockVestingContractClient)
	service := NewVestingService(db, nil, mockClient)

	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name    string
		req     *CreateVestingRequest
		mock    func()
		wantErr bool
	}{
		{
			name: "成功创建线性释放计划",
			req: &CreateVestingRequest{
				ProjectID:       "project-1",
				UserID:          "user-1",
				Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
				TotalAmount:     1000000,
				StartTime:       now,
				CliffDuration:   86400,  // 1天
				VestingDuration: 2592000, // 30天
				VestingType:     VestingTypeLinear,
				Revocable:       false,
			},
			mock: func() {
				mockClient.On("CreateVesting", ctx, mock.Anything).Return(uint64(1), nil).Once()
			},
			wantErr: false,
		},
		{
			name: "成功创建阶梯释放计划",
			req: &CreateVestingRequest{
				ProjectID:       "project-1",
				UserID:          "user-1",
				Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
				TotalAmount:     1000000,
				StartTime:       now,
				CliffDuration:   86400,
				VestingDuration: 2592000,
				VestingType:     VestingTypeStep,
				StepCount:       4,
				Revocable:       true,
			},
			mock: func() {
				mockClient.On("CreateVesting", ctx, mock.Anything).Return(uint64(2), nil).Once()
			},
			wantErr: false,
		},
		{
			name: "无效金额",
			req: &CreateVestingRequest{
				ProjectID:       "project-1",
				UserID:          "user-1",
				Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
				TotalAmount:     0,
				StartTime:       now,
				VestingDuration: 2592000,
				VestingType:     VestingTypeLinear,
			},
			mock:    func() {},
			wantErr: true,
		},
		{
			name: "无效时间范围",
			req: &CreateVestingRequest{
				ProjectID:       "project-1",
				UserID:          "user-1",
				Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
				TotalAmount:     1000000,
				StartTime:       now,
				CliffDuration:   3000000, // 超过释放期
				VestingDuration: 2592000,
				VestingType:     VestingTypeLinear,
			},
			mock:    func() {},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			schedule, err := service.CreateSchedule(ctx, tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, schedule)
				assert.Equal(t, tt.req.ProjectID, schedule.ProjectID)
				assert.Equal(t, tt.req.TotalAmount, schedule.TotalAmount)
			}
		})
	}
}

func TestVestingService_CalculateClaimable(t *testing.T) {
	db := setupTestDB()
	service := NewVestingService(db, nil, nil)

	now := time.Now()

	tests := []struct {
		name           string
		schedule       *VestingSchedule
		expectedAmount int64
	}{
		{
			name: "锁定期内",
			schedule: &VestingSchedule{
				StartTime:       now.Add(24 * time.Hour),
				CliffDuration:   86400,
				VestingDuration: 2592000,
				TotalAmount:     1000000,
				ReleasedAmount:  0,
				VestingType:     VestingTypeLinear,
				Status:          VestingStatusActive,
			},
			expectedAmount: 0,
		},
		{
			name: "线性释放50%",
			schedule: &VestingSchedule{
				StartTime:       now.Add(-15 * 24 * time.Hour),
				CliffDuration:   0,
				VestingDuration: 2592000,
				TotalAmount:     1000000,
				ReleasedAmount:  0,
				VestingType:     VestingTypeLinear,
				Status:          VestingStatusActive,
			},
			expectedAmount: 500000,
		},
		{
			name: "已释放部分",
			schedule: &VestingSchedule{
				StartTime:       now.Add(-15 * 24 * time.Hour),
				CliffDuration:   0,
				VestingDuration: 2592000,
				TotalAmount:     1000000,
				ReleasedAmount:  300000,
				VestingType:     VestingTypeLinear,
				Status:          VestingStatusActive,
			},
			expectedAmount: 200000,
		},
		{
			name: "已撤销",
			schedule: &VestingSchedule{
				StartTime:       now.Add(-15 * 24 * time.Hour),
				TotalAmount:     1000000,
				ReleasedAmount:  0,
				VestingType:     VestingTypeLinear,
				Status:          VestingStatusRevoked,
			},
			expectedAmount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claimable := service.CalculateClaimable(tt.schedule)
			assert.Equal(t, tt.expectedAmount, claimable)
		})
	}
}

func TestVestingService_CalculateStepVesting(t *testing.T) {
	db := setupTestDB()
	service := NewVestingService(db, nil, nil)

	now := time.Now()

	tests := []struct {
		name           string
		elapsedDays    int
		stepCount      uint8
		expectedAmount int64
	}{
		{
			name:           "阶梯释放-第1个阶梯",
			elapsedDays:    8,
			stepCount:      4,
			expectedAmount: 250000, // 25%
		},
		{
			name:           "阶梯释放-第2个阶梯",
			elapsedDays:    15,
			stepCount:      4,
			expectedAmount: 500000, // 50%
		},
		{
			name:           "阶梯释放-完成",
			elapsedDays:    31,
			stepCount:      4,
			expectedAmount: 1000000, // 100%
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schedule := &VestingSchedule{
				StartTime:       now.Add(-time.Duration(tt.elapsedDays) * 24 * time.Hour),
				CliffDuration:   0,
				VestingDuration: 2592000, // 30天
				TotalAmount:     1000000,
				ReleasedAmount:  0,
				VestingType:     VestingTypeStep,
				StepCount:       tt.stepCount,
				Status:          VestingStatusActive,
			}

			claimable := service.CalculateClaimable(schedule)
			assert.Equal(t, tt.expectedAmount, claimable)
		})
	}
}

func TestVestingService_ReleaseTokens(t *testing.T) {
	db := setupTestDB()
	mockClient := new(MockVestingContractClient)
	service := NewVestingService(db, nil, mockClient)

	ctx := context.Background()
	now := time.Now()

	// 先创建一个释放计划
	schedule := &VestingSchedule{
		ID:              "vesting-1",
		ProjectID:       "project-1",
		UserID:          "user-1",
		Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
		TotalAmount:     1000000,
		ReleasedAmount:  0,
		StartTime:       now.Add(-15 * 24 * time.Hour),
		CliffDuration:   0,
		VestingDuration: 2592000,
		VestingType:     VestingTypeLinear,
		Status:          VestingStatusActive,
		ContractID:      1,
	}
	db.Create(schedule)

	t.Run("成功释放代币", func(t *testing.T) {
		mockClient.On("ReleaseTokens", ctx, uint64(1), schedule.Beneficiary).
			Return("0xtxhash123", nil).Once()

		release, err := service.ReleaseTokens(ctx, schedule.ID, schedule.Beneficiary)
		assert.NoError(t, err)
		assert.NotNil(t, release)
		assert.Equal(t, "0xtxhash123", release.TxHash)
		assert.Equal(t, int64(500000), release.Amount) // 50%
	})

	t.Run("未授权", func(t *testing.T) {
		_, err := service.ReleaseTokens(ctx, schedule.ID, "wrong_address")
		assert.Error(t, err)
		assert.Equal(t, ErrUnauthorized, err)
	})

	t.Run("无可释放代币", func(t *testing.T) {
		// 创建新计划，时间还未到
		newSchedule := &VestingSchedule{
			ID:              "vesting-2",
			ProjectID:       "project-1",
			UserID:          "user-1",
			Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			TotalAmount:     1000000,
			ReleasedAmount:  0,
			StartTime:       now.Add(24 * time.Hour), // 未来
			CliffDuration:   86400,
			VestingDuration: 2592000,
			VestingType:     VestingTypeLinear,
			Status:          VestingStatusActive,
		}
		db.Create(newSchedule)

		_, err := service.ReleaseTokens(ctx, newSchedule.ID, newSchedule.Beneficiary)
		assert.Error(t, err)
		assert.Equal(t, ErrNoTokensToRelease, err)
	})
}

func TestVestingService_RevokeSchedule(t *testing.T) {
	db := setupTestDB()
	mockClient := new(MockVestingContractClient)
	service := NewVestingService(db, nil, mockClient)

	ctx := context.Background()
	now := time.Now()

	// 创建可撤销的释放计划
	schedule := &VestingSchedule{
		ID:              "vesting-1",
		ProjectID:       "project-1",
		UserID:          "user-1",
		Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
		TotalAmount:     1000000,
		StartTime:       now,
		VestingDuration: 2592000,
		VestingType:     VestingTypeLinear,
		Revocable:       true,
		Status:          VestingStatusActive,
		ContractID:      1,
	}
	db.Create(schedule)

	t.Run("成功撤销", func(t *testing.T) {
		mockClient.On("RevokeVesting", ctx, uint64(1), "admin").Return(nil).Once()

		err := service.RevokeSchedule(ctx, schedule.ID, "admin")
		assert.NoError(t, err)

		// 验证状态
		var updated VestingSchedule
		db.First(&updated, "id = ?", schedule.ID)
		assert.Equal(t, VestingStatusRevoked, updated.Status)
		assert.NotNil(t, updated.RevokedAt)
	})

	t.Run("不可撤销", func(t *testing.T) {
		// 创建不可撤销的计划
		newSchedule := &VestingSchedule{
			ID:              "vesting-2",
			ProjectID:       "project-1",
			Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
			TotalAmount:     1000000,
			StartTime:       now,
			VestingDuration: 2592000,
			VestingType:     VestingTypeLinear,
			Revocable:       false,
			Status:          VestingStatusActive,
		}
		db.Create(newSchedule)

		err := service.RevokeSchedule(ctx, newSchedule.ID, "admin")
		assert.Error(t, err)
		assert.Equal(t, ErrNotRevocable, err)
	})
}

func TestVestingService_GetProgress(t *testing.T) {
	db := setupTestDB()
	service := NewVestingService(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 创建释放计划
	schedule := &VestingSchedule{
		ID:              "vesting-1",
		ProjectID:       "project-1",
		UserID:          "user-1",
		Beneficiary:     "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		TokenAddress:    "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
		TotalAmount:     1000000,
		ReleasedAmount:  300000,
		StartTime:       now.Add(-15 * 24 * time.Hour),
		CliffDuration:   0,
		VestingDuration: 2592000,
		VestingType:     VestingTypeLinear,
		Status:          VestingStatusActive,
	}
	db.Create(schedule)

	t.Run("获取进度", func(t *testing.T) {
		progress, err := service.GetProgress(ctx, schedule.ID)
		assert.NoError(t, err)
		assert.NotNil(t, progress)
		assert.Equal(t, schedule.ID, progress.ScheduleID)
		assert.Equal(t, int64(1000000), progress.TotalAmount)
		assert.Equal(t, int64(300000), progress.ReleasedAmount)
		assert.Equal(t, float64(30), progress.ProgressPercent) // 30%
		assert.Equal(t, VestingStatusActive, progress.Status)
	})
}

func BenchmarkVestingService_CalculateClaimable(b *testing.B) {
	db := setupTestDB()
	service := NewVestingService(db, nil, nil)

	now := time.Now()
	schedule := &VestingSchedule{
		StartTime:       now.Add(-15 * 24 * time.Hour),
		CliffDuration:   0,
		VestingDuration: 2592000,
		TotalAmount:     1000000,
		ReleasedAmount:  0,
		VestingType:     VestingTypeLinear,
		Status:          VestingStatusActive,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.CalculateClaimable(schedule)
	}
}
