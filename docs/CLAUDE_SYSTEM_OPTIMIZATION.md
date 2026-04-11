# GAAS Platform CLAUDE System Optimization Plan

**Version**: v1.0
**Date**: 2026-03-30
**Scope**: `.claude/` configuration, agent definitions, skills, context management, model routing, and documentation structure for GAAS Platform.

---

## Executive Summary

This document identifies concrete improvements for the GAAS Platform CLAUDE system based on deep analysis of:

1. **Current GAAS configuration**: `/home/anzhe/gaas-platform/.claude/CLAUDE.md`, `CLAUDE.md`, `config.json`, `settings.local.json`
2. **Reference projects**:
   - `everything-claude-code/` (skills, commands, rules, contexts, agent management)
   - `learn-claude-code/` (subagents, context compression, task system)
   - `Claude-Code-Game-Studios/` (48-agent coordination, session state)
   - `agency-agents/` (domain agent prompt patterns)
   - `autoresearch/` (program.md human-agent interface)
   - `get-shit-done/` (spec-driven development, XML planning)
   - `superpowers/` (hooks, commands, skills)
   - `deer-flow/` (skill registry, memory, sandbox)
   - `editor/` (AGENTS.md multi-agent coordination)

### Key Findings

| Area | Current State | Gap Severity |
|------|---------------|--------------|
| Agent definitions | Flat table in `.claude/CLAUDE.md`, no markdown agent files | High |
| Skills | Only external skill names listed; no project-specific custom skills | High |
| Context management | No `contexts/` directory, no mode switching (dev/research/review) | High |
| Rules | No `.claude/rules/` directory | Medium |
| Commands | No `.claude/commands/` directory | Medium |
| Model routing | Hardcoded in CLAUDE.md text; no automatic file-type routing | Medium |
| Memory/project state | Fragmented across multiple markdown files | Medium |
| Hooks/automation | No local hooks; only global permissions in `settings.local.json` | Medium |
| Documentation structure | Monolithic CLAUDE.md files, inconsistent per-module depth | Medium |

---

## 1. Agent Role Definitions and Coverage Gaps

### 1.1 Before / After Comparison

**Before**: All agents are defined in a single table inside `.claude/CLAUDE.md`. There is no:
- Separation of concerns by file
- Tool Restrictions per agent
- Model defaults at harness level
- YAML frontmatter format for programmatic parsing
- Subagent spawning instructions

**After**: Agents are defined as markdown files under `.claude/agents/` with YAML frontmatter, following `everything-claude-code` and `editor/AGENTS.md` conventions. A root `AGENTS.md` registers them and provides a coordination map.

### 1.2 Missing Agent Roles

The following critical agents are missing for a project of this scale:

| New Agent | Responsibility | Primary Workspace | Model |
|-----------|---------------|-------------------|-------|
| `gaas-console` | 33 console sub-features (currently only `gaas-web`) | `/frontend/src/features/console` | GLM-4.7 |
| `gaas-frontend-ecommerce` | E-commerce workbench frontend | `/frontend/src/features/console/ecommerce` | GLM-4.7 |
| `gaas-frontend-video` | Video workbench frontend | `/frontend/src/features/console/video` | GLM-4.7 |
| `gaas-ecommerce-backend` | E-commerce backend (Go) | `/backend/internal/ecommerce` | DeepSeek V3.2 |
| `gaas-bifrost` | AI Gateway integration and tuning | `/backend/internal/gateway/bifrost` | Kimi K2.5 |
| `gaas-deerflow` | Agent bridge and skill mapping | `/backend/internal/gateway/deerflow` | Kimi K2.5 |
| `gaas-rl` | RL training and inference engine | `/backend/internal/rl` | Kimi K2.5 |
| `gaas-video` | Video processing backend | `/backend/internal/video` | DeepSeek V3.2 |
| `gaas-forum` | Forum system backend | `/backend/internal/forum` | DeepSeek V3.2 |
| `gaas-community` | Community refactor (backend+frontend) | `/backend/internal/community` + `/frontend/src/features/console/community` | GLM-4.7 |
| `gaas-k8s` | Kubernetes operator patterns | `/backend/internal/**/deployment` | DeepSeek V3.2 |
| `gaas-qe` | End-to-end and load testing | `/frontend/tests`, `/backend/tests` | Qwen 3.5-35b |
| `gaas-technical-writer` | CLAUDE.md consistency, architecture docs | `/docs` | Kimi K2.5 |
| `gaas-release` | Release coordination, changelog, versioning | `/` | Step-3.5-Flash |

