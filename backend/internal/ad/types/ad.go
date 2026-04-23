// Package types provides shared types for ad module
package types

import (
	"time"
)

// JSONB is a custom type for PostgreSQL JSONB fields
type JSONB map[string]interface{}

// Ad represents an advertisement
type Ad struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	CampaignID   string    `json:"campaign_id" gorm:"index"`
	AdvertiserID string    `json:"advertiser_id" gorm:"index"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	ImageURL     string    `json:"image_url"`
	LandingURL   string    `json:"landing_url"`
	BidType      string    `json:"bid_type"` // CPM, CPC, CPA
	BidPrice     float64   `json:"bid_price"`
	DailyBudget  float64   `json:"daily_budget"`
	Status       string    `json:"status"` // active, paused, deleted
	Targeting    JSONB     `json:"targeting" gorm:"type:jsonb"`
	Embedding    JSONB     `json:"embedding" gorm:"type:jsonb"`
	Impressions  int64     `json:"impressions"`
	Clicks       int64     `json:"clicks"`
	Conversions  int64     `json:"conversions"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Campaign represents an ad campaign
type Campaign struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	AdvertiserID  string    `json:"advertiser_id" gorm:"index"`
	Name          string    `json:"name"`
	TotalBudget   float64   `json:"total_budget"`
	DailyBudget   float64   `json:"daily_budget"`
	Spent         float64   `json:"spent"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
	Goal          string    `json:"goal"` // brand, traffic, conversion
	Status        string    `json:"status"`
	Impressions   int64     `json:"impressions"`
	Clicks        int64     `json:"clicks"`
	Conversions   int64     `json:"conversions"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Advertiser represents an advertiser
type Advertiser struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	CompanyName     string    `json:"company_name"`
	BusinessLicense string    `json:"business_license"`
	Balance         float64   `json:"balance"`
	CreditLimit     float64   `json:"credit_limit"`
	Status          string    `json:"status"` // pending, approved, rejected, suspended
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// UserReward represents user reward record
type UserReward struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	UserID      string    `json:"user_id" gorm:"index"`
	EventID     string    `json:"event_id"`
	EventType   string    `json:"event_type"` // impression, click, conversion
	Amount      float64   `json:"amount"`
	TokenAmount float64   `json:"token_amount"`
	TxHash      string    `json:"tx_hash"`
	ChainID     int       `json:"chain_id"`
	Status      string    `json:"status"` // pending, confirmed, failed
	CreatedAt   time.Time `json:"created_at"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
}

// FLClient represents a federated learning client
type FLClient struct {
	ID             string    `json:"id" gorm:"primaryKey"`
	UserID         string    `json:"user_id" gorm:"index"`
	Status         string    `json:"status"` // online, offline, training
	LastHeartbeat  time.Time `json:"last_heartbeat"`
	TotalRounds    int       `json:"total_rounds"`
	ModelVersion   string    `json:"model_version"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AdCampaign represents an ad campaign for on-chain operations
type AdCampaign struct {
	ID                string    `json:"id"`
	AdvertiserAgentID uint64    `json:"advertiser_agent_id"`
	Name              string    `json:"name"`
	TotalBudget       float64   `json:"total_budget"`
	DailyBudget       float64   `json:"daily_budget"`
	TokenType         uint8     `json:"token_type"` // 1=AIZC, 2=AIT
	StartTime         time.Time `json:"start_time"`
	EndTime           time.Time `json:"end_time"`
	Goal              uint8     `json:"goal"` // 1=brand, 2=traffic, 3=conversion
	Status            uint8     `json:"status"`
}

// AdImpression represents an ad impression for on-chain operations
type AdImpression struct {
	ID              uint64    `json:"id"`
	AdID            uint64    `json:"ad_id"`
	CampaignID      uint64    `json:"campaign_id"`
	UserAgentID     uint64    `json:"user_agent_id"`
	UserAddr        string    `json:"user_addr"`
	AdvertiserAgentID uint64  `json:"advertiser_agent_id"`
	BidPrice        float64   `json:"bid_price"`
	TokenType       uint8     `json:"token_type"`
	UserReward      float64   `json:"user_reward"`
	PlatformFee     float64   `json:"platform_fee"`
	Timestamp       time.Time `json:"timestamp"`
	IsClicked       bool      `json:"is_clicked"`
	IsConverted     bool      `json:"is_converted"`
}

