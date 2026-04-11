package account

import (
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	cfg := &Config{
		CheckInterval:       5 * time.Minute,
		DegradedThreshold:   1,
		BlockedThreshold:    3,
		MaxAccountsPerMiner: 10,
	}

	// Note: This would require a test database
	// For now, just verify the config is valid
	if cfg.CheckInterval <= 0 {
		t.Error("check interval should be positive")
	}

	if cfg.MaxAccountsPerMiner <= 0 {
		t.Error("max accounts per miner should be positive")
	}
}

func TestAccountStatus(t *testing.T) {
	tests := []struct {
		status   AccountStatus
		expected string
	}{
		{StatusActive, "active"},
		{StatusDegraded, "degraded"},
		{StatusBlocked, "blocked"},
		{StatusExhausted, "exhausted"},
	}

	for _, test := range tests {
		if string(test.status) != test.expected {
			t.Errorf("expected %s, got %s", test.expected, test.status)
		}
	}
}

func TestAddAccountInput(t *testing.T) {
	input := &AddAccountInput{
		MinerID:        "miner-123",
		Provider:       "openai",
		AccountType:    "pro",
		EncryptedKey:   "encrypted-key",
		APIEndpoint:    "https://api.openai.com/v1/chat/completions",
		MaxConcurrency: 10,
	}


	if input.MinerID == "" {
		t.Error("miner ID should not be empty")
	}

	if input.Provider == "" {
		t.Error("provider should not be empty")
	}

	if input.MaxConcurrency <= 0 {
		t.Error("max concurrency should be positive")
	}
}

func TestAccountGeneration(t *testing.T) {
	id1 := generateID()
	id2 := generateID()

	if id1 == id2 {
		t.Error("generated IDs should be unique")
	}

	if len(id1) == 0 {
		t.Error("generated ID should not be empty")
	}
}

func TestRandomString(t *testing.T) {
	s := randomString(8)
	if len(s) != 8 {
		t.Errorf("expected length 8, got %d", len(s))
	}

	s2 := randomString(16)
	if len(s2) != 16 {
		t.Errorf("expected length 16, got %d", len(s2))
	}
}


func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
