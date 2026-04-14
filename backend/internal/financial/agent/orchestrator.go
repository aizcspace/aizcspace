// Package agent provides multi-agent orchestration for financial workbench
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"gaas-platform/backend/internal/financial/aizc"
	"gaas-platform/backend/internal/financial/domain"
	"gaas-platform/backend/internal/financial/market"
)

// Orchestrator manages multiple AI agents for trading
type Orchestrator struct {
	aizcClient     *aizc.Client
	agents         map[string]*TradingAgent
	marketDataCh   chan *MarketData
	decisionCh     chan *TradeDecision
	stopCh         chan struct{}
	marketProvider market.DataProvider
	indicator      *market.Indicator
}

// TradingAgent represents a trading agent managed by AIZC
type TradingAgent struct {
	ID           string
	UserID       string
	StrategyID   string
	AIZCAgentID  string
	Name         string
	Status       domain.AgentStatus
	Config       domain.AgentConfig
	Symbol       string
	Exchange     string
	LastDecision *TradeDecision
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// MarketData represents market data for analysis
type MarketData struct {
	Symbol      string                 `json:"symbol"`
	Price       float64                `json:"price"`
	Change24h   float64                `json:"change_24h"`
	Volume24h   float64                `json:"volume_24h"`
	Timestamp   int64                  `json:"timestamp"`
	Indicators  map[string]float64     `json:"indicators,omitempty"`
	OrderBook   *OrderBookData         `json:"order_book,omitempty"`
}

// OrderBookData represents order book data
type OrderBookData struct {
	Bids [][2]float64 `json:"bids"`
	Asks [][2]float64 `json:"asks"`
}

// TradeDecision represents a trading decision
type TradeDecision struct {
	Action      string                 `json:"action"` // BUY, SELL, HOLD
	Confidence  float64                `json:"confidence"`
	Size        string                 `json:"size"`
	Price       string                 `json:"price,omitempty"`
	StopLoss    string                 `json:"stop_loss,omitempty"`
	TakeProfit  string                 `json:"take_profit,omitempty"`
	Reason      string                 `json:"reason"`
	AgentID     string                 `json:"agent_id"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// AnalysisResult represents market analysis result
type AnalysisResult struct {
	Technical   *TechnicalAnalysis   `json:"technical"`
	Sentiment   *SentimentAnalysis   `json:"sentiment,omitempty"`
	OnChain     *OnChainAnalysis     `json:"on_chain,omitempty"`
	OverallScore float64             `json:"overall_score"`
}

// TechnicalAnalysis represents technical analysis
type TechnicalAnalysis struct {
	Trend       string             `json:"trend"`
	RSI         float64            `json:"rsi"`
	MACD        map[string]float64 `json:"macd"`
	Support     float64            `json:"support"`
	Resistance  float64            `json:"resistance"`
	Signals     []string           `json:"signals"`
}

// SentimentAnalysis represents sentiment analysis
type SentimentAnalysis struct {
	Overall     string  `json:"overall"`
	Score       float64 `json:"score"`
	SocialHeat  float64 `json:"social_heat"`
	NewsImpact  float64 `json:"news_impact"`
}

// OnChainAnalysis represents on-chain analysis
type OnChainAnalysis struct {
	WhaleActivity   string  `json:"whale_activity"`
	ExchangeFlows   float64 `json:"exchange_flows"`
	NetworkHealth   string  `json:"network_health"`
}

// NewOrchestrator creates a new agent orchestrator
func NewOrchestrator(aizcClient *aizc.Client) *Orchestrator {
	o := &Orchestrator{
		aizcClient:   aizcClient,
		agents:       make(map[string]*TradingAgent),
		marketDataCh: make(chan *MarketData, 100),
		decisionCh:   make(chan *TradeDecision, 100),
		stopCh:       make(chan struct{}),
	}
	// Initialize with default mock provider
	o.SetMarketProvider(market.NewMockProvider())
	return o
}

// SetMarketProvider sets the market data provider
func (o *Orchestrator) SetMarketProvider(provider market.DataProvider) {
	o.marketProvider = provider
	if o.indicator == nil {
		o.indicator = market.NewIndicator()
	}
}

// CreateAgent creates a new trading agent via AIZC CLI
func (o *Orchestrator) CreateAgent(ctx context.Context, userID string, config *domain.Agent) (*TradingAgent, error) {
	// Create agent config for AIZC
	aizcConfig := &aizc.AgentConfig{
		Name:        config.Name,
		Type:        "trading",
		Description: fmt.Sprintf("Trading agent for %s on %s", config.Symbol, config.Exchange),
		Skills: []string{
			"market_analysis",
			"technical_analysis",
			"risk_assessment",
			"trade_execution",
		},
		Config: map[string]interface{}{
			"symbol":      config.Symbol,
			"exchange":    config.Exchange,
			"strategy_id": config.StrategyID,
			"user_id":     userID,
			"max_position": config.Config.MaxPosition,
			"check_interval": config.Config.CheckInterval,
		},
		LLMConfig: &aizc.LLMConfig{
			Provider: "openai",
			Model:    "gpt-4",
		},
	}

	// Create agent via AIZC CLI
	response, err := o.aizcClient.CreateAgent(ctx, aizcConfig)
	if err != nil {
		// Fallback: create local agent if AIZC CLI is not available
		log.Printf("AIZC CLI not available, creating local agent: %v", err)
		return o.createLocalAgent(userID, config)
	}

	agent := &TradingAgent{
		ID:          config.ID,
		UserID:      userID,
		StrategyID:  config.StrategyID,
		AIZCAgentID: response.ID,
		Name:        config.Name,
		Status:      domain.AgentStatusIdle,
		Config:      config.Config,
		Symbol:      config.Symbol,
		Exchange:    config.Exchange,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	o.agents[agent.ID] = agent
	return agent, nil
}

// createLocalAgent creates a local agent when AIZC CLI is not available
func (o *Orchestrator) createLocalAgent(userID string, config *domain.Agent) (*TradingAgent, error) {
	agent := &TradingAgent{
		ID:         config.ID,
		UserID:     userID,
		StrategyID: config.StrategyID,
		AIZCAgentID: "local-" + config.ID,
		Name:       config.Name,
		Status:     domain.AgentStatusIdle,
		Config:     config.Config,
		Symbol:     config.Symbol,
		Exchange:   config.Exchange,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	o.agents[agent.ID] = agent
	return agent, nil
}

// StartAgent starts a trading agent
func (o *Orchestrator) StartAgent(ctx context.Context, agentID string) error {
	agent, exists := o.agents[agentID]
	if !exists {
		return fmt.Errorf("agent not found: %s", agentID)
	}

	// Start via AIZC CLI
	if err := o.aizcClient.StartAgent(ctx, agent.AIZCAgentID); err != nil {
		log.Printf("Failed to start AIZC agent: %v", err)
	}

	agent.Status = domain.AgentStatusRunning
	agent.UpdatedAt = time.Now()

	// Start agent loop
	go o.runAgentLoop(agent)

	return nil
}

// StopAgent stops a trading agent
func (o *Orchestrator) StopAgent(ctx context.Context, agentID string) error {
	agent, exists := o.agents[agentID]
	if !exists {
		return fmt.Errorf("agent not found: %s", agentID)
	}

	// Stop via AIZC CLI
	if err := o.aizcClient.StopAgent(ctx, agent.AIZCAgentID); err != nil {
		log.Printf("Failed to stop AIZC agent: %v", err)
	}

	agent.Status = domain.AgentStatusStopped
	agent.UpdatedAt = time.Now()

	return nil
}

// runAgentLoop runs the agent main loop
func (o *Orchestrator) runAgentLoop(agent *TradingAgent) {
	ticker := time.NewTicker(time.Duration(agent.Config.CheckInterval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-o.stopCh:
			return
		case <-ticker.C:
			if agent.Status != domain.AgentStatusRunning {
				continue
			}

			ctx := context.Background()

			// Execute agent loop: Monitor → Analyze → Decide → Execute
			if err := o.executeAgentLoop(ctx, agent); err != nil {
				log.Printf("Agent %s loop error: %v", agent.ID, err)
			}
		}
	}
}

// executeAgentLoop executes one iteration of the agent loop
func (o *Orchestrator) executeAgentLoop(ctx context.Context, agent *TradingAgent) error {
	// 1. Monitor - Get market data
	marketData, err := o.getMarketData(ctx, agent.Symbol)
	if err != nil {
		return fmt.Errorf("get market data failed: %w", err)
	}

	// 2. Analyze - Run analysis via AIZC
	analysis, err := o.analyzeMarket(ctx, agent, marketData)
	if err != nil {
		return fmt.Errorf("market analysis failed: %w", err)
	}

	// 3. Decide - Get trading decision from AIZC
	decision, err := o.makeDecision(ctx, agent, marketData, analysis)
	if err != nil {
		return fmt.Errorf("make decision failed: %w", err)
	}

	// 4. Execute - Execute trade if needed
	if decision.Action != "HOLD" {
		if err := o.executeTrade(ctx, agent, decision); err != nil {
			return fmt.Errorf("execute trade failed: %w", err)
		}
	}

	agent.LastDecision = decision
	agent.UpdatedAt = time.Now()

	return nil
}

// getMarketData gets market data for a symbol
func (o *Orchestrator) getMarketData(ctx context.Context, symbol string) (*MarketData, error) {
	// Get price data
	priceData, err := o.marketProvider.GetPrice(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("get price failed: %w", err)
	}

	// Get 24h stats
	stats, err := o.marketProvider.Get24hStats(ctx, symbol)
	if err != nil {
		log.Printf("Failed to get 24h stats: %v", err)
		stats = &market.Stats24h{}
	}

	// Get klines for indicators
	klines, err := o.marketProvider.GetKlines(ctx, symbol, "1h", 100)
	if err != nil {
		log.Printf("Failed to get klines: %v", err)
		klines = []market.Kline{}
	}

	// Calculate indicators
	indicators := o.indicator.CalculateIndicators(klines)

	return &MarketData{
		Symbol:     symbol,
		Price:      priceData.Price,
		Change24h:  stats.PriceChangePct,
		Volume24h:  stats.Volume24h,
		Timestamp:  priceData.Timestamp,
		Indicators: indicators,
	}, nil
}

// analyzeMarket performs market analysis via AIZC
func (o *Orchestrator) analyzeMarket(ctx context.Context, agent *TradingAgent, data *MarketData) (*AnalysisResult, error) {
	task := &aizc.TaskRequest{
		AgentID:  agent.AIZCAgentID,
		TaskType: "market_analysis",
		Input: map[string]interface{}{
			"symbol":     data.Symbol,
			"price":      data.Price,
			"indicators": data.Indicators,
			"timestamp":  data.Timestamp,
		},
		Context: map[string]interface{}{
			"agent_id":    agent.ID,
			"strategy_id": agent.StrategyID,
		},
	}

	response, err := o.aizcClient.ExecuteTask(ctx, task)
	if err != nil {
		// Fallback to local analysis
		return o.localAnalysis(data), nil
	}

	var result AnalysisResult
	if err := json.Unmarshal([]byte(response.Result), &result); err != nil {
		return o.localAnalysis(data), nil
	}

	return &result, nil
}

// localAnalysis performs local technical analysis
func (o *Orchestrator) localAnalysis(data *MarketData) *AnalysisResult {
	// Simple technical analysis
	trend := "neutral"
	if data.Indicators["ema20"] > data.Indicators["ema50"] {
		trend = "bullish"
	} else if data.Indicators["ema20"] < data.Indicators["ema50"] {
		trend = "bearish"
	}

	rsi := data.Indicators["rsi"]
	signals := []string{}

	if rsi < 30 {
		signals = append(signals, "oversold")
	} else if rsi > 70 {
		signals = append(signals, "overbought")
	}

	return &AnalysisResult{
		Technical: &TechnicalAnalysis{
			Trend:      trend,
			RSI:        rsi,
			MACD:       map[string]float64{"value": data.Indicators["macd"]},
			Support:    data.Price * 0.95,
			Resistance: data.Price * 1.05,
			Signals:    signals,
		},
		OverallScore: 0.5,
	}
}

// makeDecision makes a trading decision via AIZC
func (o *Orchestrator) makeDecision(ctx context.Context, agent *TradingAgent, data *MarketData, analysis *AnalysisResult) (*TradeDecision, error) {
	task := &aizc.TaskRequest{
		AgentID:  agent.AIZCAgentID,
		TaskType: "trading_decision",
		Input: map[string]interface{}{
			"symbol":      data.Symbol,
			"price":       data.Price,
			"analysis":    analysis,
			"last_decision": agent.LastDecision,
		},
		Context: map[string]interface{}{
			"max_position": agent.Config.MaxPosition,
			"risk_level":   "medium",
		},
	}

	response, err := o.aizcClient.ExecuteTask(ctx, task)
	if err != nil {
		// Fallback to rule-based decision
		return o.ruleBasedDecision(agent, data, analysis), nil
	}

	var decision TradeDecision
	if err := json.Unmarshal([]byte(response.Result), &decision); err != nil {
		return o.ruleBasedDecision(agent, data, analysis), nil
	}

	decision.AgentID = agent.ID
	decision.Timestamp = time.Now()

	return &decision, nil
}

// ruleBasedDecision makes a rule-based trading decision
func (o *Orchestrator) ruleBasedDecision(agent *TradingAgent, data *MarketData, analysis *AnalysisResult) *TradeDecision {
	action := "HOLD"
	confidence := 0.5

	// Simple rule-based logic
	if analysis.Technical.Trend == "bullish" && analysis.Technical.RSI < 70 {
		action = "BUY"
		confidence = 0.7
	} else if analysis.Technical.Trend == "bearish" && analysis.Technical.RSI > 30 {
		action = "SELL"
		confidence = 0.7
	}

	return &TradeDecision{
		Action:     action,
		Confidence: confidence,
		Size:       "0.01", // Default size
		Reason:     fmt.Sprintf("Rule-based: trend=%s, rsi=%.2f", analysis.Technical.Trend, analysis.Technical.RSI),
		AgentID:    agent.ID,
		Timestamp:  time.Now(),
	}
}

// executeTrade executes a trade
func (o *Orchestrator) executeTrade(ctx context.Context, agent *TradingAgent, decision *TradeDecision) error {
	// Send decision to execution channel
	o.decisionCh <- decision

	log.Printf("Agent %s executing trade: %s %s at %s",
		agent.ID, decision.Action, decision.Size, decision.Price)

	return nil
}

// AnalyzeMarket performs market analysis for a symbol
func (o *Orchestrator) AnalyzeMarket(ctx context.Context, symbol string) (*AnalysisResult, error) {
	data, err := o.getMarketData(ctx, symbol)
	if err != nil {
		return nil, err
	}
	return o.localAnalysis(data), nil
}

// AnalyzeSentiment performs sentiment analysis for a symbol
func (o *Orchestrator) AnalyzeSentiment(ctx context.Context, symbol string) (*SentimentAnalysis, error) {
	// Try AIZC sentiment analysis first
	task := &aizc.TaskRequest{
		TaskType: "sentiment_analysis",
		Input: map[string]interface{}{
			"symbol": symbol,
		},
	}

	response, err := o.aizcClient.ExecuteTask(ctx, task)
	if err == nil && response.Result != "" {
		var sentiment SentimentAnalysis
		if err := json.Unmarshal([]byte(response.Result), &sentiment); err == nil {
			return &sentiment, nil
		}
	}

	// Fallback to local heuristic based on 24h stats
	stats, err := o.marketProvider.Get24hStats(ctx, symbol)
	if err != nil {
		stats = &market.Stats24h{PriceChangePct: 0}
	}

	score := 0.5 + (stats.PriceChangePct / 100.0)
	if score > 1.0 {
		score = 1.0
	} else if score < 0.0 {
		score = 0.0
	}

	overall := "neutral"
	if stats.PriceChangePct > 2.0 {
		overall = "bullish"
	} else if stats.PriceChangePct < -2.0 {
		overall = "bearish"
	}

	return &SentimentAnalysis{
		Overall:    overall,
		Score:      score,
		SocialHeat: math.Abs(stats.PriceChangePct) * 10,
		NewsImpact: stats.PriceChangePct * 5,
	}, nil
}

// GetAgentDecisions returns trading decisions for an agent
func (o *Orchestrator) GetAgentDecisions(agentID string) ([]*TradeDecision, error) {
	agent, exists := o.agents[agentID]
	if !exists {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}
	if agent.LastDecision == nil {
		return []*TradeDecision{}, nil
	}
	return []*TradeDecision{agent.LastDecision}, nil
}

// GetAgent gets an agent by ID
func (o *Orchestrator) GetAgent(agentID string) (*TradingAgent, error) {
	agent, exists := o.agents[agentID]
	if !exists {
		return nil, fmt.Errorf("agent not found: %s", agentID)
	}
	return agent, nil
}

// ListAgents lists all agents for a user
func (o *Orchestrator) ListAgents(userID string) []*TradingAgent {
	result := make([]*TradingAgent, 0)
	for _, agent := range o.agents {
		if agent.UserID == userID {
			result = append(result, agent)
		}
	}
	return result
}

// GetDecisionChannel returns the decision channel
func (o *Orchestrator) GetDecisionChannel() <-chan *TradeDecision {
	return o.decisionCh
}

// Stop stops the orchestrator
func (o *Orchestrator) Stop() {
	close(o.stopCh)
}
