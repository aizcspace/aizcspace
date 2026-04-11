package fetcher

import (
	"context"
	"strings"
	"time"

	"gaas-platform/backend/internal/oracle"
)

// Gemini 抓取器 (TODO: 实现)
type Gemini struct {
	manager *Manager
}

// NewGemini 创建 Gemini 抓取器
func NewGemini(manager *Manager) *Gemini {
	return &Gemini{manager: manager}
}

// Name 返回提供商名称
func (g *Gemini) Name() string {
	return "gemini"
}

// Fetch 抓取 Gemini 价格 - 占位实现
func (g *Gemini) Fetch(ctx context.Context) ([]*oracle.Price, error) {
	// TODO: 实现 Gemini 价格抓取
	// Gemini API 定价: https://ai.google.dev/pricing
	return g.defaultPrices(), nil
}

func (g *Gemini) defaultPrices() []*oracle.Price {
	return []*oracle.Price{
		{
			Provider:    "gemini",
			Model:       "gemini-2.5-pro",
			InputPrice:  1.25,
			OutputPrice: 5.0,
			SourceURL:   "https://ai.google.dev/pricing",
			FetchedAt:   time.Now(),
		},
		{
			Provider:    "gemini",
			Model:       "gemini-2.5-flash",
			InputPrice:  0.075,
			OutputPrice: 0.3,
			SourceURL:   "https://ai.google.dev/pricing",
			FetchedAt:   time.Now(),
		},
	}
}

// GetInputPrice 根据模型获取输入价格
func (g *Gemini) GetInputPrice(model string) float64 {
	model = strings.ToLower(model)
	switch {
	case strings.Contains(model, "gemini-2.5-pro"):
		return 1.25
	case strings.Contains(model, "gemini-2.5-flash"):
		return 0.075
	default:
		return 0.0
	}
}
