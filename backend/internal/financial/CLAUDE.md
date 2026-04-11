# 金融工作台 (AI Financial Workbench)

## 项目概述

金融工作台是 GAAS 平台的核心 AI 应用之一，提供 **7×24小时无人值守的智能交易服务**。

**核心价值主张**：
- AI 自动分析市场，生成交易策略
- 用户定义策略，AI代理自动执行
- 风险控制 + 自动止损止盈
- 多交易所聚合，最优价格执行

**核心场景**：
```
用户分析 → 策略定义 → AI代理监控 → 信号触发 → 自动执行 → 收益结算
    ↑                                              ↓
    └──────────── 策略优化反馈 ← 执行报告 ───────────┘
```

---

## 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         AI 金融工作台架构                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                      Data Layer (数据层)                            │   │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────┐ │   │
│  │  │  Exchange│  │   On-    │  │  Social  │  │   News   │  │  Macro │ │   │
│  │  │   APIs   │  │  Chain   │  │  Media   │  │   Feed   │  │  Data  │ │   │
│  │  │  (CEX/   │  │  (DEX/   │  │(Twitter/ │  │          │  │        │ │   │
│  │  │   DEX)   │  │  Chain)  │  │ Discord) │  │          │  │        │ │   │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘  └────────┘ │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                   Analysis Engine (分析引擎)                         │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │   │
│  │  │  Technical   │  │   Sentiment  │  │   On-Chain   │              │   │
│  │  │   Analysis   │  │   Analysis   │  │   Analysis   │              │   │
│  │  │  (TA/ML)     │  │   (NLP/LLM)  │  │   (Whales/   │              │   │
│  │  │              │  │              │  │   Flows)     │              │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘              │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │   │
│  │  │   Pattern    │  │  Correlation │  │  Prediction  │              │   │
│  │  │ Recognition  │  │   Analysis   │  │    (LSTM/    │              │   │
│  │  │              │  │              │  │ Transformer) │              │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘              │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                  Strategy Engine (策略引擎)                          │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐ │   │
│  │  │   Visual    │  │   Natural   │  │   Template  │  │   Backtest  │ │   │
│  │  │   Editor    │  │   Language  │  │   Library   │  │   Engine    │ │   │
│  │  │  (拖拽策略)  │  │  (自然语言)  │  │  (预设策略)  │  │  (历史回测)  │ │   │
│  │  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘ │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    AI Agent (智能代理)                               │   │
│  │  ┌───────────────────────────────────────────────────────────────┐ │   │
│  │  │                     Agent Loop                                 │ │   │
│  │  │  ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐   │ │   │
│  │  │  │ Monitor │ →  │ Analyze │ →  │ Decide  │ →  │ Execute │   │ │   │
│  │  │  │ (监控)  │    │ (分析)  │    │ (决策)  │    │ (执行)  │   │ │   │
│  │  │  └─────────┘    └─────────┘    └─────────┘    └─────────┘   │ │   │
│  │  │       ↑                                            ↓         │ │   │
│  │  │       └────────────── Report/Feedback ←─────────────┘         │ │   │
│  │  └───────────────────────────────────────────────────────────────┘ │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐              │   │
│  │  │  Multi-     │  │   Risk      │  │  Emergency  │              │   │
│  │  │  Agent      │  │   Control   │  │   Stop      │              │   │
│  │  │  (多代理协作)│  │  (风险控制)  │  │  (紧急停止)  │              │   │
│  │  └─────────────┘  └─────────────┘  └─────────────┘              │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                  Execution Engine (执行引擎)                         │   │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐           │   │
│  │  │  Order   │  │  Smart   │  │  Multi-  │  │   P&L    │           │   │
│  │  │  Router  │  │  Order   │  │  Exchange│  │ Tracking │           │   │
│  │  │          │  │  Types   │  │  Arb     │  │          │           │   │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘           │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                     Risk Management (风控层)                         │   │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐           │   │
│  │  │ Position │  │  Stop    │  │  Drawdown│  │ Exposure │           │   │
│  │  │  Limit   │  │  Loss    │  │  Limit   │  │ Control  │           │   │
│  │  │          │  │  /Take   │  │          │  │          │           │   │
│  │  │          │  │  Profit  │  │          │  │          │           │   │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘           │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 目录结构

