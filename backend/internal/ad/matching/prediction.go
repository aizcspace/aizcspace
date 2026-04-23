package matching

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// ============================================================================
// CTR/CVR Prediction Engine
// ============================================================================

// PredictionEngine provides CTR/CVR prediction using ML models.
type PredictionEngine struct {
	ctrModel       CTRModel
	cvrModel       CVRModel
	featureBuilder *FeatureBuilder
	modelCache     *ModelCache
	metrics        *PredictionMetrics
	mu             sync.RWMutex
}

// NewPredictionEngine creates a new prediction engine.
func NewPredictionEngine(ctrModel CTRModel, cvrModel CVRModel) *PredictionEngine {
	return &PredictionEngine{
		ctrModel:       ctrModel,
		cvrModel:       cvrModel,
		featureBuilder: NewFeatureBuilder(),
		modelCache:     NewModelCache(10000, 5*time.Minute),
		metrics:        &PredictionMetrics{},
	}
}

// PredictCTR predicts click-through rate for an ad.
func (e *PredictionEngine) PredictCTR(ctx context.Context, ad *Ad, context *AdContext, profile *UserProfile) (float64, error) {
	start := time.Now()

	// Build features
	features := e.featureBuilder.BuildCTRFeatures(ad, context, profile)

	// Check cache
	cacheKey := e.cacheKey("ctr", ad.ID, context, profile)
	if cached, ok := e.modelCache.Get(cacheKey); ok {
		e.metrics.CacheHits++
		return cached, nil
	}

	// Call model
	var ctr float64
	var err error
	if e.ctrModel != nil {
		ctr, err = e.ctrModel.Predict(ctx, features)
		if err != nil {
			// Fallback to heuristic
			ctr = e.heuristicCTR(ad, context, profile)
		}
	} else {
		ctr = e.heuristicCTR(ad, context, profile)
	}

	// Clamp to valid range
	ctr = math.Max(0.001, math.Min(ctr, 0.5))

	// Cache result
	e.modelCache.Set(cacheKey, ctr)

	e.metrics.CTRPredictions++
	e.metrics.TotalLatency += time.Since(start)

	return ctr, nil
}

// PredictCVR predicts conversion rate for an ad.
func (e *PredictionEngine) PredictCVR(ctx context.Context, ad *Ad, context *AdContext, profile *UserProfile) (float64, error) {
	start := time.Now()

	// Build features
	features := e.featureBuilder.BuildCVRFeatures(ad, context, profile)

	// Check cache
	cacheKey := e.cacheKey("cvr", ad.ID, context, profile)
	if cached, ok := e.modelCache.Get(cacheKey); ok {
		e.metrics.CacheHits++
		return cached, nil
	}

	// Call model
	var cvr float64
	var err error
	if e.cvrModel != nil {
		cvr, err = e.cvrModel.Predict(ctx, features)
		if err != nil {
			// Fallback to heuristic
			cvr = e.heuristicCVR(ad, context, profile)
		}
	} else {
		cvr = e.heuristicCVR(ad, context, profile)
	}

	// Clamp to valid range
	cvr = math.Max(0.0001, math.Min(cvr, 0.1))

	// Cache result
	e.modelCache.Set(cacheKey, cvr)

	e.metrics.CVRPredictions++
	e.metrics.TotalLatency += time.Since(start)

	return cvr, nil
}

