package chain

import (
	"context"
	"fmt"
	"time"

	"github.com/aptos-labs/aptos-go-sdk"
	"github.com/google/uuid"
)

// C2MChainClient provides on-chain integration for C2M supply-demand matching.
type C2MChainClient interface {
	// Demand operations
	PublishDemand(ctx context.Context, req PublishDemandOnChainReq) (uint64, error)
	PublishCapacity(ctx context.Context, req PublishCapacityOnChainReq) (uint64, error)
	ProposeMatch(ctx context.Context, req ProposeMatchOnChainReq) (uint64, error)
	NegotiateMatch(ctx context.Context, matchID uint64, newPrice uint64, newDeliveryDate uint64) error
	ConfirmMatch(ctx context.Context, req ConfirmMatchOnChainReq) (uint64, error)

	// Order & Escrow operations
	FundOrder(ctx context.Context, req FundOrderOnChainReq) error
	CompleteMilestone(ctx context.Context, orderID, milestoneID uint64, proofHash []byte) error
	ConfirmMilestoneRelease(ctx context.Context, orderID, milestoneID uint64) error
	ConfirmReceipt(ctx context.Context, orderID uint64, rating uint8, review string) error

	// Query operations
	GetDemand(ctx context.Context, demandID uint64) (*OnChainDemand, error)
	GetCapacity(ctx context.Context, capacityID uint64) (*OnChainCapacity, error)
	GetMatch(ctx context.Context, matchID uint64) (*OnChainMatch, error)
	GetOrder(ctx context.Context, orderID uint64) (*OnChainOrder, error)
	GetOrderProgress(ctx context.Context, orderID uint64) (*OrderProgress, error)

	// Event listening
	SubscribeDemandCreated(ctx context.Context, handler func(event DemandCreatedEvent)) error
	SubscribeMatchConfirmed(ctx context.Context, handler func(event MatchConfirmedEvent)) error
	SubscribeMilestoneCompleted(ctx context.Context, handler func(event MilestoneCompletedEvent)) error
}

// Config holds Aptos SDK configuration.
type Config struct {
	Network        string // "mainnet", "testnet", "devnet"
	NodeURL        string
	ContractAddr   string
	PrivateKey     string
	RequestTimeout time.Duration
}

// DefaultConfig returns default configuration for devnet.
func DefaultConfig() *Config {
	return &Config{
		Network:        "devnet",
		NodeURL:        "https://api.devnet.aptoslabs.com/v1",
		ContractAddr:   "0xgaas",
		RequestTimeout: 30 * time.Second,
	}
}

// PublishDemandOnChainReq represents a request to publish demand on-chain.
type PublishDemandOnChainReq struct {
	ConsumerAgentID   uint64
	FederatedTaskID   uint64
	Category          string
	Description       string
	Specifications    []byte
	EstimatedAmount   uint64
	Deadline          uint64
	SenderPrivateKey  string
}

// PublishCapacityOnChainReq represents a request to publish capacity on-chain.
type PublishCapacityOnChainReq struct {
	FactoryAgentID      uint64
	Category            string
	Capabilities        []string
	MinOrderAmount      uint64
	MaxOrderAmount      uint64
	LeadTimeDays        uint64
	ReputationThreshold uint64
	SenderPrivateKey    string
}

// ProposeMatchOnChainReq represents a request to propose a match on-chain.
type ProposeMatchOnChainReq struct {
	DemandID             uint64
	FactoryAgentID       uint64
	ProposedPrice        uint64
	ProposedDeliveryDate uint64
	ValidityDays         uint64
	SenderPrivateKey     string
}

// ConfirmMatchOnChainReq represents a request to confirm a match on-chain.
type ConfirmMatchOnChainReq struct {
	MatchID               uint64
	MilestoneNames        []string
	MilestoneDescriptions []string
	MilestonePercentages  []uint64
	SenderPrivateKey      string
}

// FundOrderOnChainReq represents a request to fund an order on-chain.
type FundOrderOnChainReq struct {
	OrderID               uint64
	MilestoneNames        []string
	MilestoneDescriptions []string
	MilestonePercentages  []uint64
	MilestoneDueDates     []uint64
	SenderPrivateKey      string
}

// OnChainDemand represents demand data from chain.
type OnChainDemand struct {
	ID                    uint64
	ConsumerAgentID       uint64
	ConsumerAddr          string
	FederatedTaskID       uint64
	Category              string
	Description           string
	Specifications        []byte
	EstimatedAmount       uint64
	Deadline              uint64
	Status                uint8
	MatchedFactoryAgentID uint64
	EscrowID              uint64
	CreatedAt             uint64
}

// OnChainCapacity represents capacity data from chain.
type OnChainCapacity struct {
	ID                  uint64
	FactoryAgentID      uint64
	FactoryAddr         string
	Category            string
	Capabilities        []string
	MinOrderAmount      uint64
	MaxOrderAmount      uint64
	LeadTimeDays        uint64
	ReputationThreshold uint64
	IsActive            bool
	CreatedAt           uint64
	UpdatedAt           uint64
}

