package service

import (
	"context"
	"fmt"

	"gaas-platform/backend/internal/vphone/client"
	"gaas-platform/backend/internal/vphone/gateway/repository"
)

// adbControlClient adapts ADB client to ControlClient interface using gateway instance records
type adbControlClient struct {
	adbClient    *client.ADBClient
	instanceRepo repository.InstanceRepository
}

// NewADBControlClient creates a new ADB-based control client
func NewADBControlClient(adbClient *client.ADBClient, instanceRepo repository.InstanceRepository) ControlClient {
	return &adbControlClient{
		adbClient:    adbClient,
		instanceRepo: instanceRepo,
	}
}

func (a *adbControlClient) resolveSerial(ctx context.Context, instanceID string) (string, error) {
	instance, err := a.instanceRepo.GetByID(ctx, instanceID)
	if err != nil {
		return "", err
	}
	if instance == nil {
		return "", fmt.Errorf("instance not found: %s", instanceID)
	}
	if instance.IP == "" || instance.Port == 0 {
		return "", fmt.Errorf("instance %s has no ADB endpoint", instanceID)
	}
	serial := fmt.Sprintf("%s:%d", instance.IP, instance.Port)

	// Ensure ADB connection
	_ = a.adbClient.Connect(instance.IP, instance.Port)

	return serial, nil
}

// Screenshot takes a screenshot
func (a *adbControlClient) Screenshot(ctx context.Context, instanceID string) ([]byte, error) {
	serial, err := a.resolveSerial(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	return a.adbClient.Screenshot(serial)
}

// Click performs a click
func (a *adbControlClient) Click(ctx context.Context, instanceID string, x, y int) error {
	serial, err := a.resolveSerial(ctx, instanceID)
	if err != nil {
		return err
	}
	return a.adbClient.Tap(serial, x, y)
}

// Swipe performs a swipe
func (a *adbControlClient) Swipe(ctx context.Context, instanceID string, x1, y1, x2, y2 int, duration int) error {
	serial, err := a.resolveSerial(ctx, instanceID)
	if err != nil {
		return err
	}
	return a.adbClient.Swipe(serial, x1, y1, x2, y2, duration)
}

// Input inputs text
func (a *adbControlClient) Input(ctx context.Context, instanceID string, text string) error {
	serial, err := a.resolveSerial(ctx, instanceID)
	if err != nil {
		return err
	}
	return a.adbClient.InputText(serial, text)
}

// LaunchApp launches an app
func (a *adbControlClient) LaunchApp(ctx context.Context, instanceID string, packageName string) error {
	serial, err := a.resolveSerial(ctx, instanceID)
	if err != nil {
		return err
	}
	return a.adbClient.LaunchApp(serial, packageName, "")
}

// PressKey presses a key
func (a *adbControlClient) PressKey(ctx context.Context, instanceID string, keyCode int) error {
	serial, err := a.resolveSerial(ctx, instanceID)
	if err != nil {
		return err
	}
	return a.adbClient.PressKey(serial, keyCode)
}
