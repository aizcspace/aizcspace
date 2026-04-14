package chain

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/crypto"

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

// GetPrice 从链上获取价格（通过 EVM eth_call 调用 getPrice(string,string) view 函数）
func (c *Client) GetPrice(ctx context.Context, provider, model string) (*oracle.Price, error) {
	if c.rpcURL == "" {
		return nil, fmt.Errorf("rpc URL not configured")
	}
	if c.contract == "" {
		return nil, fmt.Errorf("contract address not configured")
	}

	// ABI encode getPrice(string,string)
	selector := crypto.Keccak256([]byte("getPrice(string,string)"))[:4]
	data, err := encodeABIStrings(selector, provider, model)
	if err != nil {
		return nil, fmt.Errorf("failed to encode call data: %w", err)
	}

	payload := map[string]interface{}{
		"to":   c.contract,
		"data": "0x" + hex.EncodeToString(data),
	}
	body, _ := json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "eth_call",
		"params":  []interface{}{payload, "latest"},
		"id":      1,
	})

	req, err := http.NewRequestWithContext(ctx, "POST", c.rpcURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call rpc: %w", err)
	}
	defer resp.Body.Close()

	var rpcResp struct {
		Result string `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return nil, fmt.Errorf("failed to decode rpc response: %w", err)
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	raw, err := hex.DecodeString(strings.TrimPrefix(rpcResp.Result, "0x"))
	if err != nil || len(raw) < 64 {
		return nil, fmt.Errorf("invalid response data")
	}

	inputPriceWei := new(big.Int).SetBytes(raw[:32])
	outputPriceWei := new(big.Int).SetBytes(raw[32:64])

	// 合约存储价格为 1e6 精度（即每 1M tokens 的美元价格 * 1e6）
	inputPrice := new(big.Float).Quo(new(big.Float).SetInt(inputPriceWei), big.NewFloat(1e6))
	outputPrice := new(big.Float).Quo(new(big.Float).SetInt(outputPriceWei), big.NewFloat(1e6))

	ip, _ := inputPrice.Float64()
	op, _ := outputPrice.Float64()

	return &oracle.Price{
		Provider:    provider,
		Model:       model,
		InputPrice:  ip,
		OutputPrice: op,
		FetchedAt:   time.Now(),
	}, nil
}

func encodeABIStrings(selector []byte, a, b string) ([]byte, error) {
	pad32Left := func(data []byte) []byte {
		if len(data) >= 32 {
			return data[:32]
		}
		return append(make([]byte, 32-len(data)), data...)
	}
	pad32Right := func(data []byte) []byte {
		padding := 32 - len(data)%32
		if padding == 32 {
			padding = 0
		}
		return append(data, make([]byte, padding)...)
	}

	aBytes := []byte(a)
	bBytes := []byte(b)
	aLen := len(aBytes)
	bLen := len(bBytes)

	offsetA := big.NewInt(64) // 2 * 32 bytes for the two offset slots
	offsetB := big.NewInt(int64(64 + 32 + ((aLen+31)/32)*32))

	buf := new(bytes.Buffer)
	buf.Write(selector)
	buf.Write(pad32Left(offsetA.Bytes()))
	buf.Write(pad32Left(offsetB.Bytes()))
	buf.Write(pad32Left(big.NewInt(int64(aLen)).Bytes()))
	buf.Write(pad32Right(aBytes))
	buf.Write(pad32Left(big.NewInt(int64(bLen)).Bytes()))
	buf.Write(pad32Right(bBytes))

	return buf.Bytes(), nil
}

// IsConfigured 检查是否已配置链交互
func (c *Client) IsConfigured() bool {
	return c.rpcURL != "" && c.contract != "" && c.privateKey != ""
}
