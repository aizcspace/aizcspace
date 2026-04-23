package matching

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// SimpleMatchingEngine implements a basic matching engine.
type SimpleMatchingEngine struct {
	retriever AdRetriever
	scorer    AdScorer
	config    *MatchingConfig
}

// NewSimpleMatchingEngine creates a new SimpleMatchingEngine.
func NewSimpleMatchingEngine(retriever AdRetriever, scorer AdScorer, config *MatchingConfig) *SimpleMatchingEngine {
	if config == nil {
		config = &MatchingConfig{
			MaxRetrieveCount:      100,
			MinScore:              0.1,
			Timeout:               100 * time.Millisecond,
			PersonalizationWeight: 0.3,
		}
	}
	return &SimpleMatchingEngine{
		retriever: retriever,
		scorer:    scorer,
		config:    config,
	}
}

// Match performs ad matching for a request.
func (e *SimpleMatchingEngine) Match(ctx context.Context, req *MatchRequest) (*MatchResult, error) {
	startTime := time.Now()

	// 1. Retrieve candidate ads
	retrieveReq := &RetrieveRequest{
		UserProfile:     nil, // Will be built if needed
		Context:         req.Context,
		AdSlot:          req.AdSlot,
		MaxCount:        e.config.MaxRetrieveCount,
		MinQualityScore: e.config.MinScore,
	}

	candidates, err := e.retriever.Retrieve(ctx, retrieveReq)
	if err != nil {
		return nil, fmt.Errorf("retrieve ads: %w", err)
	}

	retrievalTime := time.Since(startTime)

	// 2. Score candidates
	scoredAds := make([]*MatchedAd, 0, len(candidates))
	scoringStart := time.Now()

	for _, ad := range candidates {
		score := e.scoreAd(ad, req.Context, req.AdSlot)
		if score.Composite >= e.config.MinScore {
			scoredAds = append(scoredAds, &MatchedAd{
				Ad:             ad,
				Score:          score.Composite,
				CTRScore:       score.CTR,
				CVRScore:       score.CVR,
				RelevanceScore: score.Relevance,
				PersonalScore:  score.Personalization,
				BidPrice:       ad.BidPrice,
				Reason:         e.generateReason(score),
			})
		}
	}

	scoringTime := time.Since(scoringStart)

	// 3. Rank by composite score
	rankingStart := time.Now()
	sort.Slice(scoredAds, func(i, j int) bool {
		return scoredAds[i].Score > scoredAds[j].Score
	})

	// Apply constraints
	maxAds := req.Constraints.MaxAds
	if maxAds == 0 {
		maxAds = 5 // Default
	}
	if len(scoredAds) > maxAds {
		scoredAds = scoredAds[:maxAds]
	}

	// Assign rankings
	for i, ad := range scoredAds {
		ad.Ranking = i + 1
	}

	rankingTime := time.Since(rankingStart)

	return &MatchResult{
		RequestID: req.RequestID,
		Ads:       scoredAds,
		Latency:   time.Since(startTime),
		DebugInfo: &MatchDebugInfo{
			RetrievalCount: len(candidates),
			ScoredCount:    len(scoredAds),
			FilteredCount:  len(candidates) - len(scoredAds),
			RetrievalTime:  retrievalTime,
			ScoringTime:    scoringTime,
			RankingTime:    rankingTime,
		},
	}, nil
}

// scoreAd scores an ad based on multiple factors.
func (e *SimpleMatchingEngine) scoreAd(ad *Ad, context *AdContext, slot *AdSlot) *ScoreResult {
	result := &ScoreResult{}

	// CTR prediction (simplified)
	result.CTR = e.predictCTR(ad, context)

	// CVR prediction (simplified)
	result.CVR = e.predictCVR(ad, context)

	// Relevance score
	result.Relevance = e.calculateRelevance(ad, context)

	// Personalization score (placeholder)
	result.Personalization = 0.5

	// Quality score
	result.Quality = e.calculateQuality(ad)

	// Composite score with weights
	result.Composite = result.CTR*0.35 +
		result.CVR*0.25 +
		result.Relevance*0.25 +
		result.Personalization*0.10 +
		result.Quality*0.05

	return result
}

