# 金融工作台 - AIZC CLI 集成指南

## 概述

金融工作台通过 AIZC CLI 驱动多个 AI Agent 完成金融量化决策，实现真正的智能交易。

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         金融工作台 + AIZC CLI 架构                           │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    Financial Workbench (Go)                          │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │   │
│  │  │   Strategy   │  │    Agent     │  │    Order     │              │   │
│  │  │   Service    │  │   Service    │  │   Service    │              │   │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘              │   │
│  │         │                  │                  │                      │   │
│  │         └──────────────────┼──────────────────┘                      │   │
│  │                            ↓                                         │   │
│  │                   ┌─────────────────┐                                │   │
│  │                   │  AIZC Service   │                                │   │
│  │                   │  (CLI Wrapper)  │                                │   │
│  │                   └────────┬────────┘                                │   │
│  │                            │                                         │   │
│  │         ┌──────────────────┼──────────────────┐                     │   │
│  │         │                  │                  │                     │   │
│  │    ┌────▼────┐      ┌─────▼─────┐     ┌─────▼─────┐                │   │
│  │    │ Strategy │      │  Agent    │     │  Market   │                │   │
│  │    │  Agent   │      │Orchestrator│    │  Agent    │                │   │
│  │    └────┬────┘      └─────┬─────┘     └─────┬─────┘                │   │
│  │         │                  │                  │                      │   │
│  │         └──────────────────┼──────────────────┘                      │   │
│  │                            │                                         │   │
│  │                   ┌────────▼────────┐                                │   │
│  │                   │   AIZC CLI      │                                │   │
│  │                   │  (Ubuntu 24)    │                                │   │
│  │                   └────────┬────────┘                                │   │
│  └────────────────────────────┼────────────────────────────────────────┘   │
│                               │                                             │
│                               ↓                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     AIZC Agent Platform                              │   │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐            │   │
│  │  │ Analysis │  │ Decision │  │ Execution│  │  Risk    │            │   │
│  │  │  Agent   │  │  Agent   │  │  Agent   │  │  Agent   │            │   │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘            │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 安装 AIZC CLI

### 系统要求

- Ubuntu 24.04 LTS
- Python 3.10+
- Go 1.23+
- PostgreSQL 16
- Redis 7

### 安装步骤

```bash
# 1. 安装系统依赖
sudo apt update
sudo apt install -y python3-pip python3-venv git curl

# 2. 创建 AIZC 目录
mkdir -p /opt/aizc
cd /opt/aizc

# 3. 克隆 AIZC 仓库
git clone https://github.com/gaas-platform/aizc.git .

# 4. 创建虚拟环境
python3 -m venv venv
source venv/bin/activate

# 5. 安装依赖
pip install -r requirements.txt

# 6. 安装 AIZC CLI
pip install -e .

# 7. 验证安装
aizc --version
```

### 配置 AIZC CLI

```bash
# 1. 初始化配置
aizc config init

# 2. 配置 LLM 提供商
aizc config set llm.provider openai
aizc config set llm.model gpt-4
aizc config set llm.api_key $OPENAI_API_KEY

# 3. 配置数据库
aizc config set database.host localhost
aizc config set database.port 5432
aizc config set database.name aizc
aizc config set database.user aizc
aizc config set database.password $DB_PASSWORD

# 4. 验证配置
aizc config verify
```

## 金融工作台配置

### 环境变量

```bash
# AIZC CLI 配置
export AIZC_CLI_PATH=/opt/aizc/venv/bin/aizc
export AIZC_TIMEOUT=30s
export AIZC_LLM_PROVIDER=openai
export AIZC_LLM_MODEL=gpt-4

# 金融工作台配置
export FINANCIAL_AIZC_ENABLED=true
export FINANCIAL_DEFAULT_EXCHANGE=binance
export FINANCIAL_RISK_CHECK_INTERVAL=5s
```

### 后端配置

在 `backend/cmd/server/main.go` 中初始化 AIZC 服务：

```go
// Initialize AIZC client
aizcClient := aizc.NewClient(getEnv("AIZC_CLI_PATH", "aizc"))
aizcClient.SetTimeout(30 * time.Second)

// Initialize AIZC-driven financial service
financialAIZCService := service.NewAIZCService(
    aizcClient,
    strategyRepo,
    agentRepo,
    orderRepo,
    positionRepo,
    tradeRepo,
)
```

## Agent 类型

### 1. 策略生成 Agent (Strategy Agent)

```bash
# 创建策略生成 Agent
aizc agent create \
  --name "strategy-generator" \
  --type "strategy" \
  --skills "code_generation,backtesting,optimization"

# 生成策略代码
aizc task execute \
  --agent strategy-generator \
  --type generate_strategy_code \
  --input '{"type": "grid", "symbol": "BTC/USDT"}'
```

### 2. 市场分析 Agent (Market Analysis Agent)

```bash
# 创建市场分析 Agent
aizc agent create \
  --name "market-analyzer" \
  --type "analysis" \
  --skills "technical_analysis,sentiment_analysis,onchain_analysis"

# 执行市场分析
aizc task execute \
  --agent market-analyzer \
  --type market_analysis \
  --input '{"symbol": "BTC/USDT", "timeframe": "1h"}'
```

### 3. 交易决策 Agent (Trading Decision Agent)

```bash
# 创建交易决策 Agent
aizc agent create \
  --name "trading-decision" \
  --type "decision" \
  --skills "risk_assessment,position_sizing,timing"

# 获取交易决策
aizc task execute \
  --agent trading-decision \
  --type trading_decision \
  --input '{"analysis": {...}, "position": {...}}'
```

