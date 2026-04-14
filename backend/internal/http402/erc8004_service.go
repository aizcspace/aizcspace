// backend/internal/http402/erc8004_service.go
package http402

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

// ERC8004Service ERC-8004 Agent 身份服务
type ERC8004Service struct {
	aptos   AptosClient
	redis   *redis.Client
	cacheTTL time.Duration
}

// AgentIdentity Agent 身份信息
type AgentIdentity struct {
	AgentID          uint64   `json:"agent_id"`
	Owner            string   `json:"owner"`
	AgentHash        string   `json:"agent_hash"`
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	Endpoint         string   `json:"endpoint"`
	Capabilities     []string `json:"capabilities"`
	ReputationScore  uint64   `json:"reputation_score"`
	TrustScore       uint64   `json:"trust_score"`
	TransactionCount uint64   `json:"transaction_count"`
	CreatedAt        int64    `json:"created_at"`
	UpdatedAt        int64    `json:"updated_at"`
	IsActive         bool     `json:"is_active"`
}

// ReputationFeedback 声誉反馈
type ReputationFeedback struct {
	FeedbackID uint64    `json:"feedback_id"`
	FromAgent  uint64    `json:"from_agent"`
	ToAgent    uint64    `json:"to_agent"`
	Score      uint8     `json:"score"`
	Comment    string    `json:"comment"`
	TaskID     string    `json:"task_id"`
	CreatedAt  int64     `json:"created_at"`
}

// ValidationProof 验证证明
type ValidationProof struct {
	ProofID    uint64 `json:"proof_id"`
	AgentID    uint64 `json:"agent_id"`
	Validator  string `json:"validator"`
	ProofType  string `json:"proof_type"`
	ProofData  string `json:"proof_data"`
	VerifiedAt int64  `json:"verified_at"`
	ExpiresAt  int64  `json:"expires_at"`
	IsRevoked  bool   `json:"is_revoked"`
}

// TEEAttestation TEE 证明
type TEEAttestation struct {
	AgentID     uint64 `json:"agent_id"`
	TEEType     string `json:"tee_type"`
	Measurement string `json:"measurement"`
	Quote       string `json:"quote"`
	VerifiedAt  int64  `json:"verified_at"`
	ExpiresAt   int64  `json:"expires_at"`
}

// NewERC8004Service 创建 ERC-8004 服务
func NewERC8004Service(aptosClient AptosClient, redisClient *redis.Client) *ERC8004Service {
	return &ERC8004Service{
		aptos:    aptosClient,
		redis:    redisClient,
		cacheTTL: 30 * time.Minute,
	}
}

// RegisterAgent 注册 Agent
func (s *ERC8004Service) RegisterAgent(
	ctx context.Context,
	owner string,
	agentHash string,
	name string,
	description string,
	endpoint string,
	capabilities []string,
) (uint64, error) {
	agentID, err := s.nextID(ctx, "erc8004:agent:counter")
	if err != nil {
		return 0, fmt.Errorf("failed to generate agent id: %w", err)
	}

	now := time.Now().Unix()
	agent := &AgentIdentity{
		AgentID:          agentID,
		Owner:            owner,
		AgentHash:        agentHash,
		Name:             name,
		Description:      description,
		Endpoint:         endpoint,
		Capabilities:     capabilities,
		ReputationScore:  5000,
		TrustScore:         5000,
		TransactionCount:   0,
		CreatedAt:          now,
		UpdatedAt:          now,
		IsActive:           true,
	}

	data, err := json.Marshal(agent)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal agent: %w", err)
	}

	agentKey := fmt.Sprintf("erc8004:agent:%d", agentID)
	ownerKey := fmt.Sprintf("erc8004:agent:owner:%s", owner)

	if err := s.redis.Set(ctx, agentKey, data, 0).Err(); err != nil {
		return 0, fmt.Errorf("failed to store agent: %w", err)
	}
	if err := s.redis.Set(ctx, ownerKey, agentID, 0).Err(); err != nil {
		return 0, fmt.Errorf("failed to store owner mapping: %w", err)
	}
	if err := s.redis.SAdd(ctx, "erc8004:agents:active", agentID).Err(); err != nil {
		return 0, fmt.Errorf("failed to add to active set: %w", err)
	}

	// 清除缓存
	s.clearAgentCache(ctx, 0)

	return agentID, nil
}

