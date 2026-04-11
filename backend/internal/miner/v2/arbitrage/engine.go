/// ArbitrageEngine - AI TOKEN 套利引擎
/// 核心功能:
/// 1. 多源价格监控 (DEX/CEX/预言机)
/// 2. 套利机会检测
/// 3. 自动执行套利交易
/// 4. 风险管理
/// 5. 收益统计
package arbitrage

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

// ==================== 常量定义 ====================

const (
	// 价格精度
	PricePrecision = 1e8

	// 最小套利阈值 (1% = 100基点)
	MinArbitrageThreshold = 100

	// 最大单笔交易金额 (AIZC)
	MaxTradeAmount = 1_000_000_000_000 // 10,000 AIZC (8 decimals)

	// 最小单笔交易金额
	MinTradeAmount = 1_000_000 // 0.01 AIZC

	// 滑点容忍度 (0.5% = 50基点)
	MaxSlippageTolerance = 50

	// Gas费用上限 (Gwei)
	MaxGasPrice = 100

	// 价格更新间隔
	PriceUpdateInterval = 5 * time.Second

	// 套利检查间隔
	ArbitrageCheckInterval = 1 * time.Second

	// 交易冷却期
	TradeCooldown = 30 * time.Second

	// 最大并发交易数
	MaxConcurrentTrades = 5

	// 风险限制 - 单日最大亏损
	MaxDailyLoss = 1_000_000_000_000 // 10,000 AIZC

	// 风险限制 - 单笔最大亏损
	MaxSingleTradeLoss = 100_000_000_000 // 1,000 AIZC
)

// ==================== 类型定义 ====================

// PriceSource 价格来源
type PriceSource string

const (
	SourceAMM       PriceSource = "amm"       // 内部AMM
	SourceOrderBook PriceSource = "orderbook" // 内部订单簿
	SourceBinance   PriceSource = "binance"   // Binance
	SourceCoinbase  PriceSource = "coinbase"  // Coinbase
	SourceOKX       PriceSource = "okx"       // OKX
	SourceOracle    PriceSource = "oracle"    // 链上预言机
)

// TradeDirection 交易方向
type TradeDirection int

const (
	DirectionBuy  TradeDirection = 1  // 买入
	DirectionSell TradeDirection = -1 // 卖出
)

// TradeStatus 交易状态
type TradeStatus string

const (
	TradeStatusPending   TradeStatus = "pending"
	TradeStatusExecuting TradeStatus = "executing"
	TradeStatusSuccess   TradeStatus = "success"
	TradeStatusFailed    TradeStatus = "failed"
	TradeStatusCancelled TradeStatus = "cancelled"
)

// TokenPair 代币对
type TokenPair struct {
	BaseToken  string // 基础代币 (AIZC)
	QuoteToken string // 计价代币 (USDC/USDT)
}

// PriceData 价格数据
type PriceData struct {
	Source       PriceSource
	Pair         TokenPair
	Price        decimal.Decimal // 当前价格
	Bid          decimal.Decimal // 买一价
	Ask          decimal.Decimal // 卖一价
	Volume24h    decimal.Decimal // 24小时成交量
	Liquidity    decimal.Decimal // 流动性深度
	LastUpdate   time.Time
	Latency      time.Duration // 获取延迟
	IsValid      bool
	ErrorMessage string
}

// ArbitrageOpportunity 套利机会
type ArbitrageOpportunity struct {
	ID                string
	Pair              TokenPair
	BuySource         PriceSource // 低价来源
	SellSource        PriceSource // 高价来源
	BuyPrice          decimal.Decimal
	SellPrice         decimal.Decimal
	Spread            decimal.Decimal // 价差
	SpreadPercent     decimal.Decimal // 价差百分比 (基点)
	ExpectedProfit    decimal.Decimal // 预期利润
	MaxTradeSize      decimal.Decimal // 最大可交易数量
	Confidence        decimal.Decimal // 置信度 (0-1)
	RiskScore         decimal.Decimal // 风险评分 (0-100, 越低越好)
	DetectedAt        time.Time
	ValidUntil        time.Time
	Status            string // active/executed/expired
}

