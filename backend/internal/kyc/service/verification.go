package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

// VerificationService 验证服务
type VerificationService struct {
	encryptionKey []byte
}

// NewVerificationService 创建验证服务
func NewVerificationService(encryptionKey string) (*VerificationService, error) {
	key := []byte(encryptionKey)
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("encryption key must be 16, 24, or 32 bytes")
	}
	return &VerificationService{encryptionKey: key}, nil
}

// EncryptIDCard 加密身份证号
func (s *VerificationService) EncryptIDCard(plaintext string) (string, error) {
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptIDCard 解密身份证号
func (s *VerificationService) DecryptIDCard(encrypted string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// ValidateIDCardNumber 验证身份证号格式
func (s *VerificationService) ValidateIDCardNumber(idCard string) bool {
	// 中国身份证18位验证
	if len(idCard) != 18 {
		return false
	}

	// 基本格式验证
	for i := 0; i < 17; i++ {
		if idCard[i] < '0' || idCard[i] > '9' {
			return false
		}
	}

	// 校验位验证
	weights := []int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	checkCodes := []byte("10X98765432")

	sum := 0
	for i := 0; i < 17; i++ {
		sum += int(idCard[i]-'0') * weights[i]
	}

	return idCard[17] == checkCodes[sum%11]
}

// ValidatePhone 验证手机号
func (s *VerificationService) ValidatePhone(phone string) bool {
	if len(phone) < 11 || len(phone) > 15 {
		return false
	}

	for _, c := range phone {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

// ValidateEmail 验证邮箱
func (s *VerificationService) ValidateEmail(email string) bool {
	atIndex := -1
	dotIndex := -1

	for i, c := range email {
		if c == '@' {
			if atIndex != -1 {
				return false // 多个@
			}
			atIndex = i
		}
		if c == '.' && atIndex != -1 {
			dotIndex = i
		}
	}

	if atIndex < 1 || dotIndex < atIndex+2 || dotIndex >= len(email)-1 {
		return false
	}

	return true
}
