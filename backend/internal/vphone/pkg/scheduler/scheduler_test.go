package scheduler

import (
	"context"
	"fmt"
	"testing"

	"gaas-platform/backend/internal/vphone/pkg/cluster"
	"gaas-platform/backend/internal/vphone/pkg/device"
	"gaas-platform/backend/internal/vphone/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestScheduler() (*Scheduler, *device.MemoryStore, *MemoryTaskStore, *cluster.MockBus) {
	deviceStore := device.NewMemoryStore()
	taskStore := NewMemoryTaskStore()
	bus := cluster.NewMockBus()

	scheduler := NewScheduler(deviceStore, taskStore, bus)
	return scheduler, deviceStore, taskStore, bus
}

func TestScheduler_SubmitTask(t *testing.T) {
	scheduler, deviceStore, taskStore, bus := setupTestScheduler()
	ctx := context.Background()

	// 创建测试设备
	testDevice := &models.Device{
		ID:     "dev_001",
		Status: models.DeviceStatusOnline,
	}
	deviceStore.Create(ctx, testDevice)

	// 创建任务
	task := &models.Task{
		ID:          "task_001",
		DeviceID:    "dev_001",
		WorkbenchID: models.WorkbenchTypeDev,
		UserID:      "user_001",
		Instruction: "打开设置",
		Status:      models.TaskStatusPending,
	}

	err := scheduler.SubmitTask(ctx, task)
	require.NoError(t, err)

	// 验证任务已保存
	savedTask, err := taskStore.GetByID(ctx, "task_001")
	require.NoError(t, err)
	assert.Equal(t, models.TaskStatusQueued, savedTask.Status)
	assert.NotNil(t, savedTask.QueuedAt)

	// 验证事件已发布
	assert.Len(t, bus.GetPublished(), 1)
	assert.Equal(t, models.EventTypeTaskQueued, bus.GetPublished()[0].Type)
}

func TestScheduler_GetQueueStatus(t *testing.T) {
	scheduler, deviceStore, _, _ := setupTestScheduler()
	ctx := context.Background()

	// 创建测试设备
	testDevice := &models.Device{
		ID:     "dev_002",
		Status: models.DeviceStatusOnline,
	}
	deviceStore.Create(ctx, testDevice)

	// 提交多个任务
	for i := 0; i < 3; i++ {
		task := &models.Task{
			ID:          fmt.Sprintf("task_%d", i),
			DeviceID:    "dev_002",
			WorkbenchID: models.WorkbenchTypeDev,
			UserID:      "user_001",
			Instruction: "测试任务",
			Status:      models.TaskStatusPending,
		}
		scheduler.SubmitTask(ctx, task)
	}

	// 获取队列状态
	status, err := scheduler.GetQueueStatus(ctx, "dev_002", models.WorkbenchTypeDev)
	require.NoError(t, err)

	assert.Equal(t, 3, status.Pending)
}

func TestScheduler_MultiWorkbenchQueue(t *testing.T) {
	scheduler, deviceStore, _, _ := setupTestScheduler()
	ctx := context.Background()

	// 创建测试设备
	testDevice := &models.Device{
		ID:     "dev_004",
		Status: models.DeviceStatusOnline,
	}
	deviceStore.Create(ctx, testDevice)

	// 为不同工作台提交任务
	workbenches := []models.WorkbenchType{
		models.WorkbenchTypeDev,
		models.WorkbenchTypeVideo,
		models.WorkbenchTypeQuant,
	}

	for i, wb := range workbenches {
		task := &models.Task{
			ID:          fmt.Sprintf("task_%s", wb),
			DeviceID:    "dev_004",
			WorkbenchID: wb,
			UserID:      "user_001",
			Instruction: "测试任务",
			Status:      models.TaskStatusPending,
			Priority:    i,
		}
		scheduler.SubmitTask(ctx, task)
	}

	// 验证每个工作台的队列
	for _, wb := range workbenches {
		status, err := scheduler.GetQueueStatus(ctx, "dev_004", wb)
		require.NoError(t, err)
		assert.Equal(t, 1, status.Pending, "Workbench %s should have 1 pending task", wb)
	}
}