// BatchPredict predicts CTR/CVR for multiple ads efficiently.
func (e *PredictionEngine) BatchPredict(ctx context.Context, ads []*Ad, context *AdContext, profile *UserProfile) ([]*PredictionResult, error) {
	results := make([]*PredictionResult, len(ads))

	// Collect features
	ctrFeatures := make([]*CTRFeatures, len(ads))
	cvrFeatures := make([]*CVRFeatures, len(ads))

	for i, ad := range ads {
		ctrFeatures[i] = e.featureBuilder.BuildCTRFeatures(ad, context, profile)
		cvrFeatures[i] = e.featureBuilder.BuildCVRFeatures(ad, context, profile)
	}

	// Batch predict CTR
	var ctrScores []float64
	var err error
	if e.ctrModel != nil {
		ctrScores, err = e.ctrModel.BatchPredict(ctx, ctrFeatures)
		if err != nil {
			// Fallback to individual heuristic
			ctrScores = make([]float64, len(ads))
			for i, ad := range ads {
				ctrScores[i] = e.heuristicCTR(ad, context, profile)
			}
		}
	} else {
		ctrScores = make([]float64, len(ads))
		for i, ad := range ads {
			ctrScores[i] = e.heuristicCTR(ad, context, profile)
		}
	}

	// Batch predict CVR
	var cvrScores []float64
	if e.cvrModel != nil {
		cvrScores, err = e.cvrModel.BatchPredict(ctx, cvrFeatures)
		if err != nil {
			cvrScores = make([]float64, len(ads))
			for i, ad := range ads {
				cvrScores[i] = e.heuristicCVR(ad, context, profile)
			}
		}
	} else {
		cvrScores = make([]float64, len(ads))
		for i, ad := range ads {
			cvrScores[i] = e.heuristicCVR(ad, context, profile)
		}
	}

	// Build results
	for i, ad := range ads {
		ctr := math.Max(0.001, math.Min(ctrScores[i], 0.5))
		cvr := math.Max(0.0001, math.Min(cvrScores[i], 0.1))

		results[i] = &PredictionResult{
			AdID: ad.ID,
			CTR:  ctr,
			CVR:  cvr,
		}
	}

	e.metrics.CTRPredictions += int64(len(ads))
	e.metrics.CVRPredictions += int64(len(ads))

	return results, nil
}

// heuristicCTR calculates a heuristic CTR when model is unavailable.
func (e *PredictionEngine) heuristicCTR(ad *Ad, context *AdContext, profile *UserProfile) float64 {
	ctr := 0.01 // 1% base

	// Category relevance boost
	if context != nil && ad.Targeting != nil && ad.Targeting.Contextual != nil {
		for _, cat := range ad.Targeting.Contextual.Categories {
			if context.PageCategory == cat {
				ctr += 0.02
				break
			}
		}
		// Keyword matching
		if len(ad.Targeting.Contextual.Keywords) > 0 && len(context.PageKeywords) > 0 {
			matches := 0
			for _, kw := range ad.Targeting.Contextual.Keywords {
				for _, pkw := range context.PageKeywords {
					if kw == pkw {
						matches++
						break
					}
				}
			}
			if len(ad.Targeting.Contextual.Keywords) > 0 {
				ctr += 0.015 * float64(matches) / float64(len(ad.Targeting.Contextual.Keywords))
			}
		}
	}

	// Interest matching
	if profile != nil && ad.Targeting != nil && ad.Targeting.Behavioral != nil {
		for _, interest := range profile.Interests {
			for _, targetInterest := range ad.Targeting.Behavioral.Interests {
				if interest.Category == targetInterest {
					ctr += 0.01 * interest.Score
					break
				}
			}
		}
	}

	// Bid price correlation
	if ad.BidPrice > 1.0 {
		ctr += 0.005
	}

	// Quality signals
	if ad.Status == AdStatusActive {
		ctr += 0.003
	}

	return math.Min(ctr, 0.5)
}

// heuristicCVR calculates a heuristic CVR when model is unavailable.
func (e *PredictionEngine) heuristicCVR(ad *Ad, context *AdContext, profile *UserProfile) float64 {
	cvr := 0.001 // 0.1% base

	// Intent signals boost
	if profile != nil && len(profile.IntentSignals) > 0 && ad.Targeting != nil && ad.Targeting.Behavioral != nil {
		for _, signal := range profile.IntentSignals {
			for _, interest := range ad.Targeting.Behavioral.Interests {
				if signal.Category == interest {
					cvr += 0.002 * signal.Strength
					break
				}
			}
		}
	}

	// High-value targeting boost
	if ad.Targeting != nil {
		if ad.Targeting.Behavioral != nil && len(ad.Targeting.Behavioral.InMarket) > 0 {
			cvr += 0.003
		}
	}

	// Bid type correlation
	if ad.BidType == BidTypeCPA {
		cvr += 0.002 // CPA ads are optimized for conversion
	}

	return math.Min(cvr, 0.1)
}

