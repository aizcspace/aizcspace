# AI TOKEN 套利引擎 (Arbitrage Engine)

## 模块概述

AI TOKEN 套利引擎是 GAAS Platform 的核心商业功能，通过监控多个价格源（DEX/CEX/预言机），自动发现套利机会并执行交易，为矿工创造收益。

**核心特性**:
- 🔍 多源价格监控 (AMM/OrderBook/Binance/Coinbase/预言机)
- ⚡ 实时套利机会检测
- 🤖 自动/手动交易执行
- 🛡️ 完整风险管理
- 📊 实时收益统计

## 架构设计

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         AI TOKEN 套利引擎架构                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         价格数据源层                                    │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐             │  │
│  │  │ AMM      │  │ OrderBook│  │ Binance  │  │ Oracle   │             │  │
│  │  │ 内部AMM  │  │ 内部订单簿│  │ 币安API  │  │ 链上预言机│             │  │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘             │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         套利检测引擎                                    │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐ │  │
│  │  │ 价格聚合 → 价差计算 → 机会评分 → 风险过滤 → 机会池              │ │  │
│  │  └─────────────────────────────────────────────────────────────────┘ │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         交易执行层                                      │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐ │  │
│  │  │ Gas预估 → 交易签名 → 链上执行 → 结果确认 → 收益计算             │ │  │
│  │  └─────────────────────────────────────────────────────────────────┘ │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    ↓                                         │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         风险管理                                        │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐             │  │
│  │  │ 仓位限制 │  │ 日损限制 │  │ 回撤控制 │  │ 冷却机制 │             │  │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────┘             │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

## 核心功能

### 1. 多源价格监控

支持多个价格数据源，实时监控 AIZC/AIT 价格：

- **内部 AMM** - gaas::amm 流动性池价格
- **内部 OrderBook** - gaas::OrderBook 订单簿价格
- **Binance** - 币安交易所 API
- **Coinbase** - Coinbase 交易所 API
- **OKX** - OKX 交易所 API
- **链上预言机** - Pyth/Chainlink 预言机价格

### 2. 套利机会检测

```go
// 价差计算
spread = sellPrice - buyPrice
spreadPercent = (spread / buyPrice) * 10000 // 基点

// 预期利润 (扣除手续费)
fees = buyPrice * 0.003 + sellPrice * 0.003 // 0.3% 双向手续费
expectedProfit = spread - fees

// 机会评分
confidence = f(价格新鲜度, 数据有效性, 流动性充足度)
riskScore = f(价格波动, 流动性, 价差大小, 延迟, 来源可靠性)
```

### 3. 风险管理

**五维风险评分系统**:
- 价格波动风险 (30%)
- 流动性风险 (25%)
- 价差大小风险 (20%)
- 延迟风险 (15%)
- 来源可靠性风险 (10%)

**风险控制机制**:
- 最大仓位限制
- 日最大交易次数
- 日最大亏损限制
- 最大回撤控制
- 交易冷却期
- 止损/止盈

### 4. 交易执行

**执行流程**:
1. 机会验证
2. Gas 预估
3. 交易签名
4. 链上执行
5. 结果确认
6. 收益计算

**滑点保护**:
- 最大滑点容忍度: 0.5%
- 如果实际滑点超过阈值，取消交易

## 配置参数

```go
type ArbitrageConfig struct {
    Enabled               bool            // 是否启用
    MinSpreadThreshold    decimal.Decimal // 最小套利阈值 (基点)
    MaxTradeAmount        decimal.Decimal // 最大单笔交易金额
    MinTradeAmount        decimal.Decimal // 最小单笔交易金额
    SlippageTolerance     decimal.Decimal // 滑点容忍度
    GasPriceLimit         decimal.Decimal // Gas 价格上限
    UpdateInterval        time.Duration   // 价格更新间隔
    CheckInterval         time.Duration   // 套利检查间隔
    TradeCooldown         time.Duration   // 交易冷却期
    MaxConcurrentTrades   int             // 最大并发交易数
    AutoExecute           bool            // 自动执行
    SimulationMode        bool            // 模拟模式
}
```

**默认配置**:
- 最小套利阈值: 1% (100基点)
- 最大单笔交易: 10,000 AIZC
- 滑点容忍度: 0.5%
- 价格更新间隔: 5秒
- 套利检查间隔: 1秒
- 交易冷却期: 30秒

## API 接口

### 获取套利机会
```http
GET /api/v1/miner/arbitrage/opportunities

Response:
{
    "opportunities": [
        {
            "id": "opp_123456",
            "pair": "AIZC/USDC",
            "buy_source": "amm",
            "sell_source": "binance",
            "buy_price": 1.2345,
            "sell_price": 1.2500,
            "spread": 0.0155,
            "spread_percent": 125,  // 1.25%
            "expected_profit": 15.5,
            "max_trade_size": 1000,
            "confidence": 0.85,
            "risk_score": 35,
            "valid_until": 1712345678
        }
    ],
    "total": 1
}
```

