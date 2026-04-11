# DEX 撮合引擎模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Vertex Protocol**: `../../../../references/vertex/vertex-contracts/`
  - 核心文件: `contracts/MatchingEngine.sol` - 撮合引擎合约
  - 核心文件: `contracts/OrderMatcher.sol` - 订单匹配器
  - 用途: 订单撮合、交易执行、结算

## 模块职责

撮合引擎模块负责：
1. 订单撮合匹配
2. 交易执行
3. 资金结算
4. 手续费计算
5. 成交记录管理
6. 实时行情推送

## 目录结构

```
matching/
├── engine.go        # 撮合引擎
├── matcher.go       # 订单匹配器
├── executor.go      # 交易执行器
├── settlement.go    # 结算系统
└── handler.go       # HTTP 处理器
```

## 核心数据结构

### 交易记录模型

```go
// Trade 交易记录
type Trade struct {
    ID              string    `json:"id" gorm:"primaryKey"`
    TradingPairID   string    `json:"trading_pair_id" gorm:"not null;index"`

    // 买卖双方
    BuyOrderID      string    `json:"buy_order_id" gorm:"not null;index"`
    SellOrderID     string    `json:"sell_order_id" gorm:"not null;index"`
    BuyerID         string    `json:"buyer_id" gorm:"not null;index"`
    SellerID        string    `json:"seller_id" gorm:"not null;index"`

    // 交易信息
    Price           float64   `json:"price"`
    Quantity        float64   `json:"quantity"`
    Amount          float64   `json:"amount"` // Price * Quantity

    // 手续费
    BuyerFee        float64   `json:"buyer_fee"`
    SellerFee       float64   `json:"seller_fee"`

    // 角色
    BuyerRole       string    `json:"buyer_role"` // maker, taker
    SellerRole      string    `json:"seller_role"` // maker, taker

    // 时间
    Timestamp       time.Time `json:"timestamp" gorm:"index"`

    CreatedAt       time.Time `json:"created_at"`
}

// TradeRole 交易角色
type TradeRole string
const (
    RoleMaker TradeRole = "maker" // 挂单方
    RoleTaker TradeRole = "taker" // 吃单方
)
```

### 撮合结果

```go
// MatchResult 撮合结果
type MatchResult struct {
    Trades          []*Trade  `json:"trades"`
    UpdatedOrders   []*Order  `json:"updated_orders"`
    FilledOrders    []*Order  `json:"filled_orders"`
    TotalVolume     float64   `json:"total_volume"`
    TotalAmount     float64   `json:"total_amount"`
}
```

## 核心服务

### 1. 撮合引擎

```go
// MatchingEngine 撮合引擎
type MatchingEngine struct {
    orderBookManager *OrderBookManager
    matcher          *OrderMatcher
    executor         *TradeExecutor
    settlement       *SettlementService

    // 撮合队列
    matchQueue chan *Order

    // 停止信号
    stopCh chan struct{}
}

// Start 启动撮合引擎
func (e *MatchingEngine) Start() {
    go e.run()
}

// Stop 停止撮合引擎
func (e *MatchingEngine) Stop() {
    close(e.stopCh)
}

// SubmitOrder 提交订单到撮合引擎
func (e *MatchingEngine) SubmitOrder(order *Order) {
    e.matchQueue <- order
}

// run 运行撮合循环
func (e *MatchingEngine) run() {
    for {
        select {
        case order := <-e.matchQueue:
            // 执行撮合
            e.matchOrder(order)

        case <-e.stopCh:
            return
        }
    }
}

// matchOrder 撮合订单
func (e *MatchingEngine) matchOrder(order *Order) {
    // 1. 获取订单簿
    book := e.orderBookManager.GetOrderBook(order.TradingPairID)

    // 2. 执行撮合
    result, err := e.matcher.Match(book, order)
    if err != nil {
        log.Error("match order failed", "error", err)
        return
    }

    // 3. 执行交易
    if err := e.executor.Execute(result); err != nil {
        log.Error("execute trades failed", "error", err)
        return
    }

    // 4. 结算资金
    if err := e.settlement.Settle(result); err != nil {
        log.Error("settle trades failed", "error", err)
        return
    }

    // 5. 推送行情
    e.publishTrades(result.Trades)
}
```

### 2. 订单匹配器

