# Backend Architecture Optimization Report

> Generated: 2026-03-30
> Scope: `/home/anzhe/gaas-platform/backend/` and related internal modules

---

## Executive Summary

The GAAS Platform backend is a large Go monolith with 40+ internal modules spanning AI infrastructure, marketplace, blockchain integration, and social features. This report analyzes the current architecture, identifies critical inconsistencies and duplication, and provides prioritized optimization recommendations.

**Overall Grade: C+** — Functional but architecturally immature. Heavy documentation debt, structural inconsistency across modules, and missing shared infrastructure are the primary blockers to production scale.

---

## 1. Current State Assessment

### 1.1 Module Inventory

| Module | Path | Status | Grade |
|--------|------|--------|-------|
| API Gateway | `backend/internal/api/` | Active | B |
| AIZC (Pod Mgmt) | `backend/internal/aizc/` | Active | B |
| Auth | `backend/internal/auth/` | Active | B |
| Billing | `backend/internal/billing/` | Active | B |
| DEX | `backend/internal/dex/` | Active | C |
| Ecommerce | `backend/internal/ecommerce/` | Recently added | B |
| Federated Learning | `backend/internal/federated/` | Recently added | C+ |
| Forum | `backend/internal/forum/` | Recently added | C+ |
| Harvester | `backend/internal/harvester/` | Active | B |
| Marketing | `backend/internal/marketing/` | Active | C+ |
| Miner v1 | `backend/internal/miner/` | Legacy / deprecated | D |
| Miner v2 | `backend/internal/miner/v2/` | Active | B |
| RAG | `backend/internal/rag/` | Active | B |
| RL | `backend/internal/rl/` | Active | C+ |
| Talent | `backend/internal/talent/` | Active | B |
| Video | `backend/internal/video/` | Recently added | C+ |
| Workspace | `backend/internal/workspace/` | Active | B |

### 1.2 Architecture Patterns Observed

**Positive Patterns:**
- Most modules use `gin` + `gorm` consistently.
- Domain-driven packages exist in newer modules (`video/domain/`, `ecommerce/models/`).
- `Module` struct + `NewModule()` + `RegisterRoutes()` pattern is emerging as a de-facto standard.
- Test coverage is documented and sometimes enforced (>80%).

**Negative Patterns:**
- Directory structure varies wildly between modules (see Section 3).
- Some modules mutate global state (e.g., `video` registers two handlers overlapping routes).
- Database schemas are documented in `CLAUDE.md` files but are often out of sync with actual `AutoMigrate` calls.
- Interservice communication is ad-hoc HTTP clients with scattered base URLs.

---

## 2. Identified Issues and Gaps

### 2.1 Critical: Structural Inconsistency Across Modules

There is **no enforced package layout**. Compare these five modules:

| Module | Handler Location | Service Location | Repository Location | Domain/Models |
|--------|------------------|------------------|---------------------|---------------|
| `miner/v2` | `api/handler.go` | `service/`, `account/`, `reward/` | Inline in service packages | `account/types.go`, `proxy/types.go` |
| `federated` | `api/handler.go` | `service/` | `store/` | `types.go` (constants only) |
| `video` | `handler/handler.go` + `api/handler.go` | `service/` | `repository/` | `domain/models.go` + `types/types.go` |
| `ecommerce` | `handler.go` (root) | `service/` | `repository/` | `models/` |
| `forum` | `api/handler.go` | `service/` | `repository/` | `types/types.go` |

**Impact:** Engineers cannot predict where code lives. Refactors are high-risk. Cross-module contributions require re-learning each module's convention.

### 2.2 High: Duplication of Concerns

#### A. Reward / Earnings Calculation
**Files:**
- `backend/internal/miner/v2/reward/calculator.go`
- `backend/internal/miner/earnings/calculator.go`
- `backend/internal/federated/service/calculator.go`

All three compute token-based rewards with platform fees and contributor splits. The logic is not shared. A change to the 80/20 split policy requires edits in three places.