// TradeExecution 交易执行
type TradeExecution struct {
	ID              string
	OpportunityID   string
	Pair            TokenPair
	Direction       TradeDirection
	Source          PriceSource
	Amount          decimal.Decimal
	EntryPrice      decimal.Decimal
	ExitPrice       decimal.Decimal
	GasCost         decimal.Decimal
	Slippage        decimal.Decimal
	ActualProfit    decimal.Decimal
	Status          TradeStatus
	TxHash          string
	CreatedAt       time.Time
	ExecutedAt      *time.Time
	CompletedAt     *time.Time
	ErrorMessage    string
}

// RiskConfig 风险配置
type RiskConfig struct {
	MaxPositionSize     decimal.Decimal // 最大仓位
	MaxDailyTrades      int             // 日最大交易数
	MaxConcurrentTrades int             // 最大并发交易数
	StopLossPercent     decimal.Decimal // 止损百分比
	TakeProfitPercent   decimal.Decimal // 止盈百分比
	MaxDrawdownPercent  decimal.Decimal // 最大回撤
	WhaleAlertThreshold decimal.Decimal // 巨鲸预警阈值
}

// Portfolio 投资组合
type Portfolio struct {
	TotalValue        decimal.Decimal
	AvailableBalance  decimal.Decimal
	LockedBalance     decimal.Decimal
	Positions         map[string]*Position
	DailyPnL          decimal.Decimal
	TotalPnL          decimal.Decimal
	DailyTradeCount   int
	LastTradeTime     time.Time
	MaxDrawdown       decimal.Decimal
	CurrentDrawdown   decimal.Decimal
}

// Position 持仓
type Position struct {
	Token      string
	Amount     decimal.Decimal
	AvgPrice   decimal.Decimal
	UnrealizedPnL decimal.Decimal
	RealizedPnL   decimal.Decimal
}

// ==================== 套利引擎 ====================

// ArbitrageEngine 套利引擎
type ArbitrageEngine struct {
	// 配置
	config *ArbitrageConfig

	// 数据源
	priceFeeds    map[PriceSource]PriceFeed
	priceCache    map[string]*PriceData
	priceCacheMux sync.RWMutex

	// 交易执行器
	executors map[PriceSource]TradeExecutor

	// 套利机会
	opportunities    map[string]*ArbitrageOpportunity
	opportunityMux   sync.RWMutex

	// 交易记录
	trades    map[string]*TradeExecution
	tradeMux  sync.RWMutex

	// 投资组合
	portfolio *Portfolio

	// 风险管理
	riskManager *RiskManager

	// 状态控制
	isRunning bool
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup

	// 事件通道
	opportunityChan chan *ArbitrageOpportunity
	tradeChan       chan *TradeExecution
	errorChan       chan error
}

// ArbitrageConfig 套利配置
type ArbitrageConfig struct {
	Enabled               bool
	MinSpreadThreshold    decimal.Decimal
	MaxTradeAmount        decimal.Decimal
	MinTradeAmount        decimal.Decimal
	SlippageTolerance     decimal.Decimal
	GasPriceLimit         decimal.Decimal
	UpdateInterval        time.Duration
	CheckInterval         time.Duration
	TradeCooldown         time.Duration
	MaxConcurrentTrades   int
	AutoExecute           bool
	SimulationMode        bool
	RiskConfig            RiskConfig
}

// PriceFeed 价格数据源接口
type PriceFeed interface {
	GetPrice(ctx context.Context, pair TokenPair) (*PriceData, error)
	GetName() PriceSource
	GetLatency() time.Duration
	IsHealthy() bool
}

// TradeExecutor 交易执行器接口
type TradeExecutor interface {
	ExecuteTrade(ctx context.Context, trade *TradeExecution) error
	GetBalance(ctx context.Context, token string) (decimal.Decimal, error)
	EstimateGas(ctx context.Context, trade *TradeExecution) (decimal.Decimal, error)
}

// RiskManager 风险管理器
type RiskManager struct {
	config    *RiskConfig
	portfolio *Portfolio
	mu        sync.RWMutex
}