```
financial/
├── analysis/                   # 分析引擎
│   ├── technical/             # 技术分析
│   │   ├── indicators.go      # 技术指标 (RSI, MACD, etc.)
│   │   ├── patterns.go        # 形态识别
│   │   ├── ml_model.go        # ML预测模型
│   │   └── types.go
│   ├── sentiment/             # 情绪分析
│   │   ├── nlp.go             # NLP分析
│   │   ├── social.go          # 社交媒体情绪
│   │   ├── llm.go             # LLM情绪分析
│   │   └── types.go
│   ├── onchain/               # 链上分析
│   │   ├── whales.go          # 巨鲸追踪
│   │   ├── flows.go           # 资金流向
│   │   ├── smart_money.go     # 聪明钱追踪
│   │   └── types.go
│   └── correlation/           # 相关性分析
│       ├── matrix.go          # 相关性矩阵
│       ├── lead_lag.go        # 领先滞后分析
│       └── types.go
│
├── strategy/                   # 策略引擎
│   ├── editor/                # 可视化编辑器
│   │   ├── nodes.go           # 策略节点
│   │   ├── graph.go           # 策略图
│   │   └── types.go
│   ├── nlp/                   # 自然语言策略
│   │   ├── parser.go          # 策略解析
│   │   ├── generator.go       # 代码生成
│   │   └── types.go
│   ├── template/              # 策略模板库
│   │   ├── library.go         # 预设策略
│   │   ├── grid_trading.go    # 网格策略
│   │   ├── martingale.go      # 马丁策略
│   │   ├── trend_following.go # 趋势跟踪
│   │   └── types.go
│   └── backtest/              # 回测引擎
│       ├── engine.go          # 回测执行
│       ├── metrics.go         # 绩效指标
│       ├── report.go          # 回测报告
│       └── types.go
│
├── agent/                      # AI代理
│   ├── core/                  # 代理核心
│   │   ├── agent.go           # 代理定义
│   │   ├── loop.go            # 主循环
│   │   ├── memory.go          # 记忆系统
│   │   └── types.go
│   ├── skills/                # 代理技能
│   │   ├── market_analysis.go # 市场分析
│   │   ├── signal_detection.go# 信号检测
│   │   ├── risk_assessment.go # 风险评估
│   │   └── execution.go       # 执行技能
│   ├── multi_agent/           # 多代理系统
│   │   ├── coordinator.go     # 协调器
│   │   ├── specialist.go      # 专家代理
│   │   └── consensus.go       # 共识机制
│   └── llm/                   # LLM集成
│       ├── provider.go        # LLM提供商
│       ├── prompt.go          # Prompt工程
│       └── tools.go           # 工具调用
│
├── execution/                  # 执行引擎
│   ├── router/                # 订单路由
│   │   ├── exchange.go        # 交易所接口
│   │   ├── smart_router.go    # 智能路由
│   │   └── types.go
│   ├── order/                 # 订单管理
│   │   ├── types.go           # 订单类型
│   │   ├── builder.go         # 订单构建
│   │   └── tracker.go         # 订单追踪
│   ├── arbitrage/             # 套利引擎
│   │   ├── cross_exchange.go  # 跨所套利
│   │   ├── triangular.go      # 三角套利
│   │   └── funding.go         # 资金费率套利
│   └── pnl/                   # 盈亏追踪
│       ├── calculator.go      # P&L计算
│       ├── report.go          # 收益报告
│       └── types.go
│
├── risk/                       # 风控系统
│   ├── limits/                # 限制管理
│   │   ├── position.go        # 仓位限制
│   │   ├── daily.go           # 日限额
│   │   └── exposure.go        # 敞口限制
│   ├── stops/                 # 止损止盈
│   │   ├── stop_loss.go       # 止损
│   │   ├── take_profit.go     # 止盈
│   │   └── trailing.go        # 追踪止损
│   ├── drawdown/              # 回撤控制
│   │   ├── monitor.go         # 回撤监控
│   │   └── circuit_breaker.go # 熔断机制
│   └── alerts/                # 预警系统
│       ├── notifications.go   # 通知
│       └── emergency.go       # 紧急处理
│
├── market/                     # 市场数据
│   ├── exchange/              # 交易所集成
│   │   ├── binance.go
│   │   ├── okx.go
│   │   ├── bybit.go
│   │   ├── dydx.go
│   │   └── types.go
│   ├── data_feed/             # 数据流
│   │   ├── websocket.go       # WebSocket连接
│   │   ├── aggregator.go      # 数据聚合
│   │   └── storage.go         # 数据存储
│   └── cache/                 # 缓存层
│       ├── redis.go
│       └── local.go
│
└── types/                      # 共享类型
    ├── common.go
    ├── market.go
    ├── order.go
    └── trade.go
```