// GetAgent 获取 Agent 信息
func (s *ERC8004Service) GetAgent(ctx context.Context, agentID uint64) (*AgentIdentity, error) {
	// 检查缓存
	cacheKey := fmt.Sprintf("erc8004:agent:%d", agentID)
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var agent AgentIdentity
		if err := json.Unmarshal([]byte(cached), &agent); err == nil {
			return &agent, nil
		}
	}

	// 链上查询
	agent, err := s.queryAgentFromChain(ctx, agentID)
	if err != nil {
		return nil, err
	}

	// 缓存结果
	if data, err := json.Marshal(agent); err == nil {
		s.redis.Set(ctx, cacheKey, data, s.cacheTTL)
	}

	return agent, nil
}

// GetAgentByOwner 通过 Owner 地址获取 Agent
func (s *ERC8004Service) GetAgentByOwner(ctx context.Context, owner string) (*AgentIdentity, error) {
	// 先查询 owner -> agent_id 映射
	agentID, err := s.queryAgentIDByOwner(ctx, owner)
	if err != nil {
		return nil, err
	}

	return s.GetAgent(ctx, agentID)
}

// UpdateAgent 更新 Agent 信息
func (s *ERC8004Service) UpdateAgent(
	ctx context.Context,
	owner string,
	agentID uint64,
	name string,
	description string,
	endpoint string,
	capabilities []string,
) error {
	agent, err := s.GetAgent(ctx, agentID)
	if err != nil {
		return err
	}
	if agent == nil {
		return fmt.Errorf("agent not found")
	}

	if name != "" {
		agent.Name = name
	}
	if description != "" {
		agent.Description = description
	}
	if endpoint != "" {
		agent.Endpoint = endpoint
	}
	if len(capabilities) > 0 {
		agent.Capabilities = capabilities
	}
	agent.UpdatedAt = time.Now().Unix()

	data, err := json.Marshal(agent)
	if err != nil {
		return fmt.Errorf("failed to marshal agent: %w", err)
	}

	agentKey := fmt.Sprintf("erc8004:agent:%d", agentID)
	if err := s.redis.Set(ctx, agentKey, data, 0).Err(); err != nil {
		return fmt.Errorf("failed to update agent: %w", err)
	}

	// 清除缓存
	s.clearAgentCache(ctx, agentID)

	return nil
}

// DeactivateAgent 停用 Agent
func (s *ERC8004Service) DeactivateAgent(ctx context.Context, owner string, agentID uint64) error {
	agent, err := s.GetAgent(ctx, agentID)
	if err != nil {
		return err
	}
	if agent == nil {
		return fmt.Errorf("agent not found")
	}

	agent.IsActive = false
	agent.UpdatedAt = time.Now().Unix()

	data, err := json.Marshal(agent)
	if err != nil {
		return fmt.Errorf("failed to marshal agent: %w", err)
	}

	agentKey := fmt.Sprintf("erc8004:agent:%d", agentID)
	if err := s.redis.Set(ctx, agentKey, data, 0).Err(); err != nil {
		return fmt.Errorf("failed to deactivate agent: %w", err)
	}
	if err := s.redis.SRem(ctx, "erc8004:agents:active", agentID).Err(); err != nil {
		return fmt.Errorf("failed to remove from active set: %w", err)
	}

	// 清除缓存
	s.clearAgentCache(ctx, agentID)

	return nil
}

// SubmitFeedback 提交声誉反馈
func (s *ERC8004Service) SubmitFeedback(
	ctx context.Context,
	fromOwner string,
	toAgentID uint64,
	score uint8,
	comment string,
	taskID string,
) (uint64, error) {
	if score > 100 {
		return 0, fmt.Errorf("score must be between 0 and 100")
	}

	feedbackID, err := s.nextID(ctx, "erc8004:feedback:counter")
	if err != nil {
		return 0, fmt.Errorf("failed to generate feedback id: %w", err)
	}

	fromAgentID := uint64(0)
	if fromOwner != "" {
		if agent, err := s.GetAgentByOwner(ctx, fromOwner); err == nil && agent != nil {
			fromAgentID = agent.AgentID
		}
	}

	feedback := &ReputationFeedback{
		FeedbackID: feedbackID,
		FromAgent:  fromAgentID,
		ToAgent:    toAgentID,
		Score:      score,
		Comment:    comment,
		TaskID:     taskID,
		CreatedAt:  time.Now().Unix(),
	}

	data, err := json.Marshal(feedback)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal feedback: %w", err)
	}

	key := fmt.Sprintf("erc8004:feedback:agent:%d", toAgentID)
	if err := s.redis.LPush(ctx, key, data).Err(); err != nil {
		return 0, fmt.Errorf("failed to store feedback: %w", err)
	}

	// 更新 Agent 声誉分数（简单加权平均）
	agent, err := s.GetAgent(ctx, toAgentID)
	if err == nil && agent != nil {
		agent.TransactionCount++
		// 新声誉分 = 旧分 * 0.9 + 新评分 * 0.1 * 100
		newScore := uint64(float64(agent.ReputationScore)*0.9 + float64(score)*10.0)
		if newScore > 10000 {
			newScore = 10000
		}
		agent.ReputationScore = newScore
		agent.UpdatedAt = time.Now().Unix()
		if d, err := json.Marshal(agent); err == nil {
			s.redis.Set(ctx, fmt.Sprintf("erc8004:agent:%d", toAgentID), d, 0)
		}
	}

	// 清除目标 Agent 缓存
	s.clearAgentCache(ctx, toAgentID)

	return feedbackID, nil
}

