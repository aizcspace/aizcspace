package rl

import (
	"math"
	"math/rand"
)

// NeuralNetwork represents a simple feedforward neural network
type NeuralNetwork struct {
	InputSize   int
	HiddenSizes []int
	OutputSize  int
	Layers      []*Layer
	LearningRate float64
}

// Layer represents a neural network layer
type Layer struct {
	Weights    [][]float64
	Biases     []float64
	InputSize  int
	OutputSize int
	Activation string
}

// NewNeuralNetwork creates a new neural network
func NewNeuralNetwork(inputSize int, hiddenSizes []int, outputSize int, learningRate float64) *NeuralNetwork {
	if learningRate == 0 {
		learningRate = 0.001
	}

	nn := &NeuralNetwork{
		InputSize:    inputSize,
		HiddenSizes:  hiddenSizes,
		OutputSize:   outputSize,
		Layers:       []*Layer{},
		LearningRate: learningRate,
	}

	// Create layers
	sizes := append([]int{inputSize}, hiddenSizes...)
	sizes = append(sizes, outputSize)

	for i := 0; i < len(sizes)-1; i++ {
		activation := "relu"
		if i == len(sizes)-2 { // Last layer
			activation = "linear"
		}
		nn.Layers = append(nn.Layers, NewLayer(sizes[i], sizes[i+1], activation))
	}

	return nn
}

// NewLayer creates a new neural network layer
func NewLayer(inputSize, outputSize int, activation string) *Layer {
	layer := &Layer{
		Weights:    make([][]float64, outputSize),
		Biases:     make([]float64, outputSize),
		InputSize:  inputSize,
		OutputSize: outputSize,
		Activation: activation,
	}

	// Xavier initialization
	scale := math.Sqrt(2.0 / float64(inputSize+outputSize))
	for i := 0; i < outputSize; i++ {
		layer.Weights[i] = make([]float64, inputSize)
		for j := 0; j < inputSize; j++ {
			layer.Weights[i][j] = rand.NormFloat64() * scale
		}
		layer.Biases[i] = 0
	}

	return layer
}

// Forward performs forward propagation
func (nn *NeuralNetwork) Forward(input []float64) []float64 {
	output := input
	for _, layer := range nn.Layers {
		output = layer.Forward(output)
	}
	return output
}

// ForwardWithCache performs forward propagation and caches intermediate results
func (nn *NeuralNetwork) ForwardWithCache(input []float64) (output []float64, cache [][]float64) {
	cache = make([][]float64, len(nn.Layers))
	output = input

	for i, layer := range nn.Layers {
		cache[i] = output
		output = layer.Forward(output)
	}

	return output, cache
}

// Forward performs forward propagation for a single layer
func (l *Layer) Forward(input []float64) []float64 {
	output := make([]float64, l.OutputSize)

	for i := 0; i < l.OutputSize; i++ {
		sum := l.Biases[i]
		for j := 0; j < l.InputSize; j++ {
			sum += l.Weights[i][j] * input[j]
		}
		output[i] = activate(sum, l.Activation)
	}

	return output
}

// Backward performs backpropagation
func (nn *NeuralNetwork) Backward(input []float64, target []float64) float64 {
	// Forward pass with cache
	output, cache := nn.ForwardWithCache(input)

	// Calculate loss
	loss := mseLoss(output, target)

	// Backward pass
	deltas := make([][]float64, len(nn.Layers))

	// Output layer delta
	deltas[len(nn.Layers)-1] = make([]float64, nn.OutputSize)
	for i := 0; i < nn.OutputSize; i++ {
		deltas[len(nn.Layers)-1][i] = (output[i] - target[i]) * activateDerivative(output[i], nn.Layers[len(nn.Layers)-1].Activation)
	}

	// Hidden layers deltas
	for i := len(nn.Layers) - 2; i >= 0; i-- {
		deltas[i] = make([]float64, nn.Layers[i].OutputSize)
		for j := 0; j < nn.Layers[i].OutputSize; j++ {
			sum := 0.0
			for k := 0; k < nn.Layers[i+1].OutputSize; k++ {
				sum += nn.Layers[i+1].Weights[k][j] * deltas[i+1][k]
			}
			deltas[i][j] = sum * activateDerivative(cache[i+1][j], nn.Layers[i].Activation)
		}
	}

	// Update weights and biases
	layerInput := input
	for i, layer := range nn.Layers {
		if i > 0 {
			layerInput = cache[i]
		}

		for j := 0; j < layer.OutputSize; j++ {
			for k := 0; k < layer.InputSize; k++ {
				layer.Weights[j][k] -= nn.LearningRate * deltas[i][j] * layerInput[k]
			}
			layer.Biases[j] -= nn.LearningRate * deltas[i][j]
		}
	}

	return loss
}

// PolicyNetwork represents a policy network for PPO
type PolicyNetwork struct {
	Shared      *NeuralNetwork
	PolicyHead  *NeuralNetwork
	ValueHead   *NeuralNetwork
}

