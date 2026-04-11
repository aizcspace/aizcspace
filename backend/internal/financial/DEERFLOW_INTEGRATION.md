# 金融工作台 - DeerFlow 集成架构设计

## 核心问题分析

### 1. 多Agent技能差异

**问题**: 不同用户的Agent技能配置不同
- 用户A: 配置了技术分析技能、机器学习技能
- 用户B: 配置了基本面分析技能、情绪分析技能
- 用户C: 配置了高频交易技能、套利技能

**解决方案**: 用户级技能配置 + 技能市场

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        金融工作台技能架构                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    DeerFlow Skills System                            │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ Public Skills│  │ Custom Skills│  │ User Skills  │             │   │
│  │  │ (平台内置)    │  │ (用户自定义)  │  │ (市场安装)    │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  │         │                │                │                        │   │
│  │         └────────────────┴────────────────┘                        │   │
│  │                          │                                         │   │
│  │                   ┌──────▼──────┐                                  │   │
│  │                   │ Skill Registry│                                │   │
│  │                   │ (技能注册表)   │                                │   │
│  │                   └──────┬──────┘                                  │   │
│  │                          │                                         │   │
│  │                   ┌──────▼──────┐                                  │   │
│  │                   │ Agent Factory │                                │   │
│  │                   │ (代理工厂)    │                                │   │
│  │                   └─────────────┘                                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    金融工作台专用技能                                 │   │
│  │                                                                     │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │  quant_skill │  │  risk_skill  │  │  trade_skill │             │   │
│  │  │  (量化分析)   │  │  (风险管理)   │  │  (交易执行)   │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ backtest_skill│  │  ml_skill    │  │  rl_skill    │             │   │
│  │  │  (回测分析)   │  │  (机器学习)   │  │  (强化学习)   │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2. DeerFlow统一管理

**DeerFlow作为Super Agent Harness的角色**:

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        DeerFlow Super Agent Harness                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                         Lead Agent                                   │   │
│  │                    (金融工作台主代理)                                 │   │
│  │                                                                     │   │
│  │  System Prompt:                                                     │   │
│  │  "You are a financial trading assistant..."                         │   │
│  │  + User's enabled skills                                            │   │
│  │  + Memory context                                                   │   │
│  └──────────────────────────────┬──────────────────────────────────────┘   │
│                                 │                                           │
│                    ┌────────────┴────────────┐                             │
│                    │    Middleware Chain      │                             │
│                    ├──────────────────────────┤                             │
│                    │ 1. ThreadDataMiddleware  │                             │
│                    │ 2. UploadsMiddleware     │                             │
│                    │ 3. SandboxMiddleware     │                             │
│                    │ 4. SummarizationMiddleware│                            │
│                    │ 5. MemoryMiddleware      │                             │
│                    │ 6. TodoListMiddleware    │                             │
│                    └────────────┬────────────┘                             │
│                                 │                                           │
│  ┌──────────────────────────────┼──────────────────────────────────────┐   │
│  │                              ▼                                       │   │
│  │                    ┌───────────────┐                                 │   │
│  │                    │  Tool System  │                                 │   │
│  │                    └───────┬───────┘                                 │   │
│  │                            │                                         │   │
│  │        ┌───────────────────┼───────────────────┐                    │   │
│  │        ▼                   ▼                   ▼                    │   │
│  │  ┌──────────┐      ┌──────────┐      ┌──────────┐                  │   │
│  │  │ Built-in │      │  Skills  │      │   MCP    │                  │   │
│  │  │  Tools   │      │  Tools   │      │  Tools   │                  │   │
│  │  └────┬─────┘      └────┬─────┘      └────┬─────┘                  │   │
│  │       │                 │                 │                        │   │
│  │       ▼                 ▼                 ▼                        │   │
│  │  ┌──────────┐      ┌──────────┐      ┌──────────┐                  │   │
│  │  │ web_search│      │ quant_   │      │ github   │                  │   │
│  │  │ bash     │      │ analysis │      │ postgres │                  │   │
│  │  │ read_file│      │ backtest │      │ brave    │                  │   │
│  │  └──────────┘      └──────────┘      └──────────┘                  │   │
│  └────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                      Subagent System                                 │   │
│  │                                                                     │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ Market Agent │  │ Risk Agent   │  │ Trade Agent  │             │   │
│  │  │ (市场分析)    │  │ (风险评估)    │  │ (交易执行)    │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ ML Agent     │  │ RL Agent     │  │ Strategy Agent│            │   │
│  │  │ (ML预测)     │  │ (RL决策)     │  │ (策略生成)    │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 金融工作台集成方案

### 1. 技能系统设计

每个金融技能是一个DeerFlow Skill目录:

```
skills/
├── public/
│   └── financial/
│       ├── quant-analysis/
│       │   └── SKILL.md          # 量化分析技能
│       ├── risk-management/
│       │   └── SKILL.md          # 风险管理技能
│       ├── backtest-engine/
│       │   └── SKILL.md          # 回测引擎技能
│       ├── ml-prediction/
│       │   └── SKILL.md          # ML预测技能
│       └── rl-trading/
│           └── SKILL.md          # RL交易技能
└── custom/
    └── user-specific/            # 用户自定义技能
```

