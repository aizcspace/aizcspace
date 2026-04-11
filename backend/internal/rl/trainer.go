package rl

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"
)

// Trainer handles RL model training
type Trainer struct {
	mu          sync.RWMutex
	jobs        map[string]*TrainingJob
	envFactory  EnvironmentFactory
	modelStore  ModelStore
}

// TrainingJob represents a training job
type TrainingJob struct {
	ID            string
	Config        *TrainingConfig
	Status        *TrainingStatus
	Agent         Agent
	Environment   *TradingEnv
	StopCh        chan struct{}
	DoneCh        chan error
}

// EnvironmentFactory creates trading environments
type EnvironmentFactory interface {
	Create(config *TrainingConfig) (*TradingEnv, error)
}

// ModelStore handles model persistence
type ModelStore interface {
	Save(model *Model) error
	Load(id string) (*Model, error)
	List() ([]*Model, error)
	Delete(id string) error
}

// NewTrainer creates a new trainer
func NewTrainer(envFactory EnvironmentFactory, modelStore ModelStore) *Trainer {
	return &Trainer{
		jobs:       make(map[string]*TrainingJob),
		envFactory: envFactory,
		modelStore: modelStore,
	}
}

// StartTraining starts a new training job
func (t *Trainer) StartTraining(ctx context.Context, config *TrainingConfig) (*TrainingStatus, error) {
	// Validate config
	if err := t.validateConfig(config); err != nil {
		return nil, err
	}

	// Create training job
	jobID := generateTrainingID()
	job := &TrainingJob{
		ID:     jobID,
		Config: config,
		Status: &TrainingStatus{
			ID:             jobID,
			Status:         "pending",
			Progress:       0,
			CurrentEpisode: 0,
			TotalEpisodes:  config.Episodes,
			Metrics:        make(map[string]interface{}),
			StartedAt:      time.Now(),
		},
		StopCh: make(chan struct{}),
		DoneCh: make(chan error, 1),
	}

	// Create environment
	env, err := t.envFactory.Create(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create environment: %w", err)
	}
	job.Environment = env

	// Create agent based on algorithm
	agent, err := t.createAgent(config, env)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}
	job.Agent = agent

	// Store job
	t.mu.Lock()
	t.jobs[jobID] = job
	t.mu.Unlock()

	// Start training in background
	go t.runTraining(ctx, job)

	return job.Status, nil
}

// GetTrainingStatus gets the status of a training job
func (t *Trainer) GetTrainingStatus(jobID string) (*TrainingStatus, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	job, ok := t.jobs[jobID]
	if !ok {
		return nil, fmt.Errorf("training job not found: %s", jobID)
	}

	return job.Status, nil
}

// StopTraining stops a training job
func (t *Trainer) StopTraining(jobID string) error {
	t.mu.RLock()
	job, ok := t.jobs[jobID]
	t.mu.RUnlock()

	if !ok {
		return fmt.Errorf("training job not found: %s", jobID)
	}

	close(job.StopCh)

	// Wait for job to finish
	select {
	case <-job.DoneCh:
		return nil
	case <-time.After(30 * time.Second):
		return fmt.Errorf("timeout waiting for training job to stop")
	}
}

// ListTrainingJobs lists all training jobs
func (t *Trainer) ListTrainingJobs() []*TrainingStatus {
	t.mu.RLock()
	defer t.mu.RUnlock()

	statuses := make([]*TrainingStatus, 0, len(t.jobs))
	for _, job := range t.jobs {
		statuses = append(statuses, job.Status)
	}

	return statuses
}

