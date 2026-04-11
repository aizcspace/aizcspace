// Package blockchain provides Aptos blockchain interaction for the marketplace.
package blockchain

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"gaas-platform/backend/internal/marketplace/config"
)

// TransactionStatus represents the status of an Aptos transaction.
type TransactionStatus string

const (
	// TransactionStatusPending means the transaction is pending.
	TransactionStatusPending TransactionStatus = "pending"
	// TransactionStatusSuccess means the transaction succeeded.
	TransactionStatusSuccess TransactionStatus = "success"
	// TransactionStatusFailed means the transaction failed.
	TransactionStatusFailed TransactionStatus = "failed"
)

// AptosClient provides interaction with the Aptos blockchain.
type AptosClient struct {
	config     *config.AptosConfig
	httpClient *http.Client
}

// AptosTransaction represents an Aptos transaction.
type AptosTransaction struct {
	Hash       string                 `json:"hash"`
	Sender     string                 `json:"sender"`
	SequenceNumber string             `json:"sequence_number"`
	MaxGasAmount   string             `json:"max_gas_amount"`
	GasUnitPrice   string             `json:"gas_unit_price"`
	ExpirationTimestampSecs string    `json:"expiration_timestamp_secs"`
	Payload    map[string]interface{} `json:"payload"`
	Signature  map[string]interface{} `json:"signature"`
}

// TransactionResponse represents the response from a transaction query.
type TransactionResponse struct {
	Hash                string                 `json:"hash"`
	Sender              string                 `json:"sender"`
	SequenceNumber      string                 `json:"sequence_number"`
	MaxGasAmount        string                 `json:"max_gas_amount"`
	GasUnitPrice        string                 `json:"gas_unit_price"`
	ExpirationTimestampSecs string             `json:"expiration_timestamp_secs"`
	Payload             map[string]interface{} `json:"payload"`
	Signature           map[string]interface{} `json:"signature"`
	Events              []map[string]interface{} `json:"events"`
	Timestamp           string                 `json:"timestamp"`
	Type                string                 `json:"type"`
	Success             bool                   `json:"success"`
	VMStatus            string                 `json:"vm_status"`
	GasUsed             string                 `json:"gas_used"`
}

// AccountResource represents an account resource.
type AccountResource struct {
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}

// NewAptosClient creates a new Aptos client.
func NewAptosClient(cfg *config.AptosConfig) *AptosClient {
	return &AptosClient{
		config: cfg,
		httpClient: &http.Client{
			Timeout: cfg.TransactionTimeout,
		},
	}
}

// TransferAIZC transfers AIZC tokens from one address to another.
// Returns the transaction hash on success.
func (c *AptosClient) TransferAIZC(
	ctx context.Context,
	from string,
	to string,
	amount int64,
) (string, error) {
	if from == "" || to == "" {
		return "", errors.New("from and to addresses are required")
	}

	if amount <= 0 {
		return "", errors.New("amount must be greater than 0")
	}

	// Build the transfer payload
	payload := map[string]interface{}{
		"type":          "entry_function_payload",
		"function":      fmt.Sprintf("%s::transfer", c.config.AIZCModule),
		"type_arguments": []string{},
		"arguments": []interface{}{
			to,
			fmt.Sprintf("%d", amount),
		},
	}

	// Submit the transaction
	txHash, err := c.submitTransaction(ctx, from, payload)
	if err != nil {
		return "", fmt.Errorf("failed to submit transfer transaction: %w", err)
	}

	return txHash, nil
}

// GetAIZCBalance retrieves the AIZC balance for a given address.
func (c *AptosClient) GetAIZCBalance(ctx context.Context, address string) (int64, error) {
	if address == "" {
		return 0, errors.New("address is required")
	}

	url := fmt.Sprintf("%s/accounts/%s/resources", c.config.NodeURL, address)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch account resources: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to fetch account resources: status %d", resp.StatusCode)
	}

	var resources []AccountResource
	if err := json.NewDecoder(resp.Body).Decode(&resources); err != nil {
		return 0, fmt.Errorf("failed to decode account resources: %w", err)
	}

	// Find the AIZC coin store resource
	resourceType := fmt.Sprintf("%s<%s>", c.config.AIZCResource, c.config.AIZCModule)
	for _, resource := range resources {
		if resource.Type == resourceType {
			// Extract the balance from the coin store
			if coin, ok := resource.Data["coin"].(map[string]interface{}); ok {
				if value, ok := coin["value"].(string); ok {
					var balance int64
					if _, err := fmt.Sscanf(value, "%d", &balance); err != nil {
						return 0, fmt.Errorf("failed to parse balance: %w", err)
					}
					return balance, nil
				}
			}
		}
	}

	// If resource not found, balance is 0
	return 0, nil
}

// GetTransactionStatus retrieves the status of a transaction.
func (c *AptosClient) GetTransactionStatus(ctx context.Context, txHash string) (TransactionStatus, error) {
	if txHash == "" {
		return "", errors.New("transaction hash is required")
	}

	tx, err := c.GetTransaction(ctx, txHash)
	if err != nil {
		return "", err
	}

	if tx.Success {
		return TransactionStatusSuccess, nil
	}

	return TransactionStatusFailed, nil
}

