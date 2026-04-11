package rl

import (
	"math"
	"math/rand"
)

// Agent interface for RL agents
type Agent interface {
	SelectAction(state []float64) Action
	Train(experiences []*Experience) error
	Save() map[string]interface{}
	Load(data map[string]interface{}) error
}

// PPOAgent implements Proximal Policy Optimization
type PPOAgent struct {
	PolicyNetwork   *PolicyNetwork
	OldPolicy       *PolicyNetwork
	StateSize       int
	ActionSize      int
	LearningRate    float64
	Gamma           float64
	Lambda          float64
	ClipEpsilon     float64
	ValueCoeff      float64
	EntropyCoeff    float64
	MaxGradNorm     float64
	UpdateEpochs    int
	BatchSize       int
	Memory          []*PPOExperience
}

// PPOExperience represents a PPO experience tuple
type PPOExperience struct {
	State      []float64
	Action     int
	Reward     float64
	NextState  []float64
	Done       bool
	Value      float64
	LogProb    float64
}

// NewPPOAgent creates a new PPO agent
func NewPPOAgent(stateSize, actionSize int, config *PPOConfig) *PPOAgent {
	if config == nil {
		config = DefaultPPOConfig()
	}

	policy := NewPolicyNetwork(stateSize, actionSize, config.HiddenSize)

	return &PPOAgent{
		PolicyNetwork: policy,
		OldPolicy:     policy.Clone(),
		StateSize:     stateSize,
		ActionSize:    actionSize,
		LearningRate:  config.LearningRate,
		Gamma:         config.Gamma,
		Lambda:        config.Lambda,
		ClipEpsilon:   config.ClipEpsilon,
		ValueCoeff:    config.ValueCoeff,
		EntropyCoeff:  config.EntropyCoeff,
		MaxGradNorm:   config.MaxGradNorm,
		UpdateEpochs:  config.UpdateEpochs,
		BatchSize:     config.BatchSize,
		Memory:        []*PPOExperience{},
	}
}

// PPOConfig represents PPO configuration
type PPOConfig struct {
	LearningRate float64
	Gamma        float64
	Lambda       float64
	ClipEpsilon  float64
	ValueCoeff   float64
	EntropyCoeff float64
	MaxGradNorm  float64
	UpdateEpochs int
	BatchSize    int
	HiddenSize   int
}

// DefaultPPOConfig returns default PPO configuration
func DefaultPPOConfig() *PPOConfig {
	return &PPOConfig{
		LearningRate: 0.0003,
		Gamma:        0.99,
		Lambda:       0.95,
		ClipEpsilon:  0.2,
		ValueCoeff:   0.5,
		EntropyCoeff: 0.01,
		MaxGradNorm:  0.5,
		UpdateEpochs: 10,
		BatchSize:    64,
		HiddenSize:   256,
	}
}

// SelectAction selects an action using the current policy
func (agent *PPOAgent) SelectAction(state []float64) Action {
	actionProbs, _ := agent.PolicyNetwork.Forward(state)
	action := agent.sampleAction(actionProbs)
	return Action(action)
}

// SelectActionWithProb selects an action and returns probability and value
func (agent *PPOAgent) SelectActionWithProb(state []float64) (Action, float64, float64) {
	actionProbs, value := agent.PolicyNetwork.Forward(state)
	action := agent.sampleAction(actionProbs)
	logProb := math.Log(actionProbs[action] + 1e-10)
	return Action(action), logProb, value
}

// sampleAction samples an action from probability distribution
func (agent *PPOAgent) sampleAction(probs []float64) int {
	r := rand.Float64()
	cumsum := 0.0
	for i, p := range probs {
		cumsum += p
		if r <= cumsum {
			return i
		}
	}
	return len(probs) - 1
}

// StoreExperience stores an experience in memory
func (agent *PPOAgent) StoreExperience(exp *PPOExperience) {
	agent.Memory = append(agent.Memory, exp)
}