// GetAgentFeedback 获取 Agent 的反馈列表
func (s *ERC8004Service) GetAgentFeedback(
	ctx context.Context,
	agentID uint64,
	limit int,
	offset int,
) ([]*ReputationFeedback, error) {
	key := fmt.Sprintf("erc8004:feedback:agent:%d", agentID)
	items, err := s.redis.LRange(ctx, key, int64(offset), int64(offset+limit-1)).Result()
	if err != nil {
		return nil, err
	}

	feedbacks := make([]*ReputationFeedback, 0, len(items))
	for _, item := range items {
		var fb ReputationFeedback
		if err := json.Unmarshal([]byte(item), &fb); err == nil {
			feedbacks = append(feedbacks, &fb)
		}
	}

	return feedbacks, nil
}

// AddValidationProof 添加验证证明
func (s *ERC8004Service) AddValidationProof(
	ctx context.Context,
	validator string,
	agentID uint64,
	proofType string,
	proofData string,
	expiresInDays uint64,
) (uint64, error) {
	proofTypeID := s.proofTypeToID(proofType)

	proofID, err := s.nextID(ctx, "erc8004:validation:counter")
	if err != nil {
		return 0, fmt.Errorf("failed to generate proof id: %w", err)
	}

	now := time.Now().Unix()
	proof := &ValidationProof{
		ProofID:   proofID,
		AgentID:   agentID,
		Validator: validator,
		ProofType: proofType,
		ProofData: proofData,
		VerifiedAt: now,
		ExpiresAt:  now + int64(expiresInDays*24*60*60),
		IsRevoked:  false,
	}

	data, err := json.Marshal(proof)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal proof: %w", err)
	}

	key := fmt.Sprintf("erc8004:validation:agent:%d", agentID)
	if err := s.redis.LPush(ctx, key, data).Err(); err != nil {
		return 0, fmt.Errorf("failed to store validation proof: %w", err)
	}

	// 更新 Agent 验证数量（简单激励）
	agent, err := s.GetAgent(ctx, agentID)
	if err == nil && agent != nil {
		agent.UpdatedAt = now
		if d, err := json.Marshal(agent); err == nil {
			s.redis.Set(ctx, fmt.Sprintf("erc8004:agent:%d", agentID), d, 0)
		}
	}

	// 清除缓存
	s.clearAgentCache(ctx, agentID)

	_ = proofTypeID
	return proofID, nil
}

// AddTEEAttestation 添加 TEE 证明
func (s *ERC8004Service) AddTEEAttestation(
	ctx context.Context,
	validator string,
	agentID uint64,
	teeType string,
	measurement string,
	quote string,
	expiresInDays uint64,
) error {
	now := time.Now().Unix()
	attestation := &TEEAttestation{
		AgentID:     agentID,
		TEEType:     teeType,
		Measurement: measurement,
		Quote:       quote,
		VerifiedAt:  now,
		ExpiresAt:   now + int64(expiresInDays*24*60*60),
	}

	data, err := json.Marshal(attestation)
	if err != nil {
		return fmt.Errorf("failed to marshal tee attestation: %w", err)
	}

	key := fmt.Sprintf("erc8004:tee:agent:%d", agentID)
	if err := s.redis.Set(ctx, key, data, 0).Err(); err != nil {
		return fmt.Errorf("failed to store tee attestation: %w", err)
	}

	// 清除缓存
	s.clearAgentCache(ctx, agentID)

	return nil
}

