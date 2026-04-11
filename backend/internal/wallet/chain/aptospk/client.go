package aptospk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/crypto/ed25519"
)

// AptosClient Aptos链客户端
type AptosClient struct {
	nodeURL string
	client  *http.Client
}

// NewAptosClient 创建Aptos客户端
func NewAptosClient(nodeURL string) *AptosClient {
	return &AptosClient{
		nodeURL: nodeURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Account 账户信息
type Account struct {
	Sequence      string `json:"sequence_number"`
	AuthKey       string `json:"authentication_key"`
	State         string `json:"state,omitempty"`
}

// GetAccount 获取账户信息
func (c *AptosClient) GetAccount(address string) (*Account, error) {
	url := fmt.Sprintf("%s/v1/accounts/%s", c.nodeURL, address)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // Account not found
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var account Account
	if err := json.NewDecoder(resp.Body).Decode(&account); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &account, nil
}

// Balance 余额
type Balance struct {
	Coin struct {
		Value string `json:"value"`
	} `json:"coin"`
}

// GetBalance 获取Aptos coin余额
func (c *AptosClient) GetBalance(address string) (int64, error) {
	url := fmt.Sprintf("%s/v1/accounts/%s/resources", c.nodeURL, address)

	resp, err := c.client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return 0, nil
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var resources []json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&resources); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	// Parse balance from AptosCoinStore
	for _, r := range resources {
		var typ struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(r, &typ); err != nil {
			continue
		}
		if typ.Type == "0x1::coin::CoinStore<0x1::aptos_coin::AptosCoin>" {
			var balance Balance
			if err := json.Unmarshal(r, &balance); err != nil {
				continue
			}
			var val int64
			fmt.Sscanf(balance.Coin.Value, "%d", &val)
			return val, nil
		}
	}

	return 0, nil
}

// TransferPayload 转账交易payload
type TransferPayload struct {
	Type          string `json:"type"`
	Function      string `json:"function"`
	TypeArguments []string `json:"type_arguments"`
	Arguments     []interface{} `json:"arguments"`
}

// TransactionRequest 交易请求
type TransactionRequest struct {
	Sender            string          `json:"sender"`
	SequenceNumber    string          `json:"sequence_number"`
	MaxGasAmount      string          `json:"max_gas_amount"`
	GasUnitPrice      string          `json:"gas_unit_price"`
	ExpirationTimestampSecs string     `json:"expiration_timestamp_secs"`
	Payload           TransferPayload `json:"payload"`
}

// SubmitTransaction 提交交易
func (c *AptosClient) SubmitTransaction(sender string, payload interface{}, signer *Signer) (string, error) {
	// Get account sequence
	account, err := c.GetAccount(sender)
	if err != nil {
		return "", fmt.Errorf("failed to get account: %w", err)
	}
	seq := "0"
	if account != nil {
		seq = account.Sequence
	}

	// Build transaction
	gasPrice := "100" // Minimum gas price
	expiry := fmt.Sprintf("%d", time.Now().Add(60*time.Second).Unix())

	txnReq := TransactionRequest{
		Sender:                 sender,
		SequenceNumber:         seq,
		MaxGasAmount:           "2000",
		GasUnitPrice:           gasPrice,
		ExpirationTimestampSecs: expiry,
		Payload:                payload.(TransferPayload),
	}

	// Sign transaction
	txnBytes, err := json.Marshal(txnReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal transaction: %w", err)
	}

	_, privKey, err := ParsePrivateKey(signer.privateKey)
	if err != nil {
		return "", err
	}

	sig, err := signer.Sign(txnBytes)
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	// Submit
	body := map[string]interface{}{
		"sender":                  sender,
		"sequence_number":         seq,
		"max_gas_amount":          "2000",
		"gas_unit_price":          gasPrice,
		"expiration_timestamp_secs": expiry,
		"payload":                 payload,
		"signature": map[string]interface{}{
			"type":      "ed25519_signature",
			"public_key": fmt.Sprintf("0x%x", privKey[32:]),
			"signature": fmt.Sprintf("0x%x", sig),
		},
	}

	jsonBody, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/v1/transactions", c.nodeURL), bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to submit transaction: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("transaction failed with status: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if hash, ok := result["hash"].(string); ok {
		return hash, nil
	}

	return "", fmt.Errorf("no transaction hash returned")
}

// ParsePrivateKey 解析私钥
func ParsePrivateKey(key ed25519.PrivateKey) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	if len(key) != ed25519.PrivateKeySize {
		return nil, nil, fmt.Errorf("invalid private key size")
	}
	pubKey := ed25519.PublicKey(key[32:])
	return pubKey, key, nil
}