---

## 核心实现

### 1. AI交易代理

```go
package agent

import (
    "context"
    "fmt"
    "time"
)

// TradingAgent AI交易代理
type TradingAgent struct {
    ID            string
    UserID        string
    StrategyID    string
    State         AgentState
    Config        AgentConfig
    Memory        *AgentMemory
    Skills        []Skill
    RiskManager   *RiskManager
    LLM           LLMProvider
    ExecutionCh   chan *ExecutionCommand
    StopCh        chan struct{}
}

// AgentState 代理状态
type AgentState string
const (
    StateIdle       AgentState = "idle"        // 空闲
    StateMonitoring AgentState = "monitoring"  // 监控中
    StateAnalyzing  AgentState = "analyzing"   // 分析中
    StateDeciding   AgentState = "deciding"    // 决策中
    StateExecuting  AgentState = "executing"   // 执行中
    StatePaused     AgentState = "paused"      // 暂停
    StateStopped    AgentState = "stopped"     // 停止
)

// AgentConfig 代理配置
type AgentConfig struct {
    Strategy          Strategy              // 交易策略
    RiskProfile       RiskProfile           // 风险偏好
    MaxPosition       decimal.Decimal       // 最大仓位
    MaxDailyLoss      decimal.Decimal       // 最大日亏损
    StopLossPercent   decimal.Decimal       // 止损百分比
    TakeProfitPercent decimal.Decimal       // 止盈百分比
    TradingHours      []TradingHour         // 交易时段
    CheckInterval     time.Duration         // 检查间隔
    LLMEnabled        bool                  // 是否启用LLM
}

// Run 主循环
func (a *TradingAgent) Run(ctx context.Context) {
    ticker := time.NewTicker(a.Config.CheckInterval)
    defer ticker.Stop()

    a.State = StateMonitoring

    for {
        select {
        case <-ctx.Done():
            return
        case <-a.StopCh:
            a.State = StateStopped
            return
        case <-ticker.C:
            a.executeLoop(ctx)
        case cmd := <-a.ExecutionCh:
            a.handleCommand(ctx, cmd)
        }
    }
}

// executeLoop 执行主循环 (Monitor → Analyze → Decide → Execute)
func (a *TradingAgent) executeLoop(ctx context.Context) {
    // 1. Monitor - 监控市场状态
    a.State = StateMonitoring
    marketState, err := a.monitor(ctx)
    if err != nil {
        a.logError("monitor failed", err)
        return
    }

    // 2. Analyze - 分析市场
    a.State = StateAnalyzing
    analysis, err := a.analyze(ctx, marketState)
    if err != nil {
        a.logError("analyze failed", err)
        return
    }

    // 记录到记忆
    a.Memory.AddObservation(analysis)

    // 3. Decide - 决策
    a.State = StateDeciding
    decision, err := a.decide(ctx, analysis)
    if err != nil {
        a.logError("decide failed", err)
        return
    }

    // 4. Execute - 执行
    if decision.Action != ActionHold {
        a.State = StateExecuting
        if err := a.execute(ctx, decision); err != nil {
            a.logError("execute failed", err)
        }
    }

    a.State = StateMonitoring
}

// monitor 监控市场
func (a *TradingAgent) monitor(ctx context.Context) (*MarketState, error) {
    // 获取市场数据
    prices, err := a.getMarketData(ctx)
    if err != nil {
        return nil, err
    }

    // 获取持仓信息
    positions, err := a.getPositions(ctx)
    if err != nil {
        return nil, err
    }

    // 获取账户余额
    balance, err := a.getBalance(ctx)
    if err != nil {
        return nil, err
    }

    return &MarketState{
        Prices:    prices,
        Positions: positions,
        Balance:   balance,
        Timestamp: time.Now(),
    }, nil
}

// analyze 分析市场
func (a *TradingAgent) analyze(ctx context.Context, state *MarketState) (*MarketAnalysis, error) {
    analysis := &MarketAnalysis{
        Timestamp: time.Now(),
    }

    // 技术分析
    taResult := a.Skills["technical"].Execute(ctx, state)
    analysis.Technical = taResult.(*TechnicalAnalysis)

    // 情绪分析 (如果启用)
    if a.Config.LLMEnabled {
        sentimentResult := a.Skills["sentiment"].Execute(ctx, state)
        analysis.Sentiment = sentimentResult.(*SentimentAnalysis)
    }

    // 链上分析 (如果是加密货币)
    if state.IsCrypto {
        onchainResult := a.Skills["onchain"].Execute(ctx, state)
        analysis.OnChain = onchainResult.(*OnChainAnalysis)
    }

    // 综合评分
    analysis.Score = a.calculateScore(analysis)

    return analysis, nil
}

// decide 决策
func (a *TradingAgent) decide(ctx context.Context, analysis *MarketAnalysis) (*TradeDecision, error) {
    // 使用LLM进行高级决策 (如果启用)
    if a.Config.LLMEnabled {
        return a.llmDecide(ctx, analysis)
    }

    // 基于规则决策
    return a.ruleBasedDecide(ctx, analysis)
}

// llmDecide LLM决策
func (a *TradingAgent) llmDecide(ctx context.Context, analysis *MarketAnalysis) (*TradeDecision, error) {
    // 构建Prompt
    prompt := a.buildDecisionPrompt(analysis)

    // 调用LLM
    response, err := a.LLM.Complete(ctx, prompt)
    if err != nil {
        return nil, err
    }

    // 解析决策
    decision, err := a.parseDecision(response)
    if err != nil {
        return nil, err
    }

    // 风控检查
    if err := a.RiskManager.Validate(decision); err != nil {
        return &TradeDecision{Action: ActionHold, Reason: err.Error()}, nil
    }

    return decision, nil
}

// buildDecisionPrompt 构建决策Prompt
func (a *TradingAgent) buildDecisionPrompt(analysis *MarketAnalysis) string {
    return fmt.Sprintf(`你是一位专业的交易分析师。请根据以下市场分析做出交易决策。

