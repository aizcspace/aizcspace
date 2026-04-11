package oracle

import "time"

// Price 代表AI模型的价格信息
type Price struct {
	ID          int64     `json:"id" db:"id"`
	Provider    string    `json:"provider" db:"provider"`
	Model       string    `json:"model" db:"model"`
	InputPrice  float64   `json:"input_price" db:"input_price"`  // 每1M tokens价格
	OutputPrice float64   `json:"output_price" db:"output_price"`
	SourceURL   string    `json:"source_url" db:"source_url"`
	FetchedAt   time.Time `json:"fetched_at" db:"fetched_at"`
}

// PriceHistory 代表历史价格记录
type PriceHistory struct {
	ID          int64     `json:"id" db:"id"`
	Provider    string    `json:"provider" db:"provider"`
	Model       string    `json:"model" db:"model"`
	InputPrice  float64   `json:"input_price" db:"input_price"`
	OutputPrice float64   `json:"output_price" db:"output_price"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// FetchRequest 手动抓取请求
type FetchRequest struct {
	Provider string `json:"provider"` // openai, anthropic, gemini
}

// FetchResponse 抓取响应
type FetchResponse struct {
	Success   bool      `json:"success"`
	Provider  string    `json:"provider"`
	Prices    []*Price  `json:"prices"`
	FetchedAt time.Time `json:"fetched_at"`
	Error     string    `json:"error,omitempty"`
}
