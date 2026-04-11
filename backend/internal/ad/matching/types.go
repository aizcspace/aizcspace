// Package matching provides ad matching and recommendation engine.
package matching

import (
	"context"
	"time"
)

// ============================================================================
// Core Types
// ============================================================================

// MatchRequest represents an ad matching request.
type MatchRequest struct {
	RequestID       string
	UserID          string
	DeviceID        string
	Context         *AdContext
	AdSlot          *AdSlot
	Constraints     *MatchConstraints
	Timestamp       time.Time
}

// MatchResult represents the result of ad matching.
type MatchResult struct {
	RequestID       string
	Ads             []*MatchedAd
	Latency         time.Duration
	Profile         *UserProfile
	DebugInfo       *MatchDebugInfo
}

// MatchedAd represents a matched advertisement.
type MatchedAd struct {
	Ad              *Ad
	Score           float64
	CTRScore        float64
	CVRScore        float64
	RelevanceScore  float64
	PersonalScore   float64
	BidPrice        float64
	Ranking         int
	Reason          string
}

// Ad represents an advertisement.
type Ad struct {
	ID              string
	CampaignID      string
	AdvertiserID    string
	Title           string
	Description     string
	ImageURL        string
	LandingURL      string
	Targeting       *Targeting
	BidType         BidType
	BidPrice        float64
	DailyBudget     float64
	Status          AdStatus
	CreatedAt       time.Time
	Embedding       []float32
}

// BidType represents the bidding type.
type BidType string

const (
	BidTypeCPM BidType = "CPM"
	BidTypeCPC BidType = "CPC"
	BidTypeCPA BidType = "CPA"
)

// AdStatus represents the status of an ad.
type AdStatus string

const (
	AdStatusActive    AdStatus = "active"
	AdStatusPaused    AdStatus = "paused"
	AdStatusEnded     AdStatus = "ended"
	AdStatusPending   AdStatus = "pending"
	AdStatusRejected  AdStatus = "rejected"
)

// AdContext represents the context for ad matching.
type AdContext struct {
	PageURL          string
	PageCategory     string
	PageKeywords     []string
	PageTopics       []string
	UserLocation     *GeoLocation
	UserDevice       *DeviceInfo
	UserTime         time.Time
	UserSession      *SessionInfo
	RecentClicks     []string
	RecentImpressions []string
	UserInterests    []string
}

// AdSlot represents an ad placement slot.
type AdSlot struct {
	SlotID          string
	SlotType        string
	Width           int
	Height          int
	FloorPrice      float64
	AllowedFormats  []string
	AllowedTypes    []BidType
}

// MatchConstraints represents constraints for matching.
type MatchConstraints struct {
	MaxAds          int
	MinQualityScore float64
	ExcludedAds     []string
	RequiredCategories []string
	BrandSafetyLevel string
}

// MatchDebugInfo holds debug information for matching.
type MatchDebugInfo struct {
	RetrievalCount  int
	ScoredCount     int
	FilteredCount   int
	RetrievalTime   time.Duration
	ScoringTime     time.Duration
	RankingTime     time.Duration
}

// ============================================================================
// Matching Engine Interface
// ============================================================================

// MatchingEngine performs ad matching.
type MatchingEngine interface {
	// Match matches ads for a given request.
	Match(ctx context.Context, req *MatchRequest) (*MatchResult, error)

	// BatchMatch performs batch matching for multiple requests.
	BatchMatch(ctx context.Context, reqs []*MatchRequest) ([]*MatchResult, error)

	// WarmUp preloads necessary data.
	WarmUp(ctx context.Context) error

	// Reload reloads the engine configuration.
	Reload(config *MatchingConfig) error

	// GetMetrics returns engine metrics.
	GetMetrics() *MatchingMetrics
}

// MatchingConfig holds configuration for the matching engine.
type MatchingConfig struct {
	MaxRetrieveCount     int
	MinScore             float64
	Timeout              time.Duration
	CacheEnabled         bool
	CacheTTL             time.Duration
	CTRModelPath         string
	CVRModelPath         string
	PersonalizationWeight float64
	ColdStartStrategy    string
}

// MatchingMetrics holds metrics for the matching engine.
type MatchingMetrics struct {
	TotalRequests      int64
	TotalMatches       int64
	AvgLatency         time.Duration
	CacheHitRate       float64
	CTRModelVersion    string
	CVRModelVersion    string
}

// ============================================================================
// User Profile Interface
// ============================================================================