当前持仓: %v
账户余额: %v

技术分析:
- 趋势: %s
- RSI: %.2f
- MACD: %s
- 支撑/阻力: %.2f / %.2f

情绪分析:
- 整体情绪: %s
- 社交媒体热度: %.2f

历史决策记录:
%v

请输出JSON格式的决策:
{
    "action": "BUY/SELL/HOLD",
    "confidence": 0-1,
    "size": "仓位大小",
    "reason": "决策理由",
    "stop_loss": 止损价格,
    "take_profit": 止盈价格
}`,
        analysis.Positions,
        analysis.Balance,
        analysis.Technical.Trend,
        analysis.Technical.RSI,
        analysis.Technical.MACD,
        analysis.Technical.Support,
        analysis.Technical.Resistance,
        analysis.Sentiment.Overall,
        analysis.Sentiment.SocialHeat,
        a.Memory.RecentDecisions(5),
    )
}

// execute 执行交易
func (a *TradingAgent) execute(ctx context.Context, decision *TradeDecision) error {
    // 构建订单
    order := &Order{
        Symbol:      a.Config.Strategy.Symbol,
        Side:        decision.Action.ToSide(),
        Type:        OrderTypeLimit,
        Size:        decision.Size,
        Price:       decision.Price,
        StopLoss:    decision.StopLoss,
        TakeProfit:  decision.TakeProfit,
        ClientOrderID: fmt.Sprintf("%s-%d", a.ID, time.Now().Unix()),
    }

    // 风控检查
    if err := a.RiskManager.PreTradeCheck(order); err != nil {
        return fmt.Errorf("risk check failed: %w", err)
    }

    // 执行订单
    result, err := a.executeOrder(ctx, order)
    if err != nil {
        return err
    }

    // 记录交易
    a.Memory.AddTrade(result)

    // 发送通知
    a.notifyUser(decision, result)

    return nil
}
```

