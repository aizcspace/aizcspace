package chain

import (
	"gaas-platform/backend/internal/wallet/chain/aptospk"
)

// Signer 统一签名器接口
type Signer interface {
	Sign(message []byte) ([]byte, error)
	PublicKey() []byte
}

// AptosSigner Aptos签名器
type AptosSigner struct {
	signer *aptospk.Signer
}

// NewAptosSigner 创建Aptos签名器
func NewAptosSigner(privateKey []byte) (*AptosSigner, error) {
	s, err := aptospk.NewSigner(privateKey)
	if err != nil {
		return nil, err
	}
	return &AptosSigner{signer: s}, nil
}

// Sign 签名
func (s *AptosSigner) Sign(message []byte) ([]byte, error) {
	return s.signer.Sign(message)
}

// PublicKey 公钥
func (s *AptosSigner) PublicKey() []byte {
	return s.signer.PublicKey()
}