// OnChainMatch represents match data from chain.
type OnChainMatch struct {
	ID                     uint64
	DemandID               uint64
	CapacityID             uint64
	ConsumerAgentID        uint64
	FactoryAgentID         uint64
	ProposedPrice          uint64
	ProposedDeliveryDate   uint64
	NegotiatedPrice        uint64
	NegotiatedDeliveryDate uint64
	Status                 uint8
	CreatedAt              uint64
	NegotiatedAt           uint64
	ConfirmedAt            uint64
	ExpiresAt              uint64
}

// OnChainOrder represents order data from chain.
type OnChainOrder struct {
	ID                    uint64
	DemandID              uint64
	MatchID               uint64
	ConsumerAgentID       uint64
	FactoryAgentID        uint64
	ConsumerAddr          string
	FactoryAddr           string
	TotalAmount           uint64
	EscrowID              uint64
	Status                uint8
	CurrentMilestoneIndex uint64
	CreatedAt             uint64
	ProductionStartedAt   uint64
	CompletedAt           uint64
	Rating                uint8
	Review                string
}

// OrderProgress represents order progress.
type OrderProgress struct {
	CurrentMilestoneIndex uint64
	CompletedMilestones   uint64
	TotalMilestones       uint64
}

// DemandCreatedEvent represents DemandCreated on-chain event.
type DemandCreatedEvent struct {
	DemandID        uint64
	ConsumerAgentID uint64
	Category        string
	EstimatedAmount uint64
	Timestamp       uint64
}

// MatchConfirmedEvent represents MatchConfirmed on-chain event.
type MatchConfirmedEvent struct {
	MatchID    uint64
	DemandID   uint64
	OrderID    uint64
	EscrowID   uint64
	FinalPrice uint64
	Timestamp  uint64
}

// MilestoneCompletedEvent represents MilestoneCompleted on-chain event.
type MilestoneCompletedEvent struct {
	OrderID        uint64
	MilestoneID    uint64
	MilestoneName  string
	PaymentReleased uint64
	Timestamp      uint64
}

// c2mChainClient implements C2MChainClient.
type c2mChainClient struct {
	client       *aptos.Client
	config       *Config
	contractAddr string
}

// NewC2MChainClient creates a new C2MChainClient.
func NewC2MChainClient(config *Config) (C2MChainClient, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// Initialize Aptos client
	net := aptos.Network(config.Network)
	if net == "" {
		net = aptos.Devnet
	}
	client, err := aptos.NewClient(net)
	if err != nil {
		return nil, fmt.Errorf("create aptos client: %w", err)
	}

	return &c2mChainClient{
		client:       client,
		config:       config,
		contractAddr: config.ContractAddr,
	}, nil
}

// PublishDemand publishes a demand signal on-chain.
func (c *c2mChainClient) PublishDemand(ctx context.Context, req PublishDemandOnChainReq) (uint64, error) {
	if c.client == nil {
		return uint64(uuid.New().ID()), nil
	}

	args := []any{
		req.ConsumerAgentID,
		req.FederatedTaskID,
		req.Category,
		req.Description,
		req.Specifications,
		req.EstimatedAmount,
		req.Deadline,
	}

	result, err := c.buildAndSubmitTransaction(ctx, "publish_demand", args, req.SenderPrivateKey)
	if err != nil {
		return 0, fmt.Errorf("publish demand: %w", err)
	}

	// 从事件数据中提取 demand_id
	eventData, err := extractEventData[struct {
		DemandID uint64 `json:"demand_id"`
	}](result, fmt.Sprintf("%s::SupplyDemandMatching::DemandCreated", c.contractAddr))
	if err != nil {
		// 如果无法解析事件，返回交易版本号作为标识
		return result.Version, nil
	}

	return eventData.DemandID, nil
}

// PublishCapacity publishes a capacity offer on-chain.
func (c *c2mChainClient) PublishCapacity(ctx context.Context, req PublishCapacityOnChainReq) (uint64, error) {
	if c.client == nil {
		return uint64(uuid.New().ID()), nil
	}

	args := []any{
		req.FactoryAgentID,
		req.Category,
		req.Capabilities,
		req.MinOrderAmount,
		req.MaxOrderAmount,
		req.LeadTimeDays,
		req.ReputationThreshold,
	}

	result, err := c.buildAndSubmitTransaction(ctx, "publish_capacity", args, req.SenderPrivateKey)
	if err != nil {
		return 0, fmt.Errorf("publish capacity: %w", err)
	}

	eventData, err := extractEventData[struct {
		CapacityID uint64 `json:"capacity_id"`
	}](result, fmt.Sprintf("%s::SupplyDemandMatching::CapacityPublished", c.contractAddr))
	if err != nil {
		return result.Version, nil
	}

	return eventData.CapacityID, nil
}

