// Package evolution wires the GEP evolution engine with its infrastructure dependencies.
//
// Usage:
//
//	mod, err := evolution.NewModule(db, bifrostURL, logger)
//	if err != nil { ... }
//	mod.RegisterRoutes(apiGroup)
package evolution

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	evapi "gaas-platform/backend/internal/agent/evolution/api"
	evrepo "gaas-platform/backend/internal/agent/evolution/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module bundles the Evolver and its HTTP Handler.
type Module struct {
	Handler *evapi.Handler
	Evolver *Evolver
}

// NewModule initialises all repository implementations, runs AutoMigrate,
// wires the Evolver, and constructs the HTTP Handler.
//
// bifrostURL is the Bifrost AI Gateway base URL used by MutationEngine in auto mode.
// Pass an empty string to fall back to the DefaultEvolveConfig value.
func NewModule(db *gorm.DB, bifrostURL string, logger *slog.Logger) (*Module, error) {
	if logger == nil {
		logger = slog.Default()
	}

	// ── repositories ─────────────────────────────────────────────────────────

	geneRepo, err := evrepo.NewGeneRepo(db)
	if err != nil {
		return nil, fmt.Errorf("evolution: migrate gene: %w", err)
	}

	eventRepo, err := evrepo.NewEventRepo(db)
	if err != nil {
		return nil, fmt.Errorf("evolution: migrate event: %w", err)
	}

	mutationRepo, err := evrepo.NewMutationRepo(db)
	if err != nil {
		return nil, fmt.Errorf("evolution: migrate mutation: %w", err)
	}

	memoryRepo, err := evrepo.NewMemoryRepo(db)
	if err != nil {
		return nil, fmt.Errorf("evolution: migrate memory: %w", err)
	}

	reflectRepo, err := evrepo.NewReflectionRepo(db)
	if err != nil {
		return nil, fmt.Errorf("evolution: migrate reflection: %w", err)
	}

	outcomeRepo, err := evrepo.NewOutcomeRepo(db)
	if err != nil {
		return nil, fmt.Errorf("evolution: migrate outcome: %w", err)
	}

	capsuleRepo, err := evrepo.NewCapsuleRepo(db)
	if err != nil {
		return nil, fmt.Errorf("evolution: migrate capsule: %w", err)
	}

	// ── evolver ──────────────────────────────────────────────────────────────

	cfg := DefaultEvolveConfig()
	if bifrostURL != "" {
		cfg.BifrostURL = bifrostURL
	}

	// ── infra adapters: bridge repository model types → domain interfaces ────
	// Each infra adapter wraps a concrete *evrepo.XxxRepo and satisfies the
	// evolution-domain interface by JSON-converting the model structs.

	geneInfra := &geneInfraAdapter{r: geneRepo}
	eventInfra := &eventInfraAdapter{r: eventRepo}
	mutationInfra := &mutationInfraAdapter{r: mutationRepo}
	memoryInfra := &memoryInfraAdapter{r: memoryRepo}
	reflectInfra := &reflectInfraAdapter{r: reflectRepo}
	outcomeInfra := &outcomeInfraAdapter{r: outcomeRepo}
	capsuleInfra := &capsuleInfraAdapter{r: capsuleRepo}

	deps := EvolverDeps{
		GeneRepo:     geneInfra,
		EventRepo:    eventInfra,
		MutationRepo: mutationInfra,
		MemoryRepo:   memoryInfra,
		ReflectRepo:  reflectInfra,
		OutcomeRepo:  outcomeInfra,
		CapsuleRepo:  capsuleInfra,
		HubURL:       "",
		Logger:       logger,
	}

	evolver := NewEvolver(cfg, deps)

	// ── api adapters: bridge domain types ↔ api handler types ────────────────

	evolverAdapter := &evolverAdapter{e: evolver}
	geneRepoAdapter := &geneRepoAdapter{r: geneInfra}
	eventRepoAdapter := &eventRepoAdapter{r: eventInfra}
	capsuleRepoAdapter := &capsuleRepoAdapter{r: capsuleInfra}
	memoryRepoAdapter := &memoryRepoAdapter{r: memoryInfra}

	// ── handler ──────────────────────────────────────────────────────────────

	handler := evapi.NewHandler(
		evolverAdapter,
		geneRepoAdapter,
		eventRepoAdapter,
		capsuleRepoAdapter,
		memoryRepoAdapter,
	)

	logger.Info("evolution module initialised",
		"bifrost_url", cfg.BifrostURL,
		"strategy", cfg.Strategy,
		"mode", cfg.Mode,
	)

	return &Module{
		Handler: handler,
		Evolver: evolver,
	}, nil
}