```go
// OrderMatcher 订单匹配器
type OrderMatcher struct {
    feeCalculator *FeeCalculator
}

// Match 匹配订单
func (m *OrderMatcher) Match(
    book *OrderBook,
    order *Order,
) (*MatchResult, error) {
    result := &MatchResult{
        Trades:        make([]*Trade, 0),
        UpdatedOrders: make([]*Order, 0),
        FilledOrders:  make([]*Order, 0),
    }

    // 根据订单方向选择对手盘
    var levels map[float64]*PriceLevel
    if order.Side == OrderSideBuy {
        levels = book.SellLevels // 买单匹配卖单
    } else {
        levels = book.BuyLevels  // 卖单匹配买单
    }

    // 获取可匹配的价格档位
    matchablePrices := m.getMatchablePrices(levels, order)

    // 遍历价格档位进行匹配
    for _, price := range matchablePrices {
        level := levels[price]

        // 遍历该价格档位的订单
        for _, makerOrder := range level.Orders {
            if order.RemainingQuantity <= 0 {
                break
            }

            // 计算成交数量
            tradeQuantity := math.Min(
                order.RemainingQuantity,
                makerOrder.RemainingQuantity,
            )

            // 创建交易记录
            trade := m.createTrade(order, makerOrder, price, tradeQuantity)
            result.Trades = append(result.Trades, trade)

            // 更新订单状态
            order.FilledQuantity += tradeQuantity
            order.RemainingQuantity -= tradeQuantity
            makerOrder.FilledQuantity += tradeQuantity
            makerOrder.RemainingQuantity -= tradeQuantity

            // 更新订单状态
            if makerOrder.RemainingQuantity == 0 {
                makerOrder.Status = OrderStatusFilled
                result.FilledOrders = append(result.FilledOrders, makerOrder)
            } else {
                makerOrder.Status = OrderStatusPartial
                result.UpdatedOrders = append(result.UpdatedOrders, makerOrder)
            }

            // 累计成交量和金额
            result.TotalVolume += tradeQuantity
            result.TotalAmount += price * tradeQuantity
        }

        if order.RemainingQuantity <= 0 {
            break
        }
    }

    // 更新吃单方订单状态
    if order.RemainingQuantity == 0 {
        order.Status = OrderStatusFilled
        result.FilledOrders = append(result.FilledOrders, order)
    } else if order.FilledQuantity > 0 {
        order.Status = OrderStatusPartial
        result.UpdatedOrders = append(result.UpdatedOrders, order)
    }

    return result, nil
}

// getMatchablePrices 获取可匹配的价格档位
func (m *OrderMatcher) getMatchablePrices(
    levels map[float64]*PriceLevel,
    order *Order,
) []float64 {
    prices := make([]float64, 0)

    for price := range levels {
        // 买单：只匹配价格 <= 限价的卖单
        if order.Side == OrderSideBuy && price <= order.Price {
            prices = append(prices, price)
        }
        // 卖单：只匹配价格 >= 限价的买单
        if order.Side == OrderSideSell && price >= order.Price {
            prices = append(prices, price)
        }
    }

    // 排序：买单从低到高，卖单从高到低
    if order.Side == OrderSideBuy {
        sort.Float64s(prices) // 升序
    } else {
        sort.Slice(prices, func(i, j int) bool {
            return prices[i] > prices[j] // 降序
        })
    }

    return prices
}

// createTrade 创建交易记录
func (m *OrderMatcher) createTrade(
    takerOrder *Order,
    makerOrder *Order,
    price float64,
    quantity float64,
) *Trade {
    trade := &Trade{
        ID:            uuid.New().String(),
        TradingPairID: takerOrder.TradingPairID,
        Price:         price,
        Quantity:      quantity,
        Amount:        price * quantity,
        Timestamp:     time.Now(),
        CreatedAt:     time.Now(),
    }

    // 确定买卖双方
    if takerOrder.Side == OrderSideBuy {
        trade.BuyOrderID = takerOrder.ID
        trade.SellOrderID = makerOrder.ID
        trade.BuyerID = takerOrder.UserID
        trade.SellerID = makerOrder.UserID
        trade.BuyerRole = string(RoleTaker)
        trade.SellerRole = string(RoleMaker)
    } else {
        trade.BuyOrderID = makerOrder.ID
        trade.SellOrderID = takerOrder.ID
        trade.BuyerID = makerOrder.UserID
        trade.SellerID = takerOrder.UserID
        trade.BuyerRole = string(RoleMaker)
        trade.SellerRole = string(RoleTaker)
    }

    // 计算手续费
    trade.BuyerFee = m.feeCalculator.Calculate(
        trade.Amount,
        trade.BuyerRole,
    )
    trade.SellerFee = m.feeCalculator.Calculate(
        trade.Amount,
        trade.SellerRole,
    )

    return trade
}
```

