package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gaas-platform/backend/internal/workflow/models"
)

// AutoResearchNodeExecutor implements the AutoResearch Ratchet Loop pattern.
//
// 架构参考: references/autoresearch/ (Karpathy AutoResearch)
//
// Ratchet Loop 原理 (对标 autoresearch 的三文件架构):
//   - eval_criteria (prepare.py) → 固定的评估标准，不可更改
//   - solution      (train.py)   → AI 自动迭代改进的方案/策略/prompt
//   - goal          (program.md) → 人类定义的研究目标
//
// 核心机制:
//   - AI 生成假设 → 产出新方案 → 量化评估 → 改进则保留，否则丢弃
//   - 只进不退（棘轮），类似 git commit/reset
//
// 与矿工中心的集成:
//   - 通过 Bifrost AI Gateway 调用 AI API
//   - Bifrost 自动路由到矿工提供的最低价 API
//   - 每次迭代消耗 AIZC Token，通过 billing_user_id 记录
//
// 典型应用场景（均无需 GPU）:
//   - 量化工作台: 自动搜索 Sharpe Ratio 最高的交易策略
//   - AIZC 工作空间: 自动优化 system prompt，提升任务完成率
//   - Agent 配置: 自动调优工具选择和记忆策略
type AutoResearchNodeExecutor struct {
	bifrostURL string
	httpClient *http.Client
}

// AutoResearchConfig 配置 Ratchet Loop 节点
type AutoResearchConfig struct {
	// 目标定义 (对应 program.md)
	Goal string `json:"goal"` // 研究/优化目标，如 "提升 Sharpe Ratio"

	// 评估标准 (对应 prepare.py 中固定的 evaluate_bpb)
	EvalCriteria string `json:"eval_criteria"` // 评估标准描述，如 "Sharpe ratio > 1.5"
	EvalPrompt   string `json:"eval_prompt"`   // 自定义评估 prompt 模板（含 {{solution}} 变量）

	// 初始方案 (对应 train.py 的初始状态)
	InitialSolution string `json:"initial_solution,omitempty"` // 初始方案，为空则从头开始

	// 迭代控制 (对应固定 5 分钟时间预算)
	MaxIterations int     `json:"max_iterations"` // 最大迭代次数（default: 10）
	ScoreTarget   float64 `json:"score_target"`   // 目标分数，达到即停止（0 = 跑满次数）

	// LLM 配置（通过 Bifrost 路由到矿工 API）
	Model         string  `json:"model"`           // 模型（default: gpt-4o-mini，经济型）
	Temperature   float64 `json:"temperature"`     // 温度（default: 0.7）
	MaxTokens     int     `json:"max_tokens"`      // 最大 Token 数
	BillingUserID string  `json:"billing_user_id"` // AIZC 计费用户 ID

	// 输出配置
	SaveBestToSkill bool   `json:"save_best_to_skill"` // 将最佳结果保存到技能库
	SkillName       string `json:"skill_name"`         // 技能名称
}

// RatchetState 记录每轮迭代状态（对应 results.tsv 的一行）
type RatchetState struct {
	Iteration  int     `json:"iteration"`
	Hypothesis string  `json:"hypothesis"` // 本轮改进假设
	Solution   string  `json:"solution"`   // 本轮产出方案
	Score      float64 `json:"score"`      // 评分（对应 val_bpb）
	Reasoning  string  `json:"reasoning"`  // 评估理由
	Accepted   bool    `json:"accepted"`   // keep 或 discard
}

