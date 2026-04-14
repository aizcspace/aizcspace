// Package deployment provides Harvester client for VM management
package deployment

import (
	"context"
	"fmt"
)

// DefaultHarvesterClient implements HarvesterClient interface
type DefaultHarvesterClient struct {
	apiURL    string
	apiKey    string
	namespace string
}

// NewHarvesterClient creates a new Harvester client
func NewHarvesterClient(apiURL, apiKey, namespace string) *DefaultHarvesterClient {
	if apiURL == "" {
		apiURL = "http://mock-harvester"
	}
	if apiKey == "" {
		apiKey = "mock-key"
	}
	return &DefaultHarvesterClient{
		apiURL:    apiURL,
		apiKey:    apiKey,
		namespace: namespace,
	}
}

// CreateVM creates a new VM in Harvester
func (c *DefaultHarvesterClient) CreateVM(ctx context.Context, vm *VirtualMachine) error {
	return fmt.Errorf("not implemented: Harvester VM creation requires Harvester API integration")
}

// DeleteVM deletes a VM from Harvester
func (c *DefaultHarvesterClient) DeleteVM(ctx context.Context, vmID string) error {
	return fmt.Errorf("not implemented: Harvester VM deletion requires Harvester API integration")
}

// StartVM starts a stopped VM
func (c *DefaultHarvesterClient) StartVM(ctx context.Context, vmID string) error {
	return fmt.Errorf("not implemented: Harvester VM start requires Harvester API integration")
}

// StopVM stops a running VM
func (c *DefaultHarvesterClient) StopVM(ctx context.Context, vmID string) error {
	return fmt.Errorf("not implemented: Harvester VM stop requires Harvester API integration")
}

// GetVMStatus gets the status of a VM
func (c *DefaultHarvesterClient) GetVMStatus(ctx context.Context, vmID string) (string, error) {
	return "", fmt.Errorf("not implemented: Harvester VM status requires Harvester API integration")
}

// Ensure DefaultHarvesterClient implements HarvesterClient interface
var _ HarvesterClient = (*DefaultHarvesterClient)(nil)
