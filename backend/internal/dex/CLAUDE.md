# DEX - 去中心化交易所模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Vertex Protocol**: `../../references/vertex/`
  - 核心文件: `vertex-contracts/core/contracts/` - 智能合约实现
  - 核心文件: `vertex-indexer-service/` - 索引服务
  - 核心文件: `vertex-gateway-service/` - 网关服务
  - 用途: 混合式 DEX（订单簿 + AMM）

### 架构对比

**Vertex Protocol (参考架构)**:
```
Vertex DEX:
├── Clearinghouse (清算所)
│   ├── Spot Engine (现货引擎)
│   └── Perp Engine (永续引擎)
├── Orderbook (订单簿)
│   ├── Matching Engine
│   └── Risk Management
├── AMM (自动做市商)
│   └── Liquidity Pools
└── Sequencer (排序器)
    └── Off-chain Matching
```

**GAAS DEX (扩展实现)**:
```
GAAS DEX:
├── Trading Engine - 参考 Vertex
│   ├── Spot Trading (现货)
│   ├── Perpetual Trading (永续)
│   ├── Options Trading (期权) - 新增
│   └── Futures Trading (期货) - 新增
├── Orderbook Manager - 参考 Vertex
│   ├── Order Matching
│   ├── Price Discovery
│   └── Trade Settlement
├── AMM Pool - 参考 Vertex
│   ├── Constant Product (x*y=k)
│   ├── Stable Swap (稳定币)
│   └── Concentrated Liquidity (集中流动性)
├── Cross-chain Bridge (新增)
│   ├── Aptos ↔ Ethereum
│   ├── Aptos ↔ BSC
│   └── Asset Locking/Unlocking
└── Risk Management (新增)
    ├── Position Limits
    ├── Margin Requirements
    └── Liquidation Engine
```

## 模块职责

DEX 模块负责去中心化交易所的核心功能：
1. 现货交易（参考 Vertex Spot Engine）
2. 永续合约交易（参考 Vertex Perp Engine）
3. 订单簿管理和撮合
4. AMM 流动性池
5. 跨链桥接（新增）
6. 风险管理和清算（扩展）

## 核心架构

```
┌─────────────────────────────────────────────────────────────┐
│                    DEX 交易引擎架构                          │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  下单 → 订单簿 → 撮合引擎 → 清算 → 结算 → 资金划转        │
│    ↓       ↓        ↓        ↓      ↓        ↓             │
│  验证   价格发现  匹配算法  风控  链上确认  余额更新        │
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         订单簿 + AMM 混合模式                         │  │
│  ├──────────────────────────────────────────────────────┤  │
│  │ 1. 限价单 → 订单簿撮合                               │  │
│  │ 2. 市价单 → 优先订单簿，不足部分走 AMM               │  │
│  │ 3. 流动性提供 → AMM 池子                             │  │
│  │ 4. 大额交易 → 智能路由（订单簿 + AMM 组合）          │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 目录结构

```
dex/
├── trading/              # 交易引擎
│   ├── spot.go          # 现货交易
│   ├── perpetual.go     # 永续合约
│   ├── options.go       # 期权交易
│   └── futures.go       # 期货交易
├── orderbook/            # 订单簿
│   ├── book.go          # 订单簿管理
│   ├── matching.go      # 撮合引擎
│   ├── order.go         # 订单类型
│   └── trade.go         # 成交记录
├── amm/                  # AMM 池子
│   ├── pool.go          # 流动性池
│   ├── swap.go          # 兑换逻辑
│   ├── liquidity.go     # 流动性管理
│   └── pricing.go       # 定价算法
├── bridge/               # 跨链桥
│   ├── bridge.go        # 桥接管理
│   ├── lock.go          # 资产锁定
│   ├── unlock.go        # 资产解锁
│   └── validator.go     # 验证器
├── risk/                 # 风险管理
│   ├── margin.go        # 保证金
│   ├── liquidation.go   # 清算
│   ├── position.go      # 仓位管理
│   └── limits.go        # 限额控制
└── settlement/           # 结算
    ├── clearing.go      # 清算
    ├── settlement.go    # 结算
    └── funding.go       # 资金费率
```

## 核心功能

### 1. 现货交易

```go
// 现货交易引擎
type SpotEngine struct {
    orderbook *orderbook.OrderBook
    amm       *amm.Pool
    storage   storage.Storage
}