// UserProfileBuilder builds user profiles.
type UserProfileBuilder interface {
	// Build builds a user profile for the given user.
	Build(ctx context.Context, userID string, context *AdContext) (*UserProfile, error)

	// BuildColdStart builds a profile for new users.
	BuildColdStart(context *AdContext) *UserProfile

	// Update updates a user profile with new data.
	Update(ctx context.Context, userID string, events []*UserEvent) error

	// GetEmbedding returns the user's embedding vector.
	GetEmbedding(ctx context.Context, userID string) ([]float32, error)

	// GetHistory returns user's ad interaction history.
	GetHistory(ctx context.Context, userID string, limit int) ([]*UserEvent, error)
}

// UserProfile represents a user's advertising profile.
type UserProfile struct {
	UserID           string
	Demographics     *Demographics
	GeoPreference    *GeoPreference
	DevicePreference *DevicePreference
	Interests        []Interest
	IntentSignals    []IntentSignal
	ConsumptionLevel string
	Embedding        []float32
	RealtimeFeatures map[string]interface{}
	PrivacyLevel     int
	LastUpdate       time.Time
}

// Demographics represents user demographic information.
type Demographics struct {
	AgeRange        string
	Gender          string
	IncomeLevel     string
	Education       string
	Occupation      string
}

// GeoPreference represents user's geographic preferences.
type GeoPreference struct {
	HomeLocation    *GeoLocation
	WorkLocation    *GeoLocation
	FrequentLocations []*GeoLocation
	PreferredRegions []string
}

// GeoLocation represents a geographic location.
type GeoLocation struct {
	Latitude        float64
	Longitude       float64
	Country         string
	Region          string
	City            string
	PostalCode      string
}

// DevicePreference represents user's device preferences.
type DevicePreference struct {
	PreferredOS     string
	PreferredDevice string
	ScreenSize      string
	ConnectionType  string
}

// DeviceInfo represents device information.
type DeviceInfo struct {
	OS              string
	OSVersion       string
	DeviceType      string
	DeviceModel     string
	Browser         string
	BrowserVersion  string
	ScreenWidth     int
	ScreenHeight    int
	Language        string
}

// SessionInfo represents a user session.
type SessionInfo struct {
	SessionID       string
	StartTime       time.Time
	PageViews       int
	Duration        time.Duration
	Referrer        string
}

// Interest represents a user interest.
type Interest struct {
	Category        string
	Subcategory     string
	Score           float64
	Source          string
	LastUpdated     time.Time
}

// IntentSignal represents a user intent signal.
type IntentSignal struct {
	Type            string
	Category        string
	Strength        float64
	Timestamp       time.Time
}

// UserEvent represents a user interaction event.
type UserEvent struct {
	ID              string
	UserID          string
	Type            EventType
	AdID            string
	CampaignID      string
	Context         *AdContext
	Timestamp       time.Time
}

// EventType represents the type of user event.
type EventType string

const (
	EventTypeImpression EventType = "impression"
	EventTypeClick      EventType = "click"
	EventTypeConversion EventType = "conversion"
	EventTypeView       EventType = "view"
)

// ============================================================================
// Ad Retrieval Interface
// ============================================================================

// AdRetriever retrieves candidate ads.
type AdRetriever interface {
	// Retrieve retrieves candidate ads based on user profile and context.
	Retrieve(ctx context.Context, req *RetrieveRequest) ([]*Ad, error)

	// Index indexes a new ad for retrieval.
	Index(ctx context.Context, ad *Ad) error

	// Remove removes an ad from the index.
	Remove(ctx context.Context, adID string) error

	// Update updates an ad in the index.
	Update(ctx context.Context, ad *Ad) error

	// Refresh refreshes the retrieval index.
	Refresh(ctx context.Context) error
}

// RetrieveRequest represents an ad retrieval request.
type RetrieveRequest struct {
	UserProfile     *UserProfile
	Context         *AdContext
	AdSlot          *AdSlot
	MaxCount        int
	MinQualityScore float64
}

// AdIndexer indexes ads for efficient retrieval.
type AdIndexer interface {
	// BuildIndex builds the ad index.
	BuildIndex(ctx context.Context, ads []*Ad) error

	// Search searches the index for matching ads.
	Search(ctx context.Context, query *IndexQuery) ([]*Ad, error)

	// Add adds an ad to the index.
	Add(ctx context.Context, ad *Ad) error

	// Delete deletes an ad from the index.
	Delete(ctx context.Context, adID string) error

	// Optimize optimizes the index.
	Optimize(ctx context.Context) error
}

