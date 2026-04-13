package federated

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"gaas-platform/backend/internal/miner/types"
)

// MinerIntegration 矿工集成管理器
type MinerIntegration struct {
	// 依赖
	clientManager *ClientManager
	logger        *slog.Logger

	// 矿工客户端映射
	minerClients map[string][]string // minerID -> clientIDs
	mu           sync.RWMutex

	// 矿工服务接口（通过接口解耦）
	minerService MinerService
}

// MinerService 矿工服务接口
type MinerService interface {
	GetMiner(ctx context.Context, minerID string) (*types.Miner, error)
	GetActiveMiners(ctx context.Context) ([]*types.Miner, error)
	GetMinerStats(ctx context.Context, minerID string) (*types.MinerStats, error)
	UpdateMinerStatus(ctx context.Context, minerID string, status types.MinerStatus) error
}

// MinerFederatedConfig 矿工联邦学习配置
type MinerFederatedConfig struct {
	Enabled           bool    `json:"enabled"`
	AutoJoin          bool    `json:"auto_join"`           // 自动加入联邦学习
	MaxTrainingTasks  int     `json:"max_training_tasks"`  // 最大并行训练任务
	MinReputation     float64 `json:"min_reputation"`      // 最小声誉分数
	RequireGPU        bool    `json:"require_gpu"`         // 是否需要GPU
	MinCPUCores       int     `json:"min_cpu_cores"`       // 最小CPU核心数
	MinMemoryGB       int     `json:"min_memory_gb"`       // 最小内存
	RewardMultiplier  float64 `json:"reward_multiplier"`   // 奖励倍数
}

// NewMinerIntegration 创建矿工集成管理器
func NewMinerIntegration(clientManager *ClientManager, minerService MinerService, logger *slog.Logger) *MinerIntegration {
	if logger == nil {
		logger = slog.Default()
	}

	return &MinerIntegration{
		clientManager: clientManager,
		minerService:  minerService,
		logger:        logger,
		minerClients:  make(map[string][]string),
	}
}

// RegisterMinerClient 注册矿工客户端
func (mi *MinerIntegration) RegisterMinerClient(ctx context.Context, minerID string, clientID string) error {
	mi.mu.Lock()
	defer mi.mu.Unlock()

	// 验证矿工是否存在
	if mi.minerService != nil {
		miner, err := mi.minerService.GetMiner(ctx, minerID)
		if err != nil {
			return fmt.Errorf("miner not found: %w", err)
		}
		if miner.Status != types.StatusOnline && miner.Status != types.StatusMining {
			return errors.New("miner is not active")
		}
	}

	// 添加到映射
	mi.minerClients[minerID] = append(mi.minerClients[minerID], clientID)
	mi.logger.Info("miner client registered", "miner_id", minerID, "client_id", clientID)

	return nil
}

// UnregisterMinerClient 注销矿工客户端
func (mi *MinerIntegration) UnregisterMinerClient(minerID string, clientID string) error {
	mi.mu.Lock()
	defer mi.mu.Unlock()

	clients := mi.minerClients[minerID]
	for i, id := range clients {
		if id == clientID {
			mi.minerClients[minerID] = append(clients[:i], clients[i+1:]...)
			break
		}
	}

	mi.logger.Info("miner client unregistered", "miner_id", minerID, "client_id", clientID)
	return nil
}

// GetMinerClients 获取矿工的所有客户端
func (mi *MinerIntegration) GetMinerClients(minerID string) []string {
	mi.mu.RLock()
	defer mi.mu.RUnlock()

	return mi.minerClients[minerID]
}

// GetAllMinerClients 获取所有矿工客户端
func (mi *MinerIntegration) GetAllMinerClients() map[string][]string {
	mi.mu.RLock()
	defer mi.mu.RUnlock()

	// 复制映射
	result := make(map[string][]string)
	for k, v := range mi.minerClients {
		result[k] = append([]string{}, v...)
	}

	return result
}