### 2. 风控系统

```go
package risk

import (
    "context"
    "fmt"
    "sync"
    "time"
)

// RiskManager 风控管理器
type RiskManager struct {
    UserID        string
    Config        RiskConfig
    State         *RiskState
    mu            sync.RWMutex
    alerts        []Alert
}

// RiskConfig 风控配置
type RiskConfig struct {
    // 仓位限制
    MaxPositionValue    decimal.Decimal   // 最大仓位价值
    MaxPositionPercent  decimal.Decimal   // 最大仓位比例 (%)
    MaxLeverage         decimal.Decimal   // 最大杠杆倍数

    // 损失限制
    MaxDailyLoss        decimal.Decimal   // 最大日亏损
    MaxDrawdownPercent  decimal.Decimal   // 最大回撤比例
    MaxConsecutiveLoss  int               // 最大连续亏损次数

    // 止损止盈
    DefaultStopLoss     decimal.Decimal   // 默认止损 (%)
    DefaultTakeProfit   decimal.Decimal   // 默认止盈 (%)
    TrailingStopEnabled bool              // 追踪止损

    // 交易限制
    MaxOrdersPerMinute  int               // 每分钟最大订单数
    MaxOrdersPerHour    int               // 每小时最大订单数
    CooldownAfterLoss   time.Duration     // 亏损后冷却时间
}

// RiskState 风控状态
type RiskState struct {
    CurrentPositions    map[string]*Position
    DailyPnL            decimal.Decimal
    TotalPnL            decimal.Decimal
    MaxDrawdown         decimal.Decimal
    ConsecutiveLosses   int
    LastTradeTime       time.Time
    OrdersInLastMinute  int
    OrdersInLastHour    int
    IsInCooldown        bool
    CooldownEndTime     time.Time
}

// Validate 验证交易决策
func (r *RiskManager) Validate(decision *TradeDecision) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    // 检查冷却期
    if r.State.IsInCooldown && time.Now().Before(r.State.CooldownEndTime) {
        return fmt.Errorf("in cooldown period until %v", r.State.CooldownEndTime)
    }

    // 检查日亏损限制
    if r.State.DailyPnL.Neg().GreaterThan(r.Config.MaxDailyLoss) {
        return fmt.Errorf("daily loss limit reached: %v", r.State.DailyPnL)
    }

    // 检查回撤限制
    if r.State.MaxDrawdown.GreaterThan(r.Config.MaxDrawdownPercent) {
        return fmt.Errorf("max drawdown limit reached: %v", r.State.MaxDrawdown)
    }

    // 检查连续亏损
    if r.State.ConsecutiveLosses >= r.Config.MaxConsecutiveLoss {
        return fmt.Errorf("max consecutive losses reached: %d", r.State.ConsecutiveLosses)
    }

    return nil
}

// PreTradeCheck 交易前检查
func (r *RiskManager) PreTradeCheck(order *Order) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    // 计算新仓位
    newPosition := r.calculateNewPosition(order)

    // 检查仓位限制
    totalPosition := r.calculateTotalPosition()
    if totalPosition.Add(newPosition.Value).GreaterThan(r.Config.MaxPositionValue) {
        return fmt.Errorf("position value limit exceeded")
    }

    // 检查杠杆限制
    if newPosition.Leverage.GreaterThan(r.Config.MaxLeverage) {
        return fmt.Errorf("leverage limit exceeded: %v", newPosition.Leverage)
    }

    // 检查订单频率
    if r.State.OrdersInLastMinute >= r.Config.MaxOrdersPerMinute {
        return fmt.Errorf("order rate limit exceeded (per minute)")
    }

    return nil
}

// UpdateAfterTrade 交易后更新状态
func (r *RiskManager) UpdateAfterTrade(trade *Trade) {
    r.mu.Lock()
    defer r.mu.Unlock()

    // 更新P&L
    r.State.DailyPnL = r.State.DailyPnL.Add(trade.PnL)
    r.State.TotalPnL = r.State.TotalPnL.Add(trade.PnL)

    // 更新连续亏损
    if trade.PnL.IsNegative() {
        r.State.ConsecutiveLosses++
        // 触发冷却
        if r.State.ConsecutiveLosses >= 3 {
            r.State.IsInCooldown = true
            r.State.CooldownEndTime = time.Now().Add(r.Config.CooldownAfterLoss)
            r.sendAlert(Alert{
                Type:      AlertTypeCooldown,
                Level:     AlertLevelWarning,
                Message:   fmt.Sprintf("Entered cooldown period after %d consecutive losses", r.State.ConsecutiveLosses),
                Timestamp: time.Now(),
            })
        }
    } else {
        r.State.ConsecutiveLosses = 0
        r.State.IsInCooldown = false
    }

    // 更新回撤
    r.updateDrawdown()

    // 更新订单频率
    r.State.OrdersInLastMinute++
    r.State.OrdersInLastHour++
    r.State.LastTradeTime = time.Now()
}

// CircuitBreaker 熔断机制
func (r *RiskManager) CircuitBreaker(ctx context.Context) error {
    // 检查是否需要熔断
    if r.State.DailyPnL.Neg().GreaterThan(r.Config.MaxDailyLoss.Mul(decimal.NewFromFloat(1.5))) {
        // 紧急熔断：停止所有交易
        r.sendAlert(Alert{
            Type:      AlertTypeCircuitBreaker,
            Level:     AlertLevelCritical,
            Message:   "CIRCUIT BREAKER: Emergency stop due to excessive losses",
            Timestamp: time.Now(),
        })

        // 平仓所有持仓
        return r.emergencyLiquidation(ctx)
    }

    return nil
}
```

