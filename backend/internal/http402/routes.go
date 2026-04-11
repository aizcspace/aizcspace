// backend/internal/http402/routes.go
package http402

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

// Handler HTTP 402/x402/ERC-8004 路由处理器
type Handler struct {
	middleware     *Middleware
	x402Middleware *X402Middleware
	erc8004        *ERC8004Service
	facilitator    *FacilitatorService
	a2a            *A2AService
	redis          *redis.Client
}

// NewHandler 创建处理器
func NewHandler(
	middleware *Middleware,
	x402Middleware *X402Middleware,
	erc8004 *ERC8004Service,
	facilitator *FacilitatorService,
	a2a *A2AService,
	redis *redis.Client,
) *Handler {
	return &Handler{
		middleware:     middleware,
		x402Middleware: x402Middleware,
		erc8004:        erc8004,
		facilitator:    facilitator,
		a2a:            a2a,
		redis:          redis,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	// x402 支付路由
	x402 := router.Group("/x402")
	{
		// 支付相关
		x402.POST("/payments", h.CreatePayment)
		x402.GET("/payments/:id", h.GetPayment)
		x402.POST("/payments/:id/settle", h.SettlePayment)
		x402.POST("/payments/:id/refund", h.RefundPayment)

		// 资源定价
		x402.GET("/prices/:resource_id", h.GetResourcePrice)
		x402.POST("/prices", h.SetResourcePrice)

		// Facilitator 统计
		x402.GET("/stats", h.GetFacilitatorStats)
	}

	// ERC-8004 Agent 路由
	agents := router.Group("/agents")
	{
		// Agent 管理
		agents.POST("", h.RegisterAgent)
		agents.GET("/:id", h.GetAgent)
		agents.GET("/owner/:owner", h.GetAgentByOwner)
		agents.PUT("/:id", h.UpdateAgent)
		agents.DELETE("/:id", h.DeactivateAgent)

		// 声誉反馈
		agents.POST("/:id/feedback", h.SubmitFeedback)
		agents.GET("/:id/feedback", h.GetAgentFeedback)

		// 验证证明
		agents.POST("/:id/validations", h.AddValidationProof)
		agents.GET("/:id/validations", h.GetAgentValidations)
		agents.POST("/:id/tee", h.AddTEEAttestation)
		agents.GET("/:id/tee", h.GetTEEAttestation)

		// 信任分数
		agents.GET("/:id/trust", h.GetTrustScore)
		agents.GET("/:id/verify", h.VerifyAgent)

		// 统计
		agents.GET("/stats/global", h.GetAgentStats)
	}

	// A2A Agent 间通信路由
	a2a := router.Group("/a2a")
	{
		// Agent 发现
		a2a.POST("/discover", h.DiscoverAgents)
		a2a.POST("/select", h.SelectAgent)

		// 任务管理
		a2a.POST("/tasks", h.SendTask)
		a2a.POST("/tasks/:id/accept", h.AcceptTask)
		a2a.POST("/tasks/:id/reject", h.RejectTask)
		a2a.POST("/tasks/:id/result", h.SubmitTaskResult)

		// 支付
		a2a.POST("/payments/request", h.RequestPayment)
		a2a.POST("/payments/confirm", h.ConfirmPayment)

		// 统计
		a2a.GET("/stats", h.GetA2AStats)
	}

	// 受保护的 API 路由（需要 x402 支付）
	protected := router.Group("/api")
	protected.Use(h.x402Middleware.Handler(X402Config{
		ResourceID:     "api.protected",
		Price:          big.NewInt(100000000), // 1 AIT
		TokenType:      "AIT",
		Network:        "aptos-local",
		FacilitatorURL: "https://facilitator.gaas.platform",
		MaxPaymentAge:  5 * time.Minute,
	}))
	{
		protected.POST("/ai/:model", h.CallAIModel)
		protected.POST("/agent/execute", h.ExecuteAgentTask)
	}
}

// ========== x402 支付处理器 ==========

// CreatePayment 创建支付请求
func (h *Handler) CreatePayment(c *gin.Context) {
	var req struct {
		Recipient  string `json:"recipient" binding:"required"`
		Amount     string `json:"amount" binding:"required"`
		TokenType  string `json:"token_type" binding:"required"`
		ResourceID string `json:"resource_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	amount, ok := new(big.Int).SetString(req.Amount, 10)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid amount"})
		return
	}

	result, err := h.facilitator.CreatePaymentRequest(c.Request.Context(), CreatePaymentRequest{
		Recipient:  req.Recipient,
		Amount:     amount,
		TokenType:  req.TokenType,
		ResourceID: req.ResourceID,
		ExpiresIn:  5 * time.Minute,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetPayment 获取支付信息
func (h *Handler) GetPayment(c *gin.Context) {
	paymentID := c.Param("id")
	// 实现获取支付信息
	c.JSON(http.StatusOK, gin.H{"payment_id": paymentID})
}

// SettlePayment 结算支付
func (h *Handler) SettlePayment(c *gin.Context) {
	paymentID := c.Param("id")
	var req struct {
		Signature string `json:"signature"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析 paymentID
	var pid uint64
	fmt.Sscanf(paymentID, "%d", &pid)

	result, err := h.facilitator.SettlePayment(c.Request.Context(), pid, req.Signature)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// RefundPayment 退款
func (h *Handler) RefundPayment(c *gin.Context) {
	paymentID := c.Param("id")
	var req struct {
		Reason string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析 paymentID
	var pid uint64
	fmt.Sscanf(paymentID, "%d", &pid)

	if err := h.facilitator.RefundPayment(c.Request.Context(), pid, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "refunded"})
}

// GetResourcePrice 获取资源价格
func (h *Handler) GetResourcePrice(c *gin.Context) {
	resourceID := c.Param("resource_id")
	// 从链上查询价格
	c.JSON(http.StatusOK, gin.H{
		"resource_id": resourceID,
		"amount":      "100000000",
		"token_type":  "AIT",
	})
}

// SetResourcePrice 设置资源价格
func (h *Handler) SetResourcePrice(c *gin.Context) {
	var req struct {
		ResourceID  string `json:"resource_id" binding:"required"`
		Amount      uint64 `json:"amount" binding:"required"`
		TokenType   uint8  `json:"token_type" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 调用链上合约设置价格
	c.JSON(http.StatusOK, gin.H{"status": "price_set"})
}

// GetFacilitatorStats 获取 Facilitator 统计
func (h *Handler) GetFacilitatorStats(c *gin.Context) {
	stats, err := h.facilitator.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ========== ERC-8004 Agent 处理器 ==========

// RegisterAgent 注册 Agent
func (h *Handler) RegisterAgent(c *gin.Context) {
	var req struct {
		Owner        string   `json:"owner" binding:"required"`
		AgentHash    string   `json:"agent_hash" binding:"required"`
		Name         string   `json:"name" binding:"required"`
		Description  string   `json:"description"`
		Endpoint     string   `json:"endpoint" binding:"required"`
		Capabilities []string `json:"capabilities"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agentID, err := h.erc8004.RegisterAgent(
		c.Request.Context(),
		req.Owner,
		req.AgentHash,
		req.Name,
		req.Description,
		req.Endpoint,
		req.Capabilities,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"agent_id": agentID})
}

// GetAgent 获取 Agent 信息
func (h *Handler) GetAgent(c *gin.Context) {
	agentIDStr := c.Param("id")
	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	agent, err := h.erc8004.GetAgent(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// GetAgentByOwner 通过 Owner 获取 Agent
func (h *Handler) GetAgentByOwner(c *gin.Context) {
	owner := c.Param("owner")

	agent, err := h.erc8004.GetAgentByOwner(c.Request.Context(), owner)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// UpdateAgent 更新 Agent
func (h *Handler) UpdateAgent(c *gin.Context) {
	agentIDStr := c.Param("id")
	var req struct {
		Owner        string   `json:"owner"`
		Name         string   `json:"name"`
		Description  string   `json:"description"`
		Endpoint     string   `json:"endpoint"`
		Capabilities []string `json:"capabilities"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	if err := h.erc8004.UpdateAgent(
		c.Request.Context(),
		req.Owner,
		id,
		req.Name,
		req.Description,
		req.Endpoint,
		req.Capabilities,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// DeactivateAgent 停用 Agent
func (h *Handler) DeactivateAgent(c *gin.Context) {
	agentIDStr := c.Param("id")
	var req struct {
		Owner string `json:"owner"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	if err := h.erc8004.DeactivateAgent(c.Request.Context(), req.Owner, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deactivated"})
}

// SubmitFeedback 提交反馈
func (h *Handler) SubmitFeedback(c *gin.Context) {
	agentIDStr := c.Param("id")
	var req struct {
		FromOwner string `json:"from_owner"`
		Score     uint8  `json:"score"`
		Comment   string `json:"comment"`
		TaskID    string `json:"task_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	feedbackID, err := h.erc8004.SubmitFeedback(
		c.Request.Context(),
		req.FromOwner,
		id,
		req.Score,
		req.Comment,
		req.TaskID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"feedback_id": feedbackID})
}

// GetAgentFeedback 获取 Agent 反馈
func (h *Handler) GetAgentFeedback(c *gin.Context) {
	agentIDStr := c.Param("id")
	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	feedback, err := h.erc8004.GetAgentFeedback(c.Request.Context(), id, 10, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, feedback)
}

// AddValidationProof 添加验证证明
func (h *Handler) AddValidationProof(c *gin.Context) {
	agentIDStr := c.Param("id")
	var req struct {
		Validator   string `json:"validator"`
		ProofType   string `json:"proof_type"`
		ProofData   string `json:"proof_data"`
		ExpiresDays uint64 `json:"expires_days"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	proofID, err := h.erc8004.AddValidationProof(
		c.Request.Context(),
		req.Validator,
		id,
		req.ProofType,
		req.ProofData,
		req.ExpiresDays,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"proof_id": proofID})
}

// GetAgentValidations 获取 Agent 验证
func (h *Handler) GetAgentValidations(c *gin.Context) {
	agentIDStr := c.Param("id")
	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	validations, err := h.erc8004.GetAgentValidations(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, validations)
}

// AddTEEAttestation 添加 TEE 证明
func (h *Handler) AddTEEAttestation(c *gin.Context) {
	agentIDStr := c.Param("id")
	var req struct {
		Validator   string `json:"validator"`
		TEEType     string `json:"tee_type"`
		Measurement string `json:"measurement"`
		Quote       string `json:"quote"`
		ExpiresDays uint64 `json:"expires_days"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	if err := h.erc8004.AddTEEAttestation(
		c.Request.Context(),
		req.Validator,
		id,
		req.TEEType,
		req.Measurement,
		req.Quote,
		req.ExpiresDays,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "tee_attestation_added"})
}

// GetTEEAttestation 获取 TEE 证明
func (h *Handler) GetTEEAttestation(c *gin.Context) {
	agentIDStr := c.Param("id")
	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	attestation, err := h.erc8004.GetTEEAttestation(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, attestation)
}

// GetTrustScore 获取信任分数
func (h *Handler) GetTrustScore(c *gin.Context) {
	agentIDStr := c.Param("id")
	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	score, err := h.erc8004.GetTrustScore(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"trust_score": score})
}

// VerifyAgent 验证 Agent
func (h *Handler) VerifyAgent(c *gin.Context) {
	agentIDStr := c.Param("id")
	// 解析 agentID
	var id uint64
	fmt.Sscanf(agentIDStr, "%d", &id)

	requiredScore := uint64(5000) // 默认要求 50%
	if score := c.Query("min_score"); score != "" {
		// 解析 min_score
	}

	result, err := h.erc8004.VerifyAgentIdentity(c.Request.Context(), id, requiredScore)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetAgentStats 获取 Agent 统计
func (h *Handler) GetAgentStats(c *gin.Context) {
	stats, err := h.erc8004.GetAgentStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ========== A2A 处理器 ==========

// DiscoverAgents 发现 Agent
func (h *Handler) DiscoverAgents(c *gin.Context) {
	var req AgentDiscoveryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agents, err := h.a2a.DiscoverAgents(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agents)
}

// SelectAgent 选择 Agent
func (h *Handler) SelectAgent(c *gin.Context) {
	var req struct {
		Capabilities  []string `json:"capabilities"`
		MinTrustScore uint64   `json:"min_trust_score"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	agent, err := h.a2a.VerifyAndSelectAgent(
		c.Request.Context(),
		req.Capabilities,
		req.MinTrustScore,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// SendTask 发送任务
func (h *Handler) SendTask(c *gin.Context) {
	var req struct {
		FromAgentID uint64        `json:"from_agent_id"`
		ToAgentID   uint64        `json:"to_agent_id"`
		Task        TaskRequest   `json:"task"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.a2a.SendTask(c.Request.Context(), req.FromAgentID, req.ToAgentID, req.Task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// AcceptTask 接受任务
func (h *Handler) AcceptTask(c *gin.Context) {
	taskID := c.Param("id")
	var req struct {
		AgentID     uint64 `json:"agent_id"`
		EstCost     string `json:"est_cost"`
		EstDuration int64  `json:"est_duration"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	estCost, _ := new(big.Int).SetString(req.EstCost, 10)

	if err := h.a2a.AcceptTask(
		c.Request.Context(),
		req.AgentID,
		taskID,
		estCost,
		time.Duration(req.EstDuration)*time.Second,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "accepted"})
}

// RejectTask 拒绝任务
func (h *Handler) RejectTask(c *gin.Context) {
	taskID := c.Param("id")
	var req struct {
		AgentID uint64 `json:"agent_id"`
		Reason  string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.a2a.RejectTask(c.Request.Context(), req.AgentID, taskID, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "rejected"})
}

// SubmitTaskResult 提交任务结果
func (h *Handler) SubmitTaskResult(c *gin.Context) {
	taskID := c.Param("id")
	var req struct {
		AgentID uint64          `json:"agent_id"`
		Status  string          `json:"status"`
		Result  json.RawMessage `json:"result"`
		Cost    string          `json:"cost"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := TaskResult{
		TaskID:      taskID,
		Status:      req.Status,
		Result:      req.Result,
		Cost:        req.Cost,
		CompletedAt: time.Now().Unix(),
	}

	if err := h.a2a.SubmitTaskResult(c.Request.Context(), req.AgentID, result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "result_submitted"})
}

// RequestPayment 请求支付
func (h *Handler) RequestPayment(c *gin.Context) {
	var req struct {
		FromAgentID uint64 `json:"from_agent_id"`
		ToAgentID   uint64 `json:"to_agent_id"`
		Payment     PaymentRequest
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.a2a.RequestPayment(
		c.Request.Context(),
		req.FromAgentID,
		req.ToAgentID,
		req.Payment,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ConfirmPayment 确认支付
func (h *Handler) ConfirmPayment(c *gin.Context) {
	var req struct {
		AgentID  uint64 `json:"agent_id"`
		Response PaymentResponse
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.a2a.ConfirmPayment(c.Request.Context(), req.AgentID, req.Response); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "payment_confirmed"})
}

// GetA2AStats 获取 A2A 统计
func (h *Handler) GetA2AStats(c *gin.Context) {
	stats, err := h.a2a.GetStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// ========== 受保护 API 处理器 ==========

// CallAIModel 调用 AI 模型
func (h *Handler) CallAIModel(c *gin.Context) {
	model := c.Param("model")

	var req struct {
		Messages []map[string]string `json:"messages"`
		Stream   bool                `json:"stream"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取支付信息
	payment, _ := c.Get("x402_payment")

	// 调用 AI 模型
	c.JSON(http.StatusOK, gin.H{
		"model":      model,
		"payment":    payment,
		"completion": "AI response here...",
	})
}

// ExecuteAgentTask 执行 Agent 任务
func (h *Handler) ExecuteAgentTask(c *gin.Context) {
	var req struct {
		AgentID uint64          `json:"agent_id"`
		Task    json.RawMessage `json:"task"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取支付信息
	payment, _ := c.Get("x402_payment")

	c.JSON(http.StatusOK, gin.H{
		"agent_id": req.AgentID,
		"payment":  payment,
		"result":   "Task executed...",
	})
}

// SetupServices 初始化所有服务
func SetupServices(
	redisClient *redis.Client,
	aptosClient AptosClient,
	facilitatorKey string,
) (*Handler, error) {
	// 创建基础中间件
	middleware := NewMiddleware(redisClient, aptosClient)

	// 创建 Facilitator 服务
	facilitator := NewFacilitatorService(
		aptosClient,
		redisClient,
		facilitatorKey,
		1, // aptos-local chain ID
	)

	// 创建 x402 中间件
	x402Middleware := NewX402Middleware(
		redisClient,
		aptosClient,
		facilitator,
		"aptos-local",
	)

	// 创建 ERC-8004 服务
	erc8004 := NewERC8004Service(aptosClient, redisClient)

	// 创建 A2A 服务
	a2a := NewA2AService(erc8004, x402Middleware, redisClient)

	// 启动 A2A 消息处理器
	go a2a.StartMessageProcessor(context.Background())

	// 创建处理器
	handler := NewHandler(
		middleware,
		x402Middleware,
		erc8004,
		facilitator,
		a2a,
		redisClient,
	)

	return handler, nil
}
