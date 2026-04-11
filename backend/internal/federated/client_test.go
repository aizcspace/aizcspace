package federated

import (
	"context"
	"testing"
	"time"

	"gaas-platform/backend/internal/federated/tracker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClientManager(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	cfg := DefaultClientManagerConfig()

	manager := NewClientManager(cfg, privacyMgr)

	assert.NotNil(t, manager)
	assert.NotNil(t, manager.clients)
	assert.NotNil(t, manager.byUserID)
	assert.NotNil(t, manager.byMinerID)
	assert.Equal(t, 2*time.Minute, manager.heartbeatTimeout)
	assert.Equal(t, 5*time.Minute, manager.cleanupInterval)
}

func TestClientManager_RegisterClient(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID:         "user-1",
		MinerID:        "miner-1",
		Address:        "192.168.1.1:8080",
		InitialVersion: "v1.0.0",
		Capabilities: ClientCapabilities{
			SupportsDP:        true,
			SupportsSecureAgg: true,
		},
		HardwareInfo: HardwareInfo{
			CPU:      "Intel i7",
			CPUCores: 8,
			MemoryGB: 16,
		},
	}

	client, err := manager.RegisterClient(context.Background(), req)
	require.NoError(t, err)
	assert.NotEmpty(t, client.ID)
	assert.Equal(t, "user-1", client.UserID)
	assert.Equal(t, "miner-1", client.MinerID)
	assert.Equal(t, ClientStatusIdle, client.Status)
	assert.False(t, client.LastHeartbeat.IsZero())

	// 验证索引
	userClients := manager.GetClientsByUser("user-1")
	assert.Len(t, userClients, 1)

	minerClients := manager.GetClientsByMiner("miner-1")
	assert.Len(t, minerClients, 1)

	// 重复注册应返回现有客户端
	client2, err := manager.RegisterClient(context.Background(), req)
	require.NoError(t, err)
	assert.Len(t, manager.GetAllClients(), 1)
	assert.Equal(t, client.ID, client2.ID)
}

func TestClientManager_RegisterClient_InvalidInput(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID: "",
	}

	_, err := manager.RegisterClient(context.Background(), req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user_id is required")
}

func TestClientManager_UnregisterClient(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID:  "user-1",
		MinerID: "miner-1",
		Address: "192.168.1.1:8080",
	}

	client, _ := manager.RegisterClient(context.Background(), req)

	err := manager.UnregisterClient(context.Background(), client.ID)
	require.NoError(t, err)

	// 验证客户端已移除
	_, err = manager.GetClient(client.ID)
	assert.Error(t, err)

	// 验证索引已更新
	assert.Len(t, manager.GetClientsByUser("user-1"), 0)
	assert.Len(t, manager.GetClientsByMiner("miner-1"), 0)

	// 注销不存在的客户端应返回错误
	err = manager.UnregisterClient(context.Background(), "non-existent")
	assert.Error(t, err)
}

func TestClientManager_GetClient(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}

	client, _ := manager.RegisterClient(context.Background(), req)

	// 获取存在的客户端
	found, err := manager.GetClient(client.ID)
	require.NoError(t, err)
	assert.Equal(t, client.ID, found.ID)

	// 获取不存在的客户端
	_, err = manager.GetClient("non-existent")
	assert.Error(t, err)
}

func TestClientManager_UpdateHeartbeat(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}

	client, _ := manager.RegisterClient(context.Background(), req)
	oldHeartbeat := client.LastHeartbeat

	time.Sleep(10 * time.Millisecond)

	err := manager.UpdateHeartbeat(context.Background(), client.ID)
	require.NoError(t, err)

	assert.True(t, client.LastHeartbeat.After(oldHeartbeat))

	// 更新不存在的客户端
	err = manager.UpdateHeartbeat(context.Background(), "non-existent")
	assert.Error(t, err)
}

func TestClientManager_UpdateClientStatus(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}

	client, _ := manager.RegisterClient(context.Background(), req)
	assert.Equal(t, ClientStatusIdle, client.Status)

	err := manager.UpdateClientStatus(client.ID, ClientStatusTraining)
	require.NoError(t, err)
	assert.Equal(t, ClientStatusTraining, client.Status)

	// 更新不存在的客户端
	err = manager.UpdateClientStatus("non-existent", ClientStatusIdle)
	assert.Error(t, err)
}