### 3. 回测引擎

```go
package backtest

import (
    "context"
    "fmt"
    "time"
)

// BacktestEngine 回测引擎
type BacktestEngine struct {
    Strategy    *Strategy
    DataSource  MarketDataSource
    Config      BacktestConfig
}

// BacktestConfig 回测配置
type BacktestConfig struct {
    StartTime      time.Time
    EndTime        time.Time
    InitialCapital decimal.Decimal
    Symbols        []string
    Timeframe      string
    FeeRate        decimal.Decimal
    Slippage       decimal.Decimal
}

// BacktestResult 回测结果
type BacktestResult struct {
    Config          BacktestConfig
    TotalReturn     decimal.Decimal    // 总收益率
    AnnualizedReturn decimal.Decimal   // 年化收益率
    SharpeRatio     float64            // 夏普比率
    MaxDrawdown     decimal.Decimal    // 最大回撤
    WinRate         float64            // 胜率
    ProfitFactor    float64            // 盈亏比
    TotalTrades     int                // 总交易次数
    AvgTradeReturn  decimal.Decimal    // 平均交易收益
    Trades          []Trade            // 交易记录
    EquityCurve     []EquityPoint      // 权益曲线
}

// Run 执行回测
func (e *BacktestEngine) Run(ctx context.Context) (*BacktestResult, error) {
    // 1. 加载历史数据
    data, err := e.DataSource.Load(ctx, e.Config.StartTime, e.Config.EndTime, e.Config.Symbols)
    if err != nil {
        return nil, fmt.Errorf("load data failed: %w", err)
    }

    // 2. 初始化状态
    state := &BacktestState{
        Capital:   e.Config.InitialCapital,
        Positions: make(map[string]*Position),
        Trades:    []Trade{},
    }

    // 3. 遍历历史数据
    for _, candle := range data {
        // 更新市场状态
        state.UpdateMarket(candle)

        // 生成信号
        signal := e.Strategy.GenerateSignal(candle, state)

        // 执行交易
        if signal != nil {
            trade := e.executeSignal(state, signal)
            state.Trades = append(state.Trades, *trade)
        }

        // 记录权益
        state.EquityCurve = append(state.EquityCurve, EquityPoint{
            Time:   candle.Time,
            Equity: state.TotalEquity(),
        })
    }

    // 4. 计算绩效指标
    return e.calculateMetrics(state), nil
}

// calculateMetrics 计算绩效指标
func (e *BacktestEngine) calculateMetrics(state *BacktestState) *BacktestResult {
    returns := make([]float64, len(state.EquityCurve)-1)
    for i := 1; i < len(state.EquityCurve); i++ {
        r := state.EquityCurve[i].Equity.Div(state.EquityCurve[i-1].Equity).Sub(decimal.NewFromInt(1))
        returns[i-1], _ = r.Float64()
    }

    // 计算夏普比率
    sharpe := calculateSharpeRatio(returns)

    // 计算最大回撤
    maxDD := calculateMaxDrawdown(state.EquityCurve)

    // 计算胜率
    winCount := 0
    totalPnL := decimal.Zero
    for _, t := range state.Trades {
        if t.PnL.IsPositive() {
            winCount++
        }
        totalPnL = totalPnL.Add(t.PnL)
    }
    winRate := float64(winCount) / float64(len(state.Trades))

    // 计算盈亏比
    profitFactor := calculateProfitFactor(state.Trades)

    totalReturn := state.TotalEquity().Div(e.Config.InitialCapital).Sub(decimal.NewFromInt(1))
    days := e.Config.EndTime.Sub(e.Config.StartTime).Hours() / 24
    annualizedReturn := totalReturn.Mul(decimal.NewFromFloat(365.0 / days))

    return &BacktestResult{
        Config:           e.Config,
        TotalReturn:      totalReturn,
        AnnualizedReturn: annualizedReturn,
        SharpeRatio:      sharpe,
        MaxDrawdown:      maxDD,
        WinRate:          winRate,
        ProfitFactor:     profitFactor,
        TotalTrades:      len(state.Trades),
        Trades:           state.Trades,
        EquityCurve:      state.EquityCurve,
    }
}
```