// NewAutoResearchNodeExecutor creates a new AutoResearch node executor
func NewAutoResearchNodeExecutor() *AutoResearchNodeExecutor {
	return &AutoResearchNodeExecutor{
		bifrostURL: "http://gaas-bifrost:8080",
		httpClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

// GetType returns the node type
func (e *AutoResearchNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeAutoResearch
}

// Execute runs the Ratchet Loop
func (e *AutoResearchNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	startTime := time.Now()

	cfg, err := e.parseConfig(config)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error()).WithDuration(time.Since(startTime))
	}

	if cfg.MaxIterations <= 0 {
		cfg.MaxIterations = 10
	}
	if cfg.Temperature == 0 {
		cfg.Temperature = 0.7
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 4096
	}
	if cfg.Model == "" {
		cfg.Model = "gpt-4o-mini"
	}

	bestSolution := cfg.InitialSolution
	bestScore := 0.0
	var history []RatchetState

	logs := []string{
		fmt.Sprintf("AutoResearch Ratchet Loop 启动"),
		fmt.Sprintf("目标: %s", cfg.Goal),
		fmt.Sprintf("评估标准: %s", cfg.EvalCriteria),
		fmt.Sprintf("最大迭代: %d 轮", cfg.MaxIterations),
		fmt.Sprintf("使用模型: %s (通过 Bifrost 路由到矿工 API)", cfg.Model),
	}

	for i := 1; i <= cfg.MaxIterations; i++ {
		select {
		case <-ctx.Done():
			logs = append(logs, fmt.Sprintf("第 %d 轮: 上下文取消，提前终止", i))
			break
		default:
		}

		logs = append(logs, fmt.Sprintf("=== 第 %d/%d 轮 ===", i, cfg.MaxIterations))

		// Step 1: 生成假设（AI 思考下一步改进方向）
		hypothesis, err := e.generateHypothesis(ctx, cfg, bestSolution, history)
		if err != nil {
			logs = append(logs, fmt.Sprintf("假设生成失败: %v，跳过本轮", err))
			continue
		}
		logs = append(logs, fmt.Sprintf("假设: %s", truncateStr(hypothesis, 200)))

		// Step 2: 执行假设，产出新方案
		solution, err := e.executeSolution(ctx, cfg, hypothesis, bestSolution)
		if err != nil {
			logs = append(logs, fmt.Sprintf("方案执行失败: %v，跳过本轮", err))
			continue
		}
		logs = append(logs, fmt.Sprintf("方案生成完成 (%d 字符)", len(solution)))

		// Step 3: 量化评估（对应固定不变的 evaluate_bpb）
		score, reasoning, err := e.evaluateSolution(ctx, cfg, solution)
		if err != nil {
			logs = append(logs, fmt.Sprintf("评估失败: %v，跳过本轮", err))
			continue
		}
		logs = append(logs, fmt.Sprintf("评分: %.4f | 理由: %s", score, truncateStr(reasoning, 150)))

		// Step 4: Ratchet 决策（keep or discard，对应 git commit / git reset）
		accepted := score > bestScore
		if accepted {
			prevBest := bestScore
			bestScore = score
			bestSolution = solution
			logs = append(logs, fmt.Sprintf("✓ keep: 分数 %.4f → %.4f", prevBest, bestScore))
		} else {
			logs = append(logs, fmt.Sprintf("✗ discard: %.4f 未超过最优 %.4f，回滚", score, bestScore))
		}

		history = append(history, RatchetState{
			Iteration:  i,
			Hypothesis: hypothesis,
			Solution:   solution,
			Score:      score,
			Reasoning:  reasoning,
			Accepted:   accepted,
		})

		// 检查是否达到目标分数
		if cfg.ScoreTarget > 0 && bestScore >= cfg.ScoreTarget {
			logs = append(logs, fmt.Sprintf("✓ 达到目标分数 %.4f，提前终止", cfg.ScoreTarget))
			break
		}
	}

	logs = append(logs, "=== Ratchet Loop 完成 ===")
	logs = append(logs, fmt.Sprintf("最优分数: %.4f，共迭代 %d 轮", bestScore, len(history)))

	result := models.NewExecutionResult(map[string]interface{}{
		"best_solution": bestSolution,
		"best_score":    bestScore,
		"iterations":    len(history),
		"history":       history,
		"goal":          cfg.Goal,
	}).WithDuration(time.Since(startTime))

	result.WithMetadata("logs", logs)

	return result
}

