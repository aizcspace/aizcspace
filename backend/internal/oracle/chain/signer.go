package chain

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"
)

// Signer 交易签名者
type Signer struct {
	privateKey *ecdsa.PrivateKey
	publicKey  *ecdsa.PublicKey
	address    string
}

// NewSigner 创建签名者
func NewSigner(privateKeyHex string) (*Signer, error) {
	// TODO: 实现完整的签名者逻辑
	// 目前占位实现
	return &Signer{
		address: "0x0000000000000000000000000000000000000000",
	}, nil
}

// Address 返回签名者地址
func (s *Signer) Address() string {
	return s.address
}

// Sign 对数据进行签名
func (s *Signer) Sign(data []byte) ([]byte, error) {
	// TODO: 实现签名逻辑
	return nil, fmt.Errorf("not implemented")
}

// SignTx 签名交易（占位）
func (s *Signer) SignTx(chainID *big.Int, nonce, gasPrice, gasLimit uint64, to string, value *big.Int, data []byte) ([]byte, error) {
	return nil, fmt.Errorf("not implemented")
}
