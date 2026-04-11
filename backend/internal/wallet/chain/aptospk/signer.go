package aptospk

import (
	"fmt"

	"golang.org/x/crypto/ed25519"
)

// Signer 签名器
type Signer struct {
	privateKey ed25519.PrivateKey
	publicKey  []byte
}

// NewSigner 创建签名器
func NewSigner(privateKey []byte) (*Signer, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key size")
	}

	pubKey := make([]byte, ed25519.PublicKeySize)
	copy(pubKey, privateKey[32:])

	return &Signer{
		privateKey: privateKey,
		publicKey:  pubKey,
	}, nil
}

// PublicKey 返回公钥
func (s *Signer) PublicKey() []byte {
	return s.publicKey
}

// Sign 签名
func (s *Signer) Sign(message []byte) ([]byte, error) {
	return ed25519.Sign(s.privateKey, message), nil
}

// Verify 验证签名
func (s *Signer) Verify(message []byte, signature []byte) bool {
	return ed25519.Verify(s.publicKey, message, signature)
}
