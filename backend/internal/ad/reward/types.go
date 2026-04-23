// Package reward provides user reward distribution system for ad viewing.
package reward

import (
	"context"
	"time"
)

// ============================================================================
// Core Types
// ============================================================================

// RewardSystem manages user rewards for ad interactions.
type RewardSystem interface {
	// ProcessEvent processes an ad event and calculates reward.
	ProcessEvent(ctx context.Context, event *AdEvent) (*RewardCalculation, error)

	// BatchProcess processes multiple events in batch.
	BatchProcess(ctx context.Context, events []*AdEvent) ([]*RewardCalculation, error)

	// GetUserBalance returns the user's current balance.
	GetUserBalance(ctx context.Context, userID string) (*UserBalance, error)

	// RequestWithdrawal requests a withdrawal.
	RequestWithdrawal(ctx context.Context, userID string, amount float64) (*WithdrawalRequest, error)

	// GetRewardHistory returns the user's reward history.
	GetRewardHistory(ctx context.Context, userID string, limit int) ([]*RewardRecord, error)

	// GetStats returns reward statistics.
	GetStats(ctx context.Context, userID string) (*RewardStats, error)
}

// RewardConfig holds configuration for the reward system.
// Aligned with AdMatching.move smart contract: 90% user / 10% platform.
type RewardConfig struct {
	UserShare         float64       // User reward share (default 90%, aligned with on-chain contract)
	PlatformShare     float64       // Platform share (default 10%, aligned with on-chain contract)
	CPMRate           float64       // Reward per 1000 impressions
	CPCRate           float64       // Reward per click
	CPARate           float64       // Reward per conversion
	MinWithdrawal     float64       // Minimum withdrawal amount
	WithdrawalFee     float64       // Withdrawal fee
	InstantReward     bool          // Enable instant reward distribution
	TokenContract     string        // Token contract address
	ChainID           int           // Blockchain chain ID
}

// DefaultRewardConfig returns the default reward configuration matching on-chain 90/10 split.
func DefaultRewardConfig() *RewardConfig {
	return &RewardConfig{
		UserShare:     0.90, // 90% to user AI AGENT wallet
		PlatformShare: 0.10, // 10% to platform
		CPMRate:       0.01,
		CPCRate:       0.05,
		CPARate:       0.50,
		MinWithdrawal: 1.0,
		WithdrawalFee: 0.0,
		InstantReward: true,
	}
}

// ============================================================================
// Event Types
// ============================================================================

// AdEvent represents an ad interaction event.
type AdEvent struct {
	ID              string
	Type            EventType
	AuctionID       string
	UserID          string
	AdID            string
	CampaignID      string
	AdvertiserID    string
	BidPrice        float64
	Context         *EventContext
	Timestamp       time.Time
}

// EventType represents the type of ad event.
type EventType string

const (
	EventImpression EventType = "impression"
	EventClick      EventType = "click"
	EventConversion EventType = "conversion"
	EventView       EventType = "view"
	EventEngagement EventType = "engagement"
)

// EventContext represents the context of an ad event.
type EventContext struct {
	UserEngagement    float64
	AdQuality         float64
	TrafficQuality    float64
	ViewDuration      time.Duration
	ScrollDepth       float64
	ClickPosition     *Position
	ConversionValue   float64
}

// Position represents a 2D position.
type Position struct {
	X float64
	Y float64
}

// ============================================================================
// Reward Calculation Types
// ============================================================================

// RewardCalculator calculates rewards for ad events.
type RewardCalculator interface {
	// Calculate calculates the reward for an event.
	Calculate(ctx context.Context, event *AdEvent) (*RewardCalculation, error)

	// CalculateImpressionReward calculates reward for an impression.
	CalculateImpressionReward(event *AdEvent) (float64, error)

	// CalculateClickReward calculates reward for a click.
	CalculateClickReward(event *AdEvent) (float64, error)

	// CalculateConversionReward calculates reward for a conversion.
	CalculateConversionReward(event *AdEvent) (float64, error)

	// CalculateQualityScore calculates the quality score.
	CalculateQualityScore(event *AdEvent) float64
}

