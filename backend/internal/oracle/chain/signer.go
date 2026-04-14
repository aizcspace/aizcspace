package chain

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Signer 交易签名者
type Signer struct {
	privateKey *ecdsa.PrivateKey
	publicKey  *ecdsa.PublicKey
	address    string
}

// NewSigner 创建签名者
func NewSigner(privateKeyHex string) (*Signer, error) {
	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
	privKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	pubKey := privKey.Public().(*ecdsa.PublicKey)
	address := crypto.PubkeyToAddress(*pubKey).Hex()

	return &Signer{
		privateKey: privKey,
		publicKey:  pubKey,
		address:    address,
	}, nil
}

// Address 返回签名者地址
func (s *Signer) Address() string {
	return s.address
}

// Sign 对数据进行签名
func (s *Signer) Sign(data []byte) ([]byte, error) {
	if s.privateKey == nil {
		return nil, fmt.Errorf("private key not loaded")
	}
	hash := crypto.Keccak256(data)
	return crypto.Sign(hash, s.privateKey)
}

// SignTx 签名交易
func (s *Signer) SignTx(chainID *big.Int, nonce, gasPrice, gasLimit uint64, to string, value *big.Int, data []byte) ([]byte, error) {
	if s.privateKey == nil {
		return nil, fmt.Errorf("private key not loaded")
	}
	if chainID == nil || chainID.Sign() <= 0 {
		return nil, fmt.Errorf("invalid chain id")
	}

	tx := types.NewTransaction(nonce, common.HexToAddress(to), value, gasLimit, big.NewInt(int64(gasPrice)), data)
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("sign transaction failed: %w", err)
	}

	return signedTx.MarshalBinary()
}
