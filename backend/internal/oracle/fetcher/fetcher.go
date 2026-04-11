package fetcher

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gaas-platform/backend/internal/oracle"
)

// Fetcher 价格抓取器接口
type Fetcher interface {
	Fetch(ctx context.Context) ([]*oracle.Price, error)
	Name() string
}

// parser 解析器
type parser struct{}

// ParsePrice 解析价格字符串为 float64（单位：美元/1M tokens）
func (p *parser) ParsePrice(priceStr string) float64 {
	priceStr = strings.ReplaceAll(priceStr, "$", "")
	priceStr = strings.ReplaceAll(priceStr, ",", "")
	priceStr = strings.TrimSpace(priceStr)

	// 支持 "0.01" 或 "0.01 / 1M tokens" 格式
	re := regexp.MustCompile(`[\d.]+`)
	match := re.FindString(priceStr)
	if match == "" {
		return 0
	}

	price, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return 0
	}
	return price
}

// Manager 抓取管理器
type Manager struct {
	fetchers map[string]Fetcher
	parser   *parser
	client   *http.Client
}

// NewManager 创建抓取管理器
func NewManager() *Manager {
	return &Manager{
		fetchers: make(map[string]Fetcher),
		parser:   &parser{},
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Register 注册抓取器
func (m *Manager) Register(f Fetcher) {
	m.fetchers[f.Name()] = f
}

// Fetch 抓取指定提供商的价格
func (m *Manager) Fetch(ctx context.Context, provider string) ([]*oracle.Price, error) {
	f, ok := m.fetchers[provider]
	if !ok {
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
	return f.Fetch(ctx)
}

// FetchAll 抓取所有提供商的价格
func (m *Manager) FetchAll(ctx context.Context) ([]*oracle.Price, error) {
	var allPrices []*oracle.Price
	for _, f := range m.fetchers {
		prices, err := f.Fetch(ctx)
		if err != nil {
			continue
		}
		allPrices = append(allPrices, prices...)
	}
	return allPrices, nil
}

// Providers 返回所有已注册的提供商
func (m *Manager) Providers() []string {
	providers := make([]string, 0, len(m.fetchers))
	for name := range m.fetchers {
		providers = append(providers, name)
	}
	return providers
}

// fetchURL 通用HTTP获取方法
func (m *Manager) fetchURL(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; GAAS-Oracle/1.0)")

	resp, err := m.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