// RewardCalculation represents the result of reward calculation.
type RewardCalculation struct {
	EventID           string
	UserID            string
	EventType         EventType
	GrossRevenue      float64       // Total revenue from advertiser
	UserReward        float64       // User's share of revenue
	PlatformFee       float64       // Platform's share
	BaseRate          float64       // Base reward rate
	QualityScore      float64       // Quality multiplier
	Attribution       *AttributionResult
	CalculatedAt      time.Time
}

// ============================================================================
// Token Distribution Types
// ============================================================================

// TokenDistributor distributes rewards as tokens.
type TokenDistributor interface {
	// Distribute distributes rewards to a user.
	Distribute(ctx context.Context, userID string, amount float64) (*TokenTransfer, error)

	// DistributeInstant distributes rewards instantly.
	DistributeInstant(ctx context.Context, userID string, amount float64) (*TokenTransfer, error)

	// DistributeBatch distributes rewards in batch.
	DistributeBatch(ctx context.Context, distributions []*Distribution) ([]*TokenTransfer, error)

	// GetTransferStatus gets the status of a transfer.
	GetTransferStatus(ctx context.Context, transferID string) (*TransferStatus, error)
}

// Distribution represents a distribution request.
type Distribution struct {
	UserID      string
	Amount      float64
	EventID     string
}

// TokenTransfer represents a token transfer.
type TokenTransfer struct {
	ID            string
	UserID        string
	Amount        float64
	TokenAmount   float64
	TxHash        string
	Status        TransferStatus
	CreatedAt     time.Time
	ConfirmedAt   *time.Time
}

// TransferStatus represents the status of a transfer.
type TransferStatus string

const (
	TransferStatusPending    TransferStatus = "pending"
	TransferStatusSubmitted  TransferStatus = "submitted"
	TransferStatusConfirmed  TransferStatus = "confirmed"
	TransferStatusFailed     TransferStatus = "failed"
)

// ============================================================================
// Balance Management Types
// ============================================================================

// BalanceManager manages user balances.
type BalanceManager interface {
	// Credit credits the user's balance.
	Credit(ctx context.Context, userID string, amount float64) error

	// Debit debits the user's balance.
	Debit(ctx context.Context, userID string, amount float64) error

	// Lock locks a portion of the balance.
	Lock(ctx context.Context, userID string, amount float64) (string, error)

	// Unlock unlocks a locked balance.
	Unlock(ctx context.Context, lockID string) error

	// GetBalance returns the user's balance.
	GetBalance(ctx context.Context, userID string) (*UserBalance, error)

	// GetPending returns the pending balance.
	GetPending(ctx context.Context, userID string) (float64, error)
}

// UserBalance represents a user's balance.
type UserBalance struct {
	UserID          string
	Available       float64       // Available for withdrawal
	Locked          float64       // Locked (e.g., pending withdrawal)
	Pending         float64       // Pending confirmation
	TotalEarned     float64       // Total lifetime earnings
	TotalWithdrawn  float64       // Total withdrawn
	LastUpdate      time.Time
}

// BalanceLock represents a locked balance.
type BalanceLock struct {
	ID              string
	UserID          string
	Amount          float64
	Reason          string
	CreatedAt       time.Time
	ExpiresAt       *time.Time
}

// ============================================================================
// Withdrawal Types
// ============================================================================

// WithdrawalProcessor processes withdrawal requests.
type WithdrawalProcessor interface {
	// Request creates a withdrawal request.
	Request(ctx context.Context, userID string, amount float64) (*WithdrawalRequest, error)

	// Validate validates a withdrawal request.
	Validate(ctx context.Context, request *WithdrawalRequest) error

	// Process processes a withdrawal request.
	Process(ctx context.Context, requestID string) (*WithdrawalResult, error)

	// Cancel cancels a pending withdrawal.
	Cancel(ctx context.Context, requestID string) error

	// GetStatus gets the status of a withdrawal.
	GetStatus(ctx context.Context, requestID string) (*WithdrawalStatus, error)
}