// GetTransaction retrieves the full transaction details.
func (c *AptosClient) GetTransaction(ctx context.Context, txHash string) (*TransactionResponse, error) {
	if txHash == "" {
		return nil, errors.New("transaction hash is required")
	}

	url := fmt.Sprintf("%s/transactions/by_hash/%s", c.config.NodeURL, txHash)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch transaction: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("transaction not found: %s", txHash)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch transaction: status %d", resp.StatusCode)
	}

	var tx TransactionResponse
	if err := json.NewDecoder(resp.Body).Decode(&tx); err != nil {
		return nil, fmt.Errorf("failed to decode transaction: %w", err)
	}

	return &tx, nil
}

// WaitForTransaction waits for a transaction to be confirmed.
func (c *AptosClient) WaitForTransaction(
	ctx context.Context,
	txHash string,
	maxWait time.Duration,
) (*TransactionResponse, error) {
	if txHash == "" {
		return nil, errors.New("transaction hash is required")
	}

	ctx, cancel := context.WithTimeout(ctx, maxWait)
	defer cancel()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timeout waiting for transaction: %s", txHash)
		case <-ticker.C:
			tx, err := c.GetTransaction(ctx, txHash)
			if err != nil {
				// Transaction might not be available yet, continue waiting
				continue
			}
			return tx, nil
		}
	}
}

// BatchTransferAIZC performs multiple AIZC transfers in a batch.
// This is useful for settling earnings to multiple developers.
func (c *AptosClient) BatchTransferAIZC(
	ctx context.Context,
	from string,
	transfers []TransferRequest,
) ([]string, error) {
	if len(transfers) == 0 {
		return nil, errors.New("no transfers provided")
	}

	txHashes := make([]string, 0, len(transfers))

	// For simplicity, we process transfers sequentially
	// In production, you might want to batch them into a single transaction
	for _, transfer := range transfers {
		txHash, err := c.TransferAIZC(ctx, from, transfer.To, transfer.Amount)
		if err != nil {
			return txHashes, fmt.Errorf("failed to transfer to %s: %w", transfer.To, err)
		}
		txHashes = append(txHashes, txHash)
	}

	return txHashes, nil
}

// TransferRequest represents a single transfer in a batch.
type TransferRequest struct {
	To     string
	Amount int64
}

// submitTransaction submits a transaction to the Aptos blockchain.
func (c *AptosClient) submitTransaction(
	ctx context.Context,
	sender string,
	payload map[string]interface{},
) (string, error) {
	// Get account sequence number
	sequenceNumber, err := c.getSequenceNumber(ctx, sender)
	if err != nil {
		return "", fmt.Errorf("failed to get sequence number: %w", err)
	}

	// Build the transaction
	tx := map[string]interface{}{
		"sender":                  sender,
		"sequence_number":         fmt.Sprintf("%d", sequenceNumber),
		"max_gas_amount":          fmt.Sprintf("%d", c.config.MaxGasAmount),
		"gas_unit_price":          fmt.Sprintf("%d", c.config.GasUnitPrice),
		"expiration_timestamp_secs": fmt.Sprintf("%d", time.Now().Unix()+600),
		"payload":                 payload,
		"signature": map[string]interface{}{
			"type":       "ed25519_signature",
			"public_key": "", // TODO: Add public key
			"signature":  "", // TODO: Sign transaction
		},
	}

	// Submit the transaction
	url := fmt.Sprintf("%s/transactions", c.config.NodeURL)

	txJSON, err := json.Marshal(tx)
	if err != nil {
		return "", fmt.Errorf("failed to marshal transaction: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(txJSON))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to submit transaction: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		return "", fmt.Errorf("failed to submit transaction: status %d", resp.StatusCode)
	}

	var result struct {
		Hash string `json:"hash"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode transaction response: %w", err)
	}

	return result.Hash, nil
}

// getSequenceNumber retrieves the sequence number for an account.
func (c *AptosClient) getSequenceNumber(ctx context.Context, address string) (uint64, error) {
	url := fmt.Sprintf("%s/accounts/%s", c.config.NodeURL, address)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch account: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to fetch account: status %d", resp.StatusCode)
	}

	var account struct {
		SequenceNumber string `json:"sequence_number"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&account); err != nil {
		return 0, fmt.Errorf("failed to decode account: %w", err)
	}

	var seqNum uint64
	if _, err := fmt.Sscanf(account.SequenceNumber, "%d", &seqNum); err != nil {
		return 0, fmt.Errorf("failed to parse sequence number: %w", err)
	}

	return seqNum, nil
}

// DecodePrivateKey decodes a hex-encoded private key.
func DecodePrivateKey(key string) ([]byte, error) {
	if len(key) >= 2 && key[:2] == "0x" {
		key = key[2:]
	}
	return hex.DecodeString(key)
}

// EncodePublicKey encodes a public key to hex string.
func EncodePublicKey(key []byte) string {
	return "0x" + hex.EncodeToString(key)
}