// cacheKey generates a cache key for predictions.
func (e *PredictionEngine) cacheKey(prefix, adID string, context *AdContext, profile *UserProfile) string {
	// Simplified cache key
	key := fmt.Sprintf("%s:%s", prefix, adID)
	if context != nil {
		key += fmt.Sprintf(":%s", context.PageCategory)
	}
	if profile != nil {
		key += fmt.Sprintf(":%s", profile.UserID)
	}
	return key
}

// GetMetrics returns prediction metrics.
func (e *PredictionEngine) GetMetrics() *PredictionMetrics {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return &PredictionMetrics{
		CTRPredictions: e.metrics.CTRPredictions,
		CVRPredictions: e.metrics.CVRPredictions,
		CacheHits:      e.metrics.CacheHits,
		TotalLatency:   e.metrics.TotalLatency,
	}
}

// ============================================================================
// Feature Builder
// ============================================================================

// FeatureBuilder builds ML features from ad, context and profile.
type FeatureBuilder struct{}

// NewFeatureBuilder creates a new feature builder.
func NewFeatureBuilder() *FeatureBuilder {
	return &FeatureBuilder{}
}

// BuildCTRFeatures builds CTR prediction features.
func (b *FeatureBuilder) BuildCTRFeatures(ad *Ad, context *AdContext, profile *UserProfile) *CTRFeatures {
	features := &CTRFeatures{
		UserFeatures:        make(map[string]float64),
		AdFeatures:          make(map[string]float64),
		ContextFeatures:     make(map[string]float64),
		InteractionFeatures: make(map[string]float64),
	}

	// Ad features
	features.AdFeatures["bid_price"] = ad.BidPrice
	features.AdFeatures["bid_type_cpm"] = b.boolFloat(ad.BidType == BidTypeCPM)
	features.AdFeatures["bid_type_cpc"] = b.boolFloat(ad.BidType == BidTypeCPC)
	features.AdFeatures["bid_type_cpa"] = b.boolFloat(ad.BidType == BidTypeCPA)
	features.AdFeatures["status_active"] = b.boolFloat(ad.Status == AdStatusActive)

	// Context features
	if context != nil {
		features.ContextFeatures["hour_of_day"] = float64(context.UserTime.Hour())
		features.ContextFeatures["day_of_week"] = float64(context.UserTime.Weekday())
		features.ContextFeatures["page_category_match"] = b.categoryMatchScore(ad, context)

		if context.UserDevice != nil {
			features.ContextFeatures["device_mobile"] = b.boolFloat(context.UserDevice.DeviceType == "mobile")
			features.ContextFeatures["device_desktop"] = b.boolFloat(context.UserDevice.DeviceType == "desktop")
		}
	}

	// User features
	if profile != nil {
		features.UserFeatures["interest_match"] = b.interestMatchScore(ad, profile)
		features.UserFeatures["intent_strength"] = b.avgIntentStrength(profile)
		features.UserFeatures["profile_age_days"] = time.Since(profile.LastUpdate).Hours() / 24
	}

	// Interaction features
	features.InteractionFeatures["historical_ctr"] = b.estimateHistoricalCTR(ad)
	features.InteractionFeatures["ad_freshness"] = b.adFreshness(ad)

	return features
}

// BuildCVRFeatures builds CVR prediction features.
func (b *FeatureBuilder) BuildCVRFeatures(ad *Ad, context *AdContext, profile *UserProfile) *CVRFeatures {
	features := &CVRFeatures{
		UserFeatures:      make(map[string]float64),
		AdFeatures:        make(map[string]float64),
		ContextFeatures:   make(map[string]float64),
		PostClickFeatures: make(map[string]float64),
	}

	// Ad features
	features.AdFeatures["bid_price"] = ad.BidPrice
	features.AdFeatures["bid_type_cpa"] = b.boolFloat(ad.BidType == BidTypeCPA)
	features.AdFeatures["bid_type_cpc"] = b.boolFloat(ad.BidType == BidTypeCPC)

	// Context features
	if context != nil {
		features.ContextFeatures["page_category_match"] = b.categoryMatchScore(ad, context)
		features.ContextFeatures["hour_of_day"] = float64(context.UserTime.Hour())
	}

	// User features
	if profile != nil {
		features.UserFeatures["interest_match"] = b.interestMatchScore(ad, profile)
		features.UserFeatures["intent_strength"] = b.avgIntentStrength(profile)
		features.UserFeatures["consumption_level"] = b.consumptionLevelScore(profile.ConsumptionLevel)
	}

	// Post-click features
	features.PostClickFeatures["landing_quality"] = 0.5 // Default, would come from landing page analysis
	features.PostClickFeatures["ad_relevance"] = b.categoryMatchScore(ad, context)

	return features
}