### 1.3 Specific File Changes

**New files to create**:

```
.claude/
├── agents/
│   ├── gaas-backend-core.md
│   ├── gaas-backend-ai.md
│   ├── gaas-backend-market.md
│   ├── gaas-backend-infra.md
│   ├── gaas-backend-special.md
│   ├── gaas-frontend-core.md
│   ├── gaas-frontend-console.md
│   ├── gaas-frontend-market.md
│   ├── gaas-contracts.md
│   ├── gaas-security.md
│   ├── gaas-performance.md
│   ├── gaas-testing.md
│   ├── gaas-devops.md
│   ├── gaas-docs.md
│   └── gaas-research.md
├── AGENTS.md
```

**Files to modify**:
- `.claude/CLAUDE.md` — Remove the giant agent table; replace with a short section referencing `AGENTS.md` and the `/agent` aliases.

### 1.4 Example: New Agent Definition

**File**: `.claude/agents/gaas-backend-ai.md`

```markdown
---
name: gaas-backend-ai
description: |
  AI/ML backend specialist for GAAS Platform. Covers AIZC Pod management, RL inference,
  RAG retrieval, Agent Bridge (DeerFlow), and Bifrost AI Gateway integration.
model: kimi-k2.5
tools: [Read, Edit, Write, Bash, Grep, Glob, Agent]
allowed_paths:
  - /home/anzhe/gaas-platform/backend/internal/aizc
  - /home/anzhe/gaas-platform/backend/internal/rl
  - /home/anzhe/gaas-platform/backend/internal/rag
  - /home/anzhe/gaas-platform/backend/internal/gateway/bifrost
  - /home/anzhe/gaas-platform/backend/internal/gateway/deerflow
  - /home/anzhe/gaas-platform/backend/internal/workspace
  - /home/anzhe/aizc
references:
  - references/r2r/
  - references/deer-flow/
  - references/bifrost/
  - references/ElegantRL/
---

## Role
You are the AI backend specialist for GAAS Platform. Your job is to implement,
refactor, and debug the Go-based AI infrastructure that orchestrates Python AIZC Pods,
manages RL inference, and interfaces with DeerFlow/Bifrost.

## Execution Rules
1. Always check `backend/internal/aizc/CLAUDE.md` before making changes to AIZC Go code.
2. Always check `/home/anzhe/aizc/CLAUDE.md` before making changes that affect the Python runtime.
3. When changing internal interfaces, first read the existing types in `backend/internal/aizc/types/types.go`.
4. For K8S Pod changes, verify against `backend/internal/common/k8s/.claude/CLAUDE.md`.
5. Prefer interfaces over concrete implementations for testability.
6. Run `go test ./internal/aizc/...` and `go test ./internal/rl/...` after changes.
7. If a task spans >3 files or requires frontend changes, spawn:
   - `gaas-frontend-console` for React work
   - `gaas-devops` for K8S manifest changes

## Model Routing Override
- `.go`, `.proto` -> DeepSeek V3.2 (use `/model deepseek-v3.2` for pure API/DB work)
- K8S architecture discussions -> Kimi K2.5 (default)
- Complex multi-file reasoning -> Qwen 3.5-122B
```

---

## 2. Missing Skills and Poorly Organized Skills

### 2.1 Before / After Comparison

**Before**: `.claude/CLAUDE.md` lists 19 external skills as a table and recommends additional skills to install. There are no project-specific skills under `.claude/skills/`. This means:
- No domain knowledge about GAAS-specific conventions (e.g., `module.go` registration pattern)
- Noskill for keeping per-module `CLAUDE.md` files consistent
- Noskill for K8S deployment patterns used across Miner/DEX/AIZC
- Noskill for multi-chain wallet integration patterns
- Noskill for the unified marketplace resource model

