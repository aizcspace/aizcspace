package evolution

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"text/template"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// MutationEngine 变异引擎
// ---------------------------------------------------------------------------

// MutationEngine 根据信号和选定的 Gene 生成结构化的进化提示词，
// 并将变异记录写入持久化存储。
//
// 设计原则：
//   - 引擎本身不执行代码修改，只生成提示词
//   - 提示词发送给 Bifrost AI Gateway，由外部 AI（Claude / AIZC）执行
//   - 所有变异记录可审计，支持回滚
type MutationEngine struct {
	eventRepo    EvolutionEventRepository
	mutationRepo MutationRepository
	bifrost      *BifrostClient
	logger       *slog.Logger
}

// EvolutionEventRepository 进化事件存储接口
type EvolutionEventRepository interface {
	Save(ctx context.Context, event *EvolutionEvent) error
	ListByAgentID(ctx context.Context, agentID string, limit int) ([]EvolutionEvent, error)
}

// MutationRepository 变异记录存储接口
type MutationRepository interface {
	Save(ctx context.Context, mutation *Mutation) error
	GetByID(ctx context.Context, id string) (*Mutation, error)
	UpdateStatus(ctx context.Context, id, status string) error
	ListByAgentID(ctx context.Context, agentID string, limit int) ([]Mutation, error)
}

// NewMutationEngine 创建变异引擎
func NewMutationEngine(
	eventRepo EvolutionEventRepository,
	mutationRepo MutationRepository,
	bifrostURL string,
	model string,
	logger *slog.Logger,
) *MutationEngine {
	if logger == nil {
		logger = slog.Default()
	}
	return &MutationEngine{
		eventRepo:    eventRepo,
		mutationRepo: mutationRepo,
		bifrost:      newBifrostClient(bifrostURL, model),
		logger:       logger,
	}
}

// ---------------------------------------------------------------------------
// 变异结果
// ---------------------------------------------------------------------------

// MutationResult 变异引擎的完整输出
type MutationResult struct {
	Mutation    Mutation
	Prompt      string // 生成的进化提示词
	AIResponse  string // Bifrost 的 AI 响应（仅在 auto 模式下有值）
	NeedsReview bool   // 是否需要人工确认（review 模式）
}

// ---------------------------------------------------------------------------
// 核心方法
// ---------------------------------------------------------------------------

// Build 根据信号和 Gene 构建一次变异
//
// 流程：
//  1. 推断变异类型（repair / optimize / innovate）
//  2. 渲染 GEP 提示词模板
//  3. 持久化 Mutation 记录（status = pending 或 approved）
//  4. 记录 EvolutionEvent
//  5. 若 cfg.EnableAutoMutation，则调用 Bifrost 自动执行
func (e *MutationEngine) Build(
	ctx context.Context,
	signals []Signal,
	match *GeneMatchResult,
	agentID, userID string,
	cfg EvolveConfig,
) (*MutationResult, error) {
	if match == nil {
		return nil, fmt.Errorf("mutation_engine: no gene selected")
	}

	gene := match.Gene
	category := e.inferCategory(signals, gene, cfg)
	prompt := e.renderPrompt(signals, gene, category, agentID)

	now := time.Now()
	mutID := uuid.New().String()

	initialStatus := "pending"
	needsReview := true
	if cfg.Mode == EvolveModeLoop && cfg.EnableAutoMutation {
		initialStatus = "approved"
		needsReview = false
	}

	mut := Mutation{
		ID:             mutID,
		Category:       category,
		TriggerSignals: SignalNames(signals),
		GeneID:         gene.ID,
		GeneName:       gene.Name,
		Prompt:         prompt,
		Status:         initialStatus,
		AgentID:        agentID,
		UserID:         userID,
		CreatedAt:      now,
	}

	if err := e.mutationRepo.Save(ctx, &mut); err != nil {
		return nil, fmt.Errorf("mutation_engine: save mutation: %w", err)
	}

	// 记录 EvolutionEvent
	event := &EvolutionEvent{
		ID:        uuid.New().String(),
		AgentID:   agentID,
		SkillID:   gene.AssetID,
		EventType: "mutation",
		Detail:    fmt.Sprintf("gene:%s category:%s signals:%v", gene.ID, category, SignalNames(signals)),
		CreatedAt: now,
	}
	if err := e.eventRepo.Save(ctx, event); err != nil {
		e.logger.WarnContext(ctx, "mutation_engine: failed to save evolution event", "error", err)
	}
	mut.EventID = event.ID

	result := &MutationResult{
		Mutation:    mut,
		Prompt:      prompt,
		NeedsReview: needsReview,
	}

	// 自动模式：调用 Bifrost 执行
	if cfg.EnableAutoMutation && cfg.Mode == EvolveModeLoop {
		aiResp, err := e.bifrost.Complete(ctx, prompt)
		if err != nil {
			e.logger.ErrorContext(ctx, "mutation_engine: bifrost completion failed",
				"mutation_id", mutID,
				"error", err,
			)
			_ = e.mutationRepo.UpdateStatus(ctx, mutID, "failed")
		} else {
			result.AIResponse = aiResp
			execNow := time.Now()
			mut.ExecutedAt = &execNow
			_ = e.mutationRepo.UpdateStatus(ctx, mutID, "executing")
		}
	}

	e.logger.InfoContext(ctx, "mutation_engine: mutation built",
		"mutation_id", mutID,
		"category", category,
		"gene_name", gene.Name,
		"needs_review", needsReview,
	)

	return result, nil
}

