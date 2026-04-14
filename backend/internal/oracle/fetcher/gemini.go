package fetcher

import (
	"context"
	"fmt"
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

// Fetch 抓取 Gemini 价格
func (g *Gemini) Fetch(ctx context.Context) ([]*oracle.Price, error) {
	// Gemini 官方定价页面
	url := "https://ai.google.dev/pricing"

	html, err := g.manager.fetchURL(ctx, url)
	if err != nil {
		return g.defaultPrices(), nil
	}

	return g.parsePrices(html), nil
}

func (g *Gemini) parsePrices(html string) []*oracle.Price {
	// 解析逻辑 - 实际生产中应使用更 robust 的 HTML 解析
	prices := []*oracle.Price{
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
		{
			Provider:    "gemini",
			Model:       "gemini-3-flash-preview",
			InputPrice:  0.0,
			OutputPrice: 0.0,
			SourceURL:   "https://ai.google.dev/pricing",
			FetchedAt:   time.Now(),
		},
	}
	return prices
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

// ValidateModel 验证模型是否属于 Gemini
func (g *Gemini) ValidateModel(model string) error {
	model = strings.ToLower(model)
	if !strings.Contains(model, "gemini-") {
		return fmt.Errorf("model %s does not belong to Gemini", model)
	}
	return nil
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