// NewArbitrageEngine 创建套利引擎
func NewArbitrageEngine(config *ArbitrageConfig) *ArbitrageEngine {
	ctx, cancel := context.WithCancel(context.Background())

	engine := &ArbitrageEngine{
		config:          config,
		priceFeeds:      make(map[PriceSource]PriceFeed),
		priceCache:      make(map[string]*PriceData),
		executors:       make(map[PriceSource]TradeExecutor),
		opportunities:   make(map[string]*ArbitrageOpportunity),
		trades:          make(map[string]*TradeExecution),
		portfolio:       &Portfolio{Positions: make(map[string]*Position)},
		ctx:             ctx,
		cancel:          cancel,
		opportunityChan: make(chan *ArbitrageOpportunity, 100),
		tradeChan:       make(chan *TradeExecution, 100),
		errorChan:       make(chan error, 100),
	}

	engine.riskManager = NewRiskManager(&config.RiskConfig, engine.portfolio)

	return engine
}

// RegisterPriceFeed 注册价格数据源
func (e *ArbitrageEngine) RegisterPriceFeed(source PriceSource, feed PriceFeed) {
	e.priceFeeds[source] = feed
}

// RegisterExecutor 注册交易执行器
func (e *ArbitrageEngine) RegisterExecutor(source PriceSource, executor TradeExecutor) {
	e.executors[source] = executor
}

// Start 启动套利引擎
func (e *ArbitrageEngine) Start() error {
	if e.isRunning {
		return fmt.Errorf("arbitrage engine already running")
	}

	e.isRunning = true

	// 启动价格更新循环
	e.wg.Add(1)
	go e.priceUpdateLoop()

	// 启动套利检测循环
	e.wg.Add(1)
	go e.arbitrageDetectionLoop()

	// 启动交易执行循环 (如果启用了自动执行)
	if e.config.AutoExecute {
		e.wg.Add(1)
		go e.tradeExecutionLoop()
	}

	// 启动风险管理循环
	e.wg.Add(1)
	go e.riskManagementLoop()

	return nil
}

// Stop 停止套利引擎
func (e *ArbitrageEngine) Stop() {
	if !e.isRunning {
		return
	}

	e.cancel()
	e.wg.Wait()
	e.isRunning = false
}

// priceUpdateLoop 价格更新循环
func (e *ArbitrageEngine) priceUpdateLoop() {
	defer e.wg.Done()

	ticker := time.NewTicker(e.config.UpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ticker.C:
			e.updatePrices()
		}
	}
}

// updatePrices 更新所有价格
func (e *ArbitrageEngine) updatePrices() {
	pairs := []TokenPair{
		{BaseToken: "AIZC", QuoteToken: "USDC"},
		{BaseToken: "AIZC", QuoteToken: "USDT"},
		{BaseToken: "AIT", QuoteToken: "USDC"},
		{BaseToken: "AIT", QuoteToken: "AIZC"},
	}

	for _, source := range []PriceSource{SourceAMM, SourceOrderBook, SourceBinance, SourceOracle} {
		feed, ok := e.priceFeeds[source]
		if !ok {
			continue
		}

		for _, pair := range pairs {
			price, err := feed.GetPrice(e.ctx, pair)
			if err != nil {
				continue
			}

			key := fmt.Sprintf("%s_%s", source, pairKey(pair))
			e.priceCacheMux.Lock()
			e.priceCache[key] = price
			e.priceCacheMux.Unlock()
		}
	}
}

// arbitrageDetectionLoop 套利检测循环
func (e *ArbitrageEngine) arbitrageDetectionLoop() {
	defer e.wg.Done()

	ticker := time.NewTicker(e.config.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ticker.C:
			e.detectArbitrageOpportunities()
		}
	}
}