// 订单类型
type Order struct {
    ID          string      `json:"id"`
    UserID      string      `json:"user_id"`
    Type        OrderType   `json:"type"`        // limit, market, stop
    Side        OrderSide   `json:"side"`        // buy, sell
    Pair        string      `json:"pair"`        // "AIZC/USDT"
    Price       *big.Int    `json:"price"`       // 限价单价格
    Amount      *big.Int    `json:"amount"`      // 数量
    Filled      *big.Int    `json:"filled"`      // 已成交数量
    Status      OrderStatus `json:"status"`      // pending, filled, cancelled
    TimeInForce string      `json:"time_in_force"` // GTC, IOC, FOK
    CreatedAt   time.Time   `json:"created_at"`
}

// 下单
func (e *SpotEngine) PlaceOrder(
    ctx context.Context,
    order *Order,
) (*OrderResult, error) {
    // 1. 验证订单
    if err := e.validateOrder(order); err != nil {
        return nil, err
    }

    // 2. 检查余额
    balance, err := e.storage.GetBalance(ctx, order.UserID, order.Pair)
    if err != nil {
        return nil, err
    }
    if !e.hasSufficientBalance(order, balance) {
        return nil, errors.New("insufficient balance")
    }

    // 3. 冻结资金
    if err := e.freezeFunds(ctx, order); err != nil {
        return nil, err
    }

    // 4. 提交到订单簿
    result, err := e.orderbook.Submit(ctx, order)
    if err != nil {
        e.unfreezeFunds(ctx, order)
        return nil, err
    }

    // 5. 如果是市价单且未完全成交，走 AMM
    if order.Type == OrderTypeMarket && result.Filled.Cmp(order.Amount) < 0 {
        remaining := new(big.Int).Sub(order.Amount, result.Filled)
        ammResult, err := e.amm.Swap(ctx, order.Pair, remaining, order.Side)
        if err == nil {
            result.Filled.Add(result.Filled, ammResult.Amount)
            result.Trades = append(result.Trades, ammResult.Trades...)
        }
    }

    return result, nil
}
```

### 2. 永续合约

```go
// 永续合约引擎
type PerpetualEngine struct {
    orderbook  *orderbook.OrderBook
    positions  *PositionManager
    funding    *FundingRateCalculator
    liquidator *Liquidator
}

// 仓位
type Position struct {
    ID              string    `json:"id"`
    UserID          string    `json:"user_id"`
    Symbol          string    `json:"symbol"`       // "BTC-PERP"
    Side            string    `json:"side"`         // long, short
    Size            *big.Int  `json:"size"`         // 仓位大小
    EntryPrice      *big.Int  `json:"entry_price"`  // 开仓价格
    MarkPrice       *big.Int  `json:"mark_price"`   // 标记价格
    Leverage        int       `json:"leverage"`     // 杠杆倍数
    Margin          *big.Int  `json:"margin"`       // 保证金
    UnrealizedPnL   *big.Int  `json:"unrealized_pnl"` // 未实现盈亏
    LiquidationPrice *big.Int `json:"liquidation_price"` // 强平价格
    FundingRate     *big.Int  `json:"funding_rate"` // 资金费率
    CreatedAt       time.Time `json:"created_at"`
}

// 开仓
func (e *PerpetualEngine) OpenPosition(
    ctx context.Context,
    userID string,
    symbol string,
    side string,
    size *big.Int,
    leverage int,
) (*Position, error) {
    // 1. 计算所需保证金
    markPrice, err := e.getMarkPrice(ctx, symbol)
    if err != nil {
        return nil, err
    }
    
    requiredMargin := new(big.Int).Div(
        new(big.Int).Mul(size, markPrice),
        big.NewInt(int64(leverage)),
    )

    // 2. 检查余额
    balance, err := e.storage.GetBalance(ctx, userID, "USDT")
    if err != nil {
        return nil, err
    }
    if balance.Cmp(requiredMargin) < 0 {
        return nil, errors.New("insufficient margin")
    }

    // 3. 计算强平价格
    liquidationPrice := e.calculateLiquidationPrice(
        markPrice, leverage, side,
    )

    // 4. 创建仓位
    position := &Position{
        ID:               uuid.New().String(),
        UserID:           userID,
        Symbol:           symbol,
        Side:             side,
        Size:             size,
        EntryPrice:       markPrice,
        MarkPrice:        markPrice,
        Leverage:         leverage,
        Margin:           requiredMargin,
        LiquidationPrice: liquidationPrice,
        CreatedAt:        time.Now(),
    }

    // 5. 冻结保证金
    if err := e.freezeMargin(ctx, userID, requiredMargin); err != nil {
        return nil, err
    }

    // 6. 保存仓位
    if err := e.positions.Save(ctx, position); err != nil {
        e.unfreezeMargin(ctx, userID, requiredMargin)
        return nil, err
    }

    return position, nil
}

