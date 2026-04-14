package federated

import (
	"context"
	"testing"
	"time"

	"gaas-platform/backend/internal/federated/service"
	"gaas-platform/backend/internal/federated/tracker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFederatedCoordinator(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	cfg := DefaultCoordinatorConfig("test-task")
	cfg.MinClients = 2
	cfg.TargetClients = 5

	coordinator := NewFederatedCoordinator(cfg, modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	assert.NotNil(t, coordinator)
	assert.Equal(t, "test-task", coordinator.TaskID)
	assert.Equal(t, 2, coordinator.MinClients)
	assert.Equal(t, 5, coordinator.TargetClients)
	assert.Equal(t, service.FedAvg, coordinator.AggregationAlg)
	assert.NotNil(t, coordinator.Clients)
	assert.NotNil(t, coordinator.updates)
}

func TestFederatedCoordinator_RegisterClient(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	coordinator := NewFederatedCoordinator(DefaultCoordinatorConfig("test-task"), modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	client := &FederatedClient{
		ID:      "client-1",
		UserID:  "user-1",
		MinerID: "miner-1",
		Address: "192.168.1.1:8080",
		Capabilities: ClientCapabilities{
			SupportsDP:        true,
			SupportsSecureAgg: true,
		},
	}

	err := coordinator.RegisterClient(client)
	require.NoError(t, err)
	assert.Equal(t, ClientStatusIdle, client.Status)
	assert.False(t, client.LastHeartbeat.IsZero())

	// 验证客户端已注册
	registeredClient, ok := coordinator.Clients["client-1"]
	assert.True(t, ok)
	assert.Equal(t, "user-1", registeredClient.UserID)

	// 重复注册同一客户端应更新
	err = coordinator.RegisterClient(client)
	require.NoError(t, err)
	assert.Len(t, coordinator.Clients, 1)
}

func TestFederatedCoordinator_UnregisterClient(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	coordinator := NewFederatedCoordinator(DefaultCoordinatorConfig("test-task"), modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	client := &FederatedClient{
		ID:      "client-1",
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}

	err := coordinator.RegisterClient(client)
	require.NoError(t, err)

	err = coordinator.UnregisterClient("client-1")
	require.NoError(t, err)

	_, ok := coordinator.Clients["client-1"]
	assert.False(t, ok)

	// 注销不存在的客户端应返回错误
	err = coordinator.UnregisterClient("non-existent")
	assert.Error(t, err)
}

func TestFederatedCoordinator_UpdateClientHeartbeat(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	coordinator := NewFederatedCoordinator(DefaultCoordinatorConfig("test-task"), modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	client := &FederatedClient{
		ID:      "client-1",
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}

	err := coordinator.RegisterClient(client)
	require.NoError(t, err)

	oldHeartbeat := client.LastHeartbeat
	time.Sleep(10 * time.Millisecond)

	err = coordinator.UpdateClientHeartbeat("client-1")
	require.NoError(t, err)

	assert.True(t, client.LastHeartbeat.After(oldHeartbeat))

	// 更新不存在的客户端应返回错误
	err = coordinator.UpdateClientHeartbeat("non-existent")
	assert.Error(t, err)
}

func TestFederatedCoordinator_GetActiveClients(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	coordinator := NewFederatedCoordinator(DefaultCoordinatorConfig("test-task"), modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	// 注册活跃客户端
	activeClient := &FederatedClient{
		ID:      "client-active",
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	coordinator.RegisterClient(activeClient)

	// 注册离线客户端（通过修改心跳时间）
	offlineClient := &FederatedClient{
		ID:            "client-offline",
		UserID:        "user-2",
		Address:       "192.168.1.2:8080",
		LastHeartbeat: time.Now().Add(-10 * time.Minute),
	}
	coordinator.Clients["client-offline"] = offlineClient

	activeClients := coordinator.GetActiveClients()
	assert.Len(t, activeClients, 1)
	assert.Equal(t, "client-active", activeClients[0].ID)
}

func TestFederatedCoordinator_StartRound(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	cfg := DefaultCoordinatorConfig("test-task")
	cfg.MinClients = 2

	coordinator := NewFederatedCoordinator(cfg, modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	// 活跃客户端不足时应返回错误
	_, err := coordinator.StartRound(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient active clients")

	// 注册足够的客户端
	for i := 0; i < 3; i++ {
		client := &FederatedClient{
			ID:      string(rune('a' + i)),
			UserID:  string(rune('a' + i)),
			Address: "192.168.1.1:8080",
		}
		coordinator.RegisterClient(client)
	}

	round, err := coordinator.StartRound(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, round)
	assert.Equal(t, RoundStatusActive, round.Status)
	assert.Equal(t, 1, round.RoundNumber)

	// 再次启动应返回错误（已有进行中的轮次）
	_, err = coordinator.StartRound(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already running")
}

func TestFederatedCoordinator_SubmitUpdate(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	cfg := DefaultCoordinatorConfig("test-task")
	cfg.MinClients = 1

	coordinator := NewFederatedCoordinator(cfg, modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	// 未启动轮次时提交应返回错误
	update := &ModelUpdate{
		ClientID:     "client-1",
		TaskID:       "test-task",
		RoundNumber:  1,
		Parameters:   []float64{0.1, 0.2, 0.3},
		SamplesCount: 100,
		Loss:         0.5,
		Accuracy:     0.85,
	}

	err := coordinator.SubmitUpdate(update)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no active training round")

	// 注册客户端并启动轮次
	client := &FederatedClient{
		ID:      "client-1",
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	coordinator.RegisterClient(client)
	coordinator.StartRound(context.Background())

	// 提交更新
	err = coordinator.SubmitUpdate(update)
	require.NoError(t, err)
	assert.Len(t, coordinator.updates, 1)
	assert.Equal(t, 1, coordinator.currentRound.ParticipatedClients)
}

func TestFederatedCoordinator_AggregateModels(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	cfg := DefaultCoordinatorConfig("test-task")
	cfg.MinClients = 2

	coordinator := NewFederatedCoordinator(cfg, modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	// 未启动轮次时聚合应返回错误
	_, err := coordinator.AggregateModels(context.Background())
	assert.Error(t, err)

	// 注册客户端并启动轮次
	for i := 0; i < 2; i++ {
		client := &FederatedClient{
			ID:      string(rune('a' + i)),
			UserID:  string(rune('a' + i)),
			Address: "192.168.1.1:8080",
		}
		coordinator.RegisterClient(client)
	}

	coordinator.StartRound(context.Background())

	// 提交更新
	for i := 0; i < 2; i++ {
		update := &ModelUpdate{
			ClientID:     string(rune('a' + i)),
			TaskID:       "test-task",
			RoundNumber:  1,
			Parameters:   []float64{0.1 * float64(i+1), 0.2 * float64(i+1), 0.3 * float64(i+1)},
			SamplesCount: 100,
			Loss:         0.5,
			Accuracy:     0.85,
		}
		coordinator.SubmitUpdate(update)
	}

	// 执行聚合
	model, err := coordinator.AggregateModels(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, model)
	assert.Equal(t, 2, model.Round)
	assert.Equal(t, "active", model.Status)
	assert.NotEmpty(t, model.Checksum)

	// 验证聚合后状态
	assert.Equal(t, RoundStatusCompleted, coordinator.currentRound.Status)
	assert.False(t, coordinator.isRunning)
}

func TestFederatedCoordinator_GetRoundStatus(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	cfg := DefaultCoordinatorConfig("test-task")
	cfg.MinClients = 1
	coordinator := NewFederatedCoordinator(cfg, modelStore, jobStore, gradientStore)
	defer coordinator.Stop()

	// 无活跃轮次时应返回错误
	_, _, err := coordinator.GetRoundStatus()
	assert.Error(t, err)

	// 启动轮次
	client := &FederatedClient{
		ID:      "client-1",
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	coordinator.RegisterClient(client)
	_, err = coordinator.StartRound(context.Background())
	require.NoError(t, err)

	round, updates, err := coordinator.GetRoundStatus()
	require.NoError(t, err)
	assert.NotNil(t, round)
	assert.NotNil(t, updates)
}

func TestCalculateUpdateChecksum(t *testing.T) {
	params1 := []float64{0.1, 0.2, 0.3}
	params2 := []float64{0.1, 0.2, 0.3}
	params3 := []float64{0.3, 0.2, 0.1}

	checksum1 := calculateUpdateChecksum(params1)
	checksum2 := calculateUpdateChecksum(params2)
	checksum3 := calculateUpdateChecksum(params3)

	assert.Equal(t, checksum1, checksum2)
	assert.NotEqual(t, checksum1, checksum3)
	assert.NotEmpty(t, checksum1)
}

func TestCalculateAverageLoss(t *testing.T) {
	updates := map[string]*ModelUpdate{
		"client-1": {Loss: 0.5},
		"client-2": {Loss: 0.3},
		"client-3": {Loss: 0.7},
	}

	avg := calculateAverageLoss(updates)
	assert.InDelta(t, 0.5, avg, 0.001)

	// 空映射
	emptyUpdates := map[string]*ModelUpdate{}
	avg = calculateAverageLoss(emptyUpdates)
	assert.Equal(t, 0.0, avg)
}

func TestCalculateAverageAccuracy(t *testing.T) {
	updates := map[string]*ModelUpdate{
		"client-1": {Accuracy: 0.9},
		"client-2": {Accuracy: 0.8},
		"client-3": {Accuracy: 0.85},
	}

	avg := calculateAverageAccuracy(updates)
	assert.InDelta(t, 0.85, avg, 0.001)

	// 空映射
	emptyUpdates := map[string]*ModelUpdate{}
	avg = calculateAverageAccuracy(emptyUpdates)
	assert.Equal(t, 0.0, avg)
}

func TestFederatedCoordinator_Stop(t *testing.T) {
	modelStore := service.NewMemoryModelStore()
	jobStore := service.NewMemoryJobStore()
	gradientStore := tracker.NewMemoryGradientStore()

	coordinator := NewFederatedCoordinator(DefaultCoordinatorConfig("test-task"), modelStore, jobStore, gradientStore)

	client := &FederatedClient{
		ID:      "client-1",
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	coordinator.RegisterClient(client)
	coordinator.StartRound(context.Background())

	coordinator.Stop()

	assert.False(t, coordinator.isRunning)
}
