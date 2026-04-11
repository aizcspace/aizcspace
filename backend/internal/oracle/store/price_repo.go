package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"gaas-platform/backend/internal/oracle"
)

// PriceRepo 价格存储库
type PriceRepo struct {
	db *sql.DB
}

// NewPriceRepo 创建价格存储库
func NewPriceRepo(db *sql.DB) *PriceRepo {
	return &PriceRepo{db: db}
}

// InitSchema 初始化表结构
func (r *PriceRepo) InitSchema(ctx context.Context) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS oracle_prices (
			id BIGSERIAL PRIMARY KEY,
			provider VARCHAR(32) NOT NULL,
			model VARCHAR(64) NOT NULL,
			input_price DECIMAL(10, 6) NOT NULL,
			output_price DECIMAL(10, 6) NOT NULL,
			source_url TEXT,
			fetched_at TIMESTAMP DEFAULT NOW(),
			UNIQUE (provider, model)
		)`,
		`CREATE TABLE IF NOT EXISTS oracle_history (
			id BIGSERIAL PRIMARY KEY,
			provider VARCHAR(32) NOT NULL,
			model VARCHAR(64) NOT NULL,
			input_price DECIMAL(10, 6) NOT NULL,
			output_price DECIMAL(10, 6) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_history_provider_model ON oracle_history(provider, model)`,
		`CREATE INDEX IF NOT EXISTS idx_history_created_at ON oracle_history(created_at)`,
	}

	for _, q := range queries {
		if _, err := r.db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("init schema failed: %w", err)
		}
	}
	return nil
}

// SavePrice 保存价格（upsert）
func (r *PriceRepo) SavePrice(ctx context.Context, price *oracle.Price) error {
	query := `
		INSERT INTO oracle_prices (provider, model, input_price, output_price, source_url, fetched_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (provider, model) 
		DO UPDATE SET input_price = EXCLUDED.input_price, 
					  output_price = EXCLUDED.output_price,
					  source_url = EXCLUDED.source_url,
					  fetched_at = EXCLUDED.fetched_at
	`

	_, err := r.db.ExecContext(ctx, query, price.Provider, price.Model, price.InputPrice, price.OutputPrice, price.SourceURL, price.FetchedAt)
	if err != nil {
		return fmt.Errorf("save price failed: %w", err)
	}

	// 同时记录历史
	return r.saveHistory(ctx, price)
}

func (r *PriceRepo) saveHistory(ctx context.Context, price *oracle.Price) error {
	query := `
		INSERT INTO oracle_history (provider, model, input_price, output_price, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, query, price.Provider, price.Model, price.InputPrice, price.OutputPrice, time.Now())
	return err
}

// GetLatestPrices 获取最新价格
func (r *PriceRepo) GetLatestPrices(ctx context.Context) ([]*oracle.Price, error) {
	query := `
		SELECT id, provider, model, input_price, output_price, source_url, fetched_at
		FROM oracle_prices
		ORDER BY provider, model
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get prices failed: %w", err)
	}
	defer rows.Close()

	var prices []*oracle.Price
	for rows.Next() {
		p := &oracle.Price{}
		if err := rows.Scan(&p.ID, &p.Provider, &p.Model, &p.InputPrice, &p.OutputPrice, &p.SourceURL, &p.FetchedAt); err != nil {
			return nil, err
		}
		prices = append(prices, p)
	}
	return prices, rows.Err()
}

// GetPriceByProvider 获取指定提供商的价格
func (r *PriceRepo) GetPriceByProvider(ctx context.Context, provider string) ([]*oracle.Price, error) {
	query := `
		SELECT id, provider, model, input_price, output_price, source_url, fetched_at
		FROM oracle_prices
		WHERE provider = $1
		ORDER BY model
	`

	rows, err := r.db.QueryContext(ctx, query, provider)
	if err != nil {
		return nil, fmt.Errorf("get prices failed: %w", err)
	}
	defer rows.Close()

	var prices []*oracle.Price
	for rows.Next() {
		p := &oracle.Price{}
		if err := rows.Scan(&p.ID, &p.Provider, &p.Model, &p.InputPrice, &p.OutputPrice, &p.SourceURL, &p.FetchedAt); err != nil {
			return nil, err
		}
		prices = append(prices, p)
	}
	return prices, rows.Err()
}

// GetPriceByModel 获取指定模型的价格
func (r *PriceRepo) GetPriceByModel(ctx context.Context, model string) (*oracle.Price, error) {
	query := `
		SELECT id, provider, model, input_price, output_price, source_url, fetched_at
		FROM oracle_prices
		WHERE model = $1
		LIMIT 1
	`

	p := &oracle.Price{}
	err := r.db.QueryRowContext(ctx, query, model).Scan(&p.ID, &p.Provider, &p.Model, &p.InputPrice, &p.OutputPrice, &p.SourceURL, &p.FetchedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get price failed: %w", err)
	}
	return p, nil
}

// GetPriceHistory 获取价格历史
func (r *PriceRepo) GetPriceHistory(ctx context.Context, provider, model string, limit int) ([]*oracle.PriceHistory, error) {
	if limit <= 0 {
		limit = 100
	}

	query := `
		SELECT id, provider, model, input_price, output_price, created_at
		FROM oracle_history
		WHERE provider = $1 AND model = $2
		ORDER BY created_at DESC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, query, provider, model, limit)
	if err != nil {
		return nil, fmt.Errorf("get history failed: %w", err)
	}
	defer rows.Close()

	var history []*oracle.PriceHistory
	for rows.Next() {
		h := &oracle.PriceHistory{}
		if err := rows.Scan(&h.ID, &h.Provider, &h.Model, &h.InputPrice, &h.OutputPrice, &h.CreatedAt); err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	return history, rows.Err()
}

// DeleteOldHistory 删除旧历史记录
func (r *PriceRepo) DeleteOldHistory(ctx context.Context, days int) (int64, error) {
	query := `DELETE FROM oracle_history WHERE created_at < NOW() - INTERVAL '1 day' * $1`
	result, err := r.db.ExecContext(ctx, query, days)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