// detectArbitrageOpportunities 检测套利机会
func (e *ArbitrageEngine) detectArbitrageOpportunities() {
	pairs := []TokenPair{
		{BaseToken: "AIZC", QuoteToken: "USDC"},
		{BaseToken: "AIT", QuoteToken: "USDC"},
	}

	for _, pair := range pairs {
		// 获取所有来源的价格
		prices := e.getPricesForPair(pair)
		if len(prices) < 2 {
			continue
		}

		// 寻找最大价差
		for _, buyPrice := range prices {
			for _, sellPrice := range prices {
				if buyPrice.Source == sellPrice.Source {
					continue
				}

				opportunity := e.calculateArbitrageOpportunity(buyPrice, sellPrice)
				if opportunity != nil && opportunity.SpreadPercent.GreaterThanOrEqual(e.config.MinSpreadThreshold) {
					e.opportunityMux.Lock()
					e.opportunities[opportunity.ID] = opportunity
					e.opportunityMux.Unlock()

					// 发送到机会通道
					select {
					case e.opportunityChan <- opportunity:
					default:
					}
				}
			}
		}
	}
}

// calculateArbitrageOpportunity 计算套利机会
func (e *ArbitrageEngine) calculateArbitrageOpportunity(buyPrice, sellPrice *PriceData) *ArbitrageOpportunity {
	// 计算价差
	spread := sellPrice.Bid.Sub(buyPrice.Ask)
	if spread.LessThanOrEqual(decimal.Zero) {
		return nil
	}

	// 计算价差百分比 (基点)
	spreadPercent := spread.Div(buyPrice.Ask).Mul(decimal.NewFromInt(10000))

	// 计算预期利润 (扣除手续费)
	// 假设双向手续费各0.3%
	fees := buyPrice.Price.Mul(decimal.NewFromFloat(0.003)).Add(
		sellPrice.Price.Mul(decimal.NewFromFloat(0.003)))
	expectedProfit := spread.Sub(fees)

	if expectedProfit.LessThanOrEqual(decimal.Zero) {
		return nil
	}

	// 计算最大可交易数量
	maxTradeSize := decimal.Min(buyPrice.Liquidity, sellPrice.Liquidity).Mul(decimal.NewFromFloat(0.1))
	maxTradeSize = decimal.Min(maxTradeSize, e.config.MaxTradeAmount)
	maxTradeSize = decimal.Max(maxTradeSize, e.config.MinTradeAmount)

	// 计算风险评分
	riskScore := e.calculateRiskScore(buyPrice, sellPrice, spreadPercent)

	// 计算置信度
	confidence := e.calculateConfidence(buyPrice, sellPrice)

	return &ArbitrageOpportunity{
		ID:             generateID(),
		Pair:           buyPrice.Pair,
		BuySource:      buyPrice.Source,
		SellSource:     sellPrice.Source,
		BuyPrice:       buyPrice.Ask,
		SellPrice:      sellPrice.Bid,
		Spread:         spread,
		SpreadPercent:  spreadPercent,
		ExpectedProfit: expectedProfit.Mul(maxTradeSize),
		MaxTradeSize:   maxTradeSize,
		Confidence:     confidence,
		RiskScore:      riskScore,
		DetectedAt:     time.Now(),
		ValidUntil:     time.Now().Add(30 * time.Second),
		Status:         "active",
	}
}

// calculateRiskScore 计算风险评分
func (e *ArbitrageEngine) calculateRiskScore(buyPrice, sellPrice *PriceData, spreadPercent decimal.Decimal) decimal.Decimal {
	score := decimal.Zero

	// 价格波动风险 (30%)
	volatilityRisk := decimal.NewFromFloat(50) // 基础分50
	score = score.Add(volatilityRisk.Mul(decimal.NewFromFloat(0.3)))

	// 流动性风险 (25%)
	liquidityRisk := decimal.NewFromFloat(100).Sub(
		decimal.Min(buyPrice.Liquidity, sellPrice.Liquidity).Div(decimal.NewFromInt(1e12)).Mul(decimal.NewFromInt(100)))
	score = score.Add(liquidityRisk.Mul(decimal.NewFromFloat(0.25)))

	// 价差大小风险 (20%)
	spreadRisk := decimal.NewFromFloat(100).Sub(spreadPercent)
	score = score.Add(spreadRisk.Mul(decimal.NewFromFloat(0.2)))

	// 延迟风险 (15%)
	latencyRisk := decimal.Max(
		decimal.NewFromFloat(buyPrice.Latency.Seconds()),
		decimal.NewFromFloat(sellPrice.Latency.Seconds())).Mul(decimal.NewFromFloat(10))
	score = score.Add(latencyRisk.Mul(decimal.NewFromFloat(0.15)))

	// 来源可靠性风险 (10%)
	var sourceRisk decimal.Decimal
	switch buyPrice.Source {
	case SourceAMM, SourceOrderBook:
		sourceRisk = decimal.NewFromFloat(20)
	case SourceOracle:
		sourceRisk = decimal.NewFromFloat(30)
	default:
		sourceRisk = decimal.NewFromFloat(50)
	}
	score = score.Add(sourceRisk.Mul(decimal.NewFromFloat(0.1)))

	return decimal.Min(score, decimal.NewFromInt(100))
}

