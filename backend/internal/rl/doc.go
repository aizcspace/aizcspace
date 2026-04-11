// Package rl provides reinforcement learning capabilities for GAAS Platform.
//
// Overview
//
// The RL module implements state-of-the-art reinforcement learning algorithms
// for automated trading strategy optimization. It supports:
//
//   - PPO (Proximal Policy Optimization)
//   - DQN (Deep Q-Network)
//   - Custom trading environments
//   - Backtesting integration
//   - Model deployment and inference
//
// Architecture
//
// The module follows a layered architecture:
//
//   - Types: Core data structures (State, Action, Experience, etc.)
//   - Environment: TradingEnv implements the trading simulation
//   - Network: Neural network implementations for policy and value functions
//   - Agent: RL agent implementations (PPOAgent, DQNAgent)
//   - Trainer: Training job management and distributed training support
//   - Service: Business logic and integration layer
//   - Handler: HTTP API handlers
//
// Trading Environment
//
// The TradingEnv simulates a trading environment with:
//   - Realistic market data (OHLCV)
//   - Transaction costs (fees, slippage)
//   - Position management
//   - Technical indicators (SMA, RSI, volatility)
//   - Reward calculation based on portfolio returns
//
// Example:
//
//	config := &rl.EnvConfig{
//	    InitialBalance: 10000,
//	    Symbol:         "BTC/USDT",
//	    FeeRate:        0.001,
//	    Slippage:       0.0005,
//	}
//	env := rl.NewTradingEnv(config, marketData)
//	state := env.Reset()
//	nextState, reward, done := env.Step(rl.ActionBuy)
//
// RL Algorithms
//
// PPO (Proximal Policy Optimization):
//   - On-policy actor-critic algorithm
//   - Stable and sample efficient
//   - Suitable for continuous and discrete action spaces
//
// DQN (Deep Q-Network):
//   - Off-policy value-based algorithm
//   - Experience replay for sample efficiency
//   - Target network for stability
//
// Example:
//
//	// PPO Agent
//	ppoConfig := rl.DefaultPPOConfig()
//	ppoConfig.LearningRate = 0.0003
//	ppoConfig.Gamma = 0.99
//	agent := rl.NewPPOAgent(stateSize, actionSize, ppoConfig)
//
//	// Training
//	for episode := 0; episode < episodes; episode++ {
//	    state := env.Reset()
//	    done := false
//	    for !done {
//	        action, logProb, value := agent.SelectActionWithProb(state)
//	        nextState, reward, done := env.Step(action)
//	        agent.StoreExperience(&rl.PPOExperience{
//	            State: state, Action: int(action), Reward: reward,
//	            NextState: nextState, Done: done, Value: value, LogProb: logProb,
//	        })
//	        state = nextState
//	    }
//	    agent.Train(experiences)
//	}
//
// Integration with Financial Module
//
// The RL module integrates with the financial module for:
//   - Market data retrieval
//   - Backtest result conversion
//   - Strategy deployment
//
// Example:
//
//	// Convert RL backtest result to financial domain
//	rlResult := &rl.BacktestResult{...}
//	financialResult := rl.ConvertToFinancialBacktestResult(rlResult)
//
// API Usage
//
// Register routes:
//
//	rlModule := rl.NewModule(marketProvider)
//	rlModule.Handler.RegisterRoutes(apiGroup)
//
// Start training:
//
//	POST /api/v1/rl/train
//	{
//	    "algorithm": "ppo",
//	    "symbol": "BTC/USDT",
//	    "timeframe": "1h",
//	    "episodes": 1000,
//	    "initial_balance": 10000,
//	    "learning_rate": 0.0003,
//	    "gamma": 0.99
//	}
//
// Run backtest:
//
//	POST /api/v1/rl/backtest
//	{
//	    "model_id": "model_xxx",
//	    "symbol": "BTC/USDT",
//	    "timeframe": "1h",
//	    "start_time": "2024-01-01T00:00:00Z",
//	    "end_time": "2024-06-01T00:00:00Z",
//	    "initial_capital": 10000
//	}
//
// Make prediction:
//
//	POST /api/v1/rl/predict
//	{
//	    "model_id": "model_xxx",
//	    "state": {
//	        "price": 65000,
//	        "balance": 10000,
//	        "position": 0.5,
//	        "price_history": [64000, 64500, 65000],
//	        "technical_indicators": {
//	            "rsi": 65.5,
//	            "sma_20": 64800
//	        }
//	    }
//	}
//
// Testing
//
// Run tests:
//
//	go test ./internal/rl/... -v
//
// Run with coverage:
//
//	go test ./internal/rl/... -cover
//
// References
//
//   - PPO: https://arxiv.org/abs/1707.06347
//   - DQN: https://arxiv.org/abs/1312.5602
//   - FinRL: https://github.com/AI4Finance-Foundation/FinRL
//   - ElegantRL: https://github.com/AI4Finance-Foundation/ElegantRL
//
package rl
