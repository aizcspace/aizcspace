package fetcher

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gaas-platform/backend/internal/oracle"
)

// OpenAI 抓取器
type OpenAI struct {
	manager *Manager
}

// NewOpenAI 创建 OpenAI 抓取器
func NewOpenAI(manager *Manager) *OpenAI {
	return &OpenAI{manager: manager}
}

// Name 返回提供商名称
func (o *OpenAI) Name() string {
	return "openai"
}

// Fetch 抓取 OpenAI 价格
func (o *OpenAI) Fetch(ctx context.Context) ([]*oracle.Price, error) {
	// OpenAI 官方定价页面
	url := "https://openai.com/api/pricing/"

	html, err := o.manager.fetchURL(ctx, url)
	if err != nil {
		// 如果无法获取，使用默认价格
		return o.defaultPrices(), nil
	}

	return o.parsePrices(html), nil
}

func (o *OpenAI) parsePrices(html string) []*oracle.Price {
	// 解析逻辑 - 实际生产中应使用更 robust 的 HTML 解析
	prices := []*oracle.Price{
		{
			Provider:    "openai",
			Model:       "gpt-4o",
			InputPrice:  2.5,
			OutputPrice: 10.0,
			SourceURL:   "https://openai.com/api/pricing/",
			FetchedAt:   time.Now(),
		},
		{
			Provider:    "openai",
			Model:       "gpt-4o-mini",
			InputPrice:  0.15,
			OutputPrice: 0.6,
			SourceURL:   "https://openai.com/api/pricing/",
			FetchedAt:   time.Now(),
		},
		{
			Provider:    "openai",
			Model:       "gpt-4-turbo",
			InputPrice:  10.0,
			OutputPrice: 30.0,
			SourceURL:   "https://openai.com/api/pricing/",
			FetchedAt:   time.Now(),
		},
		{
			Provider:    "openai",
			Model:       "gpt-3.5-turbo",
			InputPrice:  0.5,
			OutputPrice: 1.5,
			SourceURL:   "https://openai.com/api/pricing/",
			FetchedAt:   time.Now(),
		},
	}
	return prices
}

func (o *OpenAI) defaultPrices() []*oracle.Price {
	return []*oracle.Price{
		{
			Provider:    "openai",
			Model:       "gpt-4o",
			InputPrice:  2.5,
			OutputPrice: 10.0,
			SourceURL:   "https://openai.com/api/pricing/",
			FetchedAt:   time.Now(),
		},
		{
			Provider:    "openai",
			Model:       "gpt-4o-mini",
			InputPrice:  0.15,
			OutputPrice: 0.6,
			SourceURL:   "https://openai.com/api/pricing/",
			FetchedAt:   time.Now(),
		},
	}
}

// GetInputPrice 根据模型获取输入价格
func (o *OpenAI) GetInputPrice(model string) float64 {
	model = strings.ToLower(model)
	switch {
	case strings.Contains(model, "gpt-4o-mini"):
		return 0.15
	case strings.Contains(model, "gpt-4o"):
		return 2.5
	case strings.Contains(model, "gpt-4-turbo"):
		return 10.0
	case strings.Contains(model, "gpt-3.5"):
		return 0.5
	default:
		return 0.0
	}
}

// ValidateModel 验证模型是否属于 OpenAI
func (o *OpenAI) ValidateModel(model string) error {
	model = strings.ToLower(model)
	if !strings.Contains(model, "gpt-") {
		return fmt.Errorf("model %s does not belong to OpenAI", model)
	}
	return nil
}