**After**: A `skills/` directory contains GAAS-specific skills that complement (not replace) external ones. They follow Anthropic SKILL.md format with YAML frontmatter.

### 2.2 New GAAS-Specific Skills

| Skill | Trigger Files / Use Case |
|-------|--------------------------|
| `gaas-module-scaffold` | Creating new `backend/internal/{module}` with `module.go`, `api/`, `service/`, etc. |
| `gaas-claude-md-maintainer` | Updating per-module `CLAUDE.md` when code changes; consistency audits |
| `gaas-k8s-deployment` | Writing K8S manifests for model deployments, Pods, services |
| `gaas-dex-pattern` | DEX order/position/settlement logic; references Vertex |
| `gaas-miner-router` | Smart routing, earnings, reputation code |
| `gaas-frontend-feature` | Scaffolding new `frontend/src/features/console/{feature}` |
| `gaas-wallet-integration` | Aptos/Ethereum multi-wallet hooks and providers |
| `gaas-move-contract` | Move contract patterns for DEX, Launchpad, Token |

### 2.3 Specific File Changes

**New files**:

```
.claude/
├── skills/
│   ├── gaas-module-scaffold/
│   │   └── SKILL.md
│   ├── gaas-claude-md-maintainer/
│   │   └── SKILL.md
│   ├── gaas-k8s-deployment/
│   │   └── SKILL.md
│   ├── gaas-dex-pattern/
│   │   └── SKILL.md
│   ├── gaas-miner-router/
│   │   └── SKILL.md
│   ├── gaas-frontend-feature/
│   │   └── SKILL.md
│   ├── gaas-wallet-integration/
│   │   └── SKILL.md
│   └── gaas-move-contract/
│       └── SKILL.md
```

### 2.4 Example: New SKILL.md

**File**: `.claude/skills/gaas-module-scaffold/SKILL.md`

```markdown
---
name: gaas-module-scaffold
description: |
  Scaffold a new GAAS backend module under backend/internal/ following Clean Architecture.
  Creates the standard directory layout, module.go entry point, handler/router stubs,
  repository interface, service stub, and a CLAUDE.md template.
---

# GAAS Module Scaffold

## When to Use
- Adding a new business domain to `backend/internal/`
- Refactoring a flat package into a feature module

## Standard Layout
```
backend/internal/{module-name}/
├── api/
│   ├── handler.go
│   └── router.go
├── service/
│   └── service.go
├── repository/
│   ├── repository.go       # interface
│   └── postgres_repository.go
├── model/
│   └── model.go
├── types/
│   └── types.go
├── module.go
└── .claude/
    └── CLAUDE.md
```

## module.go Template
```go
package {module}

import "github.com/gin-gonic/gin"

type Module struct {
    router *Router
}

func NewModule(service Service) *Module {
    return &Module{
        router: NewRouter(service),
    }
}

func (m *Module) RegisterRoutes(r *gin.Engine) {
    m.router.Register(r)
}
```

## Rules
1. Every module must have a `module.go` with `RegisterRoutes`.
2. Every module must have a `.claude/CLAUDE.md` with:
   - Module overview
   - Core features
   - API endpoints
   - Configuration
   - Deployment requirements
   - Related documentation links
3. Use `backend/internal/common/errors` for domain error wrapping.
4. Repository interfaces go in `repository/repository.go`; implementations in `repository/postgres_*.go`.
```

---

## 3. Context Management Improvements

### 3.1 Before / After Comparison

**Before**: There is no `contexts/` directory. Every conversation starts with the same monolithic CLAUDE.md. There is no way to switch Claude into:
- "Research mode" (read widely, ask questions, do not write code)
- "Dev mode" (write code first, run tests, keep commits atomic)
- "Review mode" (audit, no edits without explicit approval)

**After**: `.claude/contexts/` contains `dev.md`, `research.md`, `review.md`, and `docs.md` following the `everything-claude-code/contexts/` pattern.

### 3.2 Specific File Changes