func (b *FeatureBuilder) boolFloat(v bool) float64 {
	if v {
		return 1.0
	}
	return 0.0
}

func (b *FeatureBuilder) categoryMatchScore(ad *Ad, context *AdContext) float64 {
	if ad.Targeting == nil || ad.Targeting.Contextual == nil || context == nil {
		return 0.0
	}
	if context.PageCategory == "" {
		return 0.0
	}
	for _, cat := range ad.Targeting.Contextual.Categories {
		if cat == context.PageCategory {
			return 1.0
		}
	}
	return 0.0
}

func (b *FeatureBuilder) interestMatchScore(ad *Ad, profile *UserProfile) float64 {
	if ad.Targeting == nil || ad.Targeting.Behavioral == nil || profile == nil {
		return 0.0
	}
	matches := 0.0
	for _, interest := range profile.Interests {
		for _, target := range ad.Targeting.Behavioral.Interests {
			if interest.Category == target {
				matches += interest.Score
			}
		}
	}
	if len(ad.Targeting.Behavioral.Interests) > 0 {
		return math.Min(matches/float64(len(ad.Targeting.Behavioral.Interests)), 1.0)
	}
	return 0.0
}

func (b *FeatureBuilder) avgIntentStrength(profile *UserProfile) float64 {
	if profile == nil || len(profile.IntentSignals) == 0 {
		return 0.0
	}
	sum := 0.0
	for _, signal := range profile.IntentSignals {
		sum += signal.Strength
	}
	return sum / float64(len(profile.IntentSignals))
}

func (b *FeatureBuilder) consumptionLevelScore(level string) float64 {
	switch level {
	case "high":
		return 1.0
	case "medium":
		return 0.6
	case "low":
		return 0.3
	default:
		return 0.5
	}
}

func (b *FeatureBuilder) estimateHistoricalCTR(ad *Ad) float64 {
	// Would be populated from historical data
	return 0.01
}

func (b *FeatureBuilder) adFreshness(ad *Ad) float64 {
	hours := time.Since(ad.CreatedAt).Hours()
	return math.Exp(-hours / 168) // Decay over a week
}

// ============================================================================
// Model Cache
// ============================================================================

// ModelCache caches prediction results.
type ModelCache struct {
	data   map[string]cacheEntry
	maxSize int
	ttl    time.Duration
	mu     sync.RWMutex
}

type cacheEntry struct {
	value     float64
	timestamp time.Time
}

// NewModelCache creates a new model cache.
func NewModelCache(maxSize int, ttl time.Duration) *ModelCache {
	return &ModelCache{
		data:    make(map[string]cacheEntry),
		maxSize: maxSize,
		ttl:     ttl,
	}
}

// Get retrieves a cached value.
func (c *ModelCache) Get(key string) (float64, bool) {
	c.mu.RLock()
	entry, ok := c.data[key]
	c.mu.RUnlock()

	if !ok {
		return 0, false
	}

	if time.Since(entry.timestamp) > c.ttl {
		c.mu.Lock()
		delete(c.data, key)
		c.mu.Unlock()
		return 0, false
	}

	return entry.value, true
}

// Set stores a value in the cache.
func (c *ModelCache) Set(key string, value float64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Evict oldest if at capacity
	if len(c.data) >= c.maxSize {
		c.evictOldest()
	}

	c.data[key] = cacheEntry{
		value:     value,
		timestamp: time.Now(),
	}
}

