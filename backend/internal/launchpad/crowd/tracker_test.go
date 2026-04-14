package crowd

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var testDBCounter int64

func setupTrackerTestDB() *gorm.DB {
	testDBCounter++
	dbName := fmt.Sprintf("file:memdb%d?mode=memory&cache=shared", testDBCounter)
	db, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&Milestone{}, &CrowdProgress{}, &ProgressHistory{}, &FailureRecord{})

	return db
}

func TestTracker_CreateMilestone(t *testing.T) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()

	tests := []struct {
		name    string
		req     *CreateMilestoneRequest
		wantErr bool
	}{
		{
			name: "成功创建软顶里程碑",
			req: &CreateMilestoneRequest{
				ProjectID:   "project-1",
				SaleID:      "sale-1",
				Name:        "软顶目标",
				Description: "达到50%众筹目标",
				Type:        MilestoneTypeSoftCap,
				TargetValue: 500000,
				NotifyUsers: true,
			},
			wantErr: false,
		},
		{
			name: "成功创建百分比里程碑",
			req: &CreateMilestoneRequest{
				ProjectID:   "project-1",
				SaleID:      "sale-1",
				Name:        "25%完成",
				Description: "达到25%众筹目标",
				Type:        MilestoneTypePercentage,
				TargetValue: 25,
				NotifyUsers: true,
			},
			wantErr: false,
		},
		{
			name: "无效里程碑类型",
			req: &CreateMilestoneRequest{
				ProjectID:   "project-1",
				SaleID:      "sale-1",
				Name:        "无效",
				Type:        "invalid_type",
				TargetValue: 100,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			milestone, err := tracker.CreateMilestone(ctx, tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, milestone)
				assert.Equal(t, tt.req.Name, milestone.Name)
				assert.Equal(t, MilestoneStatusPending, milestone.Status)
			}
		})
	}
}

func TestTracker_UpdateProgress(t *testing.T) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 初始化众筹进度
	progress, err := tracker.InitializeProgress(ctx, "project-1", "sale-1", 1000000, now.Add(-1*time.Hour), now.Add(23*time.Hour))
	assert.NoError(t, err)
	assert.NotNil(t, progress)

	// 创建里程碑
	milestoneReq := &CreateMilestoneRequest{
		ProjectID:   "project-1",
		SaleID:      "sale-1",
		Name:        "50%里程碑",
		Type:        MilestoneTypeAmount,
		TargetValue: 500000,
		NotifyUsers: false,
	}
	_, err = tracker.CreateMilestone(ctx, milestoneReq)
	assert.NoError(t, err)

	tests := []struct {
		name            string
		update          *ProgressUpdate
		expectedRaised  int64
		expectedPercent float64
		milestoneStatus MilestoneStatus
	}{
		{
			name: "首次贡献",
			update: &ProgressUpdate{
				ProjectID: "project-1",
				SaleID:    "sale-1",
				Amount:    100000,
				Action:    "contribute",
				UserID:    "user-1",
			},
			expectedRaised:  100000,
			expectedPercent: 10,
		},
		{
			name: "达到里程碑",
			update: &ProgressUpdate{
				ProjectID: "project-1",
				SaleID:    "sale-1",
				Amount:    400000,
				Action:    "contribute",
				UserID:    "user-2",
			},
			expectedRaised:  500000,
			expectedPercent: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tracker.UpdateProgress(ctx, tt.update)
			assert.NoError(t, err)

			// 验证进度
			updated, err := tracker.GetProgress(ctx, "project-1", "sale-1")
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedRaised, updated.TotalRaised)
			assert.InDelta(t, tt.expectedPercent, updated.ProgressPercent, 0.1)

			// 等待里程碑检查完成
			time.Sleep(100 * time.Millisecond)
		})
	}
}

func TestTracker_GetProgressStats(t *testing.T) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 初始化众筹进度
	tracker.InitializeProgress(ctx, "project-1", "sale-1", 1000000, now.Add(-12*time.Hour), now.Add(12*time.Hour))

	// 创建里程碑
	tracker.CreateMilestone(ctx, &CreateMilestoneRequest{
		ProjectID:   "project-1",
		SaleID:      "sale-1",
		Name:        "软顶",
		Type:        MilestoneTypeAmount,
		TargetValue: 500000,
	})

	// 更新进度
	tracker.UpdateProgress(ctx, &ProgressUpdate{
		ProjectID: "project-1",
		SaleID:    "sale-1",
		Amount:    600000,
		Action:    "contribute",
		UserID:    "user-1",
	})

	stats, err := tracker.GetProgressStats(ctx, "project-1", "sale-1")
	assert.NoError(t, err)
	assert.NotNil(t, stats)
	assert.Equal(t, int64(600000), stats.TotalRaised)
	assert.Equal(t, int64(1000000), stats.TargetAmount)
	assert.Equal(t, float64(60), stats.ProgressPercent)
	assert.Equal(t, 1, stats.ParticipantCount)
	assert.NotEmpty(t, stats.Milestones)
}

