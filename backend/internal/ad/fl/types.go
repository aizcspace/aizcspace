// Package fl provides federated learning engine for privacy-preserving ad system.
package fl

import (
	"context"
	"time"
)

// ============================================================================
// Core FL Types
// ============================================================================

// FLStatus represents the current status of federated learning system.
type FLStatus string

const (
	FLStatusIdle          FLStatus = "idle"
	FLStatusSelecting     FLStatus = "selecting"
	FLStatusDistributing  FLStatus = "distributing"
	FLStatusTraining      FLStatus = "training"
	FLStatusAggregating   FLStatus = "aggregating"
	FLStatusCompleted     FLStatus = "completed"
	FLStatusFailed        FLStatus = "failed"
)

// RoundStatus represents the status of a training round.
type RoundStatus string

const (
	RoundStatusPending    RoundStatus = "pending"
	RoundStatusInProgress RoundStatus = "in_progress"
	RoundStatusCompleted  RoundStatus = "completed"
	RoundStatusFailed     RoundStatus = "failed"
)

// AggregationMethod represents the method used for model aggregation.
type AggregationMethod string

const (
	AggregationFedAvg   AggregationMethod = "FedAvg"
	AggregationFedProx  AggregationMethod = "FedProx"
	AggregationFedNova  AggregationMethod = "FedNova"
	AggregationFedOpt   AggregationMethod = "FedOpt"
)

// ============================================================================
// FL Coordinator Interface
// ============================================================================

// Coordinator manages the federated learning process.
type Coordinator interface {
	// StartRound starts a new training round.
	StartRound(ctx context.Context) error

	// StopRound stops the current training round.
	StopRound(ctx context.Context) error

	// GetStatus returns the current system status.
	GetStatus() FLStatus

	// GetCurrentRound returns the current round information.
	GetCurrentRound() *RoundState

	// RegisterClient registers a new FL client.
	RegisterClient(ctx context.Context, client *ClientInfo) error

	// UnregisterClient unregisters an FL client.
	UnregisterClient(ctx context.Context, clientID string) error

	// CollectUpdate collects model updates from clients.
	CollectUpdate(ctx context.Context, update *ModelUpdate) error

	// GetGlobalModel returns the current global model.
	GetGlobalModel() (*ModelWeights, error)

	// SetConfig updates the FL configuration.
	SetConfig(config *FLConfig) error

	// ListClients returns the list of registered clients.
	ListClients(ctx context.Context) ([]*ClientInfo, error)
}

// FLConfig holds configuration for federated learning.
type FLConfig struct {
	MinClients          int               // Minimum participating clients
	MaxClients          int               // Maximum participating clients
	TargetClients       int               // Target number of clients
	LocalEpochs         int               // Local training epochs
	BatchSize           int               // Batch size for training
	LearningRate        float64           // Learning rate
	AggregationMethod   AggregationMethod // Aggregation algorithm
	AggregationTimeout  time.Duration     // Timeout for aggregation
	DPEpsilon           float64           // Differential privacy epsilon
	DPDelta             float64           // Differential privacy delta
	DPMaxGradNorm       float64           // Gradient clipping threshold
	SecureAggregation   bool              // Enable secure aggregation
	ClientTimeout       time.Duration     // Client communication timeout
	HeartbeatInterval   time.Duration     // Heartbeat check interval
}

// RoundState represents the state of a training round.
type RoundState struct {
	RoundNum        int
	StartTime       time.Time
	SelectedClients []string
	ReceivedUpdates map[string]*ModelUpdate
	GlobalModel     *ModelWeights
	Status          RoundStatus
	EndTime         *time.Time
}

// ============================================================================
// FL Client Interface
// ============================================================================

// Client represents a federated learning client.
type Client interface {
	// Connect connects to the FL server.
	Connect(ctx context.Context, serverAddr string) error

	// Disconnect disconnects from the FL server.
	Disconnect() error

	// DownloadModel downloads the global model from server.
	DownloadModel(ctx context.Context) (*ModelWeights, error)

	// Train performs local training on client data.
	Train(ctx context.Context, globalModel *ModelWeights) (*ModelUpdate, error)

	// UploadUpdate uploads the model update to server.
	UploadUpdate(ctx context.Context, update *ModelUpdate) error

	// GetClientID returns the client ID.
	GetClientID() string

	// GetStats returns client training statistics.
	GetStats() *ClientStats

	// SetDataset sets the local training dataset.
	SetDataset(dataset LocalDataset) error
}

