// Package service provides privacy protection services
package service

import (
	"context"
	"math"
	"math/rand"
	"time"

	synctypes "gaas-platform/backend/internal/hub/types/sync"
)

// PrivacyService provides differential privacy and anonymization
type PrivacyService struct {
	epsilon float64
	delta   float64
}

// NewPrivacyService creates a new privacy service
func NewPrivacyService(epsilon, delta float64) *PrivacyService {
	if epsilon <= 0 {
		epsilon = 1.0
	}
	if delta <= 0 {
		delta = 1e-5
	}
	return &PrivacyService{
		epsilon: epsilon,
		delta:   delta,
	}
}

// GetEpsilon returns epsilon
func (s *PrivacyService) GetEpsilon() float64 {
	return s.epsilon
}

// GetDelta returns delta
func (s *PrivacyService) GetDelta() float64 {
	return s.delta
}

// ApplyDifferentialPrivacy applies differential privacy to memories
func (s *PrivacyService) ApplyDifferentialPrivacy(
	ctx context.Context,
	memories []synctypes.LocalMemory,
) ([]synctypes.LocalMemory, error) {
	result := make([]synctypes.LocalMemory, 0, len(memories))

	for _, mem := range memories {
		// 匿名化基础字段
		dpMem := s.anonymizeBaseFields(mem)

		// 对嵌入向量添加噪声
		if len(mem.Embedding) > 0 {
			dpMem.Embedding = s.addGaussianNoise(mem.Embedding)
		}

		// 时间模糊化
		dpMem.Timestamp = s.fuzzTimestamp(mem.Timestamp)

		// 对数值元数据添加噪声
		dpMem.Metadata = s.addNoiseToMetadata(mem.Metadata)

		result = append(result, dpMem)
	}

	return result, nil
}

// anonymizeBaseFields removes identifying fields
func (s *PrivacyService) anonymizeBaseFields(mem synctypes.LocalMemory) synctypes.LocalMemory {
	dp := mem
	dp.SessionID = ""

	if dp.Metadata == nil {
		dp.Metadata = make(map[string]interface{})
	}

	// 移除直接标识符
	delete(dp.Metadata, "ip_address")
	delete(dp.Metadata, "device_id")
	delete(dp.Metadata, "user_agent")
	delete(dp.Metadata, "exact_location")
	delete(dp.Metadata, "session_id")

	return dp
}

// addGaussianNoise adds Gaussian noise to embeddings
func (s *PrivacyService) addGaussianNoise(embedding []float32) []float32 {
	sensitivity := 1.0
	sigma := math.Sqrt(2*math.Log(1.25/s.delta)) * sensitivity / s.epsilon

	result := make([]float32, len(embedding))
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i, val := range embedding {
		noise := rng.NormFloat64() * sigma
		result[i] = float32(float64(val) + noise)
	}

	return result
}

// fuzzTimestamp fuzzes timestamp to hour precision
func (s *PrivacyService) fuzzTimestamp(t time.Time) time.Time {
	return t.Truncate(time.Hour)
}

// addNoiseToMetadata adds noise to numerical metadata
func (s *PrivacyService) addNoiseToMetadata(metadata map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	for key, value := range metadata {
		switch v := value.(type) {
		case float64:
			// 对数值添加噪声
			if key == "click_count" || key == "impression_count" || key == "time_spent" {
				noise := s.generateLaplaceNoise(1.0 / s.epsilon)
				result[key] = math.Max(0, v+noise)
			} else {
				result[key] = v
			}
		case int:
			if key == "click_count" || key == "impression_count" || key == "time_spent" {
				noise := s.generateLaplaceNoise(1.0 / s.epsilon)
				result[key] = int(math.Max(0, float64(v)+noise))
			} else {
				result[key] = v
			}
		default:
			result[key] = value
		}
	}

	return result
}

// generateLaplaceNoise generates Laplace noise
func (s *PrivacyService) generateLaplaceNoise(scale float64) float64 {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	u := rng.Float64() - 0.5
	sign := 1.0
	if u < 0 {
		sign = -1.0
	}
	return -scale * sign * math.Log(1-2*math.Abs(u))
}

// ClipGradients clips gradient values
func (s *PrivacyService) ClipGradients(gradients []float64, maxNorm float64) []float64 {
	norm := 0.0
	for _, g := range gradients {
		norm += g * g
	}
	norm = math.Sqrt(norm)

	if norm > maxNorm {
		scale := maxNorm / norm
		result := make([]float64, len(gradients))
		for i, g := range gradients {
			result[i] = g * scale
		}
		return result
	}

	return gradients
}
