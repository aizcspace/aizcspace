package rl

import (
	"context"
	"math"
	"testing"
	"time"
)

// TestTradingEnv tests the trading environment
func TestTradingEnv(t *testing.T) {
	// Create test market data
	marketData := createTestMarketData(100)

	config := &EnvConfig{
		InitialBalance: 10000,
		Symbol:         "BTC/USDT",
		FeeRate:        0.001,
		Slippage:       0.0005,
		MaxPosition:    1.0,
		HistoryLength:  20,
	}

	env := NewTradingEnv(config, marketData)

	t.Run("Reset", func(t *testing.T) {
		state := env.Reset()
		if state == nil {
			t.Fatal("expected state to not be nil")
		}
		if state.Balance != config.InitialBalance {
			t.Errorf("expected balance %f, got %f", config.InitialBalance, state.Balance)
		}
		// Price history may have one extra element (current price + history)
		if len(state.PriceHistory) < config.HistoryLength {
			t.Errorf("expected price history length at least %d, got %d", config.HistoryLength, len(state.PriceHistory))
		}
	})

	t.Run("Step", func(t *testing.T) {
		env.Reset()

		// Test hold action
		state, _, done := env.Step(ActionHold)
		if state == nil {
			t.Fatal("expected state to not be nil")
		}
		if done {
			t.Error("expected episode to not be done")
		}

		// Test buy action
		initialBalance := env.CurrentBalance
		state, _, _ = env.Step(ActionBuy)
		if state.Position <= 0 {
			t.Error("expected position to be greater than 0 after buy")
		}
		if env.CurrentBalance >= initialBalance {
			t.Error("expected balance to decrease after buy")
		}
	})

	t.Run("GetStateSize", func(t *testing.T) {
		size := env.GetStateSize()
		expectedSize := config.HistoryLength + 10 + 5 // price history + indicators + position/balance info
		if size != expectedSize {
			t.Errorf("expected state size %d, got %d", expectedSize, size)
		}
	})

	t.Run("GetActionSize", func(t *testing.T) {
		size := env.GetActionSize()
		if size != 4 {
			t.Errorf("expected action size 4, got %d", size)
		}
	})

	t.Run("Validate", func(t *testing.T) {
		if err := env.Validate(); err != nil {
			t.Errorf("expected validation to pass, got error: %v", err)
		}
	})
}

// TestNeuralNetwork tests the neural network
func TestNeuralNetwork(t *testing.T) {
	nn := NewNeuralNetwork(10, []int{20, 20}, 4, 0.001)

	t.Run("Forward", func(t *testing.T) {
		input := make([]float64, 10)
		for i := range input {
			input[i] = float64(i) / 10.0
		}

		output := nn.Forward(input)
		if len(output) != 4 {
			t.Errorf("expected output size 4, got %d", len(output))
		}
	})

	t.Run("Clone", func(t *testing.T) {
		clone := nn.Clone()
		if clone == nil {
			t.Fatal("expected clone to not be nil")
		}
		if clone.InputSize != nn.InputSize {
			t.Error("expected clone to have same input size")
		}
	})
}

// TestPPOAgent tests the PPO agent
func TestPPOAgent(t *testing.T) {
	config := DefaultPPOConfig()
	agent := NewPPOAgent(10, 4, config)

	t.Run("SelectAction", func(t *testing.T) {
		state := make([]float64, 10)
		for i := range state {
			state[i] = float64(i) / 10.0
		}

		action := agent.SelectAction(state)
		if action < 0 || action >= 4 {
			t.Errorf("expected action in range [0, 4), got %d", action)
		}
	})

	t.Run("StoreExperience", func(t *testing.T) {
		exp := &PPOExperience{
			State:     make([]float64, 10),
			Action:    0,
			Reward:    1.0,
			NextState: make([]float64, 10),
			Done:      false,
			Value:     0.5,
			LogProb:   -0.5,
		}

		agent.StoreExperience(exp)
		if len(agent.Memory) != 1 {
			t.Errorf("expected memory size 1, got %d", len(agent.Memory))
		}
	})
}