// RecordOutcome 记录变异结果（进化循环结束后调用）
func (e *MutationEngine) RecordOutcome(
	ctx context.Context,
	mutationID string,
	accepted bool,
	scoreBefore, scoreAfter float64,
) error {
	status := "succeeded"
	if !accepted {
		status = "failed"
	}
	if err := e.mutationRepo.UpdateStatus(ctx, mutationID, status); err != nil {
		return fmt.Errorf("mutation_engine: update status: %w", err)
	}

	e.logger.InfoContext(ctx, "mutation_engine: outcome recorded",
		"mutation_id", mutationID,
		"accepted", accepted,
		"score_delta", scoreAfter-scoreBefore,
	)
	return nil
}

// ---------------------------------------------------------------------------
// 类型推断
// ---------------------------------------------------------------------------

// inferCategory 根据信号特征和进化策略推断变异类型
func (e *MutationEngine) inferCategory(
	signals []Signal,
	gene Gene,
	cfg EvolveConfig,
) MutationCategory {
	// 策略 repair-only：强制修复
	if cfg.Strategy == StrategyRepairOnly {
		return MutationRepair
	}

	// 优先使用 Gene 自身的类别
	if gene.Category != "" {
		return gene.Category
	}

	// 根据主导信号类型推断
	hasCritical := false
	hasOpportunity := false

	for _, sig := range signals {
		switch sig.Severity {
		case SignalSeverityCritical, SignalSeverityHigh:
			hasCritical = true
		}
		switch sig.Name {
		case SignalStableSuccessPlateau, SignalUserFeatureRequest, SignalCapabilityGap:
			hasOpportunity = true
		}
	}

	switch {
	case hasCritical:
		return MutationRepair
	case hasOpportunity && cfg.Strategy == StrategyInnovate:
		return MutationInnovate
	case hasOpportunity && cfg.Strategy == StrategyHarden:
		return MutationOptimize
	case hasOpportunity:
		return MutationOptimize
	default:
		return MutationRepair
	}
}

// ---------------------------------------------------------------------------
// 提示词渲染
// ---------------------------------------------------------------------------

