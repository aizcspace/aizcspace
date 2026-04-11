// Package api provides HTTP handlers for the agent evolution module.
//
// To avoid import cycles (evolution/api → evolution → evolution/api), this
// package defines local interfaces for everything it needs from the parent
// evolution package. The module.go wiring file adapts the concrete types.
package api

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ─── local interface definitions ─────────────────────────────────────────────
// These mirror the types and interfaces from the parent evolution package.
// Any concrete type that satisfies these interfaces can be injected.

// MutationCategory mirrors evolution.MutationCategory.
type MutationCategory = string

// EvolveStrategy mirrors evolution.EvolveStrategy.
type EvolveStrategy = string

// GeneConstraints mirrors evolution.GeneConstraints.
type GeneConstraints struct {
	MaxTokensPerMutation int      `json:"max_tokens_per_mutation"`
	RequireTests         bool     `json:"require_tests"`
	ForbiddenPatterns    []string `json:"forbidden_patterns"`
	EnvFingerprint       string   `json:"env_fingerprint,omitempty"`
	CooldownSeconds      int      `json:"cooldown_seconds"`
}

// Gene mirrors evolution.Gene for JSON binding.
type Gene struct {
	ID              string          `json:"id"`
	Type            string          `json:"type"`
	Category        MutationCategory `json:"category"`
	UserID          string          `json:"user_id"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	SignalsMatch    []string        `json:"signals_match"`
	Strategy        []string        `json:"strategy"`
	Constraints     GeneConstraints `json:"constraints"`
	Validation      []string        `json:"validation"`
	EpigeneticMarks []string        `json:"epigenetic_marks"`
	AssetID         string          `json:"asset_id,omitempty"`
	SuccessRate     float64         `json:"success_rate"`
	UsageCount      int             `json:"usage_count"`
	Version         int             `json:"version"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// Signal mirrors evolution.Signal.
type Signal struct {
	Name      string            `json:"name"`
	Source    string            `json:"source"`
	Severity  string            `json:"severity"`
	RawTag    string            `json:"raw_tag,omitempty"`
	Payload   map[string]interface{} `json:"payload"`
	Frequency int               `json:"frequency"`
	AgentID   string            `json:"agent_id"`
	UserID    string            `json:"user_id"`
	Timestamp time.Time         `json:"timestamp"`
}

// MemoryNode mirrors evolution.MemoryNode.
type MemoryNode struct {
	ID             string    `json:"id"`
	AgentID        string    `json:"agent_id"`
	UserID         string    `json:"user_id"`
	SignalSummary  string    `json:"signal_summary"`
	GeneID         string    `json:"gene_id"`
	Category       MutationCategory `json:"category"`
	Outcome        string    `json:"outcome"`
	ScoreDelta     float64   `json:"score_delta"`
	DetailsJSON    string    `json:"details_json"`
	EnvFingerprint string    `json:"env_fingerprint"`
	EmbeddingJSON  string    `json:"embedding_json"`
	Weight         float64   `json:"weight"`
	CreatedAt      time.Time `json:"created_at"`
}

// EvolutionEvent mirrors evolution.EvolutionEvent.
type EvolutionEvent struct {
	ID        string    `json:"id"`
	AgentID   string    `json:"agent_id"`
	SkillID   string    `json:"skill_id"`
	EventType string    `json:"event_type"`
	OldScore  float64   `json:"old_score"`
	NewScore  float64   `json:"new_score"`
	Accepted  bool      `json:"accepted"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

// Capsule mirrors evolution.Capsule.
type Capsule struct {
	ID                 string                 `json:"id"`
	SourceGeneID       string                 `json:"source_gene_id"`
	SourceEventID      string                 `json:"source_event_id"`
	UserID             string                 `json:"user_id"`
	AgentID            string                 `json:"agent_id"`
	Name               string                 `json:"name"`
	Description        string                 `json:"description"`
	Category           MutationCategory       `json:"category"`
	GeneSnapshot       Gene                   `json:"gene_snapshot"`
	ValidationEvidence map[string]interface{} `json:"validation_evidence"`
	IsPublic           bool                   `json:"is_public"`
	HubAssetID         string                 `json:"hub_asset_id,omitempty"`
	Downloads          int                    `json:"downloads"`
	ApplyCount         int                    `json:"apply_count"`
	SuccessRate        float64                `json:"success_rate"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

// CycleInput mirrors evolution.CycleInput.
type CycleInput struct {
	AgentID       string             `json:"agent_id"`
	UserID        string             `json:"user_id"`
	LogContent    string             `json:"log_content"`
	UserFeedbacks []string           `json:"user_feedbacks"`
	Metrics       map[string]float64 `json:"metrics"`
	EnvFingerprint string            `json:"env_fingerprint"`
	SkillIDs      []string           `json:"skill_ids"`
	ModelName     string             `json:"model_name"`
	ScoreBefore   float64            `json:"score_before"`
}

// ─── dependency interfaces ────────────────────────────────────────────────────

// Evolver is the subset of evolution.Evolver used by the handler.
type Evolver interface {
	Cycle(ctx context.Context, input CycleInput) (interface{}, error)
	RecordOutcome(ctx context.Context, outcomeID, agentID, userID string, accepted bool, scoreAfter float64, gene Gene, signals []Signal, envFingerprint string) error
	IsRunning() bool
	SetStrategy(strategy EvolveStrategy)
}

// GeneRepository is the subset of evolution.GeneRepository used by the handler.
type GeneRepository interface {
	ListByUserID(ctx context.Context, userID string) ([]Gene, error)
	GetByID(ctx context.Context, id string) (*Gene, error)
	Save(ctx context.Context, gene *Gene) error
}

// EventRepository is the subset of evolution.EvolutionEventRepository used by the handler.
type EventRepository interface {
	ListByAgentID(ctx context.Context, agentID string, limit int) ([]EvolutionEvent, error)
}

// CapsuleRepository is the subset of evolution.CapsuleRepository used by the handler.
type CapsuleRepository interface {
	Save(ctx context.Context, capsule *Capsule) error
	ListByUserID(ctx context.Context, userID string) ([]Capsule, error)
}

// MemoryRepository is the subset of evolution.MemoryGraphRepository used by the handler.
type MemoryRepository interface {
	ListByAgent(ctx context.Context, agentID, userID string) ([]MemoryNode, error)
}

// ─── handler ─────────────────────────────────────────────────────────────────

// Handler serves HTTP endpoints for the evolution module.
type Handler struct {
	evolver     Evolver
	geneRepo    GeneRepository
	eventRepo   EventRepository
	capsuleRepo CapsuleRepository
	memoryRepo  MemoryRepository
}

// NewHandler creates a new Handler.
func NewHandler(
	evolver Evolver,
	geneRepo GeneRepository,
	eventRepo EventRepository,
	capsuleRepo CapsuleRepository,
	memoryRepo MemoryRepository,
) *Handler {
	return &Handler{
		evolver:     evolver,
		geneRepo:    geneRepo,
		eventRepo:   eventRepo,
		capsuleRepo: capsuleRepo,
		memoryRepo:  memoryRepo,
	}
}

// RegisterRoutes mounts all evolution routes under /agents/:agent_id/evolution.
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	evo := router.Group("/agents/:agent_id/evolution")
	{
		evo.GET("/status", h.GetStatus)
		evo.POST("/evolve", h.TriggerEvolve)

		evo.GET("/events", h.ListEvents)
		evo.GET("/events/:event_id", h.GetEvent)
		evo.POST("/events/:event_id/outcome", h.RecordOutcome)

		evo.GET("/genes", h.ListGenes)
		evo.POST("/genes", h.InstallGene)
		evo.DELETE("/genes/:gene_id", h.DeleteGene)

		evo.POST("/solidify", h.Solidify)
		evo.GET("/capsules", h.ListCapsules)

		evo.GET("/memory", h.ListMemory)

		evo.PUT("/strategy", h.SetStrategy)
	}
}

// ─── helpers ────────────────────────────────────────────────────────────────

func getUserID(c *gin.Context) string {
	if uid := c.GetString("user_id"); uid != "" {
		return uid
	}
	if uid := c.GetHeader("X-User-ID"); uid != "" {
		return uid
	}
	return ""
}

func respondOK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func respondCreated(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

func respondError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

func newUUID() string {
	return uuid.New().String()
}

// ─── status ─────────────────────────────────────────────────────────────────

// GetStatus returns the current evolution engine state for an agent.
func (h *Handler) GetStatus(c *gin.Context) {
	agentID := c.Param("agent_id")
	respondOK(c, gin.H{
		"agent_id":   agentID,
		"is_running": h.evolver.IsRunning(),
	})
}

// ─── evolve ──────────────────────────────────────────────────────────────────

// TriggerEvolve runs one evolution cycle for the agent.
func (h *Handler) TriggerEvolve(c *gin.Context) {
	agentID := c.Param("agent_id")
	userID := getUserID(c)

	var req struct {
		LogContent    string             `json:"log_content"`
		UserFeedbacks []string           `json:"user_feedbacks"`
		Metrics       map[string]float64 `json:"metrics"`
		ScoreBefore   float64            `json:"score_before"`
		SkillIDs      []string           `json:"skill_ids"`
		ModelName     string             `json:"model_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	input := CycleInput{
		AgentID:       agentID,
		UserID:        userID,
		LogContent:    req.LogContent,
		UserFeedbacks: req.UserFeedbacks,
		Metrics:       req.Metrics,
		ScoreBefore:   req.ScoreBefore,
		SkillIDs:      req.SkillIDs,
		ModelName:     req.ModelName,
	}

	output, err := h.evolver.Cycle(c.Request.Context(), input)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, output)
}

// ─── events ──────────────────────────────────────────────────────────────────

// ListEvents lists recent evolution events for an agent.
// Query params: limit (default 20).
func (h *Handler) ListEvents(c *gin.Context) {
	agentID := c.Param("agent_id")
	limit := 20
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	events, err := h.eventRepo.ListByAgentID(c.Request.Context(), agentID, limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, events)
}

// GetEvent retrieves a single event by ID (linear scan over recent events).
func (h *Handler) GetEvent(c *gin.Context) {
	agentID := c.Param("agent_id")
	eventID := c.Param("event_id")

	events, err := h.eventRepo.ListByAgentID(c.Request.Context(), agentID, 200)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	for _, e := range events {
		if e.ID == eventID {
			respondOK(c, e)
			return
		}
	}
	respondError(c, http.StatusNotFound, "event not found")
}

// RecordOutcome records the AI execution result for a pending mutation.
func (h *Handler) RecordOutcome(c *gin.Context) {
	agentID := c.Param("agent_id")
	userID := getUserID(c)
	outcomeID := c.Param("event_id")

	var req struct {
		Accepted       bool    `json:"accepted"`
		ScoreAfter     float64 `json:"score_after"`
		Gene           Gene    `json:"gene"`
		Signals        []Signal `json:"signals"`
		EnvFingerprint string  `json:"env_fingerprint"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.evolver.RecordOutcome(
		c.Request.Context(),
		outcomeID, agentID, userID,
		req.Accepted, req.ScoreAfter,
		req.Gene, req.Signals, req.EnvFingerprint,
	); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, gin.H{"recorded": true})
}

// ─── genes ───────────────────────────────────────────────────────────────────

// ListGenes lists genes available to the user (private + public).
// Query param: category (optional filter).
func (h *Handler) ListGenes(c *gin.Context) {
	userID := getUserID(c)
	category := c.Query("category")

	genes, err := h.geneRepo.ListByUserID(c.Request.Context(), userID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if category != "" {
		filtered := genes[:0]
		for _, g := range genes {
			if g.Category == category {
				filtered = append(filtered, g)
			}
		}
		genes = filtered
	}
	respondOK(c, genes)
}

// InstallGene creates a new gene in the user's private library.
func (h *Handler) InstallGene(c *gin.Context) {
	userID := getUserID(c)

	var gene Gene
	if err := c.ShouldBindJSON(&gene); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if gene.ID == "" {
		gene.ID = newUUID()
	}
	gene.UserID = userID
	now := time.Now()
	gene.CreatedAt = now
	gene.UpdatedAt = now

	if err := h.geneRepo.Save(c.Request.Context(), &gene); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondCreated(c, gene)
}

// DeleteGene soft-deletes a gene from the user's private library by zeroing its payload.
// Public genes (user_id == "") are protected from deletion by users.
func (h *Handler) DeleteGene(c *gin.Context) {
	userID := getUserID(c)
	geneID := c.Param("gene_id")

	gene, err := h.geneRepo.GetByID(c.Request.Context(), geneID)
	if err != nil {
		respondError(c, http.StatusNotFound, "gene not found")
		return
	}
	if gene.UserID != userID {
		respondError(c, http.StatusForbidden, "cannot delete gene owned by another user")
		return
	}

	// GeneRepository has no hard-delete method; zero out the payload with a sentinel name.
	gene.Name = "[deleted]"
	gene.Strategy = nil
	gene.SignalsMatch = nil
	if err := h.geneRepo.Save(c.Request.Context(), gene); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// ─── solidify ────────────────────────────────────────────────────────────────

// Solidify manually creates a Capsule from a gene and optional outcome reference.
func (h *Handler) Solidify(c *gin.Context) {
	agentID := c.Param("agent_id")
	userID := getUserID(c)

	var req struct {
		GeneID             string                 `json:"gene_id" binding:"required"`
		OutcomeID          string                 `json:"outcome_id"`
		ValidationEvidence map[string]interface{} `json:"validation_evidence"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	gene, err := h.geneRepo.GetByID(c.Request.Context(), req.GeneID)
	if err != nil {
		respondError(c, http.StatusNotFound, "gene not found")
		return
	}

	now := time.Now()
	capsule := &Capsule{
		ID:                 newUUID(),
		SourceGeneID:       gene.ID,
		SourceEventID:      req.OutcomeID,
		UserID:             userID,
		AgentID:            agentID,
		Name:               "Capsule: " + gene.Name,
		Description:        "手动固化",
		Category:           gene.Category,
		GeneSnapshot:       *gene,
		ValidationEvidence: req.ValidationEvidence,
		IsPublic:           false,
		SuccessRate:        gene.SuccessRate,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := h.capsuleRepo.Save(c.Request.Context(), capsule); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondCreated(c, capsule)
}

// ─── capsules ────────────────────────────────────────────────────────────────

// ListCapsules lists all capsules belonging to the current user.
func (h *Handler) ListCapsules(c *gin.Context) {
	userID := getUserID(c)
	capsules, err := h.capsuleRepo.ListByUserID(c.Request.Context(), userID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondOK(c, capsules)
}

// ─── memory ──────────────────────────────────────────────────────────────────

// ListMemory lists memory nodes for the agent.
// Query param: limit (default 50).
func (h *Handler) ListMemory(c *gin.Context) {
	agentID := c.Param("agent_id")
	userID := getUserID(c)

	nodes, err := h.memoryRepo.ListByAgent(c.Request.Context(), agentID, userID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	limit := 50
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if limit < len(nodes) {
		nodes = nodes[:limit]
	}
	respondOK(c, nodes)
}

// ─── strategy ────────────────────────────────────────────────────────────────

// SetStrategy dynamically updates the evolution strategy.
// Body: {"strategy": "innovate" | "balanced" | "harden" | "repair-only"}
func (h *Handler) SetStrategy(c *gin.Context) {
	var req struct {
		Strategy EvolveStrategy `json:"strategy" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	h.evolver.SetStrategy(req.Strategy)
	respondOK(c, gin.H{"strategy": req.Strategy})
}