#### B. VM / K8S Lifecycle Management
**Files:**
- `backend/internal/miner/v2/deployment/vm_manager.go`
- `backend/internal/harvester/service/vm.go`
- `backend/internal/aizc/pod/manager.go`
- `backend/internal/video/scheduler/scheduler.go` (uses Harvester client)

Each has its own abstraction over K8S Pod/VM creation, status tracking, and auto-scaling. `harvester` and `aizc` are the most mature; `miner/v2` reinvents parts of it.

#### C. Usage Tracking & Billing
**Files:**
- `backend/internal/miner/v2/gateway/usage_tracker.go`
- `backend/internal/billing/api/handler.go`
- `backend/internal/usage/` (exists but is thin)

`usage_tracker.go` is a well-written stats aggregator, but it lives inside `miner/v2/gateway/` and is not reusable. `billing` and `usage` modules should own this domain.

#### D. Router / Load Balancer Logic
**Files:**
- `backend/internal/miner/v2/router/router.go`
- `backend/internal/workspace/router/router.go`
- `backend/internal/harvester/` (has loadbalancer API but no Go implementation yet)

Both `miner/v2` and `workspace` implement priority/weighted/lowest-latency routing strategies independently.

### 2.3 High: Documentation-Code Drift

Every module has a `CLAUDE.md` (sometimes two: root + `.claude/CLAUDE.md`). These files contain:
- Database schemas (often not matching actual `AutoMigrate` calls)
- API endpoint lists (sometimes not matching registered routes)
- Architecture diagrams that do not reflect the actual package tree

**Examples of drift:**
- `video/CLAUDE.md` describes a `ModelRegistry` in `generation/`; the `module.go` wires a `*generation.ModelRegistry` but the directory `backend/internal/video/generation/` was not observed in glob results.
- `federated/CLAUDE.md` documents `api/handler.go` + `api/router.go`; actual files exist but `router.go` content is unknown. The module uses `api.RegisterRoutes(router, m.APIHandler)` which implies a centralized approach, inconsistent with other modules that call `m.Handler.RegisterRoutes(router)`.
- `forum/CLAUDE.md` documents `forum_topics`, `forum_posts`, `forum_reactions` tables with `VARCHAR(26)` IDs and BIGINT timestamps. The actual `forum/types/types.go` uses `uuid` primary keys with `time.Time` fields.

### 2.4 Medium: Inter-Service Communication Anti-Patterns

- Modules call each other via raw HTTP or direct function calls with no service mesh or message bus abstraction.
- `federated` has a `MinerIntegration` that syncs via `time.NewTicker(30 * time.Second)` — polling is fragile.
- `video` reads `DEERFLOW_URL` from `os.Getenv` directly inside `module.go`; there is no centralized config injection.
- `aizc` has two `module.go` files (root and `pod/module.go`) with overlapping concerns.

### 2.5 Medium: Legacy Module Accumulation

- `backend/internal/miner/` (v1) overlaps heavily with `miner/v2/` but is still present. It documents `registry/`, `deployment/`, `router/`, `earnings/` packages that were restructured in v2.
- `backend/internal/ecommerce-workbench/` exists alongside `backend/internal/ecommerce/`. They appear to be duplicates; only `ecommerce/` has a full `CLAUDE.md` and `module.go`.
- `backend/internal/community/` and `backend/internal/forum/` may overlap in purpose. `community` was in the git status as untracked, suggesting it is half-implemented or abandoned.

---

## 3. Specific Optimization Recommendations

### 3.1 Adopt a Standard Module Template (P0 — Do First)

Enforce the following package layout for **all** backend modules:

```
internal/<module>/
  ├── api/
  │   ├── handler.go        # HTTP handlers only
  │   └── router.go         # Route registration
  ├── domain/
  │   ├── models.go         # GORM structs + table names + domain methods
  │   └── errors.go         # Sentinel errors
  ├── repository/
  │   ├── interface.go      # Repository interfaces
  │   └── gorm.go           # GORM implementations
  ├── service/
  │   ├── service.go        # Business logic orchestration
  │   └── dto.go            # Internal request/response types
  ├── client/               # External HTTP/gRPC clients (optional)
  ├── worker/               # Background jobs (optional)
  ├── module.go             # Module struct, NewModule, RegisterRoutes, Start/Stop
  └── module_test.go        # Wiring tests
```

