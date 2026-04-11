package arbitrage

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// Service 套利服务
type Service struct {
	engine *ArbitrageEngine
	config *ArbitrageConfig
}

// NewService 创建套利服务
func NewService(config *ArbitrageConfig) *Service {
	return &Service{
		engine: NewArbitrageEngine(config),
		config: config,
	}
}

// Initialize 初始化服务
func (s *Service) Initialize(ctx context.Context) error {
	// 注册价格数据源
	s.registerPriceFeeds()

	// 注册交易执行器
	s.registerExecutors()

	return nil
}

// registerPriceFeeds 注册所有价格数据源
func (s *Service) registerPriceFeeds() {
	// AMM价格源
	ammFeed := &AMMPriceFeed{}
	s.engine.RegisterPriceFeed(SourceAMM, ammFeed)

	// 订单簿价格源
	// orderbookFeed := &OrderBookPriceFeed{}
	// s.engine.RegisterPriceFeed(SourceOrderBook, orderbookFeed)

	// 预言机价格源
	oracleFeed := &OraclePriceFeed{}
	s.engine.RegisterPriceFeed(SourceOracle, oracleFeed)
}

// registerExecutors 注册所有交易执行器
func (s *Service) registerExecutors() {
	// 链上交易执行器
	chainExecutor := &ChainTradeExecutor{}
	s.engine.RegisterExecutor(SourceAMM, chainExecutor)
	s.engine.RegisterExecutor(SourceOrderBook, chainExecutor)
}

// Start 启动套利服务
func (s *Service) Start() error {
	return s.engine.Start()
}

// Stop 停止套利服务
func (s *Service) Stop() {
	s.engine.Stop()
}

// GetOpportunities 获取当前套利机会
func (s *Service) GetOpportunities(ctx context.Context) ([]*ArbitrageOpportunity, error) {
	return s.engine.GetActiveOpportunities(), nil
}

// GetTradeHistory 获取交易历史
func (s *Service) GetTradeHistory(ctx context.Context, limit int) ([]*TradeExecution, error) {
	return s.engine.GetTradeHistory(limit), nil
}

// GetPortfolio 获取投资组合
func (s *Service) GetPortfolio(ctx context.Context) (*Portfolio, error) {
	return s.engine.GetPortfolio(), nil
}

// GetStatistics 获取统计信息
func (s *Service) GetStatistics(ctx context.Context) (map[string]interface{}, error) {
	return s.engine.GetStatistics(), nil
}

// ExecuteManualTrade 手动执行套利交易
func (s *Service) ExecuteManualTrade(ctx context.Context, opportunityID string) error {
	// 获取套利机会
	opportunities := s.engine.GetActiveOpportunities()

	var targetOpportunity *ArbitrageOpportunity
	for _, opp := range opportunities {
		if opp.ID == opportunityID {
			targetOpportunity = opp
			break
		}
	}

	if targetOpportunity == nil {
		return fmt.Errorf("opportunity not found or expired")
	}

	// 执行交易 (模拟模式)
	// 实际执行需要调用 engine.executeOpportunity，但这里是手动触发

	return nil
}

// UpdateConfig 更新配置
func (s *Service) UpdateConfig(ctx context.Context, config *ArbitrageConfig) error {
	s.config = config
	// 重新配置引擎
	return nil
}

// GetConfig 获取当前配置
func (s *Service) GetConfig(ctx context.Context) (*ArbitrageConfig, error) {
	return s.config, nil
}

// ==================== HTTP 处理器 ====================

// Handler HTTP处理器
type Handler struct {
	service *Service
}

// NewHandler 创建处理器
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	arbitrage := router.Group("/arbitrage")
	{
		arbitrage.GET("/opportunities", h.GetOpportunities)
		arbitrage.GET("/trades", h.GetTradeHistory)
		arbitrage.GET("/portfolio", h.GetPortfolio)
		arbitrage.GET("/statistics", h.GetStatistics)
		arbitrage.POST("/execute", h.ExecuteManualTrade)
		arbitrage.GET("/config", h.GetConfig)
		arbitrage.PUT("/config", h.UpdateConfig)
	}
}

// GetOpportunitiesRequest 获取套利机会请求
type GetOpportunitiesRequest struct {
	Pair string `form:"pair"`
}

// GetOpportunitiesResponse 获取套利机会响应
type GetOpportunitiesResponse struct {
	Opportunities []*ArbitrageOpportunityDTO `json:"opportunities"`
	Total         int                        `json:"total"`
}

// ArbitrageOpportunityDTO 套利机会DTO
type ArbitrageOpportunityDTO struct {
	ID             string  `json:"id"`
	Pair           string  `json:"pair"`
	BuySource      string  `json:"buy_source"`
	SellSource     string  `json:"sell_source"`
	BuyPrice       float64 `json:"buy_price"`
	SellPrice      float64 `json:"sell_price"`
	Spread         float64 `json:"spread"`
	SpreadPercent  float64 `json:"spread_percent"`
	ExpectedProfit float64 `json:"expected_profit"`
	MaxTradeSize   float64 `json:"max_trade_size"`
	Confidence     float64 `json:"confidence"`
	RiskScore      float64 `json:"risk_score"`
	ValidUntil     int64   `json:"valid_until"`
}

