package federated

import (
	"context"
	"errors"
	"testing"

	"gaas-platform/backend/internal/federated/tracker"
	"gaas-platform/backend/internal/miner/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockMinerService 模拟矿工服务
type MockMinerService struct {
	mock.Mock
}

func (m *MockMinerService) GetMiner(ctx context.Context, minerID string) (*types.Miner, error) {
	args := m.Called(ctx, minerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Miner), args.Error(1)
}

func (m *MockMinerService) GetActiveMiners(ctx context.Context) ([]*types.Miner, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*types.Miner), args.Error(1)
}

func (m *MockMinerService) GetMinerStats(ctx context.Context, minerID string) (*types.MinerStats, error) {
	args := m.Called(ctx, minerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.MinerStats), args.Error(1)
}

func (m *MockMinerService) UpdateMinerStatus(ctx context.Context, minerID string, status types.MinerStatus) error {
	args := m.Called(ctx, minerID, status)
	return args.Error(0)
}

func TestNewMinerIntegration(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)

	integration := NewMinerIntegration(clientManager, mockService, nil)

	assert.NotNil(t, integration)
	assert.NotNil(t, integration.clientManager)
	assert.NotNil(t, integration.minerClients)
	assert.Equal(t, clientManager, integration.clientManager)
	assert.Equal(t, mockService, integration.minerService)
}

func TestMinerIntegration_RegisterMinerClient(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()
	minerID := "miner-1"
	clientID := "client-1"

	// 设置模拟期望
	mockService.On("GetMiner", ctx, minerID).Return(&types.Miner{
		ID:     minerID,
		Status: types.StatusOnline,
	}, nil)

	err := integration.RegisterMinerClient(ctx, minerID, clientID)
	require.NoError(t, err)

	// 验证映射
	clients := integration.GetMinerClients(minerID)
	assert.Contains(t, clients, clientID)

	mockService.AssertExpectations(t)
}

func TestMinerIntegration_RegisterMinerClient_MinerNotFound(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()
	minerID := "non-existent-miner"
	clientID := "client-1"

	// 设置模拟期望 - 矿工不存在
	mockService.On("GetMiner", ctx, minerID).Return(nil, errors.New("miner not found"))

	err := integration.RegisterMinerClient(ctx, minerID, clientID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "miner not found")

	mockService.AssertExpectations(t)
}

func TestMinerIntegration_RegisterMinerClient_MinerOffline(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()
	minerID := "miner-offline"
	clientID := "client-1"

	// 设置模拟期望 - 矿工离线
	mockService.On("GetMiner", ctx, minerID).Return(&types.Miner{
		ID:     minerID,
		Status: types.StatusOffline,
	}, nil)

	err := integration.RegisterMinerClient(ctx, minerID, clientID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "miner is not active")

	mockService.AssertExpectations(t)
}

func TestMinerIntegration_UnregisterMinerClient(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	integration := NewMinerIntegration(clientManager, nil, nil)

	minerID := "miner-1"
	clientID1 := "client-1"
	clientID2 := "client-2"

	// 先注册
	integration.minerClients[minerID] = []string{clientID1, clientID2}

	err := integration.UnregisterMinerClient(minerID, clientID1)
	require.NoError(t, err)

	clients := integration.GetMinerClients(minerID)
	assert.Len(t, clients, 1)
	assert.NotContains(t, clients, clientID1)
	assert.Contains(t, clients, clientID2)
}

func TestMinerIntegration_GetAllMinerClients(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	integration := NewMinerIntegration(clientManager, nil, nil)

	// 设置数据
	integration.minerClients["miner-1"] = []string{"client-1", "client-2"}
	integration.minerClients["miner-2"] = []string{"client-3"}

	allClients := integration.GetAllMinerClients()

	assert.Len(t, allClients, 2)
	assert.Len(t, allClients["miner-1"], 2)
	assert.Len(t, allClients["miner-2"], 1)

	// 验证返回的是副本
	allClients["miner-1"] = append(allClients["miner-1"], "client-4")
	originalClients := integration.GetMinerClients("miner-1")
	assert.Len(t, originalClients, 2) // 原始数据不应被修改
}

func TestMinerIntegration_SyncMinerStatus(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()

	// 创建测试客户端
	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	client, _ := clientManager.RegisterClient(ctx, req)
	integration.minerClients["miner-1"] = []string{client.ID}

	// 设置模拟期望
	mockService.On("GetActiveMiners", ctx).Return([]*types.Miner{
		{ID: "miner-1", Status: types.StatusOnline},
	}, nil)

	err := integration.SyncMinerStatus(ctx)
	require.NoError(t, err)

	// 验证客户端状态
	updatedClient, _ := clientManager.GetClient(client.ID)
	assert.Equal(t, ClientStatusIdle, updatedClient.Status)

	mockService.AssertExpectations(t)
}