// FLRound represents a federated learning round
type FLRound struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	RoundNum      int       `json:"round_num"`
	Status        string    `json:"status"` // pending, in_progress, completed, failed
	SelectedClients int     `json:"selected_clients"`
	ReceivedUpdates int     `json:"received_updates"`
	GlobalModel   JSONB     `json:"global_model" gorm:"type:jsonb"`
	StartedAt     time.Time `json:"started_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// MatchRequest represents an ad matching request
type MatchRequest struct {
	RequestID   string    `json:"request_id"`
	UserID      string    `json:"user_id"`
	DeviceID    string    `json:"device_id"`
	PageURL     string    `json:"page_url"`
	PageCategory string   `json:"page_category"`
	Keywords    []string  `json:"keywords"`
	AdSlot      *AdSlot   `json:"ad_slot"`
}

// AdSlot represents an ad slot
type AdSlot struct {
	ID       string `json:"id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	AdType   string `json:"ad_type"` // banner, video, native
	FloorPrice float64 `json:"floor_price"`
}

// MatchResult represents an ad matching result
type MatchResult struct {
	RequestID string      `json:"request_id"`
	Ads       []*MatchedAd `json:"ads"`
	Latency   int64       `json:"latency"` // ms
}

// MatchedAd represents a matched ad
type MatchedAd struct {
	AdID           string  `json:"ad_id"`
	CampaignID     string  `json:"campaign_id"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	ImageURL       string  `json:"image_url"`
	LandingURL     string  `json:"landing_url"`
	Score          float64 `json:"score"`
	CTRScore       float64 `json:"ctr_score"`
	CVRScore       float64 `json:"cvr_score"`
	RelevanceScore float64 `json:"relevance_score"`
	BidPrice       float64 `json:"bid_price"`
	Ranking        int     `json:"ranking"`
}

// BidRequest represents a bid request
type BidRequest struct {
	ID     string `json:"id"`
	Imp    []Imp  `json:"imp"`
	Site   *Site  `json:"site,omitempty"`
	App    *App   `json:"app,omitempty"`
	Device *Device `json:"device,omitempty"`
	User   *User  `json:"user,omitempty"`
	TMax   int    `json:"tmax"`
}

// Imp represents an impression
type Imp struct {
	ID       string  `json:"id"`
	Banner   *Banner `json:"banner,omitempty"`
	Video    *Video  `json:"video,omitempty"`
	BidFloor float64 `json:"bidfloor"`
}

// Banner represents a banner ad
type Banner struct {
	W int `json:"w"`
	H int `json:"h"`
}

// Video represents a video ad
type Video struct {
	Mimes       []string `json:"mimes"`
	MinDuration int      `json:"minduration"`
	MaxDuration int      `json:"maxduration"`
	W           int      `json:"w"`
	H           int      `json:"h"`
}

// Site represents a website
type Site struct {
	ID     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Domain string `json:"domain,omitempty"`
	Page   string `json:"page,omitempty"`
}

// App represents a mobile app
type App struct {
	ID     string `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Bundle string `json:"bundle,omitempty"`
}

// Device represents a device
type Device struct {
	UA         string `json:"ua,omitempty"`
	IP         string `json:"ip,omitempty"`
	Geo        *Geo   `json:"geo,omitempty"`
	DeviceType int    `json:"devicetype,omitempty"`
}

// Geo represents geographic information
type Geo struct {
	Country string  `json:"country,omitempty"`
	Region  string  `json:"region,omitempty"`
	City    string  `json:"city,omitempty"`
	Lat     float64 `json:"lat,omitempty"`
	Lon     float64 `json:"lon,omitempty"`
}

// User represents a user
type User struct {
	ID    string `json:"id,omitempty"`
	BuyerUID string `json:"buyeruid,omitempty"`
}

// BidResponse represents a bid response
type BidResponse struct {
	ID      string    `json:"id"`
	SeatBid []SeatBid `json:"seatbid"`
	BidID   string    `json:"bidid,omitempty"`
	Cur     string    `json:"cur"`
}

// SeatBid represents a seat bid
type SeatBid struct {
	Seat string `json:"seat,omitempty"`
	Bid  []Bid  `json:"bid"`
}

// Bid represents a bid
type Bid struct {
	ID       string  `json:"id"`
	ImpID    string  `json:"impid"`
	Price    float64 `json:"price"`
	AdID     string  `json:"adid,omitempty"`
	NURL     string  `json:"nurl,omitempty"`
	AdMarkup string  `json:"adm,omitempty"`
	Width    int     `json:"w,omitempty"`
	Height   int     `json:"h,omitempty"`
}