// calculateConfidence 计算置信度
func (e *ArbitrageEngine) calculateConfidence(buyPrice, sellPrice *PriceData) decimal.Decimal {
	confidence := decimal.NewFromFloat(1.0)

	// 价格新鲜度
	buyFreshness := decimal.NewFromFloat(math.Max(0, 1-float64(time.Since(buyPrice.LastUpdate).Milliseconds())/5000))
	sellFreshness := decimal.NewFromFloat(math.Max(0, 1-float64(time.Since(sellPrice.LastUpdate).Milliseconds())/5000))
	confidence = confidence.Mul(buyFreshness.Add(sellFreshness).Div(decimal.NewFromInt(2)))

	// 数据有效性
	if !buyPrice.IsValid || !sellPrice.IsValid {
		confidence = confidence.Mul(decimal.NewFromFloat(0.5))
	}

	// 流动性充足度
	liquidityScore := decimal.Min(buyPrice.Liquidity, sellPrice.Liquidity).Div(decimal.NewFromInt(1e10))
	confidence = confidence.Mul(decimal.Min(liquidityScore, decimal.NewFromFloat(1.0)))

	return confidence
}

// tradeExecutionLoop 交易执行循环
func (e *ArbitrageEngine) tradeExecutionLoop() {
	defer e.wg.Done()

	for {
		select {
		case <-e.ctx.Done():
			return
		case opportunity := <-e.opportunityChan:
			if e.shouldExecuteOpportunity(opportunity) {
				e.executeOpportunity(opportunity)
			}
		}
	}
}

// shouldExecuteOpportunity 判断是否执行套利机会
func (e *ArbitrageEngine) shouldExecuteOpportunity(opportunity *ArbitrageOpportunity) bool {
	// 检查是否在冷却期
	if time.Since(e.portfolio.LastTradeTime) < e.config.TradeCooldown {
		return false
	}

	// 检查风险限制
	if !e.riskManager.CanTrade(opportunity) {
		return false
	}

	// 检查置信度
	if opportunity.Confidence.LessThan(decimal.NewFromFloat(0.7)) {
		return false
	}

	// 检查风险评分
	if opportunity.RiskScore.GreaterThan(decimal.NewFromInt(70)) {
		return false
	}

	// 检查是否模拟模式
	if e.config.SimulationMode {
		return false
	}

	return true
}

