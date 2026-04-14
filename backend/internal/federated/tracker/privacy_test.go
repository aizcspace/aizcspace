package tracker

import (
	"math"
	"testing"
)

func TestPrivacyAccountant(t *testing.T) {
	accountant := NewPrivacyAccountant(1.0, 1e-5)

	// 测试初始预算
	epsilon, delta := accountant.GetRemainingBudget()
	if epsilon != 1.0 {
		t.Errorf("expected initial epsilon 1.0, got %f", epsilon)
	}
	if delta != 1e-5 {
		t.Errorf("expected initial delta 1e-5, got %f", delta)
	}

	// 测试记录查询
	err := accountant.RecordQuery("gradient", 0.1, 1e-6, 1.0, 0.5)
	if err != nil {
		t.Fatalf("failed to record query: %v", err)
	}

	// 测试剩余预算
	epsilon, delta = accountant.GetRemainingBudget()
	if epsilon != 0.9 {
		t.Errorf("expected remaining epsilon 0.9, got %f", epsilon)
	}
	if delta != 9e-6 {
		t.Errorf("expected remaining delta 9e-6, got %f", delta)
	}

	// 测试预算检查
	if !accountant.CheckBudget(0.5, 5e-6) {
		t.Error("should have enough budget")
	}

	if accountant.CheckBudget(1.0, 1e-5) {
		t.Error("should not have enough budget")
	}
}

func TestPrivacyAccountant_BudgetExhausted(t *testing.T) {
	accountant := NewPrivacyAccountant(0.5, 1e-5)

	// 耗尽预算
	err := accountant.RecordQuery("gradient", 0.5, 1e-5, 1.0, 0.5)
	if err != nil {
		t.Fatalf("failed to record query: %v", err)
	}

	// 尝试再次记录
	err = accountant.RecordQuery("gradient", 0.1, 1e-6, 1.0, 0.5)
	if err == nil {
		t.Error("should return error when budget is exhausted")
	}
}

func TestPrivacyAccountant_ResetBudget(t *testing.T) {
	accountant := NewPrivacyAccountant(1.0, 1e-5)

	// 使用部分预算
	accountant.RecordQuery("gradient", 0.5, 5e-6, 1.0, 0.5)

	// 重置预算
	accountant.ResetBudget()

	// 验证预算已重置
	epsilon, delta := accountant.GetRemainingBudget()
	if epsilon != 1.0 {
		t.Errorf("expected epsilon 1.0 after reset, got %f", epsilon)
	}
	if delta != 1e-5 {
		t.Errorf("expected delta 1e-5 after reset, got %f", delta)
	}
}

func TestPrivacyAccountant_GetPrivacyReport(t *testing.T) {
	accountant := NewPrivacyAccountant(1.0, 1e-5)

	// 记录一些查询
	accountant.RecordQuery("gradient", 0.2, 2e-6, 1.0, 0.5)
	accountant.RecordQuery("gradient", 0.3, 3e-6, 1.0, 0.5)

	// 获取报告
	report := accountant.GetPrivacyReport("user_001")

	if report.UserID != "user_001" {
		t.Errorf("expected user ID user_001, got %s", report.UserID)
	}

	if report.TotalEpsilon != 1.0 {
		t.Errorf("expected total epsilon 1.0, got %f", report.TotalEpsilon)
	}

	if report.UsedEpsilon != 0.5 {
		t.Errorf("expected used epsilon 0.5, got %f", report.UsedEpsilon)
	}

	if report.TotalQueries != 2 {
		t.Errorf("expected 2 queries, got %d", report.TotalQueries)
	}

	if len(report.QueryHistory) != 2 {
		t.Errorf("expected 2 query history entries, got %d", len(report.QueryHistory))
	}
}

func TestAddNoise_Gaussian(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	epsilon := 1.0
	delta := 1e-5
	sensitivity := 1.0

	noisyData, err := AddNoise(data, GaussianNoise, epsilon, delta, sensitivity)
	if err != nil {
		t.Fatalf("failed to add noise: %v", err)
	}

	// 验证数据长度
	if len(noisyData) != len(data) {
		t.Errorf("expected %d values, got %d", len(data), len(noisyData))
	}

	// 验证噪声已添加（数据应该不同）
	allSame := true
	for i := range data {
		if noisyData[i] != data[i] {
			allSame = false
			break
		}
	}
	if allSame {
		t.Error("noise should change the data")
	}

	// 验证噪声规模合理
	for i := range data {
		diff := math.Abs(noisyData[i] - data[i])
		if diff > 10 { // 噪声不应该过大
			t.Errorf("noise too large at index %d: diff = %f", i, diff)
		}
	}
}

