package matching

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestSimpleMatchingEngine_Match(t *testing.T) {
	engine := NewSimpleMatchingEngine(
		&mockRetriever{},
		&mockScorer{},
		&MatchingConfig{
			MaxRetrieveCount:      100,
			MinScore:              0.1,
			Timeout:               100 * time.Millisecond,
			PersonalizationWeight: 0.3,
		},
	)

	req := &MatchRequest{
		RequestID: "req-1",
		Context: &AdContext{
			PageCategory: "tech",
			PageKeywords: []string{"AI", "chip"},
		},
		AdSlot: &AdSlot{
			SlotID:     "slot-1",
			SlotType:   "banner",
			FloorPrice: 0.01,
		},
		Constraints: &MatchConstraints{
			MaxAds: 5,
		},
	}

	result, err := engine.Match(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "req-1", result.RequestID)
	assert.NotNil(t, result.DebugInfo)
}

func TestSimpleMatchingEngine_BatchMatch(t *testing.T) {
	engine := NewSimpleMatchingEngine(
		&mockRetriever{},
		&mockScorer{},
		nil,
	)

	reqs := []*MatchRequest{
		{RequestID: "req-1", AdSlot: &AdSlot{FloorPrice: 0.01}, Constraints: &MatchConstraints{MaxAds: 5}},
		{RequestID: "req-2", AdSlot: &AdSlot{FloorPrice: 0.01}, Constraints: &MatchConstraints{MaxAds: 5}},
	}

	results, err := engine.BatchMatch(context.Background(), reqs)
	assert.NoError(t, err)
	assert.Len(t, results, 2)
}

func TestSimpleMatchingEngine_scoreAd(t *testing.T) {
	engine := NewSimpleMatchingEngine(nil, nil, nil)

	ad := &Ad{
		ID:       "ad-1",
		BidPrice: 1.5,
		Status:   AdStatusActive,
		Targeting: &Targeting{
			Contextual: &ContextualTargeting{
				Categories: []string{"tech"},
				Keywords:   []string{"AI"},
			},
			Behavioral: &BehavioralTargeting{
				Interests: []string{"technology"},
			},
		},
	}
	ctx := &AdContext{
		PageCategory:  "tech",
		PageKeywords:  []string{"AI", "chip"},
		UserInterests: []string{"technology"},
	}

	score := engine.scoreAd(ad, ctx, &AdSlot{})
	assert.NotNil(t, score)
	assert.Greater(t, score.Composite, 0.0)
	assert.LessOrEqual(t, score.Composite, 1.0)
}

func TestSimpleMatchingEngine_predictCTR(t *testing.T) {
	engine := NewSimpleMatchingEngine(nil, nil, nil)

	ad := &Ad{
		BidPrice: 2.0,
		Targeting: &Targeting{
			Contextual: &ContextualTargeting{
				Categories: []string{"tech"},
			},
		},
	}
	ctx := &AdContext{PageCategory: "tech"}

	ctr := engine.predictCTR(ad, ctx)
	assert.Greater(t, ctr, 0.0)
	assert.LessOrEqual(t, ctr, 0.5)
}

func TestSimpleMatchingEngine_predictCVR(t *testing.T) {
	engine := NewSimpleMatchingEngine(nil, nil, nil)

	ad := &Ad{
		Targeting: &Targeting{
			Behavioral: &BehavioralTargeting{
				Interests: []string{"tech"},
			},
		},
	}
	ctx := &AdContext{
		UserInterests: []string{"tech"},
	}

	cvr := engine.predictCVR(ad, ctx)
	assert.GreaterOrEqual(t, cvr, 0.0)
	assert.LessOrEqual(t, cvr, 0.1)
}

func TestSimpleMatchingEngine_calculateRelevance(t *testing.T) {
	engine := NewSimpleMatchingEngine(nil, nil, nil)

	ad := &Ad{
		Targeting: &Targeting{
			Contextual: &ContextualTargeting{
				Keywords: []string{"AI", "chip", "hardware"},
			},
		},
	}
	ctx := &AdContext{
		PageURL:      "https://example.com/ai-chips",
		PageKeywords: []string{"AI", "chip"},
	}

	relevance := engine.calculateRelevance(ad, ctx)
	assert.Greater(t, relevance, 0.0)
	assert.LessOrEqual(t, relevance, 1.0)
}

func TestSimpleMatchingEngine_calculateQuality(t *testing.T) {
	engine := NewSimpleMatchingEngine(nil, nil, nil)

	ad := &Ad{Status: AdStatusActive, DailyBudget: 100, BidType: BidTypeCPC}
	quality := engine.calculateQuality(ad)
	assert.Greater(t, quality, 0.0)
	assert.LessOrEqual(t, quality, 1.0)
}

// mockRetriever implements AdRetriever for testing
type mockRetriever struct{}

func (m *mockRetriever) Retrieve(ctx context.Context, req *RetrieveRequest) ([]*Ad, error) {
	return []*Ad{
		{ID: "ad-1", BidPrice: 1.0, Status: AdStatusActive},
		{ID: "ad-2", BidPrice: 2.0, Status: AdStatusActive},
		{ID: "ad-3", BidPrice: 0.5, Status: AdStatusActive},
	}, nil
}

func (m *mockRetriever) Index(ctx context.Context, ad *Ad) error  { return nil }
func (m *mockRetriever) Remove(ctx context.Context, adID string) error { return nil }
func (m *mockRetriever) Update(ctx context.Context, ad *Ad) error { return nil }
func (m *mockRetriever) Refresh(ctx context.Context) error { return nil }

// mockScorer implements AdScorer for testing
type mockScorer struct{}

func (m *mockScorer) Score(ctx context.Context, ad *Ad, profile *UserProfile, context *AdContext) (*ScoreResult, error) {
	return &ScoreResult{
		CTR:           0.02,
		CVR:           0.005,
		Relevance:     0.8,
		Personalization: 0.5,
		Quality:       0.7,
		Composite:     0.5,
	}, nil
}

func (m *mockScorer) BatchScore(ctx context.Context, ads []*Ad, profile *UserProfile, context *AdContext) ([]*ScoreResult, error) {
	results := make([]*ScoreResult, len(ads))
	for i := range ads {
		results[i] = &ScoreResult{Composite: 0.5}
	}
	return results, nil
}

func (m *mockScorer) ReloadModels(ctx context.Context) error { return nil }
func (m *mockScorer) GetModelInfo() *ModelInfo {
	return &ModelInfo{Name: "mock", Version: "1.0"}
}