// Train trains the agent using collected experiences
func (agent *PPOAgent) Train(experiences []*Experience) error {
	// Convert to PPO experiences - experiences already contain state vectors
	ppoExps := make([]*PPOExperience, len(experiences))
	for i, exp := range experiences {
		// exp.State is already a []float64 (from Environment.GetStateVector())
		stateVector := exp.State
		actionProbs, value := agent.PolicyNetwork.Forward(stateVector)
		action := int(exp.Action)
		logProb := math.Log(actionProbs[action] + 1e-10)

		ppoExps[i] = &PPOExperience{
			State:     stateVector,
			Action:    action,
			Reward:    exp.Reward,
			NextState: exp.NextState,
			Done:      exp.Done,
			Value:     value,
			LogProb:   logProb,
		}
	}

	// Compute advantages and returns
	returns, advantages := agent.computeGAE(ppoExps)

	// Update old policy
	agent.OldPolicy = agent.PolicyNetwork.Clone()

	// Train for multiple epochs
	for epoch := 0; epoch < agent.UpdateEpochs; epoch++ {
		// Shuffle experiences
		shuffled := make([]int, len(ppoExps))
		for i := range shuffled {
			shuffled[i] = i
		}
		rand.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})

		// Mini-batch updates
		for i := 0; i < len(shuffled); i += agent.BatchSize {
			end := i + agent.BatchSize
			if end > len(shuffled) {
				end = len(shuffled)
			}

			batch := shuffled[i:end]
			agent.updateBatch(ppoExps, returns, advantages, batch)
		}
	}

	// Clear memory
	agent.Memory = []*PPOExperience{}

	return nil
}

// computeGAE computes Generalized Advantage Estimation
func (agent *PPOAgent) computeGAE(experiences []*PPOExperience) ([]float64, []float64) {
	returns := make([]float64, len(experiences))
	advantages := make([]float64, len(experiences))

	var nextValue float64 = 0
	var gae float64 = 0

	for i := len(experiences) - 1; i >= 0; i-- {
		exp := experiences[i]

		if exp.Done {
			nextValue = 0
			gae = 0
		}

		// Compute TD error
		delta := exp.Reward + agent.Gamma*nextValue - exp.Value

		// Compute GAE
		gae = delta + agent.Gamma*agent.Lambda*gae
		advantages[i] = gae

		// Compute return
		returns[i] = gae + exp.Value

		nextValue = exp.Value
	}

	// Normalize advantages
	agent.normalizeAdvantages(advantages)

	return returns, advantages
}

// normalizeAdvantages normalizes advantages
func (agent *PPOAgent) normalizeAdvantages(advantages []float64) {
	if len(advantages) == 0 {
		return
	}

	mean := 0.0
	for _, a := range advantages {
		mean += a
	}
	mean /= float64(len(advantages))

	variance := 0.0
	for _, a := range advantages {
		diff := a - mean
		variance += diff * diff
	}
	std := math.Sqrt(variance/float64(len(advantages))) + 1e-8

	for i := range advantages {
		advantages[i] = (advantages[i] - mean) / std
	}
}

// updateBatch updates the policy using a mini-batch
func (agent *PPOAgent) updateBatch(experiences []*PPOExperience, returns, advantages []float64, batch []int) {
	// This is a simplified version - in production, you'd use proper gradient computation
	// For now, we'll use a simple policy gradient update

	for _, idx := range batch {
		exp := experiences[idx]

		// Get current policy output
		actionProbs, value := agent.PolicyNetwork.Forward(exp.State)
		currentLogProb := math.Log(actionProbs[exp.Action] + 1e-10)

		// Get old policy output
		oldActionProbs, _ := agent.OldPolicy.Forward(exp.State)
		oldLogProb := math.Log(oldActionProbs[exp.Action] + 1e-10)

		// Compute ratio
		ratio := math.Exp(currentLogProb - oldLogProb)

		// Compute clipped surrogate objective
		advantage := advantages[idx]
		surr1 := ratio * advantage
		surr2 := agent.clip(ratio, 1-agent.ClipEpsilon, 1+agent.ClipEpsilon) * advantage
		policyLoss := -math.Min(surr1, surr2)

		// Compute value loss
		valueLoss := math.Pow(value-returns[idx], 2)

		// Compute entropy
		entropy := agent.computeEntropy(actionProbs)

		// Total loss
		totalLoss := policyLoss + agent.ValueCoeff*valueLoss - agent.EntropyCoeff*entropy

		// Update networks (simplified - in production use proper backprop)
		_ = totalLoss
	}
}