// SyncMinerStatus 同步矿工状态
func (mi *MinerIntegration) SyncMinerStatus(ctx context.Context) error {
	if mi.minerService == nil {
		return nil
	}

	miners, err := mi.minerService.GetActiveMiners(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active miners: %w", err)
	}

	mi.mu.Lock()
	defer mi.mu.Unlock()

	// 更新矿工客户端状态
	for _, miner := range miners {
		clientIDs := mi.minerClients[miner.ID]
		for _, clientID := range clientIDs {
			if client, err := mi.clientManager.GetClient(clientID); err == nil {
				// 根据矿工状态更新客户端状态
				switch miner.Status {
				case types.StatusOnline, types.StatusMining:
					if client.Status == ClientStatusOffline {
						mi.clientManager.UpdateClientStatus(clientID, ClientStatusIdle)
					}
				case types.StatusOffline, types.StatusSuspended:
					mi.clientManager.UpdateClientStatus(clientID, ClientStatusOffline)
				}
			}
		}
	}

	return nil
}

// DistributeTaskToMiners 分发训练任务到矿工
func (mi *MinerIntegration) DistributeTaskToMiners(ctx context.Context, task *FederatedTask) error {
	if mi.minerService == nil {
		return errors.New("miner service not available")
	}

	// 获取符合条件的矿工
	miners, err := mi.selectMinersForTask(ctx, task)
	if err != nil {
		return err
	}

	if len(miners) == 0 {
		return errors.New("no suitable miners found for task")
	}

	// 分发任务
	for _, miner := range miners {
		clientIDs := mi.minerClients[miner.ID]
		for _, clientID := range clientIDs {
			if err := mi.assignTaskToClient(ctx, clientID, task); err != nil {
				mi.logger.Warn("failed to assign task to client",
					"client_id", clientID,
					"task_id", task.ID,
					"error", err,
				)
			}
		}
	}

	mi.logger.Info("task distributed to miners",
		"task_id", task.ID,
		"miner_count", len(miners),
	)

	return nil
}

// CollectTrainingResults 收集矿工训练结果
func (mi *MinerIntegration) CollectTrainingResults(ctx context.Context, taskID string, round int) ([]*ModelUpdate, error) {
	mi.mu.RLock()
	defer mi.mu.RUnlock()

	var results []*ModelUpdate

	// 遍历所有矿工客户端
	for minerID, clientIDs := range mi.minerClients {
		for _, clientID := range clientIDs {
			// 获取客户端状态
			client, err := mi.clientManager.GetClient(clientID)
			if err != nil {
				continue
			}

			// 检查是否有该任务的更新
			if client.RoundNumber == round {
				// 这里简化处理，实际应该从存储中获取更新
				mi.logger.Debug("collecting result from miner client",
					"miner_id", minerID,
					"client_id", clientID,
					"task_id", taskID,
				)
			}
		}
	}

	return results, nil
}

// CalculateMinerRewards 计算矿工奖励
func (mi *MinerIntegration) CalculateMinerRewards(ctx context.Context, taskID string, contributions map[string]float64) (map[string]float64, error) {
	rewards := make(map[string]float64)

	mi.mu.RLock()
	defer mi.mu.RUnlock()

	// 按矿工聚合贡献
	minerContributions := make(map[string]float64)
	for clientID, contribution := range contributions {
		// 找到客户端所属的矿工
		for minerID, clientIDs := range mi.minerClients {
			for _, id := range clientIDs {
				if id == clientID {
					minerContributions[minerID] += contribution
					break
				}
			}
		}
	}

	// 计算奖励
	for minerID, contribution := range minerContributions {
		// 基础奖励 + 贡献奖励
		baseReward := 10.0 // 基础奖励
		contributionReward := contribution * 100 // 贡献系数

		rewards[minerID] = baseReward + contributionReward
	}

	return rewards, nil
}

// selectMinersForTask 选择适合任务的矿工
func (mi *MinerIntegration) selectMinersForTask(ctx context.Context, task *FederatedTask) ([]*types.Miner, error) {
	if mi.minerService == nil {
		return nil, errors.New("miner service not available")
	}

	allMiners, err := mi.minerService.GetActiveMiners(ctx)
	if err != nil {
		return nil, err
	}

	var selected []*types.Miner
	for _, miner := range allMiners {
		// 检查矿工是否满足任务要求
		if mi.isMinerSuitableForTask(miner, task) {
			selected = append(selected, miner)
		}
	}

	return selected, nil
}