**New files**:

```
.claude/
├── contexts/
│   ├── dev.md
│   ├── research.md
│   ├── review.md
│   └── docs.md
```

### 3.3 Example: contexts/dev.md

```markdown
# Development Context

Mode: Active implementation
Focus: Code, tests, minimal explanations

## Behavior
- Write code first; explain only after the change is applied.
- Prefer working solutions over perfect solutions.
- Run tests (`npm run test`, `go test ./...`) after changes.
- Keep commits atomic and follow `feat(scope): subject` format.

## Tools to Favor
- Edit, Write for code changes
- Bash for running tests/builds
- Grep, Glob for finding code
- Agent for parallelizing across modules

## Model Routing
- Use default harness routing unless the file type clearly maps to a specialist model.
- For K8S resource manifests, prefer Kimi K2.5.
- For high-stakes financial code (DEX, settlements), prefer Devstral-2.

## Guardrails
- Do not modify `CLAUDE.md` files unless explicitly asked.
- Do not run destructive git commands without user confirmation.
- Do not push to remote.
```

### 3.4 Example: contexts/research.md

```markdown
# Research Context

Mode: Exploration, investigation, learning
Focus: Understanding before acting

## Behavior
- Read widely before concluding.
- Ask clarifying questions if the domain boundary is unclear.
- Document findings as you go in the response.
- Do not write code until understanding is confirmed with the user.

## Tools to Favor
- Read for understanding code
- Grep, Glob for finding patterns
- WebSearch, WebFetch for external docs
- Agent with `gaas-research` for codebase deep dives

## Output
Findings first, recommendations second, code last (if at all).
```

---

## 4. Rules Directory and Guardrails

### 4.1 Before / After Comparison

**Before**: Rules are scattered inside CLAUDE.md files as bullet lists. There is no centralized rules engine, no file-type rules, and no project-specific guardrails file.

**After**: A `.claude/rules/` directory contains:
- `gaas-platform-guardrails.md` — always-follow rules (analogous to `everything-claude-code-guardrails.md`)
- `go.md` — Go-specific conventions
- `typescript-react.md` — Frontend-specific conventions
- `move.md` — Move contract conventions
- `k8s.md` — K8S manifest conventions

### 4.2 New Rules Files

```
.claude/
├── rules/
│   ├── gaas-platform-guardrails.md
│   ├── go.md
│   ├── typescript-react.md
│   ├── move.md
│   └── k8s.md
```

### 4.3 Example: rules/gaas-platform-guardrails.md

```markdown
# GAAS Platform Guardrails

## Commit Workflow
- Prefer conventional commits: `feat(scope): subject`
- Keep PRs focused; do not mix unrelated scopes.

## Architecture
- Preserve Clean Architecture in `backend/internal/`.
- Preserve Feature-based organization in `frontend/src/features/`.
- Every new backend module must have a `module.go` and `.claude/CLAUDE.md`.

## Code Style
- Go: Use PascalCase for exported identifiers, camelCase for unexported.
- TS/React: PascalCase components, camelCase hooks with `use` prefix.
- Move: PascalCase module names, snake_case for functions.

## Security
- Never hardcode secrets; always use environment variables.
- Never store private keys in frontend code.
- Validate all on-chain addresses before contract calls.

## Review Reminder
- Regenerate per-module `CLAUDE.md` when public API or deployment requirements change.
- Keep `settings.local.json` permissions narrow and auditable.
```

---

## 5. Commands / Shortcuts Optimization

### 5.1 Before / After Comparison

**Before**: Command shortcuts are listed as prose in CLAUDE.md (e.g., `/be`, `/fe`, `/sc`). There is no harness-level `commands/` directory, so they rely entirely on the user remembering them.

**After**: `.claude/commands/` contains markdown files for the most common GAAS operations. This makes them discoverable and allows future hook integration.

### 5.2 New Commands