// NewPolicyNetwork creates a new policy network
func NewPolicyNetwork(stateSize int, actionSize int, hiddenSize int) *PolicyNetwork {
	return &PolicyNetwork{
		Shared:     NewNeuralNetwork(stateSize, []int{hiddenSize, hiddenSize}, hiddenSize, 0.001),
		PolicyHead: NewNeuralNetwork(hiddenSize, []int{hiddenSize / 2}, actionSize, 0.001),
		ValueHead:  NewNeuralNetwork(hiddenSize, []int{hiddenSize / 2}, 1, 0.001),
	}
}

// Forward performs forward pass through policy network
func (pn *PolicyNetwork) Forward(state []float64) (actionProbs []float64, value float64) {
	shared := pn.Shared.Forward(state)
	actionProbs = softmax(pn.PolicyHead.Forward(shared))
	value = pn.ValueHead.Forward(shared)[0]
	return actionProbs, value
}

// QNetwork represents a Q-network for DQN
type QNetwork struct {
	Network *NeuralNetwork
}

// NewQNetwork creates a new Q-network
func NewQNetwork(stateSize int, actionSize int, hiddenSize int) *QNetwork {
	return &QNetwork{
		Network: NewNeuralNetwork(stateSize, []int{hiddenSize, hiddenSize}, actionSize, 0.001),
	}
}

// Forward performs forward pass through Q-network
func (qn *QNetwork) Forward(state []float64) []float64 {
	return qn.Network.Forward(state)
}

// GetAction returns the action with highest Q-value
func (qn *QNetwork) GetAction(state []float64, epsilon float64) int {
	if rand.Float64() < epsilon {
		return rand.Intn(qn.Network.OutputSize)
	}

	qValues := qn.Forward(state)
	return argmax(qValues)
}

// Activation functions
func activate(x float64, activation string) float64 {
	switch activation {
	case "relu":
		return relu(x)
	case "tanh":
		return tanh(x)
	case "sigmoid":
		return sigmoid(x)
	case "linear":
		return x
	default:
		return relu(x)
	}
}

func activateDerivative(x float64, activation string) float64 {
	switch activation {
	case "relu":
		return reluDerivative(x)
	case "tanh":
		return tanhDerivative(x)
	case "sigmoid":
		return sigmoidDerivative(x)
	case "linear":
		return 1
	default:
		return reluDerivative(x)
	}
}

func relu(x float64) float64 {
	if x > 0 {
		return x
	}
	return 0
}

func reluDerivative(x float64) float64 {
	if x > 0 {
		return 1
	}
	return 0
}

func tanh(x float64) float64 {
	return math.Tanh(x)
}

func tanhDerivative(x float64) float64 {
	return 1 - x*x
}

func sigmoid(x float64) float64 {
	return 1 / (1 + math.Exp(-x))
}

func sigmoidDerivative(x float64) float64 {
	return x * (1 - x)
}

// Helper functions
func softmax(x []float64) []float64 {
	maxVal := x[0]
	for _, v := range x {
		if v > maxVal {
			maxVal = v
		}
	}

	expSum := 0.0
	result := make([]float64, len(x))
	for i, v := range x {
		result[i] = math.Exp(v - maxVal)
		expSum += result[i]
	}

	for i := range result {
		result[i] /= expSum
	}

	return result
}

func argmax(x []float64) int {
	maxIdx := 0
	maxVal := x[0]
	for i, v := range x {
		if v > maxVal {
			maxVal = v
			maxIdx = i
		}
	}
	return maxIdx
}

func mseLoss(predicted, target []float64) float64 {
	if len(predicted) != len(target) {
		return 0
	}

	sum := 0.0
	for i := range predicted {
		diff := predicted[i] - target[i]
		sum += diff * diff
	}

	return sum / float64(len(predicted))
}

// Clone creates a deep copy of the neural network
func (nn *NeuralNetwork) Clone() *NeuralNetwork {
	clone := NewNeuralNetwork(nn.InputSize, nn.HiddenSizes, nn.OutputSize, nn.LearningRate)

	for i, layer := range nn.Layers {
		for j := 0; j < layer.OutputSize; j++ {
			copy(clone.Layers[i].Weights[j], layer.Weights[j])
			clone.Layers[i].Biases[j] = layer.Biases[j]
		}
	}

	return clone
}

// CopyFrom copies weights from another network
func (nn *NeuralNetwork) CopyFrom(other *NeuralNetwork) {
	for i, layer := range other.Layers {
		for j := 0; j < layer.OutputSize; j++ {
			copy(nn.Layers[i].Weights[j], layer.Weights[j])
			nn.Layers[i].Biases[j] = layer.Biases[j]
		}
	}
}

// Save saves the network weights to a serializable format
func (nn *NeuralNetwork) Save() map[string]interface{} {
	data := map[string]interface{}{
		"input_size":    nn.InputSize,
		"hidden_sizes":  nn.HiddenSizes,
		"output_size":   nn.OutputSize,
		"learning_rate": nn.LearningRate,
		"layers":        []map[string]interface{}{},
	}

	for _, layer := range nn.Layers {
		layerData := map[string]interface{}{
			"weights":    layer.Weights,
			"biases":     layer.Biases,
			"activation": layer.Activation,
		}
		data["layers"] = append(data["layers"].([]map[string]interface{}), layerData)
	}

	return data
}

// Load loads network weights from a serialized format
func (nn *NeuralNetwork) Load(data map[string]interface{}) error {
	// This is a simplified version - in production, you'd want more robust serialization
	return nil
}