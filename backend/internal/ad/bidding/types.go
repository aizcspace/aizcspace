// Package bidding provides real-time bidding system for ad exchange.
package bidding

import (
	"context"
	"time"
)

// ============================================================================
// Shared Types (from matching package)
// ============================================================================

// AdContext represents the context for ad matching.
type AdContext struct {
	PageURL           string
	PageCategory      string
	PageKeywords      []string
	PageTopics        []string
	UserLocation      *GeoLocation
	UserDevice        *DeviceInfo
	UserTime          time.Time
	UserSession       *SessionInfo
	RecentClicks      []string
	RecentImpressions []string
	UserInterests     []string
}

// GeoLocation represents a geographic location.
type GeoLocation struct {
	Country   string
	Region    string
	City      string
	Latitude  float64
	Longitude float64
}

// DeviceInfo represents device information.
type DeviceInfo struct {
	DeviceType string // mobile, desktop, tablet
	OS         string
	OSVersion  string
	Browser    string
	DeviceID   string
}

// SessionInfo represents user session information.
type SessionInfo struct {
	SessionID    string
	SessionStart time.Time
	PageViews    int
}

// ============================================================================
// Core Types
// ============================================================================

// Exchange represents the ad exchange.
type Exchange interface {
	// HandleBidRequest handles a bid request.
	HandleBidRequest(ctx context.Context, req *BidRequest) (*AuctionResult, error)

	// HandleWinNotice handles a win notice from the DSP.
	HandleWinNotice(ctx context.Context, notice *WinNotice) error

	// RegisterBidder registers a new bidder.
	RegisterBidder(ctx context.Context, bidder *BidderInfo) error

	// UnregisterBidder unregisters a bidder.
	UnregisterBidder(ctx context.Context, bidderID string) error

	// GetBidder returns a bidder by ID.
	GetBidder(bidderID string) (*BidderInfo, error)

	// ListBidders returns all registered bidders.
	ListBidders(ctx context.Context) ([]*BidderInfo, error)

	// GetMetrics returns exchange metrics.
	GetMetrics() *ExchangeMetrics
}

// ExchangeConfig holds configuration for the exchange.
type ExchangeConfig struct {
	AuctionType         string          // "GSP", "VCG"
	Timeout             time.Duration
	MaxBidders          int
	DefaultFloorPrice   float64
	DynamicFloorPrice   bool
	TrafficQuality      float64
	BrandSafetyEnabled  bool
}

// ExchangeMetrics holds metrics for the exchange.
type ExchangeMetrics struct {
	TotalRequests       int64
	TotalAuctions       int64
	TotalWins           int64
	AvgLatency          time.Duration
	TimeoutRate         float64
	FillRate            float64
}

// ============================================================================
// Bid Request/Response Types
// ============================================================================

