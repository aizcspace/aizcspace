// Package service provides business logic for the harvester module
package service

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"gaas-platform/backend/internal/harvester/client"
	"gaas-platform/backend/internal/harvester/repository"
	"gaas-platform/backend/internal/harvester/types"
)

// NetworkService provides network management
type NetworkService struct {
	repo      repository.NetworkRepository
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewNetworkService creates a new network service
func NewNetworkService(repo repository.NetworkRepository, k8sClient *client.K8sClient, logger *slog.Logger) *NetworkService {
	if logger == nil {
		logger = slog.Default()
	}
	return &NetworkService{
		repo:      repo,
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// CreateNetworkRequest represents a request to create a network
type CreateNetworkRequest struct {
	UserID      string   `json:"user_id" binding:"required"`
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Type        string   `json:"type"` // vlan, bridge, nat
	CIDR        string   `json:"cidr" binding:"required"` // e.g., 10.0.0.0/24
	Gateway     string   `json:"gateway"` // e.g., 10.0.0.1
	DNSServers  []string `json:"dns_servers"`
	DHCPEnabled bool     `json:"dhcp_enabled"`
	DHCPStart   string   `json:"dhcp_start"`
	DHCPEnd     string   `json:"dhcp_end"`
	VLANID      int      `json:"vlan_id,omitempty"`
}

// CreateNetwork creates a new virtual network
func (s *NetworkService) CreateNetwork(ctx context.Context, req *CreateNetworkRequest) (*types.Network, error) {
	s.logger.Info("creating network", "name", req.Name, "cidr", req.CIDR, "user", req.UserID)

	// Validate CIDR
	if _, _, err := net.ParseCIDR(req.CIDR); err != nil {
		return nil, fmt.Errorf("invalid CIDR: %w", err)
	}

	// Set default gateway if not provided
	gateway := req.Gateway
	if gateway == "" {
		gateway = s.calculateGateway(req.CIDR)
	}

	// Set default DNS servers
	dnsServers := req.DNSServers
	if len(dnsServers) == 0 {
		dnsServers = []string{"8.8.8.8", "8.8.4.4"}
	}

	// Determine network type
	networkType := types.NetworkType(req.Type)
	if networkType == "" {
		networkType = types.NetworkTypeBridge
	}

	// Set default DHCP range
	dhcpStart := req.DHCPStart
	dhcpEnd := req.DHCPEnd
	if req.DHCPEnabled && (dhcpStart == "" || dhcpEnd == "") {
		dhcpStart, dhcpEnd = s.calculateDHCPRange(req.CIDR)
	}

	// Create network record
	network := &types.Network{
		ID:          generateNetworkID(),
		UserID:      req.UserID,
		Name:        req.Name,
		Description: req.Description,
		Type:        networkType,
		VLANID:      req.VLANID,
		CIDR:        req.CIDR,
		Gateway:     gateway,
		DNSServers:  dnsServers,
		DHCPEnabled: req.DHCPEnabled,
		DHCPStart:   dhcpStart,
		DHCPEnd:     dhcpEnd,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Save to database
	if err := s.repo.Create(ctx, network); err != nil {
		return nil, fmt.Errorf("failed to create network record: %w", err)
	}

	// Create network in K8s asynchronously
	go s.createNetworkInK8s(network)

	s.logger.Info("network created", "id", network.ID, "name", network.Name)
	return network, nil
}

// createNetworkInK8s creates the network in Kubernetes
func (s *NetworkService) createNetworkInK8s(network *types.Network) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Create network in K8s
	if err := s.k8sClient.CreateNetwork(ctx, network); err != nil {
		s.logger.Error("failed to create network in K8s", "id", network.ID, "error", err)
		return
	}

	s.logger.Info("network created in K8s", "id", network.ID)
}

// DeleteNetwork deletes a network
func (s *NetworkService) DeleteNetwork(ctx context.Context, networkID string) error {
	s.logger.Info("deleting network", "id", networkID)

	network, err := s.repo.GetByID(ctx, networkID)
	if err != nil {
		return fmt.Errorf("failed to get network: %w", err)
	}
	if network == nil {
		return fmt.Errorf("network not found")
	}

	// Delete from K8s
	if err := s.k8sClient.DeleteNetwork(ctx, networkID); err != nil {
		return fmt.Errorf("failed to delete network: %w", err)
	}

	// Delete from database
	if err := s.repo.Delete(ctx, networkID); err != nil {
		return fmt.Errorf("failed to delete network record: %w", err)
	}

	s.logger.Info("network deleted", "id", networkID)
	return nil
}

// GetNetwork gets a network by ID
func (s *NetworkService) GetNetwork(ctx context.Context, networkID string) (*types.Network, error) {
	return s.repo.GetByID(ctx, networkID)
}

// ListNetworks lists all networks with pagination
func (s *NetworkService) ListNetworks(ctx context.Context, offset, limit int) ([]*types.Network, int64, error) {
	return s.repo.List(ctx, offset, limit)
}

// ListNetworksByUser lists networks by user
func (s *NetworkService) ListNetworksByUser(ctx context.Context, userID string, offset, limit int) ([]*types.Network, int64, error) {
	return s.repo.ListByUser(ctx, userID, offset, limit)
}

// ListActiveNetworks lists active networks
func (s *NetworkService) ListActiveNetworks(ctx context.Context, offset, limit int) ([]*types.Network, int64, error) {
	return s.repo.ListActive(ctx, offset, limit)
}

// UpdateNetwork updates network configuration
func (s *NetworkService) UpdateNetwork(ctx context.Context, networkID string, updates map[string]interface{}) error {
	s.logger.Info("updating network", "id", networkID)

	network, err := s.repo.GetByID(ctx, networkID)
	if err != nil {
		return fmt.Errorf("failed to get network: %w", err)
	}
	if network == nil {
		return fmt.Errorf("network not found")
	}

	// Apply updates
	if name, ok := updates["name"].(string); ok {
		network.Name = name
	}
	if desc, ok := updates["description"].(string); ok {
		network.Description = desc
	}
	if dhcpEnabled, ok := updates["dhcp_enabled"].(bool); ok {
		network.DHCPEnabled = dhcpEnabled
	}
	if dnsServers, ok := updates["dns_servers"].([]string); ok {
		network.DNSServers = dnsServers
	}

	network.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, network); err != nil {
		return fmt.Errorf("failed to update network: %w", err)
	}

	// Update in K8s
	if err := s.k8sClient.UpdateNetwork(ctx, network); err != nil {
		return fmt.Errorf("failed to update network in K8s: %w", err)
	}

	s.logger.Info("network updated", "id", networkID)
	return nil
}

// calculateGateway calculates the gateway from CIDR
func (s *NetworkService) calculateGateway(cidr string) string {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return ""
	}

	// Get first IP in network
	gateway := ip.Mask(ipnet.Mask)
	// Increment by 1 to get first usable IP
	gateway[3]++

	return gateway.String()
}

// calculateDHCPRange calculates the DHCP range from CIDR
func (s *NetworkService) calculateDHCPRange(cidr string) (string, string) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", ""
	}

	// Calculate range (skip first 10 IPs for gateway and static allocation)
	start := ip.Mask(ipnet.Mask)
	start[3] += 10

	end := ip.Mask(ipnet.Mask)
	ones, _ := ipnet.Mask.Size()
	hostBits := 32 - ones
	hostCount := (1 << hostBits) - 2
	end[3] = byte(int(end[3]) + hostCount - 1)

	return start.String(), end.String()
}

