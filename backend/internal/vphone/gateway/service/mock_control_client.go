package service

import (
	"context"
	"errors"
)

// MockControlClient is a stub control client that returns safe errors instead of panicking
type MockControlClient struct{}

// NewMockControlClient creates a new mock control client
func NewMockControlClient() *MockControlClient {
	return &MockControlClient{}
}

// Screenshot returns a not-configured error
func (m *MockControlClient) Screenshot(ctx context.Context, instanceID string) ([]byte, error) {
	return nil, errors.New("control client not configured")
}

// Click returns a not-configured error
func (m *MockControlClient) Click(ctx context.Context, instanceID string, x, y int) error {
	return errors.New("control client not configured")
}

// Swipe returns a not-configured error
func (m *MockControlClient) Swipe(ctx context.Context, instanceID string, x1, y1, x2, y2 int, duration int) error {
	return errors.New("control client not configured")
}

// Input returns a not-configured error
func (m *MockControlClient) Input(ctx context.Context, instanceID string, text string) error {
	return errors.New("control client not configured")
}

// LaunchApp returns a not-configured error
func (m *MockControlClient) LaunchApp(ctx context.Context, instanceID string, packageName string) error {
	return errors.New("control client not configured")
}

// PressKey returns a not-configured error
func (m *MockControlClient) PressKey(ctx context.Context, instanceID string, keyCode int) error {
	return errors.New("control client not configured")
}