func TestMinerIntegration_SyncMinerStatus_MinerOffline(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()

	// 创建测试客户端
	req := &RegisterClientRequest{
		UserID:  "user-1",
		Address: "192.168.1.1:8080",
	}
	client, _ := clientManager.RegisterClient(ctx, req)
	integration.minerClients["miner-1"] = []string{client.ID}

	// 设置模拟期望 - 矿工离线
	mockService.On("GetActiveMiners", ctx).Return([]*types.Miner{
		{ID: "miner-1", Status: types.StatusOffline},
	}, nil)

	err := integration.SyncMinerStatus(ctx)
	require.NoError(t, err)

	// 验证客户端状态被更新为离线
	updatedClient, _ := clientManager.GetClient(client.ID)
	assert.Equal(t, ClientStatusOffline, updatedClient.Status)

	mockService.AssertExpectations(t)
}

func TestMinerIntegration_SelectMinersForTask(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()

	// 创建任务
	task := &FederatedTask{
		ID: "task-1",
		Requirements: TaskRequirements{
			MinCPUCores:    4,
			MinMemoryGB:    8,
			RequireGPU:     false,
			MinSuccessRate: 0.8,
		},
	}

	// 设置模拟期望
	mockService.On("GetActiveMiners", ctx).Return([]*types.Miner{
		{
			ID:          "miner-1",
			Status:      types.StatusOnline,
			SuccessRate: 0.9,
			Hardware: types.JSONB{
				"cpu_cores": float64(8),
				"memory":    float64(16384), // 16GB in MB
			},
		},
		{
			ID:          "miner-2",
			Status:      types.StatusOnline,
			SuccessRate: 0.7, // 不满足成功率要求
			Hardware: types.JSONB{
				"cpu_cores": float64(8),
				"memory":    float64(16384),
			},
		},
		{
			ID:          "miner-3",
			Status:      types.StatusOffline, // 不满足状态要求
			SuccessRate: 0.9,
			Hardware: types.JSONB{
				"cpu_cores": float64(8),
				"memory":    float64(16384),
			},
		},
	}, nil)

	selected, err := integration.selectMinersForTask(ctx, task)
	require.NoError(t, err)
	assert.Len(t, selected, 1)
	assert.Equal(t, "miner-1", selected[0].ID)

	mockService.AssertExpectations(t)
}

func TestMinerIntegration_CalculateMinerRewards(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	integration := NewMinerIntegration(clientManager, nil, nil)

	// 设置矿工客户端映射
	integration.minerClients["miner-1"] = []string{"client-1", "client-2"}
	integration.minerClients["miner-2"] = []string{"client-3"}

	// 贡献数据
	contributions := map[string]float64{
		"client-1": 0.5,
		"client-2": 0.3,
		"client-3": 0.8,
	}

	rewards, err := integration.CalculateMinerRewards(context.Background(), "task-1", contributions)
	require.NoError(t, err)

	// 验证奖励计算
	assert.InDelta(t, 90.0, rewards["miner-1"], 0.001) // 10 + (0.5+0.3)*100
	assert.InDelta(t, 90.0, rewards["miner-2"], 0.001) // 10 + 0.8*100
}

func TestParseHardwareInfo(t *testing.T) {
	// 完整硬件信息
	fullHardware := types.JSONB{
		"cpu":       "Intel i7",
		"cpu_cores": float64(8),
		"memory":    float64(16384), // 16GB in MB
		"gpu":       "NVIDIA RTX 3080",
		"gpu_count": float64(2),
	}

	info := parseHardwareInfo(fullHardware)
	assert.Equal(t, "Intel i7", info.CPU)
	assert.Equal(t, 8, info.CPUCores)
	assert.Equal(t, 16, info.MemoryGB)
	assert.Equal(t, "NVIDIA RTX 3080", info.GPU)
	assert.Equal(t, 2, info.GPUCount)

	// 部分硬件信息
	partialHardware := types.JSONB{
		"cpu_cores": float64(4),
		"memory":    float64(8192),
	}

	info = parseHardwareInfo(partialHardware)
	assert.Equal(t, 4, info.CPUCores)
	assert.Equal(t, 8, info.MemoryGB)
	assert.Empty(t, info.CPU)
	assert.Equal(t, 0, info.GPUCount)
}