### 4. 风控 Agent (Risk Management Agent)

```bash
# 创建风控 Agent
aizc agent create \
  --name "risk-manager" \
  --type "risk" \
  --skills "risk_monitoring,position_limiting,stop_loss"

# 检查风险
aizc task execute \
  --agent risk-manager \
  --type risk_check \
  --input '{"order": {...}, "positions": [...]}'
```

## 工作流程

### 1. 创建策略

```go
// 用户创建策略
req := &service.CreateStrategyRequest{
    Name: "BTC Grid Strategy",
    Type: domain.StrategyTypeGrid,
    Config: map[string]interface{}{
        "symbol": "BTC/USDT",
        "grid_levels": 10,
        "lower_price": "40000",
        "upper_price": "60000",
    },
}

// AIZC 生成策略代码
strategy, err := aizcService.CreateStrategy(ctx, userID, req)
```

### 2. 创建交易 Agent

```go
// 创建交易 Agent
req := &service.CreateAgentRequest{
    StrategyID: strategy.ID,
    Name:       "BTC Grid Agent",
    Config: domain.AgentConfig{
        CheckInterval: 60,
        MaxPosition:   "1000",
    },
}

agent, err := aizcService.CreateAgent(ctx, userID, req)
```

### 3. 启动 Agent

```go
// 启动 Agent (开始监控市场)
agent, err := aizcService.StartAgent(ctx, userID, agent.ID)

// Agent 开始执行循环:
// Monitor → Analyze → Decide → Execute
```

### 4. Agent 执行循环

```
┌─────────────┐
│   Monitor   │ ← 获取市场数据 (价格、指标、订单簿)
└──────┬──────┘
       ↓
┌─────────────┐
│   Analyze   │ ← AIZC: 技术分析 + 情绪分析 + 链上分析
└──────┬──────┘
       ↓
┌─────────────┐
│   Decide    │ ← AIZC: 基于分析结果做交易决策
└──────┬──────┘
       ↓
┌─────────────┐
│   Execute   │ ← 执行交易 (经过风控检查)
└──────┬──────┘
       ↓
┌─────────────┐
│   Report    │ ← 记录交易、更新状态、通知用户
└─────────────┘
```

## API 端点

### 策略管理

```bash
# 创建策略 (AIZC 生成代码)
POST /api/v1/financial/strategies
{
  "name": "Grid Strategy",
  "type": "grid",
  "config": {...}
}

# 回测策略 (AIZC 执行回测)
POST /api/v1/financial/strategies/:id/backtest
{
  "start_time": "2024-01-01",
  "end_time": "2024-03-01",
  "initial_capital": "10000"
}
```

### Agent 管理

```bash
# 创建 Agent (AIZC 创建)
POST /api/v1/financial/agents
{
  "strategy_id": "...",
  "name": "Trading Agent",
  "config": {...}
}

# 启动 Agent
POST /api/v1/financial/agents/:id/start

# 停止 Agent
POST /api/v1/financial/agents/:id/stop

# 获取 Agent 状态
GET /api/v1/financial/agents/:id
```

### 交易执行

```bash
# 获取交易决策
GET /api/v1/financial/agents/:id/decisions

# 手动执行交易
POST /api/v1/financial/orders
{
  "agent_id": "...",
  "action": "BUY",
  "size": "0.1"
}
```

## 测试

### 单元测试

```bash
cd /home/anzhe/gaas-platform/backend

# 测试 AIZC 客户端
go test ./internal/financial/aizc/... -v

# 测试 Agent 编排器
go test ./internal/financial/agent/... -v

# 测试 AIZC 服务
go test ./internal/financial/service/... -v
```

### 集成测试

```bash
# 1. 确保 AIZC CLI 已安装
aizc --version

# 2. 运行集成测试
go test ./internal/financial/... -tags=integration -v
```

## 故障排查

### AIZC CLI 未找到

```bash
# 检查 AIZC CLI 路径
which aizc

# 设置正确的路径
export AIZC_CLI_PATH=/opt/aizc/venv/bin/aizc
```

### AIZC 命令超时

```bash
# 增加超时时间
export AIZC_TIMEOUT=60s
```

### LLM API 错误

```bash
# 检查 LLM 配置
aizc config get llm.provider
aizc config get llm.api_key

# 测试 LLM 连接
aizc llm test
```

## 性能优化

### 1. Agent 池

```go
// 创建 Agent 池
orchestrator := agent.NewOrchestrator(aizcClient)
orchestrator.SetMaxAgents(10)
orchestrator.SetAgentPoolSize(5)
```

### 2. 缓存

```go
// 启用市场数据缓存
aizcService.EnableMarketDataCache(5 * time.Second)

// 启用决策缓存
aizcService.EnableDecisionCache(1 * time.Second)
```

### 3. 批处理

```go
// 批量执行分析
results := aizcService.BatchAnalyze(ctx, symbols)
```

## 安全考虑

1. **API 密钥管理**: 使用环境变量或密钥管理服务
2. **访问控制**: 每个 Agent 只能访问自己的数据
3. **风险控制**: 所有交易必须经过风控 Agent 检查
4. **审计日志**: 记录所有 Agent 操作和决策

## 相关文档

- [AIZC CLI 文档](https://docs.gaas-platform.com/aizc/cli)
- [Agent 开发指南](./agent/README.md)
- [策略模板库](./strategy/template/README.md)
- [风控系统说明](./risk/README.md)

---

**最后更新**: 2026-03-27
**维护者**: GAAS Platform Team
**版本**: v1.0 (AIZC Integration)