// RegisterRoutes mounts the evolution API onto the provided router group.
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	m.Handler.RegisterRoutes(router)
}

// ─── adapters ────────────────────────────────────────────────────────────────
// Adapters bridge the domain (evolution.*) types and the api (evapi.*) types.
// We use JSON serialization as a simple, dependency-free conversion.

func convert(src, dst interface{}) error {
	b, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}

// evolverAdapter wraps *Evolver to satisfy evapi.Evolver.
type evolverAdapter struct{ e *Evolver }

func (a *evolverAdapter) Cycle(ctx context.Context, input evapi.CycleInput) (interface{}, error) {
	var domainInput CycleInput
	if err := convert(input, &domainInput); err != nil {
		return nil, err
	}
	return a.e.Cycle(ctx, domainInput)
}

func (a *evolverAdapter) RecordOutcome(
	ctx context.Context,
	outcomeID, agentID, userID string,
	accepted bool, scoreAfter float64,
	gene evapi.Gene, signals []evapi.Signal, envFingerprint string,
) error {
	var domainGene Gene
	var domainSignals []Signal
	if err := convert(gene, &domainGene); err != nil {
		return err
	}
	if err := convert(signals, &domainSignals); err != nil {
		return err
	}
	return a.e.RecordOutcome(ctx, outcomeID, agentID, userID, accepted, scoreAfter, domainGene, domainSignals, envFingerprint)
}

func (a *evolverAdapter) IsRunning() bool                          { return a.e.IsRunning() }
func (a *evolverAdapter) SetStrategy(s evapi.EvolveStrategy)       { a.e.SetStrategy(EvolveStrategy(s)) }

// geneRepoAdapter wraps GeneRepository to satisfy evapi.GeneRepository.
type geneRepoAdapter struct{ r GeneRepository }