### 3. 交易执行器

```go
// TradeExecutor 交易执行器
type TradeExecutor struct {
    repo TradeRepository
}

// Execute 执行交易
func (e *TradeExecutor) Execute(result *MatchResult) error {
    // 1. 保存交易记录
    for _, trade := range result.Trades {
        if err := e.repo.CreateTrade(ctx, trade); err != nil {
            return err
        }
    }

    // 2. 更新订单状态
    for _, order := range result.UpdatedOrders {
        if err := e.repo.UpdateOrder(ctx, order); err != nil {
            return err
        }
    }

    // 3. 标记已完成订单
    for _, order := range result.FilledOrders {
        if err := e.repo.UpdateOrder(ctx, order); err != nil {
            return err
        }
    }

    return nil
}
```

### 4. 结算系统

```go
// SettlementService 结算服务
type SettlementService struct {
    walletService *WalletService
    feeCollector  *FeeCollector
}

// Settle 结算交易
func (s *SettlementService) Settle(result *MatchResult) error {
    for _, trade := range result.Trades {
        // 1. 买方支付报价币，获得基础币
        if err := s.settleBuyer(trade); err != nil {
            return err
        }

        // 2. 卖方支付基础币，获得报价币
        if err := s.settleSeller(trade); err != nil {
            return err
        }

        // 3. 收取手续费
        if err := s.collectFees(trade); err != nil {
            return err
        }
    }

    return nil
}

// settleBuyer 结算买方
func (s *SettlementService) settleBuyer(trade *Trade) error {
    pair, _ := s.getPair(trade.TradingPairID)

    // 1. 解冻报价币
    unfreezeAmount := trade.Amount + trade.BuyerFee
    if err := s.walletService.Unfreeze(
        ctx,
        trade.BuyerID,
        pair.QuoteTokenID,
        unfreezeAmount,
    ); err != nil {
        return err
    }

    // 2. 扣除报价币（包含手续费）
    if err := s.walletService.Deduct(
        ctx,
        trade.BuyerID,
        pair.QuoteTokenID,
        unfreezeAmount,
        "trade_buy",
    ); err != nil {
        return err
    }

    // 3. 增加基础币
    if err := s.walletService.Add(
        ctx,
        trade.BuyerID,
        pair.BaseTokenID,
        trade.Quantity,
        "trade_buy",
    ); err != nil {
        return err
    }

    return nil
}

// settleSeller 结算卖方
func (s *SettlementService) settleSeller(trade *Trade) error {
    pair, _ := s.getPair(trade.TradingPairID)

    // 1. 解冻基础币
    if err := s.walletService.Unfreeze(
        ctx,
        trade.SellerID,
        pair.BaseTokenID,
        trade.Quantity,
    ); err != nil {
        return err
    }

    // 2. 扣除基础币
    if err := s.walletService.Deduct(
        ctx,
        trade.SellerID,
        pair.BaseTokenID,
        trade.Quantity,
        "trade_sell",
    ); err != nil {
        return err
    }

    // 3. 增加报价币（扣除手续费）
    receiveAmount := trade.Amount - trade.SellerFee
    if err := s.walletService.Add(
        ctx,
        trade.SellerID,
        pair.QuoteTokenID,
        receiveAmount,
        "trade_sell",
    ); err != nil {
        return err
    }

    return nil
}

// collectFees 收取手续费
func (s *SettlementService) collectFees(trade *Trade) error {
    pair, _ := s.getPair(trade.TradingPairID)

    // 1. 收取买方手续费（报价币）
    if err := s.feeCollector.Collect(
        ctx,
        pair.QuoteTokenID,
        trade.BuyerFee,
        "trade_fee",
    ); err != nil {
        return err
    }

    // 2. 收取卖方手续费（报价币）
    if err := s.feeCollector.Collect(
        ctx,
        pair.QuoteTokenID,
        trade.SellerFee,
        "trade_fee",
    ); err != nil {
        return err
    }

    return nil
}
```

### 5. 手续费计算

