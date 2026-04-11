# DEX 订单簿模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **Vertex Protocol**: `../../../../references/vertex/vertex-contracts/`
  - 核心文件: `contracts/Orderbook.sol` - 订单簿合约
  - 核心文件: `contracts/PriceLevel.sol` - 价格档位
  - 用途: 订单管理、价格档位、订单匹配

## 模块职责

订单簿模块负责：
1. 订单创建和管理
2. 价格档位维护
3. 订单簿状态管理
4. 订单查询和过滤
5. 订单取消和修改
6. 深度数据计算

## 目录结构

```
orderbook/
├── service.go       # 订单簿服务
├── model.go         # 订单模型
├── repository.go    # 订单仓储
├── pricelevel.go    # 价格档位
└── handler.go       # HTTP 处理器
```

## 核心数据结构

### 订单模型

```go
// Order 订单模型
type Order struct {
    ID              string    `json:"id" gorm:"primaryKey"`
    UserID          string    `json:"user_id" gorm:"not null;index"`
    TradingPairID   string    `json:"trading_pair_id" gorm:"not null;index"`

    // 订单类型
    Type            OrderType `json:"type"` // limit, market, stop_loss, stop_limit
    Side            OrderSide `json:"side"` // buy, sell

    // 价格和数量
    Price           float64   `json:"price"`           // 限价单价格
    Quantity        float64   `json:"quantity"`        // 订单数量
    FilledQuantity  float64   `json:"filled_quantity"` // 已成交数量
    RemainingQuantity float64 `json:"remaining_quantity"` // 剩余数量

    // 止损单参数
    StopPrice       float64   `json:"stop_price"`      // 触发价格

    // 状态
    Status          OrderStatus `json:"status"` // pending, partial, filled, cancelled

    // 时间优先级
    Timestamp       time.Time `json:"timestamp" gorm:"index"`

    // 费用
    MakerFee        float64   `json:"maker_fee"`
    TakerFee        float64   `json:"taker_fee"`

    // 元数据
    ClientOrderID   string    `json:"client_order_id"`
    Source          string    `json:"source"` // web, api, mobile

    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
    CancelledAt     *time.Time `json:"cancelled_at"`
}

// OrderType 订单类型
type OrderType string
const (
    OrderTypeLimit      OrderType = "limit"       // 限价单
    OrderTypeMarket     OrderType = "market"      // 市价单
    OrderTypeStopLoss   OrderType = "stop_loss"   // 止损单
    OrderTypeStopLimit  OrderType = "stop_limit"  // 止损限价单
)

// OrderSide 订单方向
type OrderSide string
const (
    OrderSideBuy  OrderSide = "buy"   // 买入
    OrderSideSell OrderSide = "sell"  // 卖出
)

// OrderStatus 订单状态
type OrderStatus string
const (
    OrderStatusPending   OrderStatus = "pending"   // 待成交
    OrderStatusPartial   OrderStatus = "partial"   // 部分成交
    OrderStatusFilled    OrderStatus = "filled"    // 完全成交
    OrderStatusCancelled OrderStatus = "cancelled" // 已取消
)
```

### 价格档位模型

```go
// PriceLevel 价格档位
type PriceLevel struct {
    Price    float64   `json:"price"`
    Quantity float64   `json:"quantity"`
    Orders   []*Order  `json:"orders"`
}

// OrderBook 订单簿
type OrderBook struct {
    TradingPairID string                  `json:"trading_pair_id"`
    BuyLevels     map[float64]*PriceLevel `json:"buy_levels"`  // 买单价格档位
    SellLevels    map[float64]*PriceLevel `json:"sell_levels"` // 卖单价格档位
    LastUpdate    time.Time               `json:"last_update"`

    mu sync.RWMutex // 并发控制
}

// Depth 市场深度
type Depth struct {
    TradingPairID string        `json:"trading_pair_id"`
    Bids          []DepthLevel  `json:"bids"` // 买单深度
    Asks          []DepthLevel  `json:"asks"` // 卖单深度
    Timestamp     time.Time     `json:"timestamp"`
}

// DepthLevel 深度档位
type DepthLevel struct {
    Price    float64 `json:"price"`
    Quantity float64 `json:"quantity"`
    Total    float64 `json:"total"` // 累计数量
}
```