// 资金费率计算
func (e *PerpetualEngine) CalculateFundingRate(
    ctx context.Context,
    symbol string,
) (*big.Int, error) {
    // 1. 获取标记价格和指数价格
    markPrice, err := e.getMarkPrice(ctx, symbol)
    if err != nil {
        return nil, err
    }
    
    indexPrice, err := e.getIndexPrice(ctx, symbol)
    if err != nil {
        return nil, err
    }

    // 2. 计算溢价率
    premium := new(big.Int).Sub(markPrice, indexPrice)
    premiumRate := new(big.Int).Div(
        new(big.Int).Mul(premium, big.NewInt(10000)),
        indexPrice,
    )

    // 3. 资金费率 = 溢价率 * 系数
    fundingRate := new(big.Int).Mul(premiumRate, big.NewInt(1)) // 1x
    
    return fundingRate, nil
}
```

### 3. AMM 流动性池

```go
// AMM 池子
type AMMPool struct {
    ID          string   `json:"id"`
    TokenA      string   `json:"token_a"`
    TokenB      string   `json:"token_b"`
    ReserveA    *big.Int `json:"reserve_a"`
    ReserveB    *big.Int `json:"reserve_b"`
    TotalShares *big.Int `json:"total_shares"`
    FeeRate     int      `json:"fee_rate"` // 基点，如 30 = 0.3%
}

// 添加流动性
func (p *AMMPool) AddLiquidity(
    ctx context.Context,
    userID string,
    amountA *big.Int,
    amountB *big.Int,
) (*big.Int, error) {
    // 1. 计算应得份额
    var shares *big.Int
    if p.TotalShares.Cmp(big.NewInt(0)) == 0 {
        // 首次添加流动性
        shares = new(big.Int).Sqrt(
            new(big.Int).Mul(amountA, amountB),
        )
    } else {
        // 按比例计算份额
        sharesA := new(big.Int).Div(
            new(big.Int).Mul(amountA, p.TotalShares),
            p.ReserveA,
        )
        sharesB := new(big.Int).Div(
            new(big.Int).Mul(amountB, p.TotalShares),
            p.ReserveB,
        )
        shares = sharesA
        if sharesB.Cmp(sharesA) < 0 {
            shares = sharesB
        }
    }

    // 2. 转入代币
    if err := p.transferIn(ctx, userID, p.TokenA, amountA); err != nil {
        return nil, err
    }
    if err := p.transferIn(ctx, userID, p.TokenB, amountB); err != nil {
        return nil, err
    }

    // 3. 更新储备量
    p.ReserveA.Add(p.ReserveA, amountA)
    p.ReserveB.Add(p.ReserveB, amountB)
    p.TotalShares.Add(p.TotalShares, shares)

    // 4. 铸造 LP Token
    if err := p.mintLPToken(ctx, userID, shares); err != nil {
        return nil, err
    }

    return shares, nil
}

// 兑换（Constant Product: x * y = k）
func (p *AMMPool) Swap(
    ctx context.Context,
    userID string,
    tokenIn string,
    amountIn *big.Int,
) (*big.Int, error) {
    // 1. 确定输入输出代币
    var reserveIn, reserveOut *big.Int
    var tokenOut string
    if tokenIn == p.TokenA {
        reserveIn = p.ReserveA
        reserveOut = p.ReserveB
        tokenOut = p.TokenB
    } else {
        reserveIn = p.ReserveB
        reserveOut = p.ReserveA
        tokenOut = p.TokenA
    }

    // 2. 扣除手续费
    amountInWithFee := new(big.Int).Mul(
        amountIn,
        big.NewInt(int64(10000-p.FeeRate)),
    )
    amountInWithFee.Div(amountInWithFee, big.NewInt(10000))

    // 3. 计算输出数量（x * y = k）
    numerator := new(big.Int).Mul(amountInWithFee, reserveOut)
    denominator := new(big.Int).Add(reserveIn, amountInWithFee)
    amountOut := new(big.Int).Div(numerator, denominator)

    // 4. 执行兑换
    if err := p.transferIn(ctx, userID, tokenIn, amountIn); err != nil {
        return nil, err
    }
    if err := p.transferOut(ctx, userID, tokenOut, amountOut); err != nil {
        return nil, err
    }

    // 5. 更新储备量
    if tokenIn == p.TokenA {
        p.ReserveA.Add(p.ReserveA, amountIn)
        p.ReserveB.Sub(p.ReserveB, amountOut)
    } else {
        p.ReserveB.Add(p.ReserveB, amountIn)
        p.ReserveA.Sub(p.ReserveA, amountOut)
    }

    return amountOut, nil
}
```

### 4. 跨链桥接

```go
// 跨链桥
type CrossChainBridge struct {
    validators map[string]*Validator
    locks      map[string]*AssetLock
    storage    storage.Storage
}