**Action items:**
1. Create `backend/internal/_template/` as a golden reference module.
2. Refactor `federated`, `forum`, and `video` to match this layout first (they are newest and smallest).
3. Update the backend `CLAUDE.md` to mandate this structure.

### 3.2 Extract Shared Libraries (P0)

Create or strengthen the following `pkg/` (or `internal/common/`) libraries:

| Shared Library | Current Duplication | Recommended Location |
|----------------|---------------------|----------------------|
| `pkg/reward` | `miner/v2/reward`, `miner/earnings`, `federated/service/calculator` | `pkg/reward/calculator.go` |
| `pkg/k8srunner` | `harvester/service/vm.go`, `aizc/pod/manager.go`, `miner/v2/deployment` | `pkg/k8srunner/runner.go` |
| `pkg/usage` | `miner/v2/gateway/usage_tracker.go`, `billing`, `usage/` | `pkg/usage/tracker.go` |
| `pkg/router` | `miner/v2/router`, `workspace/router` | `pkg/router/strategy.go` |
| `pkg/websocket` | `forum/websocket/`, `community/` (if active) | `pkg/websocket/hub.go` |

**Action items:**
1. Move `miner/v2/gateway/usage_tracker.go` → `pkg/usage/tracker.go` and generalize it (replace `MinerID` with `EntityID` + `EntityType`).
2. Move `miner/v2/router/strategy.go` → `pkg/router/strategy.go` and define a `Node` interface so both miner and workspace can use it.
3. Extract the reward calculation formula into `pkg/reward/calculator.go` with configurable ratio/fee/lock-duration.

### 3.3 Unify Configuration Injection (P1)

- Eliminate `os.Getenv` calls inside `module.go` files.
- Standardize on a single `config.Config` struct loaded by Viper in `cmd/server/main.go`.
- Pass sub-configs (e.g., `config.DeerFlowConfig`, `config.HarvesterConfig`) into `NewModule(cfg)`.

**Files to refactor:**
- `backend/internal/video/module.go:113-116` (reads `DEERFLOW_URL`)
- `backend/internal/video/module.go:125-128` (reads `KUBECONFIG`)
- `backend/internal/aizc/module.go` (if it reads env vars)

### 3.4 Consolidate or Delete Legacy Modules (P1)

| Decision | Module | Rationale |
|----------|--------|-----------|
| **Delete** | `backend/internal/miner/` (v1) | `miner/v2/` is the active path. |
| **Delete** | `backend/internal/ecommerce-workbench/` | `ecommerce/` is the canonical module. |
| **Evaluate** | `backend/internal/community/` | If abandoned, delete. If partially implemented, merge scope into `forum/` to avoid two community systems. |

### 3.5 Fix Forum Model Drift (P1)

The `forum` module has two competing schemas:
- `forum/CLAUDE.md` describes Mattermost-style tables with `VARCHAR(26)` IDs and BIGINT epoch timestamps.
- `forum/types/types.go` implements a simpler GORM model with UUIDs and `time.Time`.

**Recommendation:** Pick one schema. If the Mattermost-style schema is desired for future scalability, update `forum/types/types.go` to match it. If the simpler schema is sufficient, update `forum/CLAUDE.md` and remove unused table definitions. **Do not maintain both.**

### 3.6 Introduce a Service Registry / Event Bus (P2)

Current inter-service communication is tightly coupled. Recommend:
- Use `backend/internal/eventbus/` (already exists) as the internal message bus.
- Define domain events (e.g., `OrderPaid`, `ModelDeployed`, `ContributionRecorded`).
- Replace `federated` -> `miner` polling with async event consumption.