// GetOpportunities 获取套利机会
func (h *Handler) GetOpportunities(c *gin.Context) {
	ctx := c.Request.Context()

	opportunities, err := h.service.GetOpportunities(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	dtos := make([]*ArbitrageOpportunityDTO, 0, len(opportunities))
	for _, opp := range opportunities {
		dtos = append(dtos, convertOpportunityToDTO(opp))
	}

	c.JSON(200, GetOpportunitiesResponse{
		Opportunities: dtos,
		Total:         len(dtos),
	})
}

// GetTradeHistoryRequest 获取交易历史请求
type GetTradeHistoryRequest struct {
	Limit int `form:"limit,default=20"`
}

// GetTradeHistoryResponse 获取交易历史响应
type GetTradeHistoryResponse struct {
	Trades []*TradeExecutionDTO `json:"trades"`
	Total  int                  `json:"total"`
}

// TradeExecutionDTO 交易执行DTO
type TradeExecutionDTO struct {
	ID           string  `json:"id"`
	OpportunityID string `json:"opportunity_id"`
	Pair         string  `json:"pair"`
	Direction    string  `json:"direction"`
	Source       string  `json:"source"`
	Amount       float64 `json:"amount"`
	EntryPrice   float64 `json:"entry_price"`
	ExitPrice    float64 `json:"exit_price"`
	GasCost      float64 `json:"gas_cost"`
	Slippage     float64 `json:"slippage"`
	ActualProfit float64 `json:"actual_profit"`
	Status       string  `json:"status"`
	TxHash       string  `json:"tx_hash"`
	CreatedAt    int64   `json:"created_at"`
}

// GetTradeHistory 获取交易历史
func (h *Handler) GetTradeHistory(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetTradeHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	trades, err := h.service.GetTradeHistory(ctx, req.Limit)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	dtos := make([]*TradeExecutionDTO, 0, len(trades))
	for _, trade := range trades {
		dtos = append(dtos, convertTradeToDTO(trade))
	}

	c.JSON(200, GetTradeHistoryResponse{
		Trades: dtos,
		Total:  len(dtos),
	})
}

// GetPortfolioResponse 获取投资组合响应
type GetPortfolioResponse struct {
	TotalValue      float64            `json:"total_value"`
	AvailableBalance float64           `json:"available_balance"`
	LockedBalance   float64            `json:"locked_balance"`
	DailyPnL        float64            `json:"daily_pnl"`
	TotalPnL        float64            `json:"total_pnl"`
	DailyTradeCount int                `json:"daily_trade_count"`
	Positions       map[string]*PositionDTO `json:"positions"`
}

// PositionDTO 持仓DTO
type PositionDTO struct {
	Token         string  `json:"token"`
	Amount        float64 `json:"amount"`
	AvgPrice      float64 `json:"avg_price"`
	UnrealizedPnL float64 `json:"unrealized_pnl"`
	RealizedPnL   float64 `json:"realized_pnl"`
}

// GetPortfolio 获取投资组合
func (h *Handler) GetPortfolio(c *gin.Context) {
	ctx := c.Request.Context()

	portfolio, err := h.service.GetPortfolio(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	positions := make(map[string]*PositionDTO)
	for token, pos := range portfolio.Positions {
		positions[token] = convertPositionToDTO(pos)
	}

	c.JSON(200, GetPortfolioResponse{
		TotalValue:       portfolio.TotalValue.InexactFloat64(),
		AvailableBalance: portfolio.AvailableBalance.InexactFloat64(),
		LockedBalance:    portfolio.LockedBalance.InexactFloat64(),
		DailyPnL:         portfolio.DailyPnL.InexactFloat64(),
		TotalPnL:         portfolio.TotalPnL.InexactFloat64(),
		DailyTradeCount:  portfolio.DailyTradeCount,
		Positions:        positions,
	})
}

// GetStatisticsResponse 获取统计信息响应
type GetStatisticsResponse struct {
	TotalOpportunities int     `json:"total_opportunities"`
	TotalTrades        int     `json:"total_trades"`
	DailyPnL           float64 `json:"daily_pnl"`
	TotalPnL           float64 `json:"total_pnl"`
	DailyTradeCount    int     `json:"daily_trade_count"`
	IsRunning          bool    `json:"is_running"`
}

// GetStatistics 获取统计信息
func (h *Handler) GetStatistics(c *gin.Context) {
	ctx := c.Request.Context()

	stats, err := h.service.GetStatistics(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, GetStatisticsResponse{
		TotalOpportunities: stats["total_opportunities"].(int),
		TotalTrades:        stats["total_trades"].(int),
		DailyPnL:           stats["daily_pnl"].(decimal.Decimal).InexactFloat64(),
		TotalPnL:           stats["total_pnl"].(decimal.Decimal).InexactFloat64(),
		DailyTradeCount:    stats["daily_trade_count"].(int),
		IsRunning:          stats["is_running"].(bool),
	})
}

// ExecuteManualTradeRequest 手动执行交易请求
type ExecuteManualTradeRequest struct {
	OpportunityID string `json:"opportunity_id" binding:"required"`
}

// ExecuteManualTrade 手动执行交易
func (h *Handler) ExecuteManualTrade(c *gin.Context) {
	ctx := c.Request.Context()

	var req ExecuteManualTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.ExecuteManualTrade(ctx, req.OpportunityID); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"status": "success"})
}