func TestAddNoise_Laplace(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	epsilon := 1.0
	sensitivity := 1.0

	noisyData, err := AddNoise(data, LaplaceNoise, epsilon, 0, sensitivity)
	if err != nil {
		t.Fatalf("failed to add noise: %v", err)
	}

	// 验证数据长度
	if len(noisyData) != len(data) {
		t.Errorf("expected %d values, got %d", len(data), len(noisyData))
	}

	// 验证噪声已添加
	allSame := true
	for i := range data {
		if noisyData[i] != data[i] {
			allSame = false
			break
		}
	}
	if allSame {
		t.Error("noise should change the data")
	}
}

func TestAddNoise_InvalidEpsilon(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0}
	_, err := AddNoise(data, GaussianNoise, 0, 1e-5, 1.0)
	if err == nil {
		t.Error("should return error for zero epsilon")
	}

	_, err = AddNoise(data, GaussianNoise, -1.0, 1e-5, 1.0)
	if err == nil {
		t.Error("should return error for negative epsilon")
	}
}

func TestCalculateSensitivity(t *testing.T) {
	// 测试梯度敏感度
	gradients := []float64{0.1, 0.2, 0.3, 0.4, 0.5}
	sensitivity := CalculateSensitivity(gradients, "gradient")
	expected := math.Sqrt(0.01 + 0.04 + 0.09 + 0.16 + 0.25)
	if math.Abs(sensitivity-expected) > 1e-6 {
		t.Errorf("expected sensitivity %f, got %f", expected, sensitivity)
	}

	// 测试计数敏感度
	sensitivity = CalculateSensitivity(gradients, "count")
	if sensitivity != 1.0 {
		t.Errorf("expected count sensitivity 1.0, got %f", sensitivity)
	}

	// 测试求和敏感度
	sensitivity = CalculateSensitivity(gradients, "sum")
	if sensitivity != 2.0 {
		t.Errorf("expected sum sensitivity 2.0, got %f", sensitivity)
	}
}

func TestClipGradientsForPrivacy(t *testing.T) {
	gradients := []float64{10.0, 5.0, 1.0, 0.5, 0.1}
	maxNorm := 5.0

	clipped := ClipGradientsForPrivacy(gradients, maxNorm)

	// 计算裁剪后的范数
	norm := 0.0
	for _, g := range clipped {
		norm += g * g
	}
	norm = math.Sqrt(norm)

	if norm > maxNorm*1.01 {
		t.Errorf("clipped norm %f should not exceed maxNorm %f", norm, maxNorm)
	}

	// 测试不裁剪的情况
	smallGradients := []float64{0.1, 0.2, 0.3}
	clippedSmall := ClipGradientsForPrivacy(smallGradients, 5.0)

	for i := range smallGradients {
		if clippedSmall[i] != smallGradients[i] {
			t.Errorf("small gradients should not be clipped, index %d", i)
		}
	}
}

func TestPrivacyManager(t *testing.T) {
	config := DefaultPrivacyConfig()
	manager := NewPrivacyManager(config)

	// 测试获取或创建会计
	accountant1 := manager.GetOrCreateAccountant("user_001")
	if accountant1 == nil {
		t.Fatal("accountant should not be nil")
	}

	accountant2 := manager.GetOrCreateAccountant("user_001")
	if accountant1 != accountant2 {
		t.Error("should return same accountant for same user")
	}

	// 测试应用隐私保护
	gradients := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	noisyGradients, err := manager.ApplyPrivacyToGradients("user_001", gradients, "gradient")
	if err != nil {
		t.Fatalf("failed to apply privacy: %v", err)
	}

	if len(noisyGradients) != len(gradients) {
		t.Errorf("expected %d gradients, got %d", len(gradients), len(noisyGradients))
	}

	// 测试获取隐私报告
	report := manager.GetUserPrivacyReport("user_001")
	if report == nil {
		t.Fatal("privacy report should not be nil")
	}

	if report.UserID != "user_001" {
		t.Errorf("expected user ID user_001, got %s", report.UserID)
	}

	if report.TotalQueries != 1 {
		t.Errorf("expected 1 query, got %d", report.TotalQueries)
	}
}

func TestPrivacyManager_BudgetExhausted(t *testing.T) {
	config := &PrivacyConfig{
		Epsilon:         0.1,
		Delta:           1e-5,
		NoiseType:       GaussianNoise,
		MaxGradientNorm: 1.0,
		ClipGradients:   true,
	}
	manager := NewPrivacyManager(config)

	// 耗尽预算（每次查询使用 epsilon/100，需要100次才能耗尽）
	for i := 0; i < 100; i++ {
		gradients := []float64{1.0, 2.0, 3.0}
		manager.ApplyPrivacyToGradients("user_001", gradients, "gradient")
	}

	// 预算应该已耗尽
	_, err := manager.ApplyPrivacyToGradients("user_001", []float64{1.0, 2.0, 3.0}, "gradient")
	if err == nil {
		t.Error("should return error when budget is exhausted")
	}
}

