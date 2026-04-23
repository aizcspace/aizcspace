package http402

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/aptos-labs/aptos-go-sdk"
)

// AptosClientExt 扩展的 Aptos 客户端接口，支持完整的链上操作
type AptosClientExt interface {
	AptosClient

	// 交易相关
	BuildTransaction(ctx context.Context, sender string, payload aptos.TransactionPayload, options ...any) (rawTxn *aptos.RawTransaction, err error)
	SignTransaction(account *aptos.Account, rawTxn *aptos.RawTransaction) (signedTxn *aptos.SignedTransaction, err error)
	SubmitTransaction(signedTxn *aptos.SignedTransaction) (txnHash string, err error)
	WaitForTransaction(txnHash string, options ...any) (err error)
	View(ctx context.Context, payload aptos.ViewPayload) (values []any, err error)

	// 账户相关
	AccountBalance(address string, tokenType string) (uint64, error)

	// 事件相关
	GetEventsByEventHandle(address string, eventHandle string, fieldName string, startSeqNum uint64, limit uint64) ([]any, error)
}

// x402ContractConfig x402 合约配置
type x402ContractConfig struct {
	ModuleAddress string
	ModuleName    string
}

// defaultX402Config 默认 x402 合约配置
var defaultX402Config = x402ContractConfig{
	ModuleAddress: "0xgaas_platform",
	ModuleName:    "x402_payment_registry",
}

// aptosClientExt AptosClientExt 的实现
type aptosClientExt struct {
	client        *aptos.Client
	config        *x402ContractConfig
	network       aptos.Network
	facilitatorAccount *aptos.Account
}

// NewAptosClientExt 创建扩展的 Aptos 客户端
func NewAptosClientExt(nodeURL string, network string, privateKey string) (AptosClientExt, error) {
	net := aptos.Network(network)
	if net == "" {
		net = aptos.Devnet
	}

	client, err := aptos.NewClient(net)
	if err != nil {
		return nil, fmt.Errorf("create aptos client: %w", err)
	}

	// 如果有私钥，创建 facilitator 账户
	var facilitatorAccount *aptos.Account
	if privateKey != "" {
		facilitatorAccount, err = aptos.NewAccountFromPrivateKey(privateKey)
		if err != nil {
			return nil, fmt.Errorf("create facilitator account: %w", err)
		}
	}

	return &aptosClientExt{
		client:             client,
		config:             &defaultX402Config,
		network:            net,
		facilitatorAccount: facilitatorAccount,
	}, nil
}

// VerifyPayment 验证支付交易
func (c *aptosClientExt) VerifyPayment(ctx context.Context, txHash string) (*Payment, error) {
	// 等待交易确认
	err := c.client.WaitForTransaction(txHash)
	if err != nil {
		return nil, fmt.Errorf("transaction not found: %w", err)
	}

	// 获取交易详情
	txn, err := c.client.TransactionByHash(txHash)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}

	// 解析交易中的支付信息
	payment := &Payment{
		TxHash:    txHash,
		Timestamp: time.Now(),
	}

	// 从交易事件中提取支付信息
	if txn.Success {
		// 解析事件获取支付详情
		for _, event := range txn.Events {
			if event.Type == fmt.Sprintf("%s::%s::PaymentCreated", c.config.ModuleAddress, c.config.ModuleName) {
				var eventData struct {
					PaymentID uint64 `json:"payment_id"`
					Payer     string `json:"payer"`
					Recipient string `json:"recipient"`
					Amount    string `json:"amount"`
					TokenType uint8  `json:"token_type"`
				}
				data, _ := json.Marshal(event.Data)
				json.Unmarshal(data, &eventData)

				payment.Payer = eventData.Payer
				payment.Recipient = eventData.Recipient
				amount, _ := new(big.Int).SetString(eventData.Amount, 10)
				if amount != nil {
					payment.Amount = amount.Uint64()
				}
				payment.Token = tokenTypeToString(eventData.TokenType)
			}
		}
	}

	return payment, nil
}

// BuildTransaction 构建交易
func (c *aptosClientExt) BuildTransaction(ctx context.Context, sender string, payload aptos.TransactionPayload, options ...any) (*aptos.RawTransaction, error) {
	// 获取账户序列号
	account, err := c.client.Account(sender)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	// 构建原始交易
	return &aptos.RawTransaction{
		Sender:                  account.AuthenticationKey,
		SequenceNumber:          account.SequenceNumber,
		Payload:                 payload,
		MaxGasAmount:            100000,
		GasUnitPrice:            100,
		ExpirationTimestampSecs: uint64(time.Now().Add(5 * time.Minute).Unix()),
		ChainId:                 uint8(c.network.ChainId()),
	}, nil
}