// GetConfig 获取配置
func (h *Handler) GetConfig(c *gin.Context) {
	ctx := c.Request.Context()

	config, err := h.service.GetConfig(ctx)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"enabled":             config.Enabled,
		"min_spread_threshold": config.MinSpreadThreshold.InexactFloat64(),
		"max_trade_amount":    config.MaxTradeAmount.InexactFloat64(),
		"auto_execute":        config.AutoExecute,
		"simulation_mode":     config.SimulationMode,
	})
}

// UpdateConfigRequest 更新配置请求
type UpdateConfigRequest struct {
	Enabled            bool    `json:"enabled"`
	MinSpreadThreshold float64 `json:"min_spread_threshold"`
	MaxTradeAmount     float64 `json:"max_trade_amount"`
	AutoExecute        bool    `json:"auto_execute"`
	SimulationMode     bool    `json:"simulation_mode"`
}

// UpdateConfig 更新配置
func (h *Handler) UpdateConfig(c *gin.Context) {
	ctx := c.Request.Context()

	var req UpdateConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	config := &ArbitrageConfig{
		Enabled:            req.Enabled,
		MinSpreadThreshold: decimal.NewFromFloat(req.MinSpreadThreshold),
		MaxTradeAmount:     decimal.NewFromFloat(req.MaxTradeAmount),
		AutoExecute:        req.AutoExecute,
		SimulationMode:     req.SimulationMode,
	}

	if err := h.service.UpdateConfig(ctx, config); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"status": "success"})
}

// ==================== 转换函数 ====================

func convertOpportunityToDTO(opp *ArbitrageOpportunity) *ArbitrageOpportunityDTO {
	return &ArbitrageOpportunityDTO{
		ID:             opp.ID,
		Pair:           fmt.Sprintf("%s/%s", opp.Pair.BaseToken, opp.Pair.QuoteToken),
		BuySource:      string(opp.BuySource),
		SellSource:     string(opp.SellSource),
		BuyPrice:       opp.BuyPrice.InexactFloat64(),
		SellPrice:      opp.SellPrice.InexactFloat64(),
		Spread:         opp.Spread.InexactFloat64(),
		SpreadPercent:  opp.SpreadPercent.InexactFloat64(),
		ExpectedProfit: opp.ExpectedProfit.InexactFloat64(),
		MaxTradeSize:   opp.MaxTradeSize.InexactFloat64(),
		Confidence:     opp.Confidence.InexactFloat64(),
		RiskScore:      opp.RiskScore.InexactFloat64(),
		ValidUntil:     opp.ValidUntil.Unix(),
	}
}

func convertTradeToDTO(trade *TradeExecution) *TradeExecutionDTO {
	dto := &TradeExecutionDTO{
		ID:            trade.ID,
		OpportunityID: trade.OpportunityID,
		Pair:          fmt.Sprintf("%s/%s", trade.Pair.BaseToken, trade.Pair.QuoteToken),
		Amount:        trade.Amount.InexactFloat64(),
		EntryPrice:    trade.EntryPrice.InexactFloat64(),
		ExitPrice:     trade.ExitPrice.InexactFloat64(),
		GasCost:       trade.GasCost.InexactFloat64(),
		Slippage:      trade.Slippage.InexactFloat64(),
		ActualProfit:  trade.ActualProfit.InexactFloat64(),
		Status:        string(trade.Status),
		TxHash:        trade.TxHash,
		CreatedAt:     trade.CreatedAt.Unix(),
	}

	if trade.Direction == DirectionBuy {
		dto.Direction = "buy"
	} else {
		dto.Direction = "sell"
	}

	dto.Source = string(trade.Source)

	return dto
}

func convertPositionToDTO(pos *Position) *PositionDTO {
	return &PositionDTO{
		Token:         pos.Token,
		Amount:        pos.Amount.InexactFloat64(),
		AvgPrice:      pos.AvgPrice.InexactFloat64(),
		UnrealizedPnL: pos.UnrealizedPnL.InexactFloat64(),
		RealizedPnL:   pos.RealizedPnL.InexactFloat64(),
	}
}