// executeOpportunity 执行套利机会
func (e *ArbitrageEngine) executeOpportunity(opportunity *ArbitrageOpportunity) {
	// 创建交易记录
	trade := &TradeExecution{
		ID:            generateID(),
		OpportunityID: opportunity.ID,
		Pair:          opportunity.Pair,
		Amount:        opportunity.MaxTradeSize,
		Status:        TradeStatusPending,
		CreatedAt:     time.Now(),
	}

	e.tradeMux.Lock()
	e.trades[trade.ID] = trade
	e.tradeMux.Unlock()

	// 执行买入交易
	buyTrade := &TradeExecution{
		ID:          generateID(),
		OpportunityID: opportunity.ID,
		Pair:        opportunity.Pair,
		Direction:   DirectionBuy,
		Source:      opportunity.BuySource,
		Amount:      opportunity.MaxTradeSize,
		EntryPrice:  opportunity.BuyPrice,
		Status:      TradeStatusExecuting,
		CreatedAt:   time.Now(),
	}

	executor, ok := e.executors[opportunity.BuySource]
	if !ok {
		trade.Status = TradeStatusFailed
		trade.ErrorMessage = "executor not found"
		return
	}

	err := executor.ExecuteTrade(e.ctx, buyTrade)
	if err != nil {
		trade.Status = TradeStatusFailed
		trade.ErrorMessage = fmt.Sprintf("buy execution failed: %v", err)
		return
	}

	// 执行卖出交易
	sellTrade := &TradeExecution{
		ID:          generateID(),
		OpportunityID: opportunity.ID,
		Pair:        opportunity.Pair,
		Direction:   DirectionSell,
		Source:      opportunity.SellSource,
		Amount:      opportunity.MaxTradeSize,
		EntryPrice:  opportunity.SellPrice,
		Status:      TradeStatusExecuting,
		CreatedAt:   time.Now(),
	}

	executor, ok = e.executors[opportunity.SellSource]
	if !ok {
		trade.Status = TradeStatusFailed
		trade.ErrorMessage = "sell executor not found"
		return
	}

	err = executor.ExecuteTrade(e.ctx, sellTrade)
	if err != nil {
		trade.Status = TradeStatusFailed
		trade.ErrorMessage = fmt.Sprintf("sell execution failed: %v", err)
		return
	}

	// 计算实际利润
	trade.ActualProfit = opportunity.ExpectedProfit
	trade.Status = TradeStatusSuccess
	trade.CompletedAt = &time.Time{}
	*trade.CompletedAt = time.Now()

	// 更新投资组合
	e.updatePortfolioAfterTrade(trade)

	// 发送交易完成事件
	select {
	case e.tradeChan <- trade:
	default:
	}
}

// updatePortfolioAfterTrade 交易后更新投资组合
func (e *ArbitrageEngine) updatePortfolioAfterTrade(trade *TradeExecution) {
	e.portfolio.TotalPnL = e.portfolio.TotalPnL.Add(trade.ActualProfit)
	e.portfolio.DailyPnL = e.portfolio.DailyPnL.Add(trade.ActualProfit)
	e.portfolio.DailyTradeCount++
	e.portfolio.LastTradeTime = time.Now()
}

// riskManagementLoop 风险管理循环
func (e *ArbitrageEngine) riskManagementLoop() {
	defer e.wg.Done()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ticker.C:
			e.checkRiskLimits()
		}
	}
}

// checkRiskLimits 检查风险限制
func (e *ArbitrageEngine) checkRiskLimits() {
	// 检查日亏损限制
	if e.portfolio.DailyPnL.LessThan(decimal.Zero) &&
		e.portfolio.DailyPnL.Abs().GreaterThan(decimal.NewFromInt(MaxDailyLoss)) {
		// 触发风控，暂停交易
		e.Stop()
		return
	}

	// 检查回撤限制
	if e.portfolio.CurrentDrawdown.GreaterThan(e.config.RiskConfig.MaxDrawdownPercent) {
		// 触发回撤限制
		e.Stop()
		return
	}
}

// getPricesForPair 获取代币对的所有价格
func (e *ArbitrageEngine) getPricesForPair(pair TokenPair) []*PriceData {
	e.priceCacheMux.RLock()
	defer e.priceCacheMux.RUnlock()

	prices := []*PriceData{}
	for key, price := range e.priceCache {
		if key == fmt.Sprintf("%s_%s", price.Source, pairKey(pair)) {
			prices = append(prices, price)
		}
	}

	return prices
}

// GetActiveOpportunities 获取活跃套利机会
func (e *ArbitrageEngine) GetActiveOpportunities() []*ArbitrageOpportunity {
	e.opportunityMux.RLock()
	defer e.opportunityMux.RUnlock()

	opportunities := []*ArbitrageOpportunity{}
	now := time.Now()

	for _, opp := range e.opportunities {
		if opp.Status == "active" && now.Before(opp.ValidUntil) {
			opportunities = append(opportunities, opp)
		}
	}

	return opportunities
}