// IndexQuery represents an index search query.
type IndexQuery struct {
	Keywords        []string
	Categories      []string
	GeoTarget       *GeoLocation
	DeviceTarget    string
	TimeTarget      time.Time
	UserEmbedding   []float32
	TopK            int
}

// EmbeddingRetriever retrieves ads using vector similarity.
type EmbeddingRetriever interface {
	// Search searches for similar ads using embeddings.
	Search(ctx context.Context, userEmbedding []float32, topK int) ([]*Ad, error)

	// UpdateEmbeddings updates ad embeddings.
	UpdateEmbeddings(ctx context.Context, adEmbeddings map[string][]float32) error

	// GetEmbedding returns the embedding for an ad.
	GetEmbedding(ctx context.Context, adID string) ([]float32, error)
}

// ============================================================================
// Ad Scoring Interface
// ============================================================================

// AdScorer scores ads based on relevance and predicted performance.
type AdScorer interface {
	// Score scores an ad for the given user profile and context.
	Score(ctx context.Context, ad *Ad, profile *UserProfile, context *AdContext) (*ScoreResult, error)

	// BatchScore scores multiple ads in batch.
	BatchScore(ctx context.Context, ads []*Ad, profile *UserProfile, context *AdContext) ([]*ScoreResult, error)

	// ReloadModels reloads the scoring models.
	ReloadModels(ctx context.Context) error

	// GetModelInfo returns information about the scoring models.
	GetModelInfo() *ModelInfo
}

// ScoreResult represents the result of ad scoring.
type ScoreResult struct {
	CTR               float64
	CVR               float64
	Relevance         float64
	Personalization   float64
	Quality           float64
	Composite         float64
}

// ModelInfo holds information about a scoring model.
type ModelInfo struct {
	Name            string
	Version         string
	LastUpdated     time.Time
	AUC             float64
	TrainingSamples int64
}

// CTRModel predicts click-through rate.
type CTRModel interface {
	// Predict predicts the CTR for an ad.
	Predict(ctx context.Context, features *CTRFeatures) (float64, error)

	// BatchPredict predicts CTRs for multiple ads.
	BatchPredict(ctx context.Context, features []*CTRFeatures) ([]float64, error)
}

// CTRFeatures represents features for CTR prediction.
type CTRFeatures struct {
	UserFeatures    map[string]float64
	AdFeatures      map[string]float64
	ContextFeatures map[string]float64
	InteractionFeatures map[string]float64
}

// CVRModel predicts conversion rate.
type CVRModel interface {
	// Predict predicts the CVR for an ad.
	Predict(ctx context.Context, features *CVRFeatures) (float64, error)

	// BatchPredict predicts CVRs for multiple ads.
	BatchPredict(ctx context.Context, features []*CVRFeatures) ([]float64, error)
}

// CVRFeatures represents features for CVR prediction.
type CVRFeatures struct {
	UserFeatures    map[string]float64
	AdFeatures      map[string]float64
	ContextFeatures map[string]float64
	PostClickFeatures map[string]float64
}

// RelevanceModel scores ad relevance.
type RelevanceModel interface {
	// Score scores the relevance of an ad to the context.
	Score(ad *Ad, context *AdContext) float64
}

// ============================================================================
// Personalization Interface
// ============================================================================

// PersonalizationEngine personalizes ad ranking.
type PersonalizationEngine interface {
	// Rerank reranks ads based on personalization.
	Rerank(ctx context.Context, ads []*MatchedAd, profile *UserProfile) ([]*MatchedAd, error)

	// CalculatePersonalization calculates the personalization score.
	CalculatePersonalization(ctx context.Context, ad *Ad, profile *UserProfile) (float64, error)

	// Learn learns from user feedback.
	Learn(ctx context.Context, feedback *UserFeedback) error
}

// UserFeedback represents user feedback on ads.
type UserFeedback struct {
	UserID          string
	AdID            string
	Action          FeedbackAction
	Context         *AdContext
	Timestamp       time.Time
}

// FeedbackAction represents the type of user feedback.
type FeedbackAction string

const (
	FeedbackActionClick      FeedbackAction = "click"
	FeedbackActionSkip       FeedbackAction = "skip"
	FeedbackActionLike       FeedbackAction = "like"
	FeedbackActionDislike    FeedbackAction = "dislike"
	FeedbackActionConversion FeedbackAction = "conversion"
	FeedbackActionHide       FeedbackAction = "hide"
)