// WithdrawalRequest represents a withdrawal request.
type WithdrawalRequest struct {
	ID              string
	UserID          string
	Amount          float64
	Fee             float64
	NetAmount       float64
	Destination     string        // Wallet address
	Status          WithdrawalStatus
	CreatedAt       time.Time
	ProcessedAt     *time.Time
	CompletedAt     *time.Time
	TxHash          string
}

// WithdrawalStatus represents the status of a withdrawal.
type WithdrawalStatus string

const (
	WithdrawalStatusPending     WithdrawalStatus = "pending"
	WithdrawalStatusProcessing  WithdrawalStatus = "processing"
	WithdrawalStatusCompleted   WithdrawalStatus = "completed"
	WithdrawalStatusFailed      WithdrawalStatus = "failed"
	WithdrawalStatusCancelled   WithdrawalStatus = "cancelled"
)

// WithdrawalResult represents the result of a withdrawal.
type WithdrawalResult struct {
	RequestID       string
	TxHash          string
	Status          WithdrawalStatus
	Error           string
}

// WithdrawalValidator validates withdrawal requests.
type WithdrawalValidator interface {
	// ValidateAmount validates the withdrawal amount.
	ValidateAmount(amount float64, balance float64) error

	// ValidateDestination validates the destination address.
	ValidateDestination(address string) error

	// ValidateRateLimit validates the rate limit.
	ValidateRateLimit(userID string) error

	// ValidateKYC validates KYC status.
	ValidateKYC(userID string) error
}

// WithdrawalQueue manages the withdrawal queue.
type WithdrawalQueue interface {
	// Enqueue adds a withdrawal to the queue.
	Enqueue(ctx context.Context, request *WithdrawalRequest) error

	// Dequeue removes and returns a withdrawal from the queue.
	Dequeue(ctx context.Context) (*WithdrawalRequest, error)

	// Peek returns the next withdrawal without removing it.
	Peek(ctx context.Context) (*WithdrawalRequest, error)

	// Size returns the queue size.
	Size(ctx context.Context) (int, error)
}

// ============================================================================
// Attribution Types
// ============================================================================

// AttributionTracker tracks ad attribution.
type AttributionTracker interface {
	// Attribute attributes a conversion to touchpoints.
	Attribute(ctx context.Context, event *AdEvent) (*AttributionResult, error)

	// RecordTouchpoint records a user touchpoint.
	RecordTouchpoint(ctx context.Context, userID string, touchpoint *Touchpoint) error

	// GetTouchpoints returns a user's touchpoints.
	GetTouchpoints(ctx context.Context, userID string, lookbackWindow time.Duration) ([]*Touchpoint, error)

	// GetConversionPath returns the conversion path.
	GetConversionPath(ctx context.Context, conversionID string) ([]*Touchpoint, error)
}

// AttributionResult represents the result of attribution.
type AttributionResult struct {
	Model           string
	Touchpoints     []*Touchpoint
	CreditShares    map[string]float64
	ConversionPath  []string
	AttributionTime time.Time
}

// Touchpoint represents a user interaction with an ad.
type Touchpoint struct {
	ID              string
	AdID            string
	CampaignID      string
	EventType       EventType
	Timestamp       time.Time
	Weight          float64
}

// AttributionModel represents an attribution model.
type AttributionModel interface {
	// Attribute performs attribution using this model.
	Attribute(touchpoints []*Touchpoint, conversion *AdEvent) (*AttributionResult, error)

	// Name returns the model name.
	Name() string
}

// LastClickModel implements last-click attribution.
type LastClickModel interface {
	Attribute(touchpoints []*Touchpoint) (*AttributionResult, error)
}

// FirstClickModel implements first-click attribution.
type FirstClickModel interface {
	Attribute(touchpoints []*Touchpoint) (*AttributionResult, error)
}

// LinearModel implements linear attribution.
type LinearModel interface {
	Attribute(touchpoints []*Touchpoint) (*AttributionResult, error)
}

