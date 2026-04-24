// Package sync provides memory synchronization types
package sync

import (
	"time"

	"gaas-platform/backend/internal/hub/types"
)

// PrivacyLevel 隐私级别
type PrivacyLevel string

const (
	PrivacyLevelRaw               PrivacyLevel = "raw"
	PrivacyLevelAnonymized        PrivacyLevel = "anonymized"
	PrivacyLevelDifferentialPrivacy PrivacyLevel = "differential_privacy"
)

// SyncMode 同步模式
type SyncMode string

const (
	SyncModeFull        SyncMode = "full"
	SyncModeIncremental SyncMode = "incremental"
)

// MemoryType 记忆类型扩展
type MemoryType string

const (
	MemoryTypeSession                MemoryType = "session"
	MemoryTypeContext                MemoryType = "context"
	MemoryTypePreference             MemoryType = "preference"
	MemoryTypeSkill                  MemoryType = "skill"
	MemoryTypeHistory                MemoryType = "history"
	MemoryTypeFederatedContribution  MemoryType = "federated_contribution"
	MemoryTypeTaskTrajectory         MemoryType = "task_trajectory"
	MemoryTypeSkillUsage             MemoryType = "skill_usage"
	MemoryTypeUserPreference         MemoryType = "user_preference"
	MemoryTypeBehaviorPattern        MemoryType = "behavior_pattern"
	MemoryTypeAdInteraction          MemoryType = "ad_interaction"
	MemoryTypeDemandSignal           MemoryType = "demand_signal"
)

// LocalMemory 本地记忆条目
type LocalMemory struct {
	ID          string                 `json:"id" binding:"required"`
	Type        MemoryType             `json:"type" binding:"required"`
	Content     string                 `json:"content" binding:"required"`
	Embedding   []float32              `json:"embedding,omitempty"`
	Metadata    map[string]interface{} `json:"metadata"`
	Timestamp   time.Time              `json:"timestamp" binding:"required"`
	SessionID   string                 `json:"session_id,omitempty"`
	Tags        []string               `json:"tags"`
	WorkbenchID string                 `json:"workbench_id,omitempty"`
	Source      string                 `json:"source" binding:"required"` // openclaw/aizc/workbench
}

// MemorySyncRequest 记忆同步请求
type MemorySyncRequest struct {
	UserID       string          `json:"user_id" binding:"required"`
	WorkbenchID  string          `json:"workbench_id,omitempty"`
	Source       string          `json:"source" binding:"required"` // openclaw/aizc/workbench
	Memories     []LocalMemory   `json:"memories" binding:"required,min=1"`
	PrivacyLevel PrivacyLevel    `json:"privacy_level" binding:"required"`
	SyncMode     SyncMode        `json:"sync_mode" binding:"required"`
	LastSyncAt   *time.Time      `json:"last_sync_at,omitempty"` // 增量同步时使用
}

// MemorySyncResponse 记忆同步响应
type MemorySyncResponse struct {
	SyncedCount   int              `json:"synced_count"`
	FailedCount   int              `json:"failed_count"`
	FailedIDs     []string         `json:"failed_ids,omitempty"`
	PrivacyReport *PrivacyReport   `json:"privacy_report,omitempty"`
	NextSyncToken string           `json:"next_sync_token,omitempty"`
	SyncDuration  int64            `json:"sync_duration_ms"`
}

// PrivacyReport 隐私处理报告
type PrivacyReport struct {
	OriginalCount    int     `json:"original_count"`
	AnonymizedCount  int     `json:"anonymized_count"`
	NoiseInjected    bool    `json:"noise_injected"`
	Epsilon          float64 `json:"epsilon,omitempty"`
	Delta            float64 `json:"delta,omitempty"`
	FieldsRemoved    []string `json:"fields_removed,omitempty"`
	TimeGranularity  string  `json:"time_granularity,omitempty"`
}

// MemoryQueryRequest 记忆查询请求（用于联邦学习/C2M广告）
type MemoryQueryRequest struct {
	UserID       string     `json:"user_id" binding:"required"`
	MemoryTypes  []MemoryType `json:"memory_types" binding:"required"`
	Query        string     `json:"query,omitempty"` // 语义查询
	Embedding    []float32  `json:"embedding,omitempty"`
	StartTime    *time.Time `json:"start_time,omitempty"`
	EndTime      *time.Time `json:"end_time,omitempty"`
	Limit        int        `json:"limit" binding:"max=10000"`
	Offset       int        `json:"offset"`
	Tags         []string   `json:"tags,omitempty"`
	MinConfidence float64   `json:"min_confidence,omitempty"`
}

// MemoryQueryResponse 记忆查询响应
type MemoryQueryResponse struct {
	Memories []MemoryResult `json:"memories"`
	Total    int            `json:"total"`
	HasMore  bool           `json:"has_more"`
}

// MemoryResult 记忆查询结果
type MemoryResult struct {
	Memory    types.Memory `json:"memory"`
	Score     float64      `json:"score,omitempty"`
	Distance  float64      `json:"distance,omitempty"`
}

// FederatedDataRequest 联邦学习数据请求
type FederatedDataRequest struct {
	TaskType      string     `json:"task_type" binding:"required"` // ad_ctr/c2m_matching/skill_recommendation
	UserID        string     `json:"user_id" binding:"required"`
	BatchSize     int        `json:"batch_size" binding:"min=1,max=1000"`
	RoundID       int        `json:"round_id"`
	PrivacyConfig *PrivacyConfig `json:"privacy_config,omitempty"`
}

// PrivacyConfig 隐私配置
type PrivacyConfig struct {
	Epsilon   float64 `json:"epsilon" binding:"min=0.01,max=10"`
	Delta     float64 `json:"delta" binding:"min=1e-10,max=1"`
	MaxGradientNorm float64 `json:"max_gradient_norm" binding:"min=0.1,max=100"`
}

// AdDemandExtractRequest 广告需求提取请求
type AdDemandExtractRequest struct {
	UserID           string   `json:"user_id" binding:"required"`
	MinConfidence    float64  `json:"min_confidence" binding:"min=0,max=1"`
	LookbackDays     int      `json:"lookback_days" binding:"min=1,max=365"`
	MaxDemands       int      `json:"max_demands" binding:"min=1,max=100"`
	Categories       []string `json:"categories,omitempty"`
}

// PotentialDemand 潜在需求
type PotentialDemand struct {
	UserID          string          `json:"user_id"`
	Category        string          `json:"category"`
	Description     string          `json:"description"`
	Confidence      float64         `json:"confidence"`
	Signals         []DemandSignal  `json:"signals"`
	SourceMemoryID  string          `json:"source_memory_id"`
	EstimatedValue  float64         `json:"estimated_value"`
	Urgency         float64         `json:"urgency"`
	CreatedAt       time.Time       `json:"created_at"`
}

// DemandSignal 需求信号
type DemandSignal struct {
	Type   string                 `json:"type"`
	Weight float64                `json:"weight"`
	Data   map[string]interface{} `json:"data"`
}

// SyncStats 同步统计
type SyncStats struct {
	TotalSynced      int64     `json:"total_synced"`
	TotalFailed      int64     `json:"total_failed"`
	LastSyncAt       time.Time `json:"last_sync_at"`
	AvgSyncDuration  int64     `json:"avg_sync_duration_ms"`
	BySource         map[string]int64 `json:"by_source"`
	ByType           map[string]int64 `json:"by_type"`
}