---

## API 设计

```
# 市场数据
GET  /api/v1/financial/market/price          # 获取价格
GET  /api/v1/financial/market/klines         # K线数据
GET  /api/v1/financial/market/orderbook      # 订单簿
GET  /api/v1/financial/market/trades         # 成交记录

# 分析
GET  /api/v1/financial/analysis/technical    # 技术分析
GET  /api/v1/financial/analysis/sentiment    # 情绪分析
GET  /api/v1/financial/analysis/onchain      # 链上分析

# 策略
POST /api/v1/financial/strategy              # 创建策略
PUT  /api/v1/financial/strategy/:id          # 更新策略
POST /api/v1/financial/strategy/:id/backtest # 回测策略
GET  /api/v1/financial/strategy/templates    # 策略模板

# 代理
POST /api/v1/financial/agent                 # 创建代理
GET  /api/v1/financial/agent/:id             # 代理状态
POST /api/v1/financial/agent/:id/start       # 启动代理
POST /api/v1/financial/agent/:id/stop        # 停止代理
POST /api/v1/financial/agent/:id/pause       # 暂停代理
GET  /api/v1/financial/agent/:id/logs        # 代理日志

# 执行
GET  /api/v1/financial/orders                # 订单列表
GET  /api/v1/financial/positions             # 持仓列表
GET  /api/v1/financial/trades                # 成交记录
GET  /api/v1/financial/pnl                   # 盈亏统计

# 风控
GET  /api/v1/financial/risk/status           # 风控状态
PUT  /api/v1/financial/risk/config           # 风控配置
POST /api/v1/financial/risk/emergency-stop   # 紧急停止
```

---

## 相关文档

- [策略模板库](./strategy/template/README.md)
- [回测引擎使用指南](./strategy/backtest/README.md)
- [AI代理配置](./agent/README.md)
- [风控系统说明](./risk/README.md)
- [交易所集成](./market/exchange/README.md)

---

**最后更新**: 2026-03-22
**维护者**: GAAS Platform Team
**版本**: v1.0 (AI金融工作台)