func TestClientManager_UpdateClientVersion(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}

	client, _ := manager.RegisterClient(context.Background(), req)

	err := manager.UpdateClientVersion(client.ID, "v2.0.0", 5)
	require.NoError(t, err)

	assert.Equal(t, "v2.0.0", client.ModelVersion)
	assert.Equal(t, 5, client.RoundNumber)

	// 更新不存在的客户端
	err = manager.UpdateClientVersion("non-existent", "v2.0.0", 5)
	assert.Error(t, err)
}

func TestClientManager_BanClient(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}

	client, _ := manager.RegisterClient(context.Background(), req)

	err := manager.BanClient(context.Background(), client.ID, "fraudulent activity")
	require.NoError(t, err)

	assert.Equal(t, ClientStatusBanned, client.Status)

	// 封禁不存在的客户端
	err = manager.BanClient(context.Background(), "non-existent", "reason")
	assert.Error(t, err)
}

func TestClientManager_GetActiveClients(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	// 注册活跃客户端
	for i := 0; i < 3; i++ {
		req := &RegisterClientRequest{
			UserID:  string(rune('a' + i)),
			Address: "192.168.1.1:8080",
		}
		manager.RegisterClient(context.Background(), req)
	}

	// 注册离线客户端
	offlineReq := &RegisterClientRequest{
		UserID:  "offline-user",
		Address: "192.168.1.2:8080",
	}
	offlineClient, _ := manager.RegisterClient(context.Background(), offlineReq)
	offlineClient.LastHeartbeat = time.Now().Add(-10 * time.Minute)
	offlineClient.Status = ClientStatusOffline

	activeClients := manager.GetActiveClients()
	assert.Len(t, activeClients, 3)

	// 验证所有活跃客户端状态正确
	for _, client := range activeClients {
		assert.NotEqual(t, ClientStatusOffline, client.Status)
		assert.NotEqual(t, ClientStatusBanned, client.Status)
	}
}

func TestClientManager_GetClientStats(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)

	// 初始状态
	stats := manager.GetClientStats()
	assert.Equal(t, 0, stats.TotalClients)

	// 注册各种状态的客户端
	reqs := []*RegisterClientRequest{
		{UserID: "user-1", Address: "192.168.1.1:8080"},
		{UserID: "user-2", Address: "192.168.1.2:8080"},
		{UserID: "user-3", Address: "192.168.1.3:8080"},
	}

	for _, req := range reqs {
		manager.RegisterClient(context.Background(), req)
	}

	// 设置不同状态
	clients := manager.GetAllClients()
	manager.UpdateClientStatus(clients[0].ID, ClientStatusTraining)
	manager.UpdateClientStatus(clients[1].ID, ClientStatusOffline)

	stats = manager.GetClientStats()
	assert.Equal(t, 3, stats.TotalClients)
	assert.Equal(t, 1, stats.TrainingClients)
	assert.Equal(t, 1, stats.OfflineClients)
	assert.Equal(t, 1, stats.IdleClients)
}

func TestClientManager_CleanupOfflineClients(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	cfg := &ClientManagerConfig{
		HeartbeatTimeout: 1 * time.Second,
		CleanupInterval:  1 * time.Second,
	}
	manager := NewClientManager(cfg, privacyMgr)

	// 注册客户端
	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	client, _ := manager.RegisterClient(context.Background(), req)

	// 模拟长时间未心跳
	client.LastHeartbeat = time.Now().Add(-10 * time.Minute)

	// 执行清理
	manager.cleanupOfflineClients()

	// 验证客户端被标记为离线
	assert.Equal(t, ClientStatusOffline, client.Status)
}

func TestClientService_Join(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)
	service := NewClientService(manager)

	req := &JoinRequest{
		UserID:         "user-1",
		MinerID:        "miner-1",
		Address:        "192.168.1.1:8080",
		CurrentVersion: "v1.0.0",
		Capabilities: ClientCapabilities{
			SupportsDP: true,
		},
		HardwareInfo: HardwareInfo{
			CPU:      "Intel i7",
			CPUCores: 8,
			MemoryGB: 16,
		},
	}

	resp, err := service.Join(context.Background(), req)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.ClientID)
	assert.Equal(t, "v1.0.0", resp.ServerVersion)
	assert.NotZero(t, resp.Config.LearningRate)
	assert.NotZero(t, resp.Config.BatchSize)
}