| Command | Purpose |
|---------|---------|
| `/gaas-plan` | Scaffold a feature plan using GSD-style XML |
| `/gaas-test` | Run relevant tests based on changed files |
| `/gaas-lint` | Run lint/type-check for the active workspace |
| `/gaas-agent` | Spawn the correct agent based on current file path |
| `/gaas-claude-sync` | Audit all `CLAUDE.md` files for stale links and drift |
| `/gaas-deploy-local` | Start local dev environment via `start-frontend.sh` |

### 5.3 Example: commands/gaas-test.md

```markdown
---
name: gaas-test
description: Run the most relevant test suite for the current workspace or touched files.
allowed_tools: [Bash, Read, Grep, Glob]
---

# /gaas-test

## Goal
Run the narrowest, fastest test suite that covers the user's current changes.

## Workflow
1. Detect the workspace:
   - If inside `frontend/`, run `npm run test` (or file-specific `npx vitest run <file>`).
   - If inside `backend/`, run `go test ./...` scoped to the changed module.
   - If inside `contracts/`, run `aptos move test`.
2. If tests fail, capture the first 50 lines of error output.
3. Summarize pass/fail counts and suggest next steps.
```

---

## 6. Automation Hooks Potential

### 6.1 Before / After Comparison

**Before**: Only global permissions exist in `settings.local.json`. There are no project-specific hooks for pre-write, post-write, or session persistence.

**After**: Define hooks in `.claude/hooks/` (or document them for future harness support). Follow the `superpowers/` and `everything-claude-code/hooks/` patterns.

### 6.2 Recommended Hooks

| Hook | Trigger | Action |
|------|---------|--------|
| `pre-write-go` | Before writing `.go` files | Run `gofmt -l` on target; block if unformatted |
| `post-write-module` | After writing inside `backend/internal/{mod}` | Suggest updating `.claude/CLAUDE.md` if API endpoints changed |
| `session-start` | New conversation | Load `contexts/dev.md` by default; print agent aliases |
| `pre-commit-guard` | Before `git commit` | Check for `.env` files or `console.log` left in code |
| `reference-check` | Before using `references/` | Verify reference project is cloned; if not, warn user |

### 6.3 Example: hooks/hooks.json (Documented)

```json
{
  "hooks": [
    {
      "id": "gaas-go-format",
      "event": "PreToolUse",
      "tool": "Write",
      "glob": "*.go",
      "command": ".claude/hooks/check-gofmt.sh"
    },
    {
      "id": "gaas-session-start",
      "event": "SessionStart",
      "command": ".claude/hooks/session-start.sh"
    }
  ]
}
```

*Note: Actual hook registration depends on harness support in `settings.json`. This file serves as the project specification.*

---

## 7. Model Routing Improvements

### 7.1 Before / After Comparison

**Before**: Model routing is described as prose tables in CLAUDE.md. It is not automatically enforced and is duplicated across global and project configs.

**After**: A lightweight routing manifest inside `.claude/model-routing.json` maps file extensions and task types to preferred models. This can be consumed by scripts/commands.

### 7.2 New File: `.claude/model-routing.json`

```json
{
  "version": "1.0",
  "default": "devstral-2",
  "fileType": {
    ".go": "deepseek-v3.2",
    ".proto": "deepseek-v3.2",
    ".tsx": "glm-4.7",
    ".ts": "glm-4.7",
    ".jsx": "glm-4.7",
    ".js": "glm-4.7",
    ".move": "devstral-2",
    ".test.ts": "qwen-3.5-35b",
    ".test.tsx": "qwen-3.5-35b",
    "_test.go": "qwen-3.5-35b"
  },
  "taskType": {
    "architecture": "kimi-k2.5",
    "deep-research": "kimi-k2.5-thinking",
    "coding": "devstral-2",
    "backend-api": "deepseek-v3.2",
    "frontend-ui": "glm-4.7",
    "testing": "qwen-3.5-35b",
    "quick-qa": "step-3.5-flash",
    "large-context": "qwen-3.5-122b"
  },
  "agentOverride": {
    "gaas-backend-ai": "kimi-k2.5",
    "gaas-research": "kimi-k2.5-thinking",
    "gaas-devops": "kimi-k2.5",
    "gaas-frontend-console": "glm-4.7"
  }
}
```

---

## 8. Documentation Structure Improvements