### 3.7 Establish a Single Source of Truth for CLAUDE.md (P2)

Many modules have **two** CLAUDE.md files:
- `<module>/CLAUDE.md`
- `<module>/.claude/CLAUDE.md`

These frequently contradict each other (e.g., `workspace`, `aizc`, `harvester`).

**Recommendation:**
- Keep only `<module>/CLAUDE.md`.
- Move `.claude/CLAUDE.md` content into it, then delete the `.claude/` subdirectories inside `backend/internal/`.
- Exception: root-level `.claude/` can remain for project-wide agent instructions.

---

## 4. Suggested Refactor Priorities

### Phase 1: Structural Foundation (Week 1-2)
1. Create `backend/internal/_template/` and document the standard module layout.
2. Delete `miner/` (v1) and `ecommerce-workbench/`.
3. Consolidate `forum` schemas — update code or docs, not both.

### Phase 2: Extract Shared Libraries (Week 3-4)
4. Move `usage_tracker.go` to `pkg/usage/` and adopt it in `billing` + `miner/v2`.
5. Extract `pkg/reward/` and migrate `miner/v2`, `federated`, and `miner/earnings`.
6. Extract `pkg/router/strategy.go` and migrate `miner/v2` + `workspace`.

### Phase 3: Config & Communication Cleanup (Week 5-6)
7. Remove all `os.Getenv` from `module.go` files; wire configs from `cmd/server/main.go`.
8. Define domain events in `eventbus/` and replace `federated` polling with events.

### Phase 4: Documentation Hygiene (Ongoing)
9. Merge `.claude/CLAUDE.md` files into parent `CLAUDE.md` and delete duplicates.
10. Add a CI check that warns when `CLAUDE.md` schemas diverge from `AutoMigrate` calls.

---

## 5. Module-Specific Quick Fixes

### `backend/internal/video/`
- **Issue:** Two handlers (`Handler` and `NewHandler`) registered on the same router group.
- **Fix:** Merge `api/handler.go` into `handler/handler.go` or delete the legacy generation API.
- **Issue:** ` os.Getenv("DEERFLOW_URL")` inside `module.go`.
- **Fix:** Inject via `Config`.

### `backend/internal/federated/`
- **Issue:** `store/` package contains repositories but is not named `repository/`.
- **Fix:** Rename `store/` -> `repository/` and split `contribution_repo.go` / `reward_repo.go`.
- **Issue:** `types.go` only contains constants; no domain models.
- **Fix:** Move `service/contribution.go` types into `domain/models.go`.

### `backend/internal/ecommerce/`
- **Issue:** `handler.go` is at the module root, violating the `api/` convention.
- **Fix:** Move to `api/handler.go` and `api/router.go`.

### `backend/internal/forum/`
- **Issue:** `types/types.go` models mismatch `CLAUDE.md` schema.
- **Fix:** Align IDs (VARCHAR vs UUID) and timestamps (BIGINT vs time.Time).

### `backend/internal/aizc/`
- **Issue:** Two `module.go` files (root and `pod/module.go`) with overlapping concerns.
- **Fix:** Move `pod/module.go` logic into root `module.go` or delete if unused.

### `backend/internal/miner/v2/`
- **Issue:** `gateway/usage_tracker.go` is module-specific but should be platform-wide.
- **Fix:** Move to `pkg/usage/`.

---

## 6. Conclusion

The GAAS backend is feature-rich but architecturally heterogeneous. The most impactful improvements are:

1. **Enforce a single module layout** so engineers can navigate predictably.
2. **Extract duplicated concerns** (rewards, usage tracking, routing, K8S runners) into shared libraries.
3. **Delete or merge legacy modules** (`miner/v1`, `ecommerce-workbench`, stray `community` code).
4. **Unify configuration** and replace env-var reads with injected configs.
5. **Reconcile documentation with code** — especially in `forum` and modules with dual `CLAUDE.md` files.

These changes will reduce ongoing development friction, lower bug rates from duplicated logic, and make the codebase approachable for new contributors.