// ValidateConfig validates the node configuration
func (e *AutoResearchNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	cfg, err := e.parseConfig(config)
	if err != nil {
		return err
	}
	if cfg.Goal == "" {
		return fmt.Errorf("goal 不能为空")
	}
	if cfg.EvalCriteria == "" {
		return fmt.Errorf("eval_criteria 不能为空")
	}
	return nil
}

// GetInputSchema returns the input schema
func (e *AutoResearchNodeExecutor) GetInputSchema() *models.JSONSchema {
	return &models.JSONSchema{
		Type: "object",
		Properties: map[string]*models.JSONSchema{
			"goal":             {Type: "string", Description: "研究/优化目标描述"},
			"eval_criteria":    {Type: "string", Description: "评估标准（固定不变，对应 prepare.py）"},
			"eval_prompt":      {Type: "string", Description: "自定义评估 prompt（含 {{solution}} 变量）"},
			"initial_solution": {Type: "string", Description: "初始方案（可选）"},
			"max_iterations":   {Type: "integer", Description: "最大迭代次数（default: 10）"},
			"score_target":     {Type: "number", Description: "目标分数，达到即停止"},
			"model":            {Type: "string", Description: "LLM 模型（通过 Bifrost 路由）"},
			"temperature":      {Type: "number", Description: "温度（default: 0.7）"},
			"billing_user_id":  {Type: "string", Description: "AIZC 计费用户 ID"},
		},
		Required: []string{"goal", "eval_criteria"},
	}
}

// GetOutputSchema returns the output schema
func (e *AutoResearchNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return &models.JSONSchema{
		Type: "object",
		Properties: map[string]*models.JSONSchema{
			"best_solution": {Type: "string", Description: "最优方案（对应最优 train.py）"},
			"best_score":    {Type: "number", Description: "最优分数"},
			"iterations":    {Type: "integer", Description: "实际迭代次数"},
			"history":       {Type: "array", Description: "每轮迭代记录（对应 results.tsv）"},
			"goal":          {Type: "string", Description: "原始目标"},
		},
	}
}

// IsAsync returns false (runs synchronously within the workflow engine)
func (e *AutoResearchNodeExecutor) IsAsync() bool {
	return false
}

// SupportsStreaming returns false
func (e *AutoResearchNodeExecutor) SupportsStreaming() bool {
	return false
}

// generateHypothesis 让 LLM 基于历史记录生成下一步改进假设
// 对应 autoresearch 中 AI 分析 results.tsv 并决定修改 train.py 的哪部分
func (e *AutoResearchNodeExecutor) generateHypothesis(ctx context.Context, cfg *AutoResearchConfig, currentBest string, history []RatchetState) (string, error) {
	historyStr := e.formatHistory(history)

	systemPrompt := fmt.Sprintf(`你是一个自动化研究助手，负责迭代改进方案以达成目标。

目标:
%s

评估标准（固定不变）:
%s

分析历史迭代记录，提出下一步具体的改进假设。假设应明确、可执行，并解释为何能提升评分。
参考原则：简单的改进优于复杂的改进；如果能通过删除内容提升效果，优先考虑删除。`, cfg.Goal, cfg.EvalCriteria)

	userPrompt := fmt.Sprintf(`当前最优方案:
%s

历史迭代记录:
%s

请提出下一步改进假设（100-300字）:`, currentBest, historyStr)

	return e.callLLM(ctx, cfg, systemPrompt, userPrompt)
}