// GetAgentValidations 获取 Agent 的验证证明
func (s *ERC8004Service) GetAgentValidations(
	ctx context.Context,
	agentID uint64,
) ([]*ValidationProof, error) {
	key := fmt.Sprintf("erc8004:validation:agent:%d", agentID)
	items, err := s.redis.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	proofs := make([]*ValidationProof, 0, len(items))
	for _, item := range items {
		var proof ValidationProof
		if err := json.Unmarshal([]byte(item), &proof); err == nil {
			proofs = append(proofs, &proof)
		}
	}

	return proofs, nil
}

// GetTEEAttestation 获取 TEE 证明
func (s *ERC8004Service) GetTEEAttestation(
	ctx context.Context,
	agentID uint64,
) (*TEEAttestation, error) {
	key := fmt.Sprintf("erc8004:tee:agent:%d", agentID)
	data, err := s.redis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("tee attestation not found")
		}
		return nil, err
	}

	var attestation TEEAttestation
	if err := json.Unmarshal([]byte(data), &attestation); err != nil {
		return nil, err
	}

	return &attestation, nil
}

// GetTrustScore 获取信任分数
func (s *ERC8004Service) GetTrustScore(ctx context.Context, agentID uint64) (uint64, error) {
	// 检查缓存
	cacheKey := fmt.Sprintf("erc8004:trust:%d", agentID)
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if score, err := strconv.ParseUint(cached, 10, 64); err == nil {
			return score, nil
		}
	}

	// 链上查询
	score, err := s.queryTrustScoreFromChain(ctx, agentID)
	if err != nil {
		return 0, err
	}

	// 缓存结果（短期缓存，因为信任分数会变化）
	s.redis.Set(ctx, cacheKey, score, 5*time.Minute)

	return score, nil
}

// CalculateTrustScore 计算信任分数（链下计算，用于验证）
func (s *ERC8004Service) CalculateTrustScore(
	ctx context.Context,
	agentID uint64,
) (*TrustScoreCalculation, error) {
	agent, err := s.GetAgent(ctx, agentID)
	if err != nil {
		return nil, err
	}

	validations, err := s.GetAgentValidations(ctx, agentID)
	if err != nil {
		return nil, err
	}

	// 计算各维度分数
	reputationScore := agent.ReputationScore
	validationBonus := s.calculateValidationBonus(validations)
	activityBonus := s.calculateActivityBonus(agent.TransactionCount)

	// 综合分数
	trustScore := (reputationScore*50 + validationBonus*30 + activityBonus*20) / 100

	return &TrustScoreCalculation{
		AgentID:         agentID,
		TrustScore:      trustScore,
		ReputationScore: reputationScore,
		ValidationBonus: validationBonus,
		ActivityBonus:   activityBonus,
		CalculatedAt:    time.Now().Unix(),
	}, nil
}

// TrustScoreCalculation 信任分数计算结果
type TrustScoreCalculation struct {
	AgentID         uint64 `json:"agent_id"`
	TrustScore      uint64 `json:"trust_score"`
	ReputationScore uint64 `json:"reputation_score"`
	ValidationBonus uint64 `json:"validation_bonus"`
	ActivityBonus   uint64 `json:"activity_bonus"`
	CalculatedAt    int64  `json:"calculated_at"`
}

// VerifyAgentIdentity 验证 Agent 身份
func (s *ERC8004Service) VerifyAgentIdentity(
	ctx context.Context,
	agentID uint64,
	requiredTrustScore uint64,
) (*AgentVerificationResult, error) {
	agent, err := s.GetAgent(ctx, agentID)
	if err != nil {
		return nil, err
	}

	if !agent.IsActive {
		return &AgentVerificationResult{
			AgentID:   agentID,
			Verified:  false,
			Reason:    "agent is not active",
			TrustScore: agent.TrustScore,
		}, nil
	}

	trustScore, err := s.GetTrustScore(ctx, agentID)
	if err != nil {
		return nil, err
	}

	if trustScore < requiredTrustScore {
		return &AgentVerificationResult{
			AgentID:    agentID,
			Verified:   false,
			Reason:     fmt.Sprintf("trust score too low: got %d, need %d", trustScore, requiredTrustScore),
			TrustScore: trustScore,
		}, nil
	}

	return &AgentVerificationResult{
		AgentID:    agentID,
		Verified:   true,
		TrustScore: trustScore,
		Endpoint:   agent.Endpoint,
		Capabilities: agent.Capabilities,
	}, nil
}

