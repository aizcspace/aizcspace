package tracker

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

// NoiseType 噪声类型
type NoiseType string

const (
	// GaussianNoise 高斯噪声
	GaussianNoise NoiseType = "gaussian"
	// LaplaceNoise 拉普拉斯噪声
	LaplaceNoise NoiseType = "laplace"
)

// PrivacyBudget 隐私预算
type PrivacyBudget struct {
	Epsilon      float64   `json:"epsilon"`      // 隐私预算ε
	Delta        float64   `json:"delta"`        // 失败概率δ
	UsedEpsilon  float64   `json:"used_epsilon"` // 已使用的ε
	UsedDelta    float64   `json:"used_delta"`   // 已使用的δ
	TotalQueries int       `json:"total_queries"` // 总查询数
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// PrivacyConfig 隐私配置
type PrivacyConfig struct {
	Epsilon           float64   `json:"epsilon"`            // 总隐私预算
	Delta             float64   `json:"delta"`              // 失败概率
	NoiseType         NoiseType `json:"noise_type"`         // 噪声类型
	MaxGradientNorm   float64   `json:"max_gradient_norm"`  // 最大梯度范数
	ClipGradients     bool      `json:"clip_gradients"`     // 是否裁剪梯度
	LocalNoise        bool      `json:"local_noise"`        // 是否在本地添加噪声
}

// DefaultPrivacyConfig 默认隐私配置
func DefaultPrivacyConfig() *PrivacyConfig {
	return &PrivacyConfig{
		Epsilon:         1.0,
		Delta:           1e-5,
		NoiseType:       GaussianNoise,
		MaxGradientNorm: 1.0,
		ClipGradients:   true,
		LocalNoise:      true,
	}
}

// PrivacyAccountant 隐私会计
type PrivacyAccountant struct {
	mu              sync.RWMutex
	budget          *PrivacyBudget
	queries         []PrivacyQuery
	compositionMode string // basic, advanced, rdp
}

// PrivacyQuery 隐私查询记录
type PrivacyQuery struct {
	Timestamp   time.Time `json:"timestamp"`
	Epsilon     float64   `json:"epsilon"`
	Delta       float64   `json:"delta"`
	Sensitivity float64   `json:"sensitivity"`
	NoiseSigma  float64   `json:"noise_sigma"`
	QueryType   string    `json:"query_type"`
}

// PrivacyReport 隐私报告
type PrivacyReport struct {
	UserID           string          `json:"user_id"`
	TotalEpsilon     float64         `json:"total_epsilon"`
	UsedEpsilon      float64         `json:"used_epsilon"`
	RemainingEpsilon float64         `json:"remaining_epsilon"`
	TotalDelta       float64         `json:"total_delta"`
	UsedDelta        float64         `json:"used_delta"`
	TotalQueries     int             `json:"total_queries"`
	QueryHistory     []PrivacyQuery  `json:"query_history"`
	PrivacyLoss      float64         `json:"privacy_loss"`
	RiskLevel        string          `json:"risk_level"`
}

// NewPrivacyAccountant 创建隐私会计
func NewPrivacyAccountant(epsilon, delta float64) *PrivacyAccountant {
	return &PrivacyAccountant{
		budget: &PrivacyBudget{
			Epsilon:   epsilon,
			Delta:     delta,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		queries:         make([]PrivacyQuery, 0),
		compositionMode: "advanced",
	}
}

// AddNoise 添加差分隐私噪声
func AddNoise(data []float64, noiseType NoiseType, epsilon, delta, sensitivity float64) ([]float64, error) {
	if epsilon <= 0 {
		return nil, errors.New("epsilon must be positive")
	}

	switch noiseType {
	case GaussianNoise:
		return addGaussianNoise(data, epsilon, delta, sensitivity)
	case LaplaceNoise:
		return addLaplaceNoise(data, epsilon, sensitivity)
	default:
		return nil, errors.New("unsupported noise type")
	}
}

// addGaussianNoise 添加高斯噪声
func addGaussianNoise(data []float64, epsilon, delta, sensitivity float64) ([]float64, error) {
	// 根据(ε, δ)-差分隐私计算高斯噪声标准差
	// sigma = sqrt(2 * ln(1.25/δ)) * sensitivity / ε
	sigma := math.Sqrt(2*math.Log(1.25/delta)) * sensitivity / epsilon

	noisyData := make([]float64, len(data))
	for i, v := range data {
		noise := rand.NormFloat64() * sigma
		noisyData[i] = v + noise
	}

	return noisyData, nil
}

// addLaplaceNoise 添加拉普拉斯噪声
func addLaplaceNoise(data []float64, epsilon, sensitivity float64) ([]float64, error) {
	// 拉普拉斯噪声尺度参数
	scale := sensitivity / epsilon

	noisyData := make([]float64, len(data))
	for i, v := range data {
		noise := laplaceRandom(scale)
		noisyData[i] = v + noise
	}

	return noisyData, nil
}

// laplaceRandom 生成拉普拉斯分布随机数
func laplaceRandom(scale float64) float64 {
	u := rand.Float64() - 0.5
	sign := 1.0
	if u < 0 {
		sign = -1.0
	}
	return -scale * sign * math.Log(1-2*math.Abs(u))
}

// CalculateSensitivity 计算敏感度
func CalculateSensitivity(data []float64, queryType string) float64 {
	switch queryType {
	case "gradient":
		return calculateGradientSensitivity(data)
	case "mean":
		return calculateMeanSensitivity(data)
	case "count":
		return 1.0 // 计数查询敏感度为1
	case "sum":
		return calculateSumSensitivity(data)
	default:
		return calculateL2Sensitivity(data)
	}
}

// calculateGradientSensitivity 计算梯度敏感度
func calculateGradientSensitivity(gradients []float64) float64 {
	// L2敏感度
	sum := 0.0
	for _, g := range gradients {
		sum += g * g
	}
	return math.Sqrt(sum)
}

// calculateMeanSensitivity 计算均值敏感度
func calculateMeanSensitivity(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	// 假设数据范围在[-1, 1]
	return 2.0 / float64(len(data))
}

// calculateSumSensitivity 计算求和敏感度
func calculateSumSensitivity(data []float64) float64 {
	// 假设数据范围在[-1, 1]
	return 2.0
}

// calculateL2Sensitivity 计算L2敏感度
func calculateL2Sensitivity(data []float64) float64 {
	maxVal := 0.0
	for _, v := range data {
		if math.Abs(v) > maxVal {
			maxVal = math.Abs(v)
		}
	}
	return maxVal
}

// ClipGradientsForPrivacy 为隐私保护裁剪梯度
func ClipGradientsForPrivacy(gradients []float64, maxNorm float64) []float64 {
	if maxNorm <= 0 {
		return gradients
	}

	// 计算L2范数
	norm := 0.0
	for _, g := range gradients {
		norm += g * g
	}
	norm = math.Sqrt(norm)

	if norm > maxNorm {
		scale := maxNorm / norm
		clipped := make([]float64, len(gradients))
		for i, g := range gradients {
			clipped[i] = g * scale
		}
		return clipped
	}

	return gradients
}

// RecordQuery 记录隐私查询
func (pa *PrivacyAccountant) RecordQuery(queryType string, epsilon, delta, sensitivity float64, noiseSigma float64) error {
	pa.mu.Lock()
	defer pa.mu.Unlock()

	// 检查预算
	if pa.budget.UsedEpsilon+epsilon > pa.budget.Epsilon {
		return errors.New("privacy budget exceeded for epsilon")
	}
	if pa.budget.UsedDelta+delta > pa.budget.Delta {
		return errors.New("privacy budget exceeded for delta")
	}

	// 记录查询
	query := PrivacyQuery{
		Timestamp:   time.Now(),
		Epsilon:     epsilon,
		Delta:       delta,
		Sensitivity: sensitivity,
		NoiseSigma:  noiseSigma,
		QueryType:   queryType,
	}

	pa.queries = append(pa.queries, query)
	pa.budget.UsedEpsilon += epsilon
	pa.budget.UsedDelta += delta
	pa.budget.TotalQueries++
	pa.budget.UpdatedAt = time.Now()

	return nil
}

// GetPrivacyReport 获取隐私报告
func (pa *PrivacyAccountant) GetPrivacyReport(userID string) *PrivacyReport {
	pa.mu.RLock()
	defer pa.mu.RUnlock()

	// 计算隐私损失
	privacyLoss := pa.calculatePrivacyLoss()

	// 确定风险等级
	riskLevel := pa.calculateRiskLevel(privacyLoss)

	return &PrivacyReport{
		UserID:           userID,
		TotalEpsilon:     pa.budget.Epsilon,
		UsedEpsilon:      pa.budget.UsedEpsilon,
		RemainingEpsilon: pa.budget.Epsilon - pa.budget.UsedEpsilon,
		TotalDelta:       pa.budget.Delta,
		UsedDelta:        pa.budget.UsedDelta,
		TotalQueries:     pa.budget.TotalQueries,
		QueryHistory:     pa.queries,
		PrivacyLoss:      privacyLoss,
		RiskLevel:        riskLevel,
	}
}

// calculatePrivacyLoss 计算隐私损失
func (pa *PrivacyAccountant) calculatePrivacyLoss() float64 {
	if pa.budget.TotalQueries == 0 {
		return 0
	}

	// 使用高级组合定理计算累积隐私损失
	// 对于k次(ε, δ)-DP查询，使用高级组合定理
	k := float64(pa.budget.TotalQueries)
	epsilon := pa.budget.UsedEpsilon / k // 平均epsilon
	_ = pa.budget.UsedDelta / k         // 平均delta (未使用但保留)

	// 高级组合: epsilon_total = sqrt(2*k*ln(1/delta')) * epsilon + k*epsilon*(e^epsilon - 1)
	deltaPrime := 1e-6 // 额外的失败概率
	privacyLoss := math.Sqrt(2*k*math.Log(1/deltaPrime))*epsilon + k*epsilon*(math.Exp(epsilon)-1)

	return privacyLoss
}

// calculateRiskLevel 计算风险等级
func (pa *PrivacyAccountant) calculateRiskLevel(privacyLoss float64) string {
	ratio := privacyLoss / pa.budget.Epsilon
	switch {
	case ratio < 0.3:
		return "low"
	case ratio < 0.7:
		return "medium"
	case ratio < 0.9:
		return "high"
	default:
		return "critical"
	}
}

// CheckBudget 检查是否有足够的隐私预算
func (pa *PrivacyAccountant) CheckBudget(requiredEpsilon, requiredDelta float64) bool {
	pa.mu.RLock()
	defer pa.mu.RUnlock()

	return pa.budget.UsedEpsilon+requiredEpsilon <= pa.budget.Epsilon &&
		pa.budget.UsedDelta+requiredDelta <= pa.budget.Delta
}

// ResetBudget 重置隐私预算（定期重置，如每天）
func (pa *PrivacyAccountant) ResetBudget() {
	pa.mu.Lock()
	defer pa.mu.Unlock()

	pa.budget.UsedEpsilon = 0
	pa.budget.UsedDelta = 0
	pa.budget.TotalQueries = 0
	pa.budget.UpdatedAt = time.Now()
	pa.queries = make([]PrivacyQuery, 0)
}

// GetRemainingBudget 获取剩余预算
func (pa *PrivacyAccountant) GetRemainingBudget() (epsilon, delta float64) {
	pa.mu.RLock()
	defer pa.mu.RUnlock()

	return pa.budget.Epsilon - pa.budget.UsedEpsilon,
		pa.budget.Delta - pa.budget.UsedDelta
}

// PrivacyManager 隐私管理器
type PrivacyManager struct {
	accountants map[string]*PrivacyAccountant // userID -> accountant
	config      *PrivacyConfig
	mu          sync.RWMutex
}

// NewPrivacyManager 创建隐私管理器
func NewPrivacyManager(config *PrivacyConfig) *PrivacyManager {
	if config == nil {
		config = DefaultPrivacyConfig()
	}
	return &PrivacyManager{
		accountants: make(map[string]*PrivacyAccountant),
		config:      config,
	}
}

// GetOrCreateAccountant 获取或创建隐私会计
func (pm *PrivacyManager) GetOrCreateAccountant(userID string) *PrivacyAccountant {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if accountant, ok := pm.accountants[userID]; ok {
		return accountant
	}

	accountant := NewPrivacyAccountant(pm.config.Epsilon, pm.config.Delta)
	pm.accountants[userID] = accountant
	return accountant
}

// ApplyPrivacyToGradients 对梯度应用隐私保护
func (pm *PrivacyManager) ApplyPrivacyToGradients(userID string, gradients []float64, queryType string) ([]float64, error) {
	accountant := pm.GetOrCreateAccountant(userID)

	// 1. 裁剪梯度
	clippedGradients := gradients
	if pm.config.ClipGradients {
		clippedGradients = ClipGradientsForPrivacy(gradients, pm.config.MaxGradientNorm)
	}

	// 2. 计算敏感度
	sensitivity := CalculateSensitivity(clippedGradients, queryType)

	// 3. 计算噪声参数
	var noiseSigma float64
	switch pm.config.NoiseType {
	case GaussianNoise:
		noiseSigma = math.Sqrt(2*math.Log(1.25/pm.config.Delta)) * sensitivity / pm.config.Epsilon
	case LaplaceNoise:
		noiseSigma = sensitivity / pm.config.Epsilon
	}

	// 4. 检查隐私预算
	queryEpsilon := pm.config.Epsilon / 100 // 每次查询使用1/100预算
	queryDelta := pm.config.Delta / 100

	if !accountant.CheckBudget(queryEpsilon, queryDelta) {
		return nil, errors.New("privacy budget exhausted")
	}

	// 5. 添加噪声
	noisyGradients, err := AddNoise(clippedGradients, pm.config.NoiseType, queryEpsilon, queryDelta, sensitivity)
	if err != nil {
		return nil, err
	}

	// 6. 记录查询
	if err := accountant.RecordQuery(queryType, queryEpsilon, queryDelta, sensitivity, noiseSigma); err != nil {
		return nil, err
	}

	return noisyGradients, nil
}

// GetUserPrivacyReport 获取用户隐私报告
func (pm *PrivacyManager) GetUserPrivacyReport(userID string) *PrivacyReport {
	accountant := pm.GetOrCreateAccountant(userID)
	return accountant.GetPrivacyReport(userID)
}

// SecureAggregationConfig 安全聚合配置
type SecureAggregationConfig struct {
	NumParties    int     `json:"num_parties"`
	Threshold     int     `json:"threshold"`      // 最少参与方数
	PrimeModulus  int64   `json:"prime_modulus"`  // 素数模数
	Precision     int     `json:"precision"`      // 定点数精度
}

// MaskedGradient 掩码梯度
type MaskedGradient struct {
	UserID       string    `json:"user_id"`
	MaskedData   []int64   `json:"masked_data"`
	PublicKey    string    `json:"public_key"`
	Proof        string    `json:"proof"`
}

// SecureAggregator 安全聚合器（实现安全多方计算）
type SecureAggregator struct {
	config *SecureAggregationConfig
	masks  map[string][]int64 // 用户掩码
	mu     sync.RWMutex
}

// NewSecureAggregator 创建安全聚合器
func NewSecureAggregator(config *SecureAggregationConfig) *SecureAggregator {
	return &SecureAggregator{
		config: config,
		masks:  make(map[string][]int64),
	}
}

// GenerateMask 生成随机掩码
func (sa *SecureAggregator) GenerateMask(userID string, dimension int, seed int64) []int64 {
	sa.mu.Lock()
	defer sa.mu.Unlock()

	rng := rand.New(rand.NewSource(seed))
	mask := make([]int64, dimension)
	modulus := sa.config.PrimeModulus

	for i := 0; i < dimension; i++ {
		mask[i] = rng.Int63() % modulus
	}

	sa.masks[userID] = mask
	return mask
}

// ApplyMask 应用掩码到梯度
func (sa *SecureAggregator) ApplyMask(gradients []float64, mask []int64) []int64 {
	// 转换为定点数
	precision := int64(1 << sa.config.Precision)
	masked := make([]int64, len(gradients))

	for i, g := range gradients {
		// 量化
		quantized := int64(g * float64(precision))
		// 添加掩码
		masked[i] = (quantized + mask[i]) % sa.config.PrimeModulus
	}

	return masked
}

// AggregateMasked 聚合掩码梯度
func (sa *SecureAggregator) AggregateMasked(maskedGradients [][]int64) []int64 {
	if len(maskedGradients) == 0 {
		return nil
	}

	dim := len(maskedGradients[0])
	result := make([]int64, dim)
	modulus := sa.config.PrimeModulus

	// 累加所有掩码梯度
	for _, mg := range maskedGradients {
		for i := 0; i < dim; i++ {
			result[i] = (result[i] + mg[i]) % modulus
		}
	}

	return result
}

// RemoveMasks 移除聚合结果中的掩码
func (sa *SecureAggregator) RemoveMasks(aggregated []int64, userIDs []string) []float64 {
	sa.mu.RLock()
	defer sa.mu.RUnlock()

	result := make([]int64, len(aggregated))
	copy(result, aggregated)
	modulus := sa.config.PrimeModulus

	// 减去所有掩码
	for _, userID := range userIDs {
		if mask, ok := sa.masks[userID]; ok {
			for i := 0; i < len(result); i++ {
				result[i] = (result[i] - mask[i] + modulus) % modulus
			}
		}
	}

	// 转换回浮点数
	precision := float64(int64(1) << uint(sa.config.Precision))
	finalResult := make([]float64, len(result))
	for i, v := range result {
		// 处理负数
		if v > modulus/2 {
			v -= modulus
		}
		finalResult[i] = float64(v) / precision
	}

	return finalResult
}

// ComputePrivacyGuarantee 计算隐私保证
func ComputePrivacyGuarantee(numUsers int, epsilon, delta float64, numRounds int) (float64, float64) {
	// 使用高级组合定理计算多轮训练的累积隐私损失
	k := float64(numRounds)

	// 对于联邦学习，考虑用户级隐私
	// 使用矩会计方法计算累积隐私损失
	deltaTotal := 1 - math.Pow(1-delta, k)

	// 使用RDP (Rényi Differential Privacy) 计算epsilon
	alpha := 10.0 // RDP阶数
	rdpEpsilon := epsilon * epsilon * k / (2 * (alpha - 1))
	epsilonTotal := rdpEpsilon + math.Log(1/deltaTotal)/(alpha-1)

	return epsilonTotal, deltaTotal
}

// EstimateNoiseScale 估计噪声规模
func EstimateNoiseScale(epsilon, delta, sensitivity float64, noiseType NoiseType) float64 {
	switch noiseType {
	case GaussianNoise:
		return math.Sqrt(2*math.Log(1.25/delta)) * sensitivity / epsilon
	case LaplaceNoise:
		return sensitivity / epsilon
	default:
		return sensitivity / epsilon
	}
}

// VerifyPrivacyParameters 验证隐私参数
func VerifyPrivacyParameters(epsilon, delta float64) error {
	if epsilon <= 0 {
		return errors.New("epsilon must be positive")
	}
	if epsilon > 10 {
		return errors.New("epsilon is too large for meaningful privacy guarantee")
	}
	if delta < 0 || delta > 1 {
		return errors.New("delta must be in [0, 1]")
	}
	if delta > 1/float64(1<<20) {
		return errors.New("delta is too large for meaningful privacy guarantee")
	}
	return nil
}

// GeneratePrivacyProof 生成隐私证明
func GeneratePrivacyProof(data []float64, noisyData []float64, noiseType NoiseType, epsilon float64) string {
	// 生成简单的证明哈希
	h := sha256.New()
	h.Write([]byte(fmt.Sprintf("%v", data)))
	h.Write([]byte(fmt.Sprintf("%v", noisyData)))
	h.Write([]byte(noiseType))
	h.Write([]byte(fmt.Sprintf("%f", epsilon)))
	return hex.EncodeToString(h.Sum(nil))
}
