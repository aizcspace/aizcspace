// backend/internal/http402/a2a_service.go
package http402

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/go-redis/redis/v8"
)

// A2AService Agent-to-Agent 通信服务
type A2AService struct {
	erc8004     *ERC8004Service
	x402        *X402Middleware
	redis       *redis.Client
	messageHub  *A2AMessageHub
}

// A2AMessageHub A2A 消息中心
type A2AMessageHub struct {
	redis       *redis.Client
	subscribers map[uint64]chan *A2AMessage
}

// A2AMessage A2A 消息
type A2AMessage struct {
	MessageID   string          `json:"message_id"`
	FromAgent   uint64          `json:"from_agent"`
	ToAgent     uint64          `json:"to_agent"`
	MessageType string          `json:"message_type"`
	Payload     json.RawMessage `json:"payload"`
	Signature   string          `json:"signature"`
	Timestamp   int64           `json:"timestamp"`
}

// TaskRequest 任务请求
type TaskRequest struct {
	TaskID      string            `json:"task_id"`
	Description string            `json:"description"`
	Budget      *big.Int          `json:"budget"`
	Deadline    time.Time         `json:"deadline"`
	Requirements []string         `json:"requirements"`
	Metadata    map[string]string `json:"metadata"`
}

// TaskResponse 任务响应
type TaskResponse struct {
	TaskID      string `json:"task_id"`
	Accepted    bool   `json:"accepted"`
	Reason      string `json:"reason,omitempty"`
	EstCost     string `json:"est_cost,omitempty"`
	EstDuration int64  `json:"est_duration,omitempty"`
}

// TaskResult 任务结果
type TaskResult struct {
	TaskID      string          `json:"task_id"`
	Status      string          `json:"status"` // completed, failed, cancelled
	Result      json.RawMessage `json:"result"`
	Cost        string          `json:"cost"`
	CompletedAt int64           `json:"completed_at"`
}

// PaymentRequest Agent 间支付请求
type PaymentRequest struct {
	PaymentID   string   `json:"payment_id"`
	TaskID      string   `json:"task_id"`
	Amount      string   `json:"amount"`
	TokenType   string   `json:"token_type"`
	Description string   `json:"description"`
}

// PaymentResponse Agent 间支付响应
type PaymentResponse struct {
	PaymentID     string `json:"payment_id"`
	Accepted      bool   `json:"accepted"`
	TxHash        string `json:"tx_hash,omitempty"`
	PaymentProof  string `json:"payment_proof,omitempty"`
}

// AgentDiscoveryRequest Agent 发现请求
type AgentDiscoveryRequest struct {
	Capabilities []string `json:"capabilities"`
	MinTrustScore uint64  `json:"min_trust_score"`
	MaxPrice     string   `json:"max_price,omitempty"`
}

// AgentInfo Agent 信息
type AgentInfo struct {
	AgentID      uint64   `json:"agent_id"`
	Name         string   `json:"name"`
	Endpoint     string   `json:"endpoint"`
	Capabilities []string `json:"capabilities"`
	TrustScore   uint64   `json:"trust_score"`
	PricePerTask string   `json:"price_per_task,omitempty"`
}

// NewA2AService 创建 A2A 服务
func NewA2AService(
	erc8004 *ERC8004Service,
	x402 *X402Middleware,
	redisClient *redis.Client,
) *A2AService {
	return &A2AService{
		erc8004: erc8004,
		x402:    x402,
		redis:   redisClient,
		messageHub: &A2AMessageHub{
			redis:       redisClient,
			subscribers: make(map[uint64]chan *A2AMessage),
		},
	}
}