**SKILL.md示例** (quant-analysis):
```yaml
---
name: Quant Analysis
id: quant-analysis
description: Advanced quantitative analysis for trading strategies
version: 1.0.0
author: GAAS Platform
categories:
  - financial
  - trading
  - analysis
allowed-tools:
  - web_search
  - bash
  - read_file
  - write_file
  - python
required-mcp-servers:
  - market-data-api
  - trading-api
---

# Quant Analysis Skill

You are a quantitative analysis expert. Your role is to:
1. Analyze market data using technical indicators
2. Generate trading signals based on statistical models
3. Perform factor analysis and risk assessment
4. Optimize portfolio allocation

## Available Tools

When enabled, you can use:
- `analyze_technical_indicators(symbol, timeframe)` - Calculate RSI, MACD, EMA, etc.
- `generate_signals(strategy, data)` - Generate buy/sell signals
- `calculate_factor_exposure(portfolio, factors)` - Analyze factor exposures
- `optimize_portfolio(returns, constraints)` - Optimize portfolio weights

## Workflow

1. Fetch market data for the specified symbol
2. Calculate technical indicators
3. Generate trading signals
4. Assess risk and return potential
5. Provide actionable recommendations
```

### 2. 子代理系统设计

金融工作台专用子代理:

```python
# deerflow/agents/subagents/financial/

class MarketAnalysisAgent(Subagent):
    """市场分析子代理 - 专门负责技术分析和市场数据"""

    name = "market-analyst"
    description = "Technical analysis and market data interpretation"

    system_prompt = """
    You are a market analysis specialist. Your job is to:
    1. Analyze price action and market structure
    2. Identify support/resistance levels
    3. Detect trend patterns and reversals
    4. Calculate technical indicators

    Use the available market data tools to provide comprehensive analysis.
    """

    allowed_tools = [
        "get_market_data",
        "calculate_indicators",
        "fetch_orderbook",
        "analyze_sentiment"
    ]


class RiskManagementAgent(Subagent):
    """风险管理子代理 - 专门负责风险评估和控制"""

    name = "risk-manager"
    description = "Risk assessment and position sizing"

    system_prompt = """
    You are a risk management specialist. Your job is to:
    1. Calculate position sizes based on risk tolerance
    2. Assess portfolio risk exposure
    3. Set stop-loss and take-profit levels
    4. Monitor drawdown and volatility

    Always prioritize capital preservation over returns.
    """

    allowed_tools = [
        "calculate_position_size",
        "assess_portfolio_risk",
        "calculate_var",
        "check_margin_requirements"
    ]


class StrategyAgent(Subagent):
    """策略子代理 - 专门负责策略生成和优化"""

    name = "strategy-designer"
    description = "Trading strategy design and optimization"

    system_prompt = """
    You are a quantitative strategy specialist. Your job is to:
    1. Design trading strategies based on user requirements
    2. Optimize strategy parameters
    3. Generate strategy code
    4. Explain strategy logic and edge cases
    """

    allowed_tools = [
        "generate_strategy_code",
        "optimize_parameters",
        "backtest_strategy",
        "analyze_strategy_performance"
    ]
```

### 3. 工具系统设计

金融专用工具:

```python
# deerflow/tools/financial/

@tool
def get_market_data(
    symbol: str,
    timeframe: str = "1h",
    limit: int = 100
) -> dict:
    """获取市场数据"""
    # 调用 marketplace/marketdata service
    pass

@tool
def calculate_indicators(
    data: dict,
    indicators: list[str]
) -> dict:
    """计算技术指标"""
    # RSI, MACD, EMA, etc.
    pass

@tool
def generate_signals(
    strategy: str,
    data: dict,
    parameters: dict
) -> dict:
    """生成交易信号"""
    pass

@tool
def backtest_strategy(
    strategy_code: str,
    start_date: str,
    end_date: str,
    initial_capital: float
) -> dict:
    """回测策略"""
    pass

@tool
def execute_trade(
    symbol: str,
    side: str,
    size: float,
    order_type: str = "market"
) -> dict:
    """执行交易"""
    # 调用 DEX module
    pass
```

### 4. 工作流编排

金融工作台工作流:

```python
# 使用LangGraph编排工作流

from langgraph.graph import StateGraph, END

class FinancialWorkflow:
    """金融工作台工作流编排"""

    def build_strategy_workflow(self):
        """构建策略工作流"""
        workflow = StateGraph(FinancialState)

        # 添加节点
        workflow.add_node("fetch_data", self.fetch_market_data)
        workflow.add_node("analyze", self.analyze_market)
        workflow.add_node("generate_signal", self.generate_trading_signal)
        workflow.add_node("risk_check", self.check_risk)
        workflow.add_node("execute", self.execute_trade)

        # 添加边
        workflow.set_entry_point("fetch_data")
        workflow.add_edge("fetch_data", "analyze")
        workflow.add_edge("analyze", "generate_signal")
        workflow.add_edge("generate_signal", "risk_check")

        # 条件边
        workflow.add_conditional_edges(
            "risk_check",
            self.should_execute,
            {
                "execute": "execute",
                "skip": END
            }
        )
        workflow.add_edge("execute", END)

        return workflow.compile()
```