// ClientInfo holds information about an FL client.
type ClientInfo struct {
	ClientID        string
	Status          ClientStatus
	Capabilities    ClientCapabilities
	LastHeartbeat   time.Time
	TrainingStats   *ClientStats
	DatasetSize     int
	NetworkLatency  time.Duration
}

// ClientStatus represents the status of an FL client.
type ClientStatus string

const (
	ClientStatusOnline    ClientStatus = "online"
	ClientStatusOffline   ClientStatus = "offline"
	ClientStatusTraining  ClientStatus = "training"
	ClientStatusAvailable ClientStatus = "available"
	ClientStatusBusy      ClientStatus = "busy"
)

// ClientCapabilities represents the capabilities of an FL client.
type ClientCapabilities struct {
	MaxBatchSize     int
	SupportedModels  []string
	Hardware         string
	NetworkBandwidth float64
}

// ClientStats holds training statistics for a client.
type ClientStats struct {
	TotalRounds      int
	TotalSamples     int
	AvgTrainingTime  time.Duration
	LastTrainingLoss float64
}

// ============================================================================
// Model Types
// ============================================================================

// ModelWeights represents the weights of a machine learning model.
type ModelWeights struct {
	Version     int
	Round       int
	Weights     map[string]Tensor
	Metadata    map[string]interface{}
	CreatedAt   time.Time
}

// Tensor represents a multi-dimensional array of float values.
type Tensor struct {
	Shape []int
	Data  []float32
}

// ModelUpdate represents a model update from a client.
type ModelUpdate struct {
	ClientID      string
	Round         int
	Weights       *ModelWeights
	SampleCount   int
	TrainingStats *TrainingStats
	Timestamp     time.Time
}

// TrainingStats holds statistics from training.
type TrainingStats struct {
	Loss          float64
	Accuracy      float64
	Epochs        int
	TrainingTime  time.Duration
	SamplesProcessed int
}

// ============================================================================
// Aggregator Interface
// ============================================================================

// Aggregator aggregates model updates from multiple clients.
type Aggregator interface {
	// Aggregate aggregates the model updates.
	Aggregate(globalModel *ModelWeights, updates []*ModelUpdate) (*ModelWeights, error)

	// FedAvg performs Federated Averaging.
	FedAvg(globalModel *ModelWeights, updates []*ModelUpdate) (*ModelWeights, error)

	// FedProx performs FedProx aggregation.
	FedProx(globalModel *ModelWeights, updates []*ModelUpdate, mu float64) (*ModelWeights, error)

	// FedNova performs FedNova aggregation.
	FedNova(globalModel *ModelWeights, updates []*ModelUpdate) (*ModelWeights, error)
}

// ============================================================================
// Privacy Manager Interface
// ============================================================================

// PrivacyManager manages privacy protection for FL.
type PrivacyManager interface {
	// ApplyDP applies differential privacy to gradients.
	ApplyDP(gradients []float32, epsilon, delta float64) []float32

	// ClipGradients clips gradients to a maximum norm.
	ClipGradients(gradients []float32, maxNorm float64) []float32

	// AddNoise adds Gaussian noise to gradients.
	AddNoise(gradients []float32, sigma float64) []float32

	// GetPrivacyBudget returns the remaining privacy budget.
	GetPrivacyBudget(clientID string) (*PrivacyBudget, error)

	// UpdatePrivacyBudget updates the privacy budget.
	UpdatePrivacyBudget(clientID string, epsilonSpent float64) error
}

// PrivacyBudget tracks differential privacy budget.
type PrivacyBudget struct {
	ClientID       string
	TotalEpsilon   float64
	SpentEpsilon   float64
	RemainingEpsilon float64
	Delta          float64
	LastUpdated    time.Time
}

// ============================================================================
// Secure Aggregation Interface
// ============================================================================

// SecureAggregator performs secure multi-party computation.
type SecureAggregator interface {
	// Share creates secret shares of model weights.
	Share(weights *ModelWeights, numShares int) ([]*Share, error)

	// AggregateShares aggregates secret shares without revealing values.
	AggregateShares(shares [][]*Share) ([]*Share, error)

	// Reconstruct reconstructs the original value from shares.
	Reconstruct(shares []*Share) (*ModelWeights, error)

	// Encrypt encrypts model weights using homomorphic encryption.
	Encrypt(weights *ModelWeights) (*EncryptedWeights, error)

	// Decrypt decrypts model weights.
	Decrypt(encrypted *EncryptedWeights) (*ModelWeights, error)

	// AggregateEncrypted aggregates encrypted weights.
	AggregateEncrypted(encrypted []*EncryptedWeights) (*EncryptedWeights, error)
}