### 获取交易历史
```http
GET /api/v1/miner/arbitrage/trades?limit=20

Response:
{
    "trades": [
        {
            "id": "trade_123456",
            "opportunity_id": "opp_123456",
            "pair": "AIZC/USDC",
            "direction": "buy",
            "source": "amm",
            "amount": 1000,
            "entry_price": 1.2345,
            "exit_price": 1.2500,
            "gas_cost": 0.5,
            "slippage": 0.001,
            "actual_profit": 14.8,
            "status": "success",
            "tx_hash": "0x...",
            "created_at": 1712345678
        }
    ],
    "total": 1
}
```

### 获取投资组合
```http
GET /api/v1/miner/arbitrage/portfolio

Response:
{
    "total_value": 50000,
    "available_balance": 45000,
    "locked_balance": 5000,
    "daily_pnl": 125.5,
    "total_pnl": 2500.75,
    "daily_trade_count": 15,
    "positions": {
        "AIZC": {
            "token": "AIZC",
            "amount": 10000,
            "avg_price": 1.20,
            "unrealized_pnl": 500,
            "realized_pnl": 2000
        }
    }
}
```

### 获取统计信息
```http
GET /api/v1/miner/arbitrage/statistics

Response:
{
    "total_opportunities": 1500,
    "total_trades": 450,
    "daily_pnl": 125.5,
    "total_pnl": 2500.75,
    "daily_trade_count": 15,
    "is_running": true
}
```

### 手动执行套利
```http
POST /api/v1/miner/arbitrage/execute
Content-Type: application/json

{
    "opportunity_id": "opp_123456"
}

Response:
{
    "status": "success"
}
```

### 获取配置
```http
GET /api/v1/miner/arbitrage/config

Response:
{
    "enabled": true,
    "min_spread_threshold": 100,
    "max_trade_amount": 1000000000000,
    "auto_execute": false,
    "simulation_mode": true
}
```

### 更新配置
```http
PUT /api/v1/miner/arbitrage/config
Content-Type: application/json

{
    "enabled": true,
    "min_spread_threshold": 150,
    "max_trade_amount": 500000000000,
    "auto_execute": false,
    "simulation_mode": true
}
```

## 使用示例

### 启动套利引擎
```go
// 创建配置
config := &arbitrage.ArbitrageConfig{
    Enabled:            true,
    MinSpreadThreshold: decimal.NewFromInt(100),  // 1%
    MaxTradeAmount:     decimal.NewFromInt(1e12), // 10,000 AIZC
    MinTradeAmount:     decimal.NewFromInt(1e6),  // 0.01 AIZC
    SlippageTolerance:  decimal.NewFromInt(50),   // 0.5%
    GasPriceLimit:      decimal.NewFromInt(100),
    UpdateInterval:     5 * time.Second,
    CheckInterval:      1 * time.Second,
    TradeCooldown:      30 * time.Second,
    MaxConcurrentTrades: 5,
    AutoExecute:        false, // 手动模式
    SimulationMode:     true,  // 模拟模式
}

// 创建服务
service := arbitrage.NewService(config)

// 初始化
if err := service.Initialize(context.Background()); err != nil {
    log.Fatal(err)
}

// 启动
if err := service.Start(); err != nil {
    log.Fatal(err)
}

// 运行一段时间后停止
time.Sleep(1 * time.Hour)
service.Stop()
```

### 获取套利机会
```go
opportunities, err := service.GetOpportunities(ctx)
if err != nil {
    log.Fatal(err)
}

for _, opp := range opportunities {
    fmt.Printf("套利机会: %s\n", opp.ID)
    fmt.Printf("  交易对: %s/%s\n", opp.Pair.BaseToken, opp.Pair.QuoteToken)
    fmt.Printf("  买入: %s @ %s\n", opp.BuySource, opp.BuyPrice)
    fmt.Printf("  卖出: %s @ %s\n", opp.SellSource, opp.SellPrice)
    fmt.Printf("  价差: %s (%.2f%%)\n", opp.Spread, opp.SpreadPercent)
    fmt.Printf("  预期利润: %s\n", opp.ExpectedProfit)
    fmt.Printf("  置信度: %.2f\n", opp.Confidence)
    fmt.Printf("  风险评分: %.2f\n", opp.RiskScore)
}
```

### 执行手动套利
```go
err := service.ExecuteManualTrade(ctx, "opp_123456")
if err != nil {
    log.Fatal(err)
}
fmt.Println("套利交易已执行")
```

## 目录结构

```
arbitrage/
├── engine.go      # 套利引擎核心
├── service.go     # 服务层 + HTTP处理器
├── README.md      # 文档
└── engine_test.go # 测试 (待实现)
```

## 性能指标

- **价格更新延迟**: < 500ms
- **套利检测延迟**: < 100ms
- **交易执行延迟**: < 3s (链上确认)
- **并发交易数**: 5
- **日交易上限**: 100

## 安全考虑

1. **私钥安全** - 使用硬件钱包或托管服务
2. **交易签名** - 所有交易需要多重签名验证
3. **金额限制** - 单笔/单日交易上限
4. **紧急停止** - 异常情况自动暂停
5. **审计日志** - 所有操作记录日志

## 后续优化

- [ ] MEV 保护
- [ ] 闪电贷集成
- [ ] 多链套利
- [ ] 机器学习预测
- [ ] 社交套利信号

---

**最后更新**: 2026-04-01
**维护者**: GAAS Platform Team
**版本**: v1.0.0
