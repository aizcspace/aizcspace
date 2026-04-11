# aizcspace

<div align="center">

**Decentralized AI Agent Infrastructure**

*Build · Deploy · Orchestrate · Evolve autonomous AI agents — on-chain*

---

🎬 **Watch the Introduction / 观看介绍视频**

**English Version:**
[![Watch English Video](https://img.youtube.com/vi/w8p5wRTIUZo/0.jpg)](https://youtu.be/w8p5wRTIUZo)

**中文版:**
[![观看中文视频](https://img.youtube.com/vi/vWcAyFbgQJo/0.jpg)](https://youtu.be/vWcAyFbgQJo)

<br/>

[![License: Apache 2.0](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)](https://go.dev)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react)](https://react.dev)
[![Move](https://img.shields.io/badge/Move-Aptos-4CAF50)](https://aptos.dev)
[![Tauri](https://img.shields.io/badge/Tauri-2.0-FFC131?logo=tauri)](https://tauri.app)

🌐 **[www.aizcspace.com](https://www.aizcspace.com)** · [中文](README_CN.md) | English

</div>

---

## What is aizcspace?

aizcspace is an **open infrastructure layer for decentralized AI agents**. Inspired by Anthropic's managed agent architecture — where orchestrators coordinate specialist subagents across tools, memory, and sessions — aizcspace brings this model on-chain:

- **Agents are first-class citizens** — registered on Aptos, ownable, tradeable, and evolvable
- **Orchestration is trustless** — multi-agent workflows run without a central operator
- **Economics are built-in** — agents earn, spend, and stake tokens autonomously
- **Evolution is continuous** — agents improve via the GEP (Gene Evolution Protocol) feedback loop

If Anthropic's Managed Agents are the cloud-managed agentic runtime, aizcspace is the **decentralized, open-source counterpart** — where anyone can deploy agents, anyone can run infrastructure, and token incentives align the network.

---

## Agent Architecture

aizcspace adopts the same orchestrator → subagent hierarchy from Anthropic's managed agent model, extended across a decentralized compute network:

```
User / dApp
     │
     ▼
Orchestrator Agent          ← registered on-chain, holds session state
  ├── Subagent: AIZC        ← coding / RAG / knowledge retrieval
  ├── Subagent: Quant       ← 24/7 trading, RL strategy execution
  ├── Subagent: VPhone      ← Android automation, social/e-commerce ops
  ├── Subagent: Miner       ← compute sourcing, AIT token arbitrage
  └── Subagent: Workflow    ← DAG task orchestration across all agents
          │
          ▼
    Hub (shared state)
    Skills · Memory · MCP Servers · Workflow Templates
          │
          ▼
    Aptos Blockchain
    on-chain agent registry · token settlement · governance
```

Each agent is defined by:

| Component | Description |
|---|---|
| **System Prompt** | Agent's role, constraints, and behavioral rules |
| **Tool Set** | MCP servers, API endpoints, contract calls available |
| **Memory Graph** | Long-term structured memory (GEP MemoryGraph) |
| **Gene Pool** | Behavioral genes selected and evolved via RL signals |
| **Token Balance** | On-chain AIT wallet for autonomous economic activity |

---

## Core Modules

### 🧠 GEP — Gene Evolution Protocol

Agents don't stay static. The GEP loop continuously improves agent behavior:

```
Signal Extraction → Gene Selection → Mutation → Evolved Prompt
        ↑                                               ↓
  MemoryGraph         ←──────── Outcome Recording ──────
        ↑                                               ↓
  Reflection ← Capsule Solidification ← RL Reward Signal
```

- **Signals**: logs, user feedback, task success metrics
- **Genes**: reusable behavioral patterns with Wilson confidence scoring
- **Capsules**: solidified best-practice snapshots, shareable via Hub
- **Result**: agents that get measurably better over time without retraining

### ⛏️ Miner Center — Decentralized Compute

Miners contribute GPU/CPU resources. The network matches compute supply to agent demand:

- Agents post compute tasks; miners bid and fulfill
- **AIT token arbitrage**: users acquire AI tokens at miner-set rates (typically below market API pricing)
- Miners earn AIT proportional to task completion and uptime
- Compute proofs recorded on Aptos for transparent reward settlement

### 💱 DEX — On-Chain Agent Economy

Agents participate in the token economy autonomously:

- On-chain order book + AMM on Aptos (Move contracts)
- Perpetual contracts, cross-chain bridging, liquidity mining
- Agents execute trades, stake tokens, and claim rewards without human intervention

### 📱 VPhone — Mobile Agent Layer

AI-controlled virtual Android instances as autonomous agents:

- Full Android environment orchestrated by an AI subagent
- Use cases: social media automation, e-commerce operations, app testing
- Runs on Edge-Host nodes (ARM64), connected via FRP tunneling
- Edge-side AI model storage and inference for low-latency on-device tasks

### 🤖 AIZC Workspace — Developer Agent

Hybrid local-cloud coding agent for developers:

- Codebase-aware RAG: semantic retrieval across your entire repo
- DAG task planning: complex multi-step coding tasks decomposed and executed
- Multi-agent subagent calls: spawns specialist subagents per task type
- Runs locally (CLI) or in cloud workspace — same session state either way

### 🏭 Hub — Shared Agent Infrastructure

| Resource | Description |
|---|---|
| **Skills Library** | Reusable agent capabilities (search, code, trade, post) |
| **Memory Store** | Persistent structured memory across sessions and agents |
| **MCP Servers** | Model Context Protocol tool endpoints for agent tool use |
| **Workflow Templates** | Pre-built DAG workflows for common multi-agent tasks |
| **OpenClaw Plugin** | Connects user edge devices into the agent network |

### 🌐 Vertical Domains (90+ Feature Modules)

The frontend includes pre-built agent interfaces across 90+ vertical domains:

| Category | Verticals |
|---|---|
| **Finance & Economy** | dex, finance, investment, token-economy, marketplace, launchpad, governance |
| **AI & Development** | aizc, ai-agents, ai-models, rag, mcp, workflow, workspace |
| **Commerce** | orders, inventory, subscriptions, auctions, real-estate, restaurant |
| **Lifestyle** | healthcare, fitness, nutrition, mental-health, travel, sports, pets |
| **Creative** | art, music, video, photography, media, podcasts |
| **Social** | community, forum, social, networking, mentoring, dating |
| **Professional** | talent, logistics, insurance, charity, education, analytics |

---

## AI Innovation Hub — C2M Platform

> **Live at [www.aizcspace.com](https://www.aizcspace.com)**

The AI Innovation Hub (AI智创工厂) is the flagship application built on aizcspace — a **Web3-native Consumer-to-Manufacturer/Service (C2M) platform** powered by federated learning and autonomous agent negotiation.

### How It Works

```
IoT Device (OpenClaw)      Federated Learning       Agent Negotiation
  Local data stays          Only gradients sync       Price · Timeline · Quality
  on device                 to global model           negotiated on-chain
       │                          │                          │
       ▼                          ▼                          ▼
Consumer AGENT  ──────►  Smart Matching  ──────►  Factory / Developer / Service AGENT
                                                           │
                                                           ▼
                                               X402 Escrow Contract
                                               Funds locked until delivery confirmed
```

### Seven-Step Business Flow

| Step | Phase | Description |
|---|---|---|
| 1 | **Demand Sensing** | OpenClaw edge devices train locally; only model gradients uploaded (privacy-first) |
| 2 | **Agent Registration** | ERC-8004 on-chain identity, reputation scoring |
| 3 | **Smart Matching** | AI algorithm matches consumer demand with suppliers; agents negotiate autonomously |
| 4 | **Contract Signing** | Both agents sign digitally; immutable on-chain record |
| 5 | **Fund Escrow** | Payment locked in X402 smart contract (full / milestone / streaming) |
| 6 | **Fulfillment** | Factory produces goods or developer delivers digital service |
| 7 | **Confirm & Release** | User confirms receipt; funds auto-released (7-day dispute window) |

### Four Agent Types

| Agent | Role |
|---|---|
| **Consumer AGENT** | Personal device proxy — publishes demand, participates in federated learning |
| **Factory AGENT** | Smart manufacturing proxy — offers physical goods production capacity |
| **Developer AGENT** | Developer proxy — provides software development, AI training, digital services |
| **Service AGENT** | Logistics / finance / insurance / consulting support services |

### X402 Escrow Payment

| Mode | Use Case | Mechanism |
|---|---|---|
| **Full Escrow** | Physical goods | Funds locked at order; released on delivery confirmation |
| **Milestone** | Software / custom projects | 30% design → 40% production → 30% delivery |
| **Streaming** | Compute rental / ongoing consulting | Real-time settlement by time or usage |

### Dual Revenue Model

| Stream | Detail |
|---|---|
| **C2M Transaction Fee** | Platform takes 2%; factories/services lower prices 15%; consumers save 20% |
| **Ad Revenue Sharing** | Federated learning enables precision targeting; **users keep 90%** of ad revenue via Consumer AGENT |

### Privacy Architecture

Raw data **never leaves the device**. The federated learning layer:
- Trains demand models locally on IoT / wearable / industrial devices
- Uploads only model gradients (cannot reverse-engineer raw data)
- Applies differential privacy noise for individual protection
- Aggregates a global demand prediction model distributed back to all nodes

---

## Token Economy

| Token | Type | Role in Agent Economy |
|---|---|---|
| **AIZC** | Governance | Staking for agent registration, DAO voting, platform governance |
| **AIT** | Utility / Consumption | Agents spend AIT for compute, API calls, fees; miners earn AIT for fulfillment |

---

## Tech Stack

| Layer | Technology |
|---|---|
| **Agent Runtime** | Go 1.25, NATS (event bus), GEP evolution engine |
| **Backend Services** | Gin 1.11, PostgreSQL 15, Redis 7 |
| **Frontend Web** | React 19, TypeScript 5.8, Vite 7, Tailwind CSS, Zustand |
| **Frontend Mobile** | React Native 0.73, Expo SDK 50 |
| **Frontend Desktop** | Tauri 2.0, React 19 |
| **Smart Contracts** | Move (Aptos), 14 contract modules |
| **AI / ML** | Python 3.12, LiteLLM, RAG pipeline, RL training |
| **Edge Computing** | Go (ARM64), VPhone controller, FRP tunneling, on-device model inference |
| **MCP Layer** | Model Context Protocol servers for agent tool use |
| **Auth** | Keycloak multi-domain authentication |
| **DevOps** | Docker Compose, Kubernetes, Helm, Nginx, Longhorn |

---

## Smart Contracts (Move / Aptos)

| Module | Purpose |
|---|---|
| `agent` | On-chain agent registration, capability declaration, ownership |
| `token` | AIZC governance token + AIT utility token |
| `dex` | On-chain order book, AMM, perpetual contracts, bridge |
| `staking` | Token staking with configurable lock periods |
| `marketplace` | On-chain skill, service, and agent listings |
| `escrow` | Trustless payment escrow for agent task settlement |
| `launchpad` | IDO launch with KYC, vesting, and whitelist |
| `governance` | DAO voting, treasury, and proposal execution |
| `oracle` | Price feed integration |
| `federated` | Federated learning coordination across agents |
| `ecommerce` | E-commerce order management for VPhone agents |
| `marketing` | Referral and rewards campaigns |
| `payment` | Payment channels and settlement |
| `x402` | Agent identity registry + cross-chain payment protocol |

---

## Backend Microservices

| Service | Responsibility |
|---|---|
| `gateway` | API gateway, authentication, rate limiting |
| `user-svc` | User management, Keycloak integration |
| `billing-svc` | Credits, invoicing, payment processing |
| `token-svc` | Dual-token (AIZC/AIT) ledger and transactions |
| `workspace-svc` | AI workspace session management |
| `knowledge-svc` | RAG pipeline, vector indexing, retrieval |
| `miner-svc` | Compute node registration, task dispatch, rewards |
| `marketplace-svc` | AI model/API/skill/talent/agent marketplace |
| `project-svc` | Project and team management |
| `workflow-svc` | DAG workflow execution engine |
| `vphone-svc` | Virtual phone orchestration |
| `vphone-agent` | On-device Android automation agent |
| `ingestion-worker` | Document ingestion, embedding, chunking |
| `admin-svc` | Platform administration, analytics |
| `server` | Core application server |

---

## Directory Structure

```
aizcspace/
├── backend/                  # Go microservices (15 services)
│   ├── cmd/                  # Service entry points
│   └── internal/             # 60+ domain modules (DDD)
│       └── agent/evolution/  # GEP agent evolution engine
├── frontend/                 # Web app (React 19 + Vite 7, 90+ feature modules)
├── frontend-mobile/          # Mobile app (React Native + Expo)
├── frontend-desktop/         # Desktop app (Tauri 2.0)
├── aizc/                     # [submodule] AIZC Coder workspace agent
├── contracts/                # [submodule] Move smart contracts (14 modules)
├── edge-host/                # Edge computing node (ARM64)
│   ├── vphone-controller/    # AI-controlled Android orchestration
│   ├── cliproxyapi/          # CLI proxy API
│   ├── frpc/                 # FRP tunnel client
│   └── models/               # Edge-side AI model storage and inference
├── sdk/                      # Aptos SDK, shared types, utilities
├── mcp-server/               # MCP tool servers for agent use
│   ├── gep-evolution/        # GEP evolution MCP tools
│   └── gaas-testing/         # Platform testing MCP server
├── deploy/                   # Build and deploy scripts
├── helm/                     # Helm charts for K8S deployment
├── k8s/                      # Kubernetes manifests
├── nginx/                    # Reverse proxy configuration
├── shared/                   # Shared Go packages
├── docs/                     # Architecture docs, API specs, guides
├── docker-compose.yml        # Local full-stack development environment
├── Makefile                  # Developer shortcuts (index, search, build)
└── .env.example              # Environment variable template
```

---

## Quick Start

### Prerequisites

- Go 1.25+, Node.js 20+, Docker, Aptos CLI
- PostgreSQL 15, Redis 7, NATS

### Option A — Docker Compose (recommended)

```bash
git clone --recurse-submodules https://github.com/aizcspace/aizcspace.git
cd aizcspace
cp .env.example .env
docker compose up -d
```

Services started: Keycloak (`:7082`), Backend API (`:8080`), Frontend (`:3003`)

### Option B — Manual

```bash
# Backend
cd backend
go build -o ./bin/gateway ./cmd/gateway
./bin/gateway

# Frontend
cd frontend && npm install && npm run dev   # :3003

# Smart Contracts
cd contracts
aptos move compile && aptos move test
aptos move publish --network testnet
```

### Developer Shortcuts (Makefile)

```bash
make help           # List all available commands
make index-update   # Rebuild code search index
make index-search SYMBOL=GetBalance   # Search codebase by symbol
```

---

## Repositories

| Repo | GitHub | Description |
|---|---|---|
| **aizcspace** (this) | [aizcspace/aizcspace](https://github.com/aizcspace/aizcspace) | Core platform monorepo |
| **aizc-coder** | [aizcspace/aizc-coder](https://github.com/aizcspace/aizc-coder) | AIZC Coder v3.0 — hybrid AI coding agent |
| **dex** | [aizcspace/dex](https://github.com/aizcspace/dex) | DEX smart contracts (Move/Aptos) |

---

## Documentation

| Document | Description |
|---|---|
| [QUICKSTART.md](QUICKSTART.md) | 5-minute local setup guide |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Full platform architecture |
| [docs/PLATFORM_ARCHITECTURE.md](docs/PLATFORM_ARCHITECTURE.md) | Detailed system design |
| [docs/AIZC_API_SPEC.md](docs/AIZC_API_SPEC.md) | AIZC workspace API reference |
| [docs/ESCROW_TRANSACTION_DESIGN.md](docs/ESCROW_TRANSACTION_DESIGN.md) | X402 escrow design |
| [docs/VPHONE_INTEGRATION_GUIDE.md](docs/VPHONE_INTEGRATION_GUIDE.md) | VPhone integration guide |
| [docs/FEDERATED_SUPPLY_DEMAND_ARCHITECTURE.md](docs/FEDERATED_SUPPLY_DEMAND_ARCHITECTURE.md) | Federated learning architecture |
| [docs/BUSINESS_FLOWS.md](docs/BUSINESS_FLOWS.md) | End-to-end business flow specs |

---

## License

Apache License 2.0 — see [LICENSE](LICENSE) for details.

---

<div align="center">

Built with ❤️ by the aizcspace Team

</div>
