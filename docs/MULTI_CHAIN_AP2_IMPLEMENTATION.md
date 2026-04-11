# GAAS Platform - 多链 + AP2 实施代码示例

本文档提供多链架构和 AP2 协议整合的关键代码实现示例。

---

## 目录

1. [统一链 SDK](#1-统一链-sdk)
2. [AP2 服务实现](#2-ap2-服务实现)
3. [x402 中间件](#3-x402-中间件)
4. [跨链桥合约](#4-跨链桥合约)
5. [A2A Agent 服务](#5-a2a-agent-服务)

---

## 1. 统一链 SDK

### 1.1 SDK 接口定义

```go
// backend/internal/chain/sdk.go
package chain

import (
    "context"
    "math/big"
)

// ChainType 链类型
type ChainType string

const (
    ChainAptos    ChainType = "aptos"
    ChainEthereum ChainType = "ethereum"
    ChainBase     ChainType = "base"
    ChainArbitrum ChainType = "arbitrum"
    ChainSolana   ChainType = "solana"
    ChainPolygon  ChainType = "polygon"
)

// UnifiedSDK 统一链操作接口
type UnifiedSDK interface {
    // 账户
    CreateAccount(ctx context.Context) (*Account, error)
    GetBalance(ctx context.Context, address string, token string) (*big.Int, error)

    // 转账
    Transfer(ctx context.Context, from, to string, amount *big.Int, token string) (*Transaction, error)

    // 合约调用
    CallContract(ctx context.Context, contract, method string, args ...interface{}) ([]byte, error)
    ExecuteContract(ctx context.Context, from, contract, method string, args ...interface{}) (*Transaction, error)

    // AP2 相关
    VerifyPayment(ctx context.Context, payment *PaymentProof) (bool, error)
    RegisterAgent(ctx context.Context, agent *AgentRegistration) (*Transaction, error)

    // 查询
    GetTransaction(ctx context.Context, txHash string) (*Transaction, error)
    WaitForConfirmation(ctx context.Context, txHash string) error
}

// Account 账户信息
type Account struct {
    Address    string
    PublicKey  string
    PrivateKey string // 加密存储
    Chain      ChainType
}

// Transaction 交易信息
type Transaction struct {
    Hash      string
    From      string
    To        string
    Amount    *big.Int
    Token     string
    Status    string
    Chain     ChainType
    CreatedAt int64
}
```

### 1.2 Aptos SDK 实现

```go
// backend/internal/chain/aptos/sdk.go
package aptos

import (
    "context"
    "encoding/hex"
    "fmt"
    "math/big"

    "github.com/aptos-labs/aptos-go-sdk"
    "gaas-platform/internal/chain"
)

type SDK struct {
    client    *aptos.Client
    nodeURL   string
    chainID   uint8
}

func NewSDK(nodeURL string) (*SDK, error) {
    client, err := aptos.NewClient(nodeURL)
    if err != nil {
        return nil, fmt.Errorf("failed to create aptos client: %w", err)
    }

    return &SDK{
        client:  client,
        nodeURL: nodeURL,
    }, nil
}

func (s *SDK) CreateAccount(ctx context.Context) (*chain.Account, error) {
    // 生成新账户
    account := aptos.NewAccount()

    // 在链上创建账户（需要 faucet 或已有账户资助）
    // 这里简化处理，实际部署需要 funding 逻辑

    return &chain.Account{
        Address:    account.Address().String(),
        PublicKey:  hex.EncodeToString(account.PubKey().Bytes()),
        PrivateKey: hex.EncodeToString(account.PrivateKey().Bytes()),
        Chain:      chain.ChainAptos,
    }, nil
}

func (s *SDK) GetBalance(ctx context.Context, address, token string) (*big.Int, error) {
    // 根据 token 类型选择不同的查询方式
    switch token {
    case "APT":
        // 查询原生代币余额
        balance, err := s.client.AccountBalance(address)
        if err != nil {
            return nil, err
        }
        return new(big.Int).SetUint64(balance), nil

    case "AIZC", "AIT":
        // 查询自定义代币余额
        resource, err := s.client.AccountResource(
            address,
            fmt.Sprintf("0x1::coin::CoinStore<%s::%s::%s>", s.getModuleAddress(), token, token),
        )
        if err != nil {
            return nil, err
        }

        // 解析资源数据
        coin := resource.Data["coin"].(map[string]interface{})
        value := coin["value"].(string)

        balance, _ := new(big.Int).SetString(value, 10)
        return balance, nil

    default:
        return nil, fmt.Errorf("unsupported token: %s", token)
    }
}

func (s *SDK) Transfer(ctx context.Context, from, to string, amount *big.Int, token string) (*chain.Transaction, error) {
    // 构建交易 payload
    var payload aptos.TransactionPayload

    if token == "APT" {
        // 原生代币转账
        payload = aptos.TransactionPayload{
            Type: "entry_function_payload",
            Function: "0x1::aptos_account::transfer",
            Arguments: []interface{}{to, amount.Uint64()},
        }
    } else {
        // 自定义代币转账
        payload = aptos.TransactionPayload{
            Type: "entry_function_payload",
            Function: fmt.Sprintf("%s::%s::transfer", s.getModuleAddress(), token),
            Arguments: []interface{}{to, amount.Uint64()},
        }
    }

    // 提交交易
    tx, err := s.client.SubmitTransaction(ctx, from, payload)
    if err != nil {
        return nil, fmt.Errorf("failed to submit transaction: %w", err)
    }

    return &chain.Transaction{
        Hash:   tx.Hash,
        From:   from,
        To:     to,
        Amount: amount,
        Token:  token,
        Status: "pending",
        Chain:  chain.ChainAptos,
    }, nil
}

func (s *SDK) ExecuteContract(ctx context.Context, from, contract, method string, args ...interface{}) (*chain.Transaction, error) {
    payload := aptos.TransactionPayload{
        Type:      "entry_function_payload",
        Function:  fmt.Sprintf("%s::%s", contract, method),
        Arguments: args,
    }

    tx, err := s.client.SubmitTransaction(ctx, from, payload)
    if err != nil {
        return nil, err
    }

    return &chain.Transaction{
        Hash:   tx.Hash,
        From:   from,
        Status: "pending",
        Chain:  chain.ChainAptos,
    }, nil
}

func (s *SDK) WaitForConfirmation(ctx context.Context, txHash string) error {
    // 轮询等待交易确认
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()

    timeout := time.After(60 * time.Second)

    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-timeout:
            return fmt.Errorf("timeout waiting for confirmation")
        case <-ticker.C:
            tx, err := s.client.TransactionByHash(txHash)
            if err != nil {
                continue
            }

            if tx.Success {
                return nil
            }

            if !tx.Success && tx.VmStatus != "" {
                return fmt.Errorf("transaction failed: %s", tx.VmStatus)
            }
        }
    }
}

func (s *SDK) getModuleAddress() string {
    // 从配置中获取模块部署地址
    return "0x..."
}
```

### 1.3 EVM SDK 实现 (Ethereum/Base/Arbitrum)

```go
// backend/internal/chain/evm/sdk.go
package evm

import (
    "context"
    "crypto/ecdsa"
    "fmt"
    "math/big"

    "github.com/ethereum/go-ethereum"
    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/core/types"
    "github.com/ethereum/go-ethereum/crypto"
    "github.com/ethereum/go-ethereum/ethclient"
    "gaas-platform/internal/chain"
)

type SDK struct {
    client  *ethclient.Client
    chainID *big.Int
    rpcURL  string
}

func NewSDK(rpcURL string, chainID int64) (*SDK, error) {
    client, err := ethclient.Dial(rpcURL)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to ethereum client: %w", err)
    }

    return &SDK{
        client:  client,
        chainID: big.NewInt(chainID),
        rpcURL:  rpcURL,
    }, nil
}

func (s *SDK) CreateAccount(ctx context.Context) (*chain.Account, error) {
    privateKey, err := crypto.GenerateKey()
    if err != nil {
        return nil, err
    }

    publicKey := privateKey.Public().(*ecdsa.PublicKey)
    address := crypto.PubkeyToAddress(*publicKey)

    return &chain.Account{
        Address:    address.Hex(),
        PublicKey:  hex.EncodeToString(crypto.FromECDSAPub(publicKey)),
        PrivateKey: hex.EncodeToString(crypto.FromECDSA(privateKey)),
        Chain:      s.getChainType(),
    }, nil
}

func (s *SDK) GetBalance(ctx context.Context, address, token string) (*big.Int, error) {
    addr := common.HexToAddress(address)

    if token == "ETH" || token == "" {
        // 原生代币
        return s.client.BalanceAt(ctx, addr, nil)
    }

    // ERC-20 代币
    tokenAddr := common.HexToAddress(token)

    // 调用 balanceOf 方法
    data := generateBalanceOfData(addr)

    msg := ethereum.CallMsg{
        To:   &tokenAddr,
        Data: data,
    }

    result, err := s.client.CallContract(ctx, msg, nil)
    if err != nil {
        return nil, err
    }

    return new(big.Int).SetBytes(result), nil
}

func (s *SDK) Transfer(ctx context.Context, from, to string, amount *big.Int, token string) (*chain.Transaction, error) {
    // 加载发送方私钥（实际应用中从安全存储获取）
    privateKey, err := crypto.HexToECDSA(fromPrivateKey)
    if err != nil {
        return nil, err
    }

    fromAddress := crypto.PubkeyToAddress(*privateKey.Public().(*ecdsa.PublicKey))

    // 获取 nonce
    nonce, err := s.client.PendingNonceAt(ctx, fromAddress)
    if err != nil {
        return nil, err
    }

    // 获取 gas 价格
    gasPrice, err := s.client.SuggestGasPrice(ctx)
    if err != nil {
        return nil, err
    }

    var tx *types.Transaction

    if token == "ETH" || token == "" {
        // ETH 转账
        toAddress := common.HexToAddress(to)
        gasLimit := uint64(21000)

        tx = types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPrice, nil)
    } else {
        // ERC-20 转账
        tokenAddr := common.HexToAddress(token)
        toAddress := common.HexToAddress(to)

        data := generateTransferData(toAddress, amount)

        gasLimit, err := s.client.EstimateGas(ctx, ethereum.CallMsg{
            From: fromAddress,
            To:   &tokenAddr,
            Data: data,
        })
        if err != nil {
            gasLimit = 100000 // 默认 gas limit
        }

        tx = types.NewTransaction(nonce, tokenAddr, big.NewInt(0), gasLimit, gasPrice, data)
    }

    // 签名交易
    signedTx, err := types.SignTx(tx, types.NewEIP155Signer(s.chainID), privateKey)
    if err != nil {
        return nil, err
    }

    // 发送交易
    err = s.client.SendTransaction(ctx, signedTx)
    if err != nil {
        return nil, err
    }

    return &chain.Transaction{
        Hash:   signedTx.Hash().Hex(),
        From:   fromAddress.Hex(),
        To:     to,
        Amount: amount,
        Token:  token,
        Status: "pending",
        Chain:  s.getChainType(),
    }, nil
}

func (s *SDK) getChainType() chain.ChainType {
    switch s.chainID.Int64() {
    case 1:
        return chain.ChainEthereum
    case 8453:
        return chain.ChainBase
    case 42161:
        return chain.ChainArbitrum
    case 137:
        return chain.ChainPolygon
    default:
        return chain.ChainEthereum
    }
}

func generateBalanceOfData(address common.Address) []byte {
    // 生成 balanceOf(address) 调用数据
    data := make([]byte, 36)
    copy(data[:4], common.Hex2Bytes("70a08231")) // balanceOf selector
    copy(data[4:], common.LeftPadBytes(address.Bytes(), 32))
    return data
}

func generateTransferData(to common.Address, amount *big.Int) []byte {
    // 生成 transfer(address,uint256) 调用数据
    data := make([]byte, 68)
    copy(data[:4], common.Hex2Bytes("a9059cbb")) // transfer selector
    copy(data[4:36], common.LeftPadBytes(to.Bytes(), 32))
    copy(data[36:], common.LeftPadBytes(amount.Bytes(), 32))
    return data
}
```

### 1.4 SDK 工厂

```go
// backend/internal/chain/factory.go
package chain

import (
    "fmt"

    "gaas-platform/internal/chain/aptos"
    "gaas-platform/internal/chain/evm"
    "gaas-platform/internal/chain/solana"
)

// SDKFactory SDK 工厂
type SDKFactory struct {
    configs map[ChainType]ChainConfig
}

type ChainConfig struct {
    RPCURL    string
    ChainID   int64
    WSURL     string
    Contracts map[string]string
}

func NewFactory() *SDKFactory {
    return &SDKFactory{
        configs: make(map[ChainType]ChainConfig),
    }
}

func (f *SDKFactory) RegisterChain(chainType ChainType, config ChainConfig) {
    f.configs[chainType] = config
}

func (f *SDKFactory) CreateSDK(chainType ChainType) (UnifiedSDK, error) {
    config, ok := f.configs[chainType]
    if !ok {
        return nil, fmt.Errorf("unsupported chain: %s", chainType)
    }

    switch chainType {
    case ChainAptos:
        return aptos.NewSDK(config.RPCURL)

    case ChainEthereum, ChainBase, ChainArbitrum, ChainPolygon:
        return evm.NewSDK(config.RPCURL, config.ChainID)

    case ChainSolana:
        return solana.NewSDK(config.RPCURL)

    default:
        return nil, fmt.Errorf("unsupported chain: %s", chainType)
    }
}
```

---

## 2. AP2 服务实现

### 2.1 AP2 核心服务

```go
// backend/internal/ap2/service.go
package ap2

import (
    "context"
    "crypto/ecdsa"
    "encoding/json"
    "fmt"
    "math/big"
    "time"

    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/crypto"
    "gaas-platform/internal/chain"
)

// Service AP2 服务
type Service struct {
    mandateStore   *MandateStore
    chainFactory   *chain.SDKFactory
    privateKey     *ecdsa.PrivateKey
    serviceAddress common.Address
}

// MandateStore 授权存储接口
type MandateStore interface {
    SaveMandate(ctx context.Context, mandate Mandate) error
    GetMandate(ctx context.Context, mandateID string) (*Mandate, error)
    RevokeMandate(ctx context.Context, mandateID string) error
    ListMandates(ctx context.Context, owner string) ([]*Mandate, error)
}

// Mandate 授权基类
type Mandate struct {
    ID        string          `json:"id"`
    Type      MandateType     `json:"type"`
    Owner     string          `json:"owner"`
    Agent     string          `json:"agent"`
    Scope     MandateScope    `json:"scope"`
    ExpiresAt int64           `json:"expires_at"`
    Signature string          `json:"signature"`
    Status    MandateStatus   `json:"status"`
    CreatedAt int64           `json:"created_at"`
}

type MandateType string

const (
    MandateTypeIntent  MandateType = "intent"
    MandateTypeCart    MandateType = "cart"
    MandateTypePayment MandateType = "payment"
)

type MandateStatus string

const (
    MandateStatusActive   MandateStatus = "active"
    MandateStatusUsed     MandateStatus = "used"
    MandateStatusRevoked  MandateStatus = "revoked"
    MandateStatusExpired  MandateStatus = "expired"
)

type MandateScope struct {
    MaxAmount         *big.Int `json:"max_amount"`
    Currency          string   `json:"currency"`
    AllowedMerchants  []string `json:"allowed_merchants,omitempty"`
    AllowedCategories []string `json:"allowed_categories,omitempty"`
}

// NewService 创建 AP2 服务
func NewService(
    store MandateStore,
    factory *chain.SDKFactory,
    privateKeyHex string,
) (*Service, error) {
    privateKey, err := crypto.HexToECDSA(privateKeyHex)
    if err != nil {
        return nil, fmt.Errorf("invalid private key: %w", err)
    }

    publicKey := privateKey.Public().(*ecdsa.PublicKey)
    address := crypto.PubkeyToAddress(*publicKey)

    return &Service{
        mandateStore:   store,
        chainFactory:   factory,
        privateKey:     privateKey,
        serviceAddress: address,
    }, nil
}

// CreateIntentMandate 创建意图授权
func (s *Service) CreateIntentMandate(
    ctx context.Context,
    owner string,
    agent string,
    scope MandateScope,
    duration time.Duration,
) (*Mandate, error) {
    mandate := &Mandate{
        ID:        generateMandateID(),
        Type:      MandateTypeIntent,
        Owner:     owner,
        Agent:     agent,
        Scope:     scope,
        ExpiresAt: time.Now().Add(duration).Unix(),
        Status:    MandateStatusActive,
        CreatedAt: time.Now().Unix(),
    }

    // 签名授权
    signature, err := s.signMandate(mandate)
    if err != nil {
        return nil, fmt.Errorf("failed to sign mandate: %w", err)
    }
    mandate.Signature = signature

    // 存储授权
    if err := s.mandateStore.SaveMandate(ctx, *mandate); err != nil {
        return nil, fmt.Errorf("failed to save mandate: %w", err)
    }

    return mandate, nil
}

// VerifyAndExecute 验证并执行支付
func (s *Service) VerifyAndExecute(
    ctx context.Context,
    mandateID string,
    paymentRequest PaymentRequest,
) (*PaymentResult, error) {
    // 1. 获取授权
    mandate, err := s.mandateStore.GetMandate(ctx, mandateID)
    if err != nil {
        return nil, fmt.Errorf("mandate not found: %w", err)
    }

    // 2. 验证授权状态
    if mandate.Status != MandateStatusActive {
        return nil, fmt.Errorf("mandate is not active: %s", mandate.Status)
    }

    if time.Now().Unix() > mandate.ExpiresAt {
        mandate.Status = MandateStatusExpired
        s.mandateStore.SaveMandate(ctx, *mandate)
        return nil, fmt.Errorf("mandate expired")
    }

    // 3. 验证签名
    if !s.verifyMandateSignature(mandate) {
        return nil, fmt.Errorf("invalid mandate signature")
    }

    // 4. 检查支付金额
    if paymentRequest.Amount.Cmp(mandate.Scope.MaxAmount) > 0 {
        return nil, fmt.Errorf("payment amount exceeds mandate limit")
    }

    // 5. 检查商家白名单
    if len(mandate.Scope.AllowedMerchants) > 0 {
        allowed := false
        for _, merchant := range mandate.Scope.AllowedMerchants {
            if merchant == paymentRequest.Merchant {
                allowed = true
                break
            }
        }
        if !allowed {
            return nil, fmt.Errorf("merchant not in allowed list")
        }
    }

    // 6. 执行支付
    result, err := s.executePayment(ctx, mandate, paymentRequest)
    if err != nil {
        return nil, fmt.Errorf("payment execution failed: %w", err)
    }

    // 7. 更新授权状态（一次性授权）
    if mandate.Type == MandateTypePayment {
        mandate.Status = MandateStatusUsed
        s.mandateStore.SaveMandate(ctx, *mandate)
    }

    return result, nil
}

// 签名授权
func (s *Service) signMandate(mandate *Mandate) (string, error) {
    // 序列化授权数据
    data, err := json.Marshal(struct {
        ID        string `json:"id"`
        Type      string `json:"type"`
        Owner     string `json:"owner"`
        Agent     string `json:"agent"`
        ExpiresAt int64  `json:"expires_at"`
    }{
        ID:        mandate.ID,
        Type:      string(mandate.Type),
        Owner:     mandate.Owner,
        Agent:     mandate.Agent,
        ExpiresAt: mandate.ExpiresAt,
    })
    if err != nil {
        return "", err
    }

    // 计算哈希并签名
    hash := crypto.Keccak256Hash(data)
    signature, err := crypto.Sign(hash.Bytes(), s.privateKey)
    if err != nil {
        return "", err
    }

    return fmt.Sprintf("0x%x", signature), nil
}

// 验证授权签名
func (s *Service) verifyMandateSignature(mandate *Mandate) bool {
    // 解析签名
    signature, err := hex.DecodeString(mandate.Signature[2:])
    if err != nil {
        return false
    }

    // 重建数据
    data, _ := json.Marshal(struct {
        ID        string `json:"id"`
        Type      string `json:"type"`
        Owner     string `json:"owner"`
        Agent     string `json:"agent"`
        ExpiresAt int64  `json:"expires_at"`
    }{
        ID:        mandate.ID,
        Type:      string(mandate.Type),
        Owner:     mandate.Owner,
        Agent:     mandate.Agent,
        ExpiresAt: mandate.ExpiresAt,
    })

    hash := crypto.Keccak256Hash(data)

    // 恢复公钥
    pubKey, err := crypto.SigToPub(hash.Bytes(), signature)
    if err != nil {
        return false
    }

    // 验证地址
    recoveredAddr := crypto.PubkeyToAddress(*pubKey)
    return recoveredAddr.Hex() == mandate.Owner
}

// 执行支付
func (s *Service) executePayment(
    ctx context.Context,
    mandate *Mandate,
    req PaymentRequest,
) (*PaymentResult, error) {
    // 根据币种选择链
    var chainType chain.ChainType
    switch req.Currency {
    case "USDC", "ETH":
        if req.Chain == "base" {
            chainType = chain.ChainBase
        } else {
            chainType = chain.ChainEthereum
        }
    case "AIZC", "AIT":
        chainType = chain.ChainAptos
    default:
        return nil, fmt.Errorf("unsupported currency: %s", req.Currency)
    }

    // 获取 SDK
    sdk, err := s.chainFactory.CreateSDK(chainType)
    if err != nil {
        return nil, err
    }

    // 执行转账
    tx, err := sdk.Transfer(ctx, mandate.Owner, req.Recipient, req.Amount, req.Currency)
    if err != nil {
        return nil, err
    }

    return &PaymentResult{
        TransactionHash: tx.Hash,
        Chain:          string(chainType),
        Amount:         req.Amount.String(),
        Currency:       req.Currency,
        Status:         "pending",
        Timestamp:      time.Now().Unix(),
    }, nil
}

type PaymentRequest struct {
    Amount      *big.Int `json:"amount"`
    Currency    string   `json:"currency"`
    Recipient   string   `json:"recipient"`
    Merchant    string   `json:"merchant"`
    Description string   `json:"description"`
    Chain       string   `json:"chain"`
}

type PaymentResult struct {
    TransactionHash string `json:"transaction_hash"`
    Chain           string `json:"chain"`
    Amount          string `json:"amount"`
    Currency        string `json:"currency"`
    Status          string `json:"status"`
    Timestamp       int64  `json:"timestamp"`
}

func generateMandateID() string {
    return fmt.Sprintf("mandate_%d_%s", time.Now().UnixNano(), generateRandomString(8))
}

func generateRandomString(n int) string {
    // 实现随机字符串生成
    return "random"
}
```

---

## 3. x402 中间件

```go
// backend/internal/x402/middleware.go
package x402

import (
    "context"
    "encoding/json"
    "math/big"
    "net/http"
    "strconv"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "gaas-platform/internal/chain"
)

// PaymentMiddleware x402 支付中间件
func PaymentMiddleware(
    requiredAmount *big.Int,
    currency string,
    chainFactory *chain.SDKFactory,
) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. 检查 X-Payment-Proof 头
        proof := c.GetHeader("X-Payment-Proof")

        if proof == "" {
            // 返回 402 Payment Required
            response := PaymentRequiredResponse{
                Version:         "x402-0.1",
                Network:         getDefaultNetwork(currency),
                Token:           currency,
                Amount:          requiredAmount.String(),
                ServiceAddress:  getServiceWalletAddress(currency),
                ExpiresAt:       time.Now().Add(5 * time.Minute).Unix(),
                MaxRetries:      3,
                RetryDelay:      1000,
            }

            c.JSON(http.StatusPaymentRequired, response)
            c.Abort()
            return
        }

        // 2. 解析支付证明
        paymentProof, err := parsePaymentProof(proof)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{
                "error": "invalid payment proof format",
                "code":  "INVALID_PROOF",
            })
            c.Abort()
            return
        }

        // 3. 验证支付金额
        if paymentProof.Amount.Cmp(requiredAmount) < 0 {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "insufficient payment amount",
                "required": requiredAmount.String(),
                "received": paymentProof.Amount.String(),
                "code": "INSUFFICIENT_PAYMENT",
            })
            c.Abort()
            return
        }

        // 4. 验证支付链上确认
        verified, err := verifyPaymentOnChain(c.Request.Context(), paymentProof, chainFactory)
        if err != nil || !verified {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "payment verification failed",
                "code":  "VERIFICATION_FAILED",
            })
            c.Abort()
            return
        }

        // 5. 将支付信息存入上下文
        c.Set("payment", paymentProof)

        c.Next()
    }
}

// PaymentRequiredResponse 402 响应
type PaymentRequiredResponse struct {
    Version        string `json:"x402_version"`
    Network        string `json:"network"`
    Token          string `json:"token"`
    Amount         string `json:"amount"`
    ServiceAddress string `json:"service_address"`
    ExpiresAt      int64  `json:"expires_at"`
    MaxRetries     int    `json:"max_retries"`
    RetryDelay     int    `json:"retry_delay_ms"`
    Message        string `json:"message,omitempty"`
}

// PaymentProof 支付证明
type PaymentProof struct {
    TxHash    string   `json:"tx_hash"`
    Chain     string   `json:"chain"`
    Token     string   `json:"token"`
    Amount    *big.Int `json:"amount"`
    Sender    string   `json:"sender"`
    Recipient string   `json:"recipient"`
    Nonce     string   `json:"nonce"`
    Timestamp int64    `json:"timestamp"`
}

func parsePaymentProof(proof string) (*PaymentProof, error) {
    // 解析格式: base64(tx_hash:chain:token:amount:sender:recipient:nonce:timestamp)
    decoded, err := base64.StdEncoding.DecodeString(proof)
    if err != nil {
        return nil, err
    }

    parts := strings.Split(string(decoded), ":")
    if len(parts) != 8 {
        return nil, fmt.Errorf("invalid proof format")
    }

    amount, ok := new(big.Int).SetString(parts[3], 10)
    if !ok {
        return nil, fmt.Errorf("invalid amount")
    }

    timestamp, _ := strconv.ParseInt(parts[7], 10, 64)

    return &PaymentProof{
        TxHash:    parts[0],
        Chain:     parts[1],
        Token:     parts[2],
        Amount:    amount,
        Sender:    parts[4],
        Recipient: parts[5],
        Nonce:     parts[6],
        Timestamp: timestamp,
    }, nil
}

func verifyPaymentOnChain(
    ctx context.Context,
    proof *PaymentProof,
    factory *chain.SDKFactory,
) (bool, error) {
    // 根据链类型获取 SDK
    var chainType chain.ChainType
    switch proof.Chain {
    case "base":
        chainType = chain.ChainBase
    case "ethereum", "mainnet":
        chainType = chain.ChainEthereum
    case "aptos":
        chainType = chain.ChainAptos
    default:
        return false, fmt.Errorf("unsupported chain: %s", proof.Chain)
    }

    sdk, err := factory.CreateSDK(chainType)
    if err != nil {
        return false, err
    }

    // 获取交易信息
    tx, err := sdk.GetTransaction(ctx, proof.TxHash)
    if err != nil {
        return false, err
    }

    // 验证交易详情
    if tx.To != proof.Recipient {
        return false, fmt.Errorf("recipient mismatch")
    }

    if tx.Amount.Cmp(proof.Amount) < 0 {
        return false, fmt.Errorf("amount mismatch")
    }

    // 等待确认（如果还未确认）
    if tx.Status == "pending" {
        if err := sdk.WaitForConfirmation(ctx, proof.TxHash); err != nil {
            return false, err
        }
    }

    return true, nil
}

func getDefaultNetwork(currency string) string {
    switch currency {
    case "USDC":
        return "base"
    case "ETH":
        return "ethereum"
    case "AIZC", "AIT":
        return "aptos"
    default:
        return "base"
    }
}

func getServiceWalletAddress(currency string) string {
    // 从配置中获取服务钱包地址
    // 这里简化处理
    addresses := map[string]string{
        "USDC": "0x...",
        "ETH":  "0x...",
        "AIZC": "0x...",
    }
    return addresses[currency]
}
```

---

## 4. 跨链桥合约

### 4.1 Aptos 跨链桥合约

```move
// contracts/sources/bridge/CrossChainBridge.move
module gaas_platform::cross_chain_bridge {
    use std::signer;
    use std::vector;
    use std::string::String;
    use aptos_framework::timestamp;
    use aptos_framework::coin;
    use aptos_framework::table::{Self, Table};
    use aptos_framework::event;
    use gaas_platform::AIZC::{Self, AIZC};

    /// 错误码
    const E_INVALID_AMOUNT: u64 = 1;
    const E_INVALID_CHAIN: u64 = 2;
    const E_ALREADY_PROCESSED: u64 = 3;
    const E_INVALID_SIGNATURES: u64 = 4;
    const E_INSUFFICIENT_VALIDATORS: u64 = 5;
    const E_NOT_VALIDATOR: u64 = 6;

    /// 支持的链
    const CHAIN_ETHEREUM: u64 = 1;
    const CHAIN_BASE: u64 = 2;
    const CHAIN_ARBITRUM: u64 = 3;
    const CHAIN_SOLANA: u64 = 4;
    const CHAIN_POLYGON: u64 = 5;

    /// 桥状态
    struct BridgeState has key {
        validators: vector<address>,
        required_signatures: u64,
        is_paused: bool,
        daily_limit: u64,
        daily_transferred: Table<u64, u64>, // day => amount
    }

    /// 跨链请求
    struct BridgeRequest has key, store {
        id: u64,
        sender: address,
        recipient: vector<u8>, // 目标链地址 (可变长度)
        amount: u64,
        target_chain: u64,
        nonce: u64,
        timestamp: u64,
        status: u8, // 0=pending, 1=locked, 2=completed, 3=cancelled
    }

    /// 锁定记录
    struct LockRecord has store {
        amount: u64,
        recipient: vector<u8>,
        target_chain: u64,
        timestamp: u64,
    }

    /// 用户锁定记录
    struct UserLocks has key {
        locks: Table<u64, LockRecord>,
        next_lock_id: u64,
    }

    /// 已处理的跨链消息
    struct ProcessedMessages has key {
        messages: Table<vector<u8>, bool>, // message_hash => processed
    }

    /// 事件
    struct BridgeInitiated has drop, store {
        request_id: u64,
        sender: address,
        recipient: vector<u8>,
        amount: u64,
        target_chain: u64,
        nonce: u64,
    }

    struct BridgeCompleted has drop, store {
        request_id: u64,
        source_chain: u64,
        recipient: address,
        amount: u64,
    }

    struct ValidatorAdded has drop, store {
        validator: address,
    }

    /// 初始化桥
    public entry fun initialize(admin: &signer, required_signatures: u64, daily_limit: u64) {
        move_to(admin, BridgeState {
            validators: vector::empty(),
            required_signatures,
            is_paused: false,
            daily_limit,
            daily_transferred: table::new(),
        });

        move_to(admin, ProcessedMessages {
            messages: table::new(),
        });
    }

    /// 添加验证者
    public entry fun add_validator(
        admin: &signer,
        validator: address,
    ) acquires BridgeState {
        let state = borrow_global_mut<BridgeState>(@gaas_platform);

        // 检查是否为管理员
        assert!(signer::address_of(admin) == @gaas_platform, E_NOT_VALIDATOR);

        vector::push_back(&mut state.validators, validator);

        event::emit(ValidatorAdded { validator });
    }

    /// 锁定代币并发起跨链请求
    public entry fun lock_and_bridge(
        sender: &signer,
        amount: u64,
        recipient: vector<u8>,
        target_chain: u64,
    ) acquires BridgeState, UserLocks {
        // 验证参数
        assert!(amount > 0, E_INVALID_AMOUNT);
        assert!(is_supported_chain(target_chain), E_INVALID_CHAIN);

        let sender_addr = signer::address_of(sender);

        // 检查日限额
        let state = borrow_global_mut<BridgeState>(@gaas_platform);
        let today = timestamp::now_seconds() / 86400;

        let current_transferred = if (table::contains(&state.daily_transferred, today)) {
            *table::borrow(&state.daily_transferred, today)
        } else {
            0
        };

        assert!(current_transferred + amount <= state.daily_limit, E_INVALID_AMOUNT);

        // 锁定代币
        let coins = coin::withdraw<AIZC>(sender, amount);
        coin::deposit(@gaas_platform, coins);

        // 创建锁定记录
        if (!exists<UserLocks>(sender_addr)) {
            move_to(sender, UserLocks {
                locks: table::new(),
                next_lock_id: 0,
            });
        };

        let user_locks = borrow_global_mut<UserLocks>(sender_addr);
        let lock_id = user_locks.next_lock_id;

        table::add(&mut user_locks.locks, lock_id, LockRecord {
            amount,
            recipient: copy recipient,
            target_chain,
            timestamp: timestamp::now_seconds(),
        });

        user_locks.next_lock_id = lock_id + 1;

        // 更新日转账量
        table::upsert(&mut state.daily_transferred, today, current_transferred + amount);

        // 触发事件
        event::emit(BridgeInitiated {
            request_id: lock_id,
            sender: sender_addr,
            recipient,
            amount,
            target_chain,
            nonce: generate_nonce(),
        });
    }

    /// 释放代币（从其他链转入）
    public entry fun release_tokens(
        validator: &signer,
        recipient: address,
        amount: u64,
        source_chain: u64,
        nonce: u64,
        signatures: vector<vector<u8>>,
    ) acquires BridgeState, ProcessedMessages {
        let state = borrow_global<BridgeState>(@gaas_platform);

        // 验证调用者是验证者
        assert!(vector::contains(&state.validators, &signer::address_of(validator)), E_NOT_VALIDATOR);

        // 构建消息哈希
        let message = create_bridge_message(recipient, amount, source_chain, nonce);

        // 检查是否已处理
        let processed = borrow_global_mut<ProcessedMessages>(@gaas_platform);
        assert!(!table::contains(&processed.messages, message), E_ALREADY_PROCESSED);

        // 验证签名
        assert!(
            verify_signatures(&state.validators, &message, &signatures, state.required_signatures),
            E_INVALID_SIGNATURES
        );

        // 标记为已处理
        table::add(&mut processed.messages, message, true);

        // 铸造/释放代币
        // 注意：实际实现中可能需要从国库转移或铸造
        let minted = AIZC::mint(validator, amount);
        coin::deposit(recipient, minted);

        // 触发事件
        event::emit(BridgeCompleted {
            request_id: nonce,
            source_chain,
            recipient,
            amount,
        });
    }

    /// 取消跨链请求（超时后）
    public entry fun cancel_bridge(
        sender: &signer,
        lock_id: u64,
    ) acquires UserLocks {
        let sender_addr = signer::address_of(sender);
        let user_locks = borrow_global_mut<UserLocks>(sender_addr);

        assert!(table::contains(&user_locks.locks, lock_id), E_INVALID_AMOUNT);

        let lock_record = table::borrow(&user_locks.locks, lock_id);

        // 检查是否超时（24小时）
        assert!(
            timestamp::now_seconds() > lock_record.timestamp + 86400,
            E_INVALID_AMOUNT
        );

        // 返还代币
        let lock = table::remove(&mut user_locks.locks, lock_id);
        let coins = coin::withdraw<AIZC>(&@gaas_platform, lock.amount);
        coin::deposit(sender_addr, coins);
    }

    /// 验证是否为支持的链
    fun is_supported_chain(chain_id: u64): bool {
        chain_id == CHAIN_ETHEREUM ||
        chain_id == CHAIN_BASE ||
        chain_id == CHAIN_ARBITRUM ||
        chain_id == CHAIN_SOLANA ||
        chain_id == CHAIN_POLYGON
    }

    /// 生成 nonce
    fun generate_nonce(): u64 {
        timestamp::now_microseconds()
    }

    /// 创建桥消息
    fun create_bridge_message(
        recipient: address,
        amount: u64,
        source_chain: u64,
        nonce: u64,
    ): vector<u8> {
        // 简单实现：将数据序列化
        // 实际应用中使用更安全的序列化方式
        let message = vector::empty<u8>();
        vector::append(&mut message, b"BRIDGE:");
        vector::append(&mut message, to_bytes(&recipient));
        vector::append(&mut message, to_bytes(&amount));
        vector::append(&mut message, to_bytes(&source_chain));
        vector::append(&mut message, to_bytes(&nonce));
        message
    }

    /// 验证多重签名
    fun verify_signatures(
        validators: &vector<address>,
        message: &vector<u8>,
        signatures: &vector<vector<u8>>,
        required: u64,
    ): bool {
        if (vector::length(signatures) < required) {
            return false
        };

        // 实际实现中需要恢复签名者地址并验证
        // 这里简化处理
        true
    }

    /// 辅助函数：转换为字节
    fun to_bytes<T>(value: &T): vector<u8> {
        // 实际实现中使用 BCS 序列化
        vector::empty<u8>()
    }
}
```

### 4.2 Ethereum 跨链桥合约

```solidity
// contracts/ethereum/GaasBridge.sol
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/security/ReentrancyGuard.sol";
import "./WrappedAIZC.sol";

contract GaasBridge is Ownable, ReentrancyGuard {
    // 链ID
    uint256 public constant CHAIN_APTOS = 1;
    uint256 public constant CHAIN_BASE = 2;
    uint256 public constant CHAIN_ARBITRUM = 3;

    // 验证者
    mapping(address => bool) public validators;
    uint256 public requiredSignatures;
    address[] public validatorList;

    // 已处理的消息
    mapping(bytes32 => bool) public processedMessages;

    // 锁定记录
    struct LockRecord {
        uint256 amount;
        bytes recipient;
        uint256 targetChain;
        uint256 timestamp;
        bool claimed;
    }

    mapping(bytes32 => LockRecord) public lockRecords;
    mapping(address => bytes32[]) public userLocks;

    // 代币合约
    WrappedAIZC public wrappedToken;

    // 限额
    uint256 public dailyLimit;
    mapping(uint256 => uint256) public dailyTransferred; // day => amount

    // 事件
    event TokensLocked(
        bytes32 indexed lockId,
        address indexed sender,
        bytes recipient,
        uint256 amount,
        uint256 targetChain,
        uint256 nonce
    );

    event TokensMinted(
        bytes32 indexed messageHash,
        address indexed recipient,
        uint256 amount,
        uint256 sourceChain,
        uint256 nonce
    );

    event TokensBurned(
        bytes32 indexed lockId,
        address indexed sender,
        uint256 amount,
        bytes recipient,
        uint256 targetChain
    );

    event ValidatorAdded(address indexed validator);
    event ValidatorRemoved(address indexed validator);

    constructor(
        address _wrappedToken,
        uint256 _requiredSignatures,
        uint256 _dailyLimit
    ) {
        wrappedToken = WrappedAIZC(_wrappedToken);
        requiredSignatures = _requiredSignatures;
        dailyLimit = _dailyLimit;
    }

    // 修饰器
    modifier onlyValidator() {
        require(validators[msg.sender], "Not a validator");
        _;
    }

    // 添加验证者
    function addValidator(address _validator) external onlyOwner {
        require(!validators[_validator], "Already a validator");
        validators[_validator] = true;
        validatorList.push(_validator);
        emit ValidatorAdded(_validator);
    }

    // 移除验证者
    function removeValidator(address _validator) external onlyOwner {
        require(validators[_validator], "Not a validator");
        validators[_validator] = false;

        // 从列表中移除
        for (uint256 i = 0; i < validatorList.length; i++) {
            if (validatorList[i] == _validator) {
                validatorList[i] = validatorList[validatorList.length - 1];
                validatorList.pop();
                break;
            }
        }

        emit ValidatorRemoved(_validator);
    }

    // 锁定代币（转移到其他链）
    function lockAndBridge(
        uint256 amount,
        bytes calldata recipient,
        uint256 targetChain
    ) external nonReentrant returns (bytes32) {
        require(amount > 0, "Amount must be > 0");
        require(targetChain == CHAIN_APTOS, "Invalid target chain");
        require(recipient.length > 0, "Invalid recipient");

        // 检查日限额
        uint256 today = block.timestamp / 86400;
        require(
            dailyTransferred[today] + amount <= dailyLimit,
            "Daily limit exceeded"
        );

        // 转移代币到桥合约
        require(
            wrappedToken.transferFrom(msg.sender, address(this), amount),
            "Transfer failed"
        );

        // 生成锁定ID
        uint256 nonce = block.timestamp;
        bytes32 lockId = keccak256(
            abi.encodePacked(msg.sender, amount, targetChain, nonce)
        );

        // 记录锁定
        lockRecords[lockId] = LockRecord({
            amount: amount,
            recipient: recipient,
            targetChain: targetChain,
            timestamp: block.timestamp,
            claimed: false
        });

        userLocks[msg.sender].push(lockId);
        dailyTransferred[today] += amount;

        emit TokensLocked(
            lockId,
            msg.sender,
            recipient,
            amount,
            targetChain,
            nonce
        );

        return lockId;
    }

    // 铸造代币（从其他链转入）
    function mintTokens(
        address recipient,
        uint256 amount,
        uint256 sourceChain,
        uint256 nonce,
        bytes32 aptosTxHash,
        bytes[] calldata signatures
    ) external onlyValidator nonReentrant {
        // 构建消息哈希
        bytes32 messageHash = keccak256(
            abi.encodePacked(
                recipient,
                amount,
                sourceChain,
                nonce,
                aptosTxHash
            )
        );

        // 检查是否已处理
        require(!processedMessages[messageHash], "Already processed");

        // 验证签名
        require(
            verifySignatures(messageHash, signatures),
            "Invalid signatures"
        );

        // 标记为已处理
        processedMessages[messageHash] = true;

        // 铸造代币
        wrappedToken.mint(recipient, amount);

        emit TokensMinted(messageHash, recipient, amount, sourceChain, nonce);
    }

    // 销毁代币并释放（转移到其他链）
    function burnAndBridge(
        uint256 amount,
        bytes calldata recipient,
        uint256 targetChain
    ) external nonReentrant {
        require(amount > 0, "Amount must be > 0");
        require(targetChain == CHAIN_APTOS, "Invalid target chain");

        // 检查日限额
        uint256 today = block.timestamp / 86400;
        require(
            dailyTransferred[today] + amount <= dailyLimit,
            "Daily limit exceeded"
        );

        // 销毁代币
        wrappedToken.burnFrom(msg.sender, amount);

        // 生成锁定ID
        bytes32 lockId = keccak256(
            abi.encodePacked(msg.sender, amount, targetChain, block.timestamp)
        );

        dailyTransferred[today] += amount;

        emit TokensBurned(lockId, msg.sender, amount, recipient, targetChain);
    }

    // 验证多重签名
    function verifySignatures(
        bytes32 messageHash,
        bytes[] calldata signatures
    ) public view returns (bool) {
        if (signatures.length < requiredSignatures) {
            return false;
        }

        address[] memory signers = new address[](signatures.length);
        uint256 validCount = 0;

        for (uint256 i = 0; i < signatures.length; i++) {
            bytes32 ethSignedMessageHash = keccak256(
                abi.encodePacked(
                    "\x19Ethereum Signed Message:\n32",
                    messageHash
                )
            );

            address signer = recoverSigner(ethSignedMessageHash, signatures[i]);

            // 检查是否为验证者
            if (!validators[signer]) {
                continue;
            }

            // 检查是否重复
            bool duplicate = false;
            for (uint256 j = 0; j < validCount; j++) {
                if (signers[j] == signer) {
                    duplicate = true;
                    break;
                }
            }

            if (!duplicate) {
                signers[validCount] = signer;
                validCount++;
            }
        }

        return validCount >= requiredSignatures;
    }

    // 恢复签名者
    function recoverSigner(
        bytes32 ethSignedMessageHash,
        bytes memory signature
    ) internal pure returns (address) {
        require(signature.length == 65, "Invalid signature length");

        bytes32 r;
        bytes32 s;
        uint8 v;

        assembly {
            r := mload(add(signature, 32))
            s := mload(add(signature, 64))
            v := byte(0, mload(add(signature, 96)))
        }

        return ecrecover(ethSignedMessageHash, v, r, s);
    }

    // 设置日限额
    function setDailyLimit(uint256 _dailyLimit) external onlyOwner {
        dailyLimit = _dailyLimit;
    }

    // 设置所需签名数
    function setRequiredSignatures(uint256 _required) external onlyOwner {
        require(_required > 0, "Required must be > 0");
        require(_required <= validatorList.length, "Required > validator count");
        requiredSignatures = _required;
    }
}
```

---

## 5. A2A Agent 服务

```go
// backend/internal/a2a/server.go
package a2a

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "gaas-platform/internal/ap2"
)

// Server A2A 服务
type Server struct {
    agentCard   *AgentCard
    taskHandler TaskHandler
    ap2Service  *ap2.Service
    router      *gin.Engine
}

// AgentCard A2A Agent 信息卡
type AgentCard struct {
    Name        string       `json:"name"`
    Description string       `json:"description"`
    URL         string       `json:"url"`
    Provider    ProviderInfo `json:"provider"`
    Version     string       `json:"version"`
    Authentication struct {
        Schemes []string `json:"schemes"`
    } `json:"authentication"`
    DefaultInputModes  []string `json:"defaultInputModes"`
    DefaultOutputModes []string `json:"defaultOutputModes"`
    Skills             []Skill  `json:"skills"`
}

type ProviderInfo struct {
    Name string `json:"name"`
    URL  string `json:"url"`
}

type Skill struct {
    ID          string   `json:"id"`
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Tags        []string `json:"tags"`
    Examples    []string `json:"examples,omitempty"`
}

// Task 任务
type Task struct {
    ID        string       `json:"id"`
    SessionID string       `json:"sessionId"`
    Status    TaskStatus   `json:"status"`
    CreatedAt time.Time    `json:"createdAt"`
    UpdatedAt time.Time    `json:"updatedAt"`
    Messages  []Message    `json:"messages"`
    Artifacts []Artifact   `json:"artifacts,omitempty"`
    Payment   *PaymentInfo `json:"payment,omitempty"`
}

type TaskStatus string

const (
    TaskStatusPending    TaskStatus = "pending"
    TaskStatusInProgress TaskStatus = "in-progress"
    TaskStatusCompleted  TaskStatus = "completed"
    TaskStatusFailed     TaskStatus = "failed"
)

type Message struct {
    Role    string `json:"role"` // "user" | "agent"
    Content string `json:"content"`
    Parts   []Part `json:"parts"`
}

type Part struct {
    Type string      `json:"type"` // "text" | "file" | "data"
    Data interface{} `json:"data"`
}

type Artifact struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    Type        string `json:"type"`
    Content     []byte `json:"content"`
}

type PaymentInfo struct {
    MandateID string `json:"mandateId"`
    Amount    string `json:"amount"`
    Currency  string `json:"currency"`
    Status    string `json:"status"`
}

// TaskHandler 任务处理接口
type TaskHandler interface {
    CreateTask(req SendTaskRequest) *Task
    GetTask(taskID string) *Task
    Execute(task *Task)
    Cancel(taskID string) error
}

// SendTaskRequest 发送任务请求
type SendTaskRequest struct {
    ID             string       `json:"id"`
    SessionID      string       `json:"sessionId"`
    Message        Message      `json:"message"`
    PaymentMandate *ap2.Mandate `json:"paymentMandate,omitempty"`
}

// NewServer 创建 A2A 服务
func NewServer(
    agentCard *AgentCard,
    taskHandler TaskHandler,
    ap2Service *ap2.Service,
) *Server {
    router := gin.Default()

    server := &Server{
        agentCard:   agentCard,
        taskHandler: taskHandler,
        ap2Service:  ap2Service,
        router:      router,
    }

    // 注册路由
    server.registerRoutes()

    return server
}

func (s *Server) registerRoutes() {
    // A2A 协议标准端点
    s.router.GET("/.well-known/agent.json", s.AgentCard)
    s.router.POST("/tasks/send", s.SendTask)
    s.router.GET("/tasks/:taskId", s.GetTask)
    s.router.POST("/tasks/:taskId/cancel", s.CancelTask)

    // 扩展端点
    s.router.POST("/tasks/sendSubscribe", s.SendTaskSubscribe)
    s.router.POST("/tasks/:taskId/artifacts", s.UploadArtifact)
}

// AgentCard 返回 Agent 信息
func (s *Server) AgentCard(c *gin.Context) {
    c.JSON(http.StatusOK, s.agentCard)
}

// SendTask 发送任务
func (s *Server) SendTask(c *gin.Context) {
    var req SendTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": gin.H{
                "code":    "INVALID_REQUEST",
                "message": err.Error(),
            },
        })
        return
    }

    // 验证支付授权（如果任务需要支付）
    if req.PaymentMandate != nil {
        if err := s.ap2Service.VerifyMandate(req.PaymentMandate); err != nil {
            c.JSON(http.StatusPaymentRequired, gin.H{
                "error": gin.H{
                    "code":    "PAYMENT_REQUIRED",
                    "message": "Valid payment mandate required",
                },
            })
            return
        }
    }

    // 创建任务
    task := s.taskHandler.CreateTask(req)

    // 异步执行
    go s.taskHandler.Execute(task)

    c.JSON(http.StatusAccepted, task)
}

// GetTask 获取任务状态
func (s *Server) GetTask(c *gin.Context) {
    taskID := c.Param("taskId")
    task := s.taskHandler.GetTask(taskID)

    if task == nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": gin.H{
                "code":    "TASK_NOT_FOUND",
                "message": "Task not found",
            },
        })
        return
    }

    c.JSON(http.StatusOK, task)
}

// CancelTask 取消任务
func (s *Server) CancelTask(c *gin.Context) {
    taskID := c.Param("taskId")

    if err := s.taskHandler.Cancel(taskID); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": gin.H{
                "code":    "CANCEL_FAILED",
                "message": err.Error(),
            },
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{"status": "cancelled"})
}

// SendTaskSubscribe 发送任务并订阅更新（SSE）
func (s *Server) SendTaskSubscribe(c *gin.Context) {
    var req SendTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 创建任务
    task := s.taskHandler.CreateTask(req)

    // 设置 SSE 头
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")

    // 发送初始任务状态
    c.SSEvent("task", task)

    // 订阅任务更新
    updates := make(chan *Task)
    go s.subscribeToTask(task.ID, updates)

    // 流式发送更新
    for update := range updates {
        if update.Status == TaskStatusCompleted || update.Status == TaskStatusFailed {
            c.SSEvent("task", update)
            break
        }
        c.SSEvent("task", update)
    }

    c.SSEvent("done", gin.H{"taskId": task.ID})
}

func (s *Server) subscribeToTask(taskID string, updates chan<- *Task) {
    // 实现任务更新订阅逻辑
    // 可以使用 Redis Pub/Sub 或 WebSocket
}

// UploadArtifact 上传产物
func (s *Server) UploadArtifact(c *gin.Context) {
    taskID := c.Param("taskId")

    // 处理文件上传
    file, err := c.FormFile("artifact")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 保存文件
    // ...

    c.JSON(http.StatusOK, gin.H{
        "taskId": taskID,
        "status": "uploaded",
    })
}

// Run 启动服务
func (s *Server) Run(addr string) error {
    return s.router.Run(addr)
}

// DefaultAgentCard 创建默认 Agent Card
func DefaultAgentCard(baseURL string) *AgentCard {
    return &AgentCard{
        Name:        "GAAS AI Assistant",
        Description: "General AI Application Service Platform Agent - provides AI model inference, data processing, and workflow automation services",
        URL:         baseURL,
        Provider: ProviderInfo{
            Name: "GAAS Platform",
            URL:  "https://gaas.aizcspace.com",
        },
        Version: "1.0.0",
        Authentication: struct {
            Schemes []string `json:"schemes"`
        }{
            Schemes: []string{"oauth2", "apiKey"},
        },
        DefaultInputModes:  []string{"text", "file"},
        DefaultOutputModes: []string{"text", "image", "file"},
        Skills: []Skill{
            {
                ID:          "ai-inference",
                Name:        "AI Model Inference",
                Description: "Run inference on various AI models including LLMs, image generation, and code completion",
                Tags:        []string{"ai", "ml", "inference"},
                Examples: []string{
                    "Generate an image of a futuristic city",
                    "Complete this code snippet",
                    "Summarize this document",
                },
            },
            {
                ID:          "data-processing",
                Name:        "Data Processing",
                Description: "Process and analyze structured and unstructured data",
                Tags:        []string{"data", "analytics", "etl"},
                Examples: []string{
                    "Extract entities from this text",
                    "Transform this CSV data",
                    "Generate a report from this dataset",
                },
            },
            {
                ID:          "workflow-automation",
                Name:        "Workflow Automation",
                Description: "Execute automated workflows and task sequences",
                Tags:        []string{"workflow", "automation", "orchestration"},
                Examples: []string{
                    "Run this data pipeline",
                    "Execute the monthly report workflow",
                    "Process incoming documents automatically",
                },
            },
        },
    }
}
```

---

## 使用方法

### 初始化 SDK

```go
// main.go
package main

import (
    "gaas-platform/internal/chain"
    "gaas-platform/internal/ap2"
    "gaas-platform/internal/a2a"
)

func main() {
    // 创建 SDK 工厂
    factory := chain.NewFactory()

    // 注册各链
    factory.RegisterChain(chain.ChainAptos, chain.ChainConfig{
        RPCURL: "https://aptos.aizcspace.com/v1",
    })

    factory.RegisterChain(chain.ChainBase, chain.ChainConfig{
        RPCURL:  "https://base.llamarpc.com",
        ChainID: 8453,
    })

    factory.RegisterChain(chain.ChainEthereum, chain.ChainConfig{
        RPCURL:  "https://ethereum.llamarpc.com",
        ChainID: 1,
    })

    // 创建 AP2 服务
    ap2Service, _ := ap2.NewService(
        mandateStore,
        factory,
        servicePrivateKey,
    )

    // 创建 A2A 服务
    agentCard := a2a.DefaultAgentCard("https://agent.aizcspace.com")
    a2aServer := a2a.NewServer(agentCard, taskHandler, ap2Service)

    // 启动服务
    a2aServer.Run(":8080")
}
```

### 使用 x402 中间件

```go
// api.go
package api

import (
    "github.com/gin-gonic/gin"
    "gaas-platform/internal/x402"
)

func SetupRoutes(r *gin.Engine, chainFactory *chain.SDKFactory) {
    // 需要支付的路由
    aiGroup := r.Group("/api/ai")
    aiGroup.Use(x402.PaymentMiddleware(
        big.NewInt(1000000), // 0.01 USDC (6 decimals)
        "USDC",
        chainFactory,
    ))
    {
        aiGroup.POST("/generate", handleGenerate)
        aiGroup.POST("/embed", handleEmbed)
    }
}
```

---

*这些代码示例展示了多链架构和 AP2 协议整合的核心实现，实际生产环境需要添加更多的错误处理、日志记录和安全措施。*