// AgentVerificationResult Agent 验证结果
type AgentVerificationResult struct {
	AgentID      uint64   `json:"agent_id"`
	Verified     bool     `json:"verified"`
	Reason       string   `json:"reason,omitempty"`
	TrustScore   uint64   `json:"trust_score"`
	Endpoint     string   `json:"endpoint,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

// GetAgentStats 获取 Agent 统计
func (s *ERC8004Service) GetAgentStats(ctx context.Context) (*AgentStats, error) {
	// 从 Redis 统计
	var totalAgents uint64
	counterStr, err := s.redis.Get(ctx, "erc8004:agent:counter").Result()
	if err == nil {
		if v, err := strconv.ParseUint(counterStr, 10, 64); err == nil {
			totalAgents = v
		}
	}

	activeAgents, err := s.redis.SCard(ctx, "erc8004:agents:active").Result()
	if err != nil {
		activeAgents = 0
	}

	var totalFeedback uint64
	fbCounterStr, err := s.redis.Get(ctx, "erc8004:feedback:counter").Result()
	if err == nil {
		if v, err := strconv.ParseUint(fbCounterStr, 10, 64); err == nil {
			totalFeedback = v
		}
	}

	var totalProofs uint64
	valCounterStr, err := s.redis.Get(ctx, "erc8004:validation:counter").Result()
	if err == nil {
		if v, err := strconv.ParseUint(valCounterStr, 10, 64); err == nil {
			totalProofs = v
		}
	}

	return &AgentStats{
		TotalAgents:   totalAgents,
		ActiveAgents:  uint64(activeAgents),
		TotalFeedback: totalFeedback,
		TotalProofs:   totalProofs,
	}, nil
}

// AgentStats Agent 统计
type AgentStats struct {
	TotalAgents   uint64 `json:"total_agents"`
	ActiveAgents  uint64 `json:"active_agents"`
	TotalFeedback uint64 `json:"total_feedback"`
	TotalProofs   uint64 `json:"total_proofs"`
}

// 内部辅助函数

func (s *ERC8004Service) queryAgentFromChain(ctx context.Context, agentID uint64) (*AgentIdentity, error) {
	key := fmt.Sprintf("erc8004:agent:%d", agentID)
	data, err := s.redis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("agent not found")
		}
		return nil, err
	}

	var agent AgentIdentity
	if err := json.Unmarshal([]byte(data), &agent); err != nil {
		return nil, err
	}

	return &agent, nil
}

func (s *ERC8004Service) queryAgentIDByOwner(ctx context.Context, owner string) (uint64, error) {
	key := fmt.Sprintf("erc8004:agent:owner:%s", owner)
	agentIDStr, err := s.redis.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return 0, fmt.Errorf("agent not found for owner")
		}
		return 0, err
	}

	agentID, err := strconv.ParseUint(agentIDStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid agent id format")
	}

	return agentID, nil
}

func (s *ERC8004Service) queryTrustScoreFromChain(ctx context.Context, agentID uint64) (uint64, error) {
	agent, err := s.queryAgentFromChain(ctx, agentID)
	if err != nil {
		return 0, err
	}
	return agent.TrustScore, nil
}

func (s *ERC8004Service) nextID(ctx context.Context, counterKey string) (uint64, error) {
	id, err := s.redis.Incr(ctx, counterKey).Result()
	if err != nil {
		return 0, err
	}
	return uint64(id), nil
}

func (s *ERC8004Service) clearAgentCache(ctx context.Context, agentID uint64) {
	if agentID > 0 {
		s.redis.Del(ctx, fmt.Sprintf("erc8004:agent:%d", agentID))
		s.redis.Del(ctx, fmt.Sprintf("erc8004:trust:%d", agentID))
	} else {
		// 清除所有 Agent 缓存（使用 pattern）
		iter := s.redis.Scan(ctx, 0, "erc8004:*", 0).Iterator()
		for iter.Next(ctx) {
			s.redis.Del(ctx, iter.Val())
		}
	}
}

func (s *ERC8004Service) proofTypeToID(proofType string) uint8 {
	switch proofType {
	case "tee":
		return 1
	case "social":
		return 2
	case "economic":
		return 3
	case "code":
		return 4
	default:
		return 0
	}
}

func (s *ERC8004Service) calculateValidationBonus(validations []*ValidationProof) uint64 {
	now := time.Now().Unix()
	validCount := 0

	for _, v := range validations {
		if !v.IsRevoked && v.ExpiresAt > now {
			validCount++
		}
	}

	bonus := uint64(validCount) * 1000
	if bonus > 10000 {
		bonus = 10000
	}
	return bonus
}

func (s *ERC8004Service) calculateActivityBonus(transactionCount uint64) uint64 {
	activity := transactionCount * 100
	if activity > 10000 {
		activity = 10000
	}
	return activity
}