// predictCTR predicts click-through rate.
func (e *SimpleMatchingEngine) predictCTR(ad *Ad, context *AdContext) float64 {
	// Base CTR
	ctr := 0.01 // 1% base

	// Category relevance boost
	if context != nil && ad.Targeting != nil {
		if ad.Targeting.Contextual != nil {
			for _, cat := range ad.Targeting.Contextual.Categories {
				if strings.Contains(context.PageCategory, cat) {
					ctr += 0.02
					break
				}
			}
		}
	}

	// Bid price correlation (higher bids often mean better ads)
	if ad.BidPrice > 1.0 {
		ctr += 0.005
	}

	// Cap at reasonable values
	if ctr > 0.5 {
		ctr = 0.5
	}

	return ctr
}

// predictCVR predicts conversion rate.
func (e *SimpleMatchingEngine) predictCVR(ad *Ad, context *AdContext) float64 {
	// Base CVR (typically much lower than CTR)
	cvr := 0.001 // 0.1% base

	// Intent signals boost
	if context != nil && len(context.UserInterests) > 0 && ad.Targeting != nil {
		if ad.Targeting.Behavioral != nil {
			for _, interest := range context.UserInterests {
				for _, targetInterest := range ad.Targeting.Behavioral.Interests {
					if strings.EqualFold(interest, targetInterest) {
						cvr += 0.002
						break
					}
				}
			}
		}
	}

	// Cap
	if cvr > 0.1 {
		cvr = 0.1
	}

	return cvr
}

// calculateRelevance calculates contextual relevance.
func (e *SimpleMatchingEngine) calculateRelevance(ad *Ad, context *AdContext) float64 {
	if context == nil || ad.Targeting == nil {
		return 0.5
	}

	score := 0.5
	matches := 0
	total := 0

	// Keyword matching
	if ad.Targeting.Contextual != nil && len(ad.Targeting.Contextual.Keywords) > 0 {
		total += len(ad.Targeting.Contextual.Keywords)
		pageText := strings.ToLower(context.PageURL + " " + strings.Join(context.PageKeywords, " "))
		for _, kw := range ad.Targeting.Contextual.Keywords {
			if strings.Contains(pageText, strings.ToLower(kw)) {
				matches++
			}
		}
	}

	if total > 0 {
		score = 0.3 + 0.7*float64(matches)/float64(total)
	}

	return math.Min(score, 1.0)
}

// calculateQuality calculates ad quality score.
func (e *SimpleMatchingEngine) calculateQuality(ad *Ad) float64 {
	quality := 0.5

	// Active status bonus
	if ad.Status == AdStatusActive {
		quality += 0.2
	}

	// Budget check
	if ad.DailyBudget > 0 {
		quality += 0.1
	}

	// Bid type preference
	if ad.BidType == BidTypeCPC || ad.BidType == BidTypeCPA {
		quality += 0.1 // Performance-based bidding preferred
	}

	return math.Min(quality, 1.0)
}

// generateReason generates a human-readable scoring reason.
func (e *SimpleMatchingEngine) generateReason(score *ScoreResult) string {
	reasons := []string{}

	if score.CTR > 0.03 {
		reasons = append(reasons, "高点击率")
	}
	if score.CVR > 0.005 {
		reasons = append(reasons, "高转化率")
	}
	if score.Relevance > 0.7 {
		reasons = append(reasons, "内容相关")
	}
	if score.Personalization > 0.7 {
		reasons = append(reasons, "个性化匹配")
	}

	if len(reasons) == 0 {
		return "基础匹配"
	}

	return strings.Join(reasons, ", ")
}

// BatchMatch performs batch matching.
func (e *SimpleMatchingEngine) BatchMatch(ctx context.Context, reqs []*MatchRequest) ([]*MatchResult, error) {
	results := make([]*MatchResult, len(reqs))
	for i, req := range reqs {
		result, err := e.Match(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("match request %d: %w", i, err)
		}
		results[i] = result
	}
	return results, nil
}

// WarmUp preloads data.
func (e *SimpleMatchingEngine) WarmUp(ctx context.Context) error {
	// Preload any necessary data
	return nil
}

// Reload reloads configuration.
func (e *SimpleMatchingEngine) Reload(config *MatchingConfig) error {
	e.config = config
	return nil
}

// GetMetrics returns engine metrics.
func (e *SimpleMatchingEngine) GetMetrics() *MatchingMetrics {
	return &MatchingMetrics{
		CTRModelVersion: "1.0.0",
		CVRModelVersion: "1.0.0",
	}
}