// isMinerSuitableForTask 检查矿工是否适合任务
func (mi *MinerIntegration) isMinerSuitableForTask(miner *types.Miner, task *FederatedTask) bool {
	// 检查矿工状态
	if miner.Status != types.StatusOnline && miner.Status != types.StatusMining {
		return false
	}

	// 解析硬件信息
	hardware := parseHardwareInfo(miner.Hardware)

	// 检查硬件要求
	if task.Requirements.MinCPUCores > 0 && hardware.CPUCores < task.Requirements.MinCPUCores {
		return false
	}
	if task.Requirements.MinMemoryGB > 0 && hardware.MemoryGB < task.Requirements.MinMemoryGB {
		return false
	}
	if task.Requirements.RequireGPU && hardware.GPUCount == 0 {
		return false
	}

	// 检查成功率
	if miner.SuccessRate < task.Requirements.MinSuccessRate {
		return false
	}

	return true
}

// assignTaskToClient 分配任务给客户端
func (mi *MinerIntegration) assignTaskToClient(ctx context.Context, clientID string, task *FederatedTask) error {
	// 更新客户端状态
	if err := mi.clientManager.UpdateClientStatus(clientID, ClientStatusTraining); err != nil {
		return err
	}

	// 这里可以发送任务通知（通过WebSocket、消息队列等）
	mi.logger.Info("task assigned to client",
		"client_id", clientID,
		"task_id", task.ID,
		"round", task.RoundNumber,
	)

	return nil
}

// FederatedTask 联邦学习任务
type FederatedTask struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	RoundNumber     int                 `json:"round_number"`
	Status          string              `json:"status"`
	Requirements    TaskRequirements    `json:"requirements"`
	MinersAssigned  []string            `json:"miners_assigned"`
	CreatedAt       int64               `json:"created_at"`
}

// TaskRequirements 任务要求
type TaskRequirements struct {
	MinCPUCores    int     `json:"min_cpu_cores"`
	MinMemoryGB    int     `json:"min_memory_gb"`
	RequireGPU     bool    `json:"require_gpu"`
	MinSuccessRate float64 `json:"min_success_rate"`
	MaxLatency     int64   `json:"max_latency_ms"`
}

// parseHardwareInfo 解析硬件信息
func parseHardwareInfo(hardware types.JSONB) HardwareInfo {
	info := HardwareInfo{}

	if cpu, ok := hardware["cpu"].(string); ok {
		info.CPU = cpu
	}
	if cores, ok := hardware["cpu_cores"].(float64); ok {
		info.CPUCores = int(cores)
	}
	if memory, ok := hardware["memory"].(float64); ok {
		info.MemoryGB = int(memory / 1024) // MB to GB
	}
	if gpu, ok := hardware["gpu"].(string); ok {
		info.GPU = gpu
	}
	if gpuCount, ok := hardware["gpu_count"].(float64); ok {
		info.GPUCount = int(gpuCount)
	}

	return info
}

// MinerStats 矿工联邦学习统计
type MinerStats struct {
	MinerID           string  `json:"miner_id"`
	TotalTasks        int     `json:"total_tasks"`
	CompletedTasks    int     `json:"completed_tasks"`
	FailedTasks       int     `json:"failed_tasks"`
	TotalContributions float64 `json:"total_contributions"`
	TotalRewards      float64 `json:"total_rewards"`
	AverageAccuracy   float64 `json:"average_accuracy"`
	LastActiveTime    int64   `json:"last_active_time"`
}

// GetMinerFederatedStats 获取矿工联邦学习统计
func (mi *MinerIntegration) GetMinerFederatedStats(ctx context.Context, minerID string) (*MinerStats, error) {
	clientIDs := mi.GetMinerClients(minerID)
	if len(clientIDs) == 0 {
		return nil, errors.New("no clients found for miner")
	}

	stats := &MinerStats{
		MinerID: minerID,
	}

	// 统计客户端数据
	for _, clientID := range clientIDs {
		client, err := mi.clientManager.GetClient(clientID)
		if err != nil {
			continue
		}

		stats.TotalTasks++
		if client.Status == ClientStatusIdle {
			stats.CompletedTasks++
		}

		lastActive := client.LastHeartbeat.Unix()
		if lastActive > stats.LastActiveTime {
			stats.LastActiveTime = lastActive
		}
	}

	return stats, nil
}