// runTraining runs the training loop
func (t *Trainer) runTraining(ctx context.Context, job *TrainingJob) {
	defer close(job.DoneCh)

	job.Status.Status = "running"

	// Training loop
	for episode := 0; episode < job.Config.Episodes; episode++ {
		select {
		case <-ctx.Done():
			job.Status.Status = "cancelled"
			job.Status.Error = "context cancelled"
			return
		case <-job.StopCh:
			job.Status.Status = "stopped"
			return
		default:
		}

		// Run one episode
		episodeReward, err := t.runEpisode(job)
		if err != nil {
			job.Status.Status = "failed"
			job.Status.Error = err.Error()
			return
		}

		// Update status
		job.Status.CurrentEpisode = episode + 1
		job.Status.Progress = float64(episode+1) / float64(job.Config.Episodes) * 100
		job.Status.CurrentReward = episodeReward

		// Update average reward
		if episode == 0 {
			job.Status.AvgReward = episodeReward
		} else {
			job.Status.AvgReward = job.Status.AvgReward*0.95 + episodeReward*0.05
		}

		// Update metrics
		job.Status.Metrics["episode_reward"] = episodeReward
		job.Status.Metrics["avg_reward"] = job.Status.AvgReward
		job.Status.Metrics["progress_pct"] = job.Status.Progress
	}

	// Training completed
	job.Status.Status = "completed"
	now := time.Now()
	job.Status.CompletedAt = &now

	// Save model
	if err := t.saveModel(job); err != nil {
		job.Status.Error = fmt.Sprintf("failed to save model: %v", err)
	}
}

// runEpisode runs a single training episode
func (t *Trainer) runEpisode(job *TrainingJob) (float64, error) {
	// Reset environment
	_ = job.Environment.Reset()
	done := false
	totalReward := 0.0
	experiences := []*Experience{}

	for !done {
		// Get state vector
		stateVector := job.Environment.GetStateVector()

		// Select action
		var action Action
		var logProb, value float64

		switch agent := job.Agent.(type) {
		case *PPOAgent:
			action, logProb, value = agent.SelectActionWithProb(stateVector)
		default:
			action = agent.SelectAction(stateVector)
		}

		// Execute action
		_, reward, done := job.Environment.Step(action)

		// Store experience
		exp := &Experience{
			State:     stateVector,
			Action:    action,
			Reward:    reward,
			NextState: job.Environment.GetStateVector(),
			Done:      done,
		}

		// Add PPO-specific data
		if ppoAgent, ok := job.Agent.(*PPOAgent); ok {
			ppoAgent.StoreExperience(&PPOExperience{
				State:     stateVector,
				Action:    int(action),
				Reward:    reward,
				NextState: job.Environment.GetStateVector(),
				Done:      done,
				Value:     value,
				LogProb:   logProb,
			})
		}

		experiences = append(experiences, exp)
		totalReward += reward

		// Add to replay buffer for DQN
		if dqnAgent, ok := job.Agent.(*DQNAgent); ok {
			dqnAgent.StoreExperience(exp)
		}
	}

	// Train agent
	if len(experiences) > 0 {
		if err := job.Agent.Train(experiences); err != nil {
			return totalReward, fmt.Errorf("training failed: %w", err)
		}
	}

	return totalReward, nil
}

// createAgent creates an agent based on algorithm
func (t *Trainer) createAgent(config *TrainingConfig, env *TradingEnv) (Agent, error) {
	stateSize := env.GetStateSize()
	actionSize := env.GetActionSize()

	switch config.Algorithm {
	case "ppo":
		ppoConfig := DefaultPPOConfig()
		if config.LearningRate > 0 {
			ppoConfig.LearningRate = config.LearningRate
		}
		if config.Gamma > 0 {
			ppoConfig.Gamma = config.Gamma
		}
		if config.BatchSize > 0 {
			ppoConfig.BatchSize = config.BatchSize
		}
		return NewPPOAgent(stateSize, actionSize, ppoConfig), nil

	case "dqn":
		dqnConfig := DefaultDQNConfig()
		if config.LearningRate > 0 {
			dqnConfig.LearningRate = config.LearningRate
		}
		if config.Gamma > 0 {
			dqnConfig.Gamma = config.Gamma
		}
		if config.BatchSize > 0 {
			dqnConfig.BatchSize = config.BatchSize
		}
		return NewDQNAgent(stateSize, actionSize, dqnConfig), nil

	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", config.Algorithm)
	}
}