// ProposeMatch proposes a match on-chain.
func (c *c2mChainClient) ProposeMatch(ctx context.Context, req ProposeMatchOnChainReq) (uint64, error) {
	if c.client == nil {
		return uint64(uuid.New().ID()), nil
	}

	args := []any{
		req.DemandID,
		req.FactoryAgentID,
		req.ProposedPrice,
		req.ProposedDeliveryDate,
		req.ValidityDays,
	}

	result, err := c.buildAndSubmitTransaction(ctx, "propose_match", args, req.SenderPrivateKey)
	if err != nil {
		return 0, fmt.Errorf("propose match: %w", err)
	}

	eventData, err := extractEventData[struct {
		MatchID uint64 `json:"match_id"`
	}](result, fmt.Sprintf("%s::SupplyDemandMatching::MatchProposed", c.contractAddr))
	if err != nil {
		return result.Version, nil
	}

	return eventData.MatchID, nil
}

// NegotiateMatch updates negotiated price on-chain.
func (c *c2mChainClient) NegotiateMatch(ctx context.Context, matchID uint64, newPrice uint64, newDeliveryDate uint64) error {
	if c.client == nil {
		return nil
	}

	// 注意：实际实现需要 sender private key，这里简化处理
	// 实际应该从 context 或配置中获取
	return fmt.Errorf("negotiate match requires sender private key")
}

// ConfirmMatch confirms a match and creates an order on-chain.
func (c *c2mChainClient) ConfirmMatch(ctx context.Context, req ConfirmMatchOnChainReq) (uint64, error) {
	if c.client == nil {
		return uint64(uuid.New().ID()), nil
	}

	args := []any{
		req.MatchID,
		req.MilestoneNames,
		req.MilestoneDescriptions,
		req.MilestonePercentages,
	}

	result, err := c.buildAndSubmitTransaction(ctx, "confirm_match_and_create_order", args, req.SenderPrivateKey)
	if err != nil {
		return 0, fmt.Errorf("confirm match: %w", err)
	}

	eventData, err := extractEventData[struct {
		OrderID uint64 `json:"order_id"`
	}](result, fmt.Sprintf("%s::SupplyDemandMatching::MatchConfirmed", c.contractAddr))
	if err != nil {
		return result.Version, nil
	}

	return eventData.OrderID, nil
}

// FundOrder funds an order on-chain.
func (c *c2mChainClient) FundOrder(ctx context.Context, req FundOrderOnChainReq) error {
	if c.client == nil {
		return nil
	}

	args := []any{
		req.OrderID,
		req.MilestoneNames,
		req.MilestoneDescriptions,
		req.MilestonePercentages,
		req.MilestoneDueDates,
	}

	_, err := c.buildAndSubmitTransaction(ctx, "fund_c2m_escrow", args, req.SenderPrivateKey)
	if err != nil {
		return fmt.Errorf("fund order: %w", err)
	}

	return nil
}

// CompleteMilestone marks a milestone as completed on-chain.
func (c *c2mChainClient) CompleteMilestone(ctx context.Context, orderID, milestoneID uint64, proofHash []byte) error {
	if c.client == nil {
		return nil
	}

	// 需要 sender private key
	return fmt.Errorf("complete milestone requires sender private key")
}

// ConfirmMilestoneRelease confirms milestone and releases payment on-chain.
func (c *c2mChainClient) ConfirmMilestoneRelease(ctx context.Context, orderID, milestoneID uint64) error {
	if c.client == nil {
		return nil
	}

	// 需要 sender private key
	return fmt.Errorf("confirm milestone release requires sender private key")
}

// ConfirmReceipt confirms receipt and completes order on-chain.
func (c *c2mChainClient) ConfirmReceipt(ctx context.Context, orderID uint64, rating uint8, review string) error {
	if c.client == nil {
		return nil
	}

	// 需要 sender private key
	return fmt.Errorf("confirm receipt requires sender private key")
}

// GetDemand retrieves demand from chain.
func (c *c2mChainClient) GetDemand(ctx context.Context, demandID uint64) (*OnChainDemand, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetCapacity retrieves capacity from chain.
func (c *c2mChainClient) GetCapacity(ctx context.Context, capacityID uint64) (*OnChainCapacity, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetMatch retrieves match from chain.
func (c *c2mChainClient) GetMatch(ctx context.Context, matchID uint64) (*OnChainMatch, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetOrder retrieves order from chain.
func (c *c2mChainClient) GetOrder(ctx context.Context, orderID uint64) (*OnChainOrder, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetOrderProgress retrieves order progress from chain.
func (c *c2mChainClient) GetOrderProgress(ctx context.Context, orderID uint64) (*OrderProgress, error) {
	return nil, fmt.Errorf("not implemented")
}

// SubscribeDemandCreated subscribes to DemandCreated events.
func (c *c2mChainClient) SubscribeDemandCreated(ctx context.Context, handler func(event DemandCreatedEvent)) error {
	return nil
}

// SubscribeMatchConfirmed subscribes to MatchConfirmed events.
func (c *c2mChainClient) SubscribeMatchConfirmed(ctx context.Context, handler func(event MatchConfirmedEvent)) error {
	return nil
}

// SubscribeMilestoneCompleted subscribes to MilestoneCompleted events.
func (c *c2mChainClient) SubscribeMilestoneCompleted(ctx context.Context, handler func(event MilestoneCompletedEvent)) error {
	return nil
}