## 与GAAS平台的集成

### 1. 服务集成

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          GAAS Platform Integration                          │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    Financial Workbench (Go)                          │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │   Strategy   │  │   Workflow   │  │   Backtest   │             │   │
│  │  │   Service    │  │   Engine     │  │   Engine     │             │   │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘             │   │
│  │         │                 │                 │                      │   │
│  │         └─────────────────┴─────────────────┘                      │   │
│  │                           │                                        │   │
│  │                    ┌──────▼──────┐                                 │   │
│  │                    │ DeerFlow    │                                 │   │
│  │                    │ Client (Go) │                                 │   │
│  │                    └──────┬──────┘                                 │   │
│  └───────────────────────────┼────────────────────────────────────────┘   │
│                              │                                             │
│                              ▼                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    DeerFlow (Python)                                 │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ Lead Agent   │  │ Subagents    │  │ Skills       │             │   │
│  │  │ (金融主代理)  │  │ (子代理)      │  │ (技能)        │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    Shared Services                                   │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │   │
│  │  │ Market Data  │  │   DEX        │  │   RL         │             │   │
│  │  │ Service      │  │   Module     │  │   Module     │             │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2. API集成

```go
// internal/financial/deerflow/client.go

type DeerFlowClient struct {
    baseURL    string
    httpClient *http.Client
}

// ExecuteSkill 执行金融技能
func (c *DeerFlowClient) ExecuteSkill(
    ctx context.Context,
    skill string,
    input map[string]interface{},
    userID string,
) (*SkillResult, error) {
    req := &ExecuteRequest{
        Skill:   skill,
        Input:   input,
        UserID:  userID,
        Context: map[string]interface{}{
            "market_data": getMarketData(ctx),
            "portfolio":   getPortfolio(ctx, userID),
        },
    }

    // 调用DeerFlow API
    resp, err := c.httpClient.Post(
        c.baseURL+"/api/skills/execute",
        "application/json",
        encodeBody(req),
    )
    // ...
}

// DelegateToSubagent 委托给子代理
func (c *DeerFlowClient) DelegateToSubagent(
    ctx context.Context,
    agentType string,
    task string,
    context map[string]interface{},
) (*SubagentResult, error) {
    req := &DelegateRequest{
        AgentType: agentType,
        Task:      task,
        Context:   context,
    }

    // 调用DeerFlow子代理API
    resp, err := c.httpClient.Post(
        c.baseURL+"/api/agents/delegate",
        "application/json",
        encodeBody(req),
    )
    // ...
}
```

### 3. 数据流

```
用户请求
    │
    ▼
┌──────────────────┐
│ Financial API    │ (Go Backend)
│ (Gateway)        │
└────────┬─────────┘
         │
         ▼
┌──────────────────┐
│ DeerFlow Client  │ (Go SDK)
└────────┬─────────┘
         │ HTTP/JSON
         ▼
┌──────────────────┐
│ DeerFlow Gateway │ (Python FastAPI)
│ (Port 8001)      │
└────────┬─────────┘
         │
         ▼
┌──────────────────┐
│ LangGraph Server │ (Python)
│ (Port 2024)      │
└────────┬─────────┘
         │
    ┌────┴────┐
    ▼         ▼
┌───────┐  ┌────────┐
│ Agent │  │ Skills │
└───┬───┘  └────────┘
    │
    ▼
┌──────────────────┐
│ Shared Services  │
│ (Market/DEX/RL)  │
└──────────────────┘
```

## 实施计划

### Phase 1: 基础集成
1. 部署DeerFlow服务
2. 创建DeerFlow Client Go SDK
3. 集成Market Data Service作为MCP Server

### Phase 2: 技能开发
1. 开发金融专用技能包
2. 创建技能市场
3. 实现用户级技能配置

### Phase 3: 子代理系统
1. 开发金融专用子代理
2. 实现代理间协作
3. 集成到工作流引擎

### Phase 4: 工作流编排
1. 可视化工作流编辑器
2. 策略模板系统
3. 自动化策略执行

## 总结

通过DeerFlow统一管理:
1. **技能管理**: 用户可自定义技能配置，技能可共享
2. **子代理系统**: 专业化分工，提高决策质量
3. **工具集成**: 统一工具调用接口
4. **工作流编排**: 可视化策略设计
5. **记忆系统**: 跨会话学习和优化

金融工作台作为DeerFlow的一个应用场景，复用其Super Agent Harness能力，同时保持与GAAS平台其他模块的紧密集成。
