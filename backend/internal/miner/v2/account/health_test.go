package account

import (
	"testing"
	"time"
)

func TestHealthCheckConstants(t *testing.T) {
	if HealthCheckTimeout <= 0 {
		t.Error("health check timeout should be positive")
	}

	if HealthCheckInterval <= 0 {
		t.Error("health check interval should be positive")
	}

	if HealthCheckMaxFailures <= 0 {
		t.Error("max failures should be positive")
	}
}

func TestHealthResult(t *testing.T) {
	result := &HealthResult{
		Success:    true,
		StatusCode: 200,
		Latency:    100 * time.Millisecond,
		Message:    "ok",
	}

	if !result.Success {
		t.Error("expected success to be true")
	}

	if result.StatusCode != 200 {
		t.Errorf("expected status code 200, got %d", result.StatusCode)
	}

	if result.Latency <= 0 {
		t.Error("latency should be positive")
	}
}

func TestAlertCreation(t *testing.T) {
	alert := &Alert{
		ID:          "alert-123",
		AccountID:   "account-456",
		MinerID:     "miner-789",
		Type:        "degraded",
		Message:     "Account health check failed",
		FailedTests: 1,
		CreatedAt:   time.Now(),
	}

	if alert.ID == "" {
		t.Error("alert ID should not be empty")
	}

	if alert.Type == "" {
		t.Error("alert type should not be empty")
	}
}

func TestAlertTypes(t *testing.T) {
	validTypes := []string{"degraded", "blocked", "recovered"}

	for _, alertType := range validTypes {
		alert := &Alert{
			ID:        "alert-test",
			Type:      alertType,
			CreatedAt: time.Now(),
		}

		if alert.Type != alertType {
			t.Errorf("expected type %s, got %s", alertType, alert.Type)
		}
	}
}

func TestTokenEncryption(t *testing.T) {
	// Create a 32-byte key for AES-256
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}

	encryption := NewTokenEncryption(key)

	plaintext := "test-api-key-12345"
	ciphertext, err := encryption.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	if len(ciphertext) == 0 {
		t.Error("ciphertext should not be empty")
	}

	decrypted, err := encryption.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("decryption failed: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("expected %s, got %s", plaintext, decrypted)
	}
}

func TestTokenEncryptionInvalidKey(t *testing.T) {
	// Test with invalid key length - implementation uses SHA256 to hash any key to 32 bytes
	// So it won't panic, but should work with any key length
	key := make([]byte, 16) // 16 bytes, but will be hashed to 32
	encryption := NewTokenEncryption(key)

	if encryption == nil {
		t.Error("expected encryption to be created")
	}

	// Verify it can encrypt/decrypt
	plaintext := "test"
	ciphertext, err := encryption.Encrypt(plaintext)
	if err != nil {
		t.Errorf("encryption failed: %v", err)
	}

	decrypted, err := encryption.Decrypt(ciphertext)
	if err != nil {
		t.Errorf("decryption failed: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("expected %s, got %s", plaintext, decrypted)
	}
}

func TestGenerateAlertID(t *testing.T) {
	id1 := generateAlertID()
	id2 := generateAlertID()

	if id1 == id2 {
		t.Error("generated alert IDs should be unique")
	}

	if len(id1) == 0 {
		t.Error("generated alert ID should not be empty")
	}
}