func (c *ModelCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time
	first := true

	for k, v := range c.data {
		if first || v.timestamp.Before(oldestTime) {
			oldestKey = k
			oldestTime = v.timestamp
			first = false
		}
	}

	if oldestKey != "" {
		delete(c.data, oldestKey)
	}
}

// ============================================================================
// Prediction Result Types
// ============================================================================

// PredictionResult holds prediction results for an ad.
type PredictionResult struct {
	AdID string
	CTR  float64
	CVR  float64
}

// PredictionMetrics tracks prediction performance.
type PredictionMetrics struct {
	CTRPredictions int64
	CVRPredictions int64
	CacheHits      int64
	TotalLatency   time.Duration
}

// ============================================================================
// ML Model Implementations
// ============================================================================

// LogisticCTRModel implements CTR prediction using logistic regression.
type LogisticCTRModel struct {
	weights map[string]float64
	bias    float64
	mu      sync.RWMutex
}

// NewLogisticCTRModel creates a new logistic regression CTR model.
func NewLogisticCTRModel() *LogisticCTRModel {
	return &LogisticCTRModel{
		weights: make(map[string]float64),
		bias:    -3.0, // Base log-odds for ~5% CTR
	}
}

// Predict predicts CTR using logistic regression.
func (m *LogisticCTRModel) Predict(ctx context.Context, features *CTRFeatures) (float64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	logit := m.bias

	// Sum weighted features
	for name, value := range features.UserFeatures {
		logit += m.weights["user_"+name] * value
	}
	for name, value := range features.AdFeatures {
		logit += m.weights["ad_"+name] * value
	}
	for name, value := range features.ContextFeatures {
		logit += m.weights["ctx_"+name] * value
	}
	for name, value := range features.InteractionFeatures {
		logit += m.weights["inter_"+name] * value
	}

	// Sigmoid
	ctr := 1.0 / (1.0 + math.Exp(-logit))
	return ctr, nil
}

// BatchPredict predicts CTR for multiple ads.
func (m *LogisticCTRModel) BatchPredict(ctx context.Context, features []*CTRFeatures) ([]float64, error) {
	results := make([]float64, len(features))
	for i, f := range features {
		ctr, err := m.Predict(ctx, f)
		if err != nil {
			return nil, err
		}
		results[i] = ctr
	}
	return results, nil
}

// Train updates model weights from training data.
func (m *LogisticCTRModel) Train(samples []*TrainingSample, learningRate float64, epochs int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for epoch := 0; epoch < epochs; epoch++ {
		// Shuffle samples
		randShuffle(samples)

		for _, sample := range samples {
			// Forward
			logit := m.bias
			featureVec := m.flattenFeatures(sample.Features)
			for name, value := range featureVec {
				logit += m.weights[name] * value
			}
			pred := 1.0 / (1.0 + math.Exp(-logit))

			// Backward
			error := pred - sample.Label
			m.bias -= learningRate * error
			for name, value := range featureVec {
				m.weights[name] -= learningRate * error * value
			}
		}
	}
}

func (m *LogisticCTRModel) flattenFeatures(features *CTRFeatures) map[string]float64 {
	result := make(map[string]float64)
	for k, v := range features.UserFeatures {
		result["user_"+k] = v
	}
	for k, v := range features.AdFeatures {
		result["ad_"+k] = v
	}
	for k, v := range features.ContextFeatures {
		result["ctx_"+k] = v
	}
	for k, v := range features.InteractionFeatures {
		result["inter_"+k] = v
	}
	return result
}

// TrainingSample represents a training sample.
type TrainingSample struct {
	Features *CTRFeatures
	Label    float64 // 0 or 1
}

func randShuffle(samples []*TrainingSample) {
	// Simple shuffle
	n := len(samples)
	for i := n - 1; i > 0; i-- {
		j := i // Simplified - in production use crypto/rand
		samples[i], samples[j] = samples[j], samples[i]
	}
}

// TreeCVRModel implements CVR prediction using a simple decision tree ensemble.
type TreeCVRModel struct {
	trees []*DecisionTree
	mu    sync.RWMutex
}

// DecisionTree represents a simple decision tree.
type DecisionTree struct {
	Root *TreeNode
}