// generateNetworkID generates a unique network ID
func generateNetworkID() string {
	return fmt.Sprintf("net-%d", time.Now().UnixNano())
}

// IPAllocationService provides IP address management
type IPAllocationService struct {
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewIPAllocationService creates a new IP allocation service
func NewIPAllocationService(k8sClient *client.K8sClient, logger *slog.Logger) *IPAllocationService {
	if logger == nil {
		logger = slog.Default()
	}
	return &IPAllocationService{
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// IPAllocation represents an IP allocation (alias for types.IPAllocationData)
type IPAllocation = types.IPAllocationData

// AllocateIP allocates an IP address from a network
func (s *IPAllocationService) AllocateIP(ctx context.Context, networkID, vmID string) (*IPAllocation, error) {
	s.logger.Info("allocating IP", "network", networkID, "vm", vmID)

	// Allocate IP from K8s
	allocation, err := s.k8sClient.AllocateIP(ctx, networkID, vmID)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate IP: %w", err)
	}

	return &IPAllocation{
		ID:         allocation.ID,
		NetworkID:  networkID,
		IPAddress:  allocation.IPAddress,
		MACAddress: allocation.MACAddress,
		VMID:       vmID,
		Status:     "allocated",
		CreatedAt:  time.Now(),
	}, nil
}

// ReleaseIP releases an allocated IP address
func (s *IPAllocationService) ReleaseIP(ctx context.Context, allocationID string) error {
	s.logger.Info("releasing IP", "id", allocationID)

	if err := s.k8sClient.ReleaseIP(ctx, allocationID); err != nil {
		return fmt.Errorf("failed to release IP: %w", err)
	}

	return nil
}

// GetIPAllocation gets an IP allocation by ID
func (s *IPAllocationService) GetIPAllocation(ctx context.Context, allocationID string) (*IPAllocation, error) {
	allocation, err := s.k8sClient.GetIPAllocation(ctx, allocationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get IP allocation: %w", err)
	}

	return &IPAllocation{
		ID:         allocation.ID,
		NetworkID:  allocation.NetworkID,
		IPAddress:  allocation.IPAddress,
		MACAddress: allocation.MACAddress,
		VMID:       allocation.VMID,
		Status:     allocation.Status,
		CreatedAt:  allocation.CreatedAt,
	}, nil
}

// ListIPAllocations lists IP allocations for a network
func (s *IPAllocationService) ListIPAllocations(ctx context.Context, networkID string) ([]*IPAllocation, error) {
	allocations, err := s.k8sClient.ListIPAllocations(ctx, networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to list IP allocations: %w", err)
	}

	var result []*IPAllocation
	for _, alloc := range allocations {
		result = append(result, &IPAllocation{
			ID:         alloc.ID,
			NetworkID:  alloc.NetworkID,
			IPAddress:  alloc.IPAddress,
			MACAddress: alloc.MACAddress,
			VMID:       alloc.VMID,
			Status:     alloc.Status,
			CreatedAt:  alloc.CreatedAt,
		})
	}

	return result, nil
}

// FirewallService provides firewall rule management
type FirewallService struct {
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewFirewallService creates a new firewall service
func NewFirewallService(k8sClient *client.K8sClient, logger *slog.Logger) *FirewallService {
	if logger == nil {
		logger = slog.Default()
	}
	return &FirewallService{
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// CreateFirewallRuleRequest represents a request to create a firewall rule
type CreateFirewallRuleRequest struct {
	NetworkID   string `json:"network_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Direction   string `json:"direction" binding:"required"` // ingress, egress
	Protocol    string `json:"protocol" binding:"required"`  // tcp, udp, icmp, all
	PortRange   string `json:"port_range,omitempty"`
	SourceCIDR  string `json:"source_cidr,omitempty"`
	DestCIDR    string `json:"dest_cidr,omitempty"`
	Action      string `json:"action" binding:"required"` // allow, deny
	Priority    int    `json:"priority"`
}

// CreateFirewallRule creates a new firewall rule
func (s *FirewallService) CreateFirewallRule(ctx context.Context, req *CreateFirewallRuleRequest) (*types.FirewallRule, error) {
	s.logger.Info("creating firewall rule", "name", req.Name, "network", req.NetworkID)

	rule := &types.FirewallRule{
		ID:          generateFirewallRuleID(),
		NetworkID:   req.NetworkID,
		Name:        req.Name,
		Description: req.Description,
		Direction:   req.Direction,
		Protocol:    req.Protocol,
		PortRange:   req.PortRange,
		SourceCIDR:  req.SourceCIDR,
		DestCIDR:    req.DestCIDR,
		Action:      req.Action,
		Priority:    req.Priority,
		IsEnabled:   true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Create rule in K8s
	if err := s.k8sClient.CreateFirewallRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("failed to create firewall rule: %w", err)
	}

	s.logger.Info("firewall rule created", "id", rule.ID)
	return rule, nil
}

// DeleteFirewallRule deletes a firewall rule
func (s *FirewallService) DeleteFirewallRule(ctx context.Context, ruleID string) error {
	s.logger.Info("deleting firewall rule", "id", ruleID)

	if err := s.k8sClient.DeleteFirewallRule(ctx, ruleID); err != nil {
		return fmt.Errorf("failed to delete firewall rule: %w", err)
	}

	s.logger.Info("firewall rule deleted", "id", ruleID)
	return nil
}

// UpdateFirewallRule updates a firewall rule
func (s *FirewallService) UpdateFirewallRule(ctx context.Context, ruleID string, updates map[string]interface{}) (*types.FirewallRule, error) {
	s.logger.Info("updating firewall rule", "id", ruleID)

	rule, err := s.k8sClient.GetFirewallRule(ctx, ruleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get firewall rule: %w", err)
	}

	// Apply updates
	if action, ok := updates["action"].(string); ok {
		rule.Action = action
	}
	if isEnabled, ok := updates["is_enabled"].(bool); ok {
		rule.IsEnabled = isEnabled
	}
	if priority, ok := updates["priority"].(int); ok {
		rule.Priority = priority
	}

	rule.UpdatedAt = time.Now()

	// Update in K8s
	if err := s.k8sClient.UpdateFirewallRule(ctx, rule); err != nil {
		return nil, fmt.Errorf("failed to update firewall rule: %w", err)
	}

	s.logger.Info("firewall rule updated", "id", ruleID)
	return rule, nil
}

// ListFirewallRules lists firewall rules for a network
func (s *FirewallService) ListFirewallRules(ctx context.Context, networkID string) ([]*types.FirewallRule, error) {
	s.logger.Info("listing firewall rules", "network", networkID)

	rules, err := s.k8sClient.ListFirewallRules(ctx, networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to list firewall rules: %w", err)
	}

	return rules, nil
}

// generateFirewallRuleID generates a unique firewall rule ID
func generateFirewallRuleID() string {
	return fmt.Sprintf("fw-%d", time.Now().UnixNano())
}

// LoadBalancerService provides load balancer management
type LoadBalancerService struct {
	k8sClient *client.K8sClient
	logger    *slog.Logger
}

// NewLoadBalancerService creates a new load balancer service
func NewLoadBalancerService(k8sClient *client.K8sClient, logger *slog.Logger) *LoadBalancerService {
	if logger == nil {
		logger = slog.Default()
	}
	return &LoadBalancerService{
		k8sClient: k8sClient,
		logger:    logger,
	}
}

// CreateLoadBalancerRequest represents a request to create a load balancer
type CreateLoadBalancerRequest struct {
	UserID      string              `json:"user_id" binding:"required"`
	Name        string              `json:"name" binding:"required"`
	Description string              `json:"description"`
	NetworkID   string              `json:"network_id" binding:"required"`
	Algorithm   string              `json:"algorithm"` // round_robin, least_connections, source_ip
	Port        int                 `json:"port" binding:"required"`
	Protocol    string              `json:"protocol"` // tcp, udp
	Backends    []types.LBBackend   `json:"backends"`
	HealthCheck *types.HealthCheck  `json:"health_check,omitempty"`
}

// CreateLoadBalancer creates a new load balancer
func (s *LoadBalancerService) CreateLoadBalancer(ctx context.Context, req *CreateLoadBalancerRequest) (*types.LoadBalancer, error) {
	s.logger.Info("creating load balancer", "name", req.Name, "network", req.NetworkID)

	// Allocate VIP
	vip, err := s.allocateVIP(ctx, req.NetworkID)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate VIP: %w", err)
	}

	// Set default algorithm
	algorithm := req.Algorithm
	if algorithm == "" {
		algorithm = "round_robin"
	}

	// Set default protocol
	protocol := req.Protocol
	if protocol == "" {
		protocol = "tcp"
	}

	lb := &types.LoadBalancer{
		ID:          generateLBID(),
		UserID:      req.UserID,
		Name:        req.Name,
		Description: req.Description,
		NetworkID:   req.NetworkID,
		VIP:         vip,
		Algorithm:   algorithm,
		Port:        req.Port,
		Protocol:    protocol,
		Backends:    req.Backends,
		HealthCheck: req.HealthCheck,
		IsEnabled:   true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Create in K8s
	if err := s.k8sClient.CreateLoadBalancer(ctx, lb); err != nil {
		return nil, fmt.Errorf("failed to create load balancer: %w", err)
	}

	s.logger.Info("load balancer created", "id", lb.ID, "vip", lb.VIP)
	return lb, nil
}

// DeleteLoadBalancer deletes a load balancer
func (s *LoadBalancerService) DeleteLoadBalancer(ctx context.Context, lbID string) error {
	s.logger.Info("deleting load balancer", "id", lbID)

	if err := s.k8sClient.DeleteLoadBalancer(ctx, lbID); err != nil {
		return fmt.Errorf("failed to delete load balancer: %w", err)
	}

	s.logger.Info("load balancer deleted", "id", lbID)
	return nil
}

// UpdateLoadBalancer updates a load balancer
func (s *LoadBalancerService) UpdateLoadBalancer(ctx context.Context, lbID string, updates map[string]interface{}) (*types.LoadBalancer, error) {
	s.logger.Info("updating load balancer", "id", lbID)

	lb, err := s.k8sClient.GetLoadBalancer(ctx, lbID)
	if err != nil {
		return nil, fmt.Errorf("failed to get load balancer: %w", err)
	}

	// Apply updates
	if algorithm, ok := updates["algorithm"].(string); ok {
		lb.Algorithm = algorithm
	}
	if backends, ok := updates["backends"].([]types.LBBackend); ok {
		lb.Backends = backends
	}
	if isEnabled, ok := updates["is_enabled"].(bool); ok {
		lb.IsEnabled = isEnabled
	}

	lb.UpdatedAt = time.Now()

	// Update in K8s
	if err := s.k8sClient.UpdateLoadBalancer(ctx, lb); err != nil {
		return nil, fmt.Errorf("failed to update load balancer: %w", err)
	}

	s.logger.Info("load balancer updated", "id", lbID)
	return lb, nil
}

// GetLoadBalancer gets a load balancer by ID
func (s *LoadBalancerService) GetLoadBalancer(ctx context.Context, lbID string) (*types.LoadBalancer, error) {
	return s.k8sClient.GetLoadBalancer(ctx, lbID)
}

// ListLoadBalancers lists load balancers for a user
func (s *LoadBalancerService) ListLoadBalancers(ctx context.Context, userID string) ([]*types.LoadBalancer, error) {
	s.logger.Info("listing load balancers", "user", userID)

	lbs, err := s.k8sClient.ListLoadBalancers(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list load balancers: %w", err)
	}

	return lbs, nil
}

// allocateVIP allocates a virtual IP from the network
func (s *LoadBalancerService) allocateVIP(ctx context.Context, networkID string) (string, error) {
	// Get network to find available IP
	// This would typically query K8s for an available IP in the network
	// For now, return a placeholder
	return s.k8sClient.AllocateVIP(ctx, networkID)
}

// generateLBID generates a unique load balancer ID
func generateLBID() string {
	return fmt.Sprintf("lb-%d", time.Now().UnixNano())
}

// NetworkServiceCombined combines all network-related services
type NetworkServiceCombined struct {
	Network      *NetworkService
	IPAllocation *IPAllocationService
	Firewall     *FirewallService
	LoadBalancer *LoadBalancerService
}

// NewNetworkServiceCombined creates a new combined network service
func NewNetworkServiceCombined(repo *repository.Repository, k8sClient *client.K8sClient, logger *slog.Logger) *NetworkServiceCombined {
	return &NetworkServiceCombined{
		Network:      NewNetworkService(repo.Network, k8sClient, logger),
		IPAllocation: NewIPAllocationService(k8sClient, logger),
		Firewall:     NewFirewallService(k8sClient, logger),
		LoadBalancer: NewLoadBalancerService(k8sClient, logger),
	}
}