// 资产锁定
type AssetLock struct {
    ID            string    `json:"id"`
    SourceChain   string    `json:"source_chain"`   // "aptos"
    TargetChain   string    `json:"target_chain"`   // "ethereum"
    Token         string    `json:"token"`
    Amount        *big.Int  `json:"amount"`
    Sender        string    `json:"sender"`
    Recipient     string    `json:"recipient"`
    Status        string    `json:"status"`         // locked, unlocked, failed
    TxHash        string    `json:"tx_hash"`
    Confirmations int       `json:"confirmations"`
    CreatedAt     time.Time `json:"created_at"`
}

// 锁定资产（源链）
func (b *CrossChainBridge) LockAsset(
    ctx context.Context,
    sourceChain string,
    targetChain string,
    token string,
    amount *big.Int,
    sender string,
    recipient string,
) (*AssetLock, error) {
    // 1. 验证链和代币
    if !b.isSupportedChain(sourceChain) || !b.isSupportedChain(targetChain) {
        return nil, errors.New("unsupported chain")
    }

    // 2. 转入资产到锁定合约
    txHash, err := b.transferToLockContract(ctx, sourceChain, token, amount, sender)
    if err != nil {
        return nil, err
    }

    // 3. 创建锁定记录
    lock := &AssetLock{
        ID:          uuid.New().String(),
        SourceChain: sourceChain,
        TargetChain: targetChain,
        Token:       token,
        Amount:      amount,
        Sender:      sender,
        Recipient:   recipient,
        Status:      "locked",
        TxHash:      txHash,
        CreatedAt:   time.Now(),
    }

    // 4. 保存记录
    if err := b.storage.SaveAssetLock(ctx, lock); err != nil {
        return nil, err
    }

    // 5. 通知验证器
    b.notifyValidators(ctx, lock)

    return lock, nil
}

// 解锁资产（目标链）
func (b *CrossChainBridge) UnlockAsset(
    ctx context.Context,
    lockID string,
) error {
    // 1. 获取锁定记录
    lock, err := b.storage.GetAssetLock(ctx, lockID)
    if err != nil {
        return err
    }

    // 2. 验证签名（多签）
    if !b.verifyValidatorSignatures(ctx, lock) {
        return errors.New("insufficient validator signatures")
    }

    // 3. 在目标链铸造/解锁资产
    txHash, err := b.mintOrUnlock(ctx, lock.TargetChain, lock.Token, lock.Amount, lock.Recipient)
    if err != nil {
        return err
    }

    // 4. 更新状态
    lock.Status = "unlocked"
    lock.TxHash = txHash
    return b.storage.UpdateAssetLock(ctx, lock)
}
```

## API 端点

```
# 现货交易
POST   /v2/dex/spot/orders              # 下单
GET    /v2/dex/spot/orders/:id          # 获取订单
DELETE /v2/dex/spot/orders/:id          # 取消订单
GET    /v2/dex/spot/orderbook/:pair     # 获取订单簿
GET    /v2/dex/spot/trades/:pair        # 获取成交记录

# 永续合约
POST   /v2/dex/perp/positions           # 开仓
DELETE /v2/dex/perp/positions/:id       # 平仓
GET    /v2/dex/perp/positions           # 获取仓位
GET    /v2/dex/perp/funding-rate/:symbol # 获取资金费率

# AMM 池子
POST   /v2/dex/amm/pools                # 创建池子
POST   /v2/dex/amm/pools/:id/liquidity  # 添加流动性
DELETE /v2/dex/amm/pools/:id/liquidity  # 移除流动性
POST   /v2/dex/amm/pools/:id/swap       # 兑换
GET    /v2/dex/amm/pools/:id            # 获取池子信息

# 跨链桥
POST   /v2/dex/bridge/lock              # 锁定资产
POST   /v2/dex/bridge/unlock            # 解锁资产
GET    /v2/dex/bridge/locks/:id         # 获取锁定记录
```

## 开发要点

1. **订单簿撮合**
   - 价格优先、时间优先
   - 高性能内存数据结构
   - 实时价格发现

2. **AMM 算法**
   - Constant Product (x*y=k)
   - Stable Swap (稳定币优化)
   - Concentrated Liquidity (Uniswap V3)

3. **风险管理**
   - 实时保证金监控
   - 自动强平机制
   - 仓位限额控制

4. **跨链安全**
   - 多签验证器
   - 时间锁机制
   - 异常检测和暂停

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-01-24
**版本**: v1.0.0
**参考项目**: Vertex Protocol