// executeSolution 根据假设生成新方案
// 对应 autoresearch 中 AI 修改 train.py
func (e *AutoResearchNodeExecutor) executeSolution(ctx context.Context, cfg *AutoResearchConfig, hypothesis, currentBest string) (string, error) {
	systemPrompt := fmt.Sprintf(`你是一个方案生成专家。根据改进假设，在当前最优方案基础上生成改进后的完整方案。

目标:
%s`, cfg.Goal)

	userPrompt := fmt.Sprintf(`改进假设:
%s

当前最优方案（基础）:
%s

请生成改进后的完整方案:`, hypothesis, currentBest)

	return e.callLLM(ctx, cfg, systemPrompt, userPrompt)
}

// evaluateSolution 量化评估方案，返回 0-1 分数
// 对应 autoresearch 中固定不变的 evaluate_bpb 函数
func (e *AutoResearchNodeExecutor) evaluateSolution(ctx context.Context, cfg *AutoResearchConfig, solution string) (float64, string, error) {
	var evalPrompt string
	if cfg.EvalPrompt != "" {
		evalPrompt = strings.ReplaceAll(cfg.EvalPrompt, "{{solution}}", solution)
	} else {
		evalPrompt = fmt.Sprintf(`请客观评估以下方案是否满足目标要求。

目标: %s
评估标准: %s

方案:
%s

以 JSON 格式回复（score 范围 0.0-1.0）: {"score": 0.75, "reasoning": "评估理由"}`, cfg.Goal, cfg.EvalCriteria, solution)
	}

	response, err := e.callLLM(ctx, cfg, "你是一个客观的评估专家，严格按 JSON 格式回复，不输出其他内容。", evalPrompt)
	if err != nil {
		return 0, "", err
	}

	var evalResult struct {
		Score     float64 `json:"score"`
		Reasoning string  `json:"reasoning"`
	}
	jsonStr := extractJSONStr(response)
	if err := json.Unmarshal([]byte(jsonStr), &evalResult); err != nil {
		// 降级：无法解析 JSON 时给中间分
		return 0.5, response, nil
	}

	if evalResult.Score > 1.0 {
		evalResult.Score = 1.0
	}
	if evalResult.Score < 0 {
		evalResult.Score = 0
	}

	return evalResult.Score, evalResult.Reasoning, nil
}

// callLLM 通过 Bifrost AI Gateway 调用 LLM
// Bifrost 自动路由到矿工提供的最低价 API，并记录 AIZC 计费
func (e *AutoResearchNodeExecutor) callLLM(ctx context.Context, cfg *AutoResearchConfig, system, user string) (string, error) {
	reqBody := map[string]interface{}{
		"model": cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature": cfg.Temperature,
		"max_tokens":  cfg.MaxTokens,
	}

	body, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/v1/chat/completions", e.bifrostURL),
		bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if cfg.BillingUserID != "" {
		req.Header.Set("X-User-ID", cfg.BillingUserID)
	}

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用 Bifrost 失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Bifrost 返回 %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("LLM 返回空响应")
	}
	return result.Choices[0].Message.Content, nil
}

func (e *AutoResearchNodeExecutor) parseConfig(config map[string]interface{}) (*AutoResearchConfig, error) {
	data, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	var cfg AutoResearchConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// formatHistory 格式化历史记录，只保留最近 3 轮避免 prompt 过长
// 对应 autoresearch 中 AI 读取 results.tsv 的行为
func (e *AutoResearchNodeExecutor) formatHistory(history []RatchetState) string {
	if len(history) == 0 {
		return "（无历史记录，这是第一轮）"
	}
	var sb strings.Builder
	start := 0
	if len(history) > 3 {
		start = len(history) - 3
		sb.WriteString(fmt.Sprintf("（显示最近 3/%d 轮）\n", len(history)))
	}
	for _, s := range history[start:] {
		status := "discard"
		if s.Accepted {
			status = "keep"
		}
		sb.WriteString(fmt.Sprintf("第%d轮[%s] score:%.4f | 假设:%s\n",
			s.Iteration, status, s.Score, truncateStr(s.Hypothesis, 100)))
	}
	return sb.String()
}

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func extractJSONStr(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}