## 核心服务

### 1. 创建订单

```go
// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
    TradingPairID string    `json:"trading_pair_id" validate:"required"`
    Type          OrderType `json:"type" validate:"required,oneof=limit market stop_loss stop_limit"`
    Side          OrderSide `json:"side" validate:"required,oneof=buy sell"`
    Price         float64   `json:"price" validate:"required_if=Type limit,min=0"`
    Quantity      float64   `json:"quantity" validate:"required,min=0.00000001"`
    StopPrice     float64   `json:"stop_price" validate:"required_if=Type stop_loss stop_limit"`
    ClientOrderID string    `json:"client_order_id"`
}

// CreateOrder 创建订单
func (s *OrderBookService) CreateOrder(
    ctx context.Context,
    userID string,
    req *CreateOrderRequest,
) (*Order, error) {
    // 1. 验证交易对
    pair, err := s.pairRepo.GetByID(ctx, req.TradingPairID)
    if err != nil {
        return nil, err
    }

    // 2. 验证价格精度
    if err := s.validatePricePrecision(req.Price, pair.PricePrecision); err != nil {
        return nil, err
    }

    // 3. 验证数量精度
    if err := s.validateQuantityPrecision(req.Quantity, pair.QuantityPrecision); err != nil {
        return nil, err
    }

    // 4. 检查用户余额
    if err := s.checkBalance(ctx, userID, req); err != nil {
        return nil, err
    }

    // 5. 冻结资金
    if err := s.freezeFunds(ctx, userID, req); err != nil {
        return nil, err
    }

    // 6. 创建订单记录
    order := &Order{
        ID:                uuid.New().String(),
        UserID:            userID,
        TradingPairID:     req.TradingPairID,
        Type:              req.Type,
        Side:              req.Side,
        Price:             req.Price,
        Quantity:          req.Quantity,
        FilledQuantity:    0,
        RemainingQuantity: req.Quantity,
        StopPrice:         req.StopPrice,
        Status:            OrderStatusPending,
        Timestamp:         time.Now(),
        MakerFee:          pair.MakerFee,
        TakerFee:          pair.TakerFee,
        ClientOrderID:     req.ClientOrderID,
        Source:            "api",
        CreatedAt:         time.Now(),
    }

    // 7. 保存到数据库
    if err := s.repo.Create(ctx, order); err != nil {
        // 回滚资金冻结
        s.unfreezeFunds(ctx, userID, req)
        return nil, err
    }

    // 8. 添加到订单簿
    if err := s.addToOrderBook(ctx, order); err != nil {
        return nil, err
    }

    // 9. 发送到撮合引擎
    s.matchingEngine.SubmitOrder(order)

    return order, nil
}
```

### 2. 取消订单

```go
// CancelOrder 取消订单
func (s *OrderBookService) CancelOrder(
    ctx context.Context,
    userID string,
    orderID string,
) error {
    // 1. 获取订单
    order, err := s.repo.GetByID(ctx, orderID)
    if err != nil {
        return err
    }

    // 2. 验证订单所有权
    if order.UserID != userID {
        return errors.New("unauthorized")
    }

    // 3. 验证订单状态
    if order.Status == OrderStatusFilled || order.Status == OrderStatusCancelled {
        return errors.New("order cannot be cancelled")
    }

    // 4. 从订单簿移除
    if err := s.removeFromOrderBook(ctx, order); err != nil {
        return err
    }

    // 5. 更新订单状态
    now := time.Now()
    order.Status = OrderStatusCancelled
    order.CancelledAt = &now
    order.UpdatedAt = now

    if err := s.repo.Update(ctx, order); err != nil {
        return err
    }

    // 6. 解冻资金
    if err := s.unfreezeFunds(ctx, userID, order); err != nil {
        return err
    }

    return nil
}
```

### 3. 订单簿管理