// BidRequest represents an OpenRTB bid request.
type BidRequest struct {
	ID          string        `json:"id"`
	Imp         []Impression  `json:"imp"`
	Site        *Site         `json:"site,omitempty"`
	App         *App          `json:"app,omitempty"`
	Device      *Device       `json:"device,omitempty"`
	User        *User         `json:"user,omitempty"`
	Test        int           `json:"test"`
	TMax        int           `json:"tmax"`
	WSeat       []string      `json:"wseat,omitempty"`
	BSeat       []string      `json:"bseat,omitempty"`
	AllImps     int           `json:"allimps,omitempty"`
	Cur         []string      `json:"cur,omitempty"`
	WLang       []string      `json:"wlang,omitempty"`
	BCat        []string      `json:"bcat,omitempty"`
	BAdv        []string      `json:"badv,omitempty"`
	BApp        []string      `json:"bapp,omitempty"`
	Source      *Source       `json:"source,omitempty"`
	Regs        *Regs         `json:"regs,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// BidResponse represents an OpenRTB bid response.
type BidResponse struct {
	ID          string        `json:"id"`
	SeatBid     []SeatBid     `json:"seatbid"`
	BidID       string        `json:"bidid,omitempty"`
	Cur         string        `json:"cur"`
	CustomData  string        `json:"customdata,omitempty"`
	NBR         int           `json:"nbr,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Impression represents an impression in the bid request.
type Impression struct {
	ID          string        `json:"id"`
	Metric      []Metric      `json:"metric,omitempty"`
	Banner      *Banner       `json:"banner,omitempty"`
	Video       *Video        `json:"video,omitempty"`
	Audio       *Audio        `json:"audio,omitempty"`
	Native      *Native       `json:"native,omitempty"`
	DisplayManager   string   `json:"displaymanager,omitempty"`
	DisplayManagerVer string  `json:"displaymanagerver,omitempty"`
	Instl       int           `json:"instl,omitempty"`
	TagID       string        `json:"tagid,omitempty"`
	BidFloor    float64       `json:"bidfloor,omitempty"`
	BidFloorCur string        `json:"bidfloorcur,omitempty"`
	ClickBrowser int          `json:"clickbrowser,omitempty"`
	Secure      int           `json:"secure,omitempty"`
	IFrameBuster []string     `json:"iframebuster,omitempty"`
	Exp         int           `json:"exp,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Banner represents a banner impression.
type Banner struct {
	Format      []Format      `json:"format,omitempty"`
	W           int           `json:"w,omitempty"`
	H           int           `json:"h,omitempty"`
	WMax        int           `json:"wmax,omitempty"`
	HMax        int           `json:"hmax,omitempty"`
	WMin        int           `json:"wmin,omitempty"`
	HMin        int           `json:"hmin,omitempty"`
	BType       []int         `json:"btype,omitempty"`
	BAttr       []int         `json:"battr,omitempty"`
	Pos         int           `json:"pos,omitempty"`
	Mimes       []string      `json:"mimes,omitempty"`
	TopFrame    int           `json:"topframe,omitempty"`
	ExpDir      []int         `json:"expdir,omitempty"`
	Api         []int         `json:"api,omitempty"`
	Id          string        `json:"id,omitempty"`
	Vcm         int           `json:"vcm,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Video represents a video impression.
type Video struct {
	Mimes       []string      `json:"mimes"`
	MinDuration int           `json:"minduration,omitempty"`
	MaxDuration int           `json:"maxduration,omitempty"`
	Protocols   []int         `json:"protocols,omitempty"`
	W           int           `json:"w,omitempty"`
	H           int           `json:"h,omitempty"`
	StartDelay  int           `json:"startdelay,omitempty"`
	Sequence    int           `json:"sequence,omitempty"`
	BAttr       []int         `json:"battr,omitempty"`
	MaxExtended int           `json:"maxextended,omitempty"`
	MinBitrate  int           `json:"minbitrate,omitempty"`
	MaxBitrate  int           `json:"maxbitrate,omitempty"`
	BoxingAllowed int         `json:"boxingallowed,omitempty"`
	PlaybackMethod []int      `json:"playbackmethod,omitempty"`
	Delivery    []int         `json:"delivery,omitempty"`
	Pos         int           `json:"pos,omitempty"`
	CompanionAd []Banner      `json:"companionad,omitempty"`
	Api         []int         `json:"api,omitempty"`
	CompanionType []int       `json:"companiontype,omitempty"`
	Skip        int           `json:"skip,omitempty"`
	SkipMin     int           `json:"skipmin,omitempty"`
	SkipAfter   int           `json:"skipafter,omitempty"`
	FeedType    int           `json:"feedtype,omitempty"`
	BidFloor    float64       `json:"bidfloor,omitempty"`
	BidFloorCur string        `json:"bidfloorcur,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Audio represents an audio impression.
type Audio struct {
	Mimes       []string      `json:"mimes"`
	MinDuration int           `json:"minduration,omitempty"`
	MaxDuration int           `json:"maxduration,omitempty"`
	Protocols   []int         `json:"protocols,omitempty"`
	StartDelay  int           `json:"startdelay,omitempty"`
	Sequence    int           `json:"sequence,omitempty"`
	BAttr       []int         `json:"battr,omitempty"`
	MaxExtended int           `json:"maxextended,omitempty"`
	MinBitrate  int           `json:"minbitrate,omitempty"`
	MaxBitrate  int           `json:"maxbitrate,omitempty"`
	Delivery    []int         `json:"delivery,omitempty"`
	CompanionAd []Banner      `json:"companionad,omitempty"`
	Api         []int         `json:"api,omitempty"`
	CompanionType []int       `json:"companiontype,omitempty"`
	MaxSeq      int           `json:"maxseq,omitempty"`
	Feed        int           `json:"feed,omitempty"`
	Stitched    int           `json:"stitched,omitempty"`
	Nvol        int           `json:"nvol,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Native represents a native impression.
type Native struct {
	Request     string        `json:"request"`
	Ver         string        `json:"ver,omitempty"`
	Api         []int         `json:"api,omitempty"`
	BAttr       []int         `json:"battr,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Site represents the site object.
type Site struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	Domain      string        `json:"domain,omitempty"`
	Cat         []string      `json:"cat,omitempty"`
	SectionCat  []string      `json:"sectioncat,omitempty"`
	PageCat     []string      `json:"pagecat,omitempty"`
	Page        string        `json:"page,omitempty"`
	Ref         string        `json:"ref,omitempty"`
	Search      string        `json:"search,omitempty"`
	Mobile      int           `json:"mobile,omitempty"`
	Privacypolicy int         `json:"privacypolicy,omitempty"`
	Publisher   *Publisher    `json:"publisher,omitempty"`
	Content     *Content      `json:"content,omitempty"`
	Keywords    string        `json:"keywords,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// App represents the app object.
type App struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	Bundle      string        `json:"bundle,omitempty"`
	Domain      string        `json:"domain,omitempty"`
	StoreURL    string        `json:"storeurl,omitempty"`
	Cat         []string      `json:"cat,omitempty"`
	SectionCat  []string      `json:"sectioncat,omitempty"`
	PageCat     []string      `json:"pagecat,omitempty"`
	Ver         string        `json:"ver,omitempty"`
	Privacypolicy int         `json:"privacypolicy,omitempty"`
	Paid        int           `json:"paid,omitempty"`
	Publisher   *Publisher    `json:"publisher,omitempty"`
	Content     *Content      `json:"content,omitempty"`
	Keywords    string        `json:"keywords,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Device represents the device object.
type Device struct {
	UA          string        `json:"ua,omitempty"`
	Geo         *Geo          `json:"geo,omitempty"`
	Dnt         int           `json:"dnt,omitempty"`
	Lmt         int           `json:"lmt,omitempty"`
	IP          string        `json:"ip,omitempty"`
	IPv6        string        `json:"ipv6,omitempty"`
	Devicetype  int           `json:"devicetype,omitempty"`
	Make        string        `json:"make,omitempty"`
	Model       string        `json:"model,omitempty"`
	OS          string        `json:"os,omitempty"`
	OSV         string        `json:"osv,omitempty"`
	Hwv         string        `json:"hwv,omitempty"`
	H           int           `json:"h,omitempty"`
	W           int           `json:"w,omitempty"`
	Ppi         int           `json:"ppi,omitempty"`
	Pxratio     float64       `json:"pxratio,omitempty"`
	JS          int           `json:"js,omitempty"`
	Geofetch    int           `json:"geofetch,omitempty"`
	Flashver    string        `json:"flashver,omitempty"`
	Language    string        `json:"language,omitempty"`
	Carrier     string        `json:"carrier,omitempty"`
	Mccmnc      string        `json:"mccmnc,omitempty"`
	Connectiontype int        `json:"connectiontype,omitempty"`
	Ifa         string        `json:"ifa,omitempty"`
	Didsha1     string        `json:"didsha1,omitempty"`
	Didmd5      string        `json:"didmd5,omitempty"`
	Dpidsha1    string        `json:"dpidsha1,omitempty"`
	Dpidmd5     string        `json:"dpidmd5,omitempty"`
	Macsha1     string        `json:"macsha1,omitempty"`
	Macmd5      string        `json:"macmd5,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// User represents the user object.
type User struct {
	ID          string        `json:"id,omitempty"`
	BuyerUID    string        `json:"buyeruid,omitempty"`
	Year        int           `json:"yob,omitempty"`
	Gender      string        `json:"gender,omitempty"`
	Keywords    string        `json:"keywords,omitempty"`
	CustomData  string        `json:"customdata,omitempty"`
	Geo         *Geo          `json:"geo,omitempty"`
	Data        []Data        `json:"data,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Geo represents the geo object.
type Geo struct {
	Lat         float64       `json:"lat,omitempty"`
	Lon         float64       `json:"lon,omitempty"`
	Type        int           `json:"type,omitempty"`
	Country     string        `json:"country,omitempty"`
	Region      string        `json:"region,omitempty"`
	RegionFIPS104 string      `json:"regionfips104,omitempty"`
	Metro       string        `json:"metro,omitempty"`
	City        string        `json:"city,omitempty"`
	Zip         string        `json:"zip,omitempty"`
	UTC         int           `json:"utcoffset,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Publisher represents the publisher object.
type Publisher struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	Cat         []string      `json:"cat,omitempty"`
	Domain      string        `json:"domain,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Content represents the content object.
type Content struct {
	ID          string        `json:"id,omitempty"`
	Episode     int           `json:"episode,omitempty"`
	Title       string        `json:"title,omitempty"`
	Series      string        `json:"series,omitempty"`
	Season      string        `json:"season,omitempty"`
	Artist      string        `json:"artist,omitempty"`
	Genre       string        `json:"genre,omitempty"`
	Album       string        `json:"album,omitempty"`
	Isrc        string        `json:"isrc,omitempty"`
	Producer    *Producer     `json:"producer,omitempty"`
	URL         string        `json:"url,omitempty"`
	Cat         []string      `json:"cat,omitempty"`
	Prodq       int           `json:"prodq,omitempty"`
	Videoquality int          `json:"videoquality,omitempty"`
	Context     int           `json:"context,omitempty"`
	Contentrating string      `json:"contentrating,omitempty"`
	UserRating  string        `json:"userrating,omitempty"`
	QAGMediaRating int        `json:"qagmediarating,omitempty"`
	Keywords    string        `json:"keywords,omitempty"`
	LiveStream  int           `json:"livestream,omitempty"`
	SourceRelationship int    `json:"sourcerelationship,omitempty"`
	Len         int           `json:"len,omitempty"`
	Language    string        `json:"language,omitempty"`
	Embeddable  int           `json:"embeddable,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Producer represents the producer object.
type Producer struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	Cat         []string      `json:"cat,omitempty"`
	Domain      string        `json:"domain,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Data represents the data object.
type Data struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	Segment     []Segment     `json:"segment,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Segment represents a data segment.
type Segment struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	Value       string        `json:"value,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Source represents the source object.
type Source struct {
	FD          int           `json:"fd,omitempty"`
	TID         string        `json:"tid,omitempty"`
	PChain      string        `json:"pchain,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Regs represents the regulations object.
type Regs struct {
	COPPA       int           `json:"coppa,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Format represents a format specification.
type Format struct {
	W           int           `json:"w,omitempty"`
	H           int           `json:"h,omitempty"`
	WRatio      int           `json:"wratio,omitempty"`
	HRatio      int           `json:"hratio,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Metric represents a metric.
type Metric struct {
	Type        string        `json:"type"`
	Value       float64       `json:"value"`
	Vendor      string        `json:"vendor,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// SeatBid represents a seat bid.
type SeatBid struct {
	Bid         []Bid         `json:"bid"`
	Seat        string        `json:"seat,omitempty"`
	Group       int           `json:"group,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// Bid represents a bid.
type Bid struct {
	ID          string        `json:"id"`
	ImpID       string        `json:"impid"`
	Price       float64       `json:"price"`
	NURL        string        `json:"nurl,omitempty"`
	BURL        string        `json:"burl,omitempty"`
	LURL        string        `json:"lurl,omitempty"`
	AdM         string        `json:"adm,omitempty"`
	AdID        string        `json:"adid,omitempty"`
	AdDomain    []string      `json:"adomain,omitempty"`
	Bundle      string        `json:"bundle,omitempty"`
	IURL        string        `json:"iurl,omitempty"`
	Cid         string        `json:"cid,omitempty"`
	Crid        string        `json:"crid,omitempty"`
	Tactic      string        `json:"tactic,omitempty"`
	Cat         []string      `json:"cat,omitempty"`
	Attr        []int         `json:"attr,omitempty"`
	Api         int           `json:"api,omitempty"`
	Protocol    int           `json:"protocol,omitempty"`
	QAGMediaRating int        `json:"qagmediarating,omitempty"`
	Exp         int           `json:"exp,omitempty"`
	Ext         interface{}   `json:"ext,omitempty"`
}

// ============================================================================
// Auction Types
// ============================================================================

// Auction represents an auction instance.
type Auction struct {
	ID              string
	Request         *BidRequest
	Status          AuctionStatus
	StartTime       time.Time
	Deadline        time.Time
	Bids            []*Bid
	Winner          *Bid
	ClearingPrice   float64
	Bidders         []string
	Responses       map[string]*BidResponse
}

// AuctionStatus represents the status of an auction.
type AuctionStatus string

const (
	AuctionStatusPending   AuctionStatus = "pending"
	AuctionStatusActive    AuctionStatus = "active"
	AuctionStatusClosed    AuctionStatus = "closed"
	AuctionStatusCompleted AuctionStatus = "completed"
)

// AuctionResult represents the result of an auction.
type AuctionResult struct {
	AuctionID       string
	Winner          *Bid
	ClearingPrice   float64
	SecondPrice     float64
	Latency         time.Duration
	BidCount        int
}

// AuctionEngine executes auction algorithms.
type AuctionEngine interface {
	// Run executes the auction.
	Run(auction *Auction) (*AuctionResult, error)

	// RunGSP runs a GSP auction.
	RunGSP(auction *Auction) (*AuctionResult, error)

	// RunVCG runs a VCG auction.
	RunVCG(auction *Auction) (*AuctionResult, error)
}

// AuctionConfig holds auction configuration.
type AuctionConfig struct {
	Type                string
	FloorPrice          float64
	MinBidIncrement     float64
}

// ============================================================================
// Bidder Types
// ============================================================================

// Bidder represents a demand-side platform.
type Bidder interface {
	// Bid places a bid for the given impression.
	Bid(ctx context.Context, req *BidRequest) (*BidResponse, error)

	// Validate validates the bidder's response.
	Validate(response *BidResponse) error

	// GetInfo returns bidder information.
	GetInfo() *BidderInfo

	// IsHealthy checks if the bidder is healthy.
	IsHealthy() bool
}

// BidderInfo holds information about a bidder.
type BidderInfo struct {
	ID              string
	Name            string
	Endpoint        string
	QPSLimit        int
	Timeout         time.Duration
	SeatID          string
	Status          BidderStatus
	SupportedFormats []string
	LastHealthCheck time.Time
}

// BidderStatus represents the status of a bidder.
type BidderStatus string

const (
	BidderStatusActive   BidderStatus = "active"
	BidderStatusInactive BidderStatus = "inactive"
	BidderStatusBlocked  BidderStatus = "blocked"
)

// BidderRegistry manages bidders.
type BidderRegistry interface {
	// Register registers a new bidder.
	Register(bidder *BidderInfo) error

	// Unregister unregisters a bidder.
	Unregister(bidderID string) error

	// Get returns a bidder by ID.
	Get(bidderID string) (*BidderInfo, error)

	// List returns all registered bidders.
	List() []*BidderInfo

	// GetActive returns all active bidders.
	GetActive() []*BidderInfo

	// UpdateHealth updates the health status of a bidder.
	UpdateHealth(bidderID string, healthy bool) error
}

// BidderConnector connects to bidders.
type BidderConnector interface {
	// Connect establishes a connection to the bidder.
	Connect(ctx context.Context, bidder *BidderInfo) error

	// Send sends a bid request to the bidder.
	Send(ctx context.Context, bidder *BidderInfo, req *BidRequest) (*BidResponse, error)

	// Close closes the connection.
	Close(bidderID string) error
}

// BidValidator validates bids.
type BidValidator interface {
	// ValidateRequest validates a bid request.
	ValidateRequest(req *BidRequest) error

	// ValidateResponse validates a bid response.
	ValidateResponse(resp *BidResponse) error

	// ValidateBid validates an individual bid.
	ValidateBid(bid *Bid, imp *Impression) error
}

// BidStrategy defines bidding strategies.
type BidStrategy interface {
	// CalculateBid calculates the bid price.
	CalculateBid(ctx context.Context, imp *Impression, context *BidContext) (float64, error)

	// Name returns the strategy name.
	Name() string
}

// BidContext holds context for bid calculation.
type BidContext struct {
	UserProfile     interface{}
	Campaign        interface{}
	HistoricalCTR   float64
	HistoricalCVR   float64
	RemainingBudget float64
}

// ============================================================================
// Win Notice Types
// ============================================================================

// WinNotice represents a win notification.
type WinNotice struct {
	AuctionID       string
	BidID           string
	ImpressionID    string
	ClearingPrice   float64
	Timestamp       time.Time
	AdMarkup        string
	NURL            string
	BURL            string
}

// WinNoticeHandler handles win notifications.
type WinNoticeHandler interface {
	// Handle processes a win notice.
	Handle(ctx context.Context, notice *WinNotice) error

	// Send sends billing notification.
	SendBillingNotice(ctx context.Context, notice *WinNotice) error
}

// ============================================================================
// Pricing Types
// ============================================================================

// PriceFloorManager manages price floors.
type PriceFloorManager interface {
	// GetFloor returns the price floor for an impression.
	GetFloor(ctx context.Context, imp *Impression) (float64, error)

	// SetFloor sets the price floor for a placement.
	SetFloor(ctx context.Context, placementID string, floor float64) error

	// OptimizeFloor optimizes price floors dynamically.
	OptimizeFloor(ctx context.Context, placementID string) (float64, error)
}

// PriceOptimizer optimizes prices.
type PriceOptimizer interface {
	// Optimize optimizes the clearing price.
	Optimize(ctx context.Context, auction *Auction) (float64, error)

	// PredictFloor predicts the optimal floor price.
	PredictFloor(ctx context.Context, context *AdContext) (float64, error)
}

// ============================================================================
// Budget Types
// ============================================================================

// BudgetController controls campaign budgets.
type BudgetController interface {
	// Charge charges the campaign budget.
	Charge(campaignID string, amount float64) error

	// Check checks if the campaign has budget.
	Check(campaignID string) (bool, float64)

	// GetRemaining returns the remaining budget.
	GetRemaining(campaignID string) (float64, error)

	// Refund refunds a charge.
	Refund(campaignID string, amount float64) error
}

// BudgetPacer paces budget spending.
type BudgetPacer interface {
	// CalculatePace calculates the spending pace.
	CalculatePace(campaignID string) (float64, error)

	// ShouldBid determines if the campaign should bid.
	ShouldBid(campaignID string) bool
}

// BudgetAlert sends budget alerts.
type BudgetAlert interface {
	// SendAlert sends a budget alert.
	SendAlert(campaignID string, alertType BudgetAlertType) error
}

// BudgetAlertType represents the type of budget alert.
type BudgetAlertType string

const (
	BudgetAlertLow     BudgetAlertType = "low"
	BudgetAlertDepleted BudgetAlertType = "depleted"
	BudgetAlertExceeded BudgetAlertType = "exceeded"
)

// ============================================================================
// Targeting Types
// ============================================================================

// FrequencyCapManager manages frequency caps.
type FrequencyCapManager interface {
	// Check checks if the user has exceeded the frequency cap.
	Check(ctx context.Context, userID string, campaignID string, cap FrequencyCap) (bool, error)

	// Increment increments the frequency count.
	Increment(ctx context.Context, userID string, campaignID string) error

	// GetCount returns the current frequency count.
	GetCount(ctx context.Context, userID string, campaignID string) (int, error)

	// Reset resets the frequency count.
	Reset(ctx context.Context, userID string, campaignID string) error
}

// FrequencyCap represents a frequency cap.
type FrequencyCap struct {
	Impressions     int
	Clicks          int
	TimeWindow      time.Duration
}

// GeoTargeter handles geo targeting.
type GeoTargeter interface {
	// Match checks if the location matches the targeting.
	Match(location *Geo, target *GeoTargeting) bool

	// CalculateDistance calculates the distance between two locations.
	CalculateDistance(loc1 *Geo, loc2 *Geo) float64
}

// GeoTargeting represents geo targeting criteria.
type GeoTargeting struct {
	IncludedRegions []string
	ExcludedRegions []string
	Radius          float64
	Center          *Geo
}

// TimeTargeter handles time-based targeting.
type TimeTargeter interface {
	// Match checks if the time matches the targeting.
	Match(t time.Time, target *TimeTargeting) bool

	// GetLocalTime gets the local time for a timezone.
	GetLocalTime(t time.Time, timezone string) time.Time
}

// TimeTargeting represents time-based targeting criteria.
type TimeTargeting struct {
	DaysOfWeek      []int
	HoursOfDay      []int
	TimeZones       []string
}

// ============================================================================
// Extended Types (GAAS specific)
// ============================================================================

// FLContext represents federated learning context.
type FLContext struct {
	UserEmbedding   []float32
	PrivacyLevel    int
	ModelVersion    string
}

// UserProfile represents user profile from matching system.
type UserProfile struct {
	ID              string
	Embedding       []float32
	Interests       []string
	IntentSignals   []string
}