// saveModel saves the trained model
func (t *Trainer) saveModel(job *TrainingJob) error {
	model := &Model{
		ID:        generateModelID(),
		Name:      fmt.Sprintf("%s_%s_%s", job.Config.Algorithm, job.Config.Symbol, time.Now().Format("20060102")),
		Algorithm: job.Config.Algorithm,
		Version:   "1.0.0",
		Status:    "ready",
		Config:    job.Config,
		Metrics: map[string]interface{}{
			"final_reward": job.Status.AvgReward,
			"episodes":     job.Status.CurrentEpisode,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return t.modelStore.Save(model)
}

// validateConfig validates training configuration
func (t *Trainer) validateConfig(config *TrainingConfig) error {
	if config.Algorithm == "" {
		return fmt.Errorf("algorithm is required")
	}
	if config.Symbol == "" {
		return fmt.Errorf("symbol is required")
	}
	if config.Episodes <= 0 {
		config.Episodes = 1000
	}
	if config.InitialBalance <= 0 {
		config.InitialBalance = 10000
	}
	return nil
}

// generateTrainingID generates a unique training ID
func generateTrainingID() string {
	return fmt.Sprintf("train_%d", time.Now().UnixNano())
}

// generateModelID generates a unique model ID
func generateModelID() string {
	return fmt.Sprintf("model_%d", time.Now().UnixNano())
}

// SimpleEnvironmentFactory is a simple environment factory implementation
type SimpleEnvironmentFactory struct {
	dataProvider MarketDataProvider
}

// MarketDataProvider provides market data
type MarketDataProvider interface {
	GetKlines(symbol, timeframe string, start, end time.Time) ([]MarketDataPoint, error)
}

// NewSimpleEnvironmentFactory creates a new simple environment factory
func NewSimpleEnvironmentFactory(dataProvider MarketDataProvider) *SimpleEnvironmentFactory {
	return &SimpleEnvironmentFactory{dataProvider: dataProvider}
}

// Create creates a trading environment
func (f *SimpleEnvironmentFactory) Create(config *TrainingConfig) (*TradingEnv, error) {
	// Get market data
	marketData, err := f.dataProvider.GetKlines(config.Symbol, config.Timeframe, config.StartDate, config.EndDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get market data: %w", err)
	}

	if len(marketData) == 0 {
		return nil, fmt.Errorf("no market data available")
	}

	envConfig := &EnvConfig{
		InitialBalance: config.InitialBalance,
		Symbol:         config.Symbol,
		FeeRate:        0.001,
		Slippage:       0.0005,
		MaxPosition:    1.0,
		HistoryLength:  20,
	}

	env := NewTradingEnv(envConfig, marketData)
	if err := env.Validate(); err != nil {
		return nil, err
	}

	return env, nil
}

// InMemoryModelStore is an in-memory model store implementation
type InMemoryModelStore struct {
	mu     sync.RWMutex
	models map[string]*Model
}

// NewInMemoryModelStore creates a new in-memory model store
func NewInMemoryModelStore() *InMemoryModelStore {
	return &InMemoryModelStore{
		models: make(map[string]*Model),
	}
}

// Save saves a model
func (s *InMemoryModelStore) Save(model *Model) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.models[model.ID] = model
	return nil
}

// Load loads a model
func (s *InMemoryModelStore) Load(id string) (*Model, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	model, ok := s.models[id]
	if !ok {
		return nil, fmt.Errorf("model not found: %s", id)
	}

	return model, nil
}

// List lists all models
func (s *InMemoryModelStore) List() ([]*Model, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	models := make([]*Model, 0, len(s.models))
	for _, model := range s.models {
		models = append(models, model)
	}

	return models, nil
}

// Delete deletes a model
func (s *InMemoryModelStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.models, id)
	return nil
}