```go
// OrderBookManager 订单簿管理器
type OrderBookManager struct {
    books map[string]*OrderBook // tradingPairID -> OrderBook
    mu    sync.RWMutex
}

// GetOrderBook 获取订单簿
func (m *OrderBookManager) GetOrderBook(tradingPairID string) *OrderBook {
    m.mu.RLock()
    defer m.mu.RUnlock()

    book, exists := m.books[tradingPairID]
    if !exists {
        book = &OrderBook{
            TradingPairID: tradingPairID,
            BuyLevels:     make(map[float64]*PriceLevel),
            SellLevels:    make(map[float64]*PriceLevel),
            LastUpdate:    time.Now(),
        }
        m.books[tradingPairID] = book
    }

    return book
}

// AddOrder 添加订单到订单簿
func (b *OrderBook) AddOrder(order *Order) {
    b.mu.Lock()
    defer b.mu.Unlock()

    var levels map[float64]*PriceLevel
    if order.Side == OrderSideBuy {
        levels = b.BuyLevels
    } else {
        levels = b.SellLevels
    }

    // 获取或创建价格档位
    level, exists := levels[order.Price]
    if !exists {
        level = &PriceLevel{
            Price:    order.Price,
            Quantity: 0,
            Orders:   make([]*Order, 0),
        }
        levels[order.Price] = level
    }

    // 添加订单（时间优先）
    level.Orders = append(level.Orders, order)
    level.Quantity += order.RemainingQuantity

    b.LastUpdate = time.Now()
}

// RemoveOrder 从订单簿移除订单
func (b *OrderBook) RemoveOrder(order *Order) {
    b.mu.Lock()
    defer b.mu.Unlock()

    var levels map[float64]*PriceLevel
    if order.Side == OrderSideBuy {
        levels = b.BuyLevels
    } else {
        levels = b.SellLevels
    }

    level, exists := levels[order.Price]
    if !exists {
        return
    }

    // 移除订单
    for i, o := range level.Orders {
        if o.ID == order.ID {
            level.Orders = append(level.Orders[:i], level.Orders[i+1:]...)
            level.Quantity -= order.RemainingQuantity
            break
        }
    }

    // 如果价格档位为空，删除档位
    if len(level.Orders) == 0 {
        delete(levels, order.Price)
    }

    b.LastUpdate = time.Now()
}
```

### 4. 市场深度计算

```go
// GetDepth 获取市场深度
func (s *OrderBookService) GetDepth(
    ctx context.Context,
    tradingPairID string,
    limit int,
) (*Depth, error) {
    book := s.manager.GetOrderBook(tradingPairID)

    book.mu.RLock()
    defer book.mu.RUnlock()

    depth := &Depth{
        TradingPairID: tradingPairID,
        Bids:          make([]DepthLevel, 0),
        Asks:          make([]DepthLevel, 0),
        Timestamp:     time.Now(),
    }

    // 计算买单深度（价格从高到低）
    buyPrices := s.getSortedPrices(book.BuyLevels, true)
    total := 0.0
    for i, price := range buyPrices {
        if i >= limit {
            break
        }
        level := book.BuyLevels[price]
        total += level.Quantity
        depth.Bids = append(depth.Bids, DepthLevel{
            Price:    price,
            Quantity: level.Quantity,
            Total:    total,
        })
    }

    // 计算卖单深度（价格从低到高）
    sellPrices := s.getSortedPrices(book.SellLevels, false)
    total = 0.0
    for i, price := range sellPrices {
        if i >= limit {
            break
        }
        level := book.SellLevels[price]
        total += level.Quantity
        depth.Asks = append(depth.Asks, DepthLevel{
            Price:    price,
            Quantity: level.Quantity,
            Total:    total,
        })
    }

    return depth, nil
}

// getSortedPrices 获取排序后的价格列表
func (s *OrderBookService) getSortedPrices(
    levels map[float64]*PriceLevel,
    descending bool,
) []float64 {
    prices := make([]float64, 0, len(levels))
    for price := range levels {
        prices = append(prices, price)
    }

    if descending {
        sort.Slice(prices, func(i, j int) bool {
            return prices[i] > prices[j]
        })
    } else {
        sort.Slice(prices, func(i, j int) bool {
            return prices[i] < prices[j]
        })
    }

    return prices
}
```

