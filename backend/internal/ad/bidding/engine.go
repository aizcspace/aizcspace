package bidding

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

// RealTimeBidder implements real-time bidding algorithm.
type RealTimeBidder interface {
	// ProcessBidRequest processes a bid request and returns a bid response.
	ProcessBidRequest(ctx context.Context, req *BidRequest) (*BidResponse, error)

	// CalculateBidPrice calculates the optimal bid price for an impression.
	CalculateBidPrice(ctx context.Context, imp *Impression, context *BidContext) (float64, error)

	// SelectWinner selects the winning bid from all bids.
	SelectWinner(bids []*Bid) (*Bid, float64, error)
}

// realTimeBidder implements RealTimeBidder.
type realTimeBidder struct {
	mu          sync.RWMutex
	bidders     map[string]*BidderInfo
	auctionCfg  *AuctionConfig
	priceFloor  float64
}

// NewRealTimeBidder creates a new RealTimeBidder.
func NewRealTimeBidder(cfg *AuctionConfig) RealTimeBidder {
	if cfg == nil {
		cfg = &AuctionConfig{
			Type:            "GSP",
			FloorPrice:      0.01,
			MinBidIncrement: 0.001,
		}
	}
	return &realTimeBidder{
		bidders:    make(map[string]*BidderInfo),
		auctionCfg: cfg,
		priceFloor: cfg.FloorPrice,
	}
}

