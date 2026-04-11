package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"

	"golang.org/x/crypto/scrypt"
)

var (
	ErrDecryptFailed = errors.New("decryption failed")
	ErrInvalidKey    = errors.New("invalid key")
)

// Vault 私钥加密金库
type Vault struct {
	masterKey []byte
}

// NewVault 创建金库
func NewVault(masterKey []byte) *Vault {
	if masterKey == nil {
		// 默认主密钥（生产环境应使用环境变量或KMS）
		masterKey = []byte("gaas-platform-master-key-32bytes!")
	}
	return &Vault{masterKey: masterKey}
}

// Encrypt 私钥加密
func (v *Vault) Encrypt(privateKey []byte) ([]byte, error) {
	// 生成随机nonce
	nonce := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// 创建GCM cipher
	block, err := aes.NewCipher(v.masterKey[:32])
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// AES-256-GCM加密
	ciphertext := gcm.Seal(nonce, nonce, privateKey, nil)

	return ciphertext, nil
}

// Decrypt 私钥解密
func (v *Vault) Decrypt(encrypted []byte) ([]byte, error) {
	if len(encrypted) < aes.BlockSize {
		return nil, ErrDecryptFailed
	}

	// 分离nonce和密文
	nonce := encrypted[:aes.BlockSize]
	ciphertext := encrypted[aes.BlockSize:]

	// 创建GCM cipher
	block, err := aes.NewCipher(v.masterKey[:32])
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// 解密
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecryptFailed
	}

	return plaintext, nil
}

// EncryptWithPassword 使用密码加密（用于导出）
func (v *Vault) EncryptWithPassword(data []byte, password string) ([]byte, error) {
	// derive key from password using scrypt
	key, err := scrypt.Key([]byte(password), []byte("gaas-salt"), 1<<18, 8, 1, 32)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return gcm.Seal(nonce, nonce, data, nil), nil
}

// DecryptWithPassword 使用密码解密
func (v *Vault) DecryptWithPassword(encrypted []byte, password string) ([]byte, error) {
	key, err := scrypt.Key([]byte(password), []byte("gaas-salt"), 1<<18, 8, 1, 32)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(encrypted) < nonceSize {
		return nil, ErrDecryptFailed
	}

	nonce, ciphertext := encrypted[:nonceSize], encrypted[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}