func TestClientService_UpdateModel(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)
	service := NewClientService(manager)

	// 先注册客户端
	joinReq := &JoinRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	resp, _ := service.Join(context.Background(), joinReq)

	updateReq := &ModelUpdateRequest{
		TaskID:       "task-1",
		RoundNumber:  1,
		ModelVersion: "v1.0.0",
		Parameters:   []float64{0.1, 0.2, 0.3},
		SamplesCount: 100,
		Loss:         0.5,
		Accuracy:     0.85,
		TrainingTime: 1000,
	}

	err := service.UpdateModel(context.Background(), resp.ClientID, updateReq)
	require.NoError(t, err)

	// 验证客户端状态
	client, _ := manager.GetClient(resp.ClientID)
	assert.Equal(t, ClientStatusIdle, client.Status)
	assert.Equal(t, "v1.0.0", client.ModelVersion)
	assert.Equal(t, 1, client.RoundNumber)
}

func TestClientService_UpdateModel_InvalidClient(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)
	service := NewClientService(manager)

	updateReq := &ModelUpdateRequest{
		TaskID:       "task-1",
		RoundNumber:  1,
		ModelVersion: "v1.0.0",
		Parameters:   []float64{0.1, 0.2, 0.3},
		SamplesCount: 100,
	}

	err := service.UpdateModel(context.Background(), "non-existent", updateReq)
	assert.Error(t, err)
}

func TestClientService_GetTrainingStatus(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	manager := NewClientManager(nil, privacyMgr)
	service := NewClientService(manager)

	joinReq := &JoinRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	resp, _ := service.Join(context.Background(), joinReq)

	status, err := service.GetTrainingStatus(context.Background(), resp.ClientID)
	require.NoError(t, err)
	assert.Equal(t, resp.ClientID, status.ClientID)
	assert.Equal(t, string(ClientStatusIdle), status.Status)
}

func TestValidateModelUpdate(t *testing.T) {
	// 有效更新
	validUpdate := &ModelUpdateRequest{
		TaskID:       "task-1",
		RoundNumber:  1,
		Parameters:   []float64{0.1, 0.2, 0.3},
		SamplesCount: 100,
	}
	assert.NoError(t, validateModelUpdate(validUpdate))

	// 缺少TaskID
	invalidUpdate1 := &ModelUpdateRequest{
		RoundNumber:  1,
		Parameters:   []float64{0.1, 0.2, 0.3},
		SamplesCount: 100,
	}
	assert.Error(t, validateModelUpdate(invalidUpdate1))

	// 无效的RoundNumber
	invalidUpdate2 := &ModelUpdateRequest{
		TaskID:       "task-1",
		RoundNumber:  -1,
		Parameters:   []float64{0.1, 0.2, 0.3},
		SamplesCount: 100,
	}
	assert.Error(t, validateModelUpdate(invalidUpdate2))

	// 空的Parameters
	invalidUpdate3 := &ModelUpdateRequest{
		TaskID:       "task-1",
		RoundNumber:  1,
		Parameters:   []float64{},
		SamplesCount: 100,
	}
	assert.Error(t, validateModelUpdate(invalidUpdate3))

	// 无效的SamplesCount
	invalidUpdate4 := &ModelUpdateRequest{
		TaskID:       "task-1",
		RoundNumber:  1,
		Parameters:   []float64{0.1, 0.2, 0.3},
		SamplesCount: 0,
	}
	assert.Error(t, validateModelUpdate(invalidUpdate4))
}

func TestGenerateClientID(t *testing.T) {
	id1 := generateClientID("user-1")
	id2 := generateClientID("user-1")
	id3 := generateClientID("user-2")

	assert.NotEmpty(t, id1)
	assert.NotEqual(t, id1, id2) // 应该唯一
	assert.Contains(t, id1, "user-1")
	assert.Contains(t, id3, "user-2")
}