// GetTradeHistory 获取交易历史
func (e *ArbitrageEngine) GetTradeHistory(limit int) []*TradeExecution {
	e.tradeMux.RLock()
	defer e.tradeMux.RUnlock()

	trades := []*TradeExecution{}
	for _, trade := range e.trades {
		trades = append(trades, trade)
	}

	// 按时间倒序
	// ...

	if len(trades) > limit {
		trades = trades[:limit]
	}

	return trades
}

// GetPortfolio 获取投资组合信息
func (e *ArbitrageEngine) GetPortfolio() *Portfolio {
	return e.portfolio
}

// GetStatistics 获取统计信息
func (e *ArbitrageEngine) GetStatistics() map[string]interface{} {
	e.opportunityMux.RLock()
	e.tradeMux.RLock()
	defer e.opportunityMux.RUnlock()
	defer e.tradeMux.RUnlock()

	stats := map[string]interface{}{
		"total_opportunities": len(e.opportunities),
		"total_trades":        len(e.trades),
		"daily_pnl":           e.portfolio.DailyPnL,
		"total_pnl":           e.portfolio.TotalPnL,
		"daily_trade_count":   e.portfolio.DailyTradeCount,
		"is_running":          e.isRunning,
	}

	return stats
}

// ==================== 辅助函数 ====================

// pairKey 生成代币对key
func pairKey(pair TokenPair) string {
	return fmt.Sprintf("%s_%s", pair.BaseToken, pair.QuoteToken)
}

// generateID 生成唯一ID
func generateID() string {
	return fmt.Sprintf("%d_%d", time.Now().UnixNano(), time.Now().Unix())
}

// ==================== 风险管理器 ====================

// NewRiskManager 创建风险管理器
func NewRiskManager(config *RiskConfig, portfolio *Portfolio) *RiskManager {
	return &RiskManager{
		config:    config,
		portfolio: portfolio,
	}
}

// CanTrade 检查是否可以交易
func (r *RiskManager) CanTrade(opportunity *ArbitrageOpportunity) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// 检查仓位限制
	if r.portfolio.TotalValue.GreaterThan(r.config.MaxPositionSize) {
		return false
	}

	// 检查日交易次数
	if r.portfolio.DailyTradeCount >= r.config.MaxDailyTrades {
		return false
	}

	// 检查并发交易数
	// ...

	return true
}

// ==================== 价格数据源实现 ====================

// AMMPriceFeed AMM价格源
type AMMPriceFeed struct {
	ammClient AMMClient
	latency   time.Duration
}

// AMMClient AMM客户端接口
type AMMClient interface {
	GetPoolPrice(ctx context.Context, poolID uint64) (decimal.Decimal, error)
	GetPoolLiquidity(ctx context.Context, poolID uint64) (decimal.Decimal, error)
}

// GetPrice 获取AMM价格
func (f *AMMPriceFeed) GetPrice(ctx context.Context, pair TokenPair) (*PriceData, error) {
	start := time.Now()

	// 获取池子价格
	price, err := f.ammClient.GetPoolPrice(ctx, 0) // poolID需要根据pair映射
	if err != nil {
		return nil, err
	}

	// 获取流动性
	liquidity, err := f.ammClient.GetPoolLiquidity(ctx, 0)
	if err != nil {
		return nil, err
	}

	f.latency = time.Since(start)

	return &PriceData{
		Source:     SourceAMM,
		Pair:       pair,
		Price:      price,
		Bid:        price.Mul(decimal.NewFromFloat(0.997)), // 考虑0.3%手续费
		Ask:        price.Mul(decimal.NewFromFloat(1.003)),
		Volume24h:  decimal.Zero,
		Liquidity:  liquidity,
		LastUpdate: time.Now(),
		Latency:    f.latency,
		IsValid:    true,
	}, nil
}

// GetName 返回数据源名称
func (f *AMMPriceFeed) GetName() PriceSource {
	return SourceAMM
}