// Backtest runs a backtest with a trained model
func (t *Trainer) Backtest(ctx context.Context, modelID string, config *BacktestConfig) (*BacktestResult, error) {
	// Load model
	model, err := t.modelStore.Load(modelID)
	if err != nil {
		return nil, fmt.Errorf("failed to load model: %w", err)
	}

	// Create environment for backtest
	env, err := t.envFactory.Create(&TrainingConfig{
		Symbol:    config.Symbol,
		Timeframe: config.Timeframe,
		StartDate: config.StartTime,
		EndDate:   config.EndTime,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create environment: %w", err)
	}

	// Create agent and load model
	agent, err := t.createAgent(model.Config, env)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	if err := agent.Load(model.Metrics); err != nil {
		return nil, fmt.Errorf("failed to load agent: %w", err)
	}

	// Run backtest
	return t.runBacktest(env, agent, config)
}

// BacktestConfig represents backtest configuration
type BacktestConfig struct {
	ModelID        string
	Symbol         string
	Timeframe      string
	StartTime      time.Time
	EndTime        time.Time
	InitialCapital float64
}

// runBacktest runs the backtest
func (t *Trainer) runBacktest(env *TradingEnv, agent Agent, config *BacktestConfig) (*BacktestResult, error) {
	_ = env.Reset()
	done := false

	trades := []Trade{}
	equityCurve := []float64{}

	for !done {
		stateVector := env.GetStateVector()
		action := agent.SelectAction(stateVector)

		_, _, isDone := env.Step(action)
		done = isDone

		// Record equity
		equityCurve = append(equityCurve, env.getTotalEquity())
	}

	// Collect trades
	trades = env.TradeHistory

	// Calculate metrics
	result := &BacktestResult{
		ID:             generateBacktestID(),
		ModelID:        config.ModelID,
		Symbol:         config.Symbol,
		Timeframe:      config.Timeframe,
		StartTime:      config.StartTime,
		EndTime:        config.EndTime,
		InitialCapital: config.InitialCapital,
		FinalEquity:    env.getTotalEquity(),
		TotalTrades:    len(trades),
		Trades:         trades,
		EquityCurve:    equityCurve,
		CreatedAt:      time.Now(),
	}

	// Calculate returns
	if config.InitialCapital > 0 {
		result.TotalReturn = (result.FinalEquity - config.InitialCapital) / config.InitialCapital * 100
	}

	// Calculate win rate
	winningTrades := 0
	totalPnL := 0.0
	grossProfit := 0.0
	grossLoss := 0.0

	for _, trade := range trades {
		if trade.PnL > 0 {
			winningTrades++
			grossProfit += trade.PnL
		} else {
			grossLoss += math.Abs(trade.PnL)
		}
		totalPnL += trade.PnL
	}

	result.WinningTrades = winningTrades
	result.LosingTrades = len(trades) - winningTrades
	if len(trades) > 0 {
		result.WinRate = float64(winningTrades) / float64(len(trades)) * 100
		result.AvgTradeReturn = totalPnL / float64(len(trades))
	}

	// Calculate profit factor
	if grossLoss > 0 {
		result.ProfitFactor = grossProfit / grossLoss
	}

	// Calculate max drawdown
	result.MaxDrawdown = calculateMaxDrawdown(equityCurve)

	// Calculate Sharpe ratio (simplified)
	result.SharpeRatio = calculateSharpeRatio(equityCurve)

	// Calculate annualized return
	days := config.EndTime.Sub(config.StartTime).Hours() / 24
	if days > 0 {
		result.AnnualizedReturn = result.TotalReturn * (365.0 / days)
	}

	return result, nil
}

// generateBacktestID generates a unique backtest ID
func generateBacktestID() string {
	return fmt.Sprintf("backtest_%d", time.Now().UnixNano())
}

// calculateMaxDrawdown calculates maximum drawdown
func calculateMaxDrawdown(equityCurve []float64) float64 {
	if len(equityCurve) == 0 {
		return 0
	}

	maxDrawdown := 0.0
	peak := equityCurve[0]

	for _, equity := range equityCurve {
		if equity > peak {
			peak = equity
		}
		if peak > 0 {
			drawdown := (peak - equity) / peak
			if drawdown > maxDrawdown {
				maxDrawdown = drawdown
			}
		}
	}

	return maxDrawdown * 100
}

// calculateSharpeRatio calculates Sharpe ratio (simplified)
func calculateSharpeRatio(equityCurve []float64) float64 {
	if len(equityCurve) < 2 {
		return 0
	}

	// Calculate returns
	returns := make([]float64, len(equityCurve)-1)
	for i := 1; i < len(equityCurve); i++ {
		returns[i-1] = (equityCurve[i] - equityCurve[i-1]) / equityCurve[i-1]
	}

	// Calculate mean return
	meanReturn := 0.0
	for _, r := range returns {
		meanReturn += r
	}
	meanReturn /= float64(len(returns))

	// Calculate standard deviation
	variance := 0.0
	for _, r := range returns {
		diff := r - meanReturn
		variance += diff * diff
	}
	stdDev := math.Sqrt(variance / float64(len(returns)))

	if stdDev == 0 {
		return 0
	}

	// Annualized Sharpe ratio (assuming daily returns)
	return (meanReturn * 252) / (stdDev * math.Sqrt(252))
}