// gepPromptTemplate GEP 标准提示词模板
// 模板变量与 GEP 协议字段对齐
const gepPromptTemplate = `# GEP Evolution Prompt

## Context
- **Agent ID**: {{ .AgentID }}
- **Gene**: {{ .GeneName }} ({{ .GeneID }})
- **Mutation Category**: {{ .Category }}
- **Generated At**: {{ .Timestamp }}

## Triggered Signals
{{ range .Signals }}- **{{ .Name }}** (source: {{ .Source }}, severity: {{ .Severity }}, freq: {{ .Frequency }})
{{ end }}

## Evolution Strategy (from Gene: {{ .GeneName }})
{{ range $i, $step := .Strategy }}{{ inc $i }}. {{ $step }}
{{ end }}

## Constraints
- Max tokens per change: {{ .MaxTokens }}
- Require tests: {{ .RequireTests }}
{{ if .ForbiddenPatterns }}- Forbidden patterns: {{ join .ForbiddenPatterns ", " }}{{ end }}

## Validation Criteria
{{ range .Validation }}- {{ . }}
{{ end }}

## Instructions
You are an AI code evolution assistant. Based on the triggered signals and gene strategy above:

1. Analyze the root cause of each signal
2. Apply the strategy steps in order
3. Generate specific, actionable code changes
4. Ensure all validation criteria will be met after your changes
5. Do NOT introduce breaking changes
6. Add appropriate tests if required
7. Format your response as:
   - **Analysis**: root cause analysis
   - **Changes**: specific code changes (use diff format)
   - **Validation**: how to verify the changes meet criteria
   - **Risks**: potential risks and mitigations

{{ if .EpigeneticMarks }}## Tags
{{ join .EpigeneticMarks ", " }}{{ end }}
`

type promptData struct {
	AgentID         string
	GeneID          string
	GeneName        string
	Category        MutationCategory
	Signals         []Signal
	Strategy        []string
	Validation      []string
	EpigeneticMarks []string
	MaxTokens       int
	RequireTests    bool
	ForbiddenPatterns []string
	Timestamp       string
}

var gepTpl = template.Must(
	template.New("gep").Funcs(template.FuncMap{
		"inc":  func(i int) int { return i + 1 },
		"join": strings.Join,
	}).Parse(gepPromptTemplate),
)

// renderPrompt 渲染 GEP 进化提示词
func (e *MutationEngine) renderPrompt(
	signals []Signal,
	gene Gene,
	category MutationCategory,
	agentID string,
) string {
	data := promptData{
		AgentID:           agentID,
		GeneID:            gene.ID,
		GeneName:          gene.Name,
		Category:          category,
		Signals:           signals,
		Strategy:          gene.Strategy,
		Validation:        gene.Validation,
		EpigeneticMarks:   gene.EpigeneticMarks,
		MaxTokens:         gene.Constraints.MaxTokensPerMutation,
		RequireTests:      gene.Constraints.RequireTests,
		ForbiddenPatterns: gene.Constraints.ForbiddenPatterns,
		Timestamp:         time.Now().UTC().Format(time.RFC3339),
	}

	var buf bytes.Buffer
	if err := gepTpl.Execute(&buf, data); err != nil {
		e.logger.Error("mutation_engine: failed to render prompt", "error", err)
		return fmt.Sprintf("GEP Evolution: agent=%s gene=%s category=%s", agentID, gene.ID, category)
	}
	return buf.String()
}

// ---------------------------------------------------------------------------
// BifrostClient —  AI Gateway 客户端（仅用于 auto 模式）
// ---------------------------------------------------------------------------

// BifrostClient 封装对 Bifrost AI Gateway 的 HTTP 调用
type BifrostClient struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

func newBifrostClient(baseURL, model string) *BifrostClient {
	return &BifrostClient{
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

type bifrostRequest struct {
	Model    string              `json:"model"`
	Messages []bifrostMessage    `json:"messages"`
	MaxTokens int               `json:"max_tokens"`
}

type bifrostMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type bifrostResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Complete 调用 Bifrost 完成一次 AI 补全
func (c *BifrostClient) Complete(ctx context.Context, prompt string) (string, error) {
	reqBody := bifrostRequest{
		Model: c.model,
		Messages: []bifrostMessage{
			{Role: "system", Content: "You are a code evolution assistant. Follow the GEP (Genome Evolution Protocol) instructions precisely."},
			{Role: "user", Content: prompt},
		},
		MaxTokens: 4096,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("bifrost: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("bifrost: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("bifrost: do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("bifrost: status %d: %s", resp.StatusCode, string(data))
	}

	var result bifrostResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("bifrost: decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("bifrost: empty choices in response")
	}
	return result.Choices[0].Message.Content, nil
}