// ProcessBidRequest processes a bid request.
func (b *realTimeBidder) ProcessBidRequest(ctx context.Context, req *BidRequest) (*BidResponse, error) {
	// 1. Validate request
	if err := b.validateRequest(req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// 2. Collect bids from all bidders
	bids := make([]*Bid, 0)
	deadline := time.Now().Add(time.Duration(req.TMax) * time.Millisecond)

	b.mu.RLock()
	bidders := make([]*BidderInfo, 0, len(b.bidders))
	for _, bidder := range b.bidders {
		if bidder.Status == BidderStatusActive {
			bidders = append(bidders, bidder)
		}
	}
	b.mu.RUnlock()

	// Concurrent bidding with timeout
	bidCh := make(chan *Bid, len(bidders))
	var wg sync.WaitGroup

	for _, bidder := range bidders {
		wg.Add(1)
		go func(bidder *BidderInfo) {
			defer wg.Done()
			bid, err := b.requestBid(ctx, bidder, req, deadline)
			if err == nil && bid != nil {
				bidCh <- bid
			}
		}(bidder)
	}

	// Close channel when all goroutines complete
	go func() {
		wg.Wait()
		close(bidCh)
	}()

	// Collect bids
	for bid := range bidCh {
		bids = append(bids, bid)
	}

	// 3. Select winner
	winner, clearingPrice, err := b.SelectWinner(bids)
	if err != nil {
		return nil, err
	}

	// 4. Build response
	seatBid := SeatBid{
		Bid:  []Bid{*winner},
		Seat: winner.ID,
	}

	return &BidResponse{
		ID:      req.ID,
		SeatBid: []SeatBid{seatBid},
		BidID:   winner.ID,
		Cur:     "USD",
	}, nil
}

// CalculateBidPrice calculates bid price using quality score and predicted performance.
func (b *realTimeBidder) CalculateBidPrice(ctx context.Context, imp *Impression, bidCtx *BidContext) (float64, error) {
	// Base bid calculation
	baseBid := imp.BidFloor
	if baseBid == 0 {
		baseBid = b.priceFloor
	}

	// Quality score (0-1)
	qualityScore := b.calculateQualityScore(bidCtx)

	// Predicted CTR (0-1)
	predictedCTR := bidCtx.HistoricalCTR
	if predictedCTR == 0 {
		predictedCTR = 0.01 // Default 1% CTR
	}

	// Predicted CVR (0-1)
	predictedCVR := bidCtx.HistoricalCVR
	if predictedCVR == 0 {
		predictedCVR = 0.001 // Default 0.1% CVR
	}

	// Value-based bidding formula:
	// bid = baseBid * qualityScore * (1 + predictedCTR * 10 + predictedCVR * 100)
	valueMultiplier := 1.0 + predictedCTR*10 + predictedCVR*100
	bid := baseBid * qualityScore * valueMultiplier

	// Budget pacing adjustment
	if bidCtx.RemainingBudget > 0 {
		pacingFactor := b.calculatePacingFactor(bidCtx)
		bid *= pacingFactor
	}

	// Ensure minimum bid
	if bid < baseBid {
		bid = baseBid
	}

	return bid, nil
}

// calculateQualityScore calculates quality score based on campaign and creative.
func (b *realTimeBidder) calculateQualityScore(ctx *BidContext) float64 {
	score := 0.5 // Base score

	// Historical performance bonus
	if ctx.HistoricalCTR > 0.05 {
		score += 0.2
	} else if ctx.HistoricalCTR > 0.02 {
		score += 0.1
	}

	if ctx.HistoricalCVR > 0.01 {
		score += 0.2
	} else if ctx.HistoricalCVR > 0.005 {
		score += 0.1
	}

	// Cap at 1.0
	if score > 1.0 {
		score = 1.0
	}

	return score
}

// calculatePacingFactor calculates budget pacing factor.
func (b *realTimeBidder) calculatePacingFactor(ctx *BidContext) float64 {
	// Simple pacing: reduce bid as budget depletes
	// More sophisticated pacing would consider time of day, competition, etc.
	return 1.0
}

// SelectWinner selects the winning bid using GSP (Generalized Second Price) auction.
func (b *realTimeBidder) SelectWinner(bids []*Bid) (*Bid, float64, error) {
	if len(bids) == 0 {
		return nil, 0, fmt.Errorf("no bids received")
	}

	// Sort bids by price descending
	sort.Slice(bids, func(i, j int) bool {
		return bids[i].Price > bids[j].Price
	})

	winner := bids[0]

	// GSP: winner pays price of second highest bidder + min increment
	var clearingPrice float64
	if len(bids) > 1 {
		clearingPrice = bids[1].Price + b.auctionCfg.MinBidIncrement
	} else {
		// Only one bid - pay floor price
		clearingPrice = b.auctionCfg.FloorPrice
	}

	// Ensure winner pays at least their bid floor if they have one
	if clearingPrice > winner.Price {
		clearingPrice = winner.Price
	}

	return winner, clearingPrice, nil
}

// validateRequest validates a bid request.
func (b *realTimeBidder) validateRequest(req *BidRequest) error {
	if req.ID == "" {
		return fmt.Errorf("request ID is required")
	}
	if len(req.Imp) == 0 {
		return fmt.Errorf("at least one impression is required")
	}
	return nil
}

// requestBid sends a bid request to a bidder.
func (b *realTimeBidder) requestBid(ctx context.Context, bidder *BidderInfo, req *BidRequest, deadline time.Time) (*Bid, error) {
	// Create context with deadline
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	// Simulate bid request (in real implementation, this would be an HTTP call)
	// For now, generate a mock bid based on floor price
	imp := req.Imp[0]

	// Simple bidding strategy: bid slightly above floor
	bidPrice := imp.BidFloor * 1.5
	if bidPrice < b.priceFloor {
		bidPrice = b.priceFloor * 2
	}

	return &Bid{
		ID:     fmt.Sprintf("bid-%s-%d", bidder.ID, time.Now().UnixNano()),
		ImpID:  imp.ID,
		Price:  bidPrice,
		AdID:   bidder.ID,
		Cid:    bidder.SeatID,
		Crid:   "creative-1",
	}, nil
}

// RegisterBidder registers a new bidder.
func (b *realTimeBidder) RegisterBidder(bidder *BidderInfo) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.bidders[bidder.ID] = bidder
}

// UnregisterBidder unregisters a bidder.
func (b *realTimeBidder) UnregisterBidder(bidderID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.bidders, bidderID)
}