// TimeDecayModel implements time-decay attribution.
type TimeDecayModel interface {
	Attribute(touchpoints []*Touchpoint, decayFactor float64) (*AttributionResult, error)
}

// DataDrivenModel implements data-driven attribution.
type DataDrivenModel interface {
	Attribute(touchpoints []*Touchpoint, conversion *AdEvent) (*AttributionResult, error)
}

// ============================================================================
// Revenue Share Types
// ============================================================================

// RevenueShare manages revenue sharing.
type RevenueShare interface {
	// Calculate calculates the revenue share.
	Calculate(totalRevenue float64) (*RevenueSplit, error)

	// Distribute distributes the revenue.
	Distribute(ctx context.Context, split *RevenueSplit) error

	// GetShareConfig returns the share configuration.
	GetShareConfig() *ShareConfig
}

// RevenueSplit represents a revenue split.
type RevenueSplit struct {
	TotalRevenue    float64
	UserShare       float64
	PlatformShare   float64
	ReferrerShare   float64
	CreatorShare    float64
}

// ShareConfig holds revenue sharing configuration.
type ShareConfig struct {
	UserPercent     float64
	PlatformPercent float64
	ReferrerPercent float64
	CreatorPercent  float64
}

// ============================================================================
// Reward History Types
// ============================================================================

// RewardRecord represents a reward record.
type RewardRecord struct {
	ID              string
	UserID          string
	EventID         string
	EventType       EventType
	Amount          float64
	TokenAmount     float64
	TxHash          string
	Status          string
	CreatedAt       time.Time
	ConfirmedAt     *time.Time
}

// RewardStats represents reward statistics.
type RewardStats struct {
	UserID              string
	TotalImpressions    int64
	TotalClicks         int64
	TotalConversions    int64
	TotalEarned         float64
	TotalWithdrawn      float64
	CurrentBalance      float64
	TodayEarned         float64
	ThisWeekEarned      float64
	ThisMonthEarned     float64
	AvgCPM              float64
	AvgCPC              float64
	LastUpdated         time.Time
}

// RewardHistory manages reward history.
type RewardHistory interface {
	// Save saves a reward record.
	Save(ctx context.Context, record *RewardRecord) error

	// Get returns a reward record by ID.
	Get(ctx context.Context, recordID string) (*RewardRecord, error)

	// List returns a user's reward history.
	List(ctx context.Context, userID string, limit int) ([]*RewardRecord, error)

	// ListByEvent returns records for an event.
	ListByEvent(ctx context.Context, eventID string) ([]*RewardRecord, error)

	// GetStats returns reward statistics.
	GetStats(ctx context.Context, userID string) (*RewardStats, error)

	// GetDailyStats returns daily statistics.
	GetDailyStats(ctx context.Context, userID string, days int) ([]*DailyStats, error)
}

// DailyStats represents daily reward statistics.
type DailyStats struct {
	Date            time.Time
	Impressions     int64
	Clicks          int64
	Conversions     int64
	Earnings        float64
}

// ============================================================================
// Blockchain Types
// ============================================================================

// BlockchainClient interacts with the blockchain.
type BlockchainClient interface {
	// SendTransaction sends a transaction.
	SendTransaction(ctx context.Context, tx *TokenTransfer) (*TxReceipt, error)

	// WaitForConfirmation waits for transaction confirmation.
	WaitForConfirmation(ctx context.Context, txHash string) error

	// GetBalance gets the token balance of an address.
	GetBalance(ctx context.Context, address string) (float64, error)

	// GetTransaction gets transaction details.
	GetTransaction(ctx context.Context, txHash string) (*Transaction, error)
}

// TxReceipt represents a transaction receipt.
type TxReceipt struct {
	TxHash          string
	BlockNumber     int64
	GasUsed         int64
	Status          bool
}

// Transaction represents a blockchain transaction.
type Transaction struct {
	Hash            string
	From            string
	To              string
	Value           float64
	GasPrice        int64
	GasLimit        int64
	Nonce           int64
	Status          string
	BlockNumber     int64
	Confirmations   int
	Timestamp       time.Time
}