// SignTransaction 签名交易
func (c *aptosClientExt) SignTransaction(account *aptos.Account, rawTxn *aptos.RawTransaction) (*aptos.SignedTransaction, error) {
	return rawTxn.Sign(account)
}

// SubmitTransaction 提交交易
func (c *aptosClientExt) SubmitTransaction(signedTxn *aptos.SignedTransaction) (string, error) {
	return c.client.SubmitTransaction(signedTxn)
}

// WaitForTransaction 等待交易确认
func (c *aptosClientExt) WaitForTransaction(txnHash string, options ...any) error {
	return c.client.WaitForTransaction(txnHash)
}

// View 调用 view 函数
func (c *aptosClientExt) View(ctx context.Context, payload aptos.ViewPayload) ([]any, error) {
	return c.client.View(payload)
}

// AccountBalance 查询账户余额
func (c *aptosClientExt) AccountBalance(address string, tokenType string) (uint64, error) {
	// 构建 view payload 查询余额
	payload := aptos.ViewPayload{
		Module: aptos.ModuleId{
			Address: aptos.AccountAddress{},
			Name:    "coin",
		},
		Function: "balance",
		ArgTypes: []aptos.TypeTag{},
		Args:     []any{address},
	}

	values, err := c.client.View(payload)
	if err != nil {
		return 0, err
	}

	if len(values) > 0 {
		if balance, ok := values[0].(string); ok {
			b, _ := new(big.Int).SetString(balance, 10)
			if b != nil {
				return b.Uint64(), nil
			}
		}
	}

	return 0, nil
}

// GetEventsByEventHandle 通过事件句柄获取事件
func (c *aptosClientExt) GetEventsByEventHandle(address string, eventHandle string, fieldName string, startSeqNum uint64, limit uint64) ([]any, error) {
	// 使用 HTTP API 获取事件
	url := fmt.Sprintf("%s/accounts/%s/events/%s/%s?start=%d&limit=%d",
		c.client.NodeURL, address, eventHandle, fieldName, startSeqNum, limit)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var events []any
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, err
	}

	return events, nil
}

// CallCreatePayment 调用链上创建支付
func (c *aptosClientExt) CallCreatePayment(ctx context.Context, req CreatePaymentRequest, nonce uint64, expiresAt int64) (uint64, error) {
	if c.facilitatorAccount == nil {
		return 0, fmt.Errorf("facilitator account not configured")
	}

	// 构建交易 payload
	payload := aptos.TransactionPayload{
		Payload: &aptos.EntryFunction{
			Module: aptos.ModuleId{
				Address: aptos.AccountAddress{}, // TODO: 使用实际合约地址
				Name:    c.config.ModuleName,
			},
			Function: "create_payment",
			ArgTypes: []aptos.TypeTag{},
			Args: []any{
				req.Recipient,
				req.Amount.Uint64(),
				stringToTokenType(req.TokenType),
				req.ResourceID,
				uint64(expiresAt - time.Now().Unix()),
				[]byte{}, // metadata
			},
		},
	}

	// 构建、签名并提交交易
	rawTxn, err := c.BuildTransaction(ctx, c.facilitatorAccount.Address.String(), payload)
	if err != nil {
		return 0, fmt.Errorf("build transaction: %w", err)
	}

	signedTxn, err := c.SignTransaction(c.facilitatorAccount, rawTxn)
	if err != nil {
		return 0, fmt.Errorf("sign transaction: %w", err)
	}

	txnHash, err := c.SubmitTransaction(signedTxn)
	if err != nil {
		return 0, fmt.Errorf("submit transaction: %w", err)
	}

	// 等待交易确认
	if err := c.WaitForTransaction(txnHash); err != nil {
		return 0, fmt.Errorf("wait for transaction: %w", err)
	}

	// 从交易事件中提取 payment_id
	// 这里简化处理，实际应该从交易回执中解析
	return nonce, nil
}

// CallSettlePayment 调用链上结算支付
func (c *aptosClientExt) CallSettlePayment(ctx context.Context, paymentID uint64, payerSignature string) (string, error) {
	if c.facilitatorAccount == nil {
		return "", fmt.Errorf("facilitator account not configured")
	}

	payload := aptos.TransactionPayload{
		Payload: &aptos.EntryFunction{
			Module: aptos.ModuleId{
				Address: aptos.AccountAddress{},
				Name:    c.config.ModuleName,
			},
			Function: "settle_payment",
			ArgTypes: []aptos.TypeTag{},
			Args: []any{
				paymentID,
				[]byte(payerSignature),
			},
		},
	}

	rawTxn, err := c.BuildTransaction(ctx, c.facilitatorAccount.Address.String(), payload)
	if err != nil {
		return "", fmt.Errorf("build transaction: %w", err)
	}

	signedTxn, err := c.SignTransaction(c.facilitatorAccount, rawTxn)
	if err != nil {
		return "", fmt.Errorf("sign transaction: %w", err)
	}

	txnHash, err := c.SubmitTransaction(signedTxn)
	if err != nil {
		return "", fmt.Errorf("submit transaction: %w", err)
	}

	if err := c.WaitForTransaction(txnHash); err != nil {
		return "", fmt.Errorf("wait for transaction: %w", err)
	}

	return txnHash, nil
}