### 5. 订单查询

```go
// GetUserOrders 获取用户订单列表
func (s *OrderBookService) GetUserOrders(
    ctx context.Context,
    userID string,
    filter *OrderFilter,
) ([]*Order, int64, error) {
    return s.repo.GetByUserID(ctx, userID, filter)
}

// OrderFilter 订单过滤器
type OrderFilter struct {
    TradingPairID string
    Type          OrderType
    Side          OrderSide
    Status        OrderStatus
    StartTime     *time.Time
    EndTime       *time.Time
    Page          int
    PageSize      int
}

// GetOpenOrders 获取未成交订单
func (s *OrderBookService) GetOpenOrders(
    ctx context.Context,
    tradingPairID string,
) ([]*Order, error) {
    return s.repo.GetOpenOrders(ctx, tradingPairID)
}
```

### 6. 资金管理

```go
// checkBalance 检查用户余额
func (s *OrderBookService) checkBalance(
    ctx context.Context,
    userID string,
    req *CreateOrderRequest,
) error {
    pair, _ := s.pairRepo.GetByID(ctx, req.TradingPairID)

    var requiredAmount float64
    var tokenID string

    if req.Side == OrderSideBuy {
        // 买单需要报价币
        requiredAmount = req.Price * req.Quantity
        tokenID = pair.QuoteTokenID
    } else {
        // 卖单需要基础币
        requiredAmount = req.Quantity
        tokenID = pair.BaseTokenID
    }

    balance, err := s.walletService.GetBalance(ctx, userID, tokenID)
    if err != nil {
        return err
    }

    if balance < requiredAmount {
        return errors.New("insufficient balance")
    }

    return nil
}

// freezeFunds 冻结资金
func (s *OrderBookService) freezeFunds(
    ctx context.Context,
    userID string,
    req *CreateOrderRequest,
) error {
    pair, _ := s.pairRepo.GetByID(ctx, req.TradingPairID)

    var amount float64
    var tokenID string

    if req.Side == OrderSideBuy {
        amount = req.Price * req.Quantity
        tokenID = pair.QuoteTokenID
    } else {
        amount = req.Quantity
        tokenID = pair.BaseTokenID
    }

    return s.walletService.Freeze(ctx, userID, tokenID, amount, "order_placement")
}

// unfreezeFunds 解冻资金
func (s *OrderBookService) unfreezeFunds(
    ctx context.Context,
    userID string,
    order *Order,
) error {
    pair, _ := s.pairRepo.GetByID(ctx, order.TradingPairID)

    var amount float64
    var tokenID string

    if order.Side == OrderSideBuy {
        amount = order.Price * order.RemainingQuantity
        tokenID = pair.QuoteTokenID
    } else {
        amount = order.RemainingQuantity
        tokenID = pair.BaseTokenID
    }

    return s.walletService.Unfreeze(ctx, userID, tokenID, amount)
}
```

## API 端点

```go
// 订单簿 API
// POST   /api/v1/dex/orders                    - 创建订单
// GET    /api/v1/dex/orders                    - 获取用户订单列表
// GET    /api/v1/dex/orders/:id                - 获取订单详情
// DELETE /api/v1/dex/orders/:id                - 取消订单
// GET    /api/v1/dex/orders/open               - 获取未成交订单
// GET    /api/v1/dex/orderbook/:tradingPairId  - 获取订单簿
// GET    /api/v1/dex/depth/:tradingPairId      - 获取市场深度
```

## 开发要点

1. **价格-时间优先**
   - 价格优先：买单价格高优先，卖单价格低优先
   - 时间优先：同价格订单按时间排序
   - 使用时间戳确保顺序

2. **并发控制**
   - 订单簿使用读写锁
   - 价格档位独立锁
   - 避免死锁

3. **资金安全**
   - 下单前冻结资金
   - 取消订单解冻资金
   - 成交后结算资金
   - 防止超卖

4. **性能优化**
   - 内存订单簿
   - 价格档位索引
   - 批量查询
   - 缓存深度数据

5. **数据一致性**
   - 订单簿与数据库同步
   - 事务保证原子性
   - 异常回滚机制
   - 定期对账