```go
// FeeCalculator 手续费计算器
type FeeCalculator struct {
    makerFeeRate float64 // Maker 费率
    takerFeeRate float64 // Taker 费率
}

// Calculate 计算手续费
func (c *FeeCalculator) Calculate(
    amount float64,
    role TradeRole,
) float64 {
    if role == RoleMaker {
        return amount * c.makerFeeRate
    }
    return amount * c.takerFeeRate
}

// GetFeeRate 获取费率
func (c *FeeCalculator) GetFeeRate(role TradeRole) float64 {
    if role == RoleMaker {
        return c.makerFeeRate
    }
    return c.takerFeeRate
}
```

### 6. 行情推送

```go
// MarketDataPublisher 行情推送器
type MarketDataPublisher struct {
    wsHub *websocket.Hub
}

// PublishTrades 推送成交记录
func (p *MarketDataPublisher) PublishTrades(trades []*Trade) {
    for _, trade := range trades {
        message := map[string]interface{}{
            "type":           "trade",
            "trading_pair_id": trade.TradingPairID,
            "price":          trade.Price,
            "quantity":       trade.Quantity,
            "timestamp":      trade.Timestamp.Unix(),
        }

        p.wsHub.Broadcast(trade.TradingPairID, message)
    }
}

// PublishOrderBook 推送订单簿更新
func (p *MarketDataPublisher) PublishOrderBook(
    tradingPairID string,
    book *OrderBook,
) {
    message := map[string]interface{}{
        "type":           "orderbook",
        "trading_pair_id": tradingPairID,
        "bids":           p.formatLevels(book.BuyLevels),
        "asks":           p.formatLevels(book.SellLevels),
        "timestamp":      time.Now().Unix(),
    }

    p.wsHub.Broadcast(tradingPairID, message)
}

// formatLevels 格式化价格档位
func (p *MarketDataPublisher) formatLevels(
    levels map[float64]*PriceLevel,
) [][]float64 {
    result := make([][]float64, 0)
    for price, level := range levels {
        result = append(result, []float64{price, level.Quantity})
    }
    return result
}
```

### 7. 交易查询

```go
// GetTrades 获取交易记录
func (s *MatchingService) GetTrades(
    ctx context.Context,
    tradingPairID string,
    limit int,
) ([]*Trade, error) {
    return s.repo.GetTrades(ctx, tradingPairID, limit)
}

// GetUserTrades 获取用户交易记录
func (s *MatchingService) GetUserTrades(
    ctx context.Context,
    userID string,
    filter *TradeFilter,
) ([]*Trade, int64, error) {
    return s.repo.GetUserTrades(ctx, userID, filter)
}

// TradeFilter 交易过滤器
type TradeFilter struct {
    TradingPairID string
    StartTime     *time.Time
    EndTime       *time.Time
    Page          int
    PageSize      int
}

// GetTradeStats 获取交易统计
func (s *MatchingService) GetTradeStats(
    ctx context.Context,
    tradingPairID string,
    period string,
) (*TradeStats, error) {
    return s.repo.GetTradeStats(ctx, tradingPairID, period)
}

// TradeStats 交易统计
type TradeStats struct {
    TradingPairID string  `json:"trading_pair_id"`
    Period        string  `json:"period"` // 1h, 24h, 7d, 30d
    Volume        float64 `json:"volume"`
    Amount        float64 `json:"amount"`
    TradeCount    int64   `json:"trade_count"`
    HighPrice     float64 `json:"high_price"`
    LowPrice      float64 `json:"low_price"`
    OpenPrice     float64 `json:"open_price"`
    ClosePrice    float64 `json:"close_price"`
}
```

## API 端点

```go
// 撮合引擎 API
// GET  /api/v1/dex/trades/:tradingPairId        - 获取交易记录
// GET  /api/v1/dex/trades/user/:userId          - 获取用户交易记录
// GET  /api/v1/dex/stats/:tradingPairId         - 获取交易统计
// WS   /api/v1/dex/ws/:tradingPairId            - WebSocket 实时行情
```

## 开发要点

1. **撮合算法**
   - 价格-时间优先原则
   - 高效的订单匹配
   - 部分成交处理
   - 市价单特殊处理

2. **并发控制**
   - 撮合引擎单线程
   - 订单队列缓冲
   - 避免竞态条件
   - 事务一致性

3. **性能优化**
   - 内存订单簿
   - 批量数据库操作
   - 异步结算
   - 缓存热点数据

4. **资金安全**
   - 原子性结算
   - 冻结-扣除-增加流程
   - 异常回滚
   - 对账机制

5. **实时推送**
   - WebSocket 连接管理
   - 订阅/取消订阅
   - 心跳检测
   - 断线重连
