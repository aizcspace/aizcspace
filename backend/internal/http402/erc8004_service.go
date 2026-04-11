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
	// 调用链上合约注册 Agent
	// x402_agent_identity::register_agent

	// 清除缓存
	s.clearAgentCache(ctx, 0)

	return 0, nil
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
	// 调用链上合约更新 Agent
	// x402_agent_identity::update_agent

	// 清除缓存
	s.clearAgentCache(ctx, agentID)

	return nil
}

// DeactivateAgent 停用 Agent
func (s *ERC8004Service) DeactivateAgent(ctx context.Context, owner string, agentID uint64) error {
	// 调用链上合约停用 Agent
	// x402_agent_identity::deactivate_agent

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

	// 调用链上合约提交反馈
	// x402_agent_identity::submit_feedback

	// 清除目标 Agent 缓存
	s.clearAgentCache(ctx, toAgentID)

	return 0, nil
}

// GetAgentFeedback 获取 Agent 的反馈列表
func (s *ERC8004Service) GetAgentFeedback(
	ctx context.Context,
	agentID uint64,
	limit int,
	offset int,
) ([]*ReputationFeedback, error) {
	// 链上查询反馈列表
	// x402_agent_identity::get_agent_feedbacks

	return nil, nil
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
	// 转换 proof type
	_ = s.proofTypeToID(proofType)

	// 调用链上合约添加证明
	// x402_agent_identity::add_validation_proof

	// 清除缓存
	s.clearAgentCache(ctx, agentID)

	return 0, nil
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
	// 调用链上合约添加 TEE 证明
	// x402_agent_identity::add_tee_attestation

	// 清除缓存
	s.clearAgentCache(ctx, agentID)

	return nil
}

// GetAgentValidations 获取 Agent 的验证证明
func (s *ERC8004Service) GetAgentValidations(
	ctx context.Context,
	agentID uint64,
) ([]*ValidationProof, error) {
	// 链上查询验证证明列表
	// x402_agent_identity::get_agent_validations

	return nil, nil
}

// GetTEEAttestation 获取 TEE 证明
func (s *ERC8004Service) GetTEEAttestation(
	ctx context.Context,
	agentID uint64,
) (*TEEAttestation, error) {
	// 链上查询 TEE 证明
	// x402_agent_identity::get_tee_attestation

	return nil, nil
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
	// 链上查询统计
	// x402_agent_identity::get_agent_stats

	return &AgentStats{
		TotalAgents:   0,
		ActiveAgents:  0,
		TotalFeedback: 0,
		TotalProofs:   0,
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
	// 实际实现调用 Aptos 客户端查询链上数据
	return nil, fmt.Errorf("not implemented")
}

func (s *ERC8004Service) queryAgentIDByOwner(ctx context.Context, owner string) (uint64, error) {
	// 实际实现调用 Aptos 客户端查询链上数据
	return 0, fmt.Errorf("not implemented")
}

func (s *ERC8004Service) queryTrustScoreFromChain(ctx context.Context, agentID uint64) (uint64, error) {
	// 实际实现调用 Aptos 客户端查询链上数据
	return 0, fmt.Errorf("not implemented")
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
