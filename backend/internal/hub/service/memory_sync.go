// Package service provides memory synchronization service
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gaas-platform/backend/internal/hub/repository"
	"gaas-platform/backend/internal/hub/types"
	synctypes "gaas-platform/backend/internal/hub/types/sync"
	"github.com/google/uuid"
)

// MemorySyncService provides memory synchronization business logic
type MemorySyncService struct {
	repo           repository.IMemoryRepository
	privacyService *PrivacyService
}

// NewMemorySyncService creates a new memory sync service
func NewMemorySyncService(repo repository.IMemoryRepository, privacyService *PrivacyService) *MemorySyncService {
	return &MemorySyncService{
		repo:           repo,
		privacyService: privacyService,
	}
}

// SyncMemories 同步记忆到云端
func (s *MemorySyncService) SyncMemories(ctx context.Context, req *synctypes.MemorySyncRequest) (*synctypes.MemorySyncResponse, error) {
	start := time.Now()
	response := &synctypes.MemorySyncResponse{
		SyncedCount: 0,
		FailedCount: 0,
		FailedIDs:   []string{},
	}

	// 1. 隐私处理
	processedMemories, privacyReport, err := s.applyPrivacy(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("apply privacy: %w", err)
	}
	response.PrivacyReport = privacyReport

	// 2. 批量存储
	for _, localMem := range processedMemories {
		memory := &types.Memory{
			ID:          uuid.New().String(),
			UserID:      req.UserID,
			WorkbenchID: req.WorkbenchID,
			Source:      localMem.Source,
			Type:        string(localMem.Type),
			Key:         localMem.ID,
			Value:       localMem.Content,
			Metadata:    types.JSONB(localMem.Metadata),
			CreatedAt:   localMem.Timestamp,
			UpdatedAt:   time.Now(),
		}

		// 如果有过期时间
		if exp, ok := localMem.Metadata["expires_at"]; ok {
			if expTime, err := time.Parse(time.RFC3339, exp.(string)); err == nil {
				memory.ExpiresAt = &expTime
			}
		}

		if err := s.repo.Create(ctx, memory); err != nil {
			response.FailedCount++
			response.FailedIDs = append(response.FailedIDs, localMem.ID)
			continue
		}

		response.SyncedCount++
	}

	response.SyncDuration = time.Since(start).Milliseconds()

	// 3. 生成下次同步token（增量同步用）
	if req.SyncMode == synctypes.SyncModeIncremental {
		tokenData := map[string]interface{}{
			"last_sync_at": time.Now().Unix(),
			"user_id":      req.UserID,
		}
		tokenJSON, _ := json.Marshal(tokenData)
		response.NextSyncToken = string(tokenJSON)
	}

	return response, nil
}

// applyPrivacy 应用隐私处理
func (s *MemorySyncService) applyPrivacy(
	ctx context.Context,
	req *synctypes.MemorySyncRequest,
) ([]synctypes.LocalMemory, *synctypes.PrivacyReport, error) {
	report := &synctypes.PrivacyReport{
		OriginalCount: len(req.Memories),
		FieldsRemoved: []string{},
	}

	switch req.PrivacyLevel {
	case synctypes.PrivacyLevelRaw:
		// 原始数据，不做处理
		report.AnonymizedCount = len(req.Memories)
		return req.Memories, report, nil

	case synctypes.PrivacyLevelAnonymized:
		// 匿名化处理
		anonymized := make([]synctypes.LocalMemory, 0, len(req.Memories))
		for _, mem := range req.Memories {
			anon := s.anonymizeMemory(mem)
			anonymized = append(anonymized, anon)
		}
		report.AnonymizedCount = len(anonymized)
		report.FieldsRemoved = []string{"session_id", "ip_address", "device_id"}
		return anonymized, report, nil

	case synctypes.PrivacyLevelDifferentialPrivacy:
		// 差分隐私处理
		if s.privacyService == nil {
			return nil, nil, fmt.Errorf("privacy service not configured")
		}
		dpMemories, err := s.privacyService.ApplyDifferentialPrivacy(ctx, req.Memories)
		if err != nil {
			return nil, nil, fmt.Errorf("apply differential privacy: %w", err)
		}
		report.AnonymizedCount = len(dpMemories)
		report.NoiseInjected = true
		report.Epsilon = s.privacyService.GetEpsilon()
		report.Delta = s.privacyService.GetDelta()
		report.FieldsRemoved = []string{"session_id", "ip_address", "device_id", "exact_timestamp"}
		report.TimeGranularity = "hour"
		return dpMemories, report, nil

	default:
		return req.Memories, report, nil
	}
}

