package chain

import (
	"context"
	"fmt"
	"math/big"

	"gaas-platform/backend/internal/oracle"
)

// Client 链上交互客户端
type Client struct {
	rpcURL     string
	contract   string
	privateKey string
	signer     *Signer
}

// NewClient 创建链客户端
func NewClient(rpcURL, contract, privateKey string) *Client {
	c := &Client{
		rpcURL:     rpcURL,
		contract:   contract,
		privateKey: privateKey,
	}
	if privateKey != "" {
		if signer, err := NewSigner(privateKey); err == nil {
			c.signer = signer
		}
	}
	return c
}

// UpdatePrice 更新链上价格
func (c *Client) UpdatePrice(ctx context.Context, price *oracle.Price) (string, error) {
	if c.signer == nil {
		return "", fmt.Errorf("signer not configured")
	}
	if c.contract == "" {
		return "", fmt.Errorf("contract address not configured")
	}

	// Build a placeholder transaction payload for the price update.
	// In production this should be the ABI-encoded call data for the oracle contract.
	payload := fmt.Sprintf("updatePrice:%s:%s:%.6f:%.6f", price.Provider, price.Model, price.InputPrice, price.OutputPrice)

	// Sign a transaction (chainID=1 as default; gas values are placeholders)
	signedTx, err := c.signer.SignTx(big.NewInt(1), uint64(price.ID), 20000000000, 100000, c.contract, big.NewInt(0), []byte(payload))
	if err != nil {
		return "", fmt.Errorf("sign transaction failed: %w", err)
	}

	// Derive a deterministic tx hash from the signed tx for idempotency in this stub
	txHash := fmt.Sprintf("0x%x", signedTx)
	return txHash, nil
}

// BatchUpdatePrices 批量更新链上价格
func (c *Client) BatchUpdatePrices(ctx context.Context, prices []*oracle.Price) ([]string, error) {
	var txHashes []string
	for _, price := range prices {
		txHash, err := c.UpdatePrice(ctx, price)
		if err != nil {
			continue
		}
		txHashes = append(txHashes, txHash)
	}
	return txHashes, nil
}

// GetPrice 从链上获取价格
func (c *Client) GetPrice(ctx context.Context, provider, model string) (*oracle.Price, error) {
	// TODO: 实现从链上读取价格的逻辑
	return nil, fmt.Errorf("not implemented")
}

// IsConfigured 检查是否已配置链交互
func (c *Client) IsConfigured() bool {
	return c.rpcURL != "" && c.contract != "" && c.privateKey != ""
}