// CallRefundPayment 调用链上退款
func (c *aptosClientExt) CallRefundPayment(ctx context.Context, paymentID uint64, reason string) error {
	if c.facilitatorAccount == nil {
		return fmt.Errorf("facilitator account not configured")
	}

	payload := aptos.TransactionPayload{
		Payload: &aptos.EntryFunction{
			Module: aptos.ModuleId{
				Address: aptos.AccountAddress{},
				Name:    c.config.ModuleName,
			},
			Function: "refund_payment",
			ArgTypes: []aptos.TypeTag{},
			Args: []any{
				paymentID,
				reason,
			},
		},
	}

	rawTxn, err := c.BuildTransaction(ctx, c.facilitatorAccount.Address.String(), payload)
	if err != nil {
		return fmt.Errorf("build transaction: %w", err)
	}

	signedTxn, err := c.SignTransaction(c.facilitatorAccount, rawTxn)
	if err != nil {
		return fmt.Errorf("sign transaction: %w", err)
	}

	txnHash, err := c.SubmitTransaction(signedTxn)
	if err != nil {
		return fmt.Errorf("submit transaction: %w", err)
	}

	if err := c.WaitForTransaction(txnHash); err != nil {
		return fmt.Errorf("wait for transaction: %w", err)
	}

	return nil
}

// QueryPaymentStatus 查询链上支付状态
func (c *aptosClientExt) QueryPaymentStatus(ctx context.Context, paymentID uint64) (string, error) {
	payload := aptos.ViewPayload{
		Module: aptos.ModuleId{
			Address: aptos.AccountAddress{},
			Name:    c.config.ModuleName,
		},
		Function: "get_payment",
		ArgTypes: []aptos.TypeTag{},
		Args:     []any{paymentID},
	}

	values, err := c.View(ctx, payload)
	if err != nil {
		return "", fmt.Errorf("view payment: %w", err)
	}

	if len(values) < 8 {
		return "", fmt.Errorf("invalid response length")
	}

	// 解析状态 (第8个返回值)
	status, ok := values[7].(uint8)
	if !ok {
		return "", fmt.Errorf("invalid status type")
	}

	switch status {
	case 0:
		return "pending", nil
	case 1:
		return "completed", nil
	case 2:
		return "refunded", nil
	case 3:
		return "expired", nil
	default:
		return "unknown", nil
	}
}

// GetPaymentInfo 从链上获取支付信息
func (c *aptosClientExt) GetPaymentInfo(ctx context.Context, paymentID uint64) (*paymentInfo, error) {
	payload := aptos.ViewPayload{
		Module: aptos.ModuleId{
			Address: aptos.AccountAddress{},
			Name:    c.config.ModuleName,
		},
		Function: "get_payment",
		ArgTypes: []aptos.TypeTag{},
		Args:     []any{paymentID},
	}

	values, err := c.View(ctx, payload)
	if err != nil {
		return nil, fmt.Errorf("view payment: %w", err)
	}

	if len(values) < 8 {
		return nil, fmt.Errorf("invalid response length")
	}

	info := &paymentInfo{
		PaymentID: paymentID,
	}

	// 解析返回值
	if amount, ok := values[2].(string); ok {
		a, _ := new(big.Int).SetString(amount, 10)
		if a != nil {
			info.Amount = a.Uint64()
		}
	}

	if expiresAt, ok := values[5].(uint64); ok {
		info.ExpiresAt = int64(expiresAt)
	}

	if status, ok := values[7].(uint8); ok {
		switch status {
		case 0:
			info.Status = "pending"
		case 1:
			info.Status = "completed"
		case 2:
			info.Status = "refunded"
		case 3:
			info.Status = "expired"
		}
	}

	return info, nil
}

// 辅助函数

func tokenTypeToString(tokenType uint8) string {
	switch tokenType {
	case 1:
		return "AIZC"
	case 2:
		return "AIT"
	case 3:
		return "USDC"
	default:
		return "UNKNOWN"
	}
}

func stringToTokenType(tokenType string) uint8 {
	switch tokenType {
	case "AIZC":
		return 1
	case "AIT":
		return 2
	case "USDC":
		return 3
	default:
		return 1
	}
}