func (a *geneRepoAdapter) ListByUserID(ctx context.Context, userID string) ([]evapi.Gene, error) {
	domain, err := a.r.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []evapi.Gene
	if err := convert(domain, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (a *geneRepoAdapter) GetByID(ctx context.Context, id string) (*evapi.Gene, error) {
	domain, err := a.r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var out evapi.Gene
	if err := convert(domain, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (a *geneRepoAdapter) Save(ctx context.Context, gene *evapi.Gene) error {
	var domain Gene
	if err := convert(gene, &domain); err != nil {
		return err
	}
	return a.r.Save(ctx, &domain)
}

// eventRepoAdapter wraps EvolutionEventRepository to satisfy evapi.EventRepository.
type eventRepoAdapter struct{ r EvolutionEventRepository }

func (a *eventRepoAdapter) ListByAgentID(ctx context.Context, agentID string, limit int) ([]evapi.EvolutionEvent, error) {
	domain, err := a.r.ListByAgentID(ctx, agentID, limit)
	if err != nil {
		return nil, err
	}
	var out []evapi.EvolutionEvent
	if err := convert(domain, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// capsuleRepoAdapter wraps CapsuleRepository to satisfy evapi.CapsuleRepository.
type capsuleRepoAdapter struct{ r CapsuleRepository }

func (a *capsuleRepoAdapter) Save(ctx context.Context, capsule *evapi.Capsule) error {
	var domain Capsule
	if err := convert(capsule, &domain); err != nil {
		return err
	}
	return a.r.Save(ctx, &domain)
}

func (a *capsuleRepoAdapter) ListByUserID(ctx context.Context, userID string) ([]evapi.Capsule, error) {
	domain, err := a.r.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []evapi.Capsule
	if err := convert(domain, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// memoryRepoAdapter wraps MemoryGraphRepository to satisfy evapi.MemoryRepository.
type memoryRepoAdapter struct{ r MemoryGraphRepository }

func (a *memoryRepoAdapter) ListByAgent(ctx context.Context, agentID, userID string) ([]evapi.MemoryNode, error) {
	domain, err := a.r.ListByAgent(ctx, agentID, userID)
	if err != nil {
		return nil, err
	}
	var out []evapi.MemoryNode
	if err := convert(domain, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ─── infra adapters ───────────────────────────────────────────────────────────
// These adapters wrap *evrepo.* concrete types and satisfy the evolution.*
// domain interfaces required by EvolverDeps. JSON conversion bridges the
// local GORM model types (evrepo.*Model) and the domain types (evolution.*).

// geneInfraAdapter wraps *evrepo.GeneRepo to satisfy evolution.GeneRepository.
type geneInfraAdapter struct{ r *evrepo.GeneRepo }

func (a *geneInfraAdapter) ListByUserID(ctx context.Context, userID string) ([]Gene, error) {
	models, err := a.r.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []Gene
	return out, convert(models, &out)
}

func (a *geneInfraAdapter) GetByID(ctx context.Context, id string) (*Gene, error) {
	m, err := a.r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var out Gene
	return &out, convert(m, &out)
}

func (a *geneInfraAdapter) Save(ctx context.Context, gene *Gene) error {
	var m evrepo.GeneModel
	if err := convert(gene, &m); err != nil {
		return err
	}
	return a.r.Save(ctx, &m)
}

func (a *geneInfraAdapter) IncrementUsage(ctx context.Context, geneID string) error {
	return a.r.IncrementUsage(ctx, geneID)
}

func (a *geneInfraAdapter) UpdateSuccessRate(ctx context.Context, geneID string, rate float64) error {
	return a.r.UpdateSuccessRate(ctx, geneID, rate)
}

func (a *geneInfraAdapter) ListAppliedRecently(ctx context.Context, agentID, envFingerprint string, withinSec int) ([]string, error) {
	return a.r.ListAppliedRecently(ctx, agentID, envFingerprint, withinSec)
}

// eventInfraAdapter wraps *evrepo.EventRepo to satisfy evolution.EvolutionEventRepository.
type eventInfraAdapter struct{ r *evrepo.EventRepo }

func (a *eventInfraAdapter) Save(ctx context.Context, event *EvolutionEvent) error {
	var m evrepo.EvolutionEventModel
	if err := convert(event, &m); err != nil {
		return err
	}
	return a.r.Save(ctx, &m)
}

func (a *eventInfraAdapter) ListByAgentID(ctx context.Context, agentID string, limit int) ([]EvolutionEvent, error) {
	models, err := a.r.ListByAgentID(ctx, agentID, limit)
	if err != nil {
		return nil, err
	}
	var out []EvolutionEvent
	return out, convert(models, &out)
}

// mutationInfraAdapter wraps *evrepo.MutationRepo to satisfy evolution.MutationRepository.
type mutationInfraAdapter struct{ r *evrepo.MutationRepo }

func (a *mutationInfraAdapter) Save(ctx context.Context, mutation *Mutation) error {
	var m evrepo.MutationModel
	if err := convert(mutation, &m); err != nil {
		return err
	}
	return a.r.Save(ctx, &m)
}

func (a *mutationInfraAdapter) GetByID(ctx context.Context, id string) (*Mutation, error) {
	m, err := a.r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var out Mutation
	return &out, convert(m, &out)
}

func (a *mutationInfraAdapter) UpdateStatus(ctx context.Context, id, status string) error {
	return a.r.UpdateStatus(ctx, id, status)
}

func (a *mutationInfraAdapter) ListByAgentID(ctx context.Context, agentID string, limit int) ([]Mutation, error) {
	models, err := a.r.ListByAgentID(ctx, agentID, limit)
	if err != nil {
		return nil, err
	}
	var out []Mutation
	return out, convert(models, &out)
}

// memoryInfraAdapter wraps *evrepo.MemoryRepo to satisfy evolution.MemoryGraphRepository.
type memoryInfraAdapter struct{ r *evrepo.MemoryRepo }

func (a *memoryInfraAdapter) Save(ctx context.Context, node *MemoryNode) error {
	var m evrepo.MemoryNodeModel
	if err := convert(node, &m); err != nil {
		return err
	}
	return a.r.Save(ctx, &m)
}

func (a *memoryInfraAdapter) ListByAgent(ctx context.Context, agentID, userID string) ([]MemoryNode, error) {
	models, err := a.r.ListByAgent(ctx, agentID, userID)
	if err != nil {
		return nil, err
	}
	var out []MemoryNode
	return out, convert(models, &out)
}

func (a *memoryInfraAdapter) DeleteByID(ctx context.Context, id string) error {
	return a.r.DeleteByID(ctx, id)
}

func (a *memoryInfraAdapter) UpdateWeight(ctx context.Context, id string, weight float64) error {
	return a.r.UpdateWeight(ctx, id, weight)
}

// reflectInfraAdapter wraps *evrepo.ReflectionRepo to satisfy evolution.ReflectionRepository.
type reflectInfraAdapter struct{ r *evrepo.ReflectionRepo }

func (a *reflectInfraAdapter) Save(ctx context.Context, report *ReflectionReport) error {
	var m evrepo.ReflectionReportModel
	if err := convert(report, &m); err != nil {
		return err
	}
	return a.r.Save(ctx, &m)
}

func (a *reflectInfraAdapter) GetLatest(ctx context.Context, agentID, userID string) (*ReflectionReport, error) {
	m, err := a.r.GetLatest(ctx, agentID, userID)
	if err != nil {
		return nil, err
	}
	var out ReflectionReport
	return &out, convert(m, &out)
}

func (a *reflectInfraAdapter) ListByAgent(ctx context.Context, agentID, userID string, limit int) ([]ReflectionReport, error) {
	models, err := a.r.ListByAgent(ctx, agentID, userID, limit)
	if err != nil {
		return nil, err
	}
	var out []ReflectionReport
	return out, convert(models, &out)
}

// outcomeInfraAdapter wraps *evrepo.OutcomeRepo to satisfy evolution.OutcomeRepository.
type outcomeInfraAdapter struct{ r *evrepo.OutcomeRepo }

func (a *outcomeInfraAdapter) Save(ctx context.Context, record *OutcomeRecord) error {
	var m evrepo.OutcomeRecordModel
	if err := convert(record, &m); err != nil {
		return err
	}
	return a.r.Save(ctx, &m)
}

func (a *outcomeInfraAdapter) ListByAgent(ctx context.Context, agentID, userID string, since time.Time) ([]OutcomeRecord, error) {
	models, err := a.r.ListByAgent(ctx, agentID, userID, since)
	if err != nil {
		return nil, err
	}
	var out []OutcomeRecord
	return out, convert(models, &out)
}

func (a *outcomeInfraAdapter) MarkRLPublished(ctx context.Context, id string) error {
	return a.r.MarkRLPublished(ctx, id)
}

// capsuleInfraAdapter wraps *evrepo.CapsuleRepo to satisfy evolution.CapsuleRepository.
type capsuleInfraAdapter struct{ r *evrepo.CapsuleRepo }

func (a *capsuleInfraAdapter) Save(ctx context.Context, capsule *Capsule) error {
	var m evrepo.CapsuleModel
	if err := convert(capsule, &m); err != nil {
		return err
	}
	return a.r.Save(ctx, &m)
}

func (a *capsuleInfraAdapter) GetByID(ctx context.Context, id string) (*Capsule, error) {
	m, err := a.r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	var out Capsule
	return &out, convert(m, &out)
}

func (a *capsuleInfraAdapter) ListByUserID(ctx context.Context, userID string) ([]Capsule, error) {
	models, err := a.r.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []Capsule
	return out, convert(models, &out)
}

func (a *capsuleInfraAdapter) UpdateHubAssetID(ctx context.Context, id, hubAssetID string) error {
	return a.r.UpdateHubAssetID(ctx, id, hubAssetID)
}

func (a *capsuleInfraAdapter) IncrementApply(ctx context.Context, id string, success bool) error {
	return a.r.IncrementApply(ctx, id, success)
}
