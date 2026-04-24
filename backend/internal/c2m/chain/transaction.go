package chain

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aptos-labs/aptos-go-sdk"
)

// TransactionResult 交易结果
type TransactionResult struct {
	Hash      string
	Success   bool
	Version   uint64
	GasUsed   uint64
	Events    []any
	Timestamp time.Time
}

// buildAndSubmitTransaction 构建并提交交易
func (c *c2mChainClient) buildAndSubmitTransaction(
	ctx context.Context,
	function string,
	args []any,
	senderPrivateKey string,
) (*TransactionResult, error) {
	if c.client == nil {
		return nil, fmt.Errorf("aptos client not initialized")
	}

	// 1. 解析发送者私钥
	account, err := c.parsePrivateKey(senderPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	// 2. 获取账户序列号
	accountInfo, err := c.client.GetAccount(ctx, account.Address)
	if err != nil {
		return nil, fmt.Errorf("get account info: %w", err)
	}
	sequenceNum := accountInfo.SequenceNumber

	// 3. 构建交易载荷
	moduleAddr, err := aptos.ParseHexAddress(c.contractAddr)
	if err != nil {
		return nil, fmt.Errorf("parse contract address: %w", err)
	}

	payload := aptos.TransactionPayload{
		Payload: &aptos.EntryFunction{
			Module: aptos.ModuleId{
				Address: moduleAddr,
				Name:    "SupplyDemandMatching",
			},
			Function: function,
			ArgTypes: []aptos.TypeTag{},
			Args:     args,
		},
	}

	// 4. 构建原始交易
	rawTx, err := c.client.BuildTransaction(ctx, account.Address, payload,
		aptos.SequenceNumber(sequenceNum),
		aptos.MaxGasAmount(100000),
		aptos.GasUnitPrice(100),
		aptos.ExpirationTimestampSeconds(uint64(time.Now().Add(5*time.Minute).Unix())),
	)
	if err != nil {
		return nil, fmt.Errorf("build transaction: %w", err)
	}

	// 5. 签名交易
	signedTx, err := rawTx.SignedTransaction(account)
	if err != nil {
		return nil, fmt.Errorf("sign transaction: %w", err)
	}

	// 6. 提交交易
	submission, err := c.client.SubmitTransaction(ctx, signedTx)
	if err != nil {
		return nil, fmt.Errorf("submit transaction: %w", err)
	}

	// 7. 等待交易确认
	result, err := c.waitForTransaction(ctx, submission.Hash)
	if err != nil {
		return nil, fmt.Errorf("wait for transaction: %w", err)
	}

	return result, nil
}

// parsePrivateKey 解析私钥
func (c *c2mChainClient) parsePrivateKey(privateKeyHex string) (*aptos.Account, error) {
	// 移除 0x 前缀（如果有）
	if len(privateKeyHex) >= 2 && privateKeyHex[:2] == "0x" {
		privateKeyHex = privateKeyHex[2:]
	}

	// 创建账户
	account, err := aptos.NewAccountFromPrivateKeyHex(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("create account from private key: %w", err)
	}

	return account, nil
}

// waitForTransaction 等待交易确认
func (c *c2mChainClient) waitForTransaction(ctx context.Context, hash string) (*TransactionResult, error) {
	maxRetries := 30
	retryInterval := 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		tx, err := c.client.TransactionByHash(ctx, hash)
		if err != nil {
			time.Sleep(retryInterval)
			continue
		}

		if tx.Type == "pending_transaction" {
			time.Sleep(retryInterval)
			continue
		}

		// 交易已确认
		result := &TransactionResult{
			Hash:    hash,
			Success: tx.Success,
		}

		if tx.Version != nil {
			result.Version = *tx.Version
		}

		if tx.GasUsed != nil {
			result.GasUsed = *tx.GasUsed
		}

		if tx.Timestamp != nil {
			result.Timestamp = time.Unix(int64(*tx.Timestamp)/1_000_000, 0)
		}

		// 解析事件
		if tx.Events != nil {
			result.Events = tx.Events
		}

		if !result.Success {
			return result, fmt.Errorf("transaction failed: %s", tx.VmStatus)
		}

		return result, nil
	}

	return nil, fmt.Errorf("transaction confirmation timeout")
}

// extractEventData 从交易结果中提取事件数据
func extractEventData[T any](result *TransactionResult, eventType string) (*T, error) {
	for _, event := range result.Events {
		eventMap, ok := event.(map[string]interface{})
		if !ok {
			continue
		}

		typeStr, ok := eventMap["type"].(string)
		if !ok || typeStr != eventType {
			continue
		}

		data, ok := eventMap["data"].(map[string]interface{})
		if !ok {
			continue
		}

		jsonData, err := json.Marshal(data)
		if err != nil {
			continue
		}

		var result T
		if err := json.Unmarshal(jsonData, &result); err != nil {
			continue
		}

		return &result, nil
	}

	return nil, fmt.Errorf("event type %s not found", eventType)
}