// clip clips a value between min and max
func (agent *PPOAgent) clip(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// computeEntropy computes entropy of action distribution
func (agent *PPOAgent) computeEntropy(probs []float64) float64 {
	entropy := 0.0
	for _, p := range probs {
		if p > 0 {
			entropy -= p * math.Log(p)
		}
	}
	return entropy
}

// Clone creates a copy of the policy network
func (pn *PolicyNetwork) Clone() *PolicyNetwork {
	return &PolicyNetwork{
		Shared:     pn.Shared.Clone(),
		PolicyHead: pn.PolicyHead.Clone(),
		ValueHead:  pn.ValueHead.Clone(),
	}
}

// Save saves the agent
func (agent *PPOAgent) Save() map[string]interface{} {
	return map[string]interface{}{
		"type":          "ppo",
		"state_size":    agent.StateSize,
		"action_size":   agent.ActionSize,
		"learning_rate": agent.LearningRate,
		"gamma":         agent.Gamma,
		"lambda":        agent.Lambda,
		"clip_epsilon":  agent.ClipEpsilon,
	}
}

// Load loads the agent
func (agent *PPOAgent) Load(data map[string]interface{}) error {
	// Simplified loading - in production, implement proper deserialization
	return nil
}

// DQNAgent implements Deep Q-Network
type DQNAgent struct {
	QNetwork       *QNetwork
	TargetNetwork  *QNetwork
	StateSize      int
	ActionSize     int
	LearningRate   float64
	Gamma          float64
	Epsilon        float64
	EpsilonDecay   float64
	EpsilonMin     float64
	TargetUpdate   int
	UpdateCounter  int
	ReplayBuffer   *ReplayBuffer
}

// DQNConfig represents DQN configuration
type DQNConfig struct {
	LearningRate float64
	Gamma        float64
	Epsilon      float64
	EpsilonDecay float64
	EpsilonMin   float64
	TargetUpdate int
	BufferSize   int
	BatchSize    int
	HiddenSize   int
}

// DefaultDQNConfig returns default DQN configuration
func DefaultDQNConfig() *DQNConfig {
	return &DQNConfig{
		LearningRate: 0.001,
		Gamma:        0.99,
		Epsilon:      1.0,
		EpsilonDecay: 0.995,
		EpsilonMin:   0.01,
		TargetUpdate: 1000,
		BufferSize:   100000,
		BatchSize:    32,
		HiddenSize:   256,
	}
}

// NewDQNAgent creates a new DQN agent
func NewDQNAgent(stateSize, actionSize int, config *DQNConfig) *DQNAgent {
	if config == nil {
		config = DefaultDQNConfig()
	}

	qNetwork := NewQNetwork(stateSize, actionSize, config.HiddenSize)
	targetNetwork := NewQNetwork(stateSize, actionSize, config.HiddenSize)
	targetNetwork.Network.CopyFrom(qNetwork.Network)

	return &DQNAgent{
		QNetwork:      qNetwork,
		TargetNetwork: targetNetwork,
		StateSize:     stateSize,
		ActionSize:    actionSize,
		LearningRate:  config.LearningRate,
		Gamma:         config.Gamma,
		Epsilon:       config.Epsilon,
		EpsilonDecay:  config.EpsilonDecay,
		EpsilonMin:    config.EpsilonMin,
		TargetUpdate:  config.TargetUpdate,
		ReplayBuffer:  NewReplayBuffer(config.BufferSize),
	}
}

// SelectAction selects an action using epsilon-greedy policy
func (agent *DQNAgent) SelectAction(state []float64) Action {
	if rand.Float64() < agent.Epsilon {
		return Action(rand.Intn(agent.ActionSize))
	}
	return Action(agent.QNetwork.GetAction(state, 0))
}

// StoreExperience stores an experience in replay buffer
func (agent *DQNAgent) StoreExperience(exp *Experience) {
	agent.ReplayBuffer.Add(exp)
}

// Train trains the agent using experiences from replay buffer
func (agent *DQNAgent) Train(experiences []*Experience) error {
	if agent.ReplayBuffer.Size < agent.ReplayBuffer.Capacity/10 {
		return nil // Not enough samples
	}

	// Sample batch from replay buffer
	batch := agent.ReplayBuffer.Sample(agent.ReplayBuffer.Capacity / 10)

	for _, exp := range batch {
		// Compute target Q-value
		targetQ := exp.Reward
		if !exp.Done {
			nextQValues := agent.TargetNetwork.Forward(exp.NextState)
			targetQ += agent.Gamma * maxFloat64Slice(nextQValues)
		}

		// Update Q-network
		qValues := agent.QNetwork.Forward(exp.State)
		targetValues := make([]float64, len(qValues))
		copy(targetValues, qValues)
		actionIdx := int(exp.Action)
		if actionIdx >= 0 && actionIdx < len(targetValues) {
			targetValues[actionIdx] = targetQ
		}

		// Backpropagation (simplified)
		agent.QNetwork.Network.Backward(exp.State, targetValues)
	}

	// Update target network
	agent.UpdateCounter++
	if agent.UpdateCounter%agent.TargetUpdate == 0 {
		agent.TargetNetwork.Network.CopyFrom(agent.QNetwork.Network)
	}

	// Decay epsilon
	if agent.Epsilon > agent.EpsilonMin {
		agent.Epsilon *= agent.EpsilonDecay
	}

	return nil
}

// Save saves the agent
func (agent *DQNAgent) Save() map[string]interface{} {
	return map[string]interface{}{
		"type":          "dqn",
		"state_size":    agent.StateSize,
		"action_size":   agent.ActionSize,
		"learning_rate": agent.LearningRate,
		"gamma":         agent.Gamma,
		"epsilon":       agent.Epsilon,
	}
}

// Load loads the agent
func (agent *DQNAgent) Load(data map[string]interface{}) error {
	return nil
}

// NewReplayBuffer creates a new replay buffer
func NewReplayBuffer(capacity int) *ReplayBuffer {
	return &ReplayBuffer{
		Buffer:   make([]*Experience, capacity),
		Capacity: capacity,
		Position: 0,
		Size:     0,
	}
}

// Add adds an experience to the buffer
func (rb *ReplayBuffer) Add(exp *Experience) {
	rb.Buffer[rb.Position] = exp
	rb.Position = (rb.Position + 1) % rb.Capacity
	if rb.Size < rb.Capacity {
		rb.Size++
	}
}

// Sample samples a batch of experiences
func (rb *ReplayBuffer) Sample(batchSize int) []*Experience {
	if batchSize > rb.Size {
		batchSize = rb.Size
	}

	samples := make([]*Experience, batchSize)
	for i := 0; i < batchSize; i++ {
		idx := rand.Intn(rb.Size)
		samples[i] = rb.Buffer[idx]
	}

	return samples
}

// Helper functions
func maxFloat64Slice(slice []float64) float64 {
	if len(slice) == 0 {
		return 0
	}
	max := slice[0]
	for _, v := range slice {
		if v > max {
			max = v
		}
	}
	return max
}