// ColdStartHandler handles cold start scenarios.
type ColdStartHandler interface {
	// Handle handles cold start for a new user.
	Handle(ctx context.Context, userID string, context *AdContext) ([]*Ad, error)

	// GetPopularAds returns popular ads as fallback.
	GetPopularAds(ctx context.Context, category string, limit int) ([]*Ad, error)

	// GetTrendingAds returns trending ads.
	GetTrendingAds(ctx context.Context, limit int) ([]*Ad, error)
}

// ============================================================================
// Context Processing Interface
// ============================================================================

// ContextProcessor processes ad context.
type ContextProcessor interface {
	// Parse parses the raw context.
	Parse(ctx context.Context, rawContext map[string]interface{}) (*AdContext, error)

	// Enrich enriches the context with additional data.
	Enrich(ctx context.Context, context *AdContext) error

	// ExtractFeatures extracts features from the context.
	ExtractFeatures(context *AdContext) map[string]interface{}
}

// Targeting represents ad targeting criteria.
type Targeting struct {
	Geo             *GeoTargeting
	Demographic     *DemographicTargeting
	Device          *DeviceTargeting
	Time            *TimeTargeting
	Contextual      *ContextualTargeting
	Behavioral      *BehavioralTargeting
}

// GeoTargeting represents geographic targeting.
type GeoTargeting struct {
	IncludedRegions []string
	ExcludedRegions []string
	Radius          float64
	Center          *GeoLocation
}

// DemographicTargeting represents demographic targeting.
type DemographicTargeting struct {
	AgeRanges       []string
	Genders         []string
	IncomeLevels    []string
}

// DeviceTargeting represents device targeting.
type DeviceTargeting struct {
	OSTypes         []string
	DeviceTypes     []string
	Browsers        []string
}

// TimeTargeting represents time-based targeting.
type TimeTargeting struct {
	DaysOfWeek      []int
	HoursOfDay      []int
	TimeZones       []string
}

// ContextualTargeting represents contextual targeting.
type ContextualTargeting struct {
	Keywords        []string
	Categories      []string
	Topics          []string
}

// BehavioralTargeting represents behavioral targeting.
type BehavioralTargeting struct {
	Interests       []string
	InMarket        []string
	LifeEvents      []string
	Retargeting     bool
}

// ============================================================================
// Filter Interface
// ============================================================================

// AdFilter filters ads based on various criteria.
type AdFilter interface {
	// Filter filters the ads based on criteria.
	Filter(ctx context.Context, ads []*Ad, constraints *MatchConstraints) ([]*Ad, error)

	// CheckBrandSafety checks brand safety.
	CheckBrandSafety(ctx context.Context, ad *Ad, context *AdContext) (bool, error)

	// CheckFrequencyCap checks frequency cap.
	CheckFrequencyCap(ctx context.Context, userID string, adID string) (bool, error)

	// CheckBudget checks if ad has budget.
	CheckBudget(ctx context.Context, adID string) (bool, error)
}

// ============================================================================
// AB Testing Interface
// ============================================================================

// ABTestPlatform manages A/B tests.
type ABTestPlatform interface {
	// CreateTest creates a new A/B test.
	CreateTest(ctx context.Context, config *ABTestConfig) (*ABTest, error)

	// GetVariant returns the variant for a user.
	GetVariant(ctx context.Context, testID string, userID string) (string, error)

	// RecordOutcome records an outcome for a test.
	RecordOutcome(ctx context.Context, testID string, userID string, outcome *TestOutcome) error

	// GetResults returns the results of a test.
	GetResults(ctx context.Context, testID string) (*ABTestResults, error)
}

// ABTestConfig holds configuration for an A/B test.
type ABTestConfig struct {
	Name            string
	Description     string
	Variants        []string
	TrafficSplit    map[string]float64
	StartTime       time.Time
	EndTime         time.Time
	SuccessMetric   string
}

// ABTest represents an A/B test.
type ABTest struct {
	ID              string
	Config          *ABTestConfig
	Status          string
	CreatedAt       time.Time
}

// TestOutcome represents an outcome of an A/B test.
type TestOutcome struct {
	Variant         string
	Metric          string
	Value           float64
	Timestamp       time.Time
}

// ABTestResults represents the results of an A/B test.
type ABTestResults struct {
	TestID          string
	VariantStats    map[string]*VariantStats
	Winner          string
	Confidence      float64
}

// VariantStats holds statistics for a variant.
type VariantStats struct {
	Impressions     int64
	Clicks          int64
	Conversions     int64
	CTR             float64
	CVR             float64
	Lift            float64
}