// GetLatency 返回延迟
func (f *AMMPriceFeed) GetLatency() time.Duration {
	return f.latency
}

// IsHealthy 健康检查
func (f *AMMPriceFeed) IsHealthy() bool {
	return f.latency < 5*time.Second
}

// OraclePriceFeed 预言机价格源
type OraclePriceFeed struct {
	oracleClient OracleClient
	latency      time.Duration
}

// OracleClient 预言机客户端接口
type OracleClient interface {
	GetPrice(ctx context.Context, token string) (decimal.Decimal, error)
}

// GetPrice 获取预言机价格
func (f *OraclePriceFeed) GetPrice(ctx context.Context, pair TokenPair) (*PriceData, error) {
	start := time.Now()

	price, err := f.oracleClient.GetPrice(ctx, pair.BaseToken)
	if err != nil {
		return nil, err
	}

	f.latency = time.Since(start)

	return &PriceData{
		Source:     SourceOracle,
		Pair:       pair,
		Price:      price,
		Bid:        price,
		Ask:        price,
		Volume24h:  decimal.Zero,
		Liquidity:  decimal.NewFromInt(1e15), // 预言机流动性视为无限
		LastUpdate: time.Now(),
		Latency:    f.latency,
		IsValid:    true,
	}, nil
}

// GetName 返回数据源名称
func (f *OraclePriceFeed) GetName() PriceSource {
	return SourceOracle
}

// GetLatency 返回延迟
func (f *OraclePriceFeed) GetLatency() time.Duration {
	return f.latency
}

// IsHealthy 健康检查
func (f *OraclePriceFeed) IsHealthy() bool {
	return f.latency < 3*time.Second
}

// ==================== 交易执行器实现 ====================

// ChainTradeExecutor 链上交易执行器
type ChainTradeExecutor struct {
	chainClient ChainClient
	signer      Signer
}

// ChainClient 链客户端接口
type ChainClient interface {
	SendTransaction(ctx context.Context, tx *Transaction) (*TransactionResult, error)
	GetBalance(ctx context.Context, address string, token string) (decimal.Decimal, error)
	EstimateGas(ctx context.Context, tx *Transaction) (decimal.Decimal, error)
}

// Signer 签名器接口
type Signer interface {
	Sign(tx *Transaction) ([]byte, error)
}

// Transaction 交易结构
type Transaction struct {
	To       string
	Data     []byte
	Value    *big.Int
	GasPrice *big.Int
	GasLimit uint64
	Nonce    uint64
}

// TransactionResult 交易结果
type TransactionResult struct {
	Hash string
	GasUsed uint64
	Status bool
}

// ExecuteTrade 执行链上交易
func (e *ChainTradeExecutor) ExecuteTrade(ctx context.Context, trade *TradeExecution) error {
	// 构建交易
	tx := &Transaction{
		To:    "", // DEX合约地址
		Data:  []byte{}, // 交易数据
		Value: big.NewInt(0),
	}

	// 预估Gas
	gas, err := e.chainClient.EstimateGas(ctx, tx)
	if err != nil {
		return fmt.Errorf("gas estimation failed: %w", err)
	}

	// 签名
	_, err = e.signer.Sign(tx)
	if err != nil {
		return fmt.Errorf("signing failed: %w", err)
	}

	// 发送交易
	result, err := e.chainClient.SendTransaction(ctx, tx)
	if err != nil {
		return fmt.Errorf("transaction failed: %w", err)
	}

	trade.TxHash = result.Hash
	trade.GasCost = gas

	return nil
}

// GetBalance 获取余额
func (e *ChainTradeExecutor) GetBalance(ctx context.Context, token string) (decimal.Decimal, error) {
	return e.chainClient.GetBalance(ctx, "", token)
}

// EstimateGas 预估Gas费用
func (e *ChainTradeExecutor) EstimateGas(ctx context.Context, trade *TradeExecution) (decimal.Decimal, error) {
	tx := &Transaction{
		To:    "",
		Data:  []byte{},
		Value: big.NewInt(0),
	}

	return e.chainClient.EstimateGas(ctx, tx)
}
