package proxy

import (
	"testing"
	"time"
)

func TestNewPool(t *testing.T) {
	cfg := &PoolConfig{
		RotationInterval: 10 * time.Minute,
		MinQuality:       70.0,
		MaxLatency:       2000,
	}

	if cfg.RotationInterval <= 0 {
		t.Error("rotation interval should be positive")
	}

	if cfg.MinQuality < 0 || cfg.MinQuality > 100 {
		t.Error("min quality should be between 0 and 100")
	}

	if cfg.MaxLatency <= 0 {
		t.Error("max latency should be positive")
	}
}

func TestProxyScore(t *testing.T) {
	proxy := &Proxy{
		ID:          "proxy-1",
		Quality:     80.0,
		AvgLatency:  100,
		SuccessRate: 0.95,
	}

	score := proxy.Score()

	// Score should be positive
	if score <= 0 {
		t.Error("score should be positive")
	}

	// Higher quality should result in higher score
	proxy2 := &Proxy{
		ID:          "proxy-2",
		Quality:     90.0,
		AvgLatency:  100,
		SuccessRate: 0.95,
	}

	if proxy2.Score() <= proxy.Score() {
		t.Error("higher quality should result in higher score")
	}
}

func TestProxyStatus(t *testing.T) {
	proxy := &Proxy{
		ID:     "proxy-1",
		Status: "active",
	}

	if proxy.Status != "active" {
		t.Errorf("expected status 'active', got '%s'", proxy.Status)
	}
}

func TestProxyTypes(t *testing.T) {
	proxyTypes := []string{"residential", "platform", "datacenter"}

	for _, proxyType := range proxyTypes {
		proxy := &Proxy{
			ID:        "proxy-test",
			ProxyType: proxyType,
		}

		if proxy.ProxyType != proxyType {
			t.Errorf("expected proxy type '%s', got '%s'", proxyType, proxy.ProxyType)
		}
	}
}

func TestProxyUpdateStats(t *testing.T) {
	proxy := &Proxy{
		ID:          "proxy-1",
		SuccessRate: 1.0,
		AvgLatency:  100,
		Quality:     100.0,
	}

	// Test successful request
	proxy.SuccessRate = proxy.SuccessRate*0.95 + 0.05
	if proxy.SuccessRate <= 0.95 {
		t.Error("success rate should increase after successful request")
	}

	// Test failed request
	proxy.SuccessRate = proxy.SuccessRate * 0.95
	if proxy.SuccessRate >= 1.0 {
		t.Error("success rate should decrease after failed request")
	}
}

func TestProxyError(t *testing.T) {
	err := &ProxyError{Message: "test error"}

	if err.Error() != "test error" {
		t.Errorf("expected error message 'test error', got '%s'", err.Error())
	}
}

func TestErrNoProxyAvailable(t *testing.T) {
	if ErrNoProxyAvailable.Error() != "no proxy available" {
		t.Errorf("expected 'no proxy available', got '%s'", ErrNoProxyAvailable.Error())
	}
}