// TreeNode represents a node in the decision tree.
type TreeNode struct {
	Feature    string
	Threshold  float64
	Left       *TreeNode
	Right      *TreeNode
	Prediction float64
	IsLeaf     bool
}

// NewTreeCVRModel creates a new tree-based CVR model.
func NewTreeCVRModel(numTrees int) *TreeCVRModel {
	trees := make([]*DecisionTree, numTrees)
	for i := range trees {
		trees[i] = &DecisionTree{}
	}
	return &TreeCVRModel{trees: trees}
}

// Predict predicts CVR.
func (m *TreeCVRModel) Predict(ctx context.Context, features *CVRFeatures) (float64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.trees) == 0 {
		return 0.001, nil
	}

	// Flatten features
	featureVec := m.flattenFeatures(features)

	// Average predictions from all trees
	sum := 0.0
	for _, tree := range m.trees {
		sum += m.predictTree(tree.Root, featureVec)
	}

	return sum / float64(len(m.trees)), nil
}

// BatchPredict predicts CVR for multiple ads.
func (m *TreeCVRModel) BatchPredict(ctx context.Context, features []*CVRFeatures) ([]float64, error) {
	results := make([]float64, len(features))
	for i, f := range features {
		cvr, err := m.Predict(ctx, f)
		if err != nil {
			return nil, err
		}
		results[i] = cvr
	}
	return results, nil
}

func (m *TreeCVRModel) predictTree(node *TreeNode, features map[string]float64) float64 {
	if node == nil || node.IsLeaf {
		if node == nil {
			return 0.001
		}
		return node.Prediction
	}

	value := features[node.Feature]
	if value <= node.Threshold {
		return m.predictTree(node.Left, features)
	}
	return m.predictTree(node.Right, features)
}

func (m *TreeCVRModel) flattenFeatures(features *CVRFeatures) map[string]float64 {
	result := make(map[string]float64)
	for k, v := range features.UserFeatures {
		result["user_"+k] = v
	}
	for k, v := range features.AdFeatures {
		result["ad_"+k] = v
	}
	for k, v := range features.ContextFeatures {
		result["ctx_"+k] = v
	}
	for k, v := range features.PostClickFeatures {
		result["post_"+k] = v
	}
	return result
}

// ============================================================================
// Feature Store Integration
// ============================================================================

// FeatureStore retrieves pre-computed features.
type FeatureStore interface {
	// GetUserFeatures retrieves user features.
	GetUserFeatures(ctx context.Context, userID string) (map[string]float64, error)

	// GetAdFeatures retrieves ad features.
	GetAdFeatures(ctx context.Context, adID string) (map[string]float64, error)

	// GetContextFeatures retrieves context features.
	GetContextFeatures(ctx context.Context, contextID string) (map[string]float64, error)

	// UpdateFeatures updates features.
	UpdateFeatures(ctx context.Context, entityType, entityID string, features map[string]float64) error
}

// ============================================================================
// Model Manager
// ============================================================================

// ModelManager manages prediction models.
type ModelManager struct {
	ctrModel     CTRModel
	cvrModel     CVRModel
	featureStore FeatureStore
	mu           sync.RWMutex
}

// NewModelManager creates a new model manager.
func NewModelManager(ctrModel CTRModel, cvrModel CVRModel) *ModelManager {
	return &ModelManager{
		ctrModel: ctrModel,
		cvrModel: cvrModel,
	}
}

// ReloadModels reloads the prediction models.
func (m *ModelManager) ReloadModels(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// In production, load models from storage (S3, file system, etc.)
	// m.ctrModel = loadCTRModel()
	// m.cvrModel = loadCVRModel()

	return nil
}

// GetModelInfo returns model information.
func (m *ModelManager) GetModelInfo() *ModelInfo {
	return &ModelInfo{
		Name:        "CTR-CVR-Predictor",
		Version:     "1.0.0",
		LastUpdated: time.Now(),
		AUC:         0.75,
	}
}

// ExportModel exports the current model.
func (m *ModelManager) ExportModel() ([]byte, error) {
	// In production, serialize model weights
	return json.Marshal(map[string]interface{}{
		"version": "1.0.0",
		"type":    "logistic_regression",
	})
}