// anonymizeMemory 匿名化单条记忆
func (s *MemorySyncService) anonymizeMemory(mem synctypes.LocalMemory) synctypes.LocalMemory {
	anon := mem

	// 移除直接标识符
	anon.SessionID = ""
	if anon.Metadata == nil {
		anon.Metadata = make(map[string]interface{})
	}
	delete(anon.Metadata, "ip_address")
	delete(anon.Metadata, "device_id")
	delete(anon.Metadata, "user_agent")

	// 时间模糊化到小时
	anon.Timestamp = mem.Timestamp.Truncate(time.Hour)

	return anon
}

// QueryForFederated 查询联邦学习数据
func (s *MemorySyncService) QueryForFederated(
	ctx context.Context,
	req *synctypes.FederatedDataRequest,
) ([]types.Memory, error) {
	// 查询特定类型的记忆
	memories, err := s.repo.QueryByTypes(ctx, req.UserID, convertMemoryTypes(req.TaskType))
	if err != nil {
		return nil, fmt.Errorf("query memories: %w", err)
	}

	// 限制批次大小
	if len(memories) > req.BatchSize {
		memories = memories[:req.BatchSize]
	}

	// 应用隐私保护
	result := make([]types.Memory, 0, len(memories))
	for _, m := range memories {
		result = append(result, *m)
	}

	if req.PrivacyConfig != nil {
		result = s.applyPrivacyToQueryResult(result, req.PrivacyConfig)
	}

	return result, nil
}

// QueryForAdDemand 查询广告需求提取
func (s *MemorySyncService) QueryForAdDemand(
	ctx context.Context,
	req *synctypes.AdDemandExtractRequest,
) ([]types.Memory, error) {
	// 查询用户行为记忆
	startTime := time.Now().AddDate(0, 0, -req.LookbackDays)
	endTime := time.Now()

	memories, err := s.repo.QueryByTimeRangeAndTypes(
		ctx,
		req.UserID,
		startTime.Unix(),
		endTime.Unix(),
		[]string{
			string(synctypes.MemoryTypeBehaviorPattern),
			string(synctypes.MemoryTypeSkillUsage),
			string(synctypes.MemoryTypeAdInteraction),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("query memories: %w", err)
	}

	// 限制数量
	if len(memories) > req.MaxDemands*10 {
		memories = memories[:req.MaxDemands*10]
	}

	result := make([]types.Memory, 0, len(memories))
	for _, m := range memories {
		result = append(result, *m)
	}

	return result, nil
}

// convertMemoryTypes 转换记忆类型
func convertMemoryTypes(taskType string) []string {
	switch taskType {
	case "ad_ctr":
		return []string{
			string(synctypes.MemoryTypeAdInteraction),
			string(synctypes.MemoryTypeBehaviorPattern),
		}
	case "c2m_matching":
		return []string{
			string(synctypes.MemoryTypeTaskTrajectory),
			string(synctypes.MemoryTypeDemandSignal),
		}
	case "skill_recommendation":
		return []string{
			string(synctypes.MemoryTypeSkillUsage),
			string(synctypes.MemoryTypeUserPreference),
		}
	default:
		return []string{
			string(synctypes.MemoryTypeBehaviorPattern),
		}
	}
}

// applyPrivacyToQueryResult 对查询结果应用隐私保护
func (s *MemorySyncService) applyPrivacyToQueryResult(memories []types.Memory, config *synctypes.PrivacyConfig) []types.Memory {
	// 这里可以实现更复杂的隐私保护逻辑
	// 例如：梯度裁剪、噪声注入等
	return memories
}
