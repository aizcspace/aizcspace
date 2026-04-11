package rl

import (
	"context"
	"fmt"
	"time"

	"gaas-platform/backend/internal/financial/domain"
	"gaas-platform/backend/internal/financial/market"
)

// Service provides RL service interface
type Service struct {
	trainer     *Trainer
	modelStore  ModelStore
	dataProvider MarketDataProvider
}

// NewService creates a new RL service
func NewService(dataProvider MarketDataProvider) *Service {
	modelStore := NewInMemoryModelStore()
	envFactory := NewSimpleEnvironmentFactory(dataProvider)
	trainer := NewTrainer(envFactory, modelStore)

	return &Service{
		trainer:      trainer,
		modelStore:   modelStore,
		dataProvider: dataProvider,
	}
}

// StartTrainingRequest represents a training start request
type StartTrainingRequest struct {
	Algorithm      string                 `json:"algorithm" binding:"required"` // ppo, dqn
	Symbol         string                 `json:"symbol" binding:"required"`
	Timeframe      string                 `json:"timeframe" default:"1h"`
	StartDate      time.Time              `json:"start_date"`
	EndDate        time.Time              `json:"end_date"`
	InitialBalance float64                `json:"initial_balance" default:"10000"`
	Episodes       int                    `json:"episodes" default:"1000"`
	BatchSize      int                    `json:"batch_size" default:"64"`
	LearningRate   float64                `json:"learning_rate" default:"0.0003"`
	Gamma          float64                `json:"gamma" default:"0.99"`
	HyperParams    map[string]interface{} `json:"hyper_params"`
}

// StartTraining starts a new training job
func (s *Service) StartTraining(ctx context.Context, req *StartTrainingRequest) (*TrainingStatus, error) {
	config := &TrainingConfig{
		Algorithm:      req.Algorithm,
		Symbol:         req.Symbol,
		Timeframe:      req.Timeframe,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		InitialBalance: req.InitialBalance,
		Episodes:       req.Episodes,
		BatchSize:      req.BatchSize,
		LearningRate:   req.LearningRate,
		Gamma:          req.Gamma,
		HyperParams:    req.HyperParams,
	}

	// Set default dates if not provided
	if config.StartDate.IsZero() {
		config.StartDate = time.Now().AddDate(0, -6, 0) // 6 months ago
	}
	if config.EndDate.IsZero() {
		config.EndDate = time.Now()
	}

	return s.trainer.StartTraining(ctx, config)
}

// GetTrainingStatus gets training status
func (s *Service) GetTrainingStatus(jobID string) (*TrainingStatus, error) {
	return s.trainer.GetTrainingStatus(jobID)
}

// StopTraining stops a training job
func (s *Service) StopTraining(jobID string) error {
	return s.trainer.StopTraining(jobID)
}

// ListTrainingJobs lists all training jobs
func (s *Service) ListTrainingJobs() ([]*TrainingStatus, error) {
	return s.trainer.ListTrainingJobs(), nil
}

// ListModels lists all trained models
func (s *Service) ListModels() ([]*Model, error) {
	return s.modelStore.List()
}

// GetModel gets a model by ID
func (s *Service) GetModel(modelID string) (*Model, error) {
	return s.modelStore.Load(modelID)
}

// DeployModel deploys a model for inference
func (s *Service) DeployModel(modelID string) error {
	model, err := s.modelStore.Load(modelID)
	if err != nil {
		return err
	}

	model.Status = "deployed"
	now := time.Now()
	model.DeployedAt = &now
	model.UpdatedAt = now

	return s.modelStore.Save(model)
}

// UndeployModel undeploys a model
func (s *Service) UndeployModel(modelID string) error {
	model, err := s.modelStore.Load(modelID)
	if err != nil {
		return err
	}

	model.Status = "ready"
	model.UpdatedAt = time.Now()

	return s.modelStore.Save(model)
}

// DeleteModel deletes a model
func (s *Service) DeleteModel(modelID string) error {
	return s.modelStore.Delete(modelID)
}

// RunBacktestRequest represents a backtest request
type RunBacktestRequest struct {
	ModelID        string    `json:"model_id" binding:"required"`
	Symbol         string    `json:"symbol" binding:"required"`
	Timeframe      string    `json:"timeframe" default:"1h"`
	StartTime      time.Time `json:"start_time" binding:"required"`
	EndTime        time.Time `json:"end_time" binding:"required"`
	InitialCapital float64   `json:"initial_capital" default:"10000"`
}

// RunBacktest runs a backtest
func (s *Service) RunBacktest(ctx context.Context, req *RunBacktestRequest) (*BacktestResult, error) {
	config := &BacktestConfig{
		ModelID:        req.ModelID,
		Symbol:         req.Symbol,
		Timeframe:      req.Timeframe,
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
		InitialCapital: req.InitialCapital,
	}

	return s.trainer.Backtest(ctx, req.ModelID, config)
}

// PredictRequest represents a prediction request
type PredictRequest struct {
	ModelID string   `json:"model_id" binding:"required"`
	State   *State   `json:"state" binding:"required"`
}

// PredictResponse represents a prediction response
type PredictResponse struct {
	Action      Action             `json:"action"`
	Confidence  float64            `json:"confidence"`
	Value       float64            `json:"value"`
	Probabilities map[Action]float64 `json:"probabilities,omitempty"`
}