func TestIsMinerSuitableForTask(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	integration := NewMinerIntegration(clientManager, nil, nil)

	task := &FederatedTask{
		Requirements: TaskRequirements{
			MinCPUCores:    4,
			MinMemoryGB:    8,
			RequireGPU:     true,
			MinSuccessRate: 0.8,
		},
	}

	// 满足所有要求的矿工
	suitableMiner := &types.Miner{
		ID:          "miner-1",
		Status:      types.StatusOnline,
		SuccessRate: 0.9,
		Hardware: types.JSONB{
			"cpu_cores": float64(8),
			"memory":    float64(16384),
			"gpu_count": float64(1),
		},
	}
	assert.True(t, integration.isMinerSuitableForTask(suitableMiner, task))

	// CPU不满足
	lowCPUMiner := &types.Miner{
		ID:          "miner-2",
		Status:      types.StatusOnline,
		SuccessRate: 0.9,
		Hardware: types.JSONB{
			"cpu_cores": float64(2),
			"memory":    float64(16384),
			"gpu_count": float64(1),
		},
	}
	assert.False(t, integration.isMinerSuitableForTask(lowCPUMiner, task))

	// 内存不满足
	lowMemoryMiner := &types.Miner{
		ID:          "miner-3",
		Status:      types.StatusOnline,
		SuccessRate: 0.9,
		Hardware: types.JSONB{
			"cpu_cores": float64(8),
			"memory":    float64(4096),
			"gpu_count": float64(1),
		},
	}
	assert.False(t, integration.isMinerSuitableForTask(lowMemoryMiner, task))

	// GPU不满足
	noGPUMiner := &types.Miner{
		ID:          "miner-4",
		Status:      types.StatusOnline,
		SuccessRate: 0.9,
		Hardware: types.JSONB{
			"cpu_cores": float64(8),
			"memory":    float64(16384),
			"gpu_count": float64(0),
		},
	}
	assert.False(t, integration.isMinerSuitableForTask(noGPUMiner, task))

	// 成功率不满足
	lowSuccessMiner := &types.Miner{
		ID:          "miner-5",
		Status:      types.StatusOnline,
		SuccessRate: 0.7,
		Hardware: types.JSONB{
			"cpu_cores": float64(8),
			"memory":    float64(16384),
			"gpu_count": float64(1),
		},
	}
	assert.False(t, integration.isMinerSuitableForTask(lowSuccessMiner, task))

	// 离线状态
	offlineMiner := &types.Miner{
		ID:          "miner-6",
		Status:      types.StatusOffline,
		SuccessRate: 0.9,
		Hardware: types.JSONB{
			"cpu_cores": float64(8),
			"memory":    float64(16384),
			"gpu_count": float64(1),
		},
	}
	assert.False(t, integration.isMinerSuitableForTask(offlineMiner, task))
}

func TestMinerIntegration_DistributeTaskToMiners(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()

	// 创建任务
	task := &FederatedTask{
		ID: "task-1",
		Requirements: TaskRequirements{
			MinCPUCores:    4,
			MinMemoryGB:    8,
			RequireGPU:     false,
			MinSuccessRate: 0.8,
		},
	}

	// 设置模拟期望
	mockService.On("GetActiveMiners", ctx).Return([]*types.Miner{
		{
			ID:          "miner-1",
			Status:      types.StatusOnline,
			SuccessRate: 0.9,
			Hardware: types.JSONB{
				"cpu_cores": float64(8),
				"memory":    float64(16384),
			},
		},
	}, nil)

	err := integration.DistributeTaskToMiners(ctx, task)
	require.NoError(t, err)

	mockService.AssertExpectations(t)
}

func TestMinerIntegration_DistributeTaskToMiners_NoSuitableMiners(t *testing.T) {
	privacyMgr := tracker.NewPrivacyManager(nil)
	clientManager := NewClientManager(nil, privacyMgr)
	mockService := new(MockMinerService)
	integration := NewMinerIntegration(clientManager, mockService, nil)

	ctx := context.Background()

	task := &FederatedTask{
		ID: "task-1",
		Requirements: TaskRequirements{
			MinCPUCores:    16, // 高要求
			MinMemoryGB:    64,
			RequireGPU:     true,
			MinSuccessRate: 0.95,
		},
	}

	// 设置模拟期望 - 没有满足要求的矿工
	mockService.On("GetActiveMiners", ctx).Return([]*types.Miner{}, nil)

	err := integration.DistributeTaskToMiners(ctx, task)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no suitable miners found")

	mockService.AssertExpectations(t)
}