// Share represents a secret share.
type Share struct {
	Index   int
	Value   []byte
	PartyID string
}

// EncryptedWeights represents encrypted model weights.
type EncryptedWeights struct {
	Ciphertext []byte
	PublicKey  []byte
	Metadata   map[string]interface{}
}

// ============================================================================
// Dataset Interface
// ============================================================================

// LocalDataset represents the local training dataset on a client.
type LocalDataset interface {
	// Size returns the size of the dataset.
	Size() int

	// Iterator returns an iterator over batches.
	Iterator(batchSize int) DatasetIterator

	// GetSample returns a single sample.
	GetSample(index int) (*Sample, error)

	// Preprocess preprocesses the dataset.
	Preprocess() error

	// GetMetadata returns dataset metadata.
	GetMetadata() *DatasetMetadata
}

// DatasetIterator iterates over the dataset.
type DatasetIterator interface {
	Next() *Batch
	HasNext() bool
	Reset()
}

// Batch represents a batch of training data.
type Batch struct {
	Features [][]float32
	Labels   []int
	Size     int
}

// Sample represents a single training sample.
type Sample struct {
	Feature []float32
	Label   int
	Weight  float32
}

// DatasetMetadata holds metadata about the dataset.
type DatasetMetadata struct {
	TotalSamples   int
	NumFeatures    int
	NumClasses     int
	ClassDistribution map[int]int
	CreatedAt      time.Time
}

// ============================================================================
// Model Manager Interface
// ============================================================================

// ModelManager manages model versions and storage.
type ModelManager interface {
	// GetGlobalModel returns the current global model.
	GetGlobalModel() (*ModelWeights, error)

	// GetModel returns a specific version of the model.
	GetModel(version int) (*ModelWeights, error)

	// UpdateGlobalModel updates the global model.
	UpdateGlobalModel(round int, weights *ModelWeights) error

	// SaveCheckpoint saves a model checkpoint.
	SaveCheckpoint(round int, weights *ModelWeights) error

	// LoadCheckpoint loads a model checkpoint.
	LoadCheckpoint(round int) (*ModelWeights, error)

	// ListVersions returns all model versions.
	ListVersions() ([]int, error)

	// CompareModels compares two model versions.
	CompareModels(v1, v2 int) (*ModelDiff, error)
}

// ModelDiff represents the difference between two models.
type ModelDiff struct {
	WeightDiff   map[string]float64
	AccuracyDiff float64
	LossDiff     float64
}

// ============================================================================
// Client Selector Interface
// ============================================================================

// ClientSelector selects clients for training rounds.
type ClientSelector interface {
	// Select selects clients for the next training round.
	Select(available []*ClientInfo, targetCount int) ([]string, error)

	// RegisterStrategy registers a selection strategy.
	RegisterStrategy(name string, strategy SelectionStrategy) error
}

// SelectionStrategy defines a client selection strategy.
type SelectionStrategy interface {
	// Select implements the selection logic.
	Select(available []*ClientInfo, targetCount int) ([]string, error)

	// Name returns the strategy name.
	Name() string
}

// ============================================================================
// Event Types
// ============================================================================

// FLEvent represents an event in the FL system.
type FLEvent struct {
	Type      FLEventType
	Round     int
	ClientID  string
	Timestamp time.Time
	Data      map[string]interface{}
}

// FLEventType represents the type of FL event.
type FLEventType string

const (
	EventRoundStarted   FLEventType = "round_started"
	EventRoundCompleted FLEventType = "round_completed"
	EventRoundFailed    FLEventType = "round_failed"
	EventClientJoined   FLEventType = "client_joined"
	EventClientLeft     FLEventType = "client_left"
	EventUpdateReceived FLEventType = "update_received"
	EventAggregationDone FLEventType = "aggregation_done"
)

// EventHandler handles FL events.
type EventHandler interface {
	HandleEvent(event *FLEvent) error
}

// EventBus provides event publishing and subscription.
type EventBus interface {
	Publish(event *FLEvent) error
	Subscribe(eventType FLEventType, handler EventHandler) error
	Unsubscribe(eventType FLEventType, handler EventHandler) error
}