func TestTracker_EndCrowdfunding(t *testing.T) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 初始化众筹进度
	tracker.InitializeProgress(ctx, "project-1", "sale-1", 1000000, now.Add(-24*time.Hour), now.Add(-1*time.Hour))

	tests := []struct {
		name           string
		success        bool
		expectedStatus CrowdSaleStatus
	}{
		{
			name:           "众筹成功",
			success:        true,
			expectedStatus: CrowdSaleStatusSuccess,
		},
		{
			name:           "众筹失败",
			success:        false,
			expectedStatus: CrowdSaleStatusFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tracker.EndCrowdfunding(ctx, "project-1", "sale-1", tt.success)
			assert.NoError(t, err)

			progress, _ := tracker.GetProgress(ctx, "project-1", "sale-1")
			assert.Equal(t, tt.expectedStatus, progress.Status)
		})
	}
}

func TestTracker_GetLeaderboard(t *testing.T) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 初始化众筹进度
	tracker.InitializeProgress(ctx, "project-1", "sale-1", 1000000, now.Add(-24*time.Hour), now.Add(24*time.Hour))

	// 添加多个贡献
	contributions := []*ProgressUpdate{
		{ProjectID: "project-1", SaleID: "sale-1", Amount: 500000, Action: "contribute", UserID: "user-1"},
		{ProjectID: "project-1", SaleID: "sale-1", Amount: 300000, Action: "contribute", UserID: "user-2"},
		{ProjectID: "project-1", SaleID: "sale-1", Amount: 150000, Action: "contribute", UserID: "user-3"},
		{ProjectID: "project-1", SaleID: "sale-1", Amount: 50000, Action: "contribute", UserID: "user-4"},
	}

	for _, c := range contributions {
		tracker.UpdateProgress(ctx, c)
	}

	leaderboard, err := tracker.GetLeaderboard(ctx, "project-1", "sale-1", 3)
	assert.NoError(t, err)
	assert.Len(t, leaderboard, 3)
	assert.Equal(t, "user-1", leaderboard[0].UserID)
	assert.Equal(t, int64(500000), leaderboard[0].Amount)
	assert.Equal(t, "user-2", leaderboard[1].UserID)
	assert.Equal(t, int64(300000), leaderboard[1].Amount)
}

func TestTracker_PredictEndTime(t *testing.T) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 初始化众筹进度 - 12小时筹集了60%
	tracker.InitializeProgress(ctx, "project-1", "sale-1", 1000000, now.Add(-12*time.Hour), now.Add(36*time.Hour))
	tracker.UpdateProgress(ctx, &ProgressUpdate{
		ProjectID: "project-1",
		SaleID:    "sale-1",
		Amount:    600000,
		Action:    "contribute",
		UserID:    "user-1",
	})

	prediction, err := tracker.PredictEndTime(ctx, "project-1", "sale-1")
	assert.NoError(t, err)
	assert.NotNil(t, prediction)
	assert.True(t, prediction.WillReachTarget)
	assert.True(t, prediction.PredictedTime.After(now))
	assert.True(t, prediction.Confidence > 0)
}

func TestTracker_RecordFailure(t *testing.T) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 初始化众筹进度
	tracker.InitializeProgress(ctx, "project-1", "sale-1", 1000000, now.Add(-24*time.Hour), now.Add(-1*time.Hour))

	record, err := tracker.RecordFailure(ctx, "project-1", "sale-1", "未达到软顶目标")
	assert.NoError(t, err)
	assert.NotNil(t, record)
	assert.Equal(t, "未达到软顶目标", record.Reason)
	assert.Equal(t, "pending", record.RefundStatus)

	// 验证众筹状态
	progress, _ := tracker.GetProgress(ctx, "project-1", "sale-1")
	assert.Equal(t, CrowdSaleStatusFailed, progress.Status)
}

func BenchmarkTracker_UpdateProgress(b *testing.B) {
	db := setupTrackerTestDB()
	tracker := NewTracker(db, nil, nil)

	ctx := context.Background()
	now := time.Now()

	// 初始化
	tracker.InitializeProgress(ctx, "project-1", "sale-1", 1000000000, now.Add(-1*time.Hour), now.Add(23*time.Hour))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		update := &ProgressUpdate{
			ProjectID: "project-1",
			SaleID:    "sale-1",
			Amount:    1000,
			Action:    "contribute",
			UserID:    fmt.Sprintf("user-%d", i),
		}
		tracker.UpdateProgress(ctx, update)
	}
}