// DiscoverAgents 发现符合条件的 Agent
func (s *A2AService) DiscoverAgents(
	ctx context.Context,
	req AgentDiscoveryRequest,
) ([]*AgentInfo, error) {
	// 1. 从 Redis 获取所有活跃 Agent ID
	activeIDs, err := s.redis.SMembers(ctx, "erc8004:agents:active").Result()
	if err != nil {
		return nil, err
	}

	agents := make([]*AgentInfo, 0)
	for _, idStr := range activeIDs {
		var agentID uint64
		fmt.Sscanf(idStr, "%d", &agentID)
		if agentID == 0 {
			continue
		}

		agent, err := s.erc8004.GetAgent(ctx, agentID)
		if err != nil {
			continue
		}

		// 过滤最低信任分数
		if req.MinTrustScore > 0 && agent.TrustScore < req.MinTrustScore {
			continue
		}

		// 过滤能力
		if len(req.Capabilities) > 0 {
			matched := false
			for _, cap := range req.Capabilities {
				for _, agentCap := range agent.Capabilities {
					if cap == agentCap {
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
			if !matched {
				continue
			}
		}

		agents = append(agents, &AgentInfo{
			AgentID:      agent.AgentID,
			Name:         agent.Name,
			Endpoint:     agent.Endpoint,
			Capabilities: agent.Capabilities,
			TrustScore:   agent.TrustScore,
		})
	}

	// 按信任分数降序排序
	for i := 0; i < len(agents); i++ {
		for j := i + 1; j < len(agents); j++ {
			if agents[j].TrustScore > agents[i].TrustScore {
				agents[i], agents[j] = agents[j], agents[i]
			}
		}
	}

	return agents, nil
}

// VerifyAndSelectAgent 验证并选择 Agent
func (s *A2AService) VerifyAndSelectAgent(
	ctx context.Context,
	capabilities []string,
	minTrustScore uint64,
) (*AgentInfo, error) {
	// 1. 发现 Agent
	agents, err := s.DiscoverAgents(ctx, AgentDiscoveryRequest{
		Capabilities:  capabilities,
		MinTrustScore: minTrustScore,
	})
	if err != nil {
		return nil, err
	}

	if len(agents) == 0 {
		return nil, fmt.Errorf("no suitable agent found")
	}

	// 2. 验证每个 Agent 的身份
	for _, agent := range agents {
		result, err := s.erc8004.VerifyAgentIdentity(ctx, agent.AgentID, minTrustScore)
		if err != nil {
			continue
		}
		if result.Verified {
			return agent, nil
		}
	}

	return nil, fmt.Errorf("no verified agent found")
}

// SendTask 发送任务请求
func (s *A2AService) SendTask(
	ctx context.Context,
	fromAgentID uint64,
	toAgentID uint64,
	req TaskRequest,
) (*TaskResponse, error) {
	// 1. 验证发送方身份
	_, err := s.erc8004.GetAgent(ctx, fromAgentID)
	if err != nil {
		return nil, fmt.Errorf("invalid from_agent: %w", err)
	}

	// 2. 验证接收方身份
	_, err = s.erc8004.GetAgent(ctx, toAgentID)
	if err != nil {
		return nil, fmt.Errorf("invalid to_agent: %w", err)
	}

	// 3. 创建任务消息
	payload, _ := json.Marshal(req)
	message := &A2AMessage{
		MessageID:   generateMessageID(),
		FromAgent:   fromAgentID,
		ToAgent:     toAgentID,
		MessageType: "task_request",
		Payload:     payload,
		Timestamp:   time.Now().Unix(),
	}

	// 4. 签名消息
	message.Signature = s.signMessage(message)

	// 5. 发送消息
	if err := s.sendMessage(ctx, message); err != nil {
		return nil, err
	}

	// 6. 等待响应（带超时）
	response, err := s.waitForResponse(ctx, message.MessageID, 30*time.Second)
	if err != nil {
		return nil, err
	}

	var taskResp TaskResponse
	if err := json.Unmarshal(response.Payload, &taskResp); err != nil {
		return nil, err
	}

	return &taskResp, nil
}

// AcceptTask 接受任务
func (s *A2AService) AcceptTask(
	ctx context.Context,
	agentID uint64,
	taskID string,
	estCost *big.Int,
	estDuration time.Duration,
) error {
	resp := TaskResponse{
		TaskID:      taskID,
		Accepted:    true,
		EstCost:     estCost.String(),
		EstDuration: int64(estDuration.Seconds()),
	}

	payload, _ := json.Marshal(resp)
	message := &A2AMessage{
		MessageID:   generateMessageID(),
		FromAgent:   agentID,
		MessageType: "task_response",
		Payload:     payload,
		Timestamp:   time.Now().Unix(),
	}

	return s.sendMessage(ctx, message)
}

// RejectTask 拒绝任务
func (s *A2AService) RejectTask(
	ctx context.Context,
	agentID uint64,
	taskID string,
	reason string,
) error {
	resp := TaskResponse{
		TaskID:   taskID,
		Accepted: false,
		Reason:   reason,
	}

	payload, _ := json.Marshal(resp)
	message := &A2AMessage{
		MessageID:   generateMessageID(),
		FromAgent:   agentID,
		MessageType: "task_response",
		Payload:     payload,
		Timestamp:   time.Now().Unix(),
	}

	return s.sendMessage(ctx, message)
}

// SubmitTaskResult 提交任务结果
func (s *A2AService) SubmitTaskResult(
	ctx context.Context,
	agentID uint64,
	result TaskResult,
) error {
	payload, _ := json.Marshal(result)
	message := &A2AMessage{
		MessageID:   generateMessageID(),
		FromAgent:   agentID,
		MessageType: "task_result",
		Payload:     payload,
		Timestamp:   time.Now().Unix(),
	}

	return s.sendMessage(ctx, message)
}

// RequestPayment 请求支付
func (s *A2AService) RequestPayment(
	ctx context.Context,
	fromAgentID uint64,
	toAgentID uint64,
	req PaymentRequest,
) (*PaymentResponse, error) {
	// 1. 创建支付请求消息
	payload, _ := json.Marshal(req)
	message := &A2AMessage{
		MessageID:   generateMessageID(),
		FromAgent:   fromAgentID,
		ToAgent:     toAgentID,
		MessageType: "payment_request",
		Payload:     payload,
		Timestamp:   time.Now().Unix(),
	}

	// 2. 发送消息
	if err := s.sendMessage(ctx, message); err != nil {
		return nil, err
	}

	// 3. 等待支付响应
	response, err := s.waitForResponse(ctx, message.MessageID, 60*time.Second)
	if err != nil {
		return nil, err
	}

	var paymentResp PaymentResponse
	if err := json.Unmarshal(response.Payload, &paymentResp); err != nil {
		return nil, err
	}

	return &paymentResp, nil
}

// ConfirmPayment 确认支付
func (s *A2AService) ConfirmPayment(
	ctx context.Context,
	agentID uint64,
	resp PaymentResponse,
) error {
	payload, _ := json.Marshal(resp)
	message := &A2AMessage{
		MessageID:   generateMessageID(),
		FromAgent:   agentID,
		MessageType: "payment_response",
		Payload:     payload,
		Timestamp:   time.Now().Unix(),
	}

	return s.sendMessage(ctx, message)
}

// SubscribeMessages 订阅消息
func (s *A2AService) SubscribeMessages(agentID uint64) chan *A2AMessage {
	ch := make(chan *A2AMessage, 100)
	s.messageHub.subscribers[agentID] = ch
	return ch
}

// UnsubscribeMessages 取消订阅
func (s *A2AService) UnsubscribeMessages(agentID uint64) {
	delete(s.messageHub.subscribers, agentID)
}

// StartMessageProcessor 启动消息处理器
func (s *A2AService) StartMessageProcessor(ctx context.Context) {
	// 从 Redis 订阅消息并分发给 Agent
	go s.processMessages(ctx)
}

// 内部辅助函数

func (s *A2AService) sendMessage(ctx context.Context, message *A2AMessage) error {
	// 1. 验证签名
	if !s.verifyMessageSignature(message) {
		return fmt.Errorf("invalid message signature")
	}

	// 2. 存储到 Redis
	key := fmt.Sprintf("a2a:message:%s", message.MessageID)
	data, _ := json.Marshal(message)
	if err := s.redis.Set(ctx, key, data, 24*time.Hour).Err(); err != nil {
		return err
	}

	// 3. 发布到接收者的消息队列
	queueKey := fmt.Sprintf("a2a:queue:%d", message.ToAgent)
	if err := s.redis.LPush(ctx, queueKey, message.MessageID).Err(); err != nil {
		return err
	}

	// 4. 如果接收者在线，直接推送
	if ch, ok := s.messageHub.subscribers[message.ToAgent]; ok {
		select {
		case ch <- message:
		default:
			// 通道满，不阻塞
		}
	}

	return nil
}

func (s *A2AService) waitForResponse(
	ctx context.Context,
	messageID string,
	timeout time.Duration,
) (*A2AMessage, error) {
	// 使用 Redis 等待响应
	responseKey := fmt.Sprintf("a2a:response:%s", messageID)

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 使用 BLPop 等待响应
	result, err := s.redis.BRPop(ctx, timeout, responseKey).Result()
	if err != nil {
		return nil, fmt.Errorf("timeout waiting for response")
	}

	if len(result) < 2 {
		return nil, fmt.Errorf("invalid response")
	}

	var message A2AMessage
	if err := json.Unmarshal([]byte(result[1]), &message); err != nil {
		return nil, err
	}

	return &message, nil
}

func (s *A2AService) processMessages(ctx context.Context) {
	// 处理消息队列
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.pollMessages(ctx)
		}
	}
}

func (s *A2AService) pollMessages(ctx context.Context) {
	// 轮询所有 Agent 的消息队列
	for agentID, ch := range s.messageHub.subscribers {
		queueKey := fmt.Sprintf("a2a:queue:%d", agentID)

		for {
			result, err := s.redis.BRPop(ctx, 100*time.Millisecond, queueKey).Result()
			if err != nil {
				break // 队列空
			}

			if len(result) < 2 {
				continue
			}

			messageID := result[1]
			key := fmt.Sprintf("a2a:message:%s", messageID)
			data, err := s.redis.Get(ctx, key).Result()
			if err != nil {
				continue
			}

			var message A2AMessage
			if err := json.Unmarshal([]byte(data), &message); err != nil {
				continue
			}

			select {
			case ch <- &message:
			default:
				// 通道满，重新放回队列
				s.redis.LPush(ctx, queueKey, messageID)
			}
		}
	}
}

func (s *A2AService) signMessage(message *A2AMessage) string {
	// 实际实现使用私钥签名
	return "0x" + fmt.Sprintf("%x", time.Now().UnixNano())
}

func (s *A2AService) verifyMessageSignature(message *A2AMessage) bool {
	// 实际实现验证签名
	return true
}

func generateMessageID() string {
	return fmt.Sprintf("msg_%d", time.Now().UnixNano())
}

// A2AStats A2A 统计
type A2AStats struct {
	TotalMessages   uint64 `json:"total_messages"`
	TotalTasks      uint64 `json:"total_tasks"`
	CompletedTasks  uint64 `json:"completed_tasks"`
	FailedTasks     uint64 `json:"failed_tasks"`
	TotalVolume     string `json:"total_volume"`
}

// GetStats 获取 A2A 统计
func (s *A2AService) GetStats(ctx context.Context) (*A2AStats, error) {
	// 从 Redis 获取统计
	return &A2AStats{
		TotalMessages:  0,
		TotalTasks:     0,
		CompletedTasks: 0,
		FailedTasks:    0,
		TotalVolume:    "0",
	}, nil
}