// Predict makes a prediction using a deployed model
func (s *Service) Predict(ctx context.Context, req *PredictRequest) (*PredictResponse, error) {
	// Load model
	model, err := s.modelStore.Load(req.ModelID)
	if err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}

	if model.Status != "deployed" {
		return nil, fmt.Errorf("model is not deployed")
	}

	// Convert state to vector
	stateVector := s.stateToVector(req.State)

	// Create agent
	agent, err := s.createAgentFromModel(model)
	if err != nil {
		return nil, err
	}

	// Get action
	action := agent.SelectAction(stateVector)

	// Get probabilities if PPO
	response := &PredictResponse{
		Action: action,
	}

	if ppoAgent, ok := agent.(*PPOAgent); ok {
		probs, value := ppoAgent.PolicyNetwork.Forward(stateVector)
		response.Value = value
		response.Probabilities = make(map[Action]float64)
		for i, p := range probs {
			response.Probabilities[Action(i)] = p
		}
		response.Confidence = probs[int(action)]
	}

	return response, nil
}

// stateToVector converts a State to a vector
func (s *Service) stateToVector(state *State) []float64 {
	// Normalize price history
	basePrice := state.Price
	if basePrice == 0 {
		basePrice = 1
	}

	vector := make([]float64, 0, 35)

	// Price history (normalized)
	for _, price := range state.PriceHistory {
		vector = append(vector, price/basePrice-1)
	}

	// Technical indicators
	vector = append(vector, state.TechnicalIndicators["price_change"])
	vector = append(vector, state.TechnicalIndicators["sma_5"]/basePrice-1)
	vector = append(vector, state.TechnicalIndicators["sma_10"]/basePrice-1)
	vector = append(vector, state.TechnicalIndicators["sma_20"]/basePrice-1)
	vector = append(vector, state.TechnicalIndicators["rsi"]/100)
	vector = append(vector, state.TechnicalIndicators["volatility"])
	vector = append(vector, state.TechnicalIndicators["volume_sma"])
	vector = append(vector, state.TechnicalIndicators["price_position"])

	// Position info
	vector = append(vector, state.Position)
	vector = append(vector, state.PositionValue/state.Balance)
	vector = append(vector, state.UnrealizedPnL/state.Balance)
	vector = append(vector, state.RealizedPnL/state.Balance)

	// Balance info
	vector = append(vector, state.Balance/10000) // Normalized to typical initial balance

	// Pad to 35 elements
	for len(vector) < 35 {
		vector = append(vector, 0)
	}

	return vector
}

// createAgentFromModel creates an agent from a saved model
func (s *Service) createAgentFromModel(model *Model) (Agent, error) {
	switch model.Algorithm {
	case "ppo":
		return NewPPOAgent(35, 4, DefaultPPOConfig()), nil
	case "dqn":
		return NewDQNAgent(35, 4, DefaultDQNConfig()), nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", model.Algorithm)
	}
}

// FinancialMarketDataProvider adapts financial market data provider
type FinancialMarketDataProvider struct {
	provider market.DataProvider
}

// NewFinancialMarketDataProvider creates a new financial market data provider
func NewFinancialMarketDataProvider(provider market.DataProvider) *FinancialMarketDataProvider {
	return &FinancialMarketDataProvider{provider: provider}
}

// GetKlines gets kline data
func (p *FinancialMarketDataProvider) GetKlines(symbol, timeframe string, start, end time.Time) ([]MarketDataPoint, error) {
	ctx := context.Background()

	// Calculate limit based on timeframe
	duration := end.Sub(start)
	var limit int
	switch timeframe {
	case "1m":
		limit = int(duration.Minutes())
	case "5m":
		limit = int(duration.Minutes() / 5)
	case "15m":
		limit = int(duration.Minutes() / 15)
	case "1h":
		limit = int(duration.Hours())
	case "4h":
		limit = int(duration.Hours() / 4)
	case "1d":
		limit = int(duration.Hours() / 24)
	default:
		limit = 1000
	}

	if limit > 1000 {
		limit = 1000
	}
	if limit < 100 {
		limit = 100
	}

	klines, err := p.provider.GetKlines(ctx, symbol, timeframe, limit)
	if err != nil {
		return nil, err
	}

	// Convert to MarketDataPoint
	points := make([]MarketDataPoint, len(klines))
	for i, k := range klines {
		points[i] = MarketDataPoint{
			Symbol:    symbol,
			Open:      k.Open,
			High:      k.High,
			Low:       k.Low,
			Close:     k.Close,
			Volume:    k.Volume,
			Timestamp: time.Unix(k.Timestamp, 0),
		}
	}

	return points, nil
}

// ConvertToFinancialBacktestResult converts RL backtest result to financial domain result
func ConvertToFinancialBacktestResult(result *BacktestResult) *domain.BacktestResult {
	return &domain.BacktestResult{
		ID:               result.ID,
		StrategyID:       result.ModelID,
		Symbol:           result.Symbol,
		Timeframe:        result.Timeframe,
		StartTime:        result.StartTime,
		EndTime:          result.EndTime,
		InitialCapital:   fmt.Sprintf("%.8f", result.InitialCapital),
		FinalEquity:      fmt.Sprintf("%.8f", result.FinalEquity),
		TotalReturn:      fmt.Sprintf("%.8f", result.TotalReturn),
		AnnualizedReturn: fmt.Sprintf("%.8f", result.AnnualizedReturn),
		SharpeRatio:      fmt.Sprintf("%.4f", result.SharpeRatio),
		MaxDrawdown:      fmt.Sprintf("%.8f", result.MaxDrawdown),
		WinRate:          fmt.Sprintf("%.4f", result.WinRate),
		ProfitFactor:     fmt.Sprintf("%.4f", result.ProfitFactor),
		TotalTrades:      result.TotalTrades,
		WinningTrades:    result.WinningTrades,
		LosingTrades:     result.LosingTrades,
		AvgTradeReturn:   fmt.Sprintf("%.8f", result.AvgTradeReturn),
		CreatedAt:        result.CreatedAt,
	}
}