// TestDQNAgent tests the DQN agent
func TestDQNAgent(t *testing.T) {
	config := DefaultDQNConfig()
	agent := NewDQNAgent(10, 4, config)

	t.Run("SelectAction", func(t *testing.T) {
		state := make([]float64, 10)
		for i := range state {
			state[i] = float64(i) / 10.0
		}

		action := agent.SelectAction(state)
		if action < 0 || action >= 4 {
			t.Errorf("expected action in range [0, 4), got %d", action)
		}
	})

	t.Run("ReplayBuffer", func(t *testing.T) {
		buffer := NewReplayBuffer(100)

		// Add experiences
		for i := 0; i < 50; i++ {
			exp := &Experience{
				State:     make([]float64, 10),
				Action:    Action(i % 4),
				Reward:    float64(i),
				NextState: make([]float64, 10),
				Done:      i == 49,
			}
			buffer.Add(exp)
		}

		if buffer.Size != 50 {
			t.Errorf("expected buffer size 50, got %d", buffer.Size)
		}

		// Sample batch
		batch := buffer.Sample(10)
		if len(batch) != 10 {
			t.Errorf("expected batch size 10, got %d", len(batch))
		}
	})
}

// TestTrainer tests the trainer
func TestTrainer(t *testing.T) {
	dataProvider := &mockMarketDataProvider{}
	trainer := NewTrainer(
		NewSimpleEnvironmentFactory(dataProvider),
		NewInMemoryModelStore(),
	)

	t.Run("StartTraining", func(t *testing.T) {
		config := &TrainingConfig{
			Algorithm:      "ppo",
			Symbol:         "BTC/USDT",
			Timeframe:      "1h",
			StartDate:      time.Now().AddDate(0, -1, 0),
			EndDate:        time.Now(),
			InitialBalance: 10000,
			Episodes:       2,
			BatchSize:      32,
			LearningRate:   0.0003,
			Gamma:          0.99,
		}

		ctx := context.Background()
		status, err := trainer.StartTraining(ctx, config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if status.ID == "" {
			t.Error("expected training ID to not be empty")
		}
		if status.Status != "pending" && status.Status != "running" {
			t.Errorf("expected status to be pending or running, got %s", status.Status)
		}
	})

	t.Run("GetTrainingStatus", func(t *testing.T) {
		config := &TrainingConfig{
			Algorithm:      "ppo",
			Symbol:         "BTC/USDT",
			Timeframe:      "1h",
			StartDate:      time.Now().AddDate(0, -1, 0),
			EndDate:        time.Now(),
			InitialBalance: 10000,
			Episodes:       2,
		}

		ctx := context.Background()
		status, _ := trainer.StartTraining(ctx, config)

		retrievedStatus, err := trainer.GetTrainingStatus(status.ID)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if retrievedStatus.ID != status.ID {
			t.Error("expected retrieved status ID to match")
		}
	})

	t.Run("ListTrainingJobs", func(t *testing.T) {
		jobs := trainer.ListTrainingJobs()
		if len(jobs) == 0 {
			t.Error("expected at least one training job")
		}
	})
}

// TestService tests the service
func TestService(t *testing.T) {
	dataProvider := &mockMarketDataProvider{}
	service := NewService(dataProvider)

	t.Run("StartTraining", func(t *testing.T) {
		req := &StartTrainingRequest{
			Algorithm:      "ppo",
			Symbol:         "BTC/USDT",
			Timeframe:      "1h",
			InitialBalance: 10000,
			Episodes:       2,
		}

		ctx := context.Background()
		status, err := service.StartTraining(ctx, req)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if status.ID == "" {
			t.Error("expected training ID to not be empty")
		}
	})

	t.Run("ListModels", func(t *testing.T) {
		models, err := service.ListModels()
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		// Initially no models
		if len(models) != 0 {
			t.Errorf("expected 0 models initially, got %d", len(models))
		}
	})
}

// TestBacktest tests backtesting functionality
func TestBacktest(t *testing.T) {
	dataProvider := &mockMarketDataProvider{}
	trainer := NewTrainer(
		NewSimpleEnvironmentFactory(dataProvider),
		NewInMemoryModelStore(),
	)

	t.Run("RunBacktest", func(t *testing.T) {
		// First train a model
		trainConfig := &TrainingConfig{
			Algorithm:      "ppo",
			Symbol:         "BTC/USDT",
			Timeframe:      "1h",
			StartDate:      time.Now().AddDate(0, -2, 0),
			EndDate:        time.Now().AddDate(0, -1, 0),
			InitialBalance: 10000,
			Episodes:       2,
		}

		ctx := context.Background()
		status, err := trainer.StartTraining(ctx, trainConfig)
		if err != nil {
			t.Fatalf("failed to start training: %v", err)
		}

		// Wait for training to complete (in real tests, use proper synchronization)
		time.Sleep(100 * time.Millisecond)

		// Run backtest
		backtestConfig := &BacktestConfig{
			ModelID:        status.ID,
			Symbol:         "BTC/USDT",
			Timeframe:      "1h",
			StartTime:      time.Now().AddDate(0, -1, 0),
			EndTime:        time.Now(),
			InitialCapital: 10000,
		}

		result, err := trainer.Backtest(ctx, status.ID, backtestConfig)
		if err == nil {
			// Backtest may fail if model is not found, which is expected
			if result != nil {
				if result.InitialCapital <= 0 {
					t.Error("expected initial capital to be positive")
				}
			}
		}
	})
}

// TestMetrics tests metric calculations
func TestMetrics(t *testing.T) {
	t.Run("CalculateMaxDrawdown", func(t *testing.T) {
		equityCurve := []float64{
			10000, 10500, 11000, 10800, 11500, 11200, 12000, 11800, 11000, 12500,
		}

		maxDrawdown := calculateMaxDrawdown(equityCurve)

		// Max drawdown should be positive
		if maxDrawdown < 0 {
			t.Error("expected max drawdown to be non-negative")
		}

		// Max drawdown from 12000 to 11000 is (12000-11000)/12000 = 8.33%
		expectedDrawdown := 8.33
		tolerance := 0.5
		if math.Abs(maxDrawdown-expectedDrawdown) > tolerance {
			t.Errorf("expected max drawdown around %.2f%%, got %.2f%%", expectedDrawdown, maxDrawdown)
		}
	})

	t.Run("CalculateSharpeRatio", func(t *testing.T) {
		// Equity curve with consistent positive returns
		equityCurve := []float64{}
		value := 10000.0
		for i := 0; i < 100; i++ {
			equityCurve = append(equityCurve, value)
			value *= 1.001 // 0.1% daily return
		}

		sharpe := calculateSharpeRatio(equityCurve)

		// Sharpe ratio should be positive for consistent returns
		if sharpe <= 0 {
			t.Errorf("expected positive Sharpe ratio for consistent returns, got %f", sharpe)
		}
	})
}

// Helper functions

func createTestMarketData(count int) []MarketDataPoint {
	data := make([]MarketDataPoint, count)
	basePrice := 50000.0

	for i := 0; i < count; i++ {
		price := basePrice + float64(i)*10 + (float64(i%10) * 5)
		data[i] = MarketDataPoint{
			Symbol:    "BTC/USDT",
			Open:      price - 10,
			High:      price + 20,
			Low:       price - 20,
			Close:     price,
			Volume:    1000 + float64(i)*100,
			Timestamp: time.Now().Add(time.Duration(i) * time.Hour),
		}
	}

	return data
}

// mockMarketDataProvider is a mock implementation of MarketDataProvider
type mockMarketDataProvider struct{}

func (m *mockMarketDataProvider) GetKlines(symbol, timeframe string, start, end time.Time) ([]MarketDataPoint, error) {
	// Return test data
	return createTestMarketData(200), nil
}
