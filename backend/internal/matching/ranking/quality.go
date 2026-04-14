package ranking

import (
	"math"

	"gaas-platform/backend/internal/matching/vector"
)

// QualityScorer scores products by quality metrics
type QualityScorer struct{}

// NewQualityScorer creates a new quality scorer
func NewQualityScorer() *QualityScorer {
	return &QualityScorer{}
}

// Score calculates quality score based on rating, reviews, sales, conversion
func (s *QualityScorer) Score(product *vector.Product) float64 {
	if product == nil {
		return 0
	}

	// Rating score (5-star to 0-1)
	ratingScore := product.Rating / 5.0

	// Review count score (log normalized)
	reviewScore := math.Min(math.Log(float64(product.ReviewCount)+1)/10, 1.0)

	// Sales count score (log normalized)
	salesScore := math.Min(math.Log(float64(product.SalesCount)+1)/12, 1.0)

	// Conversion rate score (already 0-1)
	cvrScore := product.ConvertRate
	if cvrScore <= 0 {
		cvrScore = 0.1 // Minimum baseline for products without conversion data
	}

	// Weighted combination: rating 30% + reviews 20% + sales 30% + cvr 20%
	return ratingScore*0.3 + reviewScore*0.2 + salesScore*0.3 + cvrScore*0.2
}