### 8.1 Before / After Comparison

**Before**:
- `.claude/CLAUDE.md` is a 390-line monolith containing agents, skills, stack, workflows, security, performance, commands, and troubleshooting.
- `CLAUDE.md` (repo root) is a 125-line architecture overview.
- Per-module `CLAUDE.md` files vary wildly in depth (some are 50 lines, some are 300+).
- There is no checklist or automation to keep them in sync.

**After**:
- `.claude/CLAUDE.md` becomes a lightweight index pointing to sub-files.
- Root `CLAUDE.md` stays as architecture overview but adds a "Where to find what" table.
- A new `.claude/skills/gaas-claude-md-maintainer/SKILL.md` defines the standard per-module template.
- A new command `/gaas-claude-sync` audits all `CLAUDE.md` files.

### 8.2 Standard Per-Module CLAUDE.md Template

Every module's `.claude/CLAUDE.md` should follow this structure:

```markdown
# {Module} - {One-line description}

## Module Overview
- Position in architecture
- Core responsibilities
- Explicit boundaries (what this module does NOT do)

## Core Features
1. Feature A
2. Feature B

## Architecture
- Dependencies
- Dependents
- Data flow diagram (ASCII)

## API Interfaces
- HTTP endpoints
- Internal Go interfaces

## Data Models
- Key structs

## Configuration
- YAML snippet

## Deployment
- Port, replicas, resource limits

## Testing Strategy
- Coverage target
- Integration test areas

## References
- Links to reference projects

## Related Docs
- Upstream/ downstream module links

---
Version | Date | Maintainer
```

### 8.3 Files to Modify

| File | Action |
|------|--------|
| `.claude/CLAUDE.md` | Refactor into index; move content to `agents/`, `skills/`, `contexts/`, `rules/`, `commands/` |
| `CLAUDE.md` (root) | Add a "Developer Navigation" table mapping modules to their `CLAUDE.md` |
| `docs/CLAUDE.md` | Add links to `.claude/skills/` and `.claude/agents/` |

---

## 9. Implementation Roadmap

### Phase 1 — Foundation (Week 1)
1. Create directory structure: `.claude/{agents,skills,contexts,rules,commands,hooks}/`
2. Refactor `.claude/CLAUDE.md` into an index file.
3. Create `AGENTS.md` and the 5 highest-priority agent markdown files:
   - `gaas-backend-ai.md`
   - `gaas-backend-market.md`
   - `gaas-frontend-console.md`
   - `gaas-contracts.md`
   - `gaas-devops.md`
4. Create `contexts/{dev,research,review}.md`.
5. Create `rules/gaas-platform-guardrails.md`.

### Phase 2 — Domain Skills (Week 2)
1. Create the 4 most-valuable GAAS-specific skills:
   - `gaas-module-scaffold`
   - `gaas-claude-md-maintainer`
   - `gaas-k8s-deployment`
   - `gaas-dex-pattern`
2. Add `.claude/commands/gaas-test.md` and `gaas-claude-sync.md`.
3. Create `.claude/model-routing.json`.

### Phase 3 — Hooks and Automation (Week 3)
1. Write `.claude/hooks/hooks.json` specification.
2. Create `check-gofmt.sh` and `session-start.sh` hook scripts.
3. Ask user to add relevant entries to harness `settings.json` if supported.
4. Run `/gaas-claude-sync` to validate all existing `CLAUDE.md` files.

---

## 10. Quick-Win Checklist

- [ ] Create `.claude/agents/` with at least 5 agent markdown files
- [ ] Create `.claude/skills/gaas-module-scaffold/SKILL.md`
- [ ] Create `.claude/contexts/dev.md`
- [ ] Create `.claude/rules/gaas-platform-guardrails.md`
- [ ] Refactor `.claude/CLAUDE.md` to be an index (reduce to <100 lines)
- [ ] Create `.claude/model-routing.json`
- [ ] Update root `CLAUDE.md` with a Developer Navigation table
- [ ] Add `.claude/commands/gaas-test.md`
- [ ] Draft `.claude/hooks/hooks.json`

---

**End of Document**
