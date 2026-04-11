package ranking

import (
	"math"
	"time"

	"gaas-platform/backend/internal/matching/vector"
)

// PopularityScorer scores products by popularity
type PopularityScorer struct{}

// NewPopularityScorer creates a new popularity scorer
func NewPopularityScorer() *PopularityScorer {
	return &PopularityScorer{}
}

// Score calculates popularity score based on sales velocity
func (s *PopularityScorer) Score(product *vector.Product) float64 {
	if product == nil {
		return 0.5
	}

	// Calculate based on sales velocity
	// CreatedAt is Unix milliseconds
	createdTime := time.Unix(product.CreatedAt/1000, 0)
	if createdTime.IsZero() {
		createdTime = time.Now()
	}
	
	daysActive := time.Since(createdTime).Hours() / 24
	if daysActive <= 0 {
		daysActive = 1
	}

	avgDailySales := float64(product.SalesCount) / daysActive

	// Recent sales (last 24h) - in production would query analytics
	// For now, assume 20% of average is recent
	recentSales := avgDailySales * 0.2

	if avgDailySales == 0 {
		return 0.5
	}

	hotRatio := recentSales / avgDailySales

	// Normalize: 1x=0.5, 2x=0.8, 3x+=1.0, <0.5x=0.2
	if hotRatio >= 3 {
		return 1.0
	} else if hotRatio >= 2 {
		return 0.8
	} else if hotRatio >= 1 {
		return 0.5 + (hotRatio-1)*0.3
	} else {
		return math.Max(0.1, hotRatio*0.4)
	}
}