func TestVerifyPrivacyParameters(t *testing.T) {
	// 测试有效参数
	err := VerifyPrivacyParameters(1.0, 1e-5)
	if err != nil {
		t.Errorf("should accept valid parameters: %v", err)
	}

	// 测试无效epsilon
	err = VerifyPrivacyParameters(0, 1e-5)
	if err == nil {
		t.Error("should reject zero epsilon")
	}

	err = VerifyPrivacyParameters(-1, 1e-5)
	if err == nil {
		t.Error("should reject negative epsilon")
	}

	err = VerifyPrivacyParameters(20, 1e-5)
	if err == nil {
		t.Error("should reject too large epsilon")
	}

	// 测试无效delta
	err = VerifyPrivacyParameters(1.0, -1e-5)
	if err == nil {
		t.Error("should reject negative delta")
	}

	err = VerifyPrivacyParameters(1.0, 1.5)
	if err == nil {
		t.Error("should reject delta > 1")
	}

	err = VerifyPrivacyParameters(1.0, 1e-3)
	if err == nil {
		t.Error("should reject too large delta")
	}
}

func TestComputePrivacyGuarantee(t *testing.T) {
	numUsers := 100
	epsilon := 1.0
	delta := 1e-5
	numRounds := 10

	epsilonTotal, deltaTotal := ComputePrivacyGuarantee(numUsers, epsilon, delta, numRounds)

	// 验证累积隐私损失大于单次损失
	if epsilonTotal <= epsilon {
		t.Error("total epsilon should be greater than single epsilon")
	}

	if deltaTotal <= delta {
		t.Error("total delta should be greater than single delta")
	}

	// 验证累积损失在合理范围内
	if epsilonTotal > epsilon*float64(numRounds) {
		t.Error("total epsilon should be less than linear accumulation")
	}
}

func TestEstimateNoiseScale(t *testing.T) {
	epsilon := 1.0
	delta := 1e-5
	sensitivity := 1.0

	// 测试高斯噪声
	gaussianScale := EstimateNoiseScale(epsilon, delta, sensitivity, GaussianNoise)
	if gaussianScale <= 0 {
		t.Error("gaussian noise scale should be positive")
	}

	// 测试拉普拉斯噪声
	laplaceScale := EstimateNoiseScale(epsilon, delta, sensitivity, LaplaceNoise)
	if laplaceScale <= 0 {
		t.Error("laplace noise scale should be positive")
	}

	// 验证高斯噪声尺度通常大于拉普拉斯噪声
	if gaussianScale <= laplaceScale {
		t.Logf("gaussian scale: %f, laplace scale: %f", gaussianScale, laplaceScale)
	}
}

func TestSecureAggregator(t *testing.T) {
	config := &SecureAggregationConfig{
		NumParties:   3,
		Threshold:    2,
		PrimeModulus: 2147483647,
		Precision:    16,
	}

	aggregator := NewSecureAggregator(config)

	// 生成掩码
	mask1 := aggregator.GenerateMask("user_001", 3, 12345)
	mask2 := aggregator.GenerateMask("user_002", 3, 67890)

	if len(mask1) != 3 || len(mask2) != 3 {
		t.Error("mask dimension should be 3")
	}

	// 应用掩码
	gradients1 := []float64{0.1, 0.2, 0.3}
	gradients2 := []float64{0.4, 0.5, 0.6}

	masked1 := aggregator.ApplyMask(gradients1, mask1)
	masked2 := aggregator.ApplyMask(gradients2, mask2)

	// 聚合掩码梯度
	maskedGradients := [][]int64{masked1, masked2}
	aggregated := aggregator.AggregateMasked(maskedGradients)

	if len(aggregated) != 3 {
		t.Errorf("expected 3 aggregated values, got %d", len(aggregated))
	}

	// 移除掩码
	result := aggregator.RemoveMasks(aggregated, []string{"user_001", "user_002"})

	if len(result) != 3 {
		t.Errorf("expected 3 result values, got %d", len(result))
	}

	// 验证结果接近原始梯度之和
	expectedSum := []float64{0.5, 0.7, 0.9}
	for i := range expectedSum {
		diff := math.Abs(result[i] - expectedSum[i])
		if diff > 0.01 {
			t.Errorf("result %f should be close to expected %f at index %d", result[i], expectedSum[i], i)
		}
	}
}