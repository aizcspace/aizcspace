package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/ed25519"
	"golang.org/x/crypto/sha3"
)

// GenerateKeyPair 生成Ed25519密钥对
func GenerateKeyPair() ([]byte, []byte, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	// publicKey is the address, privateKey is what we store encrypted
	return publicKey, privateKey, nil
}

// GenerateAddress 生成 Aptos 格式钱包地址
// 规则：SHA3-256(公钥字节 + 0x00)，结果为32字节，前缀 0x
// 参考 Aptos 官方 Single Key Authentication Scheme
func GenerateAddress(publicKey []byte) string {
	h := sha3.New256()
	h.Write(publicKey)
	h.Write([]byte{0x00}) // single key scheme tag
	hash := h.Sum(nil)
	return "0x" + hex.EncodeToString(hash)
}

// ValidateAddress 验证 Aptos 地址格式
// Aptos 地址固定 66 字符：0x 前缀 + 64 位十六进制
func ValidateAddress(address string) bool {
	if len(address) != 66 {
		return false
	}
	if address[:2] != "0x" {
		return false
	}
	for _, c := range address[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