// ============================================================================
// Wallet Types
// ============================================================================

// WalletManager manages user wallets.
type WalletManager interface {
	// GetWallet returns a user's wallet.
	GetWallet(ctx context.Context, userID string) (*Wallet, error)

	// CreateWallet creates a new wallet for a user.
	CreateWallet(ctx context.Context, userID string) (*Wallet, error)

	// GetAddress returns the wallet address.
	GetAddress(ctx context.Context, userID string) (string, error)

	// ValidateAddress validates a wallet address.
	ValidateAddress(address string) bool
}

// Wallet represents a user wallet.
type Wallet struct {
	UserID          string
	Address         string
	PublicKey       string
	ChainID         int
	CreatedAt       time.Time
}

// ============================================================================
// Notification Types
// ============================================================================

// RewardNotifier sends reward notifications.
type RewardNotifier interface {
	// Notify sends a reward notification.
	Notify(ctx context.Context, userID string, notification *RewardNotification) error

	// NotifyInstantReward notifies about an instant reward.
	NotifyInstantReward(ctx context.Context, userID string, reward *RewardCalculation) error

	// NotifyWithdrawalComplete notifies about completed withdrawal.
	NotifyWithdrawalComplete(ctx context.Context, withdrawal *WithdrawalRequest) error
}

// RewardNotification represents a reward notification.
type RewardNotification struct {
	Type            NotificationType
	Title           string
	Message         string
	Amount          float64
	Timestamp       time.Time
}

// NotificationType represents the type of notification.
type NotificationType string

const (
	NotificationReward        NotificationType = "reward"
	NotificationMilestone     NotificationType = "milestone"
	NotificationWithdrawal    NotificationType = "withdrawal"
	NotificationReferral      NotificationType = "referral"
)

// ============================================================================
// Fraud Detection Types
// ============================================================================

// FraudDetector detects fraudulent activities.
type FraudDetector interface {
	// Check checks if an event is fraudulent.
	Check(ctx context.Context, event *AdEvent) (*FraudCheckResult, error)

	// Report reports a suspicious activity.
	Report(ctx context.Context, userID string, reason string) error

	// GetRiskScore returns the risk score for a user.
	GetRiskScore(ctx context.Context, userID string) (float64, error)
}

// FraudCheckResult represents the result of a fraud check.
type FraudCheckResult struct {
	IsFraudulent    bool
	RiskScore       float64
	Reasons         []string
	Action          FraudAction
}

// FraudAction represents the action to take for fraud.
type FraudAction string

const (
	FraudActionAllow    FraudAction = "allow"
	FraudActionBlock    FraudAction = "block"
	FraudActionReview   FraudAction = "review"
	FraudActionReduce   FraudAction = "reduce"
)

// ============================================================================
// Analytics Types
// ============================================================================

// RewardAnalytics provides analytics for rewards.
type RewardAnalytics interface {
	// GetTopEarners returns the top earning users.
	GetTopEarners(ctx context.Context, limit int) ([]*EarnerStats, error)

	// GetPlatformStats returns platform-wide statistics.
	GetPlatformStats(ctx context.Context) (*PlatformStats, error)

	// GetTrends returns reward trends.
	GetTrends(ctx context.Context, days int) ([]*TrendPoint, error)
}

// EarnerStats represents statistics for a top earner.
type EarnerStats struct {
	UserID          string
	TotalEarned     float64
	ThisMonth       float64
	Impressions     int64
	CTR             float64
	Rank            int
}

// PlatformStats represents platform-wide statistics.
type PlatformStats struct {
	TotalUsers        int64
	ActiveUsers       int64
	TotalDistributed  float64
	TotalWithdrawn    float64
	AvgRewardPerUser  float64
	TotalImpressions  int64
	TotalClicks       int64
}

// TrendPoint represents a data point in a trend.
type TrendPoint struct {
	Date            time.Time
	TotalRewards    float64
	ActiveUsers     int64
	AvgReward       float64
}
