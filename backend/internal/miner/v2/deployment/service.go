// Package deployment provides service management for deployed models
package deployment

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
)

// ServiceManager manages services for deployed models
type ServiceManager struct {
	db        *gorm.DB
	k8sClient K8SClient

	mu       sync.RWMutex
	services map[string]*ServiceInfo // deploymentID -> ServiceInfo
}

// ServiceInfo represents service information
type ServiceInfo struct {
	ID            string    `json:"id"`
	DeploymentID  string    `json:"deployment_id"`
	Name          string    `json:"name"`
	Namespace     string    `json:"namespace"`
	Type          string    `json:"type"` // ClusterIP, NodePort, LoadBalancer
	ClusterIP     string    `json:"cluster_ip"`
	ExternalIP    string    `json:"external_ip,omitempty"`
	Ports         []PortInfo `json:"ports"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// PortInfo represents port information
type PortInfo struct {
	Name       string `json:"name"`
	Port       int32  `json:"port"`
	TargetPort int32  `json:"target_port"`
	Protocol   string `json:"protocol"`
	NodePort   int32  `json:"node_port,omitempty"`
}

// NewServiceManager creates a new service manager
func NewServiceManager(db *gorm.DB, k8sClient K8SClient) *ServiceManager {
	return &ServiceManager{
		db:        db,
		k8sClient: k8sClient,
		services:  make(map[string]*ServiceInfo),
	}
}

// CreateServiceRequest represents a request to create a service
type CreateServiceRequest struct {
	DeploymentID string     `json:"deployment_id" binding:"required"`
	Name         string     `json:"name" binding:"required"`
	Type         string     `json:"type"` // ClusterIP, NodePort, LoadBalancer
	Ports        []PortInfo `json:"ports" binding:"required"`
}

// CreateService creates a new service for a deployment
func (s *ServiceManager) CreateService(ctx context.Context, req *CreateServiceRequest) (*ServiceInfo, error) {
	// Check if deployment exists
	var deployment ModelDeployment
	if err := s.db.Where("id = ?", req.DeploymentID).First(&deployment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("deployment not found")
		}
		return nil, err
	}

	// Set defaults
	serviceType := req.Type
	if serviceType == "" {
		serviceType = "ClusterIP"
	}

	service := &ServiceInfo{
		ID:           generateServiceID(),
		DeploymentID: req.DeploymentID,
		Name:         req.Name,
		Namespace:    "default",
		Type:         serviceType,
		Ports:        req.Ports,
		Status:       "pending",
		CreatedAt:    time.Now(),
	}

	// Add to in-memory map
	s.mu.Lock()
	s.services[req.DeploymentID] = service
	s.mu.Unlock()

	// In a real implementation, this would create a K8S service
	// For now, simulate success
	service.Status = "active"
	service.ClusterIP = fmt.Sprintf("10.0.%d.%d", time.Now().Unix()%256, time.Now().Unix()%256)

	return service, nil
}

// GetService returns service information for a deployment
func (s *ServiceManager) GetService(deploymentID string) (*ServiceInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	service, ok := s.services[deploymentID]
	if !ok {
		return nil, errors.New("service not found")
	}

	return service, nil
}

// UpdateService updates a service
func (s *ServiceManager) UpdateService(deploymentID string, updates map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	service, ok := s.services[deploymentID]
	if !ok {
		return errors.New("service not found")
	}

	if ports, ok := updates["ports"].([]PortInfo); ok {
		service.Ports = ports
	}
	if svcType, ok := updates["type"].(string); ok {
		service.Type = svcType
	}

	return nil
}

// DeleteService deletes a service
func (s *ServiceManager) DeleteService(deploymentID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.services[deploymentID]; !ok {
		return errors.New("service not found")
	}

	delete(s.services, deploymentID)
	return nil
}

// ListServices returns all services
func (s *ServiceManager) ListServices() []*ServiceInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	services := make([]*ServiceInfo, 0, len(s.services))
	for _, svc := range s.services {
		services = append(services, svc)
	}

	return services
}

// EndpointInfo represents endpoint information
type EndpointInfo struct {
	DeploymentID string   `json:"deployment_id"`
	InternalURL  string   `json:"internal_url"`
	ExternalURL  string   `json:"external_url,omitempty"`
	HealthURL    string   `json:"health_url"`
	Ports        []int32  `json:"ports"`
}

// GetEndpoint returns the endpoint information for a deployment
func (s *ServiceManager) GetEndpoint(deploymentID string) (*EndpointInfo, error) {
	// Get deployment
	var deployment ModelDeployment
	if err := s.db.Where("id = ?", deploymentID).First(&deployment).Error; err != nil {
		return nil, err
	}

	// Get service
	service, err := s.GetService(deploymentID)
	if err != nil {
		// Create default endpoint from deployment
		return &EndpointInfo{
			DeploymentID: deploymentID,
			InternalURL:  deployment.Endpoint,
			HealthURL:    fmt.Sprintf("%s%s", deployment.Endpoint, deployment.HealthCheck.Path),
			Ports:        []int32{deployment.Port},
		}, nil
	}

	// Build endpoint from service
	internalURL := fmt.Sprintf("http://%s.%s.svc.cluster.local", service.Name, service.Namespace)
	if service.ClusterIP != "" {
		internalURL = fmt.Sprintf("http://%s", service.ClusterIP)
	}

	ports := make([]int32, len(service.Ports))
	for i, p := range service.Ports {
		ports[i] = p.Port
	}

	return &EndpointInfo{
		DeploymentID: deploymentID,
		InternalURL:  internalURL,
		ExternalURL:  service.ExternalIP,
		HealthURL:    fmt.Sprintf("%s/health", internalURL),
		Ports:        ports,
	}, nil
}

// ServiceDiscovery provides service discovery functionality
type ServiceDiscovery struct {
	db *gorm.DB
}

// NewServiceDiscovery creates a new service discovery
func NewServiceDiscovery(db *gorm.DB) *ServiceDiscovery {
	return &ServiceDiscovery{db: db}
}

// DiscoverRequest represents a service discovery request
type DiscoverRequest struct {
	ModelName string `json:"model_name"`
	ModelType string `json:"model_type"`
	Region    string `json:"region"`
	MinReputation float64 `json:"min_reputation"`
}

// DiscoveredService represents a discovered service
type DiscoveredService struct {
	DeploymentID    string  `json:"deployment_id"`
	MinerID         string  `json:"miner_id"`
	ModelName       string  `json:"model_name"`
	ModelType       string  `json:"model_type"`
	Endpoint        string  `json:"endpoint"`
	Region          string  `json:"region"`
	ReputationScore float64 `json:"reputation_score"`
	SuccessRate     float64 `json:"success_rate"`
	AvgLatency      float64 `json:"avg_latency"`
}

// DiscoverServices discovers available services based on criteria
func (sd *ServiceDiscovery) DiscoverServices(req *DiscoverRequest) ([]DiscoveredService, error) {
	var deployments []ModelDeployment

	query := sd.db.Where("status = ?", string(ModelStatusRunning))

	if req.ModelName != "" {
		query = query.Where("model_name = ?", req.ModelName)
	}
	if req.ModelType != "" {
		query = query.Where("model_type = ?", req.ModelType)
	}

	if err := query.Find(&deployments).Error; err != nil {
		return nil, err
	}

	services := make([]DiscoveredService, 0, len(deployments))
	for _, dep := range deployments {
		service := DiscoveredService{
			DeploymentID: dep.ID,
			MinerID:      dep.MinerID,
			ModelName:    dep.ModelName,
			ModelType:    dep.ModelType,
			Endpoint:     dep.Endpoint,
			AvgLatency:   dep.AvgLatency,
		}
		services = append(services, service)
	}

	return services, nil
}

// RegisterService registers a service in the discovery
func (sd *ServiceDiscovery) RegisterService(deploymentID string, metadata map[string]string) error {
	// In a real implementation, this would register with a service registry
	// like Consul, etcd, or a custom registry
	return nil
}

// DeregisterService deregisters a service
func (sd *ServiceDiscovery) DeregisterService(deploymentID string) error {
	return nil
}

// generateServiceID generates a unique service ID
func generateServiceID() string {
	return fmt.Sprintf("svc-%d-%s", time.Now().Unix(), randomHex(8))
}


